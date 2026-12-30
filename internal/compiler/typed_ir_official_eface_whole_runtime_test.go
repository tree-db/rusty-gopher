package compiler

import(
 "bytes"
 "testing"
)

// Independently selected untouched SDK command. The original eight
// comparisons report failures with println and may still return zero,
// so exact silent native and both generated layout streams are required.
// Source admission is measured before any native/Rust execution by the
// existing strict current-CLI helper; no retained-native shortcut.
func TestTypedIRUntouchedOfficialInstantiatedInterfacesBothLayouts(t *testing.T){
 const module="example.test/official-eface"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/eface.go","05d5503c82f1a2f7d631667a13347be0de3ddb48")
   if len(raw)!=1142{t.Fatal("different unchanged official instantiated interface source length",len(raw))}
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_eface"},packages:map[string]string{"main.go":module},
  expectedStderr:"",expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte(".go_equal("))!=8||
     bytes.Count(raw,[]byte("go_interface::BoxBuilder"))!=16{
     t.Fatal("different actual checked instantiated interface equality/box source census",dir)
    }
   }
  },
 })
}
