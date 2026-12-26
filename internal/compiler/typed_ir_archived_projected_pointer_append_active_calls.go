package compiler

// The generated original pointer helper remains a full checked source/IR
// frame. This token identifies a separately selected concrete hand ABI
// root and the exact dynamic interface call that consumes it conditionally.
// Infeasible blocks and source call sites are derived only after the
// complete actual graph and original frame, never cut from source demand.
import(
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRArchivedProjectedPointerAppendActiveCalls struct{
    Status string
    Caller,ConcreteProvider,Stats IRInstanceID
    InterfaceSymbol IRSymbolID
    ProviderCall,StatsCall typedIRArchivedNilAppendGetIRPoint
    InactiveCalls []typedIRArchivedNilAppendGetIRPoint
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    plan *typedIRArchivedProjectedPointerAppendPlan
    whole *typedIRArchivedGetAppendProjectedIR
    proof *typedIRArchivedProjectedPointerAppendIR
    providerInstr,statsInstr IRInstr
    inactive map[typedIRStaticCallablePosition]IRInstr
    inactiveSource map[*ast.CallExpr]typedIRArchivedNilAppendGetIRPoint
    providerSource,statsSource *ast.CallExpr
}
func typedIRArchivedProjectedPointerAppendActiveCallsFor(source,p *IRProgram,b *typedIRInstanceBindings,whole *typedIRArchivedGetAppendProjectedIR,
    proof *typedIRArchivedProjectedPointerAppendIR,plan *typedIRArchivedProjectedPointerAppendPlan)(*typedIRArchivedProjectedPointerAppendActiveCalls,error){
    fail:=func(detail string)(*typedIRArchivedProjectedPointerAppendActiveCalls,error){return nil,fmt.Errorf("unproved actual generated projected pointer append active call sites: %s",detail)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||plan==nil||plan.source!=source||plan.SourceAuthority||
        plan.getAppend==nil||plan.getAppend.PointerAppend!=plan||plan.getAppend.pointer!=plan.generated||
        plan.generated==nil||plan.provider==nil||plan.stats==nil||plan.store==nil||plan.record==nil||plan.statsGuard==nil||
        plan.appender==nil||plan.keyAppender==nil||plan.keyReader==nil||
        whole==nil||whole.generatedPointer!=plan||whole.source!=source||whole.p!=p||whole.bindings!=b||whole.PointerTail==nil||
        whole.ForwardedRecord==nil||whole.SourceAuthority||proof==nil||proof.source!=source||proof.p!=p||proof.bindings!=b||
        proof.neutral||proof.SourceAuthority||proof.frame==nil||proof.Facts==nil||!proof.Facts.ConditionalOnly||proof.Facts.SourceAuthority||
        proof.Caller!=whole.PointerTail.Method.Target||proof.frame.Instance!=proof.Caller||
        proof.storeAppend!=plan.provider.origin||proof.stats!=plan.stats.origin||proof.statsGuard!=plan.statsGuard||
        proof.appender!=plan.appender||proof.keyAppender!=plan.keyAppender||proof.keyReader!=plan.keyReader||proof.store!=plan.store||
        !typedIROwnedArchivedCombinedIRScope(p,b,source){return fail("same exact actual original generated caller, pointed record and conditional receiver/CFG")}
    q:=b.Graph;cut:=q.archiveCutObservation
    if cut==nil||q.selectedSourceProgram!=source||q.expanded!=len(q.instances)||cut.combinedStartup==nil||
        cut.combinedStartup.projected==nil||cut.combinedStartup.projected.Get==nil||
        cut.combinedStartup.projected.Get.GetAppend!=plan.getAppend{return fail("actual selected explicit pointer successor graph")}
    f:=proof.frame
    inst:=q.Instance(proof.Caller)
    if inst==nil||inst.Origin!=plan.generated.origin||inst.Decl!=plan.generated.decl||inst.External||
        cut.seen[inst.ID]!=""||len(q.byOrigin[inst.Origin])!=1||p.Function(b.functions[inst.ID])!=f{
        return fail("actual unique generated original pointer helper frame")
    }
    again,e:=typedIRArchivedProjectedPointerAppendIRFor(source,p,b,f,plan.provider.origin,plan.stats.origin,plan.statsGuard,
        plan.appender,plan.keyAppender,plan.keyReader,plan.store,false)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(again,proof){return fail("same rederived actual conditional pointer source/IR proof")}
    ids:=q.byOrigin[plan.provider.origin]
    if len(ids)!=1{return fail("actual unique independently selected concrete provider boundary")}
    provider:=q.Instance(ids[0])
    if provider==nil||provider.External||provider.Origin!=plan.provider.origin||provider.Decl!=plan.provider.decl||
        cut.seen[provider.ID]!=plan.provider.ID||provider.Signature==nil||provider.Signature.Recv()==nil||
        !types.Identical(provider.Signature.Recv().Type(),types.NewPointer(plan.store))||
        len(q.refs[provider.ID])!=0{return fail("actual distinct concrete appender hand source cut")}
    // The concrete boundary is not the origin of a fictitious Go direct
    // call. Its source role is selected separately; the actual generated
    // instruction retains its checked interface method symbol.
    for _,refs:=range q.refs{for _,ref:=range refs{if ref.Instance==provider.ID{return fail("unexpected direct demand for selected concrete appender boundary")}}}
    stats:=q.Instance(proof.Stats)
    if stats==nil||stats.External||stats.Origin!=plan.stats.origin||stats.Decl!=plan.stats.decl||
        len(q.byOrigin[stats.Origin])!=1||cut.seen[stats.ID]!=""{return fail("actual distinct generated pointer statistics helper")}
    sr,e:=typedIRArchivedProjectedGetAppendStatsIRFor(p,b,p.Function(b.functions[stats.ID]))
    if e!=nil||sr==nil||sr.Declaration!=plan.stats.ID||!sr.TailUnreachable||sr.TailOperationsEmitted{return fail("actual generated pointer stats source/IR return receipt")}
    instrAt:=func(point typedIRArchivedNilAppendGetIRPoint)(IRInstr,bool){
        if point.Block==0||int(point.Block)>=len(f.Blocks)||point.Instruction<0||point.Instruction>=len(f.Blocks[point.Block].Instrs){return IRInstr{},false}
        i:=f.Blocks[point.Block].Instrs[point.Instruction]
        return i,i.Span==point.Span
    }
    pi,ok:=instrAt(proof.ProviderCall)
    if !ok||pi.Op!=IRCallInterface||pi.Instance!=0||pi.Callee!=0||pi.Symbol!=proof.ProviderSymbol||
        pi.Symbol==0||int(pi.Symbol)>=len(p.Symbols)||pi.Receiver!=IRReceiverInterface{return fail("actual independently checked interface call instruction")}
    ifaceFn,ok:=p.Symbols[pi.Symbol].Object.(*types.Func)
    iface,ok2:=types.Unalias(plan.appender.Type()).Underlying().(*types.Interface)
    concrete:=types.NewPointer(plan.store)
    if !ok||!ok2||ifaceFn==nil||!types.Implements(concrete,iface){return fail("actual concrete store implements exact selected appender interface")}
    selected:=types.NewMethodSet(concrete).Lookup(ifaceFn.Pkg(),ifaceFn.Name())
    if selected==nil||len(selected.Index())!=1||selected.Obj()!=plan.provider.origin{return fail("same actual concrete selected dynamic interface implementation identity")}
    si,ok:=instrAt(proof.StatsCall)
    if !ok||si.Op!=IRCall||si.Instance!=stats.ID||si.Symbol!=b.functions[stats.ID]||si.Callee!=0{return fail("actual reached direct pointer statistics call")}
    out:=&typedIRArchivedProjectedPointerAppendActiveCalls{Status:"checked_actual_archived_generated_pointer_append_dynamic_and_inactive_sites_only_no_provider_authority",
        Caller:f.Instance,ConcreteProvider:provider.ID,Stats:stats.ID,InterfaceSymbol:pi.Symbol,ProviderCall:proof.ProviderCall,StatsCall:proof.StatsCall,
        source:source,p:p,bindings:b,plan:plan,whole:whole,proof:proof,providerInstr:pi,statsInstr:si,
        inactive:map[typedIRStaticCallablePosition]IRInstr{},inactiveSource:map[*ast.CallExpr]typedIRArchivedNilAppendGetIRPoint{}}
    bySpan:=map[IRSpan]*ast.CallExpr{}
    ambiguous:=false
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok{return !ambiguous}
        span:=source.SpanNode(call)
        if span.File==0||bySpan[span]!=nil{ambiguous=true;return false}
        bySpan[span]=call;return true
    })
    if ambiguous{return fail("unique actual original source call spans")}
    out.providerSource,out.statsSource=bySpan[proof.ProviderCall.Span],bySpan[proof.StatsCall.Span]
    if out.providerSource==nil||out.statsSource==nil||out.providerSource==out.statsSource{return fail("exact distinct active original source call pointers")}
    unavailable:=map[IRBlockID]bool{}
    for _,id:=range proof.Facts.Infeasible{
        if id==0||int(id)>=len(f.Blocks)||unavailable[id]{return fail("actual distinct conditionally infeasible CFG blocks")}
        unavailable[id]=true
    }
    if unavailable[proof.ProviderCall.Block]||unavailable[proof.StatsCall.Block]{return fail("actual selected provider and statistics call remain feasible")}
    dynamicInactive:=0
    for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
        pos:=typedIRStaticCallablePosition{bb.ID,j}
        if !unavailable[bb.ID]{
            if i.Op==IRCallInterface&&pos!=(typedIRStaticCallablePosition{proof.ProviderCall.Block,proof.ProviderCall.Instruction})||
                i.Op==IRCall&&pos!=(typedIRStaticCallablePosition{proof.StatsCall.Block,proof.StatsCall.Instruction}){return fail("unexpected feasible call")}
            continue
        }
        out.inactive[pos]=i
        if i.Op!=IRCall&&i.Op!=IRCallInterface{continue}
        call:=bySpan[i.Span]
        if call==nil||out.inactiveSource[call].Block!=0{return fail("exact actual original inactive call source")}
        ref,ok:=q.Resolve(f.Instance,call.Fun)
        if !ok||ref.Origin==nil{return fail("actual original inactive callable identity")}
        if i.Op==IRCallInterface{
            if !ref.DynamicInterface||ref.Instance!=0||i.Instance!=0||i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
                p.Symbols[i.Symbol].Object!=q.interfaceMethodOrigin(ref.Origin){return fail("actual original inactive dynamic method call")}
            dynamicInactive++
        }else if ref.Kind!=typedIRDirectFunction||ref.Origin!=plan.stats.origin||ref.Instance!=stats.ID||
            i.Instance!=stats.ID||i.Symbol!=b.functions[stats.ID]||i.Callee!=0{return fail("actual original inactive direct statistics call")}
        point:=typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span}
        out.InactiveCalls=append(out.InactiveCalls,point);out.inactiveSource[call]=point
    }}
    if dynamicInactive!=3{return fail("all and only original three infeasible alternative interface calls")}
    return out,nil
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isProviderCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return x!=nil&&x.proof!=nil&&x.proof.frame==f&&x.ProviderCall.Block==block&&x.ProviderCall.Instruction==index&&reflect.DeepEqual(x.providerInstr,i)
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isStatsCall(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return x!=nil&&x.proof!=nil&&x.proof.frame==f&&x.StatsCall.Block==block&&x.StatsCall.Instruction==index&&reflect.DeepEqual(x.statsInstr,i)
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isInactiveInstruction(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    if x==nil||x.proof==nil||x.proof.frame!=f{return false}
    actual,ok:=x.inactive[typedIRStaticCallablePosition{block,index}]
    return ok&&reflect.DeepEqual(actual,i)
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isInactiveSourceCall(inst *typedIRInstance,call *ast.CallExpr)bool{
    if x==nil||x.proof==nil||inst==nil||call==nil||x.bindings.Graph.Instance(x.Caller)!=inst{return false}
    point,ok:=x.inactiveSource[call]
    return ok&&point.Span==x.source.SpanNode(call)&&point.Block!=0
}

func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isProviderSourceCall(inst *typedIRInstance,call *ast.CallExpr)bool{
    return x!=nil&&inst!=nil&&call!=nil&&x.bindings.Graph.Instance(x.Caller)==inst&&
        call==x.providerSource&&x.source.SpanNode(call)==x.ProviderCall.Span
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isStatsSourceCall(inst *typedIRInstance,call *ast.CallExpr)bool{
    return x!=nil&&inst!=nil&&call!=nil&&x.bindings.Graph.Instance(x.Caller)==inst&&
        call==x.statsSource&&x.source.SpanNode(call)==x.StatsCall.Span
}
func(x *typedIRArchivedProjectedPointerAppendActiveCalls)isInactiveSourceCallable(inst *typedIRInstance,expr ast.Expr)bool{
    if x==nil||inst==nil||expr==nil||x.bindings.Graph.Instance(x.Caller)!=inst{return false}
    for call,point:=range x.inactiveSource{
        if ast.Unparen(call.Fun)==ast.Unparen(expr)&&point.Span==x.source.SpanNode(call){return true}
    }
    return false
}
