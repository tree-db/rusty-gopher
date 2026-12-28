package compiler

import (
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

// Untouched complete upstream program, selected independently after the
// value-record fmt example. Its original generic method has two blank
// receiver type parameters, pointer projections and an implicit Stringer.
// Source-first means an actual current refusal is recorded before any
// original native/Rust execution; this test does not widen the compiler.
func TestTypedIROfficialTypeparamIssue50419WholeCommand(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-typeparam-issue50419",func(t *testing.T)string{
        path:=filepath.Join(runtime.GOROOT(),"test","typeparam","issue50419.go")
        raw,err:=os.ReadFile(path)
        if os.IsNotExist(err){
            if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required pinned upstream Go1.26.3 issue50419 test file is absent",err)}
            t.Skip("optional local upstream Go1.26.3 issue50419 test file is absent")
        }
        if err!=nil{t.Fatal("read exact pinned Go1.26.3 issue50419 whole command",err)}
        if len(raw)!=689||fmt.Sprintf("%x",sha256.Sum256(raw))!="ef0da1870862717030ffd09f2b4ca4cdd965485ddced54179eded9d3f2973e69"{
            t.Fatal("different actual pinned Go1.26.3 issue50419 whole command")
        }
        return string(raw)
    },"","")
}
