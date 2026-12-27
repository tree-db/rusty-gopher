package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "slices"
 "strings"
 "testing"
)

// The two actual explicit startup forms now independently qualify the
// checked literal source/physical receipt and the unchanged no-worker
// reachable effect/ordinary ownership proof. A later ordinary worker
// still uses the separate frozen-global authority.
func TestTypedIRStartupImmediateLiteralParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","ordinary-startup-immediate-literal-parity","main.go"))
 if err!=nil||len(raw)!=522||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="b7908245f6a5cb27c48942faac3e31250ee662a6"{
  t.Fatal("different planned fresh startup literal source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 pkg:=&p.Packages[1];src:=p.SourcePackage(pkg.ID);entry:=p.Function(p.Entry)
 if src==nil||src.Info==nil||entry==nil||len(pkg.InitFuncs)!=1||pkg.InitFunction==0||len(pkg.InitOrder)!=2{
  t.Fatal("actual checked startup root roster missing")
 }
 initRoot:=p.Function(pkg.InitFuncs[0]);synthetic:=p.Function(pkg.InitFunction)
 if initRoot==nil||initRoot.InitOwner||initRoot.Decl==nil||initRoot.Decl.Name.Name!="init"||synthetic==nil||!synthetic.InitOwner{
  t.Fatal("actual explicit declaration and synthetic startup owner differ")
 }
 if typedIRRegionStartupNoWorkers(p){t.Fatal("legacy strict startup guard gained indirect literal authority")}
 if got,ok:=typedIRRegionGlobalRoots(p,src,b);ok||got!=nil{t.Fatal("legacy strict global census gained indirect startup authority")}
 evidence:=&typedIRRegionMethodEvidence{}
 startup,ok:=evidence.resolveStartup(b)
 if !ok||startup==nil||startup.strict||len(startup.sites)!=4||!startup.matches(p,b)||
    evidence.closures==nil||len(evidence.closures.targets)!=2||startup.walk==nil||
    !slices.Equal(startup.walk.roots,[]IRSymbolID{pkg.InitFunction,pkg.InitFuncs[0]})||len(startup.walk.frames)!=5||len(startup.walk.order)!=5||
    len(startup.walk.resolved)!=5{
  t.Fatal("actual alternate exact source/no-worker startup receipt missing")
 }
 again,ok:=evidence.resolveStartup(b)
 if !ok||again!=startup{t.Fatal("immutable startup source transaction did not reuse exact receipt")}
 roots,ok:=typedIRRegionGlobalRootsWithStartup(p,src,startup,b)
 if !ok||roots==nil||roots.init!=synthetic||!roots.explicit[initRoot]{
  t.Fatal("exact existing global root census with scoped startup receipt missing")
 }
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary startup/shared worker split missing",err)}
 r:=plan.region
 if len(r.startupLiterals)!=4||!r.owns(initRoot)||!typedIRRegionStartupNoWorkersWithRegion(p,r)||
    r.startupWalk==nil||!r.startupWalk.equal(startup.walk)||
    r.mixed[initRoot]{t.Fatal("actual final ordinary startup traversal receipt missing")}
 slots:=map[string]IRSymbolID{}
 for _,sy:=range p.Symbols[1:]{if obj,ok:=sy.Object.(*types.Var);ok&&sy.Global{
  if slots[obj.Name()]!=0{t.Fatal("duplicate actual global")};slots[obj.Name()]=sy.ID
 }}
 for _,name:=range []string{"ledger","firstReport","secondReport"}{
  id:=slots[name];if id==0||roots.roots[id]==nil||!r.globalSlot(id){t.Fatal("actual startup-owned global missing",name)}
 }
 seed:=slots["workerSeed"]
 if seed==0||!plan.workerGlobals.allows(seed)||r.globalSlot(seed){t.Fatal("actual independent frozen worker root missing")}
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual indexed place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed map place missing")}
  base,ok:=produce(pl.Base);key,ky:=produce(pl.Index)
  if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual checked map base/key missing")}
  k,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual checked map index differs")}
  return f.Places[base.Places[0]].Symbol,k
 }
 initIndex:=evidence.closures.indices[initRoot]
 if initIndex==nil{t.Fatal("actual explicit init source index missing")}
 var helper *IRFunction;var helperAt typedIRStaticCallablePosition;directs:=0
 for _,block:=range initRoot.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee!=0{continue}
  target,ok:=typedIRRegionDirectTarget(b,initRoot,i)
  if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="stage"||!r.owns(target)||r.mixed[target]||
     len(i.Inputs)+len(i.Results)!=0{t.Fatal("actual checked direct startup helper missing")}
  directs++;helper=target;helperAt=typedIRStaticCallablePosition{block.ID,j}
 }}
 if directs!=1||helper==nil||startup.walk.resolved[typedIRParentRegionSite{initRoot,helperAt.block,helperAt.index}]!=helper{
  t.Fatal("actual sole resolved startup helper edge missing")
 }
 type shape struct{owner *IRFunction;report IRSymbolID;token token.Token;delta int64}
 var oneSite,helperInvocation typedIRParentRegionSite
 var targetOrder []*IRFunction
 var helperStore typedIRStaticCallablePosition
 for _,want:=range []shape{{initRoot,slots["firstReport"],token.ADD,4},{helper,slots["secondReport"],token.MUL,3}}{
  owner:=want.owner;ix:=evidence.closures.indices[owner]
  if ix==nil{t.Fatal("actual startup owner source index missing")}
  var ctor,call IRInstr;var form,invoke typedIRStaticCallablePosition;ctors,calls:=0,0
  for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if i.Op==IRMakeClosure{ctors++;ctor,form=i,at}
   if i.Op==IRCall&&i.Callee!=0{calls++;call,invoke=i,at}
  }}
  if ctors!=1||calls!=1||len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||
     len(call.Inputs)!=2||len(call.Results)!=1||!ix.dominates(form,invoke){t.Fatal("actual capture-free materialized startup call differs")}
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,owner,call,ix)
  if err!=nil||edge==nil||edge.target==nil||edge.discardedResults||edge.ref.Kind!=typedIRClosureValue{
   t.Fatal("actual checked startup literal target source missing",err)
  }
  target:=edge.target;literal,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);g:=b.Graph.Closure(ctor.Closure)
  if !ok||g==nil||g.Literal!=literal||target.Closure!=ctor.Closure||target.Body!=literal.Body||
     len(g.Captures)+len(target.Captures)+len(target.CapturedCells)!=0||!r.owns(target)||
     r.startupLiteralTarget(owner,form.block,form.index,ctor)!=target||
     r.startupLiteralTarget(owner,invoke.block,invoke.index,call)!=target||
     startup.walk.resolved[typedIRParentRegionSite{owner,form.block,form.index}]!=target||
     startup.walk.resolved[typedIRParentRegionSite{owner,invoke.block,invoke.index}]!=target{
   t.Fatal("actual final ordinary startup formation/invocation/target custody differs")
  }
  targetOrder=append(targetOrder,target)
  if oneSite.f==nil{oneSite=typedIRParentRegionSite{owner,invoke.block,invoke.index}}
  arg,ok:=ast.Unparen(edge.sourceCall.Args[0]).(*ast.Ident);load,lok:=ix.producer(call.Inputs[0]);delta,dok:=ix.producer(call.Inputs[1])
  if !ok||!lok||!dok||src.Info.Uses[arg]!=p.Symbols[slots["ledger"]].Object||
     load.Op!=IRLoad||len(load.Places)!=1||owner.Places[load.Places[0]].Symbol!=slots["ledger"]||
     delta.Op!=IRConst||delta.Constant==nil||!ix.dominates(form,ix.positions[call.Inputs[0]])||
     !ix.dominates(ix.positions[call.Inputs[0]],ix.positions[call.Inputs[1]])||!ix.dominates(ix.positions[call.Inputs[1]],invoke){
   t.Fatal("actual checked global and explicit scalar operands differ")
  }
  n,ok:=constant.Int64Val(delta.Constant);if !ok||n!=want.delta{t.Fatal("actual checked startup scalar argument differs")}
  defs:=map[IRValueID]IRInstr{}
  for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{defs[v]=i}}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  for _,block:=range target.Blocks[1:]{
   for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    id,k:=indexed(target,i.Places[0],produce);if id!=target.Params[0]||k!=2||len(i.Inputs)!=1{t.Fatal("actual startup literal map write differs")}
    value,ok:=produce(i.Inputs[0]);if !ok||value.Op!=IRBinary||value.Token!=want.token||len(value.Inputs)!=2{t.Fatal("actual distinct startup arithmetic missing")}
    l,ok:=produce(value.Inputs[0]);r,ry:=produce(value.Inputs[1])
    if !ok||!ry||len(l.Places)!=1||r.Op!=IRLoad||len(r.Places)!=1||target.Places[r.Places[0]].Symbol!=target.Params[1]{t.Fatal("actual map/formal operands missing")}
    id,k=indexed(target,l.Places[0],produce);if id!=target.Params[0]||k!=2{t.Fatal("actual original map update loaded wrong root")}
    writes++
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual startup target return differs")}
    load,ok:=produce(block.Term.Inputs[0]);if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual returned map value missing")}
    id,k:=indexed(target,load.Places[0],produce);if id!=target.Params[0]||k!=2{t.Fatal("actual returned wrong startup map")}
   }
  }
  stores:=0;var storeAt typedIRStaticCallablePosition
  for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&len(i.Inputs)==1&&i.Inputs[0]==call.Results[0]&&len(i.Places)==1{
    storeAt=typedIRStaticCallablePosition{block.ID,j}
    if owner.Places[i.Places[0]].Symbol!=want.report||!ix.dominates(invoke,storeAt){t.Fatal("actual startup materialized global result store differs")}
    stores++
   }
  }}
  if writes!=1||returns!=1||stores!=1{t.Fatal("actual startup effect/result roster differs")}
  if owner==initRoot&&!ix.dominates(storeAt,helperAt){t.Fatal("actual initializer result store must precede helper invocation")}
  if owner==helper{helperStore=storeAt;helperInvocation=typedIRParentRegionSite{owner,invoke.block,invoke.index}}
 }
 if len(targetOrder)!=2||targetOrder[0]==targetOrder[1]||!slices.Equal(startup.walk.order,[]*IRFunction{synthetic,initRoot,targetOrder[0],helper,targetOrder[1]}){
  t.Fatal("actual complete ordered startup root/direct/literal walk differs")
 }
 // Exact final physical receipt is not optional; the same no-worker
 // walk refuses a missing independently proved startup invocation.
 saved:=r.startupLiterals[oneSite];if saved.target==nil{t.Fatal("actual final startup site missing")}
 delete(r.startupLiterals,oneSite)
 if typedIRRegionStartupNoWorkersWithRegion(p,r){r.startupLiterals[oneSite]=saved;t.Fatal("startup walk passed missing final literal receipt")}
 r.startupLiterals[oneSite]=saved
 if !typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("original exact startup walk did not restore")}
 // Reaching both targets at their formation is not a receipt for
 // the distinct invocation edges. Swap only the helper invocation
 // target to the already visited other same-signature ordinary target.
 // All physical IR and original first-visit/row snapshots remain real.
 if helperInvocation.f!=helper||helperInvocation.b==0||int(helperInvocation.b)>=len(helper.Blocks)||
    helperInvocation.j<0||helperInvocation.j>=len(helper.Blocks[helperInvocation.b].Instrs){t.Fatal("actual helper literal invocation missing")}
 original:=r.startupLiterals[helperInvocation];actualCall:=helper.Blocks[helperInvocation.b].Instrs[helperInvocation.j]
 if original.target!=targetOrder[1]||actualCall.Op!=IRCall||actualCall.Callee==0||
    !types.Identical(directFamilySignature(p,targetOrder[0].Signature),directFamilySignature(p,targetOrder[1].Signature))||
    !r.owns(targetOrder[0])||!r.owns(targetOrder[1]){t.Fatal("actual independent same-signature literal alternatives missing")}
 changedTarget:=original;changedTarget.target=targetOrder[0]
 restoreTarget:=func(){r.startupLiterals[helperInvocation]=original};defer restoreTarget()
 r.startupLiterals[helperInvocation]=changedTarget
 bare:=func(f *IRFunction,block IRBlockID,j int,i IRInstr)*IRFunction{return r.startupLiteralTarget(f,block,j,i)}
 if verifyTypedIR(p)!=nil||r.startupLiteralTarget(helper,helperInvocation.b,helperInvocation.j,actualCall)!=targetOrder[0]||
    !typedIRStartupNoWorkersWalk(p,true,bare,nil){t.Fatal("changed invocation target must still pass old row/ownership/first-visit walk")}
 wrong:=newTypedIRRegionStartupWalkCensus()
 if !typedIRStartupNoWorkersWalk(p,true,bare,wrong)||!slices.Equal(wrong.roots,startup.walk.roots)||
    !slices.Equal(wrong.order,startup.walk.order)||len(wrong.frames)!=len(startup.walk.frames)||
    len(wrong.resolved)!=len(startup.walk.resolved)||wrong.resolved[helperInvocation]!=targetOrder[0]||
    startup.walk.resolved[helperInvocation]!=targetOrder[1]{t.Fatal("actual target-only replay difference not isolated")}
 for _,f:=range wrong.order{if !reflect.DeepEqual(wrong.frames[f],startup.walk.frames[f]){t.Fatal("target-only mutation changed physical frame snapshots")}}
 for site,target:=range wrong.resolved{if site!=helperInvocation&&target!=startup.walk.resolved[site]{t.Fatal("target-only mutation changed another resolved site")}}
 if typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("final exact startup replay accepted wrong invocation target")}
 restoreTarget()
 if !typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("original exact resolved startup target did not restore")}
 // The final startup graph is not just the literal rows. An extra
 // otherwise verifier-valid ordinary report store after the helper
 // call preserves every checked literal row and the no-worker whitelist
 // but changes the reached physical graph. It must fail the final exact
 // traversal census, then restore without emitting/executing changed IR.
 if helperStore.block==0||int(helperStore.block)>=len(helper.Blocks){t.Fatal("actual helper report store missing")}
 before:=helper.Blocks[helperStore.block].Instrs
 if helperStore.index<0||helperStore.index>=len(before)||before[helperStore.index].Op!=IRStore{t.Fatal("actual helper report store row differs")}
 changed:=append(append([]IRInstr(nil),before[:helperStore.index+1]...),before[helperStore.index])
 changed=append(changed,before[helperStore.index+1:]...)
 restore:=func(){helper.Blocks[helperStore.block].Instrs=before};defer restore()
 helper.Blocks[helperStore.block].Instrs=changed
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("changed reached startup graph must remain verifier-valid",err)}
 if !typedIRStartupNoWorkersWalk(p,true,bare,nil){t.Fatal("changed graph no longer preserves exact literal rows and old whitelist")}
 if typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("final startup walk accepted changed covered nonliteral effect")}
 restore()
 if !typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("original reached startup graph did not restore")}
 entryIndex:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if entryIndex==nil{t.Fatal("actual entry source index missing")}
 var finalWrite,printAt typedIRStaticCallablePosition;workers,prints:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   workers++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker){t.Fatal("actual independent worker entered ordinary startup proof")}
  }
  if i.Op==IRStore&&len(i.Places)==1&&entry.Places[i.Places[0]].Kind==IRPlaceIndex{
   id,k:=indexed(entry,i.Places[0],entryIndex.producer)
   if id==slots["ledger"]&&k==2{if finalWrite.block!=0{t.Fatal("duplicate caller map write")};finalWrite=at}
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(i.Inputs)!=4{t.Fatal("actual later caller observations missing")}
   for k,name:=range []string{"firstReport","secondReport"}{
    load,ok:=entryIndex.producer(i.Inputs[k]);if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[name]{t.Fatal("actual startup report observation differs")}
   }
   load,ok:=entryIndex.producer(i.Inputs[2]);if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual later map observation missing")}
   id,k:=indexed(entry,load.Places[0],entryIndex.producer)
   if id!=slots["ledger"]||k!=2||!entryIndex.dominates(finalWrite,entryIndex.positions[i.Inputs[2]]){t.Fatal("actual caller observed wrong or stale startup map")}
   rec,ok:=entryIndex.producer(i.Inputs[3]);if !ok||rec.Op!=IRTypeAssert||len(rec.Inputs)!=1||r.value(entry,rec.Inputs[0]){t.Fatal("actual independent shared result missing")}
  }
 }}
 if workers!=1||prints!=1||!entryIndex.dominates(finalWrite,printAt){t.Fatal("actual independent post-startup observations/order differ")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary startup/shared output marker missing",marker)}
 }
}

func TestTypedIRStartupImmediateLiteralBoundaries(t *testing.T){
 rows:=[]struct{name,source string;literalCertified bool}{
  {"captured-startup-cell",`package main
var ledger=map[int]int{1:3}
var report int
func init(){n:=2;report=func()int{return n}()}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);println(report,ledger[1],(<-out).(uint16))}
`,false},
  {"retained-startup-callable",`package main
var ledger=map[int]int{1:3}
var report int
func init(){f:=func(m map[int]int)int{return m[1]};report=f(ledger)}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);println(report,ledger[1],(<-out).(uint16))}
`,true},
  {"discarded-startup-result",`package main
var ledger=map[int]int{1:3}
func init(){func(m map[int]int)int{m[1]++;return m[1]}(ledger)}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);println(ledger[1],(<-out).(uint16))}
`,true},
  {"worker-with-otherwise-certified-startup-literal",`package main
var ledger=map[int]int{1:3}
var report int
func init(){report=func(m map[int]int)int{return m[1]}(ledger);out:=make(chan any,1);go worker(out)}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);println(report,ledger[1],(<-out).(uint16))}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.literalCertified||ok&&got==nil||!ok&&got!=nil{t.Fatal("actual independent literal source boundary differs",ok)}
  if row.name=="retained-startup-callable"{
   // Source-local retained no-environment certification is independent
   // of the much narrower direct immediate startup traversal. Even the
   // actual now-proved local slot in explicit init may not enter it.
   if got==nil||len(got.retained)!=1||len(got.targets)!=1{t.Fatal("actual retained startup local source receipt missing")}
   for target,receipt:=range got.retained{
    if receipt==nil||receipt.owner==nil||receipt.owner.Decl==nil||receipt.owner.Decl.Name.Name!="init"||
       receipt.target!=target||receipt.slot==0||p.Symbols[receipt.slot].Object==nil||p.Symbols[receipt.slot].Object.Name()!="f"||
       len(receipt.loads)!=1||len(receipt.calls)!=1||len(target.Captures)+len(target.CapturedCells)!=0{
     t.Fatal("actual retained startup source slot/target differs")
    }
   }
  }
  evidence:=&typedIRRegionMethodEvidence{}
  if startup,ok:=evidence.resolveStartup(b);ok||startup!=nil{t.Fatal("unproved startup scope obtained no-worker receipt")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved startup scope obtained ordinary region")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("unproved startup scope obtained mixed ordinary carrier")}
 })}
}
