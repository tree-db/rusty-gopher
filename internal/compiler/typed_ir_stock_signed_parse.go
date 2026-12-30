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
    typedIRStockScalarParseFloat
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
        {"ParseFloat",&o.parseFloat,[]types.Type{types.Typ[types.String],types.Typ[types.Int]},types.Typ[types.Float64]},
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
    if o.atoi==o.parseInt||o.atoi==o.parse||o.parseInt==o.parse||o.parseBool==o.atoi||o.parseBool==o.parseInt||o.parseBool==o.parse||o.parseFloat==o.parse||o.parseFloat==o.parseInt||o.parseFloat==o.atoi||o.parseFloat==o.parseBool{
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
    case o.parseFloat:return typedIRStockScalarParseFloat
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
    return typedIRStockSampledScalarDynamicArgument(o.q.program,o.stockTxn.bindings,f,frame.arguments,at,sample,expr,v,want,depth,budget,last)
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
    if kind==typedIRStockScalarParseFloat{arity=2;result=types.Typ[types.Float64]}
    if kind==0||!typedIRChannelOrdinaryOwnership(p)||!typedIRMathPureOrdinaryCommand(p,o.profile)||p.IntBits!=64||
        p.Function(f.Symbol)!=f||f.Instance==0||
        i.Op!=IRCall||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||i.DeclaringReceiver!=0||
        i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=arity||
        (len(i.Results)!=0&&len(i.Results)!=2)||i.Type==0||int(i.Type)>=len(p.Types)||
        !o.value(f,i.Inputs[0],types.Typ[types.String])||
        (kind==typedIRSignedParseInt&&(!o.value(f,i.Inputs[1],types.Typ[types.Int])||!o.value(f,i.Inputs[2],types.Typ[types.Int])))||
        (kind==typedIRStockScalarParseFloat&&!o.value(f,i.Inputs[1],types.Typ[types.Int]))||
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
    if kind==typedIRStockScalarParseFloat{argTypes=append(argTypes,types.Typ[types.Int])}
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

// ParseFloat's optional runtime module is bound to the actual checked
// direct physical occurrences, independently of another strconv operation.
func(o *typedIRNumErrorOwner) recordParseFloatSite(f *IRFunction,i IRInstr)error{
    if o==nil||o.parseFloat==nil||o.symbol(i.Symbol)!=o.parseFloat{return fmt.Errorf("different actual ParseFloat site owner")}
    frame:=o.signedParseFrame(f)
    if frame==nil{return irUnsupported(i.Span,"missing actual ParseFloat site frame")}
    at,ok:=frame.calls[i.Span]
    if !ok{return irUnsupported(i.Span,"missing actual ParseFloat site position")}
    if o.parseFloatSites==nil{o.parseFloatSites=map[*IRFunction]map[typedIRFormatFloatPoint]IRInstr{}}
    if o.parseFloatSites[f]==nil{o.parseFloatSites[f]=map[typedIRFormatFloatPoint]IRInstr{}}
    if _,ok:=o.parseFloatSites[f][at];ok{return irUnsupported(i.Span,"duplicate actual ParseFloat site")}
    o.parseFloatSites[f][at]=typedIRInterfaceInventoryCloneInstruction(i)
    return nil
}
func(o *typedIRNumErrorOwner) matchesParseFloatSite(f *IRFunction,i IRInstr)bool{
    if o==nil||o.parseFloat==nil||o.symbol(i.Symbol)!=o.parseFloat{return false}
    frame:=o.signedParseFrame(f)
    if frame==nil{return false}
    at,ok:=frame.calls[i.Span]
    if !ok{return false}
    old,ok:=o.parseFloatSites[f][at]
    return ok&&reflect.DeepEqual(old,i)
}
func(o *typedIRNumErrorOwner) revalidateParseFloatSites()error{
    if o==nil||o.q==nil{return fmt.Errorf("missing actual ParseFloat declaration owner")}
    return o.revalidateParseFloatSitesAt(o.q.stock)
}
func(o *typedIRNumErrorOwner) revalidateParseFloatSitesAt(s *preparedTypedIRStock)error{
    if o==nil||o.q==nil||o.q.program==nil||o.parseFloat==nil{return fmt.Errorf("missing actual ParseFloat declaration owner")}
    // Rebuild the sampler's source and physical frame indexes from actual
    // current program, never grant from a reused pre-discovery cache.
    fresh:=*o
    fresh.signedParseFrames=nil;fresh.signedParseFiles=nil
    fresh.formatFloatFrames=nil;fresh.formatFloatFiles=nil
    fresh.parseFloatSites=nil
    for _,f:=range o.q.program.Functions{
        for _,block:=range f.Blocks[1:]{for row,i:=range block.Instrs{
            if o.symbol(i.Symbol)!=o.parseFloat{continue}
            source:=o.q.program.SourcePackage(f.Package)
            if s==nil||s!=o.stockTxn||s.program!=o.q.program||s.owner!=o.q||s.profile!=o.profile||
                s.bindings==nil||s.bindings!=o.q.familyBindings||s.bindings.Program!=s.program||s.bindings.Graph==nil||
                o.q.nativeNumError!=o||source==nil||source.Type==nil||!o.owns(s.program,source.Type,o.stock)||
                !o.q.standardUses[source.Type][o.stock]{return irUnsupported(i.Span,"different prepared ParseFloat transaction/source owner")}
            if o.q.stock==nil{
                // This is the existing preinstall native returned check,
                // not a provider grant. The supplied transaction must
                // be that family's actual binding/owner, never a copy.
                rf:=o.q.nativeReturned
                if rf==nil||rf.q!=o.q||rf.bindings!=s.bindings||o.q.inventoryPending||o.q.nativeReturnBuilding{
                    return irUnsupported(i.Span,"missing actual preinstall ParseFloat return-family transaction")
                }
            }else if !s.matches(o.q.program,o.q)||!o.q.ownsStandardImport(source.Type,o.stock){
                return irUnsupported(i.Span,"different installed ParseFloat transaction/source owner")
            }
            if err:=fresh.checkSignedParse(f,i);err!=nil{return err}
            at:=typedIRFormatFloatPoint{block:block.ID,row:row}
            old,ok:=o.parseFloatSites[f][at]
            if !ok||!reflect.DeepEqual(old,i){return irUnsupported(i.Span,"different final ParseFloat physical occurrence")}
            if err:=fresh.recordParseFloatSite(f,i);err!=nil{return err}
        }}
    }
    if !reflect.DeepEqual(o.parseFloatSites,fresh.parseFloatSites){return fmt.Errorf("different final ParseFloat site roster")}
    if len(fresh.parseFloatSites)!=0&&(o.box==nil||o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID){return fmt.Errorf("missing final ParseFloat error carrier")}
    return nil
}
