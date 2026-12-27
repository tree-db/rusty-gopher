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
 rows:=[]struct{name,source string;certified bool;targets int;ordinary bool}{
  // The original exact private parent map now has a complete lexical
  // cell proof, rather than the previous conservative refusal.
  {"captured-private-parent-map",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func()int{m[1]++;return m[1]}();println(x,(<-out).(uint16))}
`,true,1,true},
  {"retained-captured-callable-stays-held",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);apply:=func()int{m[1]++;return m[1]};println(apply(),(<-out).(uint16))}
`,false,0,false},
  {"retained-capture-free-whole-local-now-certified",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);apply:=func(v map[int]int)int{return v[1]};println(apply(m),(<-out).(uint16))}
`,true,1,true},
  {"actual-worker-closure-target-cannot-use-common-scalar-abi",`package main
func worker(out chan any){out<-uint16(func(v int)int{return v+1}(2))}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func(v map[int]int)int{return v[1]}(m);println(x,(<-out).(uint16))}
`,true,2,false},
  {"nested-literal-owner-stays-held",`package main
func worker(out chan any){out<-uint16(6)}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);x:=func(v map[int]int)int{return func(w map[int]int)int{return w[1]}(v)}(m);println(x,(<-out).(uint16))}
`,false,0,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.certified{t.Fatal("actual immediate literal source certificate scope differs",ok)}
  if ok{
   if got==nil||len(got.targets)!=row.targets||len(got.edges)!=2*row.targets{t.Fatal("actual worker ordinary target certificate roster missing")}
  }else if got!=nil{t.Fatal("unproved closure returned partial authority")}
  r:=prepareTypedIRParentRegion(p,q,true)
  if (r!=nil)!=row.ordinary{t.Fatal("actual ordinary closure region scope differs",row.name)}
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if row.ordinary{
   entry:=p.Function(p.Entry)
   if row.name=="retained-capture-free-whole-local-now-certified"{
    if e!=nil||plan==nil||plan.region==nil||entry==nil||len(entry.CapturedCells)!=0||len(got.retained)!=1{
     t.Fatal("original exact retained capture-free local did not gain separately checked ordinary custody",e)
    }
    for target,receipt:=range got.retained{
     if receipt==nil||receipt.owner!=entry||receipt.target!=target||receipt.slot==0||len(receipt.loads)!=1||len(receipt.calls)!=1||
        p.Symbols[receipt.slot].Object==nil||p.Symbols[receipt.slot].Object.Name()!="apply"||
        !r.slot(entry,receipt.slot)||!plan.region.slot(entry,receipt.slot)||!r.owns(target)||!plan.region.owns(target)||
        len(target.Captures)+len(target.CapturedCells)!=0{
      t.Fatal("original exact retained callable source slot/target ownership missing")
     }
    }
   }else if e!=nil||plan==nil||plan.region==nil||entry==nil||len(entry.CapturedCells)!=1||
      !r.slot(entry,entry.CapturedCells[0])||!plan.region.slot(entry,entry.CapturedCells[0]){
    t.Fatal("original exact private captured map did not retain ordinary cell custody",e)
   }
  }else if plan!=nil&&plan.region!=nil{t.Fatal("unsupported or worker closure gained mixed ordinary carrier")}
 })}
}


// The existing exact value-origin receipt remains necessary but is
// not a complete physical event census. A result-discarded direct
// helper can be duplicated without changing the sampled argument
// producer. The same checked event-window proof used by explicit
// method arguments must reject this actual extra invocation.
func TestTypedIRCaptureFreeImmediateClosureArgumentEventCustody(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
var audit=map[int]int{1:3}
func next()int{audit[1]++;return audit[1]}
func worker(out chan any){out<-uint16(6)}
func main(){
 rows:=map[int]int{1:2}
 out:=make(chan any,1);go worker(out)
 result:=func(m map[int]int,n int)int{
  m[1]+=n
  return m[1]
 }(rows,next())
 println(result,rows[1],audit[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual complete source and physical entry index missing")};return x
 }
 ix:=newIndex()
 effects,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||effects==nil||len(effects.edges)!=2||len(effects.invocations)!=1||len(effects.targets)!=1{
  t.Fatal("actual capture-free original closure argument receipt missing")
 }
 var call IRInstr
 var ctorAt,callAt typedIRStaticCallablePosition
 calls:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRCall&&op.Callee!=0{calls++;call=op;callAt=typedIRStaticCallablePosition{block.ID,j}}
 }}
 if calls!=1||len(call.Inputs)!=2||len(call.Results)!=1{t.Fatal("actual capture-free invocation argument shape differs")}
 ctor,ok:=ix.producer(call.Callee);ctorAt=ix.positions[call.Callee]
 if !ok||ctor.Op!=IRMakeClosure||len(ctor.Places)!=0||len(ctor.Inputs)!=0||!ix.dominates(ctorAt,callAt){
  t.Fatal("actual original capture-free constructor differs")
 }
 region,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||region==nil||region.region==nil||!region.emptyInterface||
    !region.region.at(entry,ctorAt.block,ctorAt.index,ctor)||!region.region.at(entry,callAt.block,callAt.index,call){
  t.Fatal("actual original closure/shared worker region receipt missing",e)
 }
 // Recover the original source and precisely re-run the pre-existing
 // origin proof independently of the new source/physical event pass.
 origin:=func(index *typedIRStaticCallableIndex)(*typedIRStaticCallableEdge,IRValueID,typedIRStaticCallablePosition,typedIRStaticCallablePosition,bool){
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,index)
  if err!=nil||edge==nil||edge.sourceCall==nil||len(edge.sourceCall.Args)!=2||edge.ref.Signature.Params().Len()!=2{
   return nil,0,typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},false
  }
  formation:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}
  invocation:=typedIRStaticCallablePosition{edge.callBlock,edge.callIndex}
  previous:=formation
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
  for k,arg:=range edge.sourceCall.Args{
   proof.after=previous;proof.operandBlock=formation.block
   root,ok:=proof.assignedValue(arg,p.SpanNode(edge.sourceCall),call.Inputs[k],edge.ref.Signature.Params().At(k).Type(),invocation,0,true)
   if !ok||!index.dominates(previous,index.positions[root]){return nil,0,typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},false}
   if k==1{return edge,root,previous,invocation,true}
   previous=index.positions[root]
  }
  return nil,0,typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},false
 }
 edge,root,prior,invoke,ok:=origin(ix)
 if !ok||edge==nil||root!=call.Inputs[1]||invoke!=callAt{t.Fatal("actual original explicit argument root differs")}
 arg,ok:=ast.Unparen(edge.sourceCall.Args[1]).(*ast.CallExpr)
 if !ok{t.Fatal("actual direct helper argument source missing")}
 id,ok:=ast.Unparen(arg.Fun).(*ast.Ident)
 helper,yes:=ix.producer(root);helperAt:=ix.positions[root]
 target,known:=typedIRRegionDirectTarget(b,entry,helper)
 if !ok||!yes||!known||target==nil||target.Decl==nil||target.Decl.Name.Name!="next"||
    ix.base.source.Info.Uses[id]!=p.Symbols[target.Symbol].Object||helper.Op!=IRCall||len(helper.Inputs)!=0||
    len(helper.Results)!=1||helper.Results[0]!=root||helper.Span!=p.SpanNode(arg)||
    prior.block!=helperAt.block||!ix.dominates(prior,helperAt)||!ix.dominates(helperAt,invoke){
  t.Fatal("actual original checked direct helper producer differs")
 }
 if !typedIRExplicitSameBlockArgumentEvents(ix,arg,root,prior,invoke)||
    len(ix.explicitArgumentEventOccurrences()[p.SpanNode(arg)])!=1{
  t.Fatal("actual original exact argument event window missing")
 }
 // Insert the duplicate before the actual sampled helper, after the
 // preceding original argument, so the new row is physically inside
 // this argument's evaluation window (not a trailing-order failure).
 duplicate:=helper;duplicate.Results=nil
 if duplicateTarget,ok:=typedIRRegionDirectTarget(b,entry,duplicate);!ok||duplicateTarget!=target{
  t.Fatal("extra resultless call lacks the same actual checked direct target")
 }
 block:=&entry.Blocks[helperAt.block]
 original:=block.Instrs
 modified:=append([]IRInstr(nil),original[:helperAt.index]...)
 modified=append(modified,duplicate)
 modified=append(modified,original[helperAt.index:]...)
 block.Instrs=modified
 restore:=func(){block.Instrs=original}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra discarded helper must remain verifier-valid typed IR",e)}
 mutant:=newIndex()
 mutantEdge,mutantRoot,mutantPrior,mutantInvocation,ok:=origin(mutant)
 if !ok||mutantEdge==nil||mutantRoot!=root||
    !mutant.dominates(mutantPrior,mutant.positions[mutantRoot]){
  restore();t.Fatal("prior exact argument origin must still authenticate the original sampled helper")
 }
 mutantArg:=mutantEdge.sourceCall.Args[1]
 backward:=&typedIRExplicitArgumentFootprint{index:mutant,source:p.SpanNode(mutantArg),after:mutantPrior,end:mutant.positions[mutantRoot],
  seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{}}
 if !backward.value(mutantRoot,mutantInvocation,0)||len(backward.events)!=1||
    len(mutant.explicitArgumentEventOccurrences()[p.SpanNode(arg)])!=2{
  restore();t.Fatal("actual physical duplicate must remain outside the original producer footprint")
 }
 if backward.orderedEffects(mutantArg)||typedIRExplicitSameBlockArgumentEvents(mutant,mutantArg,mutantRoot,mutantPrior,mutantInvocation){
  restore();t.Fatal("capture-free argument receipt accepted duplicate physical effect")
 }
 bad,admitted:=prepareTypedIRRegionImmediateClosures(b)
 restore()
 if admitted||bad!=nil{t.Fatal("extra resultless helper gained actual capture-free closure region authority")}
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("original capture-free source IR was not restored",e)}
 if clean,ok:=prepareTypedIRRegionImmediateClosures(b);!ok||clean==nil||len(clean.edges)!=2{
  t.Fatal("actual original capture-free receipt was not restored")
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}


// Source event order is only one part of the physical receipt. The
// original exact argument value may have no runtime call events at
// all, while an unused unrelated instruction can still be emitted.
// Exercise both physical windows with fresh SSA rows, without
// executing the altered program or assuming any particular trap.
func TestTypedIRCaptureFreeCompleteArgumentPhysicalCustody(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
var audit=map[int]int{1:3}
func worker(out chan any){out<-uint16(6)}
func main(){
 n,d:=7,3
 out:=make(chan any,1);go worker(out)
 result:=func(values [2]int)int{
  audit[1]+=values[0]+values[1]
  return audit[1]
 }([2]int{n,d})
 println(result,audit[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual original checked frame missing")};return ix
 }
 index:=newIndex()
 var call IRInstr;calls:=0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&op.Callee!=0{calls++;call=op}
 }}
 if calls!=1||len(call.Inputs)!=1||len(call.Results)!=1{t.Fatal("actual literal invocation differs")}
 effects,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||effects==nil||len(effects.edges)!=2||len(effects.targets)!=1{
  t.Fatal("actual original capture-free receipt missing")
 }
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual original ordinary closure/worker split missing",e)}
 // Recompute the pre-existing exact source argument origin alone,
 // before the completed physical window and final conversion fence.
 origin:=func(index *typedIRStaticCallableIndex)(*typedIRStaticCallableEdge,IRValueID,typedIRStaticCallablePosition,typedIRStaticCallablePosition,bool){
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,index)
  if err!=nil||edge==nil||edge.sourceCall==nil||len(edge.sourceCall.Args)!=1||edge.ref.Signature==nil||
     edge.ref.Signature.Params().Len()!=1{return nil,0,typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},false}
  formation:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}
  invocation:=typedIRStaticCallablePosition{edge.callBlock,edge.callIndex}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:formation,operandBlock:formation.block}
  root,ok:=proof.assignedValue(edge.sourceCall.Args[0],p.SpanNode(edge.sourceCall),call.Inputs[0],
   edge.ref.Signature.Params().At(0).Type(),invocation,0,true)
  if !ok||root!=call.Inputs[0]||!index.dominates(formation,index.positions[root]){
   return nil,0,typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},false
  }
  return edge,root,formation,invocation,true
 }
 edge,root,formation,invocation,ok:=origin(index)
 if !ok||edge==nil{t.Fatal("actual original composite argument origin missing")}
 arg,ok:=ast.Unparen(edge.sourceCall.Args[0]).(*ast.CompositeLit)
 composite,yes:=index.producer(root);rootAt:=index.positions[root]
 if !ok||!yes||composite.Op!=IRComposite||len(composite.Inputs)!=2||len(arg.Elts)!=2||
    len(composite.Results)!=1||composite.Results[0]!=root||rootAt.block!=invocation.block||
    invocation.index!=rootAt.index+1||!index.dominates(formation,rootAt){
  t.Fatal("actual complete original operand/straight tail shape differs")
 }
 scalarType:=entry.Values[composite.Inputs[0]].Type
 for k,name:=range []string{"n","d"}{
  id,ok:=ast.Unparen(arg.Elts[k]).(*ast.Ident)
  operand,yes:=index.producer(composite.Inputs[k]);at:=index.positions[composite.Inputs[k]]
  if !ok||!yes||id.Name!=name||operand.Op!=IRLoad||len(operand.Places)!=1||
     entry.Places[operand.Places[0]].Symbol==0||
     p.Symbols[entry.Places[operand.Places[0]].Symbol].Object!=index.base.source.Info.Uses[id]||
     entry.Values[composite.Inputs[k]].Type!=scalarType||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,scalarType),types.Typ[types.Int])||
     !index.dominates(formation,at)||!index.dominates(at,rootAt){
   t.Fatal("actual original distinct checked integer scalar operand differs",name)
  }
 }
 if !index.dominates(index.positions[composite.Inputs[0]],index.positions[composite.Inputs[1]]){
  t.Fatal("actual original scalar operand order differs")
 }
 freshFootprint:=func(ix *typedIRStaticCallableIndex,source ast.Expr,id IRValueID,after,invoke typedIRStaticCallablePosition)(*typedIRExplicitArgumentFootprint,bool){
  x:=&typedIRExplicitArgumentFootprint{index:ix,source:p.SpanNode(source),after:after,end:ix.positions[id],
   seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{}}
  return x,x.value(id,invoke,0)
 }
 footprint,ok:=freshFootprint(index,arg,root,formation,invocation)
 if !ok||len(footprint.events)!=0||len(footprint.physicalProducers)!=3||
    !footprint.orderedEffects(arg)||!typedIRExplicitSameBlockArgumentTail(index,rootAt,invocation,nil){
  t.Fatal("actual original three physical producer occurrences and zero source events must pass")
 }
 inject:=func(at typedIRStaticCallablePosition)(IRValueID,func()){
  block:=&entry.Blocks[at.block];original:=block.Instrs;values:=entry.Values
  extra:=entry.NewValue(scalarType,p.SpanNode(arg))
  division:=IRInstr{Op:IRBinary,Token:token.QUO,Type:scalarType,
   Inputs:append([]IRValueID(nil),composite.Inputs...),Results:[]IRValueID{extra},Span:p.SpanNode(arg)}
  changed:=append([]IRInstr(nil),original[:at.index]...)
  changed=append(changed,division);changed=append(changed,original[at.index:]...)
  block.Instrs=changed
  return extra,func(){block.Instrs=original;entry.Values=values}
 }
 restoreCheck:=func(){
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original source IR not restored",e)}
  if clean,ok:=prepareTypedIRRegionImmediateClosures(b);!ok||clean==nil||len(clean.edges)!=2{
   t.Fatal("actual original literal receipt not restored")
  }
 }

 // First put an otherwise type-correct unused instruction inside
 // the original operand evaluation, immediately before its root.
 // Every original argument dependency and source event is unchanged.
 extra,restore:=inject(rootAt)
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra interior binary must remain verifier-valid typed IR",e)}
 mutant:=newIndex()
 mutantEdge,mutantRoot,prior,invoke,ok:=origin(mutant)
 if !ok||mutantEdge==nil||mutantRoot!=root{restore();t.Fatal("original exact source argument origin must remain valid")}
 x,ok:=freshFootprint(mutant,mutantEdge.sourceCall.Args[0],mutantRoot,prior,invoke)
 inserted,yes:=mutant.producer(extra);insertedAt:=mutant.positions[extra]
 if !ok||!yes||inserted.Op!=IRBinary||inserted.Token!=token.QUO||len(x.events)!=0||
    len(x.physicalProducers)!=3||x.physicalProducers[insertedAt]||
    !mutant.dominates(prior,insertedAt)||!mutant.dominates(insertedAt,mutant.positions[root]){
  restore();t.Fatal("unused interior instruction must be valid but outside the completed source producer closure")
 }
 if x.orderedEffects(mutantEdge.sourceCall.Args[0]){
  restore();t.Fatal("complete original argument physical window accepted the unaccounted instruction")
 }
 bad,admitted:=prepareTypedIRRegionImmediateClosures(b)
 restore()
 if admitted||bad!=nil{t.Fatal("unaccounted interior instruction gained actual capture-free ordinary authority")}
 restoreCheck()

 // The same otherwise valid unused instruction after the original
 // root leaves the complete argument window intact. The exact
 // conversion-only tail, not the argument proof, must refuse it.
 extra,restore=inject(typedIRStaticCallablePosition{rootAt.block,rootAt.index+1})
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra tail binary must remain verifier-valid typed IR",e)}
 mutant=newIndex()
 mutantEdge,mutantRoot,prior,invoke,ok=origin(mutant)
 if !ok||mutantEdge==nil||mutantRoot!=root{restore();t.Fatal("original argument proof must still pass before the altered tail")}
 x,ok=freshFootprint(mutant,mutantEdge.sourceCall.Args[0],mutantRoot,prior,invoke)
 inserted,yes=mutant.producer(extra);insertedAt=mutant.positions[extra]
 if !ok||!yes||inserted.Op!=IRBinary||inserted.Token!=token.QUO||!x.orderedEffects(mutantEdge.sourceCall.Args[0])||
    x.physicalProducers[insertedAt]||!mutant.dominates(mutant.positions[root],insertedAt)||!mutant.dominates(insertedAt,invoke){
  restore();t.Fatal("complete original argument window must remain valid despite the extra tail instruction")
 }
 if typedIRExplicitSameBlockArgumentTail(mutant,mutant.positions[root],invoke,nil){
  restore();t.Fatal("exact original argument-to-call tail accepted an unaccounted binary")
 }
 bad,admitted=prepareTypedIRRegionImmediateClosures(b)
 restore()
 if admitted||bad!=nil{t.Fatal("unaccounted tail instruction gained actual capture-free ordinary authority")}
 restoreCheck()
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
