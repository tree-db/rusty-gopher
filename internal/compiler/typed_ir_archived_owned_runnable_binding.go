package compiler

// Qualified bounded observer-only runnable binder. An actual combined
// candidate and private compile-only library alone authorize no binary.
// There is no public or private strict startup execution seal here.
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
 startup *typedIROwnedArchivedRunnableStartupDispositionPlan // always nil; historical receipt compatibility only
 experiment *typedIROwnedArchivedObserverOnlyPlan // separate explicit experimental execution credential, never a strict seal
 regeneration *typedIROwnedArchivedObserverOnlyRegeneration // only explicit caller-only successor
 projected *typedIRArchivedProjectedHasRootPlan // exact actual projected source/IR/error roles
 projectedLower *typedIROwnedArchiveLibraryBoundHand // explicit field-only lower boundary, never a whole-record wrapper
 projectedGetLower *typedIROwnedArchiveLibraryBoundHand // explicit nil-only byte-result lower boundary
 projectedGetAppendLookup,projectedGetAppendPointer *typedIROwnedArchiveLibraryBoundHand
 projectedPointerAppendProvider *typedIROwnedArchiveLibraryBoundHand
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
 if (binding.projected==nil)!=(binding.input.projectedRequest==nil)||(binding.projectedLower==nil)!=(binding.projected==nil){return false}
 if binding.projected!=nil{if binding.regeneration!=nil||binding.combined.projected==nil||binding.combined.projected.input!=binding.input.projectedRequest||binding.observation.ProjectedRoots!=binding.projected||binding.experiment==nil||binding.experiment.ProjectedRoots!=binding.projected||binding.projected.Active!=binding.observation.ProjectedActive||binding.projectedLower.Descriptor!=binding.combined.projected.Lower||binding.projectedLower.function==nil||binding.projectedLower.function.Instance!=binding.projected.Active.Lower.Target{return false}}
 if binding.input.projectedGetRequest!=nil{
  projection:=binding.combined.projected;if projection==nil||projection.Get==nil||projection.Get.input!=binding.input.projectedGetRequest||binding.combined.getGuardIR==nil||binding.combined.getChildIR==nil||binding.observation.ProjectedGetActive==nil||binding.experiment==nil||binding.experiment.ProjectedGetActive!=binding.observation.ProjectedGetActive||binding.projected==nil||binding.projected.GetActive!=binding.observation.ProjectedGetActive||projection.Get.LowerCapacity==nil||projection.Get.LowerCapacity.SourceAuthority||projection.Get.LowerCapacity.source!=source||projection.Get.LowerCapacity.child!=binding.combined.getChildIR.checked||projection.Get.LowerCapacity.owner!=binding.combined.getGuardIR.checked||projection.Get.LowerCapacity.nonnil!=binding.combined.getGuardIR.nonnil{return false}
  get:=projection.Get
  if get.GetAppend==nil{if binding.input.projectedGetAppendRequest!=nil||binding.input.projectedPointerAppendRequest!=nil||binding.projectedPointerAppendProvider!=nil||binding.projectedGetLower==nil||binding.projectedGetLower.Descriptor!=get.Lower||binding.projectedGetLower.function==nil||binding.projectedGetLower.function.Instance!=binding.combined.getChildIR.Lower||binding.projectedGetAppendLookup!=nil||binding.projectedGetAppendPointer!=nil{return false}}else{
   plan:=get.GetAppend;whole:=binding.combined.getAppendIR
   if binding.input.projectedGetAppendRequest!=plan.input||binding.projectedGetLower!=nil||binding.projectedGetAppendLookup==nil||whole==nil||whole.Caller!=binding.combined.getChildIR.Lower||whole.LookupTuple==nil||whole.PointerTail==nil||binding.observation.ProjectedGetAppendActive==nil||binding.experiment.ProjectedGetAppendActive!=binding.observation.ProjectedGetAppendActive||binding.projected.GetAppendActive!=binding.observation.ProjectedGetAppendActive||binding.projectedGetAppendLookup.Descriptor!=plan.Lookup||binding.projectedGetAppendLookup.function==nil||binding.projectedGetAppendLookup.function.Instance!=whole.LookupTuple.Method.Target{return false}
   if plan.PointerAppend==nil{
    if binding.input.projectedPointerAppendRequest!=nil||binding.projectedPointerAppendProvider!=nil||binding.projectedGetAppendPointer==nil||binding.projectedGetAppendPointer.Descriptor!=plan.Pointer||binding.projectedGetAppendPointer.function==nil||binding.projectedGetAppendPointer.function.Instance!=whole.PointerTail.Method.Target{return false}
   }else{
    pointer:=plan.PointerAppend;active:=binding.observation.ProjectedPointerAppendActive
    if binding.input.projectedPointerAppendRequest!=pointer.input||binding.projectedGetAppendPointer!=nil||binding.projectedPointerAppendProvider==nil||binding.projectedPointerAppendProvider.Descriptor!=pointer.Provider||binding.projectedPointerAppendProvider.function==nil||
     active==nil||binding.experiment.ProjectedPointerAppendActive!=active||binding.projected.GetAppendActive.PointerActive!=active||binding.combined.pointerAppendIR==nil||binding.combined.pointerAppendActive==nil||
     active.Caller!=whole.PointerTail.Method.Target||active.proof!=binding.combined.pointerAppendIR||active.ConcreteProvider!=binding.projectedPointerAppendProvider.function.Instance||!reflect.DeepEqual(active,binding.combined.pointerAppendActive){return false}
   }
  }
 }else if binding.projectedGetLower!=nil||binding.projectedGetAppendLookup!=nil||binding.projectedGetAppendPointer!=nil||binding.projectedPointerAppendProvider!=nil||binding.input.projectedPointerAppendRequest!=nil||binding.input.projectedGetAppendRequest!=nil||binding.combined.projected!=nil&&binding.combined.projected.Get!=nil{return false}
 if binding.regeneration!=nil{
  r:=binding.regeneration
  if !binding.input.observerOnly()||r.input!=binding.input||r.source!=source||r.request!=binding.input.regenRequest||r.previous==nil||
   r.request==nil||r.request.previous!=r.previous||r.revision==nil||
   r.revision.SourceAuthority||r.revision.RuntimeAuthority||r.revision.HistoricalNativeExecutedForRevision{return false}
 }
 return binding.input.observerOnly()&&binding.startup==nil&&binding.experiment!=nil&&binding.experiment.checked&&
   binding.carriers.Status=="actual_observer_only_experiment_source_and_shell_binding"&&
   binding.experiment.matchesActual(source,p,b,binding.planner,binding.combined)&&binding.experiment.errorsPlan==binding.errors&&binding.experiment.boolPlan==binding.boolStartup
}
func typedIROwnedArchivedRunnableOwnsSingleViewProof(binding *typedIROwnedArchivedRunnableBinding,r *typedIROwnedArchivedSingleViewIRProof)bool{
 if binding==nil||r==nil||!typedIROwnedArchivedRunnableIRScope(binding,binding.program,binding.bindings,binding.source){return false}
 count:=0
 for _,proof:=range binding.singleView{if proof==r{count++}}
 return count==1
}

func typedIROwnedArchivedObserverOnlyBind(input *typedIROwnedArchiveRunnableInputs,source *IRProgram,
 observed *typedIROwnedV11CutRefusal,experiment *typedIROwnedArchivedObserverOnlyPlan,regeneration *typedIROwnedArchivedObserverOnlyRegeneration)(*typedIROwnedArchivedRunnableBinding,error){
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
 if !input.observerOnly()||experiment==nil||!experiment.checked||!experiment.matchesActual(source,p,b,q,combined.candidate){
  return fail("same exact explicitly approved observer-only experiment active execution proof, no strict startup seal")
 }
 carrierStatus:="actual_observer_only_experiment_source_and_shell_binding"
 projected:=combined.candidate.projected
 handDescriptors:=input.combined.library.byID
 var projectedLower *typedIROwnedArchiveLibraryBoundHand
 var projectedGetLower *typedIROwnedArchiveLibraryBoundHand
 var projectedGetAppendLookup,projectedGetAppendPointer *typedIROwnedArchiveLibraryBoundHand
 var projectedPointerAppendProvider *typedIROwnedArchiveLibraryBoundHand
 if projected!=nil{
  if input.projectedRequest==nil||projected.input!=input.projectedRequest||combined.ProjectedSource!=projected||combined.ProjectedRoots==nil||experiment.ProjectedRoots!=combined.ProjectedRoots||combined.ProjectedActive!=experiment.ProjectedActive||regeneration!=nil{return fail("exact explicit original projected methods final binding")}
  handDescriptors=projected.actualEffectiveHand();if handDescriptors==nil{return fail("actual effective projected hand descriptor roster")}
  if projected.Get!=nil{
   get:=projected.Get
   if input.projectedGetRequest!=get.input||d.ProjectedGetGuardIR==nil||d.ProjectedGetChildIR==nil||combined.ProjectedGetActive==nil||experiment.ProjectedGetActive!=combined.ProjectedGetActive||combined.ProjectedRoots.GetActive!=combined.ProjectedGetActive||get.LowerCapacity==nil{return fail("actual additional projected bytes source/IR/capacity binding")}
   if get.GetAppend==nil{
    if input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil||!get.LowerCapacity.matchesActual(source,p,b,d.ProjectedGetChildIR){return fail("actual original nil-only hand lower capacity binding")}
   }else{
    plan:=get.GetAppend
    if input.projectedGetAppendRequest!=plan.input||d.ProjectedGetAppendIR==nil||combined.ProjectedGetAppendActive==nil||experiment.ProjectedGetAppendActive!=combined.ProjectedGetAppendActive||combined.ProjectedRoots.GetAppendActive!=combined.ProjectedGetAppendActive{return fail("actual generated nil-only GetAppend source binding")}
    if plan.PointerAppend==nil{
     if input.projectedPointerAppendRequest!=nil||combined.ProjectedPointerAppendActive!=nil||!get.LowerCapacity.matchesActualGenerated(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan){return fail("actual generated nil-only GetAppend and separate raw lower source/IR/capacity binding")}
    }else{
     pointer:=plan.PointerAppend;active:=combined.ProjectedPointerAppendActive
     if input.projectedPointerAppendRequest!=pointer.input||d.ProjectedPointerAppendIR==nil||active==nil||experiment.ProjectedPointerAppendActive!=active||combined.ProjectedGetAppendActive.PointerActive!=active||
      !get.LowerCapacity.matchesActualGeneratedPointer(source,p,b,d.ProjectedGetChildIR,d.ProjectedGetAppendIR,plan,active){return fail("actual generated nil-only GetAppend and pointer helper selected concrete interface source/IR/capacity binding")}
    }
   }
  }else if input.projectedGetRequest!=nil||input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil{return fail("missing actual projected bytes binding")}
 }else if input.projectedRequest!=nil||input.projectedGetRequest!=nil||input.projectedGetAppendRequest!=nil||input.projectedPointerAppendRequest!=nil{return fail("missing actual explicit projected methods final binding")}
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
 if projected!=nil{if d.ProjectedTerminal==0||int(d.ProjectedTerminal)>=len(p.Types)||p.Types[d.ProjectedTerminal].Go!=projected.child||p.Types[d.ProjectedTerminal].Kind!=IRTypeNamed||p.Types[d.ProjectedTerminal].Underlying!=0{return fail("exact additional scoped projected nominal terminal")}}else if d.ProjectedTerminal!=0{return fail("unexpected projected nominal terminal")}
 if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil&&projected.Get.GetAppend.PointerAppend!=nil{pointer:=projected.Get.GetAppend.PointerAppend;if d.PointerStoreTerminal==0||int(d.PointerStoreTerminal)>=len(p.Types)||p.Types[d.PointerStoreTerminal].Go!=pointer.store||p.Types[d.PointerStoreTerminal].Kind!=IRTypeNamed||p.Types[d.PointerStoreTerminal].Underlying!=0{return fail("actual separate selected concrete appender hand-shell terminal")}}else if d.PointerStoreTerminal!=0{return fail("unexpected concrete appender terminal")}
 byID:=map[string]*typedIRDiagnosticDeclaration{};generated:=map[*types.Func]string{}
 for _,op:=range library.source.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(source,owner,child,op);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||now.ID!=op.ID||now.ABISHA256!=op.ABISHA256||byID[op.ID]!=nil{return fail("actual exact original source/ABI operation")}
  byID[op.ID]=row;if op.Mode=="generated_method"{generated[row.origin]=op.ID}
 }
 if projected!=nil{if byID[projected.Promoted]!=nil&&byID[projected.Promoted].origin==projected.promote.origin&&byID[projected.Generated]==nil&&byID[projected.Lower.Declaration]==nil{generated[projected.promote.origin]=projected.Promoted;generated[projected.target.origin]=projected.Generated;byID[projected.Lower.Declaration]=projected.lower}else{return fail("distinct actual source projected generated and lower declarations")}
  if projected.Get!=nil{get:=projected.Get;if byID[get.Promoted]==nil||byID[get.Promoted].origin!=get.promote.origin||byID[get.Generated]!=nil||byID[get.Lower.Declaration]!=nil{return fail("distinct actual bytes projected generated and nil-only lower declarations")};generated[get.promote.origin]=get.Promoted;generated[get.target.origin]=get.Generated;if get.GetAppend==nil{byID[get.Lower.Declaration]=get.lower}else{plan:=get.GetAppend;if byID[plan.Lookup.Declaration]!=nil||byID[plan.Pointer.Declaration]!=nil||byID[plan.Stats]!=nil{return fail("distinct actual generated GetAppend/statistics and lower source declarations")};generated[plan.generated.origin]=plan.Generated;generated[plan.stats.origin]=plan.Stats;byID[plan.Lookup.Declaration]=plan.lookup;if plan.PointerAppend==nil{byID[plan.Pointer.Declaration]=plan.pointer}else{pointer:=plan.PointerAppend;if byID[pointer.Provider.Declaration]!=nil||byID[pointer.Stats]!=nil{return fail("distinct actual selected generated pointer helper/statistics and concrete lower declarations")};generated[pointer.generated.origin]=pointer.Generated;generated[pointer.stats.origin]=pointer.Stats;byID[pointer.Provider.Declaration]=pointer.provider}}}
 }
 seen:=map[string]bool{}
 for _,shell:=range d.HandShells{
  descriptor,ok:=handDescriptors[shell.Declaration];row:=byID[shell.Declaration]
  if !ok||row==nil||shell.SourceABI!=descriptor.ABISHA256||seen[shell.Declaration]||shell.Symbol==0||int(shell.Symbol)>=len(p.Symbols)||p.Symbols[shell.Symbol].Object!=row.origin{return fail("actual exact combined hand ABI source descriptor")}
  f:=p.Function(shell.Symbol);inst:=b.Graph.Instance(shell.Instance)
  if f==nil||inst==nil||inst.External||inst.InitOwner||inst.Origin!=row.origin||f.Instance!=inst.ID||f.Decl!=row.decl||
   b.Graph.archiveCutObservation.seen[f.Instance]!=shell.Declaration||f.ManualAdapter!=0||len(f.Blocks)!=2||len(f.Blocks[1].Instrs)!=0||
   len(f.Params)!=len(shell.Params)||len(f.Results)!=len(shell.Results){return fail("actual pristine combined selected hand shell")}
  if f.Receiver==0{if shell.Receiver!=0{return fail("actual checked receiverless hand shell")}}else if int(f.Receiver)>=len(p.Symbols)||p.Symbols[f.Receiver].Type!=shell.Receiver{return fail("actual checked receiver carrier")}
  for j,id:=range f.Params{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type!=shell.Params[j]{return fail("actual hand parameter carrier")}}
  for j,id:=range f.Results{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type!=shell.Results[j]{return fail("actual hand result carrier")}}
  seen[shell.Declaration]=true
  actual:=typedIROwnedArchiveLibraryBoundHand{descriptor,*row,shell,f}
  if projected!=nil&&shell.Declaration==projected.Lower.Declaration{if projectedLower!=nil||f.Instance!=combined.ProjectedActive.Lower.Target{return fail("actual unique projected lower carrier shell")};projectedLower=&actual}else if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend==nil&&shell.Declaration==projected.Get.Lower.Declaration{if projectedGetLower!=nil||d.ProjectedGetChildIR==nil||f.Instance!=d.ProjectedGetChildIR.Lower{return fail("actual unique nil-only Get lower carrier shell")};projectedGetLower=&actual}else if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil&&shell.Declaration==projected.Get.GetAppend.Lookup.Declaration{if projectedGetAppendLookup!=nil||d.ProjectedGetAppendIR==nil||f.Instance!=d.ProjectedGetAppendIR.LookupTuple.Method.Target{return fail("actual unique GetAppend six-result lookup shell")};projectedGetAppendLookup=&actual}else if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil&&projected.Get.GetAppend.PointerAppend==nil&&shell.Declaration==projected.Get.GetAppend.Pointer.Declaration{if projectedGetAppendPointer!=nil||d.ProjectedGetAppendIR==nil||f.Instance!=d.ProjectedGetAppendIR.PointerTail.Method.Target{return fail("actual unique GetAppend selected-pointer shell")};projectedGetAppendPointer=&actual}else if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil&&projected.Get.GetAppend.PointerAppend!=nil&&shell.Declaration==projected.Get.GetAppend.PointerAppend.Provider.Declaration{if projectedPointerAppendProvider!=nil||combined.ProjectedPointerAppendActive==nil||f.Instance!=combined.ProjectedPointerAppendActive.ConcreteProvider{return fail("actual unique selected concrete interface appender shell")};projectedPointerAppendProvider=&actual}else{carrier.Hand=append(carrier.Hand,actual)}
 }
 if len(seen)!=len(handDescriptors)||(projected!=nil)!=(projectedLower!=nil)||(projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend==nil)!=(projectedGetLower!=nil)||(projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil)!=(projectedGetAppendLookup!=nil)||(projectedGetAppendLookup!=nil)!=(projectedGetAppendPointer!=nil||projectedPointerAppendProvider!=nil)||projectedGetAppendPointer!=nil&&projectedPointerAppendProvider!=nil{return fail("every explicit actual hand row and projected lowers same actual shell")}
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
 out:=&typedIROwnedArchivedRunnableBinding{source:source,program:p,bindings:b,planner:q,combined:combined.candidate,input:input,experiment:experiment,
 regeneration:regeneration,projected:combined.ProjectedRoots,projectedLower:projectedLower,projectedGetLower:projectedGetLower,projectedGetAppendLookup:projectedGetAppendLookup,projectedGetAppendPointer:projectedGetAppendPointer,projectedPointerAppendProvider:projectedPointerAppendProvider,observation:combined,carriers:carrier,globals:combined.Globals,schedule:schedule,boolStartup:combined.boolPlan,errors:combined.Errors,singleView:combined.SingleViewIR}
 if !typedIROwnedArchivedRunnableIRScope(out,p,b,source){return fail("complete actual final runnable proof pointer identity")}
 return out,nil
}
