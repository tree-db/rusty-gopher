package compiler

import "testing"

// Fresh runtime observation of already-concrete operands inside a
// specialized capture-free closure. No closure operand depends on
// the type parameter; only its containing named owner is specialized.
const typedIRConcreteSpecializedClosureSprintParityProgram=`package main
import "fmt"
var transcript string
func record(v ...any){transcript+="["+fmt.Sprint(v...)+"]"}
func work[T ~int|~uint64](unused T){
    func(){
        record("inside",7,8)
        record(false,"/",11)
    }()
}
func main(){
    record("begin")
    work[int](4)
    record("between")
    work[uint64](9223372036854775810)
    record("done")
    if transcript!="[begin][inside7 8][false/11][between][inside7 8][false/11][done]"{
        println("unexpected concrete specialized closure values")
        println(transcript)
    }
    println(transcript)
}
`

func TestTypedIRConcreteSpecializedClosureSprintProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-concrete-specialized-closure-sprint",typedIRConcreteSpecializedClosureSprintParityProgram,1)
}
