package compiler

import "testing"

// Untouched official command: buffered channel communication among
// several detached receiving goroutines, original shared marking
// array and scheduler yield calls. Existing bounded source-first
// production admission must precede any actual application run.
func TestTypedIRUntouchedOfficialKenChan1WholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-chan1",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/chan1.go","cbd21a3d69c074d53b97a655e22e3afd5bdf7847"))
 },"","")
}
