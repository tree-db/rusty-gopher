package compiler

import "testing"

// Distinct normal-return observation of argument evaluation at each
// registration, not only evaluation order in the final accumulated
// trace. The post-registration samples are checked independently of
// the final LIFO transcript.
const typedIRForwardedSprintRegistrationParityProgram=`package main
import "fmt"
var transcript string
var samples int
var first,second,third,beforeReturn int
func stamp(n int)int{samples=samples*10+n;return n}
func record(v ...any){transcript+="["+fmt.Sprint(v...)+"]"}
func work(){
    for k:=1;k<=3;k++{
        defer record(stamp(k),stamp(k+5))
        if k==1{first=samples}else if k==2{second=samples}else{third=samples}
    }
    record("direct",7)
    defer record()
    transcript+="<return>"
    beforeReturn=samples
}
func main(){
    work()
    if first!=16||second!=1627||third!=162738||beforeReturn!=162738||samples!=162738||
        transcript!="[direct7]<return>[][3 8][2 7][1 6]"{
        println("unexpected defer registration samples")
        println(first,second,third,beforeReturn,samples,transcript)
    }
    println(first,second,third,beforeReturn,samples,transcript)
}
`
func TestTypedIRForwardedSprintRegistrationProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-forwarded-sprint-registration",typedIRForwardedSprintRegistrationParityProgram,1)
}
