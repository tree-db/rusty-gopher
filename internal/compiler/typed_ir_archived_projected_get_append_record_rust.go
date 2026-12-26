package compiler

// Exact field-level conversion for the one checked forwarded Go record
// result of a private projected lookup/append boundary. The Go record
// is rendered by the ordinary typed record module. The raw hand provider
// supplies three actual ordered scalar fields and a separate private
// witness; the witness is never part of the Go record or a generic
// record carrier. The full same-frame source/IR and provider proof is
// required by the caller, and this helper itself grants no runtime scope.
import (
 "fmt"
 "go/types"
 "reflect"
)

type typedIRProjectedGetAppendRecordRust struct{
 Type IRTypeID
 RustType string
 Fields []string
}

// The neutral and archived paths use the same exact checked named record
// from the actual tuple/forwarded argument proof. Field identifiers are
// derived from the selected actual checked Go shape, not package or field
// spelling. Only the explicit ordered u64/u32/u32 raw boundary is admitted.
func typedIRProjectedGetAppendRecordRustFor(e irRustEmitter,assignment *typedIRCheckedTupleBlankAssignmentIR,tail *typedIRCheckedTupleDirectReturnIR,
 record *typedIRCheckedTupleForwardedRecordIR,resultIndex,argumentIndex int)(*typedIRProjectedGetAppendRecordRust,error){
 fail:=func(reason string)(*typedIRProjectedGetAppendRecordRust,error){return nil,fmt.Errorf("unproved actual projected GetAppend record Rust: %s",reason)}
 if e.p==nil||e.fn==nil||assignment==nil||tail==nil||record==nil||record.SourceAuthority||
 assignment.SourceAuthority||tail.SourceAuthority||assignment.Method.p!=e.p||tail.Method.p!=e.p||
 assignment.Method.frame!=e.fn||tail.Method.frame!=e.fn||assignment.Method.bindings!=tail.Method.bindings||
 resultIndex!=record.ResultIndex||argumentIndex!=record.ArgumentIndex||resultIndex<0||resultIndex>=len(assignment.Method.ResultTypes)||
 argumentIndex<0||argumentIndex>=len(tail.Method.Arguments)||record.Type!=assignment.Method.ResultTypes[resultIndex]||record.Type==0||int(record.Type)>=len(e.p.Types){
  return fail("same exact actual tuple and forwarded nominal record")}
 nominal,ok:=e.p.Types[record.Type].Go.(*types.Named)
 if !ok||nominal==nil{return fail("actual exact named Go record")}
 fieldKinds:=[]types.BasicKind{types.Uint64,types.Uint32,types.Uint32}
 again,err:=typedIRCheckedTupleForwardedRecordIRFor(assignment,tail,resultIndex,argumentIndex,nominal,fieldKinds)
 if err!=nil{return nil,err};if !reflect.DeepEqual(again,record){return fail("recomputed actual forwarded record proof")}
 return typedIRProjectedGetAppendRecordRustForType(e,record.Type,nominal)
}

// Distinct checked direct by-value formal used by the projected pointer
// helper. This grants no caller/witness/ABI authority; the exact actual
// selected pointer helper proof and provider scope are checked separately.
func typedIRProjectedGetAppendRecordRustForFormal(e irRustEmitter,f *IRFunction,position int,nominal *types.Named)(*typedIRProjectedGetAppendRecordRust,error){
 if e.p==nil||e.fn!=f||f==nil||nominal==nil||position<0||position>=len(f.Params)||e.p.Function(f.Symbol)!=f{return nil,fmt.Errorf("different actual checked nominal record formal")}
 id:=f.Params[position];if id==0||int(id)>=len(e.p.Symbols){return nil,fmt.Errorf("different actual formal record symbol")}
 sym:=e.p.Symbols[id];v,ok:=sym.Object.(*types.Var)
 if !ok||v==nil||v.Type()!=nominal||sym.Global||sym.External||sym.Type==0||int(sym.Type)>=len(e.p.Types)||e.p.Types[sym.Type].Go!=nominal{return nil,fmt.Errorf("different actual checked nominal record formal type")}
 return typedIRProjectedGetAppendRecordRustForType(e,sym.Type,nominal)
}
func typedIRProjectedGetAppendRecordRustForType(e irRustEmitter,id IRTypeID,nominal *types.Named)(*typedIRProjectedGetAppendRecordRust,error){
 fail:=func(reason string)(*typedIRProjectedGetAppendRecordRust,error){return nil,fmt.Errorf("unproved actual projected record Rust: %s",reason)}
 if e.p==nil||id==0||int(id)>=len(e.p.Types)||nominal==nil||e.p.Types[id].Go!=nominal{return fail("actual same checked named record type")}
 fieldKinds:=[]types.BasicKind{types.Uint64,types.Uint32,types.Uint32}
 shape,ok:=e.memoryShape(id)
 goRecord,goOK:=nominal.Underlying().(*types.Struct)
 if !ok||!goOK||shape.Kind!=IRTypeStruct||goRecord.NumFields()!=3||len(shape.Fields)!=3{return fail("same actual checked ordered record layout")}
 rust,err:=e.rustType(id);if err!=nil{return nil,err}
 if rust!="crate::go_memory_types::"+e.memoryRecordName(id){return fail("actual common typed record carrier")}
 fields:=[]string{}
 for j,f:=range shape.Fields{
  expected:=types.Typ[fieldKinds[j]]
  if f.Type==0||int(f.Type)>=len(e.p.Types)||f.Name!=goRecord.Field(j).Name()||
   !types.Identical(goRecord.Field(j).Type(),expected)||!types.Identical(e.p.Types[f.Type].Go,expected){return fail("same actual three scalar field types and order")}
  rt,err:=e.rustType(f.Type);if err!=nil{return nil,err}
  if rt!=[]string{"u64","u32","u32"}[j]{return fail("same actual scalar Rust field carrier")}
  name:=e.memoryFieldName(j,f.Name);if !typedIROwnedLifecycleRustIdent(name){return fail("same actual common typed record field name")}
  fields=append(fields,name)
 }
 return &typedIRProjectedGetAppendRecordRust{Type:id,RustType:rust,Fields:fields},nil
}

func (r *typedIRProjectedGetAppendRecordRust) fromRaw(raw string) string{
 return fmt.Sprintf("%s { %s: %s.offset, %s: %s.length, %s: %s.file_id }",r.RustType,r.Fields[0],raw,r.Fields[1],raw,r.Fields[2],raw)
}
func (r *typedIRProjectedGetAppendRecordRust) toRaw(module,rawType,value string) string{
 return fmt.Sprintf("crate::%s::%s { offset: (%s).%s, length: (%s).%s, file_id: (%s).%s }",module,rawType,value,r.Fields[0],value,r.Fields[1],value,r.Fields[2])
}
