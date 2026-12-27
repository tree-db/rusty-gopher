package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A distinct source-only owner-shaped command. Its actual generated
// bool expression composes private typed observation slots; no
// hand resource, live handle, application or Rust build is activated.
func TestTypedIROwnedDerivedBoolObserverSource(t *testing.T){
    dir:=t.TempDir()
    source:=`package main
type Owner struct { serial int }
type MirrorOwner struct { serial int }
type Observation interface { Healthy() bool }
type Child struct { parent *Owner; visible bool; problem error; shadow bool; alternate error }
func NewOwner(n int)(*Owner,error){return &Owner{serial:n},nil}
func (p *Owner) Open(visible bool)(Observation,error){
    var spare *Owner
    _=spare
    return &Child{parent:p,visible:visible},nil
}
func (p *Owner) Rebound(visible bool)(Observation,error){
    p=nil
    return &Child{parent:p,visible:visible},nil
}
func (p *Owner) Addressed(visible bool)(Observation,error){
    slot:=&p
    *slot=nil
    return &Child{parent:p,visible:visible},nil
}
func (c *Child) Healthy()bool{return c.visible&&c.problem==nil}
func (c *Child) Shadow()bool{return c.shadow&&c.alternate==nil}
func main(){
    a,e:=NewOwner(3)
    b,f:=NewOwner(7)
    x,g:=a.Open(true)
    y,h:=b.Open(false)
    r,_:=a.Rebound(true)
    s,_:=b.Addressed(false)
    println(e==nil,f==nil,g==nil,h==nil,x.Healthy(),y.Healthy(),r.Healthy(),s.Healthy())
}
`
    for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-owned-bool-observer\n\ngo 1.26.0\n","main.go":source}{
        if e:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil{t.Fatal("actual checked owner source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual ordinary closed owner source graph",e)}
    entry:=p.Function(p.Entry)
    pkg:=p.SourcePackage(entry.Package)
    named:=func(name string)*types.Named{
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("actual checked nominal",name)}
        n,ok:=obj.Type().(*types.Named)
        if !ok{t.Fatal("actual original nominal",name)}
        return n
    }
    method:=func(owner *types.Named,name string)*types.Func{
        sel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,name)
        if sel==nil{t.Fatal("actual selected original method",name)}
        return sel.Obj().(*types.Func)
    }
    owner,child,mirror:=named("Owner"),named("Child"),named("MirrorOwner")
    constructor:=pkg.Type.Scope().Lookup("NewOwner").(*types.Func)
    factory,observer:=method(owner,"Open"),method(child,"Healthy")
    build:=func(n *types.Named,fn *types.Func,mode string,derived *types.Named)*typedIROwnedLifecycleContract{
        c,e:=typedIROwnedLifecycleContractFor(p,n,fn,mode,derived)
        if e!=nil||c==nil{t.Fatal("actual checked source contract",mode,e)}
        return c
    }
    ac,ad,ao:=build(owner,constructor,"construct_owned",nil),build(owner,factory,"derive_owned_interface",child),
        build(child,observer,"generated_method",nil)
    record:=child.Underlying().(*types.Struct)
    fields:=[]typedIROwnedObserverFieldBinding{
        {Owner:child,Field:record.Field(1),Ordinal:1,Slot:0,Kind:typedIROwnedObserverBoolValue},
        {Owner:child,Field:record.Field(2),Ordinal:2,Slot:1,Kind:typedIROwnedObserverErrorNil},
    }
    methods:=[]*typedIROwnedLifecycleContract{ao}
    observed,e:=typedIROwnedDerivedBoolObserverSource(p,q,ac,ad,ao,methods,fields)
    if e!=nil||observed==nil||observed.program!=p||observed.planner!=q||
        observed.parentField!=record.Field(0)||observed.projections[0]!=fields[0]||observed.projections[1]!=fields[1]||
        observed.construct.ID!=ac.Declaration.ID||observed.derive.ID!=ad.Declaration.ID||observed.method.ID!=ao.Declaration.ID||
        observed.constructorABI!=ac.ABI||observed.deriveABI!=ad.ABI||observed.methodABI!=ao.ABI||
        observed.sites[0].File==0||observed.sites[1].File==0||observed.sites[0]==observed.sites[1]||
        observed.expression!="(observer_snapshot.0 && observer_snapshot.1)"||!observed.needsIndependentLiveOwnerObservation{
        t.Fatal("actual generated neutral field expression and exact source owner receipt",e,observed)
    }
    // The selected ordinary source graph really creates two distinct
    // parents and samples them as the two direct derive receivers.
    // This is source/IR evidence, not actual native owner admission.
    b:=q.familyBindings
    ctorID,deriveID:=b.Graph.byOrigin[constructor][0],b.Graph.byOrigin[factory][0]
    ctorSymbol,deriveSymbol:=b.functions[ctorID],b.functions[deriveID]
    rows:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
    for _,block:=range entry.Blocks[1:]{for at,op:=range block.Instrs{for _,v:=range op.Results{
        if v==0||rows[v].b!=0{t.Fatal("actual unique ordinary source producer")}
        rows[v]=typedIRArchivedOwnerProjectionActualInstr{block.ID,at,op}
    }}}
    parentSlots:=map[IRSymbolID]bool{}
    deriveSlots:=map[IRSymbolID]bool{}
    for _,block:=range entry.Blocks[1:]{for at,op:=range block.Instrs{
        if op.Op==IRCall&&op.Symbol==ctorSymbol&&op.Instance==ctorID{
            if op.Callee!=0||len(op.Results)!=2{t.Fatal("actual direct original parent constructor")}
            v:=op.Results[0]
            uses:=typedIRArchivedOwnerProjectionUses(entry,v)
            if len(uses)!=1||uses[0].kind!="input"||uses[0].b!=block.ID||uses[0].i<=at{t.Fatal("actual distinct constructor result custody")}
            write:=entry.Blocks[uses[0].b].Instrs[uses[0].i]
            if write.Op!=IRStore||len(write.Inputs)!=1||write.Inputs[0]!=v||len(write.Places)!=1{t.Fatal("actual direct owner local store")}
            slot:=entry.Places[write.Places[0]]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol==0||p.Symbols[slot.Symbol].Global||parentSlots[slot.Symbol]||
                !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,slot.Type),types.NewPointer(owner)){t.Fatal("actual two distinct checked private owner slots")}
            parentSlots[slot.Symbol]=true
        }
        if op.Op==IRMethodRef&&op.Symbol==deriveSymbol&&op.Instance==deriveID{
            if !typedIRCheckedMethodInstructionShape(op)||op.Receiver!=IRReceiverPointer||len(op.Inputs)!=1||len(op.Results)!=1{
                t.Fatal("actual original bound derive receiver")
            }
            receiver:=rows[op.Inputs[0]]
            if receiver.b!=block.ID||receiver.i>=at||receiver.op.Op!=IRLoad||len(receiver.op.Places)!=1{
                t.Fatal("actual bound parent source load")
            }
            slot:=entry.Places[receiver.op.Places[0]]
            if slot.Kind!=IRPlaceSymbol||!parentSlots[slot.Symbol]||deriveSlots[slot.Symbol]{t.Fatal("actual independent selected owner receivers")}
            deriveSlots[slot.Symbol]=true
            uses:=typedIRArchivedOwnerProjectionUses(entry,op.Results[0])
            if len(uses)!=1||uses[0].kind!="callee"||uses[0].b!=block.ID||uses[0].i<=at||
                entry.Blocks[uses[0].b].Instrs[uses[0].i].Op!=IRCall{t.Fatal("actual immediate derive invocation")}
        }
    }}
    if len(parentSlots)!=2||len(deriveSlots)!=2{t.Fatal("actual two source owners and two bound derive samples",parentSlots,deriveSlots)}
    check:=func(label string,c,d,o *typedIROwnedLifecycleContract,ms []*typedIROwnedLifecycleContract,fs []typedIROwnedObserverFieldBinding){
        t.Helper()
        if got,e:=typedIROwnedDerivedBoolObserverSource(p,q,c,d,o,ms,fs);got!=nil||e==nil{
            t.Fatal(label,"unproved source owner field binding admitted",got,e)
        }
    }
    // The older object-name capture theorem accepts these legal
    // source initializers; the incoming value receipt must not.
    for _,name:=range []string{"Rebound","Addressed"}{
        bad:=build(owner,method(owner,name),"derive_owned_interface",child)
        got,e:=typedIROwnedLifecycleDirectParentCapture(p,bad)
        if e!=nil||got!=record.Field(0){t.Fatal("actual source still names the original receiver",name,got,e)}
        if observed,e:=typedIROwnedDerivedBoolObserverSource(p,q,ac,bad,ao,methods,fields);
            observed!=nil||e==nil||!strings.Contains(e.Error(),"receiver source use outside exact incoming parent initializers"){
            t.Fatal("actual reassigned/address-taken incoming receiver cannot certify",name,observed,e)
        }
    }
    // A verifier-valid same-type physical load redirect also cannot
    // turn a local nil pointer into the incoming original parent.
    deriveFrame:=p.Function(deriveSymbol)
    if deriveFrame==nil{t.Fatal("actual positive derive frame")}
    var spare IRSymbolID
    for _,id:=range deriveFrame.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()=="spare"{spare=id}}
    if spare==0{t.Fatal("actual same-typed private distractor")}
    var sparePlace IRPlaceID
    for _,place:=range deriveFrame.Places[1:]{if place.Kind==IRPlaceSymbol&&place.Symbol==spare{sparePlace=place.ID;break}}
    var receiverLoad *IRInstr
    for bi:=range deriveFrame.Blocks{for at:=range deriveFrame.Blocks[bi].Instrs{
        op:=&deriveFrame.Blocks[bi].Instrs[at]
        if op.Op==IRLoad&&len(op.Places)==1&&deriveFrame.Places[op.Places[0]].Symbol==deriveFrame.Receiver{
            if receiverLoad!=nil{t.Fatal("actual sole original receiver load")}
            receiverLoad=op
        }
    }}
    if sparePlace==0||receiverLoad==nil{t.Fatal("actual checked incoming and distractor pointer places")}
    saved:=receiverLoad.Places[0];receiverLoad.Places[0]=sparePlace
    if e:=verifyTypedIR(p);e!=nil{receiverLoad.Places[0]=saved;t.Fatal("actual same-type physical mutation must remain verifier-valid",e)}
    badPhysical,badErr:=typedIROwnedDerivedBoolObserverSource(p,q,ac,ad,ao,methods,fields)
    receiverLoad.Places[0]=saved
    if badPhysical!=nil||badErr==nil||!strings.Contains(badErr.Error(),"actual original parent receiver slot provenance"){
        t.Fatal("actual physical substitute parent refused",badPhysical,badErr)
    }
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual restored source frame",e)}
    // Structural ancestry is likewise not a second approved receiver
    // place. This deliberately malformed metadata control makes no
    // verifier-valid claim; restore before the ordinary positive.
    extra:=&deriveFrame.Places[sparePlace]
    savedParent:=extra.Parent;extra.Parent=saved
    badAncestry,ancestryErr:=typedIROwnedDerivedBoolObserverSource(p,q,ac,ad,ao,methods,fields)
    extra.Parent=savedParent
    if badAncestry!=nil||ancestryErr==nil{t.Fatal("alternate physical receiver place ancestry admitted",badAncestry,ancestryErr)}
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual restored source place ancestry",e)}
    wrong:=append([]typedIROwnedObserverFieldBinding(nil),fields...)
    wrong[0].Field=record.Field(3);wrong[0].Ordinal=3
    check("different same-typed bool source field",ac,ad,ao,methods,wrong)
    wrong=append([]typedIROwnedObserverFieldBinding(nil),fields...)
    wrong[1].Field=record.Field(4);wrong[1].Ordinal=4
    check("different same-typed error source field",ac,ad,ao,methods,wrong)
    wrong=append([]typedIROwnedObserverFieldBinding(nil),fields...)
    wrong[0].Owner=mirror
    check("different actual nominal owner",ac,ad,ao,methods,wrong)
    wrong=append([]typedIROwnedObserverFieldBinding(nil),fields...)
    wrong[0].Slot,wrong[1].Slot=wrong[1].Slot,wrong[0].Slot
    check("swapped independent observation bindings",ac,ad,ao,methods,wrong)
    badDerive:=*ad;badDerive.Owner=mirror
    check("wrong original parent contract",ac,&badDerive,ao,methods,fields)
    bad:=*ao;bad.ABI=ad.ABI
    check("different hand or generated ABI label",ac,ad,&bad,methods,fields)
    other:=build(child,method(child,"Shadow"),"generated_method",nil)
    check("different original source method",ac,ad,other,[]*typedIROwnedLifecycleContract{other},fields)
    if again,e:=typedIROwnedDerivedBoolObserverSource(p,q,ac,ad,ao,methods,fields);
        e!=nil||again==nil||again.expression!=observed.expression||!again.needsIndependentLiveOwnerObservation{
        t.Fatal("actual restored source expression, still no owner/runtime admission",again,e)
    }
}
