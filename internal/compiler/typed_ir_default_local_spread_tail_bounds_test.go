package compiler

import(
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/constant"
 "strings"
 "testing"
)

const typedIRLocalSpreadInvalidLowTail=`package main

func main() {
 var dst []int
 var tail []int
 println("before")
 dst = append(dst, tail[1:]...)
 println("after", len(dst))
}
`
const typedIRLocalSpreadInvalidHighTail=`package main

func main() {
 var dst []int
 tail := make([]int, 0, 1)
 println("before")
 dst = append(dst, tail[:2]...)
 println("after", len(dst))
}
`

func typedIRLocalSpreadTailViews(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner)[]irRustEmitter{
 t.Helper()
 var out []irRustEmitter
 for _,e:=range typedIRDefaultLocalSpreadEmitters(p,q){
  if e.instructionIndex<1{continue}
  e.instructionIndex--
  i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
  if i.Op==IRSliceView{out=append(out,e)}
 }
 return out
}
func TestTypedIRDefaultLocalSpreadTailBoundsSource(t *testing.T){
 for _,row:=range []struct{name,source string;count int}{
  {"nil-low",typedIRLocalSpreadInvalidLowTail,1},
  {"explicit-high",typedIRLocalSpreadInvalidHighTail,1},
  {"valid-alias",typedIRDefaultLocalSpreadViewNeutral,4},
 }{t.Run(row.name,func(t *testing.T){
  p,q:=typedIRDefaultLocalSpreadActual(t,row.source)
  views:=typedIRLocalSpreadTailViews(t,p,q);if len(views)!=row.count{t.Fatal("different actual tail view count",len(views))}
  for _,e:=range views{
   i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
   if !e.defaultLocalSpreadTailViewSite(i)||!e.defaultLocalSpreadTailViewLiteralBounds(i){t.Fatal("missing exact current view receipt")}
   code,handled,err:=e.memorySliceView(i)
   hi:=strings.Index(code,"go_view_hi > go_view_cap");lo:=strings.Index(code,"go_view_lo > go_view_hi")
   if !handled||err!=nil||hi<0||lo<=hi||!strings.Contains(code,"go_view_base.view(go_view_low, go_view_high, None)")||
    strings.Count(code,"std::process::exit(2)")!=1||strings.Count(code,"let go_view_base")!=1||!strings.Contains(code,"crate::typed_ir_runtime::write_bytes"){t.Fatal("different ordered exact view guard or valid-view route",code,err)}
  }
 })}
 // Independent views that the new source receipt did not admit retain
 // their exact old ordinary renderer, not a new generic panic path.
 p,q:=typedIRDefaultLocalSpreadActual(t,`package main
func main(){ a:=[]int{1,2}; b:=a[1:]; println(len(b)) }
`)
 count:=0
 for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
  if i.Op!=IRSliceView{continue}
  count++;e:=irRustEmitter{p:p,fn:f,block:bb.ID,instructionIndex:j,interfaces:q,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
  if e.defaultLocalSpreadTailViewSite(i){t.Fatal("unrelated ordinary view taken by new tail receipt")}
  code,handled,err:=e.memorySliceView(i)
  if !handled||err!=nil||!strings.Contains(code,".view(")||strings.Contains(code,"go_view_failure"){t.Fatal("different unrelated ordinary view",code,err)}
 }}}
 if count!=1{t.Fatal("missing unrelated ordinary view")}
}
func TestTypedIRDefaultLocalSpreadTailBoundsCopiedLiteral(t *testing.T){
 p,q:=typedIRDefaultLocalSpreadActual(t,typedIRLocalSpreadInvalidLowTail)
 views:=typedIRLocalSpreadTailViews(t,p,q);if len(views)!=1{t.Fatal("missing actual tail view")}
 e:=views[0];i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
 if !e.defaultLocalSpreadTailViewSite(i)||!e.defaultLocalSpreadTailViewLiteralBounds(i){t.Fatal("actual tail guard missing")}
 src:=p.SourcePackage(e.fn.Package)
 var lit *ast.BasicLit
 ast.Inspect(e.fn.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.BasicLit);ok&&x.Value=="1"{lit=x};return true})
 if lit==nil{t.Fatal("missing actual source literal")}
 tv,ok:=src.Info.Types[lit];if !ok||tv.Value==nil{t.Fatal("missing contextual type")}
 var op *IRInstr
 for k:=range e.fn.Blocks{for j:=range e.fn.Blocks[k].Instrs{row:=&e.fn.Blocks[k].Instrs[j];if row.Op==IRConst&&row.Span==p.SpanNode(lit){if op!=nil{t.Fatal("duplicate source literal producer")};op=row}}}
 if op==nil||op.Constant==nil{t.Fatal("missing actual physical constant")}
 old:=op.Constant
 wrong:=tv;wrong.Value=constant.MakeInt64(2)
 src.Info.Types[lit]=wrong;op.Constant=wrong.Value
 if err:=verifyTypedIR(p);err!=nil{src.Info.Types[lit]=tv;op.Constant=old;t.Fatal("paired copied constant not verifier-valid",err)}
 if e.defaultLocalSpreadTailViewLiteralBounds(i){src.Info.Types[lit]=tv;op.Constant=old;t.Fatal("copied stale bound and metadata admitted")}
 if e.defaultLocalSpreadTailViewSite(i){
  _,handled,err:=e.memorySliceView(i)
  if !handled||err==nil{src.Info.Types[lit]=tv;op.Constant=old;t.Fatal("new tail authority did not fail closed for stale literal")}
 }
 src.Info.Types[lit]=tv;op.Constant=old
 delete(src.Info.Types,lit)
 if e.defaultLocalSpreadTailViewLiteralBounds(i){src.Info.Types[lit]=tv;t.Fatal("missing checked bound admitted")}
 src.Info.Types[lit]=tv
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored verifier",err)}
 if !e.defaultLocalSpreadTailViewSite(i)||!e.defaultLocalSpreadTailViewLiteralBounds(i){t.Fatal("restored guard refused")}
}
func TestTypedIRDefaultLocalSpreadTailBoundsActiveDefer(t *testing.T){
 source:=strings.Replace(typedIRLocalSpreadInvalidLowTail,"func main() {","func cleanup(){ println(\"cleanup\") }\nfunc main() {\n defer cleanup()",1)
 p,q:=typedIRDefaultLocalSpreadActual(t,source)
 views:=typedIRLocalSpreadTailViews(t,p,q);if len(views)!=1{t.Fatal("missing actual deferred tail view")}
 e:=views[0];i:=e.fn.Blocks[e.block].Instrs[e.instructionIndex]
 if !e.defaultLocalSpreadTailViewSite(i){t.Fatal("different current local tail receipt under actual defer")}
 code,handled,err:=e.memorySliceView(i)
 if !handled||err==nil||strings.Contains(code,"std::process::exit(2)"){t.Fatal("active defer entered ordinary fatal tail path",code,err)}
}
func TestTypedIRDefaultLocalSpreadTailBoundsFatalProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,x:=range []struct{name,source,sha,expected string;size int}{
  {"nil-low",typedIRLocalSpreadInvalidLowTail,"6ac84be7ebc75ff3a53c73aa320a5bf2c90f12e109e7360c9eb5a640c6c13fee","before\npanic: runtime error: slice bounds out of range [1:0]\n",140},
  {"explicit-high",typedIRLocalSpreadInvalidHighTail,"90f9fff34fab08dbe4a3321626b91777949659ed40d7a25ec1114e4889141175","before\npanic: runtime error: slice bounds out of range [:2] with capacity 1\n",151},
 }{t.Run(x.name,func(t *testing.T){
  if len(x.source)!=x.size||fmt.Sprintf("%x",sha256.Sum256([]byte(x.source)))!=x.sha{t.Fatal("different exact fatal fixture")}
  for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{t.Run(layout.name,func(t *testing.T){
   stderr:=x.expected
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.test/nil-tail-"+x.name,x.source,nil,2,"",&stderr,true,nil,"",layout.readable,typedIRNumericFatalObservation{markers:[]string{"go_view_failure","go_view_hi > go_view_cap","go_view_lo > go_view_hi",".append_slice("}})
  })}
 })}
}
