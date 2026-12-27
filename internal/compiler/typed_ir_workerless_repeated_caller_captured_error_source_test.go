package compiler

import (
 "go/ast"
 "go/constant"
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
  // Independently identify the enclosing real reverse ForStmt or
  // original forward RangeStmt from its actual checked guard.
  var reverseLoop *ast.ForStmt
  var forwardLoop *ast.RangeStmt
  contains:=func(body *ast.BlockStmt)bool{
   found:=false;ast.Inspect(body,func(n ast.Node)bool{if n==guard{found=true};return true});return found
  }
  ast.Inspect(helper.Body,func(n ast.Node)bool{
   switch x:=n.(type){case *ast.ForStmt:if contains(x.Body){if reverseLoop!=nil{t.Fatal("multiple actual reverse source loops")};reverseLoop=x}
   case *ast.RangeStmt:if contains(x.Body){if forwardLoop!=nil{t.Fatal("multiple actual forward source loops")};forwardLoop=x}}
   return true
  })
  if (reverseLoop==nil)==(forwardLoop==nil)||len(ce.Args)!=1{t.Fatal("actual one original reverse or forward callback loop required")}
  // Source oracle only. Derive exact callback value and independently
  // require nil continuation through the original checked loop control,
  // rather than any graph cycle that could repeat a stale row.
  type loopReceipt struct{header,post IRBlockID;argumentIndex IRValueID}
  loopControl:=func(zi *typedIRStaticCallableIndex,zf *typedIRRetainedMethodFrame,no IRBlockID)(loopReceipt,bool){
   fail:=func()(loopReceipt,bool){return loopReceipt{},false}
   call,ok:=zf.instruction(at)
   if !ok||call.Op!=IRCall||len(call.Inputs)!=1||call.Callee!=terminal.Callee{return fail()}
   arg,ok:=zi.producer(call.Inputs[0])
   if !ok||arg.Op!=IRLoad||len(arg.Places)!=1||arg.Span!=p.SpanNode(ce.Args[0])||!zf.dominates(zi.positions[call.Inputs[0]],at){return fail()}
   // Exact receiver data slice load roots (concrete actual method
   // selection, r.rows physical deref/field Place and receiver object).
   rowsSource:=func(v IRValueID,expr ast.Expr)bool{
    selected,ok:=ast.Unparen(expr).(*ast.SelectorExpr)
    if !ok||selected.Sel.Name!="rows"{return false}
    recv,ok:=ast.Unparen(selected.X).(*ast.Ident)
    if !ok||owner.Info.Uses[recv]!=p.Symbols[helper.Receiver].Object{return false}
    sel:=owner.Info.Selections[selected];op,ok:=zi.producer(v)
    if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||!ok||op.Op!=IRLoad||len(op.Places)!=1||op.Span!=p.SpanNode(selected){return false}
    pl:=helper.Places[op.Places[0]]
    if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=sel.Index()[0]||pl.Parent==0{return false}
    base:=helper.Places[pl.Parent];sample,ok:=zi.producer(base.Base)
    return base.Kind==IRPlaceDeref&&ok&&sample.Op==IRLoad&&len(sample.Places)==1&&whole(helper,sample.Places[0],helper.Receiver)
   }
   loadSlot:=func(v IRValueID,slot IRSymbolID)bool{
    op,ok:=zi.producer(v);return ok&&op.Op==IRLoad&&len(op.Places)==1&&whole(helper,op.Places[0],slot)
   }
   number:=func(v IRValueID,want int64)bool{op,ok:=zi.producer(v);if !ok||op.Op!=IRConst||op.Constant==nil{return false};n,ok:=constant.Int64Val(op.Constant);return ok&&n==want}
   jump:=func(from,to IRBlockID,span IRSpan)bool{
    if from==0||to==0||int(from)>=len(helper.Blocks)||int(to)>=len(helper.Blocks){return false}
    term:=helper.Blocks[from].Term
    return term.Kind==IRJump&&len(term.Inputs)==0&&len(term.Targets)==1&&term.Targets[0]==to&&term.Span==span
   }
   // Ordinary lowered IfStmt with no Else: its non-returning no
   // block has only a jump to the actual continuation block.
   if no==0||int(no)>=len(helper.Blocks)||len(helper.Blocks[no].Instrs)!=0{return fail()}
   noTerm:=helper.Blocks[no].Term
   if noTerm.Kind!=IRJump||len(noTerm.Targets)!=1||noTerm.Span!=p.SpanNode(guard){return fail()}
   continuation:=noTerm.Targets[0]
   if continuation==0||continuation==at.block||int(continuation)>=len(helper.Blocks)||len(helper.Blocks[continuation].Instrs)!=0{return fail()}
   if reverseLoop!=nil{
    indexed,ok:=ast.Unparen(ce.Args[0]).(*ast.IndexExpr);if !ok{return fail()}
    index,ok:=ast.Unparen(indexed.Index).(*ast.Ident);iSlot:=local(helper,"i")
    if !ok||owner.Info.Uses[index]!=p.Symbols[iSlot].Object{return fail()}
    pl:=helper.Places[arg.Places[0]]
    if pl.Kind!=IRPlaceIndex||pl.Parent!=0||!rowsSource(pl.Base,indexed.X)||!loadSlot(pl.Index,iSlot){return fail()}
    idxOp,_:=zi.producer(pl.Index)
    if idxOp.Span!=p.SpanNode(index){return fail()}
    check,ok:=reverseLoop.Cond.(*ast.BinaryExpr);post,yes:=reverseLoop.Post.(*ast.IncDecStmt)
    if !ok||!yes||check.Op!=token.GEQ||post.Tok!=token.DEC{return fail()}
    condID,cok:=ast.Unparen(check.X).(*ast.Ident);postID,pok:=ast.Unparen(post.X).(*ast.Ident)
    if !cok||!pok||owner.Info.Uses[condID]!=p.Symbols[iSlot].Object||owner.Info.Uses[postID]!=p.Symbols[iSlot].Object{return fail()}
    var result loopReceipt
    result.argumentIndex=pl.Index
    var postAt typedIRStaticCallablePosition
    for _,block:=range helper.Blocks[1:]{
     term:=block.Term
     if term.Kind==IRBranch&&term.Span==p.SpanNode(reverseLoop)&&len(term.Inputs)==1&&len(term.Targets)==2{
      op,ok:=zi.producer(term.Inputs[0])
      if result.header!=0||!ok||op.Op!=IRBinary||op.Token!=token.GEQ||len(op.Inputs)!=2||op.Span!=p.SpanNode(check)||
         !loadSlot(op.Inputs[0],iSlot)||!number(op.Inputs[1],0)||term.Targets[0]!=at.block||
         term.Targets[1]==at.block||helper.Blocks[term.Targets[1]].Term.Kind!=IRReturn{return fail()}
      result.header=block.ID
     }
     for j,op:=range block.Instrs{
      if op.Op!=IRStore||op.Span!=p.SpanNode(post)||len(op.Places)!=1||!whole(helper,op.Places[0],iSlot)||len(op.Inputs)!=1{continue}
      sub,ok:=zi.producer(op.Inputs[0])
      if postAt.block!=0||!ok||sub.Op!=IRBinary||sub.Token!=token.SUB||len(sub.Inputs)!=2||
         !loadSlot(sub.Inputs[0],iSlot)||!number(sub.Inputs[1],1)||sub.Span!=p.SpanNode(post){return fail()}
      postAt=typedIRStaticCallablePosition{block.ID,j};result.post=block.ID
     }
    }
    if result.header==0||result.post==0||postAt.index!=len(helper.Blocks[result.post].Instrs)-1||
       !jump(continuation,result.post,p.SpanNode(reverseLoop))||!jump(result.post,result.header,p.SpanNode(reverseLoop)){return fail()}
    return result,true
   }
   argID,ok:=ast.Unparen(ce.Args[0]).(*ast.Ident);rangeID,yes:=ast.Unparen(forwardLoop.Value).(*ast.Ident)
   rowSlot:=local(helper,"v")
   if !ok||!yes||owner.Info.Uses[argID]!=p.Symbols[rowSlot].Object||owner.Info.Defs[rangeID]!=p.Symbols[rowSlot].Object||
      !whole(helper,arg.Places[0],rowSlot){return fail()}
   var header IRBlockID;var rangeRow IRInstr;rangeAt:=typedIRStaticCallablePosition{}
   for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{
    if op.Op!=IRRangeNext||op.Span!=p.SpanNode(forwardLoop){continue}
    if header!=0||len(op.Inputs)!=1||op.Index!=2||len(op.Results)!=3{return fail()}
    state,ok:=zi.producer(op.Inputs[0])
    if !ok||state.Op!=IRRangeInit||state.Span!=p.SpanNode(forwardLoop)||len(state.Inputs)!=1||
       state.Index!=2||!rowsSource(state.Inputs[0],forwardLoop.X){return fail()}
    term:=block.Term
    if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=op.Results[0]||len(term.Targets)!=2||
       term.Targets[0]!=at.block||term.Targets[1]==at.block||helper.Blocks[term.Targets[1]].Term.Kind!=IRReturn||
       term.Span!=p.SpanNode(forwardLoop){return fail()}
    header=block.ID;rangeRow=op;rangeAt=typedIRStaticCallablePosition{block.ID,j}
   }}
   if header==0||!jump(continuation,header,p.SpanNode(forwardLoop))||!zf.dominates(rangeAt,at){return fail()}
   stores:=0
   for j,op:=range helper.Blocks[at.block].Instrs{
    if op.Op==IRStore&&len(op.Places)==1&&whole(helper,op.Places[0],rowSlot){
     if len(op.Inputs)!=1||op.Inputs[0]!=rangeRow.Results[2]||op.Span!=p.SpanNode(forwardLoop)||
        !zf.dominates(typedIRStaticCallablePosition{at.block,j},zi.positions[call.Inputs[0]]){return fail()}
     stores++
    }
   }
   if stores!=1{return fail()}
   return loopReceipt{header:header},true
  }
  // Source oracle only: independently rebuild actual physical producers,
  // exact comparison and branch result, true error return and precise
  // real loop-control nil successor.
  type errorFlowReceipt struct{comparison typedIRStaticCallablePosition;branch,yes,no IRBlockID;loop loopReceipt}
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
     result=errorFlowReceipt{comparison:pos,branch:block.ID,yes:term.Targets[0],no:term.Targets[1]}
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
   loop,ok:=loopControl(zi,zf,result.no)
   if !ok{return fail()}
   result.loop=loop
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
  // The original nil branch cannot jump straight to the callback
  // block, bypassing real iteration decrement or RangeNext.
  noBranch:=&helper.Blocks[receipt.no].Term;priorNoTargets:=noBranch.Targets
  noBranch.Targets=[]IRBlockID{at.block}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("direct nil-to-callback bypass should remain verifier-valid",err)}
  if _,ok:=flow();ok{t.Fatal("actual loop oracle accepted nil branch direct callback retry")}
  noBranch.Targets=priorNoTargets
  if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if receipt.loop.argumentIndex!=0{
   terminalOp:=&helper.Blocks[at.block].Instrs[at.index];priorInputs:=terminalOp.Inputs
   terminalOp.Inputs=[]IRValueID{receipt.loop.argumentIndex}
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-int reverse index substitution should remain verifier-valid",err)}
   if _,ok:=flow();ok{t.Fatal("actual reverse argument oracle accepted index in place of record value")}
   terminalOp.Inputs=priorInputs
   if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  }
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
 // The actual callback Stop predicate has source identity and controls
 // the exact boxed Stop versus typed nil return, independent of the
 // helper's already authenticated propagation branch.
 var stopGuard *ast.IfStmt;var stopSource,normalSource *ast.ReturnStmt
 ast.Inspect(literal.Body,func(n ast.Node)bool{
  if g,ok:=n.(*ast.IfStmt);ok{if stopGuard!=nil{t.Fatal("unexpected additional callback guard")};stopGuard=g}
  return true
 })
 if stopGuard==nil||stopGuard.Init!=nil||stopGuard.Else!=nil||len(stopGuard.Body.List)!=1||len(literal.Body.List)==0{t.Fatal("actual source callback Stop branch differs")}
 stopSource,ok=stopGuard.Body.List[0].(*ast.ReturnStmt)
 normalSource,yes=literal.Body.List[len(literal.Body.List)-1].(*ast.ReturnStmt)
 stopCheck,checkedOK:=stopGuard.Cond.(*ast.BinaryExpr)
 if !ok||!yes||!checkedOK||stopCheck.Op!=token.EQL||len(target.Params)!=1||len(stopSource.Results)!=1||len(normalSource.Results)!=1{
  t.Fatal("actual source callback comparison/returns differ")
 }
 stopValue,vok:=ast.Unparen(stopCheck.X).(*ast.Ident);nilID,nk:=ast.Unparen(normalSource.Results[0]).(*ast.Ident)
 conversion,cv:=ast.Unparen(stopSource.Results[0]).(*ast.CallExpr)
 stopObj:=source.Type.Scope().Lookup("Stop")
 if !vok||source.Info.Uses[stopValue]!=p.Symbols[target.Params[0]].Object||!nk||source.Info.Uses[nilID]!=types.Universe.Lookup("nil")||
    !cv||stopObj==nil||len(conversion.Args)!=1||!source.Info.Types[conversion.Fun].IsType()||
    !types.Identical(source.Info.TypeOf(conversion.Fun),stopObj.Type()){
  t.Fatal("actual original checked Stop conversion/nil/parameter object differs")
 }
 argument,ok:=ast.Unparen(conversion.Args[0]).(*ast.Ident)
 constantValue:=source.Info.Types[stopCheck.Y].Value
 if !ok||source.Info.Uses[argument]!=p.Symbols[target.Params[0]].Object||constantValue==nil{t.Fatal("actual checked Stop predicate/source conversion argument differs")}
 five,ok:=constant.Int64Val(constantValue);if !ok||five!=5{t.Fatal("actual checked Stop constant differs")}
 type stopReceipt struct{branch,yes,no IRBlockID}
 stopFlow:=func()(stopReceipt,bool){
  fail:=func()(stopReceipt,bool){return stopReceipt{},false}
  var receipt stopReceipt
  for _,block:=range target.Blocks[1:]{
   term:=block.Term
   if term.Kind!=IRBranch||term.Span!=p.SpanNode(stopGuard){continue}
   if receipt.branch!=0||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{return fail()}
   condition:=defs[term.Inputs[0]]
   if condition.Op!=IRBinary||condition.Token!=token.EQL||len(condition.Inputs)!=2||condition.Span!=p.SpanNode(stopCheck){return fail()}
   param:=defs[condition.Inputs[0]];value:=defs[condition.Inputs[1]]
   if param.Op!=IRLoad||len(param.Places)!=1||!whole(target,param.Places[0],target.Params[0])||param.Span!=p.SpanNode(stopValue)||
      value.Op!=IRConst||value.Constant==nil||value.Span!=p.SpanNode(stopCheck.Y){return fail()}
   n,ok:=constant.Int64Val(value.Constant);if !ok||n!=5{return fail()}
   receipt=stopReceipt{block.ID,term.Targets[0],term.Targets[1]}
  }
  if receipt.branch==0||receipt.yes==0||receipt.no==0{return fail()}
  yes:=target.Blocks[receipt.yes].Term
  if yes.Kind!=IRReturn||len(yes.Inputs)!=1||yes.Span!=p.SpanNode(stopSource){return fail()}
  boxed:=defs[yes.Inputs[0]]
  if boxed.Op!=IRBox||len(boxed.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,target,boxed.Inputs[0]),stopObj.Type())||
     !types.Identical(typedIRMethodSiteValueType(p,target,yes.Inputs[0]),errorType){return fail()}
  converted:=defs[boxed.Inputs[0]]
  if converted.Op!=IRConvert||len(converted.Inputs)!=1||converted.Span!=p.SpanNode(conversion){return fail()}
  param:=defs[converted.Inputs[0]]
  if param.Op!=IRLoad||len(param.Places)!=1||!whole(target,param.Places[0],target.Params[0])||param.Span!=p.SpanNode(argument){return fail()}
  no:=target.Blocks[receipt.no].Term
  if no.Kind!=IRJump||len(no.Targets)!=1||no.Span!=p.SpanNode(stopGuard)||no.Targets[0]==receipt.yes{return fail()}
  normal:=target.Blocks[no.Targets[0]].Term
  if normal.Kind!=IRReturn||len(normal.Inputs)!=1||normal.Span!=p.SpanNode(normalSource)||
     defs[normal.Inputs[0]].Op!=IRZero||!types.Identical(typedIRMethodSiteValueType(p,target,normal.Inputs[0]),errorType){return fail()}
  return receipt,true
 }
 stop,ok:=stopFlow()
 if !ok{t.Fatal("actual callback predicate true boxed Stop and false nil continuation differ")}
 targetBranch:=&target.Blocks[stop.branch].Term
 actualTargets:=targetBranch.Targets;targetBranch.Targets=[]IRBlockID{stop.no,stop.yes}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("swapped callback Stop/nil targets should remain verifier-valid",err)}
 if _,ok:=stopFlow();ok{t.Fatal("actual callback Stop oracle accepted swapped true/false targets")}
 targetBranch.Targets=actualTargets
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if restored,ok:=stopFlow();!ok||restored!=stop{t.Fatal("actual original callback Stop branch receipt not restored")}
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
