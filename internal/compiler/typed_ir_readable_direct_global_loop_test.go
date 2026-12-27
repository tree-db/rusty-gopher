package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Distinct source for #1662. Direct body and post stores are not callee
// effects; continue must take the ordinary post and break must bypass it.
const readableDirectGlobalLoopSource=`package main
var total,posts int64
func Run(n,stop int64)int64{
 total=0
 posts=0
 i:=int64(0)
 for ;i<n;i,total,posts=i+1,total+10,posts+1{
  println(i,total,posts)
  if i==1{continue}
  if i==stop{break}
  total=total+i+1
  println(total)
 }
 println(total,posts)
 return total
}
func main(){println(Run(4,-1));println(Run(5,3))}
`

func TestTypedIRReadableDirectGlobalLoopActualSource(t *testing.T){
 p,owner:=readableStraightActualOutput(t,readableDirectGlobalLoopSource,true,true)
 fn:=readableStraightActualFunction(t,p,"Run")
 receipt,ok:=typedIRReadableGlobals(p,fn,owner)
 region:=typedIRReadableRegions(p,fn,owner)
 if !ok||receipt==nil||region==nil{t.Fatal("missing actual direct-global structured loop receipt")}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("missing actual direct-global checked package")}
 ids:=map[string]IRSymbolID{}
 for _,name:=range []string{"total","posts"}{
  obj,ok:=pkg.Type.Scope().Lookup(name).(*types.Var)
  if !ok||obj==nil||p.symbolIDs[obj]==0{t.Fatal("missing actual package global",name)}
  ids[name]=p.symbolIDs[obj]
 }
 var loop *ast.ForStmt
 var loopContinue,loopBreak IRSpan
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  switch q:=n.(type){
  case *ast.ForStmt:if loop!=nil{t.Fatal("multiple actual source loops")};loop=q
  case *ast.BranchStmt:
   switch q.Tok{case token.CONTINUE:loopContinue=p.Span(fn.File,q);case token.BREAK:loopBreak=p.Span(fn.File,q)}
  }
  return true
 })
 if loop==nil||loop.Post==nil||loopContinue.File==0||loopBreak.File==0{t.Fatal("missing actual checked post/continue/break source")}
 postSpan:=p.Span(fn.File,loop.Post)
 var postBlock IRBlockID
 postStores:=map[IRSymbolID]int{}
 bodyStores:=map[IRSymbolID]int{}
 reads,stores:=map[IRSymbolID]int{},map[IRSymbolID]int{}
 for key,proof:=range receipt.operations{
  if len(proof.places)!=1{t.Fatal("different actual global operand")}
  place:=receipt.places[proof.places[0]]
  switch proof.op{
  case IRLoad:reads[place.symbol]++
  case IRStore:
   stores[place.symbol]++
   if proof.span==postSpan{
    if postBlock!=0&&postBlock!=key.block{t.Fatal("post stores split across actual blocks")}
    postBlock=key.block;postStores[place.symbol]++
   }
  default:t.Fatal("different actual direct global operation")
  }
 }
 bodySpan:=p.Span(fn.File,loop.Body)
 for _,proof:=range receipt.operations{
  if proof.op==IRStore&&proof.span.File==bodySpan.File&&proof.span.Start>bodySpan.Start&&proof.span.End<bodySpan.End{
   bodyStores[receipt.places[proof.places[0]].symbol]++
  }
 }
 if postBlock==0||postStores[ids["total"]]!=1||postStores[ids["posts"]]!=1||
  bodyStores[ids["total"]]!=1||bodyStores[ids["posts"]]!=0||
  reads[ids["total"]]!=6||stores[ids["total"]]!=3||reads[ids["posts"]]!=3||stores[ids["posts"]]!=2{
  t.Fatal("different actual direct-global body/post read/store census",postStores,bodyStores,reads,stores)
 }
 var continued,broken IRBlockID
 for _,block:=range fn.Blocks[1:]{
  term:=block.Term
  if term.Span==loopContinue||term.Span==loopBreak{
   if term.Kind!=IRJump||len(term.Targets)!=1||len(term.Inputs)!=0{t.Fatal("different actual loop transfer",term)}
   if term.Span==loopContinue{if continued!=0||term.Targets[0]!=postBlock{t.Fatal("continue does not target actual global post")};continued=block.ID}
   if term.Span==loopBreak{if broken!=0||term.Targets[0]==postBlock{t.Fatal("break targets global post")};broken=block.ID}
  }
 }
 if continued==0||broken==0{t.Fatal("missing actual physical source transfers")}
 // Independent actual structured event proof: a continue may exit the
 // body label and flow through the actual latch, but break exits the loop.
 sawContinue,sawBreak:=false,false
 for _,event:=range region.events{
  if event.block==continued&&(event.kind==typedIRReadableRegionContinue||event.kind==typedIRReadableRegionBodyExit){sawContinue=true}
  if event.block==broken&&event.kind==typedIRReadableRegionBreak{sawBreak=true}
 }
 body:=readableStraightFunctionText(t,p,fn)
 if !sawContinue||!sawBreak||!strings.Contains(body,"loop {")||strings.Contains(body,"match pc {")||readableLocalRawControl(body){
  t.Fatal("different actual structured direct-global transfer",sawContinue,sawBreak,body)
 }
 old,_:=readableStraightActualOutput(t,readableDirectGlobalLoopSource,false,false)
 if !strings.Contains(readableStraightFunctionText(t,old,readableStraightActualFunction(t,old,"Run")),"match pc {"){t.Fatal("ordinary dispatcher changed")}
}
