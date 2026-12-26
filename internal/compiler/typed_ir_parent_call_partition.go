package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// A complete ordinary worker/parent call graph for this emission. A parent
// helper is not a goroutine and should not have its stack rewritten to Arc.
// The first boundary accepts typed by-value scalar/fixed-array calls, with no
// resource or package variable access in a closed helper subgraph. Within
// that subgraph local slices, maps, pointers and interface cells use the
// existing ordinary runtime. Worker-reachable code keeps its current proof.
type typedIRParentCalls struct {
    p *IRProgram
    helper map[*IRFunction]bool
    locals map[IRSymbolID]bool
    edges map[typedIRParentCallSite]*IRFunction
    exclusive map[IRSymbolID]bool // ordinary globals accessed only by the certified parent and startup frames
    mixedStartup map[IRSymbolID]bool // remaining plain roots touched by the synthetic startup, owned by the frozen plan
    blankGlobals map[IRSymbolID]bool // checked blank declaration, no physical root
}
type typedIRParentCallSite struct{ f *IRFunction;b IRBlockID;j int }
func(h *typedIRParentCalls) owns(f *IRFunction)bool{return h!=nil&&h.helper[f]}
func(h *typedIRParentCalls) slot(id IRSymbolID)bool{return h!=nil&&(h.locals[id]||h.exclusive[id])}
func(h *typedIRParentCalls) ordinaryGlobal(id IRSymbolID)bool{return h!=nil&&h.exclusive[id]}
func(h *typedIRParentCalls) startupShared(id IRSymbolID)bool{return h!=nil&&h.mixedStartup[id]}
func(h *typedIRParentCalls) blankGlobal(id IRSymbolID)bool{return h!=nil&&h.blankGlobals[id]}
func(h *typedIRParentCalls) call(f *IRFunction,b IRBlockID,j int,i IRInstr)bool{
    if h==nil||i.Op!=IRCall{return false};target:=h.edges[typedIRParentCallSite{f,b,j}]
    return target!=nil&&h.helper[target]&&target.Symbol==i.Symbol&&target.Instance==i.Instance&&h.p.Function(i.Symbol)==target
}
// A real checked direct Go call is normalized to its exact final
// variadic slice formal by the common frontend; this rejoin also handles
// actual instantiated direct function syntax. The separate parent ABI
// cut still decides whether references may enter the selected helper.
func typedIRParentDirectTarget(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*IRFunction,bool){
 if b==nil||i.Op!=IRCall||i.Callee!=0||i.Symbol==0||i.Instance==0||i.Closure!=0||i.Receiver!=IRReceiverNone||
 i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||len(i.SelectCases)!=0{return nil,false}
 expr,src,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
 if !ok||src==nil||src.Info==nil{return nil,false}
 call:=expr.(*ast.CallExpr)
 if call.Ellipsis.IsValid()!=i.Ellipsis{return nil,false}
 var fn ast.Expr=ast.Unparen(call.Fun)
 switch x:=fn.(type){case *ast.IndexExpr:fn=ast.Unparen(x.X);case *ast.IndexListExpr:fn=ast.Unparen(x.X)}
 ident,ok:=fn.(*ast.Ident);if !ok{return nil,false}
 origin,ok:=src.Info.Uses[ident].(*types.Func);if !ok||origin.Pkg()!=src.Type||origin.Parent()!=src.Type.Scope(){return nil,false}
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance!=i.Instance||ref.Closure!=0||ref.DynamicInterface{return nil,false}
 target,inst,ok:=typedIRWorkerLocalGeneratedTarget(b,i,origin)
 if !ok||target.Receiver!=0||target.Package!=f.Package||!typedIRStaticCallableFamilyBody(b,target)||inst.Signature.Recv()!=nil||
 !types.Identical(ref.Signature,inst.Signature)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(b.Program,i.Type),inst.Signature){return nil,false}
 sig:=inst.Signature
 if i.Ellipsis&&!sig.Variadic()||len(i.Inputs)!=sig.Params().Len()||len(i.Results)!=0&&len(i.Results)!=sig.Results().Len(){return nil,false}
 for j,v:=range i.Inputs{t,err:=irInterfaceValueType(b.Program,f,v);if err!=nil||!types.Identical(t,sig.Params().At(j).Type()){return nil,false}}
 for j,v:=range i.Results{t,err:=irInterfaceValueType(b.Program,f,v);if err!=nil||!types.Identical(t,sig.Results().At(j).Type()){return nil,false}}
 return target,true
}


// Reject type declarations whose Rust record/global representation is shared
// outside an individual function or requires a separately selected feature
// profile. This is an ABI/effect boundary, not a new expression lowerer.
func typedIRParentPureType(t types.Type,active map[types.Type]bool)bool{return typedIRParentPureTypeMembership(t,active,false)}
func typedIRParentPureTypeMembership(t types.Type,active map[types.Type]bool,membership bool)bool{
    if t==nil||active[t]{return false}
    active[t]=true;defer delete(active,t)
    switch x:=types.Unalias(t).Underlying().(type){
    case *types.Basic:return x.Kind()!=types.UnsafePointer&&x.Kind()!=types.Uintptr&&(x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0||x.Kind()==types.UntypedNil)
    case *types.Array:return typedIRParentPureTypeMembership(x.Elem(),active,membership)
    case *types.Slice:return typedIRParentPureTypeMembership(x.Elem(),active,membership)
    case *types.Pointer:return typedIRParentPureTypeMembership(x.Elem(),active,membership)
    case *types.Map:return typedIRParentPureTypeMembership(x.Key(),active,membership)&&typedIRParentPureTypeMembership(x.Elem(),active,membership)
    case *types.Interface:return x.IsMethodSet()&&(x.NumMethods()==0||membership)
    case *types.Tuple:for j:=0;j<x.Len();j++{if !typedIRParentPureTypeMembership(x.At(j).Type(),active,membership){return false}};return true
    }
    return false
}
func typedIRParentValueABI(p *IRProgram,f *IRFunction)bool{
    sig:=directFamilySignature(p,f.Signature);if sig==nil||sig.Recv()!=nil||sig.Variadic(){return false}
    for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{for j:=0;j<tuple.Len();j++{if _,_,ok:=typedIRWorkerPlainGlobal(p,tuple.At(j).Type());!ok{return false}}}
    return true
}
// Ordinary runtime equality can report a dynamic uncomparable value. The
// shared carrier's site proof does not visit certified ordinary helpers;
// prove that their checked comparisons cannot reach this fault separately.
// Use the completed actual concrete-box inventory, not a Rust storage/tag
// guess. Follow interface-bearing value fields and nested boxed values;
// pointer equality never dereferences its pointee.
func typedIRParentEqualityProof(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)bool{
    if p==nil||q==nil||q.program!=p||q.inventoryPending||f==nil||p.Function(f.Symbol)!=f{return false}
    var boxed []types.Type
    seen:=map[IRTypeID]bool{}
    for _,d:=range q.dynamic{
        if d==nil||d.Go==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].ID!=d.ID||seen[d.ID]||
            !types.Identical(p.Types[d.ID].Go,d.Go)||d.Comparable!=types.Comparable(d.Go){return false}
        seen[d.ID]=true
        if q.boxed[d.ID]{boxed=append(boxed,d.Go)}
    }
    for id,v:=range q.boxed{if v&&!seen[id]{return false}}
    var origins *typedIRParentDynamicOrigins
    originAttempted:=false
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRBinary||i.Token!=token.EQL&&i.Token!=token.NEQ{continue}
        if len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0{return false}
        // Different runtime headers may compare without inspecting their
        // payloads. This proof conservatively admits only sites where
        // every dynamic type possible at either checked leaf is comparable.
        visited:=map[types.Type]bool{}
        var safe func(types.Type)bool
        safe=func(t types.Type)bool{
            if t==nil||!types.Comparable(t){return false}
            t=types.Unalias(t)
            if visited[t]{return true};visited[t]=true
            switch x:=t.Underlying().(type){
            case *types.Interface:
                if !x.IsMethodSet(){return false}
                for _,d:=range boxed{if types.AssignableTo(d,t)&&!safe(d){return false}}
            case *types.Array:
                return safe(x.Elem())
            case *types.Struct:
                for j:=0;j<x.NumFields();j++{if x.Field(j).Name()!="_"&&!safe(x.Field(j).Type()){return false}}
            }
            return true
        }
        // The directional dynamic-type flow can prove a narrower
        // intersection than the complete program inventory. Every common
        // concrete tag still receives the original recursive comparable
        // field proof; on unknown shapes retain that conservative fallback.
        if !originAttempted{
            a,e:=irInterfaceValueType(p,f,i.Inputs[0]);b,e2:=irInterfaceValueType(p,f,i.Inputs[1])
            _,ia:=typedIRRuntimeInterface(a);_,ib:=typedIRRuntimeInterface(b)
            if e==nil&&e2==nil&&ia&&ib{origins=prepareTypedIRParentDynamicOrigins(p,q);originAttempted=true}
        }
        if common,ok:=origins.common(f,i);ok{
            for _,t:=range common{if !safe(t){return false}}
            continue
        }
        for _,v:=range i.Inputs{
            t,err:=irInterfaceValueType(p,f,v)
            if err!=nil||!safe(t){return false}
        }
    }}
    return true
}

func typedIRParentBodyEffects(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)bool{return typedIRParentBodyEffectsWithGlobals(p,b,f,nil)}
func typedIRParentBodyEffectsWithGlobals(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,globals map[IRSymbolID]bool)bool{return typedIRParentBodyEffectsMembership(p,b,f,globals,false)}
func typedIRParentBodyEffectsMembership(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,globals map[IRSymbolID]bool,membership bool)bool{
    synthetic:=f.InitOwner&&len(globals)>0&&int(f.Package)<len(p.Packages)&&p.Packages[f.Package].InitFunction==f.Symbol
    if !synthetic&&(!typedIRStaticCallableFamilyBody(b,f)||f.InitOwner)||f.Closure!=0||f.Receiver!=0||!synthetic&&(f.Decl==nil||f.Body==nil)||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||len(f.Captures)+len(f.CapturedCells)!=0{return false}
    source:=p.SourcePackage(f.Package);if source==nil||source.Info==nil||source.Type==nil||len(source.Type.Imports())!=0{return false}
    valueType:=func(id IRTypeID)bool{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return false}
        row:=p.Types[id]
        if row.Kind!=IRTypeRangeState{return typedIRParentPureTypeMembership(row.Go,map[types.Type]bool{},membership)}
        if row.Go!=nil||row.RangeSource==0||row.RangeKey==0{return false}
        for _,part:=range []IRTypeID{row.RangeSource,row.RangeKey,row.RangeValue}{if part!=0&&!typedIRParentPureTypeMembership(typedIRMethodSiteType(p,part),map[types.Type]bool{},membership){return false}}
        return true
    }
    local:=map[IRSymbolID]bool{}
    for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{
        if id==0||int(id)>=len(p.Symbols){return false};s:=p.Symbols[id];if s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External{return false};local[id]=true
        if !valueType(s.Type){return false}
    }}
    // Check both Go's own lexical object resolution and the emitted IR roots:
    // a scalar result does not imply a reference-free effect.
    ok:=true
    var globalObjects map[types.Object]bool
    if len(globals)>0{globalObjects=make(map[types.Object]bool,len(globals));for id:=range globals{globalObjects[p.Symbols[id].Object]=true}}
    if !synthetic{ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:ok=false;return false
        case *ast.Ident:if v,yes:=source.Info.Uses[x].(*types.Var);yes&&v.Pkg()!=nil&&(v.Pkg()!=source.Type||v.Parent()==source.Type.Scope()){
            if !globalObjects[v]{ok=false}
        }
        }
        return ok
    })}
    if !ok{return false}
    for _,pl:=range f.Places[1:]{
        if pl.Symbol!=0&&!local[pl.Symbol]&&!globals[pl.Symbol]{return false}
        if pl.Kind!=IRPlaceBlank&&!valueType(pl.Type){return false}
    }
    for _,v:=range f.Values[1:]{
        if !valueType(v.Type){return false}
    }
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return false}
        if i.Symbol!=0&&p.Symbols[i.Symbol].Kind==IRSymbolVar&&!local[i.Symbol]&&!globals[i.Symbol]{return false}
        switch i.Op{
        case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,IRBox,IRRangeInit,IRRangeNext,IRComposite,IRMapLookup,IRDelete,IRClear,IRIsNil:
        case IRTypeAssert:if len(i.Results)!=2{return false}
        case IRCall:
            if i.Callee!=0||i.Symbol==0{return false}
            o:=p.Symbols[i.Symbol]
            if o.Kind==IRSymbolBuiltin&&o.Object!=types.Universe.Lookup("len")&&o.Object!=types.Universe.Lookup("cap")&&o.Object!=types.Universe.Lookup("min")&&o.Object!=types.Universe.Lookup("max"){return false}
            if o.Kind!=IRSymbolBuiltin&&o.Kind!=IRSymbolFunc{return false}
        default:return false
        }
    }}
    return true
}

func prepareTypedIRParentCalls(p *IRProgram,q *typedIRInterfacePlanner)*typedIRParentCalls{
    if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||p.Entry==0||len(p.Packages)!=2||p.checkSourceSnapshot()!=nil{return nil}
    b:=q.familyBindings;entry:=p.Function(p.Entry);if entry==nil{return nil}
    edges:=map[typedIRParentCallSite]*IRFunction{};out:=map[*IRFunction][]*IRFunction{}
    var workerRoots,initRoots []*IRFunction
    // Per-package var initializers (InitOwner) and every explicit func init
    // execute before the ordinary entry. An init can legally call main,
    // which can in turn call otherwise seemingly parent-only helpers.
    startupFuncs:=map[*IRFunction]bool{}
    for j:=1;j<len(p.Packages);j++{
        pkg:=&p.Packages[j];if pkg.ID!=IRPackageID(j)||pkg.Source==nil||pkg.Source.Info==nil{return nil}
        for _,id:=range pkg.InitFuncs{
            if id==0||int(id)>=len(p.Symbols){return nil}
            f:=p.Function(id);sym:=p.Symbols[id]
            fn,ok:=sym.Object.(*types.Func)
            if !ok||f==nil||startupFuncs[f]||f.Symbol!=id||f.Package!=pkg.ID||f.Decl==nil||f.Decl.Name==nil||f.InitOwner||f.Receiver!=0||
                sym.ID!=id||sym.Kind!=IRSymbolFunc||sym.Package!=pkg.ID||fn.Pkg()!=pkg.Source.Type||fn.Name()!="init"||pkg.Source.Info.Defs[f.Decl.Name]!=fn{return nil}
            sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=0{return nil}
            initRoots=append(initRoots,f);startupFuncs[f]=true
        }
    }
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f{return nil}
        if f.InitOwner{initRoots=append(initRoots,f)}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            switch i.Op{
            case IRGo,IRGoClosure:
                if i.Op==IRGo&&verifyTypedIRGoInstruction(p,f,i)!=nil||i.Op==IRGoClosure&&verifyTypedIRGoClosureBinding(b,f,i,true)!=nil{return nil}
                w:=p.Function(i.Symbol);if w==nil{return nil};workerRoots=append(workerRoots,w)
            case IRCall:
                if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil}
                if p.Symbols[i.Symbol].Kind==IRSymbolBuiltin{continue}
                target,ok:=typedIRParentDirectTarget(b,f,i);if !ok{return nil}
                edges[typedIRParentCallSite{f,block.ID,j}]=target;out[f]=append(out[f],target)
            case IRGoMethod,IRGoIndirect,IRCallInterface,IRRangeFuncCall,IRDefer,IRFuncRef,IRMethodRef,IRMakeClosure:return nil
            }
        }}
    }
    if len(workerRoots)==0||len(edges)==0{return nil}
    reach:=func(roots []*IRFunction)map[*IRFunction]bool{
        seen:=map[*IRFunction]bool{};todo:=append([]*IRFunction(nil),roots...)
        for len(todo)>0{f:=todo[len(todo)-1];todo=todo[:len(todo)-1];if !seen[f]{seen[f]=true;todo=append(todo,out[f]...)}}
        return seen
    }
    parent,worker,startup:=reach([]*IRFunction{entry}),reach(workerRoots),reach(initRoots)
    // Membership is independent of method invocation; ordinary comparisons
    // still receive the separately completed actual boxed-type proof.
    membership:=true
    for _,needed:=range q.demanded{if needed{membership=false;break}}
    if h:=typedIRExclusiveParentStateMembership(p,b,entry,edges,parent,worker,startup,membership);h!=nil{
        for f:=range h.helper{if !typedIRParentEqualityProof(p,q,f){return nil}}
        return h
    }
    h:=&typedIRParentCalls{p:p,helper:map[*IRFunction]bool{},locals:map[IRSymbolID]bool{},edges:edges}
    for f:=range parent{if f!=entry&&!worker[f]&&!startup[f]&&typedIRParentBodyEffectsMembership(p,b,f,nil,membership)&&typedIRParentEqualityProof(p,q,f){h.helper[f]=true}}
    // Closed under calls. Any crossing into this set must be the selected
    // ordinary entry call with a reference-free value boundary. A slice or
    // pointer ABI is allowed only between already isolated parent helpers.
    for changed:=true;changed;{
        changed=false
        for site,t:=range edges{
            if h.helper[site.f]&&!h.helper[t]{delete(h.helper,site.f);changed=true}
            if !h.helper[site.f]&&h.helper[t]&&(site.f!=entry||!typedIRParentValueABI(p,t)){delete(h.helper,t);changed=true}
        }
    }
    if len(h.helper)==0{return nil}
    for f:=range h.helper{for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{h.locals[id]=true}}}
    return h
}
