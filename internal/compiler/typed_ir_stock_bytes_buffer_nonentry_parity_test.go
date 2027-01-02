package compiler

import "testing"

// Repeated ordinary build calls each own a distinct local zero Buffer. The
// returned string from the first call remains unchanged across later writes.
// Capacity, Bytes aliases and escaping receivers are outside this scope.
const typedIRNonEntryBufferRepeatedProductionProgram = `package main
import "bytes"
func build(s string) string {
    var b bytes.Buffer
    b.WriteString(s)
    return b.String()
}
func main(){
    first:=build("alpha")
    second:=build("β")
    third:=build("")
    println(first,second)
    println(len(third),first,build("again"))
}
`

const typedIRNonEntryBufferRepeatedExpectedStderr = `alpha β
0 alpha again
`

func TestTypedIROrdinaryNonEntryLocalBytesBufferRepeatedParity(t *testing.T) {
    typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-nonentry-buffer", func(*testing.T) string {
        return typedIRNonEntryBufferRepeatedProductionProgram
    }, "", typedIRNonEntryBufferRepeatedExpectedStderr)
}
