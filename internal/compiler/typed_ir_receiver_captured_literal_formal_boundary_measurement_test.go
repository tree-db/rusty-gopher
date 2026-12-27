package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Isolated source-only measurement. These captured cells are proved
// as actual formation-only ownership, not as cross-helper authority.
func TestTypedIRReceiverCapturedLiteralFormalBoundaryMeasurement(t *testing.T){
 const sourceText = `package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(r.rows,a)
 second:=op(r.rows,b)
 return first,second
}
func worker(out chan any){out<-uint16(21)}
func main(){
 rows:=[]int{6,9}
 r:=&Runner{rows:rows}
 count:=1
 scratch:=[]int{5}
 old:=scratch
 out:=make(chan any,1);go worker(out)
 first,second:=r.apply(func(v []int,d int)[]int{count+=d;scratch[0]+=count;v[0]+=scratch[0];scratch=[]int{scratch[0]+2};return v},3,7)
 first[1]+=4
 println(rows[0],second[1],old[0],scratch[0],count,(<-out).(uint16))
}
`
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,sourceText)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p);ix:=newTypedIRStaticCallableIndex(b,entry,files)
 frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual independent checked ordinary owner frame missing")}
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,s:=range f.Locals{if o,ok:=p.Symbols[s].Object.(*types.Var);ok&&o.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=s
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 var method,literal,call IRInstr
 var methodAt,literalAt,invoke typedIRStaticCallablePosition
 methods,literals,calls,workers:=0,0,0,0
 var worker *IRFunction
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMethodRef{methods++;method=i;methodAt=at}
  if i.Op==IRMakeClosure{literals++;literal=i;literalAt=at}
  if i.Op==IRCall&&i.Callee!=0{calls++;call=i;invoke=at}
  if i.Op==IRGo{
   workers++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker launch differs")}
   ch,ok:=ix.producer(i.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual independent worker channel differs")}
  }
 }}
 if methods!=1||literals!=1||calls!=1||workers!=1||len(method.Inputs)!=1||len(method.Results)!=1||
    len(literal.Inputs)!=0||len(literal.Places)!=2||len(literal.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=2||
    call.Callee!=method.Results[0]||call.Inputs[0]!=literal.Results[0]||call.Symbol!=0||
    methodAt.block!=literalAt.block||methodAt.index+1!=literalAt.index||literalAt.block!=invoke.block||!frame.once(invoke.block)||
    !frame.dominates(methodAt,literalAt)||!frame.dominates(literalAt,invoke){
  t.Fatal("actual distinct sampled receiver and visible callback constructor roles differ")
 }
 // Existing static callable proof authenticates the actual concrete
 // helper receiver formation and full original signature; the
 // callback remains a separate actual input, never its callee.
 methodEdge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||methodEdge==nil||methodEdge.target==nil||methodEdge.ref.Kind!=typedIRBoundMethod||
    methodEdge.constructorBlock!=methodAt.block||methodEdge.constructorIndex!=methodAt.index||
    methodEdge.callBlock!=invoke.block||methodEdge.callIndex!=invoke.index{
  t.Fatal("actual independently checked concrete helper method edge missing",err)
 }
 helper:=methodEdge.target
 sig:=methodEdge.ref.Signature
 if helper==worker||helper.Receiver==0||helper.Closure!=0||helper.Decl==nil||helper.Decl.Name.Name!="apply"||
    len(helper.Params)!=3||len(helper.Results)!=2||sig==nil||sig.Params().Len()!=3||sig.Results().Len()!=2{
  t.Fatal("actual method receiver and visible ABI formals differ")
 }
 receiver,ok:=ix.producer(method.Inputs[0])
 if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||!whole(entry,receiver.Places[0],local(entry,"r"))||
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt)||
    !typedIRBoundSampledReceiverSourceStorage(ix,methodEdge.ref,method,methodAt){
  t.Fatal("actual source receiver is not the independently sampled original pointer")
 }
 ce:=methodEdge.sourceCall;source:=ix.base.source
 selector,ok:=ast.Unparen(ce.Fun).(*ast.SelectorExpr)
 if !ok||source==nil||source.Info==nil{t.Fatal("actual concrete method source selector missing")}
 selection:=source.Info.Selections[selector]
 recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
 origin,yes:=source.Info.Uses[selector.Sel].(*types.Func)
 if selection==nil||selection.Kind()!=types.MethodVal||!ok||!yes||origin==nil||
    selection.Obj()!=origin||methodEdge.ref.Origin!=origin||source.Info.Defs[helper.Decl.Name]!=origin||
    source.Info.Uses[recv]!=p.Symbols[local(entry,"r")].Object{
  t.Fatal("actual checked method selection/source receiver identity differs")
 }
 sourceLiteral,ok:=ast.Unparen(ce.Args[0]).(*ast.FuncLit)
 if !ok||p.SpanNode(sourceLiteral)!=literal.Span||
    ix.positions[literal.Results[0]]!=literalAt||ix.definitions[literal.Results[0]]!=1||
    frame.nonInput[literal.Results[0]]||len(frame.inputUses[literal.Results[0]])!=1||
    frame.inputUses[literal.Results[0]][0]!=invoke||ix.base.uses[literal.Results[0]].calls!=0||
    !ix.base.uses[literal.Results[0]].forbidden{
  t.Fatal("actual visible callback is not the sole method input from the checked literal")
 }

 actual,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[sourceLiteral].Type)
 ref,found:=b.Graph.Resolve(entry.Instance,sourceLiteral)
 closure:=b.Graph.Closure(literal.Closure);target:=p.Function(literal.Symbol)
 if err!=nil||!found||ref.Kind!=typedIRClosureValue||ref.Closure!=literal.Closure||ref.DynamicInterface||ref.Signature==nil||
    closure==nil||closure.Literal!=sourceLiteral||closure.Range!=nil||closure.Parent!=0||closure.Instance!=entry.Instance||
    closure.Package!=source||target==nil||target.Package!=entry.Package||target.Closure!=literal.Closure||
    target.Receiver!=0||target.InitOwner||b.closures[closure.ID]!=target.Symbol||target.Body!=sourceLiteral.Body||
    !typedIRStaticCallableFamilyBody(b,target)||len(target.Captures)!=2||len(closure.Captures)!=2||
    len(target.CapturedCells)!=0||len(entry.CapturedCells)!=2||!typedIRWorkerLocalCells(b,entry){
  t.Fatal("actual checked captured callback source/Graph/body/owner differs",err)
 }
 callbackSig:=directFamilySignature(p,target.Signature)
 if callbackSig==nil||callbackSig.Results().Len()!=1||!types.Identical(actual,callbackSig)||
    !types.Identical(ref.Signature,callbackSig)||!types.Identical(closure.Signature,callbackSig)||
    !types.Identical(sig.Params().At(0).Type(),callbackSig)||!types.Identical(directFamilySignature(p,literal.Type),callbackSig)||
    !types.Identical(typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p,entry,literal.Results[0])),callbackSig){
  t.Fatal("actual checked callback signature and visible formal types differ")
 }
 // Independently measure original lexical cell ownership at the
 // actual constructor. This subset is formation-only: it does not
 // certify helper terminal invocations or any full new capture route.
 count,scratch,old:=local(entry,"count"),local(entry,"scratch"),local(entry,"old")
 ownerSlots:=map[IRSymbolID]bool{count:true,scratch:true};seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if !ownerSlots[slot]||seen[slot]||!whole(entry,literal.Places[k],slot)||
     p.Symbols[slot].Object!=closure.Captures[k].Var{t.Fatal("actual capture is not the exact original whole mutable lexical cell")}
  seen[slot]=true
 }
 formationSite:=typedIRParentRegionSite{entry,literalAt.block,literalAt.index}
 capture:=&typedIRRegionImmediateClosureEffects{
  bindings:b,edges:map[typedIRParentRegionSite]*IRFunction{formationSite:target},targets:map[*IRFunction]bool{target:true},
  indices:map[*IRFunction]*typedIRStaticCallableIndex{entry:ix},captures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},
  captureOwners:map[IRSymbolID]*IRFunction{},captureLocals:map[*IRFunction]map[IRSymbolID]bool{},
 }
 if !capture.addCaptureReceipt(entry,target,closure,literal)||!capture.completeCaptureCensus()||
    !capture.capturesTarget(target)||!capture.capturedBy(target,count)||!capture.capturedBy(target,scratch)||
    capture.captureOwners[old]!=nil||capture.captureOwners[helper.Receiver]!=nil||capture.captureOwners[count]!=entry||
    capture.captureOwners[scratch]!=entry{t.Fatal("actual selected capture formation-only whole owner/cell census differs")}
 // Exact ordered evaluated arguments after the already sampled
 // checked method receiver and callback formation, no general
 // signature-based method helper grant.
 previous:=literalAt
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(call.Inputs);k++{
  proof.after=previous;proof.operandBlock=invoke.block
  original,ok:=proof.assignedValue(ce.Args[k],call.Span,call.Inputs[k],sig.Params().At(k).Type(),invoke,0,true)
  if !ok||original!=call.Inputs[k]||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,ce.Args[k],original,previous,invoke){t.Fatal("actual original method scalar argument receipt differs",k)}
  op,ok:=ix.producer(original);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual method scalar producer differs")}
  n,ok:=constant.Int64Val(op.Constant);if !ok||n!=[]int64{3,7}[k-1]{t.Fatal("actual method scalar discriminator differs")}
  previous=ix.positions[original]
 }
 if !typedIRExplicitSameBlockArgumentTail(ix,previous,invoke,nil){t.Fatal("actual original receiver-method invocation tail differs")}
 // The concrete method has a separate real receiver symbol; its
 // first visible parameter is the checked callback formal, not a
 // guessed receiver/data offset or newly initialized local.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||helper.Decl.Type==nil||helper.Decl.Type.Params==nil||
    len(helper.Decl.Type.Params.List)==0||len(helper.Decl.Type.Params.List[0].Names)!=1{
  t.Fatal("actual concrete method formal source/physical frame missing")
 }
 def:=helper.Decl.Type.Params.List[0].Names[0]
 id:=helper.Params[0];sym:=p.Symbols[id];row:=census.rows[id]
 object,ok:=sym.Object.(*types.Var)
 if !ok||object==nil{t.Fatal("actual method first visible formal object missing")}
 actualFormal,err:=b.Graph.ActualType(helper.Instance,object.Type())
 if def.Name!="op"||hi.base.source.Info.Defs[def]!=object||
    b.locals[helper.Instance][object]!=id||helper.Receiver==id||sym.ID!=id||sym.Kind!=IRSymbolVar||
    sym.Global||sym.External||len(hf.symbolEffects[id])!=0||!row.prohibited||row.locals!=0||row.owner!=nil||
    row.physical!=helper||row.foreign||err!=nil||!types.Identical(actualFormal,callbackSig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sym.Type),callbackSig){
  t.Fatal("actual method first visible callback formal ABI/source object differs",err)
 }
 formalTx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 formal,ok:=formalTx.formalRootWithReceiver(hf,callbackSig,0,true)
 if !ok||formal==nil||formal.slot!=id||formal.object!=object||!formal.formal{
  t.Fatal("actual independently checked concrete method formal receipt missing")
 }
 if other,ok:=formalTx.formalRoot(hf,callbackSig,0);ok||other!=nil{t.Fatal("receiver formal borrowed ordinary receiverless signature authority")}
 graph,ok:=hf.walkCallableStorage(formal,target,callbackSig,typedIRRetainedMaterializedInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=2||
    graph.storage[0].slot!=id||!graph.storage[0].formal||graph.storage[1].slot!=local(helper,"alias")||
    graph.storage[1].from!=id||graph.storage[1].formal{
  t.Fatal("actual independent concrete method formal/copy/materialized terminal graph differs")
 }
 // Both real materialized terminal sites take the independently
 // checked method receiver field, not a guessed same-typed data alias.
 // A method receiver remains a separate ABI symbol.
 helperReceiver:=p.Symbols[helper.Receiver].Object
 if helperReceiver==nil{t.Fatal("actual checked concrete helper receiver object missing")}
 terminals:=map[IRSymbolID]typedIRStaticCallablePosition{}
 for _,at:=range graph.calls{
  i,ok:=hf.instruction(at)
  if !ok||i.Op!=IRCall||i.Callee==0||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual receiver helper terminal call differs")}
  expr,owner,_,ok:=hi.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual checked receiver helper terminal source missing")}
  ce:=expr.(*ast.CallExpr)
  sel,ok:=ast.Unparen(ce.Args[0]).(*ast.SelectorExpr)
  if !ok||sel.Sel.Name!="rows"{t.Fatal("actual terminal data expression is not the receiver field")}
  recv,ok:=ast.Unparen(sel.X).(*ast.Ident)
  field:=owner.Info.Selections[sel]
  value,yes:=hi.producer(i.Inputs[0])
  if !ok||owner.Info.Uses[recv]!=helperReceiver||field==nil||field.Kind()!=types.FieldVal||
     len(field.Index())!=1||field.Index()[0]!=0||!yes||value.Op!=IRLoad||len(value.Places)!=1{
   t.Fatal("actual terminal checked receiver field producer differs")
  }
  pl:=helper.Places[value.Places[0]]
  if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=0||pl.Parent==0||int(pl.Parent)>=len(helper.Places){
   t.Fatal("actual terminal physical pointer receiver projection differs")
  }
  parent:=helper.Places[pl.Parent];base,ok:=hi.producer(parent.Base)
  if parent.Kind!=IRPlaceDeref||!ok||base.Op!=IRLoad||len(base.Places)!=1||!whole(helper,base.Places[0],helper.Receiver){
   t.Fatal("actual terminal receiver field does not derive from original method receiver ABI")
  }
  delta,ok:=hi.producer(i.Inputs[1])
  if !ok||delta.Op!=IRLoad||len(delta.Places)!=1{t.Fatal("actual terminal scalar input differs")}
  param:=helper.Places[delta.Places[0]].Symbol
  if param!=helper.Params[1]&&param!=helper.Params[2]||!whole(helper,delta.Places[0],param)||terminals[param].block!=0{
   t.Fatal("actual independent terminal scalar formal differs")
  }
  terminals[param]=at
 }
 if len(terminals)!=2||!hi.dominates(terminals[helper.Params[1]],terminals[helper.Params[2]]){
  t.Fatal("actual receiver helper terminal order differs")
 }
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 site:=typedIRParentRegionSite{entry,methodAt.block,methodAt.index}
 if !tx.actualReference(helper,site)||len(tx.references[helper.Symbol])!=1||
    len(census.checkedUses(source,origin))!=1{
  t.Fatal("actual complete private receiver helper reference roster differs")
 }

 // Independently inspect actual callback body effects and caller's old
 // alias/new header observations. The helper writes its receiver slice via
 // each terminal, while the callback's captured cells remain lexical
 // entry Places and the worker is not a cell owner.
 type observed struct{pos typedIRStaticCallablePosition;value IRValueID;place IRPlaceID}
 countStore,scratchStore,scratchIndex,dataIndex:=observed{},observed{},observed{},observed{}
 // Use actual captured target producers independently of the
 // retained caller and helper source indices.
 defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
 for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
  if _,exists:=defs[v];exists{t.Fatal("duplicate actual captured target SSA")};defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
 }}}
 var ret IRValueID
 returns:=0
 for _,block:=range target.Blocks[1:]{
  for j,i:=range block.Instrs{
   if i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1{continue}
   pl:=target.Places[i.Places[0]];current:=observed{typedIRStaticCallablePosition{block.ID,j},i.Inputs[0],i.Places[0]}
   if whole(target,i.Places[0],count){if countStore.pos.block!=0{t.Fatal("unexpected extra count store")};countStore=current}
   if whole(target,i.Places[0],scratch){if scratchStore.pos.block!=0{t.Fatal("unexpected extra scratch header store")};scratchStore=current}
   if pl.Kind==IRPlaceIndex{
    base,index:=defs[pl.Base],defs[pl.Index]
    if base.Op!=IRLoad||len(base.Places)!=1||index.Op!=IRConst||index.Constant==nil{t.Fatal("actual captured indexed place producer differs")}
    n,ok:=constant.Int64Val(index.Constant);if !ok||n!=0{t.Fatal("actual captured indexed key differs")}
    switch {
    case whole(target,base.Places[0],scratch):if scratchIndex.pos.block!=0{t.Fatal("unexpected extra scratch index store")};scratchIndex=current
    case whole(target,base.Places[0],target.Params[0]):if dataIndex.pos.block!=0{t.Fatal("unexpected extra receiver data index store")};dataIndex=current
    default:t.Fatal("actual captured callback indexed store used unrelated place")
    }
   }
  }
  if block.Term.Kind==IRReturn{
   if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual captured callback alias return differs")}
   returns++;ret=block.Term.Inputs[0]
  }
 }
 rows:=[]observed{countStore,scratchIndex,dataIndex,scratchStore}
 for k,row:=range rows{
  if row.pos.block==0||k>0&&(row.pos.block!=rows[k-1].pos.block||rows[k-1].pos.index>=row.pos.index){
   t.Fatal("actual ordered count, old scratch element, receiver field data and header rebind stores differ",k)
  }
 }
 add:=func(row observed)(IRInstr,IRInstr){
  t.Helper();sum:=defs[row.value]
  if sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2{t.Fatal("actual original effect addition missing")}
  return defs[sum.Inputs[0]],defs[sum.Inputs[1]]
 }
 loaded:=func(i IRInstr,id IRSymbolID)bool{return i.Op==IRLoad&&len(i.Places)==1&&whole(target,i.Places[0],id)}
 left,right:=add(countStore);if !loaded(left,count)||!loaded(right,target.Params[1]){t.Fatal("actual scalar cell mutation body differs")}
 left,right=add(scratchIndex);if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=scratchIndex.place||!loaded(right,count){t.Fatal("actual old slice element updated by captured scalar differs")}
 left,right=add(dataIndex)
 if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=dataIndex.place||right.Op!=IRLoad||len(right.Places)!=1{
  t.Fatal("actual receiver field data mutation differs")
 }
 sampledScratch:=target.Places[right.Places[0]];sampleBase:=defs[sampledScratch.Base]
 zeroIndex:=func(pl IRPlace)bool{
  key:=defs[pl.Index]
  if key.Op!=IRConst||key.Constant==nil{return false}
  n,ok:=constant.Int64Val(key.Constant);return ok&&n==0
 }
 if sampledScratch.Kind!=IRPlaceIndex||!zeroIndex(sampledScratch)||!loaded(sampleBase,scratch){t.Fatal("actual data mutation did not read original captured scratch cell")}
 rebind:=defs[scratchStore.value]
 if rebind.Op!=IRComposite||len(rebind.Inputs)!=1{t.Fatal("actual captured slice header rebinding expression differs")}
 newElem:=defs[rebind.Inputs[0]]
 if newElem.Op!=IRBinary||newElem.Token!=token.ADD||len(newElem.Inputs)!=2{t.Fatal("actual new header data expression differs")}
 oldElem,next:=defs[newElem.Inputs[0]],defs[newElem.Inputs[1]]
 if oldElem.Op!=IRLoad||len(oldElem.Places)!=1||next.Op!=IRConst||next.Constant==nil{
  t.Fatal("actual new scratch header does not depend on old captured data")
 }
 n,nok:=constant.Int64Val(next.Constant);oldPlace:=target.Places[oldElem.Places[0]]
 if !nok||n!=2||oldPlace.Kind!=IRPlaceIndex||!zeroIndex(oldPlace)||!loaded(defs[oldPlace.Base],scratch)||
    returns!=1||!loaded(defs[ret],target.Params[0])||positions[ret].block!=scratchStore.pos.block||positions[ret].index<=scratchStore.pos.index{
  t.Fatal("actual rebound scratch/returned original receiver slice order differs")
 }
 oldStore:=typedIRStaticCallablePosition{};observeOld,observeNew,observeCount:=false,false,false
 firstSlot,secondSlot:=local(entry,"first"),local(entry,"second")
 returned:=map[IRSymbolID]typedIRStaticCallablePosition{}
 aliasWrite,aliasRead:=typedIRStaticCallablePosition{},typedIRStaticCallablePosition{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&whole(entry,i.Places[0],old){
   h,ok:=ix.producer(i.Inputs[0]);if !ok||h.Op!=IRLoad||len(h.Places)!=1||!whole(entry,h.Places[0],scratch)||oldStore.block!=0||!ix.dominates(at,literalAt){
    t.Fatal("actual caller old scratch copy is not sampled before closure creation")
   };oldStore=at
  }
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   for k,slot:=range []IRSymbolID{firstSlot,secondSlot}{if whole(entry,i.Places[0],slot){
    if returned[slot].block!=0||i.Inputs[0]!=call.Results[k]||!ix.dominates(invoke,at){t.Fatal("actual caller returned slice store differs",k)}
    returned[slot]=at
   }}
  }
  if len(i.Places)==1&&ix.dominates(invoke,at){
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceIndex{
    base,ok:=ix.producer(pl.Base);key,ky:=ix.producer(pl.Index)
    if ok&&ky&&base.Op==IRLoad&&len(base.Places)==1&&key.Op==IRConst&&key.Constant!=nil{
     k,kok:=constant.Int64Val(key.Constant)
     if kok&&k==1&&i.Op==IRStore&&whole(entry,base.Places[0],firstSlot){
      if aliasWrite.block!=0||!ix.dominates(returned[firstSlot],at){t.Fatal("actual caller returned first alias element write differs")};aliasWrite=at
     }
     if kok&&k==1&&i.Op==IRLoad&&whole(entry,base.Places[0],secondSlot){
      if aliasRead.block!=0||!ix.dominates(returned[secondSlot],at)||!ix.dominates(aliasWrite,at){t.Fatal("actual later second alias element observation differs")};aliasRead=at
     }
    }
   }
  }
  if i.Op!=IRLoad||len(i.Places)!=1||!ix.dominates(invoke,at){continue}
  if whole(entry,i.Places[0],count){observeCount=true}
  pl:=entry.Places[i.Places[0]]
  if pl.Kind!=IRPlaceIndex{continue}
  base,ok:=ix.producer(pl.Base)
  if !ok||base.Op!=IRLoad||len(base.Places)!=1{continue}
  if whole(entry,base.Places[0],old){observeOld=true}
  if whole(entry,base.Places[0],scratch){observeNew=true}
 }}
 if oldStore.block==0||!observeOld||!observeNew||!observeCount||len(returned)!=2||aliasWrite.block==0||aliasRead.block==0||len(worker.Captures)+len(worker.CapturedCells)!=0{
  t.Fatal("actual independent caller old/new alias and captured scalar observations differ")
 }
 // The independently proved formation-only capture census above is
 // deliberately not a full helper-transfer authority. Observe the
 // old source admission, region and emitter boundaries separately.
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{
  t.Fatal("capture through actual receiver helper unexpectedly became source-certified")
 }
 if got:=prepareTypedIRParentRegion(p,q,true);got!=nil{t.Fatal("previous capture/formal route unexpectedly gained ordinary parent region")}
 if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("previous capture/formal route unexpectedly gained mixed ordinary carrier")}
 if e:=emitTypedIR(p,q);e==nil{t.Fatal("previous capture/formal route unexpectedly emitted")}
}
