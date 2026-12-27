package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Actual source-only qualification of a genuine reentered terminal
// on a separately stable immutable captured callback formal. The
// original once-formed owner cells and actual ordinary/shared cut
// are independently proved before the planned fresh command runs.
func TestTypedIRCapturedReceiverFormalReenteredTerminalParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-captured-helper-reentered-terminal-parity","main.go"))
 if err!=nil||len(raw)!=593||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="fd760c2ed23986cffe2915f155c65453f56bb367"{
  t.Fatal("different planned original repeated captured helper source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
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
 // Authenticate the actual recurrence and exit-load custody, not merely
 // source tokens or a graph cycle. The original caller bounds are 3,7.
 // A changed physical increment could preserve the cycle but visit only 3.
 type loopReceipt struct{preheader,condition,body,post,exit IRBlockID; increment,returned typedIRStaticCallablePosition}
 loopRows:=func() (loopReceipt,bool){
  zi:=newTypedIRStaticCallableIndex(b,helper,files)
  zf:=newTypedIRRetainedMethodFrame(zi,census)
  if zi==nil||zf==nil{return loopReceipt{},false}
  sourceLoad:=func(v IRValueID,slot IRSymbolID,span IRSpan)bool{
   op,ok:=zi.producer(v)
   return ok&&op.Op==IRLoad&&len(op.Places)==1&&whole(helper,op.Places[0],slot)&&op.Span==span
  }
  row:=loopReceipt{body:at.block}
  var initAt,postAt,copyAt,compareAt typedIRStaticCallablePosition
  stepStores,resultStores,loopStores,returns:=0,0,0,0
  boundA,boundB:=int64(3),int64(7)
  stepDelta:=int64(0)
  for _,block:=range helper.Blocks[1:]{
   term:=block.Term
   if term.Kind==IRBranch&&term.Span==p.SpanNode(loop)&&len(term.Inputs)==1&&len(term.Targets)==2{
    if row.condition!=0{return loopReceipt{},false}
    op,ok:=zi.producer(term.Inputs[0])
    if !ok||op.Op!=IRBinary||op.Token!=token.LEQ||len(op.Inputs)!=2||op.Span!=p.SpanNode(cond)||
       !sourceLoad(op.Inputs[0],step,p.SpanNode(lhs))||!sourceLoad(op.Inputs[1],helper.Params[2],p.SpanNode(rhs))||
       term.Targets[0]!=at.block||term.Targets[1]==at.block{return loopReceipt{},false}
    row.condition,row.exit=block.ID,term.Targets[1]
    compareAt=zi.positions[term.Inputs[0]]
   }
   for j,op:=range block.Instrs{
    if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
    pos:=typedIRStaticCallablePosition{block.ID,j}
    if whole(helper,op.Places[0],result){
     resultStores++
     if op.Inputs[0]==terminal.Results[0]{loopStores++;if block.ID!=at.block||j<=at.index{return loopReceipt{},false}}
    }
    if !whole(helper,op.Places[0],step){continue}
    stepStores++
    switch op.Span{
    case p.SpanNode(init):
     if initAt.block!=0||!sourceLoad(op.Inputs[0],helper.Params[1],p.SpanNode(rhsID)){return loopReceipt{},false};initAt=pos;row.preheader=block.ID
    case p.SpanNode(loop):
     // The actual Go version may recreate this iteration variable in
     // the post block. That physical self-copy is not another increment.
     if copyAt.block!=0||!sourceLoad(op.Inputs[0],step,p.SpanNode(loop)){return loopReceipt{},false};copyAt=pos
    case p.SpanNode(post):
     sum,ok:=zi.producer(op.Inputs[0])
     if postAt.block!=0||!ok||sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2||sum.Span!=p.SpanNode(post)||
        !sourceLoad(sum.Inputs[0],step,p.SpanNode(post)){return loopReceipt{},false}
     amount,ok:=zi.producer(sum.Inputs[1])
     if !ok||amount.Op!=IRConst||amount.Constant==nil||amount.Span!=p.SpanNode(post.Rhs[0]){return loopReceipt{},false}
     stepDelta,ok=constant.Int64Val(amount.Constant)
     if !ok||stepDelta!=4{return loopReceipt{},false}
     postAt=pos;row.post=block.ID;row.increment=zi.positions[sum.Inputs[1]]
    default:return loopReceipt{},false
    }
   }
   if term.Kind==IRReturn{
    returns++
    if len(term.Inputs)!=1{return loopReceipt{},false}
    op,ok:=zi.producer(term.Inputs[0]);pos:=zi.positions[term.Inputs[0]]
    if !ok||op.Op!=IRLoad||len(op.Places)!=1||!whole(helper,op.Places[0],result)||pos.block!=block.ID||pos.index>=len(block.Instrs){return loopReceipt{},false}
    row.returned=pos
   }
  }
  fresh,err:=typedIRLoopFresh(owner,loop)
  if err!=nil||((copyAt.block!=0)!=fresh)||stepStores!=2+map[bool]int{false:0,true:1}[fresh]||
     initAt.block==0||compareAt.block!=row.condition||row.condition==0||row.exit==0||row.returned.block!=row.exit||postAt.block==0||
     resultStores!=2||loopStores!=1||returns!=1||
     !zf.dominates(initAt,compareAt)||!zf.dominates(compareAt,at)||!zf.dominates(compareAt,row.returned)||
     copyAt.block!=0&&(copyAt.block!=postAt.block||!zf.dominates(copyAt,postAt)){return loopReceipt{},false}
  jump:=func(from,to IRBlockID)bool{term:=helper.Blocks[from].Term;return term.Kind==IRJump&&term.Span==p.SpanNode(loop)&&len(term.Targets)==1&&term.Targets[0]==to}
  if !jump(row.preheader,row.condition)||!jump(row.body,row.post)||!jump(row.post,row.condition){return loopReceipt{},false}
  // Exact symbolic evaluation of the independently authenticated
  // physical scalar init/LEQ/add recurrence at the actual checked
  // caller inputs: true at 3 and 7, false after next value 11.
  first:=boundA;second:=first+stepDelta;exit:=second+stepDelta
  if first!=3||second!=7||exit!=11||first>boundB||second>boundB||exit<=boundB{return loopReceipt{},false}
  return row,true
 }
 receipt,ok:=loopRows()
 if !ok{t.Fatal("actual physical step initialization/condition true-body/post increment/backedge and exit result load custody differs")}
 // Mutate just the actual integer increment. The ordinary IR verifier
 // still accepts, but the independent physical recurrence oracle refuses.
 incr:=&helper.Blocks[receipt.increment.block].Instrs[receipt.increment.index]
 originalConstant:=incr.Constant;incr.Constant=constant.MakeInt64(5)
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("changed concrete loop increment should remain verifier-valid",err)}
 if _,ok:=loopRows();ok{t.Fatal("physical loop oracle accepted increment five with same cycle")}
 incr.Constant=originalConstant
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 // Flip only the actual condition successor order. The original
 // checked LEQ predicate and actual callback/exit blocks remain,
 // with their whole IR/source identity. This is a valid CFG but no
 // longer the source's true-body / false-exit control.
 conditionBranch:=&helper.Blocks[receipt.condition].Term
 originalTargets:=conditionBranch.Targets
 conditionBranch.Targets=[]IRBlockID{receipt.exit,receipt.body}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("swapped loop condition targets should remain verifier-valid",err)}
 if _,ok:=loopRows();ok{t.Fatal("physical loop oracle accepted reversed condition successors")}
 conditionBranch.Targets=originalTargets
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 // Move the exact returned result load to the preheader, after the
 // initialized result slot store. It still dominates the return, but
 // observes the original snapshot instead of the final loop result.
 exitBlock:=&helper.Blocks[receipt.exit];preBlock:=&helper.Blocks[receipt.preheader]
 originalExit:=append([]IRInstr(nil),exitBlock.Instrs...);originalPre:=append([]IRInstr(nil),preBlock.Instrs...)
 returned:=exitBlock.Instrs[receipt.returned.index]
 exitBlock.Instrs=append(append([]IRInstr(nil),originalExit[:receipt.returned.index]...),originalExit[receipt.returned.index+1:]...)
 preBlock.Instrs=append(append([]IRInstr(nil),originalPre...),returned)
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("preheader result snapshot should remain verifier-valid",err)}
 if _,ok:=loopRows();ok{t.Fatal("physical result oracle accepted preheader snapshot instead of exit load")}
 exitBlock.Instrs=originalExit;preBlock.Instrs=originalPre
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if restored,ok:=loopRows();!ok||restored!=receipt{t.Fatal("original physical loop receipt not restored")}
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
 // Rejoin the independently authenticated source graph to the exact
 // actual repeated terminal receipt and whole ordinary ownership
 // and separate shared worker cut. The caller remains once formed.
 inspect:=func(){
  t.Helper()
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||got==nil||!got.capturesTarget(target)||len(got.captureOwners)!=2||
     got.captureOwners[count]!=entry||got.captureOwners[scratch]!=entry||got.captureOwners[old]!=nil{
   t.Fatal("actual stable repeated captured callback source receipt missing")
  }
  receipt:=got.directLiteralFormals[target]
  if receipt==nil||!receipt.captured||receipt.owner!=entry||receipt.target!=target||receipt.formation!=ctorAt||
     receipt.transfer==nil||!receipt.transfer.capturedLiteral||!receipt.transfer.directLiteral||!receipt.transfer.helperMethod||
     receipt.transfer.helper!=helper||receipt.transfer.reference!=formation||receipt.transfer.load!=ctorAt||
     receipt.transfer.call!=invoke||receipt.transfer.argument!=0||receipt.transfer.formal!=helper.Params[0]||
     len(receipt.sites)!=2||len(receipt.transfer.repeatedCapturedTerminals)!=1||
     !receipt.transfer.repeatedCapturedTerminals[at]||got.edges[formationSite]!=target||got.invocations[formationSite]!=nil{
   t.Fatal("actual original formation and exact repeated terminal receipt rosters differ")
  }
  site:=typedIRParentRegionSite{helper,at.block,at.index}
  if !got.exactCapturedFormalTerminal(site,target)||got.invocations[site]!=target||got.edges[site]!=target{
   t.Fatal("actual independent repeated helper terminal captured receipt missing")
  }
  scoped,ok:=typedIRRetainedInvocationNonrecursiveNeeded(got)
  if !ok||len(scoped)!=3||!scoped[entry]||!scoped[helper]||!scoped[target]{
   t.Fatal("actual repeated captured inter-frame recursion fence does not own original owner/helper/target")
  }
  region:=prepareTypedIRParentRegion(p,q,true)
  if region==nil||!region.owns(helper)||region.mixed[helper]||!region.owns(target)||region.owns(worker)||
     region.ordinaryCaptureCount(entry)!=2||!region.ordinaryCaptureSlot(entry,count)||!region.ordinaryCaptureSlot(entry,scratch)||
     region.ordinaryCaptureSlot(entry,old)||!region.value(entry,ctor.Results[0])||
     region.immediateClosureTarget(entry,ctorAt.block,ctorAt.index,ctor)!=target||
     region.immediateMethodTarget(entry,formation.block,formation.index,method)!=helper||
     region.immediateMethodTarget(entry,invoke.block,invoke.index,call)!=helper{
   t.Fatal("actual repeated captured source private cells/helper did not survive whole ordinary cut")
  }
  for _,place:=range ctor.Places{if !region.place(entry,place){t.Fatal("actual original ordinary capture Place missing")}}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||plan.spawned[worker.Symbol]!=nil||
     !plan.region.ordinaryCaptureSlot(entry,count)||!plan.region.ordinaryCaptureSlot(entry,scratch)||plan.region.owns(worker){
   t.Fatal("actual repeated capture and independent direct worker did not compose",err)
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
}


// Actual source inter-frame recursive owner/helper/literal cycle.
// No recursive execution is attempted. Derive all three real
// invocation edges independently and check the new repeated
// captured-terminal SCC fence rather than confusing formation
// ownership with an executed call.
func TestTypedIRRepeatedCapturedTerminalSynchronousRecursionHeld(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a int)[]int{
 alias:=op;result:=r.rows
 for i:=0;i<a;i++{result=alias(result,i)}
 return result
}
func run(n int)int{
 r:=&Runner{rows:[]int{5}};count:=1
 result:=r.apply(func(v []int,d int)[]int{
  if d<0{count+=run(d)}
  count+=d;v[0]+=count;return v
 },3)
 return result[0]+n
}
func worker(out chan any){out<-uint16(21)}
func main(){
 out:=make(chan any,1);go worker(out)
 println(run(1),(<-out).(uint16))
}
`)
 got,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||got==nil||len(got.directLiteralFormals)!=1{t.Fatal("actual noninterframe source repeated terminal receipt missing before recursion cut")}
 sites:=map[typedIRParentRegionSite][]*IRFunction{}
 without:=map[typedIRParentRegionSite][]*IRFunction{}
 for target,receipt:=range got.directLiteralFormals{
  if target==nil||receipt==nil||!receipt.captured||receipt.owner==nil||receipt.owner==p.Function(p.Entry)||
     receipt.transfer==nil||receipt.transfer.helper==nil||len(receipt.transfer.repeatedCapturedTerminals)!=1{
   t.Fatal("actual recursive original owner/helper/literal repeated receipt differs")
  }
  owner,edge:=receipt.owner,receipt.transfer;helper:=edge.helper
  if owner.Decl==nil||owner.Decl.Name.Name!="run"||helper.Receiver==0||target.Closure==0{
   t.Fatal("actual checked distinct recursive source bodies missing")
  }
  ix:=got.indices[owner]
  if ix==nil{t.Fatal("actual original recursive owner source index missing")}
  callSite:=typedIRParentRegionSite{owner,edge.call.block,edge.call.index}
  call:=owner.Blocks[callSite.b].Instrs[callSite.j]
  method,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,owner,call,ix)
  if err!=nil||method==nil||method.target!=helper||method.ref.Kind!=typedIRBoundMethod{t.Fatal("actual recursive owner→private helper call edge differs",err)}
  sites[callSite]=[]*IRFunction{helper};without[callSite]=[]*IRFunction{helper}
  for pos:=range edge.repeatedCapturedTerminals{
   site:=typedIRParentRegionSite{helper,pos.block,pos.index}
   if !got.exactCapturedFormalTerminal(site,target)||got.invocations[site]!=target{t.Fatal("actual helper→captured terminal call edge differs")}
   sites[site]=[]*IRFunction{target};without[site]=[]*IRFunction{target}
  }
  back:=0
  for _,block:=range target.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op!=IRCall||op.Callee!=0||op.Symbol!=owner.Symbol{continue}
   actual,ok:=typedIRRegionDirectTarget(b,target,op)
   if !ok||actual!=owner{t.Fatal("actual literal→recursive owner direct call target differs")}
   back++
   sites[typedIRParentRegionSite{target,block.ID,j}]=[]*IRFunction{owner}
  }}
  if back!=1{t.Fatal("actual direct recursive backedge differs")}
 }
 // Both are explicit independently proved subsets of the actual
 // invocation-site roster. Removing the one real recursive edge
 // distinguishes the SCC predicate; no source/physical mutation.
 if len(sites)!=3||len(without)!=2||!typedIRRetainedMultiFormalInvocationsNonrecursive(p,without,got)||
    typedIRRetainedMultiFormalInvocationsNonrecursive(p,sites,got){
  t.Fatal("actual repeated captured invocation SCC did not distinguish its real recursive backedge")
 }
 // Independently rejoin the full actual parent effect scan.
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("actual recursive repeated captured source acquired whole ordinary authority")}
 if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("actual recursive repeated captured source acquired ordinary carrier")}
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("actual recursive repeated captured source unexpectedly emitted")}
}
