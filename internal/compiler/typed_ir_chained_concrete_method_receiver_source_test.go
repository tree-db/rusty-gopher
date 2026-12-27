package compiler

import(
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// Source-only qualification of the actual original chained concrete
// MethodVal receiver. Both original inner calls retain the existing
// exact static source/target and ordered arguments; the outer samples
// are actual checked source receipts with complete physical custody.
// Distinct native/Rust command is qualified separately.
func TestTypedIRChainedConcreteMethodReceiverParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-chained-concrete-method-receiver-parity","main.go"))
 if err!=nil||len(raw)!=483||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="7bc1fd9786d763a42bfacc5be23e4904499ca514"{
  t.Fatal("different planned original chained receiver source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual ordinary source frame missing")}
 source:=ix.base.source
 local:=func(name string)IRSymbolID{
  t.Helper();var result IRSymbolID
  for _,id:=range entry.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok&&o.Name()==name{
   if result!=0{t.Fatal("duplicate actual local",name)};result=id
  }}
  if result==0{t.Fatal("actual local missing",name)};return result
 }
 whole:=func(id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(entry.Places){return false}
  pl:=entry.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 word:=source.Type.Scope().Lookup("Word")
 if word==nil{t.Fatal("actual source named Word missing")}
 type chainRow struct{
  outer,inner,call,storeAt,outerCall typedIRStaticCallablePosition
  target,next *IRFunction
  selector *ast.SelectorExpr
  sourceCall *ast.CallExpr
  value,callee,outerResult IRValueID
  stored bool
 }
 var rows []chainRow
 var nextCount,readCount,workers int
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRGo{
   worker:=p.Function(op.Symbol);workers++
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,op)!=nil||len(op.Inputs)!=1{t.Fatal("actual independently real worker differs")}
   ch,ok:=ix.producer(op.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(ch.Places[0],local("out")){t.Fatal("actual irrelevant worker channel differs")}
  }
  if op.Op!=IRMethodRef{continue}
  checked,owner,_,ok:=ix.base.sourceLookup(op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
  if !ok||owner!=source{t.Fatal("actual checked method formation source missing")}
  selected:=checked.(*ast.SelectorExpr);ref,ok:=b.Graph.Resolve(entry.Instance,selected)
  selection:=source.Info.Selections[selected];target:=p.Function(op.Symbol)
  if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Instance!=op.Instance||ref.Selection!=selection||
     selection==nil||selection.Kind()!=types.MethodVal||target==nil||target.Receiver==0||target.Decl==nil||
     target.Instance!=ref.Instance||source.Info.Defs[target.Decl.Name]!=ref.Origin||len(op.Inputs)!=1||len(op.Results)!=1||
     !types.Identical(ref.ReceiverType,word.Type())||!types.Identical(ref.DeclaredReceiver,word.Type()){
   t.Fatal("actual concrete checked source target/MethodVal geometry differs")
  }
  switch selected.Sel.Name{
  case "Next":
   nextCount++
   if target.Decl.Name.Name!="Next"||!typedIRBoundSampledReceiverSourceStorage(ix,ref,op,at){t.Fatal("actual inner concrete receiver proof missing")}
   continue
  case "Read":
   readCount++
  default:t.Fatal("unexpected actual MethodVal",selected.Sel.Name)
  }
  innerSource,ok:=ast.Unparen(selected.X).(*ast.CallExpr)
  if !ok||target.Decl.Name.Name!="Read"||len(innerSource.Args)!=1{t.Fatal("actual outer checked receiver is not the original inner call")}
  inner,ok:=ix.producer(op.Inputs[0]);invoke:=ix.positions[op.Inputs[0]]
  if !ok||inner.Op!=IRCall||inner.Callee==0||len(inner.Inputs)!=1||len(inner.Results)!=1||
     inner.Results[0]!=op.Inputs[0]||inner.Span!=p.SpanNode(innerSource)||invoke.block!=at.block||invoke.index+1!=at.index||
     !types.Identical(typedIRMethodSiteValueType(p,entry,inner.Results[0]),word.Type()){
   t.Fatal("actual unique materialized concrete receiver-call result and adjacent outer constructor differ")
  }
  innerEdge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,inner,ix)
  if err!=nil||innerEdge==nil||innerEdge.sourceCall!=innerSource||innerEdge.target==nil||
     innerEdge.target.Decl==nil||innerEdge.target.Decl.Name.Name!="Next"||innerEdge.ref.Kind!=typedIRBoundMethod||
     innerEdge.callBlock!=invoke.block||innerEdge.callIndex!=invoke.index{t.Fatal("actual inner checked static method invocation missing",err)}
  innerCtor,ok:=ix.producer(inner.Callee);formation:=ix.positions[inner.Callee]
  if !ok||innerCtor.Op!=IRMethodRef||len(innerCtor.Inputs)!=1||
     formation.block!=at.block||formation.block!=innerEdge.constructorBlock||formation.index!=innerEdge.constructorIndex||
     !ix.dominates(formation,ix.positions[inner.Inputs[0]])||
     !typedIRBoundSampledReceiverSourceStorage(ix,innerEdge.ref,innerCtor,formation){
   t.Fatal("actual inner known method formation and argument order differ")
  }
  arg,ok:=ast.Unparen(innerSource.Args[0]).(*ast.Ident)
  argValue,yes:=ix.producer(inner.Inputs[0])
  if !ok||!yes||source.Info.Uses[arg]!=p.Symbols[local("trace")].Object||argValue.Op!=IRLoad||
     len(argValue.Places)!=1||!whole(argValue.Places[0],local("trace"))||argValue.Span!=p.SpanNode(arg)||
     !typedIRExplicitSameBlockArgumentEvents(ix,innerSource.Args[0],inner.Inputs[0],formation,invoke)||
     !typedIRExplicitSameBlockArgumentTail(ix,ix.positions[inner.Inputs[0]],invoke,nil){
   t.Fatal("actual inner checked independently ordered trace argument differs")
  }
  original,ok:=typedIRCheckedOriginalLoweredReceiverOperand(ix,selected,ref,op,at)
  if !ok||original.addressable||original.expression!=innerSource||original.sampled!=inner.Results[0]||
     original.value!=inner.Results[0]||!typedIRCheckedLoweredReceiverChronology(ix,selected,ref,op,at){
   t.Fatal("actual original lowering receiver chronology does not retain the inner call")
  }
  boundary:=typedIRStaticCallablePosition{original.begin.block,original.begin.index-1}
  footprint:=&typedIRExplicitArgumentFootprint{index:ix,source:p.SpanNode(innerSource),after:boundary,end:invoke,
   seenValues:map[IRValueID]bool{},physicalProducers:map[typedIRStaticCallablePosition]bool{},
   seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},events:map[ast.Expr]typedIRStaticCallablePosition{}}
  if !footprint.value(original.sampled,at,0)||!footprint.orderedEffectsFromActualBoundary(innerSource,original.begin.index==0)||
     !typedIRBoundReceiverExactSourceRows(ix,innerSource,at,footprint.physicalProducers)||
     len(footprint.events)!=1||footprint.events[innerSource]!=invoke||!footprint.physicalProducers[formation]||
     !footprint.physicalProducers[invoke]{
   t.Fatal("actual source/physical original chained receiver footprint is not independently complete")
  }
  event,exists,valid:=typedIRExplicitExpectedArgumentEvent(ix,innerSource)
  if !valid||!exists||event.callable.Kind!=typedIRBoundMethod||event.callable.DynamicInterface||
     event.callable.Instance!=innerEdge.target.Instance||!event.matches(ix,inner){t.Fatal("actual exact original checked inner method event differs")}
  // The new generic original receiver source route accepts only
  // the actual nested checked MethodVal event/constructor pair and
  // independently proved ordered arguments.
  if !typedIRBoundReceiverOriginalSameBlock(ix,selected,ref,op,at)||!typedIRBoundSampledReceiverSourceStorage(ix,ref,op,at){
   t.Fatal("actual original common chained concrete MethodVal receiver proof missing")
  }
  row:=chainRow{outer:at,inner:formation,call:invoke,target:target,next:innerEdge.target,selector:selected,sourceCall:innerSource,value:op.Inputs[0],callee:op.Results[0]}
  if len(frame.inputUses[op.Results[0]])==1&&!frame.nonInput[op.Results[0]]{
   storeAt:=frame.inputUses[op.Results[0]][0];stored,yes:=frame.instruction(storeAt)
   if !yes||stored.Op!=IRStore||len(stored.Inputs)!=1||len(stored.Places)!=1||
      !whole(stored.Places[0],local("f"))||!frame.dominates(at,storeAt){t.Fatal("actual stored outer receiver closure sample differs")}
   row.stored=true;row.storeAt=storeAt
  }else{
   use:=ix.base.uses[op.Results[0]];callAt:=typedIRStaticCallablePosition{use.block,use.index}
   if use.calls!=1||use.forbidden||len(frame.inputUses[op.Results[0]])!=0||!frame.nonInput[op.Results[0]]||
      use.consumer.Op!=IRCall||use.consumer.Callee!=op.Results[0]||!ix.dominates(at,callAt){
    t.Fatal("actual separate immediate outer method call differs")
   }
   call:=use.consumer
   checked,owner,_,yes:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
   if !yes||owner!=source||len(call.Inputs)!=1||len(call.Results)!=1{t.Fatal("actual checked immediate outer call/result footprint missing")}
   original:=checked.(*ast.CallExpr)
   if ast.Unparen(original.Fun)!=selected||len(original.Args)!=1{t.Fatal("actual original immediate outer call source differs")}
   arg,ok:=ast.Unparen(original.Args[0]).(*ast.Ident);argument,have:=ix.producer(call.Inputs[0])
   if !ok||!have||source.Info.Uses[arg]!=p.Symbols[local("trace")].Object||argument.Op!=IRLoad||
      len(argument.Places)!=1||!whole(argument.Places[0],local("trace"))||argument.Span!=p.SpanNode(arg)||
      !typedIRExplicitSameBlockArgumentEvents(ix,original.Args[0],call.Inputs[0],at,callAt)||
      !typedIRExplicitSameBlockArgumentTail(ix,ix.positions[call.Inputs[0]],callAt,nil){
    t.Fatal("actual immediate original trace argument source/order differs")
   }
   row.outerCall,row.outerResult=callAt,call.Results[0]
  }
  rows=append(rows,row)
 }}
 if nextCount!=2||readCount!=2||workers!=1||len(rows)!=2||!rows[0].stored||rows[1].stored||
    rows[0].target!=rows[1].target||rows[0].next!=rows[1].next||rows[0].selector==rows[1].selector||
    rows[0].sourceCall==rows[1].sourceCall||rows[0].value==rows[1].value||rows[0].callee==rows[1].callee{
  t.Fatal("actual distinct stored/immediate chained concrete receiver source roster differs")
 }
 // Binding-time trace is read through the original checked trace
 // backing before the distinct reassignment and later stored call.
 boundAt,reassignAt,storedCallAt,storedResultAt,immediateResultAt:=typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},typedIRStaticCallablePosition{}
 var storedLoadAt typedIRStaticCallablePosition
 var storedResult IRValueID
 storedWrites:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRCall&&op.Callee!=0{
   callee,ok:=ix.producer(op.Callee)
   if ok&&callee.Op==IRLoad&&len(callee.Places)==1&&whole(callee.Places[0],local("f")){
    if storedCallAt.block!=0||len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("actual single stored bound-method call differs")}
    argument,ok:=ix.producer(op.Inputs[0])
    checked,owner,_,yes:=ix.base.sourceLookup(op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
    if !ok||!yes||owner!=source||argument.Op!=IRLoad||len(argument.Places)!=1||!whole(argument.Places[0],local("trace")){t.Fatal("actual stored bound method checked trace operand differs")}
    original:=checked.(*ast.CallExpr);fn,ok:=ast.Unparen(original.Fun).(*ast.Ident)
    calleeAt:=ix.positions[op.Callee]
    if !ok||owner.Info.Uses[fn]!=p.Symbols[local("f")].Object||callee.Span!=p.SpanNode(fn)||len(original.Args)!=1||
       !ix.dominates(rows[0].storeAt,calleeAt)||!ix.dominates(calleeAt,at){t.Fatal("actual stored method source/store-to-sampled-load chronology differs")}
    originalArg,ok:=ast.Unparen(original.Args[0]).(*ast.Ident)
    if !ok||source.Info.Uses[originalArg]!=p.Symbols[local("trace")].Object||argument.Span!=p.SpanNode(originalArg)||
       !typedIRExplicitSameBlockArgumentEvents(ix,original.Args[0],op.Inputs[0],calleeAt,at)||
       !typedIRExplicitSameBlockArgumentTail(ix,ix.positions[op.Inputs[0]],at,nil){t.Fatal("actual independently sampled stored trace operand differs")}
    storedLoadAt=calleeAt;storedCallAt=at;storedResult=op.Results[0]
   }
  }
  if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
  if whole(op.Places[0],local("f")){
   storedWrites++
   if at!=rows[0].storeAt||op.Inputs[0]!=rows[0].callee{t.Fatal("actual intervening or substituted retained method store")}
  }
  if whole(op.Places[0],local("immediate")){
   if immediateResultAt.block!=0||rows[1].outerResult==0||op.Inputs[0]!=rows[1].outerResult||
      !ix.dominates(rows[1].outerCall,at){t.Fatal("actual immediate method result not bound to original destination")}
   immediateResultAt=at
  }
  if whole(op.Places[0],local("a")){
   if storedResult==0||op.Inputs[0]!=storedResult||storedResultAt.block!=0||!ix.dominates(storedCallAt,at){t.Fatal("actual checked stored method result local differs")}
   storedResultAt=at
  }
  if whole(op.Places[0],local("bound")){
   sampled,ok:=ix.producer(op.Inputs[0])
   sampleAt:=ix.positions[op.Inputs[0]]
   if !ok||sampled.Op!=IRLoad||len(sampled.Places)!=1||boundAt.block!=0||
      !ix.dominates(rows[0].outer,sampleAt)||!ix.dominates(sampleAt,at){t.Fatal("actual pre-invocation bound trace LOAD/store chronology differs")}
   pl:=entry.Places[sampled.Places[0]];base,yes:=ix.producer(pl.Base);indexKey,keyOK:=ix.producer(pl.Index)
   if pl.Kind!=IRPlaceIndex||!yes||base.Op!=IRLoad||len(base.Places)!=1||!whole(base.Places[0],local("trace"))||
      !keyOK||indexKey.Op!=IRConst||indexKey.Constant==nil||!ix.dominates(ix.positions[pl.Index],sampleAt){t.Fatal("actual prior trace backing/index differs")}
   zero,exact:=constant.Int64Val(indexKey.Constant)
   checked,owner,_,yes:=ix.base.sourceLookup(sampled.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.IndexExpr);return ok})
   if !exact||zero!=0||!yes||owner!=source{t.Fatal("actual checked prior trace[0] snapshot differs")}
   sourceIndex:=checked.(*ast.IndexExpr);sourceBase,ok:=ast.Unparen(sourceIndex.X).(*ast.Ident)
   ctx:=source.Info.Types[ast.Unparen(sourceIndex.Index)].Value
   if !ok||source.Info.Uses[sourceBase]!=p.Symbols[local("trace")].Object||ctx==nil||
      !constant.Compare(ctx,token.EQL,indexKey.Constant){t.Fatal("actual independent original trace zero key differs")}
   boundAt=at
  }
  if whole(op.Places[0],local("w"))&&boundAt.block!=0&&ix.dominates(boundAt,at){
   if reassignAt.block!=0{t.Fatal("multiple actual receiver reassignments")};reassignAt=at
  }
 }}
 if boundAt.block==0||reassignAt.block==0||storedLoadAt.block==0||storedCallAt.block==0||storedResultAt.block==0||immediateResultAt.block==0||storedWrites!=1||
    !ix.dominates(reassignAt,storedCallAt)||!ix.dominates(storedResultAt,rows[1].inner){t.Fatal("actual original stored outer binding precedes resampled immediate receiver and exact results")}
 fSlot:=local("f");writes,loads:=0,0
 for _,id:=range frame.roots[fSlot]{
  if !whole(id,fSlot)||frame.projected[id]{t.Fatal("actual retained method slot has unsupported projected root")}
  for _,at:=range frame.placeUses[id]{
   op,ok:=frame.instruction(at)
   if !ok||len(op.Places)!=1||op.Places[0]!=id{t.Fatal("actual retained method slot physical occurrence differs")}
   switch op.Op{
   case IRStore:if at!=rows[0].storeAt{t.Fatal("actual extra retained method slot write")};writes++
   case IRLoad:if at!=storedLoadAt{t.Fatal("actual extra retained method slot load")};loads++
   default:t.Fatal("actual other retained method slot operation")
   }
  }
 }
 if writes!=1||loads!=1{t.Fatal("actual complete immutable method store/load census differs")}
 region:=prepareTypedIRParentRegion(p,q,true)
 if region==nil{t.Fatal("actual chained concrete receiver ordinary region missing")}
 for _,row:=range rows{
  for _,site:=range []struct{pos typedIRStaticCallablePosition;target *IRFunction}{
   {row.inner,row.next},{row.call,row.next},{row.outer,row.target},
  }{
   op:=entry.Blocks[site.pos.block].Instrs[site.pos.index]
   if !region.owns(site.target)||region.immediateMethodTarget(entry,site.pos.block,site.pos.index,op)!=site.target{
    t.Fatal("actual exact ordinary nested/outer method site ownership missing")
   }
  }
 }
 storedCall:=entry.Blocks[storedCallAt.block].Instrs[storedCallAt.index]
 immediate:=rows[1].outerCall
 immediateCall:=entry.Blocks[immediate.block].Instrs[immediate.index]
 if region.immediateMethodTarget(entry,storedCallAt.block,storedCallAt.index,storedCall)!=rows[0].target||
    region.immediateMethodTarget(entry,immediate.block,immediate.index,immediateCall)!=rows[1].target{t.Fatal("actual retained/immediate outer call lost original chained target")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual chained ordinary/independent shared worker cut missing",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked chained concrete receiver emission refused",err)}
}

// Actual same-signature alternate target substitution must not acquire
// the matched nested MethodVal receipt merely from callable ABI.
func TestTypedIRChainedConcreteMethodReceiverOtherTargetHeld(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word struct{n int}
func(w Word) Next(trace []int)Word{trace[0]+=w.n;return Word{w.n+1}}
func(w Word) Other(trace []int)Word{trace[0]+=w.n*2;return Word{w.n+2}}
func(w Word) Read(trace []int)int{trace[0]+=w.n;return w.n}
func worker(out chan any){out<-uint16(21)}
func main(){
 trace:=[]int{0};w:=Word{3}
 other:=w.Other(trace)
 f:=w.Next(trace).Read
 result:=f(trace)
 out:=make(chan any,1);go worker(out)
 println(other.n,result,trace[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 index:=func()*typedIRStaticCallableIndex{
  ix:=newTypedIRStaticCallableIndex(b,entry,files);if ix==nil{t.Fatal("actual original ordinary index missing")};return ix
 }
 ix:=index();source:=ix.base.source
 var inner,other,outer typedIRStaticCallablePosition;var outerSelector *ast.SelectorExpr
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRMethodRef{continue}
  checked,owner,_,ok:=ix.base.sourceLookup(op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
  if !ok||owner!=source{t.Fatal("actual source method selector missing")};sel:=checked.(*ast.SelectorExpr)
  pos:=typedIRStaticCallablePosition{block.ID,j}
  switch sel.Sel.Name{case "Next":inner=pos;case "Other":other=pos;case "Read":outer=pos;outerSelector=sel}
 }}
 if inner.block==0||other.block==0||outer.block==0||outerSelector==nil{t.Fatal("actual real separate inner/alternate/outer site roster missing")}
 next:=&entry.Blocks[inner.block].Instrs[inner.index];alternate:=entry.Blocks[other.block].Instrs[other.index]
 nextTarget,otherTarget:=p.Function(next.Symbol),p.Function(alternate.Symbol)
 if nextTarget==nil||otherTarget==nil||nextTarget==otherTarget||nextTarget.Decl==nil||otherTarget.Decl==nil||
    !types.Identical(directFamilySignature(p,nextTarget.Signature),directFamilySignature(p,otherTarget.Signature)){
  t.Fatal("actual distinct same-signature alternate checked method target missing")
 }
 check:=func()bool{
  current:=index();outerOp:=entry.Blocks[outer.block].Instrs[outer.index]
  ref,ok:=b.Graph.Resolve(entry.Instance,outerSelector)
  return ok&&typedIRBoundSampledReceiverSourceStorage(current,ref,outerOp,outer)
 }
 if !check()||prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("actual original nested chain positive required")}
 oldSymbol,oldInstance:=next.Symbol,next.Instance
 next.Symbol,next.Instance=alternate.Symbol,alternate.Instance
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-ABI nested method target substitution should remain verifier-valid",err)}
 if check(){t.Fatal("wrong same-ABI nested constructor target borrowed original checked receiver receipt")}
 next.Symbol,next.Instance=oldSymbol,oldInstance
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if !check()||prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("actual original nested receiver restore differs")}
}

// A signature-compatible stored function call returning Word remains
// outside this exact statically selected nested MethodVal receipt.
func TestTypedIRChainedConcreteMethodReceiverIndirectHeld(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Word struct{n int}
func(w Word)Next(trace []int)Word{trace[0]+=w.n;return Word{w.n+1}}
func(w Word)Read(trace []int)int{return w.n+trace[0]}
func main(){trace:=[]int{0};w:=Word{3};f:=w.Next;println(f(trace).Read(trace))}
`)
 entry:=p.Function(p.Entry);ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual original ordinary index missing")}
 found:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRMethodRef{continue}
  checked,owner,_,ok:=ix.base.sourceLookup(op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
  if !ok||owner!=ix.base.source{t.Fatal("actual source selector missing")}
  sel:=checked.(*ast.SelectorExpr);if sel.Sel.Name!="Read"{continue};found++
  ce,ok:=ast.Unparen(sel.X).(*ast.CallExpr);r,yes:=b.Graph.Resolve(entry.Instance,sel)
  inner,iok:=ix.producer(op.Inputs[0])
  if !ok||!yes||!iok||inner.Op!=IRCall||inner.Callee==0{t.Fatal("actual indirect receiver source call missing")}
  ref,ok:=b.Graph.Resolve(entry.Instance,ce.Fun)
  if !ok||ref.Kind!=typedIRIndirectFunction{t.Fatal("actual source call is not stored callable indirect")}
  if typedIRBoundSampledReceiverSourceStorage(ix,r,op,typedIRStaticCallablePosition{block.ID,j}){t.Fatal("arbitrary stored callable receiver was granted direct nested method authority")}
 }}
 if found!=1{t.Fatal("actual original indirect receiver boundary missing")}
}
