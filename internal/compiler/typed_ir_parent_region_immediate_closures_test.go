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
 "strings"
 "testing"
)

func TestTypedIRCaptureFreeImmediateClosureParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-capture-free-immediate-closure-parity","main.go"))
 if e!=nil||len(raw)!=625||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="2e0f960cce41c7ed117c948c970cab1be38a86da"{
  t.Fatal("different planned fresh capture-free closure source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual entry missing")}
 closureEffects,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closureEffects==nil||len(closureEffects.edges)!=4||len(closureEffects.invocations)!=2||len(closureEffects.targets)!=2{
  t.Fatal("actual complete capture-free immediate closure certificate missing")
 }
 // Preserve the independent method-only receipt. New authority comes
 // only from the separate capture-free closure proof in the region.
 if m,targets,ok:=typedIRRegionImmediateMethods(b);ok||m!=nil||targets!=nil{t.Fatal("method-only receipt gained a closure grant")}
 cached:=&typedIRRegionMethodEvidence{}
 methodEdges,methodTargets,first,ok:=cached.resolveWithClosures(b)
 if !ok||len(methodEdges)!=0||len(methodTargets)!=0||first==nil||len(first.edges)!=4{t.Fatal("actual distinct closure transaction missing")}
 _,_,again,ok:=cached.resolveWithClosures(b)
 if !ok||again!=first{t.Fatal("immutable transaction did not reuse exact closure source evidence")}
 if m,targets,ok:=cached.resolve(b);ok||m!=nil||targets!=nil{t.Fatal("mixed closure evidence leaked into method-only transaction")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary capture-free closure and shared worker split missing",e)}
 r:=plan.region;index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if index==nil{t.Fatal("actual indexed entry missing")}
 frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual physical entry source census missing")}
 source:=index.base.source;slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate original source local")};slots[obj.Name()]=id}}
 var scores,workerSeed IRSymbolID
 for _,row:=range p.Symbols[1:]{if obj,ok:=row.Object.(*types.Var);ok&&row.Global{
  switch obj.Name(){
  case "scores":if scores!=0{t.Fatal("duplicate source global")};scores=row.ID
  case "workerSeed":if workerSeed!=0{t.Fatal("duplicate frozen worker root")};workerSeed=row.ID
  }
 }}
 if scores==0||workerSeed==0||!r.globalSlot(scores)||r.globalSlot(workerSeed)||r.census==nil||
    plan.workerGlobals==nil||!plan.workerGlobals.allows(workerSeed)||plan.workerGlobals.allows(scores){
  t.Fatal("actual independently ordinary map and separate frozen worker root custody missing")
 }
 type callRow struct{target *IRFunction;formation,invocation,resultStore typedIRStaticCallablePosition}
 calls:=map[string]callRow{}
 spawns:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   spawns++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i){t.Fatal("actual worker entered ordinary proof")}
  }
  if i.Op!=IRCall||i.Callee==0{continue}
  ctor,ok:=index.producer(i.Callee);formation:=index.positions[i.Callee]
  if !ok||ctor.Op!=IRMakeClosure||ctor.Closure==0||len(ctor.Inputs)+len(ctor.Places)!=0||!index.dominates(formation,pos)||
     len(i.Results)!=1{t.Fatal("actual original capture-free constructor/invocation missing")}
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,i,index)
  if err!=nil||edge==nil||edge.target==nil||edge.ref.Kind!=typedIRClosureValue{t.Fatal("actual existing exact static closure edge missing",err)}
  target:=edge.target;literal,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit)
  graph:=b.Graph.Closure(ctor.Closure)
  if !ok||graph==nil||graph.Literal!=literal||graph.Parent!=entry.Closure||len(graph.Captures)!=0||
     target.Closure!=ctor.Closure||target.Body!=literal.Body||target.Decl!=nil||target.Receiver!=0||
     len(target.Captures)+len(target.CapturedCells)!=0||!closureEffects.targets[target]||!r.owns(target)||
     r.immediateClosureTarget(entry,formation.block,formation.index,ctor)!=target||
     r.immediateClosureTarget(entry,pos.block,pos.index,i)!=target||!r.value(entry,i.Callee)||
     !r.census.uses[target][scores]{
   t.Fatal("actual independently ordinary complete closure graph/global certificate differs")
  }
  resultUses:=frame.inputUses[i.Results[0]]
  if len(resultUses)!=1||frame.nonInput[i.Results[0]]{t.Fatal("actual caller result storage roster differs")}
  store,ok:=frame.instruction(resultUses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!frame.dominates(pos,resultUses[0]){t.Fatal("actual checked closure result store missing")}
  slot:=entry.Places[store.Places[0]].Symbol
  if slot==0||int(slot)>=len(p.Symbols){t.Fatal("actual checked result source slot missing")}
  obj,ok:=p.Symbols[slot].Object.(*types.Var)
  if !ok||slots[obj.Name()]!=slot||calls[obj.Name()].target!=nil{t.Fatal("actual distinct original result source identity differs")}
  name:=obj.Name()
  args:=[]string{"rows","nums"};if name=="right"{args[1]="left"}else if name!="left"{t.Fatal("unexpected literal result local",name)}
  if len(i.Inputs)!=len(edge.sourceCall.Args)||len(i.Inputs)<2{t.Fatal("actual explicit closure argument roster missing")}
  prior:=formation
  for k,slotName:=range args{
   expr,ok:=ast.Unparen(edge.sourceCall.Args[k]).(*ast.Ident)
   load,yes:=index.producer(i.Inputs[k]);at:=index.positions[i.Inputs[k]]
   if !ok||!yes||source.Info.Uses[expr]!=p.Symbols[slots[slotName]].Object||load.Op!=IRLoad||len(load.Places)!=1||
      entry.Places[load.Places[0]].Symbol!=slots[slotName]||!index.dominates(prior,at)||!index.dominates(at,pos){
    t.Fatal("actual ordered original explicit reference argument differs",slotName)
   }
   prior=at
  }
  if name=="left"{
   if len(i.Inputs)!=3{t.Fatal("actual first literal explicit scalar arg missing")}
   delta,ok:=index.producer(i.Inputs[2]);if !ok||delta.Op!=IRConst||delta.Constant==nil{t.Fatal("actual scalar origin missing")}
   n,ok:=constant.Int64Val(delta.Constant);if !ok||n!=4{t.Fatal("actual checked scalar delta differs")}
  }else if len(i.Inputs)!=2{t.Fatal("unexpected second literal argument count")}
  calls[name]=callRow{target,formation,pos,resultUses[0]}
 }}
 if spawns!=1||len(calls)!=2||calls["left"].target==nil||calls["right"].target==nil||calls["left"].target==calls["right"].target{
  t.Fatal("actual two distinct literal bodies and worker roster missing")
 }
 indexedRoot:=func(f *IRFunction,id IRPlaceID,producer func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("invalid actual indexed place")}
  pl:=f.Places[id]
  if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed carrier missing")}
  base,ok:=producer(pl.Base);key,yes:=producer(pl.Index)
  if !ok||!yes||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{
   t.Fatal("actual base/key source producer missing")
  }
  v,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual constant key differs")}
  return f.Places[base.Places[0]].Symbol,v
 }
 for _,name:=range []string{"left","right"}{
  target:=calls[name].target;defs:=map[IRValueID]IRInstr{}
  for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{defs[v]=op}}}
  producer:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  mapWrites,sliceWrites,globalWrites,returns:=0,0,0,0
  for _,block:=range target.Blocks[1:]{
   for _,op:=range block.Instrs{
    if op.Op!=IRStore||len(op.Places)!=1||target.Places[op.Places[0]].Kind!=IRPlaceIndex{continue}
    slot,key:=indexedRoot(target,op.Places[0],producer)
    if key!=1{t.Fatal("actual literal mutated wrong field/index",name)}
    if slot==target.Params[0]{mapWrites++}else if slot==target.Params[1]{sliceWrites++}else if slot==scores{globalWrites++}else{t.Fatal("actual literal wrote unproved carrier")}
   }
   if block.Term.Kind==IRReturn{
    returns++
    if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual literal return shape differs")}
    value,ok:=producer(block.Term.Inputs[0]);if !ok{t.Fatal("actual literal return producer missing")}
    if name=="left"{
     if value.Op!=IRLoad||len(value.Places)!=1||target.Places[value.Places[0]].Symbol!=target.Params[1]{t.Fatal("actual returned original slice formal alias differs")}
    }else if value.Op!=IRBinary||value.Token!=token.ADD{t.Fatal("actual second literal result arithmetic missing")}
   }
  }
  if mapWrites!=1||sliceWrites!=1||globalWrites!=1||returns!=1{t.Fatal("actual literal map/slice/global write and return roster differs",name)}
 }
 mutations:=map[int64]typedIRStaticCallablePosition{};var printAt typedIRStaticCallablePosition;prints:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&entry.Places[op.Places[0]].Kind==IRPlaceIndex{
   slot,key:=indexedRoot(entry,op.Places[0],index.producer)
   if slot==slots["left"]{if mutations[key].block!=0{t.Fatal("duplicate actual caller alias mutation")};mutations[key]=pos}
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=pos
   if len(op.Inputs)!=8{t.Fatal("actual complete printed source observation roster missing")}
   expected:=[]struct{slot IRSymbolID;key int64}{{slots["rows"],1},{slots["nums"],0},{slots["nums"],1},{slots["left"],0},{slots["left"],1},{scores,1}}
   for k,row:=range expected{
    arg:=k;if k==5{arg=6}
    load,ok:=index.producer(op.Inputs[arg])
    if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual reference print origin missing",k)}
    slot,key:=indexedRoot(entry,load.Places[0],index.producer)
    if slot!=row.slot||key!=row.key{t.Fatal("actual caller/global alias observation differs",k)}
   }
   scalar,ok:=index.producer(op.Inputs[5])
   if !ok||scalar.Op!=IRLoad||len(scalar.Places)!=1||entry.Places[scalar.Places[0]].Symbol!=slots["right"]{t.Fatal("actual scalar result observation missing")}
   assertion,ok:=index.producer(op.Inputs[7]);if !ok||assertion.Op!=IRTypeAssert||len(assertion.Inputs)!=1||r.value(entry,assertion.Inputs[0]){
    t.Fatal("actual independent shared receive observation missing")
   }
  }
 }}
 if prints!=1||len(mutations)!=2||!frame.dominates(calls["left"].resultStore,mutations[0])||
    !frame.dominates(mutations[0],calls["right"].formation)||!frame.dominates(calls["right"].resultStore,mutations[1])||
    !frame.dominates(mutations[1],printAt){
  t.Fatal("actual reference-return alias mutation/call/print order differs")
 }
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_map::Map<","crate::go_memory::Slice<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary capture-free closure/shared marker absent",marker)}
 }
}

func TestTypedIRCaptureFreeImmediateClosureRegionBoundaries(t *testing.T){
 rows:=[]struct{name,source string;certified bool;targets int}{
  {"captured-parent-map-stays-held",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func()int{m[1]++;return m[1]}();println(x,(<-out).(uint16))}
`,false,0},
  {"retained-capture-free-callable-stays-held",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);apply:=func(v map[int]int)int{return v[1]};println(apply(m),(<-out).(uint16))}
`,false,0},
  {"actual-worker-closure-target-cannot-use-common-scalar-abi",`package main
func worker(out chan any){out<-uint16(func(v int)int{return v+1}(2))}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func(v map[int]int)int{return v[1]}(m);println(x,(<-out).(uint16))}
`,true,2},
  {"nested-literal-owner-stays-held",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func(v map[int]int)int{return func(w map[int]int)int{return w[1]}(v)}(m);println(x,(<-out).(uint16))}
`,false,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.certified{t.Fatal("actual capture-free source certificate scope differs",ok)}
  if ok{
   if got==nil||len(got.targets)!=row.targets||len(got.edges)!=2*row.targets{t.Fatal("actual worker ordinary target certificate roster missing")}
  }else if got!=nil{t.Fatal("unproved closure returned partial authority")}
  if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("unsupported or worker closure gained ordinary region authority")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("unsupported or worker closure gained mixed ordinary carrier")}
 })}
}
