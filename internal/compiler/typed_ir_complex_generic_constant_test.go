package compiler

import (
 "go/types"
 "strings"
 "testing"
)

const typedIRGenericComplexConstantSource = `package main
import "fmt"
type Complex interface{ ~complex64 | ~complex128 }
const midpoint = 1 + 0x1p-24 + 0x1p-80
const both = midpoint + midpoint*1i
func precise[T Complex]() T { return T(midpoint) }
func floatRounded[T Complex]() T { return T(float64(midpoint)) }
func complexPrecise[T Complex]() T { return T(both) }
func complexRounded[T Complex]() T { return T(complex128(both)) }
func zero[T Complex]() T { return T(0) }
func widen[T Complex](x T) complex128 { return complex128(x) }
func narrow[T Complex](x T) complex64 { return complex64(x) }
func main(){
 fmt.Println(precise[complex64](),floatRounded[complex64]())
 fmt.Println(precise[complex128](),floatRounded[complex128]())
 fmt.Println(complexPrecise[complex64](),complexRounded[complex64]())
 fmt.Println(complexPrecise[complex128](),complexRounded[complex128]())
 fmt.Println(zero[complex64](),zero[complex128]())
 fmt.Println(widen[complex64](complex64(1.25-2i)),narrow[complex128](complex128(1.25-2i)))
}
`

func TestTypedIRGenericComplexConstantActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRGenericComplexConstantSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual generic checked source preparation",err)}
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,nil)
 if err!=nil||!selected{t.Fatal("actual generic complex finite profile",err)}
 counts,regular:=map[string]int{},0
 for _,f:=range p.Functions{
  if f==nil||f.Decl==nil{continue}
  name:=f.Decl.Name.Name
  switch name{case "precise","floatRounded","complexPrecise","complexRounded","zero","widen","narrow":default:continue}
  for _,blk:=range f.Blocks[1:]{for row,op:=range blk.Instrs{
   if op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Results)!=1{continue}
   from,to:=f.Values[op.Inputs[0]].Type,f.Values[op.Results[0]].Type
   e:=irRustEmitter{p:p,fn:f,interfaces:q,complexScalars:true,block:blk.ID,instructionIndex:row}
   k:=typedIRComplexKind(p.Types[to].Go)
   if k!=types.Complex64&&k!=types.Complex128{continue}
   value,proved,err:=e.complexGenericConstantConversion(op,from,to)
   if name=="widen"||name=="narrow"{
    if value!=nil||proved||err!=nil{t.Fatal("runtime typed conversion acquired constant authority")}
    code,handled,e2:=e.complexConvert(op,from,to,"actual_value")
    if e2!=nil||!handled||code!="actual_value."+name+"()"{t.Fatal("ordinary checked runtime conversion changed",code,e2)}
    regular++;continue
   }
   if value==nil||!proved||err!=nil{t.Fatal("missing actual generic constant source and physical receipt",name,err)}
   code,handled,e2:=e.complexConvert(op,from,to,"actual_value")
   if e2!=nil||!handled||strings.Contains(code,"actual_value"){t.Fatal("different actual direct constant target rendering",name,code,e2)}
   var real,imag string
   if k==types.Complex64{
    real,imag="0x3f800000u32","0x00000000u32"
    if name=="complexPrecise"||name=="complexRounded"{imag=real}
    if name=="zero"{real="0x00000000u32"}
   }else{
    real,imag="0x3ff0000010000000u64","0x0000000000000000u64"
    if name=="complexPrecise"||name=="complexRounded"{imag=real}
    if name=="zero"{real="0x0000000000000000u64"}
   }
   if !strings.Contains(code,"("+real+")")||!strings.Contains(code,"("+imag+")"){t.Fatal("different checked source then target width constant rounding",name,k,code)}
   counts[name]++
  }}
 }
 if regular!=2||len(counts)!=5{t.Fatal("different actual generic conversion roster",counts,regular)}
 for name,n:=range counts{if n!=2{t.Fatal("missing both concrete target widths",name,n)}}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary generic complex rendering",err)}
}
