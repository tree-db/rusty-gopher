package compiler

import (
    "go/ast"
    "go/types"
)

// This is a deliberately conservative synchronous call-context proof,
// not an unwind implementation. A whole frame that can register any
// defer is a seed, including a synthetic range body sharing its lexical
// owner's defer queue. We admit a process-fatal builtin panic only in
// a generated frame unreachable from every such seed.
type typedIRPanicDeferContexts struct{
    program *IRProgram
    active map[*IRFunction]bool
    fmtReceipt *typedIRPanicFmtReceipt
}

func typedIRPanicSignature(t types.Type)*types.Signature{
    if t==nil{return nil}
    sig,_:=types.Unalias(t).Underlying().(*types.Signature)
    return sig
}

func typedIRPanicCallableRoster(p *IRProgram,b *typedIRInstanceBindings)(map[*IRFunction]*types.Signature,bool){
    if p==nil||b==nil||b.Program!=p||b.Graph==nil{return nil,false}
    roster:=map[*IRFunction]*types.Signature{}
    for _,f:=range p.Functions{
        if f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||
            f.Instance==0||f.Receiver!=0||f.ManualAdapter!=0||f.localResource!=nil||len(f.Blocks)<2{return nil,false}
        row:=p.Symbols[f.Symbol]
        source:=p.SourcePackage(f.Package)
        inst:=b.Graph.Instance(f.Instance)
        if row.ID!=f.Symbol||row.Kind!=IRSymbolFunc||row.External||source==nil||source.Type==nil||
            source.Info==nil||inst==nil||inst.Package!=source||inst.External||len(inst.Args)!=0{return nil,false}
        var signature *types.Signature
        switch{
        case f.InitOwner:
            if !inst.InitOwner||f.Closure!=0||f.Decl!=nil||f.Body!=nil||row.Object!=nil||
                b.functions[f.Instance]!=f.Symbol{return nil,false}
            // Initialization owners have no first-class Go callable
            // identity. Their own instructions still participate.
            if q:=typedIRPanicSignature(typedIRMethodSiteType(p,f.Signature));q==nil||
                q.Params().Len()!=0||q.Results().Len()!=0||q.Variadic(){return nil,false}
        case f.Closure!=0:
            c:=b.Graph.Closure(f.Closure)
            if inst.InitOwner&&inst.Decl!=nil||c==nil||c.Instance!=f.Instance||c.Package!=source||
                c.Signature==nil||(c.Range==nil)==(c.Literal==nil)||f.Decl!=nil||row.Object!=nil||
                b.closures[f.Closure]!=f.Symbol{return nil,false}
            var node ast.Node
            var body *ast.BlockStmt
            if c.Range!=nil{
                if b.Graph.RangeClosure(f.Instance,c.Range)!=c{return nil,false}
                node,body=c.Range,c.Range.Body
            }else{
                if b.Graph.closureIDs[f.Instance][c.Literal]!=f.Closure{return nil,false}
                node,body=c.Literal,c.Literal.Body
            }
            if f.Body==nil||f.Body!=body||b.sourceFile(source,node)!=f.File{return nil,false}
            signature=c.Signature
        default:
            origin,ok:=row.Object.(*types.Func)
            if !ok||origin==nil||origin.Origin()!=origin||inst.InitOwner||inst.Origin!=origin||
                inst.Decl==nil||f.Decl!=inst.Decl||f.Body==nil||f.Body!=f.Decl.Body||
                f.Decl.Recv!=nil||f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil||
                f.Decl.Name==nil||source.Info.Defs[f.Decl.Name]!=origin||
                origin.Pkg()!=source.Type||b.functions[f.Instance]!=f.Symbol||
                b.sourceFile(source,f.Decl)!=f.File{return nil,false}
            declared,ok:=origin.Type().(*types.Signature)
            if !ok||declared.Recv()!=nil||inst.Signature==nil||inst.Signature.Recv()!=nil||
                !types.Identical(declared,inst.Signature){return nil,false}
            signature=inst.Signature
        }
        if _,already:=roster[f];already{return nil,false}
        if signature!=nil&&(signature.Recv()!=nil||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,f.Signature),signature)||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),signature)){return nil,false}
        roster[f]=signature
    }
    return roster,true
}

// For a checked receiverless ordinary program, every dynamic callable
// must ultimately come from a generated function/literal or nil. The
// finite target family below deliberately overapproximates all actual
// generated identities with an identical underlying signature, even
// those not stored in the observed variable. No points-to optimism.
func prepareTypedIRPanicDeferContexts(p *IRProgram,b *typedIRInstanceBindings)(*typedIRPanicDeferContexts,bool){
    return prepareTypedIRPanicDeferContextsWithPlanner(p,b,nil)
}

// A prepared callback-free direct fmt leaf can participate in the
// entered source graph without adding any generated callback edge.
// The import-free entry point above retains its original contract.
// The ordinary emission transaction is the only caller supplying a
// planner, and no imported operation is authorized by name alone.
func prepareTypedIRPanicDeferContextsWithPlanner(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRPanicDeferContexts,bool){
    if p==nil||p.ownedV7!=nil||p.archiveSource!=nil||typedIRHasGoSource(p)||verifyTypedIR(p)!=nil{return nil,false}
    if q!=nil&&(b==nil||q.program!=p||q.inventoryPending||q.familyBindings!=b||
        q.stock==nil||q.stock.bindings!=b||!q.stock.matches(p,q)){return nil,false}
    var fmtReceipt *typedIRPanicFmtReceipt
    for _,owner:=range p.Packages[1:]{
        if owner.Source==nil||owner.Source.Type==nil{return nil,false}
        source:=owner.Source.Type
        for _,imported:=range source.Imports(){
            if q==nil||imported==nil||imported.Path()!="fmt"{return nil,false}
            if fmtReceipt==nil{
                var ok bool
                fmtReceipt,ok=prepareTypedIRPanicFmtReceipt(p,q,b)
                if !ok{return nil,false}
            }
            if !fmtReceipt.ownsImport(p,q,b,source,imported){return nil,false}
        }
    }
    roster,ok:=typedIRPanicCallableRoster(p,b)
    if !ok{return nil,false}
    tainted:=map[*IRFunction]bool{}
    edges:=map[*IRFunction]map[*IRFunction]bool{}
    add:=func(caller,target *IRFunction)bool{
        if _,valid:=roster[caller];!valid{return false}
        if _,valid:=roster[target];!valid{return false}
        if edges[caller]==nil{edges[caller]=map[*IRFunction]bool{}}
        edges[caller][target]=true
        return true
    }
    candidates:=func(caller *IRFunction,sig *types.Signature)bool{
        if sig==nil{return false}
        for target,actual:=range roster{
            if actual!=nil&&types.Identical(actual,sig)&&!add(caller,target){return false}
        }
        // An empty matching family can only invoke nil: a nonnil
        // generated function with that checked shape is not present.
        // This existing runtime nil-call panic is not a new builtin
        // panic permission.
        return true
    }
    builtin:=func(s IRSymbol)bool{
        o,ok:=s.Object.(*types.Builtin)
        if !ok||o==nil||o!=types.Universe.Lookup(o.Name())||s.Kind!=IRSymbolBuiltin{return false}
        switch o.Name(){
        case "print","println","panic","close","len","cap","new","make","append","copy","delete","clear","complex","real","imag","min","max":
            return true
        }
        return false
    }
    for f:=range roster{
        if f.RangeDeferOwner!=0{
            owner:=p.Function(f.RangeDeferOwner)
            if owner==nil||owner.RangeDeferOwner!=owner.Symbol{return nil,false}
            if _,exists:=roster[owner];!exists{return nil,false}
            tainted[f],tainted[owner]=true,true
        }
        // Recover observes the current Go panic rather than entering a
        // generated callable. Its actual emission still belongs to the
        // independent recovery owner, never to this context proof.
        recoverSource:=map[IRSpan]*ast.CallExpr{}
        callSpans:=map[IRSpan]int{}
        recoverSeen:=map[IRSpan]bool{}
        if f.Body!=nil{
            source:=p.SourcePackage(f.Package)
            if source==nil||source.Info==nil{return nil,false}
            badRecover:=false
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if _,nested:=n.(*ast.FuncLit);nested{return false}
                call,ok:=n.(*ast.CallExpr);if !ok{return !badRecover}
                span:=p.SpanNode(call)
                callSpans[span]++
                id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
                if !ok||source.Info.Uses[id]!=types.Universe.Lookup("recover"){return !badRecover}
                if f.InitOwner||f.Closure!=0||f.RangeDeferOwner!=0||f.Decl==nil||
                    len(call.Args)!=0||call.Ellipsis.IsValid()||span.File!=f.File||span.End<=span.Start||
                    recoverSource[span]!=nil{badRecover=true;return false}
                recoverSource[span]=call
                return true
            })
            if badRecover{return nil,false}
        }
        producers:=map[IRValueID]IRInstr{}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{for _,id:=range i.Results{
            if _,duplicate:=producers[id];duplicate{return nil,false}
            producers[id]=i
        }}}
        for _,block:=range f.Blocks[1:]{
            for j,i:=range block.Instrs{
                switch i.Op{
                case IRCall,IRDefer:
                    if i.Op==IRDefer{tainted[f]=true}
                    if i.Symbol!=0{
                        if i.Callee!=0||int(i.Symbol)>=len(p.Symbols)||i.Receiver!=IRReceiverNone||
                            i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0{return nil,false}
                        row:=p.Symbols[i.Symbol]
                        if row.Object==types.Universe.Lookup("recover"){
                            call:=recoverSource[i.Span]
                            if row.Kind!=IRSymbolBuiltin||row.ID!=i.Symbol||i.Op!=IRCall||i.Instance!=0||
                                i.Spread||i.Ellipsis||len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)>1||
                                call==nil||callSpans[i.Span]!=1||recoverSeen[i.Span]{return nil,false}
                            if len(i.Results)==1{
                                value:=i.Results[0]
                                if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||
                                    !typedIRRecoveryObservationType(typedIRMethodSiteValueType(p,f,value)){return nil,false}
                            }
                            recoverSeen[i.Span]=true
                            continue
                        }
                        if builtin(row){if i.Instance!=0{return nil,false};continue}
                        if row.External{
                            if fmtReceipt==nil||!fmtReceipt.allows(p,q,b,f,block.ID,j,i){return nil,false}
                            continue
                        }
                        target:=p.Function(i.Symbol)
                        sig,exists:=roster[target]
                        if !exists||sig==nil||target.Closure!=0||target.Instance!=i.Instance||
                            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig){return nil,false}
                        expr,_,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(x ast.Expr)bool{
                            call,yes:=ast.Unparen(x).(*ast.CallExpr);if !yes{return false}
                            ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
                            return yes&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance&&
                                ref.Origin==row.Object&&ref.Signature!=nil&&types.Identical(ref.Signature,sig)&&
                                call.Ellipsis.IsValid()==i.Ellipsis
                        })
                        if !ok||expr==nil||!add(f,target){return nil,false}
                    }else{
                        if i.Callee==0||i.Closure!=0||i.Instance!=0||i.Receiver!=IRReceiverNone||
                            i.DeclaringReceiver!=0||len(i.FieldPath)!=0{return nil,false}
                        sig:=typedIRPanicSignature(typedIRMethodSiteValueType(p,f,i.Callee))
                        if sig==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig){return nil,false}
                        expr,_,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(x ast.Expr)bool{
                            call,yes:=ast.Unparen(x).(*ast.CallExpr);if !yes{return false}
                            ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
                            return yes&&(ref.Kind==typedIRIndirectFunction||ref.Kind==typedIRClosureValue)&&
                                ref.Signature!=nil&&types.Identical(ref.Signature,sig)&&call.Ellipsis.IsValid()==i.Ellipsis
                        })
                        if !ok||expr==nil||!candidates(f,sig){return nil,false}
                    }
                case IRFuncRef:
                    target,sig,err:=typedIRWorkerLocalFuncRef(b,f,i)
                    actual,exists:=roster[target]
                    if err!=nil||!exists||actual==nil||sig==nil||!types.Identical(actual,sig){return nil,false}
                case IRMakeClosure:
                    target:=p.Function(i.Symbol)
                    sig,exists:=roster[target]
                    c:=b.Graph.Closure(i.Closure)
                    if !exists||sig==nil||c==nil||i.Instance!=f.Instance||c.Instance!=f.Instance||c.Parent!=f.Closure||
                        target.Closure!=i.Closure||target.Instance!=i.Instance||b.closures[i.Closure]!=i.Symbol||
                        len(i.Results)!=1||!typedIRWorkerLocalResult(p,f,i,sig){return nil,false}
                    var actual ast.Node
                    if c.Literal!=nil{
                        source,inst:=typedIRMethodSiteSourceOwner(b,f,c.Literal)
                        if source!=c.Package||inst==nil||b.Graph.closureIDs[f.Instance][c.Literal]!=c.ID{return nil,false}
                        actual=c.Literal
                    }else{
                        if c.Range==nil||b.Graph.RangeClosure(f.Instance,c.Range)!=c{return nil,false}
                        actual=c.Range
                    }
                    if actual==nil||p.SpanNode(actual)!=i.Span{return nil,false}
                case IRRangeFuncCall:
                    if len(i.Inputs)!=2||i.Closure==0||i.Instance!=f.Instance{return nil,false}
                    make,exists:=producers[i.Inputs[1]]
                    c:=b.Graph.Closure(i.Closure)
                    if !exists||make.Op!=IRMakeClosure||len(make.Results)!=1||make.Results[0]!=i.Inputs[1]||
                        make.Instance!=i.Instance||make.Closure!=i.Closure||c==nil||c.Range==nil||
                        c.Literal!=nil||c.Instance!=f.Instance||c.Parent!=f.Closure||
                        b.Graph.RangeClosure(f.Instance,c.Range)!=c||p.SpanNode(c.Range)!=i.Span||
                        b.closures[i.Closure]!=make.Symbol{return nil,false}
                    child:=p.Function(make.Symbol)
                    iterator:=typedIRPanicSignature(typedIRMethodSiteValueType(p,f,i.Inputs[0]))
                    body:=typedIRPanicSignature(typedIRMethodSiteValueType(p,f,i.Inputs[1]))
                    if iterator==nil||body==nil||iterator.Params().Len()!=1||iterator.Results().Len()!=0{return nil,false}
                    yield:=typedIRPanicSignature(iterator.Params().At(0).Type())
                    if yield==nil||!types.Identical(yield,body)||
                        child==nil||child.Closure!=i.Closure||child.Instance!=i.Instance||!add(f,child)||
                        !candidates(f,iterator){return nil,false}
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,
                    IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,IRBox,IRTypeAssert,
                    IRRangeInit,IRRangeNext,IRComposite,IRMapLookup,IRDelete,IRClear,IRIsNil,
                    IRChanSend,IRChanRecv,IRSelectReady,IRSelectChoose,IRSelectDeadlock:
                    // Ordinary verified value/storage/control operations
                    // do not invoke a generated source function.
                default:
                    // No method, opaque/interface dispatch, worker,
                    // broker, manual/native or future unknown effect.
                    return nil,false
                }
            }
        }
        if len(recoverSeen)!=len(recoverSource){return nil,false}
    }
    queue:=make([]*IRFunction,0,len(tainted))
    for f:=range tainted{queue=append(queue,f)}
    for len(queue)!=0{
        f:=queue[0];queue=queue[1:]
        for child:=range edges[f]{
            if !tainted[child]{tainted[child]=true;queue=append(queue,child)}
        }
    }
    return &typedIRPanicDeferContexts{program:p,active:tainted,fmtReceipt:fmtReceipt},true
}

// One transaction-local memo for the immutable entered graph. A failed
// preparation is cached just like success; no result is stored on the
// program, planner, bindings, or compiler for a later emission.
type typedIRPanicDeferContextTransaction struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    attempted bool
    proof *typedIRPanicDeferContexts
}

func(t *typedIRPanicDeferContextTransaction) get(p *IRProgram,b *typedIRInstanceBindings)*typedIRPanicDeferContexts{
    if t==nil||p==nil||b==nil||t.program!=p||t.bindings!=b||b.Program!=p{return nil}
    if !t.attempted{
        t.attempted=true
        if proof,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,b,t.planner);ok&&proof!=nil&&proof.program==p{t.proof=proof}
    }
    return t.proof
}

func typedIRPlainPanicNoActiveDefer(p *IRProgram,q *typedIRInterfacePlanner,owner *IRFunction,transaction *typedIRPanicDeferContextTransaction)bool{
    if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
        q.familyBindings.Program!=p||q.stock==nil||!q.stock.matches(p,q)||
        owner==nil||p.Function(owner.Symbol)!=owner{return false}
    if transaction==nil{
        // Direct scope/unit queries have no emission transaction.
        transaction=&typedIRPanicDeferContextTransaction{program:p,bindings:q.familyBindings,planner:q}
    }
    if transaction.planner!=q{return false}
    proof:=transaction.get(p,q.familyBindings)
    return proof!=nil&&proof.program==p&&!proof.active[owner]
}
