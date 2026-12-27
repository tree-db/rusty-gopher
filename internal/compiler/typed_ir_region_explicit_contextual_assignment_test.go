package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

// The same checked implicit assignment lowering is used for a
// structural literal operand and a later argument whose actual
// evaluation precedes a short-circuit diamond. Only the conversion
// placement differs: an operand span versus the whole call span.
func TestTypedIRExplicitCheckedContextualAssignmentOrigins(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Items []int
type Meter struct{ Values []int }
func(m Meter) Add(n int)int{m.Values[0]+=n;return m.Values[0]}
func(m Meter) Blend(xs []int,flag bool)int{if flag{xs[0]+=m.Values[0]};return xs[0]}
func check(marks map[int]int)bool{marks[1]++;return true}
func worker(out chan any){out<-uint16(6)}
func main(){
 xs:=Items{2,3};alternate:=Items{7,8};m:=Meter{Values:[]int{4,5}}
 marks:=map[int]int{1:0};yes:=true;out:=make(chan any,1);go worker(out)
 first:=Meter.Add(Meter{Values:xs},2)
 second:=Meter.Blend(m,xs,yes&&check(marks))
 println(first,second,xs[0],alternate[0],marks[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual source entry missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual context source/IR index missing")};return x
 }
 index:=newIndex();source:=index.base.source
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[o.Name()]!=0{t.Fatal("duplicate actual source slot")};slots[o.Name()]=id}}
 if slots["xs"]==0||slots["alternate"]==0{t.Fatal("actual distinct same-nominal source slots missing")}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=4||len(targets)!=2{t.Fatal("actual two assignment origin targets missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual assignment ordinary/shared split missing",e)}
 type row struct{op IRInstr;edge *typedIRRegionExplicitMethodEdge;conversion,original IRValueID;place IRPlaceID}
 rows:=map[string]row{}
 for _,block:=range entry.Blocks[1:]{for _,call:=range block.Instrs{
  if call.Op!=IRCall||call.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,call,index)
  if !ok||edge==nil||edge.target==nil||edge.target.Decl==nil||!targets[edge.target]||
     !plan.region.owns(edge.target)||!plan.region.at(entry,edge.invocation.block,edge.invocation.index,call){
   t.Fatal("actual independently ordinary assignment origin missing")
  }
  var expr ast.Expr;var context IRSpan;var id IRValueID
  key:=edge.target.Decl.Name.Name
  switch key{
  case "Add":
   literal,ok:=ast.Unparen(edge.source.Args[0]).(*ast.CompositeLit)
   composite,yes:=index.producer(call.Inputs[0])
   if !ok||!yes||edge.constructor.block!=edge.invocation.block||len(literal.Elts)!=1||
      composite.Op!=IRComposite||len(composite.Inputs)!=1||len(composite.CompositeKeys)!=1||
      len(composite.CompositeKeys[0])!=1||composite.CompositeKeys[0][0]!=0{
    t.Fatal("actual checked direct literal receiver missing")
   }
   field,ok:=literal.Elts[0].(*ast.KeyValueExpr)
   if !ok{t.Fatal("actual original keyed literal operand missing")}
   expr=field.Value;context=p.SpanNode(expr);id=composite.Inputs[0]
  case "Blend":
   binary,ok:=ast.Unparen(edge.source.Args[2]).(*ast.BinaryExpr)
   if !ok||edge.constructor.block==edge.invocation.block||len(call.Inputs)!=3{t.Fatal("actual later cross-block source argument missing")}
   expr=edge.source.Args[1];context=p.SpanNode(edge.source);id=call.Inputs[1]
   if binary.Op!=token.LAND{t.Fatal("actual checked short-circuit argument missing")}
  default:t.Fatal("unexpected checked assignment target",key)
  }
  if rows[key].edge!=nil{t.Fatal("duplicate actual assignment expression",key)}
  conv,ok:=index.producer(id)
  want:=typedIRMethodSiteValueType(p,entry,id)
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},
   after:edge.constructor}
  original,actual,proved:=proof.checkedAssignmentRoot(expr,context,id,want,edge.invocation)
  idSource,okSource:=ast.Unparen(expr).(*ast.Ident)
  if !ok||!proved||!okSource||source.Info.Uses[idSource]!=p.Symbols[slots["xs"]].Object||conv.Op!=IRConvert||
     conv.Span!=context||len(conv.Inputs)!=1||original!=conv.Inputs[0]||original==id||
     !types.AssignableTo(actual,want)||types.Identical(actual,want)||
     !index.dominates(index.positions[original],index.positions[id]){
   t.Fatal("actual exact checked named-to-unnamed assignment origin missing",key)
  }
  named,ok:=types.Unalias(actual).(*types.Named)
  target,yes:=types.Unalias(want).(*types.Slice)
  if !ok||!yes||!types.Identical(named.Underlying(),target){t.Fatal("actual distinct nominal slice conversion changed shape",key)}
  load,ok:=index.producer(original)
  if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots["xs"]{
   t.Fatal("actual checked original named slice storage missing",key)
  }
  if key=="Blend"{
   evaluatedBool:=index.positions[call.Inputs[2]]
   if !index.dominates(index.positions[original],evaluatedBool)||!index.dominates(evaluatedBool,index.positions[id]){
    t.Fatal("actual original slice evaluation then short-circuit value then deferred conversion order differs")
   }
  }
  rows[key]=row{call,edge,id,original,load.Places[0]}
 }}
 if len(rows)!=2{t.Fatal("actual complete contextual assignment roster differs")}
 for _,key:=range []string{"Add","Blend"}{
  row:=rows[key];old:=entry.Places[row.place]
  if old.Symbol!=slots["xs"]||p.Symbols[slots["alternate"]].Type!=old.Type{
   t.Fatal("actual same-nominal alternate assignment source missing",key)
  }
  bad:=old;bad.Symbol=slots["alternate"];entry.Places[row.place]=bad
  restore:=func(){entry.Places[row.place]=old}
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("wrong-origin same-typed slice mutant must remain valid physical IR",key,e)}
  mutant:=newIndex()
  wrong,accepted:=typedIRRegionImmediateExplicitMethod(b,entry,row.op,mutant)
  restore()
  if accepted||wrong!=nil{t.Fatal("wrong otherwise-authentic contextual assignment source admitted",key)}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("original assignment storage not restored",key,e)}
  clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,row.op,newIndex())
  if !ok||clean==nil{t.Fatal("original checked assignment origin lost",key)}
 }
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
}
