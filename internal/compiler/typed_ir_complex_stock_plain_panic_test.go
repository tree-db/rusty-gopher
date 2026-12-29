package compiler

import(
 "go/types"
 "strings"
 "testing"
)

// The original import-free scalar interface proof remains separate
// from the new independently sealed ordinary math stock crossing.
// A live math import alone grants no other native/interface effect.
func TestTypedIRComplexStockCompositionBoxBoundary(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const plain=`package main
func main(){var x any=complex128(3+4i); v,ok:=x.(complex128);println(real(v),ok)}
`
 composed:=strings.Replace(strings.Replace(plain,"package main","package main\nimport \"math\"",1),"println(real(v),ok)","println(real(v),ok,math.Float64bits(1))",1)
 for _,row:=range []struct{name,source string;composed bool}{{"import-free",plain,false},{"live-math",composed,true}}{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
   if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked complex boxing source",e)}
   f:=readableStraightActualFunction(t,p,"main")
   owner:=p.SourcePackage(f.Package)
   if owner==nil||owner.Type==nil{t.Fatal("missing actual box source owner")}
   if row.composed{
    if len(owner.Type.Imports())!=1||owner.Type.Imports()[0].Path()!="math"||!q.ownsStandardImport(owner.Type,owner.Type.Imports()[0])||
      stock.mathPure==nil||stock.mathPure.revalidate()!=nil||!typedIRComplexOrdinaryStockImports(p,q,false){
     t.Fatal("missing independently admitted live math owner")
    }
   }else if len(owner.Type.Imports())!=0{t.Fatal("different import-free profile")}
   boxes,asserts:=0,0
   for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
    if i.Op==IRBox||i.Op==IRTypeAssert{
     if !typedIRComplexOrdinaryInterfaceSite(p,q,f,i){t.Fatal("missing actual original import-free scalar interface proof")}
     if i.Op==IRBox{boxes++}else{asserts++}
    }
   }}
   if boxes!=1||asserts!=1{t.Fatal("different actual complex box/comma-ok roster",boxes,asserts)}
   selected,e:=prepareTypedIRComplexScalarsWithInterfaces(p,nil,nil,q)
   if row.composed{
    receipt:=typedIRComplexStockInterfaceCrossings(p,q,nil)
    if receipt==nil||len(receipt.demands)!=0{t.Fatal("missing exact callback-free live math crossing")}
    if !selected||e!=nil{t.Fatal("actual live math complex box/assertion refused",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual live math source emission",e)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/complex-live-math-box-boundary",
     func(*testing.T)string{return row.source},"","+3.000000e+000 true 4607182418800017408\n")
   }else{
    if !selected||e!=nil{t.Fatal("existing import-free complex box/assertion refused",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("existing import-free complex source emission",e)}
   }
  })
 }
}

// The actual direct complex fmt argument proof is reusable as a
// callback-free imported package leaf for the existing ordinary
// no-unwind panic scope, never as a general formatter/panic permission.
func TestTypedIRPlainPanicDirectComplexFmtActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const fatal=`package main
import "fmt"
func checked(n int){
 z:=complex(float64(n),float64(n+1))
 fmt.Printf("%G\n",z)
 s:=fmt.Sprintf("%f",z)
 if n<0{panic(s)}
}
func main(){checked(-2)}
`
 for _,row:=range []struct{name,source,stdout string;fatal bool}{
  {"fatal",fatal,"(-2-1i)\n",true},
  {"normal",strings.Replace(fatal,"checked(-2)","checked(2)",1),"(2+3i)\n",false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked direct complex fmt panic source",e)}
  f:=readableStraightActualFunction(t,p,"checked")
  owner:=p.SourcePackage(f.Package)
  if owner==nil||owner.Type==nil||len(owner.Type.Imports())!=1{t.Fatal("missing actual complex fmt caller owner")}
  imported:=owner.Type.Imports()[0]
  if typedIRPlainPanicFmtLeaf(p,q,owner.Type,imported)||!typedIRPlainPanicComplexFmtLeaf(p,q,owner.Type,imported)||
      typedIRPlainPanicComplexFmtLeaf(p,q,owner.Type,types.NewPackage("fmt","fmt")){
   t.Fatal("different actual canonical direct complex fmt leaf")
  }
  receipt:=typedIRComplexDirectFmtBoxes(p,q)
  if len(receipt)!=1||len(receipt[f])!=2{t.Fatal("different actual exact panic command complex fmt boxes")}
  if e=typedIRPlainStringPanicScope(p,q,f);e!=nil{t.Fatal("actual no-unwind direct complex fmt panic scope",e)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual direct complex fmt panic source emission",e)}
  body:=readableStraightFunctionText(t,p,f)
  if strings.Count(body,"ScalarAtom::Complex128(")!=2||strings.Count(body,"std::process::exit(2)")!=1{
   t.Fatal("different actual exact no-unwind complex fmt source markers")
  }
  if row.fatal{
   want:="panic: (-2.000000-1.000000i)\n"
   typedIRNumericProductionParityCheckedStreams(t,"example.test/direct-complex-fmt-fatal",row.source,1,row.stdout,&want,typedIRNumericFatalObservation{markers:[]string{"ScalarAtom::Complex128","std::process::exit(2)"}})
  }else{
   typedIRNumericProductionParityExactSourceFirst(t,"example.test/direct-complex-fmt-normal",func(t *testing.T)string{return row.source},row.stdout,"")
  }
 })}
 for _,row:=range []struct{name,source string;leaf bool;reason string}{
  {"mixed",strings.Replace(fatal,`fmt.Sprintf("%f",z)`,`fmt.Sprintf("%f/%d",z,n)`,1),false,"opaque imported package fmt"},
  {"active-defer",strings.Replace(strings.Replace(fatal,"func checked(n int){","func noop(){}\nfunc checked(n int){\n defer noop()",1),"checked(-2)","checked(-3)",1),true,"deferred registration requires the unwind owner"},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent checked source",e)}
  f:=readableStraightActualFunction(t,p,"checked")
  owner:=p.SourcePackage(f.Package)
  if owner==nil||owner.Type==nil||len(owner.Type.Imports())!=1{t.Fatal("missing actual adjacent fmt owner")}
  if got:=typedIRPlainPanicComplexFmtLeaf(p,q,owner.Type,owner.Type.Imports()[0]);got!=row.leaf{t.Fatal("different actual adjacent complex fmt leaf",got)}
  if e=typedIRPlainStringPanicScope(p,q,f);e==nil||!strings.Contains(e.Error(),row.reason){t.Fatal("adjacent mixed/active unwind scope admitted",e)}
 })}
}
