package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "testing"
)

// Both actual argument producers are independent zero-input SSA
// calls, yet their checked source effects are ordered. The mutated
// physical graph retains its original values, types and call input
// IDs and remains verifier-valid; a matching signature/producer
// roster alone must not certify the retained invocation.
func TestTypedIRRetainedLiteralRejectsSwappedEffectfulArgumentProducers(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
var audit=map[int]int{1:2}
func left()int{audit[1]+=3;return audit[1]}
func right()int{audit[1]*=2;return audit[1]}
func worker(out chan any){out<-uint16(5)}
func main(){
 f:=func(a,b int)int{return a*100+b}
 out:=make(chan any,1);go worker(out)
 n:=f(left(),right())
 println(n,audit[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual retained entry missing")}
 original,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||original==nil||len(original.retained)!=1||len(original.targets)!=1||len(original.edges)!=2||len(original.invocations)!=1{
  t.Fatal("actual original retained literal proof missing")
 }
 var receipt *typedIRRetainedLocalCallableReceipt;var target *IRFunction
 for selected,found:=range original.retained{target,receipt=selected,found}
 if receipt==nil||target==nil||receipt.owner!=entry||receipt.target!=target||len(receipt.calls)!=1||len(receipt.loads)!=1{
  t.Fatal("actual original retained call/storage receipt differs")
 }
 ix:=original.indices[entry];if ix==nil{t.Fatal("actual original checked callable index missing")}
 at:=receipt.calls[0];loadAt:=receipt.loads[0];call:=entry.Blocks[at.block].Instrs[at.index]
 load:=entry.Blocks[loadAt.block].Instrs[loadAt.index]
 if call.Op!=IRCall||len(call.Inputs)!=2||len(call.Results)!=1||load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=call.Callee||
    at.block!=loadAt.block||!ix.dominates(loadAt,at)||original.invocations[typedIRParentRegionSite{entry,at.block,at.index}]!=target{
  t.Fatal("actual retained call must have both materialized arguments")
 }
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual retained checked source call missing")}
 ce:=expr.(*ast.CallExpr);id,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
 if !ok||source.Info.Uses[id]!=p.Symbols[receipt.slot].Object||len(ce.Args)!=2{t.Fatal("actual retained callee/source arguments differ")}
 var audit IRSymbolID
 for _,id:=range p.Packages[1].Globals{if p.Symbols[id].Object!=nil&&p.Symbols[id].Object.Name()=="audit"{audit=id}}
 if audit==0{t.Fatal("actual same ordinary map state missing")}
 integer:=func(i IRInstr,want int64)bool{if i.Op!=IRConst||i.Constant==nil{return false};n,ok:=constant.Int64Val(i.Constant);return ok&&n==want}
 var producerAt [2]typedIRStaticCallablePosition
 var producers [2]IRInstr
 var helpers [2]*IRFunction
 for k,want:=range []struct{name string;op token.Token;delta int64}{{"left",token.ADD,3},{"right",token.MUL,2}}{
  v:=call.Inputs[k];i,ok:=ix.producer(v);pos:=ix.positions[v]
  if !ok||i.Op!=IRCall||i.Callee!=0||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]!=v||ix.definitions[v]!=1||
     pos.block!=at.block||!ix.instructionAt(pos,i)||!ix.dominates(loadAt,pos)||!ix.dominates(pos,at){
   t.Fatal("actual argument is not its own independent zero-input direct producer",want.name)
  }
  helper,ok:=typedIRRegionDirectTarget(b,entry,i)
  arg,okArg:=ast.Unparen(ce.Args[k]).(*ast.CallExpr)
  checked,owner,_,okSource:=ix.base.sourceLookup(i.Span,func(e ast.Expr)bool{return e==arg})
  if !ok||helper==nil||helper.Decl==nil||helper.Decl.Name.Name!=want.name||len(helper.Params)!=0||len(helper.Results)!=1||
     !okArg||len(arg.Args)!=0||!okSource||checked!=arg||owner!=source{
   t.Fatal("actual original source argument/helper identity differs",want.name)
  }
  producers[k],producerAt[k],helpers[k]=i,pos,helper
  // Authenticate the actual side effect, not just the helper name.
  // Both helpers update the same checked map key, with different
  // noncommuting operations and return that post-store value.
  defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{for _,v:=range op.Results{
   if positions[v].block!=0{t.Fatal("duplicate actual helper SSA definition")}
   defs[v]=op;positions[v]=typedIRStaticCallablePosition{block.ID,j}
  }}}
  indexed:=func(id IRPlaceID)bool{
   if id==0||int(id)>=len(helper.Places){return false};pl:=helper.Places[id]
   base,key:=defs[pl.Base],defs[pl.Index]
   return pl.Kind==IRPlaceIndex&&pl.Base!=0&&base.Op==IRLoad&&len(base.Places)==1&&
    helper.Places[base.Places[0]].Symbol==audit&&integer(key,1)
  }
  var storeAt,returnedAt,returnAt typedIRStaticCallablePosition;writes,returns:=0,0
  for _,block:=range helper.Blocks[1:]{
   for j,op:=range block.Instrs{if op.Op==IRStore&&len(op.Places)==1&&indexed(op.Places[0]){
    writes++;storeAt=typedIRStaticCallablePosition{block.ID,j}
    if len(op.Inputs)!=1{t.Fatal("actual helper indexed store differs")}
    val:=defs[op.Inputs[0]]
    if val.Op!=IRBinary||val.Token!=want.op||len(val.Inputs)!=2{t.Fatal("actual distinct noncommuting helper effect differs")}
    old,d:=defs[val.Inputs[0]],defs[val.Inputs[1]]
    if old.Op!=IRLoad&&old.Op!=IRMapLookup||len(old.Places)!=1||old.Places[0]!=op.Places[0]||!integer(d,want.delta)||
       !typedIRStaticCallableDominates(helper,positions[val.Inputs[0]],positions[op.Inputs[0]])||
       !typedIRStaticCallableDominates(helper,positions[op.Inputs[0]],storeAt){t.Fatal("actual helper old same-place update missing")}
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual helper materialized return differs")}
    v:=block.Term.Inputs[0];value:=defs[v]
    if value.Op!=IRLoad&&value.Op!=IRMapLookup||len(value.Places)!=1||!indexed(value.Places[0]){t.Fatal("actual helper returned different map row")}
    returnedAt=positions[v];returnAt=typedIRStaticCallablePosition{block.ID,len(block.Instrs)}
   }
  }
  if writes!=1||returns!=1||!typedIRStaticCallableDominates(helper,storeAt,returnedAt)||!typedIRStaticCallableDominates(helper,returnedAt,returnAt){
   t.Fatal("actual helper noncommuting post-write return differs")
  }
 }
 if helpers[0]==helpers[1]||!ix.dominates(producerAt[0],producerAt[1]){t.Fatal("actual lexical argument effect order differs")}
 region:=prepareTypedIRParentRegion(p,q,true)
 if region==nil||!region.owns(target)||!region.owns(helpers[0])||!region.owns(helpers[1])||!region.globalSlot(audit){
  t.Fatal("actual original ordinary retained/side-effect helper partition missing")
 }
 workers:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRGo{
  workers++;worker:=p.Function(i.Symbol)
  if worker==nil||region.owns(worker)||region.at(entry,block.ID,j,i)||verifyTypedIRGoInstruction(p,entry,i)!=nil{
   t.Fatal("actual independent worker partition differs")
  }
 }}}
 if workers!=1{t.Fatal("actual independent worker missing")}

 // The two calls have no SSA inputs. Swapping their physical
 // occurrences changes neither producer identity nor any later
 // invocation input ID and keeps all their users after definition.
 block:=&entry.Blocks[at.block]
 l,r:=producerAt[0].index,producerAt[1].index
 block.Instrs[l],block.Instrs[r]=producers[1],producers[0]
 restore:=func(){
  block.Instrs[l],block.Instrs[r]=producers[0],producers[1]
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original typed graph did not restore",e)}
 }
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("swapped zero-input helper producers must remain verifier-valid",e)}
 mutant:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if mutant==nil{restore();t.Fatal("swapped verifier-valid source graph failed independent index")}
 retained:=block.Instrs[at.index]
 if retained.Callee!=call.Callee||len(retained.Inputs)!=2||retained.Inputs[0]!=call.Inputs[0]||retained.Inputs[1]!=call.Inputs[1]||
    mutant.positions[call.Inputs[0]]!=producerAt[1]||mutant.positions[call.Inputs[1]]!=producerAt[0]{
  restore();t.Fatal("mutation changed retained call identities instead of producer order")
 }
 for k,id:=range retained.Inputs{
  producer,ok:=mutant.producer(id);helper,okTarget:=typedIRRegionDirectTarget(b,entry,producer)
  if !ok||!okTarget||helper!=helpers[k]||producer.Symbol!=producers[k].Symbol||producer.Span!=producers[k].Span||
     len(producer.Results)!=1||producer.Results[0]!=id{
   restore();t.Fatal("mutation changed actual argument source/target/result identity")
  }
 }
 if bad,ok:=prepareTypedIRRegionImmediateClosures(b);ok||bad!=nil{
  restore();t.Fatal("retained callable incorrectly certified out-of-source-order argument effects")
 }
 restore()
 proof,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||proof==nil||proof.invocations[typedIRParentRegionSite{entry,at.block,at.index}]!=target{
  t.Fatal("actual original independently checked retained result did not restore")
 }
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual restored original source emission differs",e)}
}
