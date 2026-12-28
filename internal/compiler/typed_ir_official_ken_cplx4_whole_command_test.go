package compiler

import "testing"

// Original complex128 ordinary formatting and arithmetic. The checked
// stock fmt calls include %f and %G with constants, live and nested
// complex values. Exact production source admits before any application.
func TestTypedIRUntouchedOfficialKenCplx4WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-cplx4",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/cplx4.go","97d5d16f4aae56470336b0e29624f48191e74cbe"))
 },"","")
}
