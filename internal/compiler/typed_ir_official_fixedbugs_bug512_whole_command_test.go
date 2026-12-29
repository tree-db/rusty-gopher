package compiler

import "testing"

// Untouched official fixedbugs command: checked by-value goroutine
// receiver isolation, canonical int32 atomic field/global accesses,
// direct helper launch, and a shared WaitGroup completion batch.
// Source admission must succeed before any native/application run.
func TestTypedIRUntouchedOfficialFixedbugsBug512WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-fixedbugs-bug512",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"fixedbugs/bug512.go","6be6eb98fe4c019ab761cfb9614343295e7cac1a"))
 },"","")
}
