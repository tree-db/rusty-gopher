package compiler

import "testing"

// Fresh distinct initialized-value command after the broader source
// proof: the interface boxes retain earlier copies even when the
// original concrete globals change before the range begins.
func TestTypedIRFmtRangeConcreteInitializedFreshParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
type Pair struct{ X,Y int }
type Outer struct{ V Pair; Z int }
type Row struct{ Data, Test any }
var low=Outer{Pair{2,8},3}
var high=Outer{Pair{5,13},21}
var gate=7
var rows=[]Row{{low,gate==7},{high,gate>10}}
func main(){
 low.V.X=99
 gate=20
 for index,item:=range rows{
  if index==0{fmt.Printf("first ")}
  fmt.Printf("%d=%v:%v\n",index,item.Data,item.Test)
 }
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("fresh concrete range initialized source",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("fresh actual concrete range initialized source emission",err)}
 const expected="first 0={{2 8} 3}:true\n1={{5 13} 21}:false\n"
 typedIRNumericProductionParityExactStreams(t,"example.test/concrete-range-initialized-live",source,expected,"")
}
