package compiler

import (
 "go/ast"
 "go/token"
 "testing"
)

// Two independent actual helper calls inside a single argument still
// dominate their binary/outer-call consumer if exchanged. The source
// event receipt must recover their original evaluation order rather
// than trust the lowered input order or their spans independently.
func TestTypedIRExplicitSameArgumentLexicalEffects(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Ledger struct{ Rows map[int]int }
var trace=map[int]int{1:0}
func makeLedger()Ledger{trace[1]=10*trace[1]+1;return Ledger{Rows:map[int]int{1:2}}}
func left()int{trace[1]=10*trace[1]+2;return 3}
func right()int{trace[1]=10*trace[1]+3;return 4}
func wrap(a,b int)int{trace[1]=10*trace[1]+4;return a+b}
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func worker(out chan any){out<-uint16(6)}
func main(){
 dst,src:=[]int{1,2},[]int{7,8}
 out:=make(chan any,1);go worker(out)
 first:=Ledger.Add(makeLedger(),left()+right())
 second:=Ledger.Add(makeLedger(),wrap(left(),right()))
 third:=Ledger.Add(makeLedger(),copy(dst,src)+(left()+right()))
 println(first,second,third,trace[1],dst[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual original source owner missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual complete indexed source/IR missing")};return x
 }
 ix:=newIndex()
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=6||len(targets)!=1{t.Fatal("actual three complete method effect edges missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary/shared partition missing",e)}
 type actual struct{
  call IRInstr
  edge *typedIRRegionExplicitMethodEdge
  left,right ast.Expr
  leftAt,rightAt typedIRStaticCallablePosition
  count int
 }
 rows:=map[string]actual{}
 // This helper tests the complete original physical dependency
 // footprint independently from the new checked lexical event pass.
 footprint:=func(index *typedIRStaticCallableIndex,op IRInstr,sourceCall *ast.CallExpr)(*typedIRExplicitArgumentFootprint,bool){
  use:=index.base.uses[op.Callee]
  invocation:=typedIRStaticCallablePosition{use.block,use.index}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source}
  arg:=sourceCall.Args[1]
  root,ok:=proof.sameBlockArgumentRoot(arg,sourceCall,op.Inputs[1],typedIRMethodSiteValueType(p,entry,op.Inputs[1]),invocation)
  if !ok{return nil,false}
  x:=&typedIRExplicitArgumentFootprint{index:index,source:p.SpanNode(arg),after:index.positions[op.Inputs[0]],
   seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},
   events:map[ast.Expr]typedIRStaticCallablePosition{}}
  return x,x.value(root,invocation,0)
 }
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRCall||op.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,op,ix)
  if !ok||edge==nil||edge.target==nil||edge.target.Decl==nil||edge.target.Decl.Name.Name!="Add"||
     edge.constructor.block!=edge.invocation.block||len(op.Inputs)!=2||!plan.region.owns(edge.target)||
     !plan.region.at(entry,edge.invocation.block,edge.invocation.index,op){t.Fatal("actual original same-block explicit call missing")}
  root:=edge.source.Args[1];var left,right ast.Expr;var name string;count:=0
  var copySource,wrapSource ast.Expr
  ast.Inspect(root,func(n ast.Node)bool{
   call,ok:=n.(*ast.CallExpr);if !ok{return true}
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return true}
   switch id.Name{
   case "left":if left!=nil{t.Fatal("duplicate left source event")};left=call
   case "right":if right!=nil{t.Fatal("duplicate right source event")};right=call
   case "wrap":wrapSource=call
   case "copy":copySource=call
   }
   return true
  })
  if left==nil||right==nil{t.Fatal("actual distinct checked sibling helper source events missing")}
  switch{
  case wrapSource!=nil:
   if copySource!=nil{t.Fatal("unexpected mixed fixture shape")}
   name="nested";count=3
  case copySource!=nil:name="builtin";count=3
  default:
   binary,ok:=ast.Unparen(root).(*ast.BinaryExpr)
   if !ok||binary.Op!=token.ADD||ast.Unparen(binary.X)!=left||ast.Unparen(binary.Y)!=right{t.Fatal("actual direct binary sibling source differs")}
   name="siblings";count=2
  }
  x,ok:=footprint(ix,op,edge.source)
  if !ok||x==nil||len(x.events)!=count||!x.orderedEffects(root){t.Fatal("actual complete ordered source event roster missing",name)}
  l,r:=x.events[left],x.events[right]
  if l.block==0||r.block==0||l.block!=r.block||!ix.dominates(l,r){t.Fatal("actual lexical sibling producer order differs",name)}
  for _,row:=range []struct{pos typedIRStaticCallablePosition;name string;expr ast.Expr}{{l,"left",left},{r,"right",right}}{
   actual:=entry.Blocks[row.pos.block].Instrs[row.pos.index]
   target,ok:=typedIRRegionDirectTarget(b,entry,actual)
   if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!=row.name||
      actual.Op!=IRCall||len(actual.Results)!=1||len(actual.Inputs)!=0||actual.Span!=p.SpanNode(row.expr){
    t.Fatal("actual checked sibling helper identity differs",row.name)
   }
  }
  if wrapSource!=nil&&!ix.dominates(r,x.events[wrapSource]){t.Fatal("actual nested children did not precede enclosing call")}
  if copySource!=nil{
   pos:=x.events[copySource]
   if pos.block==0||entry.Blocks[pos.block].Instrs[pos.index].Op!=IRCopy||!ix.dominates(pos,l){
    t.Fatal("actual source-matched builtin evaluation did not precede sibling calls")
   }
  }
  if rows[name].edge!=nil{t.Fatal("duplicate original distinct event test")}
  rows[name]=actual{op,edge,left,right,l,r,count}
 }}
 if len(rows)!=3{t.Fatal("actual sibling/nested/builtin source event roster differs")}
 for _,name:=range []string{"siblings","nested","builtin"}{
  row:=rows[name];l,r:=row.leftAt,row.rightAt
  instrs:=entry.Blocks[l.block].Instrs
  instrs[l.index],instrs[r.index]=instrs[r.index],instrs[l.index]
  restore:=func(){instrs[l.index],instrs[r.index]=instrs[r.index],instrs[l.index]}
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("sibling value producer reordering must remain valid typed IR",name,e)}
  mutant:=newIndex()
  x,ok:=footprint(mutant,row.call,row.edge.source)
  if !ok||x==nil||len(x.events)!=row.count||!mutant.dominates(x.events[row.right],x.events[row.left]){
   restore();t.Fatal("reordered original physical dependency/source event roster must still be authentic",name)
  }
  if x.orderedEffects(row.edge.source.Args[1]){restore();t.Fatal("reversed lexical sibling event order accepted",name)}
  wrong,admitted:=typedIRRegionImmediateExplicitMethod(b,entry,row.call,mutant)
  restore()
  if admitted||wrong!=nil{t.Fatal("actual reversed sibling effects gained explicit method authority",name)}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("original event order not restored",name,e)}
  clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,row.call,newIndex())
  if !ok||clean==nil{t.Fatal("actual original event order receipt lost",name)}
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
