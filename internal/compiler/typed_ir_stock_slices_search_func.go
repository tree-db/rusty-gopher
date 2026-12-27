package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A bounded ordinary nonnil callback receipt for direct BinarySearchFunc
// calls. This is not a general function-value or fault-behavior grant.
// The already checked ordinary callable runtime is reused only for an
// actual, source-bound local function or capture-free closure.
type typedIRSlicesSearchFuncLoc struct{block,index int}
type typedIRSlicesSearchFuncSlot struct{declare,store typedIRSlicesSearchFuncLoc; declarations,stores int; invalid bool}
type typedIRSlicesSearchFuncInitializer struct{node ast.Node;name *ast.Ident;value ast.Expr}
type typedIRSlicesSearchFuncFrame struct{
    program *IRProgram
    function *IRFunction
    producers map[IRValueID]typedIRSlicesSearchFuncLoc
    calls map[IRSpan]typedIRSlicesSearchFuncLoc
    slots map[IRSymbolID]typedIRSlicesSearchFuncSlot
    local,captured map[IRSymbolID]bool
    sourceCalls map[IRSpan]*ast.CallExpr
    sourceInitializers map[IRSpan]typedIRSlicesSearchFuncInitializer
}
type typedIRSlicesSearchFuncSite struct{
    call,load,declare,store,constructor typedIRSlicesSearchFuncLoc
    symbol,callSymbol,constructorSymbol IRSymbolID
    callInstance,constructorInstance IRInstanceID
    constructorClosure IRClosureID
    signature IRTypeID
    constructorValue IRValueID
    loadPlace,storePlace IRPlaceID
    sourceCall *ast.CallExpr
    sourceComparator ast.Expr
    sourceInitializer ast.Node
    inputs [3]IRValueID
    results [2]IRValueID
    count int
}
func typedIRSlicesSearchFuncFrameIndex(p *IRProgram,f *IRFunction)(*typedIRSlicesSearchFuncFrame,error){
    if p==nil||f==nil||p.Function(f.Symbol)!=f{return nil,fmt.Errorf("missing actual BinarySearchFunc frame")}
    frame:=&typedIRSlicesSearchFuncFrame{program:p,function:f,producers:map[IRValueID]typedIRSlicesSearchFuncLoc{},calls:map[IRSpan]typedIRSlicesSearchFuncLoc{},slots:map[IRSymbolID]typedIRSlicesSearchFuncSlot{},local:map[IRSymbolID]bool{},captured:map[IRSymbolID]bool{},sourceCalls:map[IRSpan]*ast.CallExpr{},sourceInitializers:map[IRSpan]typedIRSlicesSearchFuncInitializer{}}
    for _,id:=range f.Locals{frame.local[id]=true}
    for _,id:=range f.CapturedCells{frame.captured[id]=true}
    for _,id:=range f.Captures{frame.captured[id]=true}
    if f.Body==nil||f.Decl==nil||f.Closure!=0||f.Decl.Body!=f.Body{
        return nil,fmt.Errorf("stock BinarySearchFunc needs an actual ordinary source caller body")
    }
    var sourceErr error
    // Normalize the two actual one-value declaration syntaxes into
    // the same checked initializer ledger. No general assignment or
    // default-zero var declaration acquires this receipt.
    addInitializer:=func(node ast.Node,name *ast.Ident,value ast.Expr){
        if sourceErr!=nil||name==nil||value==nil{return}
        span,ok:=frame.sourceSpan(node);if !ok{sourceErr=fmt.Errorf("different actual callback initializer source span");return}
        if _,exists:=frame.sourceInitializers[span];exists{sourceErr=fmt.Errorf("duplicate actual source initializer span");return}
        frame.sourceInitializers[span]=typedIRSlicesSearchFuncInitializer{node,name,value}
    }
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if sourceErr!=nil{return false}
        switch x:=node.(type){
        case *ast.FuncLit:return false // own separately lowered comparator body
        case *ast.CallExpr:
            span,ok:=frame.sourceSpan(x);if !ok{sourceErr=fmt.Errorf("different actual callback call source span");return false}
            if _,exists:=frame.sourceCalls[span];exists{sourceErr=fmt.Errorf("duplicate actual source call span");return false}
            frame.sourceCalls[span]=x
        case *ast.AssignStmt:
            if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1{
                if id,ok:=x.Lhs[0].(*ast.Ident);ok{addInitializer(x,id,x.Rhs[0])}
            }
        case *ast.GenDecl:
            if x.Tok==token.VAR{for _,spec:=range x.Specs{
                if value,ok:=spec.(*ast.ValueSpec);ok&&len(value.Names)==1&&len(value.Values)==1{addInitializer(value,value.Names[0],value.Values[0])}
            }}
        }
        return true
    })
    if sourceErr!=nil{return nil,sourceErr}
    // Index every actual place, including a derived parent ancestry.
    // A callback slot must be only a canonical bare symbol place.
    roots:=map[IRPlaceID]IRSymbolID{}
    visiting:=map[IRPlaceID]bool{}
    var rootSymbol func(IRPlaceID)(IRSymbolID,error)
    rootSymbol=func(id IRPlaceID)(IRSymbolID,error){
        if id==0{return 0,nil}
        if sym,ok:=roots[id];ok{return sym,nil}
        if int(id)>=len(f.Places)||visiting[id]{return 0,fmt.Errorf("invalid actual BinarySearchFunc place ancestry")}
        visiting[id]=true
        place:=f.Places[id]
        if place.ID!=id{return 0,fmt.Errorf("different actual callback place identity")}
        parent,err:=rootSymbol(place.Parent)
        if err!=nil{return 0,err}
        if parent!=0{
            summary:=frame.slots[parent];summary.invalid=true;frame.slots[parent]=summary
        }
        if place.Symbol!=0{
            if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
                summary:=frame.slots[place.Symbol];summary.invalid=true;frame.slots[place.Symbol]=summary
            }
            roots[id]=place.Symbol
        }else{roots[id]=parent}
        delete(visiting,id)
        return roots[id],nil
    }
    for j:=1;j<len(f.Places);j++{if _,err:=rootSymbol(IRPlaceID(j));err!=nil{return nil,err}}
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
            // IRDeclare (and any other symbol-only operation) is
            // part of the whole slot census, not a place-use exception.
            if i.Symbol!=0&&frame.local[i.Symbol]{
                summary:=frame.slots[i.Symbol]
                if i.Op==IRDeclare{
                    summary.declarations++;summary.declare=loc
                    if !typedIRSlicesSearchFuncPureSlotOp(p,f,&i,i.Symbol,0){summary.invalid=true}
                }else{summary.invalid=true}
                frame.slots[i.Symbol]=summary
            }
            seen:=map[IRSymbolID]bool{}
            for _,placeID:=range i.Places{
                if placeID==0||int(placeID)>=len(f.Places){return nil,fmt.Errorf("invalid actual BinarySearchFunc frame place")}
                symbol:=roots[placeID]
                if symbol==0||seen[symbol]{continue}
                summary:=frame.slots[symbol]
                if !typedIRSlicesSearchFuncPureSlotOp(p,f,&i,symbol,placeID){summary.invalid=true}
                if i.Op==IRStore{summary.stores++;summary.store=loc}
                frame.slots[symbol]=summary
                seen[symbol]=true
            }
        }
    }
    return frame,nil
}
// Exact pure declaration/load/store forms for the slot. All other
// symbol or place uses fail the nonnil receipt.
func typedIRSlicesSearchFuncPureSlotOp(p *IRProgram,f *IRFunction,i *IRInstr,symbol IRSymbolID,placeID IRPlaceID)bool{
    if symbol==0||int(symbol)>=len(p.Symbols)||i==nil||i.Instance!=0||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0{return false}
    ty:=p.Symbols[symbol].Type
    if i.Op==IRDeclare{return placeID==0&&i.Symbol==symbol&&len(i.Inputs)==0&&len(i.Results)==0&&len(i.Places)==0&&typedIRSlicesSameType(p,i.Type,ty)}
    if placeID==0||int(placeID)>=len(f.Places)||i.Symbol!=0||len(i.Places)!=1||i.Places[0]!=placeID{return false}
    place:=f.Places[placeID]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=symbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||!typedIRSlicesSameType(p,place.Type,ty){return false}
    switch i.Op{
    case IRLoad:
        if len(i.Inputs)!=0||len(i.Results)!=1||!typedIRSlicesSameType(p,i.Type,ty){return false}
        actual,err:=typedIRSlicesValueType(f,i.Results[0]);return err==nil&&typedIRSlicesSameType(p,actual,ty)
    case IRStore:
        if len(i.Inputs)!=1||len(i.Results)!=0||i.Type!=0{return false}
        actual,err:=typedIRSlicesValueType(f,i.Inputs[0]);return err==nil&&typedIRSlicesSameType(p,actual,ty)
    }
    return false
}
func(frame *typedIRSlicesSearchFuncFrame) sourceSpan(n ast.Node)(IRSpan,bool){
    p,f:=frame.program,frame.function
    if n==nil||p==nil||p.Compiler==nil||p.Compiler.fs==nil||f==nil||f.File==0||int(f.File)>=len(p.Files){return IRSpan{},false}
    file:=p.Files[f.File]
    if file.ID!=f.File||file.AST==nil||file.Package!=f.Package{return IRSpan{},false}
    tf:=p.Compiler.fs.File(file.AST.Pos())
    if tf==nil||p.Compiler.fs.File(n.Pos())!=tf||p.Compiler.fs.File(n.End())!=tf||n.Pos()<file.AST.Pos()||n.End()>file.AST.End(){return IRSpan{},false}
    return IRSpan{File:f.File,Start:tf.Offset(n.Pos()),End:tf.Offset(n.End())},true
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

func(frame *typedIRSlicesSearchFuncFrame) constructor(s *preparedTypedIRStock,c typedIRSlicesSortCall,i *IRInstr,expr ast.Expr)error{
    p:=frame.program
    if i==nil||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||
        len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||p.Symbols[i.Symbol].External||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.Token!=0||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0{
        return fmt.Errorf("stock BinarySearchFunc requires an actual nonnil local comparator constructor")
    }
    actualType,err:=typedIRSlicesValueType(frame.function,i.Results[0])
    if err!=nil||!typedIRSlicesSameType(p,actualType,c.callback)||!typedIRSlicesSameType(p,i.Type,c.callback){return fmt.Errorf("different actual callback constructor result type")}
    // Ordinary lowering emits the underlying expression, not the
    // outer parenthesized wrapper. Bind the same checked inner span.
    expr=ast.Unparen(expr)
    span,ok:=frame.sourceSpan(expr)
    ref,resolved:=s.bindings.Graph.Resolve(frame.function.Instance,expr)
    if !ok||span!=i.Span||!resolved||ref.ReceiverMode!=typedIRNoReceiver||ref.Signature==nil||!types.Identical(ref.Signature,typedIRStockCallableSignature(p.Types[c.callback].Go)){return fmt.Errorf("different actual checked BinarySearchFunc comparator constructor source")}
    target:=p.Function(i.Symbol)
    if target==nil||target.Symbol!=i.Symbol||target.Instance!=i.Instance||target.ManualAdapter!=0||target.Body==nil||target.InitOwner||target.Receiver!=0||
        !typedIRSlicesSameType(p,target.Signature,c.callback)||len(target.Captures)!=0{
        return fmt.Errorf("different actual local BinarySearchFunc comparator function")
    }
    switch i.Op{
    case IRFuncRef:
        obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        inst:=s.bindings.Graph.Instance(i.Instance)
        if i.Closure!=0||target.Closure!=0||!ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance!=i.Instance||inst==nil||inst.External||inst.Origin!=obj||inst.Decl!=target.Decl||
            s.bindings.functions[i.Instance]!=i.Symbol||target.Decl==nil||target.Decl.Recv!=nil||target.Decl.Body!=target.Body||inst.Package!=p.SourcePackage(target.Package){
            return fmt.Errorf("different actual local BinarySearchFunc function reference")
        }
    case IRMakeClosure:
        closure:=s.bindings.Graph.Closure(i.Closure)
        if i.Closure==0||target.Closure!=i.Closure||ref.Kind!=typedIRClosureValue||ref.Closure!=i.Closure||closure==nil||closure.Instance!=i.Instance||closure.Literal==nil||closure.Literal!=ast.Unparen(expr)||closure.Range!=nil||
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
    sourceCall:=frame.sourceCalls[i.Span]
    instance:=s.bindings.Graph.Instance(f.Instance)
    if sourceCall==nil||sourceCall.Ellipsis.IsValid()||len(sourceCall.Args)!=3||instance==nil||instance.External||instance.Decl!=f.Decl||instance.Package!=p.SourcePackage(f.Package)||s.bindings.functions[f.Instance]!=f.Symbol{
        return result,fmt.Errorf("different actual checked BinarySearchFunc source caller")
    }
    sourceRef,resolved:=s.bindings.Graph.Resolve(f.Instance,sourceCall.Fun)
    if !resolved||sourceRef.Kind!=typedIRDirectFunction||sourceRef.Origin!=c.origin||sourceRef.Instance!=c.instance||sourceRef.ReceiverMode!=typedIRNoReceiver||
        sourceRef.Signature==nil||!types.Identical(sourceRef.Signature,typedIRStockCallableSignature(p.Types[c.signature].Go)){
        return result,fmt.Errorf("different actual checked BinarySearchFunc source call identity")
    }
    result.sourceCall,result.sourceComparator=sourceCall,sourceCall.Args[2]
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
    comparatorExpr:=sourceCall.Args[2]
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
        arg,ok:=ast.Unparen(comparatorExpr).(*ast.Ident)
        argSpan,spanOK:=frame.sourceSpan(ast.Unparen(comparatorExpr))
        if !ok||!spanOK||argSpan!=callback.Span||source.Info==nil||source.Info.Uses[arg]!=variable{
            return result,fmt.Errorf("different actual source use of BinarySearchFunc callback slot")
        }
        slot:=frame.slots[symbol]
        if slot.invalid||slot.stores!=1||slot.declarations!=1{return result,fmt.Errorf("stock BinarySearchFunc callback slot requires exactly one declaration/store and no address/capture")}
        declare:=frame.at(slot.declare)
        storeLoc:=slot.store
        store:=frame.at(storeLoc)
        if declare==nil||slot.declare.block!=prod.block||slot.declare.index>=storeLoc.index||!typedIRSlicesSearchFuncPureSlotOp(p,f,declare,symbol,0)||store==nil||declare.Span!=store.Span{
            return result,fmt.Errorf("different actual BinarySearchFunc callback declaration")
        }
        initializer,ok:=frame.sourceInitializers[store.Span]
        if !ok||initializer.node==nil||initializer.name==nil||initializer.value==nil{return result,fmt.Errorf("stock BinarySearchFunc needs its actual single source callback initializer")}
        if source.Info.Defs[initializer.name]!=variable{return result,fmt.Errorf("different actual source callback initializer object")}
        comparatorExpr=initializer.value
        result.sourceInitializer=initializer.node
        if store==nil||storeLoc.block!=prod.block||storeLoc.index>=prod.index||len(store.Places)!=1||len(store.Inputs)!=1||
            store.Places[0]==0||int(store.Places[0])>=len(f.Places)||f.Places[store.Places[0]].Kind!=IRPlaceSymbol||f.Places[store.Places[0]].Symbol!=symbol{
            return result,fmt.Errorf("stock BinarySearchFunc needs a unique same-block callback initialization")
        }
        ctorLoc,ctor,err=frame.producer(store.Inputs[0],storeLoc)
        if err!=nil{return result,err}
        result.load,result.declare,result.store,result.symbol=prod,slot.declare,storeLoc,symbol
        result.loadPlace,result.storePlace=callback.Places[0],store.Places[0]
    }
    if err:=frame.constructor(s,c,ctor,comparatorExpr);err!=nil{return result,err}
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
