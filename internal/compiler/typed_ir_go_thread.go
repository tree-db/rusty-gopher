package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
)

// Use the same actual concrete call binding and Go argument sampling as
// an ordinary invocation. The first thread scope deliberately admits
// direct generated functions only, never a remembered source name.
func(l *irASTLower) goStmt(x *ast.GoStmt){
    if l.binding==nil||x.Call==nil{l.bad(x,"go invocation requires a direct checked generated function")}
    ref,ok:=l.binding.Graph.Resolve(l.fn.Instance,x.Call.Fun)
    if ok&&ref.Kind==typedIRBoundMethod{l.goMethodStmt(x,ref);return}
    if ok&&ref.Kind==typedIRClosureValue{l.goClosureStmt(x,ref);return}
    if ok&&ref.Kind==typedIRIndirectFunction{
        _,proved:=typedIRGoIndirectParameter(l.program,l.fn,x.Call)
        if !proved{
            global,ok:=typedIRGoGlobalSource(l.program,l.fn,x.Call)
            proved=ok&&typedIRGoGlobalIdentical(global.signature,ref.Signature)
        }
        if !proved||ref.Signature==nil||ref.Signature.Variadic()||ref.Signature.Recv()!=nil||x.Call.Ellipsis.IsValid(){
            // Some unsupported builtin/non-variable callees are classified
            // as indirect by the checked graph. Retain their established
            // direct-function diagnostic; the parameter-specific reason
            // applies only to an actual checked callable variable.
            ident,_:=ast.Unparen(x.Call.Fun).(*ast.Ident)
            if ident==nil{l.bad(x,"go invocation requires a direct checked generated function")}
            if _,variable:=l.p.Info.Uses[ident].(*types.Var);!variable{l.bad(x,"go invocation requires a direct checked generated function")}
            l.bad(x,"go indirect invocation requires an immutable checked function parameter")
        }
        l.invokeResolved(x.Call,0,IRGoIndirect,ref)
        return
    }
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||ref.Instance==0||
        ref.Signature==nil||ref.Signature.Variadic()||ref.Signature.Recv()!=nil||
        ref.Closure!=0||ref.DynamicInterface||x.Call.Ellipsis.IsValid(){
        l.bad(x,"go invocation requires a direct checked generated function")
    }
    l.invokeResolved(x.Call,0,IRGo,ref)
}

func verifyTypedIRGoInstruction(p *IRProgram,owner *IRFunction,i IRInstr)error{
    bad:=func()error{return fmt.Errorf("go invocation differs from the actual checked direct function descriptor")}
    if i.Op!=IRGo||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Results)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return bad()}
    target:=p.Function(i.Symbol)
    symbol:=p.Symbols[i.Symbol]
    if target==nil||target.Symbol!=i.Symbol||target.Instance!=i.Instance||symbol.Kind!=IRSymbolFunc||
        symbol.External||target.InitOwner||target.Decl==nil||target.Decl.Recv!=nil||target.Body==nil||target.Receiver!=0||
        len(target.Captures)!=0||target.Closure!=0||target.ManualAdapter!=0||target.localResource!=nil{return bad()}
    // A canonical signature TypeID intentionally follows types.Identical,
    // which ignores receiver identity. Its first representative may be a
    // method even for an ordinary receiverless callable. Authenticate the
    // actual original checked declaration/symbol; use the interned row only
    // for callable parameter/result shape.
    origin,ok:=symbol.Object.(*types.Func)
    source:=p.SourcePackage(target.Package)
    if !ok||origin==nil||origin.Origin()!=origin||source==nil||source.Info==nil||source.Type!=origin.Pkg()||
        target.Decl.Name==nil||source.Info.Defs[target.Decl.Name]!=origin{return bad()}
    declared,ok:=origin.Type().(*types.Signature)
    if !ok||declared.Recv()!=nil||declared.Variadic(){return bad()}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types){return nil}
        return p.Types[id].Go
    }
    t:=typ(i.Type)
    if t==nil||!types.Identical(t,typ(target.Signature)){return bad()}
    sig,ok:=t.Underlying().(*types.Signature)
    if !ok||sig.Variadic()||len(i.Inputs)!=sig.Params().Len()||
        len(i.Inputs)!=len(target.Params){return bad()}
    for n,v:=range i.Inputs{
        if v==0||int(v)>=len(owner.Values)||target.Params[n]==0||int(target.Params[n])>=len(p.Symbols){return bad()}
        parameter:=sig.Params().At(n).Type()
        if !types.Identical(typ(owner.Values[v].Type),parameter)||
            !types.Identical(typ(p.Symbols[target.Params[n]].Type),parameter){return bad()}
    }
    return nil
}

// Cross-thread argument values may be copied primitive/by-value data or
// actual channel identities whose element has the same structural proof.
// Rc-based Go pointers, slices, maps, dynamic interfaces and callables
// have no Send grant. Rust's own spawn Send bound is still a final check.
func typedIRThreadValue(t types.Type,active map[types.Type]bool)bool{
    if t==nil||active[t]{return false}
    active[t]=true
    defer delete(active,t)
    switch v:=t.Underlying().(type){
    case *types.Basic:
        if v.Info()&types.IsUntyped!=0||v.Kind()==types.UnsafePointer{return false}
        return v.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
    case *types.Array:return typedIRThreadValue(v.Elem(),active)
    case *types.Struct:
        for n:=0;n<v.NumFields();n++{if !typedIRThreadValue(v.Field(n).Type(),active){return false}}
        return true
    case *types.Chan:return typedIRThreadValue(v.Elem(),active)
    default:return false
    }
}

func typedIRGoArgumentsSend(p *IRProgram,owner *IRFunction,i IRInstr)bool{
    return typedIRGoArgumentsSendWithShared(p,owner,i,nil)
}
func typedIRGoArgumentsSendWithShared(p *IRProgram,owner *IRFunction,i IRInstr,shared *typedIRSharedPointerPlan)bool{
    return typedIRGoArgumentsSendWithProfiles(p,owner,i,shared,false)
}
func typedIRGoArgumentsSendWithProfiles(p *IRProgram,owner *IRFunction,i IRInstr,shared *typedIRSharedPointerPlan,complexChannel bool)bool{
    if p==nil||owner==nil||(complexChannel&&(shared!=nil||p.Function(owner.Symbol)!=owner||i.Op!=IRGo)){return false}
    for _,v:=range i.Inputs{
        if v==0||int(v)>=len(owner.Values){return false}
        id:=owner.Values[v].Type
        if id==0||int(id)>=len(p.Types){return false}
        if !typedIRThreadValue(p.Types[id].Go,map[types.Type]bool{}){
            if complexChannel{
                if _,ok:=typedIRDirectComplexChannel(p.Types[id].Go);ok{continue}
                return false
            }
            if shared==nil||shared.program!=p||!shared.values[id]||!shared.permits(p.Types[id].Go,true){return false}
        }
    }
    return true
}

// A generated worker creates its own Go Place cells inside its OS
// thread. Its transitive actual invocation graph may not access shared
// source globals, opaque native bodies, captured callbacks or unproved
// effects; the existing Rc storage implementation is not thread safe.
// A whitelist fails closed when future IR operations are introduced.
func typedIRGoWorkerGraph(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,schedulers ...*typedIRRuntimeTargetProvider)error{
    return typedIRGoWorkerGraphWithShared(p,root,valueReceiver,closureRoot,bindings,nil,schedulers...)
}
func typedIRGoWorkerGraphWithShared(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,schedulers ...*typedIRRuntimeTargetProvider)error{
    return typedIRGoWorkerGraphWithProfiles(p,root,valueReceiver,closureRoot,bindings,shared,false,schedulers...)
}
func typedIRGoWorkerGraphWithProfiles(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,complexChannel bool,schedulers ...*typedIRRuntimeTargetProvider)error{
    return typedIRGoWorkerGraphWithFrozenArrays(p,root,valueReceiver,closureRoot,bindings,shared,complexChannel,nil,schedulers...)
}
func typedIRGoWorkerGraphWithFrozenArrays(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,complexChannel bool,frozen *typedIRFrozenArrayPlan,schedulers ...*typedIRRuntimeTargetProvider)error{
    return typedIRGoWorkerGraphWithSharedScalarArrays(p,root,valueReceiver,closureRoot,bindings,shared,complexChannel,frozen,nil,schedulers...)
}
func typedIRGoWorkerGraphWithSharedScalarArrays(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,complexChannel bool,frozen *typedIRFrozenArrayPlan,scalarArrays *typedIRSharedScalarArrayPlan,schedulers ...*typedIRRuntimeTargetProvider)error{
    return typedIRGoWorkerGraphWithWaitGroup(p,root,valueReceiver,closureRoot,bindings,shared,complexChannel,frozen,scalarArrays,nil,schedulers...)
}

func typedIRGoWorkerGraphWithWaitGroup(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,complexChannel bool,frozen *typedIRFrozenArrayPlan,scalarArrays *typedIRSharedScalarArrayPlan,waitGroup *typedIRWaitGroupProvider,schedulers ...*typedIRRuntimeTargetProvider)error{
    var atomics *preparedTypedIRStock
    if waitGroup!=nil&&waitGroup.transaction!=nil&&waitGroup.transaction.atomics!=nil&&waitGroup.transaction.atomics.int32Plan!=nil{atomics=waitGroup.transaction}
    return typedIRGoWorkerGraphWithAtomicInt32(p,root,valueReceiver,closureRoot,bindings,shared,complexChannel,frozen,scalarArrays,waitGroup,atomics,schedulers...)
}

// Direct int32 atomic ownership is already a complete ordinary checked
// source/physical plan. It does not require a WaitGroup to authenticate
// a global AtomicI32 location, or a private sampled scalar field.
// Only the exact finalized stock transaction may supply that plan.
func typedIRGoWorkerGraphWithAtomicInt32(p *IRProgram,root *IRFunction,valueReceiver,closureRoot bool,bindings *typedIRInstanceBindings,shared *typedIRSharedPointerPlan,complexChannel bool,frozen *typedIRFrozenArrayPlan,scalarArrays *typedIRSharedScalarArrayPlan,waitGroup *typedIRWaitGroupProvider,atomicStock *preparedTypedIRStock,schedulers ...*typedIRRuntimeTargetProvider)error{
    if waitGroup!=nil&&(waitGroup.transaction==nil||waitGroup.transaction.program!=p||!waitGroup.workers[root]||root==nil||(root.Receiver!=0)!=valueReceiver||closureRoot!=waitGroup.literal||shared!=nil||frozen!=nil||scalarArrays!=nil||complexChannel){return fmt.Errorf("different checked global WaitGroup worker ownership")}
    var atomic32 *typedIRAtomicInt32Plan
    if atomicStock!=nil{
        if !atomicStock.matches(p,atomicStock.owner)||atomicStock.bindings!=bindings||atomicStock.atomics==nil||
            atomicStock.atomics.program!=p||atomicStock.atomics.profile!=p.StockProfile||atomicStock.atomics.bindings!=bindings||atomicStock.atomics.int32Plan==nil||
            root==nil||closureRoot||shared!=nil||frozen!=nil||scalarArrays!=nil||complexChannel||
            waitGroup!=nil&&waitGroup.transaction!=atomicStock{return fmt.Errorf("different checked direct int32 atomic worker ownership")}
        atomic32=atomicStock.atomics.int32Plan
        if atomic32.program!=p||atomic32.bindings!=bindings||atomic32.stock==nil||atomic32.stock.Path()!="sync/atomic"||!atomic32.stock.Complete()||atomic32.stock!=atomicStock.atomics.stock||
            bindings==nil||bindings.Program!=p||bindings.Graph==nil{return fmt.Errorf("different checked direct int32 atomic worker plan")}
    }
    if waitGroup!=nil&&waitGroup.transaction.atomics!=nil&&waitGroup.transaction.atomics.int32Plan!=atomic32{
        return fmt.Errorf("different combined WaitGroup and int32 atomic worker ownership")
    }
    if scalarArrays!=nil&&(scalarArrays.program!=p||scalarArrays.worker!=root||shared!=nil||frozen!=nil||complexChannel||valueReceiver||closureRoot){return fmt.Errorf("different checked shared scalar array worker")}
    if frozen!=nil&&(frozen.program!=p||!frozen.worker(root)||valueReceiver||closureRoot||shared!=nil){return fmt.Errorf("different actual frozen-array worker authority")}
    if complexChannel&&(shared!=nil||valueReceiver||closureRoot){return fmt.Errorf("different or unsupported direct complex-channel worker authority")}
    if shared!=nil&&(shared.program!=p||valueReceiver||(closureRoot&&(!shared.emptyInterface||root==nil||shared.spawned[root.Symbol]!=root))){return fmt.Errorf("different or unsupported shared worker authority")}

    if len(schedulers)>1{return fmt.Errorf("multiple runtime scheduler authorities")}
    var scheduler *typedIRRuntimeTargetProvider
    if len(schedulers)==1{scheduler=schedulers[0]}
    if atomic32!=nil&&scheduler!=nil{return fmt.Errorf("different direct int32 atomic worker scheduler ownership")}
    if scalarArrays!=nil{
        if scalarArrays.dynamic==nil&&scheduler!=nil{return fmt.Errorf("conflicting shared scalar array scheduler ownership")}
        if scalarArrays.dynamic!=nil&&(scalarArrays.dynamic.program!=p||scalarArrays.dynamic.scheduler!=scheduler){return fmt.Errorf("different checked dynamic shared array scheduler ownership")}
    }
    if scheduler!=nil&&(scheduler.program!=p||scheduler.scheduler==nil||complexChannel||frozen!=nil){return fmt.Errorf("different prepared Go worker scheduler authority")}
    // Only the complete ordinary generated source closure can prove
    // local callable origins. In particular no unsafe, foreign/native,
    // interface/opaque owner or unknown root may supply a callable.
    localScope:=frozen==nil&&!complexChannel&&bindings!=nil&&bindings.Program==p&&bindings.Graph!=nil&&typedIRConcurrentSelectScopeWithRuntime(p,scheduler)
    type frameKey struct{symbol IRSymbolID;receiver,literal,local bool}
    type directEdge struct{owner *IRFunction;op IRInstr}
    seenThreads:=map[frameKey]bool{}
    var thread func(*IRFunction,bool,bool)error
    thread=func(threadRoot *IRFunction,rootReceiver,rootLiteral bool)error{
        if threadRoot==nil{return fmt.Errorf("go worker requires a direct generated body without captures or opaque/deferred ownership")}
        if shared!=nil&&rootLiteral&&(!shared.emptyInterface||shared.spawned[threadRoot.Symbol]!=threadRoot){return fmt.Errorf("different actual shared spawned literal owner")}
        threadKey:=frameKey{threadRoot.Symbol,rootReceiver,rootLiteral,false}
        if seenThreads[threadKey]{return nil}
        seenThreads[threadKey]=true
        seen:=map[frameKey]bool{}
        var formations,indirect []*types.Signature
        var directEdges []directEdge
        usesLocal:=false
        var visit func(*IRFunction,bool,bool,bool)error
        visit=func(fn *IRFunction,allowReceiver,literal,localLiteral bool)error{
            if fn==nil||fn.Symbol==0||p.Function(fn.Symbol)!=fn||fn.Body==nil||fn.InitOwner||
                (fn.Receiver!=0)!=allowReceiver||
                (!literal&&(fn.Decl==nil||fn.Closure!=0||len(fn.Captures)!=0))||
                (literal&&(allowReceiver||fn.Decl!=nil||fn.Closure==0))||
                fn.ManualAdapter!=0||fn.localResource!=nil||fn.RangeDeferOwner!=0||len(fn.Blocks)<2||
                fn.Entry==0||int(fn.Entry)>=len(fn.Blocks)||len(fn.Places)==0{
                return fmt.Errorf("go worker requires a direct generated body without captures or opaque/deferred ownership")
            }
            if localLiteral||len(fn.CapturedCells)!=0{
                if !localScope||!typedIRWorkerLocalCells(bindings,fn){
                    return fmt.Errorf("go worker requires a direct generated body without captures or opaque/deferred ownership")
                }
                usesLocal=true
            }
            key:=frameKey{fn.Symbol,allowReceiver,literal,localLiteral}
            if seen[key]{return nil};seen[key]=true
            checkSymbol:=func(id IRSymbolID)error{
                if id==0{return nil}
                if int(id)>=len(p.Symbols){return fmt.Errorf("go worker has invalid checked symbol")}
                s:=p.Symbols[id]
                if s.Kind==IRSymbolVar&&(s.Global||s.External){
                    if shared!=nil&&shared.workerGlobals!=nil {
                        if !shared.workerGlobals.frozen.root(fn,id){return fmt.Errorf("worker cannot access parent-only source global")}
                        return nil
                    }
                    if frozen!=nil{
                        if !frozen.root(fn,id){return fmt.Errorf("go worker accesses an unproved frozen source global")};return nil
                    }
                    if scalarArrays.workerRoot(fn,id)||waitGroup.workerRoot(fn,id)||atomic32.workerRoot(fn,id){return nil}
                    if _,shared:=typedIRProveSharedChannelGlobal(p,id);!shared||complexChannel{return fmt.Errorf("go worker accesses shared source global storage")}
                }
                return nil
            }
            for _,place:=range fn.Places[1:]{if err:=checkSymbol(place.Symbol);err!=nil{return err}}
            for _,block:=range fn.Blocks[1:]{
                switch block.Term.Kind{
                case IRJump,IRBranch,IRReturn,IRUnreachable:
                default:return fmt.Errorf("go worker has an unproved terminator")
                }
                for index,i:=range block.Instrs{
                    if err:=checkSymbol(i.Symbol);err!=nil{return err}
                    if waitGroup.ownsInstruction(fn,block.ID,index,i){continue}
                    if atomic32!=nil{
                        site:=typedIRRecoverSite{owner:fn,block:block.ID,index:index}
                        receipt,known:=atomic32.calls[site]
                        if !known{receipt,known=atomic32.addresses[site]}
                        if known{
                            if !atomic32.ownsInstruction(fn,block.ID,index,i)||!atomic32.currentPlaces(irRustEmitter{p:p,fn:fn},receipt){
                                return fmt.Errorf("different actual checked direct int32 atomic worker site")
                            }
                            continue
                        }
                    }
                    switch i.Op{
                    case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,
                        IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,
                        IRRangeInit,IRRangeNext,IRComposite,IRMapLookup,IRDelete,IRClear,IRIsNil,IRChanSend,IRChanRecv:
                        // Existing checked local operations. No new
                        // box/interface/unsafe/native effect is admitted.
                    case IRBox,IRTypeAssert:
                        if _,ok:=shared.interfaceBinding(fn,i);!ok{return fmt.Errorf("go worker has an unproved finite shared interface effect")}
                    case IRSelectCommit:
                        if frozen!=nil{return fmt.Errorf("frozen-array worker does not admit select")}
                        if complexChannel{return fmt.Errorf("direct complex-channel worker does not admit select")}
                        if err:=shared.verifySelectSite(p,fn,i);err!=nil{return err}
                    case IRFuncRef,IRMethodRef,IRMakeClosure:
                        if !localScope{return fmt.Errorf("go worker requires an unproved operation/effect %d",i.Op)}
                        usesLocal=true
                        var target *IRFunction
                        var sig *types.Signature
                        var err error
                        switch i.Op{
                        case IRFuncRef:target,sig,err=typedIRWorkerLocalFuncRef(bindings,fn,i)
                        case IRMethodRef:target,sig,err=typedIRWorkerLocalMethod(bindings,fn,i)
                        case IRMakeClosure:target,sig,err=typedIRWorkerLocalClosure(bindings,fn,i)
                        }
                        if err!=nil{return err}
                        formations=append(formations,sig)
                        // Every concrete local formation, even if not
                        // invoked on this execution, closes its actual
                        // generated body's effects in the same thread.
                        if err:=visit(target,i.Op==IRMethodRef,i.Op==IRMakeClosure,i.Op==IRMakeClosure);err!=nil{return err}
                    case IRCall:
                        if i.Callee!=0{
                            if !localScope{return fmt.Errorf("go worker has an indirect or receiver invocation")}
                            sig,err:=typedIRWorkerLocalIndirect(bindings,fn,i);if err!=nil{return err}
                            usesLocal=true;indirect=append(indirect,sig);continue
                        }
                        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Closure!=0||i.Receiver!=IRReceiverNone{
                            return fmt.Errorf("go worker has an indirect or receiver invocation")
                        }
                        s:=p.Symbols[i.Symbol]
                        if scheduler!=nil&&scheduler.schedulerSymbol(i.Symbol){
                            if err:=scheduler.checkSchedulerCall(fn,i);err!=nil{return err}
                            continue
                        }
                        if s.Kind==IRSymbolBuiltin{
                            if s.Object!=types.Universe.Lookup(s.Name){return fmt.Errorf("go worker has an unproved builtin invocation")}
                            switch s.Name{
                            case "close","print","println","panic","min","max","len","cap":
                                if frozen!=nil&&s.Name=="panic"{return fmt.Errorf("frozen-array worker does not admit panic")}
                                if complexChannel&&s.Name=="panic"{return fmt.Errorf("direct complex-channel worker does not admit panic")}
                            case "complex","real","imag":
                                if !complexChannel{return fmt.Errorf("go worker has an unproved builtin effect")}
                            default:return fmt.Errorf("go worker has an unproved builtin effect")
                            }
                            continue
                        }
                        if frozen!=nil{return fmt.Errorf("frozen-array worker does not admit transitive helper invocation")}
                        target:=p.Function(i.Symbol)
                        if s.External||target==nil||target.Instance!=i.Instance{return fmt.Errorf("go worker has an opaque or unproved direct invocation")}
                        if localScope{directEdges=append(directEdges,directEdge{fn,i})}
                        if err:=visit(target,false,false,false);err!=nil{return err}
                    case IRGo:
                        if frozen!=nil{return fmt.Errorf("frozen-array worker does not admit nested spawn")}
                        if err:=verifyTypedIRGoInstruction(p,fn,i);err!=nil{return err}
                        if !typedIRGoArgumentsSendWithProfiles(p,fn,i,shared,complexChannel){return fmt.Errorf("go invocation argument is not a Send-compatible generated value")}
                        if err:=thread(p.Function(i.Symbol),false,false);err!=nil{return err}
                    case IRGoMethod:
                        if complexChannel{return fmt.Errorf("direct complex-channel worker does not admit method spawn")}
                        if err:=verifyTypedIRGoMethodBinding(bindings,fn,i);err!=nil{return err}
                        if !typedIRGoArgumentsSendWithShared(p,fn,i,shared){return fmt.Errorf("go invocation argument is not a Send-compatible generated value")}
                        if err:=thread(p.Function(i.Symbol),true,false);err!=nil{return err}
                    case IRGoClosure:
                        if !localScope{return fmt.Errorf("go worker requires an unproved operation/effect %d",i.Op)}
                        usesLocal=true
                        if err:=verifyTypedIRGoClosureBinding(bindings,fn,i,true);err!=nil{return err}
                        if !typedIRGoArgumentsSendWithShared(p,fn,i,shared){return fmt.Errorf("go invocation argument is not a Send-compatible generated value")}
                        // Nested worker gets fresh Send-capture Places;
                        // its callable origins may never justify a local
                        // indirect call in this synchronous graph.
                        if err:=thread(p.Function(i.Symbol),false,true);err!=nil{return err}
                    default:
                        return fmt.Errorf("go worker requires an unproved operation/effect %d",i.Op)
                    }
                }
            }
            return nil
        }
        if err:=visit(threadRoot,rootReceiver,rootLiteral,false);err!=nil{return err}
        if usesLocal{
            for _,edge:=range directEdges{
                target:=bindings.Graph.Instance(edge.op.Instance)
                if target==nil||target.External||!typedIRDiagnosticDirectCallSource(bindings,edge.owner,edge.op,target){
                    return fmt.Errorf("go worker has an unproved actual local callable graph edge")
                }
            }
            return typedIRWorkerLocalOriginClosed(formations,indirect)
        }
        return nil
    }
    return thread(root,valueReceiver,closureRoot)
}

func(e irRustEmitter) memoryGoThread(i IRInstr)(string,bool,error){
    p:=e.p
    if !typedIRChannelOrdinaryOwnership(p)||p.Entry==0||p.Function(p.Entry)==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{
        return "",true,fmt.Errorf("go invocation requires the ordinary generated command ownership profile")
    }
    valueReceiver:=i.Op==IRGoMethod
    closureRoot:=i.Op==IRGoClosure
    var bindings *typedIRInstanceBindings
    if e.interfaces!=nil&&e.interfaces.stock!=nil&&e.interfaces.stock.program==p{
        bindings=e.interfaces.stock.bindings
    }
    if closureRoot{
        if err:=verifyTypedIRGoClosureBinding(bindings,e.fn,i,true);err!=nil{return "",true,err}
    }else if valueReceiver{
        if err:=verifyTypedIRGoMethodBinding(bindings,e.fn,i);err!=nil{return "",true,err}
    }else if err:=verifyTypedIRGoInstruction(p,e.fn,i);err!=nil{return "",true,err}
    target:=p.Function(i.Symbol)
    // The ordinary complex scalar runtime can now coexist with a
    // separately certified shared worker. Only the exclusive direct
    // complex-channel profile authorizes complex transport.
    complexChannel:=e.complexScalars&&e.sharedPointers==nil
    waitGroup:=e.waitGroupOwner()
    if closureRoot{
        for n,v:=range i.Inputs[:i.Index]{
            if v==0||int(v)>=len(e.fn.Values){return "",true,fmt.Errorf("different checked literal WaitGroup value")}
            id:=e.fn.Values[v].Type
            if id==0||int(id)>=len(p.Types){return "",true,fmt.Errorf("different checked literal WaitGroup type")}
            if typedIRLiteralWaitGroupType(p.Types[id].Go)!=nil&&!waitGroup.localSpawnInput(p,e.fn,e.block,e.instructionIndex,n,i){
                return "",true,fmt.Errorf("different exact checked literal WaitGroup capture")
            }
        }
    }
    if !typedIRGoArgumentsSendWithProfiles(p,e.fn,i,e.sharedPointers,complexChannel){
        if e.sharedPointers!=nil||complexChannel||!typedIRLocalWaitGroupSpawnSend(p,e.fn,e.block,e.instructionIndex,i,waitGroup){
            return "",true,fmt.Errorf("go invocation argument is not a Send-compatible generated value")
        }
    }
    for _,v:=range i.Inputs{
        id,ok:=e.memoryValueType(v)
        if !ok{return "",true,fmt.Errorf("go invocation missing actual argument representation")}
        if _,err:=e.rustType(id);err!=nil{return "",true,err}
    }
    if e.sharedScalarArrays!=nil{
        if e.sharedScalarArrays.dynamic!=nil{
            if !e.sharedScalarArrays.dynamic.matchesSpawn(e,i){return "",true,fmt.Errorf("different checked dynamic shared array spawn")}
        }else if e.fn!=e.sharedScalarArrays.entry||!reflect.DeepEqual(e.sharedScalarArrays.spawn,i){return "",true,fmt.Errorf("different shared scalar array spawn")}
    }
    if waitGroup!=nil&&!waitGroup.spawn(e,i){return "",true,fmt.Errorf("different exact checked WaitGroup launch")}
    var atomicStock *preparedTypedIRStock
    if e.atomicInt32Owner()!=nil{atomicStock=e.interfaces.stock}
    if err:=typedIRGoWorkerGraphWithAtomicInt32(p,target,valueReceiver,closureRoot,bindings,e.sharedPointers,complexChannel,e.frozenArrays,e.sharedScalarArrays,waitGroup,atomicStock,e.concurrencyRuntimeLeaf());err!=nil{return "",true,err}
    snapshotPlan:=e.frozenArrays
    if e.sharedPointers!=nil&&e.sharedPointers.workerGlobals!=nil{
        if snapshotPlan!=nil{return "",true,fmt.Errorf("conflicting frozen global ownership")}
        snapshotPlan=e.sharedPointers.workerGlobals.frozen
    }
    frozen,err:=snapshotPlan.snapshot(e,i);if err!=nil{return "",true,err}
    // Clones happen in the calling thread before launch. No Place or
    // caller temporary is implicitly captured. Dropping JoinHandle
    // detaches it, and source main return still terminates the process.
    // An uncaught runtime panic terminates the process with status 2;
    // Go stack formatting and scheduler-wide deadlock are not claimed.
    var out strings.Builder
    out.WriteString("{\n")
    var args []string
    for n,v:=range i.Inputs{
        name:=fmt.Sprintf("__rg_thread_arg_%d",n)
        fmt.Fprintf(&out,"let %s = (%s).clone();\n",name,e.value(v))
        if closureRoot&&n<i.Index{
            // Create the fresh lexical cell inside the worker, never
            // capture the caller's Rc-based Place in the Rust closure.
            args=append(args,e.placeCarrier()+"::new("+name+")")
        }else{args=append(args,name)}
    }
    // The exact fixed scalar array is sampled only after all explicit Go
    // argument values are prepared. Move the physical array, not its Rc
    // Place. The worker initializes its own existing TLS Place before use.
    for n,id:=range frozen{fmt.Fprintf(&out,"let __rg_frozen_array_%d = %s.with(|slot| slot.load());\n",n,e.symbol(id))}
    out.WriteString("let _ = std::thread::spawn(move || {\n")
    out.WriteString("if std::panic::catch_unwind(std::panic::AssertUnwindSafe(move || {\n")
    for n,id:=range frozen{fmt.Fprintf(&out,"%s.with(|slot| slot.store(__rg_frozen_array_%d));\n",e.symbol(id),n)}
    fmt.Fprintf(&out,"let _ = %s(%s);\n",e.symbol(i.Symbol),strings.Join(args,", "))
    out.WriteString("})).is_err() { std::process::exit(2); }\n")
    out.WriteString("});\n}\n")
    return out.String(),true,nil
}
