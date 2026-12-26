package compiler

// Nonemitting observation of the real ordinary instance graph under
// an exact source/ABI-checked proposed hand cut. All source startup
// roots remain in the actual graph. A partial graph may be reported
// only as partial; it is never installed as an emitter or provider plan.
import(
 "fmt"
 "errors"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11GraphObservation struct{
 combinedStartup *typedIROwnedArchivedCombinedStartupCandidate // separate provisional source+IR combined scope, no execution
 program *IRProgram
 entryOnly bool // separately labeled diagnostic, cannot replace all-startup observation
 dynamicRoots *typedIROwnedV12EntryDynamicRoots // separately checked provisional concrete method demand; no emitter
 deferredStartup *typedIRArchivedOwnedDeferredGraphObservation // separate projected source-only registration demand; no IR
 retainedStartup *typedIROwnedArchivedRetainedStartupSelection // private nonemitting original root projection only
 startup *typedIRArchivedOwnedStartupAdapterPlan // verified source supplement, graph observation only
 registration *typedIRArchivedOwnedCallableRegistrationPlan // exact source-only unresolved opaque registration
 registrationUses map[*types.Func]string
 registrationPending map[*types.Func]bool
 registrationSeen map[IRInstanceID]string
 startupUses map[*types.Func]string
 startupPending map[*types.Func]bool
 startupSeen map[IRInstanceID]string
 rows map[*types.Func]typedIRDiagnosticDeclaration
 seen map[IRInstanceID]string
}
type typedIROwnedV11ObservedInstance struct{
 Instance IRInstanceID `json:"instance"`
 Package string `json:"package"`
 Function string `json:"function,omitempty"`
 Declaration string `json:"declaration,omitempty"`
 DeclarationCustodyRefusal string `json:"declaration_custody_refusal,omitempty"`
 Status string `json:"status"`
 CheckedCallableReferences int `json:"checked_callable_references"`
}
type typedIROwnedV11GraphReport struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 RootScope string `json:"root_scope"`
 StartupRootsQueued bool `json:"startup_roots_queued"`
 SelectedStartupRoots int `json:"selected_original_startup_roots,omitempty"`
 ActualMain string `json:"actual_main"`
 StartupPackages int `json:"checked_startup_packages"`
 VariableInitializers int `json:"checked_variable_initializers"`
 ExplicitInit int `json:"checked_explicit_init_functions"`
 ProposedHandCut []string `json:"proposed_hand_cut"`
 GeneratedSelected []string `json:"selected_original_generated"`
 StartupAdaptersObserved []string `json:"startup_adapters_observed"`
 StartupAdapterSourceOperandsObserved []string `json:"startup_adapter_source_operands_observed"`
 StartupAdaptersInterned []string `json:"startup_adapters_interned"`
 StartupAdaptersSelected int `json:"startup_adapters_selected"`
 StartupAdapterPendingCount int `json:"startup_adapter_pending_count"`
 StartupAdapterObservationsComplete bool `json:"startup_adapter_observations_complete"`
 OpaqueCallableRegistrationsSelected int `json:"opaque_callable_registrations_selected"`
 OpaqueCallableRegistrationOperands []string `json:"opaque_callable_registration_operands_observed"`
 OpaqueCallableRegistrationsInterned []string `json:"opaque_callable_registrations_interned"`
 OpaqueCallableRegistrationsObserved []string `json:"opaque_callable_registrations_observed"`
 OpaqueCallableRegistrationPending int `json:"opaque_callable_registration_pending"`
 OpaqueCallableRegistrationObservationsComplete bool `json:"opaque_callable_registration_observations_complete"`
 Instances []typedIROwnedV11ObservedInstance `json:"observed_instances"`
 Expanded int `json:"expanded_instances"`
 Failure string `json:"failure,omitempty"`
 FailureSource *IRSpan `json:"failure_source,omitempty"`
 FailureFile string `json:"failure_file,omitempty"`
 FailureGoSHA256 string `json:"failure_go_sha256,omitempty"`
 FailureLine int `json:"failure_line,omitempty"`
 FailureColumn int `json:"failure_column,omitempty"`
 ProjectedDeferredStartup *typedIRArchivedOwnedProjectedDeferredStartupReport `json:"projected_deferred_startup,omitempty"`
 graph *typedIRInstanceGraph // source observation only; never installed in ordinary compiler
}

func(c *typedIROwnedV11GraphObservation) observe(q *typedIRInstanceGraph,x *typedIRInstance)(bool,error){
 fail:=func()(bool,error){return false,fmt.Errorf("different actual nonemitting archived hand-cut instance")}
 if c==nil||q==nil||q.archiveCutObservation!=c||q.selectedSourceProgram!=c.program||q.manualPlan!=nil||x==nil{return fail()}
 if x.Origin==nil{return false,nil}
 if c.registration!=nil&&!c.entryOnly{
  if id,selected:=c.registration.matchOrigin(x.Origin);selected{
   actual,ok:=q.decls[x.Origin]
   if !ok||x.Origin.Origin()!=x.Origin||x.Decl!=actual.decl||x.Package!=actual.p||x.Decl==nil||x.Decl.Body!=nil||
    !x.External||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0||x.Signature==nil||
    !types.Identical(x.Signature,x.Origin.Type())||c.registrationUses[x.Origin]!=id||c.registrationPending[x.Origin]||c.registrationSeen[x.ID]!=""{return fail()}
   c.registrationSeen[x.ID]=id
   return true,nil
  }
 }
 if c.startup!=nil&&!c.entryOnly{
  if id,selected:=c.startup.matchOrigin(x.Origin);selected{
   actual,ok:=q.decls[x.Origin]
   if !ok||x.Origin.Origin()!=x.Origin||x.Decl!=actual.decl||x.Package!=actual.p||x.Decl==nil||x.Decl.Body!=nil||
    !x.External||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0||x.Signature==nil||
    !types.Identical(x.Signature,x.Origin.Type())||c.startupUses[x.Origin]!=id||c.startupPending[x.Origin]||c.startupSeen[x.ID]!=""{return fail()}
   c.startupSeen[x.ID]=id
   return true,nil
  }
 }
 row,selected:=c.rows[x.Origin]
 if !selected{return false,nil}
 if c.retainedStartup!=nil&&c.combinedStartup==nil{return false,fmt.Errorf("retained startup projection reached explicitly selected hand source body without startup authority: %s",row.ID)}
 actual,ok:=q.decls[x.Origin]
 if !ok||x.Origin!=row.origin||x.Origin.Origin()!=x.Origin||x.Decl!=row.decl||
 x.Package!=actual.p||x.Decl!=actual.decl||x.Decl==nil||x.Decl.Body==nil||x.External||x.InitOwner||
 x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0||x.Signature==nil||!types.Identical(x.Signature,x.Origin.Type()){
  return fail()
 }
 if c.seen[x.ID]!=""||row.ID==""{return fail()}
 c.seen[x.ID]=row.ID
 return true,nil
}

func typedIROwnedV11ObserveGraph(p *IRProgram,m typedIROwnedV11Manifest,startup *typedIRArchivedOwnedStartupAdapterPlan)(*typedIROwnedV11GraphReport,error){
 return typedIROwnedV11ObserveGraphScope(p,m,false,startup)
}

func typedIROwnedV11ObserveEntryGraph(p *IRProgram,m typedIROwnedV11Manifest)(*typedIROwnedV11GraphReport,error){
 return typedIROwnedV11ObserveGraphScope(p,m,true,nil)
}

func typedIROwnedV11ObserveGraphScope(p *IRProgram,m typedIROwnedV11Manifest,entryOnly bool,startup *typedIRArchivedOwnedStartupAdapterPlan)(*typedIROwnedV11GraphReport,error){
 return typedIROwnedV11ObserveGraphScopeWithDynamicRoots(p,m,entryOnly,startup,nil,nil)
}

func typedIROwnedV11ObserveProjectedDeferredStartupGraph(p *IRProgram,m typedIROwnedV11Manifest,startup *typedIRArchivedOwnedStartupAdapterPlan,registration *typedIRArchivedOwnedCallableRegistrationPlan)(*typedIROwnedV11GraphReport,error){
 plan,err:=typedIRArchivedOwnedDeferredStartupCallables(p)
 if err!=nil{return nil,err}
 return typedIROwnedV11ObserveGraphScopeWithDynamicRoots(p,m,false,startup,nil,registration,plan)
}

func typedIROwnedV11ObserveGraphScopeWithDynamicRoots(p *IRProgram,m typedIROwnedV11Manifest,entryOnly bool,startup *typedIRArchivedOwnedStartupAdapterPlan,selection *typedIROwnedV12EntryDynamicRoots,registration *typedIRArchivedOwnedCallableRegistrationPlan,deferred ...*typedIRArchivedOwnedDeferredCallablePlan)(*typedIROwnedV11GraphReport,error){
 fail:=func(reason string)(*typedIROwnedV11GraphReport,error){return nil,fmt.Errorf("unproved actual archived owned graph observation: %s",reason)}
 if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||
 p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.manualPlan!=nil||
 entryOnly&&startup!=nil||!entryOnly&&(p.ownedV7.archiveStartup!=nil)!=(startup!=nil)||
 startup!=nil&&startup.program!=p||entryOnly&&registration!=nil||
 !entryOnly&&(p.ownedV7.archiveRegistration!=nil)!=(registration!=nil)||registration!=nil&&registration.program!=p{return fail("actual source-only original registry and explicit startup/registration supplements")}
 if len(deferred)>1||len(deferred)==1&&(entryOnly||selection!=nil||deferred[0]==nil||deferred[0].program!=p){return fail("distinct nonemitting whole-startup deferred source-value projection")}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 cut:=&typedIROwnedV11GraphObservation{program:p,entryOnly:entryOnly,startup:startup,registration:registration,registrationUses:map[*types.Func]string{},registrationPending:map[*types.Func]bool{},registrationSeen:map[IRInstanceID]string{},startupUses:map[*types.Func]string{},startupPending:map[*types.Func]bool{},startupSeen:map[IRInstanceID]string{},rows:map[*types.Func]typedIRDiagnosticDeclaration{},seen:map[IRInstanceID]string{}}
 scope:="whole_program_source_graph_all_startup";if entryOnly{scope="entry_only_diagnostic_without_startup_authority"}
 if len(deferred)==1{
  observed,e:=newTypedIRArchivedOwnedDeferredGraphObservation(p,deferred[0]);if e!=nil{return nil,e}
  cut.deferredStartup=observed
  scope="projected_source_demand_all_startup_roots_no_execution_authority"
 }
 if selection!=nil{
  if !entryOnly||startup!=nil||registration!=nil||selection.program!=p||selection.owner!=owner||selection.roster==nil||selection.roster.child!=child||selection.planner==nil||len(selection.roots)!=len(selection.roster.byMethod)||len(selection.roots)==0{return fail("actual provisional entry-only concrete method roots")}
  checkedRoots:=map[*types.Func]bool{}
  for _,fn:=range selection.roster.byMethod{checkedRoots[fn]=true}
  for _,root:=range selection.roots{if root.Func==nil||!checkedRoots[root.Func]||len(root.TypeArgs)!=0{return fail("exact provisional checked concrete method root")};delete(checkedRoots,root.Func)}
  if len(checkedRoots)!=0{return fail("incomplete provisional checked concrete method roots")}
  cut.dynamicRoots=selection
  scope="entry_only_diagnostic_with_explicit_provisional_concrete_method_roots"
 }
 out:=&typedIROwnedV11GraphReport{Schema:"go2rust-owned-archive-instance-graph-observation/v1",Status:"refused",RootScope:scope,StartupRootsQueued:!entryOnly,ProposedHandCut:[]string{},GeneratedSelected:[]string{},StartupAdaptersObserved:[]string{},StartupAdapterSourceOperandsObserved:[]string{},StartupAdaptersInterned:[]string{},OpaqueCallableRegistrationOperands:[]string{},OpaqueCallableRegistrationsInterned:[]string{},OpaqueCallableRegistrationsObserved:[]string{},Instances:[]typedIROwnedV11ObservedInstance{}}
 all:=map[*types.Func]bool{}
 for _,spec:=range m.Adapters{
  now,row,err:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if err!=nil{return nil,err}
  if row==nil||row.origin==nil||all[row.origin]||now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256{return fail("exact distinct selected source operation")}
  all[row.origin]=true
  if spec.Mode=="generated_method"{out.GeneratedSelected=append(out.GeneratedSelected,row.ID);continue}
  cut.rows[row.origin]=*row;out.ProposedHandCut=append(out.ProposedHandCut,row.ID)
 }
 if len(cut.rows)==0||len(out.GeneratedSelected)==0{return fail("explicit hand cut and generated operation roster")}
 sort.Strings(out.ProposedHandCut);sort.Strings(out.GeneratedSelected)
 order:=[]*Package{};seen:=map[*types.Package]bool{}
 var entry *types.Func
 for _,pid:=range p.InitPackages{
  pkg:=p.SourcePackage(pid)
  if pkg==nil||pkg.Type==nil||pkg.Info==nil||seen[pkg.Type]{return fail("exact actual projected source startup package order")}
  seen[pkg.Type]=true;order=append(order,pkg)
  out.StartupPackages++;out.VariableInitializers+=len(pkg.Info.InitOrder)
  for _,f:=range pkg.Files{for _,d:=range f.Decls{if fn,ok:=d.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{out.ExplicitInit++}}}
  if pkg.Name=="main"&&!pkg.DepOnly{
   candidate,_:=pkg.Type.Scope().Lookup("main").(*types.Func)
   if candidate==nil||entry!=nil||candidate.Pkg()!=pkg.Type||candidate.Origin()!=candidate{return fail("unique actual main source root")}
   entry=candidate
  }
 }
 if entry==nil||len(order)!=len(p.Packages)-1{return fail("complete actual source startup/main graph roots")}
 _,file,decl,err:=typedIROwnedLifecycleSourceForMainObservation(p,entry);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 out.ActualMain=row.ID
 if startup!=nil{out.StartupAdaptersSelected=len(startup.Receipts)}
 if registration!=nil{out.OpaqueCallableRegistrationsSelected=len(registration.receipts())}
 graphRoots:=[]typedIRRoot{{Func:entry}}
 if selection!=nil{graphRoots=append(graphRoots,selection.roots...)}
 q,graphErr:=buildTypedIRInstanceGraphWithArchiveCutObservation(order,graphRoots,nil,p,cut)
 return typedIROwnedV11FinishGraphObservation(p,cut,q,graphErr,out)
}

func typedIROwnedV11FinishGraphObservation(p *IRProgram,cut *typedIROwnedV11GraphObservation,q *typedIRInstanceGraph,graphErr error,out *typedIROwnedV11GraphReport)(*typedIROwnedV11GraphReport,error){
 fail:=func(reason string)(*typedIROwnedV11GraphReport,error){return nil,fmt.Errorf("unproved actual archived owned graph observation: %s",reason)}
 if p==nil||cut==nil||cut.program!=p||out==nil{return fail("same actual source graph report")}
 startup,registration:=cut.startup,cut.registration
 if cut.deferredStartup!=nil{
  projected,e:=cut.deferredStartup.report(q,graphErr);if e!=nil{return nil,e}
  out.ProjectedDeferredStartup=projected
 }
 out.StartupAdapterPendingCount=len(cut.startupPending)
 out.OpaqueCallableRegistrationPending=len(cut.registrationPending)
 for origin,id:=range cut.registrationUses{
  out.OpaqueCallableRegistrationOperands=append(out.OpaqueCallableRegistrationOperands,id)
  if q!=nil&&!cut.registrationPending[origin]{
   for _,instance:=range q.byOrigin[origin]{x:=q.Instance(instance);if x!=nil&&x.Origin==origin&&x.External&&x.Decl!=nil&&x.Decl.Body==nil{
    out.OpaqueCallableRegistrationsInterned=append(out.OpaqueCallableRegistrationsInterned,id);break
   }}
  }
 }
 sort.Strings(out.OpaqueCallableRegistrationOperands);sort.Strings(out.OpaqueCallableRegistrationsInterned)
 if registration!=nil&&graphErr==nil&&q!=nil{
  out.OpaqueCallableRegistrationObservationsComplete=len(cut.registrationPending)==0&&len(cut.registrationUses)==len(registration.receipts())&&len(cut.registrationSeen)==len(registration.receipts())
 }
 for origin,id:=range cut.startupUses{
  out.StartupAdapterSourceOperandsObserved=append(out.StartupAdapterSourceOperandsObserved,id)
  if q!=nil&&!cut.startupPending[origin]{
   for _,instance:=range q.byOrigin[origin]{
    x:=q.Instance(instance)
    if x!=nil&&x.Origin==origin&&x.External&&x.Decl!=nil&&x.Decl.Body==nil{
     out.StartupAdaptersInterned=append(out.StartupAdaptersInterned,id)
     break
    }
   }
  }
 }
 sort.Strings(out.StartupAdapterSourceOperandsObserved);sort.Strings(out.StartupAdaptersInterned)
 if startup!=nil&&graphErr==nil&&q!=nil{
  out.StartupAdapterObservationsComplete=len(cut.startupPending)==0&&len(cut.startupUses)==len(startup.Receipts)&&len(cut.startupSeen)==len(startup.Receipts)
 }
 if graphErr!=nil{
  out.Failure=graphErr.Error()
  var lower irLowerFailure
  if errors.As(graphErr,&lower){
   span:=lower.span;out.FailureSource=&span;out.FailureLine=lower.source.Line;out.FailureColumn=lower.source.Column
   if span.File!=0&&int(span.File)<len(p.Files){f:=p.Files[span.File];out.FailureFile=f.Path;out.FailureGoSHA256=typedIRManualDigest(f.Source)}
  }
 }else{out.Status="complete_source_graph_observation_not_execution"}
 if q==nil{
  if out.ProjectedDeferredStartup!=nil{out.Status=out.ProjectedDeferredStartup.Status}
  return out,nil
 }
 if cut.deferredStartup==nil{out.graph=q} // projected diagnostic never exports a graph for IR/lowering
 out.Expanded=q.expanded
 if graphErr!=nil{out.Status="partial_source_graph_refused"}else if startup!=nil&&!out.StartupAdapterObservationsComplete{
  out.Status="refused"
  out.Failure="complete actual source graph did not observe every explicitly selected startup adapter exactly once"
 }else if registration!=nil&&!out.OpaqueCallableRegistrationObservationsComplete{
  out.Status="refused"
  out.Failure="complete actual source graph did not observe every explicitly selected opaque callable registration exactly once"
 }
 for j,x:=range q.Instances(){
  if x==nil||x.ID!=IRInstanceID(j+1){return fail("actual ordered observed instance roster")}
  r:=typedIROwnedV11ObservedInstance{Instance:x.ID,Status:"queued_unexpanded",CheckedCallableReferences:len(q.refs[x.ID])}
  if x.Package!=nil&&x.Package.Type!=nil{r.Package=x.Package.Type.Path()}else if x.Origin!=nil&&x.Origin.Pkg()!=nil{r.Package=x.Origin.Pkg().Path()}
  if x.Origin!=nil{r.Function=x.Origin.Name()}
  if x.Decl!=nil{
   var fid IRFileID
   for _,f:=range p.Files[1:]{for _,d:=range f.AST.Decls{if d==x.Decl{fid=f.ID;break}};if fid!=0{break}}
   if fid==0{r.DeclarationCustodyRefusal="actual source declaration file unavailable"}else{
    d,e:=typedIRDiagnosticDeclarationFor(p,fid,x.Decl)
    if e!=nil{r.DeclarationCustodyRefusal=e.Error()}else{r.Declaration=d.ID}
   }
  }
  if j<q.expanded{
   switch{
   case cut.seen[x.ID]!="":r.Status="explicit_hand_body_cut_observed";r.Declaration=cut.seen[x.ID]
   case cut.registrationSeen[x.ID]!="":r.Status="explicit_opaque_callable_registration_source_observation_unresolved";r.Declaration=cut.registrationSeen[x.ID];out.OpaqueCallableRegistrationsObserved=append(out.OpaqueCallableRegistrationsObserved,r.Declaration)
   case cut.startupSeen[x.ID]!="":r.Status="explicit_startup_bodyless_source_observation";r.Declaration=cut.startupSeen[x.ID];out.StartupAdaptersObserved=append(out.StartupAdaptersObserved,r.Declaration)
   case x.External:r.Status="opaque_external_unprobed"
   case x.InitOwner:r.Status="actual_startup_references_expanded"
   default:
    if r.DeclarationCustodyRefusal!=""{r.Status="expanded_frame_source_identity_unprobed"}else{r.Status="actual_source_references_expanded"}
   }
  }else if j==q.expanded&&graphErr!=nil{r.Status="partial_failed_frame"}
  if x.External&&j>=q.expanded&&r.Status=="queued_unexpanded"{
   if id:=cut.registrationUses[x.Origin];id!=""&&!cut.registrationPending[x.Origin]{
    r.Status="explicit_opaque_callable_registration_interned_unexpanded_unresolved";r.Declaration=id
   }else if id:=cut.startupUses[x.Origin];id!=""&&!cut.startupPending[x.Origin]{
    r.Status="explicit_startup_bodyless_source_use_interned_unexpanded";r.Declaration=id
   }else{r.Status="opaque_external_unprobed"}
  }
  out.Instances=append(out.Instances,r)
 }
 sort.Strings(out.StartupAdaptersObserved);sort.Strings(out.OpaqueCallableRegistrationsObserved)
 if cut.combinedStartup!=nil&&out.Status=="complete_source_graph_observation_not_execution"{out.Status="complete_combined_source_graph_observation_not_execution"}
 if out.ProjectedDeferredStartup!=nil{
  if out.Failure!=""{out.ProjectedDeferredStartup.Status="partial_projected_worklist_refused_runtime_demand_and_observers_unresolved_no_execution"}
  out.Status=out.ProjectedDeferredStartup.Status
 }
 return out,nil
}

func typedIROwnedLifecycleSourceForMainObservation(p *IRProgram,fn *types.Func)(*Package,IRFileID,*ast.FuncDecl,error){
 fail:=func()(*Package,IRFileID,*ast.FuncDecl,error){return nil,0,nil,fmt.Errorf("different actual observed main declaration")}
 if p==nil||fn==nil||fn.Pkg()==nil||fn.Name()!="main"||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup("main")!=fn{return fail()}
 pkg:=p.SourcePackage(p.packageIDs[fn.Pkg()])
 if pkg==nil||pkg.Info==nil||pkg.Type!=fn.Pkg(){return fail()}
 var decl *ast.FuncDecl;var file IRFileID
 for _,f:=range pkg.Files{for _,node:=range f.Decls{
  d,ok:=node.(*ast.FuncDecl);if !ok||d.Name==nil||pkg.Info.Defs[d.Name]!=fn{continue}
  if decl!=nil||d.Recv!=nil||d.Body==nil{return fail()}
  decl=d;file=p.fileIDs[f]
 }}
 if decl==nil||file==0||int(file)>=len(p.Files){return fail()}
 return pkg,file,decl,nil
}
