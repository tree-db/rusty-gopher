package compiler

import "testing"

// An independent source-only challenge to the checked write/source
// custody of a private scalar loaded during a pointer allocation.
// The reassignment and every physical order/slot remain unchanged;
// only its same-typed sampled value is copied from an earlier local.
func TestTypedIRFmtPointerLocalFieldStoreRHSCopiedBoundary(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Record struct{Text string}
func(r *Record)String()string{return "record"}
func main(){
    text,spare:="first","spare"
    println(spare)
    text="reassigned"
    p:=&Record{Text:text}
    fmt.Println(p)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary private local pointer source",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var pointerSlot,textSlot,spareSlot IRSymbolID
    for _,id:=range f.Locals{
        switch p.Symbols[id].Name{case "p":pointerSlot=id;case "text":textSlot=id;case "spare":spareSlot=id}
    }
    if pointerSlot==0||textSlot==0||spareSlot==0||p.Symbols[textSlot].Type!=p.Symbols[spareSlot].Type{
        t.Fatal("missing exact independent private scalar locals")
    }
    var pointer,spare IRValueID
    var reassignment *IRInstr
    var stores int
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{
            op:=&block.Instrs[j]
            if len(op.Places)!=1{continue}
            place:=f.Places[op.Places[0]]
            if op.Op==IRLoad&&len(op.Results)==1{
                switch place.Symbol{
                case pointerSlot:if pointer!=0{t.Fatal("duplicate actual pointer sample")};pointer=op.Results[0]
                case spareSlot:if spare!=0{t.Fatal("duplicate actual earlier scalar sample")};spare=op.Results[0]
                }
            }
            if op.Op==IRStore&&place.Symbol==textSlot&&len(op.Inputs)==1{
                stores++
                if stores==2{reassignment=op}
            }
        }
    }
    if pointer==0||spare==0||reassignment==nil||stores!=2||
        reassignment.Inputs[0]==spare||f.Values[reassignment.Inputs[0]].Type!=f.Values[spare].Type{
        t.Fatal("different actual checked reassignment/sample value census")
    }
    check:=func()bool{
        d,err:=q.nativeFmtDomainCensus(f)
        if err!=nil||d==nil{t.Fatal("missing actual private scalar source physical census",err)}
        return d.checkedPointerLocalAssignment(pointer,pointerSlot)
    }
    if !check(){t.Fatal("actual original private pointer source proof refused")}
    original:=*reassignment;copied:=typedIRRecoverCopiedInstruction(original);copied.Inputs[0]=spare
    *reassignment=copied
    ordinary:=verifyTypedIR(p);accepted:=check()
    *reassignment=original
    if ordinary!=nil||!check()||verifyTypedIR(p)!=nil{t.Fatal("invalid copied/restored ordinary source shape",ordinary)}
    if accepted{t.Fatal("actual ordinary-valid same-type copied reassignment RHS borrowed original pointer field source receipt")}
}
