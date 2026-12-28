package compiler

import (
    "go/constant"
    "testing"
)

// Independent source-only proof challenge. The actual checked
// composite is a supported value record; mutating only an ordinary
// typed field constant must never borrow the original source receipt.
func TestTypedIRDirectSprintlnCompositeFieldCopiedSourceBoundary(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Ticket struct{Text string; Code int}
func(t Ticket)String()string{return fmt.Sprintf("%s:%d",t.Text,t.Code)}
func main(){println(fmt.Sprintln(Ticket{Text:"oak",Code:4})=="oak:4\n")}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary checked composite formatter source",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var call IRInstr
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        plan,err:=q.standardInterfaceCall(op.Symbol)
        if err!=nil{t.Fatal(err)}
        if plan!=nil&&plan.kind==typedIRStdSprintln{
            if call.Symbol!=0{t.Fatal("multiple actual Sprintln calls")}
            call=op
        }
    }}
    if call.Symbol==0{t.Fatal("missing actual selected direct Sprintln")}
    plan,e:=q.standardInterfaceCall(call.Symbol)
    if e!=nil||plan==nil{t.Fatal("missing actual prepared formatter plan",e)}
    check:=func()error{return q.proveNativeFmtDomain(f,call,plan)}
    if e=check();e!=nil{t.Fatal("actual original source receipt refused",e)}
    d,e:=q.nativeFmtDomainCensus(f)
    if e!=nil||d==nil{t.Fatal("missing actual private pack census",e)}
    d.plan=plan
    values,boxes,e:=d.directStringPrintBoxes(call,"fmt.Sprintln")
    if e!=nil||len(values)!=1||len(boxes)!=1||boxes[0].Op!=IRBox||len(boxes[0].Inputs)!=1{t.Fatal("different actual private composite box",e)}
    composite:=d.defs[boxes[0].Inputs[0]]
    if composite.Op!=IRComposite||len(composite.Inputs)!=2||len(composite.CompositeKeys)!=2||
        len(composite.CompositeKeys[0])!=1||composite.CompositeKeys[0][0]!=0{t.Fatal("different actual first named field producer")}
    sample:=composite.Inputs[0]
    if d.defs[sample].Op==IRConvert{
        cv:=d.defs[sample]
        if len(cv.Inputs)!=1{t.Fatal("different actual field constant conversion")}
        sample=cv.Inputs[0]
    }
    var field *IRInstr
    for bi:=range f.Blocks[1:]{for j:=range f.Blocks[bi+1].Instrs{
        op:=&f.Blocks[bi+1].Instrs[j]
        if len(op.Results)==1&&op.Results[0]==sample{
            if field!=nil{t.Fatal("duplicate actual field value producer")}
            field=op
        }
    }}
    if field==nil||field.Op!=IRConst||field.Constant==nil||field.Constant.Kind()!=constant.String||
        constant.StringVal(field.Constant)!="oak"{t.Fatal("missing actual exact source field constant")}
    original:=field.Constant
    field.Constant=constant.MakeString("elm")
    ordinary:=verifyTypedIR(p);copied:=check()
    field.Constant=original
    restored:=check()
    if ordinary!=nil||restored!=nil||verifyTypedIR(p)!=nil{t.Fatal("invalid copied/restored ordinary source shape",ordinary,restored)}
    if copied==nil{t.Fatal("actual ordinary-valid same-type copied composite field borrowed original Sprintln source receipt")}
}
