package compiler

import (
    "go/ast"
    "go/types"
)

func(l *irASTLower) functionSymbol(id IRInstanceID,n ast.Node)IRSymbolID{
    symbol,err:=l.binding.FunctionSymbol(id)
    if err!=nil||symbol==0{
        if err!=nil{l.bad(n,err.Error())}
        l.bad(n,"missing checked concrete function symbol")
    }
    return symbol
}
func(l *irASTLower) interfaceMethodSymbol(ref typedIRCallableRef,n ast.Node)IRSymbolID{
    if l.binding==nil{l.bad(n,"missing checked concrete interface method binding")}
    symbol,err:=l.binding.InterfaceMethodSymbol(ref)
    if err!=nil||symbol==0{
        if err!=nil{l.bad(n,err.Error())}
        l.bad(n,"missing checked concrete interface method symbol")
    }
    return symbol
}
func irCallableReceiverMode(mode typedIRReceiverMode)IRReceiverMode{
    switch mode{
    case typedIRCopyReceiver:return IRReceiverCopy
    case typedIRPointerReceiver:return IRReceiverPointer
    case typedIRInterfaceReceiver:return IRReceiverInterface
    case typedIRExplicitReceiver:return IRReceiverExplicit
    case typedIRConstraintReceiver:return IRReceiverConstraint
    case typedIRConstraintInterfaceReceiver:return IRReceiverConstraintInterface
    default:return IRReceiverNone
    }
}

// First-class callable values are created from the exact original typed
// expression in its concrete instance. An ordinary concrete bound
// receiver is projected and sampled now. A constraint method value
// samples the actual T here, but the dictionary-selected method
// projects its declaring receiver at invocation, after later argument
// evaluation. A method expression instead supplies its receiver then.
func(l *irASTLower) callableValue(n ast.Expr,ref typedIRCallableRef)IRValueID{
    if l.binding==nil||ref.Signature==nil{l.bad(n,"missing checked callable descriptor")}
    switch ref.Kind{
    case typedIRDirectFunction:
        s:=l.functionSymbol(ref.Instance,n)
        return l.emit(n,IRInstr{Op:IRFuncRef,Symbol:s,Instance:ref.Instance},ref.Signature)[0]
    case typedIRBoundMethod,typedIRMethodExpression:
        if !ref.DynamicInterface{
            _,native,err:=l.program.nativeMethodReceiver(ref)
            if err!=nil{l.bad(n,err.Error())}
            if native{l.bad(n,"retained native method value requires its checked callable adapter")}
        }
        var symbol IRSymbolID
        if ref.DynamicInterface{
            if ref.Origin==nil{l.bad(n,"missing checker interface method")}
            symbol=l.interfaceMethodSymbol(ref,n)
        }else{symbol=l.functionSymbol(ref.Instance,n)}
        var inputs []IRValueID
        var declaringReceiver IRTypeID
        if ref.ReceiverMode==typedIRConstraintReceiver||ref.ReceiverMode==typedIRConstraintInterfaceReceiver{
            lateInterface:=ref.ReceiverMode==typedIRConstraintInterfaceReceiver
            if ref.Kind!=typedIRBoundMethod||ref.DynamicInterface!=lateInterface||ref.Selection==nil||
                ref.Selection.Kind()!=types.MethodVal||ref.Selection.Recv()==nil||
                ref.ReceiverBase==nil||ref.ReceiverType==nil||ref.DeclaredReceiver==nil||
                !types.Identical(l.goType(ref.ReceiverBase),ref.ReceiverType){
                l.bad(n,"different checked constraint method receiver")
            }
            if lateInterface&&(ref.Instance!=0||len(ref.ReceiverPath)==0||!irRuntimeInterface(ref.DeclaredReceiver)){
                l.bad(n,"constraint interface method lacks its checked promoted dynamic receiver")
            }
            if _,param:=types.Unalias(ref.Selection.Recv()).(*types.TypeParam);!param{
                l.bad(n,"constraint method receiver lacks its original checked type parameter")
            }
            // Capture the substituted receiver value/header itself.
            // Never sample embedded fields or dereference a projected
            // declaring receiver in this constructor.
            receiver:=l.single(ref.ReceiverBase)
            if !types.Identical(l.valueTypes[receiver],ref.ReceiverType){
                l.bad(n,"constraint method receiver changed checked concrete type")
            }
            inputs=append(inputs,receiver)
            declaringReceiver=l.typeID(ref.DeclaredReceiver,n)
        }else if ref.Kind==typedIRBoundMethod{
            inputs=append(inputs,l.selectedReceiver(n,ref))
        }
        result:=l.emit(n,IRInstr{Op:IRMethodRef,Symbol:symbol,Instance:ref.Instance,Inputs:inputs,
            Receiver:irCallableReceiverMode(ref.ReceiverMode),DeclaringReceiver:declaringReceiver,
            FieldPath:append([]int(nil),ref.ReceiverPath...)},ref.Signature)[0]
        l.binding.rememberCheckedBoundMethodSite(l.fn,l.cur,len(l.current().Instrs)-1,n,ref,result)
        l.binding.rememberWorkerLocalBoundMethodSite(l.fn,l.cur,len(l.current().Instrs)-1,n,ref,result)
        l.rememberLoweredReceiverChronology(n,ref,result)
        return result
    case typedIRClosureValue:
        closure:=l.binding.Graph.Closure(ref.Closure)
        if closure==nil||closure.Literal!=ast.Unparen(n){l.bad(n,"different checked literal closure")}
        return l.closureValue(n,closure)
    default:l.bad(n,"indirect callable must lower its actual ordinary value")
    }
    return 0
}

// Both original literals and synthetic range callbacks capture actual
// lexical storage; neither translates captures to copied current values.
func(l *irASTLower) closureValue(n ast.Node,closure *typedIRClosure)IRValueID{
    if closure==nil||closure.Instance!=l.fn.Instance||closure.Package!=l.p||closure.Signature==nil||
        (closure.Literal==nil)==(closure.Range==nil){
        l.bad(n,"different checked lexical closure")
    }
    if closure.Range!=nil&&closure.Range!=n{l.bad(n,"different checked range callback")}
    symbol,err:=l.binding.ClosureSymbol(closure.ID)
    if err!=nil||symbol==0{l.bad(n,"missing concrete closure symbol")}
    sourceSlots,err:=l.binding.closureSourceCaptures(closure.ID)
    if err!=nil||len(sourceSlots)!=len(closure.Captures){l.bad(n,"different checked source closure captures")}
    slots,err:=l.binding.ClosureCaptures(closure.ID)
    target:=l.program.Function(symbol)
    if err!=nil||target==nil||l.binding.actualRangeReturnShell(closure)!=target||
        !typedIRRangeReturnIDsSame(slots,target.Captures){
        l.bad(n,"different checked closure capture shell")
    }
    // Retain the exact ordered original checker captures. Only a real
    // synthetic range callback with an authenticated nonlocal return
    // plan can append the private owner flag and original result slots.
    expected:=append([]IRSymbolID(nil),sourceSlots...)
    if plan:=l.binding.RangeReturnClosure(closure.ID);plan!=nil{
        if closure.Range==nil{l.bad(n,"ordinary literal has hidden range-return captures")}
        l.checkedRangeReturnPlan(n,plan)
        expected=typedIRRangeReturnAppendMissing(expected,plan.Flag)
        expected=typedIRRangeReturnAppendMissing(expected,plan.Results...)
    }
    if plan:=l.binding.RangeBranchClosure(closure.ID);plan!=nil{
        if closure.Range==nil{l.bad(n,"ordinary literal has hidden range branch capture")}
        l.checkedRangeBranchPlan(n,plan)
        if typedIRRangeReturnContains(expected,plan.Code){l.bad(n,"duplicate range branch control capture")}
        expected=append(expected,plan.Code)
    }
    if !typedIRRangeReturnIDsSame(expected,slots){l.bad(n,"different actual source/hidden closure capture order")}
    if target.RangeDeferOwner!=0{
        owner:=l.checkedRangeDeferOwner(n,target)
        if owner==target{
            if closure.Range!=nil{l.bad(n,"synthetic range became an independent defer owner")}
        }else if closure.Range==nil||l.checkedRangeDeferOwner(n,l.fn)!=owner{
            l.bad(n,"range callback defer capture crossed a different lexical function")
        }
    }
    // The lexical defer scope is a distinct internal callable handle,
    // not part of the source or synthetic Go Place capture list.
    var places []IRPlaceID
    for _,slot:=range slots{
        if slot==0||int(slot)>=len(l.program.Symbols){l.bad(n,"invalid capture symbol")}
        typ:=l.program.Symbols[slot].Type
        if typ==0||int(typ)>=len(l.program.Types)||l.program.Types[typ].Go==nil{l.bad(n,"invalid captured Go type")}
        places=append(places,l.variablePlace(slot,l.program.Types[typ].Go,n))
    }
    return l.emit(n,IRInstr{Op:IRMakeClosure,Symbol:symbol,Closure:closure.ID,Instance:closure.Instance,Places:places},closure.Signature)[0]
}

// Traverse the actual checker-selected promoted path. A dereferenced
// embedded pointer is sampled when traversed. The declaring receiver is
// copied, addressed or dereferenced exactly once according to its type.
func(l *irASTLower) selectedReceiver(n ast.Node,ref typedIRCallableRef)IRValueID{
    expr:=ref.ReceiverBase
    if expr==nil||ref.ReceiverType==nil||ref.DeclaredReceiver==nil||!types.Identical(l.goType(expr),ref.ReceiverType){
        l.bad(n,"receiver expression differs from checked callable")
    }
    t:=ref.ReceiverType
    begin:=typedIRStaticCallablePosition{}
    if l.cur!=0&&int(l.cur)<len(l.fn.Blocks){begin=typedIRStaticCallablePosition{l.cur,len(l.fn.Blocks[l.cur].Instrs)}}
    var place IRPlaceID
    var base IRValueID
    addressable:=l.p.Info.Types[ast.Unparen(expr)].Addressable()
    if addressable{place=l.place(expr)}else{base=l.single(expr)}
    current:=func()IRValueID{
        if place!=0{return l.load(n,place)}
        if base!=0{return base}
        l.bad(n,"receiver has no checked value");return 0
    }
    for _,index:=range ref.ReceiverPath{
        if ptr,ok:=t.Underlying().(*types.Pointer);ok{
            value:=current();t=ptr.Elem()
            place=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:value},t,n)
            base=0;addressable=true
        }
        record,ok:=t.Underlying().(*types.Struct)
        if !ok||index<0||index>=record.NumFields(){l.bad(n,"invalid checked promoted receiver field")}
        t=record.Field(index).Type()
        place=l.makePlace(IRPlace{Kind:IRPlaceField,Parent:place,Base:base,Field:[]int{index}},t,n)
        base=0
    }
    target:=ref.DeclaredReceiver
    if types.Identical(t,target){
        sampled:=current()
        // Only the actual unchanged declaring receiver path records an
        // original Value/Place. Promoted methods and implicit receiver
        // adjustment retain their separate existing source checks.
        if len(ref.ReceiverPath)==0&&types.Identical(ref.ReceiverType,target){
            l.rememberLoweredReceiverOperand(n,ref,begin,place,base,sampled,addressable)
        }
        return sampled
    }
    if ptr,ok:=t.Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),target){
        p:=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:current()},target,n)
        return l.load(n,p)
    }
    if ptr,ok:=target.Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),t)&&addressable&&place!=0{
        return l.emit(n,IRInstr{Op:IRAddress,Places:[]IRPlaceID{place}},target)[0]
    }
    l.bad(n,"actual receiver cannot become checked declaring receiver")
    return 0
}

func(l *irASTLower) invokeResolved(n *ast.CallExpr,want int,op IROp,ref typedIRCallableRef)[]IRValueID{
    if ref.Signature==nil{l.bad(n,"missing checked concrete call signature")}
    var symbol IRSymbolID
    var callee,receiver IRValueID
    var instance IRInstanceID
    var receiverMode IRReceiverMode
    var fieldPath []int
    switch ref.Kind{
    case typedIRDirectFunction:
        symbol=l.functionSymbol(ref.Instance,n);instance=ref.Instance
    case typedIRBoundMethod:
        if ref.ReceiverMode==typedIRConstraintInterfaceReceiver{
            // A promoted dynamic constraint dispatch still samples T
            // before its actual arguments. Its callable projects the
            // reached interface only at invocation, never here on the
            // immediate-direct or deferred call path.
            callee=l.callableValue(n.Fun,ref)
        }else if ref.DynamicInterface&&op==IRCall{
            // Direct interface method dispatch occurs at the call, after
            // sampling the receiver and evaluating actual arguments.
            if ref.Origin==nil{l.bad(n,"missing interface method identity")}
            receiver=l.selectedReceiver(n,ref)
            symbol=l.interfaceMethodSymbol(ref,n)
            op=IRCallInterface
            receiverMode=IRReceiverInterface
        }else if op==IRCall||op==IRDefer{
            var receiverType types.Type
            var native bool
            var err error
            if op==IRCall{
                receiverType,native,err=l.program.nativeMethodReceiver(ref)
            }else{
                // Only an authenticated deferred testing logging
                // provider keeps the actual opaque *T receiver.
                // Other deferred bound methods retain the existing
                // ordinary sampled callable path.
                receiverType,native,err=testingDeferredNativeReceiver(l.program,ref)
            }
            if err!=nil{l.bad(n,err.Error())}
            if native{
                // An authoritative native provider owns the opaque
                // original receiver (e.g. a real testing.T handle).
                // Preserve its actual evaluation and selection, never
                // fabricate/project the provider's private Go fields.
                if ref.ReceiverBase==nil||receiverType==nil||!types.Identical(l.goType(ref.ReceiverBase),receiverType){
                    l.bad(n,"native adapter receiver differs from checked original type")
                }
                receiver=l.single(ref.ReceiverBase)
                if !types.Identical(l.valueTypes[receiver],receiverType){l.bad(n,"native receiver evaluation changed checked type")}
                symbol=l.functionSymbol(ref.Instance,n);instance=ref.Instance
                receiverMode=IRReceiverCopy
                if _,pointer:=receiverType.Underlying().(*types.Pointer);pointer{receiverMode=IRReceiverPointer}
                fieldPath=append([]int(nil),ref.ReceiverPath...)
                if op==IRDefer&&len(fieldPath)!=0{
                    // A deferred canonical opaque promoted method has
                    // already sampled its original receiver. Formation
                    // must check the real provider's implicit projection
                    // before evaluating any call operands; do not defer
                    // this check into the eventual LIFO invocation.
                    // This is an explicit provider-owned effect, not a
                    // private-field projection or a panic/recover grant.
                    l.emit(n,IRInstr{Op:IRNativeReceiverGuard,Symbol:symbol,Instance:instance,
                        Inputs:[]IRValueID{receiver},Receiver:receiverMode,
                        FieldPath:append([]int(nil),fieldPath...),Type:l.typeID(receiverType,n)})
                }
            }else{callee=l.callableValue(n.Fun,ref)}
        }else{
            // Other bound callable forms retain their ordinary
            // sampled receiver; no opaque provider authority here.
            callee=l.callableValue(n.Fun,ref)
        }
    case typedIRMethodExpression,typedIRClosureValue:
        // A method expression projects its explicit receiver inside the
        // invoked callable, not before evaluation of subsequent arguments.
        callee=l.callableValue(n.Fun,ref)
    case typedIRIndirectFunction:
        callee=l.single(n.Fun)
    default:l.bad(n,"unknown actual callable kind")
    }
    args:=l.callArguments(n,ref.Signature)
    if receiver!=0{args=append([]IRValueID{receiver},args...)}
    var results []types.Type
    if want!=0&&op!=IRDefer{
        for i:=0;i<ref.Signature.Results().Len();i++{results=append(results,ref.Signature.Results().At(i).Type())}
    }
    return l.emit(n,IRInstr{Op:op,Symbol:symbol,Callee:callee,Instance:instance,Inputs:args,
        Receiver:receiverMode,FieldPath:fieldPath,Type:l.typeID(ref.Signature,n),Ellipsis:n.Ellipsis.IsValid()},results...)
}

// Normalize a real Go variadic invocation to its final slice formal.
// Non-spread arguments allocate one fresh visible backing; no trailing
// elements means a nil slice. Explicit spread retains its sampled header.
func(l *irASTLower) callArguments(n *ast.CallExpr,sig *types.Signature)[]IRValueID{
    if sig==nil{l.bad(n,"missing concrete argument signature")}
    spread:=n.Ellipsis.IsValid()
    var values []IRValueID
    for i,a:=range n.Args{
        if len(n.Args)==1&&!spread{
            if tuple,ok:=l.goType(a).(*types.Tuple);ok{
                values=append(values,l.expr(a,tuple.Len())...);continue
            }
        }
        values=append(values,l.contextualValue(a,irCallParameter(sig,i,spread)))
    }
    count:=sig.Params().Len()
    if !sig.Variadic(){
        if spread||len(values)!=count{l.bad(n,"checked nonvariadic argument arity")}
        for i,v:=range values{values[i]=l.coerce(n,v,sig.Params().At(i).Type())}
        return values
    }
    if count==0||len(values)<count-1||spread&&len(values)!=count{l.bad(n,"checked variadic argument arity")}
    for i:=0;i<count-1;i++{values[i]=l.coerce(n,values[i],sig.Params().At(i).Type())}
    last:=sig.Params().At(count-1).Type()
    if spread{
        values[count-1]=l.coerce(n,values[count-1],last)
        return values
    }
    slice,_:=last.Underlying().(*types.Slice)
    if slice==nil{l.bad(n,"variadic formal has no checked slice type")}
    out:=append([]IRValueID(nil),values[:count-1]...)
    extras:=values[count-1:]
    if len(extras)==0{return append(out,l.emit(n,IRInstr{Op:IRZero},last)[0])}
    positions:=make([][]int,len(extras))
    for i,v:=range extras{extras[i]=l.coerce(n,v,slice.Elem());positions[i]=[]int{i}}
    packed:=l.emit(n,IRInstr{Op:IRComposite,Inputs:extras,CompositeKeys:positions,Index:len(extras)},last)[0]
    return append(out,packed)
}
