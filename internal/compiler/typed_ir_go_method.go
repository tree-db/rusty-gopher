package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A checked value receiver is sampled before ordinary actual arguments;
// it isn't a retained Rc method callable, and no receiver address is
// shared with the OS worker. Implicit dereference to a value receiver
// follows the existing checked selectedReceiver path.
func(l *irASTLower) goMethodStmt(x *ast.GoStmt,ref typedIRCallableRef){
    reject:="go method invocation requires a direct checked by-value receiver"
    selector,_:=ast.Unparen(x.Call.Fun).(*ast.SelectorExpr)
    if ref.Kind!=typedIRBoundMethod||ref.Origin==nil||ref.Instance==0||ref.Closure!=0||
        ref.DynamicInterface||ref.ReceiverMode!=typedIRCopyReceiver||len(ref.ReceiverPath)!=0||
        ref.Signature==nil||ref.Signature.Recv()!=nil||ref.Signature.Variadic()||x.Call.Ellipsis.IsValid()||
        ref.DeclaredReceiver==nil||selector==nil||ref.Selection==nil||
        l.p.Info.Selections[selector]!=ref.Selection||ref.Selection.Kind()!=types.MethodVal{
        l.bad(x,reject)
    }
    if _,pointer:=ref.DeclaredReceiver.Underlying().(*types.Pointer);pointer{l.bad(x,reject)}
    if typedIRGoMethodNeedsCaptureSchedule(l.p,x.Call,ref.ReceiverBase,ref.ReceiverType){
        l.bad(x,"go value receiver evaluation order with effectful arguments needs a checked capture schedule")
    }
    receiver:=l.selectedReceiver(x.Call,ref)
    if !types.Identical(l.valueTypes[receiver],ref.DeclaredReceiver){l.bad(x,reject)}
    args:=append([]IRValueID{receiver},l.callArguments(x.Call,ref.Signature)...)
    l.emit(x.Call,IRInstr{Op:IRGoMethod,Symbol:l.functionSymbol(ref.Instance,x.Call),
        Instance:ref.Instance,Receiver:IRReceiverCopy,Inputs:args,Type:l.typeID(ref.Signature,x.Call)})
}

// Go orders evaluated calls/receives, but an ordinary addressable
// receiver load relative to an argument call can be delayed by the
// actual Go compiler. Until we own that capture schedule, do not claim
// an early receiver snapshot is equivalent when an argument may alter
// its storage. A computed by-value receiver has no such alias; calls in
// that receiver expression remain in lexical evaluation order.
func typedIRGoMethodNeedsCaptureSchedule(pkg *Package,call *ast.CallExpr,receiver ast.Expr,receiverType types.Type)bool{
    if pkg==nil||pkg.Info==nil||call==nil||receiver==nil||receiverType==nil{return true}
    tv,known:=pkg.Info.Types[ast.Unparen(receiver)]
    if !known{return true}
    _,pointer:=receiverType.Underlying().(*types.Pointer)
    for _,arg:=range call.Args{
        effect:=false
        ast.Inspect(arg,func(n ast.Node)bool{
            if n==nil||effect{return false}
            if expr,ok:=n.(ast.Expr);ok{
                if checked,ok:=pkg.Info.Types[expr];ok&&checked.Value!=nil{return false}
            }
            switch x:=n.(type){
            case *ast.FuncLit:return false // forming a literal does not invoke its body
            case *ast.CallExpr:effect=true
            case *ast.UnaryExpr:if x.Op==token.ARROW{effect=true}
            }
            return !effect
        })
        if effect{
            // Nonaddressable is not enough: map indexes, type assertions
            // and composites with mutable reads can still observe a
            // delayed operand read. Only actual evaluated direct calls
            // returning independent values or checked constant values
            // have the required source-order/independence proof here.
            if pointer||tv.Addressable(){return true}
            return !typedIRIndependentGoReceiver(pkg,ast.Unparen(receiver))
        }
    }
    return false
}

func typedIRConstantGoReceiver(pkg *Package,expr ast.Expr)bool{
    if expr==nil{return false}
    expr=ast.Unparen(expr)
    if checked,ok:=pkg.Info.Types[expr];ok&&checked.Value!=nil{return true}
    literal,ok:=expr.(*ast.CompositeLit)
    if !ok{return false}
    if _,known:=pkg.Info.Types[literal];!known{return false}
    for _,element:=range literal.Elts{
        value:=element
        if entry,ok:=element.(*ast.KeyValueExpr);ok{
            key:=ast.Unparen(entry.Key)
            if checked,ok:=pkg.Info.Types[key];!ok||checked.Value==nil{
                id,_:=key.(*ast.Ident)
                if id==nil{return false}
                field,_:=pkg.Info.Uses[id].(*types.Var)
                if field==nil||!field.IsField(){return false}
            }
            value=entry.Value
        }
        if !typedIRConstantGoReceiver(pkg,value){return false}
    }
    return true
}

func typedIRIndependentGoReceiver(pkg *Package,expr ast.Expr)bool{
    if typedIRConstantGoReceiver(pkg,expr){return true}
    call,ok:=expr.(*ast.CallExpr)
    if !ok{return false}
    checked,known:=pkg.Info.Types[ast.Unparen(call.Fun)]
    if !known||checked.IsType()||checked.Type==nil{return false}
    sig,ok:=checked.Type.Underlying().(*types.Signature)
    if !ok||sig.Results().Len()!=1{return false}
    switch fun:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:
        _,ok:=pkg.Info.Uses[fun].(*types.Func)
        return ok
    case *ast.SelectorExpr:
        // Package-qualified direct calls only; a dynamic/retained
        // method receiver expression needs its own scheduling proof.
        if pkg.Info.Selections[fun]!=nil{return false}
        _,ok:=pkg.Info.Uses[fun.Sel].(*types.Func)
        return ok
    default:return false
    }
}

func verifyTypedIRGoMethodInstruction(p *IRProgram,owner *IRFunction,i IRInstr)error{
    bad:=func()error{return fmt.Errorf("go method invocation differs from the actual checked by-value receiver descriptor")}
    if i.Op!=IRGoMethod||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverCopy||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Results)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0||
        len(i.Inputs)==0{return bad()}
    target:=p.Function(i.Symbol)
    symbol:=p.Symbols[i.Symbol]
    if target==nil||target.Symbol!=i.Symbol||target.Instance!=i.Instance||symbol.Kind!=IRSymbolFunc||
        symbol.External||target.InitOwner||target.Decl==nil||target.Body==nil||
        target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||len(target.Captures)!=0||
        target.Closure!=0||target.ManualAdapter!=0||target.localResource!=nil{return bad()}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types){return nil}
        return p.Types[id].Go
    }
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(owner.Values){return nil}
        return typ(owner.Values[id].Type)
    }
    t,methodType:=typ(i.Type),typ(target.Signature)
    if t==nil||methodType==nil||!types.Identical(t,methodType){return bad()}
    // Canonical Go signature type identity deliberately ignores receivers.
    // Use it only for ordinary params/results. The actual receiver is
    // independently authenticated by the concrete binding below.
    sig,ok:=t.Underlying().(*types.Signature)
    if !ok||sig.Variadic()||len(i.Inputs)!=1+sig.Params().Len()||
        len(target.Params)!=sig.Params().Len(){return bad()}
    origin,_:=symbol.Object.(*types.Func)
    if origin==nil{return bad()}
    originalSig,_:=origin.Origin().Type().(*types.Signature)
    if originalSig==nil||originalSig.Recv()==nil||p.Symbols[target.Receiver].Object!=originalSig.Recv(){return bad()}
    receiver:=typ(p.Symbols[target.Receiver].Type)
    if receiver==nil||!types.Identical(receiver,valueType(i.Inputs[0])){return bad()}
    if _,pointer:=receiver.Underlying().(*types.Pointer);pointer{return bad()}
    for n,v:=range i.Inputs[1:]{
        if target.Params[n]==0||int(target.Params[n])>=len(p.Symbols){return bad()}
        parameter:=sig.Params().At(n).Type()
        if !types.Identical(valueType(v),parameter)||!types.Identical(typ(p.Symbols[target.Params[n]].Type),parameter){return bad()}
    }
    if typedIRGoMethodSource(p,owner,i)==nil{return bad()}
    return nil
}

// A physical original GoStmt owns this exact checked selection. A
// separately evaluated nested argument call is not the spawned method.
func typedIRGoMethodSource(p *IRProgram,owner *IRFunction,i IRInstr)*ast.CallExpr{
    if i.Span.File==0||int(i.Span.File)>=len(p.Files)||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil}
    file:=p.Files[i.Span.File]
    pkg:=p.SourcePackage(owner.Package)
    origin,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
    if !ok||origin==nil||pkg==nil||pkg.Info==nil||file.Package!=owner.Package||file.AST==nil{return nil}
    var call *ast.CallExpr
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        g,ok:=n.(*ast.GoStmt)
        if !ok||g.Call==nil||p.SpanNode(g.Call)!=i.Span{return true}
        selector,_:=ast.Unparen(g.Call.Fun).(*ast.SelectorExpr)
        if selector==nil{return true}
        sel:=pkg.Info.Selections[selector]
        if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1{return true}
        selected,_:=sel.Obj().(*types.Func)
        if selected!=nil&&selected.Origin()==origin.Origin(){count++;call=g.Call}
        return true
    })
    if count!=1{return nil}
    return call
}

// Join the canonical signature row to the concrete actual graph method
// instance and original checker-owned caller selection, including the
// separately stored actual declaring receiver type.
func verifyTypedIRGoMethodBinding(b *typedIRInstanceBindings,owner *IRFunction,i IRInstr)error{
    if b==nil||b.Program==nil||b.Graph==nil{return fmt.Errorf("missing concrete Go method invocation binding")}
    p:=b.Program
    if err:=verifyTypedIRGoMethodInstruction(p,owner,i);err!=nil{return err}
    target:=p.Function(i.Symbol)
    call:=typedIRGoMethodSource(p,owner,i)
    source,parent:=typedIRMethodSiteSourceOwner(b,owner,call)
    if source!=p.SourcePackage(owner.Package)||parent!=b.Graph.Instance(owner.Instance){
        return fmt.Errorf("different actual Go method invocation caller")
    }
    ref,ok:=b.Graph.Resolve(owner.Instance,call.Fun)
    concrete:=b.Graph.Instance(i.Instance)
    receiver:=p.Types[p.Symbols[target.Receiver].Type].Go
    if !ok||ref.Kind!=typedIRBoundMethod||ref.ReceiverMode!=typedIRCopyReceiver||
        ref.DynamicInterface||len(ref.ReceiverPath)!=0||ref.Instance!=i.Instance||ref.Origin==nil||
        ref.Signature==nil||ref.Signature.Recv()!=nil||!types.Identical(ref.Signature,p.Types[i.Type].Go)||
        ref.DeclaredReceiver==nil||!types.Identical(ref.DeclaredReceiver,receiver)||
        concrete==nil||concrete.Origin!=ref.Origin||concrete.Signature==nil||
        concrete.Signature.Recv()==nil||!types.Identical(concrete.Signature.Recv().Type(),receiver)||
        !types.Identical(concrete.Signature,p.Types[target.Signature].Go)||b.functions[concrete.ID]!=i.Symbol{
        return fmt.Errorf("different concrete Go method receiver or selected instance")
    }
    if typedIRGoMethodNeedsCaptureSchedule(source,call,ref.ReceiverBase,ref.ReceiverType){
        return fmt.Errorf("go value receiver evaluation order with effectful arguments needs a checked capture schedule")
    }
    return nil
}
