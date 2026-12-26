package compiler

// A single candidate graph for the original caller, explicit concrete
// child methods and actual selected original initializer roots. This is
// a provisional combined proof scope, NOT an executable disposition.
// All unselected/opaque original roots remain listed unresolved in the
// source disposition plan. No ordinary or private library path changes.
import (
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedArchivedCombinedStartupCandidate struct {
 source *IRProgram
 disposition *typedIROwnedArchivedStartupDispositionPlan
 dynamic *typedIROwnedV12EntryDynamicRoots
 startup *typedIRArchivedOwnedStartupAdapterPlan
 registration *typedIRArchivedOwnedCallableRegistrationPlan
 entry *types.Func
 graph *typedIRInstanceGraph
 program *IRProgram
 bindings *typedIRInstanceBindings
 planner *typedIRInterfacePlanner
 failure string
 report *typedIROwnedV11GraphReport
 projected *typedIRArchivedProjectedMethodsPlan
 projectedGuardIR *typedIRArchivedGuardedOwnerProjectionIR
 projectedResultIR *typedIRArchivedProjectedResultFieldIR
 getGuardIR *typedIRArchivedGuardedOwnerProjectionIR
 getChildIR *typedIRArchivedNilAppendGetIR
 getAppendIR *typedIRArchivedGetAppendProjectedIR
 pointerAppendIR *typedIRArchivedProjectedPointerAppendIR
 pointerAppendActive *typedIRArchivedProjectedPointerAppendActiveCalls
}

func typedIROwnedArchivedCombinedSourceScope(source *IRProgram,q *typedIRInstanceGraph)bool{
 if source==nil||q==nil||q.selectedSourceProgram!=source||q.archiveCutObservation==nil||q.manualPlan!=nil||
 q.expanded!=len(q.instances)||len(q.instances)==0{return false}
 cut:=q.archiveCutObservation;c:=cut.combinedStartup
 if c==nil||c.source!=source||c.graph!=q||c.disposition==nil||c.disposition.program!=source||
 c.disposition.executionReady||c.disposition.ExecutionAuthority||c.disposition.OmissionAuthority||c.disposition.Status!="complete_original_startup_source_disposition_observation_no_execution_or_omission_authority"||c.disposition.selection==nil||cut.retainedStartup!=c.disposition.selection||
 c.disposition.selection.program!=source||cut.entryOnly||cut.deferredStartup!=nil||cut.dynamicRoots!=c.dynamic||
 c.dynamic==nil||c.dynamic.program!=source||c.dynamic.roster==nil||c.dynamic.owner==nil||
 cut.startup!=c.startup||cut.registration!=c.registration||c.entry==nil||c.failure!=""{return false}
 if c.projected!=nil{
  projected:=c.projected
  if projected.promote==nil||projected.target==nil||projected.lower==nil||projected.promote.origin==nil||projected.target.origin==nil||projected.lower.origin==nil{return false}
  row,ok:=cut.rows[projected.lower.origin]
  if source.ownedV7==nil||projected.source!=source||projected.SourceAuthority||projected.input==nil||projected.input.observer.combined!=source.ownedV7.archiveCombined||
   !ok||row.ID!=projected.Lower.Declaration||row.origin!=projected.lower.origin||cut.rows[projected.promote.origin].origin!=nil{
    return false
   }
  declarations:=[]*typedIRDiagnosticDeclaration{projected.promote,projected.target,projected.lower}
  if projected.Get!=nil{
   get:=projected.Get
   if get.has!=projected||get.source!=source||get.SourceAuthority||get.input==nil||get.input.has!=projected.input||get.promote==nil||get.target==nil||get.lower==nil{return false}
   if cut.rows[get.promote.origin].origin!=nil{return false}
   if get.GetAppend==nil{extra,ok:=cut.rows[get.lower.origin];if !ok||extra.ID!=get.Lower.Declaration||extra.origin!=get.lower.origin{return false}}else{
    appendPlan:=get.GetAppend;if appendPlan.get!=get||appendPlan.source!=source||appendPlan.SourceAuthority||appendPlan.generated!=get.lower||appendPlan.lookup==nil||appendPlan.pointer==nil||appendPlan.stats==nil||appendPlan.statsGuard==nil||appendPlan.PriorLower!=get.Lower||cut.rows[get.lower.origin].origin!=nil{return false}
    lookup,ok:=cut.rows[appendPlan.lookup.origin];if !ok||lookup.ID!=appendPlan.Lookup.Declaration||lookup.origin!=appendPlan.lookup.origin||cut.rows[appendPlan.stats.origin].origin!=nil{return false}
    if appendPlan.PointerAppend==nil{pointer,ok:=cut.rows[appendPlan.pointer.origin];if !ok||pointer.ID!=appendPlan.Pointer.Declaration||pointer.origin!=appendPlan.pointer.origin{return false}}else{
     pointer:=appendPlan.PointerAppend;if pointer.getAppend!=appendPlan||pointer.source!=source||pointer.SourceAuthority||pointer.generated!=appendPlan.pointer||pointer.provider==nil||pointer.stats==nil||pointer.statsGuard!=appendPlan.statsGuard||pointer.PriorLower!=appendPlan.Pointer||cut.rows[appendPlan.pointer.origin].origin!=nil||cut.rows[pointer.stats.origin].origin!=nil{return false}
     provider,ok:=cut.rows[pointer.provider.origin];if !ok||provider.ID!=pointer.Provider.Declaration||provider.origin!=pointer.provider.origin{return false}
     declarations=append(declarations,pointer.provider,pointer.stats)
    }
    declarations=append(declarations,appendPlan.lookup,appendPlan.pointer,appendPlan.stats)
   }
   declarations=append(declarations,get.promote,get.target,get.lower)
  }
  for _,d:=range declarations{
   ids:=q.byOrigin[d.origin];if len(ids)!=1{return false}
   inst:=q.Instance(ids[0]);if inst==nil||inst.External||inst.Decl!=d.decl||inst.Origin!=d.origin{return false}
   selectedLower:=d==projected.lower
   if projected.Get!=nil{get:=projected.Get;if get.GetAppend==nil{selectedLower=selectedLower||d==get.lower}else{selectedLower=selectedLower||d==get.GetAppend.lookup;if get.GetAppend.PointerAppend==nil{selectedLower=selectedLower||d==get.GetAppend.pointer}else{selectedLower=selectedLower||d==get.GetAppend.PointerAppend.provider}}}
   if selectedLower{if cut.seen[inst.ID]!=d.ID{return false}}else if cut.seen[inst.ID]!=""{return false}
  }
 }
 // The graph builder has already rejoined every retained source root
 // through C's exact source disposition and pointer selection.
 return true
}
func typedIROwnedArchivedCombinedIRScope(p *IRProgram,b *typedIRInstanceBindings,source *IRProgram)bool{
 if p==nil||b==nil||b.Program!=p||p==source||!typedIROwnedArchivedCombinedSourceScope(source,b.Graph){return false}
 c:=b.Graph.archiveCutObservation.combinedStartup
 return c.program==p&&c.bindings==b&&p.Compiler==source.Compiler&&p.archiveSource==nil&&p.ownedV7==nil&&p.manualPlan==nil&&
 p.archiveStartupPreview==c.disposition.selection&&p.archiveDisposableTerminal!=nil&&p.archiveDisposableTerminal.graph==b.Graph
}
func typedIROwnedArchivedCombinedIRPlanner(p *IRProgram,b *typedIRInstanceBindings,source *IRProgram)*typedIRInterfacePlanner{
 if !typedIROwnedArchivedCombinedIRScope(p,b,source){return nil}
 c:=b.Graph.archiveCutObservation.combinedStartup
 if c.planner==nil||c.planner.program!=p||c.planner.familyBindings!=b{return nil}
 return c.planner
}

func typedIROwnedArchivedBuildCombinedStartupCandidate(p *IRProgram,m typedIROwnedV11Manifest,
 disposition *typedIROwnedArchivedStartupDispositionPlan,dynamic *typedIROwnedV12EntryDynamicRoots,
 startup *typedIRArchivedOwnedStartupAdapterPlan,registration *typedIRArchivedOwnedCallableRegistrationPlan,projections ...*typedIRArchivedProjectedMethodsPlan)(*typedIROwnedArchivedCombinedStartupCandidate,error){
 fail:=func(detail string)(*typedIROwnedArchivedCombinedStartupCandidate,error){return nil,fmt.Errorf("unproved actual combined original caller/startup graph candidate: %s",detail)}
 if p==nil||p.Compiler==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.manualPlan!=nil||
 disposition==nil||disposition.program!=p||disposition.executionReady||disposition.ExecutionAuthority||disposition.OmissionAuthority||disposition.Status!="complete_original_startup_source_disposition_observation_no_execution_or_omission_authority"||disposition.selection==nil||disposition.selection.program!=p||
 disposition.selection.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"||
 dynamic==nil||dynamic.program!=p||dynamic.owner==nil||dynamic.roster==nil||dynamic.roster.child==nil||
 dynamic.planner==nil||dynamic.layout!=nil||len(dynamic.roots)==0||len(dynamic.roots)!=len(dynamic.roster.byMethod)||
 startup!=nil&&startup.program!=p||registration!=nil&&registration.program!=p{return fail("same exact source disposition and provisional concrete root credentials")}
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 if owner!=dynamic.owner||child!=dynamic.roster.child{return fail("same exact checked nominal owner/child")}
 var projection *typedIRArchivedProjectedMethodsPlan
 if len(projections)>1{return fail("distinct explicit original projected method overlay")}
 if len(projections)==1{projection=projections[0];if projection==nil||projection.source!=p||projection.input==nil||
  projection.input.observer.combined!=p.ownedV7.archiveCombined||projection.SourceAuthority||projection.owner!=owner{return fail("same exact original projected source overlay")}}
 candidate:=&typedIROwnedArchivedCombinedStartupCandidate{source:p,disposition:disposition,dynamic:dynamic,startup:startup,registration:registration,projected:projection}
 cut:=&typedIROwnedV11GraphObservation{program:p,retainedStartup:disposition.selection,combinedStartup:candidate,dynamicRoots:dynamic,
 startup:startup,registration:registration,registrationUses:map[*types.Func]string{},registrationPending:map[*types.Func]bool{},registrationSeen:map[IRInstanceID]string{},
 startupUses:map[*types.Func]string{},startupPending:map[*types.Func]bool{},startupSeen:map[IRInstanceID]string{},
 rows:map[*types.Func]typedIRDiagnosticDeclaration{},seen:map[IRInstanceID]string{}}
 out:=&typedIROwnedV11GraphReport{Schema:"go2rust-owned-archive-instance-graph-observation/v1",Status:"refused",RootScope:"combined_source_graph_explicit_selected_original_startup_no_execution_authority",StartupRootsQueued:true,SelectedStartupRoots:len(disposition.selection.Rows),ProposedHandCut:[]string{},GeneratedSelected:[]string{},StartupAdaptersObserved:[]string{},StartupAdapterSourceOperandsObserved:[]string{},StartupAdaptersInterned:[]string{},OpaqueCallableRegistrationOperands:[]string{},OpaqueCallableRegistrationsInterned:[]string{},OpaqueCallableRegistrationsObserved:[]string{},Instances:[]typedIROwnedV11ObservedInstance{}}
 distinct:=map[*types.Func]bool{}
 for _,op:=range m.Adapters{
  actual,row,e:=typedIROwnedV11CheckedOperation(p,owner,child,op);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||distinct[row.origin]||actual.ID!=op.ID||actual.ABISHA256!=op.ABISHA256{return fail("actual original distinct operation/source ABI pin")}
  distinct[row.origin]=true
  if op.Mode!="generated_method"{cut.rows[row.origin]=*row;out.ProposedHandCut=append(out.ProposedHandCut,row.ID)}else{out.GeneratedSelected=append(out.GeneratedSelected,row.ID)}
 }
 if projection!=nil{
  if e:=typedIRArchivedApplyProjectedMethodsGraphCut(p,cut,out,projection);e!=nil{return nil,e}
  out.RootScope="combined_actual_projected_methods_original_startup_no_execution_authority"
  if projection.Get!=nil{if e:=typedIRArchivedApplyProjectedGetGraphCut(p,cut,out,projection);e!=nil{return nil,e};out.RootScope="combined_actual_projected_methods_with_bytes_original_startup_no_execution_authority";if projection.Get.GetAppend!=nil{if e:=typedIRArchivedApplyProjectedGetAppendGraphCut(p,cut,out,projection);e!=nil{return nil,e};out.RootScope="combined_actual_projected_methods_with_generated_get_append_original_startup_no_execution_authority";if projection.Get.GetAppend.PointerAppend!=nil{if e:=typedIRArchivedApplyProjectedPointerAppendGraphCut(p,cut,out,projection);e!=nil{return nil,e};out.RootScope="combined_actual_projected_methods_with_generated_pointer_append_original_startup_no_execution_authority"}}}
 }
 if len(cut.rows)==0||len(distinct)==len(cut.rows){return fail("actual explicit hand cut and original generated operations")}
 sort.Strings(out.ProposedHandCut);sort.Strings(out.GeneratedSelected)
 checked:=map[*types.Func]bool{}
 for _,fn:=range dynamic.roster.byMethod{checked[fn]=true}
 for _,root:=range dynamic.roots{if root.Func==nil||!checked[root.Func]||len(root.TypeArgs)!=0{return fail("actual distinct concrete selected method root")};delete(checked,root.Func)}
 if len(checked)!=0{return fail("full checked concrete method root roster")}
 order:=[]*Package{};packseen:=map[*types.Package]bool{}
 for _,pid:=range p.InitPackages{
  pkg:=p.SourcePackage(pid);if pkg==nil||pkg.Type==nil||pkg.Info==nil||packseen[pkg.Type]{return fail("actual complete source startup order")}
  packseen[pkg.Type]=true;order=append(order,pkg)
  out.StartupPackages++;out.VariableInitializers+=len(pkg.Info.InitOrder)
  for _,file:=range pkg.Files{for _,raw:=range file.Decls{if d,ok:=raw.(*ast.FuncDecl);ok&&d.Recv==nil&&d.Name.Name=="init"{out.ExplicitInit++}}}
  if pkg.Name=="main"&&!pkg.DepOnly{
   f,_:=pkg.Type.Scope().Lookup("main").(*types.Func)
   if f==nil||candidate.entry!=nil||f.Pkg()!=pkg.Type||f.Origin()!=f{return fail("unique actual source entry")}
   candidate.entry=f
  }
 }
 if candidate.entry==nil||len(order)!=len(p.Packages)-1{return fail("actual original full projected startup and entry source roster")}
 _,fid,decl,e:=typedIROwnedLifecycleSourceForMainObservation(p,candidate.entry);if e!=nil{return nil,e}
 main,e:=typedIRDiagnosticDeclarationFor(p,fid,decl);if e!=nil{return nil,e};out.ActualMain=main.ID
 if startup!=nil{out.StartupAdaptersSelected=len(startup.Receipts)}
 if registration!=nil{out.OpaqueCallableRegistrationsSelected=len(registration.receipts())}
 roots:=append([]typedIRRoot{{Func:candidate.entry}},dynamic.roots...)
 if projection!=nil&&projection.Get!=nil&&projection.Get.GetAppend!=nil&&projection.Get.GetAppend.PointerAppend!=nil{
  // The actual source call is dynamic. This separate exact concrete
  // operation root supplies a source/ABI shell, not a fabricated direct
  // call edge and not general dynamic dispatch or provider authority.
  pointer:=projection.Get.GetAppend.PointerAppend
  if pointer.provider==nil||pointer.provider.origin==nil||cut.rows[pointer.provider.origin].ID!=pointer.Provider.Declaration{return fail("actual explicit checked concrete appender semantic hand root")}
  for _,root:=range roots{if root.Func==pointer.provider.origin{return fail("distinct actual selected concrete appender semantic hand root")}}
  roots=append(roots,typedIRRoot{Func:pointer.provider.origin})
 }
 // This builds ONE actual common graph, never stitches separate IR
 // identities from the earlier private library or root preview.
 q,e:=buildTypedIRInstanceGraphWithArchiveCutObservation(order,roots,nil,p,cut)
 candidate.graph=q
 report,re:=typedIROwnedV11FinishGraphObservation(p,cut,q,e,out);if re!=nil{return nil,re};candidate.report=report
 if e!=nil{candidate.failure=e.Error();return candidate,nil}
 if report.Status!="complete_combined_source_graph_observation_not_execution"{candidate.failure=report.Failure;return candidate,nil}
 if !typedIROwnedArchivedCombinedSourceScope(p,q){candidate.failure="actual combined source graph completeness";return candidate,nil}
 if e:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);e!=nil{candidate.failure=e.Error()}
 return candidate,nil
}

func(cut *typedIROwnedV11GraphObservation) checkedProjectedInitializer(pkg *Package,ordinal int,root *types.Initializer)(bool,error){
 if cut==nil||cut.retainedStartup==nil{return false,fmt.Errorf("missing exact projected original startup root selection")}
 if c:=cut.combinedStartup;c!=nil{
  if c.disposition==nil||c.disposition.selection!=cut.retainedStartup{return false,fmt.Errorf("different exact combined source disposition")}
  return c.disposition.checkedInitializer(pkg,ordinal,root)
 }
 return cut.retainedStartup.checkedInitializer(pkg,ordinal,root)
}
func(cut *typedIROwnedV11GraphObservation) checkedProjectedExplicit(pkg *Package,ordinal int,fn *types.Func,d *ast.FuncDecl)(bool,error){
 if cut==nil||cut.retainedStartup==nil{return false,fmt.Errorf("missing exact projected original startup root selection")}
 if c:=cut.combinedStartup;c!=nil{
  if c.disposition==nil||c.disposition.selection!=cut.retainedStartup{return false,fmt.Errorf("different exact combined source disposition")}
  return c.disposition.checkedExplicit(pkg,ordinal,fn,d)
 }
 return cut.retainedStartup.checkedExplicit(pkg,ordinal,fn,d)
}


// The previous actual entry-only graph is used solely to obtain the
// canonical checked concrete root origins (not its numeric IDs, values,
// symbols or IR). All combined identities are then rebuilt together.
func typedIROwnedArchivedObserveCombinedStartup(p *IRProgram,m typedIROwnedV11Manifest,roster *typedIROwnedV11InterfaceRoster,
 entry *typedIROwnedV11EntryIRReport,disposition *typedIROwnedArchivedStartupDispositionPlan,
 startup *typedIRArchivedOwnedStartupAdapterPlan,registration *typedIRArchivedOwnedCallableRegistrationPlan,projections ...*typedIRArchivedProjectedMethodsPlan)(*typedIROwnedArchivedCombinedStartupCandidate,*typedIROwnedV12EntryDynamicReport,error){
 fail:=func(reason string)(*typedIROwnedArchivedCombinedStartupCandidate,*typedIROwnedV12EntryDynamicReport,error){return nil,nil,fmt.Errorf("unproved actual combined source and IR candidate: %s",reason)}
 if p==nil||roster==nil||entry==nil||entry.scratch==nil||entry.bindings==nil||entry.Status!="complete_entry_cfg_observation_not_execution"||
  entry.bindings.Graph==nil||entry.bindings.Graph.selectedSourceProgram!=p||entry.bindings.Graph.archiveCutObservation==nil||
  !entry.bindings.Graph.archiveCutObservation.entryOnly||entry.bindings.Graph.archiveCutObservation.dynamicRoots!=nil{return fail("actual prior entry graph exclusively for checked dynamic root demand")}
 rootPlanner,_,err:=typedIROwnedV12ProvisionalEntryBox(entry.scratch,roster);if err!=nil{return nil,nil,err}
 roots,err:=rootPlanner.dynamicMethodRoots();if err!=nil{return nil,nil,err}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,nil,err}
 selection:=&typedIROwnedV12EntryDynamicRoots{program:p,roster:roster,owner:owner,planner:rootPlanner,roots:roots}
 c,err:=typedIROwnedArchivedBuildCombinedStartupCandidate(p,m,disposition,selection,startup,registration,projections...)
 if err!=nil{return nil,nil,err}
 if c==nil||c.report==nil{return fail("actual combined source report")}
 if c.failure!=""||!typedIROwnedArchivedCombinedSourceScope(p,c.graph){return c,nil,nil}
 out:=&typedIROwnedV12EntryDynamicReport{Status:"refused",Graph:c.report,Methods:[]typedIROwnedV12EntryDynamicMethod{},
 Sites:[]typedIROwnedV10DynamicSite{},OpaqueErrorInterfaceSites:[]typedIROwnedV12EntryOpaqueInterfaceSite{},HandShells:[]typedIROwnedV12EntryManualShell{}}
 out,err=typedIROwnedV12BindDynamicGraph(p,m,roster,owner,selection,c.report,out)
 if err!=nil{return c,out,err}
 if out==nil||out.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"{
  if out!=nil{c.failure=out.Failure};if c.failure==""{c.failure="actual combined dynamic CFG binding incomplete"}
  return c,out,nil
 }
 return c,out,nil
}
