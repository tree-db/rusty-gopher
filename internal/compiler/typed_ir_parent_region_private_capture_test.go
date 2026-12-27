package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

// The environment samples whole lexical Places, not copied values.
// Two immediate literals share the same two captured roots; the second
// rebinds the map cell, while the parent independently observes the old
// sampled map header and its newly bound cell.
func TestTypedIRPrivateImmediateCaptureParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-private-immediate-capture-parity","main.go"))
 if err!=nil||len(raw)!=511||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="43d9b36bebbf4bdfdfa52a86e744278e3298002e"{
  t.Fatal("different planned fresh private lexical capture source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry)||len(entry.CapturedCells)!=2{t.Fatal("actual complete owner cell roster missing")}
 closure,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closure==nil||len(closure.edges)!=4||len(closure.invocations)!=2||len(closure.targets)!=2||
    len(closure.captures)!=2||len(closure.captureOwners)!=2{t.Fatal("actual complete private captured literal receipt missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary capture and independent shared worker split missing",err)}
 r:=plan.region
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual source index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual complete physical frame census missing")}
 source:=ix.base.source;slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate local")};slots[obj.Name()]=id}}
 for _,name:=range []string{"count","ledger","old","first","second","out"}{if slots[name]==0{t.Fatal("actual caller slot missing",name)}}
 if r.ordinaryCaptureCount(entry)!=2||len(r.closureCaptures)!=2||len(r.captureOwners)!=2{
  t.Fatal("actual final immutable private owner roster missing")
 }
 for _,name:=range []string{"count","ledger"}{
  id:=slots[name]
  if !slices.Contains(entry.CapturedCells,id)||closure.captureOwners[id]!=entry||!r.ordinaryCaptureSlot(entry,id)||!r.slot(entry,id){
   t.Fatal("actual separately ordinary selected capture cell missing",name)
  }
 }
 if r.ordinaryCaptureSlot(entry,slots["old"])||!r.slot(entry,slots["old"]){t.Fatal("old caller alias gained capture authority or lost ordinary data")}
 var workerSeed IRSymbolID
 for _,sy:=range p.Symbols[1:]{if obj,ok:=sy.Object.(*types.Var);ok&&sy.Global&&obj.Name()=="workerSeed"{if workerSeed!=0{t.Fatal("duplicate frozen worker root")};workerSeed=sy.ID}}
 if workerSeed==0||plan.workerGlobals==nil||!plan.workerGlobals.allows(workerSeed)||r.globalSlot(workerSeed){t.Fatal("actual independent worker root custody missing")}
 indexedRoot:=func(f *IRFunction,id IRPlaceID,producer func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("invalid indexed place")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed map place missing")}
  base,ok:=producer(pl.Base);key,ky:=producer(pl.Index)
  if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual indexed map base/key producer missing")}
  idx,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual integer map index differs")}
  return f.Places[base.Places[0]].Symbol,idx
 }
 type callRow struct{target *IRFunction;formation,invocation,stored typedIRStaticCallablePosition}
 calls:=map[string]callRow{};workers:=0
 var oldAlias,prior typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   workers++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i){t.Fatal("worker gained ordinary capture authority")}
  }
  if i.Op==IRStore&&len(i.Places)==1&&entry.Places[i.Places[0]].Symbol==slots["old"]{
   load,ok:=ix.producer(i.Inputs[0]);if !ok||load.Op!=IRLoad||len(load.Places)!=1||
      entry.Places[load.Places[0]].Symbol!=slots["ledger"]||oldAlias.block!=0{t.Fatal("actual old caller sampling missing")}
   oldAlias=at
  }
  if i.Op!=IRCall||i.Callee==0{continue}
  ctor,ok:=ix.producer(i.Callee);form:=ix.positions[i.Callee]
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,i,ix)
  if !ok||e!=nil||edge==nil||edge.target==nil||edge.discardedResults||ctor.Op!=IRMakeClosure||ctor.Closure==0||
     len(ctor.Inputs)!=0||len(ctor.Places)!=2||len(i.Results)!=1||len(i.Inputs)!=1||
     !ix.dominates(form,at)||!ix.dominates(oldAlias,form)||len(calls)!=0&&!ix.dominates(prior,form){
   t.Fatal("actual ordered sampled closure formation and materialized invocation missing",e)
  }
  target:=edge.target;literal,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);g:=b.Graph.Closure(ctor.Closure)
  cert:=closure.captures[target];frozen:=r.closureCaptures[target]
  if !ok||g==nil||g.Literal!=literal||len(g.Captures)!=2||target.Body!=literal.Body||
     cert.owner!=entry||frozen.owner!=entry||!slices.Equal(cert.slots,target.Captures)||!slices.Equal(frozen.slots,target.Captures)||
     len(target.Captures)!=2||len(target.CapturedCells)!=0||!r.owns(target)||!closure.targets[target]||
     r.immediateClosureTarget(entry,form.block,form.index,ctor)!=target||
     r.immediateClosureTarget(entry,at.block,at.index,i)!=target||!r.value(entry,i.Callee){
   t.Fatal("actual complete ordinary lexical target receipt differs")
  }
  seen:=map[IRSymbolID]bool{}
  for k,cap:=range g.Captures{
   if cap.Var==nil||cap.Owner!=entry.Decl||!cap.SharedCell||b.Graph.captureFrame(entry.Instance,cap)!=entry.Decl{
    t.Fatal("actual by-cell lexical capture identity differs")
   }
   id:=slots[cap.Var.Name()];pl:=entry.Places[ctor.Places[k]]
   if id==0||seen[id]||target.Captures[k]!=id||b.locals[entry.Instance][cap.Var]!=id||p.Symbols[id].Object!=cap.Var||
      cap.Var.Pkg()!=source.Type||pl.Kind!=IRPlaceSymbol||pl.Symbol!=id||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
      !r.place(entry,ctor.Places[k])||!cert.set[id]||!frozen.set[id]{
    t.Fatal("actual ordered shared lexical Place identity differs")
   }
   seen[id]=true
  }
  if !seen[slots["count"]]||!seen[slots["ledger"]]{t.Fatal("actual captured slot roster differs")}
  use:=frame.inputUses[i.Results[0]]
  if len(use)!=1||frame.nonInput[i.Results[0]]{t.Fatal("actual materialized result uses differ")}
  store,ok:=frame.instruction(use[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!ix.dominates(at,use[0]){t.Fatal("actual result store missing")}
  sym:=entry.Places[store.Places[0]].Symbol
  name:="";for _,candidate:=range []string{"first","second"}{if slots[candidate]==sym{name=candidate}}
  if name==""||calls[name].target!=nil{t.Fatal("actual distinct result slot differs")}
  delta,ok:=ix.producer(i.Inputs[0])
  if !ok||delta.Op!=IRConst||delta.Constant==nil{t.Fatal("actual explicit delta missing")}
  v,ok:=constant.Int64Val(delta.Constant);want:=int64(4);if name=="second"{want=2}
  if !ok||v!=want||!ix.dominates(form,ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){
   t.Fatal("actual explicit checked argument order/value differs")
  }
  calls[name]=callRow{target,form,at,use[0]};prior=use[0]
 }}
 if workers!=1||len(calls)!=2||calls["first"].target==nil||calls["second"].target==nil||
    calls["first"].target==calls["second"].target||!ix.dominates(calls["first"].stored,calls["second"].formation){
  t.Fatal("actual two distinct private captured target calls and separate worker missing")
 }
 for _,name:=range []string{"first","second"}{
  target:=calls[name].target;defs:=map[IRValueID]IRInstr{}
  for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{defs[v]=op}}}
  producer:=func(v IRValueID)(IRInstr,bool){op,ok:=defs[v];return op,ok}
  scalarWrites,mapWrites,rebinds,returns:=0,0,0,0
  for _,block:=range target.Blocks[1:]{
   for _,op:=range block.Instrs{
    if op.Op!=IRStore||len(op.Places)!=1{continue}
    pl:=target.Places[op.Places[0]]
    if pl.Kind==IRPlaceSymbol{
     if pl.Symbol==slots["count"]{scalarWrites++}
     if pl.Symbol==slots["ledger"]{
      value,ok:=producer(op.Inputs[0])
      if !ok||value.Op!=IRComposite||!types.Identical(typedIRMethodSiteValueType(p,target,op.Inputs[0]),typedIRMethodSiteType(p,p.Symbols[slots["ledger"]].Type)){
       t.Fatal("actual map cell rebind does not install checked new map")
      };rebinds++
     }
    }else if pl.Kind==IRPlaceIndex{
     id,key:=indexedRoot(target,op.Places[0],producer)
     if id!=slots["ledger"]||key!=1{t.Fatal("actual mutation used different captured map")};mapWrites++
    }
   }
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual literal return missing")}
    value,ok:=producer(block.Term.Inputs[0])
    if !ok||len(value.Places)!=1||value.Op!=IRLoad&&value.Op!=IRMapLookup{t.Fatal("actual captured map value returned missing")}
    id,key:=indexedRoot(target,value.Places[0],producer)
    if id!=slots["ledger"]||key!=1{t.Fatal("actual return did not read the current captured cell")}
   }
  }
  wantMap,wantRebind:=1,0;if name=="second"{wantMap,wantRebind=0,1}
  if scalarWrites!=1||mapWrites!=wantMap||rebinds!=wantRebind||returns!=1{
   t.Fatal("actual original lexical scalar/map mutation/rebind/return roster differs",name)
  }
 }
 mutations:=map[IRSymbolID]typedIRStaticCallablePosition{};var printAt typedIRStaticCallablePosition;prints:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&entry.Places[op.Places[0]].Kind==IRPlaceIndex{
   id,key:=indexedRoot(entry,op.Places[0],ix.producer)
   if (id==slots["old"]||id==slots["ledger"])&&key==1{
    if mutations[id].block!=0{t.Fatal("duplicate actual caller map mutation")};mutations[id]=at
   }
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(op.Inputs)!=6{t.Fatal("actual post-call caller observation roster differs")}
   for k,name:=range []string{"first","second","count"}{
    load,ok:=ix.producer(op.Inputs[k])
    if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[name]||
       !ix.dominates(calls["second"].stored,ix.positions[op.Inputs[k]]){t.Fatal("actual caller result/cell observation differs",name)}
   }
   for k,name:=range []string{"old","ledger"}{
    load,ok:=ix.producer(op.Inputs[k+3])
    if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual caller map read missing")}
    id,key:=indexedRoot(entry,load.Places[0],ix.producer)
    if id!=slots[name]||key!=1||!ix.dominates(mutations[id],ix.positions[op.Inputs[k+3]]){t.Fatal("actual old/new alias observation differs",name)}
   }
   rec,ok:=ix.producer(op.Inputs[5])
   if !ok||rec.Op!=IRTypeAssert||len(rec.Inputs)!=1||r.value(entry,rec.Inputs[0]){t.Fatal("actual independent shared receive missing")}
  }
 }}
 if prints!=1||len(mutations)!=2||!ix.dominates(calls["second"].stored,mutations[slots["old"]])||
    !ix.dominates(mutations[slots["old"]],mutations[slots["ledger"]])||!ix.dominates(mutations[slots["ledger"]],printAt){
  t.Fatal("actual new and prior map alias observation ordering differs")
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Place<","crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary lexical/shared output marker missing",marker)}
 }
}

func TestTypedIRPrivateImmediateCaptureCellAndDeclarationCustody(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func worker(out chan any){out<-uint16(6)}
func main(){
 count:=3
 other:=4
 ledger:=map[int]int{1:5}
 out:=make(chan any,1);go worker(out)
 x:=func()int{count++;ledger[1]+=count;return ledger[1]}()
 println(x,count,other,ledger[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual entry missing")}
 var ctor IRInstr;var at typedIRStaticCallablePosition;ctors:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRMakeClosure{ctors++;ctor=i;at=typedIRStaticCallablePosition{block.ID,j}}}}
 if ctors!=1||len(ctor.Places)!=2{t.Fatal("actual two-cell constructor missing")}
 count,other:=IRSymbolID(0),IRSymbolID(0)
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{switch obj.Name(){case "count":count=id;case "other":other=id}}}
 if count==0||other==0||p.Symbols[count].Type!=p.Symbols[other].Type{t.Fatal("actual distinct equal-type roots missing")}
 var replacement IRPlaceID
 for _,pl:=range entry.Places[1:]{if pl.Kind==IRPlaceSymbol&&pl.Symbol==other&&pl.Type==p.Symbols[count].Type{replacement=pl.ID;break}}
 which:=-1
 for k,id:=range ctor.Places{if entry.Places[id].Symbol==count{which=k}}
 if replacement==0||which<0{t.Fatal("actual capture and other place missing")}
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);!ok||got==nil||len(got.captureOwners)!=2{t.Fatal("original private capture receipt missing")}
 if verifyTypedIR(p)!=nil{t.Fatal("original verifier invalid")}
 changed:=ctor;changed.Places=slices.Clone(ctor.Places);changed.Places[which]=replacement
 restore:=func(){entry.Blocks[at.block].Instrs[at.index]=ctor};defer restore()
 entry.Blocks[at.block].Instrs[at.index]=changed
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("wrong same-type capture mutation must remain verifier-valid",e)}
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("different same-type caller place gained capture authority")}
 restore()
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);!ok||got==nil||len(got.captureOwners)!=2||prepareTypedIRParentRegion(p,q,true)==nil{
  t.Fatal("original selected private cell receipt did not restore")
 }
 // A capture of the right symbol is still not a proof of its current
 // lexical Place. Move the sole actual declaration after the complete
 // immediate invocation, keeping all SSA producers and exact source
 // identities otherwise unchanged. The generic static edge still has
 // the correct target and capture symbols; private custody must refuse.
 rows:=entry.Blocks[at.block].Instrs;declaration,invocation:=-1,-1
 for j,op:=range rows{
  if op.Op==IRDeclare&&op.Symbol==count{if declaration>=0{t.Fatal("duplicate actual selected declaration")};declaration=j}
  if op.Op==IRCall&&op.Callee==ctor.Results[0]{if invocation>=0{t.Fatal("duplicate actual selected invocation")};invocation=j}
 }
 if declaration<0||declaration>=at.index||invocation<=at.index{t.Fatal("actual original declaration/formation/call chronology missing")}
 without:=append(slices.Clone(rows[:declaration]),rows[declaration+1:]...)
 moved:=append(slices.Clone(without[:invocation]),rows[declaration])
 moved=append(moved,without[invocation:]...)
 restoreRows:=func(){entry.Blocks[at.block].Instrs=rows};defer restoreRows()
 entry.Blocks[at.block].Instrs=moved
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("moved lexical declaration must remain verifier-valid",err)}
 changedIndex:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if changedIndex==nil{t.Fatal("actual changed entry index missing")}
 movedCall:=moved[invocation-1]
 if edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,movedCall,changedIndex);err!=nil||edge==nil{
  t.Fatal("changed static literal receipt should still prove exact original capture symbols",err)
 }
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("selected lexical cell sampled before its actual declaration")}
 restoreRows()
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);!ok||got==nil||len(got.captureOwners)!=2||prepareTypedIRParentRegion(p,q,true)==nil{
  t.Fatal("original physical declaration and private cell receipt did not restore")
 }
}

// An unrelated existing immutable spawned cell remains shared while
// independently proved private immediate cells stay ordinary. The final
// shared-carrier census must account for both disjoint rosters.
func TestTypedIRPrivateImmediateCaptureDisjointSpawnedCell(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func main(){
 frozen:=uint16(6);count:=3;ledger:=map[int]int{1:5};out:=make(chan any,1)
 go func(ch chan any){ch<-frozen}(out)
 x:=func()int{ledger[1]+=count;return ledger[1]}()
 println(x,count,ledger[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil||len(entry.CapturedCells)!=3||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual combined lexical owner census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{slots[obj.Name()]=id}}
 closure,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closure==nil||len(closure.captureOwners)!=2||closure.captureOwners[slots["frozen"]]!=nil{t.Fatal("actual selected disjoint ordinary cell roster missing")}
 var worker *IRFunction;spawns:=0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRGoClosure{
  spawns++;worker=p.Function(op.Symbol)
  if worker==nil||!slices.Equal(worker.Captures,[]IRSymbolID{slots["frozen"]})||verifyTypedIRGoClosureBinding(b,entry,op,true)!=nil{
   t.Fatal("actual original independent immutable spawned cell proof missing")
  }
 }}}
 if spawns!=1{t.Fatal("actual spawned worker missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.spawned[worker.Symbol]!=worker{t.Fatal("actual complete shared/ordinary disjoint capture census missing",err)}
 r:=plan.region
 if r.ordinaryCaptureCount(entry)!=2||!r.ordinaryCaptureSlot(entry,slots["count"])||!r.ordinaryCaptureSlot(entry,slots["ledger"])||
    r.ordinaryCaptureSlot(entry,slots["frozen"])||r.slot(entry,slots["frozen"])||r.owns(worker){
  t.Fatal("actual independently shared spawned root was demoted or private owner cells lost")
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}

func TestTypedIRPrivateImmediateCaptureSharedBoundaries(t *testing.T){
 rows:=[]struct{name,source string}{
  {"same-cell-spawned-capture",`package main
func main(){
 count:=3;ledger:=map[int]int{1:5};out:=make(chan any,1)
 go func(ch chan any){ch<-uint16(count)}(out)
 seen:=(<-out).(uint16)
 x:=func()int{ledger[1]+=count;return ledger[1]}()
 println(x,count,ledger[1],seen)
}
`},
  {"captured-helper-formal-remains-held",`package main
func worker(out chan any){out<-uint16(6)}
func parent(rows map[int]int)int{return func()int{rows[1]++;return rows[1]}()}
func main(){rows:=map[int]int{1:5};out:=make(chan any,1);go worker(out);println(parent(rows),rows[1],(<-out).(uint16))}
`},
  {"explicit-address-of-selected-cell",`package main
func worker(out chan any){out<-uint16(6)}
func main(){
 count:=3;ledger:=map[int]int{1:5};out:=make(chan any,1);go worker(out)
 ptr:=&count
 x:=func()int{count++;ledger[1]+=count;return ledger[1]}()
 println(x,*ptr,ledger[1],(<-out).(uint16))
}
`},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("unproved selected capture entered ordinary source receipt")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved selected capture entered ordinary region")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("unproved selected capture entered mixed ordinary carrier")}
 })}
}


// A matching zero-result signature is a genuine void invocation, not
// the previously checked discarded-nonvoid mode. Keep captured void
// outside the materialized-result private-capture proof, while the
// original independently ordinary capture-free void path is unaffected.
func TestTypedIRPrivateImmediateCaptureRequiresMaterializedResult(t *testing.T){
 rows:=[]struct{name,source string;captured bool}{
  {"captured-void",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:4};out:=make(chan any,1);go worker(out);func(){m[1]++}();println(m[1],(<-out).(uint16))}
`,true},
  {"capture-free-void",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:4};out:=make(chan any,1);go worker(out);func(rows map[int]int){rows[1]++}(m);println(m[1],(<-out).(uint16))}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual checked entry missing")}
  ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual entry source index missing")}
  var ctor,call IRInstr;var form,invoke typedIRStaticCallablePosition;ctors,calls,workers:=0,0,0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRMakeClosure{ctors++;ctor=i;form=typedIRStaticCallablePosition{block.ID,j}}
   if i.Op==IRCall&&i.Callee!=0{calls++;call=i;invoke=typedIRStaticCallablePosition{block.ID,j}}
   if i.Op==IRGo{workers++;target:=p.Function(i.Symbol);if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil{t.Fatal("actual independent worker edge differs")}}
  }}
  if ctors!=1||calls!=1||workers!=1||len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||
     len(ctor.Inputs)!=0||len(call.Results)!=0||!ix.dominates(form,invoke){
   t.Fatal("actual genuine void literal source/physical formation/invocation/worker roster differs")
  }
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
  if err!=nil||edge==nil||edge.target==nil||edge.discardedResults||edge.ref.Signature==nil||
     edge.ref.Signature.Results().Len()!=0||len(edge.target.Results)!=0||edge.ref.Kind!=typedIRClosureValue{
   t.Fatal("actual previously supported common void static edge differs",err)
  }
  target:=edge.target;lit,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);g:=b.Graph.Closure(ctor.Closure)
  count:=0;if row.captured{count=1}
  if !ok||g==nil||g.Literal!=lit||target.Body!=lit.Body||len(g.Captures)!=count||len(target.Captures)!=count||
     len(ctor.Places)!=count||len(target.CapturedCells)!=0||len(entry.CapturedCells)!=count{
   t.Fatal("actual checked void environment differs")
  }
  if row.captured{
   cap:=g.Captures[0];slot:=target.Captures[0];pl:=entry.Places[ctor.Places[0]]
   if cap.Var==nil||cap.Var.Name()!="m"||cap.Owner!=entry.Decl||!cap.SharedCell||
      p.Symbols[slot].Object!=cap.Var||b.locals[entry.Instance][cap.Var]!=slot||
      pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||len(call.Inputs)!=0||
      !typedIRExplicitSameBlockArgumentTail(ix,form,invoke,nil){t.Fatal("actual private void capture/argument custody differs")}
   // The independently checked lexical cell itself still satisfies
   // the prior exact capture prerequisites. The new rejection is the
   // materialized-result scope, not a different or invalid capture.
   fs:=typedIRParentRegionSite{entry,form.block,form.index};cs:=typedIRParentRegionSite{entry,invoke.block,invoke.index}
   old:=&typedIRRegionImmediateClosureEffects{bindings:b,edges:map[typedIRParentRegionSite]*IRFunction{fs:target,cs:target},
    invocations:map[typedIRParentRegionSite]*IRFunction{cs:target},targets:map[*IRFunction]bool{target:true},
    captures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},captureOwners:map[IRSymbolID]*IRFunction{},
    captureLocals:map[*IRFunction]map[IRSymbolID]bool{},indices:map[*IRFunction]*typedIRStaticCallableIndex{entry:ix}}
   if !old.addCaptureReceipt(entry,target,g,ctor)||!old.completeCaptureCensus()||old.captureOwners[slot]!=entry{
    t.Fatal("actual genuine void otherwise-valid prior private lexical cell receipt differs")
   }
   if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("genuine capturing void widened beyond materialized result scope")}
   if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("capturing void obtained ordinary parent region")}
   plan,_:=prepareTypedIRSharedPointers(p,q)
   if plan!=nil&&plan.region!=nil{t.Fatal("capturing void obtained mixed ordinary carrier")}
   return
  }
  receipts,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||receipts==nil||len(receipts.captureOwners)!=0||len(receipts.edges)!=2||
     receipts.invocations[typedIRParentRegionSite{entry,invoke.block,invoke.index}]!=target{
   t.Fatal("existing independently ordinary capture-free void receipt lost")
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(target)||
     plan.region.immediateClosureTarget(entry,form.block,form.index,ctor)!=target||
     plan.region.immediateClosureTarget(entry,invoke.block,invoke.index,call)!=target{
   t.Fatal("existing capture-free void ordinary carrier lost",err)
  }
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 })}
}
