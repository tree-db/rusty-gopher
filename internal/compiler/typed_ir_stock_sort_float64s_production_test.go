package compiler

import (
 "bytes"
 "testing"
)

// Distinct NaN payloads/signs, signaling NaNs, signed zero, duplicate
// ordinary values, infinities, and outside-view sentinels at all PDQ
// cutoffs. Each actual bit word is compared against native Go, not
// merely numerical sortedness. The same source uses direct canonical
// calls, generic callable formal transfer, and locally stored values.
const typedIRStockFloat64sParityProgram = `package main
import (
 "math"
 order "sort"
)
func apply[T any](x []T, action func([]T)){action(x)}
func row(n, mode int){
 bits:=[16]uint64{0x7ff8000000000001,0x8000000000000000,0x3ff0000000000000,0xfff8000000000002,0,0x7ff0000000000000,0xfff0000000000000,0x7ff0000000000003,0xbff0000000000000,0x4000000000000000,0xfff0000000000005,0x7ff8000000000004,0,0x8000000000000000,0x3ff0000000000000,0xbff0000000000000}
 var backing [132]float64
 backing[0]=math.Float64frombits(0x7ff8000000009988)
 backing[n+1]=math.Float64frombits(0xfff8000000008877)
 for i:=0;i<n;i++ {backing[i+1]=math.Float64frombits(bits[(i*7+n*3)%len(bits)])}
 view:=backing[1:n+1]
 alias:=view
 if mode==0 {order.Float64s(view)} else if mode==1 {apply(view,order.Float64s)} else {f:=order.Float64s;f(view)}
 println(n,mode,len(alias),cap(alias))
 println(math.Float64bits(backing[0]))
 for i:=0;i<len(alias);i++ {println(math.Float64bits(alias[i]))}
 println(math.Float64bits(backing[n+1]))
}
func main(){
 var absent []float64
 order.Float64s(absent)
 f:=order.Float64s;f(absent)
 println(absent==nil,len(absent))
 for _,n:=range []int{0,1,2,12,13,49,50,51,63,64,127,128,129}{for mode:=0;mode<3;mode++{row(n,mode)}}
}
`

func TestTypedIRStockFloat64sActualSource(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 for _,readable:=range []bool{false,true}{
  name:="default";if readable{name="readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,typedIRStockFloat64sParityProgram)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.sortInts==nil||verifyTypedIR(p)!=nil{t.Fatal("actual Float64s source",err)}
   owner:=stock.sortInts
   if !owner.needsFloat64Kernel()||len(owner.owners)!=1||len(owner.receipts)!=6||stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different actual Float64s owner")}
   direct,retained:=0,0
   for f,sites:=range owner.sites{for _,site:=range sites{
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q},site.instruction)
    if err!=nil||!handled||!bytes.Contains([]byte(code),[]byte("crate::go_slices_sort::sort_func"))||!bytes.Contains([]byte(code),[]byte("a.is_nan() && !b.is_nan()")){t.Fatal("different direct Float64s kernel",code,err)}
    direct++
   }}
   for f,refs:=range owner.references{for _,site:=range refs{
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q},site.reference.instruction)
    if err!=nil||!handled||!bytes.Contains([]byte(code),[]byte("crate::go_slices_sort::sort_func"))||!bytes.Contains([]byte(code),[]byte("crate::go_callable::Func::direct")){t.Fatal("different retained Float64s kernel",code,err)}
    retained++
   }}
   if direct!=2||retained!=3{t.Fatal("different actual Float64s direct/retained roster",direct,retained)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual Float64s source emission",err)}
   if !bytes.Equal(p.Compiler.files["src/go_slices_sort.rs"],typedIRSlicesSortRuntime)||bytes.Count(p.Compiler.files["src/main.rs"],[]byte("mod go_slices_sort;"))!=1{t.Fatal("different exact shared source-faithful PDQ asset/root declaration")}
   t.Logf("EXACT_STOCK_FLOAT64S_SOURCE readable=%t direct=%d retained=%d",readable,direct,retained)
  })
 }
}
func TestTypedIRStockFloat64sOrdinaryProductionParity(t *testing.T){
 typedIRNumericProductionParity(t,"example.invalid/ordinary-stock-float64s",typedIRStockFloat64sParityProgram,2185)
}
