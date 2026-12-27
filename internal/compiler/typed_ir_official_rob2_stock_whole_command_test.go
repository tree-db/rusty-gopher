package compiler

import "testing"

// First actual attempt of untouched official rob2 after the independent
// exact dynamic int default formatter and ordinary panic witness. One
// ordinary generated layout, Rust debug/release. A production CLI
// refusal occurs before the original native program is executed.
func TestTypedIRUntouchedOfficialKenRob2StockCurrentCLIParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/official_ken_rob2",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/rob2.go","4b4410ee859fc8bfa95ba388e84a7e1d398282ed"))
 },"","")
}
