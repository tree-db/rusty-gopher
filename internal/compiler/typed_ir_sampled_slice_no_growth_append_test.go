package compiler

import (
 "go/ast"
 "go/constant"
 "strings"
 "testing"
)

const typedIRSampledSliceNeutralModule = `module example.invalid/ordinary-local-descriptor

go 1.26.3
`
const typedIRSampledSliceNeutralSource = `package main

type Buffer []byte
var trace int
func datum(v byte) byte { trace = trace*10+int(v); return v }
func observe(p []byte, tag int) { println(tag, len(p), cap(p), int(p[0]), int(p[len(p)-1]), trace); p[0] += 1 }
func tag(v int) int { trace = trace*10+v; return v }
func main() {
    backing := Buffer{10,20,30,40,50,60}
    view := backing[1:3:5]
    observe(append(view, datum(7)), tag(2))
    println("value", len(view), cap(view), int(backing[1]), int(backing[3]), trace)
    trace = 0
    tail := backing[2:4]
    observe(append(backing[:1:5], tail...), tag(3))
    println("spread", len(tail), cap(tail), int(backing[0]), int(backing[1]), int(backing[2]), trace)
    fresh := make([]byte, 2, 5)
    fresh[0] = 8
    trace = 0
    observe(append(fresh[0:1:4], datum(9), datum(6)), tag(4))
    println("make", len(fresh), cap(fresh), int(fresh[0]), int(fresh[1]), int(fresh[:3][2]), trace)
}
`

type typedIRSampledSliceTestSite struct{
 emitter irRustEmitter
 block IRBlockID
 row int
}
func typedIRSampledSliceTestSites(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner)[]typedIRSampledSliceTestSite{
 t.Helper()
 f:=p.Function(p.Entry);if f==nil{t.Fatal("actual ordinary entry missing")}
 out:=[]typedIRSampledSliceTestSite{}
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRAppend{out=append(out,typedIRSampledSliceTestSite{irRustEmitter{p:p,fn:f,interfaces:q,block:b.ID,instructionIndex:j},b.ID,j})}
 }}
 return out
}
func (s typedIRSampledSliceTestSite) actual()*IRInstr{return &s.emitter.fn.Blocks[s.block].Instrs[s.row]}
func (s typedIRSampledSliceTestSite) proof()*typedIRSampledSliceAppendReceipt{return s.emitter.checkedOrdinarySampledSliceAppend(*s.actual())}

func TestTypedIRSampledSliceNoGrowthActualSource(t *testing.T){
 p,b,q,err:=typedIRNoGrowthPrepare(t,[]byte(typedIRSampledSliceNeutralModule),[]byte(typedIRSampledSliceNeutralSource))
 if err!=nil{t.Fatal("actual ordinary checked program",err)}
 sites:=typedIRSampledSliceTestSites(t,p,q)
 if len(sites)!=3{t.Fatal("actual append roster",len(sites))}
 expected:=[][4]int64{{1,2,4,1},{0,1,5,2},{0,1,4,2}}
 var backing IRValueID
 for j,s:=range sites{
  proof:=s.proof()
  if proof==nil||[4]int64{proof.base.offset,proof.base.length,proof.base.capacity,proof.count}!=expected[j]{
   t.Fatalf("actual selected sampled descriptor geometry site %d: %+v",j,proof)
  }
  if j==0{backing=proof.base.backing}
  if j==1&&(proof.base.backing!=backing||proof.tail.backing!=backing||proof.tail.length!=2){t.Fatal("actual overlapping payload and separate sampled headers",proof)}
  if j==2&&proof.base.backing==backing{t.Fatal("actual fresh make backing differs",proof)}
  selected:=s.emitter.checkedOrdinaryNoGrowthAppend(*s.actual())
  if selected==nil||selected.Status!="checked_actual_sampled_slice_no_growth_no_allocator_authority"{t.Fatal("actual generic renderer boundary",selected)}
 }
 f:=sites[0].emitter.fn
 valid:=func(t *testing.T){t.Helper();if err:=verifyTypedIRFunction(p,f);err!=nil{t.Fatal("copied control must remain ordinary valid IR",err)}}
 t.Run("copied_view_bound",func(t *testing.T){
  var target *IRInstr
  for n:=range f.Blocks[1:]{for j:=range f.Blocks[n+1].Instrs{
   op:=&f.Blocks[n+1].Instrs[j]
   if op.Op!=IRSliceView||op.BoundMask!=7||target!=nil{continue}
   row,ok:=typedIRNoGrowthProducer(f,op.Inputs[1]);if !ok{t.Fatal("actual bound producer")}
   target=&f.Blocks[row.block].Instrs[row.index]
  }}
  if target==nil||target.Op!=IRConst{t.Fatal("actual first view bound")}
  old:=target.Constant;target.Constant=constant.MakeInt64(0)
  defer func(){target.Constant=old}()
  valid(t);if sites[0].proof()!=nil{t.Fatal("copied bound granted no-growth")}
 })
 t.Run("copied_same_type_base",func(t *testing.T){
  site:=sites[0];op:=site.actual();original:=op.Inputs[0]
  ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil{t.Fatal("actual index")}
  want:=typedIRMethodSiteValueType(p,f,original)
  var replacement IRValueID
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]!=original&&typedIRMethodSiteIdentical(want,typedIRMethodSiteValueType(p,f,op.Results[0]))&&ix.dominates(typedIRStaticCallablePosition{block.ID,j},typedIRStaticCallablePosition{site.block,site.row}){
    replacement=op.Results[0];break
   }
  };if replacement!=0{break}}
  if replacement==0{t.Fatal("actual independent same-type descriptor load")}
  op.Inputs[0]=replacement;defer func(){op.Inputs[0]=original}()
  valid(t);if site.proof()!=nil{t.Fatal("copied same-type base granted no-growth")}
 })
 t.Run("copied_lexical_use_missing",func(t *testing.T){
  ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil{t.Fatal("actual index")}
  expr,source,_,ok:=ix.base.sourceLookup(sites[0].actual().Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||source==nil{t.Fatal("actual source occurrence")}
  arg,ok:=ast.Unparen(expr.(*ast.CallExpr).Args[0]).(*ast.Ident)
  if !ok||source.Info.Uses[arg]==nil{t.Fatal("actual checked lexical use")}
  saved:=source.Info.Uses[arg];delete(source.Info.Uses,arg)
  defer func(){source.Info.Uses[arg]=saved}()
  if sites[0].proof()!=nil{t.Fatal("missing source lexical use granted no-growth")}
 })
 t.Run("copied_value_order",func(t *testing.T){
  op:=sites[2].actual()
  op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]
  defer func(){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]}()
  valid(t);if sites[2].proof()!=nil{t.Fatal("copied same-type original evaluation order granted no-growth")}
 })
 t.Run("copied_literal_extent",func(t *testing.T){
  var target *IRInstr
  for n:=range f.Blocks[1:]{for j:=range f.Blocks[n+1].Instrs{
   op:=&f.Blocks[n+1].Instrs[j];if op.Op==IRComposite&&op.Index==6&&target==nil{target=op}
  }}
  if target==nil{t.Fatal("actual original slice literal extent")}
  old:=target.Index;target.Index=7;defer func(){target.Index=old}()
  valid(t);if sites[0].proof()!=nil{t.Fatal("copied literal extent granted no-growth")}
 })
 for _,s:=range sites{if s.proof()==nil{t.Fatal("restored exact actual source/physical proof refused")}}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary no-growth emission",err)}
 _,hasProfile:=p.Compiler.files["go2rust-append-profile.json"]
 if len(p.Compiler.files["src/main.rs"])==0||p.Compiler.heapClasses!=""||hasProfile{t.Fatal("actual default no-growth source must not invent allocator profile")}
}

func TestTypedIRSampledSliceNoGrowthBoundaries(t *testing.T){
 cases:=[]struct{name,source string;want bool}{
 {"sparse_keyed_literal",`package main
type Bytes []byte
func main(){s:=Bytes{5:9}; v:=append(s[:2:5],byte(3)); println(len(v),cap(v),int(s[2]))}
`,true},
 {"two_argument_make",`package main
func main(){s:=make([]byte,3); v:=append(s[:1],byte(4)); println(len(v),cap(v),int(s[1]))}
`,true},
 {"known_growth",`package main
func main(){s:=make([]byte,1,1); v:=append(s,byte(4)); println(len(v),cap(v))}
`,false},
 {"header_address",`package main
func main(){s:=make([]byte,1,5); p:=&s; *p=make([]byte,1,1); v:=append(s,byte(4)); println(len(v),cap(v))}
`,false},
 {"header_reassign",`package main
func main(){s:=make([]byte,1,5); s=make([]byte,1,1); v:=append(s,byte(4)); println(len(v),cap(v))}
`,false},
 {"unknown_dimensions",`package main
func n()int{return 5}
func main(){s:=make([]byte,1,n()); v:=append(s,byte(4)); println(len(v),cap(v))}
`,false},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  p,_,q,err:=typedIRNoGrowthPrepare(t,[]byte(typedIRSampledSliceNeutralModule),[]byte(tc.source))
  if err!=nil{t.Fatal("actual ordinary common source must lower",err)}
  sites:=typedIRSampledSliceTestSites(t,p,q);if len(sites)!=1{t.Fatal("actual append roster")}
  proof:=sites[0].proof()
  if (proof!=nil)!=tc.want{t.Fatalf("actual independent descriptor admission want=%v got=%+v",tc.want,proof)}
  err=emitTypedIR(p,q)
  if tc.want{
   if err!=nil||len(p.Compiler.files["src/main.rs"])==0||p.Compiler.heapClasses!=""{t.Fatal("actual ordinary no-growth source emission",err)}
  }else if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile"){t.Fatal("unproved capacity must preserve default refusal",err)}
 })}
}
