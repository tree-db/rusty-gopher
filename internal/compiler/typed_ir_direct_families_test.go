package compiler

import (
    "go/types"
    "testing"
)

// The checked Go signature has two actual result ordinals, only the
// second an interface. The direct proof substitutes the sampled caller
// argument, not the result count, a different caller or a guessed type.
func TestTypedIRDirectFamilyReturnOrdinalAndFormal(t *testing.T){
    pkg,_:=typedIRInterfaceCheck(t,"example/direct_family",`package direct_family
func relay(x any) (int,any) { return 0,x }
`)
    obj,_:=pkg.Scope().Lookup("relay").(*types.Func)
    sig,_:=obj.Type().(*types.Signature)
    p:=&IRProgram{Types:make([]IRType,1),Symbols:make([]IRSymbol,5),funcBySymbol:map[IRSymbolID]*IRFunction{}}
    any:=types.Universe.Lookup("any").Type()
    a,n,st:=p.TypeID(any),p.TypeID(types.Typ[types.Int]),p.TypeID(sig)
    p.Symbols[1]=IRSymbol{ID:1,Object:obj,Type:st,Kind:IRSymbolFunc}
    p.Symbols[2]=IRSymbol{ID:2,Object:sig.Params().At(0),Type:a,Kind:IRSymbolVar}
    p.Symbols[3]=IRSymbol{ID:3,Object:sig.Results().At(0),Type:n,Kind:IRSymbolVar}
    p.Symbols[4]=IRSymbol{ID:4,Object:sig.Results().At(1),Type:a,Kind:IRSymbolVar}
    fn:=&IRFunction{Symbol:1,Instance:1,Signature:st,Entry:1,Params:[]IRSymbolID{2},Results:[]IRSymbolID{3,4},
        Values:make([]IRValue,1),Places:[]IRPlace{{},{ID:1,Kind:IRPlaceSymbol,Symbol:2,Type:a}},Blocks:make([]IRBlock,2)}
    x,num:=fn.NewValue(a,IRSpan{}),fn.NewValue(n,IRSpan{})
    fn.Blocks[1]=IRBlock{ID:1,Instrs:[]IRInstr{
        {Op:IRLoad,Places:[]IRPlaceID{1},Results:[]IRValueID{x}},
        {Op:IRZero,Type:n,Results:[]IRValueID{num}},
    },Term:IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{num,x}}}
    p.Functions=[]*IRFunction{fn};p.funcBySymbol[1]=fn
    f:=&IRFunction{Values:make([]IRValue,1),Blocks:make([]IRBlock,2)}
    value,box:=f.NewValue(n,IRSpan{}),f.NewValue(a,IRSpan{})
    r0,r1:=f.NewValue(n,IRSpan{}),f.NewValue(a,IRSpan{})
    slice:=p.TypeID(types.NewSlice(any));pack:=f.NewValue(slice,IRSpan{})
    call:=IRInstr{Op:IRCall,Symbol:1,Instance:1,Type:st,Inputs:[]IRValueID{box},Results:[]IRValueID{r0,r1}}
    print:=IRInstr{Op:IRCall,Inputs:[]IRValueID{pack}}
    f.Blocks[1]=IRBlock{ID:1,Instrs:[]IRInstr{
        {Op:IRZero,Type:n,Results:[]IRValueID{value}},
        {Op:IRBox,Type:a,Inputs:[]IRValueID{value},Results:[]IRValueID{box}},
        call,
        {Op:IRComposite,Type:slice,Inputs:[]IRValueID{r1},Results:[]IRValueID{pack},Index:1,CompositeKeys:[][]int{{0}}},
        print,
    }}
    q:=newTypedIRInterfacePlanner(p)
    if err:=q.proveNativeFmtDomain(f,print,&typedIRStdCallPlan{kind:typedIRStdPrintln});err!=nil{t.Fatal("ordinary direct returned formal family refused",err)}
    summary:=q.directFamilies.functions[fn].returns
    if len(summary)!=2||len(summary[0])!=0||len(summary[1])!=1||!summary[1][typedIRDirectAtom{kind:directFamilyFormal,formal:0}]{
        t.Fatal("actual direct return ordinal/formal identity changed")
    }
    // An escaped mutable slot is not a proven formal source. This is a
    // separate compiler proof input, never an executed fault program.
    fn.CapturedCells=[]IRSymbolID{2}
    q=newTypedIRInterfacePlanner(p)
    if err:=q.proveNativeFmtDomain(f,print,&typedIRStdCallPlan{kind:typedIRStdPrintln});err==nil{t.Fatal("unproved escaped formal granted a formatter family")}
}

func TestTypedIRDirectFamilyRetainsTypedNilDynamicType(t *testing.T){
    pkg,_:=typedIRInterfaceCheck(t,"example/direct_typed_nil",`package direct_typed_nil
type Item int
func value() any { var p *Item; return p }
`)
    obj,_:=pkg.Scope().Lookup("value").(*types.Func);sig,_:=obj.Type().(*types.Signature)
    p:=&IRProgram{Types:make([]IRType,1),Symbols:make([]IRSymbol,3),funcBySymbol:map[IRSymbolID]*IRFunction{}}
    a:=p.TypeID(types.Universe.Lookup("any").Type());st:=p.TypeID(sig)
    ptr:=p.TypeID(types.NewPointer(pkg.Scope().Lookup("Item").Type()))
    p.Symbols[1]=IRSymbol{ID:1,Object:obj,Kind:IRSymbolFunc,Type:st}
    p.Symbols[2]=IRSymbol{ID:2,Object:sig.Results().At(0),Kind:IRSymbolVar,Type:a}
    fn:=&IRFunction{Symbol:1,Instance:1,Signature:st,Entry:1,Results:[]IRSymbolID{2},
        Values:make([]IRValue,1),Blocks:make([]IRBlock,2)}
    v,b:=fn.NewValue(ptr,IRSpan{}),fn.NewValue(a,IRSpan{})
    fn.Blocks[1]=IRBlock{ID:1,Instrs:[]IRInstr{
        {Op:IRZero,Type:ptr,Results:[]IRValueID{v}},
        {Op:IRBox,Type:a,Inputs:[]IRValueID{v},Results:[]IRValueID{b}},
    },Term:IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{b}}}
    p.Functions=[]*IRFunction{fn};p.funcBySymbol[1]=fn
    q:=newTypedIRInterfacePlanner(p)
    proof:=prepareTypedIRDirectFamilies(q)
    family:=proof.functions[fn].returns[0]
    if len(family)!=1||!family[typedIRDirectAtom{kind:directFamilyConcrete,typ:ptr}]||family[typedIRDirectAtom{kind:directFamilyNil}]{
        t.Fatal("boxed typed nil lost its concrete dynamic type")
    }
}
