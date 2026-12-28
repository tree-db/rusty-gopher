package compiler

import(
    _ "embed"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

//go:embed runtime/go_format_radix_core.rs
var typedIRFormatRadixCoreRust []byte

type typedIRRadixFormatKind uint8
const(
    typedIRRadixFormatInt typedIRRadixFormatKind=iota+1
    typedIRRadixFormatUint
)

func(o *typedIRNumErrorOwner) checkRadixDeclarations()error{
    for _,row:=range []struct{name string;slot **types.Func;value types.Type}{
        {"FormatInt",&o.formatInt,types.Typ[types.Int64]},
        {"FormatUint",&o.formatUint,types.Typ[types.Uint64]},
    }{
        fn,_:=o.stock.Scope().Lookup(row.name).(*types.Func)
        if fn==nil||fn.Pkg()!=o.stock||fn.Origin()!=fn||
            !irStdSignature(typedIRStockCallableSignature(fn.Type()),false,
                []types.Type{row.value,types.Typ[types.Int]},[]types.Type{types.Typ[types.String]}){
            return fmt.Errorf("different canonical stock %s declaration",row.name)
        }
        sig,_:=fn.Type().(*types.Signature)
        if sig==nil||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
            return fmt.Errorf("different canonical stock %s callable owner",row.name)
        }
        *row.slot=fn
    }
    if o.formatInt==o.formatUint||o.formatInt==o.itoa||o.formatUint==o.itoa{
        return fmt.Errorf("different distinct canonical radix formatting declarations")
    }
    return nil
}
func(o *typedIRNumErrorOwner) radixFormatKind(fn *types.Func)typedIRRadixFormatKind{
    if o==nil||fn==nil{return 0}
    switch fn{
    case o.formatInt:return typedIRRadixFormatInt
    case o.formatUint:return typedIRRadixFormatUint
    }
    return 0
}

// Reuse the existing stock physical producer index and sampled source
// argument proof, without changing either signed parsing or fmt assets.
func(o *typedIRNumErrorOwner) radixFormatFrame(f *IRFunction)*typedIRSignedParseFrame{
    if o.radixFrames==nil{o.radixFrames=map[*IRFunction]*typedIRSignedParseFrame{}}
    if cached,ok:=o.radixFrames[f];ok{return cached}
    arguments:=o.formatFloatFrame(f)
    if arguments==nil{return nil}
    frame:=&typedIRSignedParseFrame{arguments:arguments,calls:map[IRSpan]typedIRFormatFloatPoint{}}
    for j,block:=range f.Blocks{
        if j==0{continue}
        if block.ID!=IRBlockID(j){return nil}
        for row,i:=range block.Instrs{
            fn,_:=o.symbol(i.Symbol).(*types.Func)
            if o.radixFormatKind(fn)==0{continue}
            if _,ok:=frame.calls[i.Span];ok{return nil}
            frame.calls[i.Span]=typedIRFormatFloatPoint{block:block.ID,row:row}
        }
    }
    o.radixFrames[f]=frame
    return frame
}

// The initial stock ordinary radix provider admits every valid *checked
// constant* base 2..36. Invalid and nonconstant bases remain explicit
// source refusals; no implementation-specific panic path is synthesized.
func(o *typedIRNumErrorOwner) checkRadixFormat(f *IRFunction,i IRInstr)(uint8,error){
    bad:=func(reason string)(uint8,error){return 0,irUnsupported(i.Span,"direct stock radix format: "+reason)}
    if o==nil||o.q==nil||o.q.program==nil||o.stockTxn==nil||o.stockTxn.program!=o.q.program||
        o.stockTxn.owner!=o.q||o.stockTxn.bindings==nil||o.stockTxn.bindings.Graph==nil||f==nil{
        return bad("missing actual ordinary owner")
    }
    p,b:=o.q.program,o.stockTxn.bindings
    fn,_:=o.symbol(i.Symbol).(*types.Func)
    kind:=o.radixFormatKind(fn)
    valueType:=types.Typ[types.Uint64]
    if kind==typedIRRadixFormatInt{valueType=types.Typ[types.Int64]}
    if kind==0||!typedIRChannelOrdinaryOwnership(p)||!typedIRMathPureOrdinaryCommand(p,o.profile)||p.IntBits!=64||
        p.Function(f.Symbol)!=f||f.Instance==0||
        i.Op!=IRCall||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||i.DeclaringReceiver!=0||
        i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=2||
        len(i.Results)>1||i.Type==0||int(i.Type)>=len(p.Types)||
        !o.value(f,i.Inputs[0],valueType)||!o.value(f,i.Inputs[1],types.Typ[types.Int])||
        (len(i.Results)==1&&!o.value(f,i.Results[0],types.Typ[types.String])){
        return bad("different actual checked direct callable input/result types")
    }
    declared,callable:=typedIRStockFunctionSignatures(fn,p.Types[i.Type].Go)
    if declared==nil||callable==nil||!types.Identical(declared,callable){return bad("different actual typed callable")}
    if err:=o.stockTxn.checkExternalInstance(i);err!=nil{return 0,err}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||source.Type==nil{return bad("missing actual checked source import")}
    imported:=false
    for _,dep:=range source.Type.Imports(){if dep==o.stock{imported=true}}
    if !imported{return bad("missing actual canonical source import")}
    frame:=o.radixFormatFrame(f)
    if frame==nil{return bad("missing actual sampled producer census")}
    final:=o.q.stock==o.stockTxn
    if frame.sourcePhase==nil||frame.sourceFinal!=final{
        phase:=newTypedIRDirectSprintPhase(o.q)
        if phase==nil||phase.bindings!=b{return bad("missing exact checked source frame membership")}
        if o.radixFiles==nil{o.radixFiles=newTypedIRRecursiveMethodFileIndex(p)}
        phase.files=o.radixFiles
        frame.sourcePhase=phase
        frame.sourceFinal=final
    }
    expr,owner,_,ok:=frame.sourcePhase.sourceLookup(o.q,f,i.Span,func(x ast.Expr)bool{
        call,yes:=ast.Unparen(x).(*ast.CallExpr)
        if !yes||len(call.Args)!=2||call.Ellipsis.IsValid(){return false}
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
    if !ok||expr==nil||owner!=source{return bad("different actual checked source occurrence")}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok{return bad("different actual source call")}
    at,ok:=frame.calls[i.Span]
    if !ok{return bad("missing actual physical call position")}
    physical,ok:=typedIRFormatFloatCurrent(f,at)
    if !ok||!reflect.DeepEqual(physical,i){return bad("different actual physical call")}
    argTypes:=[]types.Type{valueType,types.Typ[types.Int]}
    last,budget:=-1,256
    var base int64
    for j,v:=range i.Inputs{
        n,point,ok:=o.formatFloatArgument(f,frame.arguments,i,at,call.Args[j],v,argTypes[j],j==1)
        if !ok||!o.signedParseDynamicArgument(f,frame,at,point,call.Args[j],v,argTypes[j],0,&budget,&last){
            return bad("different checked sampled argument source/order or unproved constant base")
        }
        if j==1{base=n}
    }
    if base<2||base>36{return bad("requires checked constant base 2..36")}
    return uint8(base),nil
}
