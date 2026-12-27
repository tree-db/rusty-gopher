package compiler

import "testing"

// Fresh normal-return parity after original-formal alias normalization.
// Distinguishable scalar arguments are evaluated at registration, and
// three deferred calls plus an empty pack run in reverse registration
// order without reversing their individual sampled scalar values.
const typedIRForwardedSprintAliasParityProgram=`package main
import "fmt"
var transcript string
var samples int
func stamp(n int)int{samples=samples*10+n;return n}
func collect(v ...any){transcript+="["+fmt.Sprint(v...)+"]"}
func work(){
    for k:=1;k<4;k++{defer collect(stamp(k),stamp(k+5))}
    collect("now",9)
    defer collect()
    transcript+="<mid>"
}
func main(){
    work()
    if transcript!="[now9]<mid>[][3 8][2 7][1 6]"||samples!=162738{
        println("unexpected deferred observations")
        println(transcript,samples)
    }
    println(transcript,samples)
}
`
func TestTypedIRForwardedSprintAliasProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-forwarded-sprint-alias",typedIRForwardedSprintAliasParityProgram,1)
}
