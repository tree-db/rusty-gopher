package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Source-only measurement of one genuine reentered terminal on a
// stable immutable captured callback formal. Formation and helper
// ownership are independently proved; the existing final capture
// receipt is measured separately and is not modified.
func TestTypedIRCapturedReceiverFormalReenteredTerminalMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)[]int{
 alias:=op
 result:=r.rows
 for step:=a;step<=b;step+=4{
  result=alias(r.rows,step)
 }
 return result
}
func worker(out chan any){out<-uint16(21)}
func main(){
 rows:=[]int{6,9};r:=&Runner{rows:rows}
 count:=1;scratch:=[]int{5};old:=scratch
 out:=make(chan any,1);go worker(out)
 last:=r.apply(func(v []int,d int)[]int{count+=d;scratch[0]+=count;v[0]+=scratch[0];scratch=[]int{scratch[0]+2};return v},3,7)
 last[1]+=4
 println(rows[0],rows[1],old[0],scratch[0],count,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual checked ordinary caller frame missing")}
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var result IRSymbolID
  for _,id:=range f.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok&&o.Name()==name{
   if result!=0{t.Fatal("duplicate actual source local",name)};result=id
  }}
  if result==0{t.Fatal("actual source local missing",name)};return result
 }
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 var method,ctor,call IRInstr
 var formation,ctorAt,invoke typedIRStaticCallablePosition
 forms,ctors,calls,workers:=0,0,0,0
 var worker *IRFunction
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch{
  case op.Op==IRMethodRef:forms++;method=op;formation=at
  case op.Op==IRMakeClosure:ctors++;ctor=op;ctorAt=at
  case op.Op==IRCall&&op.Callee!=0:calls++;call=op;invoke=at
  case op.Op==IRGo:
   workers++;worker=p.Function(op.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,op)!=nil||len(op.Inputs)!=1{t.Fatal("actual independent worker target differs")}
   channel,ok:=ix.producer(op.Inputs[0])
   if !ok||channel.Op!=IRLoad||len(channel.Places)!=1||!whole(entry,channel.Places[0],local(entry,"out")){t.Fatal("actual independent worker channel differs")}
  }
 }}
 if forms!=1||ctors!=1||calls!=1||workers!=1||len(method.Results)!=1||len(method.Inputs)!=1||
    len(ctor.Inputs)!=0||len(ctor.Places)!=2||len(ctor.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=1||
    call.Callee!=method.Results[0]||call.Inputs[0]!=ctor.Results[0]||formation.block!=ctorAt.block||
    formation.index+1!=ctorAt.index||ctorAt.block!=invoke.block||!frame.once(invoke.block)||!ix.dominates(ctorAt,invoke)||
    len(frame.inputUses[ctor.Results[0]])!=1||frame.inputUses[ctor.Results[0]][0]!=invoke||frame.nonInput[ctor.Results[0]]{
  t.Fatal("actual singleton caller sampled method/captured callback/direct visible input differs")
 }
 methodEdge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||methodEdge==nil||methodEdge.target==nil||methodEdge.ref.Kind!=typedIRBoundMethod||
    methodEdge.constructorBlock!=formation.block||methodEdge.constructorIndex!=formation.index||
    methodEdge.callBlock!=invoke.block||methodEdge.callIndex!=invoke.index||
    !typedIRBoundSampledReceiverSourceStorage(ix,methodEdge.ref,method,formation){
  t.Fatal("actual independently authenticated receiver-helper call missing",err)
 }
 helper:=methodEdge.target
 if helper==worker||helper.Receiver==0||helper.Closure!=0||len(helper.Params)!=3||len(helper.Results)!=1{
  t.Fatal("actual concrete helper visible formal/receiver ABI differs")
 }
 source:=ix.base.source;sourceCall:=methodEdge.sourceCall
 literal,ok:=ast.Unparen(sourceCall.Args[0]).(*ast.FuncLit)
 if !ok||source==nil||source.Info==nil||p.SpanNode(literal)!=ctor.Span{
  t.Fatal("actual first visible captured literal source missing")
 }
 selector,ok:=ast.Unparen(sourceCall.Fun).(*ast.SelectorExpr)
 if !ok{t.Fatal("actual original private helper selector missing")}
 selection:=source.Info.Selections[selector]
 origin,yes:=source.Info.Uses[selector.Sel].(*types.Func)
 if selection==nil||selection.Kind()!=types.MethodVal||!yes||origin==nil||selection.Obj()!=origin||
    methodEdge.ref.Origin!=origin||source.Info.Defs[helper.Decl.Name]!=origin||
    len(census.checkedUses(source,origin))!=1{t.Fatal("actual complete private helper lexical source use differs")}
 previous:=ctorAt
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(call.Inputs);k++{
  proof.after=previous;proof.operandBlock=invoke.block
  value,ok:=proof.assignedValue(sourceCall.Args[k],call.Span,call.Inputs[k],methodEdge.ref.Signature.Params().At(k).Type(),invoke,0,true)
  if !ok||value!=call.Inputs[k]||!ix.dominates(previous,ix.positions[value])||
     !typedIRExplicitSameBlockArgumentEvents(ix,sourceCall.Args[k],value,previous,invoke){t.Fatal("actual original scalar loop bound argument receipt differs",k)}
  op,ok:=ix.producer(value)
  if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual scalar loop bound original producer differs")}
  n,ok:=constant.Int64Val(op.Constant)
  if !ok||n!=[]int64{3,7}[k-1]{t.Fatal("actual loop bound scalar discriminator differs")}
  previous=ix.positions[value]
 }
 if !typedIRExplicitSameBlockArgumentTail(ix,previous,invoke,nil){t.Fatal("actual original direct receiver method invocation tail differs")}
 closure:=b.Graph.Closure(ctor.Closure);target:=p.Function(ctor.Symbol)
 actual,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[literal].Type)
 if target==nil{t.Fatal("actual captured callback target missing")}
 sig:=directFamilySignature(p,target.Signature)
 if err!=nil||closure==nil||closure.Literal!=literal||closure.Instance!=entry.Instance||closure.Parent!=0||closure.Range!=nil||
    target==nil||target.Body!=literal.Body||target.Closure!=closure.ID||target.Receiver!=0||
    len(target.Captures)!=2||len(target.CapturedCells)!=0||len(closure.Captures)!=2||
    len(entry.CapturedCells)!=2||sig==nil||!types.Identical(actual,sig)||
    !types.Identical(methodEdge.ref.Signature.Params().At(0).Type(),sig)||
    !typedIRStaticCallableFamilyBody(b,target){
  t.Fatal("actual captured callback source/Graph/body/ABI missing",err)
 }
 count,scratch,old:=local(entry,"count"),local(entry,"scratch"),local(entry,"old")
 slots:=map[IRSymbolID]bool{count:true,scratch:true};seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if !slots[slot]||seen[slot]||!whole(entry,ctor.Places[k],slot)||p.Symbols[slot].Object!=closure.Captures[k].Var{
   t.Fatal("actual original whole mutable lexical cell differs")
  };seen[slot]=true
 }
 formationSite:=typedIRParentRegionSite{entry,ctorAt.block,ctorAt.index}
 capture:=&typedIRRegionImmediateClosureEffects{
  bindings:b,edges:map[typedIRParentRegionSite]*IRFunction{formationSite:target},targets:map[*IRFunction]bool{target:true},
  indices:map[*IRFunction]*typedIRStaticCallableIndex{entry:ix},captures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},
  captureOwners:map[IRSymbolID]*IRFunction{},captureLocals:map[*IRFunction]map[IRSymbolID]bool{},
 }
 if !capture.addCaptureReceipt(entry,target,closure,ctor)||!capture.completeCaptureCensus()||
    !capture.capturedBy(target,count)||!capture.capturedBy(target,scratch)||capture.captureOwners[old]!=nil||
    capture.captureOwners[count]!=entry||capture.captureOwners[scratch]!=entry||capture.captureOwners[helper.Receiver]!=nil{
  t.Fatal("actual independent formation-only source capture census differs")
 }
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b,literal:true}
 if hf==nil||!tx.actualReference(helper,typedIRParentRegionSite{entry,formation.block,formation.index})||
    len(tx.references[helper.Symbol])!=1{t.Fatal("actual independent helper physical incoming census differs")}
 formal,ok:=tx.formalRootWithReceiver(hf,sig,0,true)
 if !ok||formal==nil||formal.slot!=helper.Params[0]||formal.slot==helper.Receiver||!formal.formal{
  t.Fatal("actual independent concrete visible formal missing")
 }
 graph,ok:=hf.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=1||len(graph.loads)!=1||
    graph.storage[0].slot!=formal.slot||!graph.storage[0].formal||
    graph.storage[1].slot!=local(helper,"alias")||graph.storage[1].from!=formal.slot||graph.storage[1].formal{
  t.Fatal("actual immutable private formal/copy/terminal graph differs")
 }
 at,loadAt:=graph.calls[0],graph.loads[0]
 terminal,ok:=hf.instruction(at);load,yes:=hf.instruction(loadAt)
 if !ok||!yes||terminal.Op!=IRCall||terminal.Callee==0||len(terminal.Inputs)!=2||len(terminal.Results)!=1||
    load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||!whole(helper,load.Places[0],local(helper,"alias"))||
    terminal.Callee!=load.Results[0]||!hf.dominates(loadAt,at)||hf.once(at.block)||!hf.once(helper.Entry){
  t.Fatal("actual repeated terminal load is not the independently immutable once-entered helper formal")
 }
 // The actual call is in its checked original ForStmt body and its
 // real physical block is cyclic, not merely a count of static sites.
 var loop *ast.ForStmt
 ast.Inspect(helper.Body,func(n ast.Node)bool{if f,ok:=n.(*ast.ForStmt);ok{
  if loop!=nil{t.Fatal("unexpected second original helper loop")};loop=f
 };return true})
 callExpr,owner,_,ok:=hi.base.sourceLookup(terminal.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||owner!=hi.base.source||loop==nil{t.Fatal("actual original loop/callback source missing")}
 inLoop:=false;ast.Inspect(loop.Body,func(n ast.Node)bool{if n==callExpr{inLoop=true};return true})
 cond,ok:=loop.Cond.(*ast.BinaryExpr)
 if !inLoop||!ok||cond.Op!=token.LEQ||loop.Init==nil||loop.Post==nil{
  t.Fatal("actual original bounded data loop geometry differs")
 }
 init,ok:=loop.Init.(*ast.AssignStmt);post,yes:=loop.Post.(*ast.AssignStmt)
 if !ok||!yes||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||
    post.Tok!=token.ADD_ASSIGN||len(post.Lhs)!=1||len(post.Rhs)!=1{t.Fatal("actual checked loop initialization/post source differs")}
 stepSymbol:=local(helper,"step")
 initID,ok:=init.Lhs[0].(*ast.Ident);rhsID,yes:=init.Rhs[0].(*ast.Ident)
 lhs,lk:=cond.X.(*ast.Ident);rhs,rk:=cond.Y.(*ast.Ident);postID,pk:=post.Lhs[0].(*ast.Ident)
 amount:=owner.Info.Types[post.Rhs[0]].Value
 if !ok||!yes||!lk||!rk||!pk||owner.Info.Defs[initID]!=p.Symbols[stepSymbol].Object||
    owner.Info.Uses[rhsID]!=p.Symbols[helper.Params[1]].Object||
    owner.Info.Uses[lhs]!=p.Symbols[stepSymbol].Object||owner.Info.Uses[rhs]!=p.Symbols[helper.Params[2]].Object||
    owner.Info.Uses[postID]!=p.Symbols[stepSymbol].Object||amount==nil{t.Fatal("actual original checked loop step and bound identities differ")}
 increment,ok:=constant.Int64Val(amount);if !ok||increment!=4{t.Fatal("actual original loop increment differs")}

 visited:=map[IRBlockID]bool{};todo:=append([]IRBlockID(nil),helper.Blocks[at.block].Term.Targets...)
 cycle:=false
 for len(todo)>0{next:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if next==at.block{cycle=true;continue}
  if next==0||int(next)>=len(helper.Blocks)||visited[next]{continue}
  visited[next]=true;todo=append(todo,helper.Blocks[next].Term.Targets...)
 }
 if !cycle{t.Fatal("actual terminal physical CFG has no independently observed reentry")}
 // Actual materialized result is stored into the same checked result
 // slot after each terminal, then loaded by the distinct return.
 result:=local(helper,"result");step:=local(helper,"step")
 delta,ok:=hi.producer(terminal.Inputs[1])
 if !ok||delta.Op!=IRLoad||len(delta.Places)!=1||!whole(helper,delta.Places[0],step){t.Fatal("actual terminal scalar loop local differs")}
 callSource:=callExpr.(*ast.CallExpr)
 field,ok:=ast.Unparen(callSource.Args[0]).(*ast.SelectorExpr)
 if !ok||field.Sel.Name!="rows"||owner.Info.Selections[field]==nil||owner.Info.Selections[field].Kind()!=types.FieldVal{t.Fatal("actual receiver data field source differs")}
 recv,ok:=ast.Unparen(field.X).(*ast.Ident)
 data,yes:=hi.producer(terminal.Inputs[0])
 if !ok||owner.Info.Uses[recv]!=p.Symbols[helper.Receiver].Object||!yes||data.Op!=IRLoad||len(data.Places)!=1{
  t.Fatal("actual receiver data ABI differs")
 }
 fp:=helper.Places[data.Places[0]]
 if fp.Kind!=IRPlaceField||len(fp.Field)!=1||fp.Field[0]!=0||fp.Parent==0{t.Fatal("actual receiver data projection differs")}
 pp:=helper.Places[fp.Parent];base,ok:=hi.producer(pp.Base)
 if pp.Kind!=IRPlaceDeref||!ok||base.Op!=IRLoad||len(base.Places)!=1||!whole(helper,base.Places[0],helper.Receiver){t.Fatal("actual receiver data root differs")}
 stores,loopStores,helperReturns:=0,0,0
 for _,block:=range helper.Blocks[1:]{
  for j,op:=range block.Instrs{if op.Op==IRStore&&len(op.Places)==1&&whole(helper,op.Places[0],result){
   stores++;if len(op.Inputs)!=1{t.Fatal("actual result store arity differs")}
   if op.Inputs[0]==terminal.Results[0]{loopStores++;if block.ID!=at.block||j<=at.index{t.Fatal("actual terminal result store order differs")}}
  }}
  if block.Term.Kind==IRReturn{
   helperReturns++;if len(block.Term.Inputs)!=1{t.Fatal("actual sole helper return arity differs")}
   op,ok:=hi.producer(block.Term.Inputs[0]);if !ok||op.Op!=IRLoad||len(op.Places)!=1||!whole(helper,op.Places[0],result){t.Fatal("actual returned loop result slot differs")}
  }
 }
 if stores!=2||loopStores!=1||helperReturns!=1{t.Fatal("actual initial/result recurrence/return roster differs",stores,loopStores,helperReturns)}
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
 // The caller must retain the original scratch header before
 // formation and observe the rebound cell and the alias retained
 // by the actual repeated callback result after invocation.
 oldAt,lastAt,aliasWrite,aliasRead:=typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},typedIRStaticCallablePosition{},typedIRStaticCallablePosition{}
 lastSlot,rowsSlot:=local(entry,"last"),local(entry,"rows")
 observeOld,observeNew,observeCount:=false,false,false
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1{
   if whole(entry,op.Places[0],old){
    sample,ok:=ix.producer(op.Inputs[0]);if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(entry,sample.Places[0],scratch)||oldAt.block!=0||!ix.dominates(pos,ctorAt){t.Fatal("actual caller old header is not sampled before closure construction")};oldAt=pos
   }
   if whole(entry,op.Places[0],lastSlot){
    if lastAt.block!=0||op.Inputs[0]!=call.Results[0]||!ix.dominates(invoke,pos){t.Fatal("actual caller returned repeated callback alias differs")};lastAt=pos
   }
  }
  if len(op.Places)!=1||!ix.dominates(invoke,pos){continue}
  if op.Op==IRLoad&&whole(entry,op.Places[0],count){observeCount=true}
  pl:=entry.Places[op.Places[0]]
  if pl.Kind!=IRPlaceIndex{continue}
  base,ok:=ix.producer(pl.Base);key,ky:=ix.producer(pl.Index)
  if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{continue}
  k,ok:=constant.Int64Val(key.Constant);if !ok{continue}
  if k==1&&op.Op==IRStore&&whole(entry,base.Places[0],lastSlot){
   if aliasWrite.block!=0||!ix.dominates(lastAt,pos){t.Fatal("actual returned alias write differs")};aliasWrite=pos
  }
  if k==1&&op.Op==IRLoad&&whole(entry,base.Places[0],rowsSlot){
   if aliasRead.block!=0||!ix.dominates(aliasWrite,pos){t.Fatal("actual later original backing observation differs")};aliasRead=pos
  }
  if k==0&&op.Op==IRLoad&&whole(entry,base.Places[0],old){observeOld=true}
  if k==0&&op.Op==IRLoad&&whole(entry,base.Places[0],scratch){observeNew=true}
 }}
 if oldAt.block==0||lastAt.block==0||aliasWrite.block==0||aliasRead.block==0||!observeOld||!observeNew||!observeCount||
    len(worker.Captures)+len(worker.CapturedCells)!=0{t.Fatal("actual caller independent old/new/header/scalar/returned backing observations differ")}
 // Observe the prior final capture receipt and region boundary
 // separately. The preceding independent proof did not grant it.
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("prior nonreentered captured route unexpectedly certified repeated terminal")}
 if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("prior captured repeated terminal unexpectedly acquired ordinary carrier")}
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("prior captured repeated terminal unexpectedly emitted")}
}
