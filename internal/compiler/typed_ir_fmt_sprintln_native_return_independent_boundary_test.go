package compiler

import "testing"

// Keep Sprintln in an independent ordinary scalar-returning function.
// Println is the existing native-return leaf; this probes only whether
// the complete checked domains can coexist, not new formatter authority.
func TestTypedIRDirectSprintlnNativeReturnedIndependentFreshSourceFirst(t *testing.T) {
    const source=`package main
import("fmt";"strconv")
func line()string{return fmt.Sprintln(7)}
func main(){
    _,err:=strconv.ParseUint("bad",10,64)
    fmt.Println(err)
    println(line())
}
`
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/sprintln-native-return-independent",func(*testing.T)string{return source},
        "strconv.ParseUint: parsing \"bad\": invalid syntax\n","7\n\n")
}
