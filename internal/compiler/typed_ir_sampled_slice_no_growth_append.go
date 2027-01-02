package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "reflect"
)

// A fact is about one actual sampled slice descriptor, not an assertion
// that its backing elements are immutable. The backing is the original
// checked literal/make value (zero denotes a checked nil descriptor).
// No allocator or call/provider authority follows from this receipt.
type typedIRSampledSliceDescriptor struct {
 backing IRValueID
 slot IRSymbolID
 offset,length,capacity int64
}
type typedIRSampledSliceContext struct {
 frame *typedIRRetainedMethodFrame
 proof *typedIRExplicitReceiverStorage
}
type typedIRSampledSliceAppendReceipt struct {
 base,tail typedIRSampledSliceDescriptor
 count int64
}

func (x *typedIRSampledSliceContext) bound(expr ast.Expr,id IRValueID,before typedIRStaticCallablePosition)(int64,bool) {
 if x==nil||x.proof==nil||expr==nil{return 0,false}
 proof:=x.proof
 v:=proof.source.Info.Types[ast.Unparen(expr)].Value
 if v==nil||v.Kind()!=constant.Int{return 0,false}
 n,ok:=constant.Int64Val(v)
 want:=typedIRMethodSiteValueType(proof.p,proof.f,id)
 if !ok||n<0||want==nil{return 0,false}
 basic,ok:=types.Unalias(want).Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsInteger==0||
  !proof.value(expr,id,want,before,0,false){return 0,false}
 return n,true
}

// Rejoin every checked source use and every actual physical slot
// occurrence. By-value loads can expose the backing payload; they
// cannot expose the private slice-header slot. A projection or address
// of that slot, hidden owner/capture, extra write or missing lexical
// use instead makes its geometry unknown.
func (x *typedIRSampledSliceContext) local(source *ast.Ident,id IRValueID,at typedIRStaticCallablePosition,depth int,active map[IRValueID]bool)(typedIRSampledSliceDescriptor,bool) {
 fail:=typedIRSampledSliceDescriptor{}
 frame,proof:=x.frame,x.proof
 index,p,f:=frame.index,proof.p,proof.f
 if proof.source==nil||proof.source.Type==nil||proof.source.Info==nil{return fail,false}
 obj,ok:=proof.source.Info.Uses[source].(*types.Var)
 if !ok||obj==nil{return fail,false}
 slot:=proof.b.locals[f.Instance][obj]
 if !frame.census.owns(f,slot){return fail,false}
 want:=proof.actual(source)
 if want==nil||!typedIRMethodSiteIdentical(want,typedIRMethodSiteType(p,p.Symbols[slot].Type)){return fail,false}
 lexical:=func(id *ast.Ident)bool{
  if id==nil||!id.Pos().IsValid()||proof.source.Info.Uses[id]!=obj{return false}
  scope:=proof.source.Type.Scope().Innermost(id.Pos())
  if scope==nil{return false}
  _,object:=scope.LookupParent(id.Name,id.Pos())
  return object==obj
 }
 uses:=map[IRSpan]*ast.Ident{}
 for _,use:=range frame.census.checkedUses(proof.source,obj){
  if !index.base.frame[use]||!lexical(use){return fail,false}
  span:=p.SpanNode(use)
  if span.File==0||uses[span]!=nil{return fail,false}
  uses[span]=use
 }
 // Independently detect a missing checker Uses entry in the actual
 // lexical body, without conflating an independently bound shadow.
 valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  use,ok:=n.(*ast.Ident)
  if !ok||use.Name!=obj.Name()||proof.source.Info.Defs[use]!=nil{return valid}
  if proof.source.Info.Uses[use]==obj{
   valid=valid&&uses[p.SpanNode(use)]==use
  }else if proof.source.Info.Uses[use]==nil&&use.Pos().IsValid(){
   scope:=proof.source.Type.Scope().Innermost(use.Pos())
   if scope!=nil{_,object:=scope.LookupParent(use.Name,use.Pos());if object==obj{valid=false}}
  }
  return valid
 })
 if !valid||uses[p.SpanNode(source)]!=source{return fail,false}
 var init *typedIRRetainedSlotInitialization
 var stored IRValueID
 loads:=map[IRSpan]typedIRStaticCallablePosition{}
 for _,pid:=range frame.roots[slot]{
  if pid==0||int(pid)>=len(f.Places)||frame.projected[pid]||len(frame.placeUses[pid])!=1{return fail,false}
  loc:=frame.placeUses[pid][0]
  op,ok:=frame.instruction(loc)
  if !ok||!typedIRRetainedPlainLocalEffect(op)||op.Symbol!=0||len(op.Places)!=1||op.Places[0]!=pid{return fail,false}
  place:=f.Places[pid]
  if place.Kind!=IRPlaceSymbol||place.ID!=pid||place.Symbol!=slot||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=p.Symbols[slot].Type{return fail,false}
  switch op.Op {
  case IRStore:
   if init!=nil||len(op.Inputs)!=1||len(op.Results)!=0||op.Type!=0{return fail,false}
   stored=op.Inputs[0]
   producer,ok:=index.producer(stored)
   if !ok{return fail,false}
   init,ok=frame.initializeSlot(producer,index.positions[stored])
   if !ok||init.slot!=slot||init.object!=obj||init.root!=pid||init.store!=loc||
      !typedIRMethodSiteIdentical(init.actual,want){return fail,false}
  case IRLoad:
   use:=uses[op.Span]
   if use==nil||loads[op.Span].block!=0||!lexical(use)||len(op.Inputs)!=0||len(op.Results)!=1||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,op.Results[0]),want)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),want)||
    !proof.symbol(use,pid,want){return fail,false}
   loads[op.Span]=loc
   if use==source&&(loc!=index.positions[id]||op.Results[0]!=id){return fail,false}
  default:return fail,false
  }
 }
 if init==nil||len(loads)!=len(uses)||loads[p.SpanNode(source)]!=index.positions[id]{return fail,false}
 for span:=range uses{
  loc,ok:=loads[span]
  if !ok||!frame.dominates(init.store,loc)||loc==init.store{return fail,false}
 }
 if !index.dominates(index.positions[id],at){return fail,false}
 fact,ok:=x.origin(init.rhs,stored,init.store,depth+1,active)
 if !ok{return fail,false}
 fact.slot=slot
 return fact,true
}

func (x *typedIRSampledSliceContext) origin(expr ast.Expr,id IRValueID,before typedIRStaticCallablePosition,depth int,active map[IRValueID]bool)(typedIRSampledSliceDescriptor,bool) {
 fail:=typedIRSampledSliceDescriptor{}
 if x==nil||x.frame==nil||x.proof==nil||expr==nil||id==0||depth>64||active[id]{return fail,false}
 active[id]=true
 defer delete(active,id)
 proof:=x.proof
 index,p,f:=proof.index,proof.p,proof.f
 expr=ast.Unparen(expr)
 want:=typedIRMethodSiteValueType(p,f,id)
 if want==nil{return fail,false}
 slice,ok:=types.Unalias(want).Underlying().(*types.Slice)
 if !ok{return fail,false}
 op,ok:=index.producer(id)
 at:=index.positions[id]
 if !ok||len(op.Results)!=1||op.Results[0]!=id||!index.dominates(at,before)||
  !proof.span(expr,op.Span)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),want){return fail,false}
 // Checked nil may have the contextual slice type at its source span.
 if ident,ok:=expr.(*ast.Ident);ok&&proof.source.Info.Uses[ident]==types.Universe.Lookup("nil"){
  actual:=proof.actual(ident)
  if !typedIRMethodSiteIdentical(actual,types.Typ[types.UntypedNil])||
   !types.AssignableTo(actual,want)||op.Op!=IRZero||!typedIRRetainedPlainLocalEffect(op)||
   op.Symbol!=0||len(op.Inputs)+len(op.Places)!=0{return fail,false}
  return fail,true
 }
 if !typedIRMethodSiteIdentical(proof.actual(expr),want){return fail,false}
 switch a:=expr.(type){
 case *ast.CompositeLit:
  // Existing complete checked literal shape, including sparse keyed
  // extent and every original evaluated operand; Index is not arity.
  if op.Op!=IRComposite||op.Index<0||!proof.value(a,id,want,before,depth+1,true){return fail,false}
  n:=int64(op.Index)
  return typedIRSampledSliceDescriptor{backing:id,length:n,capacity:n},true
 case *ast.CallExpr:
  if !typedIRNoGrowthBuiltin(proof.source.Info,a,"make")||op.Op!=IRMake||
   !typedIRNoGrowthIRBuiltin(p,op,"make")||!typedIRRetainedPlainLocalEffect(op)||
   len(op.Places)!=0||(len(a.Args)!=2&&len(a.Args)!=3)||len(op.Inputs)!=len(a.Args)-1||
   !proof.source.Info.Types[a.Args[0]].IsType()||!typedIRMethodSiteIdentical(proof.actual(a.Args[0]),want){return fail,false}
  l,ok:=x.bound(a.Args[1],op.Inputs[0],at)
  if !ok{return fail,false}
  c:=l
  if len(a.Args)==3{
   c,ok=x.bound(a.Args[2],op.Inputs[1],at)
   if !ok||!index.dominates(index.positions[op.Inputs[0]],index.positions[op.Inputs[1]]){return fail,false}
  }
  if l>c{return fail,false}
  return typedIRSampledSliceDescriptor{backing:id,length:l,capacity:c},true
 case *ast.SliceExpr:
  plain:=op;plain.BoundMask=0
  if op.Op!=IRSliceView||!typedIRRetainedPlainLocalEffect(plain)||op.Symbol!=0||
    len(op.Places)!=0||len(op.Inputs)<1{return fail,false}
  prior,ok:=x.origin(a.X,op.Inputs[0],at,depth+1,active)
  if !ok{return fail,false}
  sourceType:=typedIRMethodSiteValueType(p,f,op.Inputs[0]);if sourceType==nil{return fail,false}
  sourceSlice,ok:=types.Unalias(sourceType).Underlying().(*types.Slice)
  if !ok||!typedIRMethodSiteIdentical(sourceSlice.Elem(),slice.Elem()){return fail,false}
  bounds:=[3]int64{0,prior.length,prior.capacity}
  var mask uint8
  next:=1
  previous:=index.positions[op.Inputs[0]]
  for j,arg:=range []ast.Expr{a.Low,a.High,a.Max}{
   if arg==nil{continue}
   if next>=len(op.Inputs){return fail,false}
   n,ok:=x.bound(arg,op.Inputs[next],at)
   current:=index.positions[op.Inputs[next]]
   if !ok||!index.dominates(previous,current){return fail,false}
   bounds[j]=n;mask|=1<<uint(j);next++;previous=current
  }
  if next!=len(op.Inputs)||op.BoundMask!=mask||a.Slice3!=(mask&4!=0)||
   a.Slice3&&mask&2==0||bounds[0]>bounds[1]||bounds[1]>bounds[2]||bounds[2]>prior.capacity||
   prior.offset<0||prior.capacity<0||prior.offset>int64(^uint64(0)>>1)-prior.capacity{return fail,false}
  return typedIRSampledSliceDescriptor{backing:prior.backing,offset:prior.offset+bounds[0],length:bounds[1]-bounds[0],capacity:bounds[2]-bounds[0]},true
 case *ast.Ident:
  return x.local(a,id,before,depth,active)
 }
 return fail,false
}

// Keep this independent of the existing guarded-formal and map-range
// proofs. On refusal the ordinary default allocator boundary is
// unchanged. Authenticate the complete original append operand order
// independently of the descriptor fact and retain the existing checked
// conversion tail; no source or physical row is accepted by shape alone.
func (e irRustEmitter) checkedOrdinarySampledSliceAppend(i IRInstr)*typedIRSampledSliceAppendReceipt{
 p,f:=e.p,e.fn
 plain:=i;plain.Spread=false
 if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.Entry==0||len(p.TestRoots)!=0||
  p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
  e.sharedPointers!=nil||e.interfaces==nil||e.interfaces.familyBindings==nil||
  f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Decl==nil||f.Body!=f.Decl.Body||
  e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<0||
  e.instructionIndex>=len(f.Blocks[e.block].Instrs)||!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex],i)||
  i.Op!=IRAppend||!typedIRRetainedPlainLocalEffect(plain)||!typedIRNoGrowthIRBuiltin(p,i,"append")||
  len(i.Places)!=0||len(i.Inputs)<2||len(i.Results)!=1||verifyTypedIRFunction(p,f)!=nil{return nil}
 b:=e.interfaces.familyBindings
 if b.Program!=p||b.Graph==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return nil}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source==nil||ix.base.source.Info==nil{return nil}
 at:=typedIRStaticCallablePosition{e.block,e.instructionIndex}
 expr,source,_,ok:=ix.base.sourceLookup(i.Span,func(expr ast.Expr)bool{_,yes:=expr.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source||!ix.instructionAt(at,i){return nil}
 call:=expr.(*ast.CallExpr)
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||source.Info.Uses[id]!=types.Universe.Lookup("append")||p.SpanNode(call)!=i.Span||
  len(call.Args)!=len(i.Inputs)||call.Ellipsis.IsValid()!=i.Spread||i.Spread&&len(i.Inputs)!=2{return nil}
 result:=typedIRMethodSiteValueType(p,f,i.Results[0])
 baseWant:=typedIRMethodSiteValueType(p,f,i.Inputs[0])
 if result==nil||baseWant==nil||!typedIRMethodSiteIdentical(result,baseWant)||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),result){return nil}
 slice,ok:=types.Unalias(baseWant).Underlying().(*types.Slice)
 if !ok{return nil}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 if !typedIRMethodSiteIdentical(proof.actual(call),result){return nil}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{return nil}
 ctx:=&typedIRSampledSliceContext{frame:frame,proof:proof}
 receipt:=&typedIRSampledSliceAppendReceipt{count:int64(len(i.Inputs)-1)}
 previous:=typedIRStaticCallablePosition{at.block,-1}
 expected:=map[typedIRStaticCallablePosition]bool{}
 var converted []IRValueID
 for k,arg:=range call.Args{
  want:=slice.Elem()
  if k==0{want=baseWant}else if i.Spread{
   want=typedIRMethodSiteValueType(p,f,i.Inputs[k]);if want==nil{return nil}
   tail,ok:=types.Unalias(want).Underlying().(*types.Slice)
   if !ok||!typedIRMethodSiteIdentical(tail.Elem(),slice.Elem()){return nil}
  }
  proof.operandBlock=at.block
  original,_,ok:=proof.checkedAssignmentRoot(arg,i.Span,i.Inputs[k],want,at)
  if !ok{return nil}
  footprint:=typedIRCheckedArgumentProducerFootprint(ix,arg,original,previous,at)
  if footprint==nil||len(footprint.physicalProducers)==0{return nil}
  if k==0{
   first:=footprint.end.index
   for pos:=range footprint.physicalProducers{
    if pos.block!=at.block||pos.index<0{return nil}
    if pos.index<first{first=pos.index}
   }
   previous=typedIRStaticCallablePosition{at.block,first-1};footprint.after=previous
  }
  // Slot initializers can precede this argument's expression window;
  // their separate stable-slot/source proof supplies that provenance.
  proof.after=typedIRStaticCallablePosition{};proof.operandBlock=0
  if k==0||i.Spread{
   fact,yes:=ctx.origin(arg,original,at,0,map[IRValueID]bool{})
   if !yes{return nil}
   if k==0{receipt.base=fact}else{receipt.tail=fact;receipt.count=fact.length}
  }else{
   proof.after=previous;proof.operandBlock=at.block
   actual,yes:=proof.assignedValue(arg,i.Span,i.Inputs[k],want,at,0,true)
   if !yes||actual!=original{return nil}
  }
  if !footprint.orderedEffectsFromActualBoundary(arg,k==0){return nil}
  for row:=range footprint.physicalProducers{
   if expected[row]{return nil};expected[row]=true
  }
  if original!=i.Inputs[k]{converted=append(converted,i.Inputs[k])}
  previous=footprint.end
 }
 if !typedIRCheckedSameBlockOperationConversionTail(ix,previous,at,converted,i,IRAppend){return nil}
 for _,v:=range converted{pos:=ix.positions[v];if expected[pos]{return nil};expected[pos]=true}
 if expected[at]{return nil};expected[at]=true
 // This is an exact source-expression physical roster, not a callable
 // transfer. Reuse the data-only existing complete-row census.
 rows:=&typedIRRetainedFormalTransferIndex{bindings:b}
 if !rows.completeDirectArgumentRows(ix,i.Span,expected){return nil}
 base:=receipt.base
 if base.length<0||base.capacity<base.length||receipt.count<0||receipt.count>base.capacity-base.length||
  int64(int(receipt.count))!=receipt.count{return nil}
 return receipt
}
