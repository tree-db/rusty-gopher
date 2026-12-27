package compiler

import (
    "fmt"
    "go/types"
)

// Direct scalar comparable Index/Contains use Go equality, not the
// ordered comparator (NaNs never equal, and signed zeros are equal).
// Plain strings are the existing raw Vec<u8> carrier, not an import
// or provider grant for the strings package.
type typedIRSlicesLinearSearch uint8
const(
    typedIRSlicesLinearIndex typedIRSlicesLinearSearch=iota+1
    typedIRSlicesLinearContains
)
func typedIRSlicesLinearSearchActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("stock slices Index/Contains needs its actual ordinary checked 64-bit command")}
    if err:=s.checkExternalInstance(i);err!=nil{return out,err}
    var mode typedIRSlicesLinearSearch
    var result types.Type
    switch fn.Name(){
    case "Index":mode=typedIRSlicesLinearIndex;result=types.Typ[types.Int]
    case "Contains":mode=typedIRSlicesLinearContains;result=types.Typ[types.Bool]
    default:return out,fmt.Errorf("different actual comparable slices operation")
    }
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=2||sig.Params().Len()!=2||declared.Results().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Params().At(1).Type(),declared.TypeParams().At(1))||
        !types.Identical(declared.TypeParams().At(1).Constraint(),types.Universe.Lookup("comparable").Type())||
        !types.Identical(declared.Results().At(0).Type(),result)||!types.Identical(sig.Results().At(0).Type(),result){
        return out,fmt.Errorf("different exact checked comparable Index/Contains signature")
    }
    sliceType:=sig.Params().At(0).Type()
    slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok||!types.Identical(sig.Params().At(1).Type(),slice.Elem())||!types.Comparable(slice.Elem()){return out,fmt.Errorf("stock Index/Contains requires same actual comparable slice element and value")}
    elem:=slice.Elem()
    basic,ok:=elem.Underlying().(*types.Basic)
    if !ok{return out,fmt.Errorf("stock Index/Contains requires checked scalar comparable values")}
    switch basic.Kind(){
    case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64,types.String:
    case types.Uintptr:
        if p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(elem)!=8{return out,fmt.Errorf("stock Index/Contains requires checked 64-bit numeric uintptr")}
    default:return out,fmt.Errorf("stock Index/Contains requires checked scalar comparable values")
    }
    args:=[]types.Type{sliceType,elem}
    instance:=s.bindings.Graph.Instance(i.Instance)
    if instance==nil||len(instance.Args)!=2{return out,fmt.Errorf("stock Index/Contains lacks two actual type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(instance.Args[j],arg){return out,fmt.Errorf("stock Index/Contains concrete type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("different actual checked Index/Contains instantiation: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,linearSearch:mode,basic:basic.Kind()}
    for j:=range out.params{out.params[j],err=typedIRSlicesExistingType(p,sig.Params().At(j).Type());if err!=nil{return typedIRSlicesSortCall{},err}}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func typedIRSlicesLinearSearchSite(p *IRProgram,f *IRFunction,i IRInstr,c typedIRSlicesSortCall)error{
    if i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
        len(i.Inputs)!=2||len(i.Results)>1{return fmt.Errorf("stock Index/Contains requires an actual direct scalar call")}
    for j,id:=range i.Inputs{
        t,err:=typedIRSlicesValueType(f,id);if err!=nil{return err}
        if !typedIRSlicesSameType(p,t,c.params[j]){return fmt.Errorf("stock Index/Contains actual scalar operand differs")}
    }
    if len(i.Results)==1{
        t,err:=typedIRSlicesValueType(f,i.Results[0]);if err!=nil{return err}
        var want types.Type
        switch c.linearSearch{case typedIRSlicesLinearIndex:want=types.Typ[types.Int];case typedIRSlicesLinearContains:want=types.Typ[types.Bool]
        default:return fmt.Errorf("different actual linear search operation")}
        if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil||!types.Identical(p.Types[t].Go,want){return fmt.Errorf("different actual linear search result")}
    }
    return nil
}
func typedIRSlicesLinearSearchExpr(c typedIRSlicesSortCall,args []string)(string,error){
    if len(args)!=2{return "",fmt.Errorf("different actual Index/Contains arguments")}
    tail:="_g_linear_result"
    switch c.linearSearch{
    case typedIRSlicesLinearIndex:
    case typedIRSlicesLinearContains:tail+=" >= 0"
    default:return "",fmt.Errorf("different actual linear search operation")
    }
    // Sample the Go slice descriptor and target once. Nil and empty
    // both have zero length; never probe beyond the current view.
    // Native Rust scalar equality agrees with Go (including float
    // NaNs/zero), and Vec<u8> equality compares raw string bytes.
    // No whole backing copy or comparator is introduced.
    return "{ let _g_linear_slice = "+args[0]+"; let _g_linear_target = "+args[1]+"; let _g_linear_n = _g_linear_slice.len(); let mut _g_linear_i: i64 = 0; let mut _g_linear_result: i64 = -1; while _g_linear_i < _g_linear_n { if _g_linear_slice.get(_g_linear_i) == _g_linear_target { _g_linear_result = _g_linear_i; break; } _g_linear_i += 1; } "+tail+" }",nil
}
