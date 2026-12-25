package compiler

// Positive bounded original observer routes. Strict startup ownership
// requires every original source/opaque row sealed. The distinct
// explicitly requested observer-only experiment instead requires an
// exact active execution closure and records all unentered original
// startup NOT EXECUTED. Failed candidates have no output.
import(
 "encoding/json"
 "fmt"
 "path/filepath"
)

func prepareTypedIROwnedArchiveRunnableInput(src,name string)(*typedIROwnedArchiveRunnableInputs,error){
 if name==""{return nil,nil}
 path,raw,err:=typedIRManualInputBytes(&IRProgram{Compiler:&Compiler{root:src}},name);if err!=nil{return nil,nil}
 var envelope struct{Schema string `json:"schema"`}
 if err:=json.Unmarshal(raw,&envelope);err!=nil{return nil,nil}
 if envelope.Schema==typedIROwnedArchiveObserverOnlyRegenerationSchema{return typedIROwnedArchivedObserverOnlyRegenerationCapture(filepath.Dir(path),path,raw)}
 if envelope.Schema!=typedIROwnedArchiveRunnableSchema&&envelope.Schema!=typedIROwnedArchiveObserverOnlySchema{return nil,nil}
 return typedIROwnedArchiveRunnableCapture(filepath.Dir(path),path,raw)
}
type typedIROwnedArchiveRunnableRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Failure string `json:"failure"`
 Emission string `json:"emission"`
 Observation *typedIROwnedV11CutRefusal `json:"source_observation,omitempty"`
 Startup *typedIROwnedArchivedRunnableStartupDispositionPlan `json:"startup_disposition,omitempty"`
 OwnershipCandidates []typedIROwnedArchivedRunnableOwnershipCandidate `json:"checked_bounded_ownership_candidates,omitempty"`
 ObserverOnlyExperiment *typedIROwnedArchivedObserverOnlyPlan `json:"observer_only_experiment,omitempty"`
}
func typedIROwnedArchiveRunnableFail(stage string,err error,observation *typedIROwnedV11CutRefusal,startup *typedIROwnedArchivedRunnableStartupDispositionPlan,candidates ...[]typedIROwnedArchivedRunnableOwnershipCandidate){
 r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-readonly-observer-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_runnable_output",Observation:observation,Startup:startup}
 if len(candidates)==1{r.OwnershipCandidates=candidates[0]}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-runnable",err.Error())}
 fail("typed-ir-owned-runnable",string(raw))
}
func typedIROwnedArchiveObserverOnlyFail(stage string,err error,observation *typedIROwnedV11CutRefusal,experiment *typedIROwnedArchivedObserverOnlyPlan){
 r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-observer-only-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_observer_only_output",Observation:observation,ObserverOnlyExperiment:experiment}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-observer-only",err.Error())}
 fail("typed-ir-owned-observer-only",string(raw))
}
func runTypedIROwnedArchiveRunnable(src,selector,out string,input *typedIROwnedArchiveRunnableInputs)int{
 if input==nil||input.spec==nil||input.combined==nil{fail("typed-ir-owned-runnable","missing explicit bounded original observer input")}
 observerOnly:=input.observerOnly();var experiment *typedIROwnedArchivedObserverOnlyPlan
 refuse:=func(stage string,err error,observation *typedIROwnedV11CutRefusal,authority *typedIROwnedArchivedRunnableStartupDispositionPlan,candidates ...[]typedIROwnedArchivedRunnableOwnershipCandidate){
  if observerOnly{typedIROwnedArchiveObserverOnlyFail(stage,err,observation,experiment)}else{typedIROwnedArchiveRunnableFail(stage,err,observation,authority,candidates...)}
 }
 if _,err:=typedIRDecodeArchivedRunnableStartupDisposition(input.dispositionRaw);err!=nil{refuse("startup_manifest",err,nil,nil)}
 owned,err:=prepareTypedIROwnedV7Input(src,input.combined.registrationPath)
 if err!=nil{refuse("source_acquisition",err,nil,nil)}
 if owned==nil{refuse("source_acquisition",fmt.Errorf("missing actual original retained startup input"),nil,nil)}
 owned.archiveCombined=input.combined
 if err:=input.combined.recheckOwned(owned);err!=nil{refuse("input_custody",err,nil,nil)}
 p,err:=loadTypedIRWithOwnedV7Intent(src,selector,"omit","","","",false,nil,"","",true,owned)
 if err!=nil{refuse("source_acquisition",err,nil,nil)}
 if p==nil||p.ownedV7!=owned||owned.program!=nil||p.Entry!=0||p.archiveSource==nil||p.IntBits!=64||p.StockProfile==nil{
  refuse("source_acquisition",fmt.Errorf("different actual preintern bounded original registry"),nil,nil)
 }
 fresh,err:=p.archiveSource.output(out);if err!=nil{refuse("fresh_output",err,nil,nil)}
 fresh,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil{refuse("fresh_output",err,nil,nil)}
 var regeneration *typedIROwnedArchivedObserverOnlyRegeneration
 if input.regenRequest!=nil{
  if err:=typedIROwnedArchivedObserverOnlyRegenerationPaths(p.Compiler.root,fresh,input.regenRequest);err!=nil{refuse("caller_regeneration_fresh_output",err,nil,nil)}
  regeneration,err=typedIROwnedArchivedObserverOnlyRegenerationFor(p,input)
  if err!=nil{refuse("caller_regeneration_archive_source_custody",err,nil,nil)}
 }
 refused:=owned.observeArchiveSourceCut(p,true)
 observed,ok:=refused.(*typedIROwnedV11CutRefusal)
 if !ok||observed==nil{if refused==nil{refused=fmt.Errorf("missing actual original combined source/IR observation")};refuse("source_observation",refused,nil,nil)}
 combined:=observed.Combined
 if combined==nil||combined.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
 len(combined.Failure)!=0||combined.SourceEffects==nil||combined.OpaqueSource==nil||combined.Errors==nil||combined.boolPlan==nil{
  refuse("actual_combined_source_ir",fmt.Errorf("original material combined source/IR/effect observation incomplete"),observed,nil)
 }
 var authority *typedIROwnedArchivedRunnableStartupDispositionPlan
 var binding *typedIROwnedArchivedRunnableBinding
 if observerOnly{
  // This positive explicit experiment never invokes the strict
  // unentered startup-effect candidate author or claims a seal.
  experiment,err=typedIROwnedArchivedBindObserverOnly(p,combined,input)
  if err!=nil{refuse("observer_only_active_execution_closure",err,observed,nil)}
  if experiment==nil||!experiment.checked{refuse("observer_only_active_execution_closure",fmt.Errorf("missing actual explicitly approved observer-only active execution proof"),observed,nil)}
  binding,err=typedIROwnedArchivedObserverOnlyBind(input,p,observed,experiment,regeneration)
  if err!=nil{refuse("observer_only_runnable_binding",err,observed,nil)}
 }else{
 candidates,err:=typedIROwnedArchivedRunnableOwnershipCandidatesFor(p,combined,input)
 if err!=nil{refuse("checked_bounded_ownership_candidates",err,observed,nil,candidates)}
 hand,runtime,err:=typedIROwnedArchivedPrepareRunnableOwnershipProofs(p,combined,input.dispositionRaw,input)
 if err!=nil{refuse("explicit_bounded_startup_owner_contracts",err,observed,nil,candidates)}
 authority,err=typedIROwnedArchivedBindRunnableStartupDisposition(p,combined,combined.SourceEffects,combined.OpaqueSource,combined.Errors,combined.boolPlan,
 input.dispositionRaw,input.spec.StartupDispositionSHA256,input.combined.opaqueSnapshotRaw,input.combined.spec.OpaqueSourceSnapshotSHA256,hand,runtime)
 if err!=nil{refuse("final_startup_effect_disposition",err,observed,authority,candidates)}
 if authority==nil||!authority.sealed||len(authority.Refusals)!=0{
  refuse("final_startup_effect_disposition",fmt.Errorf("every actual original startup source/opaque owner and effect must have an explicit sealed bounded ownership contract"),observed,authority,candidates)
 }
 binding,err=typedIROwnedArchivedRunnableBind(input,p,observed,authority);if err!=nil{refuse("final_runnable_binding",err,observed,authority)}
 }
 files,err:=emitTypedIROwnedArchivedRunnable(binding);if err!=nil{refuse("actual_original_runnable_rust_emission",err,observed,authority)}
 if err:=input.recheck();err!=nil{refuse("final_input_custody",err,observed,authority)}
 if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{refuse("final_source_custody",err,observed,authority)}
 checked,err:=p.archiveSource.output(fresh);if err!=nil||checked!=fresh{refuse("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed,authority)}
 checked,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil||checked!=fresh{refuse("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed,authority)}
 primary,ledger:="go2rust-archived-owned-bounded-readonly-observer.json","go2rust-archived-owned-runnable-ownership.json"
 if observerOnly{primary,ledger="go2rust-archived-owned-observer-only-experiment.json","go2rust-archived-owned-observer-only-ownership.json"}
 if len(files)==0||len(files["src/main.rs"])==0||len(files["src/lib.rs"])!=0||len(files[primary])==0||len(files[ledger])==0||len(p.Compiler.files)!=0{
  refuse("final_output",fmt.Errorf("different actual bounded original runnable output/ownership receipt"),observed,authority)
 }
 if regeneration!=nil{
  if len(files[typedIROwnedArchivedObserverOnlyRegenerationPath])==0{refuse("caller_regeneration_ownership",fmt.Errorf("missing actual fresh caller-only reconciliation receipt"),observed,nil)}
  if err:=typedIROwnedArchivedObserverOnlyRegenerationPaths(p.Compiler.root,fresh,input.regenRequest);err!=nil{refuse("caller_regeneration_fresh_output",err,observed,nil)}
  if err:=input.regenRequest.recheck();err!=nil{refuse("caller_regeneration_prior_recheck",err,observed,nil)}
 }else if len(files[typedIROwnedArchivedObserverOnlyRegenerationPath])!=0{refuse("final_output",fmt.Errorf("unexpected caller regeneration receipt"),observed,authority)}
 p.Compiler.files=files
 if err:=p.Compiler.publishFiles(fresh,"none");err!=nil{refuse("publication",err,observed,authority)}
 if regeneration!=nil{
  if err:=input.regenRequest.recheck();err!=nil{fail("typed-ir-owned-observer-regeneration-postpublication",fmt.Sprintf("fresh output was published, but previous immutable input post-publication recheck failed: %v",err))}
 }
 if observerOnly{fmt.Printf("typed-ir: generated observer-only experiment (%d original generated bodies, %d explicit hand wrappers; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}else{fmt.Printf("typed-ir: generated bounded original read-only observer (%d original generated bodies, %d explicit hand wrappers; actual explicit startup ownership, not yet executed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}
 return 0
}
