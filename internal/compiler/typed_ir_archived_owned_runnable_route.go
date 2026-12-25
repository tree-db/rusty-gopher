package compiler

// Held positive bounded original observer route. The separate exact
// startup disposition manifest must seal EVERY original source/opaque
// ownership row and actual retained source/IR/provider contract before
// a runnable crate can be emitted. Failed candidates have no output.
import(
 "encoding/json"
 "fmt"
 "path/filepath"
)

func prepareTypedIROwnedArchiveRunnableInput(src,name string)(*typedIROwnedArchiveRunnableInputs,error){
 if name==""{return nil,nil}
 path,raw,err:=typedIRManualInputBytes(&IRProgram{Compiler:&Compiler{root:src}},name);if err!=nil{return nil,nil}
 var envelope struct{Schema string `json:"schema"`}
 if err:=json.Unmarshal(raw,&envelope);err!=nil||envelope.Schema!=typedIROwnedArchiveRunnableSchema{return nil,nil}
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
}
func typedIROwnedArchiveRunnableFail(stage string,err error,observation *typedIROwnedV11CutRefusal,startup *typedIROwnedArchivedRunnableStartupDispositionPlan,candidates ...[]typedIROwnedArchivedRunnableOwnershipCandidate){
 r:=typedIROwnedArchiveRunnableRefusal{Schema:"go2rust-archived-owned-readonly-observer-refusal/v1",Stage:stage,Failure:err.Error(),Emission:"refused_no_runnable_output",Observation:observation,Startup:startup}
 if len(candidates)==1{r.OwnershipCandidates=candidates[0]}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-runnable",err.Error())}
 fail("typed-ir-owned-runnable",string(raw))
}
func runTypedIROwnedArchiveRunnable(src,selector,out string,input *typedIROwnedArchiveRunnableInputs)int{
 if input==nil||input.spec==nil||input.combined==nil{fail("typed-ir-owned-runnable","missing explicit bounded original observer input")}
 if _,err:=typedIRDecodeArchivedRunnableStartupDisposition(input.dispositionRaw);err!=nil{typedIROwnedArchiveRunnableFail("startup_manifest",err,nil,nil)}
 owned,err:=prepareTypedIROwnedV7Input(src,input.combined.registrationPath)
 if err!=nil{typedIROwnedArchiveRunnableFail("source_acquisition",err,nil,nil)}
 if owned==nil{typedIROwnedArchiveRunnableFail("source_acquisition",fmt.Errorf("missing actual original retained startup input"),nil,nil)}
 owned.archiveCombined=input.combined
 if err:=input.combined.recheckOwned(owned);err!=nil{typedIROwnedArchiveRunnableFail("input_custody",err,nil,nil)}
 p,err:=loadTypedIRWithOwnedV7Intent(src,selector,"omit","","","",false,nil,"","",true,owned)
 if err!=nil{typedIROwnedArchiveRunnableFail("source_acquisition",err,nil,nil)}
 if p==nil||p.ownedV7!=owned||owned.program!=nil||p.Entry!=0||p.archiveSource==nil||p.IntBits!=64||p.StockProfile==nil{
  typedIROwnedArchiveRunnableFail("source_acquisition",fmt.Errorf("different actual preintern bounded original registry"),nil,nil)
 }
 fresh,err:=p.archiveSource.output(out);if err!=nil{typedIROwnedArchiveRunnableFail("fresh_output",err,nil,nil)}
 fresh,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil{typedIROwnedArchiveRunnableFail("fresh_output",err,nil,nil)}
 refused:=owned.observeArchiveSourceCut(p,true)
 observed,ok:=refused.(*typedIROwnedV11CutRefusal)
 if !ok||observed==nil{if refused==nil{refused=fmt.Errorf("missing actual original combined source/IR observation")};typedIROwnedArchiveRunnableFail("source_observation",refused,nil,nil)}
 combined:=observed.Combined
 if combined==nil||combined.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
 len(combined.Failure)!=0||combined.SourceEffects==nil||combined.OpaqueSource==nil||combined.Errors==nil||combined.boolPlan==nil{
  typedIROwnedArchiveRunnableFail("actual_combined_source_ir",fmt.Errorf("original material combined source/IR/effect observation incomplete"),observed,nil)
 }
 candidates,err:=typedIROwnedArchivedRunnableOwnershipCandidatesFor(p,combined,input)
 if err!=nil{typedIROwnedArchiveRunnableFail("checked_bounded_ownership_candidates",err,observed,nil,candidates)}
 hand,runtime,err:=typedIROwnedArchivedPrepareRunnableOwnershipProofs(p,combined,input.dispositionRaw,input)
 if err!=nil{typedIROwnedArchiveRunnableFail("explicit_bounded_startup_owner_contracts",err,observed,nil,candidates)}
 authority,err:=typedIROwnedArchivedBindRunnableStartupDisposition(p,combined,combined.SourceEffects,combined.OpaqueSource,combined.Errors,combined.boolPlan,
 input.dispositionRaw,input.spec.StartupDispositionSHA256,input.combined.opaqueSnapshotRaw,input.combined.spec.OpaqueSourceSnapshotSHA256,hand,runtime)
 if err!=nil{typedIROwnedArchiveRunnableFail("final_startup_effect_disposition",err,observed,authority,candidates)}
 if authority==nil||!authority.sealed||len(authority.Refusals)!=0{
  typedIROwnedArchiveRunnableFail("final_startup_effect_disposition",fmt.Errorf("every actual original startup source/opaque owner and effect must have an explicit sealed bounded ownership contract"),observed,authority,candidates)
 }
 binding,err:=typedIROwnedArchivedRunnableBind(input,p,observed,authority);if err!=nil{typedIROwnedArchiveRunnableFail("final_runnable_binding",err,observed,authority)}
 files,err:=emitTypedIROwnedArchivedRunnable(binding);if err!=nil{typedIROwnedArchiveRunnableFail("actual_original_runnable_rust_emission",err,observed,authority)}
 if err:=input.recheck();err!=nil{typedIROwnedArchiveRunnableFail("final_input_custody",err,observed,authority)}
 if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{typedIROwnedArchiveRunnableFail("final_source_custody",err,observed,authority)}
 checked,err:=p.archiveSource.output(fresh);if err!=nil||checked!=fresh{typedIROwnedArchiveRunnableFail("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed,authority)}
 checked,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil||checked!=fresh{typedIROwnedArchiveRunnableFail("final_output",fmt.Errorf("changed exact fresh bounded original runnable destination"),observed,authority)}
 if len(files)==0||len(files["src/main.rs"])==0||len(files["src/lib.rs"])!=0||
 len(files["go2rust-archived-owned-bounded-readonly-observer.json"])==0||len(files["go2rust-archived-owned-runnable-ownership.json"])==0||len(p.Compiler.files)!=0{
  typedIROwnedArchiveRunnableFail("final_output",fmt.Errorf("different actual bounded original runnable output/ownership receipt"),observed,authority)
 }
 p.Compiler.files=files
 if err:=p.Compiler.publishFiles(fresh,"none");err!=nil{typedIROwnedArchiveRunnableFail("publication",err,observed,authority)}
 fmt.Printf("typed-ir: generated bounded original read-only observer (%d original generated bodies, %d explicit hand wrappers; actual explicit startup ownership, not yet executed)\n",len(binding.carriers.Generated),len(binding.carriers.Hand))
 return 0
}
