package compiler

// Separate positive source/graph/lower receipt for the exact disabled
// StatsInline helper of the newly selected generated GetAppend overlay.
// This is not the ordinary graph optimization, a general archived
// source omission, an import-provider grant or a startup action.
import(
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIRArchivedProjectedGetAppendStatsReturn struct{
    source *IRProgram
    plan *typedIRArchivedProjectedGetAppendPlan
    checked *typedIRCheckedConstantEarlyReturnSource
    row *typedIRDiagnosticDeclaration // exact selected inline or separately promoted pointer statistics role
}
func typedIRArchivedProjectedGetAppendStatsPlan(source *IRProgram,q *typedIRInstanceGraph)*typedIRArchivedProjectedGetAppendPlan{
    if source==nil||q==nil||q.selectedSourceProgram!=source||q.manualPlan!=nil||q.archiveCutObservation==nil{return nil}
    cut:=q.archiveCutObservation;c:=cut.combinedStartup
    if cut.program!=source||c==nil||c.source!=source||c.projected==nil||c.projected.Get==nil{return nil}
    get:=c.projected.Get
    plan:=get.GetAppend
    if plan==nil{return nil}
    if plan.source!=source||plan.SourceAuthority||plan.get!=get||get.source!=source||get.has!=c.projected||
        plan.stats==nil||plan.stats.origin==nil||plan.stats.decl==nil||plan.statsGuard==nil||get.LowerCapacity==nil||
        plan.stats.origin!=get.LowerCapacity.StatsInline.origin||plan.stats.ID!=get.LowerCapacity.StatsInline.ID||
        cut.rows[plan.stats.origin].origin!=nil||plan.effectiveHand[plan.stats.ID].Declaration!=""{return nil}
    return plan
}

// A pointer-statistics role is eligible only for the explicit successor
// attached to this same original generated GetAppend plan. The old inline
// role and its actual original source pins remain unchanged.
func typedIRArchivedProjectedGetAppendStatsRoleFor(source *IRProgram,q *typedIRInstanceGraph,origin *types.Func)(*typedIRArchivedProjectedGetAppendPlan,*typedIRDiagnosticDeclaration){
    plan:=typedIRArchivedProjectedGetAppendStatsPlan(source,q)
    if plan==nil||origin==nil{return nil,nil}
    if plan.stats.origin==origin{return plan,plan.stats}
    pointer:=plan.PointerAppend
    if pointer==nil||pointer.source!=source||pointer.SourceAuthority||pointer.getAppend!=plan||
        pointer.generated!=plan.pointer||pointer.stats==nil||pointer.stats.origin==nil||pointer.stats.decl==nil||
        pointer.statsGuard!=plan.statsGuard||pointer.stats.origin!=origin||
        pointer.stats.origin!=plan.get.LowerCapacity.StatsPointer.origin||pointer.stats.ID!=plan.get.LowerCapacity.StatsPointer.ID||
        q.archiveCutObservation.rows[origin].origin!=nil||pointer.effectiveHand[pointer.stats.ID].Declaration!=""{return nil,nil}
    return plan,pointer.stats
}

// Called during actual selected combined graph expansion, before c.graph
// is sealed to the completed demand collection. Only the exact requested
// original generated statistics declaration is eligible.
func(q *typedIRInstanceGraph) selectProjectedGetAppendStatsReturn(x *typedIRInstance)(*typedIRArchivedProjectedGetAppendStatsReturn,error){
    fail:=func(detail string)(*typedIRArchivedProjectedGetAppendStatsReturn,error){return nil,fmt.Errorf("unproved exact selected archived GetAppend statistics early return: %s",detail)}
    if q==nil||x==nil||q.archiveCutObservation==nil||q.archiveCutObservation.combinedStartup==nil{return nil,nil}
    c:=q.archiveCutObservation.combinedStartup
    if c.projected==nil||c.projected.Get==nil||c.projected.Get.GetAppend==nil{return nil,nil}
    requested:=c.projected.Get.GetAppend
    if requested.stats==nil||requested.stats.origin==nil{return fail("actual requested original stats declaration")}
    if x.Origin!=requested.stats.origin{
        if requested.PointerAppend==nil{return nil,nil}
        if requested.PointerAppend.stats==nil||requested.PointerAppend.stats.origin==nil{return fail("actual requested original pointer stats declaration")}
        if x.Origin!=requested.PointerAppend.stats.origin{return nil,nil}
    }
    source:=q.selectedSourceProgram
    plan,selected:=typedIRArchivedProjectedGetAppendStatsRoleFor(source,q,x.Origin)
    if plan!=requested||selected==nil||x.InitOwner||x.External||x.Manual!=nil||x.LocalResource!=nil||x.Origin==nil||
        x.Origin.Origin()!=x.Origin||len(x.Args)!=0||x.Decl!=selected.decl||x.Decl.Body==nil||
        x.Package==nil||x.Package.Info==nil||x.Signature==nil||x.Signature.Recv()!=nil||
        !types.Identical(x.Signature,x.Origin.Type())||q.Instance(x.ID)!=x||
        q.archiveCutObservation.seen[x.ID]!=""||x.constantEarlyReturn!=nil{return fail("same exact generated checked statistics source instance")}
    owners:=q.byOrigin[x.Origin]
    actual,ok:=q.decls[x.Origin]
    if len(owners)!=1||owners[0]!=x.ID||!ok||actual.p!=x.Package||actual.decl!=x.Decl||
        len(q.refs[x.ID])!=0||len(q.closureIDs[x.ID])!=0||len(q.rangeIDs[x.ID])!=0||len(q.captured[x.ID])!=0{
        return fail("actual unique statistics instance without source callable/capture/range demand")
    }
    span:=source.SpanNode(x.Decl)
    row,e:=typedIRDiagnosticDeclarationFor(source,span.File,x.Decl)
    if e!=nil{return nil,e}
    if row.origin!=selected.origin||row.ID!=selected.ID||row.GoSHA256!=selected.GoSHA256||
        row.DeclarationSHA256!=selected.DeclarationSHA256||row.BodySHA256!=selected.BodySHA256||
        !typedIRArchivedNilAppendCheckStatsDisabled(x.Package,x.Decl,plan.statsGuard){return fail("same exact original disabled stats guard and physical source")}
    checked,e:=typedIRCheckedConstantEarlyReturnSourceFor(x.Package.Info,x.Decl,x.Origin)
    if e!=nil||checked==nil||!checked.matchesCheckedSource(x.Package.Info,x.Decl,x.Origin){return fail("actual checked pure constant true first guard")}
    return &typedIRArchivedProjectedGetAppendStatsReturn{source:source,plan:plan,checked:checked,row:selected},nil
}
func(q *typedIRInstanceGraph) recordProjectedGetAppendStatsReturn(x *typedIRInstance,proof *typedIRArchivedProjectedGetAppendStatsReturn)error{
    if x==nil||x.projectedGetAppendStatsReturn!=nil||proof==nil{return fmt.Errorf("different exact selected statistics source graph proof")}
    again,e:=q.selectProjectedGetAppendStatsReturn(x)
    if e!=nil{return e}
    if !reflect.DeepEqual(again,proof){return fmt.Errorf("different checked selected original statistics source guard demand")}
    x.projectedGetAppendStatsReturn=proof
    return nil
}

// Used by both actual combined source-reference and opaque-call observer
// censuses. Only this exact checked disabled helper has an active guard
// rather than its whole body. All other generated source bodies remain
// intact, and the original inventory independently retains the full tail.
func typedIRArchivedProjectedGetAppendActiveSourceBody(source *IRProgram,q *typedIRInstanceGraph,x *typedIRInstance)(ast.Node,error){
    if x==nil||x.Decl==nil{return nil,fmt.Errorf("missing actual generated source body")}
    if x.projectedGetAppendStatsReturn==nil{
        if plan,row:=typedIRArchivedProjectedGetAppendStatsRoleFor(source,q,x.Origin);plan!=nil&&row!=nil{
            return nil,fmt.Errorf("missing exact requested generated statistics early-return receipt")
        }
        return x.Decl.Body,nil
    }
    if !typedIROwnedArchivedCombinedSourceScope(source,q){return nil,fmt.Errorf("unproved actual complete selected archived statistics source registry")}
    proof:=x.projectedGetAppendStatsReturn
    again,e:=q.selectProjectedGetAppendStatsReturn(x)
    if e!=nil{return nil,e}
    if proof.source!=source||!reflect.DeepEqual(again,proof){return nil,fmt.Errorf("different actual selected original statistics source receipt")}
    return proof.checked.guard,nil
}

func typedIRArchivedProjectedGetAppendStatsReturnForLowering(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(*typedIRCheckedConstantEarlyReturnSource,*typedIRCheckedConstantEarlyReturnIRReceipt,error){
    fail:=func(detail string)(*typedIRCheckedConstantEarlyReturnSource,*typedIRCheckedConstantEarlyReturnIRReceipt,error){
        return nil,nil,fmt.Errorf("unproved actual archived GetAppend statistics lowering: %s",detail)
    }
    if b==nil||b.Graph==nil||f==nil{return nil,nil,nil}
    q:=b.Graph;x:=q.Instance(f.Instance)
    if x==nil{return nil,nil,nil}
    if x.projectedGetAppendStatsReturn==nil{
        if plan,row:=typedIRArchivedProjectedGetAppendStatsRoleFor(q.selectedSourceProgram,q,x.Origin);plan!=nil&&row!=nil{return fail("missing actual selected generated statistics graph receipt")}
        return nil,nil,nil
    }
    proof:=x.projectedGetAppendStatsReturn
    source:=proof.source
    plan,selected:=typedIRArchivedProjectedGetAppendStatsRoleFor(source,q,x.Origin)
    if !typedIROwnedArchivedCombinedIRScope(p,b,source)||proof.plan!=plan||proof.row!=selected||selected==nil||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(f.Results)!=0||f.RangeDeferOwner!=0||f.Decl!=x.Decl||f.Body!=x.Decl.Body||p.SourcePackage(f.Package)!=x.Package||
        b.functions[x.ID]!=f.Symbol||p.Function(f.Symbol)!=f||b.rangeReturnOwners[f]!=nil||
        b.rangeBranchOwners[f]!=nil||b.rangeDeferOwners[f]!=nil||f.Signature==0||int(f.Signature)>=len(p.Types)||
        !types.Identical(p.Types[f.Signature].Go,x.Signature){return fail("same actual complete selected archived source and generated statistics frame")}
    again,e:=q.selectProjectedGetAppendStatsReturn(x)
    if e!=nil{return nil,nil,e}
    if !reflect.DeepEqual(again,proof){return fail("rejoin actual checked original selected disabled statistics source")}
    row:=proof.row
    region:=func(n ast.Node)(typedIRCheckedConstantEarlyReturnSourceSpan,bool){
        var out typedIRCheckedConstantEarlyReturnSourceSpan
        if n==nil{return out,false}
        span:=source.SpanNode(n)
        if span.File==0||int(span.File)>=len(source.Files)||span.File!=f.File||span.Start<0||span.End<=span.Start||span.End>len(source.Files[span.File].Source)||
            p.SpanNode(n)!=span||int(span.File)>=len(p.Files)||typedIRManualDigest(p.Files[span.File].Source)!=row.GoSHA256||
            typedIRManualDigest(source.Files[span.File].Source)!=row.GoSHA256{return out,false}
        return typedIRCheckedConstantEarlyReturnSourceSpan{span,typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])},true
    }
    guard,gok:=region(proof.checked.guard);returned,rok:=region(proof.checked.returned)
    if !gok||!rok||returned.Span.Start<guard.Span.Start||returned.Span.End>guard.Span.End{return fail("actual physical source guard and return")}
    tail:=[]typedIRCheckedConstantEarlyReturnSourceSpan{}
    last:=guard.Span.End
    for _,stmt:=range proof.checked.tail{
        r,ok:=region(stmt);if !ok||r.Span.Start<last{return fail("actual physical ordered unreachable statistics tail")}
        tail=append(tail,r);last=r.Span.End
    }
    receipt:=&typedIRCheckedConstantEarlyReturnIRReceipt{Status:"checked_actual_archived_projected_get_append_stats_source_graph_no_ir_execution_claim",
        Instance:x.ID,Declaration:row.ID,GoFile:row.GoFile,GoSHA256:row.GoSHA256,Guard:guard,Return:returned,UnreachableTail:tail,
        TailNodes:proof.checked.TailNodes,ConstantUses:proof.checked.ConstantUses,TailUnreachable:true}
    return proof.checked,receipt,nil
}
func typedIRArchivedProjectedGetAppendStatsIRFor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(*typedIRCheckedConstantEarlyReturnIRReceipt,error){
    proof,receipt,e:=typedIRArchivedProjectedGetAppendStatsReturnForLowering(p,b,f)
    if e!=nil||proof==nil{return receipt,e}
    if f.Entry!=1||len(f.Blocks)!=2||len(f.Values)!=1||len(f.Places)!=1||len(f.Locals)!=0||
        f.Blocks[1].ID!=f.Entry||len(f.Blocks[1].Instrs)!=0||f.Blocks[1].Term.Kind!=IRReturn||f.Blocks[1].Term.Span!=receipt.Return.Span||
        f.Blocks[1].Term.UseResultSlots||len(f.Blocks[1].Term.Inputs)!=0||len(f.Blocks[1].Term.Targets)!=0{
        return nil,fmt.Errorf("actual archived selected statistics CFG differs from its original explicit return")
    }
    receipt.Status="checked_actual_archived_projected_get_append_stats_source_graph_ir_unreachable_tail"
    return receipt,nil
}
