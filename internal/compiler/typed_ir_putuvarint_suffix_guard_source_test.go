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

// Source-only ordinary nested true-edge suffix proof. No fixture
// application/native or emitted Rust is built or executed here.
func TestTypedIROrdinaryPutUvarintSuffixGuardSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/suffixguardedputuvarint\n\ngo 1.23\n",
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
    // Actual checked caller offsets include zero, positive and negative
    // positions. The source-only proof admits the exact nested control
    // shape, not an inferred caller-specific value or execution result.
    const positive=`package main
import "encoding/binary"
func guarded(dst []byte,pos int,value uint64)int{
    if pos>=0{
        if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],value)}
    }
    return -1
}
func main(){
    buf:=make([]byte,14)
    println(guarded(buf,2,^uint64(0)),guarded(buf,5,300),guarded(buf,-1,5))
}
`
    out,code,stdout,stderr:=run(t,"actual-suffix-guard",positive)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary actual suffix guard source refused: %d %s %s",code,stdout,stderr)}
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
        t.Fatal("expected sole actual ordinary guarded suffix mutating operation")
    }

    const need="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"
    cases:=[]struct{name,body string}{
        {"missing-nonnegative",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"negative-allowed",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=-1{if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"remaining-nine",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0{if len(dst)-pos>=9{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"different-descriptor",`package main
import "encoding/binary"
func write(dst,other []byte,pos int,v uint64)int{if pos>=0{if len(other)-pos>=10{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),make([]byte,12),1,1))}
`},
        {"different-position",`package main
import "encoding/binary"
func write(dst []byte,pos,other int,v uint64)int{if pos>=0{if len(dst)-pos>=10{return binary.PutUvarint(dst[other:],v)}};return -1}
func main(){println(write(make([]byte,12),1,2,1))}
`},
        {"rebound-position",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0{pos=pos+1;if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"rebound-descriptor",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0{if len(dst)-pos>=10{dst=dst[:1];return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"extra-position-use",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{n:=pos;_ = n;if pos>=0{if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"explicit-dynamic-high",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0{if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:len(dst)],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"false-inner-edge",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0{if len(dst)-pos<10{return binary.PutUvarint(dst[pos:],v)}};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
        {"combined-short-circuit",`package main
import "encoding/binary"
func write(dst []byte,pos int,v uint64)int{if pos>=0&&len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)};return -1}
func main(){println(write(make([]byte,12),1,1))}
`},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=need||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual adjacent suffix source refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

func TestTypedIROrdinaryPutUvarintSuffixIndexReused(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=`package main
import "encoding/binary"
func guarded(dst []byte,pos int,v uint64)int{
    if pos>=0{
        if len(dst)-pos>=10{return binary.PutUvarint(dst[pos:],v)}
    }
    return -1
}
func observed()int{return 4}
func main(){println(guarded(make([]byte,14),2,300),observed())}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/putsuffixindex\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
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
        t.Fatal("actual one suffix frame stock index",err)
    }
    q:=stock.varints
    for f,frame:=range q.putIndexes{
        if frame==nil||!frame.guardChecked||frame.guard!=nil||frame.suffix==nil||
            len(frame.sites)!=1||q.putGuardOwners==nil{t.Fatal("missing actual sealed suffix proof")}
        proof:=frame.suffix
        if proof.dst.id==proof.pos.id||proof.entry==proof.inner||len(proof.places)!=5{
            t.Fatal("different checked immutable formal/true-edge receipt")
        }
        var site typedIRPutUvarintSite
        for actual:=range frame.sites{site=actual}
        call:=f.Blocks[site.block].Instrs[site.index]
        for j:=0;j<2;j++{
            if _,err=q.checkCall(f,site.block,site.index,call);err!=nil||frame.suffix!=proof{
                t.Fatal("actual sealed suffix receipt was not reused",err)
            }
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("initial actual suffix recheck",err)}

        var other *IRFunction
        for _,candidate:=range p.Functions{if candidate!=f{other=candidate;break}}
        if other==nil{t.Fatal("missing actual other checked frame")}
        prior:=other.Locals
        for _,slot:=range []IRSymbolID{proof.dst.id,proof.pos.id}{
            other.Locals=append(append([]IRSymbolID(nil),prior...),slot)
            ownerErr:=q.recheckPutIndexes()
            other.Locals=prior
            if ownerErr==nil||!strings.Contains(ownerErr.Error(),"guard ownership census"){
                t.Fatal("changed actual cross-frame suffix formal ownership accepted",ownerErr)
            }
            if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual suffix ownership",err)}
        }

        for _,block:=range []IRBlockID{proof.entry,proof.inner}{
            term:=&f.Blocks[block].Term
            if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("different actual suffix guard edge")}
            priorTarget:=term.Targets[0]
            term.Targets[0]=term.Targets[1]
            _,callErr:=q.checkCall(f,site.block,site.index,call)
            finalErr:=q.recheckPutIndexes()
            term.Targets[0]=priorTarget
            if callErr==nil||finalErr==nil{t.Fatal("changed actual suffix guard true edge accepted")}
            if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual suffix true edge",err)}
        }
        var posPlace IRPlaceID
        for _,id:=range proof.places{if f.Places[id].Symbol==proof.pos.id{posPlace=id;break}}
        if posPlace==0{t.Fatal("missing actual checked position place")}
        f.Places[posPlace].Symbol=proof.dst.id
        _,callErr:=q.checkCall(f,site.block,site.index,call)
        finalErr:=q.recheckPutIndexes()
        f.Places[posPlace].Symbol=proof.pos.id
        if callErr==nil||finalErr==nil{t.Fatal("changed actual suffix position slot accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual suffix slot",err)}
    }
}
