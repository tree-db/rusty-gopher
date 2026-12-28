package compiler

import(
    "go/constant"
    "go/types"
    "testing"
)

const typedIRPlainPanicSprintlnSource=`package main
import "fmt"
func sampled(n int)int{return n-2}
func render(n int)string{return fmt.Sprintln("ready",sampled(n))}
func fail(){panic("stop")}
func main(){println(render(7));fail()}
`

func TestTypedIRPlainPanicDirectSprintlnActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    prepare:=func(source string)(*IRProgram,*typedIRInterfacePlanner,*types.Package,*types.Package){
        t.Helper()
        p:=readableStraightActualSource(t,source)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("missing prepared ordinary checked Sprintln graph",err)}
        entry:=p.Function(p.Entry)
        pkg:=p.SourcePackage(entry.Package)
        if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1||pkg.Type.Imports()[0].Path()!="fmt"{t.Fatal("different actual checked fmt owner")}
        return p,q,pkg.Type,pkg.Type.Imports()[0]
    }
    p,q,owner,imported:=prepare(typedIRPlainPanicSprintlnSource)
    fail:=readableStraightActualFunction(t,p,"fail")
    render:=readableStraightActualFunction(t,p,"render")
    check:=func()bool{return typedIRPlainPanicSprintlnLeaf(p,q,owner,imported)&&typedIRPlainStringPanicScope(p,q,fail)==nil}
    if !check(){t.Fatal("actual direct scalar Sprintln callback-free scope")}
    constRow,callRow:=-1,-1
    var block *IRBlock
    for i:=range render.Blocks[1:]{
        b:=&render.Blocks[i+1]
        for j,op:=range b.Instrs{
            if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==imported.Scope().Lookup("Sprintln"){block=b;callRow=j}
        }
    }
    if block==nil||callRow<0{t.Fatal("missing actual Sprintln call")}
    for j,op:=range block.Instrs{
        if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.String&&constant.StringVal(op.Constant)=="ready"{constRow=j}
    }
    if constRow<0{t.Fatal("missing actual source string")}
    original:=block.Instrs[constRow];wrong:=original;wrong.Constant=constant.MakeString("other")
    block.Instrs[constRow]=wrong
    ordinary:=verifyTypedIR(p)
    rejected:=!typedIRPlainPanicSprintlnLeaf(p,q,owner,imported)
    block.Instrs[constRow]=original
    if ordinary!=nil||!rejected||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied same-type scalar borrowed callback-free proof",ordinary,rejected)}
    call:=block.Instrs[callRow]
    key:=typedIRFmtSite{fn:render,pack:call.Inputs[0],symbol:call.Symbol}
    receipt,ok:=q.fmtPieces[key];if !ok{t.Fatal("missing exact prepared format receipt")}
    delete(q.fmtPieces,key)
    rejected=!typedIRPlainPanicSprintlnLeaf(p,q,owner,imported)
    q.fmtPieces[key]=receipt
    if !rejected||!check(){t.Fatal("stale missing Sprintln receipt acquired fatal scope")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked scalar Sprintln and fatal emission",err)}
    for _,source:=range []string{
        "package main\nimport \"fmt\"\nfunc main(){println(fmt.Sprintln(nil));panic(\"stop\")}\n",
        "package main\nimport \"fmt\"\nfunc done(){}\nfunc main(){defer done();println(fmt.Sprintln(1));panic(\"stop\")}\n",
        "package main\nimport \"fmt\"\ntype Label string\nfunc(l Label)String()string{return string(l)}\nfunc main(){println(fmt.Sprintln(Label(\"x\")));panic(\"stop\")}\n",
    }{
        pp,qq,src,imp:=prepare(source)
        if typedIRPlainPanicSprintlnLeaf(pp,qq,src,imp){t.Fatal("adjacent nil/defer/dynamic callback acquired new fatal scope")}
    }
}

func TestTypedIRPlainPanicDirectSprintlnFreshNative(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/plain-sprintln-normal",func(*testing.T)string{return `package main
import "fmt"
func row(x string,n int)string{return fmt.Sprintln(x,n)}
func main(){println(row("ok",3)=="ok 3\n")}
`},"","true\n")
    stderr:="ready 5\n\npanic: stop\n"
    typedIRNumericProductionParityCheckedSourceMode(t,"example.test/plain-sprintln-fatal","",
        func(*testing.T)string{return typedIRPlainPanicSprintlnSource},3,"",&stderr,true,
        typedIRNumericFatalObservation{markers:[]string{"checked direct Go fmt.Sprintln domain","std::process::exit(2)"}})
}
