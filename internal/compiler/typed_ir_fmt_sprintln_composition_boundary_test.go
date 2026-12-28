package compiler

import "testing"

// Independent source-first composition boundaries for the already
// qualified ordinary direct Sprintln leaf. Each complete program is
// measured separately before any native or Rust execution. Neither
// native returned error nor ordinary fatal authority is granted here.
func TestTypedIRDirectSprintlnCompositionFreshSourceFirst(t *testing.T){
    t.Run("native-returned-error",func(t *testing.T){
        const source=`package main
import("fmt";"strconv")
func line()string{return fmt.Sprintln(7)}
func main(){
    _,err:=strconv.ParseUint("bad",10,64)
    fmt.Printf("%v\n",err)
    println(line())
}
`
        typedIRNumericProductionParityExactSourceFirst(t,"example.test/sprintln-native-return-composition",func(*testing.T)string{return source},
            "strconv.ParseUint: parsing \"bad\": invalid syntax\n","7\n\n")
    })
    t.Run("ordinary-fatal",func(t *testing.T){
        const source=`package main
import "fmt"
func main(){
    println(fmt.Sprintln(1))
    panic("stop")
}
`
        const expectedStderr="1\n\npanic: stop\n"
        stderr:=expectedStderr
        typedIRNumericProductionParityCheckedSourceMode(t,"example.test/sprintln-ordinary-fatal-composition","",
            func(*testing.T)string{return source},3,"",&stderr,true,
            typedIRNumericFatalObservation{markers:[]string{"checked direct Go fmt.Sprintln domain","std::process::exit(2)"}})
    })
}
