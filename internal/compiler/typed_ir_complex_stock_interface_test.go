package compiler

import (
    "testing"
)

// These are structurally distinct ordinary programs, not source
// fragments of any SDK holdout.
const typedIRComplexStockSwitchSource=`package main
import "math"
func length(z any) int {
 switch v:=z.(type) {
 case complex64:
  a,b:=float64(real(v)),float64(imag(v));return int(math.Sqrt(a*a+b*b))
 case complex128:
  a,b:=real(v),imag(v);return int(math.Sqrt(a*a+b*b))
 default:return -1
 }
}
func main(){
 println(length(complex64(3+4i)),length(complex128(5-12i)),length("other"))
}
`
const typedIRComplexStockNamedFmtSource=`package main
import ("math";"fmt")
type Wide complex128
type Other complex128
func main(){
 var a any=Wide(6-8i)
 x,ok:=a.(Wide)
 _,wrong:=a.(Other)
 n:=int(math.Sqrt(real(complex128(x))*real(complex128(x))+imag(complex128(x))*imag(complex128(x))))
 m:=n+1
 z:=complex128(1-2i)
 fmt.Printf("%d|%d|%v|%t|%t\n",n,m,z,ok,wrong)
}
`

func TestTypedIRComplexOrdinaryStockInterfaceNativeParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/complex-local-switch-pure-math",
  func(*testing.T)string{return typedIRComplexStockSwitchSource},"","5 13 -1\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/complex-named-assert-stock-scalar-format",
  func(*testing.T)string{return typedIRComplexStockNamedFmtSource},"10|11|(1-2i)|true|false\n","")
}

func TestTypedIRComplexOrdinaryStockInterfaceClosedNativeCrossing(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRComplexStockNamedFmtSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual composed stock/ordinary interface preparation",err)}
 var boxes typedIRComplexFmtBoxes
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if err!=nil||!selected{t.Fatal("actual composed scalar profile",err)}
 f:=readableStraightActualFunction(t,p,"main")
 receipt:=typedIRComplexStockInterfaceCrossings(p,q,boxes)
 if len(boxes[f])!=1||receipt==nil||len(receipt.demands)!=2{t.Fatal("missing independent direct complex fmt receipt and closed stock crossing")}
 localBoxes,asserts:=0,0
 for _,blk:=range f.Blocks[1:]{for _,op:=range blk.Instrs{
  if op.Op==IRBox&&len(op.Results)==1&&!boxes[f][op.Results[0]]&&typedIRComplexOrdinaryInterfaceSiteWithStock(p,q,f,op,receipt){
   if !typedIRComplexStockEmptyInterfaceSite(p,f,op){t.Fatal("missing ordinary empty interface box")}
   localBoxes++
  }
  if op.Op==IRTypeAssert&&typedIRComplexOrdinaryInterfaceSiteWithStock(p,q,f,op,receipt){
   if !typedIRComplexStockEmptyInterfaceSite(p,f,op){t.Fatal("missing ordinary checked comma-ok assertion")}
   asserts++
  }
 }}
 if localBoxes!=1||asserts!=2{t.Fatal("different independent local scalar boxes/assertions",localBoxes,asserts)}
 var pack *IRInstr
 var plan *typedIRStdCallPlan
 for site:=range q.fmtPieces{
  if site.fn!=f{continue}
  plan,err=q.standardInterfaceCall(site.symbol)
  if err!=nil||plan==nil{t.Fatal("missing actual canonical format demand plan",err)}
  for _,blk:=range f.Blocks[1:]{for j:=range blk.Instrs{
   i:=&blk.Instrs[j]
   if len(i.Results)==1&&i.Results[0]==site.pack{pack=i}
  }}
 }
 if pack==nil||pack.Op!=IRComposite||len(pack.Inputs)!=5||plan==nil||
  plan.formatter==0||receipt.demands[plan.formatter]||q.demanded[plan.formatter]{t.Fatal("missing actual direct sequential independent format pack and distinct formatter method")}
 oldDemand,had:=q.demanded[plan.formatter]
 q.demanded[plan.formatter]=true
 badDemand:=typedIRComplexStockInterfaceCrossings(p,q,boxes)
 if had{q.demanded[plan.formatter]=oldDemand}else{delete(q.demanded,plan.formatter)}
 if badDemand!=nil{t.Fatal("copied unrelated actual formatter method demand admitted")}
 if typedIRComplexStockInterfaceCrossings(p,q,boxes)==nil{t.Fatal("restored exact stock-only method demands refused")}
 old:=pack.Inputs
 copied:=append([]IRValueID(nil),old...)
 copied[0],copied[1]=copied[1],copied[0]
 pack.Inputs=copied
 if verifyTypedIR(p)!=nil{t.Fatal("same basic integer boxes must be ordinary verifier-valid")}
 // Existing direct complex receipt still matches its own operand;
 // the new closed crossing must reject reordered basic source samples.
 unchanged:=typedIRComplexDirectFmtBoxes(p,q)
 if len(unchanged[f])!=1{t.Fatal("control changed the independent direct complex receipt")}
 if typedIRComplexStockInterfaceCrossings(p,q,unchanged)!=nil{t.Fatal("copied independent basic stock pack operands admitted")}
 rejected,e:=prepareTypedIRComplexScalarsWithInterfaces(p,nil,nil,q)
 pack.Inputs=old
 if rejected||e==nil{t.Fatal("copied pack acquired composed scalar profile",e)}
 selected,err=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if err!=nil||!selected||verifyTypedIR(p)!=nil{t.Fatal("restored exact composed stock crossing",err)}
}

func TestTypedIRComplexOrdinaryStockInterfaceAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 rows:=[]string{
  `package main
import ("fmt";"math")
func main(){var a any=complex128(3+4i);v,ok:=a.(complex128);println(ok,int(math.Sqrt(real(v))));fmt.Printf("%v",a)}`,
  `package main
import "math"
func main(){var a any=complex128(3+4i);v:=a.(complex128);println(int(math.Sqrt(real(v))))}`,
  `package main
import "math"
func main(){var a any=[1]complex128{3+4i};println(a!=nil,int(math.Sqrt(4)))}`,
  `package main
import "math"
type C complex128
type I interface{Read() int}
func(v C)Read()int{return int(real(v))}
func main(){var a I=C(3+4i);println(a.Read(),int(math.Sqrt(4)))}`,
 }
 for j,source:=range rows{
  p:=readableStraightActualSource(t,source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  if err==nil{t.Fatalf("adjacent unsupported interface/native crossing %d acquired authority",j)}
 }
}
