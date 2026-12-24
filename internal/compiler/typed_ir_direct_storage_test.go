package compiler

import (
    "go/constant"
    "go/types"
    "testing"
)

func TestTypedIRDirectStorageFieldCopyAndAlias(t *testing.T){
    // Actual checked nominal record and direct function. The explicit
    // IR below retains the same checked field ordinals, address-of
    // root, local pointer slot and record value copy.
    pkg,_:=typedIRInterfaceCheck(t,"example/direct_storage",`package direct_storage
type Record struct { Value any; Other any }
func field(x any) any {
 r := Record{Other:"unrelated"}
 p := &r
 p.Value = x
 copied := r
 return copied.Value
}
`)
    obj,_:=pkg.Scope().Lookup("field").(*types.Func);sig,_:=obj.Type().(*types.Signature)
    p:=&IRProgram{Types:make([]IRType,1),Symbols:make([]IRSymbol,7),funcBySymbol:map[IRSymbolID]*IRFunction{}}
    rec:=pkg.Scope().Lookup("Record").Type()
    a:=p.TypeID(types.Universe.Lookup("any").Type());r:=p.TypeID(rec)
    rp:=p.TypeID(types.NewPointer(rec));st:=p.TypeID(sig);str:=p.TypeID(types.Typ[types.String])
    p.Symbols[1]=IRSymbol{ID:1,Object:obj,Kind:IRSymbolFunc,Type:st}
    p.Symbols[2]=IRSymbol{ID:2,Object:sig.Params().At(0),Kind:IRSymbolVar,Type:a}
    p.Symbols[3]=IRSymbol{ID:3,Object:sig.Results().At(0),Kind:IRSymbolVar,Type:a}
    p.Symbols[4]=IRSymbol{ID:4,Kind:IRSymbolVar,Type:r}
    p.Symbols[5]=IRSymbol{ID:5,Kind:IRSymbolVar,Type:rp}
    p.Symbols[6]=IRSymbol{ID:6,Kind:IRSymbolVar,Type:r}
    fn:=&IRFunction{Symbol:1,Instance:1,Signature:st,Entry:1,Params:[]IRSymbolID{2},Results:[]IRSymbolID{3},
        Locals:[]IRSymbolID{4,5,6},Values:make([]IRValue,1),Blocks:make([]IRBlock,2),
        Places:[]IRPlace{{},{ID:1,Kind:IRPlaceSymbol,Symbol:2,Type:a},{ID:2,Kind:IRPlaceSymbol,Symbol:4,Type:r},
            {ID:3,Kind:IRPlaceSymbol,Symbol:5,Type:rp},{ID:4,Kind:IRPlaceSymbol,Symbol:6,Type:r}}}
    x,text,other:=fn.NewValue(a,IRSpan{}),fn.NewValue(str,IRSpan{}),fn.NewValue(a,IRSpan{})
    initial,ptr,alias:=fn.NewValue(r,IRSpan{}),fn.NewValue(rp,IRSpan{}),fn.NewValue(rp,IRSpan{})
    valueCopy,answer:=fn.NewValue(r,IRSpan{}),fn.NewValue(a,IRSpan{})
    deref:=fn.NewPlace(IRPlace{Kind:IRPlaceDeref,Base:alias,Type:r})
    field:=fn.NewPlace(IRPlace{Kind:IRPlaceField,Parent:deref,Field:[]int{0},Type:a})
    copyField:=fn.NewPlace(IRPlace{Kind:IRPlaceField,Parent:4,Field:[]int{0},Type:a})
    fn.Blocks[1]=IRBlock{ID:1,Instrs:[]IRInstr{
        {Op:IRLoad,Places:[]IRPlaceID{1},Results:[]IRValueID{x}},
        {Op:IRConst,Type:str,Constant:constant.MakeString("unrelated"),Results:[]IRValueID{text}},
        {Op:IRBox,Type:a,Inputs:[]IRValueID{text},Results:[]IRValueID{other}},
        {Op:IRComposite,Type:r,CompositeKeys:[][]int{{1}},Inputs:[]IRValueID{other},Results:[]IRValueID{initial}},
        {Op:IRDeclare,Symbol:4,Type:r},
        {Op:IRStore,Places:[]IRPlaceID{2},Inputs:[]IRValueID{initial}},
        {Op:IRAddress,Places:[]IRPlaceID{2},Results:[]IRValueID{ptr}},
        {Op:IRDeclare,Symbol:5,Type:rp},
        {Op:IRStore,Places:[]IRPlaceID{3},Inputs:[]IRValueID{ptr}},
        {Op:IRLoad,Places:[]IRPlaceID{3},Results:[]IRValueID{alias}},
        {Op:IRStore,Places:[]IRPlaceID{field},Inputs:[]IRValueID{x}},
        {Op:IRLoad,Places:[]IRPlaceID{2},Results:[]IRValueID{valueCopy}},
        {Op:IRDeclare,Symbol:6,Type:r},
        {Op:IRStore,Places:[]IRPlaceID{4},Inputs:[]IRValueID{valueCopy}},
        {Op:IRLoad,Places:[]IRPlaceID{copyField},Results:[]IRValueID{answer}},
    },Term:IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{answer}}}
    p.Functions=[]*IRFunction{fn};p.funcBySymbol[1]=fn
    q:=newTypedIRInterfacePlanner(p)
    proof:=prepareTypedIRDirectFamilies(q)
    family:=proof.functions[fn].returns[0]
    // The weak analysis includes zero initialization conservatively,
    // but the other checked field's string is not this field.
    if len(family)!=2||!family[typedIRDirectAtom{kind:directFamilyNil}]||
        !family[typedIRDirectAtom{kind:directFamilyFormal,formal:0}]{
        t.Fatal("actual field projection, pointer alias or record copy lost its family")
    }
    // This second compiler-only provenance input withdraws the private
    // pointer-slot proof (a captured slot); no Go/Rust fault workload.
    fn.CapturedCells=[]IRSymbolID{5}
    q=newTypedIRInterfacePlanner(p);proof=prepareTypedIRDirectFamilies(q)
    family=proof.functions[fn].returns[0]
    if !family[typedIRDirectAtom{kind:directFamilyUnknown}]{t.Fatal("unknown escaped pointer family admitted")}
}
