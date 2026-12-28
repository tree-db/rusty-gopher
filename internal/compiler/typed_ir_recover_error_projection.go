package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
)

// The error projection is deliberately not an ordinary interface
// admission. It binds one actual direct recovery result and source
// observation cell to one checked nonnil guard, one exact Universe
// error assertion, and the sole original Error() invocation.
// The carrier and canonical runtime message are a separate emitter
// receipt, consumed only at these exact sites.
type typedIRRecoverErrorProjection struct{
 owner *IRFunction
 recovery,declaration,store,nilLoad,nilTest,assertLoad,assertion,errorCall typedIRRecoverSite
 assertionOp,errorCallOp IRInstr
 slot IRSymbolID
 recoveryValue,errorValue,messageValue IRValueID
 comma *typedIRRecoverRuntimeErrorCommaOK
}

// Unlike ordinary block dominance, assertion custody needs dominance
// by the actual selected nonnil EDGE, not merely by a nearby source
// guard block. A bypass of that edge may not reach the projection.
// This initial exact observation corridor is acyclic. A checked
// predeclared String panic lowered as the final physical instruction
// has no normal continuation even when the generic IR still carries
// its structural jump. Only the independently verified exact panic
// roster below may terminate such an effective execution path.
func typedIRRecoverProjectionReach(f *IRFunction,start,skipFrom,skipTo IRBlockID,stops map[IRBlockID]typedIRRecoverSite)(map[IRBlockID]bool,bool){
 if f==nil||start==0||int(start)>=len(f.Blocks){return nil,false}
 seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{start}
 for len(todo)!=0{
  id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil,false}
  if seen[id]{continue};seen[id]=true
  if stop,ok:=stops[id];ok{
   if stop.owner!=f||stop.block!=id||stop.index!=len(f.Blocks[id].Instrs)-1{return nil,false}
   continue
  }
  for _,to:=range f.Blocks[id].Term.Targets{
   if to==0||int(to)>=len(f.Blocks){return nil,false}
   if id==skipFrom&&to==skipTo{continue}
   todo=append(todo,to)
  }
 }
 return seen,true
}

// One complete acyclic physical callback graph; do not repeatedly
// rescan a large frame from every instruction or source expression.
func typedIRRecoverProjectionAcyclic(f *IRFunction)bool{
 if f==nil{return false}
 state:=map[IRBlockID]uint8{}
 var visit func(IRBlockID)bool
 visit=func(id IRBlockID)bool{
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||state[id]==1{return false}
  if state[id]==2{return true}
  state[id]=1
  for _,to:=range f.Blocks[id].Term.Targets{if !visit(to){return false}}
  state[id]=2;return true
 }
 for _,block:=range f.Blocks[1:]{if !visit(block.ID){return false}}
 return true
}

func typedIRRecoverErrorProjectionCandidate(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRRecoverErrorProjection,bool){
 return typedIRRecoverErrorProjectionCandidateObserved(p,q,f,nil)
}
func typedIRRecoverErrorProjectionCandidateObserved(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,note func(string))(*typedIRRecoverErrorProjection,bool){
 stage:="actual frame"
 fail:=func()(*typedIRRecoverErrorProjection,bool){if note!=nil{note(stage)};return nil,false}
 if p==nil||f==nil||p.Function(f.Symbol)!=f{return fail()}
 var asserts,methods []typedIRRecoverSite
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRRecoverSite{f,block.ID,j}
  switch i.Op{case IRTypeAssert:asserts=append(asserts,at);case IRCallInterface:methods=append(methods,at)}
 }}
 stage="interface projection roster"
 if len(asserts)==0&&len(methods)==0{return nil,true}
 if len(asserts)==1&&len(methods)==1{
  at:=asserts[0]
  if at.block!=0&&int(at.block)<len(f.Blocks)&&f.Blocks[at.block].ID==at.block&&at.index>=0&&at.index<len(f.Blocks[at.block].Instrs)&&
     len(f.Blocks[at.block].Instrs[at.index].Results)==2{
   return typedIRRecoverRuntimeErrorCommaOKCandidate(p,q,f,note)
  }
 }
 if len(asserts)!=1||len(methods)!=1||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||
    q.familyBindings.Graph==nil||f.InitOwner||f.Closure!=0||f.Receiver!=0||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
    !typedIRRecoverProjectionAcyclic(f){return fail()}
 stage="checked source frame"
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil{return fail()}
 errType:=types.Universe.Lookup("error").Type()
 isError:=func(t types.Type)bool{return t!=nil&&types.Identical(t,errType)}
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 errInterface,ok:=errType.Underlying().(*types.Interface)
 if !ok||errInterface.Complete().NumMethods()!=1{return fail()}
 errMethod:=errInterface.Method(0)
 typ:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
  t:=f.Values[id].Type
  if t==0||int(t)>=len(p.Types){return nil};return p.Types[t].Go
 }
 symbolType:=func(id IRSymbolID)types.Type{
  if id==0||int(id)>=len(p.Symbols){return nil}
  t:=p.Symbols[id].Type
  if t==0||int(t)>=len(p.Types){return nil};return p.Types[t].Go
 }
 opAt:=func(at typedIRRecoverSite)(IRInstr,bool){
  if at.owner!=f||at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return IRInstr{},false}
  return f.Blocks[at.block].Instrs[at.index],true
 }
 stage="exact physical assertion and Error call"
 assertion,errorCall:=asserts[0],methods[0]
 a,ok:=opAt(assertion);c,yes:=opAt(errorCall)
 if !ok||!yes||a.Op!=IRTypeAssert||a.Callee!=0||a.Symbol!=0||len(a.Inputs)!=1||len(a.Results)!=1||len(a.Places)!=0||
    a.Type==0||int(a.Type)>=len(p.Types)||!isError(p.Types[a.Type].Go)||
    !typedIRRecoveryObservationType(typ(a.Inputs[0]))||!isError(typ(a.Results[0]))||
    c.Op!=IRCallInterface||c.Receiver!=IRReceiverInterface||c.DeclaringReceiver!=0||len(c.FieldPath)!=0||
    c.Symbol==0||c.Callee!=0||c.Instance!=0||c.Closure!=0||c.Ellipsis||len(c.Inputs)!=1||c.Inputs[0]!=a.Results[0]||
    len(c.Results)!=1||!same(typ(c.Results[0]),types.Typ[types.String])||len(c.Places)!=0||
    !typedIRRecoverDominates(f,assertion,errorCall)||assertion.block!=errorCall.block||assertion.index+1!=errorCall.index{return fail()}
 // The exact checked original source is an ordinary Error method
 // invocation on that very one-result assertion, never a stored
 // unrelated interface or a signature-matched method substitute.
 stage="actual checked source assertion/Error selection"
 call:=typedIRRecoverSourceCall(p,f,c,false)
 if call==nil||len(call.Args)!=0||call.Ellipsis.IsValid(){return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok{return fail()}
 checkedAssert,ok:=ast.Unparen(sel.X).(*ast.TypeAssertExpr)
 if !ok||checkedAssert.Type==nil||p.SpanNode(checkedAssert)!=a.Span||
    !isError(source.Info.TypeOf(checkedAssert))||!source.Info.Types[ast.Unparen(checkedAssert.Type)].IsType()||
    !isError(source.Info.TypeOf(checkedAssert.Type)){return fail()}
 selection:=source.Info.Selections[sel]
 method,ok:=typedIRRecoverSelectionObject(selection)
 actual,err:=irInterfaceMethodObject(p,c.Symbol)
 ref,yes:=q.familyBindings.Graph.Resolve(f.Instance,sel)
 if !ok||method!=errMethod||selection.Kind()!=types.MethodVal||!isError(selection.Recv())||
    err!=nil||actual!=errMethod||!yes||ref.Kind!=typedIRBoundMethod||!ref.DynamicInterface||ref.Selection!=selection||ref.Origin!=errMethod||
    ref.Signature==nil||ref.Signature.Params().Len()!=0||ref.Signature.Results().Len()!=1||
    !same(ref.Signature.Results().At(0).Type(),types.Typ[types.String])||
    c.Type==0||int(c.Type)>=len(p.Types)||!same(p.Types[c.Type].Go,ref.Signature){return fail()}
 stage="original observation object"
 assertID,ok:=ast.Unparen(checkedAssert.X).(*ast.Ident)
 if !ok{return fail()}
 object,ok:=source.Info.Uses[assertID].(*types.Var)
 if !ok||object==nil||object.IsField()||!typedIRRecoveryObservationType(object.Type()){return fail()}
 // Actual closed local and value roster. Nothing else can inherit the
 // special observation or error ABI. Only ordinary whole local loads/
 // stores participate; no pointer, projection, interface box or alias.
 stage="all actual observation locals/places"
 slot:=IRSymbolID(0)
 for _,id:=range f.Locals{
  t:=symbolType(id)
  if t==nil{return fail()}
  if isError(t){return fail()}
  if typedIRRecoveryObservationType(t){
   if slot!=0||p.Symbols[id].Object!=object||p.Symbols[id].Global||p.Symbols[id].External{return fail()}
   slot=id
  }
 }
 if slot==0||q.familyBindings.locals[f.Instance][object]!=slot{return fail()}
 whole:=func(id IRPlaceID)bool{
  if id==0||int(id)>=len(f.Places){return false}
  pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&
   pl.Type!=0&&int(pl.Type)<len(p.Types)&&typedIRRecoveryObservationType(p.Types[pl.Type].Go)
 }
 for _,pl:=range f.Places[1:]{
  if pl.Symbol==slot&&!whole(pl.ID){return fail()}
  for _,v:=range []IRValueID{pl.Base,pl.Index}{if typedIRRecoveryObservationType(typ(v))||isError(typ(v)){return fail()}}
 }
 stage="complete physical definition/use and observe roster"
 defs:=map[IRValueID]typedIRRecoverSite{}
 uses:=map[IRValueID][]typedIRRecoverSite{}
 var recoveries,stores,loads,nils,panics []typedIRRecoverSite
 declarations:=0
 var declaration typedIRRecoverSite
 for _,block:=range f.Blocks[1:]{
  for _,v:=range block.Term.Inputs{uses[v]=append(uses[v],typedIRRecoverSite{f,block.ID,-1})}
  for j,i:=range block.Instrs{
   at:=typedIRRecoverSite{f,block.ID,j}
   for _,v:=range i.Results{if defs[v].owner!=nil{return fail()};defs[v]=at}
   for _,v:=range i.Inputs{uses[v]=append(uses[v],at)}
   if i.Callee!=0{uses[i.Callee]=append(uses[i.Callee],at)}
   for _,id:=range i.Places{if whole(id){
    if len(i.Places)!=1{return fail()}
    switch i.Op{case IRStore:stores=append(stores,at);case IRLoad:loads=append(loads,at);default:return fail()}
   }}
   if i.Symbol==slot{
    if i.Op!=IRDeclare||len(i.Inputs)+len(i.Results)+len(i.Places)!=0{return fail()}
    declarations++;declaration=at
   }
   if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
    switch p.Symbols[i.Symbol].Object{
    case types.Universe.Lookup("recover"):recoveries=append(recoveries,at)
    case types.Universe.Lookup("panic"):panics=append(panics,at)
    }
   }
   if i.Op==IRIsNil&&len(i.Inputs)==1&&typedIRRecoveryObservationType(typ(i.Inputs[0])){nils=append(nils,at)}
  }
 }
 if declarations!=1||len(recoveries)!=1||len(stores)!=1||len(loads)!=2||len(nils)!=1{return fail()}
 stage="exact recover declaration/store chronology"
 recovery,store,nilTest:=recoveries[0],stores[0],nils[0]
 recoverOp,_:=opAt(recovery);declOp,_:=opAt(declaration);storeOp,_:=opAt(store);nilOp,_:=opAt(nilTest)
 // The actual inferred short assignment has one contiguous recover,
 // declaration and store in original physical order. A same-source
 // store followed by a resetting declaration is not its observation.
 if recovery.block!=declaration.block||declaration.block!=store.block||recovery.index+1!=declaration.index||
    declaration.index+1!=store.index||declOp.Op!=IRDeclare||declOp.Symbol!=slot||
    declOp.Type==0||int(declOp.Type)>=len(p.Types)||!typedIRRecoveryObservationType(p.Types[declOp.Type].Go){return fail()}
 if recoverOp.Callee!=0||len(recoverOp.Inputs)!=0||len(recoverOp.Results)!=1||!typedIRRecoveryObservationType(typ(recoverOp.Results[0]))||
    !typedIRRecoverBuiltinSource(p,f,recoverOp,types.Universe.Lookup("recover"))||
    len(storeOp.Inputs)!=1||storeOp.Inputs[0]!=recoverOp.Results[0]||len(storeOp.Results)!=0||!typedIRRecoverDominates(f,recovery,store)||
    nilOp.Token!=token.EQL&&nilOp.Token!=token.NEQ||len(nilOp.Results)!=1{return fail()}
 stage="exact predeclared nil test Boolean type"
 nilType:=typ(nilOp.Results[0])
 if !same(nilType,types.Typ[types.Bool])&&!same(nilType,types.Typ[types.UntypedBool])||
    nilOp.Type==0||int(nilOp.Type)>=len(p.Types)||!same(p.Types[nilOp.Type].Go,nilType){return fail()}
 stage="actual whole observation loads"
 assertLoad,nilLoad:=defs[a.Inputs[0]],defs[nilOp.Inputs[0]]
 assertLoadOp,ok:=opAt(assertLoad);nilLoadOp,yes:=opAt(nilLoad)
 if !ok||!yes||assertLoad==nilLoad||assertLoadOp.Op!=IRLoad||nilLoadOp.Op!=IRLoad||
    len(assertLoadOp.Places)!=1||!whole(assertLoadOp.Places[0])||len(nilLoadOp.Places)!=1||!whole(nilLoadOp.Places[0])||
    len(assertLoadOp.Results)!=1||assertLoadOp.Results[0]!=a.Inputs[0]||len(nilLoadOp.Results)!=1||nilLoadOp.Results[0]!=nilOp.Inputs[0]||
    len(assertLoadOp.Inputs)!=0||len(nilLoadOp.Inputs)!=0||!typedIRRecoverDominates(f,store,assertLoad)||!typedIRRecoverDominates(f,store,nilLoad)||
    !typedIRRecoverDominates(f,assertLoad,assertion)||!typedIRRecoverDominates(f,nilLoad,nilTest)||p.SpanNode(assertID)!=assertLoadOp.Span{return fail()}
 stage="sole actual SSA and type custody"
 oneUse:=func(v IRValueID,want typedIRRecoverSite)bool{return len(uses[v])==1&&uses[v][0]==want}
 if !oneUse(recoverOp.Results[0],store)||!oneUse(a.Inputs[0],assertion)||!oneUse(nilOp.Inputs[0],nilTest)||
    !oneUse(a.Results[0],errorCall)||!oneUse(nilOp.Results[0],typedIRRecoverSite{f,nilTest.block,-1}){return fail()}
 knownObservation:=map[IRValueID]bool{recoverOp.Results[0]:true,a.Inputs[0]:true,nilOp.Inputs[0]:true}
 for _,v:=range f.Values[1:]{t:=typ(v.ID)
  if t==nil||typedIRRecoveryObservationType(t)&&!knownObservation[v.ID]||isError(t)&&v.ID!=a.Results[0]{return fail()}
 }
 // Source binding and source nil condition independently rejoin the
 // exact checked original recover() and observation object. The
 // physical branch must be the original IfStmt's condition, not just
 // some dominating same-type Boolean or another object's nil check.
 stage="exact original source binding/nil guard"
 recoverCall:=typedIRRecoverSourceCall(p,f,recoverOp,false)
 if recoverCall==nil{return fail()}
 var bound *ast.Ident;var binding *ast.AssignStmt;var guard *ast.IfStmt;var nilID *ast.Ident
 bindCount,guardCount,usesCount:=0,0,0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  switch x:=n.(type){
  case *ast.Ident:
   if source.Info.Uses[x]==object{usesCount++}
  case *ast.AssignStmt:
   if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1&&ast.Unparen(x.Rhs[0])==recoverCall{
    if id,ok:=ast.Unparen(x.Lhs[0]).(*ast.Ident);ok&&source.Info.Defs[id]==object{bound=id;binding=x;bindCount++}
   }
  case *ast.IfStmt:
   condition,ok:=ast.Unparen(x.Cond).(*ast.BinaryExpr)
   if !ok||condition.Op!=nilOp.Token||p.SpanNode(condition)!=nilOp.Span{return true}
   l,lok:=ast.Unparen(condition.X).(*ast.Ident);r,rok:=ast.Unparen(condition.Y).(*ast.Ident)
   if !lok||!rok{return true}
   if source.Info.Uses[l]==types.Universe.Lookup("nil")&&source.Info.Uses[r]==object{nilID=r;guard=x;guardCount++}
   if source.Info.Uses[r]==types.Universe.Lookup("nil")&&source.Info.Uses[l]==object{nilID=l;guard=x;guardCount++}
  }
  return true
 })
 if bound==nil||binding==nil||bindCount!=1||guard==nil||guardCount!=1||nilID==nil||nilID==assertID||usesCount!=2||
    declOp.Span!=p.SpanNode(binding)||storeOp.Span!=p.SpanNode(binding)||
    p.SpanNode(nilID)!=nilLoadOp.Span||!same(source.Info.TypeOf(guard.Cond),nilType){return fail()}
 stage="actual original nil test branch"
 term:=f.Blocks[nilTest.block].Term
 if term.Kind!=IRBranch||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=nilOp.Results[0]||
    len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||term.Span!=p.SpanNode(guard)||
    !typedIRRecoverDominates(f,recovery,nilTest)||!typedIRRecoverDominates(f,nilTest,assertion){return fail()}
 nilEdge,nonnull:=term.Targets[0],term.Targets[1]
 if nilOp.Token==token.NEQ{nilEdge,nonnull=nonnull,nilEdge}
 // A direct checked predeclared String panic is exactly the existing
 // recover_string_panic -> ! renderer operation. The generic lowerer
 // can retain a structural jump after it; no normal execution takes
 // that edge. Authenticate its actual source and final physical
 // position before omitting it from the effective continuation graph.
 // No ordinary call, arbitrary trap, earlier own panic or later row
 // receives this authority. The complete recovery plan rechecks the
 // same panic source/tuple and consumed-or-absent registration context.
 stage="exact direct checked String panic no-return sites"
 stops:=map[IRBlockID]typedIRRecoverSite{}
 for _,site:=range panics{
  op,ok:=opAt(site)
  if !ok||op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||
     p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||op.Callee!=0||len(op.Inputs)!=1||len(op.Results)!=0||len(op.Places)!=0||
     (!same(typ(op.Inputs[0]),types.Typ[types.String])&&!same(typ(op.Inputs[0]),types.Typ[types.UntypedString]))||
     !typedIRRecoverBuiltinSource(p,f,op,types.Universe.Lookup("panic"))||
     site.index!=len(f.Blocks[site.block].Instrs)-1||!typedIRRecoverDominates(f,recovery,site)||stops[site.block].owner!=nil{return fail()}
  t:=f.Blocks[site.block].Term
  if t.UseResultSlots||len(t.Inputs)!=0||
     t.Kind!=IRJump&&t.Kind!=IRUnreachable&&t.Kind!=IRReturn||
     t.Kind==IRJump&&len(t.Targets)!=1||t.Kind!=IRJump&&len(t.Targets)!=0{return fail()}
  stops[site.block]=site
 }
 stage="effective original nonnil guard edge dominance"
 reach,ok:=typedIRRecoverProjectionReach(f,f.Entry,0,0,stops)
 without,yes:=typedIRRecoverProjectionReach(f,f.Entry,nilTest.block,nonnull,stops)
 nilReach,nok:=typedIRRecoverProjectionReach(f,nilEdge,0,0,stops)
 fromNonNil,eok:=typedIRRecoverProjectionReach(f,nonnull,0,0,stops)
 if !ok||!yes||!nok||!eok||!reach[nilTest.block]||!reach[assertion.block]||!reach[errorCall.block]||
    without[assertion.block]||without[errorCall.block]||nilReach[assertion.block]||nilReach[errorCall.block]||
    !fromNonNil[assertion.block]||!fromNonNil[errorCall.block]{return fail()}
 return &typedIRRecoverErrorProjection{owner:f,recovery:recovery,declaration:declaration,store:store,nilLoad:nilLoad,nilTest:nilTest,assertLoad:assertLoad,
  assertion:assertion,errorCall:errorCall,assertionOp:typedIRRecoverCopiedInstruction(a),errorCallOp:typedIRRecoverCopiedInstruction(c),
  slot:slot,recoveryValue:recoverOp.Results[0],errorValue:a.Results[0],messageValue:c.Results[0]},true
}
func typedIRRecoverSelectionObject(s *types.Selection)(*types.Func,bool){
 if s==nil{return nil,false};f,ok:=s.Obj().(*types.Func);return f,ok&&f!=nil
}

// The actual complete registration source census is separately sealed
// by typedIRRecoverNamedContexts. For this first profile, every
// particular owner queue has exactly the one actual named callback
// and its normal-call subtree may produce only already verified
// language-runtime errors, never an explicit string or unknown panic.
// No sibling deferred callback or prior replacement can change the
// dynamic type offered to the error assertion. This is a typed
// possibility census, not a text comparison or a source-name rule.
func typedIRRecoverErrorOwner(p *IRProgram,frames map[*IRFunction]*typedIRRecoverFrame,owner,target *IRFunction,allowAbsentOrString bool)bool{
 if p==nil||owner==nil||target==nil||owner==target{return false}
 active,done,traps:=map[*IRFunction]bool{},map[*IRFunction]bool{},map[*IRFunction]bool{}
 var walk func(*IRFunction)bool
 walk=func(f *IRFunction)bool{
  if f==nil||p.Function(f.Symbol)!=f||active[f]||frames[f]==nil{return false}
  if done[f]{return true};active[f]=true
  a:=frames[f]
  if len(a.recoverSites)!=0||len(a.panicSites)!=0&&!allowAbsentOrString||len(a.nilSites)!=0||len(a.callNilSites)!=0||len(a.literals)!=0||len(a.funcTargets)!=0{return false}
  if f==owner{if a.defers!=1||len(a.callbacks)!=1||a.callbacks[0]!=target{return false}
  }else if a.defers!=0||len(a.callbacks)!=0{return false}
  have:=len(a.divisionSites)+len(a.shiftSites)+len(a.sliceIndexSites)+len(a.sliceViewSites)+len(a.interfaceTrapSites)!=0
  for _,callee:=range a.calls{
   if !walk(callee){return false}
   have=have||traps[callee]
  }
  delete(active,f);done[f]=true;traps[f]=have;return true
 }
 // The old immediate one-result assertion can only consume a known
 // runtime-error possibility. The separate comma-ok projection
 // explicitly preserves false for an absent or typed String panic;
 // all other ordinary graph/trap restrictions are unchanged.
 return walk(owner)&&(allowAbsentOrString||traps[owner])
}

func typedIRRecoverGrantErrorProjections(p *IRProgram,s *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
 if len(pending)==0{return s==nil||len(s.interfaceFrames)==0}
 if p==nil||s==nil||s.program!=p||len(s.named)!=len(pending)||len(s.literals)!=0||len(s.nilCalls)!=0{return false}
 // The bounded finite ordinary interface profile is available only
 // with actual named runtime-error observation and a real closed
 // trap-site roster. Each trap-bearing frame directly owns exactly
 // one original named observation registration in this first scope.
 // Trap-free adjacent finite data frames obtain no callback authority.
 if len(s.interfaceFrames)!=0{
  if len(s.interfaceTrapSites)==0{return false}
  total:=0
  for f,data:=range s.interfaceFrames{
   frame:=frames[f]
   if f==nil||p.Function(f.Symbol)!=f||data==nil||data.owner!=f||frame==nil||pending[f]!=nil||
      len(frame.interfaceTrapSites)!=len(data.traps){return false}
   total+=len(data.traps)
   for _,site:=range frame.interfaceTrapSites{
    trap:=data.traps[site]
    if trap==nil||site.owner!=f||s.interfaceTrapSites[site]!=trap{return false}
   }
   if len(data.traps)==0{continue}
   if frame.defers!=1||len(frame.callbacks)!=1||pending[frame.callbacks[0]]==nil{return false}
   count:=0
   for site,target:=range s.namedRegistrations{if site.owner==f&&target==frame.callbacks[0]{count++}}
   if count!=1{return false}
  }
  if total!=len(s.interfaceTrapSites){return false}
 }
 // While this bounded profile is active, no other frame receives
 // the private observation/error ABI. Previously admitted nil-only
 // profiles remain unchanged when the projection roster is empty.
 var runtimeError *types.Named
 for _,projection:=range pending{
  if projection!=nil&&projection.comma!=nil{
   actual:=projection.comma.typ
   if actual==nil||runtimeError!=nil&&runtimeError!=actual{return false}
   runtimeError=actual
  }
 }
 privateError:=func(t types.Type)bool{
  return types.Identical(t,types.Universe.Lookup("error").Type())||runtimeError!=nil&&t==runtimeError
 }
 for f,frame:=range frames{
  if pending[f]!=nil{continue}
  if len(frame.recoverSites)!=0||len(frame.nilSites)!=0||len(frame.callNilSites)!=0{return false}
  for _,id:=range f.Locals{
   if id==0||int(id)>=len(p.Symbols){return false};t:=p.Symbols[id].Type
   if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil||privateError(p.Types[t].Go)||
      typedIRRecoveryObservationType(p.Types[t].Go)&&!typedIRRecoverInterfaceFrameLocal(s.interfaceFrames[f],id){return false}
  }
  for _,v:=range f.Values[1:]{
   t:=v.Type
   if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil||privateError(p.Types[t].Go)||
      typedIRRecoveryObservationType(p.Types[t].Go)&&!typedIRRecoverInterfaceFrameType(s.interfaceFrames[f],v.ID){return false}
  }
 }
 for target,projection:=range pending{
  if projection==nil||projection.owner!=target||!s.named[target]||frames[target]==nil{return false}
  frame:=frames[target]
  if len(frame.recoverSites)!=1||frame.recoverSites[0]!=projection.recovery||frame.defers!=0||
     len(frame.divisionSites)+len(frame.shiftSites)+len(frame.sliceIndexSites)+len(frame.sliceViewSites)+len(frame.interfaceTrapSites)!=0||
     len(frame.nilSites)!=0||len(frame.callNilSites)!=0||len(frame.literals)!=0||len(frame.funcTargets)!=0{return false}
  for _,panicSite:=range frame.panicSites{
   if !typedIRRecoverDominates(target,projection.recovery,panicSite)||typedIRRecoverBlockReentered(target,panicSite.block){return false}
  }
  sources:=0
  for registration,actual:=range s.namedRegistrations{
   if actual!=target{continue}
   if !typedIRRecoverErrorOwner(p,frames,registration.owner,target,projection.comma!=nil)||typedIRRecoverBlockReentered(registration.owner,registration.block){return false}
   sources++
  }
  if sources==0||s.errorProjections[target]!=nil||s.errorProjectionSites[projection.assertion]!=nil||
     s.errorProjectionSites[projection.errorCall]!=nil{return false}
  s.errorProjections[target]=projection
  s.errorProjectionSites[projection.assertion]=projection
  s.errorProjectionSites[projection.errorCall]=projection
 }
 return true
}

func(s *typedIRRecoverPlan) errorGuardPanicsOnly()bool{
 if s==nil||len(s.errorProjections)==0{return false}
 for site,i:=range s.panicCalls{
  proof:=s.errorProjections[site.owner]
  if proof==nil||!typedIRRecoverExactInstruction(s.program,site,i)||
     !typedIRRecoverDominates(site.owner,proof.recovery,site){return false}
 }
 return true
}
func(s *typedIRRecoverPlan) errorGuardCallback(owner,target *IRFunction)bool{
 if s==nil||s.errorProjections[target]==nil{return false}
 count:=0
 for site,actual:=range s.namedRegistrations{if site.owner==owner&&actual==target{count++}}
 return count==1
}
