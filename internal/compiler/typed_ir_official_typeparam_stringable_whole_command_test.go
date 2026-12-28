package compiler

import "testing"

// Untouched Go 1.26.3 generic named slice command. Both production CLI
// layouts admit the exact checked source before the fresh native command.
// The shared ordinary qualification independently re-emits the same
// checked input and verifies the complete physical generated source,
// package entry and selected dependencies; no fixture recognizer.
func TestTypedIRUntouchedOfficialTypeParamStringableWholeCommandParity(t *testing.T){
 const module="example.test/official_typeparam_stringable"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",observeBothLayouts:true,freshCheckedOrdinaryAssets:true,
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/stringable.go","791b670a9155a99e90653b07b9d5c33e660bb0db")
   t.Log("exact unchanged Go1.26.3 typeparam/stringable.go; no native or generated execution inferred from source custody")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_typeparam_stringable"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
 })
}
