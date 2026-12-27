package compiler

import (
    "bytes"
    "encoding/json"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only ordinary whole-formal true-edge proof. No fixture
// application/native or emitted Rust is built or executed here.
func TestTypedIROrdinaryPutUvarintWholeFormalGuardSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/guardedputuvarint\n\ngo 1.23\n",
            "main.go":body,
        }
        for path,content:=range files{
            if e:=os.WriteFile(filepath.Join(source,path),[]byte(content),0600);e!=nil{t.Fatal(e)}
        }
        raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
        var profile typedIRGoEnvironment
        if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
            t.Fatal("could not establish actual ordinary Go profile",err)
        }
        if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
            t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
        }
        // Reuse only the test's compiler CLI child, not any previous
        // fixture, output or native/Go-free Rust execution.
        cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
            "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
        cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err=cmd.Run()
        code:=0
        if err!=nil{
            status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)}
            code=status.ExitCode()
        }
        for path,content:=range files{
            got,e:=os.ReadFile(filepath.Join(source,path))
            if e!=nil||string(got)!=content{t.Fatal("ordinary compiler changed original source",path,e)}
        }
        return out,code,stdout.Bytes(),stderr.Bytes()
    }
    // Both sized and short callers are valid: the checked guard, not a
    // guessed caller length, puts the sole mutating call on the true edge.
    const positive=`package main
import "encoding/binary"
func guarded(dst []byte,value uint64)int{
    if len(dst)>=10{return binary.PutUvarint(dst,value)}
    return 0
}
func main(){
    buf:=make([]byte,14)
    println(guarded(buf[2:12],^uint64(0)),guarded(buf[1:4],300))
}
`
    out,code,stdout,stderr:=run(t,"actual-guard",positive)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary actual length guard source refused: %d %s %s",code,stdout,stderr)}
    if info,e:=os.Lstat(filepath.Join(out,"Cargo.toml"));e!=nil||!info.Mode().IsRegular(){
        t.Fatal("missing ordinary published crate",e)
    }
    var generated strings.Builder
    err=filepath.WalkDir(out,func(path string,d fs.DirEntry,e error)error{
        if e!=nil{return e}
        if d.IsDir(){return nil}
        if !d.Type().IsRegular(){t.Fatal("unexpected nonregular emitted source",path)}
        if filepath.Ext(path)!=".rs"{return nil}
        raw,e:=os.ReadFile(path);if e!=nil{return e}
        generated.Write(raw);generated.WriteByte('\n')
        return nil
    })
    if err!=nil{t.Fatal(err)}
    text:=generated.String()
    if strings.Count(text,"let mut __rg_put_x =")!=1||strings.Count(text,"__rg_put_buf.set(__rg_put_i,")!=2{
        t.Fatal("expected the sole actual emitted guarded ordinary mutating operation")
    }

    const need="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"
    cases:=[]struct{name,body string}{
        {"not-enough",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)>=9{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"wrong-edge",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)<10{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"false-successor",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)>=10{return 0};return binary.PutUvarint(dst,v)}
func main(){println(write(make([]byte,12),1))}
`},
        {"different-formal",`package main
import "encoding/binary"
func write(dst,other []byte,v uint64)int{if len(other)>=10{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),make([]byte,12),1))}
`},
        {"rebound-header",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)>=10{dst=dst[:1];return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"extra-header-use",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{n:=len(dst);_ = n;if len(dst)>=10{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"capacity-not-length",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if cap(dst)>=10{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"dynamic-threshold",`package main
import "encoding/binary"
func write(dst []byte,v uint64,n int)int{if len(dst)>=n{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1,10))}
`},
        {"nested-guard",`package main
import "encoding/binary"
func write(dst []byte,v uint64,enabled bool)int{if enabled{if len(dst)>=10{return binary.PutUvarint(dst,v)}};return 0}
func main(){println(write(make([]byte,12),1,true))}
`},
        {"else-guard",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)>=10{return binary.PutUvarint(dst,v)}else{return 0}}
func main(){println(write(make([]byte,12),1))}
`},
        {"header-address",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{p:=&dst;_ = p;if len(dst)>=10{return binary.PutUvarint(dst,v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
        {"implicit-subview",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{if len(dst)>=10{return binary.PutUvarint(dst[0:],v)};return 0}
func main(){println(write(make([]byte,12),1))}
`},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=need||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual adjacent guarded source refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

func TestTypedIROrdinaryPutUvarintGuardIndexReused(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=`package main
import "encoding/binary"
type Leaf struct{number uint64}
type Middle struct{Leaf}
type Outer struct{Middle}
func guarded(dst []byte,v uint64)int{
    var holder Outer
    holder.number=v
    if len(dst)>=10{return binary.PutUvarint(dst,holder.number)}
    return 0
}
func observed()int{return 4}
func main(){println(guarded(make([]byte,12),300),observed())}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/putguardindex\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("could not establish actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
    }
    p,err:=loadTypedIR(root,".","omit")
    if err!=nil||p==nil{t.Fatal("actual ordinary source",err)}
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual ordinary graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual ordinary lowered graph",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,bindings)
    if err!=nil{t.Fatal(err)}
    roots,err:=inventory.localRoots()
    if err!=nil||len(roots)!=0{t.Fatal("unexpected actual local interface roots",err)}
    planner,err:=inventory.finish()
    if err!=nil{t.Fatal(err)}
    stock,err:=prepareTypedIRStock(planner,bindings)
    if err!=nil||stock==nil||stock.varints==nil||len(stock.varints.putIndexes)!=1{
        t.Fatal("actual one guarded frame stock index",err)
    }
    q:=stock.varints
    for f,frame:=range q.putIndexes{
        if frame==nil||!frame.guardChecked||frame.guard==nil||len(frame.sites)!=1||q.putGuardOwners==nil{
            t.Fatal("missing actual single sealed guard proof and owner census")
        }
        proof:=frame.guard
        var site typedIRPutUvarintSite
        for actual:=range frame.sites{site=actual}
        call:=f.Blocks[site.block].Instrs[site.index]
        for j:=0;j<2;j++{
            if _,err=q.checkCall(f,site.block,site.index,call);err!=nil||frame.guard!=proof{
                t.Fatal("actual sealed guard receipt was not reused",err)
            }
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("initial actual guard recheck",err)}

        // The ordinary promoted-field scalar inside this guarded
        // frame makes a real linked ancestry chain unrelated to dst.
        // Validate the linear census on those actual lowered places,
        // then alter just the private child parent and restore.
        if !typedIRPutUvarintGuardPlaceAncestry(f.Places,proof.slot){t.Fatal("actual promoted places rejected")}
        var child IRPlaceID
        for _,place:=range f.Places[1:]{
            if place.Parent!=0&&int(place.Parent)<len(f.Places)&&f.Places[place.Parent].Parent!=0{
                child=place.ID
                break
            }
        }
        if child==0||int(child)>=len(f.Places){t.Fatal("missing actual promoted field parent chain")}
        priorParent:=f.Places[child].Parent
        for _,invalid:=range []IRPlaceID{child,IRPlaceID(len(f.Places)),proof.guardLoad}{
            f.Places[child].Parent=invalid
            if typedIRPutUvarintGuardPlaceAncestry(f.Places,proof.slot){
                t.Fatal("actual invalid place parent ancestry admitted",invalid)
            }
            f.Places[child].Parent=priorParent
            if !typedIRPutUvarintGuardPlaceAncestry(f.Places,proof.slot){t.Fatal("restored actual place ancestry rejected")}
        }
        if typedIRPutUvarintGuardPlaceAncestry(f.Places[1:],proof.slot){t.Fatal("missing zero place sentinel admitted")}
        originalKind:=f.Places[child].Kind
        f.Places[child].Kind=IRPlaceInvalid
        if typedIRPutUvarintGuardPlaceAncestry(f.Places,proof.slot){t.Fatal("invalid actual place kind admitted")}
        f.Places[child].Kind=originalKind
        originalID:=f.Places[child].ID
        f.Places[child].ID=0
        if typedIRPutUvarintGuardPlaceAncestry(f.Places,proof.slot){t.Fatal("changed actual place identity admitted")}
        f.Places[child].ID=originalID
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual place ancestry receipt",err)}

        // A different actual frame must never acquire the selected
        // descriptor ID. Test the transaction-wide owner receipt, not
        // a second scan per selected site.
        var other *IRFunction
        for _,candidate:=range p.Functions{if candidate!=f{other=candidate;break}}
        if other==nil{t.Fatal("missing actual other checked frame")}
        prior:=other.Locals
        other.Locals=append(append([]IRSymbolID(nil),prior...),proof.slot)
        ownerErr:=q.recheckPutIndexes()
        other.Locals=prior
        if ownerErr==nil||!strings.Contains(ownerErr.Error(),"guard ownership census"){
            t.Fatal("changed actual cross-frame descriptor ownership accepted",ownerErr)
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual guard ownership",err)}

        // The actual true-edge predecessor is part of the cached
        // proof. A changed branch must not be accepted at the same
        // direct physical call, even before the full final recheck.
        term:=&f.Blocks[proof.entry].Term
        if term.Kind!=IRBranch||len(term.Targets)!=2||term.Targets[0]!=site.block{t.Fatal("different actual true edge")}
        priorTarget:=term.Targets[0]
        term.Targets[0]=term.Targets[1]
        _,callErr:=q.checkCall(f,site.block,site.index,call)
        finalErr:=q.recheckPutIndexes()
        term.Targets[0]=priorTarget
        if callErr==nil||finalErr==nil{t.Fatal("changed actual guarded true edge accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual true edge",err)}
    }
}
