package compiler

import "testing"

// Fresh direct-only and independently composed returned-error commands.
// Numeric uintptr high-bit/max values must remain unsigned decimal; no
// pointer/unsafe conversion or application fault path is exercised.
const typedIRDirectSprintUintptrParityProgram=`package main
import "fmt"
func main(){
    high,max:=uintptr(9223372036854775808),uintptr(18446744073709551615)
    got:=fmt.Sprint(high,max)
    mixed:=fmt.Sprint("u:",max,"/",high)
    fmt.Sprint(max)
    if got!="9223372036854775808 18446744073709551615"||mixed!="u:18446744073709551615/9223372036854775808"{
        println("unexpected numeric uintptr")
        println(got,mixed)
    }
    println(got,mixed)
}
`
const typedIRComposedSprintUintptrParityProgram=`package main
import ("fmt";"strconv")
func observe(label,input string,want uintptr,ok bool,wantText string){
    value,err:=strconv.ParseUint(input,10,64)
    fmt.Print(label,": ")
    fmt.Println(err)
    u:=uintptr(value)
    got:=fmt.Sprint(u,"#",want)
    fmt.Sprint(u)
    if u!=want||(err==nil)!=ok||got!=wantText{
        println("unexpected numeric uintptr",label)
        println(got)
    }
    println(label,got)
}
func main(){
    observe("high","9223372036854775808",uintptr(9223372036854775808),true,"9223372036854775808#9223372036854775808")
    observe("max","18446744073709551616",uintptr(18446744073709551615),false,"18446744073709551615#18446744073709551615")
}
`
func TestTypedIRDirectSprintUintptrProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-sprint-uintptr-direct",typedIRDirectSprintUintptrParityProgram,1)
}
func TestTypedIRComposedSprintUintptrProductionParity(t *testing.T){
    const expectedStdout="high: <nil>\nmax: strconv.ParseUint: parsing \"18446744073709551616\": value out of range\n"
    typedIRNumericProductionParityStreams(t,"example.invalid/ordinary-sprint-uintptr-composed",typedIRComposedSprintUintptrParityProgram,2,expectedStdout)
}
