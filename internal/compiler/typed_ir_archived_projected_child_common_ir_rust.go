package compiler

// Actual common typed IR emission for a narrowly projected method. The
// record result is represented by Option<scalar> ONLY in this verified
// local producer/slot/read path. No Go record value, object pointer,
// unobserved field or general opaque layout is synthesized. Other
// instructions and terminators retain the ordinary common renderer.
import (
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

type typedIRProjectedChildRustRoot struct{
 Object *types.Var
 Symbol IRSymbolID
}
type typedIRProjectedChildRustReceipt struct {
 Function IRInstanceID `json:"actual_generated_projected_child_instance"`
 Lower IRInstanceID `json:"actual_projected_lower_instance"`
 ProjectedField int `json:"actual_source_field_index"`
 ProjectedResult IRValueID `json:"actual_projected_local_result"`
 ProjectedSlot IRSymbolID `json:"actual_projected_local_slot"`
 FieldReads []typedIRArchivedProjectedFieldIRSite `json:"actual_nil_guarded_field_reads"`
 RustSHA256 string `json:"actual_emitted_rust_sha256"`
}

// The exact final route is responsible for supplying only actual
// independently verified original singleton store tokens. These rows
// are not a source-name or error-text lookup.
func typedIRProjectedChildRustFor(e irRustEmitter,owner *typedIRArchivedGuardedOwnerProjectionIR,proof *typedIRArchivedProjectedResultFieldIR,
 stateModule,stateType,providerModule,providerFunction,providerEnum string,maximum int,missing,other typedIRProjectedChildRustRoot,neutral bool)(
 string,*typedIRProjectedChildRustReceipt,error){
 fail:=func(reason string)(string,*typedIRProjectedChildRustReceipt,error){return "",nil,fmt.Errorf("unproved actual projected child Rust: %s",reason)}
 if owner==nil||owner.Delegate==nil||proof==nil||proof.checked==nil||proof.frame==nil||proof.source!=owner.source||
 proof.program!=owner.program||proof.bindings!=owner.bindings||e.p!=proof.program||e.interfaces==nil||proof.frame.Instance!=owner.Delegate.Target||
 proof.frame.Symbol!=owner.Delegate.TargetSymbol||e.p.Function(proof.frame.Symbol)!=proof.frame||maximum<=0||maximum>64*1024*1024{return fail("same checked actual owner and child source/CFG/provider scope")}
 for _,name:=range []string{stateModule,stateType,providerModule,providerFunction,providerEnum}{if !typedIROwnedLifecycleRustIdent(name){return fail("explicit exact Rust state/provider identifier")}}
 if neutral{
  if proof.source!=proof.program{return fail("distinct ordinary actual neutral source/program")}
  _,fid,decl,er:=typedIROwnedLifecycleSource(proof.source,proof.checked.operation);if er!=nil{return "",nil,er}
  row,er:=typedIRDiagnosticDeclarationFor(proof.source,fid,decl);if er!=nil{return "",nil,er}
  fresh,er:=typedIRNeutralProjectedResultFieldIRFor(proof.program,proof.bindings,proof.checked,row.ID);if er!=nil{return "",nil,er}
  if !reflect.DeepEqual(fresh,proof){return fail("same recomputed actual ordinary neutral projected CFG")}
 }else if !typedIROwnedArchivedCombinedIRScope(proof.program,proof.bindings,proof.source){return fail("same actual combined original projected CFG")}
 f:=proof.frame;e.fn=f
 if err:=verifyTypedIRFunction(e.p,f);err!=nil{return "",nil,err}
 if f.Receiver==0||len(f.Params)!=1||len(f.Results)!=2||len(proof.FieldReads)==0||proof.CallBlock==0||int(proof.CallBlock)>=len(f.Blocks)||
 proof.CallInstruction<0||proof.CallInstruction>=len(f.Blocks[proof.CallBlock].Instrs){return fail("actual generated child readonly byte argument and bool/error results")}
 q:=proof.bindings.Graph;inst:=q.Instance(f.Instance);lower:=q.Instance(proof.Callee)
 if inst==nil||inst.Signature==nil||lower==nil||lower.Origin!=proof.checked.operation||lower.Signature==nil||
 lower.Signature.Recv()==nil||!types.Identical(lower.Signature.Recv().Type(),inst.Signature.Recv().Type()){return fail("same actual concrete projected child receiver")}
 call:=f.Blocks[proof.CallBlock].Instrs[proof.CallInstruction]
 if call.Op!=IRCall||call.Callee==0||call.Instance!=0||call.Symbol!=0||call.Receiver!=IRReceiverNone||len(call.Results)!=2||
 call.Results[0]!=proof.RecordResult||call.Results[1]!=proof.ErrorResult||len(call.Inputs)!=1{return fail("actual sole ordinary bound lower call and paired results")}
 // Exact consumed receiver and MethodRef SSA; no pointer value for
 // the projected child is generated or exposed to any ordinary op.
 type point struct{block IRBlockID;index int}
 producers:=map[IRValueID]point{}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,v:=range op.Results{
  if v==0||producers[v].block!=0{return fail("unique actual SSA producer")}
  producers[v]=point{block.ID,j}
 }}}
 mp:=producers[call.Callee]
 if mp.block!=proof.CallBlock||mp.index>=proof.CallInstruction||proof.MethodValue!=call.Callee||proof.MethodBlock!=mp.block||proof.MethodInstruction!=mp.index{return fail("actual prior same-block lower MethodRef")}
 method:=f.Blocks[mp.block].Instrs[mp.index]
 if method.Op!=IRMethodRef||method.Instance!=proof.Callee||method.Symbol!=proof.bindings.functions[proof.Callee]||len(method.Inputs)!=1||
 len(method.Results)!=1||method.Results[0]!=call.Callee||method.Callee!=0||method.Closure!=0||
 !typedIRArchivedOwnerProjectionOneUse(f,call.Callee,typedIRArchivedOwnerProjectionUse{proof.CallBlock,proof.CallInstruction,"callee",0}){return fail("sole actual lower bound method producer")}
 receiver:=method.Inputs[0];rp:=producers[receiver]
 if rp.block!=mp.block||rp.index>=mp.index||proof.ReceiverValue!=receiver{return fail("actual prior same-block projected receiver sample")}
 sample:=f.Blocks[rp.block].Instrs[rp.index]
 if sample.Op!=IRLoad||len(sample.Results)!=1||sample.Results[0]!=receiver||len(sample.Places)!=1||
 !typedIRArchivedOwnerProjectionOneUse(f,receiver,typedIRArchivedOwnerProjectionUse{mp.block,mp.index,"input",0}){return fail("sole projected receiver sample")}
 receiverPlace,err:=e.place(sample.Places[0]);if err!=nil{return "",nil,err}
 if receiverPlace.Kind!=IRPlaceSymbol||receiverPlace.Symbol!=f.Receiver||receiverPlace.Parent!=0||receiverPlace.Base!=0||receiverPlace.Index!=0{return fail("same exact original child receiver local")}
 if proof.RecordResult==0||int(proof.RecordResult)>=len(f.Values)||proof.RecordSlot==0||int(proof.RecordSlot)>=len(e.p.Symbols)||
 proof.ErrorResult==0||int(proof.ErrorResult)>=len(f.Values){return fail("actual local record/error result identities")}
 recordID:=f.Values[proof.RecordResult].Type
 fieldType:=proof.checked.field.Type()
 if !types.Identical(fieldType,types.Typ[types.Uint8]){return fail("first checked raw byte scalar projection")}
 if e.p.Symbols[proof.RecordSlot].Type!=recordID||!types.Identical(e.p.Types[recordID].Go,proof.checked.record){return fail("same actual record-only local type")}
 resultErrType:=f.Values[proof.ErrorResult].Type
 if resultErrType==0||int(resultErrType)>=len(e.p.Types)||!types.Identical(e.p.Types[resultErrType].Go,types.Universe.Lookup("error").Type()){return fail("actual canonical error interface result type")}
 zeroError,err:=e.zero(resultErrType);if err!=nil{return "",nil,err}
 rootExpr:=func(root typedIRProjectedChildRustRoot)(string,error){
  if root.Object==nil||root.Symbol==0||int(root.Symbol)>=len(e.p.Symbols){return "",fmt.Errorf("missing actual selected original singleton root")}
  sym:=e.p.Symbols[root.Symbol]
  if !sym.Global||sym.External||sym.Object!=root.Object||sym.Type!=resultErrType{return "",fmt.Errorf("different actual original singleton root symbol")}
  return e.symbol(root.Symbol)+".with(|slot| slot.load())",nil
 }
 miss,err:=rootExpr(missing);if err!=nil{return "",nil,err}
 if other.Object==missing.Object||other.Symbol==missing.Symbol{return fail("distinct actual canonical error role")}
 otherExpr:=""
 if other.Object!=nil||other.Symbol!=0{otherExpr,err=rootExpr(other);if err!=nil{return "",nil,err}}
 state:="crate::"+stateModule+"::"+stateType
 keyID:=f.Params[0]
 keyRow,err:=e.symbolRow(keyID);if err!=nil{return "",nil,err}
 keyType,err:=e.rustType(keyRow.Type);if err!=nil{return "",nil,err}
 valueType,err:=e.valueType(call.Inputs[0]);if err!=nil{return "",nil,err}
 if keyType!="crate::go_memory::Slice<u8>"||valueType!=keyRow.Type{return fail("actual common readonly byte slice carrier")}
 rets:=[]string{}
 for _,id:=range f.Results{s,er:=e.symbolRow(id);if er!=nil{return "",nil,er};rt,er:=e.rustType(s.Type);if er!=nil{return "",nil,er};rets=append(rets,rt)}
 if rets[0]!="bool"{return fail("actual original bool result")}
 var out strings.Builder
 fmt.Fprintf(&out,"pub fn %s(projected_owner: crate::go_native_local_resource::LocalResourceProjectedRef<'_, %s>, mut %s: %s) -> %s {\n",e.unqualified(f.Symbol),state,e.local(keyID),keyType,irResultType(rets))
 if init,handled,er:=e.memorySlotInit(keyID,e.local(keyID));er!=nil{return "",nil,er}else if handled{fmt.Fprintf(&out,"let mut %s = %s;\n",e.local(keyID),init)}
 seen:=map[IRSymbolID]bool{keyID:true,f.Receiver:true}
 for _,id:=range append(append([]IRSymbolID{},f.Results...),f.Locals...){
  if seen[id]{continue};seen[id]=true
  row,er:=e.symbolRow(id);if er!=nil{return "",nil,er}
  if row.Global{return fail("unexpected global in local table")}
  if id==proof.RecordSlot{fmt.Fprintf(&out,"let mut %s: Option<u8> = None;\n",e.local(id));continue}
  if row.Type==recordID{return fail("additional whole projected record local")}
  rt,er:=e.rustType(row.Type);if er!=nil{return "",nil,er};z,er:=e.zero(row.Type);if er!=nil{return "",nil,er}
  init,handled,er:=e.memorySlotInit(id,z);if er!=nil{return "",nil,er}
  if handled{fmt.Fprintf(&out,"let mut %s: crate::go_memory::Place<%s> = %s;\n",e.local(id),rt,init)}else{fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.local(id),rt,z)}
 }
 for _,v:=range f.Values[1:]{
  if v.ID==receiver||v.ID==call.Callee{continue}
  if v.ID==proof.RecordResult{fmt.Fprintf(&out,"let mut %s: Option<u8> = None;\n",e.value(v.ID));continue}
  if v.Type==recordID||v.Type==f.Values[receiver].Type||v.Type==f.Values[call.Callee].Type{return fail("additional whole projected record/receiver/callable value")}
  rt,er:=e.rustType(v.Type);if er!=nil{return "",nil,er};z,er:=e.zero(v.Type);if er!=nil{return "",nil,er}
  fmt.Fprintf(&out,"let mut %s: %s = %s;\n",e.value(v.ID),rt,z)
 }
 fields:=map[point]typedIRArchivedProjectedFieldIRSite{}
 for _,site:=range proof.FieldReads{k:=point{site.Block,site.Instruction};if _,ok:=fields[k];ok{return fail("unique actual field read")};fields[k]=site}
 var declarations,stores,reads,calls int
 fmt.Fprintf(&out,"let mut pc: u32 = %d;\nloop { match pc {\n",f.Entry)
 for _,block:=range f.Blocks[1:]{
  fmt.Fprintf(&out,"%d => {\n",block.ID)
  for j,op:=range block.Instrs{
   k:=point{block.ID,j};e.block,e.instructionIndex=block.ID,j
   if k==rp||k==mp{continue}
   if k==(point{proof.CallBlock,proof.CallInstruction}){
    calls++
    // Explicit raw provider result. No complete record construction,
    // no error-by-text conversion, and no lower value read for Has.
    provider:="crate::"+providerModule+"::"+providerFunction
    enum:="crate::"+providerModule+"::"+providerEnum
    fmt.Fprintf(&out,"let projected_lookup = projected_owner.with_state(|state| crate::go_native_visible_byte_input::with_visible_readonly_bytes(&%s, %dusize, |visible| %s(state, visible))).expect(\"unsupported projected owner lookup\");\n",e.value(call.Inputs[0]),maximum,provider)
    out.WriteString("let projected_lookup = match projected_lookup { crate::go_native_owned_resource_lifecycle::Outcome::Success(observed) => observed, _ => panic!(\"unsupported projected lower observation or byte budget\"), };\n")
    fmt.Fprintf(&out,"let (projected_field, projected_error) = match projected_lookup { %s::Found{flags, ..} => (Some(flags), %s), %s::Missing{..} => (None, %s), ",enum,zeroError,enum,miss)
    if otherExpr!=""{fmt.Fprintf(&out,"%s::Other => (None, %s), ",enum,otherExpr)}
    out.WriteString("_ => panic!(\"unsupported projected lower effect\"), };\n")
    fmt.Fprintf(&out,"%s = projected_field;\n%s = projected_error;\n",e.value(proof.RecordResult),e.value(proof.ErrorResult));continue
   }
   if op.Op==IRDeclare&&op.Symbol==proof.RecordSlot{declarations++;fmt.Fprintf(&out,"%s = None;\n",e.local(proof.RecordSlot));continue}
   if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1{
    place,er:=e.place(op.Places[0]);if er!=nil{return "",nil,er}
    if place.Kind==IRPlaceSymbol&&place.Symbol==proof.RecordSlot{
     if op.Inputs[0]!=proof.RecordResult{return fail("exact actual projected producer store")};stores++
     fmt.Fprintf(&out,"%s = %s;\n",e.local(proof.RecordSlot),e.value(proof.RecordResult));continue
    }
   }
   if site,ok:=fields[k];ok{
    if op.Op!=IRLoad||len(op.Places)!=1||op.Places[0]!=site.Place||len(op.Results)!=1||op.Results[0]!=site.Result{return fail("same actual proof field load")}
    reads++;fmt.Fprintf(&out,"%s = %s.expect(\"actual projected nil-path field missing\");\n",e.value(site.Result),e.local(proof.RecordSlot));continue
   }
   // No other special carrier may reach the ordinary emitter; and
   // this first source shape admits only ordinary scalar/error/local
   // observations, no additional call, address, aggregate or effect.
   if op.Callee!=0||op.Closure!=0{return fail("unexpected actual other callable")}
   for _,v:=range append(append([]IRValueID{},op.Inputs...),op.Results...){if v==receiver||v==call.Callee||v==proof.RecordResult{return fail("unaccounted projected carrier SSA")}}
   for _,id:=range op.Places{
    place,er:=e.place(id);if er!=nil{return "",nil,er}
    if place.Kind!=IRPlaceSymbol||place.Symbol==proof.RecordSlot||place.Symbol==f.Receiver{return fail("unaccounted actual aggregate/projected place")}
    if op.Op==IRStore&&(place.Symbol==0||int(place.Symbol)>=len(e.p.Symbols)||e.p.Symbols[place.Symbol].Global){return fail("unexpected actual global write")}
   }
   switch op.Op{case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRIsNil:default:return fail(fmt.Sprintf("unsupported actual remaining projected CFG op %d",op.Op))}
   code,er:=e.instruction(op);if er!=nil{return "",nil,er};out.WriteString(code)
  }
  for _,v:=range block.Term.Inputs{if v==receiver||v==call.Callee||v==proof.RecordResult{return fail("escaping projected carrier terminator")}}
  code,er:=e.terminator(block.Term);if er!=nil{return "",nil,er};out.WriteString(code);out.WriteString("}\n")
 }
 out.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n} }\n}\n")
 if declarations!=1||stores!=1||reads!=len(fields)||calls!=1{return fail("complete actual selected projected record instruction census")}
 code:=out.String()
 return code,&typedIRProjectedChildRustReceipt{Function:f.Instance,Lower:proof.Callee,ProjectedField:proof.checked.FieldIndex,ProjectedResult:proof.RecordResult,ProjectedSlot:proof.RecordSlot,FieldReads:proof.FieldReads,RustSHA256:typedIRManualDigest([]byte(code))},nil
}
