package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// A first independently checked no-env retained literal formal
// transfer product. Same actual source proof and complete ordinary
// ownership, including the real helper transfer and its only two
// materialized terminal calls. Planned whole-command runtime fixture
// is independently source checked here, never executed by this test.
func TestTypedIRRetainedLiteralFormalTransferParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-capturefree-literal-formal-parity","main.go"))
 if e!=nil||len(raw)!=513||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="2244bdf13a12f1c326d96ceb8cb79b491c83bbfd"{
  t.Fatal("different planned fresh literal formal transfer source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil||len(entry.CapturedCells)!=0{t.Fatal("actual ordinary caller missing")}
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if ix==nil||frame==nil{t.Fatal("actual complete checked caller storage census missing")}
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var result IRSymbolID
  for _,id:=range f.Locals{if ob,ok:=p.Symbols[id].Object.(*types.Var);ok&&ob.Name()==name{
   if result!=0{t.Fatal("actual local is not unique",name)};result=id
  }}
  if result==0{t.Fatal("actual local missing",name)};return result
 }
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 number:=func(i IRInstr,want int64)bool{if i.Op!=IRConst||i.Constant==nil{return false};n,ok:=constant.Int64Val(i.Constant);return ok&&n==want}
 var ctor,direct IRInstr;var formation,invocation typedIRStaticCallablePosition
 var helper,worker *IRFunction;forms,workers,calls:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMakeClosure{forms++;ctor=i;formation=at}
  if i.Op==IRCall&&i.Symbol!=0&&i.Callee==0{
   target,ok:=typedIRRegionDirectTarget(b,entry,i)
   if ok&&target!=nil&&target.Decl!=nil&&target.Decl.Name.Name=="apply"{calls++;helper=target;direct=i;invocation=at}
  }
  if i.Op==IRGo{
   workers++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker launch differs")}
   ch,ok:=ix.producer(i.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual independent channel load differs")}
  }
 }}
 if forms!=1||calls!=1||workers!=1||helper==nil||worker==nil||helper==worker||
    len(helper.Params)!=4||len(helper.Results)!=2||len(direct.Inputs)!=4||len(direct.Results)!=2{
  t.Fatal("actual independently checked constructor/direct helper/worker roster differs")
 }
 root,ok:=frame.initializeSlot(ctor,formation)
 if !ok||root==nil||root.slot!=local(entry,"root")||!census.owns(entry,root.slot){t.Fatal("actual immutable original literal slot missing")}
 target,sig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,ctor,formation,root.rhs,root.actual)
 literal,literalOK:=root.rhs.(*ast.FuncLit);closure:=b.Graph.Closure(ctor.Closure)
 if !ok||!literalOK||target==nil||sig==nil||closure==nil||closure.Literal!=literal||target.Body!=literal.Body||
    target.Closure!=ctor.Closure||target.Receiver!=0||len(target.Captures)+len(target.CapturedCells)+len(closure.Captures)+len(ctor.Inputs)+len(ctor.Places)!=0||
    len(target.Params)!=2||sig.Params().Len()!=2||sig.Results().Len()!=1{t.Fatal("actual independently checked no-environment literal target differs")}
 var copied *typedIRRetainedSlotInitialization
 var copyIdent *ast.Ident
 for _,place:=range frame.roots[root.slot]{
  if frame.projected[place]||len(frame.placeUses[place])!=1||!whole(entry,place,root.slot){t.Fatal("actual root whole-use census differs")}
  at:=frame.placeUses[place][0];op,ok:=frame.instruction(at)
  if !ok{t.Fatal("actual root physical use missing")}
  if op.Op==IRStore{if at!=root.store{t.Fatal("unexpected root rebind")};continue}
  if op.Op!=IRLoad||copied!=nil||!frame.dominates(root.store,at){t.Fatal("actual immutable original whole-slot copy missing")}
  copied,ok=frame.initializeSlot(op,at)
  if !ok||copied==nil||copied.slot!=local(entry,"copied")||!types.Identical(copied.actual,sig){t.Fatal("actual checked same literal local copy differs")}
  var yes bool;copyIdent,yes=copied.rhs.(*ast.Ident)
  if !yes||ix.base.source.Info.Uses[copyIdent]!=root.object||p.SpanNode(copyIdent)!=op.Span{t.Fatal("actual whole local RHS identity differs")}
 }
 rootUses:=census.checkedUses(ix.base.source,root.object)
 if copied==nil||len(rootUses)!=1||rootUses[0]!=copyIdent{t.Fatal("actual complete original literal root use differs")}
 expr,source,_,ok:=ix.base.sourceLookup(direct.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual private helper original direct call missing")}
 ce:=expr.(*ast.CallExpr)
 helperID,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
 if !ok||source.Info.Uses[helperID]!=source.Info.Defs[helper.Decl.Name]||len(ce.Args)!=4{t.Fatal("actual original checked helper object differs")}
 transferID,ok:=ast.Unparen(ce.Args[0]).(*ast.Ident)
 if !ok||source.Info.Uses[transferID]!=copied.object{t.Fatal("actual transferred copied literal source object differs")}
 sample:=ix.positions[direct.Inputs[0]]
 load,ok:=ix.producer(direct.Inputs[0])
 if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(entry,load.Places[0],copied.slot)||
    load.Span!=p.SpanNode(transferID)||len(frame.inputUses[direct.Inputs[0]])!=1||
    frame.inputUses[direct.Inputs[0]][0]!=invocation||frame.nonInput[direct.Inputs[0]]||
    !frame.dominates(copied.store,sample)||!frame.dominates(sample,invocation)||!frame.once(invocation.block){
  t.Fatal("actual complete local sample/direct operand custody differs")
 }
 var localCall,localSave typedIRStaticCallablePosition
 var localIdent *ast.Ident
 for _,place:=range frame.roots[copied.slot]{
  if frame.projected[place]||len(frame.placeUses[place])!=1||!whole(entry,place,copied.slot){t.Fatal("actual copied whole-use census differs")}
  at:=frame.placeUses[place][0];op,ok:=frame.instruction(at)
  if !ok{t.Fatal("actual copied local physical use missing")}
  if op.Op==IRStore{if at!=copied.store{t.Fatal("unexpected copied rebind")};continue}
  if op.Op!=IRLoad||len(op.Results)!=1||!frame.dominates(copied.store,at){t.Fatal("actual copied load differs")}
  if at==sample{continue}
  use:=ix.base.uses[op.Results[0]];call:=use.consumer;pos:=typedIRStaticCallablePosition{use.block,use.index}
  if localCall.block!=0||use.forbidden||use.calls!=1||call.Op!=IRCall||call.Callee!=op.Results[0]||
     len(call.Inputs)!=2||len(call.Results)!=1{t.Fatal("actual separately supported copied local literal terminal differs")}
  callExpr,owner,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=source{t.Fatal("actual local terminal source missing")}
  localCE:=callExpr.(*ast.CallExpr)
  var yes bool;localIdent,yes=ast.Unparen(localCE.Fun).(*ast.Ident)
  row,has:=ix.producer(call.Inputs[0]);delta,dok:=ix.producer(call.Inputs[1])
  if !yes||source.Info.Uses[localIdent]!=copied.object||!has||row.Op!=IRLoad||len(row.Places)!=1||
     !whole(entry,row.Places[0],local(entry,"rows"))||!dok||!number(delta,2)||
     !typedIRRetainedCapturefreeLiteralInvocation(frame,target,sig,localCE,call,at,pos){t.Fatal("actual exact materialized local literal invocation differs")}
  stores:=frame.inputUses[call.Results[0]]
  if len(stores)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual local returned alias use differs")}
  store,ok:=frame.instruction(stores[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(entry,store.Places[0],local(entry,"before"))||
     !ix.dominates(pos,stores[0]){t.Fatal("actual original pre-transfer returned alias store differs")}
  localCall,localSave=pos,stores[0]
 }
 cu:=census.checkedUses(source,copied.object)
 if len(cu)!=2||localCall.block==0||localIdent==nil||localIdent==transferID||!ix.dominates(localSave,sample){t.Fatal("actual copied local terminal/transfer census differs")}
 for _,id:=range cu{if id!=localIdent&&id!=transferID{t.Fatal("actual unexplained copied local lexical use")}}
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil{t.Fatal("actual independent helper checked physical/source frame missing")}
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
  if f==entry{return frame};if f==helper{return hf};return nil
 }}
 if !tx.actualReference(helper,typedIRParentRegionSite{entry,invocation.block,invocation.index})||
    len(tx.references[helper.Symbol])!=1||len(census.checkedUses(source,source.Info.Uses[helperID]))!=1{
  t.Fatal("actual exact unique private helper source/physical incoming reference differs")
 }
 helperSig:=directFamilySignature(p,helper.Signature)
 if helperSig==nil||!types.Identical(helperSig.Params().At(0).Type(),sig){t.Fatal("actual original complete direct helper signature differs")}
 previous:=sample
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(direct.Inputs);k++{
  proof.after=previous;proof.operandBlock=sample.block
  original,ok:=proof.assignedValue(ce.Args[k],direct.Span,direct.Inputs[k],helperSig.Params().At(k).Type(),invocation,0,true)
  if !ok||original!=direct.Inputs[k]||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,ce.Args[k],original,previous,invocation){t.Fatal("actual independently checked original direct data argument differs",k)}
  previous=ix.positions[original]
 }
 if !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invocation,nil,direct){t.Fatal("actual complete original direct argument tail differs")}
 row,ok:=ix.producer(direct.Inputs[1]);a,aOK:=ix.producer(direct.Inputs[2]);d,dOK:=ix.producer(direct.Inputs[3])
 if !ok||row.Op!=IRLoad||len(row.Places)!=1||!whole(entry,row.Places[0],local(entry,"rows"))||!aOK||!dOK||!number(a,3)||!number(d,5){
  t.Fatal("actual original data alias and distinct scalar arguments differ")
 }
 formal,ok:=tx.formalRoot(hf,sig,0)
 if !ok||formal==nil||!formal.formal||formal.slot!=helper.Params[0]||formal.object.Name()!="op"{t.Fatal("actual exact independent checked callable ABI formal missing")}
 graph,ok:=hf.walkCallableStorage(formal,target,sig,typedIRRetainedCapturefreeLiteralInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=2{t.Fatal("actual independent formal/copy/terminal source graph differs")}
 if graph.storage[0].slot!=formal.slot||!graph.storage[0].formal||graph.storage[1].slot!=local(helper,"alias")||
    graph.storage[1].formal||graph.storage[1].from!=formal.slot{t.Fatal("actual separate formal and copied local storage ownership differs")}
 // The two independent terminal calls forward the same actual data
 // formal and their distinct scalar formals, then store returned aliases.
 terminal:=map[string]typedIRStaticCallablePosition{}
 for _,at:=range graph.calls{
  i,ok:=hf.instruction(at)
  if !ok||i.Op!=IRCall||i.Callee==0||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual helper materialized terminal missing")}
  callee,ok:=hi.producer(i.Callee);data,dataOK:=hi.producer(i.Inputs[0]);delta,deltaOK:=hi.producer(i.Inputs[1])
  if !ok||callee.Op!=IRLoad||len(callee.Places)!=1||!dataOK||data.Op!=IRLoad||len(data.Places)!=1||
     !whole(helper,data.Places[0],helper.Params[1])||!deltaOK||delta.Op!=IRLoad||len(delta.Places)!=1{t.Fatal("actual helper terminal exact callable/data producers differ")}
  name:="first"
  if whole(helper,callee.Places[0],formal.slot){name="second"}else if !whole(helper,callee.Places[0],local(helper,"alias")){t.Fatal("actual helper terminal different immutable callable")}
  k:=2;if name=="second"{k=3}
  uses:=hf.inputUses[i.Results[0]]
  if !whole(helper,delta.Places[0],helper.Params[k])||len(uses)!=1||hf.nonInput[i.Results[0]]||terminal[name].block!=0{
   t.Fatal("actual distinct original helper scalar/returned terminal use differs")
  }
  store,ok:=hf.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(helper,store.Places[0],local(helper,name))||
     !hi.dominates(at,uses[0]){t.Fatal("actual helper returned alias store differs",name)}
  terminal[name]=uses[0]
 }
 if len(terminal)!=2||!hi.dominates(terminal["first"],terminal["second"]){t.Fatal("actual two terminal aliases are not observed in original order")}
 helperReturns:=0
 for _,block:=range helper.Blocks[1:]{if block.Term.Kind==IRReturn{
  helperReturns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=2{t.Fatal("actual helper two returned aliases missing")}
  for k,name:=range []string{"first","second"}{
   i,ok:=hi.producer(block.Term.Inputs[k]);at:=hi.positions[block.Term.Inputs[k]]
   if !ok||i.Op!=IRLoad||len(i.Places)!=1||!whole(helper,i.Places[0],local(helper,name))||
      !hi.dominates(terminal[name],at)||!hi.dominates(at,typedIRStaticCallablePosition{block.ID,len(block.Instrs)}){
    t.Fatal("actual helper returns different original materialized alias",name)
   }
  }
 }}
 if helperReturns!=1{t.Fatal("actual helper return roster differs")}
 // Independent actual target body: old value from the same indexed
 // place, scalar ADD, exact store, and unchanged data-header return.
 defs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{
  if _,dup:=defs[v];dup{t.Fatal("actual literal target duplicate value definition")};defs[v]=i
 }}}
 writes,returns:=0,0
 for _,block:=range target.Blocks[1:]{
  for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   pl:=target.Places[i.Places[0]];base:=defs[pl.Base];key:=defs[pl.Index]
   if !number(key,0)||base.Op!=IRLoad||len(base.Places)!=1||!whole(target,base.Places[0],target.Params[0])||len(i.Inputs)!=1{t.Fatal("actual same data parameter index missing")}
   sum:=defs[i.Inputs[0]]
   if sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2{t.Fatal("actual original literal ADD missing")}
   left,right:=defs[sum.Inputs[0]],defs[sum.Inputs[1]]
   if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=i.Places[0]||right.Op!=IRLoad||
      len(right.Places)!=1||!whole(target,right.Places[0],target.Params[1]){t.Fatal("actual literal old same-place load and scalar parameter differ")}
   writes++
  }}
  if block.Term.Kind==IRReturn{
   returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized literal alias return missing")}
   value:=defs[block.Term.Inputs[0]]
   if value.Op!=IRLoad||len(value.Places)!=1||!whole(target,value.Places[0],target.Params[0]){t.Fatal("actual literal returned different data header")}
  }
 }
 if writes!=1||returns!=1{t.Fatal("actual independently checked literal effect/return roster differs")}
 callerSaves:=map[string]typedIRStaticCallablePosition{}
 for k,name:=range []string{"first","second"}{
  uses:=frame.inputUses[direct.Results[k]]
  if len(uses)!=1||frame.nonInput[direct.Results[k]]{t.Fatal("actual caller materialized helper result use missing")}
  i,ok:=frame.instruction(uses[0])
  if !ok||i.Op!=IRStore||len(i.Places)!=1||!whole(entry,i.Places[0],local(entry,name))||!ix.dominates(invocation,uses[0]){
   t.Fatal("actual caller alias result store differs",name)
  }
  callerSaves[name]=uses[0]
 }
 indexed:=func(id IRPlaceID,slot IRSymbolID,key int64)bool{
  if id==0||int(id)>=len(entry.Places){return false}
  pl:=entry.Places[id]
  base,ok:=ix.producer(pl.Base);sub,yes:=ix.producer(pl.Index)
  return pl.Kind==IRPlaceIndex&&ok&&yes&&base.Op==IRLoad&&len(base.Places)==1&&whole(entry,base.Places[0],slot)&&number(sub,key)
 }
 var snapshot,mutation,observe typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   if whole(entry,i.Places[0],local(entry,"snapshot")){
    v,ok:=ix.producer(i.Inputs[0])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(v.Places[0],local(entry,"before"),0)||
       !ix.dominates(localSave,ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at)||snapshot.block!=0{
     t.Fatal("actual prior local terminal alias snapshot differs")
    }
    snapshot=at
   }
   if indexed(i.Places[0],local(entry,"first"),1){
    sum,ok:=ix.producer(i.Inputs[0])
    if !ok||sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2||mutation.block!=0{t.Fatal("actual caller returned-alias ADD missing")}
    old,ok:=ix.producer(sum.Inputs[0]);d,yes:=ix.producer(sum.Inputs[1])
    if !ok||!yes||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||!number(d,4){t.Fatal("actual caller same-place returned alias mutation differs")}
    mutation=at
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   if observe.block!=0||len(i.Inputs)!=7{t.Fatal("actual final original alias/worker observation roster differs")}
   observed,ok:=ix.producer(i.Inputs[0])
   if !ok||observed.Op!=IRLoad||len(observed.Places)!=1||!whole(entry,observed.Places[0],local(entry,"snapshot")){t.Fatal("actual original snapshot is not observed")}
   for k,row:=range []struct{name string;key int64}{{"rows",0},{"rows",1},{"before",0},{"first",0},{"second",1}}{
    v,ok:=ix.producer(i.Inputs[k+1])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(v.Places[0],local(entry,row.name),row.key)||
       !ix.dominates(mutation,ix.positions[i.Inputs[k+1]]){t.Fatal("actual original post-transfer alias observation differs",row.name)}
   }
   workerOut,ok:=ix.producer(i.Inputs[6])
   if !ok||workerOut.Op!=IRTypeAssert||len(workerOut.Inputs)!=1{t.Fatal("actual independent worker result differs")}
   recv,ok:=ix.producer(workerOut.Inputs[0])
   if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual independent worker result receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual different channel gave worker observation")}
   observe=at
  }
 }}
 if snapshot.block==0||mutation.block==0||observe.block==0||!ix.dominates(snapshot,sample)||
    !ix.dominates(callerSaves["first"],mutation)||!ix.dominates(callerSaves["second"],mutation)||
    !ix.dominates(mutation,observe){t.Fatal("actual original snapshot, transfer, returned alias mutation and observation chronology differs")}
 // Source authority is independently rejoined to the full region.
 // The real direct transfer remains a call to the private helper;
 // the closure target belongs only to original local and helper
 // terminal invocations, with all sampled storage independently ordinary.
 inspect:=func(){
  t.Helper()
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.retained)!=1||len(closures.targets)!=1||!closures.targets[target]||
     len(closures.edges)!=4||len(closures.invocations)!=3{t.Fatal("actual complete retained literal direct formal receipt missing")}
  receipt:=closures.retained[target]
  if receipt==nil||receipt.method||receipt.owner!=entry||receipt.target!=target||receipt.formation!=formation||
     len(receipt.calls)!=1||receipt.calls[0]!=localCall||len(receipt.storage)!=2||receipt.storage[0].slot!=root.slot||
     receipt.storage[1].slot!=copied.slot||receipt.transfer==nil{t.Fatal("actual selected root/copied literal source receipt differs")}
  edge:=receipt.transfer
  if edge.caller!=entry||edge.helper!=helper||edge.load!=sample||edge.call!=invocation||edge.argument!=0||
     edge.formal!=formal.slot||edge.graph==nil||edge.group==nil||len(edge.group.incoming)!=1||
     len(edge.graph.storage)!=2||len(edge.graph.calls)!=2{t.Fatal("actual completed singleton formal graph differs")}
  directSite:=typedIRParentRegionSite{entry,invocation.block,invocation.index}
  if closures.edges[directSite]!=nil||closures.invocations[directSite]!=nil||edge.group.incoming[directSite]!=edge{
   t.Fatal("actual direct helper effect was mistaken for a literal invocation")
  }
  for _,at:=range edge.graph.calls{
   site:=typedIRParentRegionSite{helper,at.block,at.index}
   if closures.edges[site]!=target||closures.invocations[site]!=target{t.Fatal("actual helper terminal source effect missing")}
  }
  methods,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !good||len(methods)!=0||len(targets)!=0{t.Fatal("literal formal receipt borrowed method target authority")}
  region:=prepareTypedIRParentRegion(p,q,true)
  if region==nil||!region.mixed[entry]||!region.owns(target)||!region.owns(helper)||region.owns(worker)||
     !region.slot(entry,root.slot)||!region.slot(entry,copied.slot)||!region.value(entry,direct.Inputs[0])||
     !region.at(entry,invocation.block,invocation.index,direct){t.Fatal("actual independent ordinary literal root, helper and shared worker cut differs")}
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independent ordinary/shared layout missing",e)}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary literal/formal and independent worker emission missing",marker)}
  }
 }
 inspect()
 // Keep the same signature, source span, sampled value definition
 // and real direct-helper operand position; change only which already
 // initialized whole local is loaded. A same-typed original root is
 // not the checked copied source object. The ordinary verifier must
 // accept the mutation and the exact receipt must refuse it.
 place:=load.Places[0];original:=entry.Places[place]
 if p.Symbols[root.slot].Type!=p.Symbols[copied.slot].Type||!ix.dominates(root.store,sample){t.Fatal("actual same-type alternate initialized source preconditions missing")}
 wrong:=original;wrong.Symbol=root.slot;entry.Places[place]=wrong
 restore:=func(){entry.Places[place]=original};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual wrong same-type source sample must be verifier-valid",e)}
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("wrong copied source argument acquired literal formal receipt")}
 restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original source did not restore",e)}
 inspect()
}

// The new initial literal-direct family does not gain authority for
// arbitrary later argument positions, multiple incoming roots or
// another formal transfer. Keep worker source/ownership independent.
func TestTypedIRRetainedLiteralFormalTransferAdjacentBoundaries(t *testing.T){
 for _,row:=range []struct{name,source string;worker bool}{
  {"later-callable",`package main
func apply(v []int,f func([]int)[]int)[]int{return f(v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};f:=func(a []int)[]int{a[0]++;return a};g:=f;out:=make(chan any,1);go worker(out);println(apply(v,g)[0],(<-out).(uint16))}
`,false},
  {"different-literal-incoming-roots",`package main
func apply(f func([]int)[]int,v []int)[]int{return f(v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};a:=func(x []int)[]int{x[0]++;return x};b:=func(x []int)[]int{x[0]+=3;return x};out:=make(chan any,1);go worker(out);x:=apply(a,v);y:=apply(b,v);println(x[0],y[0],(<-out).(uint16))}
`,false},
  {"further-formal-transfer",`package main
func inner(f func([]int)[]int,v []int)[]int{return f(v)}
func apply(f func([]int)[]int,v []int)[]int{return inner(f,v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};f:=func(a []int)[]int{a[0]++;return a};g:=f;out:=make(chan any,1);go worker(out);println(apply(g,v)[0],(<-out).(uint16))}
`,false},
  {"worker-formal-stays-independent",`package main
func apply(f func([]int)[]int,v []int)[]int{return f(v)}
func worker(out chan any){v:=[]int{4};f:=func(a []int)[]int{a[0]++;return a};g:=f;out<-uint16(apply(g,v)[0])}
func main(){v:=map[int]int{1:2};out:=make(chan any,1);go worker(out);v[1]++;println(v[1],(<-out).(uint16))}
`,true},
 }{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if row.worker{
   if !ok||closures==nil||len(closures.retained)!=1{t.Fatal("actual independently checked worker-literal source graph missing")}
   for _,receipt:=range closures.retained{
    if receipt==nil||receipt.owner==p.Function(p.Entry)||receipt.transfer==nil{t.Fatal("actual isolated worker formal source composition differs")}
   }
  }else if ok||closures!=nil{t.Fatal("unproved adjacent literal formal source unexpectedly certified")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved or worker-literal formal acquired parent ordinary region")}
  if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("unproved or worker-literal formal acquired parent mixed ordinary carrier")}
 })}
}
