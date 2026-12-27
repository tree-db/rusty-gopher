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

// Original data arguments precede and follow the same sampled local
// callable in one real private direct invocation. A separate direct
// helper puts its selected formal last, after grouped data formals.
// The latter call begins at physical row zero of its own nonreentered
// block; neither call has cross-block argument evaluation.
func TestTypedIRRetainedFormalGeneralPositionSource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-general-formal-position-parity","main.go"))
 if e!=nil||len(raw)!=1194||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="77130fc1a70654c12fedb526c1a89cee837c43a4"{
  t.Fatal("different planned fresh generic formal-position source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual ordinary caller missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  t.Helper();ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual caller checked source/physical index missing")};return ix
 }
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok{
  if slots[o.Name()]!=0{t.Fatal("duplicate checked caller local",o.Name())};slots[o.Name()]=id
 }}
 for _,n:=range []string{"marks","rowsA","rowsB","ownerA","ownerB","rootA","copyA","rootB","copyB","out","a","s1","pre","b","s2"}{
  if slots[n]==0{t.Fatal("actual distinct checked caller slot missing",n)}
 }
 inspect:=func()map[string]*typedIRRetainedLocalCallableReceipt{
  t.Helper();closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual independent ordinary literal source roster differs")}
  methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(methods)!=6||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
   t.Fatal("actual two later-position receipts and distinct terminal edges differ",ok,len(methods),len(targets))
  }
  out:=map[string]*typedIRRetainedLocalCallableReceipt{}
  for site,receipt:=range closures.retainedMethodCopies{
   if receipt==nil||!receipt.method||receipt.owner!=entry||receipt.target==nil||!targets[receipt.target]||
      receipt.formation!=(typedIRStaticCallablePosition{site.b,site.j})||methods[site]!=receipt.target||
      len(receipt.storage)!=2||len(receipt.calls)!=0||receipt.transfer==nil||receipt.transfer.graph==nil||
      len(receipt.transfer.graph.calls)!=2||len(receipt.transfer.graph.loads)!=2{
    t.Fatal("actual sampled root/local storage and helper-only terminal roster differs")
   }
   helper:=receipt.transfer.helper
   if helper==nil||helper.Decl==nil||helper.Receiver!=0||helper.Closure!=0||len(helper.Params)!=3||
      len(helper.Captures)+len(helper.CapturedCells)!=0{t.Fatal("actual private helper ABI differs")}
   name:=helper.Decl.Name.Name
   arg,nslots:=1,1;root,copySlot:="rootA","copyA"
   if name=="last"{arg,nslots=2,2;root,copySlot="rootB","copyB"}else if name!="middle"{t.Fatal("unexpected checked private helper",name)}
   if out[name]!=nil||receipt.transfer.argument!=arg||receipt.transfer.formal!=helper.Params[arg]||
      len(receipt.transfer.graph.storage)!=nslots||!receipt.transfer.graph.storage[0].formal||
      receipt.transfer.graph.storage[0].slot!=helper.Params[arg]||receipt.slot!=slots[root]||
      receipt.storage[1].slot!=slots[copySlot]||receipt.storage[1].from!=receipt.slot{
    t.Fatal("actual original checked callable index/flattened formal object or copy graph differs",name)
   }
   out[name]=receipt
  }
  if len(out)!=2||out["middle"]==nil||out["last"]==nil||out["middle"].target!=out["last"].target||
     out["middle"].formation==out["last"].formation{t.Fatal("actual same method target, independently sampled roots differ")}
  return out
 }
 graph:=inspect();ix:=newIndex()
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary later-argument/shared worker split missing",e)}
 for _,receipt:=range graph{
  edge:=receipt.transfer;call:=entry.Blocks[edge.call.block].Instrs[edge.call.index]
  load:=entry.Blocks[edge.load.block].Instrs[edge.load.index]
  helper,ok:=typedIRRegionDirectTarget(b,entry,call)
  if !ok||helper!=edge.helper||call.Callee!=0||len(call.Inputs)!=3||len(call.Results)!=2||
     load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||
     entry.Places[load.Places[0]].Symbol!=receipt.storage[1].slot||call.Inputs[edge.argument]!=load.Results[0]||
     !plan.region.owns(helper)||!plan.region.owns(receipt.target)||plan.region.mixed[helper]||
     !plan.region.at(entry,edge.call.block,edge.call.index,call)||!plan.region.value(entry,call.Inputs[edge.argument]){
   t.Fatal("actual distinct direct selected helper/callable operand and final ordinary ownership differs")
  }
  // The actual original method sample loads the selected independent
  // receiver storage, even though both roots share one method body.
  form:=entry.Blocks[receipt.formation.block].Instrs[receipt.formation.index]
  receiver,ok:=ix.producer(form.Inputs[0]);want:=slots["ownerA"]
  if helper.Decl.Name.Name=="last"{want=slots["ownerB"]}
  if !ok||form.Op!=IRMethodRef||len(form.Inputs)!=1||receiver.Op!=IRLoad||len(receiver.Places)!=1||
     entry.Places[receiver.Places[0]].Symbol!=want{t.Fatal("actual original checked sampled receiver differs")}
 }
 // Independently identify the two noncommuting actual direct tick
 // argument producer groups. The group is complete and contiguous
 // on its own checked source identity, not a guessed call-span cut.
 type group struct{first,end typedIRStaticCallablePosition; rows map[typedIRStaticCallablePosition]bool;target *IRFunction}
 sourceCall:=func(index *typedIRStaticCallableIndex,call IRInstr)*ast.CallExpr{
  t.Helper();expr,source,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||source!=index.base.source{t.Fatal("actual checked direct expression missing")}
  return expr.(*ast.CallExpr)
 }
 atGroup:=func(index *typedIRStaticCallableIndex,outer IRInstr,argument int,invocation typedIRStaticCallablePosition,scale,add int64)group{
  t.Helper();ce:=sourceCall(index,outer)
  arg,ok:=ast.Unparen(ce.Args[argument]).(*ast.CallExpr)
  root:=outer.Inputs[argument]
  tick,tok:=index.producer(root);target,direct:=typedIRRegionDirectTarget(b,entry,tick)
  if !ok||!tok||!direct||target==nil||target.Decl==nil||target.Decl.Name.Name!="tick"||
     tick.Op!=IRCall||tick.Callee!=0||len(tick.Inputs)!=3||len(tick.Results)!=1||tick.Results[0]!=root||
     index.p.SpanNode(arg)!=tick.Span||len(arg.Args)!=3{t.Fatal("actual distinct tick source operand and selected helper differ")}
  data,ok:=index.producer(tick.Inputs[0])
  ident,isID:=ast.Unparen(arg.Args[0]).(*ast.Ident)
  if !ok||data.Op!=IRLoad||len(data.Places)!=1||entry.Places[data.Places[0]].Symbol!=slots["marks"]||
     !isID||index.base.source.Info.Uses[ident]!=p.Symbols[slots["marks"]].Object{t.Fatal("actual same ordinary audit map differs")}
  for k,want:=range []int64{scale,add}{
   op,ok:=index.producer(tick.Inputs[k+1]);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual tick data constant missing")}
   actual,kOK:=constant.Int64Val(op.Constant)
   if !kOK||actual!=want||op.Span!=p.SpanNode(arg.Args[k+1]){t.Fatal("actual distinct source tick data changed")}
  }
  footprint:=typedIRCheckedArgumentProducerFootprint(index,arg,root,typedIRStaticCallablePosition{invocation.block,-1},invocation)
  if footprint==nil||len(footprint.physicalProducers)==0{t.Fatal("actual tick original physical producer group missing")}
  first:=footprint.end.index
  for pos:=range footprint.physicalProducers{
   if pos.block!=invocation.block||pos.index<0{t.Fatal("actual argument producer crosses its physical block")}
   if pos.index<first{first=pos.index}
  }
  footprint.after=typedIRStaticCallablePosition{invocation.block,first-1}
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:footprint.after,operandBlock:invocation.block}
  checked,ok:=proof.assignedValue(arg,outer.Span,root,types.Typ[types.Int],invocation,0,true)
  if !ok||checked!=root||!footprint.orderedEffectsFromActualBoundary(arg,true){t.Fatal("actual independent checked argument origin/event window differs")}
  return group{typedIRStaticCallablePosition{invocation.block,first},footprint.end,footprint.physicalProducers,target}
 }
 orderedGroups:=func(index *typedIRStaticCallableIndex,outer IRInstr,invocation typedIRStaticCallablePosition,argument int)(group,group,typedIRStaticCallablePosition){
  t.Helper()
  pos0,pos1:=0,2;scale0,add0,scale1,add1:=int64(2),int64(1),int64(3),int64(2)
  if argument==2{pos1=1;scale0,add0,scale1,add1=4,3,2,4}
  one:=atGroup(index,outer,pos0,invocation,scale0,add0)
  two:=atGroup(index,outer,pos1,invocation,scale1,add1)
  sampled:=index.positions[outer.Inputs[argument]]
  if one.target!=two.target{t.Fatal("actual shared audit target differs")}
  if argument==1{
   if one.end.index+1!=sampled.index||sampled.index+1!=two.first.index||two.end.index+1!=invocation.index{
    t.Fatal("actual lexical producer order around callable argument differs")
   }
  }else if one.first.index!=0||one.end.index+1!=two.first.index||two.end.index+1!=sampled.index||sampled.index+1!=invocation.index{
   t.Fatal("actual first argument starts at physical block row zero and final callable order differs")
  }
  return one,two,sampled
 }
 middle:=graph["middle"].transfer
 call:=entry.Blocks[middle.call.block].Instrs[middle.call.index]
 left,right,sampled:=orderedGroups(ix,call,middle.call,1)
 last:=graph["last"].transfer
 lastCall:=entry.Blocks[last.call.block].Instrs[last.call.index]
 orderedGroups(ix,lastCall,last.call,2)
 // Check the actual unrelated worker and caller observations, not just
 // the target names. Source fixture pins the complete original output.
 workers,prints:=0,0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRGo{workers++;target:=p.Function(op.Symbol);if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"{t.Fatal("actual separate worker differs")}}
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++
   if len(op.Inputs)!=14||len(sourceCall(ix,op).Args)!=14{t.Fatal("actual caller's complete source/runtime observation roster differs")}
  }
 }}
 if workers!=1||prints!=1{t.Fatal("actual distinct worker/output effects missing")}
 // Both tick groups are internally self-contained original producers.
 // Move the complete groups around the exact sampled callable load;
 // the final direct helper still receives all the original value IDs.
 block:=&entry.Blocks[middle.call.block]
 before:=append([]IRInstr(nil),block.Instrs...)
 refuse:=func(){
  t.Helper();closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil{t.Fatal("unrelated source inventory changed")}
  edges,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if good||edges!=nil||targets!=nil{t.Fatal("wrong actual ordered direct formal graph acquired authority")}
 }
 func(){
  defer func(){block.Instrs=before}()
  var swapped []IRInstr
  swapped=append(swapped,before[:left.first.index]...)
  swapped=append(swapped,before[right.first.index:right.end.index+1]...)
  swapped=append(swapped,before[sampled.index])
  swapped=append(swapped,before[left.first.index:left.end.index+1]...)
  swapped=append(swapped,before[right.end.index+1:]...)
  if len(swapped)!=len(before){t.Fatal("changed physical roster rather than argument order")}
  block.Instrs=swapped
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("swapped independent complete argument groups must remain verifier-valid",e)}
  changed:=newIndex()
  same,ok:=typedIRRegionDirectTarget(b,entry,call)
  if !ok||same!=middle.helper{t.Fatal("actual checked direct target changed by order mutation")}
  l:=atGroup(changed,call,0,middle.call,2,1);r:=atGroup(changed,call,2,middle.call,3,2)
  sample:=changed.positions[call.Inputs[1]]
  if r.end.index>=sample.index||l.first.index<=sample.index{t.Fatal("actual physically reversed argument order not isolated")}
  refuse()
 }()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("original physical argument order not restored",e)}
 inspect()
 // An unreferenced valid arithmetic row attributed to the whole
 // checked call before its first original operand is not justified by
 // otherwise correct per-argument windows or a valid conversion tail.
 func(){
  oldValues:=entry.Values
  defer func(){block.Instrs=before;entry.Values=oldValues}()
  var prior []IRValueID
  for _,op:=range before[:left.first.index]{
   if op.Op!=IRConst||op.Constant==nil||len(op.Results)!=1{continue}
   v:=op.Results[0];n,ok:=constant.Int64Val(op.Constant)
   if ok&&n!=0&&types.Identical(typedIRMethodSiteValueType(p,entry,v),types.Typ[types.Int]){prior=append(prior,v)}
  }
  if len(prior)<2{t.Fatal("actual already evaluated independent integer operands missing")}
  tid:=entry.Values[prior[0]].Type
  unused:=entry.NewValue(tid,call.Span)
  extra:=IRInstr{Op:IRBinary,Token:token.QUO,Type:tid,Inputs:[]IRValueID{prior[0],prior[1]},Results:[]IRValueID{unused},Span:call.Span}
  rows:=append([]IRInstr(nil),before[:left.first.index]...)
  rows=append(rows,extra);rows=append(rows,before[left.first.index:]...);block.Instrs=rows
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("extra otherwise-valid unused physical producer must verify",e)}
  changed:=newIndex()
  inv:=typedIRStaticCallablePosition{middle.call.block,middle.call.index+1}
  if !changed.instructionAt(inv,call){t.Fatal("actual original invocation changed")}
  l,r,s:=orderedGroups(changed,call,inv,1)
  if l.first.index!=left.first.index+1||!typedIRCheckedSameBlockInvocationConversionTail(changed,r.end,inv,nil,call){
   t.Fatal("independent argument windows and exact tail must still pass")
  }
  expected:=map[typedIRStaticCallablePosition]bool{s:true,inv:true}
  for pos:=range l.rows{expected[pos]=true};for pos:=range r.rows{expected[pos]=true}
  check:=&typedIRRetainedFormalTransferIndex{bindings:b}
  if check.completeDirectArgumentRows(changed,call.Span,expected){t.Fatal("unowned whole-call-span physical row escaped complete census")}
  refuse()
 }()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("original source/SSA custody not restored",e)}
 inspect()
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_map::Map<i64, i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary general-position/shared worker output missing",marker)}
 }
}
