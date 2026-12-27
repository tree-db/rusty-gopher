package compiler

import (
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Distinct ordinary source-only class-custody controls. The candidate
// class selection itself is still an observation of checked source,
// never actual native owner admission.
func TestTypedIRProjectedImmutableClassSourceCustody(t *testing.T){
    root:=t.TempDir()
    const source=`package main
type Failure uint8
func (Failure) Error() string{return "locked"}
type Public interface { Value() int }
type Wide interface { Public; Extra() int }
type Core struct { base int; flipped,other bool }
type Normal struct { core *Core; a,b int }
type Opposite struct { b int; core *Core; a int }
func (x *Normal) Value() int{return x.core.base+x.a+x.b}
func (x *Normal) Extra() int{return x.a}
func (x *Opposite) Value() int{return x.core.base-x.a-x.b}
func (x *Opposite) Extra() int{return x.b}
func (c *Core) Create(a,b int) Wide {
    if c.flipped{return &Opposite{b:b,core:c,a:a}}
    return &Normal{core:c,a:a,b:b}
}
type Root struct { locked bool; core *Core }
func NewRoot(base int,flip,other bool) *Root {
    return &Root{core:&Core{base:base,flipped:flip,other:other}}
}
func (r *Root) Open(a,b int)(Public,error){
    if r==nil||r.locked{return nil,Failure(6)}
    return r.core.Create(a,b),nil
}
func main(){
    left,right:=NewRoot(11,false,true),NewRoot(31,true,false)
    a,e:=left.Open(2,3)
    println(a!=nil,e==nil,a.Value())
    b,e:=right.Open(4,5)
    println(b!=nil,e==nil,b.Value())
    left.locked=true
    a,e=left.Open(7,8)
    println(a==nil,e!=nil)
    var absent *Root
    b,e=absent.Open(9,10)
    println(b==nil,e!=nil)
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/projected-class-custody\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil{t.Fatal("actual ordinary class source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual neutral source graph",e)}
    entry:=p.Function(p.Entry)
    pkg:=p.SourcePackage(entry.Package)
    named:=func(name string)*types.Named{
        t.Helper()
        obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok{t.Fatal("actual source nominal",name)}
        n,ok:=obj.Type().(*types.Named)
        if !ok{t.Fatal("actual checked named object",name)}
        return n
    }
    method:=func(n *types.Named,name string)*types.Func{
        t.Helper()
        s:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,name)
        if s==nil{t.Fatal("actual checked method",name)}
        return s.Obj().(*types.Func)
    }
    owner,child,normal,opposite,failure:=named("Root"),named("Core"),named("Normal"),named("Opposite"),named("Failure")
    or,cr:=owner.Underlying().(*types.Struct),child.Underlying().(*types.Struct)
    constructor:=pkg.Type.Scope().Lookup("NewRoot").(*types.Func)
    params:=constructor.Type().(*types.Signature).Params()
    formal:=params.At(1)
    spec:=typedIRProjectedInterfaceSourceSpec{Wrapper:method(owner,"Open"),Factory:method(child,"Create"),Constructor:constructor,
        Projection:or.Field(1),Closed:or.Field(0),AlternateFlag:cr.Field(1),Selected:normal,Alternate:opposite,
        ErrorType:failure,ErrorValue:constant.MakeInt64(6)}
    proof,e:=typedIRProjectedClassSourceFor(p,q,spec,formal)
    if e!=nil||proof==nil||proof.projection==nil||proof.discriminator!=cr.Field(1)||proof.constructorFormal!=formal||
        proof.selected!=normal||proof.selectedWhen||!proof.needsIndependentLiveOwnerAdmission||
        proof.initializer.File==0||proof.guard.File==0{t.Fatal("actual immutable original source class receipt",e,proof)}
    if r,e:=typedIRProjectedClassSourceFor(p,q,spec,params.At(2));r!=nil||e==nil||!strings.Contains(e.Error(),"initializer samples original formal"){
        t.Fatal("different actual same-typed constructor formal must not certify",r,e)
    }
    wrong:=spec;wrong.AlternateFlag=cr.Field(2)
    if r,e:=typedIRProjectedClassSourceFor(p,q,wrong,formal);r!=nil||e==nil{t.Fatal("other actual same-typed non-discriminator field must not certify",r,e)}
    b:=q.familyBindings
    ctor:=p.Function(b.functions[b.Graph.byOrigin[constructor][0]])
    if ctor==nil{t.Fatal("actual constructor frame")}
    // An anonymous signature row is not a physical owner slot.
    if len(ctor.Results)!=1||p.Symbols[ctor.Results[0]].Object!=constructor.Type().(*types.Signature).Results().At(0)||
        p.Symbols[ctor.Results[0]].Name!=""{t.Fatal("actual original anonymous ctor result row")}
    savedLocals:=ctor.Locals
    ctor.Locals=append(append([]IRSymbolID(nil),savedLocals...),ctor.Results[0])
    badResult,badResultErr:=typedIRProjectedClassSourceFor(p,q,spec,formal)
    ctor.Locals=savedLocals
    if badResult!=nil||badResultErr==nil{t.Fatal("constructor signature row cannot also name physical storage",badResult,badResultErr)}
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("restored actual anonymous ctor result metadata",e)}
    checkMutation:=func(label,want string,mutate func()func()){
        t.Helper()
        undo:=mutate();defer undo()
        if e:=verifyTypedIR(p);e!=nil{t.Fatal(label,"must remain ordinary verifier-valid",e)}
        if r,e:=typedIRProjectedClassSourceFor(p,q,spec,formal);r!=nil||e==nil||!strings.Contains(e.Error(),want){
            t.Fatal(label,"actual structurally valid mutation must refuse",r,e)
        }
    }
    // The checked constructor argument, corresponding source local
    // assignment, and original wrapper receiver must remain one
    // independently authenticated chain even when types coincide.
    var calls []*IRInstr
    var stores []*IRInstr
    for bi:=range entry.Blocks{for at:=range entry.Blocks[bi].Instrs{
        op:=&entry.Blocks[bi].Instrs[at]
        if op.Op==IRCall&&op.Symbol==ctor.Symbol&&op.Instance==ctor.Instance{
            calls=append(calls,op)
        }
    }}
    if len(calls)!=2||len(calls[0].Inputs)!=3||len(calls[1].Inputs)!=3||
        len(calls[0].Results)!=1||len(calls[1].Results)!=1{t.Fatal("actual two source constructor sites")}
    for _,call:=range calls{
        var found *IRInstr
        for bi:=range entry.Blocks{for at:=range entry.Blocks[bi].Instrs{
            op:=&entry.Blocks[bi].Instrs[at]
            if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&op.Inputs[0]==call.Results[0]{
                if found!=nil{t.Fatal("duplicate actual constructor destination")}
                found=op
            }
        }}
        if found==nil{t.Fatal("missing actual constructor destination")}
        stores=append(stores,found)
    }
    if stores[0].Places[0]==stores[1].Places[0]{t.Fatal("actual distinct source owner destination slots")}
    checkMutation("swap actual constructor boolean operands","original checked constructor discriminator operand",func()func(){
        op:=calls[0];op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]
        return func(){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]}
    })
    checkMutation("swap actual owner constructor store destinations","source owner initialization destination",func()func(){
        stores[0].Places[0],stores[1].Places[0]=stores[1].Places[0],stores[0].Places[0]
        return func(){stores[0].Places[0],stores[1].Places[0]=stores[1].Places[0],stores[0].Places[0]}
    })
    checkMutation("redirect actual bound wrapper receiver","unproved related aggregate/callable value",func()func(){
        var sample *IRInstr
        for bi:=range entry.Blocks{for at:=range entry.Blocks[bi].Instrs{
            op:=&entry.Blocks[bi].Instrs[at]
            if op.Op!=IRMethodRef||op.Instance!=b.Graph.byOrigin[spec.Wrapper][0]||len(op.Inputs)!=1{continue}
            for bj:=range entry.Blocks{for j:=range entry.Blocks[bj].Instrs{
                load:=&entry.Blocks[bj].Instrs[j]
                if load.Op==IRLoad&&len(load.Places)==1&&len(load.Results)==1&&load.Results[0]==op.Inputs[0]&&
                    entry.Places[load.Places[0]].Symbol==entry.Places[stores[0].Places[0]].Symbol{
                    if sample==nil{sample=load}
                }
            }}
        }}
        if sample==nil{t.Fatal("actual bound receiver of first original owner")}
        saved:=sample.Places[0];sample.Places[0]=stores[1].Places[0]
        return func(){sample.Places[0]=saved}
    })
    checkMutation("wrong immutable class initializer","class sample and fresh child",func()func(){
        for bi:=range ctor.Blocks{for j:=range ctor.Blocks[bi].Instrs{
            op:=&ctor.Blocks[bi].Instrs[j]
            if op.Op!=IRComposite||len(op.Results)!=1||len(op.Inputs)!=3||len(op.CompositeKeys)!=3||
                !types.Identical(p.Types[ctor.Values[op.Results[0]].Type].Go,types.NewPointer(child)){continue}
            flag,other:=-1,-1
            for k,key:=range op.CompositeKeys{if len(key)==1{switch key[0]{case 1:flag=k;case 2:other=k}}}
            if flag<0||other<0{t.Fatal("actual class initializer positions")}
            op.Inputs[flag],op.Inputs[other]=op.Inputs[other],op.Inputs[flag]
            return func(){op.Inputs[flag],op.Inputs[other]=op.Inputs[other],op.Inputs[flag]}
        }}
        t.Fatal("actual fresh child composite missing");return func(){}
    })
    checkMutation("whole child record store","candidate method physical effect",func()func(){
        var f *IRFunction
        want:=method(normal,"Value")
        for _,id:=range proof.projection.Selected.AdapterSymbols{
            candidate:=p.Function(id)
            if candidate==nil{t.Fatal("actual selected adapter frame")}
            inst:=b.Graph.Instance(candidate.Instance)
            if inst!=nil&&inst.Origin==want{
                if f!=nil{t.Fatal("duplicate actual selected Value adapter")}
                f=candidate
            }
        }
        if f==nil{t.Fatal("actual selected concrete Value source adapter")}
        var target IRPlaceID
        for _,place:=range f.Places[1:]{if place.Kind==IRPlaceDeref&&types.Identical(p.Types[place.Type].Go,child){target=place.ID;break}}
        if target==0{t.Fatal("actual child record dereference")}
        oldValues,oldInstructions:=f.Values,f.Blocks[f.Entry].Instrs
        f.Values=append([]IRValue(nil),oldValues...)
        span:=f.Blocks[f.Entry].Term.Span
        typ:=f.Places[target].Type
        value:=f.NewValue(typ,span)
        f.Blocks[f.Entry].Instrs=append(append([]IRInstr(nil),oldInstructions...),
            IRInstr{Op:IRZero,Span:span,Type:typ,Results:[]IRValueID{value}},
            IRInstr{Op:IRStore,Span:span,Inputs:[]IRValueID{value},Places:[]IRPlaceID{target}})
        return func(){f.Values=oldValues;f.Blocks[f.Entry].Instrs=oldInstructions}
    })
    checkMutation("retained owner alias write","entry-owner pointer alias/store",func()func(){
        var left,right IRSymbolID
        for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{
            switch obj.Name(){case "left":left=id;case "right":right=id}
        }}
        if left==0||right==0||left==right{t.Fatal("actual distinct entry owner slots")}
        var rightPlace IRPlaceID
        for _,place:=range entry.Places[1:]{if place.Kind==IRPlaceSymbol&&place.Symbol==right{rightPlace=place.ID;break}}
        if rightPlace==0{t.Fatal("actual right owner slot")}
        for bi:=range entry.Blocks{for at,op:=range entry.Blocks[bi].Instrs{
            if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1{continue}
            place:=entry.Places[op.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=left{continue}
            old:=entry.Blocks[bi].Instrs
            next:=append(append([]IRInstr(nil),old[:at+1]...),IRInstr{Op:IRStore,Span:op.Span,Inputs:[]IRValueID{op.Results[0]},Places:[]IRPlaceID{rightPlace}})
            entry.Blocks[bi].Instrs=append(next,old[at+1:]...)
            return func(){entry.Blocks[bi].Instrs=old}
        }}
        t.Fatal("actual original owner sample");return func(){}
    })
    // The actual ordinary immediate bound callable is eligible, not an
    // unproved altered carrier. This malformed metadata control does
    // not assert that the changed representation is verifier-valid.
    var bound *IRInstr
    for bi:=range entry.Blocks{for at:=range entry.Blocks[bi].Instrs{
        op:=&entry.Blocks[bi].Instrs[at]
        if op.Op==IRMethodRef&&op.Receiver==IRReceiverPointer&&op.Instance==b.Graph.byOrigin[spec.Wrapper][0]{
            bound=op;break
        }
    };if bound!=nil{break}}
    if bound==nil{t.Fatal("actual ordinary bound original wrapper method")}
    savedReceiver:=bound.Receiver
    bound.Receiver=IRReceiverCopy
    bad,badErr:=typedIRProjectedClassSourceFor(p,q,spec,formal)
    bound.Receiver=savedReceiver
    if bad!=nil||badErr==nil{t.Fatal("unproved altered bound receiver metadata admitted",bad,badErr)}
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("restored ordinary receiver",e)}

    if r,e:=typedIRProjectedClassSourceFor(p,q,spec,formal);e!=nil||r==nil||!r.needsIndependentLiveOwnerAdmission{
        t.Fatal("restored actual immutable source proof, still no runtime admission",e,r)
    }
}
