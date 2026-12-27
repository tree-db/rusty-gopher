package compiler

import (
    "fmt"
    "go/types"
)

// A bounded ordinary nonnil callback receipt for direct BinarySearchFunc
// calls. This is not a general function-value or fault-behavior grant.
// The already checked ordinary callable runtime is reused only for an
// actual, source-bound local function or capture-free closure.
type typedIRSlicesSearchFuncLoc struct{block,index int}
type typedIRSlicesSearchFuncSlot struct{store typedIRSlicesSearchFuncLoc; stores int; invalid bool}
type typedIRSlicesSearchFuncFrame struct{
    program *IRProgram
    function *IRFunction
    producers map[IRValueID]typedIRSlicesSearchFuncLoc
    calls map[IRSpan]typedIRSlicesSearchFuncLoc
    slots map[IRSymbolID]typedIRSlicesSearchFuncSlot
    local,captured map[IRSymbolID]bool
}
type typedIRSlicesSearchFuncSite struct{
    call,load,store,constructor typedIRSlicesSearchFuncLoc
    symbol,callSymbol,constructorSymbol IRSymbolID
    callInstance,constructorInstance IRInstanceID
    constructorClosure IRClosureID
    signature IRTypeID
    constructorValue IRValueID
    loadPlace,storePlace IRPlaceID
    inputs [3]IRValueID
    results [2]IRValueID
    count int
}
func typedIRSlicesSearchFuncFrameIndex(p *IRProgram,f *IRFunction)(*typedIRSlicesSearchFuncFrame,error){
    if p==nil||f==nil||p.Function(f.Symbol)!=f{return nil,fmt.Errorf("missing actual BinarySearchFunc frame")}
    frame:=&typedIRSlicesSearchFuncFrame{program:p,function:f,producers:map[IRValueID]typedIRSlicesSearchFuncLoc{},calls:map[IRSpan]typedIRSlicesSearchFuncLoc{},slots:map[IRSymbolID]typedIRSlicesSearchFuncSlot{},local:map[IRSymbolID]bool{},captured:map[IRSymbolID]bool{}}
    for _,id:=range f.Locals{frame.local[id]=true}
    for _,id:=range f.CapturedCells{frame.captured[id]=true}
    for _,id:=range f.Captures{frame.captured[id]=true}
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=&f.Blocks[bi]
        if block.ID!=IRBlockID(bi){return nil,fmt.Errorf("different actual BinarySearchFunc frame block")}
        for j,i:=range block.Instrs{
            loc:=typedIRSlicesSearchFuncLoc{bi,j}
            for _,id:=range i.Results{
                if id==0||int(id)>=len(f.Values){return nil,fmt.Errorf("invalid actual BinarySearchFunc frame producer")}
                if _,exists:=frame.producers[id];exists{return nil,fmt.Errorf("duplicate actual BinarySearchFunc frame producer")}
                frame.producers[id]=loc
            }
            if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
                if fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok&&fn.Pkg()!=nil&&fn.Pkg().Path()=="slices"&&fn.Name()=="BinarySearchFunc"{
                    if _,exists:=frame.calls[i.Span];exists{return nil,fmt.Errorf("duplicate actual BinarySearchFunc frame site")}
                    frame.calls[i.Span]=loc
                }
            }
            seen:=map[IRSymbolID]bool{}
            for _,placeID:=range i.Places{
                if placeID==0||int(placeID)>=len(f.Places){return nil,fmt.Errorf("invalid actual BinarySearchFunc frame place")}
                place:=f.Places[placeID]
                if place.Kind!=IRPlaceSymbol||place.Symbol==0{continue}
                if !seen[place.Symbol]{
                    summary:=frame.slots[place.Symbol]
                    switch i.Op{
                    case IRLoad,IRDeclare:
                    case IRStore:summary.stores++;summary.store=loc
                    default:summary.invalid=true
                    }
                    frame.slots[place.Symbol]=summary
                    seen[place.Symbol]=true
                }
            }
        }
    }
    return frame,nil
}
func(frame *typedIRSlicesSearchFuncFrame) at(loc typedIRSlicesSearchFuncLoc)*IRInstr{
    if frame==nil||frame.function==nil||loc.block<=0||loc.block>=len(frame.function.Blocks){return nil}
    block:=&frame.function.Blocks[loc.block]
    if loc.index<0||loc.index>=len(block.Instrs){return nil}
    return &block.Instrs[loc.index]
}
func(frame *typedIRSlicesSearchFuncFrame) producer(id IRValueID,before typedIRSlicesSearchFuncLoc)(typedIRSlicesSearchFuncLoc,*IRInstr,error){
    loc,ok:=frame.producers[id]
    i:=frame.at(loc)
    if !ok||i==nil||loc.block!=before.block||loc.index>=before.index||len(i.Results)!=1||i.Results[0]!=id{
        return loc,nil,fmt.Errorf("stock BinarySearchFunc requires a same-block actual callback producer")
    }
    return loc,i,nil
}

func typedIRSlicesSearchFuncValueType(t types.Type,active map[types.Type]bool)bool{
    if t==nil||active[t]{return false}
    active[t]=true
    defer delete(active,t)
    switch x:=t.Underlying().(type){
    case *types.Basic:
        switch x.Kind(){
        case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:return true
        }
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if !typedIRSlicesSearchFuncValueType(x.Field(j).Type(),active){return false}}
        return true
    }
    return false
}
func typedIRSlicesBinarySearchFuncActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
    var out typedIRSlicesSortCall
    p:=s.program
    row:=p.Symbols[i.Symbol]
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||row.Type==0||int(row.Type)>=len(p.Types){
        return out,fmt.Errorf("stock BinarySearchFunc requires an actual ordinary checked 64-bit command")
    }
    if err:=s.checkExternalInstance(i);err!=nil{return out,err}
    declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
    if declared==nil||sig==nil||declared.Variadic()||sig.Variadic()||typedIRParamLen(declared.TypeParams())!=3||typedIRParamLen(sig.TypeParams())!=0||
        declared.Params().Len()!=3||sig.Params().Len()!=3||declared.Results().Len()!=2||sig.Results().Len()!=2||
        !types.Identical(declared.Params().At(0).Type(),declared.TypeParams().At(0))||
        !types.Identical(declared.Params().At(1).Type(),declared.TypeParams().At(2))||
        !types.Identical(declared.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(declared.Results().At(1).Type(),types.Typ[types.Bool])||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(1).Type(),types.Typ[types.Bool]){
        return out,fmt.Errorf("different checked BinarySearchFunc callable")
    }
    exactCmp:=func(t,a,b types.Type)bool{
        callback:=typedIRStockCallableSignature(t)
        return callback!=nil&&!callback.Variadic()&&typedIRParamLen(callback.TypeParams())==0&&callback.Params().Len()==2&&callback.Results().Len()==1&&
            types.Identical(callback.Params().At(0).Type(),a)&&types.Identical(callback.Params().At(1).Type(),b)&&types.Identical(callback.Results().At(0).Type(),types.Typ[types.Int])
    }
    if !exactCmp(declared.Params().At(2).Type(),declared.TypeParams().At(1),declared.TypeParams().At(2)){return out,fmt.Errorf("different canonical BinarySearchFunc comparator")}
    data:=sig.Params().At(0).Type()
    slice,ok:=data.Underlying().(*types.Slice)
    if !ok{return out,fmt.Errorf("stock BinarySearchFunc requires its actual checked slice")}
    elem,target:=slice.Elem(),sig.Params().At(1).Type()
    if !typedIRSlicesSearchFuncValueType(elem,map[types.Type]bool{})||!typedIRSlicesSearchFuncValueType(target,map[types.Type]bool{}){
        return out,fmt.Errorf("stock BinarySearchFunc initially requires checked scalar/record value-only comparands")
    }
    if !exactCmp(sig.Params().At(2).Type(),elem,target){return out,fmt.Errorf("different concrete heterogeneous BinarySearchFunc comparator")}
    args:=[]types.Type{data,elem,target}
    inst:=s.bindings.Graph.Instance(i.Instance)
    if inst==nil||len(inst.Args)!=3{return out,fmt.Errorf("stock BinarySearchFunc lacks three actual type arguments")}
    dict:=newTypedIRSubstitution(types.NewContext(),nil)
    for j,arg:=range args{
        if !types.Identical(inst.Args[j],arg){return out,fmt.Errorf("stock BinarySearchFunc actual type argument differs")}
        if _,err:=dict.Type(arg);err!=nil{return out,err}
    }
    actual,err:=types.Instantiate(types.NewContext(),declared,args,true)
    if err!=nil||!types.Identical(actual,sig){return out,fmt.Errorf("different concrete BinarySearchFunc instantiation: %v",err)}
    out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,binarySearch:true,binarySearchFunc:true}
    for j:=range out.params{out.params[j],err=typedIRSlicesExistingType(p,sig.Params().At(j).Type());if err!=nil{return typedIRSlicesSortCall{},err}}
    out.elem,err=typedIRSlicesExistingType(p,elem)
    if err!=nil{return typedIRSlicesSortCall{},err}
    out.callback,err=typedIRSlicesExistingType(p,sig.Params().At(2).Type())
    if err!=nil{return typedIRSlicesSortCall{},err}
    return out,nil
}

func(frame *typedIRSlicesSearchFuncFrame) constructor(s *preparedTypedIRStock,c typedIRSlicesSortCall,i *IRInstr)error{
    p:=frame.program
    if i==nil||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||
        len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||p.Symbols[i.Symbol].External||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0{
        return fmt.Errorf("stock BinarySearchFunc requires an actual nonnil local comparator constructor")
    }
    actualType,err:=typedIRSlicesValueType(frame.function,i.Results[0])
    if err!=nil||!typedIRSlicesSameType(p,actualType,c.callback){return fmt.Errorf("different actual callback constructor result type")}
    target:=p.Function(i.Symbol)
    if target==nil||target.Symbol!=i.Symbol||target.Instance!=i.Instance||target.ManualAdapter!=0||target.Body==nil||
        !typedIRSlicesSameType(p,target.Signature,c.callback)||len(target.Captures)!=0{
        return fmt.Errorf("different actual local BinarySearchFunc comparator function")
    }
    switch i.Op{
    case IRFuncRef:
        obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        inst:=s.bindings.Graph.Instance(i.Instance)
        if i.Closure!=0||target.Closure!=0||!ok||inst==nil||inst.External||inst.Origin!=obj||inst.Decl!=target.Decl||
            s.bindings.functions[i.Instance]!=i.Symbol||target.Decl==nil||inst.Package!=p.SourcePackage(target.Package){
            return fmt.Errorf("different actual local BinarySearchFunc function reference")
        }
    case IRMakeClosure:
        closure:=s.bindings.Graph.Closure(i.Closure)
        if i.Closure==0||target.Closure!=i.Closure||closure==nil||closure.Instance!=i.Instance||closure.Literal==nil||closure.Range!=nil||
            len(closure.Captures)!=0||target.Body!=closure.Literal.Body||s.bindings.closures[i.Closure]!=i.Symbol||closure.Package!=p.SourcePackage(target.Package){
            return fmt.Errorf("stock BinarySearchFunc needs its actual capture-free local closure")
        }
    default:return fmt.Errorf("stock BinarySearchFunc requires an actual nonnil local comparator constructor")
    }
    return nil
}
func(frame *typedIRSlicesSearchFuncFrame) check(s *preparedTypedIRStock,c typedIRSlicesSortCall,i IRInstr)(typedIRSlicesSearchFuncSite,error){
    var result typedIRSlicesSearchFuncSite
    p,f:=frame.program,frame.function
    if p!=s.program||p.Function(f.Symbol)!=f||i.Op!=IRCall||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||
        len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
        len(i.Inputs)!=3||(len(i.Results)!=0&&len(i.Results)!=2){
        return result,fmt.Errorf("stock BinarySearchFunc requires its actual direct checked comparator call")
    }
    loc,ok:=frame.calls[i.Span]
    live:=frame.at(loc)
    if !ok||live==nil||live.Op!=IRCall||live.Symbol!=i.Symbol||live.Instance!=i.Instance||len(live.Inputs)!=3||len(live.Results)!=len(i.Results)||
        live.Span!=i.Span||live.Type!=i.Type{
        return result,fmt.Errorf("different actual BinarySearchFunc physical site")
    }
    want:=[]IRTypeID{c.params[0],c.params[1],c.callback}
    for j,id:=range i.Inputs{
        t,err:=typedIRSlicesValueType(f,id);if err!=nil{return result,err}
        if live.Inputs[j]!=id||!typedIRSlicesSameType(p,t,want[j]){return result,fmt.Errorf("different actual BinarySearchFunc operand")}
        result.inputs[j]=id
    }
    for j,id:=range i.Results{
        t,err:=typedIRSlicesValueType(f,id);if err!=nil{return result,err}
        if live.Results[j]!=id||t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil||!types.Identical(p.Types[t].Go,[]types.Type{types.Typ[types.Int],types.Typ[types.Bool]}[j]){
            return result,fmt.Errorf("different actual BinarySearchFunc result")
        }
        result.results[j]=id
    }
    result.call,result.count=loc,len(i.Results)
    result.callSymbol,result.callInstance,result.signature=i.Symbol,i.Instance,i.Type
    prod,callback,err:=frame.producer(i.Inputs[2],loc)
    if err!=nil{return result,err}
    ctorLoc,ctor:=prod,callback
    if callback.Op==IRLoad{
        if len(callback.Places)!=1||callback.Places[0]==0||int(callback.Places[0])>=len(f.Places){return result,fmt.Errorf("different actual BinarySearchFunc callback load")}
        place:=f.Places[callback.Places[0]]
        symbol:=place.Symbol
        if place.Kind!=IRPlaceSymbol||symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Global||p.Symbols[symbol].External||!typedIRSlicesSameType(p,place.Type,c.callback)||!typedIRSlicesSameType(p,p.Symbols[symbol].Type,c.callback){
            return result,fmt.Errorf("stock BinarySearchFunc needs an unaliased local callback slot")
        }
        variable,ok:=p.Symbols[symbol].Object.(*types.Var)
        source:=p.SourcePackage(f.Package)
        if !ok||source==nil||variable.Pkg()!=source.Type||!frame.local[symbol]||s.bindings.locals[f.Instance][variable]!=symbol{return result,fmt.Errorf("different actual local BinarySearchFunc callback slot")}
        if frame.captured[symbol]||s.bindings.Graph.CapturedCell(f.Instance,variable){return result,fmt.Errorf("stock BinarySearchFunc callback slot must not be captured")}
        slot:=frame.slots[symbol]
        if slot.invalid||slot.stores!=1{return result,fmt.Errorf("stock BinarySearchFunc callback slot requires exactly one store and no address/capture")}
        storeLoc:=slot.store
        store:=frame.at(storeLoc)
        if store==nil||storeLoc.block!=prod.block||storeLoc.index>=prod.index||len(store.Places)!=1||len(store.Inputs)!=1||
            store.Places[0]==0||int(store.Places[0])>=len(f.Places)||f.Places[store.Places[0]].Kind!=IRPlaceSymbol||f.Places[store.Places[0]].Symbol!=symbol{
            return result,fmt.Errorf("stock BinarySearchFunc needs a unique same-block callback initialization")
        }
        ctorLoc,ctor,err=frame.producer(store.Inputs[0],storeLoc)
        if err!=nil{return result,err}
        result.load,result.store,result.symbol=prod,storeLoc,symbol
        result.loadPlace,result.storePlace=callback.Places[0],store.Places[0]
    }
    if err:=frame.constructor(s,c,ctor);err!=nil{return result,err}
    result.constructor=ctorLoc
    result.constructorSymbol,result.constructorInstance,result.constructorClosure,result.constructorValue=ctor.Symbol,ctor.Instance,ctor.Closure,ctor.Results[0]
    return result,nil
}

func typedIRSlicesBinarySearchFuncExpr(args []string)(string,error){
    if len(args)!=3{return "",fmt.Errorf("different actual BinarySearchFunc arguments")}
    // The callback may observe independent source effects. Never cache
    // a comparison, use Rust's library binary_search_by, or suppress
    // the fresh final comparison after visiting that same index.
    return "{ let _g_search_slice = "+args[0]+"; let _g_search_target = "+args[1]+"; let _g_search_cmp = "+args[2]+"; let _g_search_n = _g_search_slice.len(); let mut _g_search_lo: i64 = 0; let mut _g_search_hi = _g_search_n; while _g_search_lo < _g_search_hi { let _g_search_h = _g_search_lo + (_g_search_hi - _g_search_lo) / 2; if _g_search_cmp.call_or((_g_search_slice.get(_g_search_h), _g_search_target.clone()), crate::go_callable::nil_call) < 0 { _g_search_lo = _g_search_h + 1; } else { _g_search_hi = _g_search_h; } } (_g_search_lo, _g_search_lo < _g_search_n && _g_search_cmp.call_or((_g_search_slice.get(_g_search_lo), _g_search_target.clone()), crate::go_callable::nil_call) == 0) }",nil
}
