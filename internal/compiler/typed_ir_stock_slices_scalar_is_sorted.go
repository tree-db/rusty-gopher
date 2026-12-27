package compiler

import (
    "fmt"
    "go/types"
)

// Direct scalar IsSorted samples one checked descriptor and reuses
// the same authenticated ordered comparator as BinarySearch/cmp.
func typedIRSlicesScalarIsSortedActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("stock IsSorted requires its actual ordinary checked 64-bit command")}
    if err:=s.checkExternalInstance(i);err!=nil{return out,err}
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=1||sig.Params().Len()!=1||declared.Results().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Results().At(0).Type(),types.Typ[types.Bool])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return out,fmt.Errorf("different actual exact direct IsSorted callable")}
    ordered,ok:=types.Unalias(declared.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||ordered.Obj()==nil||ordered.Obj().Pkg()==nil||ordered.Obj().Pkg().Path()!="cmp"||ordered.Obj().Name()!="Ordered"||
        ordered.Obj().Pkg().Scope().Lookup("Ordered")!=ordered.Obj(){
        return out,fmt.Errorf("different actual IsSorted cmp.Ordered constraint")
    }
    sliceType:=sig.Params().At(0).Type()
    slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok{return out,fmt.Errorf("stock IsSorted requires its actual checked slice descriptor")}
    elem:=slice.Elem()
    basic,ok:=elem.Underlying().(*types.Basic)
    if !ok{return out,fmt.Errorf("stock IsSorted currently requires exact checked ordered scalars")}
    switch basic.Kind(){
    case types.Float32,types.Float64,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.String:
    case types.Uintptr:
        if p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(elem)!=8{return out,fmt.Errorf("stock IsSorted requires checked 64-bit numeric uintptr")}
    default:return out,fmt.Errorf("stock IsSorted currently requires exact checked ordered scalars")
    }
    args:=[]types.Type{sliceType,elem}
    instance:=s.bindings.Graph.Instance(i.Instance)
    if instance==nil||len(instance.Args)!=2{return out,fmt.Errorf("stock IsSorted lacks two actual concrete type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(instance.Args[j],arg){return out,fmt.Errorf("stock IsSorted actual type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("different concrete IsSorted instantiation: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,scalarIsSorted:true,basic:basic.Kind()}
    out.params[0],err=typedIRSlicesExistingType(p,sliceType)
    if err!=nil{return typedIRSlicesSortCall{},err}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func typedIRSlicesScalarIsSortedSite(p *IRProgram,f *IRFunction,i IRInstr,c typedIRSlicesSortCall)error{
    if i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
        len(i.Inputs)!=1||len(i.Results)>1{return fmt.Errorf("stock IsSorted requires an actual direct scalar bool call")}
    t,err:=typedIRSlicesValueType(f,i.Inputs[0])
    if err!=nil{return err}
    if !typedIRSlicesSameType(p,t,c.params[0]){return fmt.Errorf("stock IsSorted actual descriptor differs from checked formal")}
    if len(i.Results)==1{
        rt,err:=typedIRSlicesValueType(f,i.Results[0]);if err!=nil{return err}
        if rt==0||int(rt)>=len(p.Types)||p.Types[rt].Go==nil||!types.Identical(p.Types[rt].Go,types.Typ[types.Bool]){return fmt.Errorf("stock IsSorted result differs from checked bool")}
    }
    return nil
}

func typedIRSlicesScalarIsSortedExpr(c typedIRSlicesSortCall,args []string)(string,error){
    if len(args)!=1{return "",fmt.Errorf("different actual direct IsSorted argument")}
    // Exact stock reverse adjacent scan. len is a checked signed i64
    // nonnegative value; len-1 is valid even when the descriptor is
    // empty, and no read occurs unless index>0. Reuse actual cmp.Less
    // semantics (NaN first, both NaNs and signed zeros equal).
    less,err:=typedIRNativeOrderedCompareExpr(c.basic,"_g_sorted_view.get(_g_sorted_i)","_g_sorted_view.get(_g_sorted_i - 1)",true)
    if err!=nil{return "",err}
    return "{ let _g_sorted_view = "+args[0]+"; let mut _g_sorted_i = _g_sorted_view.len() - 1; let mut _g_sorted_result = true; while _g_sorted_i > 0 { if "+less+" { _g_sorted_result = false; break; } _g_sorted_i -= 1; } _g_sorted_result }",nil
}
