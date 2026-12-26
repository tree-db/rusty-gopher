package compiler

// Actual typed CFG renderer for the checked nil-only GetAppend child.
// Ordinary Go slice/error/len/cap/make/copy instructions are kept by
// their common renderer. Only the exact checked projected receiver
// sample, bound lower call and its raw bytes result are substituted.
// Final explicit material binding must prove lower source paths and
// same actual capacity/provider before this private helper is used.
import(
 "bytes"
 "fmt"
 "reflect"
 "strconv"
 "strings"
 "go/types"
)

type typedIRProjectedNilAppendGetRustReceipt struct{
 Function IRInstanceID `json:"actual_generated_projected_get_instance"`
 Lower IRInstanceID `json:"actual_projected_nil_only_lower_instance"`
 NilDestination IRValueID `json:"actual_checked_literal_nil_destination"`
 MissingRoot IRSymbolID `json:"actual_original_missing_root_symbol"`
 ValueMaximum int `json:"actual_raw_value_upper_bound"`
 CapacityClassSHA256 string `json:"actual_pinned_capacity_classes_sha256"`
 LowerAdapter string `json:"actual_emitted_nil_only_lower_adapter"`
 LowerAdapterRustSHA256 string `json:"actual_emitted_nil_only_lower_adapter_sha256"`
 LowerAdapterRustBytes int `json:"actual_emitted_nil_only_lower_adapter_bytes"`
 ActualGeneratedLower bool `json:"actual_generated_lower,omitempty"`
 RustSHA256 string `json:"actual_emitted_rust_sha256"`
}
func typedIRProjectedNilAppendGetRustFor(e irRustEmitter,owner *typedIRArchivedGuardedOwnerProjectionIR,proof *typedIRArchivedNilAppendGetIR,
 profile *typedIRArchivedNilByteSpreadCapacity,missingRoot *typedIRArchivedCheckedSingletonErrorIR,
 stateModule,stateType,providerModule,providerFunction,providerEnum string,keyMaximum,valueMaximum int)(string,*typedIRProjectedNilAppendGetRustReceipt,error){
 return typedIRProjectedNilAppendGetRustCore(e,owner,proof,profile,missingRoot,nil,nil,stateModule,stateType,providerModule,providerFunction,providerEnum,keyMaximum,valueMaximum)
}
func typedIRProjectedNilAppendGetNeutralRustFor(e irRustEmitter,owner *typedIRArchivedGuardedOwnerProjectionIR,proof *typedIRArchivedNilAppendGetIR,
 profile *typedIRArchivedNilByteSpreadCapacity,missingRoot,otherRoot *typedIRArchivedCheckedSingletonErrorIR,direct *typedIRArchivedNilAppendDirectLowerSource,
 stateModule,stateType,providerModule,providerFunction,providerEnum string,keyMaximum,valueMaximum int)(string,*typedIRProjectedNilAppendGetRustReceipt,error){
 if direct==nil||otherRoot==nil{return "",nil,fmt.Errorf("missing distinct actual ordinary neutral direct lower source and error role")}
 return typedIRProjectedNilAppendGetRustCore(e,owner,proof,profile,missingRoot,otherRoot,direct,stateModule,stateType,providerModule,providerFunction,providerEnum,keyMaximum,valueMaximum)
}
func typedIRProjectedNilAppendGetRustCore(e irRustEmitter,owner *typedIRArchivedGuardedOwnerProjectionIR,proof *typedIRArchivedNilAppendGetIR,
 profile *typedIRArchivedNilByteSpreadCapacity,missingRoot,otherRoot *typedIRArchivedCheckedSingletonErrorIR,direct *typedIRArchivedNilAppendDirectLowerSource,
 stateModule,stateType,providerModule,providerFunction,providerEnum string,keyMaximum,valueMaximum int)(string,*typedIRProjectedNilAppendGetRustReceipt,error){
 fail:=func(reason string)(string,*typedIRProjectedNilAppendGetRustReceipt,error){return "",nil,fmt.Errorf("unproved actual projected nil-append Get Rust: %s",reason)}
 if owner==nil||owner.Bytes==nil||owner.Delegate==nil||proof==nil||proof.frame==nil||proof.checked==nil||proof.SourceAuthority||
 proof.source!=owner.source||proof.program!=owner.program||proof.bindings!=owner.bindings||e.p!=proof.program||e.interfaces==nil||
 proof.frame.Instance!=owner.Delegate.Target||proof.frame.Symbol!=owner.Delegate.TargetSymbol||e.p.Function(proof.frame.Symbol)!=proof.frame||
 keyMaximum<=0||keyMaximum>64*1024*1024||valueMaximum<=0||valueMaximum>64*1024*1024{return fail("same actual checked bytes owner, child and lower request")}
 for _,name:=range []string{stateModule,stateType,providerModule,providerFunction,providerEnum}{if !typedIROwnedLifecycleRustIdent(name){return fail("explicit actual Rust state/provider identifier")}}
 neutral:=direct!=nil
 q:=proof.bindings.Graph
 if q==nil{return fail("actual checked nil-only lower graph")}
 lower:=q.Instance(proof.Lower)
 if lower==nil||lower.Origin!=proof.checked.operation{return fail("actual selected nil-only lower source instance")}
 lowerID:=""
 generatedPlan:=proof.generatedLower
 if neutral{
  if proof.source!=proof.program||proof.program!=e.p||e.archiveRunnable!=nil||e.archiveLibrary!=nil||q.archiveCutObservation!=nil||q.manualPlan!=nil||
   direct.SourceAuthority||direct.origin!=lower.Origin||direct.declaration!=lower.Decl||lower.External||otherRoot==nil{return fail("actual distinct ordinary neutral direct nil-spread source scope")}
  pkg,fid,decl,er:=typedIROwnedLifecycleSource(proof.source,lower.Origin);if er!=nil{return "",nil,er}
  row,er:=typedIRDiagnosticDeclarationFor(proof.source,fid,decl);if er!=nil{return "",nil,er};lowerID=row.ID
  again,er:=typedIRArchivedNilAppendDirectLowerSourceFor(pkg.Info,decl,lower.Origin);if er!=nil{return "",nil,er};if !reflect.DeepEqual(again,direct){return fail("same actual neutral direct lower source proof")}
 }else{
  if otherRoot!=nil||!typedIROwnedArchivedCombinedIRScope(proof.program,proof.bindings,proof.source)||e.archiveRunnable==nil||
   !typedIROwnedArchivedRunnableIRScope(e.archiveRunnable,proof.program,proof.bindings,proof.source){return fail("same final actual archived projected runtime binding")}
  runnable:=e.archiveRunnable
  if runnable.combined==nil||runnable.combined.projected==nil||runnable.combined.projected.Get==nil||runnable.combined.getGuardIR!=owner||runnable.combined.getChildIR!=proof{return fail("same final actual additive bytes source/IR binding")}
  get:=runnable.combined.projected.Get
  if get.input==nil||get.input.spec==nil||get.LowerCapacity==nil||get.LowerCapacity.Capacity!=profile{return fail("same actual checked original nil-only lower source capacity profile")}
  hp:=get.input.spec.HandProvider
  if hp.Module!=providerModule||hp.Function!=providerFunction||hp.ResultEnum!=providerEnum||hp.Maximum!=keyMaximum||get.ValueMaximum!=valueMaximum{return fail("same exact prior explicit lower descriptor and byte bounds")}
  if q.archiveCutObservation==nil{return fail("actual explicit selected lower source")}
  if get.GetAppend==nil{
   if generatedPlan!=nil||!get.LowerCapacity.matchesActual(proof.source,proof.program,proof.bindings,proof){return fail("actual exact old nil-only selected lower shell capacity")}
   lowerID=q.archiveCutObservation.seen[proof.Lower];if lowerID==""{return fail("actual explicit selected lower source shell")}
  }else{
   whole:=runnable.combined.getAppendIR
   if generatedPlan!=get.GetAppend||whole==nil||whole.Caller!=proof.Lower||whole.frame==nil||whole.frame.Decl!=lower.Decl||q.archiveCutObservation.seen[proof.Lower]!=""{return fail("same exact generated GetAppend child frame")}
   if generatedPlan.PointerAppend==nil{
    if !get.LowerCapacity.matchesActualGenerated(proof.source,proof.program,proof.bindings,proof,whole,generatedPlan){return fail("same actual generated GetAppend with two raw lower capacity proofs")}
   }else{
    // Rejoin the same checked conditional pointer successor already
    // bound by the final actual runnable credential; no nil fallback
    // to the obsolete selected pointer helper hand contract.
    active:=runnable.observation.ProjectedPointerAppendActive
    if active==nil||runnable.experiment.ProjectedPointerAppendActive!=active||runnable.combined.pointerAppendIR==nil||active.proof!=runnable.combined.pointerAppendIR||active.plan!=generatedPlan.PointerAppend||
     !get.LowerCapacity.matchesActualGeneratedPointer(proof.source,proof.program,proof.bindings,proof,whole,generatedPlan,active){return fail("same actual generated GetAppend child and conditional pointer successor capacity proof")}
   }
  }
 }
 var fresh *typedIRArchivedNilAppendGetIR;var err error
 if generatedPlan==nil{fresh,err=typedIRArchivedNilAppendGetIRFor(proof.source,proof.program,proof.bindings,proof.checked,lowerID,neutral)}else{fresh,err=typedIRArchivedNilAppendGetGeneratedIRFor(proof.source,proof.program,proof.bindings,proof.checked,generatedPlan)}
 if err!=nil{return "",nil,err};if !reflect.DeepEqual(fresh,proof){return fail("same recomputed actual nil-only Get CFG")}
 if profile==nil||profile.source!=proof.source||profile.Maximum!=valueMaximum||profile.CapacityAuthority{return fail("exact actual pinned default nil-spread source profile")}
 current,err:=typedIRArchivedNilByteSpreadCapacityFor(proof.source,valueMaximum)
 if err!=nil{return "",nil,err};if !reflect.DeepEqual(current,profile){return fail("same current physical default capacity source profile")}
 parts:=[]string{};for _,n:=range profile.SizeClasses{parts=append(parts,strconv.Itoa(n))}
 classBytes:=[]byte("pub const GO_CLASSES:&[usize]=&["+strings.Join(parts,",")+"];\n")
 if len(parts)==0||!bytes.Equal(classBytes,e.archiveRunnableClasses){return fail("same exact actually emitted Go class table bytes")}
 f:=proof.frame;e.fn=f
 if err:=verifyTypedIRFunction(e.p,f);err!=nil{return "",nil,err}
 if f.Receiver==0||len(f.Params)!=1||len(f.Results)!=2||proof.Call.Block==0||int(proof.Call.Block)>=len(f.Blocks)||proof.Call.Instruction<0||
 proof.Call.Instruction>=len(f.Blocks[proof.Call.Block].Instrs){return fail("actual generated Get byte argument, result and lower call")}
 call:=f.Blocks[proof.Call.Block].Instrs[proof.Call.Instruction]
 if call.Op!=IRCall||call.Callee!=proof.MethodValue||call.Instance!=0||call.Symbol!=0||call.Receiver!=IRReceiverNone||
 !reflect.DeepEqual(call.Inputs,[]IRValueID{proof.Key,proof.NilDestination})||!reflect.DeepEqual(call.Results,[]IRValueID{proof.LowerBytes,proof.LowerError}){return fail("actual exact original key and nil-only bound lower call")}
 type point struct{block IRBlockID;index int}
 producers:=map[IRValueID]point{}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,v:=range op.Results{if v==0||producers[v].block!=0{return fail("actual unique SSA producer")};producers[v]=point{block.ID,j}}}}
 mp,rp:=producers[proof.MethodValue],producers[proof.Receiver]
 if mp.block!=proof.Method.Block||mp.index!=proof.Method.Instruction||mp.block!=proof.Call.Block||mp.index>=proof.Call.Instruction||rp.block!=mp.block||rp.index>=mp.index{return fail("actual prior same-block receiver and MethodRef")}
 method:=f.Blocks[mp.block].Instrs[mp.index];sample:=f.Blocks[rp.block].Instrs[rp.index]
 if method.Op!=IRMethodRef||method.Instance!=proof.Lower||method.Symbol!=proof.bindings.functions[proof.Lower]||
 !reflect.DeepEqual(method.Inputs,[]IRValueID{proof.Receiver})||!reflect.DeepEqual(method.Results,[]IRValueID{proof.MethodValue})||
 !typedIRArchivedOwnerProjectionOneUse(f,proof.MethodValue,typedIRArchivedOwnerProjectionUse{proof.Call.Block,proof.Call.Instruction,"callee",0})||
 sample.Op!=IRLoad||len(sample.Places)!=1||!reflect.DeepEqual(sample.Results,[]IRValueID{proof.Receiver})||
 !typedIRArchivedOwnerProjectionOneUse(f,proof.Receiver,typedIRArchivedOwnerProjectionUse{mp.block,mp.index,"input",0}){return fail("actual sole projected receiver and method use")}
 receiverPlace,err:=e.place(sample.Places[0]);if err!=nil{return "",nil,err}
 if receiverPlace.Kind!=IRPlaceSymbol||receiverPlace.Symbol!=f.Receiver||receiverPlace.Parent!=0||receiverPlace.Base!=0||receiverPlace.Index!=0{return fail("same exact original projected child receiver")}
 if proof.LowerBytes==0||int(proof.LowerBytes)>=len(f.Values)||proof.LowerError==0||int(proof.LowerError)>=len(f.Values){return fail("actual lower pair value identities")}
 bytesID,errID:=f.Values[proof.LowerBytes].Type,f.Values[proof.LowerError].Type
 bytesType,err:=e.rustType(bytesID);if err!=nil{return "",nil,err}
 errType,err:=e.rustType(errID);if err!=nil{return "",nil,err}
 if bytesType!="crate::go_memory::Slice<u8>"||errType!="crate::go_interface::InterfaceValue"||!types.Identical(e.p.Types[errID].Go,types.Universe.Lookup("error").Type()){return fail("actual original bytes and builtin error carriers")}
 zeroBytes,err:=e.zero(bytesID);if err!=nil{return "",nil,err}
 zeroError,err:=e.zero(errID);if err!=nil{return "",nil,err}
 if missingRoot==nil||missingRoot.checked==nil||missingRoot.source!=proof.source||missingRoot.program!=proof.program||missingRoot.bindings!=proof.bindings||
 missingRoot.checked.variable!=owner.checked.bytesShape.spec.missing||missingRoot.OriginalStore.Symbol==0||int(missingRoot.OriginalStore.Symbol)>=len(e.p.Symbols){return fail("actual original missing singleton source/store proof")}
 root:=e.p.Symbols[missingRoot.OriginalStore.Symbol]
 if !root.Global||root.External||root.Object!=missingRoot.checked.variable||root.Type!=errID{return fail("same original selected singleton error global")}
 missing:=e.symbol(missingRoot.OriginalStore.Symbol)+".with(|slot| slot.load())"
 otherExpr:=""
 if otherRoot!=nil{if otherRoot.checked==nil||otherRoot.source!=proof.source||otherRoot.program!=proof.program||otherRoot.bindings!=proof.bindings||otherRoot.checked.variable==missingRoot.checked.variable||otherRoot.OriginalStore.Symbol==missingRoot.OriginalStore.Symbol||otherRoot.OriginalStore.Symbol==0||int(otherRoot.OriginalStore.Symbol)>=len(e.p.Symbols){return fail("distinct actual neutral other source error identity")};sym:=e.p.Symbols[otherRoot.OriginalStore.Symbol];if !sym.Global||sym.External||sym.Object!=otherRoot.checked.variable||sym.Type!=errID{return fail("same actual neutral other singleton store")};otherExpr=e.symbol(otherRoot.OriginalStore.Symbol)+".with(|slot| slot.load())"}
 state:="crate::"+stateModule+"::"+stateType
 keyID:=f.Params[0];keyRow,err:=e.symbolRow(keyID);if err!=nil{return "",nil,err}
 keyType,err:=e.rustType(keyRow.Type);if err!=nil{return "",nil,err}
 if keyType!=bytesType{return fail("same readonly key byte carrier")}
 results:=[]string{};for _,id:=range f.Results{row,e2:=e.symbolRow(id);if e2!=nil{return "",nil,e2};rt,e2:=e.rustType(row.Type);if e2!=nil{return "",nil,e2};results=append(results,rt)}
 if !reflect.DeepEqual(results,[]string{bytesType,errType}){return fail("actual Get result shape")}
 lowerSym:=proof.bindings.functions[proof.Lower];if lowerSym==0{return fail("actual nil-only lower symbol identity")}
 adapter:=""
 var lowerCode strings.Builder
 if generatedPlan==nil{
 adapter=e.unqualified(lowerSym)+"_nil_only_projected";if !typedIROwnedLifecycleRustIdent(adapter){return fail("actual derived private nil-only adapter name")}
 provider,enum:="crate::"+providerModule+"::"+providerFunction,"crate::"+providerModule+"::"+providerEnum
 fmt.Fprintf(&lowerCode,"pub(crate) fn %s(projected_owner: &crate::go_native_local_resource::LocalResourceProjectedRef<'_, %s>, key: &crate::go_memory::Slice<u8>) -> (%s, %s) {\n",adapter,state,bytesType,errType)
 fmt.Fprintf(&lowerCode,"let projected_lookup = projected_owner.with_state(|state| crate::go_native_visible_byte_input::with_visible_readonly_bytes(key, %dusize, |visible| %s(state, visible, %dusize))).expect(\"unsupported projected owner byte lookup\");\n",keyMaximum,provider,valueMaximum)
 lowerCode.WriteString("let projected_lookup = match projected_lookup { crate::go_native_owned_resource_lifecycle::Outcome::Success(observed) => observed, _ => panic!(\"unsupported projected lower bytes or byte budget\"), };\n")
 fmt.Fprintf(&lowerCode,"match projected_lookup { %s::Found{bytes, ..} => { assert!(bytes.len() <= %dusize, \"unsupported projected value bound\"); (%s.append_values(bytes, |old, len| { assert!(old == 0 && len <= %dusize, \"unsupported projected append capacity\"); crate::go_memory::qualified_heap_capacity(old, len, 1, false, crate::go_native_nil_copy_classes::GO_CLASSES) }), %s) }, %s::Missing{..} => (%s, %s), ",enum,valueMaximum,zeroBytes,valueMaximum,zeroError,enum,zeroBytes,missing)
 if otherExpr!=""{fmt.Fprintf(&lowerCode,"%s::Other => (%s, %s), ",enum,zeroBytes,otherExpr)}
 lowerCode.WriteString("_ => panic!(\"unsupported projected lower byte effect\"), }\n}\n")
 }
 var out strings.Builder
 out.WriteString(lowerCode.String())
 fmt.Fprintf(&out,"pub fn %s(projected_owner: crate::go_native_local_resource::LocalResourceProjectedRef<'_, %s>, mut %s: %s) -> %s {\n",e.unqualified(f.Symbol),state,e.local(keyID),keyType,irResultType(results))
 if init,handled,er:=e.memorySlotInit(keyID,e.local(keyID));er!=nil{return "",nil,er}else if handled{fmt.Fprintf(&out,"let mut %s = %s;\n",e.local(keyID),init)}
 seen:=map[IRSymbolID]bool{keyID:true,f.Receiver:true}
 for _,id:=range append(append([]IRSymbolID{},f.Results...),f.Locals...){
  if seen[id]{continue};seen[id]=true
  row,er:=e.symbolRow(id);if er!=nil{return "",nil,er}
  if row.Global||row.Type==f.Values[proof.Receiver].Type||row.Type==f.Values[proof.MethodValue].Type{return fail("unexpected projected receiver/callable or global local")}
  rt,er:=e.rustType(row.Type);if er!=nil{return "",nil,er};z,er:=e.zero(row.Type);if er!=nil{return "",nil,er}
  init,handled,er:=e.memorySlotInit(id,z);if er!=nil{return "",nil,er}
  if handled{fmt.Fprintf(&out,"let mut %s: crate::go_memory::Place<%s> = %s;\n",e.local(id),rt,init)}else{fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.local(id),rt,z)}
 }
 for _,v:=range f.Values[1:]{
  if v.ID==proof.Receiver||v.ID==proof.MethodValue{continue}
  if v.Type==f.Values[proof.Receiver].Type||v.Type==f.Values[proof.MethodValue].Type{return fail("additional projected receiver or bound callable value")}
  rt,er:=e.rustType(v.Type);if er!=nil{return "",nil,er};z,er:=e.zero(v.Type);if er!=nil{return "",nil,er}
  fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.value(v.ID),rt,z)
 }
 fmt.Fprintf(&out,"let mut pc: u32 = %d;\nloop { match pc {\n",f.Entry)
 calls:=0
 for _,block:=range f.Blocks[1:]{
  fmt.Fprintf(&out,"%d => {\n",block.ID)
  for j,op:=range block.Instrs{
   k:=point{block.ID,j};e.block,e.instructionIndex=block.ID,j
   if k==rp||k==mp{continue}
   if k==(point{proof.Call.Block,proof.Call.Instruction}){
    calls++
    fmt.Fprintf(&out,"assert!(%s.is_nil(), \"unsupported nonnil projected append destination\");\n",e.value(proof.NilDestination))
    if generatedPlan==nil{fmt.Fprintf(&out,"let (projected_bytes, projected_error) = %s(&projected_owner, &%s);\n",adapter,e.value(proof.Key))}else{fmt.Fprintf(&out,"let (projected_bytes, projected_error) = %s(&projected_owner, (%s).clone(), (%s).clone());\n",e.symbol(lowerSym),e.value(proof.Key),e.value(proof.NilDestination))}
    fmt.Fprintf(&out,"%s = projected_bytes;\n%s = projected_error;\n",e.value(proof.LowerBytes),e.value(proof.LowerError));continue
   }
   for _,v:=range append(append([]IRValueID{},op.Inputs...),op.Results...){if v==proof.Receiver||v==proof.MethodValue{return fail("escaping projected receiver or callable value")}}
   if op.Callee==proof.MethodValue||op.Callee==proof.Receiver{return fail("unexpected projected bound operation")}
   switch op.Op{case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRIsNil,IRLen,IRCap,IRBinary,IRConvert,IRComposite,IRMake,IRCopy:default:return fail(fmt.Sprintf("unsupported actual remaining projected Get CFG operation %d",op.Op))}
   code,er:=e.instruction(op);if er!=nil{return "",nil,er};out.WriteString(code);out.WriteByte('\n')
  }
  for _,v:=range block.Term.Inputs{if v==proof.Receiver||v==proof.MethodValue{return fail("escaping projected carrier terminator")}}
  code,er:=e.terminator(block.Term);if er!=nil{return "",nil,er};out.WriteString(code);out.WriteString("}\n")
 }
 out.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n} }\n}\n")
 if calls!=1{return fail("actual exactly one emitted nil-only lower call")}
 code:=out.String()
 lowerSHA:="";if generatedPlan==nil{lowerSHA=typedIRManualDigest([]byte(lowerCode.String()))}
 return code,&typedIRProjectedNilAppendGetRustReceipt{Function:f.Instance,Lower:proof.Lower,NilDestination:proof.NilDestination,MissingRoot:missingRoot.OriginalStore.Symbol,
 ValueMaximum:valueMaximum,CapacityClassSHA256:typedIRManualDigest(classBytes),LowerAdapter:adapter,LowerAdapterRustBytes:len(lowerCode.String()),LowerAdapterRustSHA256:lowerSHA,ActualGeneratedLower:generatedPlan!=nil,RustSHA256:typedIRManualDigest([]byte(code))},nil
}
