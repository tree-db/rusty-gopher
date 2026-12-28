package compiler

import(
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// A distinct generic source receipt for the canonical stock decimal
// conversion. Its argument is the actual sampled int, not a guessed
// source constant or a method/value of another strconv operation.
func TestTypedIRStockItoaActualDirectSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "strconv"
var calls int
func next()int{calls++;return -12}
func render(n int)string{return strconv.Itoa(n)}
func main(){
 println(render(-9223372036854775808),render(-1),render(0),render(7),render(9223372036854775807))
 println(strconv.Itoa(next()),calls)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil{t.Fatal("actual canonical stock Itoa graph",err)}
 o:=q.nativeNumError
 if o.itoa==nil||o.itoa.Pkg()!=o.stock||o.stock.Scope().Lookup("Itoa")!=o.itoa{t.Fatal("different actual canonical Itoa identity")}
 var fn *IRFunction
 var site IRInstr
 count:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if o.symbol(op.Symbol)!=o.itoa{continue}
  if err=o.checkItoa(f,op);err!=nil{t.Fatal("actual checked direct Itoa site",err)}
  count++
  if f.Decl!=nil&&f.Decl.Name.Name=="render"{fn,site=f,op}
 }}}
 if count!=2||fn==nil{t.Fatal("different actual two direct Itoa sites",count)}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual source owner")}
 var selector *ast.Ident
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==o.itoa{
   if selector!=nil{t.Fatal("duplicate actual source Itoa identity")}
   selector=id
  }
  return true
 })
 if selector==nil{t.Fatal("missing actual checked Itoa source")}
 pkg.Info.Uses[selector]=types.Universe.Lookup("len")
 ordinary:=verifyTypedIR(p)
 rejected:=o.checkItoa(fn,site)
 pkg.Info.Uses[selector]=o.itoa
 if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkItoa(fn,site)!=nil{
  t.Fatal("different independent actual checked Itoa source custody",ordinary,rejected)
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual canonical stock Itoa emission",err)}
 var markers int
 for _,name:=range []string{"render","main"}{
  f:=readableStraightActualFunction(t,p,name)
  markers+=strings.Count(readableStraightFunctionText(t,p,f),`format!("{}", `)
 }
 if markers!=2{t.Fatal("different exact actual two sampled decimal Rust projections",markers)}
 for _,row:=range []struct{name,body string}{
  {"other-function",`a:=strconv.AppendInt(nil,5,10);println(len(a))`},
  {"retained-function",`var f func(int)string=strconv.Itoa;println(f(3))`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nimport \"strconv\"\nfunc main(){"+row.body+"}\n")
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  if err==nil{t.Fatal("adjacent non-direct Itoa or broader strconv operation acquired authority")}
 })}
}
