package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "testing"
)

// Isolated source-only measurement of the next lexical capture
// boundary. The actual common closure receipt knows the parent's
// ordered captured Places and target body, but the current
// capture-free parent-region receipt intentionally does not grant
// this environment. Do not merge this as a permanent refusal test.
func TestTypedIRMeasuredImmediateParentCaptureBoundary(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func worker(out chan any){out<-uint16(6)}
func main(){
 count:=3
 ledger:=map[int]int{1:5}
 out:=make(chan any,1);go worker(out)
 result:=func(delta int)int{
  count+=delta
  ledger[1]+=count
  return ledger[1]
 }(4)
 println(result,count,ledger[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if entry==nil||ix==nil||entry.Closure!=0||len(entry.Captures)!=0||len(entry.CapturedCells)!=2||
    !typedIRWorkerLocalCells(b,entry){t.Fatal("actual complete lexical parent cell census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{
  if slots[obj.Name()]!=0{t.Fatal("duplicate actual local source object")};slots[obj.Name()]=id
 }}
 for _,name:=range []string{"count","ledger","out","result"}{if slots[name]==0{t.Fatal("actual caller slot missing",name)}}
 var ctor,call IRInstr
 var formation,invocation typedIRStaticCallablePosition
 closures,calls,spawns:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch{
  case op.Op==IRMakeClosure:closures++;ctor,formation=op,at
  case op.Op==IRCall&&op.Callee!=0:calls++;call,invocation=op,at
  case op.Op==IRGo:
   spawns++;worker:=p.Function(op.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||worker.Closure!=0||
      len(worker.Captures)+len(worker.CapturedCells)!=0||len(op.Inputs)!=1{t.Fatal("actual independent worker target differs")}
   input,ok:=ix.producer(op.Inputs[0])
   if !ok||input.Op!=IRLoad||len(input.Places)!=1||entry.Places[input.Places[0]].Symbol!=slots["out"]{t.Fatal("actual worker storage root differs")}
   for _,pl:=range worker.Places[1:]{if pl.Symbol==slots["count"]||pl.Symbol==slots["ledger"]{t.Fatal("actual worker touches captured parent slot")}}
  }
 }}
 if closures!=1||calls!=1||spawns!=1||ctor.Closure==0||len(ctor.Inputs)!=0||len(ctor.Places)!=2||
    len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||len(call.Inputs)!=1||len(call.Results)!=1||
    !ix.dominates(formation,invocation)||formation.block!=invocation.block{
  t.Fatal("actual sole direct lexical closure formation/invocation differs")
 }
 use:=ix.base.uses[call.Callee]
 if use.forbidden||use.calls!=1||use.block!=invocation.block||use.index!=invocation.index{t.Fatal("actual sole immediate callable use differs")}
 target,sig,err:=typedIRWorkerLocalClosure(b,entry,ctor)
 receipt,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||e!=nil||target==nil||sig==nil||receipt==nil||receipt.target!=target||receipt.caller!=entry||
    receipt.ref.Kind!=typedIRClosureValue||receipt.ref.Closure!=ctor.Closure||
    !types.Identical(sig,receipt.ref.Signature)||!typedIRStaticCallableFamilyBody(b,target)||
    !typedIRWorkerLocalCells(b,target)||len(target.Captures)!=2||len(target.CapturedCells)!=0{
  t.Fatal("actual generic closed literal/capture/target proof missing",err,e)
 }
 literal,ok:=ast.Unparen(receipt.sourceCall.Fun).(*ast.FuncLit)
 closure:=b.Graph.Closure(ctor.Closure)
 if !ok||closure==nil||closure.Literal!=literal||closure.Range!=nil||closure.Parent!=entry.Closure||
    closure.Instance!=entry.Instance||closure.Package!=ix.base.source||target.Body!=literal.Body||
    len(closure.Captures)!=2||sig.Params().Len()!=1||sig.Results().Len()!=1||
    !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){
  t.Fatal("actual original lexical descriptor or explicit data ABI differs")
 }
 captured:=map[IRSymbolID]bool{}
 for k,capture:=range closure.Captures{
  if capture.Var==nil||capture.Owner!=entry.Decl||!capture.SharedCell{t.Fatal("actual lexical by-cell capture owner differs")}
  slot:=slots[capture.Var.Name()]
  pl:=entry.Places[ctor.Places[k]]
  if slot==0||captured[slot]||target.Captures[k]!=slot||b.locals[entry.Instance][capture.Var]!=slot||
     p.Symbols[slot].Object!=capture.Var||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pl.Type),capture.Type){
   t.Fatal("actual ordered captured Place or target cell identity differs")
  }
  captured[slot]=true
 }
 if !captured[slots["count"]]||!captured[slots["ledger"]]{t.Fatal("actual two intended caller roots not captured")}
 for _,slot:=range entry.CapturedCells{if !captured[slot]{t.Fatal("actual lexical owner cell outside closure capture roster")}}
 scalar:=slots["count"];ledger:=slots["ledger"]
 if !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[scalar].Type),types.Typ[types.Int]){t.Fatal("actual captured scalar type differs")}
 ledgerType:=typedIRMethodSiteType(p,p.Symbols[ledger].Type)
 if ledgerType==nil{t.Fatal("actual captured map type missing")}
 mapType,ok:=types.Unalias(ledgerType).Underlying().(*types.Map)
 if !ok||!types.Identical(mapType.Key(),types.Typ[types.Int])||!types.Identical(mapType.Elem(),types.Typ[types.Int]){t.Fatal("actual captured map data type differs")}
 argument,ok:=ix.producer(call.Inputs[0])
 if !ok||argument.Op!=IRConst||argument.Constant==nil{t.Fatal("actual explicit operand is not a checked constant")}
 n,known:=constant.Int64Val(argument.Constant)
 if !known||n!=4||!ix.dominates(formation,ix.positions[call.Inputs[0]])||
    !ix.dominates(ix.positions[call.Inputs[0]],invocation){t.Fatal("actual sole explicit closure operand differs")}

 defs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,id:=range op.Results{
  if _,seen:=defs[id];seen{t.Fatal("duplicate actual capture-body producer")};defs[id]=op
 }}}
 produce:=func(id IRValueID)(IRInstr,bool){op,ok:=defs[id];return op,ok}
 indexed:=func(f *IRFunction,id IRPlaceID,producer func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual indexed place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed carrier missing")}
  base,ok:=producer(pl.Base);key,yes:=producer(pl.Index)
  if !ok||!yes||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual map source base/key differs")}
  n,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual map key identity missing")}
  return f.Places[base.Places[0]].Symbol,n
 }
 countWrites,mapWrites,returns:=0,0,0
 for _,block:=range target.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op!=IRStore||len(op.Places)!=1{continue}
   pl:=target.Places[op.Places[0]]
   if pl.Kind==IRPlaceSymbol&&pl.Symbol==scalar{countWrites++}
   if pl.Kind==IRPlaceIndex{
    slot,key:=indexed(target,op.Places[0],produce)
    if slot!=ledger||key!=1{t.Fatal("actual closure map mutation differs")}
    mapWrites++
   }
  }
  if block.Term.Kind==IRReturn{
   returns++
   if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual closure returned capture value missing")}
   value,ok:=produce(block.Term.Inputs[0])
   if !ok||len(value.Places)!=1||value.Op!=IRMapLookup&&value.Op!=IRLoad{t.Fatal("actual captured-map return missing")}
   slot,key:=indexed(target,value.Places[0],produce)
   if slot!=ledger||key!=1{t.Fatal("actual return used different captured map storage")}
  }
 }
 if countWrites!=1||mapWrites!=1||returns!=1{t.Fatal("actual closure scalar/map write/return census differs")}
 resultStores,prints:=0,0
 var resultAt typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==call.Results[0]&&len(op.Places)==1{
   if entry.Places[op.Places[0]].Symbol!=slots["result"]||!ix.dominates(invocation,at){t.Fatal("actual caller return observation slot differs")}
   resultStores++;resultAt=at
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++
   if len(op.Inputs)!=4||!ix.dominates(resultAt,at){t.Fatal("actual independent post-invocation observations missing")}
   for k,slot:=range []IRSymbolID{slots["result"],scalar}{
    v,ok:=ix.producer(op.Inputs[k])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||entry.Places[v.Places[0]].Symbol!=slot||
       !ix.dominates(invocation,ix.positions[op.Inputs[k]]){t.Fatal("actual caller scalar/result observation differs")}
   }
   v,ok:=ix.producer(op.Inputs[2])
   if !ok||len(v.Places)!=1||v.Op!=IRLoad&&v.Op!=IRMapLookup||!ix.dominates(invocation,ix.positions[op.Inputs[2]]){t.Fatal("actual caller map observation differs")}
   slot,key:=indexed(entry,v.Places[0],ix.producer)
   if slot!=ledger||key!=1{t.Fatal("actual caller did not observe captured map root after call")}
   workerValue,ok:=ix.producer(op.Inputs[3])
   if !ok||workerValue.Op!=IRTypeAssert||len(workerValue.Inputs)!=1{t.Fatal("actual independent worker result assertion missing")}
   receive,ok:=ix.producer(workerValue.Inputs[0])
   if !ok||receive.Op!=IRChanRecv||len(receive.Inputs)!=1{t.Fatal("actual worker communication observation missing")}
   channel,ok:=ix.producer(receive.Inputs[0])
   if !ok||channel.Op!=IRLoad||len(channel.Places)!=1||entry.Places[channel.Places[0]].Symbol!=slots["out"]{
    t.Fatal("actual independent receive root differs from worker launch")
   }
  }
 }}
 if resultStores!=1||prints!=1{t.Fatal("actual complete caller observations differ")}

 // The common checked closure/target/capture receipts above completed.
 // The current capture-free specialization separately declines this
 // actual nonempty lexical environment; downstream refusal is observed
 // without claiming its broad diagnostic uniquely identifies a cause.
 if effects,ok:=prepareTypedIRRegionImmediateClosures(b);ok||effects!=nil{
  t.Fatal("current capture-free region receipt unexpectedly admitted two captured cells")
 }
 if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("current mixed parent region unexpectedly admitted actual capturing closure")}
 plan,_:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil&&plan.region!=nil{t.Fatal("current source unexpectedly obtained private captured closure region")}
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("current unsupported captured ordinary command unexpectedly emitted")}
}
