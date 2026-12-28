package compiler

import "testing"

// Unchanged original complex64 equality/inequality in both operand
// directions against a checked untyped complex constant; the failure
// branches print actual complex values and panic. Existing production
// source admission must precede any actual native/generated application.
func TestTypedIRUntouchedOfficialKenCplx1WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-cplx1",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/cplx1.go","78240a563977c87323a69081ecf3ac379c9ae0cd"))
 },"","")
}
