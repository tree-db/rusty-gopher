package compiler

import(
    "bytes"
    "go/ast"
    "go/constant"
    "strings"
    "testing"
)

// Distinct fresh direct result-producing formatting, not an application
// source exception. Sprintln returns the complete newline-terminated raw
// bytes and never writes them until the explicit Print below. The
// existing scalar Sprint path remains separately constrained.
const typedIRSprintlnFreshSource=`package main
import "fmt"
type Badge struct{Label string;Code int}
func(b Badge)String()string{return fmt.Sprintf("%s=%d",b.Label,b.Code)}
type Message string
func(m Message)Error()string{return string(m)}
func(m Message)String()string{return "wrong"}
var sequence int
func sample(n int,s string)string{sequence=sequence*10+n;return s}
func main(){
 println("empty",fmt.Sprintln()=="\n")
 println("spaces",fmt.Sprintln("left","right")=="left right\n")
 left,right:="varA","varB"
 println("vars",fmt.Sprintln(left,right)=="varA varB\n")
 println("scalar",fmt.Sprintln("x",2,true,"","q")=="x 2 true  q\n")
 println("nil",fmt.Sprintln(nil)=="<nil>\n")
 fmt.Print(fmt.Sprintln(Badge{"a",3},Message("error"),"raw\xff"))
 got:=fmt.Sprintln(sample(1,"a"),sample(2,"b"))
 println("sampled",got=="a b\n",sequence)
 fmt.Sprintln(sample(3,"discard"),sample(4,"unused"))
 println("order",sequence)
 println("sprint",fmt.Sprint("left","right")=="leftright")
}
`
func TestTypedIRDirectSprintlnFreshNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-sprintln-fresh",func(*testing.T)string{return typedIRSprintlnFreshSource},
        "a=3 error raw\xff\n","empty true\nspaces true\nvars true\nscalar true\nnil true\nsampled true 12\norder 1234\nsprint true\n")
}

func TestTypedIRDirectSprintlnExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRSprintlnFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked direct Sprintln source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    var selectedBlock IRBlockID
    selectedRow,variableRow:=-1,-1
    var variableBlock IRBlockID
    var selectedPlan *typedIRStdCallPlan
    var sprint IRInstr
    count,discarded:=0,0
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Op!=IRCall{continue}
            plan,e:=q.standardInterfaceCall(i.Symbol)
            if e!=nil{t.Fatal(e)}
            if plan==nil{continue}
            switch plan.kind{
            case typedIRStdSprint:sprint=i
            case typedIRStdSprintln:
                count++;if len(i.Results)==0{discarded++}
                call:=q.directStringPrintSite(f,i,nil,"Sprintln",false)
                if call==nil||q.proveNativeFmtDomain(f,i,plan)!=nil{t.Fatal("different actual direct source/pack receipt")}
                if len(call.Args)==2{
                    lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
                    if ok&&lit.Value=="\"left\""{selectedBlock,selectedRow,selectedPlan=block.ID,j,plan}
                    ident,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
                    if ok&&ident.Name=="left"{variableBlock,variableRow=block.ID,j}
                }
            }
        }
    }
    if count!=8||discarded!=1||selectedBlock==0||selectedRow<0||variableBlock==0||variableRow<0||selectedPlan==nil||sprint.Symbol==0{
        t.Fatal("different exact direct Sprintln/Sprint source roster",count,discarded)
    }
    block:=&f.Blocks[selectedBlock];original:=block.Instrs[selectedRow]
    refuse:=func(reason string,restore func(),check func()error){
        t.Helper()
        ordinary:=verifyTypedIR(p);e:=check()
        restore()
        if ordinary!=nil||e==nil||verifyTypedIR(p)!=nil||q.proveNativeFmtDomain(f,block.Instrs[selectedRow],selectedPlan)!=nil{
            t.Fatal(reason,ordinary,e)
        }
    }
    copied:=typedIRRecoverCopiedInstruction(original)
    copied.Symbol,copied.Instance,copied.Type=sprint.Symbol,sprint.Instance,sprint.Type
    block.Instrs[selectedRow]=copied
    refuse("ordinary-valid copied same-signature Sprint borrowed Sprintln source",func(){block.Instrs[selectedRow]=original},func()error{
        plan,e:=q.standardInterfaceCall(copied.Symbol);if e!=nil{return e}
        if plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("missing actual adjacent Sprint adapter")}
        return q.proveNativeFmtDomain(f,copied,plan)
    })
    at:=func(id IRValueID)int{
        for j,op:=range block.Instrs{for _,v:=range op.Results{if v==id{return j}}}
        return -1
    }
    packRow:=at(original.Inputs[0])
    if packRow<0{t.Fatal("missing actual private pack")}
    pack:=block.Instrs[packRow]
    if pack.Op!=IRComposite||len(pack.Inputs)!=2{t.Fatal("different actual private two-value pack")}
    leftBox,rightBox:=at(pack.Inputs[0]),at(pack.Inputs[1])
    if leftBox<0||rightBox<=leftBox||block.Instrs[leftBox].Op!=IRBox||block.Instrs[rightBox].Op!=IRBox{t.Fatal("different exact box order")}
    left,right:=at(block.Instrs[leftBox].Inputs[0]),at(block.Instrs[rightBox].Inputs[0])
    if left<0||right<=left||right>=leftBox||block.Instrs[left].Op!=IRConst||block.Instrs[right].Op!=IRConst{t.Fatal("different exact source sample order")}
    check:=func()error{return q.proveNativeFmtDomain(f,block.Instrs[selectedRow],selectedPlan)}
    reordered:=typedIRRecoverCopiedInstruction(pack)
    reordered.Inputs[0],reordered.Inputs[1]=reordered.Inputs[1],reordered.Inputs[0]
    block.Instrs[packRow]=reordered
    refuse("ordinary-valid copied same-type boxed operand reorder",func(){block.Instrs[packRow]=pack},check)
    sourceConstant:=block.Instrs[left]
    wrongConstant:=sourceConstant;wrongConstant.Constant=constant.MakeString("other")
    block.Instrs[left]=wrongConstant
    refuse("ordinary-valid copied same-type constant source",func(){block.Instrs[left]=sourceConstant},check)
    block.Instrs[left],block.Instrs[right]=block.Instrs[right],block.Instrs[left]
    refuse("ordinary-valid copied source sample execution reorder",func(){block.Instrs[left],block.Instrs[right]=block.Instrs[right],block.Instrs[left]},check)
    vb:=&f.Blocks[variableBlock];vc:=vb.Instrs[variableRow]
    vAt:=func(id IRValueID)int{for j,op:=range vb.Instrs{for _,v:=range op.Results{if v==id{return j}}};return -1}
    vp:=vAt(vc.Inputs[0]);if vp<0||len(vb.Instrs[vp].Inputs)!=2{t.Fatal("missing actual variable private pack")}
    vlb,vrb:=vAt(vb.Instrs[vp].Inputs[0]),vAt(vb.Instrs[vp].Inputs[1])
    if vlb<0||vrb<0||len(vb.Instrs[vlb].Inputs)!=1||len(vb.Instrs[vrb].Inputs)!=1{t.Fatal("missing actual variable boxes")}
    vl,vr:=vAt(vb.Instrs[vlb].Inputs[0]),vAt(vb.Instrs[vrb].Inputs[0])
    if vl<0||vr<0||vb.Instrs[vl].Op!=IRLoad||vb.Instrs[vr].Op!=IRLoad||len(vb.Instrs[vl].Places)!=1||len(vb.Instrs[vr].Places)!=1{t.Fatal("missing actual variable loads")}
    // Copy the source place row while preserving its original source
    // span and physical ID; borrow only the alternate canonical slot.
    lp,rp:=vb.Instrs[vl].Places[0],vb.Instrs[vr].Places[0]
    oldPlace:=f.Places[lp];wrongPlace:=oldPlace;wrongPlace.Symbol=f.Places[rp].Symbol
    f.Places[lp]=wrongPlace
    refuse("ordinary-valid copied same-type variable slot",func(){f.Places[lp]=oldPlace},func()error{
        plan,e:=q.standardInterfaceCall(vc.Symbol);if e!=nil{return e};return q.proveNativeFmtDomain(f,vc,plan)
    })
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual direct Sprintln ordinary source emission",err)}
    emitted:=0
    for path,raw:=range p.Compiler.files{if strings.HasSuffix(path,".rs"){
        emitted+=bytes.Count(raw,[]byte("checked direct Go fmt.Sprintln domain"))
    }}
    if emitted!=count{t.Fatal("different actual direct Sprintln byte-return emitter roster",emitted,count)}
    const spread=`package main
import "fmt"
func main(){v:=[]any{"x",1};println(fmt.Sprintln(v...))}
`
    fresh:=readableStraightActualSource(t,spread);fq,_,e:=typedIRErrorsJoinPrepareOrdinary(fresh)
    if e==nil&&fq!=nil{e=emitTypedIR(fresh,fq)}
    if e==nil{t.Fatal("unproved adjacent Sprintln spread acquired direct authority")}
}
