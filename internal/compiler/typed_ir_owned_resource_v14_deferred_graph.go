package compiler

// Separate nonemitting source-demand observation. Every actual original
// startup initializer is queued by the ordinary instance graph. Only an
// exact checked stored callable VALUE operand may defer traversing that
// value's body in this projected graph. Other uses/calls are unchanged.
// No terminal/provider/IR/omission authority, and no assertion that a
// scanned call, global use or absent observation is runtime execution.
import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
 "sort"
)

type typedIRArchivedOwnedProjectedSourceSite struct{
 Instance IRInstanceID `json:"instance"`
 Closure IRClosureID `json:"closure,omitempty"`
 Reference *typedIRArchiveDiagnosticSourceReference `json:"reference,omitempty"`
 Call *typedIRArchiveDiagnosticSourceCall `json:"call,omitempty"`
}
type typedIRArchivedOwnedDeferredRegistrationObservation struct{
 Source typedIRArchivedOwnedDeferredCallableReceipt `json:"source_registration"`
 RegistrationOperandObserved bool `json:"registration_operand_observed"`
 InitOwnerInstance IRInstanceID `json:"init_owner_instance,omitempty"`
 TargetInstancesRootedByOtherSourceReferences []IRInstanceID `json:"target_instances_rooted_by_other_source_references"`
 ScannedGlobalReferences []typedIRArchivedOwnedProjectedSourceSite `json:"scanned_global_source_references"`
 ScannedDirectTargetCalls []typedIRArchivedOwnedProjectedSourceSite `json:"scanned_direct_target_source_calls"`
 Status string `json:"status"`
}
type typedIRArchivedOwnedProjectedDeferredStartupReport struct{
 Schema string `json:"schema"`
 Scope string `json:"scope"`
 Status string `json:"status"`
 AllOriginalSourceStartupRootsRetained bool `json:"all_original_source_startup_roots_retained"`
 SourceRegistrationsSelected int `json:"source_registrations_selected"`
 SourceRegistrationOperandsObserved int `json:"source_registration_operands_observed"`
 ScannedUnresolvedCallableSites []typedIRArchivedOwnedProjectedSourceSite `json:"scanned_unresolved_callable_source_sites"`
 ScannedSourceSiteCount int `json:"scanned_source_site_count"`
 SourceSiteRosterTruncated bool `json:"source_site_roster_truncated"`
 Registrations []typedIRArchivedOwnedDeferredRegistrationObservation `json:"registrations"`
}
type typedIRArchivedOwnedDeferredGraphObservation struct{
 program *IRProgram
 plan *typedIRArchivedOwnedDeferredCallablePlan
 q *typedIRInstanceGraph
 selected map[string]typedIRArchivedOwnedDeferredCallableBinding
 observed map[string]IRInstanceID
 globals map[*types.Var]map[string]typedIRArchiveDiagnosticSourceReference
 targets map[*types.Func]string
 calls map[string]typedIRArchiveDiagnosticSourceCall
 globalSeen map[string][]typedIRArchivedOwnedProjectedSourceSite
 directSeen map[string][]typedIRArchivedOwnedProjectedSourceSite
 unresolved []typedIRArchivedOwnedProjectedSourceSite
 seenSites map[string]bool
 fileHashes map[IRFileID]string
 siteCount int
 truncated bool
}
func typedIRArchivedOwnedDeferredRegistrationKey(row typedIRArchivedOwnedDeferredCallableReceipt)string{
 return fmt.Sprintf("%s:%s:%d:%d:%s",row.Root.Owner,row.Root.GoFile,row.OperandStart,row.OperandEnd,row.Kind)
}
func newTypedIRArchivedOwnedDeferredGraphObservation(p *IRProgram,plan *typedIRArchivedOwnedDeferredCallablePlan)(*typedIRArchivedOwnedDeferredGraphObservation,error){
 fail:=func()(*typedIRArchivedOwnedDeferredGraphObservation,error){return nil,fmt.Errorf("different exact projected deferred startup source registry")}
 if p==nil||plan==nil||plan.program!=p||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||
 p.archiveSource.graph.ownedSource==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||
 p.manualPlan!=nil{return fail()}
 a:=p.archiveSource.graph.ownedSource
 if a.compiler!=p.Compiler||a.report==nil||!a.report.Complete||a.report.SourceCalls==nil||!a.report.SourceCalls.Complete||
 a.report.SourceReferences==nil||!a.report.SourceReferences.Complete{return fail()}
 out:=&typedIRArchivedOwnedDeferredGraphObservation{program:p,plan:plan,
 selected:map[string]typedIRArchivedOwnedDeferredCallableBinding{},observed:map[string]IRInstanceID{},
 globals:map[*types.Var]map[string]typedIRArchiveDiagnosticSourceReference{},targets:map[*types.Func]string{},
 calls:map[string]typedIRArchiveDiagnosticSourceCall{},globalSeen:map[string][]typedIRArchivedOwnedProjectedSourceSite{},
 directSeen:map[string][]typedIRArchivedOwnedProjectedSourceSite{},unresolved:[]typedIRArchivedOwnedProjectedSourceSite{},seenSites:map[string]bool{},fileHashes:map[IRFileID]string{}}
 for _,row:=range a.report.SourceCalls.Sites{
  key:=typedIRArchivedDeferredPhysicalKey(row.GoFile,row.Start,row.End)
  if _,duplicate:=out.calls[key];duplicate{return fail()}
  out.calls[key]=row
 }
 register:=func(b typedIRArchivedOwnedDeferredCallableBinding)bool{
  row:=b.receipt;key:=typedIRArchivedOwnedDeferredRegistrationKey(row)
  if _,duplicate:=out.selected[key];duplicate||b.rootExpression==nil||b.operand.expression==nil{return false}
  pkg:=p.Compiler.pkgs[row.Package]
  if pkg==nil||pkg.Type==nil||pkg.Info==nil||row.Root.Index<0||row.Root.Index>=len(pkg.Info.InitOrder){return false}
  init:=pkg.Info.InitOrder[row.Root.Index]
  if init==nil||init.Rhs!=b.rootExpression||len(init.Lhs)!=1||init.Lhs[0]==nil{return false}
  global:=init.Lhs[0]
  if global.Exported()||typedIRArchiveDiagnosticGlobalID(global)!=row.Global.ID||global.Pkg()!=pkg.Type{return false}
  if out.globals[global]==nil{out.globals[global]=map[string]typedIRArchiveDiagnosticSourceReference{}}
  for _,ref:=range row.RootGlobalReferences{
   if ref.Target!=row.Global.ID||ref.Kind!="global"{return false}
   key:=typedIRArchivedDeferredPhysicalKey(ref.GoFile,ref.Start,ref.End)
   if prior,exists:=out.globals[global][key];exists&&!reflect.DeepEqual(prior,ref){return false}
   out.globals[global][key]=ref
  }
  if len(out.globals[global])!=len(row.RootGlobalReferences){return false}
  if b.operand.origin!=nil{
   if row.Target==nil||!plan.matchFunctionValueInRoot(b.operand.origin,b.operand.ident,b.rootExpression){return false}
   if prior:=out.targets[b.operand.origin];prior!=""&&prior!=row.Target.ID{return false}
   out.targets[b.operand.origin]=row.Target.ID
  }else if b.operand.literal!=nil{
   if row.Target!=nil||!plan.matchClosureInRoot(b.operand.literal,b.rootExpression){return false}
  }else{return false}
  out.selected[key]=b
  return true
 }
 for _,b:=range plan.functions{if !register(b){return fail()}}
 for _,b:=range plan.closures{if !register(b){return fail()}}
 if len(out.selected)!=len(plan.rows){return fail()}
 for _,row:=range plan.rows{b,ok:=out.selected[typedIRArchivedOwnedDeferredRegistrationKey(row)];if !ok||!reflect.DeepEqual(row,b.receipt){return fail()}}
 return out,nil
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) graphContext(q *typedIRInstanceGraph,inst *typedIRInstance)bool{
 if c==nil||q==nil||inst==nil||inst.Package==nil||inst.Package.Info==nil||q.archiveCutObservation==nil||
 q.archiveCutObservation.deferredStartup!=c||q.archiveCutObservation.entryOnly||q.selectedSourceProgram!=c.program||
 q.archiveCutObservation.program!=c.program||q.manualPlan!=nil||q.Instance(inst.ID)!=inst{return false}
 if c.q!=nil&&c.q!=q{return false}
 c.q=q
 return true
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) observeRegistration(q *typedIRInstanceGraph,inst *typedIRInstance,root ast.Node,parent IRClosureID,node ast.Node)(bool,error){
 fail:=func()(bool,error){return false,fmt.Errorf("different actual projected deferred registration operand")}
 if !c.graphContext(q,inst){return fail()}
 if !inst.InitOwner||parent!=0{return false,nil}
 expression,ok:=root.(ast.Expr)
 if !ok{return false,nil}
 var b typedIRArchivedOwnedDeferredCallableBinding
 switch x:=node.(type){
 case *ast.Ident:
  fn,_:=inst.Package.Info.Uses[x].(*types.Func)
  if fn==nil||!c.plan.matchFunctionValueInRoot(fn,x,expression){return false,nil}
  b,ok=c.plan.functions[x]
 case *ast.FuncLit:
  if !c.plan.matchClosureInRoot(x,expression){return false,nil}
  b,ok=c.plan.closures[x]
 default:return false,nil
 }
 if !ok||b.rootExpression!=expression||b.operand.expression!=node{return fail()}
 row:=b.receipt;key:=typedIRArchivedOwnedDeferredRegistrationKey(row)
 actual,selected:=c.selected[key]
 if !selected||actual.operand.expression!=node||actual.rootExpression!=expression||inst.Package.Type==nil||
 inst.Package.Type.Path()!=row.Package||q.Initializer(inst.Package.Type)!=inst.ID||
 row.Root.Index<0||row.Root.Index>=len(inst.Package.Info.InitOrder){return fail()}
 init:=inst.Package.Info.InitOrder[row.Root.Index]
 if init==nil||init.Rhs!=expression||len(init.Lhs)!=1||typedIRArchiveDiagnosticGlobalID(init.Lhs[0])!=row.Global.ID||
 c.observed[key]!=0{return fail()}
 c.observed[key]=inst.ID
 return true,nil
}

func(c *typedIRArchivedOwnedDeferredGraphObservation) sourceSpan(node ast.Node)(string,IRSpan,string,string,bool){
 if node==nil{return "",IRSpan{},"","",false}
 span:=c.program.SpanNode(node)
 if span.File==0||int(span.File)>=len(c.program.Files){return "",span,"","",false}
 f:=c.program.Files[span.File]
 if span.Start<0||span.End<=span.Start||span.End>len(f.Source){return "",span,"","",false}
 goSHA:=c.fileHashes[span.File]
 if goSHA==""{goSHA=typedIRManualDigest(f.Source);c.fileHashes[span.File]=goSHA}
 return f.Path,span,goSHA,typedIRManualDigest(f.Source[span.Start:span.End]),true
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) recordSite(inst *typedIRInstance,parent IRClosureID,key string)bool{
 identity:=fmt.Sprintf("%d:%d:%s",inst.ID,parent,key)
 if c.seenSites[identity]{return false}
 c.seenSites[identity]=true
 c.siteCount++
 if c.siteCount>8192{c.truncated=true;return false}
 return true
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) observeGlobalReference(q *typedIRInstanceGraph,inst *typedIRInstance,parent IRClosureID,id *ast.Ident)error{
 if !c.graphContext(q,inst){return fmt.Errorf("different actual projected source global observation")}
 global,ok:=inst.Package.Info.Uses[id].(*types.Var)
 if !ok{return nil}
 refs,selected:=c.globals[global]
 if !selected{return nil}
 file,span,goSHA,digest,ok:=c.sourceSpan(id)
 if !ok{return fmt.Errorf("missing actual projected source global reference extent")}
 key:=typedIRArchivedDeferredPhysicalKey(file,span.Start,span.End)
 row,ok:=refs[key]
 if !ok||row.Kind!="global"||row.Target!=typedIRArchiveDiagnosticGlobalID(global)||row.GoSHA256!=goSHA||row.SHA256!=digest{
  return fmt.Errorf("different actual projected source global reference: %s",typedIRArchiveDiagnosticGlobalID(global))
 }
 if c.recordSite(inst,parent,"global:"+key){
  c.globalSeen[row.Target]=append(c.globalSeen[row.Target],typedIRArchivedOwnedProjectedSourceSite{Instance:inst.ID,Closure:parent,Reference:&row})
 }
 return nil
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) observeCall(q *typedIRInstanceGraph,inst *typedIRInstance,parent IRClosureID,call *ast.CallExpr)error{
 if !c.graphContext(q,inst){return fmt.Errorf("different actual projected source call observation")}
 obj,_,_,kind:=typedIRArchiveDiagnosticCallObject(inst.Package.Info,call.Fun)
 fn,_:=obj.(*types.Func)
 target:=""
 if fn!=nil&&kind=="direct_function"{target=c.targets[fn.Origin()]}
 unresolved:=kind=="dynamic_interface"||kind=="indirect"||kind=="closure"||kind=="unresolved"
 if target==""&&!unresolved{return nil}
 file,span,goSHA,digest,ok:=c.sourceSpan(call)
 if !ok{return fmt.Errorf("missing actual projected source callable site extent")}
 key:=typedIRArchivedDeferredPhysicalKey(file,span.Start,span.End)
 row,ok:=c.calls[key]
 if !ok||row.Kind!=kind||row.GoSHA256!=goSHA||row.SHA256!=digest||target!=""&&row.Target!=target{
  return fmt.Errorf("different actual projected source callable site: %s",key)
 }
 if !c.recordSite(inst,parent,"call:"+key){return nil}
 actual:=typedIRArchivedOwnedProjectedSourceSite{Instance:inst.ID,Closure:parent,Call:&row}
 if target!=""{c.directSeen[target]=append(c.directSeen[target],actual)}else{c.unresolved=append(c.unresolved,actual)}
 return nil
}
func(c *typedIRArchivedOwnedDeferredGraphObservation) report(q *typedIRInstanceGraph,graphErr error)(*typedIRArchivedOwnedProjectedDeferredStartupReport,error){
 if c==nil||c.program==nil||c.plan==nil||c.q!=nil&&c.q!=q{return nil,fmt.Errorf("different actual projected deferred graph receipt")}
 out:=&typedIRArchivedOwnedProjectedDeferredStartupReport{Schema:"go2rust-archived-owned-projected-deferred-startup-source/v1",
 Scope:"separate_nonemitting_source_demand_projection_all_original_startup_roots_retained",
 Status:"projected_worklist_drained_runtime_demand_and_observers_unresolved_no_execution",
 AllOriginalSourceStartupRootsRetained:true,SourceRegistrationsSelected:len(c.selected),
 SourceRegistrationOperandsObserved:len(c.observed),ScannedUnresolvedCallableSites:c.unresolved,
 ScannedSourceSiteCount:c.siteCount,SourceSiteRosterTruncated:c.truncated,
 Registrations:[]typedIRArchivedOwnedDeferredRegistrationObservation{}}
 if graphErr!=nil||q==nil{out.Status="partial_projected_worklist_refused_runtime_demand_and_observers_unresolved_no_execution"}
 for _,row:=range c.plan.rows{
  key:=typedIRArchivedOwnedDeferredRegistrationKey(row)
  b,ok:=c.selected[key];if !ok{return nil,fmt.Errorf("missing selected projected source registration")}
  r:=typedIRArchivedOwnedDeferredRegistrationObservation{Source:row,InitOwnerInstance:c.observed[key],
   TargetInstancesRootedByOtherSourceReferences:[]IRInstanceID{},ScannedGlobalReferences:append([]typedIRArchivedOwnedProjectedSourceSite{},c.globalSeen[row.Global.ID]...),
   ScannedDirectTargetCalls:[]typedIRArchivedOwnedProjectedSourceSite{}}
  r.RegistrationOperandObserved=r.InitOwnerInstance!=0
  if b.operand.origin!=nil&&q!=nil{
   r.TargetInstancesRootedByOtherSourceReferences=append(r.TargetInstancesRootedByOtherSourceReferences,q.byOrigin[b.operand.origin]...)
   if row.Target!=nil{r.ScannedDirectTargetCalls=append(r.ScannedDirectTargetCalls,c.directSeen[row.Target.ID]...)}
  }
  switch{
  case len(r.ScannedDirectTargetCalls)>0:r.Status="actual_projected_direct_source_call_site_scanned_runtime_execution_unproved"
  case len(r.TargetInstancesRootedByOtherSourceReferences)>0:r.Status="actual_projected_other_source_reference_roots_target_runtime_execution_unproved"
  case len(r.ScannedGlobalReferences)>0:r.Status="actual_projected_storage_reference_scanned_callable_observer_unresolved"
  case r.RegistrationOperandObserved:r.Status="registered_source_value_body_deferred_no_runtime_observer_proof"
  default:r.Status="selected_registration_operand_not_yet_observed"
  }
  sort.Slice(r.TargetInstancesRootedByOtherSourceReferences,func(i,j int)bool{return r.TargetInstancesRootedByOtherSourceReferences[i]<r.TargetInstancesRootedByOtherSourceReferences[j]})
  out.Registrations=append(out.Registrations,r)
 }
 return out,nil
}
