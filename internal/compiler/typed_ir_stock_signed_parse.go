package compiler

import(
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRSignedParseKind uint8
const(
    typedIRSignedParseAtoi typedIRSignedParseKind=iota+1
    typedIRSignedParseInt
    typedIRStockScalarParseBool
)

// Authenticate actual canonical package callables independently of
// their shared Rust scalar representation and existing NumError carrier.
func(o *typedIRNumErrorOwner) checkSignedParseDeclarations()error{
    errorType:=types.Universe.Lookup("error").Type()
    for _,row:=range []struct{
        name string
        slot **types.Func
        params []types.Type
        result types.Type
    }{
        {"Atoi",&o.atoi,[]types.Type{types.Typ[types.String]},types.Typ[types.Int]},
        {"ParseInt",&o.parseInt,[]types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},types.Typ[types.Int64]},
        {"ParseBool",&o.parseBool,[]types.Type{types.Typ[types.String]},types.Typ[types.Bool]},
    }{
        fn,_:=o.stock.Scope().Lookup(row.name).(*types.Func)
        if fn==nil||fn.Pkg()!=o.stock||fn.Origin()!=fn||
            !irStdSignature(typedIRStockCallableSignature(fn.Type()),false,row.params,[]types.Type{row.result,errorType}){
            return fmt.Errorf("different canonical stock %s declaration",row.name)
        }
        sig,_:=fn.Type().(*types.Signature)
        if sig==nil||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
            return fmt.Errorf("different canonical stock %s callable owner",row.name)
        }
        *row.slot=fn
    }
    if o.atoi==o.parseInt||o.atoi==o.parse||o.parseInt==o.parse||o.parseBool==o.atoi||o.parseBool==o.parseInt||o.parseBool==o.parse{
        return fmt.Errorf("different distinct canonical strconv parse declarations")
    }
    return nil
}

func(o *typedIRNumErrorOwner) signedParseKind(fn *types.Func)typedIRSignedParseKind{
    if o==nil||fn==nil{return 0}
    switch fn{
    case o.atoi:return typedIRSignedParseAtoi
    case o.parseInt:return typedIRSignedParseInt
    case o.parseBool:return typedIRStockScalarParseBool
    }
    return 0
}

// Reuse the stock FormatFloat physical producer index/argument-source
// checker; canonical scalar parse calls independently index only their actual positions.
// No new general formatter or constant-only requirement is inherited.
type typedIRSignedParseFrame struct{
    arguments *typedIRFormatFloatFrame
    calls map[IRSpan]typedIRFormatFloatPoint
    sourcePhase *typedIRDirectSprintPhase
    sourceFinal bool
}
func(o *typedIRNumErrorOwner) signedParseFrame(f *IRFunction)*typedIRSignedParseFrame{
    if o.signedParseFrames==nil{o.signedParseFrames=map[*IRFunction]*typedIRSignedParseFrame{}}
    if cached,ok:=o.signedParseFrames[f];ok{return cached}
    arguments:=o.formatFloatFrame(f)
    if arguments==nil{return nil}
    out:=&typedIRSignedParseFrame{arguments:arguments,calls:map[IRSpan]typedIRFormatFloatPoint{}}
    for j,b:=range f.Blocks{
        if j==0{continue}
        if b.ID!=IRBlockID(j){return nil}
        for row,i:=range b.Instrs{
            fn,_:=o.symbol(i.Symbol).(*types.Func)
            if o.signedParseKind(fn)==0{continue}
            if _,ok:=out.calls[i.Span];ok{return nil}
            out.calls[i.Span]=typedIRFormatFloatPoint{block:b.ID,row:row}
        }
    }
    o.signedParseFrames[f]=out
    return out
}

// The shared sampled-operand checker binds source spans, constant
// values, actual types and producer chronology. For a dynamic scalar,
// additionally bind the checked source storage slot or direct generated
// call identity; a same-type copied load/call cannot retain authority.
func(o *typedIRNumErrorOwner) signedParseDynamicArgument(f *IRFunction,frame *typedIRSignedParseFrame,at,sample typedIRFormatFloatPoint,expr ast.Expr,v IRValueID,want types.Type,depth int,budget,last *int)bool{
    // Each recursive proof must consume bounded source/physical nodes,
    // and each producer is strictly earlier in the same checked block.
    if budget==nil||last==nil||*budget<=0||depth>32||want==nil{return false}
    // Nested producers remain an ordinary scalar argument profile;
    // no aggregate, interface or address-bearing operand is admitted here.
    scalar,ok:=types.Unalias(want).Underlying().(*types.Basic)
    if !ok||scalar.Kind()==types.Uintptr||scalar.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)==0{return false}
    *budget=*budget-1
    p,b:=o.q.program,o.stockTxn.bindings
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{return false}
    expr=ast.Unparen(expr)
    tv,ok:=source.Info.Types[expr]
    if !ok||tv.Type==nil{return false}
    op,point,ok:=frame.arguments.producer(f,v,at)
    if !ok||len(op.Results)!=1||op.Results[0]!=v||sample.block!=point.block||sample.row>point.row{return false}
    // The same cursor crosses every outer and nested source sibling
    // subtree. The stock lowerer may emit a checked pure contextual
    // conversion of an untyped constant after sampling other siblings.
    // Its type, source, producer order and enclosing consumer were
    // rejoined above; evaluation chronology uses the original sample.
    commit:=func(first,final int)bool{
        if first<=*last||final<first{return false}
        *last=final
        return true
    }
    if tv.Value!=nil{return commit(sample.row,sample.row)} // pure contextual conversion may be delayed
    if sample!=point||op.Span!=p.SpanNode(expr){return false}
    switch x:=expr.(type){
    case *ast.Ident:
        obj,ok:=source.Info.Uses[x].(*types.Var)
        if !ok||obj.Pkg()!=source.Type||!types.Identical(obj.Type(),want)||
            op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||
            op.Type!=f.Values[v].Type{return false}
        slot:=b.locals[f.Instance][obj]
        global:=obj.Parent()==obj.Pkg().Scope()
        if global{slot=p.symbolIDs[obj]}
        if slot==0||int(slot)>=len(p.Symbols){return false}
        symbol:=p.Symbols[slot]
        if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||
            symbol.Package!=f.Package||symbol.External||symbol.Global!=global||
            symbol.Type!=f.Values[v].Type{return false}
        id:=op.Places[0]
        if id==0||int(id)>=len(f.Places){return false}
        place:=f.Places[id]
        return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==slot&&place.Type==symbol.Type&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==p.SpanNode(x)&&commit(point.row,point.row)
    case *ast.CallExpr:
        if x.Ellipsis.IsValid()||op.Op!=IRCall||op.Symbol==0||op.Instance==0||
            op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
            len(op.Places)!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis{return false}
        ref,ok:=b.Graph.Resolve(f.Instance,x.Fun)
        if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||ref.Signature==nil||
            ref.Instance!=op.Instance||b.functions[op.Instance]!=op.Symbol{return false}
        target:=p.Function(op.Symbol)
        if target==nil||target.Symbol!=op.Symbol||target.Instance!=op.Instance||target.Closure!=0||
            target.ManualAdapter!=0||target.localResource!=nil||int(op.Symbol)>=len(p.Symbols)||
            p.Symbols[op.Symbol].Object!=ref.Origin||p.Symbols[op.Symbol].External{return false}
        sig:=directFamilySignature(p,target.Signature)
        callSig:=directFamilySignature(p,op.Type)
        if sig==nil||callSig==nil||!types.Identical(sig,ref.Signature)||!types.Identical(callSig,sig)||
            sig.Variadic()||sig.Params().Len()!=len(x.Args)||len(op.Inputs)!=len(x.Args)||
            sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),want){return false}
        // Bind every nested input to its exact checked source argument.
        // This recurses only into proven constants, scalar identifier
        // loads and generated direct calls, never into arbitrary IR.
        for j,input:=range op.Inputs{
            param:=sig.Params().At(j).Type()
            _,child,ok:=o.formatFloatArgument(f,frame.arguments,op,point,x.Args[j],input,param,false)
            if !ok||
                !o.signedParseDynamicArgument(f,frame,point,child,x.Args[j],input,param,depth+1,budget,last){return false}
        }
        // A direct call is evaluated only after every source argument.
        // Its physical row precedes the next sibling's first descendant.
        return commit(point.row,point.row)
    }
    return false // no unrelated dynamic expression grant
}

// Only ordinary direct sampled canonical calls qualify. In particular this
// does not expand selected-capsule ParseUint, implicit fmt return-family,
// retained arbitrary callable values, or named/error coerced result slots.
func(o *typedIRNumErrorOwner) checkSignedParse(f *IRFunction,i IRInstr)error{
    if o==nil||o.q==nil||o.q.program==nil||o.stockTxn==nil||o.stockTxn.program!=o.q.program||
        o.stockTxn.owner!=o.q||o.stockTxn.bindings==nil||o.stockTxn.bindings.Graph==nil||f==nil{
        return irUnsupported(i.Span,"missing actual ordinary signed parse owner")
    }
    p:=o.q.program
    fn,_:=o.symbol(i.Symbol).(*types.Func)
    kind:=o.signedParseKind(fn)
    arity:=3
    result:=types.Typ[types.Int64]
    if kind==typedIRSignedParseAtoi{arity=1;result=types.Typ[types.Int]}
    if kind==typedIRStockScalarParseBool{arity=1;result=types.Typ[types.Bool]}
    if kind==0||!typedIRChannelOrdinaryOwnership(p)||!typedIRMathPureOrdinaryCommand(p,o.profile)||p.IntBits!=64||
        p.Function(f.Symbol)!=f||f.Instance==0||
        i.Op!=IRCall||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||i.DeclaringReceiver!=0||
        i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=arity||
        (len(i.Results)!=0&&len(i.Results)!=2)||i.Type==0||int(i.Type)>=len(p.Types)||
        !o.value(f,i.Inputs[0],types.Typ[types.String])||
        (kind==typedIRSignedParseInt&&(!o.value(f,i.Inputs[1],types.Typ[types.Int])||!o.value(f,i.Inputs[2],types.Typ[types.Int])))||
        (len(i.Results)==2&&(!o.value(f,i.Results[0],result)||!o.value(f,i.Results[1],types.Universe.Lookup("error").Type()))){
        return irUnsupported(i.Span,"different actual canonical ordinary signed parse call")
    }
    declared,callable:=typedIRStockFunctionSignatures(fn,p.Types[i.Type].Go)
    if declared==nil||callable==nil||!types.Identical(declared,callable){
        return irUnsupported(i.Span,"different actual signed parse typed callable")
    }
    if err:=o.stockTxn.checkExternalInstance(i);err!=nil{return err}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||source.Type==nil{return irUnsupported(i.Span,"missing checked signed parse source import")}
    imported:=false
    for _,dep:=range source.Type.Imports(){if dep==o.stock{imported=true}}
    if !imported{return irUnsupported(i.Span,"missing actual canonical signed parse import")}
    b:=o.stockTxn.bindings
    frame:=o.signedParseFrame(f)
    if frame==nil{return irUnsupported(i.Span,"missing actual signed parse sampled producer census")}
    final:=o.q.stock==o.stockTxn
    if frame.sourcePhase==nil||frame.sourceFinal!=final{
        phase:=newTypedIRDirectSprintPhase(o.q)
        if phase==nil||phase.bindings!=b{return irUnsupported(i.Span,"missing exact signed parse source frame membership")}
        if o.signedParseFiles==nil{o.signedParseFiles=newTypedIRRecursiveMethodFileIndex(p)}
        phase.files=o.signedParseFiles
        frame.sourcePhase=phase
        frame.sourceFinal=final
    }
    expr,owner,_,ok:=frame.sourcePhase.sourceLookup(o.q,f,i.Span,func(x ast.Expr)bool{
        call,yes:=ast.Unparen(x).(*ast.CallExpr)
        if !yes||len(call.Args)!=arity||call.Ellipsis.IsValid(){return false}
        var id *ast.Ident
        switch fun:=ast.Unparen(call.Fun).(type){
        case *ast.SelectorExpr:id=fun.Sel
        case *ast.Ident:id=fun
        }
        if id==nil||source.Info.Uses[id]!=fn{return false}
        ref,valid:=b.Graph.Resolve(f.Instance,call.Fun)
        return valid&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance&&ref.Origin==fn&&
            ref.Signature!=nil&&types.Identical(ref.Signature,declared)
    })
    if !ok||expr==nil||owner!=source{return irUnsupported(i.Span,"different actual checked signed parse source occurrence")}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok{return irUnsupported(i.Span,"different actual signed parse source call")}
    at,ok:=frame.calls[i.Span]
    if !ok{return irUnsupported(i.Span,"missing actual signed parse physical call position")}
    physical,ok:=typedIRFormatFloatCurrent(f,at)
    if !ok||!reflect.DeepEqual(physical,i){return irUnsupported(i.Span,"different actual signed parse physical call")}
    argTypes:=[]types.Type{types.Typ[types.String]}
    if kind==typedIRSignedParseInt{argTypes=append(argTypes,types.Typ[types.Int],types.Typ[types.Int])}
    last:=-1
    budget:=256
    for j,v:=range i.Inputs{
        _,point,ok:=o.formatFloatArgument(f,frame.arguments,i,at,call.Args[j],v,argTypes[j],false)
        if !ok||!o.signedParseDynamicArgument(f,frame,at,point,call.Args[j],v,argTypes[j],0,&budget,&last){
            return irUnsupported(i.Span,"different checked signed parse sampled argument source/order")
        }
    }
    return nil
}
