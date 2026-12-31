package compiler

import (
    "crypto/sha256"
    "fmt"
    "testing"
)

// Original Go1.26.3 dictionaryCapture: generic function and method
// captures, interface dispatch, global initialization, inferred recursion.
// Exercise the untouched source through both ordinary emitted layouts.
func TestTypedIROfficialDictionaryCaptureProductionParity(t *testing.T){
    for _,layout:=range []string{"default","readable"}{
        t.Run(layout,func(t *testing.T){
            load:=func(t *testing.T)string{
                t.Helper()
                source:=typedIRReadablePinnedOfficialSource(t,"typeparam/dictionaryCapture.go","b503abb18f3560375b18b03352efe536e725c470")
                if len(source)!=3341||fmt.Sprintf("%x",sha256.Sum256(source))!="287bfc8c5ae15a236b3602e04c64ea90518835d855ce5f217ef3e8bb99428dfa"{
                    t.Fatal("different pinned official dictionaryCapture source")
                }
                return string(source)
            }
            const module="example.test/official-typeparam-dictionarycapture"
            stderr:=""
            typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,"",load,0,"",&stderr,true,nil,"",layout=="readable")
        })
    }
}
