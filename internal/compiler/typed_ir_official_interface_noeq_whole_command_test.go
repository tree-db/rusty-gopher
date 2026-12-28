package compiler

import "testing"

// Untouched official run command: actual dynamic interface equality
// of incomparable map, slice-containing record, and callable payloads
// must panic and recover inside the original nested helper. Source
// admission precedes any native or Rust execution.
func TestTypedIRUntouchedOfficialInterfaceNoeqWholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-interface-noeq",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"interface/noeq.go","32013b8fe1ff39187b427b0afefaec52743d82c815b413b904ce6133daa1de5a"))
 },"","")
}
