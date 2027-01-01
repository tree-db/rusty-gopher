package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// The generic lowering pass does not choose library profiles or look at
// package/test names. It consumes Go's checked object/type identities and
// preserves original evaluation and control edges in common typed IR.
type irLowerFailure struct{
    pos token.Pos
    source token.Position
    reason string
    span IRSpan // exact physical AST node for diagnostic inventory; not a new admission
}
func (e irLowerFailure) Error() string {return fmt.Sprintf("%s: typed IR: %s",e.source,e.reason)}

type irLowerFrame struct {
    label *types.Label
    exit, next, fall IRBlockID
}

type irASTLower struct {
    p *Package
    program *IRProgram
    binding *typedIRInstanceBindings
    rangeCallback bool
    rangeLabels *typedIRRangeLabelPlan
    fn *IRFunction
    cur IRBlockID
    sig *types.Signature
    local map[IRSymbolID]bool
    valueTypes map[IRValueID]types.Type
    placeTypes map[IRPlaceID]types.Type
    labels map[*types.Label]IRBlockID
    frames []irLowerFrame
    receiverChronologySites map[IRValueID]typedIRLoweredReceiverSite
    receiverChronologyOperands map[IRValueID]typedIRLoweredReceiverOperand
    receiverChronologyInvalid bool
}

// Lower every checked function, in the deterministic program order. A
// source diagnostic stops this candidate before the Rust backend runs.
func lowerTypedIR(p *IRProgram)error{return lowerIRFunctions(p,nil)}

// The concrete shells come from the checked reachable-instance graph.
// A second pass after discovering genuine dynamic method roots lowers
// only new shells, never replays already lowered bodies.
func lowerTypedIRInstances(p *IRProgram,b *typedIRInstanceBindings)error{
    if b==nil||b.Program!=p||b.Graph==nil{return fmt.Errorf("missing concrete typed IR bindings")}
    return lowerIRFunctions(p,b)
}
func lowerIRFunctions(p *IRProgram,b *typedIRInstanceBindings)(err error){
    defer func(){
        if x:=recover();x!=nil{
            if failure,ok:=x.(irLowerFailure);ok{err=failure}else{panic(x)}
        }
    }()
    if p==nil||p.Compiler==nil{return fmt.Errorf("typed IR requires checked source")}
    for _,f:=range p.Functions{
        if err:=lowerIRFunction(p,b,f);err!=nil{return err}
    }
    return nil
}

// A single actual checked shell follows the same ordinary CFG lowering
// as the whole program. The diagnostic caller may run this only in a
// disposable independent graph; the default caller preserves its
// existing first-failure and already-lowered-body semantics.
func lowerIRFunction(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)error{
    if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fmt.Errorf("invalid IR function shell")}
    if len(f.Blocks)!=2||len(f.Values)!=1||len(f.Places)!=1||f.Blocks[f.Entry].Term.Kind!=IRTermInvalid||len(f.Blocks[f.Entry].Instrs)!=0{
        if b==nil{return fmt.Errorf("already lowered IR function")}
        for i:=1;i<len(f.Blocks);i++{if f.Blocks[i].Term.Kind==IRTermInvalid{return fmt.Errorf("partially lowered concrete IR function")}}
        return nil
    }
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{return fmt.Errorf("typed IR function lacks checked source")}
    var sig *types.Signature
    var origin ast.Node
    var callback *typedIRClosure
    body:=f.Body
    if b!=nil{
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.External||inst.Package!=source{return fmt.Errorf("concrete shell lost checked instance")}
        if f.Closure!=0{
            c:=b.Graph.Closure(f.Closure)
            if c==nil||c.Instance!=f.Instance||c.Package!=source||f.InitOwner||
                (c.Literal==nil)==(c.Range==nil){return fmt.Errorf("invalid checked closure shell")}
            if c.Range!=nil{
                if body!=nil&&body!=c.Range.Body{return fmt.Errorf("different checked range body")}
                callback=c;origin,body,sig=c.Range,c.Range.Body,c.Signature
            }else{
                if body!=nil&&body!=c.Literal.Body{return fmt.Errorf("different checked literal body")}
                origin,body,sig=c.Literal,c.Literal.Body,c.Signature
            }
        }else if inst.InitOwner{
            if !f.InitOwner||f.Decl!=nil||body!=nil||len(source.Info.InitOrder)==0{return fmt.Errorf("invalid checked initializer shell")}
            sig,_=p.Types[f.Signature].Go.(*types.Signature)
        }else{
            if f.Decl!=inst.Decl||f.Decl==nil||f.InitOwner||
                (body!=nil&&body!=inst.Decl.Body){return fmt.Errorf("invalid checked function instance shell")}
            origin,body,sig=inst.Decl,inst.Decl.Body,inst.Signature
        }
    }else{
        if f.Decl==nil||f.Closure!=0||f.InitOwner{return fmt.Errorf("ordinary typed IR function lacks source declaration")}
        obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
        if obj==nil{return fmt.Errorf("typed IR function lacks Go binding")}
        sig,_=obj.Type().(*types.Signature)
        origin,body=f.Decl,f.Decl.Body
    }
    if sig==nil{return fmt.Errorf("typed IR function lacks checked signature or body")}
    if !f.InitOwner&&body==nil{
        // Only an independently authenticated originally bodyless
        // manual wrapper may have a nil original source Body. Keep
        // the actual declaration and checked signature, never a fake
        // AST body or a general foreign/nil-body exemption.
        if b==nil||b.Program!=p||b.Graph==nil||p.manualPlan==nil||f.ManualAdapter<=0||
            f.Decl==nil||f.Decl.Body!=nil||f.Body!=nil||f.Closure!=0||origin!=f.Decl {
            return fmt.Errorf("typed IR function lacks checked signature or body")
        }
        manual,err:=b.Graph.checkedManualInstance(b.Graph.Instance(f.Instance))
        if err!=nil{return err}
        if manual==nil||manual.foreignBodyless==nil||manual.id!=f.ManualAdapter||
            manual.decl!=f.Decl||manual.pkg!=source||!types.Identical(sig,manual.signature)||
            !p.manualPlan.validBodyless(manual){
            return fmt.Errorf("typed IR function lacks checked signature or body")
        }
    }
    // Only an explicit checked local manual declaration may replace
    // its source body. Preserve the real shell and formal ABI; this
    // is not a fallback after failed ordinary lowering.
    if f.ManualAdapter!=0{
        if f.localResource!=nil{return fmt.Errorf("conflicting manual local body and opaque resource operation")}
        if b==nil||p.manualPlan==nil{return fmt.Errorf("missing actual manual body authority")}
        if err:=lowerTypedIRManualBody(p,b,f);err!=nil{return err}
        return nil
    }
    if f.localResource!=nil{
        if b==nil||p.localResourcePlanForMember(f.localResource)==nil{return fmt.Errorf("missing actual local opaque resource operation authority")}
        return lowerTypedIRManualLocalResourceBody(p,b,f)
    }
    l:=&irASTLower{p:source,program:p,binding:b,fn:f,sig:sig,cur:f.Entry,local:make(map[IRSymbolID]bool),
        valueTypes:make(map[IRValueID]types.Type),placeTypes:make(map[IRPlaceID]types.Type),
        labels:make(map[*types.Label]IRBlockID)}
    proof,_,e:=typedIRCheckedConstantEarlyReturnForLowering(p,b,f)
    if e!=nil{return e}
    if proof!=nil{
        // The exact original pure constant-true guard has no evaluated
        // effect; its only consequence is the actual checked return.
        // Retain the source interval receipt and omit no reachable tail.
        l.ret(proof.returned)
        if _,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,f);e!=nil{return e}
        l.sealLoweredReceiverChronology()
        return nil
    }
    if f.InitOwner{l.packageInitializer()
    }else if callback!=nil{l.rangeBody(callback)
    }else{l.body(origin,body);captureTypedIRReadableGlobalOrigin(p,f)}
    l.sealLoweredReceiverChronology()
    return nil
}

func(l *irASTLower) body(origin ast.Node,body *ast.BlockStmt){
    sig:=l.sig
    if len(l.fn.Results)!=sig.Results().Len(){l.bad(origin,"result slots differ from checked signature")}
    var rangeReturn *typedIRRangeReturnPlan
    if l.binding!=nil{rangeReturn=l.binding.RangeReturnOwner(l.fn)}
    if rangeReturn!=nil{
        l.checkedRangeReturnPlan(origin,rangeReturn)
        if rangeReturn.Owner!=l.fn||rangeReturn.Signature!=sig{
            l.bad(origin,"range return differs from original function owner")
        }
    }
    for i:=0;i<sig.Results().Len();i++{
        v:=sig.Results().At(i);s:=l.fn.Results[i]
        // An anonymous result receives explicit private storage only
        // when an actual range callback can return from this function.
        // Named results continue to be the original live slots.
        if v.Name()!=""||rangeReturn!=nil{l.addLocal(s);l.declare(s,v.Type(),origin)}
    }
    if rangeReturn!=nil{
        // The binding already allocated this actual owner-local temp.
        // One new cell per source invocation, never per yield callback.
        l.local[rangeReturn.Flag]=true
        l.declare(rangeReturn.Flag,types.Typ[types.Bool],origin)
    }
    if l.binding!=nil{
        if plan:=l.binding.RangeBranchOwner(l.fn);plan!=nil{
            l.checkedRangeBranchPlan(origin,plan)
            // NewTemp already registered this private actual owner
            // local. Declare a fresh zero code cell once per invocation.
            l.local[plan.Code]=true
            l.declare(plan.Code,types.Typ[types.Int],origin)
        }
    }
    ast.Inspect(body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        if r,ok:=n.(*ast.RangeStmt);ok&&l.binding!=nil&&l.binding.Graph.RangeClosure(l.fn.Instance,r)!=nil{
            // Its body belongs to a different synthetic callback.
            // A label on the range statement itself was visited in
            // this actual original function frame.
            return false
        }
        if x,ok:=n.(*ast.LabeledStmt);ok{
            lab,_:=l.p.Info.Defs[x.Label].(*types.Label)
            if x.Label.Name=="_"{
                if l.p.Info.Defs[x.Label]!=nil{l.bad(x,"blank label unexpectedly has a checked target")}
                return true
            }
            if lab==nil{l.bad(x,"unbound Go label")}
            l.labels[lab]=l.block()
        }
        return true
    })
    l.stmts(body.List)
    for i:=1;i<len(l.fn.Blocks);i++{
        b:=&l.fn.Blocks[i]
        if b.Term.Kind==IRTermInvalid{
            if sig.Results().Len()==0{b.Term=IRTerminator{Kind:IRReturn,Span:l.span(origin)}} else{b.Term=IRTerminator{Kind:IRUnreachable,Span:l.span(origin)}}
        }
    }
}

// The Go checker supplies dependency-aware initializer order. Every
// global slot already has its Go zero value before this function runs.
// Multi-valued initializers stage values and conversions before stores.
func(l *irASTLower) packageInitializer(){
    order:=l.p.Info.InitOrder
    manualOwner:=l.beginManualInitOwner()
    var lastRepresented *types.Initializer
    for ordinal,init:=range order{
        if init==nil||init.Rhs==nil||len(init.Lhs)==0{l.bad(nil,"invalid checked package initializer")}
        if l.binding!=nil&&l.binding.Graph!=nil{
            cut:=l.binding.Graph.archiveCutObservation
            if cut!=nil&&cut.retainedStartup!=nil{
                if cut.retainedStartup.program!=l.binding.Graph.selectedSourceProgram||l.program==cut.retainedStartup.program||l.program.archiveSource!=nil||
                    l.program.manualPlan!=nil||l.program.privateInitializerPartition!=nil||l.program.archiveStartupPreview!=cut.retainedStartup{l.bad(init.Rhs,"different private retained startup projection lowering")}
                selected,err:=cut.checkedProjectedInitializer(l.p,ordinal,init)
                if err!=nil{l.bad(init.Rhs,err.Error())}
                if !selected{continue}
            }
        }
        if part:=l.program.privateInitializerPartition;part!=nil&&part.omitsInitializer(l.p,init,ordinal){
            // This actual source candidate has no generated storage or
            // initializer operations; preserve the original ordinal and
            // empty interval in a mixed manual owner. Final no-observer
            // and native source/effect proof is mandatory.
            l.recordOmittedManualInitRow(manualOwner,init,ordinal,part.byInitializer[init])
            continue
        }
        lastRepresented=init
        begin:=l.manualInitBoundary(init,manualOwner)
        targets:=make([]types.Type,len(init.Lhs));places:=make([]IRPlaceID,len(init.Lhs))
        for i,v:=range init.Lhs{
            if v==nil||v.Pkg()!=l.p.Type{l.bad(init.Rhs,"package initializer lost destination identity")}
            targets[i]=v.Type()
            if v.Name()!="_"{places[i]=l.variablePlace(l.symbol(v,init.Rhs),v.Type(),init.Rhs)}
        }
        values,manualID:=l.manualInitValue(manualOwner,init,ordinal,places)
        if manualID==0{values=l.exprList([]ast.Expr{init.Rhs},len(places),targets)}
        for i,p:=range places{if p!=0{values[i]=l.coerce(init.Rhs,values[i],targets[i])}}
        for i,p:=range places{l.store(init.Rhs,p,values[i])}
        l.recordManualInitRow(manualOwner,init,ordinal,begin,manualID,places)
    }
    if lastRepresented==nil{l.bad(nil,"selected original initializer owner has no represented row")}
    l.term(lastRepresented.Rhs,IRTerminator{Kind:IRReturn})
}

func(l *irASTLower) span(n ast.Node)IRSpan{
    if n!=nil{
        s:=l.program.SpanNode(n)
        if s.File!=0{return s}
    }
    return l.program.Span(l.fn.File,n)
}

func(l *irASTLower) bad(n ast.Node,reason string){
    pos:=token.NoPos;if n!=nil{pos=n.Pos()}
    panic(irLowerFailure{pos:pos,source:l.program.Compiler.fs.PositionFor(pos,false),reason:reason,span:l.program.SpanNode(n)})
}
func(l *irASTLower) actual(t types.Type,n ast.Node)types.Type{
    if t==nil||l.binding==nil{return t}
    v,err:=l.binding.Graph.ActualType(l.fn.Instance,t)
    if err!=nil{l.bad(n,err.Error())}
    return v
}
func(l *irASTLower) goType(n ast.Expr)types.Type{return l.actual(l.p.Info.TypeOf(n),n)}
func(l *irASTLower) typeID(t types.Type,n ast.Node)IRTypeID{
    if t==nil{l.bad(n,"expression has no checked Go type")}
    id:=l.program.TypeID(l.actual(t,n));if id==0{l.bad(n,"Go type cannot be interned")}
    return id
}
func(l *irASTLower) symbol(o types.Object,n ast.Node)IRSymbolID{
    if o==nil{l.bad(n,"missing checked object")}
    if v,ok:=o.(*types.Var);ok&&l.program.privateInitializerPartition!=nil{
        part:=l.program.privateInitializerPartition
        if r:=part.byVar[v];r!=nil{
            if !part.omitsVar(r.pkg,v){l.bad(n,"changed actual selected source-only private initializer")}
            l.bad(n,"selected source-only private initializer storage is reached: "+r.id)
        }
    }
    var id IRSymbolID
    if l.binding!=nil{
        var err error
        id,err=l.binding.LocalSymbol(l.fn.Instance,o)
        if err!=nil{l.bad(n,err.Error())}
    }else{id=l.program.SymbolID(o)}
    if id==0{l.bad(n,"Go object cannot be interned")}
    return id
}
func(l *irASTLower) addLocal(s IRSymbolID){
    if s==0||l.local[s]{return}
    l.local[s]=true;l.fn.Locals=append(l.fn.Locals,s)
}
func(l *irASTLower) block()IRBlockID{return l.fn.NewBlock()}
func(l *irASTLower) current()*IRBlock{
    if l.cur==0{l.cur=l.block()}
    return &l.fn.Blocks[l.cur]
}
func(l *irASTLower) value(t types.Type,n ast.Node)IRValueID{
    id:=l.fn.NewValue(l.typeID(t,n),l.span(n))
    l.valueTypes[id]=l.actual(t,n);return id
}
func(l *irASTLower) makePlace(p IRPlace,t types.Type,n ast.Node)IRPlaceID{
    p.Type=l.typeID(t,n);p.Span=l.span(n)
    id:=l.fn.NewPlace(p);l.placeTypes[id]=l.actual(t,n);return id
}
func(l *irASTLower) emit(n ast.Node,i IRInstr,ts ...types.Type)[]IRValueID{
    i.Span=l.span(n)
    for _,t:=range ts{i.Results=append(i.Results,l.value(t,n))}
    if len(ts)==1&&i.Type==0{i.Type=l.typeID(ts[0],n)}
    b:=l.current()
    if b.Term.Kind!=IRTermInvalid{l.bad(n,"instruction after closed IR block")}
    b.Instrs=append(b.Instrs,i);return i.Results
}
func(l *irASTLower) term(n ast.Node,t IRTerminator){
    b:=l.current()
    if b.Term.Kind!=IRTermInvalid{l.bad(n,"duplicate IR terminator")}
    t.Span=l.span(n);b.Term=t;l.cur=0
}
func(l *irASTLower) jump(n ast.Node,to IRBlockID){
    if l.cur!=0{l.term(n,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{to}})}
}
func(l *irASTLower) branch(n ast.Node,c IRValueID,y,z IRBlockID){
    l.term(n,IRTerminator{Kind:IRBranch,Inputs:[]IRValueID{c},Targets:[]IRBlockID{y,z}})
}
func(l *irASTLower) constValue(n ast.Node,t types.Type,v constant.Value)IRValueID{
    return l.emit(n,IRInstr{Op:IRConst,Constant:v},t)[0]
}
func(l *irASTLower) variablePlace(s IRSymbolID,t types.Type,n ast.Node)IRPlaceID{
    return l.makePlace(IRPlace{Kind:IRPlaceSymbol,Symbol:s},t,n)
}
func(l *irASTLower) declare(s IRSymbolID,t types.Type,n ast.Node){
    l.addLocal(s)
    l.emit(n,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(t,n)})
    p:=l.variablePlace(s,t,n)
    z:=l.emit(n,IRInstr{Op:IRZero},t)[0]
    l.store(n,p,z)
}
func(l *irASTLower) temporary(t types.Type,n ast.Node)IRPlaceID{
    s:=l.program.NewTemp(l.fn,l.typeID(t,n),l.span(n));if s==0{l.bad(n,"cannot allocate typed temporary")}
    l.local[s]=true
    l.declare(s,t,n);return l.variablePlace(s,t,n)
}
func(l *irASTLower) load(n ast.Node,p IRPlaceID)IRValueID{
    op:=IRLoad
    place:=l.fn.Places[p]
    if place.Kind==IRPlaceIndex&&place.Base!=0{
        if t:=l.valueTypes[place.Base];t!=nil{
            if _,ok:=t.Underlying().(*types.Map);ok{op=IRMapLookup}
        }
    }
    return l.emit(n,IRInstr{Op:op,Places:[]IRPlaceID{p}},l.placeTypes[p])[0]
}
func(l *irASTLower) coerce(n ast.Node,v IRValueID,t types.Type)IRValueID{
    s:=l.valueTypes[v];t=l.actual(t,n)
    if types.Identical(s,t){return v}
    if !types.AssignableTo(s,t){l.bad(n,"checked assignment conversion is not assignable")}
    op:=IRConvert
    if irRuntimeInterface(t){op=IRBox}
    return l.emit(n,IRInstr{Op:op,Inputs:[]IRValueID{v}},t)[0]
}
func irRuntimeInterface(t types.Type)bool{
    if t==nil{return false}
    if _,parameter:=t.(*types.TypeParam);parameter{return false}
    i,ok:=t.Underlying().(*types.Interface)
    return ok&&i.IsMethodSet()
}
func(l *irASTLower) store(n ast.Node,p IRPlaceID,v IRValueID){
    if p==0{return}
    v=l.coerce(n,v,l.placeTypes[p])
    l.emit(n,IRInstr{Op:IRStore,Places:[]IRPlaceID{p},Inputs:[]IRValueID{v}})
}
func(l *irASTLower) stmts(xs []ast.Stmt){for _,x:=range xs{l.stmt(x,nil)}}

// Range-body defers belong to the same checked original lexical
// invocation, not to the synthetic yield function's result boundary.
func(l *irASTLower) checkedRangeDeferOwner(n ast.Node,f *IRFunction)*IRFunction{
    if l.binding==nil||f==nil||f.RangeDeferOwner==0||l.program.Function(f.Symbol)!=f{
        l.bad(n,"missing checked lexical range defer frame")
    }
    owner:=l.binding.RangeDeferOwner(f)
    if owner==nil||owner.Symbol!=f.RangeDeferOwner||owner.RangeDeferOwner!=owner.Symbol||
        l.program.Function(owner.Symbol)!=owner||owner.InitOwner||
        owner.Instance!=f.Instance||owner.Package!=f.Package{
        l.bad(n,"range defer differs from actual original lexical owner")
    }
    return owner
}

func(l *irASTLower) stmt(n ast.Stmt,label *types.Label){
    if n==nil{return}
    switch x:=n.(type){
    case *ast.EmptyStmt:
    case *ast.BlockStmt:
        l.stmts(x.List)
    case *ast.DeclStmt:
        g,ok:=x.Decl.(*ast.GenDecl)
        if !ok{l.bad(x,"non-general local declaration")}
        l.declarations(g)
    case *ast.AssignStmt:
        l.assign(x)
    case *ast.IncDecStmt:
        p:=l.place(x.X)
        a:=l.load(x,p);t:=l.placeTypes[p]
        one:=l.constValue(x,t,constant.MakeInt64(1))
        op:=token.ADD;if x.Tok==token.DEC{op=token.SUB}
        value:=l.emit(x,IRInstr{Op:IRBinary,Token:op,Inputs:[]IRValueID{a,one}},t)[0]
        l.store(x,p,value)
    case *ast.ExprStmt:
        l.expr(x.X,0)
    case *ast.ReturnStmt:
        if l.rangeCallback{l.rangeNonlocalReturn(x)}else{l.ret(x)}
    case *ast.IfStmt:
        l.stmt(x.Init,nil)
        test:=l.single(x.Cond)
        yes,no,done:=l.block(),l.block(),l.block()
        l.branch(x,test,yes,no)
        l.cur=yes;l.stmts(x.Body.List);l.jump(x,done)
        l.cur=no;l.stmt(x.Else,nil);l.jump(x,done)
        l.cur=done
    case *ast.ForStmt:
        l.forStmt(x,label)
    case *ast.RangeStmt:
        l.rangeStmt(x,label)
    case *ast.SwitchStmt:
        l.switchStmt(x,label)
    case *ast.LabeledStmt:
        lab,_:=l.p.Info.Defs[x.Label].(*types.Label)
        if x.Label.Name=="_"{
            if l.p.Info.Defs[x.Label]!=nil{l.bad(x,"blank label unexpectedly has a checked target")}
            l.stmt(x.Stmt,nil)
            return
        }
        to:=l.labels[lab]
        if to==0{l.bad(x,"missing checked label target")}
        l.jump(x,to);l.cur=to;l.stmt(x.Stmt,lab)
    case *ast.BranchStmt:
        l.branchStmt(x)
    case *ast.DeferStmt:
        if l.rangeCallback{
            if l.binding==nil||!l.binding.RangeDeferStatement(l.fn.Closure,x)||
                l.checkedRangeDeferOwner(x,l.fn)==l.fn{
                l.bad(x,"range callback lacks checked enclosing defer owner")
            }
        }else if l.fn.RangeDeferOwner!=0&&l.checkedRangeDeferOwner(x,l.fn)!=l.fn{
            l.bad(x,"ordinary function differs from its own range defer owner")
        }
        // The actual callable and arguments still evaluate and are
        // sampled here. The authenticated frame, not the call shape,
        // determines the owner queue used at registration.
        l.invoke(x.Call,0,IRDefer)
    case *ast.GoStmt:
        l.goStmt(x)
    case *ast.SendStmt:
        channel:=l.single(x.Chan)
        t:=l.valueTypes[channel]
        q,ok:=t.Underlying().(*types.Chan)
        if !ok||q.Dir()==types.RecvOnly{l.bad(x,"send requires an actual checked send-capable channel")}
        value:=l.coerce(x.Value,l.contextualValue(x.Value,q.Elem()),q.Elem())
        l.emit(x,IRInstr{Op:IRChanSend,Inputs:[]IRValueID{channel,value},Type:l.typeID(t,x)})
    case *ast.SelectStmt:
        l.selectStmt(x,label)
    case *ast.TypeSwitchStmt:
        l.typeSwitchStmt(x,label)
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed statement %T",x))
    }
}

func(l *irASTLower) declarations(g *ast.GenDecl){
    switch g.Tok{
    case token.TYPE:
        for _,spec:=range g.Specs{
            t,ok:=spec.(*ast.TypeSpec);if !ok{l.bad(spec,"unproved local type declaration")}
            o:=l.p.Info.Defs[t.Name];if o==nil{l.bad(t,"unbound local type")}
            if template,err:=typedIRLocalGenericDeclarationOnly(l,t);err!=nil{l.bad(t,err.Error())}else if template{continue}
            l.typeID(o.Type(),t)
        }
    case token.CONST:
        // Constant expressions are compile-time Go values in Info.Types.
        // No runtime evaluation or local initialization is introduced.
        for _,spec:=range g.Specs{
            v,ok:=spec.(*ast.ValueSpec);if !ok{l.bad(spec,"unproved local constant")}
            for _,id:=range v.Names{
                if id.Name=="_"{continue}
                o,ok:=l.p.Info.Defs[id].(*types.Const);if !ok||o.Val()==nil{l.bad(id,"unbound local constant")}
            }
        }
    case token.VAR:
        for _,spec:=range g.Specs{
            v,ok:=spec.(*ast.ValueSpec);if !ok{l.bad(spec,"unproved local variable declaration")}
            ps:=make([]IRPlaceID,len(v.Names));ss:=make([]IRSymbolID,len(v.Names));ts:=make([]types.Type,len(v.Names))
            for i,id:=range v.Names{
                if id.Name=="_"{continue}
                o,ok:=l.p.Info.Defs[id].(*types.Var);if !ok{l.bad(id,"unbound declared local")}
                ss[i],ts[i]=l.symbol(o,id),o.Type()
                ps[i]=l.variablePlace(ss[i],ts[i],id)
            }
            if len(v.Values)==0{
                for i,s:=range ss{if s!=0{l.declare(s,ts[i],v)}}
                continue
            }
            values:=l.exprList(v.Values,len(ps),ts)
            for i,p:=range ps{if p!=0{values[i]=l.coerce(v,values[i],ts[i])}}
            for i,s:=range ss{
                if s!=0{
                    l.addLocal(s);l.emit(v,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(ts[i],v)})
                }
            }
            for i,p:=range ps{l.store(v,p,values[i])}
        }
    default:
        l.bad(g,"unimplemented local declaration kind")
    }
}

func(l *irASTLower) exprList(xs []ast.Expr,want int,context ...[]types.Type)[]IRValueID{
    var out []IRValueID
    for i,x:=range xs{
        arity:=1;if len(xs)==1{arity=want}
        if arity==1&&len(xs)==want&&len(context)==1&&len(context[0])==want{
            out=append(out,l.contextualValue(x,context[0][i]))
        }else{out=append(out,l.expr(x,arity)...)}
    }
    if len(out)!=want{n:=ast.Node(nil);if len(xs)>0{n=xs[0]};l.bad(n,"checked tuple arity differs from IR assignment")}
    return out
}

func(l *irASTLower) assign(a *ast.AssignStmt){
    if a.Tok!=token.ASSIGN&&a.Tok!=token.DEFINE{
        if len(a.Lhs)!=1||len(a.Rhs)!=1{l.bad(a,"compound assignment arity")}
        // Capture the original place operands once. The pinned Go
        // ordering stages RHS calls before the compound value read.
        p:=l.place(a.Lhs[0]);right:=l.contextualValue(a.Rhs[0],l.placeTypes[p]);left:=l.load(a,p)
        op,ok:=map[token.Token]token.Token{
            token.ADD_ASSIGN:token.ADD,token.SUB_ASSIGN:token.SUB,token.MUL_ASSIGN:token.MUL,
            token.QUO_ASSIGN:token.QUO,token.REM_ASSIGN:token.REM,token.AND_ASSIGN:token.AND,token.OR_ASSIGN:token.OR,
            token.XOR_ASSIGN:token.XOR,token.AND_NOT_ASSIGN:token.AND_NOT,token.SHL_ASSIGN:token.SHL,token.SHR_ASSIGN:token.SHR,
        }[a.Tok]
        if !ok{l.bad(a,"unproved compound operator")}
        t:=l.placeTypes[p]
        if op!=token.SHL&&op!=token.SHR{right=l.coerce(a,right,t)}
        value:=l.emit(a,IRInstr{Op:IRBinary,Token:op,Inputs:[]IRValueID{left,right}},t)[0]
        l.store(a,p,value);return
    }
    l.assignSampled(a,nil)
}
// For a selected receive, communication precedes address evaluation.
// For ordinary assignment, nil requests the original staged RHS evaluation.
func(l *irASTLower) assignSampled(a *ast.AssignStmt,sampled []IRValueID){
    // Go's assignment transaction evaluates all address operands of
    // left sides and all right sides before the first write. A variable
    // place is not a copied value; a pointer/map/slice place captures the
    // live header/operand exactly once. The second phase writes in source order.
    ps:=make([]IRPlaceID,len(a.Lhs));news:=make([]IRSymbolID,len(ps));ts:=make([]types.Type,len(ps))
    for i,left:=range a.Lhs{
        if id,ok:=ast.Unparen(left).(*ast.Ident);ok{
            if id.Name=="_"{continue}
            if a.Tok==token.DEFINE{
                if v,ok:=l.p.Info.Defs[id].(*types.Var);ok{
                    news[i],ts[i]=l.symbol(v,id),v.Type()
                    ps[i]=l.variablePlace(news[i],ts[i],left)
                    continue
                }
            }
        }
        ps[i]=l.place(left);ts[i]=l.placeTypes[ps[i]]
    }
    values:=sampled
    if values==nil{values=l.exprList(a.Rhs,len(ps),ts)}
    if len(values)!=len(ps){l.bad(a,"assignment arity differs from sampled values")}
    // Complete assignment conversions before stores, too.
    for i,p:=range ps{if p!=0{values[i]=l.coerce(a,values[i],ts[i])}}
    for i,s:=range news{
        if s!=0{l.addLocal(s);l.emit(a,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(ts[i],a)})}
    }
    for i,p:=range ps{l.store(a,p,values[i])}
}

func(l *irASTLower) ret(r *ast.ReturnStmt){
    n:=l.sig.Results().Len()
    named:=n!=0
    anyNamed:=false
    for i:=0;i<n;i++{
        hasName:=l.sig.Results().At(i).Name()!=""
        named=named&&hasName
        anyNamed=anyNamed||hasName
    }
    if anyNamed&&!named{l.bad(r,"checked result signature mixes named and unnamed slots")}
    if len(r.Results)==0{
        if n!=0&&!named{l.bad(r,"bare return without named results")}
        // Named results remain the live Go slots. A normal-return LIFO
        // defer epilogue may modify them; reading them here would freeze
        // the wrong values before that epilogue.
        l.term(r,IRTerminator{Kind:IRReturn,UseResultSlots:named})
        return
    }
    targets:=make([]types.Type,n)
    for i:=range targets{targets[i]=l.sig.Results().At(i).Type()}
    values:=l.exprList(r.Results,n,targets)
    for i:=range values{values[i]=l.coerce(r,values[i],targets[i])}
    if named{
        // All return expressions and assignment conversions precede
        // writes to actual named result storage, even the blank slot.
        for i,value:=range values{
            l.store(r,l.variablePlace(l.fn.Results[i],targets[i],r),value)
        }
        l.term(r,IRTerminator{Kind:IRReturn,UseResultSlots:true})
    }else{
        // Unnamed results are the already evaluated values; cleanup
        // executes later without reevaluating these expressions.
        l.term(r,IRTerminator{Kind:IRReturn,Inputs:values})
    }
}

func(l *irASTLower) withFrame(f irLowerFrame,work func()){
    l.frames=append(l.frames,f);work();l.frames=l.frames[:len(l.frames)-1]
}

func(l *irASTLower) branchStmt(x *ast.BranchStmt){
    var lab *types.Label
    if x.Label!=nil{lab,_=l.p.Info.Uses[x.Label].(*types.Label);if lab==nil{l.bad(x,"unbound branch label")}}
    if l.rangeCallback&&(x.Tok==token.GOTO||x.Label!=nil){
        if lab==nil||l.rangeLabels==nil{l.bad(x,"missing checked range label plan")}
        if l.rangeLabels.branches[x]!=lab{
            if l.binding!=nil{
                if site:=l.binding.RangeBranchStatement(l.fn.Closure,x);site!=nil{
                    if site.Label!=lab||site.Tok!=x.Tok{l.bad(x,"different actual checked nonlocal branch")}
                    l.rangeBranchTransfer(x,site)
                    return
                }
            }
            l.bad(x,"range callback needs nonlocal label lowering")
        }
    }
    var target IRBlockID
    if x.Tok==token.GOTO{target=l.labels[lab]}else{
        for i:=len(l.frames)-1;i>=0;i--{
            f:=l.frames[i]
            if lab!=nil&&f.label!=lab{continue}
            switch x.Tok{case token.BREAK:target=f.exit;case token.CONTINUE:target=f.next;case token.FALLTHROUGH:target=f.fall}
            if target!=0{break}
        }
    }
    if target==0{l.bad(x,"branch has no checked target")}
    l.current()
    l.jump(x,target)
}

func(l *irASTLower) forStmt(x *ast.ForStmt,label *types.Label){
    l.stmt(x.Init,nil)
    cond,body,post,done:=l.block(),l.block(),l.block(),l.block()
    l.current();l.jump(x,cond)
    l.cur=cond
    if x.Cond==nil{l.jump(x,body)}else{l.branch(x,l.single(x.Cond),body,done)}
    l.cur=body
    l.withFrame(irLowerFrame{label:label,exit:done,next:post},func(){l.stmts(x.Body.List)})
    l.jump(x,post)
    l.cur=post
    // Go 1.22+ for declaration variables are distinct iteration cells.
    // Snapshot all old values, establish fresh slots, then run Post.
    if a,ok:=x.Init.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&l.loopFresh(x){
        var vars []*types.Var;var values []IRValueID
        for _,left:=range a.Lhs{
            id,_:=ast.Unparen(left).(*ast.Ident)
            if id==nil||id.Name=="_"{continue}
            v,_:=l.p.Info.Defs[id].(*types.Var);if v==nil{continue}
            vars=append(vars,v);values=append(values,l.load(x,l.variablePlace(l.symbol(v,x),v.Type(),x)))
        }
        for i,v:=range vars{
            s:=l.symbol(v,x)
            l.emit(x,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(v.Type(),x)})
            l.store(x,l.variablePlace(s,v.Type(),x),values[i])
        }
    }
    l.stmt(x.Post,nil);l.jump(x,cond)
    l.cur=done
}

func irRangeVar(x ast.Expr)bool{
    if x==nil{return false}
    id,_:=ast.Unparen(x).(*ast.Ident)
    return id==nil||id.Name!="_"
}
func irRangeArity(x *ast.RangeStmt)int{
    if irRangeVar(x.Value){return 2}
    if irRangeVar(x.Key){return 1}
    return 0
}
func(l *irASTLower) rangeStmt(x *ast.RangeStmt,label *types.Label){
    t:=l.goType(x.X)
    if t==nil{l.bad(x,"range expression has no checked type")}
    // The ordinary finite-complex storage scope does not grant range
    // semantics. Check actual source storage before a zero/index-only range
    // becomes IRLen or a constant counted loop, possibly erasing the operand.
    // Runtime interface method signatures alone are metadata, not storage;
    // the independent dynamic payload/call and complex preparation proofs
    // remain unchanged. Ordinary len is unchanged.
    if typedIRRangePhysicalContainsComplex(t){
        l.bad(x,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile")
    }
    arity:=irRangeArity(x)
    if b,ok:=t.Underlying().(*types.Basic);ok&&b.Info()&types.IsInteger!=0{
        if arity>1{l.bad(x,"integer range has no second value")}
        if b.Info()&types.IsUntyped!=0{
            if irRangeVar(x.Key)&&x.Tok==token.ASSIGN{t=l.goType(x.Key)}
            if basic,ok:=t.Underlying().(*types.Basic);ok&&basic.Info()&types.IsUntyped!=0{t=types.Default(t)}
        }
        bound:=l.coerce(x,l.single(x.X),t)
        l.countRange(x,label,t,bound)
        return
    }
    var key,value types.Type
    var fixed *types.Array
    switch q:=t.Underlying().(type){
    case *types.Array:
        fixed=q;key,value=types.Typ[types.Int],q.Elem()
    case *types.Pointer:
        a,_:=q.Elem().Underlying().(*types.Array)
        if a==nil{l.bad(x,"range pointer does not point to an array")}
        fixed=a;key,value=types.Typ[types.Int],a.Elem()
    case *types.Slice:
        key,value=types.Typ[types.Int],q.Elem()
    case *types.Map:
        key,value=q.Key(),q.Elem()
    case *types.Basic:
        if q.Info()&types.IsString==0{l.bad(x,"unproved basic range source")}
        // An untyped string constant is evaluated as its default string
        // type by range. Keep the state and evaluated operand in that
        // same checked runtime type rather than inventing an untyped
        // iterator. A named string retains its actual checked type.
        if q.Info()&types.IsUntyped!=0{t=types.Default(t)}
        key,value=types.Typ[types.Int],types.Typ[types.Rune]
    case *types.Chan:
        if q.Dir()==types.SendOnly||arity>1{l.bad(x,"channel range requires a receive-capable source and at most one value")}
        source:=l.single(x.X)
        l.prepareRangeSlots(x)
        next,body,done:=l.block(),l.block(),l.block()
        l.current();l.jump(x,next);l.cur=next
        row:=l.emit(x,IRInstr{Op:IRChanRecv,Inputs:[]IRValueID{source},Type:l.typeID(t,x)},q.Elem(),types.Typ[types.Bool])
        l.branch(x,row[1],body,done);l.cur=body
        l.bindRangeValues(x,row[:arity])
        l.withFrame(irLowerFrame{label:label,exit:done,next:next},func(){l.stmts(x.Body.List)})
        l.jump(x,next);l.cur=done
        return
    case *types.Signature:
        l.rangeFunction(x)
        return
    default:l.bad(x,"unproved checked range source type")
    }
    if arity==2&&value==nil{l.bad(x,"range source cannot provide a second value")}
    // Index-only array ranges do not load array elements or dereference
    // a possibly nil array pointer. The spec omits evaluation of the
    // range expression when len(x) is constant (no nonconstant calls or
    // receives); otherwise preserve the actual single evaluation.
    if fixed!=nil&&arity<=1{
        if !typedIRIndexOnlyArrayRangeElidesOperand(l.p,x,l.p.Info.TypeOf(x.X)){l.single(x.X)}
        bound:=l.constValue(x,types.Typ[types.Int],constant.MakeInt64(fixed.Len()))
        l.countRange(x,label,types.Typ[types.Int],bound);return
    }
    source:=l.single(x.X)
    if basic,ok:=t.Underlying().(*types.Basic);ok&&basic.Info()&types.IsString!=0{
        source=l.coerce(x,source,t)
    }
    if _,slice:=t.Underlying().(*types.Slice);slice&&arity<=1{
        bound:=l.emit(x,IRInstr{Op:IRLen,Inputs:[]IRValueID{source}},types.Typ[types.Int])[0]
        l.countRange(x,label,types.Typ[types.Int],bound);return
    }
    valueID:=IRTypeID(0)
    if value!=nil{valueID=l.typeID(value,x)}
    l.prepareRangeSlots(x)
    stateType:=l.program.RangeStateType(l.typeID(t,x),l.typeID(key,x),valueID)
    if stateType==0{l.bad(x,"cannot intern typed range state")}
    state:=l.fn.NewValue(stateType,l.span(x))
    l.emit(x,IRInstr{Op:IRRangeInit,Inputs:[]IRValueID{source},Results:[]IRValueID{state},Type:stateType,Index:arity})
    next,body,done:=l.block(),l.block(),l.block()
    l.current();l.jump(x,next);l.cur=next
    results:=[]types.Type{types.Typ[types.Bool]}
    if arity>=1{results=append(results,key)}
    if arity==2{results=append(results,value)}
    row:=l.emit(x,IRInstr{Op:IRRangeNext,Inputs:[]IRValueID{state},Type:stateType,Index:arity},results...)
    l.branch(x,row[0],body,done);l.cur=body
    l.bindRangeValues(x,row[1:])
    l.withFrame(irLowerFrame{label:label,exit:done,next:next},func(){l.stmts(x.Body.List)})
    l.jump(x,next);l.cur=done
}
// The iterator executes synchronously, yielding to the actual source
// loop body as a checked synthetic callable. No eager collection occurs.
// Verify the bound return receipt uses the original lexical function's
// actual result slots and one shared private control cell. A synthetic
// yield callback's own bool result is never an outer Go return value.
func(l *irASTLower) checkedRangeReturnPlan(n ast.Node,plan *typedIRRangeReturnPlan)bool{
    if plan==nil||l.binding==nil||plan.Owner==nil||plan.Signature==nil||
        plan.Owner.Instance!=l.fn.Instance||plan.Owner.Package!=l.fn.Package||
        l.program.Function(plan.Owner.Symbol)!=plan.Owner||plan.Owner.InitOwner||
        len(plan.Results)!=len(plan.Owner.Results)||len(plan.Results)!=plan.Signature.Results().Len(){
        l.bad(n,"missing actual lexical range-return owner")
    }
    has:=func(ids []IRSymbolID,id IRSymbolID)bool{
        for _,x:=range ids{if x==id{return true}}
        return false
    }
    slot:=func(id IRSymbolID,t types.Type){
        if id==0||int(id)>=len(l.program.Symbols){l.bad(n,"missing actual range-return slot")}
        s:=l.program.Symbols[id]
        if s.Global||s.Kind!=IRSymbolVar||s.Package!=plan.Owner.Package||
            s.Type==0||int(s.Type)>=len(l.program.Types)||l.program.Types[s.Type].Go==nil||
            !types.Identical(l.program.Types[s.Type].Go,l.actual(t,n))||
            !has(plan.Owner.CapturedCells,id){
            l.bad(n,"range-return slot differs from original typed storage")
        }
        if l.fn!=plan.Owner&&!has(l.fn.Captures,id){
            l.bad(n,"range callback lacks the same captured return slot")
        }
    }
    if l.fn==plan.Owner{
        if l.rangeCallback||l.binding.RangeReturnOwner(l.fn)!=plan{
            l.bad(n,"different checked range-return source owner")
        }
    }else if !l.rangeCallback||l.binding.RangeReturnClosure(l.fn.Closure)!=plan{
        l.bad(n,"range-return propagation crossed a different lexical function")
    }
    if !has(plan.Owner.Locals,plan.Flag){l.bad(n,"range-return control flag is not owner-local")}
    slot(plan.Flag,types.Typ[types.Bool])
    named:=len(plan.Results)!=0
    anyNamed:=false
    for i,id:=range plan.Results{
        result:=plan.Signature.Results().At(i)
        if id!=plan.Owner.Results[i]||id==plan.Flag{
            l.bad(n,"range-return result differs from original function result")
        }
        slot(id,result.Type())
        hasName:=result.Name()!=""
        named=named&&hasName
        anyNamed=anyNamed||hasName
    }
    if anyNamed&&!named{l.bad(n,"invalid mixed range-return result signature")}
    return named
}

func(l *irASTLower) rangeNonlocalReturn(r *ast.ReturnStmt){
    if l.binding==nil||!l.binding.RangeReturnStatement(l.fn.Closure,r){
        l.bad(r,"range callback lacks the checked nonlocal return")
    }
    plan:=l.binding.RangeReturnClosure(l.fn.Closure)
    named:=l.checkedRangeReturnPlan(r,plan)
    if len(r.Results)==0{
        if len(plan.Results)!=0&&!named{l.bad(r,"bare range return without named results")}
    }else{
        targets:=make([]types.Type,len(plan.Results))
        for i:=range targets{targets[i]=plan.Signature.Results().At(i).Type()}
        values:=l.exprList(r.Results,len(targets),targets)
        for i,v:=range values{values[i]=l.coerce(r,v,targets[i])}
        // All original results are evaluated and converted before
        // writing the original enclosing function's result cells.
        for i,v:=range values{
            l.store(r,l.variablePlace(plan.Results[i],targets[i],r),v)
        }
    }
    l.store(r,l.variablePlace(plan.Flag,types.Typ[types.Bool],r),
        l.constValue(r,types.Typ[types.Bool],constant.MakeBool(true)))
    l.rangeReturnFalse(r)
}

func(l *irASTLower) rangeReturnFalse(n ast.Node){
    if !l.rangeCallback||l.sig.Results().Len()!=1||
        !types.Identical(l.sig.Results().At(0).Type(),types.Typ[types.Bool]){
        l.bad(n,"range return needs its own actual bool continuation")
    }
    v:=l.constValue(n,types.Typ[types.Bool],constant.MakeBool(false))
    l.term(n,IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{v}})
}

func(l *irASTLower) rangeFunction(x *ast.RangeStmt){
    if l.binding==nil{l.bad(x,"function range needs the common yield/callback control runtime")}
    c:=l.binding.Graph.RangeClosure(l.fn.Instance,x)
    if c==nil||c.Range!=x||c.Signature==nil||c.Package!=l.p{
        l.bad(x,"missing checked synthetic range callback")
    }
    plan:=l.binding.RangeReturnClosure(c.ID)
    named:=false
    if plan!=nil{named=l.checkedRangeReturnPlan(x,plan)}
    iterator:=l.single(x.X)
    body:=l.closureValue(x,c)
    l.emit(x,IRInstr{Op:IRRangeFuncCall,Inputs:[]IRValueID{iterator,body},Closure:c.ID,Instance:c.Instance})
    if plan==nil{
        l.rangeBranchAfter(x,c)
        return
    }
    // The iterator has returned normally, including its own deferred
    // cleanup. Only now may a pending nonlocal return propagate through
    // another synchronous yield frame, or leave the original function.
    pending:=l.load(x,l.variablePlace(plan.Flag,types.Typ[types.Bool],x))
    leave,next:=l.block(),l.block()
    l.branch(x,pending,leave,next)
    l.cur=leave
    if l.rangeCallback{
        l.rangeReturnFalse(x)
    }else if named{
        // Keep the same live named result cells through the outer LIFO
        // epilogue; no premature copy before the source function exits.
        l.term(x,IRTerminator{Kind:IRReturn,UseResultSlots:true})
    }else{
        values:=make([]IRValueID,len(plan.Results))
        for i,id:=range plan.Results{
            t:=plan.Signature.Results().At(i).Type()
            values[i]=l.load(x,l.variablePlace(id,t,x))
        }
        l.term(x,IRTerminator{Kind:IRReturn,Inputs:values})
    }
    l.cur=next
    l.rangeBranchAfter(x,c)
}

func(l *irASTLower) rangeBody(c *typedIRClosure){
    if c==nil||c.Range==nil||c.Range.Body==nil||c.Signature!=l.sig||
        l.fn.Closure!=c.ID||l.fn.Instance!=c.Instance||l.fn.Body!=c.Range.Body||
        l.sig.Results().Len()!=1||!types.Identical(l.sig.Results().At(0).Type(),types.Typ[types.Bool]){
        l.bad(nil,"invalid checked synthetic range callback body")
    }
    x:=c.Range;l.rangeCallback=true
    if err:=typedIRRangeFunctionVersion(l.p,x);err!=nil{l.bad(x,err.Error())}
    if l.binding==nil||l.binding.Graph==nil{l.bad(x,"missing checked concrete range callback owner")}
    instance:=l.binding.Graph.Instance(l.fn.Instance)
    if instance==nil||instance.Package!=l.p{l.bad(x,"different checked range instance")}
    plan,err:=typedIRRangeLocalPlan(instance,x)
    if err!=nil{l.bad(x,err.Error())}
    l.rangeLabels=plan
    for _,lab:=range plan.locals{
        if lab==nil||l.labels[lab]!=0{l.bad(x,"different checked callback-local label definition")}
        l.labels[lab]=l.block()
    }
    arity:=irRangeArity(x)
    if arity>len(l.fn.Params)||len(l.fn.Params)!=l.sig.Params().Len(){l.bad(x,"checked yield arity differs from range destinations")}
    values:=make([]IRValueID,arity)
    for i:=range values{
        t:=l.sig.Params().At(i).Type()
        values[i]=l.load(x,l.variablePlace(l.fn.Params[i],t,x))
    }
    l.bindRangeValues(x,values)
    stop,keep:=l.block(),l.block()
    l.withFrame(irLowerFrame{label:plan.self,exit:stop,next:keep},func(){l.stmts(x.Body.List)})
    l.jump(x,keep)
    l.cur=stop
    v:=l.constValue(x,types.Typ[types.Bool],constant.MakeBool(false))
    l.term(x,IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{v}})
    l.cur=keep
    v=l.constValue(x,types.Typ[types.Bool],constant.MakeBool(true))
    l.term(x,IRTerminator{Kind:IRReturn,Inputs:[]IRValueID{v}})
    for i:=1;i<len(l.fn.Blocks);i++{
        if l.fn.Blocks[i].Term.Kind==IRTermInvalid{
            l.fn.Blocks[i].Term=IRTerminator{Kind:IRUnreachable,Span:l.span(x)}
        }
    }
}

// Shared checked array-range operand decision. Use the original Go
// checker type, not the instantiated carrier. Pinned Go 1.26.3 evaluates
// a type-parameter range operand even when specialized to a fixed array.
// The concrete carrier still determines the counted-loop length.
func typedIRIndexOnlyArrayRangeElidesOperand(source *Package,r *ast.RangeStmt,t types.Type)bool{
    if source==nil||source.Info==nil||r==nil||r.X==nil||t==nil||irRangeArity(r)>1{return false}
    switch u:=t.Underlying().(type){
    case *types.Array:
    case *types.Pointer:
        if _,ok:=u.Elem().Underlying().(*types.Array);!ok{return false}
    default:return false
    }
    if !typedIRConstantArrayLength(source,r.X){return false}
    // Pinned Go 1.26.3 preserves potentially trapping evaluation when
    // a second blank binding is syntactically present, unlike a one-key
    // range. Skip only a separately proven inert operand in that case.
    return r.Value==nil||typedIRArrayRangeOperandNontrapping(source,r.X)
}

// This is deliberately a small source proof of nontrapping value
// formation, not general purity or a proof of nil/index bounds.
func typedIRArrayRangeOperandNontrapping(source *Package,x ast.Expr)bool{
    if source==nil||source.Info==nil||x==nil{return false}
    x=ast.Unparen(x)
    tv,ok:=source.Info.Types[x]
    if !ok||tv.Type==nil||tv.IsType(){return false}
    if tv.Value!=nil{return true}
    switch n:=x.(type){
    case *ast.Ident:
        _,ok:=source.Info.Uses[n].(*types.Var);return ok
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(n.X).(*ast.Ident);if id==nil||source.Info.Selections[n]!=nil{return false}
        pkg,_:=source.Info.Uses[id].(*types.PkgName)
        v,_:=source.Info.Uses[n.Sel].(*types.Var)
        return pkg!=nil&&pkg.Pkg()==source.Type&&v!=nil&&v.Pkg()==pkg.Imported()
    case *ast.CompositeLit:
        if _,ok:=tv.Type.Underlying().(*types.Array);!ok{return false}
        for _,value:=range n.Elts{
            if pair,ok:=value.(*ast.KeyValueExpr);ok{
                key:=source.Info.Types[ast.Unparen(pair.Key)]
                if key.Value==nil{return false}
                value=pair.Value
            }
            if !typedIRArrayRangeOperandNontrapping(source,value){return false}
        }
        return true
    default:return false
    }
}

func typedIRConstantArrayLength(source *Package,x ast.Expr)bool{
    constantLength:=true
    ast.Inspect(x,func(n ast.Node)bool{
        if !constantLength{return false}
        if expr,ok:=n.(ast.Expr);ok{
            tv:=source.Info.Types[expr]
            if tv.IsType()||tv.Value!=nil{return false}
        }
        switch a:=n.(type){
        case *ast.FuncLit:
            // A nested body is not executed by a function literal.
            return false
        case *ast.UnaryExpr:
            if a.Op==token.ARROW{constantLength=false}
        case *ast.CallExpr:
            if !source.Info.Types[a.Fun].IsType()&&source.Info.Types[a].Value==nil{constantLength=false}
        }
        return constantLength
    })
    return constantLength
}

func(l *irASTLower) countRange(x *ast.RangeStmt,label *types.Label,t types.Type,bound IRValueID){
    l.prepareRangeSlots(x)
    index:=l.temporary(t,x);l.store(x,index,l.constValue(x,t,constant.MakeInt64(0)))
    cond,body,post,done:=l.block(),l.block(),l.block(),l.block()
    l.current();l.jump(x,cond);l.cur=cond
    i:=l.load(x,index)
    test:=l.emit(x,IRInstr{Op:IRBinary,Token:token.LSS,Inputs:[]IRValueID{i,bound}},types.Typ[types.Bool])[0]
    l.branch(x,test,body,done);l.cur=body
    if irRangeArity(x)==1{l.bindRangeValues(x,[]IRValueID{i})}
    l.withFrame(irLowerFrame{label:label,exit:done,next:post},func(){l.stmts(x.Body.List)})
    l.jump(x,post);l.cur=post
    prev:=l.load(x,index)
    next:=l.emit(x,IRInstr{Op:IRBinary,Token:token.ADD,Inputs:[]IRValueID{prev,l.constValue(x,t,constant.MakeInt64(1))}},t)[0]
    l.store(x,index,next);l.jump(x,cond);l.cur=done
}
// Loop variable identity follows the checker-effective version of the
// physical source file, including a per-file Go build version. For
// older Go source, the declaration has one reused slot; modern source
// creates its next iteration cell each time. Ordinary addresses and
// escaping closures observe the same actual storage rule.
func(l *irASTLower) loopFresh(n ast.Node)bool{
    fresh,err:=typedIRLoopFresh(l.p,n)
    if err!=nil{l.bad(n,err.Error())}
    return fresh
}
func(l *irASTLower) prepareRangeSlots(x *ast.RangeStmt){
    if x.Tok!=token.DEFINE||l.loopFresh(x){return}
    // The old declaration's one live slot exists before the first
    // iteration store. The range expression has already been evaluated.
    for _,expr:=range []ast.Expr{x.Key,x.Value}{
        if !irRangeVar(expr){continue}
        id,_:=ast.Unparen(expr).(*ast.Ident)
        v,_:=l.p.Info.Defs[id].(*types.Var)
        if v==nil{l.bad(x,"unbound old range declaration")}
        symbol:=l.symbol(v,x)
        l.declare(symbol,v.Type(),x)
    }
}

func(l *irASTLower) bindRangeValues(x *ast.RangeStmt,values []IRValueID){
    lhs:=[]ast.Expr{x.Key,x.Value}
    if len(values)!=irRangeArity(x){l.bad(x,"range row arity differs from checked destinations")}
    places:=make([]IRPlaceID,len(values));news:=make([]IRSymbolID,len(values))
    fresh:=x.Tok==token.DEFINE&&l.loopFresh(x)
    for i:=range values{
        if !irRangeVar(lhs[i]){continue}
        if x.Tok==token.DEFINE{
            id,_:=ast.Unparen(lhs[i]).(*ast.Ident)
            v,_:=l.p.Info.Defs[id].(*types.Var)
            if v==nil{l.bad(x,"unbound checked range declaration")}
            symbol:=l.symbol(v,x)
            if fresh{news[i]=symbol}else if !l.local[symbol]{l.bad(x,"old range variable lacks its reused slot")}
            places[i]=l.variablePlace(symbol,v.Type(),x)
        }else{places[i]=l.place(lhs[i])}
    }
    // Assignment range destinations may contain actual address operands;
    // stage all of them before any row store.
    for i,p:=range places{if p!=0{values[i]=l.coerce(x,values[i],l.placeTypes[p])}}
    for i,s:=range news{
        if s!=0{
            l.addLocal(s);l.emit(x,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(l.placeTypes[places[i]],x)})
        }
    }
    for i,p:=range places{l.store(x,p,values[i])}
}

func(l *irASTLower) switchStmt(x *ast.SwitchStmt,label *types.Label){
    l.stmt(x.Init,nil)
    tag:=IRValueID(0)
    if x.Tag==nil{tag=l.constValue(x,types.Typ[types.Bool],constant.MakeBool(true))}else{tag=l.single(x.Tag)}
    done:=l.block()
    var cases []*ast.CaseClause;var bodies []IRBlockID
    miss:=done
    for _,stmt:=range x.Body.List{
        c,ok:=stmt.(*ast.CaseClause);if !ok{l.bad(stmt,"unproved switch clause")}
        target:=l.block();cases=append(cases,c);bodies=append(bodies,target)
        if len(c.List)==0{miss=target}
    }
    for i,c:=range cases{
        for _,candidate:=range c.List{
            var eq IRValueID
            if l.nilLiteral(candidate){eq=l.emit(candidate,IRInstr{Op:IRIsNil,Token:token.EQL,Inputs:[]IRValueID{tag}},types.Typ[types.Bool])[0]
            }else{
                // An expression switch compares each evaluated case to a
                // single captured tag using the same Go equality rules as
                // ==. Either side, not necessarily the case, can require
                // boxing into the other operand's interface type.
                value:=l.single(candidate)
                var tagNode ast.Node=x.Tag
                if x.Tag==nil{tagNode=x}
                a,b:=l.equalityOperands(tagNode,candidate,tag,value)
                eq=l.emit(candidate,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{a,b}},types.Typ[types.Bool])[0]
            }
            probe:=l.block();l.branch(candidate,eq,bodies[i],probe);l.cur=probe
        }
    }
    l.current();l.jump(x,miss)
    for i,c:=range cases{
        l.cur=bodies[i]
        fall:=IRBlockID(0);if i+1<len(cases){fall=bodies[i+1]}
        l.withFrame(irLowerFrame{label:label,exit:done,fall:fall},func(){l.stmts(c.Body)})
        l.jump(c,done)
    }
    l.cur=done
}

// Type-switch probes evaluate the interface value once. Each original
// clause's implicit Go variable receives its own checked type: a single
// non-nil type narrows it; multiple/default/nil preserve the interface.
func(l *irASTLower) typeSwitchStmt(x *ast.TypeSwitchStmt,label *types.Label){
    l.stmt(x.Init,nil)
    var assertion *ast.TypeAssertExpr
    bound:=false
    switch g:=x.Assign.(type){
    case *ast.ExprStmt:
        assertion,_=ast.Unparen(g.X).(*ast.TypeAssertExpr)
    case *ast.AssignStmt:
        if g.Tok!=token.DEFINE||len(g.Lhs)!=1||len(g.Rhs)!=1{l.bad(g,"unproved type-switch guard assignment")}
        id,_:=ast.Unparen(g.Lhs[0]).(*ast.Ident)
        if id==nil{l.bad(g,"unbound type-switch guard")}
        assertion,_=ast.Unparen(g.Rhs[0]).(*ast.TypeAssertExpr)
        bound=true
    default:l.bad(x,"unproved type-switch guard")
    }
    if assertion==nil||assertion.Type!=nil{l.bad(x,"unproved checked type-switch expression")}
    value:=l.single(assertion.X);originalType:=l.valueTypes[value]
    if !irRuntimeInterface(originalType){l.bad(assertion,"type switch requires a runtime interface")}
    done:=l.block();miss:=done
    var cases []*ast.CaseClause;var bodies []IRBlockID
    for _,stmt:=range x.Body.List{
        c,ok:=stmt.(*ast.CaseClause);if !ok{l.bad(stmt,"unproved type-switch clause")}
        target:=l.block();cases=append(cases,c);bodies=append(bodies,target)
        if len(c.List)==0{miss=target}
    }
    narrowed:=map[*ast.CaseClause]IRValueID{}
    for i,c:=range cases{
        for _,candidate:=range c.List{
            probe:=l.block()
            var matches IRValueID
            // In a type-switch list the predeclared nil is not a TypeName.
            id,_:=ast.Unparen(candidate).(*ast.Ident)
            if id!=nil&&l.p.Info.Uses[id]==types.Universe.Lookup("nil"){
                matches=l.emit(candidate,IRInstr{Op:IRIsNil,Token:token.EQL,Inputs:[]IRValueID{value}},types.Typ[types.Bool])[0]
            }else{
                tv:=l.p.Info.Types[ast.Unparen(candidate)]
                if !tv.IsType()||tv.Type==nil{l.bad(candidate,"unproved type-switch case type")}
                pair:=l.emit(candidate,IRInstr{Op:IRTypeAssert,Inputs:[]IRValueID{value},Type:l.typeID(tv.Type,candidate)},tv.Type,types.Typ[types.Bool])
                matches=pair[1]
                if len(c.List)==1{narrowed[c]=pair[0]}
            }
            l.branch(candidate,matches,bodies[i],probe);l.cur=probe
        }
    }
    l.current();l.jump(x,miss)
    for i,c:=range cases{
        l.cur=bodies[i]
        if bound{
            v,_:=l.p.Info.Implicits[c].(*types.Var)
            if v==nil{l.bad(c,"missing checked case-local type-switch variable")}
            if v.Name()!="_"{
                s:=l.symbol(v,c);l.addLocal(s)
                l.emit(c,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(v.Type(),c)})
                selected:=narrowed[c];if selected==0{selected=value}
                l.store(c,l.variablePlace(s,v.Type(),c),selected)
            }
        }
        l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(c.Body)})
        l.jump(c,done)
    }
    l.cur=done
}

func(l *irASTLower) nilLiteral(n ast.Expr)bool{
    if n==nil{return false}
    id,_:=ast.Unparen(n).(*ast.Ident)
    return id!=nil&&l.p.Info.Uses[id]==types.Universe.Lookup("nil")
}
func(l *irASTLower) contextualValue(n ast.Expr,t types.Type)IRValueID{
    if !l.nilLiteral(n){return l.single(n)}
    return l.typedNilValue(n,n,t)
}
// A canonical nil literal has no evaluated operand. When a checked
// conversion gives it its actual type, the resulting typed zero belongs
// to the whole conversion expression, not just the inner literal.
// Ordinary contextual nil still belongs to the literal itself.
func(l *irASTLower) typedNilValue(origin ast.Node,literal ast.Expr,t types.Type)IRValueID{
    if !l.nilLiteral(literal){l.bad(origin,"typed nil requires the canonical checked nil literal")}
    t=l.actual(t,origin)
    if t==nil||irIsUntyped(t)||!types.AssignableTo(types.Typ[types.UntypedNil],t){l.bad(origin,"nil needs a checked nil-able operand type")}
    // A literal nil in a known type context is the actual typed zero.
    // A typed-nil concrete pointer subsequently boxed into an interface
    // remains a distinct, non-nil interface value.
    return l.emit(origin,IRInstr{Op:IRZero},t)[0]
}
func irIsUntyped(t types.Type)bool{
    if t==nil{return false}
    b,_:=t.Underlying().(*types.Basic)
    return b!=nil&&b.Info()&types.IsUntyped!=0
}
func(l *irASTLower) contextualBinary(x *ast.BinaryExpr,a,b IRValueID)(IRValueID,IRValueID){
    left:=l.valueTypes[a]
    if x.Op==token.SHL||x.Op==token.SHR{
        t:=l.goType(x)
        if irIsUntyped(left)&&!irIsUntyped(t)&&types.AssignableTo(left,t){a=l.coerce(x.X,a,t)}
        return a,b
    }
    if x.Op==token.EQL||x.Op==token.NEQ{return l.equalityOperands(x.X,x.Y,a,b)}
    return l.contextualPair(x.X,x.Y,a,b)
}
func(l *irASTLower) contextualPair(leftNode,rightNode ast.Node,a,b IRValueID)(IRValueID,IRValueID){
    left,right:=l.valueTypes[a],l.valueTypes[b]
    if irIsUntyped(left)&&!irIsUntyped(right)&&types.AssignableTo(left,right){
        target:=right
        if irRuntimeInterface(target){target=types.Default(left)}
        a=l.coerce(leftNode,a,target)
    }else if irIsUntyped(right)&&!irIsUntyped(left)&&types.AssignableTo(right,left){
        target:=left
        if irRuntimeInterface(target){target=types.Default(right)}
        b=l.coerce(rightNode,b,target)
    }
    return a,b
}
func(l *irASTLower) equalityOperands(leftNode,rightNode ast.Node,a,b IRValueID)(IRValueID,IRValueID){
    a,b=l.contextualPair(leftNode,rightNode,a,b)
    left,right:=l.valueTypes[a],l.valueTypes[b]
    if irRuntimeInterface(left)&&types.AssignableTo(right,left){
        b=l.coerce(rightNode,b,left)
    }else if irRuntimeInterface(right)&&types.AssignableTo(left,right){
        a=l.coerce(leftNode,a,right)
    }
    return a,b
}
func(l *irASTLower) single(n ast.Expr)IRValueID{
    values:=l.expr(n,1)
    if len(values)!=1{l.bad(n,"expression does not have one checked value")}
    return values[0]
}
// A language-level comparison yields an untyped boolean and may
// acquire a named boolean type from its checked assignment context.
// Preserve that actual result instead of inventing a typed built-in bool.
func(l *irASTLower) checkedBoolean(n ast.Node,t types.Type)types.Type{
    t=l.actual(t,n)
    if t==nil{l.bad(n,"checked boolean result lacks Go type")}
    basic,ok:=t.Underlying().(*types.Basic)
    if !ok||basic.Info()&types.IsBoolean==0{l.bad(n,"checked result is not a Go boolean")}
    return t
}

// go/types records comma-ok assignment as a tuple after materializing
// each original result's actual contextual type. The first value remains
// the map element or asserted type; the second can be a named boolean.
// Keep both values in one producer, without a second lookup/assertion or
// an implicit conversion from an already typed built-in bool.
func(l *irASTLower) commaOKTypes(n ast.Expr,nativeValue types.Type)(types.Type,types.Type){
    tv,known:=l.p.Info.Types[ast.Unparen(n)]
    tuple,ok:=l.goType(n).(*types.Tuple)
    if !known||!tv.HasOk()||!ok||tuple.Len()!=2{
        l.bad(n,"comma-ok expression lacks its checked result tuple")
    }
    value:=tuple.At(0).Type()
    result:=l.checkedBoolean(n,tuple.At(1).Type())
    if !types.Identical(value,l.actual(nativeValue,n))||irIsUntyped(result){
        l.bad(n,"comma-ok result differs from the checked value and boolean types")
    }
    return value,result
}

func(l *irASTLower) resultTypes(n ast.Expr)[]types.Type{
    t:=l.goType(n)
    if t==nil{return nil}
    if tuple,ok:=t.(*types.Tuple);ok{
        out:=make([]types.Type,tuple.Len())
        for i:=range out{out[i]=tuple.At(i).Type()}
        return out
    }
    return []types.Type{t}
}
func(l *irASTLower) expr(n ast.Expr,want int)[]IRValueID{
    if n==nil{l.bad(n,"missing Go expression")}
    n=ast.Unparen(n)
    info:=l.p.Info
    tv,known:=info.Types[n]
    if known&&tv.IsType(){l.bad(n,"a Go type is not a runtime expression")}
    if known&&tv.Value!=nil{
        return []IRValueID{l.constValue(n,tv.Type,tv.Value)}
    }
    // The checker-constant case above is already exact. A layout call
    // in a generic body may instead have a variable-size source type.
    // Lower its actual specialized Go layout without evaluating the
    // operand, invoking a function, or loading a selected field.
    if call,ok:=n.(*ast.CallExpr);ok{
        if operation,layout:=typedIRGoLayoutCall(l.p,call);layout{
            actual:=func(t types.Type)(types.Type,error){
                if l.binding==nil{return t,nil}
                return l.binding.Graph.ActualType(l.fn.Instance,t)
            }
            if !types.Identical(l.goType(call),types.Typ[types.Uintptr]){
                l.bad(call,"checked Go layout intrinsic lacks uintptr result")
            }
            value,err:=typedIRGoLayoutValue(l.p,call,operation,l.program.GoSizes,l.program.IntBits,actual)
            if err!=nil{l.bad(call,err.Error())}
            return []IRValueID{l.constValue(call,types.Typ[types.Uintptr],value)}
        }
    }
    if l.binding!=nil{
        if ref,ok:=l.binding.Graph.Resolve(l.fn.Instance,n);ok&&ref.Kind!=typedIRIndirectFunction{
            return []IRValueID{l.callableValue(n,ref)}
        }
    }
    switch x:=n.(type){
    case *ast.Ident:
        switch o:=info.Uses[x].(type){
        case *types.Var:
            return []IRValueID{l.load(x,l.place(x))}
        case *types.Func:
            if _,ok:=info.Instances[x];ok{l.bad(x,"generic function value needs the common typed instance descriptor")}
            return []IRValueID{l.emit(x,IRInstr{Op:IRFuncRef,Symbol:l.symbol(o,x)},l.goType(x))[0]}
        case *types.Nil:
            return []IRValueID{l.contextualValue(x,l.goType(x))}
        case *types.Const:
            return []IRValueID{l.constValue(x,l.goType(x),o.Val())}
        }
        l.bad(x,"identifier has no runtime value")
    case *ast.BinaryExpr:
        if left,right,matched,err:=l.program.archiveSource.archivedPointerIdentity().operands(l.p,x);matched{
            if err!=nil{l.bad(x,err.Error())}
            a:=l.single(left)
            b:=l.single(right)
            return l.emit(x,IRInstr{Op:IRBinary,Token:x.Op,Inputs:[]IRValueID{a,b}},l.goType(x))
        }
        if x.Op==token.LAND||x.Op==token.LOR{return []IRValueID{l.shortCircuit(x)}}
        if x.Op==token.EQL||x.Op==token.NEQ{
            if l.nilLiteral(x.X){return l.emit(x,IRInstr{Op:IRIsNil,Token:x.Op,Inputs:[]IRValueID{l.single(x.Y)}},l.checkedBoolean(x,l.goType(x)))}
            if l.nilLiteral(x.Y){return l.emit(x,IRInstr{Op:IRIsNil,Token:x.Op,Inputs:[]IRValueID{l.single(x.X)}},l.checkedBoolean(x,l.goType(x)))}
        }
        a:=l.single(x.X);b:=l.single(x.Y)
        a,b=l.contextualBinary(x,a,b)
        return l.emit(x,IRInstr{Op:IRBinary,Token:x.Op,Inputs:[]IRValueID{a,b}},l.goType(x))
    case *ast.UnaryExpr:
        switch x.Op{
        case token.AND:
            if literal,ok:=ast.Unparen(x.X).(*ast.CompositeLit);ok{
                return l.composite(literal,l.goType(x),x)
            }
            p:=l.place(x.X)
            return l.emit(x,IRInstr{Op:IRAddress,Places:[]IRPlaceID{p}},l.goType(x))
        case token.ARROW:
            channel:=l.single(x.X)
            t:=l.valueTypes[channel]
            q,ok:=t.Underlying().(*types.Chan)
            if !ok||q.Dir()==types.SendOnly{l.bad(x,"receive requires an actual checked receive-capable channel")}
            ins:=IRInstr{Op:IRChanRecv,Inputs:[]IRValueID{channel},Type:l.typeID(t,x)}
            if want==0{return l.emit(x,ins)}
            if want==2{value,status:=l.commaOKTypes(x,q.Elem());return l.emit(x,ins,value,status)}
            if want!=1{l.bad(x,"receive requires zero, one, or two checked results")}
            return l.emit(x,ins,q.Elem())
        default:
            v:=l.single(x.X)
            return l.emit(x,IRInstr{Op:IRUnary,Token:x.Op,Inputs:[]IRValueID{v}},l.goType(x))
        }
    case *ast.StarExpr:
        return []IRValueID{l.load(x,l.place(x))}
    case *ast.SelectorExpr:
        if s:=info.Selections[x];s!=nil{
            if s.Kind()==types.MethodVal&&irRuntimeInterface(s.Recv()){
                fn,_:=s.Obj().(*types.Func)
                if fn==nil{l.bad(x,"unbound interface method value")}
                receiver:=l.single(x.X)
                return l.emit(x,IRInstr{Op:IRMethodRef,Symbol:l.symbol(fn,x),Inputs:[]IRValueID{receiver}},l.goType(x))
            }
            if s.Kind()!=types.FieldVal{l.bad(x,"method value needs the common callable descriptor")}
            return []IRValueID{l.load(x,l.place(x))}
        }
        switch o:=info.Uses[x.Sel].(type){
        case *types.Var:
            return []IRValueID{l.load(x,l.place(x))}
        case *types.Func:
            if _,ok:=info.Instances[x.Sel];ok{l.bad(x,"generic function value needs the common typed instance descriptor")}
            return l.emit(x,IRInstr{Op:IRFuncRef,Symbol:l.symbol(o,x)},l.goType(x))
        case *types.Const:
            return []IRValueID{l.constValue(x,l.goType(x),o.Val())}
        }
        l.bad(x,"unbound qualified runtime selector")
    case *ast.IndexExpr:
        // A generic function instance is not an indexed memory place.
        if f:=l.instanceFunction(x.X);f!=nil{
            l.bad(x,"generic instance needs the common typed instance descriptor")
        }
        p:=l.place(x)
        if _,ok:=l.goType(x.X).Underlying().(*types.Map);ok{
            if want==2{
                value,ok:=l.commaOKTypes(x,l.placeTypes[p])
                return l.emit(x,IRInstr{Op:IRMapLookup,Places:[]IRPlaceID{p}},value,ok)
            }
            return l.emit(x,IRInstr{Op:IRMapLookup,Places:[]IRPlaceID{p}},l.placeTypes[p])
        }
        return []IRValueID{l.load(x,p)}
    case *ast.IndexListExpr:
        if f:=l.instanceFunction(x.X);f!=nil{
            l.bad(x,"generic instance needs the common typed instance descriptor")
        }
        l.bad(x,"unproved generic function instance")
    case *ast.CallExpr:
        return l.call(x,want)
    case *ast.CompositeLit:
        return l.composite(x,l.goType(x),x)
    case *ast.SliceExpr:
        return l.sliceView(x)
    case *ast.TypeAssertExpr:
        if x.Type==nil{l.bad(x,"type-switch assertion is not a standalone value")}
        t:=l.goType(x.Type);v:=l.single(x.X)
        if want==2{
            value,ok:=l.commaOKTypes(x,t)
            return l.emit(x,IRInstr{Op:IRTypeAssert,Inputs:[]IRValueID{v},Type:l.typeID(t,x)},value,ok)
        }
        return l.emit(x,IRInstr{Op:IRTypeAssert,Inputs:[]IRValueID{v}},t)
    case *ast.FuncLit:
        l.bad(x,"function literal needs the common closure/capture descriptor")
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed expression %T",x))
    }
    return nil
}

func(l *irASTLower) instanceFunction(n ast.Expr)*types.Func{
    var id *ast.Ident
    switch x:=ast.Unparen(n).(type){
    case *ast.Ident:id=x
    case *ast.SelectorExpr:id=x.Sel
    }
    if id==nil{return nil}
    if _,ok:=l.p.Info.Instances[id];!ok{return nil}
    fn,_:=l.p.Info.Uses[id].(*types.Func)
    return fn
}
func(l *irASTLower) shortCircuit(x *ast.BinaryExpr)IRValueID{
    t:=l.goType(x)
    left:=l.single(x.X)
    target:=l.temporary(t,x)
    rhs,skip,done:=l.block(),l.block(),l.block()
    if x.Op==token.LAND{l.branch(x,left,rhs,skip)}else{l.branch(x,left,skip,rhs)}
    l.cur=skip;l.store(x,target,left);l.jump(x,done)
    l.cur=rhs;right:=l.single(x.Y);l.store(x,target,right);l.jump(x,done)
    l.cur=done
    return l.load(x,target)
}
func(l *irASTLower) call(n *ast.CallExpr,want int)[]IRValueID{
    if tv:=l.p.Info.Types[n.Fun];tv.IsType(){
        if len(n.Args)!=1||n.Ellipsis.IsValid(){l.bad(n,"conversion arity")}
        t:=l.goType(n)
        if l.nilLiteral(n.Args[0]){return []IRValueID{l.typedNilValue(n,n.Args[0],t)}}
        op:=IRConvert
        if irRuntimeInterface(t){op=IRBox}
        return l.emit(n,IRInstr{Op:op,Inputs:[]IRValueID{l.single(n.Args[0])}},t)
    }
    return l.invoke(n,want,IRCall)
}

// Evaluate a call once, retaining the actual direct object or evaluated
// callable. IRDefer uses precisely the same operands; execution is
// delayed by the backend's unwind runtime, never by replaying the AST.
func(l *irASTLower) invoke(n *ast.CallExpr,want int,op IROp)[]IRValueID{
    info:=l.p.Info
    var direct types.Object
    var interfaceSelection *types.Selection
    var interfaceExpr *ast.SelectorExpr
    switch x:=ast.Unparen(n.Fun).(type){
    case *ast.Ident:direct=info.Uses[x]
    case *ast.SelectorExpr:
        if selected:=info.Selections[x];selected==nil{direct=info.Uses[x.Sel]
        }else if selected.Kind()!=types.FieldVal&&irRuntimeInterface(selected.Recv()){
            interfaceSelection,interfaceExpr=selected,x
        }
    }
    if b,ok:=direct.(*types.Builtin);ok{
        return l.builtin(n,b,want,op)
    }
    if l.binding!=nil{
        if ref,ok:=l.binding.Graph.Resolve(l.fn.Instance,n.Fun);ok{return l.invokeResolved(n,want,op,ref)}
    }
    if f:=l.instanceFunction(n.Fun);f!=nil{l.bad(n,"generic call needs the common instance descriptor")}
    functionType:=l.goType(n.Fun)
    if functionType==nil{l.bad(n,"call has no checked function type")}
    sig,_:=functionType.Underlying().(*types.Signature)
    if sig==nil{l.bad(n,"call has no checked Go signature")}
    var symbol IRSymbolID
    var callee,receiver IRValueID
    if interfaceSelection!=nil{
        fn,_:=interfaceSelection.Obj().(*types.Func)
        if fn==nil{l.bad(n,"unbound checked interface method")}
        switch interfaceSelection.Kind(){
        case types.MethodVal:
            receiver=l.single(interfaceExpr.X)
            if op==IRDefer{
                callee=l.emit(interfaceExpr,IRInstr{Op:IRMethodRef,Symbol:l.symbol(fn,n.Fun),Inputs:[]IRValueID{receiver}},functionType)[0]
                receiver=0
            }else{symbol=l.symbol(fn,n.Fun);op=IRCallInterface}
        case types.MethodExpr:
            if op==IRDefer{l.bad(n,"deferred interface method expression needs the callable descriptor")}
            symbol=l.symbol(fn,n.Fun);op=IRCallInterface
        default:l.bad(n,"unproved interface selection")
        }
    }else if f,ok:=direct.(*types.Func);ok{
        symbol=l.symbol(f,n.Fun)
    }else{callee=l.single(n.Fun)}
    var args []IRValueID
    for i,a:=range n.Args{
        if len(n.Args)==1{
            if tuple,ok:=l.goType(a).(*types.Tuple);ok{
                args=append(args,l.expr(a,tuple.Len())...);continue
            }
        }
        args=append(args,l.contextualValue(a,irCallParameter(sig,i,n.Ellipsis.IsValid())))
    }
    if (!sig.Variadic()&&len(args)!=sig.Params().Len())||
        (sig.Variadic()&&len(args)<sig.Params().Len()-1)||
        (n.Ellipsis.IsValid()&&(!sig.Variadic()||len(args)!=sig.Params().Len())){
        l.bad(n,"IR argument arity differs from checked signature")
    }
    // The exact original Go parameter types choose implicit assignment
    // conversions. Preserve variadic elements as individual values.
    for i,v:=range args{
        k:=i
        if sig.Variadic()&&i>=sig.Params().Len()-1{k=sig.Params().Len()-1}
        t:=sig.Params().At(k).Type()
        if sig.Variadic()&&k==sig.Params().Len()-1&&!n.Ellipsis.IsValid(){t=t.Underlying().(*types.Slice).Elem()}
        args[i]=l.coerce(n,v,t)
    }
    if receiver!=0{args=append([]IRValueID{receiver},args...)}
    var results []types.Type
    if want!=0&&op!=IRDefer{results=l.resultTypes(n)}
    return l.emit(n,IRInstr{Op:op,Symbol:symbol,Callee:callee,Inputs:args,Type:l.typeID(sig,n),Ellipsis:n.Ellipsis.IsValid()},results...)
}

func irCallParameter(sig *types.Signature,i int,spread bool)types.Type{
    if sig==nil||sig.Params().Len()==0||i<0{return nil}
    k:=i
    if sig.Variadic()&&i>=sig.Params().Len()-1{k=sig.Params().Len()-1}
    if k>=sig.Params().Len(){return nil}
    t:=sig.Params().At(k).Type()
    if sig.Variadic()&&k==sig.Params().Len()-1&&!spread{return t.Underlying().(*types.Slice).Elem()}
    return t
}
func(l *irASTLower) builtin(n *ast.CallExpr,b *types.Builtin,want int,op IROp)[]IRValueID{
    if b==nil||b!=types.Universe.Lookup(b.Name()){l.bad(n,"unproved builtin object")}
    spread:=n.Ellipsis.IsValid()
    if spread&&b.Name()!="append"{l.bad(n,"unproved builtin spread")}
    if b.Name()=="min"||b.Name()=="max"{return l.minMaxBuiltin(n,b,want,op)}
    // The actual Go checker determines the component width of a
    // nonconstant complex construction. Contextual untyped constants
    // round directly to that component type before materialization.
    if b.Name()=="complex"&&op==IRCall{
        if spread||want!=1||len(n.Args)<1||len(n.Args)>2{l.bad(n,"checked dynamic complex construction requires two scalar operands")}
        result:=l.goType(n)
        var target types.Type
        switch typedIRComplexKind(result){
        case types.Complex64:target=types.Typ[types.Float32]
        case types.Complex128:target=types.Typ[types.Float64]
        default:l.bad(n,"checked dynamic complex construction lacks concrete component width")
        }
        // A sole checked two-result argument contributes both
        // components. It is one evaluated expression, not two calls or
        // conversions to the predeclared floating-point type.
        if len(n.Args)==1{
            arg:=n.Args[0]
            tuple,ok:=l.goType(arg).(*types.Tuple)
            if !ok||tuple.Len()!=2{l.bad(n,"checked dynamic complex construction requires two scalar operands")}
            checked:=[]types.Type{l.actual(tuple.At(0).Type(),arg),l.actual(tuple.At(1).Type(),arg)}
            width,known:=target.(*types.Basic)
            for _,component:=range checked{
                if component==nil||irIsUntyped(component){l.bad(arg,"complex tuple component lacks actual checked type")}
                actual,ok:=types.Unalias(component).Underlying().(*types.Basic)
                if !ok||!known||actual.Kind()!=width.Kind()||actual.Info()&types.IsFloat==0{
                    l.bad(arg,"complex component differs from checked width")
                }
            }
            args:=l.expr(arg,2)
            if len(args)!=2{l.bad(arg,"checked complex tuple arity changed")}
            for j,v:=range args{
                if !types.Identical(l.valueTypes[v],checked[j]){l.bad(arg,"complex sampled component differs from checked type")}
            }
            return l.emit(n,IRInstr{Op:IRCall,Symbol:l.symbol(b,n.Fun),Inputs:args,Type:l.typeID(result,n)},result)
        }
        var args []IRValueID
        for _,arg:=range n.Args{
            tv,known:=l.p.Info.Types[ast.Unparen(arg)]
            if !known||tv.Type==nil{l.bad(arg,"complex component lacks actual checked operand")}
            checked:=l.actual(tv.Type,arg)
            if checked==nil{l.bad(arg,"complex component lacks actual checked type")}
            if irIsUntyped(checked){
                if tv.Value==nil||!types.AssignableTo(checked,target){l.bad(arg,"complex constant differs from checked component width")}
                args=append(args,l.constValue(arg,target,tv.Value))
            }else{
                actual,ok:=types.Unalias(checked).Underlying().(*types.Basic)
                want,known:=target.(*types.Basic)
                if !ok||!known||actual.Kind()!=want.Kind()||actual.Info()&types.IsFloat==0{l.bad(arg,"complex component differs from checked width")}
                // The actual checker admits a defined float type here.
                // This is a builtin operand, not an assignment to the
                // predeclared float type: keep its checked nominal type.
                v:=l.single(arg)
                if !types.Identical(l.valueTypes[v],checked){l.bad(arg,"complex sampled component differs from checked type")}
                args=append(args,v)
            }
        }
        return l.emit(n,IRInstr{Op:IRCall,Symbol:l.symbol(b,n.Fun),Inputs:args,Type:l.typeID(result,n)},result)
    }
    var args []IRValueID
    // make/new carry their checked result type, not a runtime evaluation
    // of the syntactic type operand. Their source argument order is kept.
    first:=0
    if b.Name()=="make"||b.Name()=="new"{first=1}
    if len(n.Args)<first{l.bad(n,"builtin type operand missing")}
    // Go 1.26 new(T) has no evaluated operand; new(expr) evaluates
    // one initializer and allocates fresh storage for a copy of that
    // value. The Go checker is authoritative for type vs value, default
    // types for untyped constants, and the effective language version.
    if b.Name()=="new"{
        if len(n.Args)!=1{l.bad(n,"new requires one checked operand")}
        arg:=ast.Unparen(n.Args[0])
        tv,known:=l.p.Info.Types[arg]
        if !known||tv.Type==nil{l.bad(arg,"new operand lacks checked Go type")}
        if !tv.IsType(){
            if !tv.IsValue(){l.bad(arg,"new initializer lacks one checked value")}
            result:=l.goType(n)
            if result==nil{l.bad(n,"new lacks checked pointer result")}
            pointer,ok:=result.Underlying().(*types.Pointer)
            if !ok{l.bad(n,"new result is not a checked Go pointer")}
            target:=pointer.Elem()
            checked:=l.actual(tv.Type,arg)
            if irIsUntyped(checked){checked=types.Default(checked)}
            if checked==nil||!types.Identical(checked,target){
                l.bad(arg,"new initializer differs from checked pointee type")
            }
            // Sample the initializer exactly once, before IRNew. All
            // ordinary assignment conversions finish on the actual
            // value without re-evaluating a closure, call or selector.
            value:=l.coerce(arg,l.contextualValue(arg,target),target)
            args=append(args,value)
        }
    }
    for i,a:=range n.Args[first:]{
        // A checked sole value-producing call may supply all ordinary
        // builtin arguments. Sample its concrete result tuple once,
        // then use the same builtin-specific operand conversions below;
        // this applies before either an immediate or deferred operation.
        // Type operands and explicit spread use their separate syntax.
        if first==0&&len(n.Args)==1&&!spread{
            if tuple,ok:=l.goType(a).(*types.Tuple);ok{
                values:=l.expr(a,tuple.Len())
                if len(values)!=tuple.Len(){l.bad(a,"checked builtin tuple arity changed")}
                args=append(args,values...);continue
            }
        }
        var target types.Type
        switch b.Name(){
        case "append":
            if i>0{
                target=l.goType(n.Args[0])
                if !spread{if sl,ok:=target.Underlying().(*types.Slice);ok{target=sl.Elem()}}
            }
        case "delete":
            if i==1{if m,ok:=l.goType(n.Args[0]).Underlying().(*types.Map);ok{target=m.Key()}}
        case "copy":
            if i==1{target=l.goType(n.Args[0])}
        case "panic":
            target=types.Universe.Lookup("any").Type()
        }
        args=append(args,l.contextualValue(a,target))
    }
    if b.Name()=="delete"{
        if len(args)!=2{l.bad(n,"delete expects a map and key")}
        m,_:=l.valueTypes[args[0]].Underlying().(*types.Map)
        if m==nil{l.bad(n,"delete operand lacks checked map type")}
        args[1]=l.coerce(n,args[1],m.Key())
    }
    if b.Name()=="append"&&!spread{
        if len(args)==0{l.bad(n,"append needs a slice")}
        slice,_:=l.valueTypes[args[0]].Underlying().(*types.Slice)
        if slice==nil{l.bad(n,"append operand lacks checked slice type")}
        for i:=1;i<len(args);i++{args[i]=l.coerce(n,args[i],slice.Elem())}
    }
    if op==IRCall{
        switch b.Name(){
        case "len":op=IRLen
        case "cap":op=IRCap
        case "make":op=IRMake
        case "new":op=IRNew
        case "append":op=IRAppend
        case "copy":op=IRCopy
        case "delete":op=IRDelete
        case "clear":op=IRClear
        }
    }
    var results []types.Type
    if want!=0&&op!=IRDefer{results=l.resultTypes(n)}
    t:=IRTypeID(0)
    if typ:=l.goType(n);typ!=nil{t=l.typeID(typ,n)}
    return l.emit(n,IRInstr{Op:op,Symbol:l.symbol(b,n.Fun),Inputs:args,Type:t,Spread:spread},results...)
}

// Aggregate literals retain the original expression order. Positional
// metadata identifies the checked element/field slot, never a second
// evaluation of its source key. Map keys remain real evaluated inputs.
func(l *irASTLower) composite(x *ast.CompositeLit,result types.Type,n ast.Node)[]IRValueID{
    if result==nil{l.bad(x,"literal lacks checked result type")}
    actual:=result
    if pointer,ok:=actual.Underlying().(*types.Pointer);ok{actual=pointer.Elem()}
    var values []IRValueID
    var keys [][]int
    length:=0
    switch t:=actual.Underlying().(type){
    case *types.Struct:
        for position,el:=range x.Elts{
            index:=position;value:=el
            if kv,ok:=el.(*ast.KeyValueExpr);ok{
                key,_:=ast.Unparen(kv.Key).(*ast.Ident)
                if key==nil{l.bad(kv.Key,"unbound struct literal key")}
                index=l.compositeFieldIndex(x,key,t)
                value=kv.Value
            }
            if index<0||index>=t.NumFields(){l.bad(el,"invalid checked struct literal index")}
            v:=l.coerce(value,l.contextualValue(value,t.Field(index).Type()),t.Field(index).Type())
            keys=append(keys,[]int{index});values=append(values,v)
        }
    case *types.Array:
        values,keys,length=l.sequenceLiteral(x,t.Elem())
        if int64(length)>t.Len(){l.bad(x,"array literal exceeds checked length")}
        // Array length is part of its checked Go type.
    case *types.Slice:
        values,keys,length=l.sequenceLiteral(x,t.Elem())
    case *types.Map:
        for _,el:=range x.Elts{
            kv,ok:=el.(*ast.KeyValueExpr);if !ok{l.bad(el,"unbound map literal entry")}
            k:=l.coerce(kv.Key,l.contextualValue(kv.Key,t.Key()),t.Key())
            v:=l.coerce(kv.Value,l.contextualValue(kv.Value,t.Elem()),t.Elem())
            values=append(values,k,v)
        }
    default:l.bad(x,"unproved Go composite literal type")
    }
    return l.emit(n,IRInstr{Op:IRComposite,Inputs:values,CompositeKeys:keys,Index:length},result)
}

// A keyed literal is bound to the Go checker's original field object.
// Substitution can create fresh field objects for the concrete struct,
// especially when an anonymous generic struct is reconstructed. Keep the
// original checked ordinal and verify its concrete declaration and type.
func(l *irASTLower) compositeFieldIndex(literal *ast.CompositeLit,key *ast.Ident,actual *types.Struct)int{
    field,_:=l.p.Info.Uses[key].(*types.Var)
    if field==nil||!field.IsField(){l.bad(key,"struct literal key has no checked field identity")}
    // Use the canonical checked identity when the concrete field retains
    // it, including checker-instantiated fields with an Origin.
    for i:=0;i<actual.NumFields();i++{
        f:=actual.Field(i)
        if f==field||f.Origin()==field.Origin(){return i}
    }
    original:=l.p.Info.TypeOf(literal)
    if original==nil{l.bad(key,"struct literal has no checked source type")}
    if pointer,ok:=types.Unalias(original).Underlying().(*types.Pointer);ok{original=pointer.Elem()}
    if parameter,ok:=types.Unalias(original).(*types.TypeParam);ok{
        if l.binding!=nil{
            if index,proved:=typedIRConstraintCompositeFieldIndex(l.binding.Graph,l.fn.Instance,parameter,key,field,actual);proved{return index}
        }
        l.bad(key,"struct literal lost its checked type-parameter structural field layout")
    }
    template,_:=original.Underlying().(*types.Struct)
    if template==nil||template.NumFields()!=actual.NumFields(){l.bad(key,"struct literal lost its original field layout")}
    for i:=0;i<template.NumFields();i++{
        source:=template.Field(i)
        if source!=field&&source.Origin()!=field.Origin(){continue}
        selected:=actual.Field(i)
        if types.Id(source.Pkg(),source.Name())!=types.Id(selected.Pkg(),selected.Name())||
            source.Embedded()!=selected.Embedded()||template.Tag(i)!=actual.Tag(i)||
            !types.Identical(l.actual(source.Type(),key),selected.Type()){
            l.bad(key,"struct literal field differs after checked specialization")
        }
        return i
    }
    l.bad(key,"struct literal key not in original checked field layout")
    return -1
}

func(l *irASTLower) sequenceLiteral(x *ast.CompositeLit,elem types.Type)(values []IRValueID,keys [][]int,length int){
    next:=int64(0)
    for _,el:=range x.Elts{
        value:=el
        index:=next
        if kv,ok:=el.(*ast.KeyValueExpr);ok{
            c:=l.p.Info.Types[ast.Unparen(kv.Key)].Value
            if c==nil{l.bad(kv.Key,"sequence literal index is not a checked constant")}
            var exact bool
            index,exact=constant.Int64Val(c)
            if !exact||index<0||index==int64(^uint64(0)>>1)||int64(int(index))!=index{
                l.bad(kv.Key,"sequence literal index is not representable")
            }
            value=kv.Value
        }
        v:=l.coerce(value,l.contextualValue(value,elem),elem)
        values=append(values,v);keys=append(keys,[]int{int(index)})
        next=index+1
        if int64(length)<next{length=int(next)}
    }
    return values,keys,length
}

func(l *irASTLower) sliceView(x *ast.SliceExpr)[]IRValueID{
    t:=l.goType(x.X)
    if t==nil{l.bad(x,"slice base lacks checked type")}
    var places []IRPlaceID
    var args []IRValueID
    // Addressable arrays contribute their real backing place, not a
    // copy of the aggregate value. Slice/string values and array pointers
    // contribute an already sampled descriptor/pointer.
    if _,ok:=t.Underlying().(*types.Array);ok&&l.p.Info.Types[x.X].Addressable(){
        places=append(places,l.place(x.X))
    }else{args=append(args,l.single(x.X))}
    var mask uint8
    for i,bound:=range []ast.Expr{x.Low,x.High,x.Max}{
        if bound==nil{continue}
        mask|=1<<uint(i)
        args=append(args,l.single(bound))
    }
    if x.Slice3!=(mask&4!=0){l.bad(x,"unproved checked full slice bound")}
    return l.emit(x,IRInstr{Op:IRSliceView,Inputs:args,Places:places,BoundMask:mask},l.goType(x))
}

func(l *irASTLower) place(n ast.Expr)IRPlaceID{
    x:=ast.Unparen(n)
    info:=l.p.Info
    t:=l.goType(x)
    switch a:=x.(type){
    case *ast.Ident:
        if a.Name=="_"{l.bad(a,"blank identifier has no addressable place")}
        v,_:=info.ObjectOf(a).(*types.Var)
        if v==nil{l.bad(a,"not a checked Go variable place")}
        return l.variablePlace(l.symbol(v,a),v.Type(),a)
    case *ast.StarExpr:
        ptr:=l.single(a.X)
        return l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:ptr},t,a)
    case *ast.SelectorExpr:
        if info.Selections[a]==nil{
            v,_:=info.Uses[a.Sel].(*types.Var)
            if v==nil{l.bad(a,"not a qualified Go variable place")}
            return l.variablePlace(l.symbol(v,a),v.Type(),a)
        }
        return l.fieldPlace(a)
    case *ast.IndexExpr:
        baseType:=l.goType(a.X)
        if baseType==nil{l.bad(a,"index base has no checked type")}
        var parent IRPlaceID
        var base IRValueID
        kind:=IRPlaceIndex
        switch q:=baseType.Underlying().(type){
        case *types.Array:
            if info.Types[a.X].Addressable(){parent=l.place(a.X)}else{base=l.single(a.X)}
        case *types.Pointer:
            if _,ok:=q.Elem().Underlying().(*types.Array);!ok{l.bad(a,"index pointer is not an array pointer")}
            pointer:=l.single(a.X)
            parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:pointer},q.Elem(),a.X)
        case *types.Slice,*types.Basic:
            base=l.single(a.X)
        case *types.Map:
            kind=IRPlaceIndex;base=l.single(a.X);t=q.Elem()
        default:
            l.bad(a,"unproved Go index base")
        }
        var index IRValueID
        if m,ok:=baseType.Underlying().(*types.Map);ok{index=l.coerce(a.Index,l.contextualValue(a.Index,m.Key()),m.Key())
        }else{index=l.single(a.Index)}
        return l.makePlace(IRPlace{Kind:kind,Base:base,Parent:parent,Index:index},t,a)
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed place %T",x))
    }
    return 0
}

func(l *irASTLower) fieldPlace(x *ast.SelectorExpr)IRPlaceID{
    sel:=l.p.Info.Selections[x]
    if sel==nil||sel.Kind()!=types.FieldVal{l.bad(x,"not a checked field selection")}
    t:=l.goType(x.X)
    var parent IRPlaceID
    var base IRValueID
    if p,ok:=t.Underlying().(*types.Pointer);ok{
        pointer:=l.single(x.X)
        t=p.Elem()
        parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:pointer},t,x)
    }else if l.p.Info.Types[x.X].Addressable(){
        parent=l.place(x.X)
    }else{
        base=l.single(x.X)
    }
    for _,i:=range sel.Index(){
        // An embedded pointer is sampled exactly once when traversed.
        if p,ok:=t.Underlying().(*types.Pointer);ok{
            if parent!=0{base=l.load(x,parent)}
            t=p.Elem();parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:base},t,x);base=0
        }
        record,ok:=t.Underlying().(*types.Struct)
        if !ok||i<0||i>=record.NumFields(){l.bad(x,"unproved checked embedded field path")}
        t=record.Field(i).Type()
        parent=l.makePlace(IRPlace{Kind:IRPlaceField,Parent:parent,Base:base,Field:[]int{i}},t,x)
        base=0
    }
    if parent==0||!types.Identical(l.placeTypes[parent],l.goType(x)){l.bad(x,"checked field result type changed")}
    return parent
}
