package compiler

import (
    "bytes"
    "context"
    "crypto/sha256"
    "fmt"
    "go/types"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"
)

// The selected Go compiler creates a task for an actual init body or
// imported task; an empty carrier is retained for link-time readiness.
// The linker orders escaped task names and only omits zero-action tasks
// from its runtime list. Pin the relevant ordinary SDK sources, not a
// guessed source declaration or a provider table.
var typedIRSelectedStartupTaskSDK = map[string]string{
    "cmd/compile/internal/pkginit/init.go":"fe4ca81decad5b2b7c20719db41a867915d4c0e0ee8af8600daad06e5ffa34e9",
    "cmd/link/internal/ld/inittask.go":"4ae5eedc30bd3205ab0e4098980ad7cc02e47e2e5e28d0f32150345e856b8494",
    "cmd/internal/objabi/path.go":"ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
    "cmd/nm/nm.go":"9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
    "cmd/internal/objfile/goobj.go":"5411305140a7f5cd3f61f826d1b6fbbab155db6c94fd263a7ecf1a570e80dc04",
}

type typedIRSelectedStartupArchiveTask struct {
    path,export,symbol string
    digest [32]byte
    bytes int64
    size int // zero absent; eight-byte carrier; larger actual actions
}

// One ordinary source graph only. Revalidation rejoins the selected
// export pathname and exact archive bytes for every row; a different
// program/profile or changed archive cannot inherit this census.
type typedIRSelectedStartupArchiveTasks struct {
    program *IRProgram
    profile *typedIRStockProfile
    root string
    rows map[string]typedIRSelectedStartupArchiveTask
    seal [32]byte
}

func typedIRSelectedStartupTaskRoot(p *IRProgram)(string,bool){
    if p==nil||p.Compiler==nil||p.StockProfile==nil{return "",false}
    profile:=p.StockProfile
    if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
        profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||
        !filepath.IsAbs(profile.GoRoot){return "",false}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil||!filepath.IsAbs(root){return "",false}
    for rel,want:=range typedIRSelectedStartupTaskSDK{
        path:=filepath.Join(root,"src",filepath.FromSlash(rel))
        canonical,err:=filepath.EvalSymlinks(path);if err!=nil||canonical!=path{return "",false}
        st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular()||st.Size()>1024*1024{return "",false}
        b,err:=os.ReadFile(path);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(b))!=want{return "",false}
    }
    return root,true
}

// Only the already selected ordinary Go list export file is read. The
// digest is taken before and after the SDK's read-only symbol census;
// regular file identity and bytes must agree.
func typedIRSelectedStartupArchiveDigest(path string)([32]byte,int64,bool){
    var zero [32]byte
    if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return zero,0,false}
    canonical,err:=filepath.EvalSymlinks(path);if err!=nil||canonical!=path{return zero,0,false}
    st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>256*1024*1024{return zero,0,false}
    f,err:=os.Open(path);if err!=nil{return zero,0,false}
    defer f.Close()
    opened,err:=f.Stat();if err!=nil||!os.SameFile(st,opened)||opened.Size()!=st.Size(){return zero,0,false}
    h:=sha256.New()
    n,err:=io.Copy(h,io.LimitReader(f,st.Size()+1));if err!=nil||n!=st.Size(){return zero,0,false}
    again,err:=os.Lstat(path);if err!=nil||!os.SameFile(st,again)||again.Size()!=n{return zero,0,false}
    var digest [32]byte;copy(digest[:],h.Sum(nil))
    return digest,n,true
}

type typedIRSelectedStartupNMOutput struct{buf bytes.Buffer}
func(b *typedIRSelectedStartupNMOutput)Len()int{return b.buf.Len()}
func(b *typedIRSelectedStartupNMOutput)Bytes()[]byte{return b.buf.Bytes()}
func(b *typedIRSelectedStartupNMOutput)Write(p []byte)(int,error){
    if len(p)>32*1024*1024-b.Len(){return 0,fmt.Errorf("selected task symbols exceed bounded roster")}
    return b.buf.Write(p)
}

// Parse the complete successful symbol census of one actual archive.
// Undefined references are not owned tasks. The raw package marker is
// independent of escaped task symbol names (main is Go's special prefix).
func typedIRSelectedStartupOwnTask(raw []byte,pkgpath,symbol string)(int,bool){
    if len(raw)==0{return 0,false}
    marker:="go:cuinfo.packagename."+pkgpath
    markers,size:=0,0
    for _,line:=range strings.Split(string(raw),"\n"){
        fields:=strings.Fields(line);if len(fields)<2{continue}
        name,kind:=fields[len(fields)-1],fields[len(fields)-2]
        if kind=="U"{continue}
        if strings.HasPrefix(name,"go:cuinfo.packagename."){
            if name!=marker{return 0,false};markers++
        }
        if strings.HasSuffix(name,"..inittask"){
            if name!=symbol||size!=0||len(fields)<4||kind!="D"{return 0,false}
            n,err:=strconv.Atoi(fields[len(fields)-3])
            if err!=nil||n<8||(n-8)%8!=0{return 0,false}
            size=n
        }
    }
    return size,markers==1
}

func typedIRSelectedStartupTaskSeal(rows map[string]typedIRSelectedStartupArchiveTask)[32]byte{
    names:=make([]string,0,len(rows));for path:=range rows{names=append(names,path)};sort.Strings(names)
    var raw bytes.Buffer
    for _,path:=range names{r:=rows[path];fmt.Fprintf(&raw,"%q %q %q %q %x %d %d\\n",path,r.path,r.export,r.symbol,r.digest,r.bytes,r.size)}
    return sha256.Sum256(raw.Bytes())
}
func typedIRSelectedStartupTaskCensus(p *IRProgram,metadata map[string]GoPackage,entryPath string)(map[string]typedIRSelectedStartupArchiveTask,bool){
    root,ok:=typedIRSelectedStartupTaskRoot(p)
    if !ok||entryPath==""||len(metadata)==0{return nil,false}
    prior:=p.selectedStartupArchiveTasks
    if prior!=nil&&(prior.program!=p||prior.profile!=p.StockProfile||prior.root!=root||len(prior.rows)!=len(metadata)||prior.seal!=typedIRSelectedStartupTaskSeal(prior.rows)){return nil,false}
    if prior==nil{
        if !p.Compiler.literalNumericProfile(){return nil,false}
        actual,err:=p.Compiler.literalNumericDriver("env","GOROOT").Output();if err!=nil{return nil,false}
        canonical,err:=filepath.EvalSymlinks(strings.TrimSpace(string(actual)));if err!=nil||canonical!=root{return nil,false}
    }
    rows:=map[string]typedIRSelectedStartupArchiveTask{}
    for path,m:=range metadata{
        if path==""||m.ImportPath!=path||len(m.CgoFiles)!=0{return nil,false}
        pkgpath:=path;if path==entryPath{pkgpath="main"}
        symbol:=testLinknameSymbol(pkgpath,".inittask")
        task:=typedIRSelectedStartupArchiveTask{path:path,export:m.Export,symbol:symbol}
        // unsafe is the one canonical Go pseudo-package, not a
        // compiled archive. No other missing export can mean taskless.
        if path=="unsafe"&&m.Standard&&m.Goroot&&m.Name=="unsafe"&&m.Export==""&&len(m.Imports)==0{
            actual,err:=p.Compiler.ext.Import("unsafe");if err!=nil||actual!=types.Unsafe{return nil,false}
            if prior!=nil{if old,ok:=prior.rows[path];!ok||old!=task{return nil,false}}
            rows[path]=task;continue
        }
        digest,n,ok:=typedIRSelectedStartupArchiveDigest(m.Export);if !ok{return nil,false}
        task.digest,task.bytes=digest,n
        if prior!=nil{
            old,ok:=prior.rows[path];if !ok{return nil,false}
            task.size=old.size;if task!=old{return nil,false}
        }else{
            // The standard SDK's nm may be built on demand by its Go
            // driver; it does not execute the selected application.
            ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second)
            cmd:=exec.CommandContext(ctx,filepath.Join(root,"bin","go"),"tool","nm","-size",m.Export)
            cmd.Dir=p.Compiler.root
            cmd.Env=append(os.Environ(),"GOTOOLCHAIN=local","GOWORK=off")
            var out,stderr typedIRSelectedStartupNMOutput
            cmd.Stdout,cmd.Stderr=&out,&stderr
            err:=cmd.Run();cancel()
            if err!=nil||stderr.Len()!=0{return nil,false}
            size,ok:=typedIRSelectedStartupOwnTask(out.Bytes(),pkgpath,symbol);if !ok{return nil,false}
            after,afterN,ok:=typedIRSelectedStartupArchiveDigest(m.Export)
            if !ok||after!=digest||afterN!=n{return nil,false}
            task.size=size
        }
        rows[path]=task
    }
    if prior==nil{p.selectedStartupArchiveTasks=&typedIRSelectedStartupArchiveTasks{program:p,profile:p.StockProfile,root:root,rows:rows,seal:typedIRSelectedStartupTaskSeal(rows)}}
    return rows,true
}
