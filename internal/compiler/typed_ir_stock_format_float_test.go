package compiler

import (
 "go/ast"
 "go/constant"
 "strings"
 "testing"
)

// The ordinary direct provider shares the existing shortest decimal
// kernel; every retained result is fresh, and a discarded result still
// evaluates the sampled numeric argument once.
func TestTypedIRStockFormatFloatShortestActualParity(t *testing.T) {
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import ("strconv"; "math")
var calls int
func sample(x float64) float64 { calls++; return x }
func main(){
 println(strconv.FormatFloat(sample(3.1415926535),'e',-1,32))
 println(strconv.FormatFloat(sample(3.1415926535),'E',-1,32))
 println(strconv.FormatFloat(sample(3.1415926535),'g',-1,32))
 println(strconv.FormatFloat(sample(3.1415926535),'e',-1,64))
 println(strconv.FormatFloat(sample(3.1415926535),'E',-1,64))
 println(strconv.FormatFloat(sample(3.1415926535),'g',-1,64))
 strconv.FormatFloat(sample(1.25),'E',-1,32)
 println(calls)
 println(strconv.FormatFloat(0.0001,'g',-1,64))
 println(strconv.FormatFloat(0.00001,'g',-1,64))
 println(strconv.FormatFloat(999999.0,'g',-1,64))
 println(strconv.FormatFloat(1000000.0,'g',-1,64))
 println(strconv.FormatFloat(1e23,'g',-1,64))
 n:=math.Float64frombits(1<<63)
 println(strconv.FormatFloat(n,'e',-1,32))
 println(strconv.FormatFloat(n,'E',-1,64))
 println(strconv.FormatFloat(n,'g',-1,64))
 println(strconv.FormatFloat(0.0,'E',-1,64))
 println(strconv.FormatFloat(math.Inf(1),'e',-1,32))
 println(strconv.FormatFloat(math.Inf(-1),'E',-1,64))
 println(strconv.FormatFloat(math.NaN(),'g',-1,64))
 println(strconv.FormatFloat(math.Float64frombits(1),'e',-1,64))
 println(strconv.FormatFloat(math.Float64frombits(0x7fefffffffffffff),'e',-1,64))
 println(strconv.FormatFloat(1.401298464324817e-45,'e',-1,32))
 println(strconv.FormatFloat(3.4028234663852886e38,'E',-1,32))
}
`
 const want="3.1415927e+00\n3.1415927E+00\n3.1415927\n3.1415926535e+00\n3.1415926535E+00\n3.1415926535\n7\n0.0001\n1e-05\n999999\n1e+06\n1e+23\n-0e+00\n-0E+00\n-0\n0E+00\n+Inf\n-Inf\nNaN\n5e-324\n1.7976931348623157e+308\n1e-45\n3.4028235E+38\n"
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil {t.Fatal("actual stock shortest FormatFloat graph",err)}
 o:=q.nativeNumError
 f:=readableStraightActualFunction(t,p,"main")
 modes:=map[typedIRFormatFloatMode]int{}
 retained,discarded:=0,0
 var first *IRInstr
 for bi:=1;bi<len(f.Blocks);bi++ {for j:=range f.Blocks[bi].Instrs {
  op:=&f.Blocks[bi].Instrs[j]
  if o.symbol(op.Symbol)!=o.formatFloat{continue}
  mode,err:=o.checkFormatFloat(f,*op)
  if err!=nil{t.Fatal("different actual shortest format receipt",err)}
  modes[mode]++
  if len(op.Results)==0{discarded++}else{retained++}
  if first==nil{first=op}
 }}
 if retained!=22||discarded!=1||len(modes)!=6||first==nil{t.Fatal("different actual shortest format roster",retained,discarded,modes)}
 frame:=o.formatFloatFrame(f)
 at:=frame.defs[first.Inputs[1]]
 control:=&f.Blocks[at.block].Instrs[at.row]
 if control.Op!=IRConst{t.Fatal("expected exact physical mode constant",control)}
 old:=control.Constant
 control.Constant=constant.MakeInt64('f')
 if err=verifyTypedIR(p);err!=nil{t.Fatal("expected verifier-valid copied different mode",err)}
 if _,err=o.checkFormatFloat(f,*first);err==nil{t.Fatal("accepted different physical mode constant")}
 control.Constant=old
 src:=p.SourcePackage(f.Package)
 var modeExpr ast.Expr
 ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr)
  if ok&&p.SpanNode(call)==first.Span&&len(call.Args)==4{modeExpr=ast.Unparen(call.Args[1])}
  return true
 })
 if src==nil||src.Info==nil||modeExpr==nil{t.Fatal("missing exact checked mode expression")}
 tv,ok:=src.Info.Types[modeExpr]
 if !ok||tv.Value==nil{t.Fatal("missing exact checked mode constant")}
 changed:=tv;changed.Value=constant.MakeInt64('f');src.Info.Types[modeExpr]=changed
 if _,err=o.checkFormatFloat(f,*first);err==nil{t.Fatal("accepted different checked source mode constant")}
 src.Info.Types[modeExpr]=tv
 if _,err=o.checkFormatFloat(f,*first);err!=nil{t.Fatal("did not restore exact checked call",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual shortest float emission",err)}
 if got:=strings.Count(readableStraightFunctionText(t,p,f),"crate::go_fmt_scalar::format_stock_shortest_float(");got!=retained{t.Fatal("different actual retained-only shortest projection",got)}
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/stock-format-float-shortest",func(t *testing.T)string{return source},"",want)
}

func TestTypedIRStockFormatFloatShortestAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,body string}{
   {"fixed", "println(strconv.FormatFloat(x,'f',-1,64))"},
   {"precision", "println(strconv.FormatFloat(x,'e',2,64))"},
   {"width", "println(strconv.FormatFloat(x,'g',-1,16))"},
   {"dynamic-verb", "var mode byte='e';println(strconv.FormatFloat(x,mode,-1,64))"},
   {"dynamic-precision", "var prec int=-1;println(strconv.FormatFloat(x,'e',prec,64))"},
   {"dynamic-width", "var width int=64;println(strconv.FormatFloat(x,'e',-1,width))"},
   {"retained-callable", "f:=strconv.FormatFloat;println(f(x,'e',-1,64))"},
 } {t.Run(row.name,func(t *testing.T){
    p:=readableStraightActualSource(t,"package main\nimport \"strconv\"\nfunc main(){var x float64=1.25;"+row.body+"}\n")
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err==nil&&q!=nil&&stock!=nil{err=emitTypedIR(p,q)}
    if err==nil{t.Fatal("unexpected adjacent shortest float authority")}
 }) }
}
