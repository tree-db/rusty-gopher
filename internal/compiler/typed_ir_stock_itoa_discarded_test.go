package compiler

import (
 "go/types"
 "strings"
 "testing"
)

// Ordinary discarded and retained decimal calls sample their checked
// argument once. The discarded result needs no Rust string allocation.
func TestTypedIRStockItoaDiscardedActualParity(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "strconv"
var calls int
func next() int { calls++; return -20-calls }
func main() {
 strconv.Itoa(next())
 a:=strconv.Itoa(next())
 strconv.Itoa(next())
 println(a,calls)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil {t.Fatal("actual discarded stock Itoa graph",err)}
 o:=q.nativeNumError
 f:=readableStraightActualFunction(t,p,"main")
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil{t.Fatal("missing actual checked source owner")}
 next,_:=src.Type.Scope().Lookup("next").(*types.Func)
 if next==nil{t.Fatal("missing checked next identity")}
 var counts []int
 var pending IRValueID
 for _,block:=range f.Blocks[1:] {for _,op:=range block.Instrs {
  if o.symbol(op.Symbol)==next {
   if op.Op!=IRCall||len(op.Results)!=1||pending!=0{t.Fatal("different actual single sample",op)}
   pending=op.Results[0]
  }
  if o.symbol(op.Symbol)!=o.itoa{continue}
  if err=o.checkItoa(f,op);err!=nil{t.Fatal("actual retained/discarded Itoa source",err)}
  if pending==0||len(op.Inputs)!=1||op.Inputs[0]!=pending{t.Fatal("different actual sampled Itoa operand",op)}
  pending=0
  counts=append(counts,len(op.Results))
 }}
 if pending!=0||len(counts)!=3||counts[0]!=0||counts[1]!=1||counts[2]!=0{t.Fatal("different actual retained/discarded Itoa roster",counts)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual retained/discarded Itoa emission",err)}
 if got:=strings.Count(readableStraightFunctionText(t,p,f),`format!("{}", `);got!=1{t.Fatal("different actual retained-only decimal projection",got)}
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/stock-itoa-discarded",func(t *testing.T)string{return source},"","-22 3\n")
}
