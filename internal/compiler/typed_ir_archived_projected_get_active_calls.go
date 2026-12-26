package compiler

// The added owned-byte method has its own positive active call token.
// The existing Has token is not widened; both final actual projected
// methods must be independently rejoined to the same current q/p.
// No default capacity, provider or renderer authority is established.
import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRArchivedProjectedGetActiveCalls struct{
    Status string
    Load,Delegate,Lower typedIRArchivedProjectedHasCallSite
    source,program *IRProgram
    bindings *typedIRInstanceBindings
    guard *typedIRArchivedGuardedOwnerProjectionIR
    child *typedIRArchivedNilAppendGetIR
    generatedLower *typedIRArchivedProjectedGetAppendPlan
    loadSource *ast.CallExpr
    loadOrigin *types.Func
    loadOwner string
}

func typedIRArchivedProjectedGetActiveCallsFor(source,p *IRProgram,b *typedIRInstanceBindings,
    guard *typedIRArchivedGuardedOwnerProjectionIR,child *typedIRArchivedNilAppendGetIR)(*typedIRArchivedProjectedGetActiveCalls,error){
    return typedIRArchivedProjectedGetActiveCallsCore(source,p,b,guard,child,nil)
}
func typedIRArchivedProjectedGetActiveCallsForGenerated(source,p *IRProgram,b *typedIRInstanceBindings,
    guard *typedIRArchivedGuardedOwnerProjectionIR,child *typedIRArchivedNilAppendGetIR,generated *typedIRArchivedProjectedGetAppendPlan)(*typedIRArchivedProjectedGetActiveCalls,error){
    if generated==nil{return nil,fmt.Errorf("missing exact selected generated GetAppend lower plan")}
    return typedIRArchivedProjectedGetActiveCallsCore(source,p,b,guard,child,generated)
}
func typedIRArchivedProjectedGetActiveCallsCore(source,p *IRProgram,b *typedIRInstanceBindings,
    guard *typedIRArchivedGuardedOwnerProjectionIR,child *typedIRArchivedNilAppendGetIR,generated *typedIRArchivedProjectedGetAppendPlan)(*typedIRArchivedProjectedGetActiveCalls,error){
    fail:=func(detail string)(*typedIRArchivedProjectedGetActiveCalls,error){return nil,fmt.Errorf("unproved exact actual archived projected byte method calls: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source)||
        guard==nil||guard.Status!="actual_guarded_owner_bytes_projection_ir_only_no_renderer_authority"||guard.RendererAuthority||
        guard.Bytes==nil||guard.Bytes.Status!="actual_checked_bytes_error_tail_ir_only_no_renderer_authority"||
        guard.source!=source||guard.program!=p||guard.bindings!=b||guard.checked==nil||guard.checked.SourceGuard==nil||guard.checked.shape==nil||guard.checked.bytesShape==nil||
        guard.Load==nil||guard.Delegate==nil||guard.frame==nil||guard.nonnil==nil||
        child==nil||
        child.SourceAuthority||child.source!=source||child.program!=p||child.bindings!=b||child.frame==nil||child.checked==nil{
        return fail("same actual archived projected byte owner/child source and complete actual IR")
    }
    q:=b.Graph
    if q.archiveCutObservation==nil||q.selectedSourceProgram!=source||q.expanded!=len(q.instances)||
        guard.Delegate.Target!=child.Caller||child.frame.Instance!=child.Caller||guard.frame.Instance==child.Caller||
        child.Lower==0||guard.Load.Target==0||guard.Load.Target==child.Lower||guard.Load.Target==guard.Delegate.Target{
        return fail("one actual generated owner/child with distinct selected nil-append lower and stock guard")
    }
    lowerID:=q.archiveCutObservation.seen[child.Lower]
    if q.archiveCutObservation.seen[guard.frame.Instance]!=""||q.archiveCutObservation.seen[child.Caller]!=""{return fail("actual generated owner and child")}
    if generated==nil{
        if lowerID==""||child.generatedLower!=nil||child.Status!="checked_actual_archived_nil_append_owned_byte_result_ir_only_no_provider_authority"{return fail("actual selected nil-only lower hand source only")}
    }else if lowerID!=""||child.generatedLower!=generated||child.Status!="checked_actual_archived_generated_nil_append_owned_byte_result_ir_only_no_provider_authority"{
        return fail("actual exact positive generated nil-only lower source")
    }
    againGuard,e:=typedIRArchivedGuardedOwnerProjectionIRCore(source,p,b,guard.checked,guard.nonnil,false,true)
    if e!=nil{return nil,e}
    var againChild *typedIRArchivedNilAppendGetIR
    if generated==nil{againChild,e=typedIRArchivedNilAppendGetIRFor(source,p,b,child.checked,lowerID,false)}else{
        againChild,e=typedIRArchivedNilAppendGetGeneratedIRFor(source,p,b,child.checked,generated)
    }
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(againGuard,guard)||!reflect.DeepEqual(againChild,child){return fail("revalidated exact same actual original byte owner/child source and IR")}
    g:=guard.checked.SourceGuard
    loadSource:=g.Load.call
    if loadSource==nil||g.Load.origin==nil||g.Load.Span!=source.SpanNode(loadSource)||
        g.ContractID!=guard.checked.ParentDeclaration||g.Load.origin.Pkg()==nil||!source.StockPaths[g.Load.origin.Pkg().Path()]{
        return fail("actual exact checked guard stock call and source owner")
    }
    load,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,guard.frame,guard.Load.Target,guard.Load.MethodRef.Block,guard.Load.MethodRef.Instruction,
        guard.Load.Call.Block,guard.Load.Call.Instruction,g.Load.Span,g.Load.origin,true)
    if !ok||!reflect.DeepEqual(load.method,guard.Load.originalMethod)||!reflect.DeepEqual(load.call,guard.Load.originalCall){return fail("actual exact checked Load MethodRef and immediate call")}
    delegate,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,guard.frame,guard.Delegate.Target,guard.Delegate.MethodRef.Block,guard.Delegate.MethodRef.Instruction,
        guard.Delegate.Call.Block,guard.Delegate.Call.Instruction,source.SpanNode(guard.checked.shape.call),guard.checked.shape.method,false)
    if !ok||!reflect.DeepEqual(delegate.method,guard.Delegate.originalMethod)||!reflect.DeepEqual(delegate.call,guard.Delegate.originalCall)||
        p.Function(b.functions[delegate.Target])!=child.frame{return fail("actual generated owned-byte delegate source/frame")}
    lower,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,child.frame,child.Lower,child.Method.Block,child.Method.Instruction,
        child.Call.Block,child.Call.Instruction,child.Call.Span,child.checked.operation,false)
    if !ok||lower.method.Span!=child.Method.Span||lower.call.Callee!=child.MethodValue||len(lower.method.Inputs)!=1||
        lower.method.Inputs[0]!=child.Receiver||!reflect.DeepEqual(lower.call.Inputs,[]IRValueID{child.Key,child.NilDestination})||
        !reflect.DeepEqual(lower.call.Results,[]IRValueID{child.LowerBytes,child.LowerError}){return fail("actual selected lower same receiver/key and proved literal nil dst tuple")}
    if load.Source==delegate.Source||load.Source==lower.Source||delegate.Source==lower.Source{return fail("distinct actual physical source call sites")}
    return &typedIRArchivedProjectedGetActiveCalls{Status:"checked_actual_archived_projected_byte_guard_delegate_nil_lower_calls_only_no_provider_authority",
        Load:load,Delegate:delegate,Lower:lower,source:source,program:p,bindings:b,guard:guard,child:child,generatedLower:generated,
        loadSource:loadSource,loadOrigin:g.Load.origin,loadOwner:g.ContractID},nil
}

func(p *typedIRArchivedProjectedGetActiveCalls)isExternalSite(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_byte_guard_delegate_nil_lower_calls_only_no_provider_authority"&&
        p.Load.matches(f,block,index,i,true)
}
func(p *typedIRArchivedProjectedGetActiveCalls)isBoundCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_byte_guard_delegate_nil_lower_calls_only_no_provider_authority"&&
        (p.Load.matches(f,block,index,i,false)||p.Delegate.matches(f,block,index,i,false)||p.Lower.matches(f,block,index,i,false))
}
func(p *typedIRArchivedProjectedGetActiveCalls)isOpaqueSourceCall(owner string,expr ast.Node,obj types.Object)bool{
    return p!=nil&&p.Status=="checked_actual_archived_projected_byte_guard_delegate_nil_lower_calls_only_no_provider_authority"&&
        p.source!=nil&&owner==p.loadOwner&&expr==p.loadSource&&obj==p.loadOrigin&&p.source.SpanNode(expr)==p.Load.Source
}

// Same actual final graph, same original private owner field and constructor,
// same stock closed discriminant, but two distinct physical call sites and
// two distinct selected hand lower source declarations. This does not
// infer a second stock instance or extend an owner-wide callable grant.
func(p *typedIRArchivedProjectedGetActiveCalls)coexistsWith(has *typedIRArchivedProjectedHasActiveCalls)bool{
    if p==nil||has==nil||p.Status!="checked_actual_archived_projected_byte_guard_delegate_nil_lower_calls_only_no_provider_authority"||
        has.Status!="checked_actual_archived_projected_guard_delegate_lower_call_sites_only_no_provider_authority"||
        p.source==nil||p.source!=has.source||p.program!=has.program||p.bindings!=has.bindings||
        p.guard==nil||p.guard.checked==nil||p.guard.checked.shape==nil||p.guard.checked.SourceGuard==nil||
        has.guard==nil||has.guard.checked==nil||has.guard.checked.shape==nil||has.guard.checked.SourceGuard==nil||
        p.child==nil||has.projected==nil||p.guard.Bytes==nil{return false}
    g,h:=p.guard.checked,has.guard.checked
    if g.constructor!=h.constructor||g.constructorField!=h.constructorField||g.shape.field!=h.shape.field||g.shape.child!=h.shape.child||
        g.SourceGuard.Closed.variable!=h.SourceGuard.Closed.variable||g.SourceGuard.errorRoot!=h.SourceGuard.errorRoot||
        p.loadOrigin!=has.loadOrigin||p.Load.Target!=has.Load.Target||p.loadOwner==has.loadOwner||p.loadSource==has.loadSource||
        p.Lower.Target==has.Lower.Target||p.Delegate.Target==has.Delegate.Target||p.Load.Caller==has.Load.Caller{return false}
    seen:=map[IRSpan]bool{}
    for _,span:=range []IRSpan{p.Load.Source,p.Delegate.Source,p.Lower.Source,has.Load.Source,has.Delegate.Source,has.Lower.Source}{
        if span.File==0||span.End<=span.Start||seen[span]{return false}
        seen[span]=true
    }
    return true
}
