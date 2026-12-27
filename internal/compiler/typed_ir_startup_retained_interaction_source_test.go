package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

// Distinct composition: immediate no-environment literals reached
// through explicit startup and its direct helper, retained immutable
// local callable only in main, and an actual frozen global sampled by
// the independent worker. Final startup replay must not borrow the
// newly ordinary retained main target or skip the live worker fence.
func TestTypedIRStartupRetainedLiteralInteractionParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","ordinary-startup-retained-literal-interaction-parity","main.go"))
 if err!=nil||len(raw)!=761||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="3be2186ded7300d72a2b144bd9f88928123d4044"{
  t.Fatal("different planned fresh composed startup/retained literal source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw));pkg:=&p.Packages[1];entry:=p.Function(p.Entry);src:=p.SourcePackage(pkg.ID)
 if entry==nil||src==nil||src.Info==nil||len(pkg.InitFuncs)!=1||pkg.InitFunction==0||len(pkg.InitOrder)!=2{
  t.Fatal("actual checked startup root roster missing")
 }
 initRoot:=p.Function(pkg.InitFuncs[0]);synthetic:=p.Function(pkg.InitFunction)
 if initRoot==nil||initRoot.Decl==nil||initRoot.Decl.Name.Name!="init"||initRoot.InitOwner||synthetic==nil||!synthetic.InitOwner{
  t.Fatal("actual synthetic vs explicit startup identities differ")
 }
 if typedIRRegionStartupNoWorkers(p){t.Fatal("strict legacy startup unexpectedly gained literal authority")}
 evidence:=&typedIRRegionMethodEvidence{}
 startup,ok:=evidence.resolveStartup(b)
 if !ok||startup==nil||startup.strict||!startup.matches(p,b)||len(startup.sites)!=4||startup.walk==nil||
    !slices.Equal(startup.walk.roots,[]IRSymbolID{pkg.InitFunction,pkg.InitFuncs[0]})||
    len(startup.walk.frames)!=5||len(startup.walk.order)!=5||len(startup.walk.resolved)!=5{
  t.Fatal("actual exact alternate startup root/frame/site receipt missing")
 }
 closures:=evidence.closures
 if closures==nil||len(closures.targets)!=3||len(closures.edges)!=7||len(closures.invocations)!=4||
    len(closures.retained)!=1||len(closures.captureOwners)!=0{t.Fatal("actual separate complete startup and retained literal source roster missing")}
 var retained *typedIRRetainedLocalCallableReceipt;var retTarget *IRFunction
 for target,receipt:=range closures.retained{retained=receipt;retTarget=target}
 if retained==nil||retTarget==nil||retained.owner!=entry||retained.target!=retTarget||retained.slot==0||
    p.Symbols[retained.slot].Object==nil||p.Symbols[retained.slot].Object.Name()!="apply"||
    len(retained.loads)!=2||len(retained.calls)!=2||len(retained.sites)!=3||
    len(retTarget.Captures)+len(retTarget.CapturedCells)!=0{t.Fatal("actual separately proved retained main slot/target missing")}
 if startup.walk.frames[entry]!=nil||startup.walk.frames[retTarget]!=nil{t.Fatal("actual retained main owner/target entered startup traversal")}
 for _,site:=range retained.sites{
  if startup.sites[site].target!=nil||startup.walk.resolved[site]!=nil{t.Fatal("actual retained formation/call borrowed startup receipt")}
 }
 for _,target:=range startup.walk.resolved{if target==retTarget{t.Fatal("actual retained target entered startup resolved edge roster")}}
 roots,ok:=typedIRRegionGlobalRootsWithStartup(p,src,startup,b)
 if !ok||roots==nil||roots.init!=synthetic||!roots.explicit[initRoot]{t.Fatal("actual existing global root census missing")}
 ids:=map[string]IRSymbolID{}
 for _,sy:=range p.Symbols[1:]{if obj,ok:=sy.Object.(*types.Var);ok&&sy.Global{
  if ids[obj.Name()]!=0{t.Fatal("duplicate global")};ids[obj.Name()]=sy.ID
 }}
 for _,name:=range []string{"ledger","firstReport","secondReport","workerSeed"}{if ids[name]==0||roots.roots[ids[name]]==nil{t.Fatal("actual checked global missing",name)}}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary startup/retained main/frozen worker split missing",err)}
 r:=plan.region
 if !r.owns(initRoot)||!r.owns(retTarget)||!r.slot(entry,retained.slot)||r.mixed[initRoot]||
    len(r.startupLiterals)!=4||r.startupWalk==nil||!r.startupWalk.equal(startup.walk)||!typedIRRegionStartupNoWorkersWithRegion(p,r){
  t.Fatal("actual exact final ordinary retained/independent startup replay missing")
 }
 for _,name:=range []string{"ledger","firstReport","secondReport"}{if !r.globalSlot(ids[name]){t.Fatal("actual ordinary startup/parent global missing",name)}}
 seed:=ids["workerSeed"]
 if plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||r.globalSlot(seed){t.Fatal("actual independent worker needs its separate checked frozen global")}
 for _,site:=range retained.sites{if r.startupLiterals[site].target!=nil||r.startupWalk.resolved[site]!=nil{
  t.Fatal("actual ordinary retained main site entered final startup replay")
 }}
 // Force the independent worker-global validator itself through the
 // final startup replay: a missing actual startup site must refuse when
 // this worker's live frozen global is outside the ordinary region.
 globals,ok:=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,r)
 if !ok||globals==nil||!globals.allows(seed){t.Fatal("actual separate final frozen-worker replay missing")}
 var removed typedIRParentRegionSite
 for site,row:=range r.startupLiterals{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if row.target==nil{t.Fatal("actual startup site missing target")}
  if i.Op==IRCall&&site.f==initRoot{removed=site}
 }
 if removed.f==nil{t.Fatal("actual explicit init invocation receipt missing")}
 saved:=r.startupLiterals[removed];restore:=func(){r.startupLiterals[removed]=saved};defer restore()
 delete(r.startupLiterals,removed)
 if typedIRRegionStartupNoWorkersWithRegion(p,r){t.Fatal("actual missing startup site passed final replay")}
 if changed,ok:=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,r);ok||changed!=nil{
  t.Fatal("actual worker-global validation skipped replay with missing startup invocation")
 }
 restore()
 if restored,ok:=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,r);!ok||restored==nil||!restored.allows(seed)||!typedIRRegionStartupNoWorkersWithRegion(p,r){
  t.Fatal("actual original independent worker/startup replay did not restore")
 }
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual map place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual map index missing")}
  base,ok:=produce(pl.Base);key,kok:=produce(pl.Index)
  if !ok||!kok||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual map base/key provenance missing")}
  n,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual map key not representable")}
  return f.Places[base.Places[0]].Symbol,n
 }
 // All three distinct actual bodies must use the original old-element
 // read from the exact store Place, actual scalar formal, and materialize
 // their checked result (startup int vs retained map-header alias).
 checkBody:=func(target *IRFunction,want token.Token,mapResult bool){
  if target==nil||len(target.Params)!=2||len(target.Results)!=1{t.Fatal("actual distinct body data ABI missing")}
  defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
   if positions[v].block!=0{t.Fatal("duplicate actual body SSA producer")}
   defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
  }}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  var oldAt,storeAt,returnedAt,returnAt typedIRStaticCallablePosition
  var oldValue,returnedValue IRValueID
  for _,block:=range target.Blocks[1:]{
   for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    root,key:=indexed(target,i.Places[0],produce);at:=typedIRStaticCallablePosition{block.ID,j}
    if root!=target.Params[0]||key!=2||len(i.Inputs)!=1{t.Fatal("actual map store selected wrong formal/key")}
    val,ok:=produce(i.Inputs[0]);if !ok||val.Op!=IRBinary||val.Token!=want||len(val.Inputs)!=2{t.Fatal("actual distinct body arithmetic missing")}
    old,ok:=produce(val.Inputs[0]);delta,dok:=produce(val.Inputs[1])
    if !ok||!dok||old.Op!=IRLoad&&old.Op!=IRMapLookup||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
       delta.Op!=IRLoad||len(delta.Places)!=1||target.Places[delta.Places[0]].Symbol!=target.Params[1]||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[0]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[1]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){t.Fatal("actual previous same-place element/scalar producer order differs")}
    writes++;storeAt=at;oldValue=val.Inputs[0];oldAt=positions[oldValue]
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized return missing")}
    returnedValue=block.Term.Inputs[0];returnedAt=positions[returnedValue]
    returnAt=typedIRStaticCallablePosition{block.ID,len(block.Instrs)}
    v,ok:=produce(returnedValue);if !ok||len(v.Places)!=1{t.Fatal("actual materialized map result source missing")}
    if mapResult{
     if v.Op!=IRLoad||target.Places[v.Places[0]].Kind!=IRPlaceSymbol||target.Places[v.Places[0]].Symbol!=target.Params[0]{
      t.Fatal("actual retained target did not return original map header")
     }
    }else{
     root,key:=indexed(target,v.Places[0],produce)
     if v.Op!=IRLoad&&v.Op!=IRMapLookup||root!=target.Params[0]||key!=2{t.Fatal("actual startup target returned wrong map element")}
    }
   }
  }
  if writes!=1||returns!=1||!typedIRStaticCallableDominates(target,returnedAt,returnAt){t.Fatal("actual distinct target mutation and materialized return producer roster differs")}
  if !mapResult{
   // Actual startup reports are values, not aliases. The independent
   // returned lookup must be after the indexed write and before its
   // physical return terminator; the real old operand fails that
   // same chronology even though it has the identical map/key.
   postUpdate:=func(at typedIRStaticCallablePosition)bool{
    return typedIRStaticCallableDominates(target,storeAt,at)&&typedIRStaticCallableDominates(target,at,returnAt)
   }
   if returnedValue==oldValue||!typedIRStaticCallableDominates(target,oldAt,storeAt)||
      !postUpdate(returnedAt)||postUpdate(oldAt){t.Fatal("actual startup result did not read post-update map element; stale operand would pass")}
  }
 }
 checkArgs:=func(owner *IRFunction,ix *typedIRStaticCallableIndex,call IRInstr,delta int64){
  if len(call.Inputs)!=2||len(call.Results)!=1{t.Fatal("actual materialized ordinary map/delta ABI differs")}
  a,ok:=ix.producer(call.Inputs[0]);d,dok:=ix.producer(call.Inputs[1])
  if !ok||!dok||a.Op!=IRLoad||len(a.Places)!=1||owner.Places[a.Places[0]].Symbol!=ids["ledger"]||
     d.Op!=IRConst||d.Constant==nil{t.Fatal("actual same global map and distinct checked scalar args missing")}
  n,ok:=constant.Int64Val(d.Constant);if !ok||n!=delta{t.Fatal("actual checked scalar differs")}
 }
 initIndex:=closures.indices[initRoot];if initIndex==nil{t.Fatal("actual explicit init source index missing")}
 var helper *IRFunction;var helperAt typedIRStaticCallablePosition
 for _,block:=range initRoot.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee!=0{continue}
  target,ok:=typedIRRegionDirectTarget(b,initRoot,i)
  if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="stage"||helper!=nil||!r.owns(target){t.Fatal("actual direct startup helper differs")}
  helper=target;helperAt=typedIRStaticCallablePosition{block.ID,j}
 }}
 if helper==nil||startup.walk.resolved[typedIRParentRegionSite{initRoot,helperAt.block,helperAt.index}]!=helper{t.Fatal("actual direct helper resolved site missing")}
 startupTargets:=map[*IRFunction]bool{};var startupTargetOrder []*IRFunction
 for _,row:=range []struct{owner *IRFunction;report IRSymbolID;delta int64;op token.Token}{
  {initRoot,ids["firstReport"],3,token.ADD},{helper,ids["secondReport"],2,token.MUL},
 }{
  ix:=closures.indices[row.owner];if ix==nil{t.Fatal("actual startup owner index missing")}
  var ctor,call IRInstr;var form,invoke,storeAt typedIRStaticCallablePosition;ctors,calls,stores:=0,0,0
  for _,block:=range row.owner.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if i.Op==IRMakeClosure{ctors++;ctor=i;form=at}
   if i.Op==IRCall&&i.Callee!=0{calls++;call=i;invoke=at}
  }}
  if ctors!=1||calls!=1||len(ctor.Results)!=1||ctor.Results[0]!=call.Callee||!ix.dominates(form,invoke){t.Fatal("actual startup immediate formation/invocation differs")}
  fs,cs:=typedIRParentRegionSite{row.owner,form.block,form.index},typedIRParentRegionSite{row.owner,invoke.block,invoke.index}
  target:=r.startupLiteralTarget(row.owner,form.block,form.index,ctor)
  if target==nil||target==retTarget||startupTargets[target]||startup.sites[fs].target!=target||startup.sites[cs].target!=target||
     startup.walk.resolved[fs]!=target||startup.walk.resolved[cs]!=target||r.startupLiteralTarget(row.owner,invoke.block,invoke.index,call)!=target{
   t.Fatal("actual distinct immediate startup source/physical target receipt differs")
  }
  startupTargets[target]=true;startupTargetOrder=append(startupTargetOrder,target);checkArgs(row.owner,ix,call,row.delta);checkBody(target,row.op,false)
  for _,block:=range row.owner.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&len(i.Inputs)==1&&i.Inputs[0]==call.Results[0]&&len(i.Places)==1{
    stores++;storeAt=typedIRStaticCallablePosition{block.ID,j}
    if row.owner.Places[i.Places[0]].Symbol!=row.report||!ix.dominates(invoke,storeAt){t.Fatal("actual startup report result store differs")}
   }
  }}
  if stores!=1||row.owner==initRoot&&!ix.dominates(storeAt,helperAt){t.Fatal("actual startup report/direct helper order differs")}
 }
 if len(startupTargets)!=2||len(startupTargetOrder)!=2||!slices.Equal(startup.walk.order,[]*IRFunction{synthetic,initRoot,startupTargetOrder[0],helper,startupTargetOrder[1]}){
  t.Fatal("actual complete startup first-visit roster differs")
 }
 checkBody(retTarget,token.ADD,true)
 ix:=closures.indices[entry];if ix==nil{t.Fatal("actual retained main source index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p));if frame==nil{t.Fatal("actual retained main source census missing")}
 locals:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{locals[obj.Name()]=id}}
 for _,name:=range []string{"out","apply","a","b","first","second"}{if locals[name]==0{t.Fatal("actual retained caller local missing",name)}}
 if retained.slot!=locals["apply"]{t.Fatal("actual retained main source slot differs")}
 ctor,ok:=frame.instruction(retained.formation);store,sok:=frame.instruction(retained.store)
 if !ok||!sok||ctor.Op!=IRMakeClosure||len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||
    len(store.Inputs)!=1||store.Inputs[0]!=ctor.Results[0]||!r.at(entry,retained.store.block,retained.store.index,store)||
    r.immediateClosureTarget(entry,retained.formation.block,retained.formation.index,ctor)!=retTarget{
  t.Fatal("actual distinct independently ordinary retained source formation/store custody differs")
 }
 callAt:=map[string]typedIRStaticCallablePosition{};storeAt:=map[string]typedIRStaticCallablePosition{}
 for k,pos:=range retained.calls{
  call,ok:=frame.instruction(pos);load,lok:=frame.instruction(retained.loads[k])
  if !ok||!lok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=retained.slot||
     len(load.Results)!=1||call.Callee!=load.Results[0]||len(call.Results)!=1||
     !r.at(entry,retained.loads[k].block,retained.loads[k].index,load)||
     r.immediateClosureTarget(entry,pos.block,pos.index,call)!=retTarget{t.Fatal("actual retained slot load/direct effect site not independently ordinary")}
  d,ok:=ix.producer(call.Inputs[1]);if !ok||d.Op!=IRConst||d.Constant==nil{t.Fatal("actual retained distinct delta missing")}
  n,ok:=constant.Int64Val(d.Constant);name:="";if n==4{name="a"}else if n==6{name="b"}
  if !ok||name==""||callAt[name].block!=0{t.Fatal("actual retained invocation delta roster differs")}
  checkArgs(entry,ix,call,n)
  uses:=frame.inputUses[call.Results[0]];if len(uses)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual map alias result store missing")}
  save,ok:=frame.instruction(uses[0]);if !ok||save.Op!=IRStore||len(save.Places)!=1||entry.Places[save.Places[0]].Symbol!=locals[name]||
     !ix.dominates(pos,uses[0]){t.Fatal("actual materialized retained map alias stored to wrong caller slot")}
  callAt[name]=pos;storeAt[name]=uses[0]
 }
 if len(callAt)!=2||!ix.dominates(storeAt["a"],callAt["b"]){t.Fatal("actual two retained calls/results order differs")}
 snapshots:=map[string]typedIRStaticCallablePosition{};mutations:=map[string]typedIRStaticCallablePosition{};var worker *IRFunction;var printAt typedIRStaticCallablePosition;spawns,prints:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   spawns++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{
    t.Fatal("actual independent frozen worker launch differs")
   }
   ch,ok:=ix.producer(i.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||entry.Places[ch.Places[0]].Symbol!=locals["out"]{t.Fatal("actual worker channel differs")}
  }
  if i.Op==IRStore&&len(i.Places)==1{
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceSymbol{
    for _,row:=range []struct{dest,alias string}{{"first","a"},{"second","b"}}{if pl.Symbol==locals[row.dest]{
     v,ok:=ix.producer(i.Inputs[0]);if !ok||len(v.Places)!=1||v.Op!=IRLoad&&v.Op!=IRMapLookup{t.Fatal("actual intermediate retained map sample missing")}
     root,key:=indexed(entry,v.Places[0],ix.producer)
     if root!=locals[row.alias]||key!=2||!ix.dominates(storeAt[row.alias],ix.positions[i.Inputs[0]])||
        !ix.dominates(ix.positions[i.Inputs[0]],at)||snapshots[row.dest].block!=0{t.Fatal("actual intermediate checked map alias sample differs")}
     snapshots[row.dest]=at
    }}
   }else if pl.Kind==IRPlaceIndex{
    root,key:=indexed(entry,i.Places[0],ix.producer)
    if root==locals["a"]&&key==2{
     val,ok:=ix.producer(i.Inputs[0]);if !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2{t.Fatal("actual caller map alias ADD missing")}
     old,ok:=ix.producer(val.Inputs[0]);d,dok:=ix.producer(val.Inputs[1])
     if !ok||!dok||old.Op!=IRLoad&&old.Op!=IRMapLookup||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
        d.Op!=IRConst||d.Constant==nil||!ix.dominates(ix.positions[val.Inputs[0]],ix.positions[i.Inputs[0]])||
        !ix.dominates(ix.positions[val.Inputs[1]],ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){
      t.Fatal("actual caller arithmetic did not read its old same indexed alias")
     };n,ok:=constant.Int64Val(d.Constant);if !ok||n!=3||mutations["a"].block!=0{t.Fatal("actual caller map delta differs")};mutations["a"]=at
    }
    if root==locals["b"]&&key==1{
     v,ok:=ix.producer(i.Inputs[0]);if !ok||v.Op!=IRConst||v.Constant==nil{t.Fatal("actual caller independent alias store missing")}
     n,ok:=constant.Int64Val(v.Constant);if !ok||n!=7||mutations["b"].block!=0{t.Fatal("actual caller new-key value differs")};mutations["b"]=at
    }
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at;if len(i.Inputs)!=8{t.Fatal("actual final startup/retained/worker observation count differs")}
   want:=[]IRSymbolID{ids["firstReport"],ids["secondReport"],locals["first"],locals["second"]}
   for k,id:=range want{v,ok:=ix.producer(i.Inputs[k]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||entry.Places[v.Places[0]].Symbol!=id{t.Fatal("actual final startup or intermediate report differs")}}
   for k,row:=range []struct{id IRSymbolID;key int64}{{ids["ledger"],2},{locals["a"],1},{locals["b"],2}}{
    v,ok:=ix.producer(i.Inputs[k+4]);if !ok||len(v.Places)!=1||v.Op!=IRLoad&&v.Op!=IRMapLookup{t.Fatal("actual final alias observation missing")}
    root,key:=indexed(entry,v.Places[0],ix.producer);if root!=row.id||key!=row.key||!ix.dominates(mutations["b"],ix.positions[i.Inputs[k+4]]){t.Fatal("actual final alias key/owner/order differs")}
   }
   v,ok:=ix.producer(i.Inputs[7]);if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1||r.value(entry,v.Inputs[0]){t.Fatal("actual independent frozen-worker observation missing")}
   recv,ok:=ix.producer(v.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual worker channel receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||entry.Places[ch.Places[0]].Symbol!=locals["out"]{t.Fatal("actual observed different worker channel")}
  }
 }}
 if spawns!=1||worker==nil||prints!=1||len(snapshots)!=2||len(mutations)!=2||!ix.dominates(snapshots["first"],callAt["b"])||
    !ix.dominates(snapshots["second"],mutations["a"])||!ix.dominates(mutations["a"],mutations["b"])||!ix.dominates(mutations["b"],printAt){
  t.Fatal("actual ordered retained snapshots before next invocation and caller writes differ")
 }
 // Check the actual frozen worker reads and transports the initialized
 // separate root; the final blanket worker-global replay cannot return
 // success through its no-global early path.
 var seedValue IRValueID;var seedLoad,sendAt typedIRStaticCallablePosition;var send IRInstr
 defs:=map[IRValueID]IRInstr{};count:=0
 for _,block:=range worker.Blocks[1:]{for j,i:=range block.Instrs{
  for _,v:=range i.Results{defs[v]=i}
  if i.Op==IRLoad&&len(i.Places)==1&&worker.Places[i.Places[0]].Symbol==seed{
   count++;if len(i.Results)!=1{t.Fatal("actual worker root load differs")};seedValue=i.Results[0];seedLoad=typedIRStaticCallablePosition{block.ID,j}
  }
  if i.Op==IRChanSend{if sendAt.block!=0{t.Fatal("duplicate actual worker send")};send,sendAt=i,typedIRStaticCallablePosition{block.ID,j}}
 }}
 if count!=1||seedValue==0||sendAt.block==0||len(send.Inputs)!=2||!typedIRStaticCallableDominates(worker,seedLoad,sendAt){t.Fatal("actual frozen worker root load/send ordering missing")}
 boxed:=defs[send.Inputs[1]]
 if boxed.Op!=IRBox||len(boxed.Inputs)!=1||boxed.Inputs[0]!=seedValue{t.Fatal("actual worker did not transport its exact frozen global")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary startup/retained/frozen worker output marker missing",marker)}
 }
}
