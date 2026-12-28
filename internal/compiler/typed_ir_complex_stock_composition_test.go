package compiler

import (
 "go/types"
 "testing"
)

// Existing checked scalar maps, pure math, decimal and non-complex
// formatting compose only via their own final ordinary source owners.
func TestTypedIRComplexOrdinaryStockCompositionActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import ("fmt"; "math"; "strconv")
func main(){
 var p64 complex64
 n64:=complex(float32(0),math.Float32frombits(1<<31))
 m64:=map[complex64]string{p64:"first"}
 m64[n64]="updated"
 a64:=complex(float32(5),float32(math.NaN()))
 b64:=complex(float32(5),math.Float32frombits(math.Float32bits(imag(a64))^2))
 m64[a64]="a";m64[b64]="b"
 _,ok64a:=m64[a64];_,ok64b:=m64[b64]
 fmt.Printf("%s %s %t %t %d\n",strconv.Itoa(len(m64)),m64[p64],ok64a,ok64b,math.Float32bits(imag(n64)))
 var p128 complex128
 n128:=complex(float64(0),math.Float64frombits(1<<63))
 m128:=map[complex128]string{p128:"first"}
 m128[n128]="changed"
 a128:=complex(float64(7),math.NaN())
 b128:=complex(float64(7),math.Float64frombits(math.Float64bits(imag(a128))^2))
 m128[a128]="a";m128[b128]="b"
 _,ok128a:=m128[a128];_,ok128b:=m128[b128]
 fmt.Printf("%s %s %t %t %d\n",strconv.Itoa(len(m128)),m128[p128],ok128a,ok128b,math.Float64bits(imag(n128)))
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual complex and canonical stock preparation",e)}
 f:=readableStraightActualFunction(t,p,"main")
 owner:=p.SourcePackage(f.Package)
 if owner==nil||owner.Type==nil{t.Fatal("missing actual composed source owner")}
 seen:=map[string]*types.Package{}
 for _,dep:=range owner.Type.Imports(){
  if dep==nil||seen[dep.Path()]!=nil||!q.ownsStandardImport(owner.Type,dep){t.Fatal("different actual canonical stock import owner",dep)}
  seen[dep.Path()]=dep
 }
 if len(seen)!=3||seen["fmt"]==nil||seen["math"]==nil||seen["strconv"]==nil{
  t.Fatal("different actual three live stock import owners",seen)
 }
 kinds:=map[types.BasicKind]bool{}
 for _,typ:=range p.Types{
  if m,ok:=typedIRComplexScalarMap(typ.Go,p.GoSizes);ok{
   if !types.Identical(m.Elem(),types.Typ[types.String]){t.Fatal("unexpected complex map element type")}
   kinds[typedIRComplexKind(m.Key())]=true
  }
 }
 if len(kinds)!=2||!kinds[types.Complex64]||!kinds[types.Complex128]{t.Fatal("different actual direct complex scalar map types",kinds)}
 if !typedIRComplexOrdinaryStockImports(p,q,false)||typedIRComplexOrdinaryStockImports(p,nil,false)||typedIRComplexOrdinaryStockImports(p,q,true){t.Fatal("different exact ordinary stock composition scope")}
 // Independent copied owner receipt adverse for each actual provider;
 // never broaden the original source/IR or physical ownership.
 for _,dep:=range seen{
  old:=q.standardUses[owner.Type][dep]
  q.standardUses[owner.Type][dep]=false
  bad:=typedIRComplexOrdinaryStockImports(p,q,false)
  q.standardUses[owner.Type][dep]=old
  if ordinary:=verifyTypedIR(p);ordinary!=nil||bad||!typedIRComplexOrdinaryStockImports(p,q,false){
   t.Fatal("stale copied canonical stock owner retained complex composition",dep,bad,ordinary)
  }
 }
 selected,e:=prepareTypedIRComplexScalarsWithInterfaces(p,nil,nil,q)
 if e!=nil||!selected{t.Fatal("actual existing complex scalar/map profile composed with stock",e)}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary complex stock emission",e)}
 // Actual independently admitted foreign stock does not gain a
 // complex-composition import receipt simply by being available.
 const foreign=`package main
import "math/bits"
func main(){var x complex64; m:=map[complex64]int{x:3};println(m[x],bits.OnesCount64(uint64(len(m))))}
`
 other:=readableStraightActualSource(t,foreign)
 otherQ,otherStock,e:=typedIRErrorsJoinPrepareOrdinary(other)
 if e!=nil||otherQ==nil||otherStock==nil||!otherStock.matches(other,otherQ)||verifyTypedIR(other)!=nil{t.Fatal("actual adjacent independently prepared foreign owner",e)}
 foreignMain:=readableStraightActualFunction(t,other,"main")
 foreignSource:=other.SourcePackage(foreignMain.Package)
 if foreignSource==nil||foreignSource.Type==nil||len(foreignSource.Type.Imports())!=1||!otherQ.ownsStandardImport(foreignSource.Type,foreignSource.Type.Imports()[0]){
  t.Fatal("missing actual adjacent live foreign owner")
 }
 if typedIRComplexOrdinaryStockImports(other,otherQ,false){t.Fatal("foreign stock import acquired complex composition")}
 selected,e=prepareTypedIRComplexScalarsWithInterfaces(other,nil,nil,otherQ)
 if e==nil||selected{t.Fatal("foreign stock acquired existing complex profile")}
 const stdout="3 updated false false 2147483648\n3 changed false false 9223372036854775808\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/complex-ordinary-stock-composition",func(t *testing.T)string{return source},stdout,"")
}
