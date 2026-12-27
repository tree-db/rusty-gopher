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

// One source contains two distinct sampled value-method roots with
// the same actual target, a no-environment literal root, fanout and
// chain copies (including a root with only copying uses), and actual
// materialized calls. The source test does not execute either backend.
func TestTypedIRImmutableCallableCopyGraphParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-copy-graph-parity","main.go"))
 if e!=nil||len(raw)!=985||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="9b79d3f96d4162be01ee259a00f0a0b7ee1acfde"{
  t.Fatal("different planned fresh immutable callable copy graph source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil||len(entry.CapturedCells)!=0||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual uncaptured ordinary owner missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{
  if slots[obj.Name()]!=0{t.Fatal("duplicate actual source local")};slots[obj.Name()]=id
 }}
 name:=func(id IRSymbolID)string{
  if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object==nil{t.Fatal("missing actual checked local",id)}
  return p.Symbols[id].Object.Name()
 }
 for _,n:=range []string{"firstRows","secondRows","owner","out","base","left","right","tail","other","twin","literal","a","b","c","r0","r1","r2","r3","o","x","y","z","s0","s1","s2","s3","so","sx","sy","sz"}{
  if slots[n]==0{t.Fatal("actual distinct source slot missing",n)}
 }
 inspect:=func()(*typedIRRegionImmediateClosureEffects,map[typedIRParentRegionSite]*IRFunction){
  t.Helper();closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.retained)!=1||len(closures.targets)!=1||len(closures.edges)!=4||
     len(closures.invocations)!=3||len(closures.captureOwners)!=0{t.Fatal("actual no-environment copied literal target/edge roster missing")}
  methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(methods)!=7||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
   t.Fatal("actual distinct sampled method roots/callsite roster missing",ok,len(methods),len(targets))
  }
  return closures,methods
 }
 closures,methods:=inspect()
 ix:=closures.indices[entry];frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if ix==nil||frame==nil{t.Fatal("actual complete source/physical graph census missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary copy graph and independent worker carrier missing",e)}
 r:=plan.region
 graphs:=map[string]*typedIRRetainedLocalCallableReceipt{}
 for _,receipt:=range closures.retained{if receipt==nil||receipt.method{t.Fatal("actual literal graph identity differs")};graphs[name(receipt.slot)]=receipt}
 for site,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||!receipt.method||receipt.owner!=site.f||receipt.formation!=(typedIRStaticCallablePosition{site.b,site.j})||
     methods[site]!=receipt.target{t.Fatal("actual method graph sample identity differs")}
  graphs[name(receipt.slot)]=receipt
 }
 base,other,literal:=graphs["base"],graphs["other"],graphs["literal"]
 if len(graphs)!=3||base==nil||other==nil||literal==nil||base.target==nil||base.target!=other.target||
    literal.target==nil||literal.target==base.target||base.formation==other.formation||base.target.Decl==nil||
    base.target.Decl.Name.Name!="Add"||base.target.Receiver==0||literal.target.Receiver!=0||literal.target.Closure==0{
  t.Fatal("actual same-target separate method samples and distinct literal differ")
 }
 for _,receipt:=range graphs{
  if receipt.owner!=entry||!r.owns(receipt.target)||len(receipt.target.Captures)+len(receipt.target.CapturedCells)!=0{t.Fatal("actual graph target not independently ordinary")}
 }
 parents:=map[string]string{"base":"","left":"base","right":"base","tail":"left","other":"","twin":"other","literal":"","a":"literal","b":"a","c":"literal"}
 resultName:=map[string]string{"base":"r0","left":"r1","right":"r2","tail":"r3","twin":"o","a":"x","b":"y","c":"z"}
 deltas:=map[string]int64{"base":2,"left":3,"right":4,"tail":5,"twin":6,"a":7,"b":9,"c":11}
 snapshotName:=map[string]string{"r0":"s0","r1":"s1","r2":"s2","r3":"s3","o":"so","x":"sx","y":"sy","z":"sz"}
 actualRows:=map[string]typedIRRetainedCallableStorage{}
 callAt:=map[string]typedIRStaticCallablePosition{};saveAt:=map[string]typedIRStaticCallablePosition{}
 constInt:=func(i IRInstr,want int64)bool{if i.Op!=IRConst||i.Constant==nil{return false};n,ok:=constant.Int64Val(i.Constant);return ok&&n==want}
 whole:=func(f *IRFunction,id IRPlaceID,want IRSymbolID,field bool)bool{
  if id==0||int(id)>=len(f.Places){return false};place:=f.Places[id]
  if !field{return place.Kind==IRPlaceSymbol&&place.Symbol==want}
  if place.Kind!=IRPlaceField||place.Parent==0||int(place.Parent)>=len(f.Places)||place.Base!=0||
     len(place.Field)!=1||place.Field[0]!=0{return false}
  root:=f.Places[place.Parent];return root.Kind==IRPlaceSymbol&&root.Symbol==want
 }
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool),want IRSymbolID,field bool,index int64)bool{
  if id==0||int(id)>=len(f.Places){return false};place:=f.Places[id]
  if place.Kind!=IRPlaceIndex||place.Base==0{return false}
  origin,ok:=produce(place.Base);key,keyOK:=produce(place.Index)
  return ok&&keyOK&&origin.Op==IRLoad&&len(origin.Places)==1&&whole(f,origin.Places[0],want,field)&&constInt(key,index)
 }
 for rootName,receipt:=range graphs{
  if len(receipt.loads)!=len(receipt.calls)||len(receipt.sites)!=len(receipt.calls)+1{t.Fatal("actual effect and terminal call roster differs")}
  formation,ok:=frame.instruction(receipt.formation)
  if !ok||len(formation.Results)!=1||!r.at(entry,receipt.formation.block,receipt.formation.index,formation)||!r.value(entry,formation.Results[0]){
   t.Fatal("actual original formation not ordinary",rootName)
  }
  if receipt.method{
   if formation.Op!=IRMethodRef||len(formation.Inputs)!=1||r.immediateMethodTarget(entry,receipt.formation.block,receipt.formation.index,formation)!=receipt.target{
    t.Fatal("actual original sampled bound method differs")
   }
   owner,ok:=ix.producer(formation.Inputs[0])
   if !ok||owner.Op!=IRLoad||len(owner.Places)!=1||!whole(entry,owner.Places[0],slots["owner"],false){t.Fatal("actual method sample did not read the original owner")}
  }else{
   g:=b.Graph.Closure(formation.Closure)
   if formation.Op!=IRMakeClosure||len(formation.Inputs)+len(formation.Places)!=0||g==nil||g.Literal==nil||
      g.Literal.Body!=receipt.target.Body||len(g.Captures)!=0||r.immediateClosureTarget(entry,receipt.formation.block,receipt.formation.index,formation)!=receipt.target{
    t.Fatal("actual independently checked capture-free literal differs")
   }
  }
  for _,row:=range receipt.storage{
   n:=name(row.slot);parent,known:=parents[n]
   if !known||actualRows[n].slot!=0||!r.slot(entry,row.slot)||!frame.census.owns(entry,row.slot)||len(row.loads)==0{
    t.Fatal("actual unique private ordinary slot missing",n)
   }
   actualRows[n]=row
   store,ok:=frame.instruction(row.store);declare,declOK:=frame.instruction(row.declaration)
   if !ok||!declOK||declare.Op!=IRDeclare||declare.Symbol!=row.slot||store.Op!=IRStore||len(store.Inputs)!=1||
      len(store.Places)!=1||!whole(entry,store.Places[0],row.slot,false)||!ix.dominates(row.declaration,row.store)||
      !r.at(entry,row.store.block,row.store.index,store)||!r.at(entry,row.declaration.block,row.declaration.index,declare)||
      !r.value(entry,store.Inputs[0])||!r.place(entry,store.Places[0]){t.Fatal("actual declaration/store custody differs",n)}
   for _,pos:=range row.loads{
    load,ok:=frame.instruction(pos)
    if !ok||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||!whole(entry,load.Places[0],row.slot,false)||
       !ix.dominates(row.store,pos)||!r.at(entry,pos.block,pos.index,load)||!r.value(entry,load.Results[0])||!r.place(entry,load.Places[0]){
     t.Fatal("actual every slot load not ordinary/owned",n)
    }
   }
   if parent==""{
    if n!=rootName||row.from!=0||row.sample!=receipt.formation||store.Inputs[0]!=formation.Results[0]{t.Fatal("actual root constructor/store differs",n)}
   }else{
    sample,ok:=frame.instruction(row.sample)
    if !ok||row.from!=slots[parent]||sample.Op!=IRLoad||len(sample.Results)!=1||len(sample.Places)!=1||
       !whole(entry,sample.Places[0],slots[parent],false)||store.Inputs[0]!=sample.Results[0]||
       ix.base.uses[sample.Results[0]].calls!=0||frame.nonInput[sample.Results[0]]||
       len(frame.inputUses[sample.Results[0]])!=1||frame.inputUses[sample.Results[0]][0]!=row.store||
       !ix.dominates(row.sample,row.store)||methods[typedIRParentRegionSite{entry,row.sample.block,row.sample.index}]!=nil||
       closures.edges[typedIRParentRegionSite{entry,row.sample.block,row.sample.index}]!=nil{t.Fatal("actual sole copy operand/store (not fake call) differs",n,parent)}
    decls:=frame.declarations[p.Symbols[row.slot].Object]
    if len(decls)!=1{t.Fatal("actual checked short local copy declaration missing")}
    rhs,ok:=ast.Unparen(decls[0].Rhs[0]).(*ast.Ident)
    if !ok||ix.base.source.Info.Uses[rhs]!=p.Symbols[slots[parent]].Object||p.SpanNode(rhs)!=sample.Span{
     t.Fatal("actual checked copy RHS object differs",n,parent)
    }
   }
  }
  for k,at:=range receipt.calls{
   loadAt:=receipt.loads[k];load,ok:=frame.instruction(loadAt);call,callOK:=frame.instruction(at)
   if !ok||!callOK||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||
      call.Op!=IRCall||call.Callee!=load.Results[0]||len(call.Results)!=1||!ix.dominates(loadAt,at){t.Fatal("actual sole materialized invocation differs")}
   n:=name(entry.Places[load.Places[0]].Symbol)
   if resultName[n]==""||callAt[n].block!=0{t.Fatal("actual terminal uses wrong slot",n)}
   if receipt.method{if r.immediateMethodTarget(entry,at.block,at.index,call)!=receipt.target||len(call.Inputs)!=1{t.Fatal("actual originally sampled method invocation differs")}}else{
    if r.immediateClosureTarget(entry,at.block,at.index,call)!=receipt.target||len(call.Inputs)!=2{t.Fatal("actual original literal invocation differs")}
    data,ok:=ix.producer(call.Inputs[0])
    if !ok||data.Op!=IRLoad||len(data.Places)!=1||!whole(entry,data.Places[0],slots["firstRows"],false){t.Fatal("actual literal copy call sampled wrong caller data")}
   }
   delta,ok:=ix.producer(call.Inputs[len(call.Inputs)-1])
   if !ok||!constInt(delta,deltas[n]){t.Fatal("actual terminal independent scalar differs",n)}
   use:=frame.inputUses[call.Results[0]]
   if len(use)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual materialized alias result use differs")}
   save,ok:=frame.instruction(use[0])
   if !ok||save.Op!=IRStore||len(save.Places)!=1||!whole(entry,save.Places[0],slots[resultName[n]],false)||!ix.dominates(at,use[0]){
    t.Fatal("actual returned alias stored to wrong caller local",n)
   }
   callAt[n]=at;saveAt[resultName[n]]=use[0]
  }
 }
 if len(actualRows)!=len(parents)||len(callAt)!=len(resultName)||len(saveAt)!=len(resultName){t.Fatal("actual complete copy/call roster differs")}
 // Independently verify original target bodies mutate the old same
 // sampled element with the actual scalar formal and return that
 // exact slice. No body executes here.
 for _,target:=range []*IRFunction{base.target,literal.target}{
  isMethod:=target==base.target;storage:=target.Receiver;index:=int64(0)
  if !isMethod{storage=target.Params[0];index=1}
  delta:=target.Params[len(target.Params)-1];defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
   if positions[v].block!=0{t.Fatal("duplicate actual target producer")};defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
  }}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  for _,block:=range target.Blocks[1:]{
   for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    at:=typedIRStaticCallablePosition{block.ID,j}
    if !indexed(target,i.Places[0],produce,storage,isMethod,index)||len(i.Inputs)!=1{t.Fatal("actual sampled target wrong data root/index")}
    val,ok:=produce(i.Inputs[0]);if !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2{t.Fatal("actual old-element ADD missing")}
    old,ok:=produce(val.Inputs[0]);d,dok:=produce(val.Inputs[1])
    if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
       d.Op!=IRLoad||len(d.Places)!=1||!whole(target,d.Places[0],delta,false)||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[0]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[1]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){t.Fatal("actual target did not use prior same indexed element and actual delta")}
    writes++
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized alias return missing")}
    v,ok:=produce(block.Term.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(target,v.Places[0],storage,isMethod){
     t.Fatal("actual returned different slice from sampled target")
    }
   }
  }
  if writes!=1||returns!=1{t.Fatal("actual target mutation/alias result roster differs")}
 }
 // Actual receiver sampling chronology, independent intermediate
 // observations before the next mutating call, then caller alias
 // writes and final post-call observation including worker transport.
 var rebind []typedIRStaticCallablePosition
 snapshots:=map[string]typedIRStaticCallablePosition{};mutations:=map[string]typedIRStaticCallablePosition{}
 workers,prints:=0,0;var printAt typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   workers++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i)||
      verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker route differs")}
   ch,ok:=ix.producer(i.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){t.Fatal("actual independent worker channel missing")}
  }
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   pl:=entry.Places[i.Places[0]]
   if whole(entry,i.Places[0],slots["owner"],true){
    v,ok:=ix.producer(i.Inputs[0]);if !ok{t.Fatal("actual owner rebind value missing")}
    if len(rebind)==0{
     if v.Op!=IRLoad||len(v.Places)!=1||!whole(entry,v.Places[0],slots["secondRows"],false){t.Fatal("actual second method sample owner source wrong")}
    }else if len(rebind)!=1||v.Op!=IRComposite{t.Fatal("actual final separate owner rebind wrong")}
    rebind=append(rebind,at)
   }
   if pl.Kind==IRPlaceSymbol{
    for result,snap:=range snapshotName{if pl.Symbol==slots[snap]{
     v,ok:=ix.producer(i.Inputs[0]);index:=int64(0);if result=="x"||result=="y"||result=="z"{index=1}
     if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],ix.producer,slots[result],false,index)||
        snapshots[snap].block!=0||!ix.dominates(saveAt[result],ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){t.Fatal("actual intermediate alias snapshot differs",snap)}
     snapshots[snap]=at
    }}
   }
   for _,m:=range []struct{slot string;index,delta int64}{{"x",0,2},{"y",1,1}}{
    if !indexed(entry,i.Places[0],ix.producer,slots[m.slot],false,m.index){continue}
    v,ok:=ix.producer(i.Inputs[0]);if !ok||v.Op!=IRBinary||v.Token!=token.ADD||len(v.Inputs)!=2{t.Fatal("actual caller alias ADD missing",m.slot)}
    prior,ok:=ix.producer(v.Inputs[0]);d,dok:=ix.producer(v.Inputs[1])
    if !ok||!dok||prior.Op!=IRLoad||len(prior.Places)!=1||prior.Places[0]!=i.Places[0]||!constInt(d,m.delta)||
       mutations[m.slot].block!=0||!ix.dominates(ix.positions[v.Inputs[0]],ix.positions[i.Inputs[0]])||
       !ix.dominates(ix.positions[i.Inputs[0]],at){t.Fatal("actual caller old alias mutation differs",m.slot)}
    mutations[m.slot]=at
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(i.Inputs)!=17{t.Fatal("actual final independent alias and worker observation count differs")}
   for k,n:=range []string{"s0","s1","s2","s3","so","sx","sy","sz"}{
    v,ok:=ix.producer(i.Inputs[k]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(entry,v.Places[0],slots[n],false){t.Fatal("actual intermediate report slot differs",n)}
   }
   for k,x:=range []struct{slot string;field bool;index int64}{
    {"firstRows",false,0},{"firstRows",false,1},{"secondRows",false,0},{"owner",true,0},
    {"r0",false,0},{"r3",false,1},{"z",false,0},{"z",false,1},
   }{
    v,ok:=ix.producer(i.Inputs[k+8]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||
       !indexed(entry,v.Places[0],ix.producer,slots[x.slot],x.field,x.index)||!ix.dominates(mutations["y"],ix.positions[i.Inputs[k+8]]){
     t.Fatal("actual final caller alias/root/index differs",x.slot,x.index)
    }
   }
   v,ok:=ix.producer(i.Inputs[16])
   if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1||r.value(entry,v.Inputs[0]){t.Fatal("actual independent worker observation differs")}
   recv,ok:=ix.producer(v.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual worker receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){t.Fatal("actual worker channel observation differs")}
  }
 }}
 if len(rebind)!=2||!ix.dominates(base.formation,rebind[0])||!ix.dominates(rebind[0],other.formation)||
    !ix.dominates(other.formation,rebind[1])||!ix.dominates(rebind[1],callAt["base"])||
    len(snapshots)!=8||len(mutations)!=2||workers!=1||prints!=1{t.Fatal("actual two distinct sample/alias chronology differs")}
 order:=[]string{"base","left","right","tail","twin","a","b","c"}
 for k,n:=range order{
  sample:=snapshots[snapshotName[resultName[n]]]
  if !ix.dominates(callAt[n],sample)||k+1<len(order)&&!ix.dominates(sample,callAt[order[k+1]]){t.Fatal("actual snapshot must be before next mutating invocation",n)}
 }
 if !ix.dominates(snapshots["sz"],mutations["x"])||!ix.dominates(mutations["x"],mutations["y"])||
    !ix.dominates(mutations["y"],printAt){t.Fatal("actual caller mutation chronology differs")}

 // A different already initialized same-signature method sample can
 // be loaded with verifier-valid physical IR at the copy site. It
 // must not obtain the original checked destination's source origin.
 twin:=actualRows["twin"];sample,ok:=frame.instruction(twin.sample)
 if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!ix.dominates(actualRows["base"].store,twin.sample)||
    p.Symbols[slots["base"]].Type!=p.Symbols[slots["other"]].Type{t.Fatal("actual wrong-root mutation preconditions missing")}
 id:=sample.Places[0];oldPlace:=entry.Places[id];mutant:=oldPlace;mutant.Symbol=slots["base"];entry.Places[id]=mutant
 restore:=func(){entry.Places[id]=oldPlace;if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual original copy graph did not restore",err)}}
 if err:=verifyTypedIR(p);err!=nil{restore();t.Fatal("wrong same-signature copy root must remain verifier-valid",err)}
 mutantClosures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||mutantClosures==nil{restore();t.Fatal("unrelated literal receipt should remain valid in method-copy mutation")}
 bad,badTargets,ok:=typedIRRegionImmediateMethodsWithClosures(b,mutantClosures)
 if ok||bad!=nil||badTargets!=nil{restore();t.Fatal("wrong actual method sample accepted under same source span/type")}
 restore();inspect()
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary copy graph/shared worker marker missing",marker)}
 }
}

// Refuse every adjacent legal use that no longer belongs to a single
// immutable wholly private materialized copy graph. The pre-existing
// singleton source paths keep their own independent tests.
func TestTypedIRImmutableCallableCopyGraphBoundaries(t *testing.T){
 rows:=[]struct{name,source string;worker bool;method bool}{
  {"rebound-destination",`package main
func worker(out chan any){out<-uint16(1)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{return v};g:=f;g=func(v []int)[]int{v[0]++;return v};out:=make(chan any,1);go worker(out);println(g(rows)[0],(<-out).(uint16))}
`,false,false},
  {"copied-formal-escape",`package main
func worker(out chan any){out<-uint16(1)}
func apply(f func([]int)[]int,v []int)[]int{return f(v)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};g:=f;out:=make(chan any,1);go worker(out);println(apply(g,rows)[0],(<-out).(uint16))}
`,false,false},
  {"copied-address-escape",`package main
func worker(out chan any){out<-uint16(1)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};g:=f;p:=&g;out:=make(chan any,1);go worker(out);println((*p)(rows)[0],(<-out).(uint16))}
`,false,false},
  {"reentered-copy-initialization",`package main
func worker(out chan any){out<-uint16(1)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{g:=f;sum+=g(rows)[0]};println(sum,(<-out).(uint16))}
`,false,false},
  {"captured-root-copy",`package main
func worker(out chan any){out<-uint16(1)}
func main(){rows:=[]int{2};f:=func()[]int{rows[0]++;return rows};g:=f;out:=make(chan any,1);go worker(out);println(g()[0],(<-out).(uint16))}
`,false,false},
  {"copied-method-discarded-result",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func worker(out chan any){out<-uint16(1)}
func main(){t:=T{V:[]int{2}};f:=t.Add;g:=f;out:=make(chan any,1);go worker(out);g(3);println(t.V[0],(<-out).(uint16))}
`,false,true},
  {"worker-copy-stays-independent",`package main
func worker(out chan any){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};g:=f;out<-uint16(g(rows)[0])}
func main(){m:=map[int]int{1:4};out:=make(chan any,1);go worker(out);m[1]++;println(m[1],(<-out).(uint16))}
`,true,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if row.name=="copied-formal-escape"{
   // This unchanged legal source is now the intentionally admitted
   // first callable literal transfer, not an escaping consumer.
   if !ok||closures==nil||len(closures.retained)!=1{t.Fatal("actual formerly refused copied literal formal missing")}
   entry:=p.Function(p.Entry);region:=prepareTypedIRParentRegion(p,q,true)
   if entry==nil||region==nil{t.Fatal("actual copied literal formal lost ordinary region")}
   for target,receipt:=range closures.retained{
    if target==nil||receipt==nil||receipt.owner!=entry||receipt.method||receipt.target!=target||
       len(receipt.storage)!=2||receipt.storage[1].from!=receipt.storage[0].slot||receipt.transfer==nil||
       !region.owns(target)||!region.slot(entry,receipt.storage[0].slot)||!region.slot(entry,receipt.storage[1].slot){
     t.Fatal("actual copied origin/transfer ordinary custody differs")
    }
    edge:=receipt.transfer
    if edge.helper==nil||len(edge.helper.Params)!=2||edge.argument!=0||edge.formal!=edge.helper.Params[0]||
       edge.graph==nil||len(edge.graph.calls)!=1||!region.owns(edge.helper){t.Fatal("actual copied literal helper ABI/terminal differs")}
   }
   plan,e:=prepareTypedIRSharedPointers(p,q)
   if e!=nil||plan==nil||plan.region==nil{t.Fatal("actual copied literal formal shared cut differs",e)}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
   return
  }
  if row.method{
   if !ok||closures==nil{t.Fatal("actual independent no-closure roster differs")}
   methods,targets,pass:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if pass||methods!=nil||targets!=nil{t.Fatal("discarded method copy unexpectedly certified")}
  }else if row.worker{
   if !ok||closures==nil||len(closures.retained)!=1{t.Fatal("actual checked worker-local source graph missing before independent ownership refusal")}
   for _,receipt:=range closures.retained{if receipt==nil||len(receipt.storage)!=2||receipt.owner==p.Function(p.Entry){t.Fatal("actual worker copy source graph shape differs")}}
  }else if ok||closures!=nil{t.Fatal("unproved copied callable source unexpectedly certified")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved or worker-local copy gained ordinary parent region")}
  plan,_:=prepareTypedIRSharedPointers(p,q);if plan!=nil&&plan.region!=nil{t.Fatal("unproved copy gained mixed ordinary carrier")}
 })}
}

// An explicit checked init is not the synthetic InitOwner. Its
// otherwise valid copied local shape must stay outside the new
// copy authority; the independent existing retained-init singleton
// source receipt and final startup refusal tests remain unchanged.
func TestTypedIRImmutableCallableCopyExplicitInitBoundary(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
var ledger=[]int{2}
var report int
func init(){f:=func(v []int)[]int{v[0]++;return v};g:=f;report=g(ledger)[0]}
func worker(out chan any){out<-uint16(1)}
func main(){out:=make(chan any,1);go worker(out);println(report,(<-out).(uint16))}
`)
 if len(p.Packages[1].InitFuncs)!=1{t.Fatal("actual explicit startup roster missing")}
 owner:=p.Function(p.Packages[1].InitFuncs[0])
 if owner==nil||owner.InitOwner||owner.Closure!=0||owner.Decl==nil||owner.Decl.Name==nil||
    owner.Decl.Name.Name!="init"||owner.Receiver!=0{t.Fatal("actual explicit init differs from synthetic startup owner")}
 ix:=newTypedIRStaticCallableIndex(b,owner,newTypedIRRecursiveMethodFileIndex(p))
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual explicit init local source/physical census missing")}
 var ctor IRInstr;var form typedIRStaticCallablePosition;count:=0
 for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRMakeClosure{
  count++;ctor=i;form=typedIRStaticCallablePosition{block.ID,j}
 }}}
 if count!=1{t.Fatal("actual one no-environment startup literal missing")}
 root,ok:=frame.initializeSlot(ctor,form)
 if !ok||root==nil||root.object.Name()!="f"{t.Fatal("actual otherwise valid original local formation/store absent")}
 target,sig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,ctor,form,root.rhs,root.actual)
 if !ok||target==nil||sig==nil||sig.Results().Len()!=1{t.Fatal("actual otherwise valid original no-environment constructor absent")}
 copies,terminals:=0,0
 for _,id:=range frame.roots[root.slot]{
  at:=frame.placeUses[id][0];load,ok:=frame.instruction(at)
  if !ok{t.Fatal("actual startup local use missing")}
  if load.Op==IRStore{continue}
  if load.Op!=IRLoad||len(load.Results)!=1||!frame.dominates(root.store,at)||!ix.base.uses[load.Results[0]].forbidden{
   t.Fatal("actual startup copy operand shape differs")
  }
  child,ok:=frame.initializeSlot(load,at)
  if !ok||child==nil||child.object.Name()!="g"||!types.Identical(child.actual,root.actual){t.Fatal("actual otherwise valid private startup copy slot missing")}
  rhs,ok:=child.rhs.(*ast.Ident)
  if !ok||ix.base.source.Info.Uses[rhs]!=root.object||p.SpanNode(rhs)!=load.Span||!frame.dominates(at,child.store){
   t.Fatal("actual startup copy source object/ordering differs")
  }
  copies++
  for _,place:=range frame.roots[child.slot]{
   pos:=frame.placeUses[place][0];i,ok:=frame.instruction(pos)
   if !ok{t.Fatal("actual startup copied slot use missing")}
   if i.Op==IRStore{continue}
   if i.Op!=IRLoad||len(i.Results)!=1||!frame.dominates(child.store,pos){t.Fatal("actual otherwise valid copied startup invocation load missing")}
   use:=ix.base.uses[i.Results[0]];invocation:=typedIRStaticCallablePosition{use.block,use.index}
   expr,source,_,ok:=ix.base.sourceLookup(use.consumer.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||source!=ix.base.source||use.forbidden||use.calls!=1||use.consumer.Callee!=i.Results[0]||
      !typedIRRetainedMaterializedInvocation(frame,target,sig,expr.(*ast.CallExpr),use.consumer,pos,invocation){
    t.Fatal("actual otherwise valid materialized startup terminal differs")
   }
   terminals++
  }
 }
 if copies!=1||terminals!=1{t.Fatal("actual immutable explicit startup copy/call roster missing")}
 if receipt,ok:=frame.proveLocalCallable(ctor,form,typedIRRetainedCapturefreeLiteralConstructor,typedIRRetainedCapturefreeLiteralInvocation);ok||receipt!=nil{
  t.Fatal("explicit startup acquired new copied-callable authority")
 }
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("explicit startup copy escaped source scope")}
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("explicit startup copy acquired ordinary parent region")}
}
