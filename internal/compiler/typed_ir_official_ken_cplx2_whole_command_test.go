package compiler

import "testing"

// Unchanged selected official command: dynamic complex64 arithmetic
// and division against checked constants, plus real-part conversion
// to the original complex64 and complex128 representations. Source
// admission precedes any fresh actual native or Rust execution.
func TestTypedIRUntouchedOfficialKenCplx2WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-cplx2",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/cplx2.go","eb1da7b8c0da13529f59c76329331d5536a721c7"))
 },"","")
}
