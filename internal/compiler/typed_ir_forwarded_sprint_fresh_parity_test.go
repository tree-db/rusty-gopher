package compiler

import "testing"

// Fresh normal-return observation of the independently qualified
// private variadic forwarding source. The loop samples distinguishable
// scalar arguments at registration; deferred calls run in reverse
// registration order without reversing or replaying those arguments.
const typedIRForwardedSprintFreshParityProgram=`package main
import "fmt"
var history string
var trace int
func mark(n int)int{trace=trace*10+n;return n}
func collect(v ...any){history+="["+fmt.Sprint(v...)+"]"}
func work(){
    for k:=1;k<=2;k++{defer collect(mark(k),mark(k+2))}
    collect("direct",9)
    defer collect()
    history+="<body>"
}
func main(){
    work()
    if history!="[direct9]<body>[][2 4][1 3]"||trace!=1324{
        println("unexpected deferred observations")
        println(history,trace)
    }
    println(history,trace)
}
`
func TestTypedIRForwardedSprintFreshProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-forwarded-sprint-fresh",typedIRForwardedSprintFreshParityProgram,1)
}
