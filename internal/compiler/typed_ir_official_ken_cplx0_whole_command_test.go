package compiler

import "testing"

// Untouched selected official Go command prints checked complex128
// constant and dynamic values directly and through an ordinary caller.
// Both the source and original expected output are pinned SDK bytes.
func TestTypedIRUntouchedOfficialKenCplx0WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 expected:=string(typedIRReadablePinnedOfficialSource(t,"ken/cplx0.out","03dfb1e5093df3764d72bc5dbe2a128da70db90a"))
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-cplx0",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/cplx0.go","5d78dc0147a1ece7f998abd1b8eaf789bf6b2512"))
 },"",expected)
}
