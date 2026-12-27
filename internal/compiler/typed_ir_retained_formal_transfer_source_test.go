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

// A local immutable copy actually crosses a checked direct private
// helper's first formal. Both caller samples use the same concrete
// method target but distinct sampled receiver data; the helper's
// immutable formal/local copy graph and terminal calls preserve only
// the original transferred sample. No application executes here.
func TestTypedIRRetainedFormalTransferParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-formal-transfer-parity","main.go"))
 if e!=nil||len(raw)!=932||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="b656eb9e47c43ed672456decb171f1e78cf87b66"{
  t.Fatal("different planned fresh immutable formal transfer source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil||len(entry.CapturedCells)!=0||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual ordinary caller missing")}
 locals:=func(f *IRFunction)map[string]IRSymbolID{
  t.Helper();out:=map[string]IRSymbolID{}
  for _,id:=range f.Locals{if ob,ok:=p.Symbols[id].Object.(*types.Var);ok{
   if out[ob.Name()]!=0{t.Fatal("duplicate actual local",ob.Name())};out[ob.Name()]=id
  }}
  return out
 }
 name:=func(id IRSymbolID)string{
  if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object==nil{t.Fatal("actual source object missing",id)}
  return p.Symbols[id].Object.Name()
 }
 slots:=locals(entry)
 for _,n:=range []string{"rows","otherRows","owner","otherOwner","out","root","copyA","copyB","wrong","alt","before","pre","a","b","c","first","second","z","snapz"}{
  if slots[n]==0{t.Fatal("actual distinct caller local missing",n)}
 }
 inspect:=func()(*typedIRRegionImmediateClosureEffects,map[typedIRParentRegionSite]*IRFunction){
  t.Helper();closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual independent no-literal roster differs")}
  methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(methods)!=7||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
   t.Fatal("actual distinct sampled bound roots and separate terminal effects differ",ok,len(methods),len(targets))
  }
  return closures,methods
 }
 closures,methods:=inspect()
 files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);census:=newTypedIRRetainedMethodCensus(p)
 frame:=newTypedIRRetainedMethodFrame(ix,census)
 if frame==nil{t.Fatal("actual caller source/physical census missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary transferred graph/shared worker missing",e)}
 r:=plan.region
 graphs:=map[string]*typedIRRetainedLocalCallableReceipt{}
 for site,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||!receipt.method||receipt.owner!=entry||receipt.formation!=(typedIRStaticCallablePosition{site.b,site.j})||
     methods[site]!=receipt.target{t.Fatal("actual original method graph formation identity differs")}
  graphs[name(receipt.slot)]=receipt
 }
 root,other:=graphs["root"],graphs["wrong"]
 if len(graphs)!=2||root==nil||other==nil||root.transfer==nil||other.transfer!=nil||
    root.target==nil||root.target!=other.target||root.target.Receiver==0||root.target.Decl==nil||len(root.target.Params)!=1||len(root.target.Results)!=1||
    root.target.Decl.Name.Name!="Add"||root.formation==other.formation||len(root.storage)!=3||len(other.storage)!=2||
    len(root.calls)!=1||len(other.calls)!=1||!r.owns(root.target){t.Fatal("actual distinct same-target receiver samples/transfer graph differs")}
 target:=root.target;edge:=root.transfer;helper:=edge.helper;hg:=edge.graph
 if edge.caller!=entry||helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="apply"||helper.Receiver!=0||helper.Closure!=0||
    len(helper.Captures)+len(helper.CapturedCells)!=0||len(helper.Params)!=4||len(helper.Results)!=5||edge.formal!=helper.Params[0]||
    hg==nil||hg.transfer!=nil||len(hg.storage)!=3||len(hg.calls)!=3||len(hg.loads)!=3||
    !r.owns(helper)||r.mixed[helper]{t.Fatal("actual independently wholly ordinary helper formal graph differs")}
 hi:=newTypedIRStaticCallableIndex(b,helper,files)
 if hi==nil{t.Fatal("actual helper checked source/physical index missing")}
 hf:=newTypedIRRetainedMethodFrame(hi,census);hs:=locals(helper)
 if hf==nil{t.Fatal("actual helper source/physical slot census missing")}
 for _,n:=range []string{"l","tail","one","two","three","s1","s2"}{if hs[n]==0{t.Fatal("actual helper local missing",n)}}
 integer:=func(i IRInstr,want int64)bool{if i.Op!=IRConst||i.Constant==nil{return false};n,ok:=constant.Int64Val(i.Constant);return ok&&n==want}
 whole:=func(f *IRFunction,id IRPlaceID,want IRSymbolID,field bool)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  if !field{return pl.Kind==IRPlaceSymbol&&pl.Symbol==want&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0}
  if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Base!=0||len(pl.Field)!=1||pl.Field[0]!=0{return false}
  parent:=f.Places[pl.Parent];return parent.Kind==IRPlaceSymbol&&parent.Symbol==want
 }
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool),want IRSymbolID,field bool,key int64)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  if pl.Kind!=IRPlaceIndex||pl.Base==0{return false}
  base,ok:=produce(pl.Base);ix,k:=produce(pl.Index)
  return ok&&k&&base.Op==IRLoad&&len(base.Places)==1&&whole(f,base.Places[0],want,field)&&integer(ix,key)
 }
 // Authenticate actual stores, copy RHS checked object, and every
 // physical load for each independent frame, including the real
 // input ABI formal rather than a fake initializing local store.
 checkRows:=func(f *IRFunction,x *typedIRRetainedMethodFrame,rows []typedIRRetainedCallableStorage,expected map[string]string,formal IRSymbolID,formation typedIRStaticCallablePosition)map[string]typedIRRetainedCallableStorage{
  t.Helper();out:=map[string]typedIRRetainedCallableStorage{}
  for k,row:=range rows{
   n:=name(row.slot);parent,ok:=expected[n]
   if !ok||out[n].slot!=0||len(row.loads)==0{t.Fatal("actual unique graph row differs",n)}
   out[n]=row
   if row.formal{
    zero:=typedIRStaticCallablePosition{}
    if k!=0||row.slot!=formal||row.from!=0||row.sample!=zero||row.declaration!=zero||row.store!=zero||
       census.owns(f,row.slot)||len(x.symbolEffects[row.slot])!=0{t.Fatal("actual formal is not independently initialized by exact incoming ABI")}
   }else{
    if !census.owns(f,row.slot){t.Fatal("actual copied whole private local missing",n)}
    dec,ok:=x.instruction(row.declaration);store,sok:=x.instruction(row.store)
    if !ok||!sok||dec.Op!=IRDeclare||dec.Symbol!=row.slot||store.Op!=IRStore||len(store.Inputs)!=1||len(store.Places)!=1||
       !whole(f,store.Places[0],row.slot,false)||!x.dominates(row.declaration,row.store){t.Fatal("actual exact local initializing store differs",n)}
    if f==entry&&(!r.slot(f,row.slot)||!r.at(f,row.store.block,row.store.index,store)||!r.place(f,store.Places[0])||!r.value(f,store.Inputs[0])){
     t.Fatal("actual caller local storage not ordinary",n)
    }
    if parent==""{
     form,ok:=x.instruction(formation)
     if !ok||row.from!=0||row.sample!=formation||form.Op!=IRMethodRef||len(form.Results)!=1||store.Inputs[0]!=form.Results[0]{
      t.Fatal("actual original sampled constructor/store differs",n)
     }
    }else{
     prev:=out[parent];sample,ok:=x.instruction(row.sample)
     if prev.slot==0||row.from!=prev.slot||!ok||sample.Op!=IRLoad||len(sample.Results)!=1||len(sample.Places)!=1||
        !whole(f,sample.Places[0],prev.slot,false)||store.Inputs[0]!=sample.Results[0]||!x.dominates(row.sample,row.store)||
        x.nonInput[sample.Results[0]]||len(x.inputUses[sample.Results[0]])!=1||x.inputUses[sample.Results[0]][0]!=row.store||
        methods[typedIRParentRegionSite{f,row.sample.block,row.sample.index}]!=nil{t.Fatal("actual real copied load (not fake call) differs",n,parent)}
     decls:=x.declarations[p.Symbols[row.slot].Object]
     if len(decls)!=1{t.Fatal("actual checked copy declaration missing")}
     rhs,ok:=ast.Unparen(decls[0].Rhs[0]).(*ast.Ident)
     if !ok||x.index.base.source.Info.Uses[rhs]!=p.Symbols[prev.slot].Object||p.SpanNode(rhs)!=sample.Span{t.Fatal("actual exact original copy RHS differs",n)}
    }
   }
   for _,pos:=range row.loads{
    load,ok:=x.instruction(pos)
    if !ok||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||!whole(f,load.Places[0],row.slot,false)||
       !row.formal&&!x.dominates(row.store,pos){t.Fatal("actual exact whole graph load differs",n)}
    if f==entry&&(!r.at(f,pos.block,pos.index,load)||!r.value(f,load.Results[0])||!r.place(f,load.Places[0])){
     t.Fatal("actual caller graph load not ordinary",n)
    }
   }
  }
  if len(out)!=len(expected){t.Fatal("actual complete graph rows differ",out)}
  return out
 }
 callerRows:=checkRows(entry,frame,root.storage,map[string]string{"root":"","copyA":"root","copyB":"copyA"},0,root.formation)
 otherRows:=checkRows(entry,frame,other.storage,map[string]string{"wrong":"","alt":"wrong"},0,other.formation)
 helperRows:=checkRows(helper,hf,hg.storage,map[string]string{"f":"","l":"f","tail":"l"},edge.formal,typedIRStaticCallablePosition{})
 if helperRows["f"].slot!=edge.formal||!helperRows["f"].formal{t.Fatal("actual formal graph root identity differs")}
 for _,row:=range []struct{receipt *typedIRRetainedLocalCallableReceipt;sample string}{{root,"owner"},{other,"otherOwner"}}{
  at:=row.receipt.formation;i:=entry.Blocks[at.block].Instrs[at.index]
  if i.Op!=IRMethodRef||len(i.Inputs)!=1||r.immediateMethodTarget(entry,at.block,at.index,i)!=target{t.Fatal("actual original method formation not ordinary")}
  receiver,ok:=ix.producer(i.Inputs[0])
  if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||!whole(entry,receiver.Places[0],slots[row.sample],false){t.Fatal("actual independently sampled receiver differs",row.sample)}
 }
 transferCall:=entry.Blocks[edge.call.block].Instrs[edge.call.index];transferLoad:=entry.Blocks[edge.load.block].Instrs[edge.load.index]
 selected,ok:=typedIRRegionDirectTarget(b,entry,transferCall)
 if !ok||selected!=helper||transferCall.Op!=IRCall||transferCall.Callee!=0||len(transferCall.Inputs)!=4||len(transferCall.Results)!=5||
    transferLoad.Op!=IRLoad||len(transferLoad.Results)!=1||len(transferLoad.Places)!=1||!whole(entry,transferLoad.Places[0],slots["copyA"],false)||
    transferCall.Inputs[0]!=transferLoad.Results[0]||methods[typedIRParentRegionSite{entry,edge.call.block,edge.call.index}]!=nil||
    !r.at(entry,edge.call.block,edge.call.index,transferCall)||!r.value(entry,transferCall.Inputs[0]){
  t.Fatal("actual real checked direct helper transfer or original copied source differs")
 }
 expr,src,_,ok:=ix.base.sourceLookup(transferCall.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||src!=ix.base.source{t.Fatal("actual checked direct transfer source missing")}
 actualCall:=expr.(*ast.CallExpr);formalArg,ok:=ast.Unparen(actualCall.Args[0]).(*ast.Ident)
 if !ok||src.Info.Uses[formalArg]!=p.Symbols[slots["copyA"]].Object||p.SpanNode(formalArg)!=transferLoad.Span{t.Fatal("actual transferred original checked local differs")}
 for k,want:=range []int64{3,4,5}{v,ok:=ix.producer(transferCall.Inputs[k+1]);if !ok||!integer(v,want){t.Fatal("actual ordered data argument differs")}}
 // This checked direct helper has no callee value or deferred
 // conversions. The existing indirect wrapper must still refuse it,
 // while the common physical tail accounts for its exact final data
 // argument. An earlier endpoint would leave real argument rows
 // unaccounted for; a purported different invocation is not physical.
 finalArgument:=ix.positions[transferCall.Inputs[len(transferCall.Inputs)-1]]
 alteredCall:=transferCall;alteredCall.Symbol=target.Symbol
 if typedIRExplicitSameBlockArgumentTail(ix,finalArgument,edge.call,nil)||
    !typedIRCheckedSameBlockInvocationConversionTail(ix,finalArgument,edge.call,nil,transferCall)||
    typedIRCheckedSameBlockInvocationConversionTail(ix,edge.load,edge.call,nil,transferCall)||
    typedIRCheckedSameBlockInvocationConversionTail(ix,finalArgument,edge.call,nil,alteredCall){
  t.Fatal("exact verified direct invocation tail or retained indirect boundary differs")
 }
 incoming:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if i.Symbol==helper.Symbol{
  incoming++;if f!=entry||(typedIRStaticCallablePosition{block.ID,j})!=edge.call||i.Op!=IRCall||i.Callee!=0{t.Fatal("actual unaccounted incoming helper edge")}
 }}}}
 if incoming!=1{t.Fatal("actual sole incoming helper edge differs")}
 callerCalls:=map[string]typedIRStaticCallablePosition{};callerStores:=map[string]typedIRStaticCallablePosition{}
 for _,one:=range []struct{receipt *typedIRRetainedLocalCallableReceipt;slot,result string;n int64}{{root,"copyB","before",2},{other,"alt","z",6}}{
  at:=one.receipt.calls[0];la:=one.receipt.loads[0];call:=entry.Blocks[at.block].Instrs[at.index];load:=entry.Blocks[la.block].Instrs[la.index]
  if call.Op!=IRCall||len(call.Results)!=1||len(call.Inputs)!=1||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||
     !whole(entry,load.Places[0],slots[one.slot],false)||load.Results[0]!=call.Callee||!ix.dominates(la,at)||
     r.immediateMethodTarget(entry,at.block,at.index,call)!=target{t.Fatal("actual distinct local terminal target differs",one.slot)}
  arg,ok:=ix.producer(call.Inputs[0]);if !ok||!integer(arg,one.n){t.Fatal("actual local terminal scalar differs")}
  use:=frame.inputUses[call.Results[0]];if len(use)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual local terminal alias use differs")}
  save,ok:=frame.instruction(use[0])
  if !ok||save.Op!=IRStore||len(save.Places)!=1||!whole(entry,save.Places[0],slots[one.result],false)||!ix.dominates(at,use[0]){
   t.Fatal("actual terminal result caller alias differs",one.result)
  }
  callerCalls[one.slot]=at;callerStores[one.result]=use[0]
 }
 for k,n:=range []string{"a","b","c","first","second"}{
  use:=frame.inputUses[transferCall.Results[k]];if len(use)!=1||frame.nonInput[transferCall.Results[k]]{t.Fatal("actual helper materialized result use differs",n)}
  save,ok:=frame.instruction(use[0]);if !ok||save.Op!=IRStore||len(save.Places)!=1||!whole(entry,save.Places[0],slots[n],false)||!ix.dominates(edge.call,use[0]){
   t.Fatal("actual caller helper result storage differs",n)
  };callerStores[n]=use[0]
 }
 helperCall:=map[string]typedIRStaticCallablePosition{};helperSave:=map[string]typedIRStaticCallablePosition{}
 formals:=map[string]IRSymbolID{"l":helper.Params[1],"f":helper.Params[2],"tail":helper.Params[3]}
 result:=map[string]string{"l":"one","f":"two","tail":"three"}
 for k,at:=range hg.calls{
  la:=hg.loads[k];call:=helper.Blocks[at.block].Instrs[at.index];load:=helper.Blocks[la.block].Instrs[la.index]
  if call.Op!=IRCall||len(call.Results)!=1||len(call.Inputs)!=1||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||
     call.Callee!=load.Results[0]||!hi.dominates(la,at)||methods[typedIRParentRegionSite{helper,at.block,at.index}]!=target{
   t.Fatal("actual helper terminal source target differs")
  }
  n:=name(helper.Places[load.Places[0]].Symbol)
  arg,ok:=hi.producer(call.Inputs[0]);if result[n]==""||helperCall[n].block!=0||!ok||arg.Op!=IRLoad||len(arg.Places)!=1||
     !whole(helper,arg.Places[0],formals[n],false){t.Fatal("actual helper exact scalar formal differs",n)}
  use:=hf.inputUses[call.Results[0]];if len(use)!=1||hf.nonInput[call.Results[0]]{t.Fatal("actual helper terminal alias use missing")}
  save,ok:=hf.instruction(use[0]);if !ok||save.Op!=IRStore||len(save.Places)!=1||!whole(helper,save.Places[0],hs[result[n]],false)||!hi.dominates(at,use[0]){
   t.Fatal("actual helper terminal returned alias differs",n)
  };helperCall[n]=at;helperSave[result[n]]=use[0]
 }
 if len(helperCall)!=3{t.Fatal("actual complete helper terminal roster missing")}
 // Actual helper snapshots precede the NEXT mutating invocation,
 // not merely its later result-store, and the helper returns those
 // scalar values and the three actual materialized alias headers.
 helperSnapshots:=map[string]typedIRStaticCallablePosition{};returns:=0
 for _,block:=range helper.Blocks[1:]{
  for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   for _,pair:=range []struct{alias,snap,next string}{{"one","s1","f"},{"two","s2","tail"}}{
    if !whole(helper,i.Places[0],hs[pair.snap],false){continue}
    v,ok:=hi.producer(i.Inputs[0]);at:=typedIRStaticCallablePosition{block.ID,j};position:=hi.positions[i.Inputs[0]]
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(helper,v.Places[0],hi.producer,hs[pair.alias],false,0)||
       !hi.dominates(helperSave[pair.alias],position)||!hi.dominates(position,at)||!hi.dominates(at,helperCall[pair.next])||
       helperSnapshots[pair.snap].block!=0{t.Fatal("actual independently ordered helper snapshot differs",pair.snap)}
    helperSnapshots[pair.snap]=at
   }
  }}
  if block.Term.Kind==IRReturn{
   returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=5{t.Fatal("actual helper materialized alias/scalar return shape differs")}
   at:=typedIRStaticCallablePosition{block.ID,len(block.Instrs)}
   for k,n:=range []string{"one","two","three","s1","s2"}{
    v,ok:=hi.producer(block.Term.Inputs[k]);pos:=hi.positions[block.Term.Inputs[k]];prev:=helperSave[n];if k>=3{prev=helperSnapshots[n]}
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(helper,v.Places[0],hs[n],false)||
       !hi.dominates(prev,pos)||!hi.dominates(pos,at){t.Fatal("actual helper returned different alias or snapshot",n)}
   }
  }
 }
 if len(helperSnapshots)!=2||returns!=1{t.Fatal("actual complete ordered helper snapshots/returns missing")}
 // The actual selected target updates the old same indexed sampled
 // slice element and returns its header, for both distinct samples.
 defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
 for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
  if positions[v].block!=0{t.Fatal("duplicate target producer")};defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
 }}}
 produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
 writes,targetReturns:=0,0
 for _,block:=range target.Blocks[1:]{
  for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   at:=typedIRStaticCallablePosition{block.ID,j};if len(i.Inputs)!=1||!indexed(target,i.Places[0],produce,target.Receiver,true,0){t.Fatal("actual target sampled slice index differs")}
   v,ok:=produce(i.Inputs[0]);if !ok||v.Op!=IRBinary||v.Token!=token.ADD||len(v.Inputs)!=2{t.Fatal("actual target ADD missing")}
   old,ok:=produce(v.Inputs[0]);d,dok:=produce(v.Inputs[1])
   if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
      d.Op!=IRLoad||len(d.Places)!=1||!whole(target,d.Places[0],target.Params[0],false)||
      !typedIRStaticCallableDominates(target,positions[v.Inputs[0]],positions[i.Inputs[0]])||
      !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){t.Fatal("actual target old same-place value and checked scalar differ")}
   writes++
  }}
  if block.Term.Kind==IRReturn{
   targetReturns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual target materialized alias return missing")}
   v,ok:=produce(block.Term.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(target,v.Places[0],target.Receiver,true){
    t.Fatal("actual target returned different sampled header")
   }
  }
 }
 if writes!=1||targetReturns!=1{t.Fatal("actual original target mutation/return roster differs")}
 var rebind,printAt typedIRStaticCallablePosition;snapshots:=map[string]typedIRStaticCallablePosition{}
 mutations:=map[string]typedIRStaticCallablePosition{};workers,prints:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   workers++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i)||
      verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker route differs")}
   ch,ok:=ix.producer(i.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){t.Fatal("actual worker same channel differs")}
  }
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   if whole(entry,i.Places[0],slots["owner"],true){
    v,ok:=ix.producer(i.Inputs[0]);if !ok||v.Op!=IRComposite||rebind.block!=0{t.Fatal("actual independently rebound owner differs")};rebind=at
   }
   for _,pair:=range []struct{alias,snap string}{{"before","pre"},{"z","snapz"}}{
    if !whole(entry,i.Places[0],slots[pair.snap],false){continue}
    v,ok:=ix.producer(i.Inputs[0]);pos:=ix.positions[i.Inputs[0]]
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],ix.producer,slots[pair.alias],false,0)||
       snapshots[pair.snap].block!=0||!ix.dominates(callerStores[pair.alias],pos)||!ix.dominates(pos,at){t.Fatal("actual independent caller snapshot differs",pair.snap)}
    snapshots[pair.snap]=at
   }
   for _,m:=range []struct{name string;key,delta int64}{{"a",1,4},{"c",0,2}}{
    if !indexed(entry,i.Places[0],ix.producer,slots[m.name],false,m.key){continue}
    val,ok:=ix.producer(i.Inputs[0]);if !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2{t.Fatal("actual caller alias ADD missing")}
    old,ok:=ix.producer(val.Inputs[0]);d,dok:=ix.producer(val.Inputs[1])
    if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||!integer(d,m.delta)||
       mutations[m.name].block!=0||!ix.dominates(callerStores[m.name],ix.positions[val.Inputs[0]])||
       !ix.dominates(ix.positions[val.Inputs[0]],ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){
     t.Fatal("actual caller old returned alias mutation differs",m.name)
    };mutations[m.name]=at
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at;if len(i.Inputs)!=13{t.Fatal("actual final caller alias/snapshot/worker observation count differs")}
   for k,n:=range []string{"pre","first","second","snapz"}{
    v,ok:=ix.producer(i.Inputs[k]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(entry,v.Places[0],slots[n],false){t.Fatal("actual final scalar snapshot source differs",n)}
   }
   for k,row:=range []struct{name string;field bool;index int64}{
    {"rows",false,0},{"rows",false,1},{"before",false,0},{"a",false,0},{"b",false,1},{"c",false,0},{"otherRows",false,0},{"owner",true,0},
   }{
    v,ok:=ix.producer(i.Inputs[k+4]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],ix.producer,slots[row.name],row.field,row.index)||
       !ix.dominates(mutations["c"],ix.positions[i.Inputs[k+4]]){t.Fatal("actual final caller post-mutation alias root differs",row.name)}
   }
   v,ok:=ix.producer(i.Inputs[12]);if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1||r.value(entry,v.Inputs[0]){t.Fatal("actual independent worker observation missing")}
   recv,ok:=ix.producer(v.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual independent worker receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){t.Fatal("actual worker observation different channel")}
  }
 }}
 if rebind.block==0||len(snapshots)!=2||len(mutations)!=2||workers!=1||prints!=1||
    !ix.dominates(root.formation,rebind)||!ix.dominates(other.formation,rebind)||!ix.dominates(rebind,callerCalls["copyB"])||
    !ix.dominates(snapshots["pre"],edge.load)||!ix.dominates(edge.call,callerCalls["alt"])||
    !ix.dominates(snapshots["snapz"],mutations["a"])||!ix.dominates(mutations["a"],mutations["c"])||!ix.dominates(mutations["c"],printAt){
  t.Fatal("actual distinct sampled owner/caller before and after transfer chronology differs")
 }
 // Same concrete method target and exact signature, but wrong
 // independently sampled receiver. The other already initialized
 // local may be loaded with valid IR; it cannot borrow the checked
 // actual direct helper argument's origin.
 if !ix.dominates(otherRows["alt"].store,edge.load)||p.Symbols[callerRows["copyA"].slot].Type!=p.Symbols[otherRows["alt"].slot].Type{
  t.Fatal("actual wrong sampled transfer mutation preconditions missing")
 }
 place:=transferLoad.Places[0];oldPlace:=entry.Places[place];mutant:=oldPlace;mutant.Symbol=otherRows["alt"].slot;entry.Places[place]=mutant
 restore:=func(){entry.Places[place]=oldPlace;if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original transfer graph failed to restore",e)}}
 if e:=verifyTypedIR(p);e!=nil{restore();t.Fatal("wrong same-target/signature transfer must remain verifier-valid",e)}
 mc,ok:=prepareTypedIRRegionImmediateClosures(b);if !ok||mc==nil{restore();t.Fatal("unrelated literal census changed")}
 bad,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,mc)
 if ok||bad!=nil||targets!=nil{restore();t.Fatal("wrong actual sampled callable transfer acquired formal authority")}
 restore();inspect()
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary formal transfer/shared worker marker missing",marker)}
 }
}

// Adjacent legal transfers that lack this exact complete source
// origin/corridor or independent ordinary ownership stay refused.
func TestTypedIRRetainedFormalTransferBoundaries(t *testing.T){
 cases:=[]struct{name,source string;worker bool}{
  {"later-callable-formal",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(n int,f func(int)int)int{return f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);println(apply(3,g),(<-out).(uint16))}
`,false},
  {"multiple-incoming-direct-helper-sites",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(f func(int)int,n int)int{return f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);a:=apply(g,3);b:=apply(g,4);println(a,b,(<-out).(uint16))}
`,false},
  {"reentered-direct-transfer",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(f func(int)int,n int)int{return f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{sum+=apply(g,j)};println(sum,(<-out).(uint16))}
`,false},
  {"cross-block-transfer-arguments",`package main
type T struct{V []int}
func(t T) Add(flag bool)int{if flag{t.V[0]++};return t.V[0]}
func apply(f func(bool)int,flag bool)int{return f(flag)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));a,b:=n>0,n<9;println(apply(g,a&&b))}
`,false},
  {"formal-rebind",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(f func(int)int,n int)int{v:=f(n);f=func(x int)int{return x+1};return v+f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);println(apply(g,3),(<-out).(uint16))}
`,false},
  {"further-formal-transfer",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func inner(f func(int)int,n int)int{return f(n)}
func apply(f func(int)int,n int)int{return inner(f,n)}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);println(apply(g,3),(<-out).(uint16))}
`,false},
  {"discarded-formal-terminal-result",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(f func(int)int,n int)int{f(n);return n}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);println(apply(g,3),t.V[0],(<-out).(uint16))}
`,false},
  {"worker-formal-stays-independent",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(f func(int)int,n int)int{return f(n)}
func worker(out chan any){t:=T{V:[]int{2}};f:=t.Add;g:=f;out<-uint16(apply(g,3))}
func main(){m:=map[int]int{1:4};out:=make(chan any,1);go worker(out);m[1]++;println(m[1],(<-out).(uint16))}
`,true},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  if row.name=="reentered-direct-transfer"{
   entry:=p.Function(p.Entry)
   index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
   frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
   if frame==nil{t.Fatal("actual reentered transfer checked source census missing")}
   sites:=0
   for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op!=IRCall||i.Callee!=0||i.Symbol==0{continue}
    helper:=p.Function(i.Symbol)
    if helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="apply"{continue}
    sites++;actual,ok:=typedIRRegionDirectTarget(b,entry,i)
    if !ok||actual!=helper||frame.once(block.ID)||len(i.Inputs)!=2{t.Fatal("actual one physical repeated direct transfer site differs")}
   }}
   if sites!=1{t.Fatal("actual repeated transfer must have exactly one physical incoming direct site")}
  }
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if row.name=="later-callable-formal"||row.name=="cross-block-transfer-arguments"{
   // These exact previously refused legal sources are the intentional
   // later-position or crossed expression scope, not a relaxation of
   // adjacent boundaries.
   argument:=1
   if row.name=="cross-block-transfer-arguments"{argument=0}
   if !ok||closures==nil{t.Fatal("actual ordinary later callable source inventory missing")}
   edges,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if !good||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
    t.Fatal("actual later callable origin and checked terminal edge differ")
   }
   for _,receipt:=range closures.retainedMethodCopies{
    if receipt==nil||receipt.transfer==nil||receipt.transfer.argument!=argument||
       receipt.transfer.helper==nil||len(receipt.transfer.helper.Params)!=2||
       receipt.transfer.formal!=receipt.transfer.helper.Params[argument]{t.Fatal("actual checked original formal ABI identity differs")}
    if row.name=="cross-block-transfer-arguments"{
     edge:=receipt.transfer
     owner:=p.Function(p.Entry)
     if receipt.owner!=owner||edge.load.block==edge.call.block||
        edge.load.block==0||edge.call.block==0{t.Fatal("actual existing first callable crosses the checked short-circuit argument")}
     index:=newTypedIRStaticCallableIndex(b,owner,newTypedIRRecursiveMethodFileIndex(p))
     call:=owner.Blocks[edge.call.block].Instrs[edge.call.index]
     if index==nil||!index.dominates(edge.load,edge.call)||len(call.Inputs)!=2||
        index.positions[call.Inputs[0]]!=edge.load||index.positions[call.Inputs[1]].block!=edge.call.block||
        index.positions[call.Inputs[1]].index!=0{t.Fatal("actual existing first callable and real merged boolean evaluation differ")}
    }
   }
   plan,e:=prepareTypedIRSharedPointers(p,q)
   if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual later formal ordinary/shared ownership missing",e)}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
   return
  }
  if ok{
   edges,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if row.worker{
    if !good||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{t.Fatal("actual independently checked worker formal source graph missing")}
   }else if good||edges!=nil||targets!=nil{t.Fatal("unproved formal transfer shape unexpectedly certified")}
  }else if row.worker||row.name!="formal-rebind"{t.Fatal("unrelated closure source inventory refused before actual formal boundary")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved or worker-local formal transfer acquired ordinary parent region")}
  plan,_:=prepareTypedIRSharedPointers(p,q);if plan!=nil&&plan.region!=nil{t.Fatal("unproved private formal transfer acquired mixed ordinary carrier")}
 })}
}
