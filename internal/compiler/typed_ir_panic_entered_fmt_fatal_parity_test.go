package compiler

import "testing"

// Distinct first fatal entered-format witness. The deferred work has
// entirely returned before the actual quoted Printf and plain panic.
// The exact bounded child contract uses GOTRACEBACK=none, not a
// post-execution filter; native and both Go-free Rust children must
// naturally produce both expected streams and exit status two.
const typedIRPanicEnteredFmtFatalParityProgram=`package main
import "fmt"
var transcript string
func add(n int){transcript+=fmt.Sprint(n)}
func collect(v ...any){transcript+=fmt.Sprint(v...)}
func render(n int)string{return fmt.Sprintf("%d",n)}
func work(){
    defer add(9)
    defer collect(7,8)
    transcript+=render(6)
}
func check(bad bool){
    if bad{
        fmt.Printf("entered: %q\n",transcript)
        panic("scoped completed format")
    }
}
func main(){work();check(true)}
`

func TestTypedIRPanicEnteredFmtFatalProductionParity(t *testing.T){
    const stdout="entered: \"67 89\"\n"
    stderr:="panic: scoped completed format\n"
    typedIRNumericProductionParityCheckedStreams(t,"example.invalid/ordinary-entered-fmt-fatal",typedIRPanicEnteredFmtFatalParityProgram,1,stdout,&stderr,
        typedIRNumericFatalObservation{markers:[]string{
            "crate::go_interface_std::print_bytes(",
            "crate::go_fmt_scalar::render(",
            "crate::go_fmt_scalar::print_discard(",
            "crate::typed_ir_goexit::with_defers",
        }})
}
