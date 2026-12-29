package compiler

import "testing"

// Untouched official run command: the concrete typed nil pointer implements
// the source interface, not the target interface whose same-named method has
// a different result type. Source admission precedes native or Rust execution;
// no assertion/panic behavior is inferred from a source refusal.
func TestTypedIRUntouchedOfficialInterfaceReturntypeWholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-interface-returntype",func(t *testing.T)string{
  raw:=typedIRReadablePinnedOfficialSource(t,"interface/returntype.go","4d86f39184090727a471f5881851d32f760310c4")
  if len(raw)!=670{t.Fatal("different exact original interface result-signature command")}
  return string(raw)
 },"","")
}
