package compiler

import "testing"

// A runtime string length is an independent ordinary scalar source
// operand, not a constant or local direct callable producer.
func TestTypedIRDirectSprintlnRuntimeStringLenFreshSourceFirst(t *testing.T){
    const source=`package main
import "fmt"
func main(){
    s:="abc"
    println(fmt.Sprintln(len(s))=="3\n")
    s="\xffa"
    println(fmt.Sprintln(len(s))=="2\n")
}
`
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/sprintln-runtime-string-len",func(*testing.T)string{return source},"","true\ntrue\n")
}
