package compiler

import "testing"

// Untouched official run command: actual dynamic interface equality
// of incomparable map, slice-containing record, and callable payloads
// must panic and recover inside the original nested helper. Source
// admission precedes any native or Rust execution.
func TestTypedIRUntouchedOfficialInterfaceNoeqWholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-interface-noeq",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"interface/noeq.go","bb36893cd0d991893284689224f5310fb207391c"))
 },"","")
}
