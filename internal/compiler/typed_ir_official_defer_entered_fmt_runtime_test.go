package compiler

import (
    "bytes"
    "os"
    "testing"
)

// First complete paired witness on the newly qualified generic entered
// format candidate. The installed Go source is unchanged; the fixture
// adds only a synthetic module envelope, as in source qualification.
// No prior failed compiler branch or unrelated original is rerun.
func TestTypedIRUntouchedOfficialDeferEnteredFmtProductionParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    var filename string
    var source []byte
    // Native success is intentionally silent. Any failure branch emits
    // a diagnostic and panics; exact empty stdout/stderr and exit zero,
    // then independently linked Go-free Rust D/R, are required.
    typedIRNumericProductionParityExactSource(t,"example.test/official-defer-entered-fmt",func(t *testing.T)string{
        filename,source=typedIRPinnedOfficialDeferSource(t)
        return string(source)
    },"","")
    after,err:=os.ReadFile(filename)
    if err!=nil||!bytes.Equal(after,source){t.Fatal("installed official source changed",err)}
}
