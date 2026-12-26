package compiler

// Only the independently qualified observer experiment and its explicit
// caller-only successor are public runnable routes. The historic strict
// startup proposal is recognized only to refuse it. Unentered original
// startup is NOT EXECUTED; no universal startup equivalence is claimed.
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
 if envelope.Schema==typedIRArchivedProjectedPointerAppendSchema{capture,e:=typedIRArchivedProjectedPointerAppendCapture(filepath.Dir(path),path,raw);if e!=nil{return nil,e};observer:=capture.getAppend.get.has.observer;observer.projectedRequest=capture.getAppend.get.has;observer.projectedGetRequest=capture.getAppend.get;observer.projectedGetAppendRequest=capture.getAppend;observer.projectedPointerAppendRequest=capture;return observer,nil}
 if envelope.Schema==typedIRArchivedProjectedGetAppendSchema{capture,e:=typedIRArchivedProjectedGetAppendCapture(filepath.Dir(path),path,raw);if e!=nil{return nil,e};observer:=capture.get.has.observer;observer.projectedRequest=capture.get.has;observer.projectedGetRequest=capture.get;observer.projectedGetAppendRequest=capture;return observer,nil}
 if envelope.Schema==typedIRArchivedProjectedGetSchema{capture,e:=typedIRArchivedProjectedGetCapture(filepath.Dir(path),path,raw);if e!=nil{return nil,e};observer:=capture.has.observer;observer.projectedRequest=capture.has;observer.projectedGetRequest=capture;return observer,nil}
 if envelope.Schema==typedIRArchivedProjectedMethodsSchema{capture,e:=typedIRArchivedProjectedMethodsCapture(filepath.Dir(path),path,raw);if e!=nil{return nil,e};capture.observer.projectedRequest=capture;return capture.observer,nil}
 if envelope.Schema==typedIROwnedArchiveObserverOnlyRegenerationSchema{return typedIROwnedArchivedObserverOnlyRegenerationCapture(filepath.Dir(path),path,raw)}
 if envelope.Schema==typedIROwnedArchiveRunnableSchema{return nil,fmt.Errorf("strict archived startup ownership is not a qualified public compiler route")}
 if envelope.Schema!=typedIROwnedArchiveObserverOnlySchema{return nil,nil}
 return typedIROwnedArchiveRunnableCapture(filepath.Dir(path),path,raw)
}
type typedIROwnedArchiveRunnableRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Failure string `json:"failure"`
 Emission string `json:"emission"`
 Observation *typedIROwnedV11CutRefusal `json:"source_observation,omitempty"`
 ObserverOnlyExperiment *typedIROwnedArchivedObserverOnlyPlan `json:"observer_only_experiment,omitempty"`
}
func typedIROwnedArchiveObserverOnlyFail(stage string,err error,observation *typedIROwnedV11CutRefusal,experiment *typedIROwnedArchivedObserverOnlyPlan){
 r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-observer-only-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_observer_only_output",Observation:observation,ObserverOnlyExperiment:experiment}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-observer-only",err.Error())}
 fail("typed-ir-owned-observer-only",string(raw))
}
func runTypedIROwnedArchiveRunnable(src,selector,out string,input *typedIROwnedArchiveRunnableInputs)int{
 if input==nil||!input.observerOnly()||input.combined==nil{fail("typed-ir-owned-observer-only","missing explicit qualified observer-only runnable request")}
 var experiment *typedIROwnedArchivedObserverOnlyPlan
 refuse:=func(stage string,err error,observation *typedIROwnedV11CutRefusal){
  if input.projectedPointerAppendRequest!=nil{r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-projected-methods-pointer-append-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_projected_pointer_append_output",Observation:observation,ObserverOnlyExperiment:experiment};raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-projected-pointer-append",err.Error())};fail("typed-ir-owned-projected-pointer-append",string(raw))}
  if input.projectedGetAppendRequest!=nil{r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-projected-methods-get-append-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_projected_get_append_output",Observation:observation,ObserverOnlyExperiment:experiment};raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-projected-get-append",err.Error())};fail("typed-ir-owned-projected-get-append",string(raw))}
  if input.projectedGetRequest!=nil{r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-projected-methods-get-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_projected_get_output",Observation:observation,ObserverOnlyExperiment:experiment};raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-projected-get",err.Error())};fail("typed-ir-owned-projected-get",string(raw))}
  if input.projectedRequest!=nil{r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-projected-methods-experiment-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_projected_methods_output",Observation:observation,ObserverOnlyExperiment:experiment};raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-projected-methods",err.Error())};fail("typed-ir-owned-projected-methods",string(raw))}
  typedIROwnedArchiveObserverOnlyFail(stage,err,observation,experiment)
 }
 if _,err:=typedIRDecodeArchivedRunnableStartupDisposition(input.dispositionRaw);err!=nil{refuse("startup_manifest",err,nil)}
 owned,err:=prepareTypedIROwnedV7Input(src,input.combined.registrationPath)
 if err!=nil{refuse("source_acquisition",err,nil)}
 if owned==nil{refuse("source_acquisition",fmt.Errorf("missing actual original retained startup input"),nil)}
 owned.archiveCombined=input.combined
 if err:=input.combined.recheckOwned(owned);err!=nil{refuse("input_custody",err,nil)}
 p,err:=loadTypedIRWithOwnedV7Intent(src,selector,"omit","","","",false,nil,"","",true,owned)
 if err!=nil{refuse("source_acquisition",err,nil)}
 if p==nil||p.ownedV7!=owned||owned.program!=nil||p.Entry!=0||p.archiveSource==nil||p.IntBits!=64||p.StockProfile==nil{
  refuse("source_acquisition",fmt.Errorf("different actual preintern bounded original registry"),nil)
 }
 fresh,err:=p.archiveSource.output(out);if err!=nil{refuse("fresh_output",err,nil)}
 fresh,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil{refuse("fresh_output",err,nil)}
 var regeneration *typedIROwnedArchivedObserverOnlyRegeneration
 if input.regenRequest!=nil{
  if err:=typedIROwnedArchivedObserverOnlyRegenerationPaths(p.Compiler.root,fresh,input.regenRequest);err!=nil{refuse("caller_regeneration_fresh_output",err,nil)}
  regeneration,err=typedIROwnedArchivedObserverOnlyRegenerationFor(p,input)
  if err!=nil{refuse("caller_regeneration_archive_source_custody",err,nil)}
 }
 var projections []*typedIRArchivedProjectedMethodsPlan
 if input.projectedRequest!=nil{if input.regenRequest!=nil{refuse("projected_methods_input",fmt.Errorf("projected methods cannot be caller-only regeneration"),nil)};plan,e:=typedIRArchivedProjectedMethodsSourceFor(p,input.projectedRequest);if e!=nil{refuse("projected_methods_source",e,nil)}
  if input.projectedGetRequest!=nil{get,e:=typedIRArchivedProjectedGetSourceFor(p,plan,input.projectedGetRequest);if e!=nil{refuse("projected_get_source",e,nil)};plan.Get=get}
  if input.projectedGetAppendRequest!=nil{if plan.Get==nil{refuse("projected_get_append_source",fmt.Errorf("missing exact checked parent Get projection"),nil)};appendPlan,e:=typedIRArchivedProjectedGetAppendSourceFor(p,plan.Get,input.projectedGetAppendRequest);if e!=nil{refuse("projected_get_append_source",e,nil)};plan.Get.GetAppend=appendPlan}
  if input.projectedPointerAppendRequest!=nil{if plan.Get==nil||plan.Get.GetAppend==nil{refuse("projected_pointer_append_source",fmt.Errorf("missing exact checked parent GetAppend projection"),nil)};pointerPlan,e:=typedIRArchivedProjectedPointerAppendSourceFor(p,plan.Get.GetAppend,input.projectedPointerAppendRequest);if e!=nil{refuse("projected_pointer_append_source",e,nil)};plan.Get.GetAppend.PointerAppend=pointerPlan}
  projections=append(projections,plan)
 }
 refused:=owned.observeArchiveSourceCut(p,true,projections...)
 observed,ok:=refused.(*typedIROwnedV11CutRefusal)
 if !ok||observed==nil{if refused==nil{refused=fmt.Errorf("missing actual original combined source/IR observation")};refuse("source_observation",refused,nil)}
 combined:=observed.Combined
 if combined==nil||combined.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
 len(combined.Failure)!=0||combined.SourceEffects==nil||combined.OpaqueSource==nil||combined.Errors==nil||combined.boolPlan==nil{
  refuse("actual_combined_source_ir",fmt.Errorf("original material combined source/IR/effect observation incomplete"),observed)
 }
 // This explicit experiment never invokes a strict unentered startup
 // ownership author or claims a seal.
 experiment,err=typedIROwnedArchivedBindObserverOnly(p,combined,input)
 if err!=nil{refuse("observer_only_active_execution_closure",err,observed)}
 if experiment==nil||!experiment.checked{refuse("observer_only_active_execution_closure",fmt.Errorf("missing actual explicitly approved observer-only active execution proof"),observed)}
 binding,err:=typedIROwnedArchivedObserverOnlyBind(input,p,observed,experiment,regeneration)
 if err!=nil{refuse("observer_only_runnable_binding",err,observed)}
 files,err:=emitTypedIROwnedArchivedRunnable(binding);if err!=nil{refuse("actual_original_runnable_rust_emission",err,observed)}
 if err:=input.recheck();err!=nil{refuse("final_input_custody",err,observed)}
 if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{refuse("final_source_custody",err,observed)}
 checked,err:=p.archiveSource.output(fresh);if err!=nil||checked!=fresh{refuse("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed)}
 checked,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil||checked!=fresh{refuse("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed)}
 primary,ledger:="go2rust-archived-owned-observer-only-experiment.json","go2rust-archived-owned-observer-only-ownership.json"
 if input.projectedRequest!=nil{primary,ledger="go2rust-archived-owned-projected-methods-experiment.json","go2rust-archived-owned-projected-methods-ownership.json"}
 if input.projectedGetRequest!=nil{primary,ledger="go2rust-archived-owned-projected-methods-get-experiment.json","go2rust-archived-owned-projected-methods-get-ownership.json"}
 if input.projectedGetAppendRequest!=nil{primary,ledger="go2rust-archived-owned-projected-methods-get-append-experiment.json","go2rust-archived-owned-projected-methods-get-append-ownership.json"}
 if input.projectedPointerAppendRequest!=nil{primary,ledger="go2rust-archived-owned-projected-methods-pointer-append-experiment.json","go2rust-archived-owned-projected-methods-pointer-append-ownership.json"}
 if len(files)==0||len(files["src/main.rs"])==0||len(files["src/lib.rs"])!=0||len(files[primary])==0||len(files[ledger])==0||len(p.Compiler.files)!=0{
  refuse("final_output",fmt.Errorf("different actual bounded original runnable output/ownership receipt"),observed)
 }
 if regeneration!=nil{
  if len(files[typedIROwnedArchivedObserverOnlyRegenerationPath])==0{refuse("caller_regeneration_ownership",fmt.Errorf("missing actual fresh caller-only reconciliation receipt"),observed)}
  if err:=typedIROwnedArchivedObserverOnlyRegenerationPaths(p.Compiler.root,fresh,input.regenRequest);err!=nil{refuse("caller_regeneration_fresh_output",err,observed)}
  if err:=input.regenRequest.recheck();err!=nil{refuse("caller_regeneration_prior_recheck",err,observed)}
 }else if len(files[typedIROwnedArchivedObserverOnlyRegenerationPath])!=0{refuse("final_output",fmt.Errorf("unexpected caller regeneration receipt"),observed)}
 // Recheck the exact same transaction after all staging writes and
 // immediately before the final rename, not just before staging.
 // The publisher removes its stage and does not rename on failure.
 beforeRename:=func()error{
  if err:=input.recheck();err!=nil{return err}
  if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{return err}
  checked,err:=p.archiveSource.output(fresh);if err!=nil||checked!=fresh{return fmt.Errorf("changed exact fresh observer destination before final rename")}
  checked,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil||checked!=fresh{return fmt.Errorf("changed exact source/output separation before final rename")}
  if regeneration!=nil{
   if err:=typedIROwnedArchivedObserverOnlyRegenerationPaths(p.Compiler.root,fresh,input.regenRequest);err!=nil{return err}
   if err:=input.regenRequest.recheck();err!=nil{return err}
  }
  return nil
 }
 p.Compiler.files=files
 if err:=p.Compiler.publishFilesChecked(fresh,"none",beforeRename);err!=nil{refuse("publication",err,observed)}
 if regeneration!=nil{
  if err:=input.regenRequest.recheck();err!=nil{fail("typed-ir-owned-observer-regeneration-postpublication",fmt.Sprintf("fresh output was published, but previous immutable input post-publication recheck failed: %v",err))}
 }
 if input.projectedPointerAppendRequest!=nil{fmt.Printf("typed-ir: generated projected-methods pointer append experiment (%d original generated bodies, %d retained hand wrappers plus explicit lookup and concrete selected interface lower; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}else if input.projectedGetAppendRequest!=nil{fmt.Printf("typed-ir: generated projected-methods GetAppend experiment (%d original generated bodies, %d retained hand wrappers plus explicit field-only lookup and selected-pointer lower boundaries; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}else if input.projectedGetRequest!=nil{fmt.Printf("typed-ir: generated projected-methods Get experiment (%d original generated bodies, %d retained hand wrappers plus explicit field-only and nil-only lower boundaries; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}else if input.projectedRequest!=nil{fmt.Printf("typed-ir: generated projected-methods experiment (%d original generated bodies, %d retained hand wrappers plus one field-only projected lower; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}else{fmt.Printf("typed-ir: generated observer-only experiment (%d original generated bodies, %d explicit hand wrappers; unentered original startup NOT EXECUTED; fixture parity not yet observed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))}
 return 0
}
