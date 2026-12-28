package compiler

import "testing"

// Untouched Go1.26.3 official signed/unsigned constant-division oracle.
// Each process samples its own random inputs and self-checks the actual
// dynamic versus constant quotient; silent success is the comparison,
// not equality of the sampled random sequence. Actual production source
// must admit before the native or any generated command is executed.
func TestTypedIRUntouchedOfficialKenDivconstWholeCommandParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-ken-divconst",func(t *testing.T)string{
  return string(typedIRReadablePinnedOfficialSource(t,"ken/divconst.go","670e07417aad71317faa48547da969b8501901d3"))
 },"","")
}
