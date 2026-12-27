package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

// Measure the existing ordinary callable route without a shared
// worker or parent-region authority. The per-iteration lexical
// header cell and outer accumulated cell are distinct source
// objects, the private callback is used at two actual repeated
// terminal sites, and the checked error result propagates. This
// source-only measurement neither executes nor changes the program.
func TestTypedIRWorkerlessRepeatedCallerCapturedErrorOrdinarySource(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Stop int
func(s Stop) Error()string{return "stop"}
type Runner struct{rows []int}
func(r *Runner) Each(fn func(int)error,reverse bool)error{
 if reverse{
  for i:=len(r.rows)-1;i>=0;i--{
   if err:=fn(r.rows[i]);err!=nil{return err}
  }
  return nil
 }
 for _,v:=range r.rows{
  if err:=fn(v);err!=nil{return err}
 }
 return nil
}
func main(){
 batches:=[][]int{{2,8},{2,5,8}}
 total:=0
 for pass,values:=range batches{
  r:=&Runner{rows:values}
  leaf:=[]int{pass}
  initial:=leaf
  err:=r.Each(func(v int)error{
   total+=v
   leaf[0]+=v
   leaf=[]int{leaf[0]+1}
   if v==5{return Stop(v)}
   return nil
  },pass!=0)
  println(initial[0],leaf[0],total,err!=nil)
 }
 println(total)
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual workerless original source frame missing")}
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,slot:=range f.Locals{if o,ok:=p.Symbols[slot].Object.(*types.Var);ok&&o.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=slot
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false}
  pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 total,leaf,initial:=local(entry,"total"),local(entry,"leaf"),local(entry,"initial")
 var method,ctor,call IRInstr
 var methodAt,ctorAt,invoke,outerDecl,innerDecl typedIRStaticCallablePosition
 methods,ctors,calls:=0,0,0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRGo||op.Op==IRGoClosure||op.Op==IRGoIndirect||op.Op==IRGoMethod{t.Fatal("workerless actual source gained unrelated worker")}
  if f!=entry{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch {
  case op.Op==IRMethodRef:methods++;method=op;methodAt=at
  case op.Op==IRMakeClosure:ctors++;ctor=op;ctorAt=at
  case op.Op==IRCall&&op.Callee!=0:calls++;call=op;invoke=at
  case op.Op==IRDeclare&&op.Symbol==total:
   if outerDecl.block!=0{t.Fatal("duplicate actual outer cell declaration")};outerDecl=at
  case op.Op==IRDeclare&&op.Symbol==leaf:
   if innerDecl.block!=0{t.Fatal("duplicate actual per-iteration header declaration")};innerDecl=at
  }
 }}}
 if methods!=1||ctors!=1||calls!=1||len(method.Inputs)!=1||len(method.Results)!=1||
    len(ctor.Inputs)!=0||len(ctor.Places)!=2||len(ctor.Results)!=1||len(call.Inputs)!=2||len(call.Results)!=1||
    call.Callee!=method.Results[0]||call.Inputs[0]!=ctor.Results[0]||methodAt.block!=ctorAt.block||
    methodAt.index+1!=ctorAt.index||!frame.dominates(ctorAt,invoke)||frame.once(ctorAt.block)||
    !frame.graph().reachable(ctorAt.block)||!frame.graph().cyclic[ctorAt.block]||
    outerDecl.block==0||innerDecl.block==0||!frame.once(outerDecl.block)||frame.once(innerDecl.block)||
    !frame.dominates(outerDecl,ctorAt)||!frame.dominates(innerDecl,ctorAt)||
    len(frame.inputUses[ctor.Results[0]])!=1||frame.inputUses[ctor.Results[0]][0]!=invoke||frame.nonInput[ctor.Results[0]]{
  t.Fatal("actual repeated workerless closure formation and outer/per-iteration declaration custody differs")
 }
 // Check the original actual source MethodVal and separate literal
 // operand against the concrete declared target and sampled receiver.
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source||source==nil||source.Info==nil{t.Fatal("actual workerless checked call source missing")}
 actualCall:=expr.(*ast.CallExpr)
 sel,ok:=ast.Unparen(actualCall.Fun).(*ast.SelectorExpr)
 if !ok||len(actualCall.Args)!=2{t.Fatal("actual workerless concrete method source differs")}
 ref,ok:=b.Graph.Resolve(entry.Instance,sel)
 helper:=p.Function(method.Symbol);target:=p.Function(ctor.Symbol)
 selection:=source.Info.Selections[sel]
 if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Instance!=method.Instance||ref.Selection!=selection||
    selection==nil||selection.Kind()!=types.MethodVal||helper==nil||helper.Instance!=ref.Instance||
    helper.Receiver==0||helper.Decl==nil||helper.Decl.Name.Name!="Each"||len(helper.Params)!=2||len(helper.Results)!=1||
    source.Info.Defs[helper.Decl.Name]!=ref.Origin||target==nil||target.Closure!=ctor.Closure{
  t.Fatal("actual workerless concrete method/Graph target differs")
 }
 recv,ok:=ast.Unparen(sel.X).(*ast.Ident)
 receiver,yes:=ix.producer(method.Inputs[0])
 if !ok||!yes||source.Info.Uses[recv]!=p.Symbols[local(entry,"r")].Object||receiver.Op!=IRLoad||
    len(receiver.Places)!=1||!whole(entry,receiver.Places[0],local(entry,"r"))||
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt){t.Fatal("actual sampled receiver source object differs")}
 literal,ok:=ast.Unparen(actualCall.Args[0]).(*ast.FuncLit)
 if !ok||literal==nil{t.Fatal("actual original first visible captured source missing")}
 closure:=b.Graph.Closure(ctor.Closure)
 litRef,yes:=b.Graph.Resolve(entry.Instance,literal)
 if !ok||!yes||litRef.Kind!=typedIRClosureValue||litRef.Closure!=ctor.Closure||closure==nil||
    closure.Literal!=literal||closure.Instance!=entry.Instance||closure.Parent!=0||closure.Range!=nil||
    closure.Package!=source||target.Body!=literal.Body||target.Receiver!=0||
    len(target.Captures)!=2||len(closure.Captures)!=2||len(entry.CapturedCells)!=2||len(target.CapturedCells)!=0{
  t.Fatal("actual workerless original direct captured literal source and concrete target differs")
 }
 var originalLoop *ast.RangeStmt
 ast.Inspect(entry.Body,func(node ast.Node)bool{
  if r,ok:=node.(*ast.RangeStmt);ok{if originalLoop!=nil{t.Fatal("unexpected second original caller range")};originalLoop=r}
  return true
 })
 if originalLoop==nil{t.Fatal("actual caller range source missing")}
 inLoop:=false;ast.Inspect(originalLoop.Body,func(node ast.Node)bool{if node==actualCall{inLoop=true};return true})
 if !inLoop{t.Fatal("actual callback formation not owned by original caller range")}
 slots:=map[IRSymbolID]bool{total:true,leaf:true};seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if !slots[slot]||seen[slot]||!whole(entry,ctor.Places[k],slot)||p.Symbols[slot].Object!=closure.Captures[k].Var||
     !closure.Captures[k].SharedCell||closure.Captures[k].Owner!=entry.Decl{t.Fatal("actual original per-iteration/outer lexical cells differ")}
  seen[slot]=true
 }
 sig:=directFamilySignature(p,target.Signature)
 errorType:=types.Universe.Lookup("error").Type()
 if sig==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
    !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])||
    !types.Identical(sig.Results().At(0).Type(),errorType)||
    !types.Identical(typedIRMethodSiteValueType(p,entry,call.Results[0]),errorType)||
    !types.Identical(ref.Signature.Params().At(0).Type(),sig)||!types.Identical(ref.Signature.Results().At(0).Type(),errorType){
  t.Fatal("actual ordinary literal and helper checked error ABI differ")
 }
 // Measure the original helper formal independently of parent
 // region or receiver-formal transfer product authorization.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||helper.Decl.Type==nil||len(helper.Decl.Type.Params.List)==0||
    len(helper.Decl.Type.Params.List[0].Names)!=1{t.Fatal("actual checked private method visible formal source missing")}
 formal:=helper.Params[0];row:=census.rows[formal];obj,ok:=p.Symbols[formal].Object.(*types.Var)
 def:=helper.Decl.Type.Params.List[0].Names[0]
 if !ok||obj==nil||hi.base.source.Info.Defs[def]!=obj||b.locals[helper.Instance][obj]!=formal||
    formal==helper.Receiver||len(hf.symbolEffects[formal])!=0||!row.prohibited||row.locals!=0||
    row.owner!=nil||row.physical!=helper||row.foreign||!types.Identical(typedIRMethodSiteType(p,p.Symbols[formal].Type),sig){
  t.Fatal("actual independent original callback formal ABI/storage differs")
 }
 uses:=map[*ast.Ident]bool{};terminals:=map[IRBlockID]bool{}
 for _,id:=range hf.roots[formal]{
  if !whole(helper,id,formal)||hf.projected[id]||len(hf.placeUses[id])!=1{t.Fatal("actual original callback formal Place use differs")}
  loadAt:=hf.placeUses[id][0];load,ok:=hf.instruction(loadAt)
  if !ok||load.Op!=IRLoad||len(load.Results)!=1||len(load.Inputs)!=0||len(load.Places)!=1{t.Fatal("actual callback formal load differs")}
  v:=load.Results[0];use:=hi.base.uses[v]
  if use.forbidden||use.calls!=1||!hf.nonInput[v]||len(hf.inputUses[v])!=0{t.Fatal("actual callback formal escapes or differs from its sole callee use")}
  at:=typedIRStaticCallablePosition{use.block,use.index};terminal,ok:=hf.instruction(at)
  if !ok||terminal.Op!=IRCall||terminal.Callee!=v||len(terminal.Inputs)!=1||len(terminal.Results)!=1||
     !hf.dominates(loadAt,at)||hf.once(at.block)||!hf.graph().reachable(at.block)||!hf.graph().cyclic[at.block]||
     terminals[at.block]||!types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Results[0]),errorType){
   t.Fatal("actual repeated original callback terminal/error result differs")
  }
  actual,owner,_,ok:=hi.base.sourceLookup(terminal.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual helper terminal source missing")}
  ce:=actual.(*ast.CallExpr);sourceID,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
  if !ok||uses[sourceID]||owner.Info.Uses[sourceID]!=obj||p.SpanNode(sourceID)!=load.Span{t.Fatal("actual original terminal source formal identity differs")}
  uses[sourceID]=true;terminals[at.block]=true
  // Independently trace each actual error SSA into its checked
  // short local store, nil comparison and early return load.
  var errorSlot IRSymbolID
  errorStore:=typedIRStaticCallablePosition{}
  for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==terminal.Results[0]&&len(op.Places)==1{
    pl:=helper.Places[op.Places[0]]
    if pl.Kind!=IRPlaceSymbol||errorSlot!=0||!hf.dominates(at,typedIRStaticCallablePosition{block.ID,j}){t.Fatal("actual terminal error result store differs")}
    errorSlot=pl.Symbol;errorStore=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
  if errorSlot==0{t.Fatal("actual original terminal error short store missing")}
  // Rejoin the actual original IfStmt, its checked short error
  // declaration, non-nil comparison, and original returned source id.
  var guard *ast.IfStmt
  ast.Inspect(helper.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.IfStmt)
   if !ok{return true}
   init,ok:=x.Init.(*ast.AssignStmt)
   if !ok||len(init.Rhs)!=1||init.Rhs[0]!=ce{return true}
   if guard!=nil{t.Fatal("duplicate actual callback error guard")};guard=x;return true
  })
  if guard==nil||guard.Else!=nil||len(guard.Body.List)!=1{t.Fatal("actual original callback error guard source missing")}
  init,ok:=guard.Init.(*ast.AssignStmt);condition,yes:=guard.Cond.(*ast.BinaryExpr);returned,rk:=guard.Body.List[0].(*ast.ReturnStmt)
  if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||!yes||condition.Op!=token.NEQ||!rk||len(returned.Results)!=1{t.Fatal("actual original callback error guard source shape differs")}
  declared,ok:=ast.Unparen(init.Lhs[0]).(*ast.Ident);checked,yes:=ast.Unparen(condition.X).(*ast.Ident)
  nilID,nk:=ast.Unparen(condition.Y).(*ast.Ident);retID,rk:=ast.Unparen(returned.Results[0]).(*ast.Ident)
  errorObj:=p.Symbols[errorSlot].Object
  if !ok||!yes||!nk||!rk||owner.Info.Defs[declared]!=errorObj||owner.Info.Uses[checked]!=errorObj||
     owner.Info.Uses[nilID]!=types.Universe.Lookup("nil")||owner.Info.Uses[retID]!=errorObj{
   t.Fatal("actual original guard declaration/comparison/return error object differs")
  }
  // Source oracle only: independently rebuild actual physical producers,
  // exact comparison and branch result, true error return and false
  // continuation to the same callback terminal, never another exit.
  type errorFlowReceipt struct{comparison typedIRStaticCallablePosition;branch,yes,no IRBlockID}
  flow:=func()(errorFlowReceipt,bool){
   fail:=func()(errorFlowReceipt,bool){return errorFlowReceipt{},false}
   zi:=newTypedIRStaticCallableIndex(b,helper,files);zf:=newTypedIRRetainedMethodFrame(zi,census)
   if zi==nil||zf==nil{return fail()}
   var result errorFlowReceipt
   reads,returns:=0,0
   for _,block:=range helper.Blocks[1:]{
    for j,op:=range block.Instrs{
     if op.Op!=IRIsNil||len(op.Inputs)!=1{continue}
     pos:=typedIRStaticCallablePosition{block.ID,j}
     load,ok:=zi.producer(op.Inputs[0])
     if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(helper,load.Places[0],errorSlot){continue}
     reads++
     if op.Token!=token.NEQ||len(op.Results)!=1||op.Span!=p.SpanNode(condition)||
        load.Span!=p.SpanNode(checked)||!zf.dominates(errorStore,zi.positions[op.Inputs[0]])||
        !zf.dominates(zi.positions[op.Inputs[0]],pos){return fail()}
     term:=block.Term
     if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=op.Results[0]||
        len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||term.Span!=p.SpanNode(guard)||
        len(zf.inputUses[op.Results[0]])!=0||!zf.nonInput[op.Results[0]]{return fail()}
     result=errorFlowReceipt{pos,block.ID,term.Targets[0],term.Targets[1]}
    }
    if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1{
     load,ok:=zi.producer(block.Term.Inputs[0])
     if ok&&load.Op==IRLoad&&len(load.Places)==1&&whole(helper,load.Places[0],errorSlot){
      returns++
     }
    }
   }
   if reads!=1||returns!=1||result.yes==0||result.no==0||result.yes==at.block||result.no==at.block{return fail()}
   yesBlock:=helper.Blocks[result.yes];term:=yesBlock.Term
   if term.Kind!=IRReturn||len(term.Inputs)!=1||term.UseResultSlots||term.Span!=p.SpanNode(returned){return fail()}
   load,ok:=zi.producer(term.Inputs[0]);pos:=zi.positions[term.Inputs[0]]
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(helper,load.Places[0],errorSlot)||
      load.Span!=p.SpanNode(retID)||pos.block!=result.yes||!zf.dominates(errorStore,pos)||
      !zf.dominates(pos,typedIRStaticCallablePosition{result.yes,len(yesBlock.Instrs)}){return fail()}
   // The false successor is a continuation, not the error return.
   // Require a genuine actual reentry path to this same terminal,
   // without passing the non-nil return or another early exit.
   visited:=map[IRBlockID]bool{}
   todo:=[]IRBlockID{result.no}
   reaches:=false
   for len(todo)>0{
    next:=todo[len(todo)-1];todo=todo[:len(todo)-1]
    if next==at.block{reaches=true;continue}
    if next==0||int(next)>=len(helper.Blocks)||visited[next]||next==result.yes{continue}
    visited[next]=true;nextBlock:=helper.Blocks[next]
    if nextBlock.Term.Kind==IRReturn||nextBlock.Term.Kind==IRUnreachable{continue}
    todo=append(todo,nextBlock.Term.Targets...)
   }
   if !reaches||helper.Blocks[result.no].Term.Kind!=IRJump{return fail()}
   return result,true
  }
  receipt,ok:=flow()
  if !ok{t.Fatal("actual physical non-nil branch returns stored callback error and false loop continuation differs")}
  // Two verifier-valid source-oracle controls; the existing source
  // and original data SSA are deliberately not rewritten. Both
  // changes would have passed the previous independent counts.
  comparison:=&helper.Blocks[receipt.comparison.block].Instrs[receipt.comparison.index]
  oldToken:=comparison.Token;comparison.Token=token.EQL
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("changed nil comparator polarity should remain verifier-valid",err)}
  if _,ok:=flow();ok{t.Fatal("actual error flow oracle accepted opposite nil comparison")}
  comparison.Token=oldToken
  if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  branch:=&helper.Blocks[receipt.branch].Term
  originalTargets:=branch.Targets
  branch.Targets=[]IRBlockID{receipt.no,receipt.yes}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("swapped nil/error branch targets should remain verifier-valid",err)}
  if _,ok:=flow();ok{t.Fatal("actual error flow oracle accepted swapped branch targets")}
  branch.Targets=originalTargets
  if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if restored,ok:=flow();!ok||restored!=receipt{t.Fatal("actual original error flow receipt not restored")}
 }
 lexical:=census.checkedUses(hi.base.source,obj)
 if len(terminals)!=2||len(uses)!=2||len(lexical)!=2||!uses[lexical[0]]||!uses[lexical[1]]||lexical[0]==lexical[1]{
  t.Fatal("actual complete two repeated callback formal source/physical terminal roster differs")
 }
 // Actual captured callback updates the outer scalar and local
 // header cells, then returns either nil or one boxed checked Stop.
 defs:=map[IRValueID]IRInstr{};outerWrites,headerWrites,indexWrites,boxedReturns,nilReturns:=0,0,0,0,0
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
  if _,dup:=defs[v];dup{t.Fatal("duplicate actual captured callback producer")};defs[v]=op
 }}}
 for _,block:=range target.Blocks[1:]{
  for _,op:=range block.Instrs{if op.Op==IRStore&&len(op.Inputs)==1&&len(op.Places)==1{
   if whole(target,op.Places[0],total){outerWrites++}
   if whole(target,op.Places[0],leaf){if defs[op.Inputs[0]].Op!=IRComposite{t.Fatal("actual repeated header rebind producer differs")};headerWrites++}
   pl:=target.Places[op.Places[0]]
   if pl.Kind==IRPlaceIndex{base:=defs[pl.Base];if base.Op==IRLoad&&len(base.Places)==1&&whole(target,base.Places[0],leaf){indexWrites++}}
  }}
  if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1{
   prod:=defs[block.Term.Inputs[0]]
   switch prod.Op{
   case IRZero:nilReturns++
   case IRBox:
    if len(prod.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,target,block.Term.Inputs[0]),errorType){t.Fatal("actual callback boxed error return type differs")}
    concrete:=typedIRMethodSiteValueType(p,target,prod.Inputs[0]);if concrete==nil{t.Fatal("actual original boxed concrete error type missing")}
    named,ok:=types.Unalias(concrete).(*types.Named)
    if !ok||named.Obj().Name()!="Stop"||named.Obj().Pkg()!=source.Type{t.Fatal("actual callback concrete original Stop error source differs")}
    boxedReturns++
   default:t.Fatal("actual callback error return producer not original nil/box")
   }
  }
 }
 if outerWrites!=1||headerWrites!=1||indexWrites!=1||boxedReturns!=1||nilReturns!=1{
  t.Fatal("actual callback independent mutation and nil/concrete error result roster differs",outerWrites,headerWrites,indexWrites,boxedReturns,nilReturns)
 }
 oldAt:=typedIRStaticCallablePosition{};oldSeen,newSeen,totalSeen:=false,false,false
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&whole(entry,op.Places[0],initial)&&len(op.Inputs)==1{
   sample,ok:=ix.producer(op.Inputs[0]);if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(entry,sample.Places[0],leaf)||oldAt.block!=0||!ix.dominates(at,ctorAt){t.Fatal("actual per-iteration old alias sample differs")};oldAt=at
  }
  if op.Op!=IRLoad||len(op.Places)!=1||!ix.dominates(invoke,at){continue}
  if whole(entry,op.Places[0],total){totalSeen=true}
  pl:=entry.Places[op.Places[0]]
  if pl.Kind==IRPlaceIndex{
   sample,ok:=ix.producer(pl.Base)
   if !ok||sample.Op!=IRLoad||len(sample.Places)!=1{continue}
   if whole(entry,sample.Places[0],initial){oldSeen=true}
   if whole(entry,sample.Places[0],leaf){newSeen=true}
  }
 }}
 if oldAt.block==0||!oldSeen||!newSeen||!totalSeen{t.Fatal("actual original per-iteration old/new alias and accumulated scalar observations differ")}
 // This source measurement deliberately uses the existing normal
 // workerless ordinary emission route, never borrowed parent-region
 // proof. Report an actual refusal if the source is not yet admitted.
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan!=nil&&plan.region!=nil{t.Fatal("actual workerless source did not remain outside shared parent region",err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual workerless repeated caller/captured error ordinary source emission refused",err)}
}
