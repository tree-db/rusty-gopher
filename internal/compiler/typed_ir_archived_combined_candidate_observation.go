package compiler

// Actual explicit combined candidate observation report. No artifact
// output or startup/provider authority. This joins the current
// library-selected source and startup descriptors to one actual
// generated+retained initializer graph, preserving partial failures.
import (
 "fmt"
 "reflect"
 "sort"
)

type typedIROwnedArchivedCombinedObservation struct {
 Schema string `json:"schema"`
 Status string `json:"status"`
 CandidateScope string `json:"candidate_scope"`
 InputSHA256 string `json:"combined_input_sha256"`
 Disposition *typedIROwnedArchivedStartupDispositionPlan `json:"original_startup_disposition"`
 AdditionalMaterialRoots int `json:"additional_source_value_roots,omitempty"`
 SourceEffects *typedIROwnedArchivedRootEffectCandidates `json:"actual_combined_source_root_effect_candidates,omitempty"`
 OpaqueSource *typedIROwnedArchivedStockLocalSourceCensus `json:"actual_original_opaque_stock_local_source_candidates,omitempty"`
 Graph *typedIROwnedV11GraphReport `json:"actual_combined_graph,omitempty"`
 Dynamic *typedIROwnedV12EntryDynamicReport `json:"actual_combined_dynamic_ir,omitempty"`
 Globals *typedIROwnedArchivedCombinedGlobalObservation `json:"actual_combined_globals,omitempty"`
 Observers *typedIROwnedArchivedCombinedObserverCensus `json:"actual_combined_direct_observers,omitempty"`
 BoolStartup []typedIROwnedStartupBoolIRReceipt `json:"actual_startup_bool_call_store_observations,omitempty"`
 Errors *typedIROwnedArchivedCombinedErrorPlan `json:"actual_canonical_error_operation_observations,omitempty"`
 HandOperations []typedIROwnedArchiveLibraryOperation `json:"actual_checked_hand_shell_descriptors,omitempty"`
 ByteInputSource *typedIROwnedV11ByteInputSourceReport `json:"actual_combined_byte_input_source,omitempty"`
 ByteInputIR *typedIROwnedV11ByteInputIRReport `json:"actual_combined_byte_input_ir,omitempty"`
 ObservedBytesIR []*typedIROwnedV11ObservedByteIRReport `json:"actual_combined_observed_bytes_ir,omitempty"`
 ReadonlyIR []typedIROwnedV11ReadonlyConsumerIRObservation `json:"actual_combined_readonly_consumer_ir,omitempty"`
 SingleViewSource *typedIROwnedV11SingleViewSourceReport `json:"actual_combined_single_view_source,omitempty"`
 SingleViewIR []*typedIROwnedArchivedSingleViewIRProof `json:"actual_combined_single_view_ir,omitempty"`
 Lifecycle *typedIROwnedV11LifecycleSourceReport `json:"actual_combined_lifecycle_sources,omitempty"`
 Handles *typedIROwnedV11EntryHandleIRReport `json:"actual_combined_handle_ir,omitempty"`
 ProjectedSource *typedIRArchivedProjectedMethodsPlan `json:"actual_projected_methods_source,omitempty"`
 ProjectedActive *typedIRArchivedProjectedHasActiveCalls `json:"actual_projected_method_active_calls,omitempty"`
 ProjectedGetActive *typedIRArchivedProjectedGetActiveCalls `json:"actual_projected_get_method_active_calls,omitempty"`
 ProjectedGetAppendActive *typedIRArchivedProjectedGetAppendActiveCalls `json:"actual_projected_get_append_active_calls,omitempty"`
 ProjectedPointerAppendActive *typedIRArchivedProjectedPointerAppendActiveCalls `json:"actual_projected_pointer_append_active_calls,omitempty"`
 ProjectedRoots *typedIRArchivedProjectedHasRootPlan `json:"actual_projected_original_error_roots,omitempty"`
 Failure []string `json:"refusals"`
 candidate *typedIROwnedArchivedCombinedStartupCandidate
 boolPlan *typedIROwnedStartupBoolIRPlan // actual source/IR private pointer; never serialized or authority
 sourceRegistration *typedIRArchivedOwnedCallableRegistrationPlan // exact original source-only V13 plan, explicitly not a selected graph target/provider
}

func typedIROwnedArchivedObserveCombinedCandidate(p *IRProgram,input *typedIROwnedArchiveCombinedInputs,
 m typedIROwnedV11Manifest,sourceReport *typedIROwnedV11CutRefusal,startup *typedIRArchivedOwnedStartupAdapterPlan,
 registration *typedIRArchivedOwnedCallableRegistrationPlan,projections ...*typedIRArchivedProjectedMethodsPlan)(*typedIROwnedArchivedCombinedObservation,error){
 fail:=func(detail string)(*typedIROwnedArchivedCombinedObservation,error){return nil,fmt.Errorf("unproved actual explicit combined archive observation: %s",detail)}
 if p==nil||input==nil||input.library==nil||p.ownedV7==nil||p.ownedV7.archiveCombined!=input||
 sourceReport==nil||sourceReport.Source==nil||len(sourceReport.Source.Refusals)!=0||len(sourceReport.SourceProofRefusals)!=0||
 sourceReport.EntryIR==nil||sourceReport.EntryDynamic==nil||sourceReport.InterfaceRoster==nil||sourceReport.Projection==nil||
 startup==nil||registration==nil||registration.program!=p||!reflect.DeepEqual(m,input.library.source){return fail("actual exact current source ABI, root and prior descriptors")}
 if err:=input.recheckOwned(p.ownedV7);err!=nil{return nil,err}
 globals,e:=typedIROwnedArchivedEntryGlobalObservation(p,sourceReport.EntryDynamic);if e!=nil{return nil,e}
 requests,e:=typedIROwnedArchivedStartupObservationRequests(p,globals,startup,nil);if e!=nil{return nil,e}
 selected,e:=typedIROwnedArchivedRetainedStartupSelect(p,requests);if e!=nil{return nil,e}
 disposition,e:=typedIROwnedArchivedStartupDispositionForObservation(p,selected,startup,registration);if e!=nil{return nil,e}
 material:=input.spec.Schema==typedIROwnedArchiveMaterialSchema
 var projection *typedIRArchivedProjectedMethodsPlan
 handDescriptors:=input.library.byID
 if len(projections)>1{return fail("one explicit projected methods request")}
 if len(projections)==1{projection=projections[0];if !material||projection==nil||projection.source!=p||projection.input==nil||projection.input.observer==nil||projection.input.observer.combined!=input||projection.closedSource==nil||projection.missingSource==nil{return fail("actual explicit material projected source plan")};handDescriptors=projection.actualEffectiveHand();if handDescriptors==nil{return fail("actual effective projected hand descriptor roster")}}
 extraCount:=0
 if material{
  // All exact original source-value roots only, selected before the
  // combined graph is built; actual canonical constructor/effect and
  // generated stores must be re-proved on that one same graph.
  extra,e:=typedIROwnedArchivedStartupMaterialRootRequests(p,disposition);if e!=nil{return nil,e};extraCount=len(extra)
  if projection!=nil{for _,root:=range []*typedIRArchivedCheckedSingletonErrorSource{projection.closedSource,projection.missingSource}{row,ok:=selected.allInitializers[root.initializer];if !ok||row.initializer!=root.initializer||row.pkg==nil||row.pkg.Type!=root.owner||row.Request.Ordinal!=root.Ordinal{return fail("actual original projected singleton retained source root")};found:=false;for _,old:=range extra{if old==row.Request{found=true}};if !found{extra=append(extra,row.Request);extraCount++}}}
  if extraCount==0{return fail("no actual additional source-checked material roots")}
  requests,e=typedIROwnedArchivedStartupObservationRequests(p,globals,startup,extra);if e!=nil{return nil,e}
  selected,e=typedIROwnedArchivedRetainedStartupSelect(p,requests);if e!=nil{return nil,e}
  disposition,e=typedIROwnedArchivedStartupDispositionForObservation(p,selected,startup,registration);if e!=nil{return nil,e}
 }
 out:=&typedIROwnedArchivedCombinedObservation{Schema:"go2rust-archived-owned-combined-candidate-observation/v1",Status:"refused",
 CandidateScope:"exact selected original visible/global and source-bound bool startup roots plus actual original caller/child demand; every unselected original effect remains unresolved",
 InputSHA256:typedIRManualDigest(input.raw),Disposition:disposition,AdditionalMaterialRoots:extraCount,Failure:[]string{},sourceRegistration:registration,ProjectedSource:projection}
 if material{out.Schema="go2rust-archived-owned-material-startup-observation/v1";out.CandidateScope="explicit material source-checked scalar/error/finite aggregate roots plus actual visible/global/CPU and caller/child; every unselected original effect unresolved"}
 // Opaque function-value registrations are inventoried in the full
 // disposition; not implicitly selected in this visible+CPU candidate.
 // If the source graph actually demands such a body, it refuses.
 c,d,e:=typedIROwnedArchivedObserveCombinedStartup(p,m,sourceReport.InterfaceRoster,sourceReport.EntryIR,disposition,startup,nil,projections...)
 if e!=nil{out.Failure=append(out.Failure,e.Error());return out,nil}
 out.candidate=c
 if c==nil||c.report==nil{out.Failure=append(out.Failure,"missing actual combined source graph report");return out,nil}
 out.Graph=c.report;out.Dynamic=d
 if c.failure!=""{out.Failure=append(out.Failure,c.failure)}
 if d==nil||d.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||d.IR==nil{
  if len(out.Failure)==0{out.Failure=append(out.Failure,"actual combined source/IR graph incomplete")};return out,nil
 }
 // Independently exact prior authored hand ABI descriptors rejoined
 // to the actual combined shell roster, not copy transient old IDs.
 seen:=map[string]bool{}
 for _,shell:=range d.HandShells{
  descriptor,ok:=handDescriptors[shell.Declaration]
  if !ok||seen[shell.Declaration]||descriptor.ABISHA256!=shell.SourceABI{out.Failure=append(out.Failure,"different actual combined hand shell descriptor")}
  seen[shell.Declaration]=true;out.HandOperations=append(out.HandOperations,descriptor)
 }
 if len(seen)!=len(handDescriptors){out.Failure=append(out.Failure,"incomplete actual combined hand shell roster")}
 sort.Slice(out.HandOperations,func(i,j int)bool{return out.HandOperations[i].Declaration<out.HandOperations[j].Declaration})
 if proof,e:=typedIROwnedArchivedCombinedGlobals(p,d);e!=nil{out.Failure=append(out.Failure,e.Error())}else{
  out.Globals=proof
  if proof.Status!="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"{out.Failure=append(out.Failure,proof.Failure)}
 }
 if proof,e:=typedIROwnedArchivedCombinedObserverCensusFor(p,d);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.Observers=proof}
 var boolPlan *typedIROwnedStartupBoolIRPlan
 if proof,e:=typedIROwnedStartupBoolIRFor(p,d.IR.bindings,startup);e!=nil{out.Failure=append(out.Failure,e.Error())}else{boolPlan=proof;out.boolPlan=proof;out.BoolStartup=proof.Receipts}
 if projection!=nil{if proof,e:=typedIRArchivedProjectedHasActiveCallsFor(p,d.IR.scratch,d.IR.bindings,d.ProjectedGuardIR,d.ProjectedFieldIR);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.ProjectedActive=proof}
  if projection.Get!=nil{
   var proof *typedIRArchivedProjectedGetActiveCalls;var e error
   if projection.Get.GetAppend==nil{proof,e=typedIRArchivedProjectedGetActiveCallsFor(p,d.IR.scratch,d.IR.bindings,d.ProjectedGetGuardIR,d.ProjectedGetChildIR)}else{proof,e=typedIRArchivedProjectedGetActiveCallsForGenerated(p,d.IR.scratch,d.IR.bindings,d.ProjectedGetGuardIR,d.ProjectedGetChildIR,projection.Get.GetAppend)}
   if e!=nil{out.Failure=append(out.Failure,e.Error())}else if out.ProjectedActive==nil||!proof.coexistsWith(out.ProjectedActive){out.Failure=append(out.Failure,"actual exact coexisting projected Get and Has active calls")}else{out.ProjectedGetActive=proof}
   if projection.Get.GetAppend!=nil{
    plan:=projection.Get.GetAppend
    var appendProof *typedIRArchivedProjectedGetAppendActiveCalls;var e error
    if plan.PointerAppend==nil{appendProof,e=typedIRArchivedProjectedGetAppendActiveCallsFor(p,d.IR.scratch,d.IR.bindings,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan)}else{
     actual,e2:=typedIRArchivedProjectedPointerAppendActiveCallsFor(p,d.IR.scratch,d.IR.bindings,d.ProjectedGetAppendIR,d.ProjectedPointerAppendIR,plan.PointerAppend)
     if e2!=nil{e=e2}else if actual==nil||c.pointerAppendActive==nil||!reflect.DeepEqual(actual,c.pointerAppendActive){e=fmt.Errorf("same actual current original conditional pointer interface source/IR scope")}else{
      out.ProjectedPointerAppendActive=actual
      appendProof,e=typedIRArchivedProjectedGetAppendActiveCallsForGeneratedPointer(p,d.IR.scratch,d.IR.bindings,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan,actual)
     }
    }
    if e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.ProjectedGetAppendActive=appendProof}
   }
  }
 }
 if boolPlan!=nil&&(projection==nil||out.ProjectedActive!=nil&&(projection.Get==nil||out.ProjectedGetActive!=nil&&(projection.Get.GetAppend==nil||out.ProjectedGetAppendActive!=nil))){
  var proof *typedIROwnedArchivedCombinedErrorPlan;var e error
  if out.ProjectedGetActive!=nil{proof,e=typedIROwnedArchivedCombinedErrorCallsWithGet(p,d,boolPlan,out.ProjectedActive,out.ProjectedGetActive)}else{proof,e=typedIROwnedArchivedCombinedErrorCalls(p,d,boolPlan,out.ProjectedActive)}
  if e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.Errors=proof}
 }
 if material{
  if out.Errors==nil{out.Failure=append(out.Failure,"missing actual canonical source constructor proof for material root effect census")}else if proof,e:=typedIROwnedArchivedRootEffectsFor(p,d,out.Errors);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.SourceEffects=proof}
  // Exact canonical error provider facts additionally bind the local
  // stock source value grammar. If unavailable, retain the independent
  // physical/local source census without a provider claim.
  var opaqueProviders []*typedIROwnedArchivedCombinedErrorPlan
  if out.Errors!=nil{opaqueProviders=append(opaqueProviders,out.Errors)}
  if proof,e:=typedIROwnedArchivedStockLocalSourceCensusFor(p,d,input.opaqueSnapshotRaw,input.spec.OpaqueSourceSnapshotSHA256,opaqueProviders...);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.OpaqueSource=proof}
 }
 q:=d.IR.bindings.Graph
 lifecycleManifest:=m
 if projection!=nil{lifecycleManifest.Adapters=nil;for _,row:=range m.Adapters{if row.ID!=projection.Promoted&&(projection.Get==nil||row.ID!=projection.Get.Promoted){lifecycleManifest.Adapters=append(lifecycleManifest.Adapters,row)}}}
 if life,e:=typedIROwnedV11ObserveLifecycleSources(p,lifecycleManifest,q);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.Lifecycle=life;for _,row:=range life.Operations{if row.Status!="checked_source_only"{out.Failure=append(out.Failure,row.Detail)}}}
 byteSources,e:=typedIROwnedV11ObserveOwnedByteSources(p,m,q)
 if e!=nil{out.Failure=append(out.Failure,e.Error())}else{
  for _,src:=range byteSources{if proof,e:=typedIROwnedV11ObservedByteResultIRFor(p,d.IR,src);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.ObservedBytesIR=append(out.ObservedBytesIR,proof)}}
  if rows,e:=typedIROwnedV11ObserveReadonlyConsumerIR(d.IR,byteSources);e!=nil{out.Failure=append(out.Failure,e.Error())}else{
   out.ReadonlyIR=rows;for _,record:=range rows{if record.Status!="checked_combined_readonly_consumer_ir_only"{out.Failure=append(out.Failure,record.Detail)}}
  }
 }
 byteInput,e:=typedIROwnedV11ObserveByteInputs(p,m,q)
 if e!=nil{out.Failure=append(out.Failure,e.Error())}else{
  out.ByteInputSource=byteInput
  if proof,e:=typedIROwnedV11ByteInputIRFor(p,d.IR,byteInput);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.ByteInputIR=proof}
 }
 if views,e:=typedIROwnedV11ObserveCombinedSingleViewSources(p,m,q);e!=nil{out.Failure=append(out.Failure,e.Error())}else{
  out.SingleViewSource=views
  for _,row:=range views.Observations{
   if row.Proof==nil||row.Status!="checked_source_only"{out.Failure=append(out.Failure,row.Detail);continue}
   if proof,e:=typedIROwnedArchivedSingleViewIRCombinedObservation(d.IR.scratch,d.IR.bindings,row.Proof,d.dispatch);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.SingleViewIR=append(out.SingleViewIR,proof)}
  }
 }
 if byteInput!=nil&&out.SingleViewSource!=nil&&len(out.SingleViewIR)==len(out.SingleViewSource.Observations)&&len(out.SingleViewIR)!=0{
  if proof,e:=typedIROwnedV11CombinedHandleIRFence(p,m,d.IR,byteInput.ForwardedBounds,out.SingleViewSource,out.SingleViewIR);e!=nil{out.Failure=append(out.Failure,e.Error())}else{out.Handles=proof}
 }else{out.Failure=append(out.Failure,"actual combined concrete child view proof incomplete for final handle census")}
 if len(out.Failure)==0{out.Status="checked_actual_combined_source_ir_candidate_no_execution_or_omission_authority";if material{out.Status="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"}}
 if len(out.Failure)==0&&projection!=nil{
  var proof *typedIRArchivedProjectedHasRootPlan;var e error
  if projection.Get!=nil&&projection.Get.GetAppend!=nil{proof,e=typedIRArchivedProjectedHasBindRootsWithGetAppend(p,out,out.ProjectedActive,out.ProjectedGetActive,out.ProjectedGetAppendActive,input.library,projection.actualEffectiveHand(),projection.missingSpec,projection.closedSpec)}else if projection.Get!=nil{proof,e=typedIRArchivedProjectedHasBindRootsWithGet(p,out,out.ProjectedActive,out.ProjectedGetActive,input.library,projection.actualEffectiveHand(),projection.missingSpec,projection.closedSpec)}else{proof,e=typedIRArchivedProjectedHasBindRoots(p,out,out.ProjectedActive,input.library,projection.effectiveHand,projection.missingSpec,projection.closedSpec)}
  if e!=nil{out.Status="refused";out.Failure=append(out.Failure,e.Error())}else{out.ProjectedRoots=proof}
 }
 return out,nil
}
