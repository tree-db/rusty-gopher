package compiler

import "testing"

// Fresh exact predeclared float32 fatal cases. The existing checked runner
// requires natural Go/Rust status 2 and identical streams with
// GOTRACEBACK=none, without a generic traceback or recovery grant.
func TestTypedIRPlainFloat32PanicProductionFatalParity(t *testing.T){
 for _,row:=range []struct{name,helper,expression,want string}{
  {"positive_finite","","1.25","panic: 1.25\n"},
  {"negative_finite","","-1.25","panic: -1.25\n"},
  {"width_specific_shortest","","0.1","panic: 0.1\n"},
  {"rounded_precision","","1.23456789","panic: 1.2345679\n"},
  {"positive_zero","","0","panic: 0\n"},
  {"negative_zero","func value(v float32)float32{return -v}","value(0)","panic: -0\n"},
  {"positive_inf","func value(v float32)float32{return 1/v}","value(0)","panic: +Inf\n"},
  {"negative_inf","func value(v float32)float32{return -1/v}","value(0)","panic: -Inf\n"},
  {"nan","func value(v float32)float32{return v/v}","value(0)","panic: NaN\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   source:="package main\nfunc fail(v float32){panic(v)}\n"+row.helper+"\nfunc main(){fail("+row.expression+")}\n"
   stderr:=row.want
   typedIRNumericProductionParityCheckedStreams(t,"example.invalid/ordinary-float32-panic/"+row.name,source,1,"",&stderr,
    typedIRNumericFatalObservation{markers:[]string{
     "crate::go_fmt_scalar::shortest_f32(",
     "go_panic_message.extend_from_slice(",
     "crate::typed_ir_runtime::write_bytes(&go_panic_message)",
    }})
  })
 }
}
