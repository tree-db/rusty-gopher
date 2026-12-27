package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Isolated source-only boundary measurement, not a permanent expected
// refusal test. Explicit startup declarations and direct helper callers
// already have exact checked static literal receipts; the independent
// startup no-worker fence does not yet consume those receipts.
func TestTypedIRMeasuredStartupImmediateLiteralBoundary(t *testing.T){
 cases:=[]struct{name,source,owner string;operator token.Token;argument int64}{
  {"explicit-init-literal",`package main
var rows=map[int]int{1:2}
var report int
func init(){report=func(m map[int]int,delta int)int{m[1]+=delta;return m[1]}(rows,3)}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);println(rows[1],report,(<-out).(uint16))}
`,"init",token.ADD,3},
  {"direct-startup-helper-literal",`package main
var rows=map[int]int{1:2}
var report int
func setup(){report=func(m map[int]int,factor int)int{m[1]*=factor;return m[1]}(rows,4)}
func init(){setup()}
func worker(out chan any){out<-uint16(7)}
func main(){out:=make(chan any,1);go worker(out);println(rows[1],report,(<-out).(uint16))}
`,"setup",token.MUL,4},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  if len(p.Packages)!=2{t.Fatal("actual selected package missing")}
  pkg:=&p.Packages[1];src:=p.SourcePackage(pkg.ID)
  if src==nil||src.Info==nil||len(pkg.InitOrder)!=len(src.Info.InitOrder)||len(pkg.InitOrder)!=1||
     pkg.InitFunction==0||len(pkg.InitFuncs)!=1{
   t.Fatal("actual checked package startup roots missing")
  }
  synthetic:=p.Function(pkg.InitFunction);explicit:=p.Function(pkg.InitFuncs[0])
  if synthetic==nil||!synthetic.InitOwner||explicit==nil||explicit.InitOwner||explicit.Decl==nil||explicit.Decl.Name.Name!="init"||
     explicit.Closure!=0||explicit.Receiver!=0||explicit.Body!=explicit.Decl.Body{
   t.Fatal("actual synthetic and distinct explicit initializer roots differ")
  }
  origin:=b.Graph.Instance(explicit.Instance)
  if origin==nil||origin.InitOwner||origin.Decl!=explicit.Decl||origin.Origin!=src.Info.Defs[explicit.Decl.Name]||
     b.functions[explicit.Instance]!=explicit.Symbol{t.Fatal("actual checked explicit init object/graph identity differs")}
  var rows,report IRSymbolID
  for _,sy:=range p.Symbols[1:]{if obj,ok:=sy.Object.(*types.Var);ok&&sy.Global{
   switch obj.Name(){case "rows":if rows!=0{t.Fatal("duplicate rows")};rows=sy.ID
   case "report":if report!=0{t.Fatal("duplicate report")};report=sy.ID}
  }}
  if rows==0||report==0||pkg.InitOrder[0]!=src.Info.InitOrder[0]||len(pkg.InitOrder[0].Lhs)!=1||
     pkg.InitOrder[0].Lhs[0]!=p.Symbols[rows].Object{t.Fatal("actual startup map destination/global report differs")}
  owner:=explicit
  if row.owner=="setup"{
   edges:=0
   for _,block:=range explicit.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op!=IRCall{continue}
    if i.Callee!=0||i.Symbol==0||len(i.Inputs)+len(i.Results)!=0{t.Fatal("unexpected explicit startup call shape")}
    target,ok:=typedIRRegionDirectTarget(b,explicit,i)
    if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="setup"||target.InitOwner||target.Closure!=0{
     t.Fatal("actual checked direct setup callee missing")
    }
    edges++;owner=target
   }}
   if edges!=1||owner==explicit{t.Fatal("actual sole direct startup helper edge missing")}
  }
  if owner.Decl==nil||owner.Decl.Name.Name!=row.owner||owner.InitOwner||owner.Closure!=0||owner.Receiver!=0||
     len(owner.Captures)+len(owner.CapturedCells)!=0{t.Fatal("actual declared startup literal source owner differs")}
  index:=newTypedIRStaticCallableIndex(b,owner,newTypedIRRecursiveMethodFileIndex(p))
  if index==nil{t.Fatal("actual declared startup frame static source index missing")}
  var ctor,call IRInstr;var ctorAt,callAt typedIRStaticCallablePosition;ctors,calls:=0,0
  for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if i.Op==IRMakeClosure{ctors++;ctor,ctorAt=i,at}
   if i.Op==IRCall&&i.Callee!=0{calls++;call,callAt=i,at}
  }}
  if ctors!=1||calls!=1||len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||
     len(call.Inputs)!=2||len(call.Results)!=1||ctorAt.block!=callAt.block||!index.dominates(ctorAt,callAt){
   t.Fatal("actual capture-free materialized startup literal formation and sole invocation differ")
  }
  use:=index.base.uses[call.Callee]
  if use.forbidden||use.calls!=1||use.block!=callAt.block||use.index!=callAt.index{t.Fatal("actual sole direct literal use differs")}
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,owner,call,index)
  if err!=nil||edge==nil||edge.target==nil||edge.ref.Kind!=typedIRClosureValue||
     edge.caller!=owner||edge.sourceCall==nil||!typedIRStaticCallableFamilyBody(b,edge.target)||
     edge.constructorBlock!=ctorAt.block||edge.constructorIndex!=ctorAt.index||edge.callBlock!=callAt.block||edge.callIndex!=callAt.index{
   t.Fatal("actual existing exact startup static literal receipt differs",err)
  }
  target:=edge.target;literal,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);graph:=b.Graph.Closure(ctor.Closure)
  if !ok||graph==nil||graph.Literal!=literal||graph.Instance!=owner.Instance||graph.Package!=src||
     graph.Parent!=0||len(graph.Captures)!=0||target.Body!=literal.Body||target.Closure!=ctor.Closure||
     len(target.Captures)+len(target.CapturedCells)!=0||len(target.Params)!=2||len(target.Results)!=1{
   t.Fatal("actual original startup lexical graph/declared ABI differs")
  }
  proof,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||proof==nil||len(proof.edges)!=2||len(proof.invocations)!=1||len(proof.targets)!=1||
     proof.edges[typedIRParentRegionSite{owner,ctorAt.block,ctorAt.index}]!=target||
     proof.invocations[typedIRParentRegionSite{owner,callAt.block,callAt.index}]!=target{
   t.Fatal("existing capture-free materialized literal source certificate did not independently complete")
  }
  arg,ok:=ast.Unparen(edge.sourceCall.Args[0]).(*ast.Ident)
  argLoad,loadOK:=index.producer(call.Inputs[0]);delta,deltaOK:=index.producer(call.Inputs[1])
  if !ok||!loadOK||src.Info.Uses[arg]!=p.Symbols[rows].Object||argLoad.Op!=IRLoad||len(argLoad.Places)!=1||
     owner.Places[argLoad.Places[0]].Symbol!=rows||!deltaOK||delta.Op!=IRConst||delta.Constant==nil||
     !index.dominates(ctorAt,index.positions[call.Inputs[0]])||
     !index.dominates(index.positions[call.Inputs[0]],index.positions[call.Inputs[1]])||
     !index.dominates(index.positions[call.Inputs[1]],callAt){
   t.Fatal("actual startup map/constant operand source identities/order differ")
  }
  value,ok:=constant.Int64Val(delta.Constant);if !ok||value!=row.argument{t.Fatal("actual checked original explicit scalar operand differs")}
  defs:=map[IRValueID]IRInstr{}
  for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{defs[v]=i}}}
  indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
   if id==0||int(id)>=len(f.Places){t.Fatal("actual map index place missing")}
   pl:=f.Places[id]
   if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual map indexed carrier missing")}
   base,ok:=produce(pl.Base);key,ky:=produce(pl.Index)
   if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual map base/key producers differ")}
   n,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual map index differs")}
   return f.Places[base.Places[0]].Symbol,n
  }
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  for _,block:=range target.Blocks[1:]{
   for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    root,key:=indexed(target,i.Places[0],produce)
    if root!=target.Params[0]||key!=1||len(i.Inputs)!=1{t.Fatal("actual original startup map write differs")}
    rhs,ok:=produce(i.Inputs[0]);if !ok||rhs.Op!=IRBinary||rhs.Token!=row.operator||len(rhs.Inputs)!=2{t.Fatal("actual original map mutation arithmetic differs")}
    old,ok:=produce(rhs.Inputs[0]);n,ny:=produce(rhs.Inputs[1])
    if !ok||!ny||len(old.Places)!=1||old.Op!=IRLoad&&old.Op!=IRMapLookup||n.Op!=IRLoad||len(n.Places)!=1||
       target.Places[n.Places[0]].Symbol!=target.Params[1]{t.Fatal("actual original map update operands differ")}
    slot,k:=indexed(target,old.Places[0],produce)
    if slot!=target.Params[0]||k!=1{t.Fatal("actual update loaded different map root")}
    writes++
   }}
   if block.Term.Kind==IRReturn{
    returns++
    if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual target return differs")}
    load,ok:=produce(block.Term.Inputs[0]);if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual returned startup map value missing")}
    slot,k:=indexed(target,load.Places[0],produce)
    if slot!=target.Params[0]||k!=1{t.Fatal("actual target returned different map root")}
   }
  }
  stores:=0;var stored typedIRStaticCallablePosition
  for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&len(i.Inputs)==1&&i.Inputs[0]==call.Results[0]&&len(i.Places)==1{
    if owner.Places[i.Places[0]].Symbol!=report||!index.dominates(callAt,typedIRStaticCallablePosition{block.ID,j}){t.Fatal("actual materialized global result store differs")}
    stores++;stored=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
  if writes!=1||returns!=1||stores!=1||stored.block==0{t.Fatal("actual startup literal effects/global result roster differs")}
  startup:=map[*IRFunction]bool{synthetic:true,explicit:true,owner:true,target:true}
  for f:=range startup{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   switch i.Op{case IRGo,IRGoClosure,IRGoIndirect,IRGoMethod,IRDefer:t.Fatal("startup source unexpectedly contained worker/opaque scheduling")}
  }}}
  entry:=p.Function(p.Entry);entryIndex:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if entry==nil||entryIndex==nil{t.Fatal("actual independent command entry missing")}
  spawns,prints:=0,0
  for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op==IRGo{
    spawns++;worker:=p.Function(i.Symbol)
    if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||startup[worker]||len(worker.Captures)+len(worker.CapturedCells)!=0{t.Fatal("actual independent worker identity differs")}
    for _,pl:=range worker.Places[1:]{if pl.Symbol==rows||pl.Symbol==report{t.Fatal("worker touched startup-owned map/report root")}}
   }
   if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
    prints++;if len(i.Inputs)!=3{t.Fatal("actual complete later observation roster differs")}
    r,ok:=entryIndex.producer(i.Inputs[0]);s,sy:=entryIndex.producer(i.Inputs[1]);recv,ry:=entryIndex.producer(i.Inputs[2])
    if !ok||!sy||!ry||len(r.Places)!=1||r.Op!=IRLoad&&r.Op!=IRMapLookup||s.Op!=IRLoad||len(s.Places)!=1||
       entry.Places[s.Places[0]].Symbol!=report||recv.Op!=IRTypeAssert||len(recv.Inputs)!=1{t.Fatal("actual parent/worker observation producer missing")}
    id,k:=indexed(entry,r.Places[0],entryIndex.producer)
    if id!=rows||k!=1{t.Fatal("actual caller did not read original startup map")}
   }
  }}
  if spawns!=1||prints!=1{t.Fatal("actual independent worker/caller observations differ")}
  // Measure the exact earlier startup traversal refusal separately from
  // the completed literal source certificate and downstream broader
  // planner/emitter refusal; no claim that the latter uniquely identifies
  // a source cause or that any startup/application was run.
  if typedIRRegionStartupNoWorkers(p){t.Fatal("current startup no-worker fence unexpectedly accepted actual indirect literal")}
  if globals,ok:=typedIRRegionGlobalRoots(p,src,b);ok||globals!=nil{t.Fatal("current startup global custody unexpectedly accepted the actual literal")}
  if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("current ordinary parent scope unexpectedly admitted startup literal")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("current shared carrier unexpectedly obtained startup literal region")}
  if err:=emitTypedIR(p,q);err==nil{t.Fatal("current unsupported startup literal command unexpectedly emitted")}
 })}
}
