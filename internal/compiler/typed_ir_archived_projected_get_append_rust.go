package compiler

// Actual complete GetAppend CFG rendering for the checked nil-dst
// projection. The original branches, error returns, flag tests, stats
// argument evaluations and final spread remain the actual lowered
// instructions. Only the two exact provider calls and exact selected
// nil-spread operation are specialized. The private witness never
// becomes a source value, a returned record, or an escaping lease.
import (
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

type typedIRProjectedGetAppendRustReceipt struct{
 Function IRInstanceID `json:"actual_generated_get_append_instance"`
 Lookup IRInstanceID `json:"actual_selected_six_result_lower_instance"`
 Pointer IRInstanceID `json:"actual_selected_pointer_lower_instance"`
 Stats IRInstanceID `json:"actual_generated_disabled_stats_instance"`
 ResultTypes []IRTypeID `json:"actual_lookup_result_type_ids"`
 BlankResult IRValueID `json:"actual_discarded_revision_result"`
 RecordType IRTypeID `json:"actual_forwarded_nominal_record_type"`
 MissingRoot IRSymbolID `json:"actual_original_missing_root_symbol"`
 FinalAppend typedIRArchivedNilAppendGetIRPoint `json:"actual_final_nil_spread"`
 WitnessPrivate bool `json:"private_single_use_pointer_witness_not_go_value"`
 ActualGeneratedPointerLower bool `json:"actual_generated_pointer_lower,omitempty"`
 ValueMaximum int `json:"actual_raw_value_upper_bound"`
 RustSHA256 string `json:"actual_emitted_rust_sha256"`
}

// This private common emitter is called only by the prospective explicit
// provider-bound route and the separate actual ordinary neutral component.
// The final archive route must rejoin its selected source/capacity/provider
// proof before using it; the neutral route has a distinct actual graph.
func typedIRProjectedGetAppendRustCore(e irRustEmitter,proof *typedIRArchivedGetAppendProjectedIR,
 capacity *typedIRArchivedNilByteSpreadCapacity,missingRoot,otherRoot *typedIRArchivedCheckedSingletonErrorIR,
 lower typedIRProjectedGetAppendLowerRust)(string,*typedIRProjectedGetAppendRustReceipt,error){
 fail:=func(reason string)(string,*typedIRProjectedGetAppendRustReceipt,error){return "",nil,fmt.Errorf("unproved actual projected GetAppend Rust: %s",reason)}
 if proof==nil||proof.SourceAuthority||proof.Status!="checked_actual_projected_get_append_source_ir_no_provider_authority"||
 proof.source==nil||proof.p==nil||proof.bindings==nil||proof.frame==nil||proof.LookupTuple==nil||proof.PointerTail==nil||proof.ForwardedRecord==nil||
 e.p!=proof.p||e.interfaces==nil||proof.bindings.Program!=proof.p||proof.frame.Instance!=proof.Caller||
 proof.neutral!=lower.neutral||!lower.check()||proof.bindings.Graph==nil||e.p.Function(proof.frame.Symbol)!=proof.frame{
  return fail("same actual checked frame, tuple, record and explicit provider scope")
 }
 f:=proof.frame;e.fn=f
 if f.Receiver==0||len(f.Params)!=2||len(f.Results)!=2||f.Params[1]!=proof.DestinationSlot||
 len(proof.LookupTuple.Method.ResultTypes)!=6||proof.LookupTuple.BlankIndex!=3||proof.LookupTuple.Slots[3]!=0{
  return fail("actual exactly two byte parameters, result pair and six-result lookup")
 }
 recordID:=proof.LookupTuple.Method.ResultTypes[1];revisionID:=proof.LookupTuple.Method.ResultTypes[3]
 if recordID==0||int(recordID)>=len(e.p.Types)||revisionID==0||int(revisionID)>=len(e.p.Types){return fail("actual checked record/revision types")}
 recordNamed,ok:=e.p.Types[recordID].Go.(*types.Named);if !ok{return fail("actual forwarded named source record")}
 flagSpec:=&typedIRArchivedNilAppendCapacitySpec{PointerFlag:proof.PointerFlag,TombstoneFlag:proof.TombstoneFlag}
 var generatedPointer []*typedIRArchivedProjectedPointerAppendPlan
 if proof.generatedPointer!=nil{if proof.neutral||lower.neutral{return fail("generated original pointer successor is not neutral")};generatedPointer=append(generatedPointer,proof.generatedPointer)}
 fresh,err:=typedIRArchivedGetAppendProjectedIRFor(proof.source,proof.p,proof.bindings,f,proof.lookup,proof.pointer,proof.stats,proof.missing,proof.statsGuard,recordNamed,e.p.Types[revisionID].Go,flagSpec,proof.neutral,generatedPointer...)
 if err!=nil{return "",nil,err};if !reflect.DeepEqual(fresh,proof){return fail("recomputed complete actual original GetAppend CFG")}
 if missingRoot==nil||missingRoot.checked==nil||missingRoot.checked.variable!=proof.missing||missingRoot.OriginalStore.Symbol!=proof.MissingSlot{return fail("same actual selected original missing global")}
 missing,err:=typedIRProjectedGetAppendRootRust(e,proof.source,proof.bindings,missingRoot);if err!=nil{return "",nil,err}
 other:=""
 if lower.neutral{
  if otherRoot==nil||otherRoot.checked==nil||otherRoot.checked.variable==proof.missing||otherRoot.OriginalStore.Symbol==proof.MissingSlot{return fail("distinct exact original neutral error role")}
  other,err=typedIRProjectedGetAppendRootRust(e,proof.source,proof.bindings,otherRoot);if err!=nil{return "",nil,err}
 }else if otherRoot!=nil{return fail("no invented source error role in archive")}
 grow,err:=typedIRProjectedGetAppendCapacityRust(e,proof.source,capacity,lower.valueMaximum);if err!=nil{return "",nil,err}
 record,err:=typedIRProjectedGetAppendRecordRustFor(e,proof.LookupTuple,proof.PointerTail,proof.ForwardedRecord,1,1);if err!=nil{return "",nil,err}
 lookupCode,err:=typedIRProjectedGetAppendLookupRust(e,proof.LookupTuple,record,lower,grow,missing,other,proof.PointerFlag,proof.TombstoneFlag);if err!=nil{return "",nil,err}
 var pointerCode string
 if proof.generatedPointer==nil{pointerCode,err=typedIRProjectedGetAppendPointerRust(e,proof.PointerTail,record,lower,grow);if err!=nil{return "",nil,err}}else{
  next:=proof.generatedPointer;site:=proof.PointerTail.Method
  sym:=proof.bindings.functions[site.Target];target:=proof.p.Function(sym)
  if next.source!=proof.source||next.SourceAuthority||next.generated==nil||target==nil||target.Instance!=site.Target||target.Decl!=next.generated.decl||proof.bindings.Graph.archiveCutObservation.seen[site.Target]!=""||len(site.Arguments)!=3||len(site.Results)!=2{return fail("same actual generated original pointer helper tail call and source frame")}
  key,ptr,dst:=e.value(site.Arguments[0]),e.value(site.Arguments[1]),e.value(site.Arguments[2])
  pointerCode=fmt.Sprintf("assert!(%s.is_nil(), \"unsupported projected pointer destination\");\nlet projected_witness = projected_pointer_witness.take().expect(\"missing exact selected pointer witness\");\nlet (projected_bytes, projected_error) = %s(projected_owner, (%s).clone(), (%s).clone(), (%s).clone(), projected_witness);\n%s = projected_bytes;\n%s = projected_error;\n",dst,e.symbol(sym),key,ptr,dst,e.value(site.Results[0]),e.value(site.Results[1]))
 }
 if err:=verifyTypedIRFunction(e.p,f);err!=nil{return "",nil,err}
 type point struct{block IRBlockID;index int}
 producers:=map[IRValueID]point{}
 for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,v:=range i.Results{if v==0||producers[v].block!=0{return fail("actual unique SSA producer")};producers[v]=point{b.ID,j}}}}
 skip:=map[point]bool{};skipValues:=map[IRValueID]bool{};skipTypes:=map[IRTypeID]bool{}
 callPoints:=[]point{}
 for _,site:=range []*typedIRCheckedTupleMethodSite{&proof.LookupTuple.Method,&proof.PointerTail.Method}{
  if site.frame!=f||site.p!=e.p||site.bindings!=proof.bindings||site.Receiver==0||site.MethodValue==0||int(site.Receiver)>=len(f.Values)||int(site.MethodValue)>=len(f.Values){return fail("same actual private bound lookup/pointer method sites")}
  r,m:=producers[site.Receiver],producers[site.MethodValue]
  cp:=point{site.Call.Block,site.Call.Instruction}
  if r.block!=cp.block||m.block!=cp.block||r.index>=m.index||m.index>=cp.index||m!=(point{site.Method.Block,site.Method.Instruction})||skip[r]||skip[m]{return fail("exact private receiver and method-ref producers")}
  sample,method:=f.Blocks[r.block].Instrs[r.index],f.Blocks[m.block].Instrs[m.index]
  if sample.Op!=IRLoad||method.Op!=IRMethodRef||method.Instance!=site.Target||!reflect.DeepEqual(method.Inputs,[]IRValueID{site.Receiver})||!reflect.DeepEqual(method.Results,[]IRValueID{site.MethodValue}){return fail("same actual private receiver and method-ref instructions")}
  skip[r],skip[m]=true,true;skipValues[site.Receiver],skipValues[site.MethodValue]=true,true
  skipTypes[f.Values[site.Receiver].Type],skipTypes[f.Values[site.MethodValue].Type]=true,true
  callPoints=append(callPoints,cp)
 }
 if callPoints[0]==callPoints[1]{return fail("different actual ordered provider call points")}
 statsPoints:=map[point]bool{}
 for _,s:=range proof.StatsCalls{pt:=point{s.Block,s.Instruction};if statsPoints[pt]||pt==callPoints[0]||pt==callPoints[1]{return fail("actual distinct generated disabled statistics call sites")};statsPoints[pt]=true}
 appendPoint:=point{proof.FinalAppend.Block,proof.FinalAppend.Instruction}
 state:="crate::"+lower.stateModule+"::"+lower.stateType
 params:=[]string{"projected_owner: &crate::go_native_local_resource::LocalResourceProjectedRef<'_, "+state+">"}
 for _,id:=range f.Params{row,err:=e.symbolRow(id);if err!=nil{return "",nil,err};rt,err:=e.rustType(row.Type);if err!=nil{return "",nil,err};if rt!="crate::go_memory::Slice<u8>"{return fail("actual byte slice parameter")};params=append(params,"mut "+e.local(id)+": "+rt)}
 returns:=[]string{}
 for _,id:=range f.Results{row,err:=e.symbolRow(id);if err!=nil{return "",nil,err};rt,err:=e.rustType(row.Type);if err!=nil{return "",nil,err};returns=append(returns,rt)}
 if !reflect.DeepEqual(returns,[]string{"crate::go_memory::Slice<u8>","crate::go_interface::InterfaceValue"}){return fail("same actual GetAppend result pair")}
 var out strings.Builder
 fmt.Fprintf(&out,"pub(crate) fn %s(%s) -> %s {\n",e.unqualified(f.Symbol),strings.Join(params,", "),irResultType(returns))
 fmt.Fprintf(&out,"assert!(%s.is_nil(), \"unsupported nonnil projected GetAppend destination\");\n",e.local(f.Params[1]))
 fmt.Fprintf(&out,"let mut projected_pointer_witness: Option<crate::%s::%s> = None;\n",lower.providerModule,lower.witnessType)
 seen:=map[IRSymbolID]bool{f.Receiver:true}
 for _,id:=range f.Params{seen[id]=true;init,handled,err:=e.memorySlotInit(id,e.local(id));if err!=nil{return "",nil,err};if handled{fmt.Fprintf(&out,"let mut %s = %s;\n",e.local(id),init)}}
 for _,id:=range append(append([]IRSymbolID{},f.Results...),f.Locals...){
  if seen[id]{continue};seen[id]=true;row,err:=e.symbolRow(id);if err!=nil{return "",nil,err};if row.Global||skipTypes[row.Type]{return fail("unexpected projected receiver/callable or global local")}
  rt,err:=e.rustType(row.Type);if err!=nil{return "",nil,err};z,err:=e.zero(row.Type);if err!=nil{return "",nil,err};init,handled,err:=e.memorySlotInit(id,z);if err!=nil{return "",nil,err}
  if handled{fmt.Fprintf(&out,"let mut %s: crate::go_memory::Place<%s> = %s;\n",e.local(id),rt,init)}else{fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.local(id),rt,z)}
 }
 for _,v:=range f.Values[1:]{
  if skipValues[v.ID]{continue};if skipTypes[v.Type]{return fail("additional projected receiver or bound callable value")}
  rt,err:=e.rustType(v.Type);if err!=nil{return "",nil,err};z,err:=e.zero(v.Type);if err!=nil{return "",nil,err};fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.value(v.ID),rt,z)
 }
 fmt.Fprintf(&out,"let mut pc: u32 = %d;\nloop { match pc {\n",f.Entry)
 calls,appends,stats:=0,0,0
 for _,b:=range f.Blocks[1:]{
  fmt.Fprintf(&out,"%d => {\n",b.ID)
  for j,i:=range b.Instrs{
   pt:=point{b.ID,j};e.block,e.instructionIndex=b.ID,j
   if skip[pt]{continue}
   if pt==callPoints[0]||pt==callPoints[1]{
    site:=&proof.LookupTuple.Method;code:=lookupCode
    if pt==callPoints[1]{site=&proof.PointerTail.Method;code=pointerCode}
    if i.Op!=IRCall||i.Callee!=site.MethodValue||!reflect.DeepEqual(i.Inputs,site.Arguments)||!reflect.DeepEqual(i.Results,site.Results){return fail("same actual explicit provider call operands/results")}
    calls++;out.WriteString(code);continue
   }
   for _,v:=range append(append([]IRValueID{},i.Inputs...),i.Results...){if skipValues[v]{return fail("escaping projected receiver/callable value")}}
   if skipValues[i.Callee]{return fail("alternate projected bound call")}
   if pt==appendPoint{
    if i.Op!=IRAppend||!i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||i.Results[0]!=proof.FinalValue{return fail("same actual final checked nil byte spread")}
    base,tail:=e.value(i.Inputs[0]),e.value(i.Inputs[1])
    fmt.Fprintf(&out,"assert!(%s.is_nil() && %s.len() <= %di64, \"unsupported projected final nil spread\");\n%s = (%s).clone().append_slice(&(%s), %s);\n",base,tail,lower.valueMaximum,e.value(i.Results[0]),base,tail,grow)
    appends++;continue
   }
   if statsPoints[pt]{
    if i.Op!=IRCall||i.Callee!=0||i.Instance!=proof.Stats||len(i.Results)!=0{return fail("same actual generated disabled statistics call")}
    stats++
   }else{switch i.Op{case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRIsNil,IRLen,IRBinary,IRConvert:default:return fail(fmt.Sprintf("unsupported actual remaining GetAppend CFG operation %d",i.Op))}}
   code,err:=e.instruction(i);if err!=nil{return "",nil,err};out.WriteString(code);out.WriteByte('\n')
  }
  for _,v:=range b.Term.Inputs{if skipValues[v]{return fail("escaping projected carrier terminator")}}
  if b.Term.Kind==IRReturn{out.WriteString("assert!(projected_pointer_witness.is_none(), \"unconsumed selected pointer witness\");\n")}
  code,err:=e.terminator(b.Term);if err!=nil{return "",nil,err};out.WriteString(code);out.WriteString("}\n")
 }
 out.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n} }\n}\n")
 if calls!=2||appends!=1||stats!=3{return fail("complete actual two lower calls, original final spread and three generated stats calls")}
 code:=out.String()
 return code,&typedIRProjectedGetAppendRustReceipt{Function:f.Instance,Lookup:proof.LookupTuple.Method.Target,Pointer:proof.PointerTail.Method.Target,Stats:proof.Stats,
  ResultTypes:append([]IRTypeID{},proof.LookupTuple.Method.ResultTypes...),BlankResult:proof.LookupTuple.BlankValue,RecordType:record.Type,MissingRoot:proof.MissingSlot,FinalAppend:proof.FinalAppend,WitnessPrivate:true,ActualGeneratedPointerLower:proof.generatedPointer!=nil,ValueMaximum:lower.valueMaximum,RustSHA256:typedIRManualDigest([]byte(code))},nil
}
