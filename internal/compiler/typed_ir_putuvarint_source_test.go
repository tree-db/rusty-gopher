package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/constant"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only verification of the bounded sampled-view PutUvarint
// provider. Ordinary compilation may publish its generated crate; these
// tests never execute the native source command or build/run Rust.
func TestTypedIROrdinaryPutUvarintProvedViewSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/boundedputuvarint\n\ngo 1.23\n",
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
    rust:=func(out string)string{
        if info,err:=os.Lstat(filepath.Join(out,"Cargo.toml"));err!=nil||!info.Mode().IsRegular(){
            t.Fatal("missing ordinary published crate",err)
        }
        var text strings.Builder
        err:=filepath.WalkDir(out,func(path string,d fs.DirEntry,e error)error{
            if e!=nil{return e}
            if d.IsDir(){return nil}
            if !d.Type().IsRegular(){t.Fatal("unexpected output nonregular source",path)}
            if filepath.Ext(path)!=".rs"{return nil}
            raw,e:=os.ReadFile(path);if e!=nil{return e}
            text.Write(raw);text.WriteByte('\n')
            return nil
        })
        if err!=nil{t.Fatal(err)}
        return text.String()
    }
    // This positive crate has no independent binary read call: the
    // admitted canonical PutUvarint sites alone own the actual import.
    const positive=`package main
import "encoding/binary"
func wide(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:11],v)}
func small(dst []byte)int{return binary.PutUvarint(dst[2:4],300)}
func one(dst []byte)int{return binary.PutUvarint(dst[4:5],127)}
func discarded(dst []byte){binary.PutUvarint(dst[5:6],0)}
func main(){
    buf:=make([]byte,14)
    println(wide(buf,^uint64(0)),small(buf),one(buf))
    discarded(buf)
    println(buf[1],buf[2],buf[5],buf[10])
}
`
    out,code,stdout,stderr:=run(t,"put-only",positive)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary PutUvarint sufficient source refused: %d %s %s",code,stdout,stderr)}
    generated:=rust(out)
    if strings.Count(generated,"let mut __rg_put_x =")!=4||
        strings.Count(generated,"__rg_put_buf.set(__rg_put_i,")!=8||
        strings.Count(generated,"(__rg_put_x as u8) | 0x80u8")!=4||
        strings.Count(generated,"__rg_put_x >>= 7")!=4||
        strings.Count(generated,"__rg_put_i + 1")!=4{
        t.Fatal("actual emitted four ordered live-slice operations differ")
    }
    // Parentheses preserve the checked operand identity/evaluation.
    // Match each independently normalized physical producer.
    const parenthesized=`package main
import "encoding/binary"
func base(dst []byte,v uint64)int{return binary.PutUvarint((dst)[1:11],v)}
func low(dst []byte,v uint64)int{return binary.PutUvarint(dst[(1):11],v)}
func high(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:(11)],v)}
func scalar(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:11],(v))}
func short(dst []byte)int{return binary.PutUvarint(((dst)[(2):(4)]),(300))}
func main(){buf:=make([]byte,14);println(base(buf,1),low(buf,2),high(buf,3),scalar(buf,4),short(buf))}
`
    out,code,stdout,stderr=run(t,"parenthesized",parenthesized)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary parenthesized PutUvarint source refused: %d %s %s",code,stdout,stderr)}
    generated=rust(out)
    if strings.Count(generated,"let mut __rg_put_x =")!=5||
        strings.Count(generated,"__rg_put_buf.set(__rg_put_i,")!=10{
        t.Fatal("actual five independently parenthesized direct source operations differ")
    }
    // Go slice bounds may be representable checked typed integer
    // constants, including distinct signed/unsigned and nominal types.
    // The actual ordinary emitter must accept these same exact bounds.
    const typedBounds=`package main
import "encoding/binary"
type offset uint16
const low offset=1
func unsigned(dst []byte,v uint64)int{return binary.PutUvarint(dst[uint8(1):uint8(11)],v)}
func mixed(dst []byte,v uint64)int{return binary.PutUvarint(dst[(low):int32(11)],v)}
func main(){buf:=make([]byte,14);println(unsigned(buf,1),mixed(buf,2))}
`
    out,code,stdout,stderr=run(t,"typed-bounds",typedBounds)
    if code!=0||len(stderr)!=0{t.Fatalf("ordinary typed integer PutUvarint bounds refused: %d %s %s",code,stdout,stderr)}
    generated=rust(out)
    if strings.Count(generated,"let mut __rg_put_x =")!=2||
        strings.Count(generated,"__rg_put_buf.set(__rg_put_i,")!=4||
        strings.Count(generated,"i64::try_from(")<4{
        t.Fatal("actual two typed-bound indexed source operations differ")
    }
    // Existing read path remains independently selected and doesn't
    // acquire the mutating rendering merely through its package import.
    const read=`package main
import "encoding/binary"
func main(){v,n:=binary.Uvarint([]byte{0xb1,0x01});println(v,n)}
`
    out,code,stdout,stderr=run(t,"read-only",read)
    if code!=0||len(stderr)!=0{t.Fatalf("existing ordinary varint read refused: %d %s %s",code,stdout,stderr)}
    generated=rust(out)
    if !strings.Contains(generated,"let mut __rg_acc = 0u64")||strings.Contains(generated,"__rg_put_buf"){
        t.Fatal("existing read acquired a new mutating operation")
    }

    // A package variable initializer has no ordinary checked source
    // function body. Refuse that frame with its actual call location;
    // there is no new initializer behavior or emitted partial crate.
    const packageInitializer=`package main
import "encoding/binary"
var n = binary.PutUvarint(make([]byte,12)[1:11],300)
func main(){println(n)}
`
    out,code,stdout,stderr=run(t,"package-initializer",packageInitializer)
    var initRefusal Reject
    if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&initRefusal)!=nil||
        initRefusal.Code!="typed-ir-unsupported"||
        initRefusal.Detail!="missing actual binary PutUvarint frame index owner"||
        filepath.Base(initRefusal.Path)!="main.go"||initRefusal.Line!=3||initRefusal.Column!=9{
        t.Fatalf("missing exact rejected package initializer call location: %d %s %s",code,stdout,stderr)
    }
    if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial initializer output",err)}

    const need="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"
    cases:=[]struct{name,body,detail string}{
        {"short-typed-dynamic",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst[uint8(1):uint8(10)],v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"dynamic-typed-upper",`package main
import "encoding/binary"
func write(dst []byte,n uint16,v uint64)int{return binary.PutUvarint(dst[uint8(1):n],v)}
func main(){println(write(make([]byte,12),11,1))}
`,need},
        {"short-dynamic",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:10],v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"short-constant",`package main
import "encoding/binary"
func write(dst []byte)int{return binary.PutUvarint(dst[2:3],300)}
func main(){println(write(make([]byte,12)))}
`,need},
        {"empty-constant",`package main
import "encoding/binary"
func write(dst []byte)int{return binary.PutUvarint(dst[2:2],0)}
func main(){println(write(make([]byte,12)))}
`,need},
        {"implicit-upper",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst[1:],v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"dynamic-upper",`package main
import "encoding/binary"
func write(dst []byte,n int,v uint64)int{return binary.PutUvarint(dst[1:n],v)}
func main(){println(write(make([]byte,12),11,1))}
`,need},
        {"unproved-whole",`package main
import "encoding/binary"
func write(dst []byte,v uint64)int{return binary.PutUvarint(dst,v)}
func main(){println(write(make([]byte,12),1))}
`,need},
        {"signed-adjacent",`package main
import "encoding/binary"
func main(){
    buf:=make([]byte,12)
    n:=binary.PutVarint(buf[1:11],-3)
    value,used:=binary.Uvarint(buf[1:1+n])
    println(n,value,used)
}
`,"external call PutVarint needs a generic standard-library adapter"},
    }
    for _,c:=range cases{
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=c.detail||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual ordinary adjacent refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

func TestTypedIROrdinaryPutUvarintProvedViewCLIChild(t *testing.T){
    if os.Getenv("RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD")!="1"{return}
    for i,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[i+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}

func TestTypedIROrdinaryPutUvarintFrameIndexReused(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=`package main
import "encoding/binary"
func idle(){}
func write(dst []byte,v uint64)int{
    ch:=make(chan int,1)
    select{case ch<-5:default:}
    a:=binary.PutUvarint(dst[0:10],v)
    b:=binary.PutUvarint(dst[(1):(11)],(v))
    return a+b
}
func main(){go idle();println(write(make([]byte,12),300))}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/putframeindex\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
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
        t.Fatal("actual one frame stock index",err)
    }
    q:=stock.varints
    for f,frame:=range q.putIndexes{
        if frame==nil||len(frame.sites)!=2{t.Fatal("actual two distinct physical Put sites")}
        for site:=range frame.sites{
            call:=f.Blocks[site.block].Instrs[site.index]
            // Repeated actual production check uses the same sealed
            // frame and exact physical site, no new source/SSA walks.
            for repeat:=0;repeat<2;repeat++{
                if _,err=q.checkCall(f,site.block,site.index,call);err!=nil||q.putIndexes[f]!=frame{
                    t.Fatal("actual physical site index not reusable",err)
                }
            }
            if _,err=q.checkCall(f,site.block,site.index+1,call);err==nil{
                t.Fatal("actual call accepted at different physical index")
            }
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("actual unchanged final frame receipt",err)}
        // A private in-memory actual producer mutation after sealing
        // must not be accepted as a new proved bound; no source or
        // generated crate is changed or executed by this check.
        var selected typedIRPutUvarintSite
        for site:=range frame.sites{selected=site;break}
        call:=f.Blocks[selected.block].Instrs[selected.index]
        view:=frame.producers[call.Inputs[0]]
        low:=frame.producers[view.op.Inputs[1]]
        original:=f.Blocks[low.block].Instrs[low.index]
        f.Blocks[low.block].Instrs[low.index].Constant=constant.MakeInt64(99)
        _,checkErr:=q.checkCall(f,selected.block,selected.index,call)
        recheckErr:=q.recheckPutIndexes()
        f.Blocks[low.block].Instrs[low.index]=original
        if checkErr==nil||recheckErr==nil{t.Fatal("changed actual indexed producer was accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored exact frame receipt differs",err)}

        // Mutate a real unrelated select operand in-place. Its backing
        // slice must not be shared with the sealed instruction clone.
        var actualSelect *IRInstr
        for j:=range f.Blocks[1:]{for k:=range f.Blocks[j+1].Instrs{
            op:=&f.Blocks[j+1].Instrs[k]
            if op.Op==IRSelectCommit{
                if actualSelect!=nil||len(op.SelectCases)!=1||op.SelectCases[0].Send==0{t.Fatal("different actual select send")}
                actualSelect=op
            }
        }}
        if actualSelect==nil{t.Fatal("missing actual unrelated select commit")}
        savedSend:=actualSelect.SelectCases[0].Send
        actualSelect.SelectCases[0].Send=0
        selectErr:=q.recheckPutIndexes()
        actualSelect.SelectCases[0].Send=savedSend
        if selectErr==nil{t.Fatal("in-place actual select operand mutation accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual select receipt differs",err)}

        // The original checked CallExpr pointer and physical span stay
        // the same, but mutable literal text within the call changes.
        // A live-pointer source inventory alone cannot detect this.
        checkedCall:=frame.sourceCalls[call.Span]
        if checkedCall==nil{t.Fatal("missing actual checked indexed call")}
        checkedView,ok:=ast.Unparen(checkedCall.Args[0]).(*ast.SliceExpr)
        if !ok{t.Fatal("missing actual checked view")}
        literal,ok:=ast.Unparen(checkedView.Low).(*ast.BasicLit)
        if !ok||len(literal.Value)!=1{t.Fatal("missing actual single-digit checked bound")}
        savedLiteral:=literal.Value
        literal.Value="9"
        sameSpan:=p.Span(f.File,checkedCall)==call.Span
        sourceErr:=q.recheckPutIndexes()
        literal.Value=savedLiteral
        if !sameSpan||sourceErr==nil{t.Fatal("same-span in-place checked source call mutation accepted")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual source receipt differs",err)}
    }
}
