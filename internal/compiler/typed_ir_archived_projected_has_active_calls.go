package compiler

// Actual two-stage projected-call proof for one archived generated caller
// and its generated child method. Only these exact call sites can extend
// the observer-only active call census. It does not install a provider,
// render Rust, execute an original initializer, or add graph roots.
import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRArchivedProjectedHasCallSite struct{
    Caller IRInstanceID
    Target IRInstanceID
    MethodBlock IRBlockID
    MethodInstruction int
    CallBlock IRBlockID
    CallInstruction int
    Source IRSpan
    frame *IRFunction
    method,call IRInstr
}

type typedIRArchivedProjectedHasActiveCalls struct{
    Status string
    Load,Delegate,Lower typedIRArchivedProjectedHasCallSite
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    guard *typedIRArchivedGuardedOwnerProjectionIR
    projected *typedIRArchivedProjectedResultFieldIR
    loadSource *ast.CallExpr
    loadOrigin *types.Func
    loadOwner string
}

// The two projected experiments share one exact immediate bound method
// verifier. It never supplies an external provider or selected root.
func typedIRArchivedProjectedBoundCallSiteFor(p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,target IRInstanceID,mb IRBlockID,mi int,cb IRBlockID,ci int,callSource IRSpan,
    original *types.Func,external bool)(typedIRArchivedProjectedHasCallSite,bool){
    if p==nil||b==nil||b.Program!=p||b.Graph==nil{return typedIRArchivedProjectedHasCallSite{},false}
    q:=b.Graph
    get:=func(f *IRFunction,block IRBlockID,index int)(IRInstr,bool){
        if f==nil||block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs){return IRInstr{},false}
        return f.Blocks[block].Instrs[index],true
    }
    var out typedIRArchivedProjectedHasCallSite
    if f==nil||f.Instance==0||f.Decl==nil||f.Body!=f.Decl.Body||p.Function(b.functions[f.Instance])!=f||
        target==0||mb!=cb||mi>=ci||original==nil||original.Origin()!=original{return out,false}
    method,mok:=get(f,mb,mi);call,cok:=get(f,cb,ci)
    inst:=q.Instance(target);sym:=b.functions[target]
    if !mok||!cok||inst==nil||inst.Origin!=original||inst.External!=external||sym==0||int(sym)>=len(p.Symbols)||
        p.Symbols[sym].Object!=original||p.Symbols[sym].External!=external||
        method.Op!=IRMethodRef||method.Instance!=target||method.Symbol!=sym||method.Callee!=0||method.Closure!=0||
        len(method.Inputs)!=1||len(method.Results)!=1||method.Results[0]==0||
        call.Op!=IRCall||call.Instance!=0||call.Symbol!=0||call.Callee!=method.Results[0]||call.Closure!=0||
        call.Receiver!=IRReceiverNone||call.Span!=callSource||len(call.Places)!=0||len(call.SelectCases)!=0||
        call.Spread||call.Ellipsis||len(call.FieldPath)!=0{return out,false}
    uses:=typedIRArchivedOwnerProjectionUses(f,call.Callee)
    if len(uses)!=1||uses[0]!=(typedIRArchivedOwnerProjectionUse{cb,ci,"callee",0}){return out,false}
    return typedIRArchivedProjectedHasCallSite{f.Instance,target,mb,mi,cb,ci,callSource,f,method,call},true
}

func typedIRArchivedProjectedHasActiveCallsFor(source,p *IRProgram,b *typedIRInstanceBindings,
    guard *typedIRArchivedGuardedOwnerProjectionIR,projected *typedIRArchivedProjectedResultFieldIR)(*typedIRArchivedProjectedHasActiveCalls,error){
    fail:=func(detail string)(*typedIRArchivedProjectedHasActiveCalls,error){return nil,fmt.Errorf("unproved exact actual archived projected method calls: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source)||
        guard==nil||guard.Status!="actual_guarded_owner_projection_ir_only_no_renderer_authority"||guard.RendererAuthority||
        guard.source!=source||guard.program!=p||guard.bindings!=b||guard.checked==nil||guard.checked.SourceGuard==nil||guard.checked.shape==nil||
        guard.Load==nil||guard.Delegate==nil||guard.frame==nil||guard.nonnil==nil||
        projected==nil||projected.Status!="checked_actual_combined_projected_field_after_nil_edge_ir_only_no_provider_authority"||
        projected.source!=source||projected.program!=p||projected.bindings!=b||projected.frame==nil||projected.checked==nil{
        return fail("same complete actual archive source, projected guard and lower IR tokens")
    }
    q:=b.Graph
    if q.archiveCutObservation==nil||q.selectedSourceProgram!=source||q.expanded!=len(q.instances)||
        guard.Delegate.Target!=projected.Caller||projected.frame.Instance!=projected.Caller||guard.frame.Instance==projected.Caller||
        projected.Callee==0||guard.Load.Target==0||guard.Load.Target==projected.Callee||guard.Load.Target==guard.Delegate.Target{
        return fail("one actual generated owner/child and one selected lower with distinct stock guard target")
    }
    lowerID:=q.archiveCutObservation.seen[projected.Callee]
    if lowerID==""||q.archiveCutObservation.seen[guard.frame.Instance]!=""||q.archiveCutObservation.seen[projected.Caller]!=""{return fail("actual selected lower only")}
    againGuard,e:=typedIRArchivedGuardedOwnerProjectionIRCore(source,p,b,guard.checked,guard.nonnil,false)
    if e!=nil{return nil,e}
    againProjected,e:=typedIRArchivedProjectedResultFieldIRCore(source,p,b,projected.checked,lowerID,false)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(againGuard,guard)||!reflect.DeepEqual(againProjected,projected){return fail("revalidated same actual source/CFG tokens")}

    g:=guard.checked.SourceGuard
    loadSource:=g.Load.call
    if loadSource==nil||g.Load.origin==nil||g.Load.Span!=source.SpanNode(loadSource)||
        g.ContractID!=guard.checked.ParentDeclaration||g.Load.origin.Pkg()==nil||!source.StockPaths[g.Load.origin.Pkg().Path()]{
        return fail("exact checked stock guard source call and original owner")
    }
    load,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,guard.frame,guard.Load.Target,guard.Load.MethodRef.Block,guard.Load.MethodRef.Instruction,
        guard.Load.Call.Block,guard.Load.Call.Instruction,g.Load.Span,g.Load.origin,true)
    if !ok||!reflect.DeepEqual(load.method,guard.Load.originalMethod)||!reflect.DeepEqual(load.call,guard.Load.originalCall){return fail("unique exact actual stock guard MethodRef and immediate call")}
    delegate,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,guard.frame,guard.Delegate.Target,guard.Delegate.MethodRef.Block,guard.Delegate.MethodRef.Instruction,
        guard.Delegate.Call.Block,guard.Delegate.Call.Instruction,source.SpanNode(guard.checked.shape.call),guard.checked.shape.method,false)
    if !ok||!reflect.DeepEqual(delegate.method,guard.Delegate.originalMethod)||!reflect.DeepEqual(delegate.call,guard.Delegate.originalCall)||
        p.Function(b.functions[delegate.Target])!=projected.frame{return fail("actual generated delegate source/frame")}
    lower,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,projected.frame,projected.Callee,projected.MethodBlock,projected.MethodInstruction,
        projected.CallBlock,projected.CallInstruction,projected.CallSource,projected.checked.operation,false)
    if !ok||lower.call.Callee!=projected.MethodValue||len(lower.method.Inputs)!=1||lower.method.Inputs[0]!=projected.ReceiverValue||
        !reflect.DeepEqual(lower.call.Results,[]IRValueID{projected.RecordResult,projected.ErrorResult}){return fail("actual exact selected lower tuple call and receiver")}
    if load.Source==delegate.Source||load.Source==lower.Source||delegate.Source==lower.Source{return fail("distinct physical original call site identities")}
    return &typedIRArchivedProjectedHasActiveCalls{Status:"checked_actual_archived_projected_guard_delegate_lower_call_sites_only_no_provider_authority",
        Load:load,Delegate:delegate,Lower:lower,source:source,program:p,bindings:b,guard:guard,projected:projected,
        loadSource:loadSource,loadOrigin:g.Load.origin,loadOwner:g.ContractID},nil
}

func(s typedIRArchivedProjectedHasCallSite)matches(f *IRFunction,block IRBlockID,index int,i IRInstr,method bool)bool{
    if s.frame==nil||f!=s.frame||f.Instance!=s.Caller||block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||
        index<0||index>=len(f.Blocks[block].Instrs)||!reflect.DeepEqual(f.Blocks[block].Instrs[index],i){return false}
    if method{return block==s.MethodBlock&&index==s.MethodInstruction&&reflect.DeepEqual(i,s.method)}
    return block==s.CallBlock&&index==s.CallInstruction&&reflect.DeepEqual(i,s.call)
}

// External symbol-bearing exception is the actual checked guard MethodRef
// alone. The bound call has no symbol and is handled by the call-site proof.
func(p *typedIRArchivedProjectedHasActiveCalls)isExternalSite(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_guard_delegate_lower_call_sites_only_no_provider_authority"&&
        p.Load.matches(f,block,index,i,true)
}

func(p *typedIRArchivedProjectedHasActiveCalls)isBoundCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_guard_delegate_lower_call_sites_only_no_provider_authority"&&
        (p.Load.matches(f,block,index,i,false)||p.Delegate.matches(f,block,index,i,false)||p.Lower.matches(f,block,index,i,false))
}

// Only after the existing active opaque census consumed the precise physical
// source row may this checked call be handled by the guard proof. Other
// references/calls to the stock package remain ordinary unresolved observers.
func(p *typedIRArchivedProjectedHasActiveCalls)isOpaqueSourceCall(owner string,expr ast.Node,obj types.Object)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_guard_delegate_lower_call_sites_only_no_provider_authority"&&
        p.source!=nil&&owner==p.loadOwner&&expr==p.loadSource&&obj==p.loadOrigin&&p.source.SpanNode(expr)==p.Load.Source
}

type typedIRArchivedProjectedHasRootPlan struct{
    Status string
    Active *typedIRArchivedProjectedHasActiveCalls
    GetActive *typedIRArchivedProjectedGetActiveCalls `json:"get_active,omitempty"`
    GetAppendActive *typedIRArchivedProjectedGetAppendActiveCalls `json:"get_append_active,omitempty"`
    Missing,Closed *typedIRArchivedCheckedSingletonErrorIR
    HandSource []typedIRArchiveDiagnosticSourceReference
    hand *typedIRArchivedProjectedHasHandRootScope
}

func typedIRArchivedProjectedHasBindRoots(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    active *typedIRArchivedProjectedHasActiveCalls,library *typedIROwnedArchiveLibraryInputs,
    effectiveHand map[string]typedIROwnedArchiveLibraryOperation,missingSpec,closedSpec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedProjectedHasRootPlan,error){
    return typedIRArchivedProjectedHasBindRootsCore(source,observed,active,nil,nil,library,effectiveHand,missingSpec,closedSpec)
}

func typedIRArchivedProjectedHasBindRootsWithGet(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    active *typedIRArchivedProjectedHasActiveCalls,get *typedIRArchivedProjectedGetActiveCalls,library *typedIROwnedArchiveLibraryInputs,
    effectiveHand map[string]typedIROwnedArchiveLibraryOperation,missingSpec,closedSpec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedProjectedHasRootPlan,error){
    if get==nil||!get.coexistsWith(active){return nil,fmt.Errorf("unproved exact coexisting original Has and Get active call roots")}
    return typedIRArchivedProjectedHasBindRootsCore(source,observed,active,get,nil,library,effectiveHand,missingSpec,closedSpec)
}

func typedIRArchivedProjectedHasBindRootsWithGetAppend(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    active *typedIRArchivedProjectedHasActiveCalls,get *typedIRArchivedProjectedGetActiveCalls,appendActive *typedIRArchivedProjectedGetAppendActiveCalls,
    library *typedIROwnedArchiveLibraryInputs,effectiveHand map[string]typedIROwnedArchiveLibraryOperation,
    missingSpec,closedSpec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedProjectedHasRootPlan,error){
    if get==nil||appendActive==nil||!get.coexistsWith(active)||get.generatedLower!=appendActive.plan||
        get.child!=appendActive.child||get.source!=appendActive.source||get.program!=appendActive.p||get.bindings!=appendActive.bindings{
        return nil,fmt.Errorf("unproved exact coexisting original Has, Get and generated GetAppend active roots")
    }
    return typedIRArchivedProjectedHasBindRootsCore(source,observed,active,get,appendActive,library,effectiveHand,missingSpec,closedSpec)
}

func typedIRArchivedProjectedHasBindRootsCore(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    active *typedIRArchivedProjectedHasActiveCalls,get *typedIRArchivedProjectedGetActiveCalls,appendActive *typedIRArchivedProjectedGetAppendActiveCalls,library *typedIROwnedArchiveLibraryInputs,
    effectiveHand map[string]typedIROwnedArchiveLibraryOperation,missingSpec,closedSpec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedProjectedHasRootPlan,error){
    fail:=func(detail string)(*typedIRArchivedProjectedHasRootPlan,error){return nil,fmt.Errorf("unproved exact original projected singleton roots: %s",detail)}
    if active==nil||active.source!=source||observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||
        observed.Dynamic.IR.scratch!=active.program||observed.Dynamic.IR.bindings!=active.bindings||active.guard==nil||active.projected==nil{
        return fail("same current projected source/IR and completed observer")
    }
    hand,e:=typedIRArchivedProjectedHasHandRootScopeCore(source,observed,library,effectiveHand,active,get,appendActive)
    if e!=nil{return nil,e}
    missingRoot,e:=typedIRArchivedCheckedSingletonErrorRootIRCore(source,observed,missingSpec,hand)
    if e!=nil{return nil,e}
    closed,e:=typedIRArchivedCheckedSingletonErrorRootIRCore(source,observed,closedSpec,hand)
    if e!=nil{return nil,e}
    missing,e:=typedIRArchivedCheckedSingletonErrorIRComparisonFor(missingRoot,active.projected,false)
    if e!=nil{return nil,e}
    if missing.GlobalID==closed.GlobalID||missing.OriginalStore.Symbol==closed.OriginalStore.Symbol||
        missing.constructor!=closed.constructor||closed.checked==nil||closed.checked.variable!=active.guard.checked.SourceGuard.errorRoot{
        return fail("distinct actual original selected error identities and exact guard root")
    }
    matchesClosed:=func(guard *typedIRArchivedGuardedOwnerProjectionIR)bool{
        if guard==nil||guard.frame==nil||guard.checked==nil||guard.checked.SourceGuard==nil||guard.checked.SourceGuard.errorRoot!=closed.checked.variable{return false}
        f:=guard.frame
        rb:=guard.GuardReturn
        if rb==0||int(rb)>=len(f.Blocks)||f.Blocks[rb].Term.Kind!=IRReturn||len(f.Blocks[rb].Term.Inputs)!=2{return false}
        value:=f.Blocks[rb].Term.Inputs[1]
        loads:=0
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{for _,out:=range i.Results{
            if out!=value{continue}
            if i.Op!=IRLoad||len(i.Places)!=1||!typedIRArchivedSingletonDirectSymbolPlace(f,i.Places[0],closed.OriginalStore.Symbol){return false}
            loads++
        }}}
        return loads==1
    }
    if !matchesClosed(active.guard){return fail("actual guard returns unique original closed singleton slot")}
    if get!=nil{
        if !get.coexistsWith(active)||get.guard.Bytes==nil||get.guard.Bytes.MissingRoot!=missing.OriginalStore.Symbol||!matchesClosed(get.guard){
            return fail("actual coexisting byte parent canonical errors.Is target and original closed singleton return")
        }
    }
    if appendActive!=nil&&(appendActive.whole==nil||appendActive.whole.MissingSlot!=missing.OriginalStore.Symbol||
        appendActive.whole.missing!=missing.checked.variable){return fail("actual generated GetAppend uses the same original selected missing root")}
    refs:=append([]typedIRArchiveDiagnosticSourceReference{},hand.byGlobal[missing.GlobalID]...)
    refs=append(refs,hand.byGlobal[closed.GlobalID]...)
    return &typedIRArchivedProjectedHasRootPlan{Status:"checked_actual_original_projected_missing_and_closed_identity_roots_not_execution",
        Active:active,GetActive:get,GetAppendActive:appendActive,Missing:missing,Closed:closed,HandSource:refs,hand:hand},nil
}

type typedIRArchivedProjectedHasHandRootScope struct{
    source *IRProgram
    observed *typedIROwnedArchivedCombinedObservation
    program *IRProgram
    bindings *typedIRInstanceBindings
    library *typedIROwnedArchiveLibraryInputs
    effectiveHand map[string]typedIROwnedArchiveLibraryOperation
    byGlobal map[string][]typedIRArchiveDiagnosticSourceReference
}

// The original hand-cut methods may read a selected singleton in their
// original bodies. Those source bodies are NOT generated or executed.
// Join the exact current source references and hand operation descriptors
// to the actual hand-cut roster and physical assets, independently retaining
// their replacement responsibilities. No hand observer is inferred from a
// package name, and no original hand body semantic equivalence is asserted.
func typedIRArchivedProjectedHasHandRootScopeFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    library *typedIROwnedArchiveLibraryInputs,effectiveHand map[string]typedIROwnedArchiveLibraryOperation,
    active *typedIRArchivedProjectedHasActiveCalls)(*typedIRArchivedProjectedHasHandRootScope,error){
    return typedIRArchivedProjectedHasHandRootScopeCore(source,observed,library,effectiveHand,active,nil,nil)
}

func typedIRArchivedProjectedHasHandRootScopeCore(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    library *typedIROwnedArchiveLibraryInputs,effectiveHand map[string]typedIROwnedArchiveLibraryOperation,
    active *typedIRArchivedProjectedHasActiveCalls,get *typedIRArchivedProjectedGetActiveCalls,appendActive *typedIRArchivedProjectedGetAppendActiveCalls)(*typedIRArchivedProjectedHasHandRootScope,error){
    fail:=func(detail string)(*typedIRArchivedProjectedHasHandRootScope,error){return nil,fmt.Errorf("unproved exact original hand singleton source scope: %s",detail)}
    if source==nil||observed==nil||observed.Observers==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||
        observed.Dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||library==nil{return fail("actual current complete observer and explicit hand input")}
    p,b:=observed.Dynamic.IR.scratch,observed.Dynamic.IR.bindings
    if !typedIROwnedArchivedCombinedIRScope(p,b,source)||b.Graph.archiveCutObservation==nil||
        observed.Observers.Status!="checked_actual_combined_direct_global_source_and_ir_observation_no_effect_or_omission_authority"{return fail("same complete actual combined source registry")}
    assets,e:=typedIROwnedArchiveLibraryCaptureAssets(library)
    if e!=nil{return nil,e}
    expectedHand:=len(library.byID)
    if appendActive!=nil{expectedHand++}
    if assets==nil||assets.input!=library||len(assets.Rows)==0||len(observed.HandOperations)!=len(effectiveHand)||
        len(observed.Observers.HandBodies)!=len(effectiveHand)||len(effectiveHand)!=expectedHand||
        active==nil||active.source!=source||active.program!=p||active.bindings!=b||active.guard==nil||active.guard.checked==nil{
        return fail("exact actual effective hand role and physical base asset roster")
    }
    // The base library remains untouched. The Has-only profile promotes
    // one checked parent and adds its selected lower. Only the distinct
    // verified coexisting Get token admits a second exact promotion.
    removedIDs,addedIDs:=map[string]bool{},map[string]bool{}
    pair:=func(removed,added string)bool{
        if removed==""||added==""||removed==added||removedIDs[removed]||addedIDs[added]||removedIDs[added]||addedIDs[removed]||
            library.byID[removed].Declaration!=removed||library.byID[added].Declaration!=""||
            effectiveHand[removed].Declaration!=""||effectiveHand[added].Declaration!=added{return false}
        removedIDs[removed]=true;addedIDs[added]=true
        return true
    }
    if !pair(active.guard.checked.ParentDeclaration,b.Graph.archiveCutObservation.seen[active.Lower.Target]){
        return fail("exact generated parent promotion and selected lower hand replacement")
    }
    if get!=nil{
        if !get.coexistsWith(active){return fail("second exact coexisting generated byte parent")}
        if appendActive==nil{
            if get.generatedLower!=nil||!pair(get.guard.checked.ParentDeclaration,b.Graph.archiveCutObservation.seen[get.Lower.Target]){
                return fail("second exact coexisting generated byte parent and selected nil-append lower replacement")
            }
        }else{
            plan:=appendActive.plan
            cut:=b.Graph.archiveCutObservation
            if plan==nil||plan.get==nil||plan.get.GetAppend!=plan||get.generatedLower!=plan||appendActive.child!=get.child||
                appendActive.source!=source||appendActive.p!=p||appendActive.bindings!=b||appendActive.whole==nil||
                appendActive.whole.Caller!=get.Lower.Target||cut.seen[get.Lower.Target]!=""||
                plan.generated==nil||plan.lookup==nil||plan.pointer==nil||plan.PriorLower!=plan.get.Lower||
                plan.PriorLower.Declaration!=plan.generated.ID||library.byID[plan.generated.ID].Declaration!=""||
                effectiveHand[plan.generated.ID].Declaration!=""||
                cut.seen[appendActive.Lookup.Target]!=plan.lookup.ID||
                effectiveHand[plan.lookup.ID]!=plan.Lookup||
                !pair(get.guard.checked.ParentDeclaration,plan.lookup.ID){
                return fail("exact generated prior nil-only lower promotion and selected lookup hand role")
            }
            extra:=plan.pointer.ID
            if appendActive.PointerActive==nil{
                if plan.PointerAppend!=nil||!reflect.DeepEqual(plan.effectiveHand,effectiveHand)||
                    cut.seen[appendActive.Pointer.Target]!=plan.pointer.ID||effectiveHand[plan.pointer.ID]!=plan.Pointer{
                    return fail("exact prior selected pointer lower hand role")
                }
            }else{
                ptr:=appendActive.PointerActive
                next:=plan.PointerAppend
                if next==nil||ptr.plan!=next||ptr.whole!=appendActive.whole||ptr.source!=source||ptr.p!=p||ptr.bindings!=b||
                    ptr.Caller!=appendActive.Pointer.Target||next.getAppend!=plan||next.generated!=plan.pointer||next.provider==nil||
                    next.PriorLower!=plan.Pointer||next.PriorLower.Declaration!=plan.pointer.ID||
                    cut.seen[appendActive.Pointer.Target]!=""||effectiveHand[plan.pointer.ID].Declaration!=""||
                    cut.seen[ptr.ConcreteProvider]!=next.provider.ID||effectiveHand[next.provider.ID]!=next.Provider||
                    !reflect.DeepEqual(next.effectiveHand,effectiveHand){return fail("exact generated pointer helper and separately selected concrete provider hand role")}
                extra=next.provider.ID
            }
            if extra==""||removedIDs[extra]||addedIDs[extra]||library.byID[extra].Declaration!=""||effectiveHand[extra].Declaration!=extra{
                return fail("distinct additional selected raw pointer hand role")
            }
            addedIDs[extra]=true
        }
    }else if appendActive!=nil{return fail("missing coexisting actual Get parent for generated GetAppend")}
    for id,base:=range library.byID{
        if removedIDs[id]{continue}
        if current,ok:=effectiveHand[id];!ok||current!=base{return fail("unchanged other actual hand role descriptors")}
    }
    checkedHand:=map[string]typedIROwnedArchiveLibraryOperation{}
    handIDs:=map[string]bool{}
    for _,op:=range observed.HandOperations{
        want,ok:=effectiveHand[op.Declaration]
        if !ok||want!=op||handIDs[op.Declaration]||op.Hand==""||op.StateAccess==""||!typedIRManualCanonicalDigest(op.ABISHA256){return fail("exact original hand ABI and state descriptor")}
        handIDs[op.Declaration]=true
        checkedHand[op.Declaration]=op
    }
    cut:=b.Graph.archiveCutObservation
    owners:=map[string]*typedIRInstance{}
    for _,inst:=range b.Graph.Instances(){
        if inst==nil{return fail("actual instance roster")}
        id:=cut.seen[inst.ID]
        if id==""{continue}
        if !handIDs[id]||owners[id]!=nil||inst.External||inst.Package==nil||inst.Package.Info==nil||inst.Decl==nil||inst.Decl.Body==nil||inst.Origin==nil{return fail("exact actual hand-cut source declaration")}
        span:=source.SpanNode(inst.Decl)
        if span.File==0||int(span.File)>=len(source.Files){return fail("actual original hand source span")}
        row,e:=typedIRDiagnosticDeclarationFor(source,span.File,inst.Decl)
        if e!=nil{return nil,e}
        if row.ID!=id||row.origin!=inst.Origin{return fail("exact original hand stable declaration and checked object")}
        owners[id]=inst
    }
    if len(owners)!=len(handIDs){return fail("all actual hand roles have one source owner")}
    reportedOwners:=map[string]bool{}
    for _,id:=range observed.Observers.HandBodies{
        if owners[id]==nil||reportedOwners[id]{return fail("unique actual reported hand-cut declaration")}
        reportedOwners[id]=true
    }
    out:=&typedIRArchivedProjectedHasHandRootScope{source:source,observed:observed,program:p,bindings:b,library:library,effectiveHand:checkedHand,
        byGlobal:map[string][]typedIRArchiveDiagnosticSourceReference{}}
    // Retain current rows as candidate custody. The root proof below also
    // rechecks each selected variable's exact source reference object, read
    // and extent. Unrelated hand original globals are not singleton grants.
    globalIDs:=map[string]bool{}
    for _,g:=range observed.Observers.Globals{
        if g.Source.ID==""||globalIDs[g.Source.ID]{return fail("unique actual checked global identity")}
        globalIDs[g.Source.ID]=true
        for _,ref:=range g.HandSource{
            if ref.Target!=g.Source.ID||owners[ref.Owner]==nil{return fail("exact hand source observer owner and global")}
        }
        if len(g.HandSource)!=0{out.byGlobal[g.Source.ID]=append([]typedIRArchiveDiagnosticSourceReference{},g.HandSource...)}
    }
    return out,nil
}

func(s *typedIRArchivedProjectedHasHandRootScope)matchesRoot(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    variable *types.Var,census *typedIROwnedArchivedCombinedGlobalObserver)bool{
    if s==nil||s.source!=source||s.observed!=observed||s.library==nil||len(s.effectiveHand)==0||variable==nil||variable.Pkg()==nil||census==nil||
        observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||s.bindings==nil||s.bindings.Graph==nil||s.bindings.Graph.archiveCutObservation==nil||
        s.program!=observed.Dynamic.IR.scratch||s.bindings!=observed.Dynamic.IR.bindings||
        typedIRArchiveDiagnosticGlobalID(variable)!=census.Source.ID||len(s.byGlobal[census.Source.ID])!=len(census.HandSource){return false}
    for i,ref:=range census.HandSource{if !reflect.DeepEqual(s.byGlobal[census.Source.ID][i],ref){return false}}
    q:=s.bindings.Graph
    for _,ref:=range census.HandSource{
        if ref.Access!="read"||ref.Target!=census.Source.ID||ref.Package!=variable.Pkg().Path()||ref.Name!=variable.Name()||s.effectiveHand[ref.Owner].Declaration!=ref.Owner{return false}
        var owner *typedIRInstance
        for _,inst:=range q.Instances(){if q.archiveCutObservation.seen[inst.ID]==ref.Owner{if owner!=nil{return false};owner=inst}}
        if owner==nil||owner.Decl==nil||owner.Decl.Body==nil||owner.Package==nil||owner.Package.Info==nil{return false}
        span:=source.SpanNode(owner.Decl)
        if span.File==0||int(span.File)>=len(source.Files){return false}
        file:=source.Files[span.File]
        if file.AST==nil||file.Path!=ref.GoFile||typedIRManualDigest(file.Source)!=ref.GoSHA256||
            ref.Start<span.Start||ref.End>span.End||ref.End<=ref.Start||ref.End>len(file.Source)||
            typedIRManualDigest(file.Source[ref.Start:ref.End])!=ref.SHA256{return false}
        parents:=typedIRDiagnosticParents(file.AST)
        if len(parents.ambiguous)!=0{return false}
        found:=0
        ast.Inspect(owner.Decl.Body,func(n ast.Node)bool{
            id,ok:=n.(*ast.Ident);if !ok||owner.Package.Info.Uses[id]!=variable{return true}
            expr:=typedIRArchiveDiagnosticReferenceExpr(id,owner.Package.Info,parents)
            sp:=source.SpanNode(expr)
            if sp.File==span.File&&sp.Start==ref.Start&&sp.End==ref.End&&typedIRArchiveDiagnosticGlobalAccess(expr,parents)=="read"{found++}
            return true
        })
        if found!=1{return false}
    }
    return true
}
