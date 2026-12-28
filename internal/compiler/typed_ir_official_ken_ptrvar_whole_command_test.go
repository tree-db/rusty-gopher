package compiler

import "testing"

// Untouched selected official command. Global named and anonymous
// record roots retain ordinary pointer identity; direct and nested
// field mutations agree with alias reads and the original integer
// total. Actual production source admission precedes execution.
func TestTypedIRUntouchedOfficialKenPtrvarWholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-ptrvar",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/ptrvar.go","d78170c9d25a5b7f05dea58180432642026e87db"))
 },"","")
}
