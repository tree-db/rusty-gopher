package compiler

import (
 "strings"
 "testing"
)

const typedIRComplexPlainPrintSource = `package main
import ("fmt"; "math")
type Alias = complex64
func identity[T ~complex64|~complex128](x T) T { return x }
func other[T ~complex64|~complex128](x T) T { return x }
func main(){
 small:=Alias(1.25e-7-2e8i)
 large:=complex128(1.25-2.5i)
 neg:=complex(math.Float64frombits(1<<63),math.Inf(1))
 exceptional:=complex(math.Inf(-1),math.NaN())
 both:=complex(math.Float32frombits(1<<31),math.Float32frombits(1<<31))
 fmt.Print("mix:",small,large,"\n")
 fmt.Println(identity[complex64](small),other[complex64](both))
 fmt.Println(identity[complex128](large),other[complex128](neg))
 fmt.Println(exceptional)
 fmt.Printf("%v\n",large)
}
`

func TestTypedIRComplexPlainPrintActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRComplexPlainPrintSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary plain complex source preparation",err)}
 f:=readableStraightActualFunction(t,p,"main")
 var all,plain typedIRComplexFmtBoxes
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&all,&plain)
 if err!=nil||!selected||len(plain)!=1||len(plain[f])!=7||len(all[f])!=8{
  t.Fatal("different exact ordinary default complex box roster",selected,len(plain[f]),len(all[f]),err)
 }
 for v:=range plain[f]{if !all[f][v]{t.Fatal("missing actual plain box in finite storage roster",v)}}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual plain complex emission",err)}
 generated:=readableStraightFunctionText(t,p,f)
 if strings.Count(generated,"checked ordinary complex default scalar")!=7{
  t.Fatal("different exact ordinary plain default adapter count")
 }
 for _,row:=range []struct{name,body string}{
  {"named",`type Named complex128;fmt.Println(Named(1+2i))`},
  {"stored",`var x any=complex128(1+2i);fmt.Println(x)`},
  {"spread",`x:=[]any{complex128(1+2i)};fmt.Println(x...)`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nimport \"fmt\"\nfunc main(){"+row.body+"}\n")
  q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e==nil&&q!=nil{e=emitTypedIR(p,q)}
  if e==nil{t.Fatal("unproved ordinary complex formatting admitted")}
 })}
}
