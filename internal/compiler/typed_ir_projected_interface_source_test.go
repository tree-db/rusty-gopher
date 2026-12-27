package compiler

import (
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// New ordinary source fixture, distinct from the diagnostic. Its two
// factory alternatives preserve nominal identity and two same-typed
// formals in different source field orders. No native/hand lifecycle.
func TestTypedIRProjectedInterfaceSourceReceipt(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Status int
func (Status) Error() string {return "inactive"}
type View interface { Value() int }
type Full interface { View; Extra() int }
type Machine struct { serial int; reverse bool }
type Forward struct { parent *Machine; x,y int }
type Reverse struct { y int; parent *Machine; x int }
func (x *Forward) Value() int {return x.parent.serial + 2*x.x + x.y}
func (x *Forward) Extra() int {return x.y}
func (x *Reverse) Value() int {return x.parent.serial - 2*x.x - x.y}
func (x *Reverse) Extra() int {return x.x}
func (m *Machine) Build(x,y int) Full {
    if m.reverse {return &Reverse{y:y,parent:m,x:x}}
    return &Forward{parent:m,x:x,y:y}
}
type Gate struct { stopped bool; machine *Machine }
func NewGate(serial int,reverse bool) *Gate {return &Gate{machine:&Machine{serial:serial,reverse:reverse}}}
func (g *Gate) Open(x,y int)(View,error){
    if g==nil||g.stopped {return nil,Status(7)}
    return g.machine.Build(x,y),nil
}
func main(){
    a,b:=NewGate(20,false),NewGate(40,true)
    first,e:=a.Open(3,4)
    var distractor View
    *(&distractor)=nil
    println(first!=nil,e==nil,first.Value())
    second,e:=b.Open(5,6)
    println(second!=nil,e==nil,second.Value())
    a.stopped=true
    first,e=a.Open(7,8)
    println(first==nil,e!=nil)
    var absent *Gate
    second,e=absent.Open(9,10)
    println(second==nil,e!=nil)
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/projectedinterfacereceipt\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil{t.Fatal("actual neutral projected source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual neutral ordinary graph fixed point",e)}
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if pkg==nil||pkg.Type==nil{t.Fatal("actual original source package")}
    named:=func(name string)*types.Named{
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("actual checked source type",name)}
        n,ok:=obj.Type().(*types.Named)
        if !ok{t.Fatal("actual checked source nominal",name)}
        return n
    }
    method:=func(n *types.Named,name string)*types.Func{
        s:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,name)
        if s==nil{t.Fatal("actual checked method",name)}
        return s.Obj().(*types.Func)
    }
    gate,machine,forward,reverse,status:=named("Gate"),named("Machine"),named("Forward"),named("Reverse"),named("Status")
    gr,mr:=gate.Underlying().(*types.Struct),machine.Underlying().(*types.Struct)
    constructor,ok:=pkg.Type.Scope().Lookup("NewGate").(*types.Func)
    if !ok{t.Fatal("actual original owner constructor")}
    spec:=typedIRProjectedInterfaceSourceSpec{Wrapper:method(gate,"Open"),Factory:method(machine,"Build"),
        Constructor:constructor,Projection:gr.Field(1),Closed:gr.Field(0),AlternateFlag:mr.Field(1),
        Selected:forward,Alternate:reverse,ErrorType:status,ErrorValue:constant.MakeInt64(7)}
    receipt,e:=typedIRProjectedInterfaceSourceFor(p,q,spec)
    if e!=nil||receipt==nil||receipt.program!=p||receipt.planner!=q||
        !receipt.NeedsIndependentOwnerAndClassAdmission||receipt.WrapperDeclaration==""||
        receipt.LowerDeclaration==""||receipt.ConstructorDeclaration==""||receipt.WrapperSHA==""||receipt.LowerSHA==""||receipt.ConstructorSHA==""||
        len(receipt.ProjectionSites)!=2{t.Fatal("actual neutral source-only receipt",e,receipt)}
    if receipt.Selected.Concrete!=forward||receipt.Alternate.Concrete!=reverse||
        receipt.Selected.Block==receipt.Alternate.Block||receipt.Selected.Box==receipt.Alternate.Box||
        receipt.GuardReturn==receipt.DelegatedReturn||len(receipt.Selected.AdapterSymbols)!=1||len(receipt.Alternate.AdapterSymbols)!=1{
        t.Fatal("actual distinct candidate identities/guard/adapter evidence",receipt)
    }
    fr,rr:=forward.Underlying().(*types.Struct),reverse.Underlying().(*types.Struct)
    if receipt.Selected.ParentField!=fr.Field(0)||receipt.Alternate.ParentField!=rr.Field(1)||
        len(receipt.Selected.FormalFields)!=2||len(receipt.Alternate.FormalFields)!=2||
        receipt.Selected.FormalFields[0]!=fr.Field(1)||receipt.Selected.FormalFields[1]!=fr.Field(2)||
        receipt.Alternate.FormalFields[0]!=rr.Field(2)||receipt.Alternate.FormalFields[1]!=rr.Field(0){
        t.Fatal("actual original owner and distinct keyed formal mapping",receipt)
    }
    if v:=receipt.Selected.AdapterSymbols;len(v)!=1{t.Fatal("actual selected method adapter")}
    for key,firstSymbol:=range receipt.Selected.AdapterSymbols{
        secondSymbol:=receipt.Alternate.AdapterSymbols[key]
        if firstSymbol==0||secondSymbol==0||firstSymbol==secondSymbol{t.Fatal("actual shared method key and distinct concrete symbols",key)}
    }
    wrong:=spec;wrong.ErrorValue=constant.MakeInt64(8)
    if r,e:=typedIRProjectedInterfaceSourceFor(p,q,wrong);r!=nil||e==nil||!strings.Contains(e.Error(),"source error sentinel"){
        t.Fatal("different selected checked sentinel must not certify",r,e)
    }
    b:=q.familyBindings
    lower:=p.Function(b.functions[b.Graph.byOrigin[spec.Factory][0]])
    parent:=p.Function(b.functions[b.Graph.byOrigin[spec.Wrapper][0]])
    if lower==nil||parent==nil{t.Fatal("actual neutral method frames")}
    checkMutation:=func(label,want string,mutate func()func()){
        t.Helper()
        undo:=mutate()
        defer undo()
        if e:=verifyTypedIR(p);e!=nil{t.Fatal(label,"mutation must remain valid ordinary IR",e)}
        if r,e:=typedIRProjectedInterfaceSourceFor(p,q,spec);r!=nil||e==nil||!strings.Contains(e.Error(),want){
            t.Fatal(label,"actual structurally valid mutation must fail selected proof",r,e)
        }
    }
    checkMutation("opposite alternative branch","alternative",func()func(){
        term:=&lower.Blocks[lower.Entry].Term
        term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
        return func(){term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]}
    })
    checkMutation("swap original formals","constructor operand",func()func(){
        for at:=range lower.Blocks[receipt.Selected.Block].Instrs{
            op:=&lower.Blocks[receipt.Selected.Block].Instrs[at]
            if op.Op==IRComposite&&len(op.Inputs)==3{
                op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]
                return func(){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]}
            }
        }
        t.Fatal("actual selected constructor");return func(){}
    })
    checkMutation("different guard sentinel","concrete error value",func()func(){
        for at:=range parent.Blocks[receipt.GuardReturn].Instrs{
            op:=&parent.Blocks[receipt.GuardReturn].Instrs[at]
            if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.Int{
                saved:=op.Constant;op.Constant=constant.MakeInt64(8)
                return func(){op.Constant=saved}
            }
        }
        t.Fatal("actual selected guard sentinel");return func(){}
    })
    // An unrelated address/indirect write exists between the original
    // wrapper store and the first consumer. Redirect that existing
    // actual pointer sample to the same-typed first-result local:
    // ordinary structural verification still succeeds but the source
    // receipt must refuse the possible local clobber.
    mainFrame:=p.Function(p.Entry)
    if mainFrame==nil{t.Fatal("actual ordinary caller frame")}
    var firstSymbol,distractorSymbol IRSymbolID
    for _,id:=range mainFrame.Locals{
        obj,ok:=p.Symbols[id].Object.(*types.Var)
        if !ok{continue}
        switch obj.Name(){case "first":firstSymbol=id;case "distractor":distractorSymbol=id}
    }
    if firstSymbol==0||distractorSymbol==0||firstSymbol==distractorSymbol||
        !types.Identical(p.Symbols[firstSymbol].Object.Type(),p.Symbols[distractorSymbol].Object.Type()){
        t.Fatal("actual distinct same-typed checked source locals")
    }
    var firstPlace IRPlaceID
    for _,place:=range mainFrame.Places[1:]{if place.Kind==IRPlaceSymbol&&place.Symbol==firstSymbol{
        firstPlace=place.ID;break
    }}
    if firstPlace==0{t.Fatal("actual first caller result slot")}
    var address *IRInstr
    var addressBlock IRBlockID
    var addressAt int
    for bi:=range mainFrame.Blocks{
        bb:=&mainFrame.Blocks[bi]
        for at:=range bb.Instrs{
            op:=&bb.Instrs[at]
            if op.Op==IRAddress&&len(op.Places)==1&&len(op.Results)==1{
                place:=mainFrame.Places[op.Places[0]]
                if place.Kind==IRPlaceSymbol&&place.Symbol==distractorSymbol{
                    if address!=nil{t.Fatal("duplicate actual unrelated address sample")}
                    address,addressBlock,addressAt=op,bb.ID,at
                }
            }
        }
    }
    if address==nil{t.Fatal("actual unrelated pointer sample")}
    var indirectStore *IRInstr
    for at:=addressAt+1;at<len(mainFrame.Blocks[addressBlock].Instrs);at++{
        op:=&mainFrame.Blocks[addressBlock].Instrs[at]
        if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1{
            place:=mainFrame.Places[op.Places[0]]
            if place.Kind==IRPlaceDeref&&place.Base==address.Results[0]{
                if indirectStore!=nil{t.Fatal("duplicate actual unrelated indirect store")}
                indirectStore=op
            }
        }
    }
    if indirectStore==nil{t.Fatal("actual unrelated pointer write")}
    checkMutation("redirect intervening pointer write","IR address-taken caller local",func()func(){
        saved:=address.Places[0];address.Places[0]=firstPlace
        return func(){address.Places[0]=saved}
    })
    checkMutation("add caller result to intervening multi-store","multi-destination",func()func(){
        places,inputs:=indirectStore.Places,indirectStore.Inputs
        indirectStore.Places=append(append([]IRPlaceID(nil),places...),firstPlace)
        indirectStore.Inputs=append(append([]IRValueID(nil),inputs...),inputs[0])
        return func(){indirectStore.Places=places;indirectStore.Inputs=inputs}
    })
    // The original verified source receipt is reconstructed after each
    // mutation has been restored. No retained acceptance token survives.
    if r,e:=typedIRProjectedInterfaceSourceFor(p,q,spec);e!=nil||r==nil||r.Selected.Box!=receipt.Selected.Box{
        t.Fatal("actual restored ordinary source-only proof",e,r)
    }
}
