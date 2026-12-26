package compiler

// Candidate-only actual canonical stock errors.New/Is source and IR
// binding for one combined original generated/startup registry. Existing
// stock source constructor proof gives a fresh errorString identity;
// it does not initialize any opaque stock package or admit any other
// stock operation. No normal emitter or native startup hook is set.
import (
 "fmt"
 "go/ast"
 "go/types"
)

type typedIROwnedArchivedCombinedErrorCall struct{
 Caller IRInstanceID `json:"caller"`
 Callee IRInstanceID `json:"callee"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Span IRSpan `json:"source"`
 Operation string `json:"operation"`
}
type typedIROwnedArchivedCombinedErrorPlan struct{
 Status string `json:"status"`
 Calls []typedIROwnedArchivedCombinedErrorCall `json:"actual_error_calls"`
 InterfaceSites int `json:"actual_canonical_error_interface_sites"`
 source *IRProgram
 program *IRProgram
 bindings *typedIRInstanceBindings
 planner *typedIRInterfacePlanner
 stock *preparedTypedIRStock
 constructor *typedIRStockTextErrorConstructor
 dependency *typedIRStockDependencyGraph
}

func typedIROwnedArchivedCombinedErrorCalls(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport,boolPlan *typedIROwnedStartupBoolIRPlan,projections ...*typedIRArchivedProjectedHasActiveCalls)(*typedIROwnedArchivedCombinedErrorPlan,error){
 return typedIROwnedArchivedCombinedErrorCallsCore(source,dynamic,boolPlan,nil,projections...)
}
func typedIROwnedArchivedCombinedErrorCallsWithGet(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport,boolPlan *typedIROwnedStartupBoolIRPlan,has *typedIRArchivedProjectedHasActiveCalls,get *typedIRArchivedProjectedGetActiveCalls)(*typedIROwnedArchivedCombinedErrorPlan,error){
 return typedIROwnedArchivedCombinedErrorCallsCore(source,dynamic,boolPlan,get,has)
}
func typedIROwnedArchivedCombinedErrorCallsCore(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport,boolPlan *typedIROwnedStartupBoolIRPlan,get *typedIRArchivedProjectedGetActiveCalls,projections ...*typedIRArchivedProjectedHasActiveCalls)(*typedIROwnedArchivedCombinedErrorPlan,error){
 fail:=func(detail string)(*typedIROwnedArchivedCombinedErrorPlan,error){return nil,fmt.Errorf("unproved actual combined canonical error operation source/IR: %s",detail)}
 if source==nil||source.StockProfile==nil||dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||
 dynamic.IR==nil||dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||dynamic.planner==nil||
 typedIROwnedArchivedCombinedIRPlanner(dynamic.IR.scratch,dynamic.IR.bindings,source)!=dynamic.planner{return fail("same actual combined provisional graph/IR planner")}
 p,b,q:=dynamic.IR.scratch,dynamic.IR.bindings,dynamic.planner
 if p.StockProfile!=nil||q.stock!=nil||boolPlan!=nil&&(boolPlan.source!=source||boolPlan.program!=p||boolPlan.bindings!=b){return fail("fresh private stock operation scope and exact selected bool plan")}
 var projected *typedIRArchivedProjectedHasActiveCalls
 if len(projections)>1{return fail("one projected active call scope")};if len(projections)==1{projected=projections[0]}
 candidate:=b.Graph.archiveCutObservation.combinedStartup
 if candidate.projected!=nil{if projected==nil||projected.source!=source||projected.program!=p||projected.bindings!=b||projected.guard!=dynamic.ProjectedGuardIR||projected.projected!=dynamic.ProjectedFieldIR{return fail("exact projected checked external call scope")}
  if candidate.projected.Get!=nil{if get==nil||!get.coexistsWith(projected)||get.guard!=dynamic.ProjectedGetGuardIR||get.child!=dynamic.ProjectedGetChildIR{return fail("exact additional projected bytes external call scope")}}else if get!=nil{return fail("unexpected projected bytes call scope")}
 }else if projected!=nil||get!=nil{return fail("unexpected projected call scope")}
 pointerActive:=candidate.pointerAppendActive
 pointerSites:=map[IRSpan]typedIROwnedV12EntryOpaqueInterfaceSite{}
 if pointerActive!=nil{
  if candidate.pointerAppendIR!=dynamic.ProjectedPointerAppendIR||pointerActive.proof!=candidate.pointerAppendIR||pointerActive.source!=source||pointerActive.p!=p||pointerActive.bindings!=b||len(dynamic.ProjectedPointerInterfaceSites)!=4{return fail("exact separate original conditional pointer interface source scope")}
  for _,site:=range dynamic.ProjectedPointerInterfaceSites{if site.Source.File==0||pointerSites[site.Source].Source.File!=0||site.Caller!=pointerActive.Caller{return fail("distinct actual checked pointer interface source sites")};pointerSites[site.Source]=site}
 }else if len(dynamic.ProjectedPointerInterfaceSites)!=0{return fail("unexpected original conditional pointer interface sites")}
 p.StockProfile=source.StockProfile
 s:=&preparedTypedIRStock{program:p,owner:q,bindings:b,profile:p.StockProfile}
 out:=&typedIROwnedArchivedCombinedErrorPlan{Status:"checked_actual_combined_error_operations_source_only_no_startup_authority",source:source,program:p,bindings:b,planner:q,stock:s}
 roots,err:=prepareTypedIRStockDependencyGraph(q,p.StockProfile,typedIRStockErrorsSourceSpec());if err!=nil{return nil,err}
 owner:=roots.owners["errors"];src,err:=checkTypedIRStockStartupSource(roots,owner);if err!=nil{return nil,err}
 ctor,err:=proveTypedIRStockTextErrorConstructor(q,src);if err!=nil{return nil,err}
 out.constructor=ctor;out.dependency=roots
 errorsSeen:=map[IRSpan]bool{}
 for _,site:=range dynamic.OpaqueErrorInterfaceSites{
  if errorsSeen[site.Source]||site.Status!="actual_builtin_error_interface_unresolved_concrete_and_provider"{return fail("actual exact canonical error interface source census")}
  errorsSeen[site.Source]=true
 }
 boolSites:=map[*IRFunction]map[IRBlockID]map[int]bool{}
 if boolPlan!=nil{for _,site:=range boolPlan.sites{
  if boolSites[site.frame]==nil{boolSites[site.frame]=map[IRBlockID]map[int]bool{}}
  r:=site.receipt;if boolSites[site.frame][r.Block]==nil{boolSites[site.frame][r.Block]=map[int]bool{}}
  if boolSites[site.frame][r.Block][r.Instruction]{return fail("duplicate checked startup bool IR site")}
  boolSites[site.frame][r.Block][r.Instruction]=true
 }}
 newCount,isCount:=0,0
 for _,f:=range p.Functions{
  if f==nil||f.Instance==0{return fail("actual combined source frame")}
  if b.Graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  calls:=map[IRSpan]*ast.CallExpr{}
  inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.Package==nil||inst.Package.Info==nil{return fail("actual combined checked source owner")}
  nodes:=[]ast.Node{}
  if f.InitOwner{
   for ordinal,root:=range inst.Package.Info.InitOrder{keep,e:=b.Graph.archiveCutObservation.checkedProjectedInitializer(inst.Package,ordinal,root);if e!=nil{return nil,e};if keep{nodes=append(nodes,root.Rhs)}}
  }else{nodes=append(nodes,f.Body)}
  duplicate:=false
  for _,node:=range nodes{ast.Inspect(node,func(n ast.Node)bool{
   if n==nil{return false}
   if lit,ok:=n.(*ast.FuncLit);ok&&lit.Body!=f.Body{return false}
   if call,ok:=n.(*ast.CallExpr);ok{span:=source.SpanNode(call);if span.File==0||span.End<=span.Start||calls[span]!=nil{duplicate=true}else{calls[span]=call}}
   return true
  })}
  if duplicate{return fail("actual unique physical source call spans")}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRCallInterface{
    if site,ok:=pointerSites[i.Span];ok{
     if pointerActive==nil||site.Caller!=f.Instance||site.Block!=block.ID||site.Index!=j{return fail("same actual conditional original pointer interface site")}
     call:=calls[i.Span];if call==nil{return fail("same actual conditional pointer interface physical source call")}
     if pointerActive.isProviderCall(f,block.ID,j,i)&&pointerActive.isProviderSourceCall(inst,call){if site.Status!="actual_conditional_selected_concrete_interface_provider_no_execution_authority"{return fail("actual selected concrete provider status")}}else if pointerActive.isInactiveInstruction(f,block.ID,j,i)&&pointerActive.isInactiveSourceCall(inst,call){if site.Status!="actual_conditional_infeasible_interface_call_no_provider_authority"{return fail("actual conditionally infeasible interface status")}}else{return fail("same actual conditional provider or infeasible interface call")}
     delete(pointerSites,i.Span);continue
    }
    if errorsSeen[i.Span]{
     if len(i.Inputs)!=1||len(i.Results)!=1{return fail("actual error.Error operands")}
     recv,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil{return nil,e}
     method,e:=irInterfaceMethodObject(p,i.Symbol);if e!=nil{return nil,e}
     if !typedIROwnedV12CanonicalErrorInterfaceMethod(recv,method){return fail("canonical builtin error method identity")}
     inv,e:=q.MethodFor(recv,method);if e!=nil{return nil,e}
     if inv==nil||inv.Method!=ctor.method{return fail("same source-authenticated fresh error constructor method key")}
     q.demanded[inv.Method]=true;delete(errorsSeen,i.Span);out.InterfaceSites++;continue
    }
    found:=0;for _,site:=range dynamic.Sites{if site.function==f&&site.Block==block.ID&&site.Index==j&&site.Span==i.Span{found++}}
    if found!=1{return fail("different actual selected concrete resource interface call")};continue
   }
   if i.Symbol==0{continue}
   if int(i.Symbol)>=len(p.Symbols){return fail("actual call symbol")}
   if !p.Symbols[i.Symbol].External{continue}
   if boolSites[f][block.ID][j]{continue}
   if projected!=nil&&projected.isExternalSite(f,block.ID,j,i){continue}
   if get!=nil&&get.isExternalSite(f,block.ID,j,i){continue}
   fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
   if !ok||fn==nil||fn.Pkg()!=owner||fn.Origin()!=fn||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||
    i.Instance==0||len(i.Places)!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||len(i.SelectCases)!=0||i.Type==0||int(i.Type)>=len(p.Types){
    return fail(fmt.Sprintf("unsupported actual external operation source %v",i.Span))
   }
   call:=calls[i.Span];if call==nil{return fail("actual physical external call source")}
   ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
   if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=fn||ref.Instance!=i.Instance||ref.DynamicInterface||ref.Signature==nil{return fail("exact actual direct checked stock source call")}
   expected,_:=fn.Type().(*types.Signature)
   if expected==nil||!typedIRStockBoundSignatureMatches(expected,ref.Signature)||!typedIRStockBoundSignatureMatches(expected,typedIRStockCallableSignature(p.Types[i.Type].Go)){return fail("exact actual bound checked error ABI")}
   if e:=s.checkExternalInstance(i);e!=nil{return nil,e}
   if e:=q.recordStandardUse(f.Package,i.Symbol);e!=nil{return nil,e}
   operation,e:=q.standardInterfaceCall(i.Symbol);if e!=nil{return nil,e}
   if operation==nil||len(i.Inputs)!=expected.Params().Len()||len(i.Results)!=expected.Results().Len(){return fail("actual canonical operation result and argument count")}
   for k,id:=range i.Inputs{t,e:=irInterfaceValueType(p,f,id);if e!=nil{return nil,e};if !types.Identical(t,expected.Params().At(k).Type()){return fail("actual canonical input carrier")}}
   for k,id:=range i.Results{t,e:=irInterfaceValueType(p,f,id);if e!=nil{return nil,e};if !types.Identical(t,expected.Results().At(k).Type()){return fail("actual canonical output carrier")}}
   switch operation.kind{
   case typedIRStdErrorNew:
    if fn!=ctor.exportedNew||operation.errorMethod!=ctor.method{return fail("same actual checked fresh errorString constructor")}
    q.demanded[ctor.method]=true;newCount++
   case typedIRStdErrorIs:
    if !typedIRErrorWrappingCandidate(p,i.Symbol){return fail("actual canonical errors.Is source operation")}
    q.demandStandardMethods(operation);isCount++
   default:return fail("unsupported actual external stock operation")
   }
   out.Calls=append(out.Calls,typedIROwnedArchivedCombinedErrorCall{f.Instance,i.Instance,block.ID,j,i.Span,fn.Name()})
  }}
 }
 if newCount==0||isCount==0||len(errorsSeen)!=0||len(pointerSites)!=0{return fail("actual complete original constructor/identity/observer operation census")}
 s.errorWrapping,err=prepareTypedIRErrorWrapping(s);if err!=nil{return nil,err}
 if s.errorWrapping==nil||len(s.errorWrapping.sites)!=isCount{return fail("actual errors.Is operation source inventory")}
 if err:=roots.revalidateSource();err!=nil{return nil,err}
 // q.stock deliberately remains unset. This held candidate can only
 // be installed by the future final proof joining every actual startup
 // root, all dependent stock actions and actual combined provider effects.
 return out,nil
}
