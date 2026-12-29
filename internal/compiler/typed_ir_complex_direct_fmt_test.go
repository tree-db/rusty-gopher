package compiler

import (
 "go/constant"
 "strings"
 "testing"
)

// Fresh canonical direct scalar complex formatting: exact sampled
// pack and sole-use box receipt, then ordinary native/Rust parity.
func TestTypedIRComplexDirectScalarFmtActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import ("fmt"; "math")
var g128 complex128=1.25-2.5i
func main(){
 x32:=complex(float32(-1.5),float32(2.25))
 y32:=complex(float32(3),float32(-4))
 fmt.Printf("%f|%f\n",x32,y32)
 fmt.Printf("%F\n",complex(float32(1),math.Float32frombits(1<<31)))
 fmt.Printf("%e\n",g128)
 fmt.Printf("%E\n",complex(float32(1),float32(-2)))
 fmt.Printf("%g\n",complex(math.Float64frombits(1<<63),math.Inf(1)))
 fmt.Printf("%G\n",complex(math.Inf(-1),math.NaN()))
 fmt.Printf("%G\n",complex(float32(1.25e-7),float32(-2e8)))
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual complex fmt source preparation",e)}
 f:=readableStraightActualFunction(t,p,"main")
 var boxes typedIRComplexFmtBoxes
 selected,e:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if e!=nil||!selected||len(boxes)!=1||len(boxes[f])!=8{t.Fatal("different exact direct scalar complex fmt box roster",len(boxes),len(boxes[f]),e)}
 // Existing prepared fmt pieces are independently checked against
 // the current literal producer and direct argument source receipt.
 var copied bool
 for site,pieces:=range q.fmtPieces{
  if site.fn!=f{continue}
  for j,piece:=range pieces{
   if piece.index!=0||!typedIRPlainComplexFmtSpec(&piece.spec){continue}
   stale:=append([]typedIRFmtPiece(nil),pieces...)
   stale[j].spec.verb='v'
   q.fmtPieces[site]=stale
   var bad typedIRComplexFmtBoxes
   allowed,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&bad)
   q.fmtPieces[site]=pieces
   if allowed||err==nil||len(bad)!=0||verifyTypedIR(p)!=nil{t.Fatal("copied stale direct complex fmt piece retained source authority",allowed,err)}
   copied=true
   break
  }
  if copied{break}
 }
 if !copied{t.Fatal("missing actual selected complex fmt directive")}
 // A same-width copied pack swap remains ordinary verifier-valid but
 // must fail the exact original argument producer/source occurrence.
 var multi typedIRFmtSite
 var pack,format *IRInstr
 for site,pieces:=range q.fmtPieces{
  if site.fn!=f{continue}
  count:=0
  for _,piece:=range pieces{if piece.index>=0{count++}}
  if count==2{multi=site;break}
 }
 if multi.fn==nil{t.Fatal("missing exact two same-width argument source site")}
 for _,b:=range f.Blocks[1:]{for j:=range b.Instrs{
  op:=&b.Instrs[j]
  if len(op.Results)==1&&op.Results[0]==multi.pack{pack=op}
  if len(op.Results)==1&&op.Results[0]==multi.format{format=op}
 }}
 if pack==nil||pack.Op!=IRComposite||len(pack.Inputs)!=2||format==nil||format.Op!=IRConst||
  format.Constant==nil||format.Constant.Kind()!=constant.String||constant.StringVal(format.Constant)!="%f|%f\n"{t.Fatal("different actual physical two-argument pack and literal")}
 oldInputs:=pack.Inputs
 pack.Inputs=[]IRValueID{oldInputs[1],oldInputs[0]}
 var rejected typedIRComplexFmtBoxes
 allowed,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&rejected)
 ordinary:=verifyTypedIR(p)
 pack.Inputs=oldInputs
 if allowed||err==nil||ordinary!=nil||len(rejected)!=0{t.Fatal("same-width copied source pack reorder retained complex fmt authority",ordinary,err)}
 // The direct identifier producer retains its actual checked Var.
 // Keep source span, physical load/result/type/order and place number
 // unchanged, and change only the two same-typed local symbol identities.
 findProducer:=func(v IRValueID)*IRInstr{
  var found *IRInstr
  for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
   op:=&block.Instrs[j]
   for _,result:=range op.Results{if result==v{
    if found!=nil{t.Fatal("different unique actual direct complex producer")}
    found=op
   }}
  }}
  if found==nil{t.Fatal("missing actual direct complex producer",v)}
  return found
 }
 firstBox,secondBox:=findProducer(oldInputs[0]),findProducer(oldInputs[1])
 if firstBox.Op!=IRBox||secondBox.Op!=IRBox||len(firstBox.Inputs)!=1||len(secondBox.Inputs)!=1{t.Fatal("different actual same-type boxes")}
 firstLoad,secondLoad:=findProducer(firstBox.Inputs[0]),findProducer(secondBox.Inputs[0])
 if firstLoad.Op!=IRLoad||secondLoad.Op!=IRLoad||firstLoad.Type!=secondLoad.Type||
  len(firstLoad.Places)!=1||len(secondLoad.Places)!=1||firstLoad.Places[0]==secondLoad.Places[0]{t.Fatal("different actual same-type direct identifier loads")}
 place,other:=&f.Places[firstLoad.Places[0]],&f.Places[secondLoad.Places[0]]
 if place.Kind!=IRPlaceSymbol||other.Kind!=IRPlaceSymbol||place.Type!=other.Type||place.Symbol==0||other.Symbol==0||place.Symbol==other.Symbol||
  p.Symbols[place.Symbol].Global||p.Symbols[other.Symbol].Global||p.Symbols[place.Symbol].Object==p.Symbols[other.Symbol].Object{t.Fatal("different actual same-type local source places")}
 savedSymbol:=place.Symbol
 place.Symbol=other.Symbol
 ordinary=verifyTypedIR(p)
 allowed,err=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&rejected)
 place.Symbol=savedSymbol
 if allowed||err==nil||ordinary!=nil||len(rejected)!=0{t.Fatal("copied same-type local symbol retained direct complex fmt source authority",ordinary,err)}
 selected,e=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if e!=nil||!selected||len(boxes[f])!=8||verifyTypedIR(p)!=nil{t.Fatal("restored exact direct identifier source receipt",e)}
 // A copied literal and matching prepared directive piece cannot
 // override the independent checked original format constant.
 oldConstant:=format.Constant
 oldPieces:=q.fmtPieces[multi]
 changed:=append([]typedIRFmtPiece(nil),oldPieces...)
 for j:=range changed{if changed[j].index==0{changed[j].spec.verb='G';break}}
 q.fmtPieces[multi]=changed
 format.Constant=constant.MakeString("%G|%f\n")
 allowed,err=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&rejected)
 ordinary=verifyTypedIR(p)
 format.Constant=oldConstant
 q.fmtPieces[multi]=oldPieces
 if allowed||err==nil||ordinary!=nil||len(rejected)!=0{t.Fatal("copied physical format and matching piece retained checked source authority",ordinary,err)}
 selected,e=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if e!=nil||!selected||len(boxes[f])!=8{t.Fatal("restored actual complex fmt receipt",e)}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual direct complex fmt emission",e)}
 generated:=readableStraightFunctionText(t,p,f)
 if strings.Count(generated,"ScalarAtom::Complex64(")!=5||strings.Count(generated,"ScalarAtom::Complex128(")!=3{
  t.Fatal("different exact selected width-specific complex scalar atoms")
 }
 for _,row:=range []struct{name,body string}{
  {"named",`type Named complex128;fmt.Printf("%f",Named(1+2i))`},
  {"flags",`fmt.Printf("%+f",complex128(1+2i))`},
  {"width",`fmt.Printf("%8f",complex128(1+2i))`},
  {"precision",`fmt.Printf("%.1f",complex128(1+2i))`},
  {"default-flags",`fmt.Printf("%+v",complex128(1+2i))`},
  {"default-syntax",`fmt.Printf("%#v",complex128(1+2i))`},
  {"default-width",`fmt.Printf("%8v",complex128(1+2i))`},
  {"default-precision",`fmt.Printf("%.1v",complex128(1+2i))`},
  {"default-stored-box",`var x any=complex128(1+2i);fmt.Printf("%v",x)`},
  {"stored-box",`var x any=complex128(1+2i);fmt.Printf("%f",x)`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nimport \"fmt\"\nfunc main(){"+row.body+"}\n")
  q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e==nil&&q!=nil{e=emitTypedIR(p,q)}
  if e==nil{t.Fatal("adjacent non-direct or nonplain complex formatting acquired authority")}
 })}
 const stdout="(-1.500000+2.250000i)|(3.000000-4.000000i)\n(1.000000-0.000000i)\n(1.250000e+00-2.500000e+00i)\n(1.000000E+00-2.000000E+00i)\n(-0+Infi)\n(-Inf+NaNi)\n(1.25E-07-2E+08i)\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/complex-direct-scalar-fmt",func(t *testing.T)string{return source},stdout,"")
}

// Bare default formatting is an additional exact direct scalar verb,
// not an aggregate, stored interface, syntax or custom formatter grant.
// Exercise the existing checked box roster and actual ordinary output
// with finite, shortest, signed-zero, and exceptional components.
func TestTypedIRComplexDirectDefaultFmtActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import ("fmt";"math")
func main(){
 x32:=complex(float32(-1.5),float32(2.25))
 y32:=complex(float32(3),float32(-4))
 fmt.Printf("%v|%v\n",x32,y32)
 fmt.Printf("%v\n",complex(math.Float64frombits(1<<63),math.Inf(1)))
 fmt.Printf("%v\n",complex(math.Inf(-1),math.NaN()))
 fmt.Printf("%v\n",complex(float32(1.25e-7),float32(-2e8)))
 fmt.Printf("%v\n",complex(math.Float64frombits(1<<63),math.Float64frombits(1<<63)))
 println(fmt.Sprintf("%v|%v",x32,complex128(1.25-2.5i)))
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual default complex fmt source preparation",err)}
 f:=readableStraightActualFunction(t,p,"main")
 var boxes typedIRComplexFmtBoxes
 selected,err:=prepareTypedIRComplexScalarsWithFmtBoxes(p,nil,nil,q,&boxes)
 if err!=nil||!selected||len(boxes)!=1||len(boxes[f])!=8{t.Fatal("different actual bare default complex box roster",len(boxes),len(boxes[f]),err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual bare default complex fmt emission",err)}
 generated:=readableStraightFunctionText(t,p,f)
 if strings.Count(generated,"ScalarAtom::Complex64(")!=4||strings.Count(generated,"ScalarAtom::Complex128(")!=4{t.Fatal("different width-specific default complex scalar atoms")}
 const stdout="(-1.5+2.25i)|(3-4i)\n(-0+Infi)\n(-Inf+NaNi)\n(1.25e-07-2e+08i)\n(-0-0i)\n"
 const stderr="(-1.5+2.25i)|(1.25-2.5i)\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/complex-direct-default-fmt",func(*testing.T)string{return source},stdout,stderr)
}

// Observable fatal message, unlike a silent success-only self-check.
// The existing checked plain-panic complex-only formatter owner remains
// responsible for no-unwind scope; no callbacks or defer are introduced.
func TestTypedIRComplexDirectDefaultFmtPlainPanicActual(t *testing.T){
 const source=`package main
import "fmt"
func main(){
 first:=complex64(1.25+2.5i)
 second:=complex128(-3.5-4.25i)
 panic(fmt.Sprintf("%v|%v",first,second))
}
`
 stderr:="panic: (1.25+2.5i)|(-3.5-4.25i)\n"
 typedIRNumericProductionParityCheckedSourceMode(t,"example.invalid/complex-direct-default-fmt-panic",source,nil,1,"",&stderr,true,
  typedIRNumericFatalObservation{markers:[]string{
   "ScalarAtom::Complex64(","ScalarAtom::Complex128(","crate::typed_ir_runtime::write_bytes(&go_panic_message)",
  }})
}
