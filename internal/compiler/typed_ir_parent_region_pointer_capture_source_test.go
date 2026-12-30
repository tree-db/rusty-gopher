package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// A direct pointer-only worker uses the existing shared pointer/channel
// carrier. Independently certified private closure cells remain ordinary
// even though the shared empty-interface runtime is not selected.
func TestTypedIRPrivateCapturePointerWorkerParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-private-capture-pointer-worker-parity","main.go"))
 if err!=nil||len(raw)!=515||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="04b3daded4cad7705eda9366e3f5693787989e94"{
  t.Fatal("different planned fresh private capture/pointer worker source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry)||len(entry.CapturedCells)!=2{t.Fatal("actual owner cell roster missing")}
 proof,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||proof==nil||len(proof.edges)!=4||len(proof.targets)!=2||len(proof.captureOwners)!=2{
  t.Fatal("actual independently checked private capture roster missing")
 }
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||plan.emptyInterface||len(plan.spawned)!=0{
  t.Fatal("actual direct non-interface shared pointer worker plus ordinary capture plan missing",err)
 }
 r:=plan.region;ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual entry source/physical index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual complete local source census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate local")};slots[obj.Name()]=id}}
 for _,name:=range []string{"n","out","count","items","old","first","second","got"}{if slots[name]==0{t.Fatal("actual distinct local missing",name)}}
 if r.ordinaryCaptureCount(entry)!=2||len(r.closureCaptures)!=2||len(r.captureOwners)!=2||r.slot(entry,slots["n"])||
    r.slot(entry,slots["out"])||!r.slot(entry,slots["old"])||r.ordinaryCaptureSlot(entry,slots["old"]){
  t.Fatal("actual final disjoint pointer/ordinary capture/old alias roster missing")
 }
 for _,name:=range []string{"count","items"}{id:=slots[name];if proof.captureOwners[id]!=entry||!r.ordinaryCaptureSlot(entry,id){t.Fatal("actual independently ordinary selected cell missing",name)}}
 // The old pointer-only (!empty) guard rejected this exact real owner before
 // inspecting its independently proved private selected-capture roster.
 if entry.Closure!=0||len(entry.Captures)!=0||len(entry.CapturedCells)==0{t.Fatal("actual declared mixed owner does not expose original guard boundary")}
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual indexed place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed slice place missing")}
  base,ok:=produce(pl.Base);key,ky:=produce(pl.Index)
  if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual slice base/key source identity missing")}
  n,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual constant slice index differs")}
  return f.Places[base.Places[0]].Symbol,n
 }
 type callRow struct{target *IRFunction;form,invoke,store typedIRStaticCallablePosition}
 calls:=map[string]callRow{};var worker *IRFunction;var oldAlias,prior,spawn typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   if worker!=nil||len(i.Inputs)!=2||verifyTypedIRGoInstruction(p,entry,i)!=nil||r.at(entry,block.ID,j,i){
    t.Fatal("actual direct independent shared worker launch differs")
   }
   worker=p.Function(i.Symbol);spawn=at
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||
      worker.Closure!=0||len(worker.Captures)+len(worker.CapturedCells)!=0||len(worker.Params)!=2||
      r.value(entry,i.Inputs[0])||r.value(entry,i.Inputs[1]){t.Fatal("actual shared pointer worker or operands gained ordinary authority")}
   pointer,ok:=ix.producer(i.Inputs[0]);channel,ck:=ix.producer(i.Inputs[1])
   if !ok||!ck||pointer.Op!=IRAddress||len(pointer.Places)!=1||entry.Places[pointer.Places[0]].Symbol!=slots["n"]||
      channel.Op!=IRLoad||len(channel.Places)!=1||entry.Places[channel.Places[0]].Symbol!=slots["out"]{
    t.Fatal("actual shared worker samples wrong pointer/channel storage")
   }
   t0:=typedIRMethodSiteValueType(p,entry,i.Inputs[0]);t1:=typedIRMethodSiteValueType(p,entry,i.Inputs[1])
   pt,ok:=types.Unalias(t0).Underlying().(*types.Pointer);ct,ck:=types.Unalias(t1).Underlying().(*types.Chan)
   if !ok||!ck||!types.Identical(pt.Elem(),types.Typ[types.Int])||!types.Identical(ct.Elem(),types.Typ[types.Int]){
    t.Fatal("actual direct shared pointer/channel data ABI differs")
   }
  }
  if i.Op==IRStore&&len(i.Places)==1&&entry.Places[i.Places[0]].Symbol==slots["old"]{
   load,ok:=ix.producer(i.Inputs[0]);if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots["items"]||
      oldAlias.block!=0{t.Fatal("actual old slice-header alias sampling missing")};oldAlias=at
  }
  if i.Op!=IRCall||i.Callee==0{continue}
  ctor,ok:=ix.producer(i.Callee);form:=ix.positions[i.Callee]
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,i,ix)
  if !ok||e!=nil||edge==nil||edge.target==nil||edge.discardedResults||ctor.Op!=IRMakeClosure||
     len(ctor.Inputs)!=0||len(ctor.Places)!=2||len(i.Inputs)!=1||len(i.Results)!=1||
     !ix.dominates(oldAlias,form)||!ix.dominates(spawn,form)||!ix.dominates(form,at)||len(calls)!=0&&!ix.dominates(prior,form){
   t.Fatal("actual private capture formation/invocation differs",e)
  }
  target:=edge.target;lit,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);g:=b.Graph.Closure(ctor.Closure)
  cert:=proof.captures[target];frozen:=r.closureCaptures[target]
  if !ok||g==nil||g.Literal!=lit||len(g.Captures)!=2||len(target.Captures)!=2||len(target.CapturedCells)!=0||
     target.Body!=lit.Body||cert.owner!=entry||frozen.owner!=entry||!r.owns(target)||
     r.immediateClosureTarget(entry,form.block,form.index,ctor)!=target||
     r.immediateClosureTarget(entry,at.block,at.index,i)!=target||!r.value(entry,i.Callee){
   t.Fatal("actual independently ordinary lexical constructor/target missing")
  }
  seen:=map[IRSymbolID]bool{}
  for k,cap:=range g.Captures{
   if cap.Var==nil||cap.Owner!=entry.Decl||!cap.SharedCell{t.Fatal("actual checked lexical cell owner differs")}
   id:=slots[cap.Var.Name()];pl:=entry.Places[ctor.Places[k]]
   if id==0||seen[id]||target.Captures[k]!=id||p.Symbols[id].Object!=cap.Var||b.locals[entry.Instance][cap.Var]!=id||
      pl.Kind!=IRPlaceSymbol||pl.Symbol!=id||!cert.set[id]||!frozen.set[id]||!r.place(entry,ctor.Places[k])||
      !r.ordinaryCaptureSlot(entry,id){t.Fatal("actual ordered private Place identity differs")}
   seen[id]=true
  }
  if !seen[slots["count"]]||!seen[slots["items"]]{t.Fatal("actual selected lexical scalar/slice root roster differs")}
  uses:=frame.inputUses[i.Results[0]]
  if len(uses)!=1||frame.nonInput[i.Results[0]]{t.Fatal("actual materialized result uses differ")}
  store,ok:=frame.instruction(uses[0]);if !ok||store.Op!=IRStore||len(store.Places)!=1||!ix.dominates(at,uses[0]){t.Fatal("actual result store missing")}
  name:="";id:=entry.Places[store.Places[0]].Symbol
  for _,candidate:=range []string{"first","second"}{if id==slots[candidate]{name=candidate}}
  if name==""||calls[name].target!=nil{t.Fatal("actual distinct caller result slot differs")}
  delta,ok:=ix.producer(i.Inputs[0]);if !ok||delta.Op!=IRConst||delta.Constant==nil{t.Fatal("actual explicit delta missing")}
  value,ok:=constant.Int64Val(delta.Constant);want:=int64(3);if name=="second"{want=2}
  if !ok||value!=want||!ix.dominates(form,ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){t.Fatal("actual ordered checked delta differs")}
  calls[name]=callRow{target,form,at,uses[0]};prior=uses[0]
 }}
 if worker==nil||len(calls)!=2||calls["first"].target==nil||calls["second"].target==nil||calls["first"].target==calls["second"].target||
    !ix.dominates(calls["first"].store,calls["second"].form){t.Fatal("actual two ordered private targets and distinct worker roster missing")}
 for _,name:=range []string{"first","second"}{
  target:=calls[name].target;defs:=map[IRValueID]IRInstr{}
  for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{defs[v]=i}}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  scalar,element,rebind,returns:=0,0,0,0
  for _,block:=range target.Blocks[1:]{
   for _,i:=range block.Instrs{
    if i.Op!=IRStore||len(i.Places)!=1{continue}
    pl:=target.Places[i.Places[0]]
    if pl.Kind==IRPlaceSymbol&&pl.Symbol==slots["count"]{scalar++}
    if pl.Kind==IRPlaceSymbol&&pl.Symbol==slots["items"]{
     v,ok:=produce(i.Inputs[0]);if !ok||v.Op!=IRComposite||!types.Identical(typedIRMethodSiteValueType(p,target,i.Inputs[0]),typedIRMethodSiteType(p,p.Symbols[slots["items"]].Type)){
      t.Fatal("actual captured slice cell did not bind its checked new slice")
     };rebind++
    }
    if pl.Kind==IRPlaceIndex{
     id,k:=indexed(target,i.Places[0],produce)
     if id!=slots["items"]||k!=1{t.Fatal("actual private closure wrote wrong slice root/index")};element++
    }
   }
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual private capture result return differs")}
    v,ok:=produce(block.Term.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1{t.Fatal("actual captured slice result missing")}
    id,k:=indexed(target,v.Places[0],produce);if id!=slots["items"]||k!=1{t.Fatal("actual returned wrong captured slice")}
   }
  }
  wantElement,wantRebind:=1,0;if name=="second"{wantElement,wantRebind=0,1}
  if scalar!=1||element!=wantElement||rebind!=wantRebind||returns!=1{t.Fatal("actual lexical mutation/rebind/return roster differs",name)}
 }
 writes:=map[IRSymbolID]typedIRStaticCallablePosition{};var receive,gotStore,printAt typedIRStaticCallablePosition;prints:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1{
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceIndex{
    id,k:=indexed(entry,i.Places[0],ix.producer);if (id==slots["old"]||id==slots["items"])&&k==0{
     if writes[id].block!=0{t.Fatal("duplicate actual caller slice mutation")};writes[id]=at
    }
   }else if pl.Kind==IRPlaceSymbol&&pl.Symbol==slots["got"]{
    recv,ok:=ix.producer(i.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1||r.value(entry,recv.Inputs[0]){
     t.Fatal("actual direct worker synchronization result missing")
    }
    ch,ok:=ix.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||entry.Places[ch.Places[0]].Symbol!=slots["out"]{
     t.Fatal("actual caller receive did not synchronize same worker channel")
    }
    receive=ix.positions[i.Inputs[0]];gotStore=at
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(i.Inputs)!=9{t.Fatal("actual full private/shared observation roster missing")}
   for _,row:=range []struct{index int;name string}{{0,"first"},{1,"second"},{2,"count"},{7,"got"},{8,"n"}}{
    load,ok:=ix.producer(i.Inputs[row.index])
    if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[row.name]{t.Fatal("actual caller observed wrong local",row.name)}
    if row.name=="n"&&!ix.dominates(receive,ix.positions[i.Inputs[row.index]]){t.Fatal("actual shared pointer read is not after receive")}
   }
   for k,row:=range []struct{name string;key int64}{{"old",0},{"old",1},{"items",0},{"items",1}}{
    load,ok:=ix.producer(i.Inputs[k+3]);if !ok||load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("actual old/new slice observation missing")}
    id,key:=indexed(entry,load.Places[0],ix.producer)
    if id!=slots[row.name]||key!=row.key||!ix.dominates(writes[id],ix.positions[i.Inputs[k+3]]){
     t.Fatal("actual observed wrong old/new slice alias or order",row.name,row.key)
    }
   }
  }
 }}
 if prints!=1||len(writes)!=2||!ix.dominates(calls["second"].store,writes[slots["old"]])||
    !ix.dominates(writes[slots["old"]],writes[slots["items"]])||!ix.dominates(writes[slots["items"]],receive)||
    !ix.dominates(receive,gotStore)||!ix.dominates(gotStore,printAt){t.Fatal("actual closure/caller mutations/receive observation chronology differs")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Place<","crate::go_memory::Slice<i64>","crate::go_shared_memory::SharedPtr<","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary/private and shared-pointer output marker missing",marker)}
 }
}

func TestTypedIRPrivateCapturePointerWorkerDisjointness(t *testing.T){
 rows:=[]struct{name,source string;privateProof bool}{
  {"selected-cell-sent-to-pointer-worker",`package main
func worker(n *int,out chan int){*n+=4;out<-*n}
func main(){count:=2;items:=[]int{3,5};out:=make(chan int,1);go worker(&count,out);got:=<-out;x:=func()int{count++;items[0]+=count;return items[0]}();println(x,count,items[0],got)}
`,false},
  {"shared-pointer-worker-literal-stays-held",`package main
func worker(p *int,ch chan int){*p+=4;ch<-*p}
func main(){
 n:=11;m:=13;count:=2;items:=[]int{3,5};out:=make(chan int,1);other:=make(chan int,1)
 go worker(&m,other)
 go func(p *int,ch chan int){*p+=4;ch<-*p}(&n,out)
 x:=func()int{count++;items[0]+=count;return items[0]}()
 got:=<-out;second:=<-other;println(x,count,items[0],got,n,second,m)
}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.privateProof||ok&&got==nil||!ok&&got!=nil{t.Fatal("actual private capture source fence differs",ok)}
  if row.name=="shared-pointer-worker-literal-stays-held"{
   // Exactly one actual direct pointer-only launch triggers the shared
   // carrier; the separate literal launch must reach its existing
   // unsupported-closure check rather than vacuously return (nil,nil).
   entry:=p.Function(p.Entry)
   if entry==nil{t.Fatal("actual launch owner missing")}
   ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
   if ix==nil{t.Fatal("actual launch source index missing")}
   slots:=map[string]IRSymbolID{}
   for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate actual local")};slots[obj.Name()]=id}}
   for _,name:=range []string{"m","other","n","out"}{if slots[name]==0{t.Fatal("actual disjoint worker local missing",name)}}
   direct,literal:=0,0
   for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op!=IRGo&&i.Op!=IRGoClosure{continue}
    target:=p.Function(i.Symbol);pointer,channel:="m","other"
    if target==nil||len(i.Inputs)!=2{t.Fatal("actual worker target/operands missing")}
    switch i.Op{
    case IRGo:
     direct++
     if target.Decl==nil||target.Decl.Name.Name!="worker"||target.Closure!=0||verifyTypedIRGoInstruction(p,entry,i)!=nil{t.Fatal("actual direct pointer trigger differs")}
    case IRGoClosure:
     literal++;pointer,channel="n","out"
     if target.Closure==0||len(target.Captures)+len(target.CapturedCells)!=0||verifyTypedIRGoClosureBinding(b,entry,i,true)!=nil{t.Fatal("actual checked literal worker differs")}
    }
    address,ak:=ix.producer(i.Inputs[0]);load,lk:=ix.producer(i.Inputs[1])
    if !ak||!lk||address.Op!=IRAddress||len(address.Places)!=1||entry.Places[address.Places[0]].Symbol!=slots[pointer]||
       load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[channel]{
     t.Fatal("actual launch does not use its disjoint pointer/channel roots")
    }
    a,c:=typedIRMethodSiteValueType(p,entry,i.Inputs[0]),typedIRMethodSiteValueType(p,entry,i.Inputs[1])
    if a==nil||c==nil||!typedIRContainsPointer(a,map[types.Type]bool{})||
       typedIRContainsSharedInterface(a,map[types.Type]bool{})||typedIRContainsSharedInterface(c,map[types.Type]bool{}){
     t.Fatal("actual launch is not pointer-only")
    }
   }}
   if direct!=1||literal!=1{t.Fatal("actual direct trigger and literal-launch roster differs")}
   plan,err:=prepareTypedIRSharedPointers(p,q)
   if plan!=nil||err==nil||err.Error()!="shared pointer worker requires closed ordinary generated storage: unproved actual spawned shared closure"{
    t.Fatal("pointer-only direct trigger did not reach the actual unsupported literal launch",plan,err)
   }
   return
  }
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("selected shared cell obtained ordinary captured-cell admission")}
 })}
}
