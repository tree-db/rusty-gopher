package compiler

import (
    "archive/zip"
    "bytes"
    "crypto/sha256"
    "encoding/base64"
    "encoding/binary"
    "encoding/hex"
    "fmt"
    "io"
    "io/fs"
    "os"
    "path"
    "sort"
    "strings"
    "unicode"
)

// Go1.26.3's vendored x/mod/zip defines the compressed and total
// uncompressed module maximum as 500 MiB. This is a separate ordinary
// archive streaming profile: legacy external-source byte bounds and
// ownership rules stay untouched. The existing 4096 member/8 module
// bounds remain; only selected direct Go inputs (+ go.mod) are kept.
const (
    typedIRArchiveZipMax int64 = 500<<20
    typedIRArchiveMemberMax = 4096
    typedIRArchiveZIPTailMax int64 = 65535+22 // fixed physical EOCD search extent
    typedIRArchiveGoSourceMax int64 = 8<<20
    typedIRArchiveGoModMax int64 = 16<<10 // existing ordinary manifest bound
    typedIRArchiveLicenseMax int64 = 16<<20 // Go module ZIP bound
    typedIRArchiveSelectedBytesMax int64 = 64<<20
    typedIRArchiveDirectoryNodesMax = 65536 // expected index only, no unbounded traversal
    typedIRArchiveDirectoryBytesMax int64 = 32<<20 // bounded central metadata, not payload bytes
)

type typedIRArchivedMember struct{
    size int64
    sha string
    captured bool
    source []byte // exact original ZIP bytes only for selected direct Go candidates or go.mod
}
type typedIRArchivedModuleSnapshot struct{
    members map[string]typedIRArchivedMember
    zipBytes,uncompressedBytes,retainedBytes int64
    verifiedRoots []string // exact extracted subtree verification in this transaction only
    archiveH1,modSHA string // verified original module ZIP and .mod identities
    manifest *typedIRArchiveDonorManifestReceipt // selected donor metadata only
    work *typedIRArchiveWorkBudget // expanded ordinary transaction only
}

// Go module zip paths are unique under Unicode case-folding, including
// ancestor directories. A shared exactly-spelled parent is permitted;
// a file/directory collision or alternate case of that parent is not.
func typedIRArchiveFold(name string)string{
    return strings.Map(func(r rune)rune{
        lowest:=r
        for next:=unicode.SimpleFold(r);next!=r;next=unicode.SimpleFold(next){
            if next<lowest{lowest=next}
        }
        return lowest
    },name)
}
type typedIRArchivePathKind struct{ name string; directory bool }
func typedIRArchiveMarkPath(seen map[string]typedIRArchivePathKind,name string,directory bool)bool{
    key:=typedIRArchiveFold(name)
    if old,exists:=seen[key];exists{
        return directory&&old.directory&&old.name==name
    }
    if len(seen)>=typedIRArchiveDirectoryNodesMax{return false}
    seen[key]=typedIRArchivePathKind{name,directory}
    return true
}

// Preflight the physical standard ZIP central directory before archive/zip
// allocates its index. In this 500 MiB / 4096 entry profile Zip64 and
// multi-disk/split ZIPs are unnecessary. Reject inconsistent declared
// counts/lengths, ambiguous EOCD signatures and appended bytes; a lying
// count cannot make the standard reader allocate an unbounded index.
func typedIRArchiveBoundedZIPDirectory(r io.ReaderAt,size int64)(int,error){
    return typedIRArchiveBoundedZIPDirectoryWithBudget(r,size,nil)
}
func typedIRArchiveBoundedZIPDirectoryWithBudget(r io.ReaderAt,size int64,work *typedIRArchiveWorkBudget)(int,error){
    if size<22{return 0,fmt.Errorf("truncated archived ZIP end record")}
    tail:=size
    if tail>typedIRArchiveZIPTailMax{tail=typedIRArchiveZIPTailMax}
    if err:=work.spend("ZIP end record bytes",tail);err!=nil{return 0,err}
    end:=make([]byte,int(tail))
    if _,err:=r.ReadAt(end,size-tail);err!=nil{return 0,err}
    pos:=-1
    for i:=len(end)-22;i>=0;i--{
        if binary.LittleEndian.Uint32(end[i:])==0x06054b50&&
            i+22+int(binary.LittleEndian.Uint16(end[i+20:]))==len(end){
            if pos>=0{return 0,fmt.Errorf("ambiguous archived ZIP end record")}
            pos=i
        }
    }
    if pos<0||pos!=len(end)-22{return 0,fmt.Errorf("missing canonical archived ZIP end record without comment")}
    // Ordinary Go proxy archives have no comment. Requiring the
    // canonical end record at the physical end also means archive/zip's
    // backwards signature search cannot pick a second candidate in a
    // trailing comment under its more permissive comment-length rule.
    e:=end[pos:]
    count:=int(binary.LittleEndian.Uint16(e[10:]))
    centralBytes:=int64(binary.LittleEndian.Uint32(e[12:]))
    centralOffset:=int64(binary.LittleEndian.Uint32(e[16:]))
    centralEnd:=size-tail+int64(pos)
    if binary.LittleEndian.Uint16(e[4:])!=0||binary.LittleEndian.Uint16(e[6:])!=0||
        int(binary.LittleEndian.Uint16(e[8:]))!=count||count>typedIRArchiveMemberMax||
        centralOffset>centralEnd||centralBytes>typedIRArchiveDirectoryBytesMax||centralBytes!=centralEnd-centralOffset{
        return 0,fmt.Errorf("invalid bounded archived ZIP central directory")
    }
    // Charge actual bounded directory work before reading its entries or
    // allowing archive/zip to allocate an index. Failed attempts keep it.
    if err:=work.spend("ZIP members",int64(count));err!=nil{return 0,err}
    if err:=work.spend("ZIP central directory bytes",centralBytes);err!=nil{return 0,err}
    // Go 1.26.3's readDirectoryEnd also probes the Zip64 locator
    // on the 0xffff directory-size sentinel. The 16-bit-sized real
    // directory can remain valid if no such locator is present.
    if centralBytes==0xffff&&centralEnd>=20{
        var locator [4]byte
        if _,err:=r.ReadAt(locator[:],centralEnd-20);err!=nil{return 0,err}
        if binary.LittleEndian.Uint32(locator[:])==0x07064b50{return 0,fmt.Errorf("unsupported archived ZIP64 directory")}
    }
    var header [46]byte
    offset:=centralOffset
    for i:=0;i<count;i++{
        if centralEnd-offset<int64(len(header)){return 0,fmt.Errorf("truncated archived ZIP central directory")}
        if _,err:=r.ReadAt(header[:],offset);err!=nil{return 0,err}
        if binary.LittleEndian.Uint32(header[:])!=0x02014b50||
            binary.LittleEndian.Uint16(header[34:])!=0||
            binary.LittleEndian.Uint32(header[20:])==0xffffffff||
            binary.LittleEndian.Uint32(header[24:])==0xffffffff||
            binary.LittleEndian.Uint32(header[42:])==0xffffffff{
            return 0,fmt.Errorf("unsupported archived ZIP64 or split directory entry")
        }
        nameBytes:=binary.LittleEndian.Uint16(header[28:])
        if nameBytes==0||nameBytes>4096{return 0,fmt.Errorf("invalid archived ZIP member name extent")}
        record:=int64(len(header))+int64(nameBytes)+
            int64(binary.LittleEndian.Uint16(header[30:]))+int64(binary.LittleEndian.Uint16(header[32:]))
        if record>centralEnd-offset{return 0,fmt.Errorf("archived ZIP central directory record exceeds bounds")}
        offset+=record
    }
    if offset!=centralEnd{return 0,fmt.Errorf("archived ZIP directory member count differs")}
    return count,nil
}

// Stream every archive entry, even an unused binary/test payload, into
// the exact Go H1 digest. The bounded size and CRC must agree with the
// actual bytes. The snapshot records every authenticated member but
// captures only actual selected package direct Go candidates, and the
// original go.mod. Neither benign sidecars nor foreign metadata obtain
// parser, native, startup, or runtime authority through this scanner.
func typedIRArchiveStreamModule(r io.ReaderAt,zipBytes int64,prefix string,sourceDirs map[string]bool,
    remainingRetained int64)(*typedIRArchivedModuleSnapshot,string,error){
    return typedIRArchiveStreamModuleWithBudget(r,zipBytes,prefix,sourceDirs,remainingRetained,nil)
}
func typedIRArchiveStreamModuleWithBudget(r io.ReaderAt,zipBytes int64,prefix string,sourceDirs map[string]bool,
    remainingRetained int64,work *typedIRArchiveWorkBudget)(result *typedIRArchivedModuleSnapshot,digest string,failure error){
    if r==nil||zipBytes<0||zipBytes>typedIRArchiveZipMax||remainingRetained<0||remainingRetained>typedIRArchiveSelectedBytesMax{
        return nil,"",fmt.Errorf("archived module ZIP exceeds bounded streaming profile")
    }
    if err:=work.spend("compressed ZIP bytes",zipBytes);err!=nil{return nil,"",err}
    if work!=nil{
        meter:=&typedIRArchiveReadMeter{reader:r,work:work}
        r=meter
        // archive/zip may wrap an underlying read error as a generic
        // archive/CRC refusal. Retain the exact first aggregate refusal.
        defer func(){if meter.failure!=nil{result=nil;digest="";failure=meter.failure}}()
    }
    count,err:=typedIRArchiveBoundedZIPDirectoryWithBudget(r,zipBytes,work)
    if err!=nil{return nil,"",err}
    z,err:=zip.NewReader(r,zipBytes)
    if err!=nil||len(z.File)!=count{
        return nil,"",fmt.Errorf("invalid bounded archived module ZIP")
    }
    entries:=append([]*zip.File(nil),z.File...)
    sort.Slice(entries,func(i,j int)bool{return entries[i].Name<entries[j].Name})
    out:=&typedIRArchivedModuleSnapshot{members:map[string]typedIRArchivedMember{},zipBytes:zipBytes,work:work}
    seen:=map[string]typedIRArchivePathKind{}
    outer:=sha256.New()
    for _,entry:=range entries{
        rel,ok:=strings.CutPrefix(entry.Name,prefix)
        if err:=work.spend("ZIP path work",1);err!=nil{return nil,"",err}
        if !ok||rel=="."||!fs.ValidPath(rel)||len(rel)>4096||strings.ContainsAny(rel,"\\\r\n")||
            !entry.Mode().IsRegular()||!typedIRArchiveMarkPath(seen,rel,false){
            return nil,"",fmt.Errorf("invalid, duplicate, linked or noncanonical archived module ZIP member")
        }
        for parent:=path.Dir(rel);parent!=".";parent=path.Dir(parent){
            if err:=work.spend("ZIP path work",1);err!=nil{return nil,"",err}
            if !typedIRArchiveMarkPath(seen,parent,true){
                return nil,"",fmt.Errorf("colliding archived module ZIP member directory")
            }
        }
        // Keep the actual ordinary manifest bound; do not enlarge it
        // merely because other archived data may be streamed.
        if strings.EqualFold(path.Base(rel),"go.mod")&&rel!="go.mod"{
            return nil,"",fmt.Errorf("noncanonical archived module manifest path")
        }
        if entry.UncompressedSize64>uint64(typedIRArchiveZipMax-out.uncompressedBytes)||
            rel=="go.mod"&&entry.UncompressedSize64>uint64(typedIRArchiveGoModMax)||
            rel=="LICENSE"&&entry.UncompressedSize64>uint64(typedIRArchiveLicenseMax){
            return nil,"",fmt.Errorf("archived module ZIP uncompressed bytes exceed bounds")
        }
        size:=int64(entry.UncompressedSize64)
        if err:=work.spend("uncompressed ZIP bytes",size+1);err!=nil{return nil,"",err}
        out.uncompressedBytes+=size
        name:=path.Base(rel)
        dir:=path.Dir(rel);if dir=="."{dir=""}
        capture:=rel=="go.mod"||sourceDirs[dir]&&strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,"_test.go")
        if capture&&(size>typedIRArchiveGoSourceMax||size>remainingRetained-out.retainedBytes){
            return nil,"",fmt.Errorf("archived selected Go source bytes exceed bounds")
        }
        if capture{if err:=work.spend("selected retained Go bytes",size+1);err!=nil{return nil,"",err}}
        reader,err:=entry.Open()
        if err!=nil{return nil,"",fmt.Errorf("invalid archived module ZIP member data")}
        hash:=sha256.New()
        var body bytes.Buffer
        var sink io.Writer=hash
        if capture{body.Grow(int(size));sink=io.MultiWriter(hash,&body)}
        n,err:=io.Copy(sink,io.LimitReader(reader,size+1))
        closeErr:=reader.Close()
        if err!=nil||closeErr!=nil||n!=size{
            return nil,"",fmt.Errorf("invalid archived module ZIP member size or CRC")
        }
        digest:=hex.EncodeToString(hash.Sum(nil))
        fmt.Fprintf(outer,"%s  %s\n",digest,entry.Name)
        member:=typedIRArchivedMember{size:size,sha:digest,captured:capture}
        if capture{
            member.source=body.Bytes()
            out.retainedBytes+=size
        }
        out.members[rel]=member
    }
    return out,"h1:"+base64.StdEncoding.EncodeToString(outer.Sum(nil)),nil
}

func typedIRArchiveReadModule(cache,rel,prefix string,dirs map[string]bool,remaining int64)(*typedIRArchivedModuleSnapshot,string,error){
    return typedIRArchiveReadModuleWithBudget(cache,rel,prefix,dirs,remaining,nil)
}
// externalSourceOpenAt checks each ancestor prefix, then the complete
// leaf twice (Lstat and OpenFile), with four fixed root/leaf checks.
// Charge the relative component traversals conservatively before the
// confined operation. Bound depth before the triangular arithmetic.
func typedIRArchiveConfinedOpenCost(rel string)(int64,error){
    ancestors:=strings.Count(rel,"/")
    if ancestors>=typedIRArchiveDirectoryNodesMax{return 0,fmt.Errorf("expanded archive relative path exceeds confined lookup work bound")}
    depth:=int64(ancestors)+1
    return depth*(depth-1)/2+2*depth+4,nil
}
func typedIRArchiveChargeConfinedOpen(work *typedIRArchiveWorkBudget,rel,category string)error{
    if work==nil{return nil}
    cost,err:=typedIRArchiveConfinedOpenCost(rel);if err!=nil{return err}
    return work.spend(category,cost)
}
func typedIRArchiveOpenCacheWithBudget(cache,rel string,directory bool,work *typedIRArchiveWorkBudget,category string)(*os.File,os.FileInfo,error){
    if err:=typedIRArchiveChargeConfinedOpen(work,rel,category);err!=nil{return nil,nil,err}
    return typedIRArchiveOpenCache(cache,rel,directory)
}
func typedIRArchiveReadModuleWithBudget(cache,rel,prefix string,dirs map[string]bool,remaining int64,work *typedIRArchiveWorkBudget)(*typedIRArchivedModuleSnapshot,string,error){
    file,info,err:=typedIRArchiveOpenCacheWithBudget(cache,rel,false,work,"ZIP path work")
    if err!=nil{return nil,"",err}
    defer file.Close()
    if info.Size()<0||info.Size()>typedIRArchiveZipMax{
        return nil,"",fmt.Errorf("archived module ZIP exceeds bound: %s (%d bytes)",prefix,info.Size())
    }
    snapshot,sum,err:=typedIRArchiveStreamModuleWithBudget(file,info.Size(),prefix,dirs,remaining,work)
    if err!=nil{return nil,"",err}
    after,err:=file.Stat()
    if err!=nil||!os.SameFile(info,after)||after.Size()!=info.Size()||!after.ModTime().Equal(info.ModTime()){
        return nil,"",fmt.Errorf("archived module ZIP changed during streamed authentication")
    }
    return snapshot,sum,nil
}

// The full expected archive subtree is authenticated using the actual
// regular extracted leaves. No arbitrary depth or 96-file enumeration
// cap is needed: derive the bounded expected directory tree from the
// already authenticated module inventory. Read at most one extra name
// per expected directory, so excessive or unexpected extracted paths
// are refused, not walked autonomously.
type typedIRArchiveExpectedDir struct{
    dirs map[string]*typedIRArchiveExpectedDir
    files map[string]typedIRArchivedMember
}
func newTypedIRArchiveExpectedDir()*typedIRArchiveExpectedDir{
    return &typedIRArchiveExpectedDir{dirs:map[string]*typedIRArchiveExpectedDir{},files:map[string]typedIRArchivedMember{}}
}
func (d *typedIRArchiveExpectedDir) add(name string,member typedIRArchivedMember)bool{
    parts:=strings.Split(name,"/")
    for _,part:=range parts[:len(parts)-1]{
        if _,file:=d.files[part];file{return false}
        child:=d.dirs[part]
        if child==nil{child=newTypedIRArchiveExpectedDir();d.dirs[part]=child}
        d=child
    }
    leaf:=parts[len(parts)-1]
    if _,ok:=d.files[leaf];ok||d.dirs[leaf]!=nil{return false}
    d.files[leaf]=member
    return true
}
func typedIRArchiveVerifyExtractedMember(cache,rel string,want typedIRArchivedMember)error{
    return typedIRArchiveVerifyExtractedMemberWithBudget(cache,rel,want,nil)
}
func typedIRArchiveVerifyExtractedMemberWithBudget(cache,rel string,want typedIRArchivedMember,work *typedIRArchiveWorkBudget)error{
    file,info,err:=typedIRArchiveOpenCacheWithBudget(cache,rel,false,work,"extracted path work")
    if err!=nil{return err}
    defer file.Close()
    if info.Size()!=want.size{return fmt.Errorf("different extracted archive member size")}
    hash:=sha256.New()
    n,err:=io.Copy(hash,io.LimitReader(file,want.size+1))
    if err!=nil||n!=want.size||hex.EncodeToString(hash.Sum(nil))!=want.sha{
        return fmt.Errorf("different extracted archive member bytes")
    }
    after,err:=file.Stat()
    if err!=nil||!os.SameFile(info,after)||after.Size()!=want.size||!after.ModTime().Equal(info.ModTime()){
        return fmt.Errorf("extracted archive member changed during streamed authentication")
    }
    return nil
}
func(d *typedIRArchiveExpectedDir) verify(cache,sub string)error{
    return d.verifyWithBudget(cache,sub,nil)
}
func(d *typedIRArchiveExpectedDir) verifyWithBudget(cache,sub string,work *typedIRArchiveWorkBudget)error{
    count:=len(d.dirs)+len(d.files)
    if err:=work.spend("extracted path work",int64(count)+1);err!=nil{return err}
    dir,info,err:=typedIRArchiveOpenCacheWithBudget(cache,sub,true,work,"extracted path work")
    if err!=nil{return err}
    entries,err:=dir.ReadDir(count+1)
    after,statErr:=dir.Stat()
    closeErr:=dir.Close()
    if err!=nil&&err!=io.EOF||statErr!=nil||closeErr!=nil||len(entries)!=count||
        !os.SameFile(info,after)||!after.ModTime().Equal(info.ModTime()){
        return fmt.Errorf("different extracted archive directory inventory: %s",sub)
    }
    seen:=map[string]bool{}
    for _,entry:=range entries{
        name:=entry.Name();rel:=sub+"/"+name
        if seen[name]{return fmt.Errorf("duplicate extracted archive member")}
        seen[name]=true
        if child:=d.dirs[name];child!=nil{
            if !entry.IsDir()||entry.Type()&os.ModeSymlink!=0{return fmt.Errorf("non-directory or linked extracted archive member")}
            if err:=child.verifyWithBudget(cache,rel,work);err!=nil{return err}
            continue
        }
        want,ok:=d.files[name]
        if !ok||!entry.Type().IsRegular(){return fmt.Errorf("unexpected or non-regular extracted archive member")}
        if err:=work.spend("extracted member bytes",want.size+1);err!=nil{return err}
        if err:=typedIRArchiveVerifyExtractedMemberWithBudget(cache,rel,want,work);err!=nil{
            return fmt.Errorf("archived extracted package bytes differ: %s: %w",rel,err)
        }
    }
    // Reopen the confined directory after its children were hashed.
    // Avoid holding one descriptor per nested path, but reject a
    // directory identity/inventory change during source custody.
    if err:=work.spend("extracted path work",int64(count)+1);err!=nil{return err}
    again,finalInfo,err:=typedIRArchiveOpenCacheWithBudget(cache,sub,true,work,"extracted path work")
    if err!=nil{return err}
    finalEntries,readErr:=again.ReadDir(count+1)
    finalClose:=again.Close()
    if readErr!=nil&&readErr!=io.EOF||finalClose!=nil||len(finalEntries)!=count||
        !os.SameFile(info,finalInfo)||!finalInfo.ModTime().Equal(info.ModTime()){
        return fmt.Errorf("extracted archive directory changed during streamed authentication: %s",sub)
    }
    for _,entry:=range finalEntries{
        if child:=d.dirs[entry.Name()];child!=nil{
            if !entry.IsDir()||entry.Type()&os.ModeSymlink!=0{return fmt.Errorf("extracted archive directory changed")}
        }else if _,ok:=d.files[entry.Name()];!ok||!entry.Type().IsRegular(){return fmt.Errorf("extracted archive member changed")}
    }
    return nil
}
func(s *typedIRArchivedModuleSnapshot) verifySubtree(cache,sub,prefix string)error{
    // The selected package order is lexical; a previously verified
    // parent covers its exact descendants in this same private source
    // transaction. A fresh source recheck creates a fresh snapshot.
    for _,root:=range s.verifiedRoots{
        if strings.HasPrefix(prefix,root){return nil}
    }
    if err:=s.work.spend("extracted path work",1);err!=nil{return err}
    expected:=newTypedIRArchiveExpectedDir()
    count:=0
    for key,member:=range s.members{
        if err:=s.work.spend("extracted path work",1);err!=nil{return err}
        rel,ok:=strings.CutPrefix(key,prefix);if !ok{continue}
        if err:=s.work.spend("extracted path work",int64(strings.Count(rel,"/"))+1);err!=nil{return err}
        if rel==""||!expected.add(rel,member){return fmt.Errorf("invalid expected archived subtree")}
        count++
    }
    if count==0{return fmt.Errorf("missing expected archived subtree")}
    if err:=expected.verifyWithBudget(cache,sub,s.work);err!=nil{return err}
    s.verifiedRoots=append(s.verifiedRoots,prefix)
    return nil
}
