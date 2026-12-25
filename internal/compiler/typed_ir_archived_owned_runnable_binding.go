package compiler

// Bounded original runnable binder with two deliberately separate
// credentials: strict all-root startup ownership, or an explicitly
// requested observer-only active closure experiment. The actual
// combined candidate and private compile-only library alone authorize
// neither. No ordinary emitter path is changed.
import (
 "bytes"
 "fmt"
 "go/types"
 "reflect"
 "sort"
)

type typedIROwnedArchivedRunnableBinding struct{
 source *IRProgram
 program *IRProgram
 bindings *typedIRInstanceBindings
 planner *typedIRInterfacePlanner
 combined *typedIROwnedArchivedCombinedStartupCandidate
 input *typedIROwnedArchiveRunnableInputs
 startup *typedIROwnedArchivedRunnableStartupDispositionPlan
 experiment *typedIROwnedArchivedObserverOnlyPlan // separate explicit experimental execution credential, never a strict seal
 regeneration *typedIROwnedArchivedObserverOnlyRegeneration // only explicit caller-only successor
 observation *typedIROwnedArchivedCombinedObservation
 carriers *typedIROwnedArchiveLibraryBinding // shared actual typed source/ABI carrier facts, distinct runnable status
 globals *typedIROwnedArchivedCombinedGlobalObservation
 schedule *typedIROwnedArchivedCombinedSchedule
 boolStartup *typedIROwnedStartupBoolIRPlan
 errors *typedIROwnedArchivedCombinedErrorPlan
 singleView []*typedIROwnedArchivedSingleViewIRProof
}

func typedIROwnedArchivedRunnableIRScope(binding *typedIROwnedArchivedRunnableBinding,p *IRProgram,b *typedIRInstanceBindings,source *IRProgram)bool{
 if binding==nil||binding.source!=source||binding.program!=p||binding.bindings!=b||binding.combined==nil||binding.input==nil||
 binding.carriers==nil||
 binding.carriers.source!=source||binding.carriers.scratch!=p||binding.carriers.bindings!=b||binding.carriers.planner!=binding.planner||
 !typedIROwnedArchivedCombinedIRScope(p,b,source)||b.Graph.archiveCutObservation.combinedStartup!=binding.combined||
 typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=binding.planner||binding.globals==nil||binding.globals.Slots==nil||
 binding.globals.Slots.scratch!=p||binding.globals.Slots.bindings!=b||binding.globals.Slots.source!=source||
 binding.globals.Status!="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"||len(binding.globals.MissingRootSlots)!=0||
 binding.schedule==nil||binding.boolStartup==nil||binding.boolStartup.source!=source||binding.boolStartup.program!=p||binding.boolStartup.bindings!=b||
 binding.errors==nil||binding.errors.source!=source||binding.errors.program!=p||binding.errors.bindings!=b||binding.errors.planner!=binding.planner||
 binding.observation==nil||binding.observation.candidate!=binding.combined||len(binding.observation.Failure)!=0{return false}
 if (binding.regeneration==nil)!=(binding.input.regenRequest==nil){return false}
 if binding.regeneration!=nil{
  r:=binding.regeneration
  if !binding.input.observerOnly()||r.input!=binding.input||r.source!=source||r.request!=binding.input.regenRequest||r.previous==nil||
   r.request==nil||r.request.previous!=r.previous||r.revision==nil||
   r.revision.SourceAuthority||r.revision.RuntimeAuthority||r.revision.HistoricalNativeExecutedForRevision{return false}
 }
 if binding.input.observerOnly(){
  return binding.startup==nil&&binding.experiment!=nil&&binding.experiment.checked&&
   binding.carriers.Status=="actual_observer_only_experiment_source_and_shell_binding"&&
   binding.experiment.matchesActual(source,p,b,binding.planner,binding.combined)&&binding.experiment.errorsPlan==binding.errors&&binding.experiment.boolPlan==binding.boolStartup
 }
 return binding.experiment==nil&&binding.startup!=nil&&binding.startup.sealed&&
  binding.carriers.Status=="actual_bounded_original_runnable_source_and_shell_binding"&&
  binding.startup.matchesActual(source,p,b,binding.planner,binding.combined)&&binding.startup.errorsPlan==binding.errors&&binding.startup.boolPlan==binding.boolStartup
}
func typedIROwnedArchivedRunnableOwnsSingleViewProof(binding *typedIROwnedArchivedRunnableBinding,r *typedIROwnedArchivedSingleViewIRProof)bool{
 if binding==nil||r==nil||!typedIROwnedArchivedRunnableIRScope(binding,binding.program,binding.bindings,binding.source){return false}
 count:=0
 for _,proof:=range binding.singleView{if proof==r{count++}}
 return count==1
}

func typedIROwnedArchivedRunnableBind(input *typedIROwnedArchiveRunnableInputs,source *IRProgram,
 observed *typedIROwnedV11CutRefusal,authority *typedIROwnedArchivedRunnableStartupDispositionPlan)(*typedIROwnedArchivedRunnableBinding,error){
 return typedIROwnedArchivedRunnableBindMode(input,source,observed,authority,nil,nil)
}
func typedIROwnedArchivedObserverOnlyBind(input *typedIROwnedArchiveRunnableInputs,source *IRProgram,
 observed *typedIROwnedV11CutRefusal,experiment *typedIROwnedArchivedObserverOnlyPlan,regeneration *typedIROwnedArchivedObserverOnlyRegeneration)(*typedIROwnedArchivedRunnableBinding,error){
 return typedIROwnedArchivedRunnableBindMode(input,source,observed,nil,experiment,regeneration)
}
func typedIROwnedArchivedRunnableBindMode(input *typedIROwnedArchiveRunnableInputs,source *IRProgram,
 observed *typedIROwnedV11CutRefusal,authority *typedIROwnedArchivedRunnableStartupDispositionPlan,experiment *typedIROwnedArchivedObserverOnlyPlan,regeneration *typedIROwnedArchivedObserverOnlyRegeneration)(*typedIROwnedArchivedRunnableBinding,error){
 fail:=func(detail string)(*typedIROwnedArchivedRunnableBinding,error){return nil,fmt.Errorf("unproved final bounded original read-only runnable binding: %s",detail)}
 if input==nil||input.combined==nil||input.combined.library==nil||source==nil||source.ownedV7==nil||
 source.ownedV7.archiveCombined!=input.combined||observed==nil||observed.Combined==nil||observed.Source==nil||len(observed.Source.Refusals)!=0||
 len(observed.SourceProofRefusals)!=0{return fail("actual exact original source/hand/combined input transaction")}
 if err:=input.recheck();err!=nil{return nil,err}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 combined:=observed.Combined
 if combined.candidate==nil||combined.Dynamic==nil||combined.Dynamic.IR==nil||combined.Dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||
 combined.Dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||len(combined.Failure)!=0||
 combined.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
 combined.SourceEffects==nil||combined.Observers==nil||combined.Globals==nil||combined.Errors==nil||combined.boolPlan==nil||
 combined.Handles==nil||combined.Handles.Status!="checked_disposable_combined_handle_ir_observer_only"||
 combined.ByteInputIR==nil||combined.ByteInputIR.Status!="checked_combined_byte_input_ir_only"||
 len(combined.ObservedBytesIR)==0||len(combined.ReadonlyIR)==0||len(combined.SingleViewIR)==0||combined.Lifecycle==nil||observed.Projection==nil{
  return fail("actual complete material generated and retained-init source/IR and operation observers")
 }
 d:=combined.Dynamic;p,b,q:=d.IR.scratch,d.IR.bindings,d.planner
 if typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q{return fail("same exact actual combined graph/IR")}
 carrierStatus:="actual_bounded_original_runnable_source_and_shell_binding"
 if input.observerOnly(){
  if authority!=nil||experiment==nil||!experiment.checked||!experiment.matchesActual(source,p,b,q,combined.candidate){return fail("same exact explicitly approved observer-only experiment active execution proof, no strict startup seal")}
  carrierStatus="actual_observer_only_experiment_source_and_shell_binding"
 }else if experiment!=nil||authority==nil||!authority.sealed||!authority.matchesActual(source,p,b,q,combined.candidate){return fail("same exact complete sealed startup/effect/observer and runtime-owned source root dispositions")}
 for _,row:=range combined.ObservedBytesIR{if row==nil||row.Status!="checked_combined_observed_owned_bytes_ir_only"{return fail("actual combined observed byte source/IR proof")}}
 for _,row:=range combined.ReadonlyIR{if row.Status!="checked_combined_readonly_consumer_ir_only"{return fail("actual combined readonly observer IR")}}
 for _,row:=range combined.Lifecycle.Operations{if row.Status!="checked_source_only"{return fail("actual selected lifecycle source fact")}}
 for _,row:=range combined.SingleViewIR{if row==nil||row.Policy!="combined-source-and-ir-nil-copy-checked-observer-no-execution"{return fail("actual combined single-result view/Copy observer proof")}}
 library:=input.combined.library
 if !bytes.Equal(library.sourceManifest,source.ownedV7.raw)||library.sourcePath!=source.ownedV7.archiveResourceManifestPath||
 observed.Projection.program!=source{return fail("actual exact source constructor projection and original resource manifest")}
 owner,e:=typedIROwnedV11CheckedNamed(source,library.source.Resource.Package,library.source.Resource.Type);if e!=nil{return nil,e}
 child,e:=typedIROwnedV11CheckedNamed(source,library.source.Child.Package,library.source.Child.Type);if e!=nil{return nil,e}
 roots,e:=typedIRArchivedOwnedRequiredErrorRoots(source,&library.source);if e!=nil{return nil,e}
 if len(roots)!=len(library.source.ErrorRoots)||!reflect.DeepEqual(roots,observed.RequiredErrorRoots){return fail("same exact original source error roots")}
 carrier:=&typedIROwnedArchiveLibraryBinding{Status:carrierStatus,inputs:library,source:source,scratch:p,bindings:b,planner:q,dynamic:d,
 Startup:append([]typedIROwnedV11StartupObservation(nil),observed.Source.Startup...),Projection:observed.Projection,RequiredErrorRoots:roots,
 ObservedByteIR:combined.ObservedBytesIR,ByteInputIR:combined.ByteInputIR,ReadonlyConsumerIR:combined.ReadonlyIR,SingleViewIR:combined.SingleViewIR}
 count:=0
 for _,t:=range p.Types[1:]{if t.Go==owner||t.Go==child{if t.Kind!=IRTypeNamed||t.Underlying!=0{return fail("actual selected nominal terminal carrier")};count++}}
 if count!=2{return fail("actual exact owner and child terminal types")}
 byID:=map[string]*typedIRDiagnosticDeclaration{};generated:=map[*types.Func]string{}
 for _,op:=range library.source.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(source,owner,child,op);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||now.ID!=op.ID||now.ABISHA256!=op.ABISHA256||byID[op.ID]!=nil{return fail("actual exact original source/ABI operation")}
  byID[op.ID]=row;if op.Mode=="generated_method"{generated[row.origin]=op.ID}
 }
 seen:=map[string]bool{}
 for _,shell:=range d.HandShells{
  descriptor,ok:=library.byID[shell.Declaration];row:=byID[shell.Declaration]
  if !ok||row==nil||shell.SourceABI!=descriptor.ABISHA256||seen[shell.Declaration]||shell.Symbol==0||int(shell.Symbol)>=len(p.Symbols)||p.Symbols[shell.Symbol].Object!=row.origin{return fail("actual exact combined hand ABI source descriptor")}
  f:=p.Function(shell.Symbol);inst:=b.Graph.Instance(shell.Instance)
  if f==nil||inst==nil||inst.External||inst.InitOwner||inst.Origin!=row.origin||f.Instance!=inst.ID||f.Decl!=row.decl||
   b.Graph.archiveCutObservation.seen[f.Instance]!=shell.Declaration||f.ManualAdapter!=0||len(f.Blocks)!=2||len(f.Blocks[1].Instrs)!=0||
   len(f.Params)!=len(shell.Params)||len(f.Results)!=len(shell.Results){return fail("actual pristine combined selected hand shell")}
  if f.Receiver==0{if shell.Receiver!=0{return fail("actual checked receiverless hand shell")}}else if int(f.Receiver)>=len(p.Symbols)||p.Symbols[f.Receiver].Type!=shell.Receiver{return fail("actual checked receiver carrier")}
  for j,id:=range f.Params{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type!=shell.Params[j]{return fail("actual hand parameter carrier")}}
  for j,id:=range f.Results{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type!=shell.Results[j]{return fail("actual hand result carrier")}}
  seen[shell.Declaration]=true;carrier.Hand=append(carrier.Hand,typedIROwnedArchiveLibraryBoundHand{descriptor,*row,shell,f})
 }
 if len(seen)!=len(library.byID){return fail("every explicit original hand row same actual shell")}
 for _,f:=range p.Functions{
  if f==nil||f.Closure!=0||f.Instance==0{return fail("actual bounded combined function roster")}
  if b.Graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.External||f.File==0||len(f.Blocks)<2{return fail("actual original generated body")}
  if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
  if f.InitOwner{if !inst.InitOwner||b.Graph.Initializer(inst.Package.Type)!=inst.ID{return fail("actual combined original synthetic initializer owner")};continue}
  if inst.Origin==nil||f.Decl==nil{return fail("actual original generated declaration")}
  row,e:=typedIRDiagnosticDeclarationFor(source,f.File,f.Decl);if e!=nil{return nil,e}
  if want:=generated[inst.Origin];want!=""{if want!=row.ID{return fail("actual generated selected method source identity")};delete(generated,inst.Origin)}
  carrier.Generated=append(carrier.Generated,row)
 }
 if len(generated)!=0||len(carrier.Generated)==0{return fail("every generated original selected method has an actual lowered body")}
 sort.Slice(carrier.Hand,func(i,j int)bool{return carrier.Hand[i].Source.ID<carrier.Hand[j].Source.ID})
 sort.Slice(carrier.Generated,func(i,j int)bool{return carrier.Generated[i].ID<carrier.Generated[j].ID})
 schedule,e:=typedIROwnedArchivedCombinedScheduleFor(source,d);if e!=nil{return nil,e}
 out:=&typedIROwnedArchivedRunnableBinding{source:source,program:p,bindings:b,planner:q,combined:combined.candidate,input:input,startup:authority,experiment:experiment,
 regeneration:regeneration,observation:combined,carriers:carrier,globals:combined.Globals,schedule:schedule,boolStartup:combined.boolPlan,errors:combined.Errors,singleView:combined.SingleViewIR}
 if !typedIROwnedArchivedRunnableIRScope(out,p,b,source){return fail("complete actual final runnable proof pointer identity")}
 return out,nil
}
