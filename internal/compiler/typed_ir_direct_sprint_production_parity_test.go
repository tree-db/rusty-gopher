package compiler

import "testing"

// Observe only the qualified direct, non-callback fmt.Sprint subset.
// A wrong returned byte string adds an extra line even if the target
// otherwise agrees with native Go. Discarded calls still sample their
// argument expressions once in source order.
const typedIRDirectSprintProductionProgram = `package main
import "fmt"
var trace int
func mark(n int) int { trace=trace*10+n; return n }
func row(label,got,want string){
    if got!=want { println("unexpected",label); println("bytes",got) }
    println(label,"["+got+"]")
}
func main(){
    row("empty",fmt.Sprint(),"")
    row("one",fmt.Sprint(-17),"-17")
    row("numbers",fmt.Sprint(1,2,uint64(18446744073709551615)),"1 2 18446744073709551615")
    row("string-middle",fmt.Sprint(3,"middle",4),"3middle4")
    row("empty-middle",fmt.Sprint(5,"",6),"56")
    row("bools",fmt.Sprint(true,false),"true false")
    row("mixed",fmt.Sprint("a",true,7,"z"),"atrue 7z")
    row("unicode",fmt.Sprint("λ界",8," café"),"λ界8 café")
    fmt.Sprint(mark(1),mark(2))
    if trace!=12 { println("unexpected discard"); println(trace) }
    println("discard",trace)
}
`

func TestTypedIRDirectSprintProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-direct-sprint-native",typedIRDirectSprintProductionProgram,9)
}
