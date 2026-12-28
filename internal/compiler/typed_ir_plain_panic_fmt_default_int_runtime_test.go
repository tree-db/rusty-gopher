package compiler

import "testing"

// Distinct fresh normal evaluation and taken ordinary literal-free
// panic using the already checked scalar default/decimal formatter.
// The exact no-unwind leaf must not change canonical fatal behavior.
func TestTypedIRPlainPanicFmtDefaultIntLeafProductionParity(t *testing.T){
 const source=`package main
import "fmt"
func value(n int)int{return n}
func render(n int)string{return fmt.Sprintf("%v/%d",value(n),value(n))}
func main(){println(render(-3));panic(render(7))}
`
 stderr:="-3/-3\npanic: 7/7\n"
 typedIRNumericProductionParityCheckedStreams(t,"example.invalid/plain-panic-fmt-int-default",source,2,"",&stderr,
  typedIRNumericFatalObservation{markers:[]string{
   "verb: 118u8, flags: 0u8, width: None, precision: None",
   "verb: 100u8, flags: 0u8, width: None, precision: None",
   "crate::typed_ir_runtime::write_bytes(&go_panic_message)",
  }})
}
