package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

// Each altered call still has the original result IDs, source spans,
// target and actual argument list. The valid physical IR differs only
// in the evaluation order of two independent side-effecting helpers.
func TestTypedIRExplicitSameBlockArgumentOriginOrder(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Ledger struct{ Rows map[int]int }
type Key [1]int
var trace=map[int]int{1:0}
func makeLedger()Ledger{trace[1]=10*trace[1]+1;return Ledger{Rows:map[int]int{1:2}}}
func next()int{trace[1]=10*trace[1]+2;return 4}
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func(l Ledger) Key(k [1]int)int{return l.Rows[1]+k[0]}
func worker(out chan any){out<-uint16(6)}
func main(){
 out:=make(chan any,1);go worker(out)
 first:=Ledger.Add(makeLedger(),next())
 second:=Ledger.Add(makeLedger(),next()+2)
 l:=Ledger{Rows:map[int]int{1:7}}; key:=Key{3}
 third:=Ledger.Key(l,key)
 println(first,second,third,trace[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual entry physical census missing")};return x
 }
 index:=newIndex();source:=index.base.source
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=6||len(targets)!=2{t.Fatal("actual three method argument receipts missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independent ordinary/shared plan missing",e)}
 type row struct{call IRInstr;edge *typedIRRegionExplicitMethodEdge;first,later typedIRStaticCallablePosition}
 rows:=map[string]row{}
 assignment:=0
 for _,block:=range entry.Blocks[1:]{for _,call:=range block.Instrs{
  if call.Op!=IRCall||call.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,call,index)
  if !ok||edge==nil||edge.target==nil||edge.constructor.block!=edge.invocation.block||len(call.Inputs)!=2||
     !plan.region.owns(edge.target)||!plan.region.at(entry,edge.invocation.block,edge.invocation.index,call){
   t.Fatal("actual checked same-block expression receipt missing")
  }
  if edge.target.Decl.Name.Name=="Key"{
   proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:source}
   final,ok:=index.producer(call.Inputs[1]);want:=typedIRMethodSiteValueType(p,entry,call.Inputs[1])
   original,proved:=proof.sameBlockArgumentRoot(edge.source.Args[1],edge.source,call.Inputs[1],want,edge.invocation)
   if !ok||!proved||final.Op!=IRConvert||final.Span!=p.SpanNode(edge.source)||len(final.Inputs)!=1||original!=final.Inputs[0]||
      !types.AssignableTo(typedIRMethodSiteValueType(p,entry,original),want)||
      types.Identical(typedIRMethodSiteValueType(p,entry,original),want)||
      !index.dominates(index.positions[call.Inputs[0]],index.positions[original]){
    t.Fatal("actual pure assignment-conversion evaluation root missing")
   }
   assignment++;continue
  }
  first,ok:=index.producer(call.Inputs[0])
  target,valid:=typedIRRegionDirectTarget(b,entry,first)
  if !ok||!valid||target==nil||target.Decl==nil||target.Decl.Name.Name!="makeLedger"||len(first.Inputs)!=0{
   t.Fatal("actual original evaluated receiver helper missing")
  }
  later,ok:=index.producer(call.Inputs[1]);value:=call.Inputs[1];name:="root"
  if ok&&later.Op==IRBinary&&later.Token==token.ADD&&len(later.Inputs)==2{
   value=later.Inputs[0];later,ok=index.producer(value);name="nested"
  }
  target,valid=typedIRRegionDirectTarget(b,entry,later)
  if !ok||!valid||target==nil||target.Decl==nil||target.Decl.Name.Name!="next"||len(later.Inputs)!=0||
     rows[name].edge!=nil||!index.dominates(index.positions[call.Inputs[0]],index.positions[value]){
   t.Fatal("actual source later helper evaluation missing",name)
  }
  rows[name]=row{call,edge,index.positions[call.Inputs[0]],index.positions[value]}
 }}
 if len(rows)!=2||assignment!=1{t.Fatal("actual distinct root/nested later argument roster differs")}
 for _,name:=range []string{"root","nested"}{
  r:=rows[name];fpos,lpos:=r.first,r.later
  if fpos.block!=lpos.block||fpos.index>=lpos.index{t.Fatal("actual eligible helper evaluation sequence differs",name)}
  instrs:=entry.Blocks[fpos.block].Instrs
  instrs[fpos.index],instrs[lpos.index]=instrs[lpos.index],instrs[fpos.index]
  restore:=func(){instrs[fpos.index],instrs[lpos.index]=instrs[lpos.index],instrs[fpos.index]}
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("reordered otherwise valid helper definitions did not verify",name,e)}
  mutant:=newIndex()
  constructor:=mutant.positions[r.call.Callee]
  receiver:=typedIRMethodSiteValueType(p,entry,r.call.Inputs[0])
  if !typedIRRegionExplicitReceiverStorage(b,entry,mutant,source,r.edge.source.Args[0],r.call.Inputs[0],receiver,constructor,r.edge.invocation){
   restore();t.Fatal("mutant must still prove the original receiver individually",name)
  }
  wrong,proved:=typedIRRegionImmediateExplicitMethod(b,entry,r.call,mutant)
  restore()
  if proved||wrong!=nil{t.Fatal("reversed side-effecting argument helper order admitted",name)}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("original physical evaluations not restored",name,e)}
  clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,r.call,newIndex())
  if !ok||clean==nil{t.Fatal("authentic original source order lost",name)}
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}

// Physically exchange the two checked short-circuit evaluations in a
// nested map receiver without changing their source spans, value IDs,
// distinct helper calls, or the final map lookup / method inputs. Both
// individual source diamonds remain authentic; only the base-before-
// key relation can reject the reversed execution order.
func TestTypedIRExplicitIndexedReceiverDiamondOrder(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Ledger struct{ Rows map[int]int }
var trace=map[int]int{1:0}
func left()bool{trace[1]=10*trace[1]+1;return true}
func right()bool{trace[1]=10*trace[1]+2;return true}
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func worker(out chan any){out<-uint16(6)}
func main(){
 m:=map[bool]map[bool]Ledger{true:map[bool]Ledger{true:Ledger{Rows:map[int]int{1:3}}}}
 run:=true;out:=make(chan any,1);go worker(out)
 result:=Ledger.Add(m[run&&left()][run&&right()],1)
 println(result,trace[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual nested receiver index missing")};return x
 }
 index:=newIndex();flow:=index.explicitOriginFlow(nil,nil)
 if flow==nil{t.Fatal("actual nested origin frame missing")}
 var call IRInstr;var edge *typedIRRegionExplicitMethodEdge;count:=0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&op.Callee!=0{
   count++;call=op;var ok bool;edge,ok=typedIRRegionImmediateExplicitMethod(b,entry,call,index)
   if !ok||edge==nil||edge.target==nil{t.Fatal("actual ordered nested receiver receipt missing")}
  }
 }}
 if count!=1||edge.constructor.block==edge.invocation.block{t.Fatal("actual nested cross-block source roster differs")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(edge.target){t.Fatal("actual ordinary nested receipt/shared split missing",e)}
 outerSource,ok:=ast.Unparen(edge.source.Args[0]).(*ast.IndexExpr)
 if !ok{t.Fatal("actual outer index source missing")}
 innerSource,ok:=ast.Unparen(outerSource.X).(*ast.IndexExpr)
 if !ok{t.Fatal("actual inner index source missing")}
 outer,ok:=index.producer(call.Inputs[0])
 if !ok||outer.Op!=IRMapLookup||len(outer.Places)!=1{t.Fatal("actual outer lookup missing")}
 outerPlace:=entry.Places[outer.Places[0]]
 inner,ok:=index.producer(outerPlace.Base)
 if !ok||inner.Op!=IRMapLookup||len(inner.Places)!=1{t.Fatal("actual nested base lookup missing")}
 innerPlace:=entry.Places[inner.Places[0]]
 type diamond struct{branch,skip,rhs,join IRBlockID;condition,loaded typedIRStaticCallablePosition}
 actualDiamond:=func(expr ast.Expr,id IRValueID)diamond{
  binary,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
  Load,yes:=index.producer(id)
  if !ok||binary.Op!=token.LAND||!yes||Load.Op!=IRLoad||len(Load.Places)!=1{t.Fatal("actual distinct checked conjunction missing")}
  join:=index.positions[id]
  slot:=entry.Places[Load.Places[0]].Symbol
  decls:=flow.frame.symbolEffects[slot]
  if len(decls)!=1||join.index!=0{t.Fatal("actual exact diamond temporary declaration/load differs")}
  branch:=decls[0].block;term:=entry.Blocks[branch].Term
  if term.Kind!=IRBranch||len(term.Inputs)!=1||len(term.Targets)!=2||term.Span!=p.SpanNode(binary){t.Fatal("actual checked branch differs")}
  cond:=index.positions[term.Inputs[0]]
  if cond.block!=branch||cond.index<0{return diamond{}}
  return diamond{branch,term.Targets[1],term.Targets[0],join.block,cond,join}
 }
 l,r:=actualDiamond(innerSource.Index,innerPlace.Index),actualDiamond(outerSource.Index,outerPlace.Index)
 if l.branch==0||r.branch==0||l.branch!=edge.constructor.block||l.join!=r.branch||r.join!=edge.invocation.block||
    r.condition.index<2||l.condition.index<=edge.constructor.index||!flow.frame.dominates(index.positions[outerPlace.Base],r.condition){
  t.Fatal("actual sequential two-diamond lowering shape differs")
 }
 old:=entry.Blocks;mutant:=append([]IRBlock(nil),old...)
 // Right diamond first. The original entry prefix includes the
 // receiver-less method constructor and actual map root load.
 prefix:=append([]IRInstr(nil),old[l.branch].Instrs[:l.condition.index]...)
 mutant[l.branch].Instrs=append(prefix,old[r.branch].Instrs[r.condition.index:]...)
 mutant[l.branch].Term=old[r.branch].Term
 // Its join now continues with the left diamond, preserving the
 // actual first RHS's typed result load at index zero.
 mutant[l.join].Instrs=append([]IRInstr{old[r.join].Instrs[0]},old[l.branch].Instrs[l.condition.index:]...)
 mutant[l.join].Term=old[l.branch].Term
 // The actual left join/base lookup now executes after the right
 // value, before the unchanged original outer lookup and method.
 prefix=append([]IRInstr(nil),old[l.join].Instrs[:r.condition.index]...)
 mutant[r.join].Instrs=append(prefix,old[r.join].Instrs[1:]...)
 for _,id:=range []IRBlockID{r.skip,r.rhs}{
  term:=old[id].Term
  if term.Kind!=IRJump||len(term.Targets)!=1||term.Targets[0]!=r.join{t.Fatal("actual right join edge differs")}
  term.Targets=[]IRBlockID{l.join};mutant[id].Term=term
 }
 for _,id:=range []IRBlockID{l.skip,l.rhs}{
  term:=old[id].Term
  if term.Kind!=IRJump||len(term.Targets)!=1||term.Targets[0]!=l.join{t.Fatal("actual left join edge differs")}
  term.Targets=[]IRBlockID{r.join};mutant[id].Term=term
 }
 entry.Blocks=mutant
 restore:=func(){entry.Blocks=old}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("reordered nested receiver must remain valid physical IR",e)}
 reordered:=newIndex();usage:=reordered.base.uses[call.Callee]
 invocation:=typedIRStaticCallablePosition{usage.block,usage.index}
 constructor:=reordered.positions[call.Callee]
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:reordered,source:reordered.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:constructor}
 if !proof.value(innerSource.Index,innerPlace.Index,typedIRMethodSiteValueType(p,entry,innerPlace.Index),invocation,0,false)||
    !proof.value(outerSource.Index,outerPlace.Index,typedIRMethodSiteValueType(p,entry,outerPlace.Index),invocation,0,false)||
    !reordered.dominates(reordered.positions[outerPlace.Index],reordered.positions[outerPlace.Base]){
  restore();t.Fatal("both reordered original source diamonds must still be individually authentic")
 }
 wrong,proved:=typedIRRegionImmediateExplicitMethod(b,entry,call,reordered)
 restore()
 if proved||wrong!=nil{t.Fatal("right-before-left indexed receiver admitted despite base/order mismatch")}
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("original nested receiver program not restored",e)}
 clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,call,newIndex())
 if !ok||clean==nil{t.Fatal("authentic original nested receiver order lost")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
