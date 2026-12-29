package compiler

import "testing"

// Untouched official run command. The actual source-first attempt
// refused recovery at the checked location below. Preserve that exact
// first boundary in each public ordinary layout without inferring an
// assertion result or running native or generated Rust.
func TestTypedIRUntouchedOfficialInterfaceReturntypeCurrentSourceRefusal(t *testing.T){
 const module="example.invalid/official-interface-returntype"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"interface/returntype.go","4d86f39184090727a471f5881851d32f760310c4")
   if len(raw)!=670{t.Fatal("different exact original interface result-signature command")}
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_interface_returntype"},
  packages:map[string]string{"main.go":module},
  expectedSourceRefusal:&typedIRReadableNamingSourceRefusal{
   Code:"typed-ir-unsupported",Path:"main.go",Line:33,Column:6,Detail:"builtin recover not yet lowered",
  },
 })
}
