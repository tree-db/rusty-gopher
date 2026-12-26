package compiler

// Rejoin the actual provisional checked entry graph, actual original
// source ABI and explicit compile-only input before a future private
// library emitter. This is not runtime terminal or startup authority.
import(
 "bytes"
 "fmt"
 "go/types"
 "reflect"
 "sort"
)

type typedIROwnedArchiveLibraryBoundHand struct{
 Descriptor typedIROwnedArchiveLibraryOperation `json:"operation"`
 Source typedIRDiagnosticDeclaration `json:"source"`
 Shell typedIROwnedV12EntryManualShell `json:"checked_shell"`
 function *IRFunction
}
type typedIROwnedArchiveLibraryBinding struct{
 Hand []typedIROwnedArchiveLibraryBoundHand `json:"hand"`
 Generated []typedIRDiagnosticDeclaration `json:"generated"`
 Startup []typedIROwnedV11StartupObservation `json:"startup_inventory_unexecuted"`
 Status string `json:"status"`
 ObservedByteIR []*typedIROwnedV11ObservedByteIRReport `json:"observed_owned_byte_ir"`
 ByteInputIR *typedIROwnedV11ByteInputIRReport `json:"visible_byte_input_ir"`
 ReadonlyConsumerIR []typedIROwnedV11ReadonlyConsumerIRObservation `json:"readonly_consumer_ir"`
 SingleViewIR []*typedIROwnedArchivedSingleViewIRProof `json:"single_view_entry_only_ir"`
 Projection *typedIROwnedProjectionSource `json:"projection_source"`
 RequiredErrorRoots []typedIRArchivedOwnedRequiredErrorRoot `json:"required_error_roots_uninitialized"`
 inputs *typedIROwnedArchiveLibraryInputs
 source *IRProgram
 scratch *IRProgram
 bindings *typedIRInstanceBindings
 planner *typedIRInterfacePlanner
 dynamic *typedIROwnedV12EntryDynamicReport
}

func typedIROwnedArchiveLibraryBind(input *typedIROwnedArchiveLibraryInputs,p *IRProgram,observed *typedIROwnedV11CutRefusal)(*typedIROwnedArchiveLibraryBinding,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryBinding,error){return nil,fmt.Errorf("unproved actual archived compile-only binding: %s",reason)}
 if input==nil||p==nil||p.ownedV7==nil||p.ownedV7.program!=nil||!p.ownedV7.archiveSourceIntent()||
 p.archiveSource==nil||observed==nil||observed.Source==nil||len(observed.Source.Refusals)!=0||
 observed.EntryDynamic==nil||observed.EntryDynamic.Status!="actual_provisional_dynamic_entry_cfg_bound_not_executable"||
 observed.EntryDynamic.IR==nil||observed.EntryDynamic.IR.Status!="complete_entry_cfg_observation_not_execution"||
 observed.EntryDynamic.IR.scratch==nil||observed.EntryDynamic.IR.bindings==nil||observed.EntryDynamic.planner==nil||
 observed.EntryDynamic.SourceLayout==nil||observed.EntryDynamic.IRLayout==nil{return fail("actual checked archive source and complete provisional terminal/derived entry IR")}
 if err:=input.recheck();err!=nil{return nil,err}
 if !bytes.Equal(input.sourceManifest,p.ownedV7.raw)||input.sourcePath!=p.ownedV7.path&&input.sourcePath!=p.ownedV7.archiveResourceManifestPath{return fail("same exact actual original resource manifest")}
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 r:=observed.EntryDynamic;scratch,b,q:=r.IR.scratch,r.IR.bindings,r.planner
 if b.Program!=scratch||b.Graph==nil||b.Graph.selectedSourceProgram!=p||b.Graph.archiveCutObservation==nil||
 !b.Graph.archiveCutObservation.entryOnly||b.Graph.archiveCutObservation.dynamicRoots==nil||b.Graph.manualPlan!=nil||
 b.Graph.expanded!=len(b.Graph.instances)||q.program!=scratch||q.familyBindings!=b||
 scratch.archiveDisposableTerminal==nil||scratch.archiveDisposableTerminal.graph!=b.Graph||
 scratch.archiveDisposableTerminal.selection!=b.Graph.archiveCutObservation.dynamicRoots||
 observed.EntryDynamic.SourceLayout.program!=p||observed.EntryDynamic.SourceLayout.graph!=b.Graph{return fail("same actual disposable terminal/graph/planner credential")}
 out:=&typedIROwnedArchiveLibraryBinding{Hand:[]typedIROwnedArchiveLibraryBoundHand{},Generated:[]typedIRDiagnosticDeclaration{},
 Startup:append([]typedIROwnedV11StartupObservation(nil),observed.Source.Startup...),Status:"actual_compile_only_source_and_shell_binding_not_executable",
 inputs:input,source:p,scratch:scratch,bindings:b,planner:q,dynamic:r}
 if len(out.Startup)==0{return fail("complete original checked/opaque startup inventory retained unexecuted")}
 if observed.Projection==nil||observed.Projection.program!=p{return fail("actual exact projected constructor source proof")}
 out.Projection=observed.Projection
 roots,e:=typedIRArchivedOwnedRequiredErrorRoots(p,&input.source);if e!=nil{return nil,e}
 if len(roots)!=len(input.source.ErrorRoots)||!reflect.DeepEqual(roots,observed.RequiredErrorRoots){return fail("same exact required original source error roots")}
 out.RequiredErrorRoots=roots
 if observed.EntryHandles==nil||observed.EntryHandles.Status!="checked_disposable_entry_handle_ir_observer_only"||len(observed.ObservedByteResults)==0||observed.ByteInputSources==nil||observed.SingleViewSources==nil||
 len(observed.SingleViewSources.Observations)==0{return fail("actual selected generated entry handle, byte and view source/IR observations")}
 for _,source:=range observed.ObservedByteResults{
  proof,e:=typedIROwnedV11ObservedByteResultIRFor(p,r.IR,source);if e!=nil{return nil,e}
  out.ObservedByteIR=append(out.ObservedByteIR,proof)
 }
 byteInput,e:=typedIROwnedV11ByteInputIRFor(p,r.IR,observed.ByteInputSources);if e!=nil{return nil,e}
 out.ByteInputIR=byteInput
 consumers,e:=typedIROwnedV11ObserveReadonlyConsumerIR(r.IR,observed.ObservedByteResults);if e!=nil{return nil,e}
 if len(consumers)==0{return fail("actual readonly consumer rejoin")}
 for _,consumer:=range consumers{if consumer.Status!="checked_entry_readonly_consumer_ir_only"{return fail("actual readonly consumer IR refused: "+consumer.Detail)}}
 out.ReadonlyConsumerIR=consumers
 for _,source:=range observed.SingleViewSources.Observations{
  if source.Proof==nil{return fail("actual selected archived single-view source proof")}
  proof,e:=typedIROwnedArchivedSingleViewIREntryObservation(scratch,b,source.Proof,r.dispatch);if e!=nil{return nil,e}
  if proof==nil||proof.Policy!="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"{return fail("actual selected single-view entry-only IR policy")}
  out.SingleViewIR=append(out.SingleViewIR,proof)
 }
 owner,e:=typedIROwnedV11CheckedNamed(p,input.source.Resource.Package,input.source.Resource.Type);if e!=nil{return nil,e}
 child,e:=typedIROwnedV11CheckedNamed(p,input.source.Child.Package,input.source.Child.Type);if e!=nil{return nil,e}
 var terminalCount int
 for _,t:=range scratch.Types[1:]{
  if t.Go==owner||t.Go==child{if t.Kind!=IRTypeNamed||t.Underlying!=0{return fail("actual selected nominal terminal IR row")};terminalCount++}
 }
 if terminalCount!=2{return fail("actual exact two opaque nominal terminals")}
 seen:=map[string]bool{};generated:=map[*types.Func]string{};byID:=map[string]*typedIRDiagnosticDeclaration{}
 for _,op:=range input.source.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(p,owner,child,op);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||now.ID!=op.ID||now.ABISHA256!=op.ABISHA256||byID[op.ID]!=nil{return fail("actual exact original source/ABI")}
  byID[op.ID]=row
  if op.Mode=="generated_method"{generated[row.origin]=op.ID}
 }
 for _,shell:=range r.HandShells{
  descriptor,ok:=input.byID[shell.Declaration]
  source:=byID[shell.Declaration]
  if !ok||source==nil||shell.SourceABI!=descriptor.ABISHA256||seen[shell.Declaration]||shell.Symbol==0||int(shell.Symbol)>=len(scratch.Symbols)||scratch.Symbols[shell.Symbol].Object!=source.origin{return fail("exact explicit actual hand shell ABI")}
  f:=scratch.Function(shell.Symbol);inst:=b.Graph.Instance(shell.Instance)
  if f==nil||inst==nil||inst.External||inst.InitOwner||inst.Origin!=source.origin||f.Instance!=inst.ID||f.Decl!=source.decl||
  b.Graph.archiveCutObservation.seen[f.Instance]!=shell.Declaration||f.ManualAdapter!=0||len(f.Blocks)!=2||len(f.Blocks[1].Instrs)!=0||
  len(f.Params)!=len(shell.Params)||len(f.Results)!=len(shell.Results){return fail("actual pristine selected hand function shell")}
  if f.Receiver==0{if shell.Receiver!=0{return fail("actual constructor receiver shape")}}else if int(f.Receiver)>=len(scratch.Symbols)||scratch.Symbols[f.Receiver].Type!=shell.Receiver{return fail("actual checked receiver carrier")}
  for j,id:=range f.Params{if id==0||int(id)>=len(scratch.Symbols)||scratch.Symbols[id].Type!=shell.Params[j]{return fail("actual checked parameter carrier")}}
  for j,id:=range f.Results{if id==0||int(id)>=len(scratch.Symbols)||scratch.Symbols[id].Type!=shell.Results[j]{return fail("actual checked result carrier")}}
  seen[shell.Declaration]=true
  out.Hand=append(out.Hand,typedIROwnedArchiveLibraryBoundHand{descriptor,*source,shell,f})
 }
 if len(seen)!=len(input.byID){return fail("every explicit original hand source row has an actual checked shell")}
 for _,f:=range scratch.Functions{
  if f==nil||f.InitOwner||f.Closure!=0||f.Instance==0{return fail("actual generated library function roster")}
  if b.Graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  inst:=b.Graph.Instance(f.Instance)
  if inst==nil||inst.External||inst.Origin==nil||f.Decl==nil||f.File==0||len(f.Blocks)<2{return fail("actual original generated CFG body")}
  if e:=verifyTypedIRFunction(scratch,f);e!=nil{return nil,e}
  row,e:=typedIRDiagnosticDeclarationFor(p,f.File,f.Decl);if e!=nil{return nil,e}
  if want:=generated[inst.Origin];want!=""{if row.ID!=want{return fail("actual original generated selected member identity")};delete(generated,inst.Origin)}
  out.Generated=append(out.Generated,row)
 }
 if len(generated)!=0||len(out.Generated)==0{return fail("every selected original generated method has an actual lowered CFG")}
 sort.Slice(out.Hand,func(i,j int)bool{return out.Hand[i].Source.ID<out.Hand[j].Source.ID})
 sort.Slice(out.Generated,func(i,j int)bool{return out.Generated[i].ID<out.Generated[j].ID})
 return out,nil
}
