package compiler

import "testing"

// Untouched selected official command. Compound complex128 values
// cross the original array, slice, channel worker, pointer, record
// and complex-key/value map source operations. Compiler admission
// must precede any actual native or Rust execution.
func TestTypedIRUntouchedOfficialKenCplx5WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-cplx5",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/cplx5.go","4e8f4433d3cb2e076dd6b021608ee6d8de202ac3"))
 },"","")
}
