package compiler

import "testing"

// A fresh ordinary composed command. The actual native returned error
// is formatted by the preexisting checked formatter while a separate
// private scalar Sprint pack observes the ParseUint scalar result.
// The scalar/nil guards produce extra stderr rows on failure.
const typedIRDirectSprintNativeReturnProductionProgram = `package main
import ("fmt";"strconv")
func observe(label,input string,want uint64,ok bool,wantText string){
    value,err:=strconv.ParseUint(input,10,64)
    fmt.Print(label,": ")
    fmt.Println(err)
    got:=fmt.Sprint(value,"/",ok)
    if value!=want || (err==nil)!=ok || got!=wantText{
        println("unexpected",label)
        println("actual",value,got)
    }
    println(label,"["+got+"]")
}
func main(){
    observe("success","42",42,true,"42/true")
    observe("syntax","broken",0,false,"0/false")
    observe("range","18446744073709551616",18446744073709551615,false,"18446744073709551615/false")
}
`

func TestTypedIRDirectSprintNativeReturnProductionParity(t *testing.T){
    const expectedStdout="success: <nil>\n"+
        "syntax: strconv.ParseUint: parsing \"broken\": invalid syntax\n"+
        "range: strconv.ParseUint: parsing \"18446744073709551616\": value out of range\n"
    typedIRNumericProductionParityStreams(t,"example.invalid/ordinary-composed-sprint-native",typedIRDirectSprintNativeReturnProductionProgram,3,expectedStdout)
}
