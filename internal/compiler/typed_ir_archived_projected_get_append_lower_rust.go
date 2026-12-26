package compiler

// Private code generation for the actual six-result lookup and two-result
// pointer lower operations of one checked projected GetAppend frame.
// These helpers only render the checked tuple points supplied by the
// full frame proof. A provider witness is thread-local/scoped Rust data,
// not a Go value, and can be consumed only by the proved pointer call.
import (
 "fmt"
 "go/types"
 "reflect"
 "strconv"
 "strings"
)

type typedIRProjectedGetAppendLowerRust struct {
 stateModule,stateType,providerModule string
 lookupFunction,lookupEnum,pointerFunction,rawPointerType,witnessType string
 keyMaximum,valueMaximum int
 neutral bool
}

func (r typedIRProjectedGetAppendLowerRust) checkPointer()bool{
 for _,n:=range []string{r.stateModule,r.stateType,r.providerModule,r.pointerFunction,r.rawPointerType,r.witnessType}{
  if !typedIROwnedLifecycleRustIdent(n){return false}
 }
 return r.keyMaximum>0&&r.keyMaximum<=64*1024*1024&&r.valueMaximum>0&&r.valueMaximum<=64*1024*1024
}
func (r typedIRProjectedGetAppendLowerRust) check()bool{
 return r.checkPointer()&&typedIROwnedLifecycleRustIdent(r.lookupFunction)&&typedIROwnedLifecycleRustIdent(r.lookupEnum)
}

func typedIRProjectedGetAppendCapacityRust(e irRustEmitter,source *IRProgram,profile *typedIRArchivedNilByteSpreadCapacity,maximum int)(string,error){
 if source==nil||profile==nil||profile.source!=source||profile.CapacityAuthority||profile.Maximum!=maximum{return "",fmt.Errorf("different actual scoped nil-spread profile")}
 fresh,err:=typedIRArchivedNilByteSpreadCapacityFor(source,maximum)
 if err!=nil{return "",err};if !reflect.DeepEqual(fresh,profile){return "",fmt.Errorf("different reauthenticated default source capacity")}
 parts:=[]string{};for _,n:=range profile.SizeClasses{parts=append(parts,strconv.Itoa(n))}
 bytes:=[]byte("pub const GO_CLASSES:&[usize]=&["+strings.Join(parts,",")+"];\n")
 if len(parts)==0||!reflect.DeepEqual(bytes,e.archiveRunnableClasses){return "",fmt.Errorf("different actual emitted pinned class table")}
 return fmt.Sprintf("|old, len| { assert!(old == 0 && len <= %dusize, \"unsupported projected nil append capacity\"); crate::go_memory::qualified_heap_capacity(old, len, 1, false, crate::go_native_nil_copy_classes::GO_CLASSES) }",maximum),nil
}

func typedIRProjectedGetAppendRootRust(e irRustEmitter,source *IRProgram,bindings *typedIRInstanceBindings,root *typedIRArchivedCheckedSingletonErrorIR)(string,error){
 if root==nil||root.source!=source||root.program!=e.p||root.bindings!=bindings||root.checked==nil||root.OriginalStore.Symbol==0||int(root.OriginalStore.Symbol)>=len(e.p.Symbols){return "",fmt.Errorf("different original selected singleton root")}
 sym:=e.p.Symbols[root.OriginalStore.Symbol]
 if !sym.Global||sym.External||sym.Object!=root.checked.variable||sym.Type==0||int(sym.Type)>=len(e.p.Types)||!types.Identical(e.p.Types[sym.Type].Go,types.Universe.Lookup("error").Type()){return "",fmt.Errorf("different actual original singleton global carrier")}
 return e.symbol(root.OriginalStore.Symbol)+".with(|slot| slot.load())",nil
}

func typedIRProjectedGetAppendLookupRust(e irRustEmitter,assignment *typedIRCheckedTupleBlankAssignmentIR,record *typedIRProjectedGetAppendRecordRust,
 lower typedIRProjectedGetAppendLowerRust,grow,missing,other string,pointerFlag,tombstoneFlag int)(string,error){
 fail:=func(reason string)(string,error){return "",fmt.Errorf("unproved actual projected GetAppend lookup rendering: %s",reason)}
 if !lower.check()||grow==""||missing==""||assignment==nil||assignment.SourceAuthority||record==nil||
 assignment.Method.p!=e.p||assignment.Method.frame!=e.fn||len(assignment.Method.Arguments)!=3||len(assignment.Method.Results)!=6||
 len(assignment.Method.ResultTypes)!=6||assignment.BlankIndex!=3||assignment.Method.ResultTypes[1]!=record.Type||
 pointerFlag<=0||pointerFlag>255||tombstoneFlag<=0||tombstoneFlag>255||pointerFlag&tombstoneFlag!=0||
 (other!="")!=lower.neutral{return fail("actual exact six-result bound call and explicit scoped provider")}
 a:=assignment.Method
 typesRust:=[]string{}
 for _,t:=range a.ResultTypes{rt,err:=e.rustType(t);if err!=nil{return "",err};typesRust=append(typesRust,rt)}
 if !reflect.DeepEqual(typesRust,[]string{"crate::go_memory::Slice<u8>",record.RustType,"u8","u64","bool","crate::go_interface::InterfaceValue"}){
  return fail("actual common six ordered typed result carriers")
 }
 key,dst,mode:=e.value(a.Arguments[0]),e.value(a.Arguments[1]),e.value(a.Arguments[2])
 module:="crate::"+lower.providerModule
 enum:=module+"::"+lower.lookupEnum
 var out strings.Builder
 fmt.Fprintf(&out,"assert!(%s.is_nil() && %s, \"unsupported projected lookup destination/mode\");\n",dst,mode)
 fmt.Fprintf(&out,"let raw_lookup = projected_owner.with_state(|state| crate::go_native_visible_byte_input::with_visible_readonly_bytes(&%s, %dusize, |visible| %s::%s(state, visible, %dusize))).expect(\"unsupported projected owner lookup\");\n",key,lower.keyMaximum,module,lower.lookupFunction,lower.valueMaximum)
 out.WriteString("let raw_lookup = match raw_lookup { crate::go_native_owned_resource_lifecycle::Outcome::Success(observed) => observed, _ => panic!(\"unsupported projected lookup effect or byte budget\"), };\n")
 values:=[]string{};for _,v:=range a.Results{values=append(values,e.value(v))}
 fmt.Fprintf(&out,"let (%s, %s, %s, %s, %s, %s) = match raw_lookup {\n", "lookup_val","lookup_ptr","lookup_flags","lookup_revision","lookup_direct","lookup_err")
 fmt.Fprintf(&out,"%s::Missing{..} => (crate::go_memory::Slice::<u8>::default(), %s::default(), 0u8, 0u64, false, %s),\n",enum,record.RustType,missing)
 fmt.Fprintf(&out,"%s::Tombstone{flags, revision, ..} => { assert!(flags & %du8 != 0, \"unsupported projected tombstone result\"); (crate::go_memory::Slice::<u8>::default(), %s::default(), flags, revision, false, crate::go_interface::InterfaceValue::default()) },\n",enum,tombstoneFlag,record.RustType)
 fmt.Fprintf(&out,"%s::Inline{bytes, flags, revision, appended_direct, value_nil, ..} => { assert!(flags & %du8 == 0 && bytes.len() <= %dusize, \"unsupported projected inline result\"); ",enum,pointerFlag|tombstoneFlag,lower.valueMaximum)
 if !lower.neutral{out.WriteString("assert!(appended_direct, \"unsupported original non-direct inline result\"); ")}
 fmt.Fprintf(&out,"let val = if appended_direct { assert!(value_nil == bytes.is_empty(), \"unsupported projected direct nil result\"); crate::go_memory::Slice::<u8>::default().append_values(bytes, %s) } else if value_nil { assert!(bytes.is_empty(), \"unsupported projected nil view\"); crate::go_memory::Slice::<u8>::default() } else { let view = crate::go_memory::Slice::<u8>::make(bytes.len() as i64, bytes.len() as i64); for (i, byte) in bytes.into_iter().enumerate() { view.set(i as i64, byte); } view }; (val, %s::default(), flags, revision, appended_direct, crate::go_interface::InterfaceValue::default()) },\n",grow,record.RustType)
 fmt.Fprintf(&out,"%s::Pointer{value_ptr, flags, revision, witness, ..} => { assert!(flags & %du8 != 0 && flags & %du8 == 0 && projected_pointer_witness.is_none(), \"unsupported projected pointer result\"); projected_pointer_witness = Some(witness); (crate::go_memory::Slice::<u8>::default(), %s, flags, revision, false, crate::go_interface::InterfaceValue::default()) },\n",enum,pointerFlag,tombstoneFlag,record.fromRaw("value_ptr"))
 if lower.neutral{fmt.Fprintf(&out,"%s::Other => (crate::go_memory::Slice::<u8>::default(), %s::default(), 0u8, 0u64, false, %s),\n",enum,record.RustType,other)}
 out.WriteString("_ => panic!(\"unsupported projected lookup result\"),\n};\n")
 for i,local:=range []string{"lookup_val","lookup_ptr","lookup_flags","lookup_revision","lookup_direct","lookup_err"}{fmt.Fprintf(&out,"%s = %s;\n",values[i],local)}
 return out.String(),nil
}

func typedIRProjectedGetAppendPointerRust(e irRustEmitter,tail *typedIRCheckedTupleDirectReturnIR,record *typedIRProjectedGetAppendRecordRust,
 lower typedIRProjectedGetAppendLowerRust,grow string)(string,error){
 fail:=func(reason string)(string,error){return "",fmt.Errorf("unproved actual projected GetAppend pointer rendering: %s",reason)}
 if !lower.check()||grow==""||tail==nil||tail.SourceAuthority||record==nil||tail.Method.p!=e.p||tail.Method.frame!=e.fn||
 len(tail.Method.Arguments)!=3||len(tail.Method.Results)!=2||len(tail.Method.ResultTypes)!=2{return fail("same actual direct paired pointer append")}
 rt,err:=e.rustType(tail.Method.ResultTypes[0]);if err!=nil{return "",err}
 er,err:=e.rustType(tail.Method.ResultTypes[1]);if err!=nil{return "",err}
 if rt!="crate::go_memory::Slice<u8>"||er!="crate::go_interface::InterfaceValue"{return fail("same actual typed byte/error result")}
 a:=tail.Method
 key,ptr,dst:=e.value(a.Arguments[0]),e.value(a.Arguments[1]),e.value(a.Arguments[2])
 var out strings.Builder
 fmt.Fprintf(&out,"assert!(%s.is_nil(), \"unsupported projected pointer destination\");\n",dst)
 fmt.Fprintf(&out,"let projected_witness = projected_pointer_witness.take().expect(\"missing exact selected pointer witness\");\nlet raw_value_ptr = %s;\n",record.toRaw(lower.providerModule,lower.rawPointerType,ptr))
 fmt.Fprintf(&out,"let raw_pointer = projected_owner.with_state(|state| crate::go_native_visible_byte_input::with_visible_readonly_bytes(&%s, %dusize, |visible| crate::%s::%s(state, visible, raw_value_ptr, projected_witness, %dusize))).expect(\"unsupported projected owner pointer read\");\n",key,lower.keyMaximum,lower.providerModule,lower.pointerFunction,lower.valueMaximum)
 out.WriteString("let raw_pointer = match raw_pointer { crate::go_native_owned_resource_lifecycle::Outcome::Success(observed) => observed, _ => panic!(\"unsupported projected pointer read effect or byte budget\"), };\n")
 fmt.Fprintf(&out,"assert!(raw_pointer.len() <= %dusize, \"unsupported projected pointer value bound\");\n%s = (%s).clone().append_values(raw_pointer, %s);\n%s = crate::go_interface::InterfaceValue::default();\n",lower.valueMaximum,e.value(a.Results[0]),dst,grow,e.value(a.Results[1]))
 return out.String(),nil
}
