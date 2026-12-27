package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Three independent physical mutations retain the actual original
// source receiver/argument producers, target and checked CFG. They
// must not gain the ordinary explicit-method effect receipt merely
// because a result or a temporary still has its original dependency.
func TestTypedIRExplicitReceiverAndCrossBlockEffectCustody(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Numbers []int
type Bag struct{ Values []int }
var trace=map[int]int{1:0}
func makeBag()Bag{trace[1]++;return Bag{Values:[]int{2,3}}}
func(b Bag) Add(n int)int{b.Values[0]+=n;return b.Values[0]}
func(b Bag) Blend(xs []int,flag bool)int{if flag{xs[0]+=b.Values[0]};return xs[0]}
func check(m map[int]int)bool{m[1]++;return true}
func worker(out chan any){out<-uint16(6)}
func main(){
 b:=Bag{Values:[]int{4,5}}
 xs:=Numbers{5,6};marks:=map[int]int{1:0}
 guard:=true;other:=false;out:=make(chan any,1);go worker(out)
 first:=Bag.Add(makeBag(),3)
 second:=Bag.Blend(b,xs,guard&&check(marks))
 println(first,second,guard,other,marks[1],trace[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual original indexed source/IR missing")};return ix
 }
 ix:=newIndex()
 type callRow struct{op IRInstr;edge *typedIRRegionExplicitMethodEdge}
 rows:=map[string]callRow{}
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRCall||op.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,op,ix)
  if !ok||edge==nil||edge.target==nil||edge.target.Decl==nil{t.Fatal("actual original explicit method edge missing")}
  name:=edge.target.Decl.Name.Name
  if rows[name].edge!=nil{t.Fatal("duplicate actual explicit method source")}
  rows[name]=callRow{op,edge}
 }}
 same,cross:=rows["Add"],rows["Blend"]
 if len(rows)!=2||same.edge==nil||cross.edge==nil||len(same.op.Inputs)!=2||len(cross.op.Inputs)!=3||
    same.edge.constructor.block!=same.edge.invocation.block||cross.edge.constructor.block==cross.edge.invocation.block{
  t.Fatal("actual same-block receiver and cross-block source control shapes differ")
 }
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual original ordinary/worker region missing",e)}
 for _,row:=range rows{if !plan.region.owns(row.edge.target)||
    !plan.region.at(entry,row.edge.invocation.block,row.edge.invocation.index,row.op){t.Fatal("actual original explicit target/site ownership missing")}}
 bounds:=func(index *typedIRStaticCallableIndex,row callRow)(typedIRStaticCallablePosition,typedIRStaticCallablePosition){
  use:=index.base.uses[row.op.Callee]
  ctor:=index.positions[row.op.Callee];invoke:=typedIRStaticCallablePosition{use.block,use.index}
  if use.calls!=1||use.forbidden||!index.instructionAt(invoke,row.op)||!index.dominates(ctor,invoke){
   t.Fatal("actual original sole constructor/call relation missing")
  }
  return ctor,invoke
 }
 reprove:=func(){
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("original physical IR was not restored",e)}
  index:=newIndex()
  for _,row:=range rows{if receipt,ok:=typedIRRegionImmediateExplicitMethod(b,entry,row.op,index);!ok||receipt==nil{
   t.Fatal("original checked explicit source receipt lost after restoration")
  }}
 }
 insert:=func(at typedIRStaticCallablePosition,op IRInstr)func(){
  block:=&entry.Blocks[at.block];original:=block.Instrs
  mutated:=append([]IRInstr(nil),original[:at.index]...)
  mutated=append(mutated,op);mutated=append(mutated,original[at.index:]...)
  block.Instrs=mutated
  return func(){block.Instrs=original}
 }

 // The receiver is already checked against its original source
 // storage/value. Duplicate only its actual computed helper, with
 // no new result and no changed source operand or physical input.
 originalReceiver:=same.op.Inputs[0]
 helper,ok:=ix.producer(originalReceiver);helperAt:=ix.positions[originalReceiver]
 target,yes:=typedIRRegionDirectTarget(b,entry,helper)
 receiverSource,sourceOK:=ast.Unparen(same.edge.source.Args[0]).(*ast.CallExpr)
 if !ok||!yes||!sourceOK||target==nil||target.Decl==nil||target.Decl.Name.Name!="makeBag"||
    helper.Op!=IRCall||len(helper.Inputs)!=0||len(helper.Results)!=1||helper.Results[0]!=originalReceiver||
    helper.Span!=p.SpanNode(receiverSource)||!ix.dominates(same.edge.constructor,helperAt)||
    !ix.dominates(helperAt,same.edge.invocation){
  t.Fatal("actual separately computed original receiver helper differs")
 }
 duplicate:=helper;duplicate.Results=nil
 if otherTarget,ok:=typedIRRegionDirectTarget(b,entry,duplicate);!ok||otherTarget!=target{
  t.Fatal("actual result-discarded duplicate does not retain the original checked target")
 }
 restore:=insert(helperAt,duplicate)
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("duplicate receiver helper must remain valid physical IR",e)}
 mutant:=newIndex();ctor,invoke:=bounds(mutant,same)
 want:=typedIRMethodSiteValueType(p,entry,originalReceiver)
 if !typedIRRegionExplicitReceiverStorage(b,entry,mutant,ix.base.source,same.edge.source.Args[0],originalReceiver,want,ctor,invoke){
  restore();t.Fatal("the original receiver source origin must remain authentic")
 }
 footprint:=&typedIRExplicitArgumentFootprint{index:mutant,source:p.SpanNode(same.edge.source.Args[0]),after:ctor,end:mutant.positions[originalReceiver],
  seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{}}
 if !footprint.value(originalReceiver,invoke,0)||len(footprint.events)!=1||
    len(mutant.explicitArgumentEventOccurrences()[p.SpanNode(receiverSource)])!=2{
  restore();t.Fatal("duplicate receiver effect must remain outside the original producer footprint")
 }
 if footprint.orderedEffects(same.edge.source.Args[0])||
    typedIRExplicitSameBlockArgumentEvents(mutant,same.edge.source.Args[0],originalReceiver,ctor,invoke){
  restore();t.Fatal("the complete checked receiver event window accepted the duplicate")
 }
 bad,admitted:=typedIRRegionImmediateExplicitMethod(b,entry,same.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("duplicate discarded receiver invocation gained ordinary authority")}
 reprove()

 // Recover actual original cross-block argument roots independently
 // of the final tail fence, using the existing checked assignment
 // and exact source storage/value-origin proof for each operand.
 origins:=func(index *typedIRStaticCallableIndex,limit int)([]IRValueID,bool){
  ctor,invoke:=bounds(index,cross)
  sig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,cross.op.Type))
  if sig==nil||sig.Params().Len()!=len(cross.op.Inputs)||limit>len(cross.op.Inputs){return nil,false}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
  previous:=ctor;roots:=[]IRValueID{}
  for k,arg:=range cross.edge.source.Args[:limit]{
   proof.after=previous
   id,ok:=proof.assignedValue(arg,p.SpanNode(cross.edge.source),cross.op.Inputs[k],sig.Params().At(k).Type(),invoke,0,true)
   if !ok||!index.dominates(previous,index.positions[id]){return nil,false}
   roots=append(roots,id);previous=index.positions[id]
  }
  return roots,true
 }
 roots,ok:=origins(ix,3)
 if !ok||len(roots)!=3||roots[1]==cross.op.Inputs[1]||roots[2]!=cross.op.Inputs[2]{
  t.Fatal("actual contextual conversion plus final short-circuit result source shapes differ")
 }
 converted,ok:=ix.producer(cross.op.Inputs[1]);final:=ix.positions[roots[2]]
 if !ok||converted.Op!=IRConvert||len(converted.Inputs)!=1||converted.Inputs[0]!=roots[1]||
    converted.Span!=cross.op.Span||!ix.dominates(final,ix.positions[cross.op.Inputs[1]])||
    !typedIRExplicitSameBlockArgumentTail(ix,final,cross.edge.invocation,[]IRValueID{cross.op.Inputs[1]}){
  t.Fatal("actual checked deferred contextual conversion tail was not preserved")
 }

 var spare IRPlaceID
 for _,pl:=range entry.Places[1:]{if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&pl.Parent==0&&pl.Base==0&&pl.Index==0{
  obj,ok:=p.Symbols[pl.Symbol].Object.(*types.Var)
  if ok&&obj.Name()=="other"&&types.Identical(typedIRMethodSiteType(p,pl.Type),types.Typ[types.Bool]){spare=pl.ID;break}
 }}
 if spare==0{t.Fatal("actual distinct original bool storage missing")}
 expr,ok:=ast.Unparen(cross.edge.source.Args[2]).(*ast.BinaryExpr)
 if !ok||expr.Op!=token.LAND{t.Fatal("actual checked short-circuit source missing")}
 type diamond struct{
  decl,zero,init,skip,rhs,join typedIRStaticCallablePosition
  temp IRSymbolID
  zeroValue,rhsValue,left IRValueID
 }
 shape:=func(index *typedIRStaticCallableIndex,id IRValueID)diamond{
  flow:=index.explicitOriginFlow(nil,nil);if flow==nil{t.Fatal("actual frame/CFG receipt missing")}
  frame:=flow.frame
  load,ok:=index.producer(id);join:=index.positions[id]
  if !ok||load.Op!=IRLoad||join.index!=0||len(load.Places)!=1{t.Fatal("actual short-circuit join row differs")}
  temp:=entry.Places[load.Places[0]].Symbol
  if temp==0||entry.Places[spare].Symbol==temp||p.Symbols[temp].Object!=nil{t.Fatal("actual private distinct temporary missing")}
  ds:=frame.symbolEffects[temp]
  if len(ds)!=1{t.Fatal("actual sole temporary declaration missing")}
  decl,ok:=frame.instruction(ds[0])
  if !ok||decl.Op!=IRDeclare||decl.Symbol!=temp{t.Fatal("actual temporary declaration differs")}
  term:=entry.Blocks[ds[0].block].Term
  if term.Kind!=IRBranch||len(term.Targets)!=2||len(term.Inputs)!=1{t.Fatal("actual original condition branch missing")}
  if !flow.incoming(term.Targets[0],ds[0].block)||!flow.incoming(term.Targets[1],ds[0].block)||
     !flow.incoming(join.block,term.Targets[0],term.Targets[1]){t.Fatal("actual original control flow diamond missing")}
  stores:=map[IRBlockID]typedIRStaticCallablePosition{};loads:=0
  for _,place:=range frame.roots[temp]{for _,at:=range frame.placeUses[place]{
   op,ok:=frame.instruction(at);if !ok{t.Fatal("actual temp use missing")}
   if op.Op==IRLoad{loads++;if at!=join{t.Fatal("unexpected temporary load")}}
   if op.Op==IRStore{if stores[at.block].block!=0{t.Fatal("duplicate actual temporary store")};stores[at.block]=at}
  }}
  initAt,skipAt,rhsAt:=stores[ds[0].block],stores[term.Targets[1]],stores[term.Targets[0]]
  if loads!=1||len(stores)!=3||initAt.block==0||skipAt.block==0||rhsAt.block==0{
   t.Fatal("actual complete private temporary store/one load roster differs")
  }
  init,ok:=frame.instruction(initAt);rhs,yes:=frame.instruction(rhsAt)
  if !ok||!yes||len(init.Inputs)!=1||len(rhs.Inputs)!=1{t.Fatal("actual initial/RHS store values missing")}
  zero,ok:=index.producer(init.Inputs[0]);zeroAt:=index.positions[init.Inputs[0]]
  if !ok||zero.Op!=IRZero||len(zero.Results)!=1||zero.Results[0]!=init.Inputs[0]||
     !index.dominates(ds[0],zeroAt)||!index.dominates(zeroAt,initAt)||initAt.index!=len(entry.Blocks[initAt.block].Instrs)-1{
   t.Fatal("actual previously checked temporary setup rows differ")
  }
  return diamond{ds[0],zeroAt,initAt,skipAt,rhsAt,join,temp,zero.Results[0],rhs.Inputs[0],term.Inputs[0]}
 }
 ix=newIndex()
 d:=shape(ix,roots[2])
 if d.zero.block!=d.decl.block||d.init.block!=d.decl.block||
    d.zero.index!=d.decl.index+1||d.init.index!=d.zero.index+1{t.Fatal("actual original exact contiguous setup differs")}
 // Insert an otherwise-valid unrelated write immediately before the
 // original initialization. The temporary's own use census, actual
 // branch and both original operands are completely unchanged.
 setupWrite:=IRInstr{Op:IRStore,Inputs:[]IRValueID{d.zeroValue},Places:[]IRPlaceID{spare},Span:entry.Blocks[d.init.block].Instrs[d.init.index].Span}
 restore=insert(d.init,setupWrite)
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra condition setup store must remain verifier-valid",e)}
 mutant=newIndex();changed:=shape(mutant,roots[2])
 earlier,ok:=origins(mutant,2)
 if !ok||len(earlier)!=2||changed.temp!=d.temp||changed.zeroValue!=d.zeroValue||changed.left!=d.left||
    changed.rhsValue!=d.rhsValue||changed.zero.index!=changed.decl.index+1||changed.init.index!=changed.zero.index+2{
  restore();t.Fatal("previously authenticated setup/operand/temporary identities did not survive the mutation")
 }
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:mutant,source:mutant.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:mutant.positions[earlier[1]],operandBlock:changed.decl.block}
 if !proof.value(expr.X,changed.left,types.Typ[types.Bool],changed.decl,0,true){
  restore();t.Fatal("original condition must remain independently source-authentic")
 }
 proof.operandBlock=changed.rhs.block
 if !proof.value(expr.Y,changed.rhsValue,types.Typ[types.Bool],changed.rhs,0,true){
  restore();t.Fatal("original RHS must remain independently source-authentic")
 }
 bad,admitted=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("unrelated write in short-circuit setup gained ordinary authority")}
 reprove()

 // After the final original join result, the only actual lowering
 // row here is the independently checked contextual conversion for
 // the original preceding named slice argument. An extra store of
 // the joined boolean is otherwise valid but not part of that tail.
 ix=newIndex();roots,ok=origins(ix,3)
 if !ok||len(roots)!=3{t.Fatal("original cross-block roots not restored")}
 final=ix.positions[roots[2]]
 tailAt:=typedIRStaticCallablePosition{final.block,final.index+1}
 tailWrite:=IRInstr{Op:IRStore,Inputs:[]IRValueID{roots[2]},Places:[]IRPlaceID{spare},Span:entry.Blocks[final.block].Instrs[final.index].Span}
 restore=insert(tailAt,tailWrite)
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra final argument tail store must remain verifier-valid",e)}
 mutant=newIndex()
 recovered,ok:=origins(mutant,3);_,invoke=bounds(mutant,cross)
 if !ok||len(recovered)!=3||recovered[0]!=roots[0]||recovered[1]!=roots[1]||recovered[2]!=roots[2]||
    !mutant.dominates(mutant.positions[recovered[2]],invoke){
  restore();t.Fatal("all prior original checked source argument receipts must still pass")
 }
 if typedIRExplicitSameBlockArgumentTail(mutant,mutant.positions[recovered[2]],invoke,[]IRValueID{cross.op.Inputs[1]}){
  restore();t.Fatal("cross-block final argument tail accepted unaccounted effect")
 }
 bad,admitted=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("unrelated store after final original argument gained ordinary authority")}
 reprove()

 // Hoist the one actual checked contextual conversion of the earlier
 // slice argument, unchanged, into its original evaluation block.
 // Exact source conversion provenance and whole physical corridor
 // membership alone are insufficient: this deferred assignment must
 // remain after the final original argument, as the lowerer emits it.
 ix=newIndex();roots,ok=origins(ix,3)
 if !ok||len(roots)!=3||roots[1]==cross.op.Inputs[1]{t.Fatal("actual original contextual conversion missing")}
 deferred:=cross.op.Inputs[1]
 moveOp,ok:=ix.producer(deferred)
 fromAt,toAt:=ix.positions[deferred],ix.positions[roots[1]]
 _,invoke=bounds(ix,cross)
 if !ok||moveOp.Op!=IRConvert||len(moveOp.Inputs)!=1||moveOp.Inputs[0]!=roots[1]||
    len(moveOp.Results)!=1||moveOp.Results[0]!=deferred||moveOp.Span!=cross.op.Span||
    fromAt.block!=invoke.block||toAt.block==invoke.block||!ix.dominates(toAt,fromAt)||
    !ix.dominates(ix.positions[roots[2]],fromAt)||!ix.dominates(fromAt,invoke){
  t.Fatal("actual deferred conversion physical placement differs")
 }
 moveFrom,moveTo:=&entry.Blocks[fromAt.block],&entry.Blocks[toAt.block]
 originalFrom,originalTo:=moveFrom.Instrs,moveTo.Instrs
 removed:=append([]IRInstr(nil),originalFrom[:fromAt.index]...)
 removed=append(removed,originalFrom[fromAt.index+1:]...)
 inserted:=append([]IRInstr(nil),originalTo[:toAt.index+1]...)
 inserted=append(inserted,moveOp);inserted=append(inserted,originalTo[toAt.index+1:]...)
 moveFrom.Instrs,moveTo.Instrs=removed,inserted
 restore=func(){moveFrom.Instrs,moveTo.Instrs=originalFrom,originalTo}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("hoisted otherwise authentic conversion must remain verifier-valid",e)}
 mutant=newIndex();recovered,ok=origins(mutant,3)
 newCtor,newInvoke:=bounds(mutant,cross)
 hoistedAt,last:=mutant.positions[deferred],mutant.positions[roots[2]]
 if !ok||len(recovered)!=3||recovered[0]!=roots[0]||recovered[1]!=roots[1]||recovered[2]!=roots[2]||
    hoistedAt.block!=toAt.block||hoistedAt.index!=mutant.positions[roots[1]].index+1||
    !mutant.dominates(hoistedAt,newInvoke)||last.block!=newInvoke.block||newInvoke.index!=last.index+1{
  restore();t.Fatal("prior exact source origins must survive an actual moved conversion and now-empty invocation tail")
 }
 // The previous complete physical/CFG receipt still sees the
 // authenticated conversion as a valid row in this corridor.
 receipt:=&typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},edges:map[IRBlockID]IRTerminator{}}
 originProof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:mutant,source:mutant.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:receipt.rows,corridor:receipt}
 sig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,cross.op.Type))
 prior:=newCtor;deferredIDs:=[]IRValueID{}
 if sig==nil||sig.Params().Len()!=len(cross.op.Inputs){restore();t.Fatal("actual checked method signature missing")}
 for k,arg:=range cross.edge.source.Args{
  originProof.after=prior
  original,ok:=originProof.assignedValue(arg,p.SpanNode(cross.edge.source),cross.op.Inputs[k],sig.Params().At(k).Type(),newInvoke,0,true)
  if !ok||original!=roots[k]{restore();t.Fatal("original checked operand/conversion source must remain authentic")}
  at:=mutant.positions[original]
  if prior.block==at.block&&!typedIRExplicitSameBlockArgumentEvents(mutant,arg,original,prior,newInvoke){
   restore();t.Fatal("original local operand event window must remain authentic")
  }
  if original!=cross.op.Inputs[k]{deferredIDs=append(deferredIDs,cross.op.Inputs[k])}
  prior=at
 }
 mutantFlow:=mutant.explicitOriginFlow(nil,nil)
 if mutantFlow==nil||len(deferredIDs)!=1||deferredIDs[0]!=deferred||
    !receipt.complete(mutant,mutantFlow.frame,newCtor,newInvoke){
  restore();t.Fatal("prior exact contextual/source corridor receipts must still pass")
 }
 if typedIRExplicitSameBlockArgumentTail(mutant,last,newInvoke,deferredIDs){
  restore();t.Fatal("the exact expected deferred assignment tail accepted a hoisted conversion")
 }
 bad,admitted=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("hoisted original contextual conversion gained explicit method authority")}
 reprove()
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}


// All actual expression paths, not merely the roots that dominate the
// eventual call, must belong to the complete original checked source
// receipt. These distinct source cases retain valid checked operands
// while inserting physical rows or a branch outside that receipt.
func TestTypedIRExplicitCompleteExpressionCorridor(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Items []int
type Meter struct{ Values []int }
var audit=map[int]int{1:0}
func makeMeter()Meter{audit[1]++;return Meter{Values:[]int{4,5}}}
func pass(xs Items)Items{audit[1]+=2;return xs}
func check(m map[int]int)bool{m[1]++;return true}
func(m Meter) Add(n int)int{m.Values[0]+=n;return m.Values[0]}
func(m Meter) Blend(xs []int,flag bool)int{if flag{xs[0]+=m.Values[0]};return xs[0]}
func worker(out chan any){out<-uint16(6)}
func main(){
 xs:=Items{5,6};marks:=map[int]int{1:0}
 guard:=true;other:=false
 label:="ab";observed:=label[0];badIndex:=9
 out:=make(chan any,1);go worker(out)
 first:=Meter.Add(makeMeter(),3)
 second:=Meter.Blend(makeMeter(),pass(xs),guard&&check(marks))
 println(first,second,observed,badIndex,other,marks[1],audit[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual original physical/source frame missing")};return x
 }
 ix:=newIndex()
 type row struct{op IRInstr;edge *typedIRRegionExplicitMethodEdge}
 chosen:=map[string]row{}
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRCall||op.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,op,ix)
  if !ok||edge==nil||edge.target==nil||edge.target.Decl==nil{t.Fatal("actual original explicit method source proof missing")}
  name:=edge.target.Decl.Name.Name
  if chosen[name].edge!=nil{t.Fatal("duplicate actual original method site")}
  chosen[name]=row{op,edge}
 }}
 same,cross:=chosen["Add"],chosen["Blend"]
 if len(chosen)!=2||same.edge==nil||cross.edge==nil||
    same.edge.constructor.block!=same.edge.invocation.block||cross.edge.constructor.block==cross.edge.invocation.block||
    len(same.op.Inputs)!=2||len(cross.op.Inputs)!=3{t.Fatal("actual original same- and cross-block call shapes differ")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual original ordinary source/worker partition missing",e)}
 for _,r:=range chosen{if !plan.region.owns(r.edge.target)||
    !plan.region.at(entry,r.edge.invocation.block,r.edge.invocation.index,r.op){t.Fatal("actual original ordinary target/site ownership missing")}}
 bounds:=func(index *typedIRStaticCallableIndex,r row)(typedIRStaticCallablePosition,typedIRStaticCallablePosition){
  u:=index.base.uses[r.op.Callee]
  formation:=index.positions[r.op.Callee];invoke:=typedIRStaticCallablePosition{u.block,u.index}
  if u.forbidden||u.calls!=1||!index.instructionAt(invoke,r.op)||!index.dominates(formation,invoke){
   t.Fatal("actual sole constructor/invocation relation missing")
  }
  return formation,invoke
 }
 originalRoots:=func(index *typedIRStaticCallableIndex,r row)([]IRValueID,bool){
  formation,invoke:=bounds(index,r)
  sig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteType(p,r.op.Type))
  if sig==nil||sig.Params().Len()!=len(r.op.Inputs){return nil,false}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
  previous:=formation;roots:=[]IRValueID{}
  for k,arg:=range r.edge.source.Args{
   proof.after=previous
   root,ok:=proof.assignedValue(arg,p.SpanNode(r.edge.source),r.op.Inputs[k],sig.Params().At(k).Type(),invoke,0,true)
   if !ok||!index.dominates(previous,index.positions[root]){return nil,false}
   roots=append(roots,root);previous=index.positions[root]
  }
  return roots,true
 }
 restoreCheck:=func(){
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original IR did not restore",e)}
  index:=newIndex()
  for _,r:=range chosen{if edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,r.op,index);!ok||edge==nil{
   t.Fatal("actual original source corridor proof lost after restoration")
  }}
 }
 insert:=func(at typedIRStaticCallablePosition,op IRInstr)func(){
  block:=&entry.Blocks[at.block];before:=block.Instrs
  moved:=append([]IRInstr(nil),before[:at.index]...)
  moved=append(moved,op);moved=append(moved,before[at.index:]...)
  block.Instrs=moved
  return func(){block.Instrs=before}
 }
 footprint:=func(index *typedIRStaticCallableIndex,r row,k int,root IRValueID,previous,invoke typedIRStaticCallablePosition)(*typedIRExplicitArgumentFootprint,bool){
  arg:=r.edge.source.Args[k]
  x:=&typedIRExplicitArgumentFootprint{index:index,source:p.SpanNode(arg),after:previous,end:index.positions[root],
   seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{}}
  return x,x.value(root,invoke,0)
 }
 roots,ok:=originalRoots(ix,cross)
 if !ok||len(roots)!=3||roots[1]==cross.op.Inputs[1]||roots[2]!=cross.op.Inputs[2]{
  t.Fatal("actual original contextual slice conversion and final diamond root differ")
 }
 formation,invoke:=bounds(ix,cross)
 for k,name:=range []string{"makeMeter","pass"}{
  // Both complete original direct helper expressions are evaluated
  // in the current local block, even though invocation is later.
  index:=newIndex()
  old,ok:=originalRoots(index,cross)
  if !ok||len(old)!=3||old[k]!=roots[k]{t.Fatal("actual original checked cross-block argument root differs",name)}
  helper,ok:=index.producer(old[k]);pos:=index.positions[old[k]]
  target,yes:=typedIRRegionDirectTarget(b,entry,helper)
  if !ok||!yes||target==nil||target.Decl==nil||target.Decl.Name.Name!=name||helper.Op!=IRCall||
     len(helper.Results)!=1||helper.Results[0]!=old[k]||helper.Span!=p.SpanNode(ast.Unparen(cross.edge.source.Args[k])){
   t.Fatal("actual original locally evaluated helper target differs",name)
  }
  previous:=formation;if k!=0{previous=index.positions[old[k-1]]}
  if previous.block!=pos.block||pos.block==invoke.block||
     !typedIRExplicitSameBlockArgumentEvents(index,cross.edge.source.Args[k],old[k],previous,invoke){
   t.Fatal("actual original local window before later checked diamond not accepted",name)
  }
  duplicate:=helper;duplicate.Results=nil
  if other,ok:=typedIRRegionDirectTarget(b,entry,duplicate);!ok||other!=target{t.Fatal("actual duplicate checked helper target differs",name)}
  restore:=insert(pos,duplicate)
  if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("duplicate local helper must remain verifier-valid",name,e)}
  mutant:=newIndex();recovered,ok:=originalRoots(mutant,cross)
  if !ok||len(recovered)!=3||recovered[k]!=old[k]{restore();t.Fatal("original exact source origins must remain valid",name)}
  ctor,newInvoke:=bounds(mutant,cross);prior:=ctor;if k!=0{prior=mutant.positions[recovered[k-1]]}
  x,ok:=footprint(mutant,cross,k,recovered[k],prior,newInvoke)
  if !ok||len(x.events)!=1||len(mutant.explicitArgumentEventOccurrences()[helper.Span])!=2{
   restore();t.Fatal("actual duplicate outside original local source producer receipt differs",name)
  }
  if typedIRExplicitSameBlockArgumentEvents(mutant,cross.edge.source.Args[k],recovered[k],prior,newInvoke){
   restore();t.Fatal("cross-block call accepted a duplicate in its local argument window",name)
  }
  bad,admitted:=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
  restore()
  if admitted||bad!=nil{t.Fatal("local duplicate gained actual cross-block method authority",name)}
  restoreCheck()
 }

 // Recover genuine existing physical data for the other source-only
 // mutations: a separate bool slot, a preexisting checked boolean
 // producer, and the real original string-index place and int index.
 ix=newIndex()
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{slots[obj.Name()]=id}}
 var spare IRPlaceID
 for _,pl:=range entry.Places[1:]{if pl.Kind==IRPlaceSymbol&&pl.Symbol==slots["other"]{
  spare=pl.ID;break
 }}
 var guardValue,badIndex IRValueID
 var stringLoad IRInstr
 originalStringPlace:=IRPlaceID(0)
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRStore&&len(op.Inputs)==1&&len(op.Places)==1{
   pl:=entry.Places[op.Places[0]]
   switch pl.Symbol{case slots["guard"]:guardValue=op.Inputs[0];case slots["badIndex"]:badIndex=op.Inputs[0]}
  }
  if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
   pl:=entry.Places[op.Places[0]]
   if pl.Kind==IRPlaceIndex&&pl.Base!=0{
    base,ok:=ix.producer(pl.Base)
    if ok&&base.Op==IRLoad&&len(base.Places)==1&&entry.Places[base.Places[0]].Symbol==slots["label"]{
     if originalStringPlace!=0{t.Fatal("duplicate original string index source")}
     stringLoad,originalStringPlace=op,op.Places[0]
    }
   }
  }
 }}
 guardOp,ok:=ix.producer(guardValue);badOp,yes:=ix.producer(badIndex)
 if spare==0||slots["other"]==0||originalStringPlace==0||!ok||!yes||guardOp.Op!=IRConst||badOp.Op!=IRConst||
    guardOp.Constant==nil||guardOp.Constant.Kind()!=constant.Bool||!constant.BoolVal(guardOp.Constant)||badOp.Constant==nil{
  t.Fatal("actual original distinct boolean and string-index source storage missing")
 }
 bigIndex,known:=constant.Int64Val(badOp.Constant)
 if !known||bigIndex!=9||!types.Identical(typedIRMethodSiteValueType(p,entry,badIndex),types.Typ[types.Int]){t.Fatal("actual out-of-range index value source differs")}

 roots,ok=originalRoots(ix,cross)
 if !ok||len(roots)!=3{t.Fatal("actual cross-block source roots missing")}
 final:=ix.positions[roots[2]]
 flow:=ix.explicitOriginFlow(nil,nil);if flow==nil{t.Fatal("actual original checked CFG missing")}
 joinLoad,ok:=ix.producer(roots[2])
 if !ok||joinLoad.Op!=IRLoad||len(joinLoad.Places)!=1||final.index!=0{t.Fatal("actual original temporary join load differs")}
 slot:=entry.Places[joinLoad.Places[0]].Symbol
 ds:=flow.frame.symbolEffects[slot]
 if slot==0||len(ds)!=1||entry.Places[spare].Symbol==slot{t.Fatal("actual original temporary declaration/independent bool slot differs")}
 decl:=ds[0];branch:=entry.Blocks[decl.block].Term
 if branch.Kind!=IRBranch||len(branch.Inputs)!=1||len(branch.Targets)!=2||
    !ix.dominates(ix.positions[branch.Inputs[0]],decl)||!ix.dominates(ix.positions[guardValue],formation){
  t.Fatal("actual original left source/branch setup differs")
 }

 // Add an unrelated physical store after the checked original left
 // value, immediately before the exact existing temporary setup.
 // The old value/CFG/temporary and final tail receipts still pass.
 write:=IRInstr{Op:IRStore,Inputs:[]IRValueID{branch.Inputs[0]},Places:[]IRPlaceID{spare},Span:entry.Blocks[decl.block].Instrs[decl.index].Span}
 restore:=insert(decl,write)
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("unrelated pre-declaration write must remain verifier-valid",e)}
 mutant:=newIndex();recovered,ok:=originalRoots(mutant,cross);_,newInvoke:=bounds(mutant,cross)
 if !ok||len(recovered)!=3||recovered[2]!=roots[2]||
    !typedIRExplicitSameBlockArgumentTail(mutant,mutant.positions[recovered[2]],newInvoke,[]IRValueID{cross.op.Inputs[1]}){
  restore();t.Fatal("previous original operand/diamond/tail receipts must still pass before full corridor custody")
 }
 bad,admitted:=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("unaccounted pre-declaration write gained actual expression corridor authority")}
 restoreCheck()

 // A new early branch/return is verifier-valid and all the original
 // operand roots still dominate the intact invocation on the
 // continuation path. It is not an original source expression edge.
 ix=newIndex();roots,ok=originalRoots(ix,cross)
 if !ok||len(roots)!=3{t.Fatal("original cross-block source roots not restored")}
 formation,invoke=bounds(ix,cross)
 flow=ix.explicitOriginFlow(nil,nil);joinLoad,ok=ix.producer(roots[2])
 if flow==nil||!ok||joinLoad.Op!=IRLoad||len(joinLoad.Places)!=1{t.Fatal("actual original CFG/join load not restored")}
 slot=entry.Places[joinLoad.Places[0]].Symbol
 ds=flow.frame.symbolEffects[slot]
 if len(ds)!=1||ds[0].block!=formation.block{t.Fatal("actual original condition is not in the constructor corridor block")}
 decl=ds[0];cut:=ix.positions[roots[1]].index+1
 if ix.positions[roots[1]].block!=formation.block||cut<=formation.index||cut>decl.index{
  t.Fatal("actual original preceding argument does not bound the condition setup")
 }
 originalBlocks:=entry.Blocks
 mutated:=append([]IRBlock(nil),originalBlocks...)
 orig:=originalBlocks[formation.block]
 continueID:=IRBlockID(len(mutated));returnID:=continueID+1
 mutated=append(mutated,IRBlock{ID:continueID,Instrs:append([]IRInstr(nil),orig.Instrs[cut:]...),Term:orig.Term},
   IRBlock{ID:returnID,Term:IRTerminator{Kind:IRReturn,Span:orig.Term.Span}})
 mutated[formation.block].Instrs=append([]IRInstr(nil),orig.Instrs[:cut]...)
 mutated[formation.block].Term=IRTerminator{Kind:IRBranch,Inputs:[]IRValueID{guardValue},
  Targets:[]IRBlockID{returnID,continueID},Span:orig.Term.Span}
 entry.Blocks=mutated
 restore=func(){entry.Blocks=originalBlocks}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra side-return branch must remain verifier-valid typed IR",e)}
 mutant=newIndex();recovered,ok=originalRoots(mutant,cross);newCtor,newInvoke:=bounds(mutant,cross)
 if !ok||len(recovered)!=3||recovered[2]!=roots[2]||!mutant.dominates(newCtor,newInvoke)||
    !typedIRExplicitSameBlockArgumentTail(mutant,mutant.positions[recovered[2]],newInvoke,[]IRValueID{cross.op.Inputs[1]}){
  restore();t.Fatal("old dominator/operand/tail proof must still succeed on the original surviving path")
 }
 mutantFlow:=mutant.explicitOriginFlow(nil,nil)
 if mutantFlow==nil||!mutantFlow.frame.once(returnID)||!mutantFlow.frame.once(continueID){
  restore();t.Fatal("actual extra side-return and surviving continuation must be reachable and nonreentered")
 }
 bad,admitted=typedIRRegionImmediateExplicitMethod(b,entry,cross.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("unproved early side exit gained actual expression corridor authority")}
 restoreCheck()

 // Finally an unused indexed load in the original same-block
 // receiver window is outside both the source event list and the
 // original dependency graph. This is only an altered source IR
 // proof: restore it before emitting any actual program.
 ix=newIndex();formation,invoke=bounds(ix,same)
 receiver:=same.op.Inputs[0];receiverAt:=ix.positions[receiver]
 pl:=entry.Places[originalStringPlace]
 if pl.Kind!=IRPlaceIndex||!ix.dominates(ix.positions[pl.Base],receiverAt)||
    !ix.dominates(ix.positions[badIndex],receiverAt)||len(stringLoad.Results)!=1{
  t.Fatal("actual earlier original string/base/index values do not dominate receiver")
 }
 values,places:=entry.Values,entry.Places
 pl.Index=badIndex
 extraPlace:=entry.NewPlace(pl)
 extraValue:=entry.NewValue(entry.Values[stringLoad.Results[0]].Type,stringLoad.Span)
 extraLoad:=stringLoad;extraLoad.Places=[]IRPlaceID{extraPlace};extraLoad.Results=[]IRValueID{extraValue}
 restoreRows:=insert(receiverAt,extraLoad)
 restore=func(){restoreRows();entry.Values=values;entry.Places=places}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("extra unused string index load must remain verifier-valid typed IR",e)}
 mutant=newIndex();newCtor,newInvoke=bounds(mutant,same)
 if !typedIRRegionExplicitReceiverStorage(b,entry,mutant,mutant.base.source,same.edge.source.Args[0],receiver,
    typedIRMethodSiteValueType(p,entry,receiver),newCtor,newInvoke){
  restore();t.Fatal("original receiver value source proof must still pass")
 }
 x,ok:=footprint(mutant,same,0,receiver,newCtor,newInvoke);extra,yes:=mutant.producer(extraValue)
 if !ok||!yes||extra.Op!=IRLoad||len(x.events)!=1||x.physicalProducers[mutant.positions[extraValue]]||
    !mutant.dominates(newCtor,mutant.positions[extraValue])||!mutant.dominates(mutant.positions[extraValue],mutant.positions[receiver]){
  restore();t.Fatal("actual extra indexed load must remain outside original receiver physical producer closure")
 }
 if x.orderedEffects(same.edge.source.Args[0]){
  restore();t.Fatal("complete original receiver window accepted an extra indexed load")
 }
 bad,admitted=typedIRRegionImmediateExplicitMethod(b,entry,same.op,mutant)
 restore()
 if admitted||bad!=nil{t.Fatal("unaccounted indexed receiver load gained ordinary authority")}
 restoreCheck()
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
