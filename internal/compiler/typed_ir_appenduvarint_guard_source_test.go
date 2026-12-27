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

// Source-only ordinary whole-formal spare-capacity proof. No fixture
// application/native or emitted Rust is built or executed here.
func TestTypedIROrdinaryAppendUvarintGuardSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/guardedappenduvarint\n\ngo 1.23\n",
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
    const positive=`package main
import "encoding/binary"
func guarded(dst []byte,value uint64)[]byte{
    if cap(dst)-len(dst)>=10{return binary.AppendUvarint(dst,value)}
    return dst
}
func main(){
    spare:=make([]byte,2,16)
    tight:=make([]byte,2,2)
    alias:=spare[:16]
    x:=guarded(spare,^uint64(0))
    y:=guarded(tight,300)
    println(len(spare),cap(spare),len(x),cap(x),alias[2],len(y),cap(y))
}
`
    out,code,stdout,stderr:=run(t,"actual-append-guard",positive)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary actual append guard source refused: %d %s %s",code,stdout,stderr)}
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
    if strings.Count(text,"let mut __rg_append_varint_buf =")!=1||
        strings.Count(text,"__rg_append_varint_buf.append_values(vec![")!=2||
        strings.Count(text,"__rg_append_varint_x >>= 7")!=1||
        strings.Count(text,"checked ordinary no-growth append proof reached growth")<2{
        t.Fatal("expected sole actual ordinary no-growth append rendering")
    }

    const need="canonical binary AppendUvarint requires a proved exact immutable whole-formal spare-capacity guard"
    cases:=[]struct{name,body,detail string}{
        {"unguarded",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{return binary.AppendUvarint(dst,v)}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"cap-only",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)>=10{return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"spare-nine",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)-len(dst)>=9{return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"different-cap",`package main
import "encoding/binary"
func write(dst,other []byte,v uint64)[]byte{if cap(other)-len(dst)>=10{return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),make([]byte,2,16),300)))}
`,need},
        {"different-len",`package main
import "encoding/binary"
func write(dst,other []byte,v uint64)[]byte{if cap(dst)-len(other)>=10{return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),make([]byte,2,16),300)))}
`,need},
        {"header-rebind",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)-len(dst)>=10{dst=dst[:1];return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"different-false",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)-len(dst)>=10{return binary.AppendUvarint(dst,v)};return nil}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"extra-header-use",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{n:=len(dst);_ = n;if cap(dst)-len(dst)>=10{return binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"sampled-view",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)-len(dst)>=10{return binary.AppendUvarint(dst[:],v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,need},
        {"discarded-result",`package main
import "encoding/binary"
func write(dst []byte,v uint64)[]byte{if cap(dst)-len(dst)>=10{binary.AppendUvarint(dst,v)};return dst}
func main(){println(len(write(make([]byte,2,16),300)))}
`,"canonical binary AppendUvarint scalar argument or result differs"},
        {"signed-adjacent",`package main
import "encoding/binary"
func write(dst []byte,v int64)[]byte{if cap(dst)-len(dst)>=10{return binary.AppendVarint(dst,v)};return dst}
func main(){x:=write(make([]byte,2,16),-3);v,n:=binary.Uvarint(x[2:]);println(v,n)}
`,"external call AppendVarint needs a generic standard-library adapter"},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=c.detail||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual adjacent append source refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

func TestTypedIROrdinaryAppendUvarintGuardIndexReused(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=`package main
import "encoding/binary"
func guarded(dst []byte,v uint64)[]byte{
    if cap(dst)-len(dst)>=10{return binary.AppendUvarint(dst,v)}
    return dst
}
func observed()int{return 4}
func main(){println(len(guarded(make([]byte,2,16),300)),observed())}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/appendguardindex\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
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
        t.Fatal("actual one append frame stock index",err)
    }
    q:=stock.varints
    for f,frame:=range q.putIndexes{
        if frame==nil||frame.guard!=nil||frame.suffix!=nil||!frame.appendGuardChecked||frame.appendGuard==nil||
            len(frame.sites)!=1||q.putGuardOwners==nil{t.Fatal("missing actual sealed append proof")}
        proof:=frame.appendGuard
        if len(proof.places)!=4||proof.entry==proof.falseBlock||proof.falseBlock==proof.falseReturn{
            t.Fatal("different actual original descriptor/false path receipt")
        }
        var site typedIRPutUvarintSite
        for actual:=range frame.sites{site=actual}
        call:=f.Blocks[site.block].Instrs[site.index]
        for j:=0;j<2;j++{
            if _,err=q.checkCall(f,site.block,site.index,call);err!=nil||frame.appendGuard!=proof{
                t.Fatal("actual sealed append receipt was not reused",err)
            }
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("initial actual append recheck",err)}

        var other *IRFunction
        for _,candidate:=range p.Functions{if candidate!=f{other=candidate;break}}
        if other==nil{t.Fatal("missing actual other checked frame")}
        prior:=other.Locals
        other.Locals=append(append([]IRSymbolID(nil),prior...),proof.slot.id)
        ownerErr:=q.recheckPutIndexes()
        other.Locals=prior
        if ownerErr==nil||!strings.Contains(ownerErr.Error(),"guard ownership census"){
            t.Fatal("changed actual cross-frame append descriptor ownership accepted",ownerErr)
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual append ownership",err)}

        entry:=&f.Blocks[proof.entry].Term
        if entry.Kind!=IRBranch||len(entry.Targets)!=2||entry.Targets[0]!=site.block{t.Fatal("different actual append true edge")}
        oldTrue:=entry.Targets[0];entry.Targets[0]=entry.Targets[1]
        _,callErr:=q.checkCall(f,site.block,site.index,call)
        finalErr:=q.recheckPutIndexes()
        entry.Targets[0]=oldTrue
        if callErr==nil||finalErr==nil{t.Fatal("changed actual append true edge accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual append true edge",err)}

        falseTerm:=&f.Blocks[proof.falseBlock].Term
        if falseTerm.Kind!=IRJump||len(falseTerm.Targets)!=1||falseTerm.Targets[0]!=proof.falseReturn{
            t.Fatal("different actual append false edge")
        }
        oldFalse:=falseTerm.Targets[0];falseTerm.Targets[0]=site.block
        _,callErr=q.checkCall(f,site.block,site.index,call)
        finalErr=q.recheckPutIndexes()
        falseTerm.Targets[0]=oldFalse
        if callErr==nil||finalErr==nil{t.Fatal("changed actual append false edge accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual append false edge",err)}

        returned:=&f.Blocks[proof.falseReturn].Instrs[0]
        if returned.Op!=IRLoad||len(returned.Places)!=1{t.Fatal("different actual original false return load")}
        place:=returned.Places[0]
        oldSymbol:=f.Places[place].Symbol
        f.Places[place].Symbol=0
        _,callErr=q.checkCall(f,site.block,site.index,call)
        finalErr=q.recheckPutIndexes()
        f.Places[place].Symbol=oldSymbol
        if callErr==nil||finalErr==nil{t.Fatal("changed actual original false return descriptor accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual append false descriptor",err)}
    }
}
