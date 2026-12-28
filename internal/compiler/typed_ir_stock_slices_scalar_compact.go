package compiler

import (
    "fmt"
    "go/types"
)

// Direct scalar Compact uses the original sampled view, preserving
// adjacent Go equality and exact scalar zero of the obsolete tail.
// No backing allocation/growth or callback is introduced by this mapping.
func typedIRSlicesScalarCompactActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("stock Compact requires its actual ordinary checked 64-bit command")}
    return typedIRSlicesScalarCompactCheckedInstance(p,s.bindings,i,fn)
}

// Shared exact checked instance only. Ordinary provider ownership and
// startup remain with the strict wrapper; a discrete private renderer
// must authenticate its own selected stock source and physical site.
func typedIRSlicesScalarCompactCheckedInstance(p *IRProgram,bindings *typedIRInstanceBindings,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    if p==nil||bindings==nil||bindings.Program!=p||bindings.Graph==nil||fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||fn.Name()!="Compact"||
       fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn||
       p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{return out,fmt.Errorf("missing exact canonical checked Compact instance")}
    row:=p.Symbols[i.Symbol]
    if row.Type==0||int(row.Type)>=len(p.Types){return out,fmt.Errorf("missing exact checked Compact callable type")}
    if err:=checkTypedIRStockExternalInstance(p,bindings,i);err!=nil{return out,err}
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=1||sig.Params().Len()!=1||declared.Results().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Results().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(sig.Results().At(0).Type(),sig.Params().At(0).Type()){return out,fmt.Errorf("different actual exact direct Compact callable")}
    if !types.Identical(declared.TypeParams().At(1).Constraint(),types.Universe.Lookup("comparable").Type()){
        return out,fmt.Errorf("different actual Compact comparable constraint")
    }
    sliceType:=sig.Params().At(0).Type()
    slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok||!types.Comparable(slice.Elem()){return out,fmt.Errorf("stock Compact requires its actual checked comparable slice descriptor")}
    elem:=slice.Elem()
    basic,ok:=elem.Underlying().(*types.Basic)
    if !ok{return out,fmt.Errorf("stock Compact currently requires exact checked scalar comparable values")}
    switch basic.Kind(){
    case types.Bool,types.Float32,types.Float64,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.String:
    case types.Uintptr:
        if p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(elem)!=8{return out,fmt.Errorf("stock Compact requires checked 64-bit numeric uintptr")}
    default:return out,fmt.Errorf("stock Compact currently requires exact checked scalar comparable values")
    }
    args:=[]types.Type{sliceType,elem}
    instance:=bindings.Graph.Instance(i.Instance)
    if instance==nil||len(instance.Args)!=2{return out,fmt.Errorf("stock Compact lacks two actual concrete type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(instance.Args[j],arg){return out,fmt.Errorf("stock Compact actual type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("different concrete Compact instantiation: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,scalarCompact:true,basic:basic.Kind()}
    out.params[0],err=typedIRSlicesExistingType(p,sliceType)
    if err!=nil{return typedIRSlicesSortCall{},err}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func typedIRSlicesScalarCompactSite(p *IRProgram,f *IRFunction,i IRInstr,c typedIRSlicesSortCall)error{
    if i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
        len(i.Inputs)!=1||len(i.Results)>1{return fmt.Errorf("stock Compact requires an actual direct scalar descriptor call")}
    t,err:=typedIRSlicesValueType(f,i.Inputs[0])
    if err!=nil{return err}
    if !typedIRSlicesSameType(p,t,c.params[0]){return fmt.Errorf("stock Compact actual descriptor differs from checked formal")}
    if len(i.Results)==1{
        rt,err:=typedIRSlicesValueType(f,i.Results[0]);if err!=nil{return err}
        if !typedIRSlicesSameType(p,rt,c.params[0]){return fmt.Errorf("stock Compact result differs from actual checked descriptor")}
    }
    return nil
}

func typedIRSlicesScalarCompactExpr(c typedIRSlicesSortCall,args []string)(string,error){
    if len(args)!=1{return "",fmt.Errorf("different actual direct Compact argument")}
    zero:="0"
    switch c.basic{
    case types.Bool:zero="false"
    case types.Float32,types.Float64:zero="0.0"
    case types.String:zero="::std::vec::Vec::new()"
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
    default:return "",fmt.Errorf("different actual Compact zero scalar")
    }
    // The first duplicate at kept starts the stock source's remainder
    // scan. Each following pair is from the original adjacent positions,
    // not from the kept value. A survivor writes strictly before read;
    // subsequent pair reads therefore still see the original neighbors.
    // Clear just the original live suffix; view preserves remaining cap.
    // Short/no-duplicate returns the sampled original descriptor.
    return "{ let _g_compact_view = "+args[0]+"; let _g_compact_n = _g_compact_view.len(); let mut _g_compact_kept: i64 = 1; if _g_compact_n < 2 { _g_compact_view } else { while _g_compact_kept < _g_compact_n { if _g_compact_view.get(_g_compact_kept) == _g_compact_view.get(_g_compact_kept - 1) { break; } _g_compact_kept += 1; } if _g_compact_kept == _g_compact_n { _g_compact_view } else { let mut _g_compact_read = _g_compact_kept + 1; while _g_compact_read < _g_compact_n { let _g_compact_value = _g_compact_view.get(_g_compact_read); if _g_compact_value != _g_compact_view.get(_g_compact_read - 1) { _g_compact_view.set(_g_compact_kept, _g_compact_value); _g_compact_kept += 1; } _g_compact_read += 1; } let mut _g_compact_clear = _g_compact_kept; while _g_compact_clear < _g_compact_n { _g_compact_view.set(_g_compact_clear, "+zero+"); _g_compact_clear += 1; } _g_compact_view.view(None, Some(_g_compact_kept), None) } } }",nil
}
