package compiler

import "testing"

// Independent old nonempty-path query retained as a source-test oracle.
// New CFG reuse may cache conclusions only when they equal the original
// exact reachability/reentry semantics on the actual physical graph.
func typedIRRetainedOldOnce(index *typedIRStaticCallableIndex,block IRBlockID)bool{
 if index==nil||!index.reachable[block]{return false}
 f:=index.f;seen:=map[IRBlockID]bool{}
 todo:=append([]IRBlockID(nil),f.Blocks[block].Term.Targets...)
 for len(todo)!=0{
  at:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if at==block||at==0||int(at)>=len(f.Blocks)||!index.reachable[at]||f.Blocks[at].ID!=at{return false}
  if seen[at]{continue};seen[at]=true;todo=append(todo,f.Blocks[at].Term.Targets...)
 }
 return true
}

func TestTypedIRRetainedCallableCFGReuse(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Recorder struct{ Rows map[int]int }
func(r Recorder) Eval(flag bool)int{if flag{r.Rows[1]++};return r.Rows[1]}
func paths(n int,a,b bool)int{
 sum:=0
 if a&&b{sum++}
 if a{sum+=2}else{sum+=3}
 for i:=0;i<n;i++{
  if i%2==0{continue}
  for j:=0;j<2;j++{sum+=j}
 }
 return sum
}
func spin(){again:goto again}
func worker(out chan any){out<-uint16(3)}
func main(){
 r:=Recorder{Rows:map[int]int{1:4}}
 out:=make(chan any,1);go worker(out)
 n:=int((<-out).(uint16));a,b:=n>0,n<9
 if a{first:=r.Eval;println(first(a&&b))}
 if b{second:=r.Eval;println(second(b&&a))}
 println(paths(n,a,b))
 if n<0{spin()}
}
`)
 files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p)
 var entryIndex *typedIRStaticCallableIndex
 var pathsIndex *typedIRStaticCallableIndex
 var spinIndex *typedIRStaticCallableIndex
 sawDiamond,sawCycle,sawSelf:=false,false,false
 tested:=0
 for _,f:=range p.Functions{
  if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
  name:=f.Decl.Name.Name
  if name!="main"&&name!="paths"&&name!="spin"{continue}
  index:=newTypedIRStaticCallableIndex(b,f,files)
  if index==nil{t.Fatal("actual source frame not indexed",name)}
  g:=newTypedIRRetainedCFG(index)
  if g==nil{t.Fatal("actual reachable CFG snapshot not established",name)}
  switch name{case "main":entryIndex=index;case "paths":pathsIndex=index;case "spin":spinIndex=index}
  onceCount:=0
  for _,a:=range f.Blocks{
   if want:=typedIRRetainedOldOnce(index,a.ID);g.once(a.ID)!=want{t.Fatal("new exact SCC reentry query differs from old",name,a.ID,want)}
   if index.reachable[a.ID]{
    if g.once(a.ID){onceCount++}
    if a.Term.Kind==IRBranch&&len(a.Term.Targets)==2&&a.Term.Targets[0]!=a.Term.Targets[1]{sawDiamond=true}
    self:=false;for _,to:=range a.Term.Targets{if to==a.ID{self=true}}
    if self&&!g.once(a.ID){sawSelf=true}
    if !self&&!g.once(a.ID){sawCycle=true}
   }
   // Compare every physical block pair, including unreachable blocks
   // and the sentinel. The positions represent the exact prior
   // block query plus the unchanged strict same-block order rule.
   for _,bb:=range f.Blocks{
    def,use:=typedIRStaticCallablePosition{a.ID,0},typedIRStaticCallablePosition{bb.ID,1}
    want:=typedIRStaticCallableDominates(f,def,use)
    if got:=g.dominates(def,use);got!=want||index.dominates(def,use)!=want{
     t.Fatal("new exact dominator ancestry differs from prior physical reach-with-definition-removed",name,a.ID,bb.ID,got,want)
    }
    tested++
   }
   pos:=typedIRStaticCallablePosition{a.ID,0}
   if g.dominates(pos,pos){t.Fatal("actual same-block equal instruction position allowed")}
  }
  if name=="main"&&onceCount<2{t.Fatal("actual multiple independently nonreentered blocks missing")}
 }
 if entryIndex==nil||pathsIndex==nil||spinIndex==nil||!sawDiamond||!sawCycle||!sawSelf||tested<20{
  t.Fatal("actual source diamond/multiblock cycle/self edge and frame pair census missing",sawDiamond,sawCycle,sawSelf,tested)
 }
 // Two retained initializers in distinct real CFG blocks, each with an
 // actual short-circuit argument and sole retained call. Both must
 // reuse the very same validated frame CFG snapshot.
 frame:=newTypedIRRetainedMethodFrame(entryIndex,census)
 if frame==nil||frame.cfgAttempted||frame.cfg!=nil{t.Fatal("retained CFG must be lazily established in actual frame")}
 var cached *typedIRRetainedCFG
 blocks:=map[IRBlockID]bool{};formations:=0
 entry:=entryIndex.f
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRMethodRef{continue}
  target,sites,ok:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j})
  if !ok||target==nil||len(sites)!=2||frame.cfg==nil||!frame.cfgAttempted{t.Fatal("actual immutable retained initializer/call proof missing")}
  if cached==nil{cached=frame.cfg}else if cached!=frame.cfg{t.Fatal("distinct actual initializer recomputed CFG snapshot")}
  uses:=frame.inputUses[i.Results[0]]
  if len(uses)!=1||blocks[uses[0].block]||!cached.once(uses[0].block){t.Fatal("actual distinct nonreentered retained initializer blocks missing")}
  blocks[uses[0].block]=true
  callSite:=sites[1];call:=entry.Blocks[callSite.b].Instrs[callSite.j]
  load:=entryIndex.positions[call.Callee]
  if load.block==callSite.b||!cached.dominates(load,typedIRStaticCallablePosition{callSite.b,callSite.j}){t.Fatal("actual short-circuit argument CFG did not retain exact dominance")}
  formations++
 }}
 if formations!=2||len(blocks)!=2{t.Fatal("actual two retained initializers in different physical blocks missing")}
 // Deliberately malformed reachable physical target and incomplete
 // reachable mask must both fail closed. Restore each before the
 // actual verifier; no malformed source/IR is emitted or executed.
 f:=pathsIndex.f
 var mutated IRBlockID
 for _,block:=range f.Blocks[1:]{if pathsIndex.reachable[block.ID]&&len(block.Term.Targets)>0{mutated=block.ID;break}}
 if mutated==0{t.Fatal("actual reachable edge for malformed control missing")}
 original:=f.Blocks[mutated].Term
 bad:=original;bad.Targets=append([]IRBlockID(nil),original.Targets...);bad.Targets[0]=IRBlockID(len(f.Blocks))
 f.Blocks[mutated].Term=bad
 malformed:=newTypedIRRetainedCFG(pathsIndex)
 _,oldOK:=typedIRStaticCallableReach(f,0)
 f.Blocks[mutated].Term=original
 if malformed!=nil||oldOK{t.Fatal("invalid actual CFG target was accepted")}
 oldMask:=pathsIndex.reachable;incomplete:=map[IRBlockID]bool{}
 for id,reachable:=range oldMask{if id!=original.Targets[0]{incomplete[id]=reachable}}
 pathsIndex.reachable=incomplete
 missing:=newTypedIRRetainedCFG(pathsIndex)
 pathsIndex.reachable=oldMask
 if missing!=nil||newTypedIRRetainedCFG(pathsIndex)==nil{t.Fatal("incomplete reachable graph accepted or restored graph rejected")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
}
