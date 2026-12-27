package compiler

import "testing"

// Fresh normal-return witness of actual generic named callers, with
// two concrete scalar instantiations and a mutation after the first
// registration. Both deferred packs must retain their sampled values.
const typedIRForwardedSprintSpecializedCallerParityProgram=`package main
import "fmt"
var transcript string
func record(v ...any){transcript+="["+fmt.Sprint(v...)+"]"}
func send[T ~int|~uint64](a,b T){record(a,b)}
func later[T ~int|~uint64](a,b T){
    defer record(a,b)
    a=b
    defer record(b,a)
    record("live",a)
}
func main(){
    send[int](-7,3)
    send[uint64](9223372036854775808,18446744073709551615)
    later[int](-9,4)
    later[uint64](18446744073709551615,9223372036854775809)
    if transcript!="[-7 3][9223372036854775808 18446744073709551615][live4][4 4][-9 4][live9223372036854775809][9223372036854775809 9223372036854775809][18446744073709551615 9223372036854775809]"{
        println("unexpected specialized forwarded values")
        println(transcript)
    }
    println(transcript)
}
`

func TestTypedIRForwardedSprintSpecializedCallerProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-forwarded-sprint-specialized-caller",typedIRForwardedSprintSpecializedCallerParityProgram,1)
}
