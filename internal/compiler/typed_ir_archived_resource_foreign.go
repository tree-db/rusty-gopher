package compiler

// Explicit archived-resource source custody. Go assembly remains
// unentered, is never linked into Rust, and supplies no provider. The
// actual selected package archive proves the object member and named
// symbol surface; complete checked source/graph use proof is separate.
import (
    "bytes"
    "context"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "os/exec"
    "path"
    "path/filepath"
    "reflect"
    "sort"
    "strconv"
    "strings"
    "time"
)

const typedIRArchivedResourceForeignSchema="go2rust-archived-resource-foreign-custody/v1"

type typedIRArchivedResourceAsmSymbol struct{
    Name string `json:"name"`
    Code string `json:"code"`
}
type typedIRArchivedResourceAsmFile struct{
    Package string `json:"package"`
    GoPath string `json:"assembly_go_path"`
    GoSHA string `json:"assembly_sha256"`
    GoBytes int64 `json:"assembly_bytes"`
    ArchiveSHA string `json:"go_archive_sha256"`
    Member string `json:"object_member"`
    ObjectSHA string `json:"object_sha256"`
    ObjectBytes int `json:"object_bytes"`
    NMSHA string `json:"nm_stdout_sha256"`
    Symbols []typedIRArchivedResourceAsmSymbol `json:"named_symbols"`
}
type typedIRArchivedResourceForeign struct{
    compiler *Compiler
    files []typedIRArchivedResourceAsmFile
    bodylessOrigins map[*types.Func]*typedIRSelectedBodylessReceipt
    // The physical SDK reader is a custody verifier, not an emitter.
    nmPath,nmSHA string
    profile typedIRGoEnvironment
}

// Only actual selected pure Go assembly source (and ignored .s
// metadata) is in this first scope. No cgo, embedded, syso, generated
// native header/foreign language or remapped source authority.
func typedIRArchivedResourceOnlyAssembly(row GoPackage)bool{
    if len(row.SFiles)==0||row.Standard||row.Goroot||row.Module==nil||row.Module.Main||
        len(row.CgoFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+
        len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns)!=0{return false}
    seen:=map[string]bool{}
    for _,names:=range [][]string{row.SFiles,row.IgnoredOtherFiles}{
        for _,name:=range names{
            if filepath.Base(name)!=name||!strings.HasSuffix(name,".s")||
                !typedIRSelectedSourceRelative(name)||seen[name]{return false}
            for _,r:=range name{if !(r=='_'||r=='-'||r=='.'||r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'){return false}}
            seen[name]=true
        }
    }
    return true
}

// The pinned gc driver's packInternal emits ordinary ar records and
// truncates the member basename to 16 bytes. Require the actual
// complete member roster, no duplicate/truncated collision or foreign
// archive metadata. Parser operates on one already bounded regular file.
func typedIRArchivedResourceAssemblyMembers(raw []byte,names []string)(map[string][]byte,error){
    fail:=func()(map[string][]byte,error){return nil,fmt.Errorf("different actual bounded Go assembly archive member roster")}
    if !bytes.HasPrefix(raw,[]byte("!<arch>\n"))||len(names)==0||len(names)>256{return fail()}
    wanted:=map[string]bool{"__.PKGDEF":true,"_go_.o":true}
    for _,name:=range names{
        if filepath.Base(name)!=name||!strings.HasSuffix(name,".s"){return fail()}
        n:=strings.TrimSuffix(name,".s")+".o";if len(n)>16{n=n[:16]}
        if wanted[n]{return fail()};wanted[n]=true
    }
    out:=map[string][]byte{}
    for off:=8;off<len(raw);{
        if len(raw)-off<60{return fail()}
        h:=raw[off:off+60];off+=60
        if string(h[58:60])!="`\n"{return fail()}
        name:=strings.TrimRight(string(h[:16])," ")
        if !wanted[name]||out[name]!=nil{return fail()}
        sizeText:=strings.TrimRight(string(h[48:58])," ")
        n,err:=strconv.ParseInt(sizeText,10,32)
        if err!=nil||n<=0||strconv.FormatInt(n,10)!=sizeText||n>int64(len(raw)-off){return fail()}
        end:=off+int(n);out[name]=raw[off:end];off=end
        if n&1!=0{if off>=len(raw)||raw[off]!=0{return fail()};off++}
    }
    if len(out)!=len(wanted){return fail()}
    return out,nil
}

type typedIRArchivedResourceBoundedOutput struct{ buf bytes.Buffer }
func(w *typedIRArchivedResourceBoundedOutput) Len()int{return w.buf.Len()}
func(w *typedIRArchivedResourceBoundedOutput) Bytes()[]byte{return w.buf.Bytes()}
func(w *typedIRArchivedResourceBoundedOutput) Write(p []byte)(int,error){
    if len(p)>4<<20-w.Len(){return 0,fmt.Errorf("Go assembly metadata output exceeded bounds")}
    return w.buf.Write(p)
}

func typedIRArchivedResourceNM(tool,work string,body []byte,protected ...string)([]byte,error){
    if len(body)==0||len(body)>32<<20{return nil,fmt.Errorf("Go assembly object exceeded bounds")}
    marker:=bytes.Index(body,[]byte("\n!\n"))
    if !bytes.HasPrefix(body,[]byte("go object linux amd64 go1.26.3 GOAMD64=v1 X:"))||marker<0||marker>4096{
        return nil,fmt.Errorf("different actual Go assembly object header")
    }
    // Private fresh copy gives nm exactly the bounded authenticated
    // archive member. Never execute an object or invoke a linker.
    temp,err:=filepath.EvalSymlinks(os.TempDir());if err!=nil||!filepath.IsAbs(temp){return nil,fmt.Errorf("different actual assembly metadata temporary root")}
    for _,root:=range protected{if !filepath.IsAbs(root)||in(root,temp){return nil,fmt.Errorf("assembly metadata temporary root overlaps protected source/cache")}}
    dir,err:=os.MkdirTemp(temp,"go2rust-archive-asm-census-");if err!=nil{return nil,err}
    defer os.RemoveAll(dir)
    file:=filepath.Join(dir,"object.o")
    if err=os.WriteFile(file,body,0600);err!=nil{return nil,err}
    ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
    cmd:=exec.CommandContext(ctx,tool,"-sort","name",file)
    cmd.Dir=work
    cmd.Env=[]string{"GOENV=off","GOTELEMETRY=off","HOME="+dir,"LANG=C","LC_ALL=C"}
    var out,diagnostic typedIRArchivedResourceBoundedOutput
    cmd.Stdout=&out;cmd.Stderr=&diagnostic
    if err=cmd.Run();err!=nil||diagnostic.Len()!=0||out.Len()==0{
        return nil,fmt.Errorf("unproved actual Go assembly object symbol census: %v",err)
    }
    return bytes.Clone(out.Bytes()),nil
}

// Actual pinned objabi.PathToPrefix escaping. Restrict the first
// source profile to its canonical ASCII import paths.
func typedIRArchivedResourceObjectPrefix(s string)string{
    slash:=strings.LastIndex(s,"/");var b strings.Builder
    for i:=0;i<len(s);i++{
        c:=s[i]
        if c<=' '||c=='%'||c=='"'||c>=0x7f||c=='.'&&i>slash{
            fmt.Fprintf(&b,"%%%02x",c)
        }else{b.WriteByte(c)}
    }
    return b.String()
}

// The pinned objfile/goobj reader reports named defined T/R/D/B
// symbols, lowercasing object-local static versions. A globally
// visible named text definition must bind to an exact original
// receiverless bodyless function later. No global data, unknown named
// symbol kind, special init/linkage symbol is admitted. Undefined
// references in an unentered object are not native provider grants.
func typedIRArchivedResourceParseNM(raw []byte,owner string)([]typedIRArchivedResourceAsmSymbol,error){
    fail:=func()( []typedIRArchivedResourceAsmSymbol,error){return nil,fmt.Errorf("unproved actual selected assembly symbol surface: %s",owner)}
    if len(raw)==0||raw[len(raw)-1]!='\n'||bytes.ContainsAny(raw,"\x00\r"){return fail()}
    prefix:=typedIRArchivedResourceObjectPrefix(owner)+"."
    var out []typedIRArchivedResourceAsmSymbol
    defined:=map[string]bool{};textCount:=0
    for _,line:=range strings.Split(string(raw[:len(raw)-1]),"\n"){
        fields:=strings.Fields(line)
        if len(fields)<2{return fail()}
        if fields[0]=="U"{
            name:=strings.Join(fields[1:]," ")
            if name==""{return fail()};out=append(out,typedIRArchivedResourceAsmSymbol{name,"U"});continue
        }
        if len(fields)!=3||len(fields[1])!=1{return fail()}
        if _,err:=strconv.ParseUint(fields[0],16,64);err!=nil{return fail()}
        code,name:=fields[1],fields[2]
        if defined[name]{return fail()};defined[name]=true
        switch code{
        case "T":
            leaf,ok:=strings.CutPrefix(name,prefix)
            if !ok||!token.IsIdentifier(leaf)||leaf=="_"||leaf=="init"||leaf=="main"{return fail()}
            textCount++
        case "t","r","d","b":
            if !strings.HasSuffix(name,"<1>")||len(name)<=3{return fail()}
        default:return fail()
        }
        out=append(out,typedIRArchivedResourceAsmSymbol{name,code})
    }
    if textCount==0{return fail()}
    return out,nil
}

func newTypedIRArchivedResourceForeign(c *Compiler,profile typedIRGoEnvironment)(*typedIRArchivedResourceForeign,error){
    if c==nil||!typedIRDependencyCapsuleProfile(profile){return nil,fmt.Errorf("different explicit archived resource foreign source profile")}
    // Source pins filled from the independently reviewed actual SDK.
    sdkPaths:=typedIRArchivedMapKeys(typedIRArchivedResourceForeignSDKSourcePins);sort.Strings(sdkPaths)
    for _,rel:=range sdkPaths{
        sha:=typedIRArchivedResourceForeignSDKSourcePins[rel]
        raw,e:=typedIRSelectedSourceRead(filepath.Join(profile.GOROOT,filepath.FromSlash(rel)),2<<20)
        if e!=nil||externalSHA(raw)!=sha{return nil,fmt.Errorf("different archived resource assembly SDK source: %s",rel)}
    }
    tool:=filepath.Join(profile.GOROOT,"pkg","tool","linux_amd64","nm")
    raw,e:=typedIRSelectedSourceRead(tool,64<<20)
    if e!=nil{return nil,e}
    return &typedIRArchivedResourceForeign{compiler:c,profile:profile,nmPath:tool,nmSHA:externalSHA(raw),
        bodylessOrigins:map[*types.Func]*typedIRSelectedBodylessReceipt{}},nil
}
func(f *typedIRArchivedResourceForeign) collectPackage(row typedIRSelectedListPackage,p typedIRArchivedModulePin,snapshot *typedIRArchivedModuleSnapshot)error{
    if f==nil||snapshot==nil||row.Module==nil||!typedIRArchivedResourceOnlyAssembly(row.GoPackage){
        return fmt.Errorf("different explicit archived resource selected assembly source")
    }
    dir,_,prefix,e:=typedIRArchivedPackageLocation(f.profile.GOMODCACHE,row,p,snapshot)
    if e!=nil{return e}
    if !filepath.IsAbs(row.Export)||filepath.Clean(row.Export)!=row.Export||
        !in(f.profile.GOCACHE,row.Export){return fmt.Errorf("different actual selected package Go archive cache path")}
    archive,e:=typedIRSelectedSourceRead(row.Export,128<<20);if e!=nil{return e}
    members,e:=typedIRArchivedResourceAssemblyMembers(archive,row.SFiles);if e!=nil{return e}
    archiveSHA:=externalSHA(archive)
    tool,e:=typedIRSelectedSourceRead(f.nmPath,64<<20);if e!=nil||externalSHA(tool)!=f.nmSHA{return fmt.Errorf("changed actual Go assembly SDK symbol reader")}
    for _,name:=range row.SFiles{
        key:=path.Join(prefix,name);entry,ok:=snapshot.members[key]
        asm,e:=typedIRSelectedSourceRead(filepath.Join(dir,name),8<<20)
        if e!=nil||!ok||entry.size!=int64(len(asm))||entry.sha!=externalSHA(asm){return fmt.Errorf("different actual archived selected assembly source: %s",name)}
        member:=strings.TrimSuffix(name,".s")+".o";if len(member)>16{member=member[:16]}
        object:=members[member]
        nm,e:=typedIRArchivedResourceNM(f.nmPath,f.compiler.root,object,f.compiler.root,f.profile.GOMODCACHE,f.profile.GOCACHE,f.profile.GOROOT);if e!=nil{return e}
        symbols,e:=typedIRArchivedResourceParseNM(nm,row.ImportPath);if e!=nil{return e}
        suffix:=strings.TrimPrefix(strings.TrimPrefix(row.ImportPath,p.Path),"/")
        logical:=path.Join("@modules",p.Path+"@"+p.Version,suffix,name)
        f.files=append(f.files,typedIRArchivedResourceAsmFile{row.ImportPath,logical,entry.sha,entry.size,
            archiveSHA,member,externalSHA(object),len(object),externalSHA(nm),symbols})
    }
    fresh,e:=typedIRSelectedSourceRead(row.Export,128<<20)
    if e!=nil||externalSHA(fresh)!=archiveSHA{return fmt.Errorf("changed actual selected assembly Go archive")}
    tool,e=typedIRSelectedSourceRead(f.nmPath,64<<20);if e!=nil||externalSHA(tool)!=f.nmSHA{return fmt.Errorf("changed actual Go assembly SDK symbol reader")}
    return nil
}

// go:noescape on the original checked bodyless declaration has no
// generated runtime semantics here. All other compiler/native
// directives retain the normal strict archived source fence.
func typedIRArchivedResourceBodylessComment(file *ast.File,comment *ast.Comment)bool{
    if file==nil||comment==nil||comment.Text!="//go:noescape"{return false}
    for _,raw:=range file.Decls{
        d,ok:=raw.(*ast.FuncDecl);if !ok||d.Body!=nil||d.Doc==nil{continue}
        for _,c:=range d.Doc.List{if c==comment{return true}}
    }
    return false
}
func(f *typedIRArchivedResourceForeign) bind(l *typedIRLoader)error{
    if f==nil||l==nil||l.c!=f.compiler||len(f.bodylessOrigins)!=0{return fmt.Errorf("different archived resource checked assembly source")}
    text:=map[string]bool{}
    for _,file:=range f.files{
        for _,symbol:=range file.Symbols{if symbol.Code=="T"{
            if text[symbol.Name]{return fmt.Errorf("duplicate actual selected assembly text symbol")};text[symbol.Name]=true
        }}
    }
    for _,owner:=range l.c.keys(){
        pkg:=l.c.pkgs[owner]
        for fileIndex,file:=range pkg.Files{
            tf:=l.c.fs.File(file.Pos());raw:=l.captured[file]
            for _,node:=range file.Decls{
                d,ok:=node.(*ast.FuncDecl);if !ok||d.Body!=nil{continue}
                fn,_:=pkg.Info.Defs[d.Name].(*types.Func)
                var sig *types.Signature;if fn!=nil{sig,_=fn.Type().(*types.Signature)}
                symbol:=typedIRArchivedResourceObjectPrefix(owner)+"."+d.Name.Name
                if fn==nil||sig==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type||fn.Parent()!=pkg.Type.Scope()||
                    pkg.Type.Scope().Lookup(fn.Name())!=fn||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||
                    !text[symbol]||f.bodylessOrigins[fn]!=nil||tf==nil||tf.Size()!=len(raw){
                    return fmt.Errorf("unproved actual archived resource bodyless declaration: %s",symbol)
                }
                delete(text,symbol)
                name,e:=filepath.Rel(l.c.root,tf.Name());if e!=nil{return e}
                if pkg.ImportPath!=owner||pkg.Type.Path()!=owner||pkg.Module==nil||pkg.Module.Main||
                    fileIndex>=len(pkg.GoFiles){return fmt.Errorf("different actual archived bodyless Go owner")}
                suffix:=strings.TrimPrefix(strings.TrimPrefix(owner,pkg.Module.Path),"/")
                expected:=path.Join("@modules",pkg.Module.Path+"@"+pkg.Module.Version,suffix,pkg.GoFiles[fileIndex])
                lo,hi:=int(d.Pos())-tf.Base(),int(d.End())-tf.Base()
                if lo<0||hi<=lo||hi>len(raw)||filepath.ToSlash(name)!=expected{
                    return fmt.Errorf("different archived resource bodyless source span")
                }
                f.bodylessOrigins[fn]=&typedIRSelectedBodylessReceipt{pkg:pkg,decl:d,origin:fn,file:file,
                    id:"go.func/v1:"+owner+"#"+fn.Name(),goFile:filepath.ToSlash(name),
                    goSHA256:externalSHA(raw),declarationSHA256:externalSHA(raw[lo:hi]),
                    asmSymbol:symbol,declarationStart:lo,declarationEnd:hi}
            }
        }
    }
    if len(text)!=0||len(f.bodylessOrigins)==0&&len(f.files)!=0{return fmt.Errorf("unbound actual selected assembly text symbol")}
    sort.Slice(f.files,func(i,j int)bool{return f.files[i].GoPath<f.files[j].GoPath})
    return nil
}
func(f *typedIRArchivedResourceForeign) bodyless(pkg *Package,d *ast.FuncDecl,fn *types.Func)bool{
    if f==nil||f.compiler==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||d==nil||fn==nil||d.Body!=nil||fn.Origin()!=fn{return false}
    row:=f.bodylessOrigins[fn]
    return row!=nil&&row.pkg==pkg&&row.decl==d&&row.origin==fn&&row.file!=nil&&f.compiler.pkgs[pkg.ImportPath]==pkg&&
        pkg.Info.Defs[d.Name]==fn
}
func(f *typedIRArchivedResourceForeign) stableBodylessRows()[]typedIRSelectedSourceBodylessUseRow{
    out:=[]typedIRSelectedSourceBodylessUseRow{}
    for _,row:=range f.bodylessOrigins{
        out=append(out,typedIRSelectedSourceBodylessUseRow{ID:row.id,Package:row.pkg.ImportPath,GoFile:row.goFile,
            DeclarationStart:row.declarationStart,DeclarationEnd:row.declarationEnd,DeclarationSHA256:row.declarationSHA256})
    }
    sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID});return out
}
func typedIRSameArchivedResourceForeign(a,b *typedIRArchivedResourceForeign)bool{
    if (a==nil)!=(b==nil){return false};if a==nil{return true}
    return a.profile==b.profile&&a.nmPath==b.nmPath&&a.nmSHA==b.nmSHA&&reflect.DeepEqual(a.files,b.files)&&
        reflect.DeepEqual(a.stableBodylessRows(),b.stableBodylessRows())
}
var typedIRArchivedResourceForeignSDKSourcePins=map[string]string{
    "src/cmd/internal/archive/archive.go":"7e7a3af16eef5c6140145f245ae21147b42a462def4d6e043a74b54710a083a1",
    "src/cmd/internal/objabi/util.go":"65dc4ce3e609b52ff9aa3e7456bed6d6bd2989260ec04e30ac80832c7a3f9455",
    "src/cmd/go/internal/work/gc.go":"7b91523777a11587412b7d4e35f965d771ca7bde60ca6d65d54206171544819f",
    "src/cmd/nm/nm.go":"9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
    "src/cmd/internal/objfile/goobj.go":"5411305140a7f5cd3f61f826d1b6fbbab155db6c94fd263a7ecf1a570e80dc04",
    "src/cmd/internal/objabi/path.go":"ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
}
