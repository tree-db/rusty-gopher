package compiler

import (
    "strings"
    "testing"
)

const typedIRFmtRecoveryFreshSource=`package main
import "fmt"
type Label int
func (v Label) String()string {
 if v==0 { panic("bad\xff\x00\n") }
 return "okay"
}
type Both int
func (v Both) String()string { return "wrong" }
func (v Both) Error()string {
 if v==0 { panic("err") }
 return "error"
}
type Quotient int
func (v Quotient) String()string {
 if v<0 { if -9223372036854775808/v<0{return "wrapped"};return "negative" }
 if 7/v>0 { return "positive" }
 return "other"
}
func main(){
 fmt.Printf("normal=[%8.3s] %v %v %v\n",Label(1),Both(1),Quotient(1),Quotient(-1))
 fmt.Printf("[%8.3q]|%v|%x|%v|tail:%d\n",Label(0),Both(0),Label(0),Quotient(0),99)
 fmt.Print(Label(0),"|",Both(0),"|\n")
 fmt.Println(Quotient(0),"later")
}
`

func TestTypedIRFmtImplicitMarkerRecoveryFreshNativeParity(t *testing.T){
    const expected="normal=[     oka] error positive wrapped\n"+
        "[%!q(PANIC=String method: bad\xff\x00\n)]|%!v(PANIC=Error method: err)|%!x(PANIC=String method: bad\xff\x00\n)|%!v(PANIC=String method: runtime error: integer divide by zero)|tail:99\n"+
        "%!v(PANIC=String method: bad\xff\x00\n)|%!v(PANIC=Error method: err)|\n"+
        "%!v(PANIC=String method: runtime error: integer divide by zero) later\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-marker-fresh",func(*testing.T)string{return typedIRFmtRecoveryFreshSource},expected,"")
}

func TestTypedIRFmtImplicitMarkerRecoveryExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtRecoveryFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
        t.Fatal("actual checked implicit fmt marker command",err)
    }
    plan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||plan==nil||len(plan.methods)!=3||len(plan.traps)!=4{
        t.Fatalf("different exact marker method/trap census: %v",err)
    }
    panicSites,divideSites:=0,0
    for k,i:=range plan.traps{
        var candidate typedIRFmtRecoveryCandidate
        for key,sym:=range plan.methods{if sym==k.owner.Symbol{candidate=q.fmtRecoveryCandidates[key]}}
        if candidate.method==nil{t.Fatal("missing actual selected marker method")}
        changed:=typedIRRecoverCopiedInstruction(i)
        switch i.Op{
        case IRCall:
            panicSites++
            changed.Span=p.SpanNode(candidate.decl)
        case IRBinary:
            divideSites++
            changed.Inputs=[]IRValueID{i.Inputs[1],i.Inputs[0]}
        default:t.Fatal("unproved different marker operation")
        }
        k.owner.Blocks[k.block].Instrs[k.index]=changed
        ordinary:=verifyTypedIR(p)
        copied:=&typedIRFmtRecoveryPlan{program:p,planner:q,traps:map[typedIRRecoverSite]IRInstr{}}
        admitted:=copied.sealBody(k.owner,candidate)
        k.owner.Blocks[k.block].Instrs[k.index]=i
        if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||
            !copied.sealBody(k.owner,candidate){t.Fatalf("different copied trap custody: ordinary=%v admitted=%t",ordinary,admitted)}
    }
    if panicSites!=2||divideSites!=2{t.Fatal("different actual explicit string and integer division marker roster")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked marker emission",err)}
    // A method admitted for implicit fmt cannot lend its private marker
    // authority to an otherwise legal direct invocation of the same body.
    escaped:=strings.Replace(typedIRFmtRecoveryFreshSource,"func main(){","func main(){ _ = Label(0).String();",1)
    p=readableStraightActualSource(t,escaped)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
        t.Fatal("different actual direct-call adjacent source",err)
    }
    if _,err=prepareTypedIRFmtRecovery(p,q);err==nil||!strings.Contains(err.Error(),"closed ordinary scalar method and call-use proof"){
        t.Fatalf("direct call borrowed implicit fmt marker authority: %v",err)
    }
    // A different otherwise safe scalar method with a branching return
    // must not borrow the marker authority of the other actual callbacks.
    // It provisionally enters the exact source census, but its own
    // final effect proof has no verified reachable trap.
    trapFree:=strings.Replace(typedIRFmtRecoveryFreshSource,"func main(){",`type Plain int
func (v Plain) String()string { if v==0{return "zero"};return "one" }
func main(){ fmt.Println(Plain(0));`,1)
    p=readableStraightActualSource(t,trapFree)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil||len(q.fmtRecoveryCandidates)!=4{
        t.Fatal("different actual trap-free adjacent checked candidate",err)
    }
    free,positive:=0,0
    for _,candidate:=range q.fmtRecoveryCandidates{
        body:=p.Function(q.methodSymbols[candidate.method.Selection])
        copied:=&typedIRFmtRecoveryPlan{program:p,planner:q,traps:map[typedIRRecoverSite]IRInstr{}}
        proved:=copied.sealBody(body,candidate)
        if strings.HasSuffix(candidate.dynamic.Go.String(),".Plain"){
            if proved||len(copied.traps)!=0{t.Fatal("trap-free method borrowed another callback marker authority")};free++
        }else{
            if !proved||len(copied.traps)==0{t.Fatal("actual trap-positive method lost independent marker authority")};positive++
        }
    }
    if free!=1||positive!=3{t.Fatal("different independent trap-free and trap-positive method roster")}
    if _,err=prepareTypedIRFmtRecovery(p,q);err==nil||!strings.Contains(err.Error(),"closed ordinary scalar method and call-use proof"){
        t.Fatalf("trap-free method obtained bounded catcher authority: %v",err)
    }
    // The original typed-nil witness is now deliberately admitted only
    // by the separate direct checked pointer receiver/effect proof. Its
    // nil-aware return must not be preempted by an empty-receiver shortcut.
    nilSource:=`package main
import "fmt"
type Code int
func(p *Code) String() string { if p==nil{return "nil-aware"}; panic("x") }
func main(){var p *Code;fmt.Println(p)}
`
    p=readableStraightActualSource(t,nilSource)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
        t.Fatal("actual original nil-aware direct pointer source",err)
    }
    nilPlan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||nilPlan==nil||len(nilPlan.methods)!=1||len(nilPlan.pointerMethods)!=1||
        len(nilPlan.pointerTraps)!=0||len(nilPlan.traps)!=1{t.Fatal("different exact nil-aware pointer marker receipt",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual original nil-aware marker source emission",err)}
    // A trap-free constant method does not borrow a recovery adapter
    // merely because it has the same supported direct pointer type.
    adjacent:=`package main
import "fmt"
type Code int
func(p *Code) String() string { return "constant" }
func main(){var p *Code;fmt.Println(p)}
`
    p=readableStraightActualSource(t,adjacent)
    if _,_,err=typedIRErrorsJoinPrepareOrdinary(p);err==nil||!strings.Contains(err.Error(),"possibly nil dynamic pointer method receiver"){
        t.Fatalf("adjacent trap-free typed nil receiver unexpectedly admitted: %v",err)
    }
}
