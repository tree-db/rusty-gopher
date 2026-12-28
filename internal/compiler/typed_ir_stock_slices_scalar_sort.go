package compiler

import (
    "fmt"
    "go/types"
)

// Direct scalar Sort preserves the actual sampled slice view. For
// integers and raw byte strings, equal values have identical observable
// value bits/bytes; unlike float NaNs and signed zeros they do not
// require reproducing the stock unstable algorithm's equal-key order.
// The stock startup/source owner is unchanged.
func typedIRSlicesScalarSortActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("stock Sort requires its actual ordinary checked 64-bit command")}
    return typedIRSlicesScalarSortCheckedInstance(p,s.bindings,i,fn)
}

// Shared exact checked instance only. Ordinary provider ownership and
// startup remain with the strict wrapper; a discrete private renderer
// must authenticate its own selected stock source and physical site.
func typedIRSlicesScalarSortCheckedInstance(p *IRProgram,bindings *typedIRInstanceBindings,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    if p==nil||bindings==nil||bindings.Program!=p||bindings.Graph==nil||fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||fn.Name()!="Sort"||
       fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn||
       p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{return out,fmt.Errorf("missing exact canonical checked Sort instance")}
    row:=p.Symbols[i.Symbol]
    if row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("missing exact checked Sort callable type")}
    if err:=checkTypedIRStockExternalInstance(p,bindings,i);err!=nil{return out,err}
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=1||sig.Params().Len()!=1||declared.Results().Len()!=0||sig.Results().Len()!=0||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0)){return out,fmt.Errorf("different actual exact direct Sort callable")}
    ordered,ok:=types.Unalias(declared.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||
        ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){
        return out,fmt.Errorf("different actual Sort cmp.Ordered constraint")
    }
    sliceType:=sig.Params().At(0).Type()
    slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok{return out,fmt.Errorf("stock Sort requires its actual checked slice descriptor")}
    elem:=slice.Elem()
    basic,ok:=elem.Underlying().(*types.Basic)
    if !ok{return out,fmt.Errorf("stock Sort currently requires exact ordered integer or raw-byte string scalars")}
    switch basic.Kind(){
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.String:
    case types.Uintptr:
        if p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(elem)!=8{return out,fmt.Errorf("stock Sort requires checked 64-bit numeric uintptr")}
    default:return out,fmt.Errorf("stock Sort currently requires exact ordered integer or raw-byte string scalars (not float unstable equal-key identity)")
    }
    args:=[]types.Type{sliceType,elem}
    instance:=bindings.Graph.Instance(i.Instance)
    if instance==nil||len(instance.Args)!=2{return out,fmt.Errorf("stock Sort lacks two actual concrete type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(instance.Args[j],arg){return out,fmt.Errorf("stock Sort actual type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("different concrete Sort instantiation: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,scalarSort:true,basic:basic.Kind()}
    out.params[0],err=typedIRSlicesExistingType(p,sliceType)
    if err!=nil{return typedIRSlicesSortCall{},err}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func typedIRSlicesScalarSortSite(p *IRProgram,f *IRFunction,i IRInstr,c typedIRSlicesSortCall)error{
    if i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
        len(i.Inputs)!=1||len(i.Results)!=0{return fmt.Errorf("stock Sort requires an actual direct scalar void call")}
    t,err:=typedIRSlicesValueType(f,i.Inputs[0])
    if err!=nil{return err}
    if !typedIRSlicesSameType(p,t,c.params[0]){return fmt.Errorf("stock Sort actual descriptor differs from checked formal")}
    return nil
}

func typedIRSlicesScalarSortExpr(args []string)(string,error){
    if len(args)!=1{return "",fmt.Errorf("different actual direct Sort argument")}
    // A natural Rust unstable sort over sampled scalar values. This
    // intentionally uses O(n) scratch/value copies; it does not replace
    // the Go slice owner or claim allocation-free/performance behavior.
    // The writeback is through the identical sampled view, so external
    // aliases see the final sorted values and outside-view slots are
    // untouched. No callback or concurrent-intermediate visibility
    // semantics are supplied by this mapping.
    return "{ let _g_scalar_sort_view = "+args[0]+"; let _g_scalar_sort_n = _g_scalar_sort_view.len(); let mut _g_scalar_sort_values = ::std::vec::Vec::new(); let mut _g_scalar_sort_i: i64 = 0; while _g_scalar_sort_i < _g_scalar_sort_n { _g_scalar_sort_values.push(_g_scalar_sort_view.get(_g_scalar_sort_i)); _g_scalar_sort_i += 1; } _g_scalar_sort_values.sort_unstable(); _g_scalar_sort_i = 0; for _g_scalar_sort_value in _g_scalar_sort_values { _g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value); _g_scalar_sort_i += 1; } }",nil
}
