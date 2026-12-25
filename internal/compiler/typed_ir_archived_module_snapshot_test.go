package compiler

import (
    "archive/zip"
    "bytes"
    "crypto/sha256"
    "encoding/binary"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "testing"
)

const archiveTestStreamingLarge = "assets/one/two/three/four/large.rgmeta"
const archiveTestStreamingLargeSHA = "0f099a10429ff21f209065a7459d4c3590be4933ec99513195a865c4c95e54a4"
const archiveTestStreamingMutatedSHA = "50ad9cff5517717d673073459daa09491b0bd34a25206168dc342e38bfd73fbe"
const archiveTestStreamingSmallSHA = "3350bf7181ee31760c5e207f406d415a72cf2be45870a9d1aa1d4df2d5d342fa"

func archiveTestStreamingMembers(t *testing.T) []archiveTestMember {
    t.Helper()
    data:=make([]byte,18<<20)
    seed:=append([]byte("rg-archive-streaming-neutral-v1\x00"),make([]byte,8)...)
    for i:=0;i<len(data)/sha256.Size;i++ {
        binary.LittleEndian.PutUint64(seed[len(seed)-8:],uint64(i))
        digest:=sha256.Sum256(seed)
        copy(data[i*sha256.Size:],digest[:])
    }
    if externalSHA(data)!=archiveTestStreamingLargeSHA{t.Fatal("independent large sidecar pin differs")}
    members:=[]archiveTestMember{{archiveTestStreamingLarge,string(data)}}
    rows:=make([][3]any,0,120)
    for i:=0;i<120;i++{
        name:=fmt.Sprintf("assets/one/two/three/four/item-%03d.rgmeta",i)
        body:=fmt.Sprintf("retained sidecar %03d\n",i)
        members=append(members,archiveTestMember{name,body})
        rows=append(rows,[3]any{name,len(body),externalSHA([]byte(body))})
    }
    raw,err:=json.Marshal(rows)
    if err!=nil||externalSHA(raw)!=archiveTestStreamingSmallSHA{t.Fatal("independent small sidecar roster pin differs")}
    return members
}

func archiveTestStreamingFile(t *testing.T,path string)(int64,string){
    t.Helper()
    f,err:=os.Open(path);if err!=nil{t.Fatal(err)}
    defer f.Close()
    info,err:=f.Stat();if err!=nil||!info.Mode().IsRegular(){t.Fatal("invalid actual archive member")}
    h:=sha256.New()
    n,err:=io.Copy(h,io.LimitReader(f,info.Size()+1))
    if err!=nil||n!=info.Size(){t.Fatal("streamed fixture member changed")}
    return n,fmt.Sprintf("%x",h.Sum(nil))
}

type archiveStreamTestEntry struct{name,body string; mode os.FileMode}
func archiveStreamTestZIP(t *testing.T,entries []archiveStreamTestEntry)[]byte{
    t.Helper()
    var buffer bytes.Buffer
    w:=zip.NewWriter(&buffer)
    for _,e:=range entries{
        header:=&zip.FileHeader{Name:e.name,Method:zip.Store}
        if e.mode!=0{header.SetMode(e.mode)}
        f,err:=w.CreateHeader(header);if err!=nil{t.Fatal(err)}
        if _,err=io.WriteString(f,e.body);err!=nil{t.Fatal(err)}
    }
    if err:=w.Close();err!=nil{t.Fatal(err)}
    return buffer.Bytes()
}
func TestTypedIRArchivedModuleStreamCustody(t *testing.T){
    const prefix="example.test/base@v1.0.0/"
    valid:=[]archiveStreamTestEntry{
        {prefix+"go.mod","module example.test/base\n",0},
        {prefix+"same.go","package base\n",0},
        {prefix+"another/same.go","package another\n",0},
        {prefix+"same_test.go","package base\n",0},
        {prefix+"data/deep/sidecar","inert CRC witness 2026",0},
    }
    raw:=archiveStreamTestZIP(t,valid)
    dirs:=map[string]bool{"":true}
    check:=func(raw []byte)(*typedIRArchivedModuleSnapshot,string,error){
        return typedIRArchiveStreamModule(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,typedIRArchiveSelectedBytesMax)
    }
    got,sum,err:=check(raw)
    if err!=nil||len(got.members)!=len(valid){t.Fatalf("valid streamed ZIP: %v",err)}
    digests:=map[string]string{}
    for _,e:=range valid{
        digest:=externalSHA([]byte(e.body));digests[e.name]=digest
        pin:=got.members[e.name[len(prefix):]]
        want:=e.name==prefix+"go.mod"||e.name==prefix+"same.go"
        if pin.sha!=digest||pin.size!=int64(len(e.body))||pin.captured!=want||want&&!bytes.Equal(pin.source,[]byte(e.body))||!want&&pin.source!=nil{
            t.Fatalf("wrong streamed archive member %s",e.name)
        }
    }
    if sum!=wholeExternalHash1(digests)||got.retainedBytes!=int64(len(valid[0].body)+len(valid[1].body)){t.Fatal("wrong full H1 or selected byte count")}
    for _,row:=range []struct{name string;extra []archiveStreamTestEntry}{
        {"traversal",[]archiveStreamTestEntry{{prefix+"../outside","x",0}}},
        {"duplicate",[]archiveStreamTestEntry{valid[1]}},
        {"fold-file",[]archiveStreamTestEntry{{prefix+"SAME.go","x",0}}},
        {"fold-directory",[]archiveStreamTestEntry{{prefix+"DATA/other","x",0}}},
        {"file-directory",[]archiveStreamTestEntry{{prefix+"data","x",0}}},
        {"symlink",[]archiveStreamTestEntry{{prefix+"link","target",os.ModeSymlink|0777}}},
        {"nested-manifest",[]archiveStreamTestEntry{{prefix+"sub/go.mod","x",0}}},
    }{
        t.Run(row.name,func(t *testing.T){
            malicious:=append(append([]archiveStreamTestEntry(nil),valid...),row.extra...)
            result,_,err:=check(archiveStreamTestZIP(t,malicious))
            if err==nil||result!=nil{t.Fatal("invalid archive unexpectedly accepted")}
        })
    }
    // A small lying declared count and an excessive declared count must
    // both stop before archive/zip allocates its own central index.
    for _,count:=range []uint16{1,typedIRArchiveMemberMax+1}{
        bad:=append([]byte(nil),raw...)
        e:=bad[len(bad)-22:]
        if binary.LittleEndian.Uint32(e)!=0x06054b50{t.Fatal("missing actual fixture EOCD")}
        binary.LittleEndian.PutUint16(e[8:],count)
        binary.LittleEndian.PutUint16(e[10:],count)
        if result,_,err:=check(bad);err==nil||result!=nil{t.Fatal("invalid declared central directory count accepted")}
    }
    commented:=append(append([]byte(nil),raw...),[]byte("comment")...)
    binary.LittleEndian.PutUint16(commented[len(raw)-2:],7)
    if result,_,err:=check(commented);err==nil||result!=nil{t.Fatal("noncanonical archive comment accepted")}
    broken:=append([]byte(nil),raw...)
    at:=bytes.Index(broken,[]byte("inert CRC witness 2026"))
    if at<0{t.Fatal("missing actual stored CRC witness")}
    broken[at]^=1
    if result,_,err:=check(broken);err==nil||result!=nil{t.Fatal("CRC mutation accepted")}
    if result,_,err:=typedIRArchiveStreamModule(bytes.NewReader(raw),typedIRArchiveZipMax+1,prefix,dirs,typedIRArchiveSelectedBytesMax);err==nil||result!=nil{t.Fatal("oversize ZIP accepted")}
    if result,_,err:=typedIRArchiveStreamModule(bytes.NewReader(raw),int64(len(raw)),prefix,dirs,1);err==nil||result!=nil{t.Fatal("selected-source budget bypass")}
}
