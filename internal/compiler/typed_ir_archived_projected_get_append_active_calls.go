package compiler

// Separate actual final generated-GetAppend successor join. The prior
// hand-lower capacity proof, source ownership rows and active call token
// are not silently widened. No provider or renderer authority here.
import(
    "fmt"
    "reflect"
)

func(x *typedIRArchivedNilAppendLowerCapacitySource)matchesActualGenerated(source,p *IRProgram,b *typedIRInstanceBindings,
    child *typedIRArchivedNilAppendGetIR,whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan)bool{
    return x.matchesActualGeneratedCore(source,p,b,child,whole,plan,nil)
}
func(x *typedIRArchivedNilAppendLowerCapacitySource)matchesActualGeneratedPointer(source,p *IRProgram,b *typedIRInstanceBindings,
    child *typedIRArchivedNilAppendGetIR,whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan,
    pointer *typedIRArchivedProjectedPointerAppendActiveCalls)bool{
    return pointer!=nil&&x.matchesActualGeneratedCore(source,p,b,child,whole,plan,pointer)
}
func(x *typedIRArchivedNilAppendLowerCapacitySource)matchesActualGeneratedCore(source,p *IRProgram,b *typedIRInstanceBindings,
    child *typedIRArchivedNilAppendGetIR,whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan,
    pointerActive *typedIRArchivedProjectedPointerAppendActiveCalls)bool{
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||x==nil||
        x.Status!="checked_original_nil_append_capacity_source_profile_only_no_provider_authority"||x.SourceAuthority||
        x.source!=source||x.child==nil||x.owner==nil||x.nonnil==nil||x.spec==nil||x.Capacity==nil||
        x.Capacity.source!=source||x.Capacity.stock!=source.StockProfile||
        child==nil||child.source!=source||child.program!=p||child.bindings!=b||child.checked!=x.child||child.SourceAuthority||
        child.Status!="checked_actual_archived_generated_nil_append_owned_byte_result_ir_only_no_provider_authority"||
        whole==nil||whole.source!=source||whole.p!=p||whole.bindings!=b||whole.SourceAuthority||whole.neutral||
        whole.Status!="checked_actual_projected_get_append_source_ir_no_provider_authority"||whole.frame==nil||
        plan==nil||plan.SourceAuthority||plan.source!=source||plan.get==nil||plan.get.source!=source||plan.get.GetAppend!=plan||
        plan.get.LowerCapacity!=x||plan.get.ChildSource!=x.child||plan.get.has==nil||plan.get.has.missingSource==nil||
        plan.generated==nil||plan.lookup==nil||plan.pointer==nil||plan.stats==nil||plan.record==nil||plan.revision==nil||plan.statsGuard==nil||
        child.generatedLower!=plan||child.Lower!=whole.Caller||whole.LookupTuple==nil||whole.PointerTail==nil||whole.ForwardedRecord==nil||
        !typedIROwnedArchivedCombinedIRScope(p,b,source){return false}
    q:=b.Graph
    cut:=q.archiveCutObservation
    if cut==nil||q.selectedSourceProgram!=source||cut.combinedStartup==nil||cut.combinedStartup.projected==nil||
        cut.combinedStartup.projected.Get!=plan.get||cut.combinedStartup.projected.Get.GetAppend!=plan||
        q.expanded!=len(q.instances)||plan.generated.ID!=x.Lower.ID||plan.generated.origin!=x.Lower.origin||
        plan.lookup.ID!=x.Lookup.ID||plan.lookup.origin!=x.Lookup.origin||plan.pointer.ID!=x.PointerAppend.ID||
        plan.pointer.origin!=x.PointerAppend.origin||plan.stats.ID!=x.StatsInline.ID||plan.stats.origin!=x.StatsInline.origin{return false}
    lower:=q.Instance(child.Lower)
    lookup:=q.Instance(whole.LookupTuple.Method.Target)
    pointer:=q.Instance(whole.PointerTail.Method.Target)
    stats:=q.Instance(whole.Stats)
    if lower==nil||lower.External||lower.Origin!=x.child.operation||lower.Decl!=plan.generated.decl||
        cut.seen[lower.ID]!=""||p.Function(b.functions[lower.ID])!=whole.frame||
        lookup==nil||lookup.External||lookup.Origin!=plan.lookup.origin||cut.seen[lookup.ID]!=plan.lookup.ID||
        pointer==nil||pointer.External||pointer.Origin!=plan.pointer.origin||
        stats==nil||stats.External||stats.Origin!=plan.stats.origin||cut.seen[stats.ID]!=""||stats.Decl!=plan.stats.decl{return false}
    var generated []*typedIRArchivedProjectedPointerAppendPlan
    if pointerActive==nil{
        if whole.generatedPointer!=nil||plan.PointerAppend!=nil||cut.seen[pointer.ID]!=plan.pointer.ID{return false}
    }else{
        next:=plan.PointerAppend
        if next==nil||whole.generatedPointer!=next||pointerActive.plan!=next||pointerActive.whole!=whole||
            pointerActive.source!=source||pointerActive.p!=p||pointerActive.bindings!=b||pointerActive.Caller!=pointer.ID||
            next.provider==nil||next.stats==nil||next.provider.origin!=x.StoreAppend.origin||next.provider.ID!=x.StoreAppend.ID||
            next.stats.origin!=x.StatsPointer.origin||next.stats.ID!=x.StatsPointer.ID||
            next.generated!=plan.pointer||cut.seen[pointer.ID]!=""||pointerActive.proof==nil{return false}
        rechecked,e:=typedIRArchivedProjectedPointerAppendActiveCallsFor(source,p,b,whole,pointerActive.proof,next)
        if e!=nil||!reflect.DeepEqual(rechecked,pointerActive){return false}
        generated=append(generated,next)
    }
    for _,id:=range []IRInstanceID{lower.ID,lookup.ID,pointer.ID,stats.ID}{
        inst:=q.Instance(id)
        if len(q.byOrigin[inst.Origin])!=1{return false}
    }
    for fn:=range x.mutatorOrigins{if len(q.byOrigin[fn])!=0{return false}}
    // Same exact original checked source, factory field omission,
    // incoming-reader stability and complete selected mutator census, then
    // actual default Go size-class/profile source again. No broad state
    // statement is inferred from the generated lower replacement.
    missing:=plan.get.has.missingSource.variable
    current,e:=typedIRArchivedNilAppendCapacityFor(source,x.child,x.owner,x.nonnil,missing,x.spec,x.Capacity.Maximum)
    if e!=nil||!reflect.DeepEqual(current,x){return false}
    againChild,e:=typedIRArchivedNilAppendGetGeneratedIRFor(source,p,b,x.child,plan)
    if e!=nil||!reflect.DeepEqual(againChild,child){return false}
    againWhole,e:=typedIRArchivedGetAppendProjectedIRFor(source,p,b,whole.frame,plan.lookup.origin,plan.pointer.origin,plan.stats.origin,
        missing,plan.statsGuard,plan.record,plan.revision,x.spec,false,generated...)
    return e==nil&&reflect.DeepEqual(againWhole,whole)
}

type typedIRArchivedProjectedGetAppendActiveCalls struct{
    Status string
    Lookup,Pointer typedIRArchivedProjectedHasCallSite
    Stats [3]typedIRArchivedNilAppendGetIRPoint
    PointerActive *typedIRArchivedProjectedPointerAppendActiveCalls `json:"pointer_append_active,omitempty"`
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    child *typedIRArchivedNilAppendGetIR
    whole *typedIRArchivedGetAppendProjectedIR
    plan *typedIRArchivedProjectedGetAppendPlan
    statsInstrs [3]IRInstr
}
func typedIRArchivedProjectedGetAppendActiveCallsFor(source,p *IRProgram,b *typedIRInstanceBindings,child *typedIRArchivedNilAppendGetIR,
    whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan)(*typedIRArchivedProjectedGetAppendActiveCalls,error){
    return typedIRArchivedProjectedGetAppendActiveCallsCore(source,p,b,child,whole,plan,nil)
}
func typedIRArchivedProjectedGetAppendActiveCallsForGeneratedPointer(source,p *IRProgram,b *typedIRInstanceBindings,child *typedIRArchivedNilAppendGetIR,
    whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan,pointer *typedIRArchivedProjectedPointerAppendActiveCalls)(*typedIRArchivedProjectedGetAppendActiveCalls,error){
    if pointer==nil{return nil,fmt.Errorf("missing actual generated pointer active source/IR credential")}
    return typedIRArchivedProjectedGetAppendActiveCallsCore(source,p,b,child,whole,plan,pointer)
}
func typedIRArchivedProjectedGetAppendActiveCallsCore(source,p *IRProgram,b *typedIRInstanceBindings,child *typedIRArchivedNilAppendGetIR,
    whole *typedIRArchivedGetAppendProjectedIR,plan *typedIRArchivedProjectedGetAppendPlan,pointerActive *typedIRArchivedProjectedPointerAppendActiveCalls)(*typedIRArchivedProjectedGetAppendActiveCalls,error){
    fail:=func(detail string)(*typedIRArchivedProjectedGetAppendActiveCalls,error){return nil,fmt.Errorf("unproved actual generated GetAppend active call sites: %s",detail)}
    if plan==nil||plan.get==nil||plan.get.LowerCapacity==nil||!plan.get.LowerCapacity.matchesActualGeneratedCore(source,p,b,child,whole,plan,pointerActive){
        return fail("same exact current source, generated child, whole CFG and selected capacity profile")
    }
    f:=whole.frame
    lookup,pointer:=&whole.LookupTuple.Method,&whole.PointerTail.Method
    l,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,f,lookup.Target,lookup.Method.Block,lookup.Method.Instruction,
        lookup.Call.Block,lookup.Call.Instruction,lookup.Call.Span,plan.lookup.origin,false)
    if !ok||l.method.Results[0]!=lookup.MethodValue||!reflect.DeepEqual(l.call.Inputs,lookup.Arguments)||
        !reflect.DeepEqual(l.call.Results,lookup.Results){return fail("exact actual selected six-result lower call and receiver sample")}
    r,ok:=typedIRArchivedProjectedBoundCallSiteFor(p,b,f,pointer.Target,pointer.Method.Block,pointer.Method.Instruction,
        pointer.Call.Block,pointer.Call.Instruction,pointer.Call.Span,plan.pointer.origin,false)
    if !ok||r.method.Results[0]!=pointer.MethodValue||!reflect.DeepEqual(r.call.Inputs,pointer.Arguments)||
        !reflect.DeepEqual(r.call.Results,pointer.Results)||l.Target==r.Target||l.Source==r.Source{return fail("exact actual selected direct pointer tail call")}
    out:=&typedIRArchivedProjectedGetAppendActiveCalls{Status:"checked_actual_archived_generated_get_append_lower_and_stats_call_sites_only_no_provider_authority",
        Lookup:l,Pointer:r,Stats:whole.StatsCalls,PointerActive:pointerActive,source:source,p:p,bindings:b,child:child,whole:whole,plan:plan}
    seen:=map[IRSpan]bool{l.Source:true,r.Source:true,child.Call.Span:true}
    for j,site:=range whole.StatsCalls{
        if site.Block==0||int(site.Block)>=len(f.Blocks)||site.Instruction<0||site.Instruction>=len(f.Blocks[site.Block].Instrs)||
            site.Span.File==0||seen[site.Span]{return fail("distinct actual original disabled statistics call sites")}
        seen[site.Span]=true
        i:=f.Blocks[site.Block].Instrs[site.Instruction]
        if i.Op!=IRCall||i.Instance!=whole.Stats||i.Symbol!=b.functions[whole.Stats]||i.Callee!=0||i.Span!=site.Span||
            len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0||i.Receiver!=IRReceiverNone{return fail("actual direct generated disabled statistics call")}
        out.statsInstrs[j]=i
    }
    return out,nil
}
func(x *typedIRArchivedProjectedGetAppendActiveCalls)isBoundCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return x!=nil&&x.Status=="checked_actual_archived_generated_get_append_lower_and_stats_call_sites_only_no_provider_authority"&&
        (x.Lookup.matches(f,block,index,i,false)||x.Pointer.matches(f,block,index,i,false))
}
func(x *typedIRArchivedProjectedGetAppendActiveCalls)isStatsCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    if x==nil||x.Status!="checked_actual_archived_generated_get_append_lower_and_stats_call_sites_only_no_provider_authority"||x.whole==nil||x.whole.frame!=f{return false}
    for j,site:=range x.Stats{
        if site.Block==block&&site.Instruction==index&&reflect.DeepEqual(x.statsInstrs[j],i){return true}
    }
    return false
}
