package compiler

import "testing"

// Six fresh, distinct exact ordinary scalar fatal cases. The existing
// checked runner requires natural Go/Rust status2 and exact streams
// with GOTRACEBACK=none, without claiming general traceback/unwind.
func TestTypedIRPlainFloat64PanicProductionFatalParity(t *testing.T){
 for _,row:=range []struct{name,helper,expression,want string}{
  {"finite","","1.25","panic: 1.25\n"},
  {"positive_zero","","0","panic: 0\n"},
  {"negative_zero","func value(v float64)float64{return -v}","value(0)","panic: -0\n"},
  {"positive_inf","func value(v float64)float64{return 1/v}","value(0)","panic: +Inf\n"},
  {"negative_inf","func value(v float64)float64{return -1/v}","value(0)","panic: -Inf\n"},
  {"nan","func value(v float64)float64{return v/v}","value(0)","panic: NaN\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   source:="package main\nfunc fail(v float64){panic(v)}\n"+row.helper+"\nfunc main(){fail("+row.expression+")}\n"
   stderr:=row.want
   typedIRNumericProductionParityCheckedStreams(t,"example.invalid/ordinary-float64-panic/"+row.name,source,1,"",&stderr,
    typedIRNumericFatalObservation{markers:[]string{
     "crate::go_fmt_scalar::shortest_f64(",
     "go_panic_message.extend_from_slice(",
     "crate::typed_ir_runtime::write_bytes(&go_panic_message)",
    }})
  })
 }
}
