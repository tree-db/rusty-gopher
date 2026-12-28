package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// A stock runtime.Error import is metadata-only here. Rejoin the
// original independently prepared canonical type receipt, rather than
// interpreting an imported package name as an inert recovery edge.
// The first mixed stock profile has no explicit initializer, scheduler
// or runtime target-constant use and does not alter either old global
// descriptor receipt or ordinary source/operation ownership.
func typedIRRecoverRuntimeErrorImport(p *IRProgram,q *typedIRInterfacePlanner,source *Package,dep *types.Package)bool{
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||source==nil||source.Type==nil||source.Info==nil||
    dep==nil||dep.Path()!="runtime"||len(p.Packages)!=2||len(source.Info.InitOrder)!=0{return false}
 provider:=q.stock.runtimeTarget
 if provider==nil||provider.program!=p||provider.stock!=dep||provider.bindings!=q.familyBindings||
    provider.errorSource==nil||provider.errorType==nil||provider.scheduler!=nil||!provider.ownsStandardImport(source.Type,dep)||
    !q.ownsStandardImport(source.Type,dep){return false}
 receipt,ok:=provider.owners[source.Type]
 return ok&&receipt.imports>0&&receipt.errorTypes>0&&receipt.goos+receipt.goarch+receipt.gosched==0
}

// The stock roster runs this complete original import/source rejoin
// once for the actual package. Individual projection sites rejoin
// their original checked type expression and complete physical frame;
// the ordinary stock transaction also revalidates every import
// before publishing, not repeatedly from each private marker.
func typedIRRecoverRuntimeErrorImportCurrent(p *IRProgram,q *typedIRInterfacePlanner,source *Package,dep *types.Package)bool{
 if !typedIRRecoverRuntimeErrorImport(p,q,source,dep){return false}
 provider:=q.stock.runtimeTarget
 receipt:=provider.owners[source.Type]
 n:=0
 for _,owner:=range provider.errorTypeSites{if owner==source.Type{n++}}
 return n==receipt.errorTypes&&provider.revalidate(p,p.StockProfile)==nil
}

// A comma-ok assertion has a separately authenticated checked
// runtime.Error local/receiver and Boolean success result. The
// closed value roster and success-edge custody are independent from
// the older immediate one-result predeclared error projection.
type typedIRRecoverRuntimeErrorCommaOK struct{
 typ *types.Named
 errorSlot,okSlot IRSymbolID
 receiver,ok IRValueID
 errorValues map[IRValueID]bool
 guard typedIRRecoverSite
 success,failure IRBlockID
 binding *ast.AssignStmt
 condition *ast.IfStmt
 nilGuard *typedIRRecoverRuntimeErrorNilGuard
}

// An optional nil observation guard has its own original ordered
// branch and exiting source-arm receipt. Merely proving that a
// destination cannot reach the assertion would also admit a different
// later exit. The original physical edge and complete represented
// direct arm sequence are independent of the succeeding assertion
// success guard.
type typedIRRecoverRuntimeErrorNilGuard struct{
 condition *ast.IfStmt
 exiting,continuing *ast.BlockStmt
 returned *ast.ReturnStmt
 branch,exit,continuation typedIRRecoverSite
 nilEdge,nonNilEdge,join IRBlockID
 term,exitTerm,continuationTerm IRTerminator
 effectRows []IRInstr
}

func typedIRRecoverRuntimeErrorNilGuardSource(p *IRProgram,f *IRFunction,guard *ast.IfStmt,assertBinding *ast.AssignStmt,
 test,assertLoad typedIRRecoverSite,term IRTerminator,kind token.Token)(*typedIRRecoverRuntimeErrorNilGuard,bool){
 bad:=func()(*typedIRRecoverRuntimeErrorNilGuard,bool){return nil,false}
 if p==nil||f==nil||guard==nil||guard.Body==nil||assertBinding==nil||f.Body==nil||
    test.owner!=f||assertLoad.owner!=f||len(term.Targets)!=2||term.Kind!=IRBranch||
    term.Span!=p.SpanNode(guard)||kind!=token.EQL&&kind!=token.NEQ{return bad()}
 get:=func(id IRBlockID)(IRBlock,bool){
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return IRBlock{},false}
  return f.Blocks[id],true
 }
 onlyIncoming:=func(id,from IRBlockID)bool{
  n:=0
  for _,b:=range f.Blocks[1:]{for _,to:=range b.Term.Targets{
   if to==id{if b.ID!=from{return false};n++}
  }}
  return n==1
 }
 copyTerm:=func(x IRTerminator)IRTerminator{
  x.Inputs=append([]IRValueID(nil),x.Inputs...)
  x.Targets=append([]IRBlockID(nil),x.Targets...)
  return x
 }
 yes,no:=term.Targets[0],term.Targets[1]
 var alternative *ast.BlockStmt
 if guard.Else!=nil{
  var ok bool
  alternative,ok=guard.Else.(*ast.BlockStmt)
  if !ok{return bad()}
 }
 exiting,continuing:=guard.Body,alternative
 nilEdge,nonnull:=yes,no
 if kind==token.NEQ{exiting,continuing=alternative,guard.Body;nilEdge,nonnull=no,yes}
 if exiting==nil||len(exiting.List)==0||nilEdge==nonnull||!onlyIncoming(nilEdge,test.block)||!onlyIncoming(nonnull,test.block){return bad()}
 exit,ok:=get(nilEdge);next,yesOK:=get(nonnull)
 if !ok||!yesOK{return bad()}
 returned,ok:=exiting.List[len(exiting.List)-1].(*ast.ReturnStmt)
 if !ok||len(returned.Results)!=0||exit.Term.Kind!=IRReturn||exit.Term.UseResultSlots||
    len(exit.Term.Inputs)!=0||len(exit.Term.Targets)!=0||exit.Term.Span!=p.SpanNode(returned){return bad()}
 // The represented nil arm is a direct ordered sequence of ordinary
 // source calls followed by its exact return. The first profile does
 // not infer paths through another nested conditional or indirect
 // exit. Every physical row must belong to one original statement,
 // whose actual terminal call is independently source-joined. The
 // enclosing recovery planner still checks all ordinary operations.
 at:=0
 for _,statement:=range exiting.List[:len(exiting.List)-1]{
  if _,empty:=statement.(*ast.EmptyStmt);empty{continue}
  stmt,ok:=statement.(*ast.ExprStmt)
  if !ok{return bad()}
  call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr)
  if !ok{return bad()}
  span:=p.SpanNode(call);begin:=at
  if span.File==0||span.End<=span.Start{return bad()}
  for at<len(exit.Instrs){
   row:=exit.Instrs[at]
   if row.Span.File!=span.File||row.Span.Start<span.Start||row.Span.End>span.End||row.Span.End<=row.Span.Start{break}
   at++
  }
  if at==begin{return bad()}
  last:=exit.Instrs[at-1]
  if last.Op!=IRCall||last.Span!=span||typedIRRecoverSourceCall(p,f,last,false)!=call||len(last.Results)!=0{return bad()}
 }
 if at!=len(exit.Instrs){return bad()}
 // When the other source arm is empty, its exact ordinary lowerer
 // jump must enter the original following assertion statement, not
 // another exit or an arbitrary later producer. An explicit other
 // block has the same independent first source assertion anchor.
 join:=nonnull
 if continuing==nil{
  if len(next.Instrs)!=0||next.Term.Kind!=IRJump||next.Term.UseResultSlots||len(next.Term.Inputs)!=0||
     len(next.Term.Targets)!=1||next.Term.Span!=p.SpanNode(guard){return bad()}
  count:=0
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if _,nested:=n.(*ast.FuncLit);nested{return false}
   if b,ok:=n.(*ast.BlockStmt);ok{
    for j,stmt:=range b.List{if stmt==guard&&j+1<len(b.List)&&b.List[j+1]==assertBinding{count++}}
   }
   return true
  })
  if count!=1{return bad()}
  join=next.Term.Targets[0]
  if join==nilEdge||join==nonnull||!onlyIncoming(join,nonnull){return bad()}
 }else if len(continuing.List)==0||continuing.List[0]!=assertBinding{return bad()}
 if assertLoad.block!=join||assertLoad.index!=0{return bad()}
 body,ok:=get(join)
 if !ok||len(body.Instrs)==0{return bad()}
 // Retain private copies, not mutable slice aliases into the live
 // frame. Current marker validation reconstructs and rejoins all of
 // this exact receipt as well as the existing full projection.
 rows:=make([]IRInstr,len(exit.Instrs))
 for j,row:=range exit.Instrs{rows[j]=typedIRRecoverCopiedInstruction(row)}
 return &typedIRRecoverRuntimeErrorNilGuard{condition:guard,exiting:exiting,continuing:continuing,returned:returned,
   branch:test,exit:typedIRRecoverSite{f,nilEdge,-1},continuation:typedIRRecoverSite{f,join,0},
   nilEdge:nilEdge,nonNilEdge:nonnull,join:join,term:copyTerm(term),exitTerm:copyTerm(exit.Term),
   continuationTerm:copyTerm(next.Term),effectRows:rows},true
}


func(x *typedIRRecoverErrorProjection) runtimeErrorLocal(id IRSymbolID,t types.Type)bool{
 return x!=nil&&x.comma!=nil&&x.comma.errorSlot==id&&t==x.comma.typ
}
func(x *typedIRRecoverErrorProjection) runtimeErrorValue(id IRValueID,t types.Type)bool{
 return x!=nil&&x.comma!=nil&&x.comma.errorValues[id]&&t==x.comma.typ
}

// The two special marker sites may still be byte-identical after a
// stale definition, local write or success-edge change. Rejoin the
// complete actual current checked source/physical frame receipt before
// the private comma-ok renderer uses either marker.
func typedIRRecoverRuntimeErrorCommaOKCurrent(p *IRProgram,q *typedIRInterfacePlanner,old *typedIRRecoverErrorProjection)bool{
 if old==nil||old.comma==nil{return false}
 fresh,ok:=typedIRRecoverRuntimeErrorCommaOKCandidate(p,q,old.owner,nil)
 return ok&&fresh!=nil&&fresh.comma!=nil&&reflect.DeepEqual(fresh,old)
}

func typedIRRecoverRuntimeErrorCommaOKCandidate(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,note func(string))(*typedIRRecoverErrorProjection,bool){
 stage:="actual runtime.Error comma-ok source frame"
 fail:=func()(*typedIRRecoverErrorProjection,bool){if note!=nil{note(stage)};return nil,false}
 if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    f==nil||p.Function(f.Symbol)!=f||f.InitOwner||f.Closure!=0||f.Receiver!=0||f.RangeDeferOwner!=0||
    len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
    !typedIRRecoverProjectionAcyclic(f){return fail()}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil||source.Type==nil||q.stock==nil||q.stock.runtimeTarget==nil{return fail()}
 provider:=q.stock.runtimeTarget
 if !typedIRRecoverRuntimeErrorImport(p,q,source,provider.stock){return fail()}
 rt:=provider.errorType
 if rt==nil{return fail()}
 errType:=types.Universe.Lookup("error").Type()
 errInterface:=errType.Underlying().(*types.Interface).Complete()
 if errInterface.NumMethods()!=1{return fail()}
 errMethod:=errInterface.Method(0)
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 typID:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 typ:=func(v IRValueID)types.Type{
  if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil};return typID(f.Values[v].Type)
 }
 opAt:=func(k typedIRRecoverSite)(IRInstr,bool){
  if k.owner!=f||k.block==0||int(k.block)>=len(f.Blocks)||k.index<0||k.index>=len(f.Blocks[k.block].Instrs){return IRInstr{},false}
  return f.Blocks[k.block].Instrs[k.index],true
 }
 loadIs:=func(i IRInstr)bool{return i.Op==IRLoad&&i.Symbol==0&&i.Callee==0&&len(i.Inputs)==0&&len(i.Results)==1&&len(i.Places)==1}
 // Index every physical producer/consumer once, including terminator
 // values and place operands that do not appear in instruction Inputs.
 stage="complete runtime.Error physical definition and operation roster"
 defs:=map[IRValueID]typedIRRecoverSite{}
 uses:=map[IRValueID][]typedIRRecoverSite{}
 var asserts,methods,recoveries,nils []typedIRRecoverSite
 for _,block:=range f.Blocks[1:]{
  terminal:=typedIRRecoverSite{f,block.ID,-1}
  for _,v:=range block.Term.Inputs{uses[v]=append(uses[v],terminal)}
  for j,i:=range block.Instrs{
   at:=typedIRRecoverSite{f,block.ID,j}
   for _,v:=range i.Results{if v==0||defs[v].owner!=nil{return fail()};defs[v]=at}
   for _,v:=range i.Inputs{uses[v]=append(uses[v],at)}
   if i.Callee!=0{uses[i.Callee]=append(uses[i.Callee],at)}
   for _,arm:=range i.SelectCases{
    if arm.Channel!=0{uses[arm.Channel]=append(uses[arm.Channel],at)}
    if arm.Send!=0{uses[arm.Send]=append(uses[arm.Send],at)}
   }
   if len(i.SelectCases)!=0||i.SelectDefault{return fail()}
   switch i.Op{
   case IRTypeAssert:asserts=append(asserts,at)
   case IRCallInterface:methods=append(methods,at)
   case IRIsNil:if len(i.Inputs)==1&&typedIRRecoveryObservationType(typ(i.Inputs[0])){nils=append(nils,at)}
   case IRCall:
    if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
     switch p.Symbols[i.Symbol].Object{
     case types.Universe.Lookup("recover"):recoveries=append(recoveries,at)
     case types.Universe.Lookup("panic"):return fail() // no own replacement authority in this initial comma-ok mode
     }
    }
   }
  }
 }
 for _,pl:=range f.Places[1:]{
  for _,v:=range []IRValueID{pl.Base,pl.Index}{if v!=0{uses[v]=append(uses[v],typedIRRecoverSite{f,0,-1})}}
 }
 if len(asserts)!=1||len(methods)!=1||len(recoveries)!=1||len(nils)>1{return fail()}
 assertion,errorCall,recovery:=asserts[0],methods[0],recoveries[0]
 a,_:=opAt(assertion);c,_:=opAt(errorCall);r,_:=opAt(recovery)
 boolType:=types.Typ[types.Bool]
 if a.Op!=IRTypeAssert||a.Callee!=0||a.Symbol!=0||len(a.Inputs)!=1||len(a.Results)!=2||len(a.Places)!=0||
    typID(a.Type)!=rt||!provider.runtimeErrorTypeMetadata(a.Type)||typ(a.Results[0])!=rt||!same(typ(a.Results[1]),boolType)||!typedIRRecoveryObservationType(typ(a.Inputs[0]))||
    c.Op!=IRCallInterface||c.Receiver!=IRReceiverInterface||c.DeclaringReceiver!=0||len(c.FieldPath)!=0||
    c.Symbol==0||c.Callee!=0||c.Instance!=0||c.Closure!=0||c.Ellipsis||len(c.Inputs)!=1||typ(c.Inputs[0])!=rt||
    len(c.Results)!=1||!same(typ(c.Results[0]),types.Typ[types.String])||len(c.Places)!=0||
    r.Op!=IRCall||r.Callee!=0||len(r.Inputs)!=0||len(r.Results)!=1||len(r.Places)!=0||
    !typedIRRecoveryObservationType(typ(r.Results[0]))||!typedIRRecoverBuiltinSource(p,f,r,types.Universe.Lookup("recover")){
  return fail()
 }
 // Resolve the original short assignments and direct checked selector
 // by actual source/checked object identity, never by local name.
 stage="actual checked runtime.Error comma-ok binding and Error selection"
 recoverCall:=typedIRRecoverSourceCall(p,f,r,false)
 call:=typedIRRecoverSourceCall(p,f,c,false)
 if recoverCall==nil||call==nil||len(call.Args)!=0||call.Ellipsis.IsValid(){return fail()}
 recoverName,ok:=ast.Unparen(recoverCall.Fun).(*ast.Ident)
 if !ok||recoverName.Name!="recover"||source.Info.Uses[recoverName]!=types.Universe.Lookup("recover"){return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail()}
 recvID,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return fail()}
 errObject,ok:=source.Info.Uses[recvID].(*types.Var)
 if !ok||errObject==nil||errObject.Type()!=rt{return fail()}
 selection:=source.Info.Selections[sel]
 method,ok:=typedIRRecoverSelectionObject(selection)
 actual,methodErr:=irInterfaceMethodObject(p,c.Symbol)
 ref,yes:=q.familyBindings.Graph.Resolve(f.Instance,sel)
 if !ok||method!=errMethod||sel.Sel.Name!=errMethod.Name()||selection.Kind()!=types.MethodVal||selection.Recv()!=rt||methodErr!=nil||actual!=errMethod||
    !yes||ref.Kind!=typedIRBoundMethod||!ref.DynamicInterface||ref.Selection!=selection||ref.Origin!=errMethod||
    ref.Signature==nil||ref.Signature.Params().Len()!=0||ref.Signature.Results().Len()!=1||
    !same(ref.Signature.Results().At(0).Type(),types.Typ[types.String])||!same(typID(c.Type),ref.Signature){return fail()}
 var recoverBinding,assertBinding *ast.AssignStmt
 var assertionNode *ast.TypeAssertExpr
 var observeObject,okObject *types.Var
 var assertID,okID *ast.Ident
 var guard,nilGuard *ast.IfStmt
 var nilID *ast.Ident
 var inverted bool
 matches:=0;badSource:=false
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if badSource{return false}
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  stmt,ok:=n.(*ast.AssignStmt);if !ok||stmt.Tok!=token.DEFINE||len(stmt.Rhs)!=1{return true}
  expr:=ast.Unparen(stmt.Rhs[0])
  if expr==recoverCall{
   if recoverBinding!=nil||len(stmt.Lhs)!=1{badSource=true;return false}
   id,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident);if !ok{badSource=true;return false}
   observeObject,ok=source.Info.Defs[id].(*types.Var)
   if !ok||observeObject==nil||id.Name!=observeObject.Name()||!typedIRRecoveryObservationType(observeObject.Type()){badSource=true;return false}
   recoverBinding=stmt
  }
  checked,ok:=expr.(*ast.TypeAssertExpr);if !ok||p.SpanNode(checked)!=a.Span{return true}
  if assertBinding!=nil||len(stmt.Lhs)!=2||checked.Type==nil{badSource=true;return false}
  left,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident);right,yes:=ast.Unparen(stmt.Lhs[1]).(*ast.Ident)
  if !ok||!yes||source.Info.Defs[left]!=errObject||left.Name!=errObject.Name(){badSource=true;return false}
  okObject,ok=source.Info.Defs[right].(*types.Var)
  assertID,yes=ast.Unparen(checked.X).(*ast.Ident)
  if !ok||!yes||okObject==nil||right.Name!=okObject.Name()||!same(okObject.Type(),boolType){badSource=true;return false}
  typeExpr:=ast.Unparen(checked.Type)
  switch x:=typeExpr.(type){
  case *ast.Ident:
   if x.Name!=rt.Obj().Name()||source.Info.Uses[x]!=rt.Obj(){badSource=true;return false}
  case *ast.SelectorExpr:
   qualifier,qok:=ast.Unparen(x.X).(*ast.Ident);if !qok{badSource=true;return false}
   pn,qok:=source.Info.Uses[qualifier].(*types.PkgName)
   if !qok||pn.Imported()!=provider.stock||qualifier.Name!=pn.Name()||x.Sel.Name!=rt.Obj().Name()||source.Info.Uses[x.Sel]!=rt.Obj(){badSource=true;return false}
  default:badSource=true;return false
  }
  checkedType:=source.Info.Types[typeExpr]
  tv:=source.Info.Types[checked]
  tuple,ok:=tv.Type.(*types.Tuple)
  if !ok||!tv.HasOk()||tuple.Len()!=2||tuple.At(0).Type()!=rt||!same(tuple.At(1).Type(),boolType)||
     !checkedType.IsType()||checkedType.Type!=rt||provider.errorTypeSites[ast.Unparen(checked.Type)]!=source.Type{
   badSource=true;return false
  }
  assertBinding=stmt;assertionNode=checked;matches++
  return true
 })
 if badSource||recoverBinding==nil||assertBinding==nil||assertionNode==nil||matches!=1||observeObject==nil||okObject==nil||
    observeObject==errObject||observeObject==okObject||errObject==okObject||source.Info.Uses[assertID]!=observeObject{return fail()}
 // The actual checked bool object must be the original if condition
 // (or its exact checked ! complement); optional original nil test is
 // a distinct checked use of the recovered any observation.
 stage="actual checked assertion success guard source"
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if badSource{return false}
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  stmt,ok:=n.(*ast.IfStmt);if !ok{return true}
  cond:=ast.Unparen(stmt.Cond)
  id,_:=cond.(*ast.Ident);neg:=false
  if u,ok:=cond.(*ast.UnaryExpr);ok&&u.Op==token.NOT{id,_=ast.Unparen(u.X).(*ast.Ident);neg=true}
  if id!=nil&&source.Info.Uses[id]==okObject{
   if guard!=nil||!same(source.Info.TypeOf(stmt.Cond),boolType){badSource=true;return false}
   guard=stmt;okID=id;inverted=neg;return true
  }
  if x,ok:=cond.(*ast.BinaryExpr);ok&&(x.Op==token.EQL||x.Op==token.NEQ){
   l,lok:=ast.Unparen(x.X).(*ast.Ident);r,rok:=ast.Unparen(x.Y).(*ast.Ident)
   if !lok||!rok{return true}
   var found *ast.Ident
   if source.Info.Uses[l]==observeObject&&source.Info.Uses[r]==types.Universe.Lookup("nil")&&r.Name=="nil"{found=l}
   if source.Info.Uses[r]==observeObject&&source.Info.Uses[l]==types.Universe.Lookup("nil")&&l.Name=="nil"{found=r}
   if found!=nil{
    if nilGuard!=nil{badSource=true;return false};nilGuard=stmt;nilID=found
   }
  }
  return true
 })
 if badSource||guard==nil||okID==nil||(nilGuard!=nil)!=(len(nils)==1){return fail()}
 // Rejoin all actual checker uses, not just entered AST descendants.
 // This refuses unrelated uses, aliases, writes and unentered capture.
 wanted:=map[*ast.Ident]types.Object{assertID:observeObject,recvID:errObject,okID:okObject}
 if nilID!=nil{wanted[nilID]=observeObject}
 for id,obj:=range source.Info.Uses{
  if obj==observeObject||obj==errObject||obj==okObject{
   if wanted[id]!=obj||id.Name!=obj.Name(){return fail()};delete(wanted,id)
  }
 }
 if len(wanted)!=0{return fail()}
 // Exact bound whole local slots and closed physical declaration,
 // load/store census for each asserted result and original observation.
 stage="complete runtime.Error observation/error/bool local custody"
 type local struct{obj *types.Var;id IRSymbolID;decl,store,load typedIRRecoverSite}
 observe:=&local{obj:observeObject};value:=&local{obj:errObject};flag:=&local{obj:okObject}
 locals:=map[IRSymbolID]*local{}
 for _,id:=range f.Locals{
  if id==0||int(id)>=len(p.Symbols){return fail()}
  row:=p.Symbols[id];t:=typID(row.Type)
  if t==nil||t==rt&&!provider.runtimeErrorTypeMetadata(row.Type){return fail()}
  var target *local
  switch row.Object{case observeObject:target=observe;case errObject:target=value;case okObject:target=flag}
  if target!=nil{
   if target.id!=0||row.Global||row.External||row.Kind!=IRSymbolVar||!same(target.obj.Type(),t)||
      q.familyBindings.locals[f.Instance][target.obj]!=id{return fail()}
   target.id=id;locals[id]=target
  }else if typedIRRecoveryObservationType(t)||t==rt||same(t,errType){return fail()}
 }
 if len(locals)!=3||observe.id==0||value.id==0||flag.id==0{return fail()}
 whole:=func(id IRPlaceID)*local{
  if id==0||int(id)>=len(f.Places){return nil}
  x:=f.Places[id];l:=locals[x.Symbol]
  if l==nil||x.ID!=id||x.Kind!=IRPlaceSymbol||x.Parent!=0||x.Base!=0||x.Index!=0||len(x.Field)!=0||!same(typID(x.Type),l.obj.Type())||
     typID(x.Type)==rt&&!provider.runtimeErrorTypeMetadata(x.Type){return nil}
  return l
 }
 for _,pl:=range f.Places[1:]{
  if locals[pl.Symbol]!=nil&&whole(pl.ID)==nil{return fail()}
  if (typedIRRecoveryObservationType(typID(pl.Type))||typID(pl.Type)==rt||same(typID(pl.Type),errType))&&whole(pl.ID)==nil{return fail()}
 }
 var observeLoads []typedIRRecoverSite
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRRecoverSite{f,block.ID,j}
  if l:=locals[i.Symbol];l!=nil{
   if i.Op!=IRDeclare||l.decl.owner!=nil||len(i.Inputs)+len(i.Results)+len(i.Places)!=0||!same(typID(i.Type),l.obj.Type()){return fail()}
   l.decl=at
  }
  for _,id:=range i.Places{
   l:=whole(id);if l==nil{continue}
   if len(i.Places)!=1{return fail()}
   switch i.Op{
   case IRStore:
    if l.store.owner!=nil||len(i.Inputs)!=1||len(i.Results)!=0||i.Callee!=0{return fail()};l.store=at
   case IRLoad:
    if !loadIs(i){return fail()}
    if l==observe{observeLoads=append(observeLoads,at)}else{
     if l.load.owner!=nil{return fail()};l.load=at
    }
   default:return fail()
   }
  }
 }}
 for _,l:=range locals{
  if l.decl.owner==nil||l.store.owner==nil||l!=observe&&l.load.owner==nil{return fail()}
 }
 if len(observeLoads)!=1+len(nils){return fail()}
 // The lowerer's checked assignment transaction samples all results
 // first, emits the actual declarations in source order, then stores
 // both result IDs to their respective exact source local.
 stage="exact recover and assertion assignment physical chronology"
 od,_:=opAt(observe.decl);os,_:=opAt(observe.store)
 ed,_:=opAt(value.decl);bd,_:=opAt(flag.decl);es,_:=opAt(value.store);bs,_:=opAt(flag.store)
 if recovery.block!=observe.decl.block||observe.decl.block!=observe.store.block||
    recovery.index+1!=observe.decl.index||observe.decl.index+1!=observe.store.index||
    od.Span!=p.SpanNode(recoverBinding)||os.Span!=od.Span||os.Inputs[0]!=r.Results[0]||
    assertion.block!=value.decl.block||value.decl.block!=flag.decl.block||flag.decl.block!=value.store.block||value.store.block!=flag.store.block||
    assertion.index+1!=value.decl.index||value.decl.index+1!=flag.decl.index||flag.decl.index+1!=value.store.index||value.store.index+1!=flag.store.index||
    ed.Span!=p.SpanNode(assertBinding)||bd.Span!=ed.Span||es.Span!=ed.Span||bs.Span!=ed.Span||
    es.Inputs[0]!=a.Results[0]||bs.Inputs[0]!=a.Results[1]{return fail()}
 assertLoad:=defs[a.Inputs[0]];aLoad,ok:=opAt(assertLoad)
 if !ok||!loadIs(aLoad)||whole(aLoad.Places[0])!=observe||aLoad.Span!=p.SpanNode(assertID)||
    aLoad.Results[0]!=a.Inputs[0]||!typedIRRecoverDominates(f,observe.store,assertLoad)||!typedIRRecoverDominates(f,assertLoad,assertion){return fail()}
 eLoad,ok:=opAt(value.load);bLoad,yes:=opAt(flag.load)
 if !ok||!yes||!loadIs(eLoad)||!loadIs(bLoad)||whole(eLoad.Places[0])!=value||whole(bLoad.Places[0])!=flag||
    // Actual MethodVal receiver sampling uses the complete call span;
    // the independently checked addressable whole receiver Place keeps
    // the original receiver identifier span and exact local object.
    eLoad.Span!=c.Span||f.Places[eLoad.Places[0]].Span!=p.SpanNode(recvID)||
    bLoad.Span!=p.SpanNode(okID)||eLoad.Results[0]!=c.Inputs[0]||
    typ(eLoad.Results[0])!=rt||!same(typ(bLoad.Results[0]),boolType)||
    !typedIRRecoverDominates(f,value.store,value.load)||!typedIRRecoverDominates(f,flag.store,flag.load)||
    !typedIRRecoverDominates(f,value.load,errorCall){return fail()}
 oneUse:=func(v IRValueID,k typedIRRecoverSite)bool{return len(uses[v])==1&&uses[v][0]==k}
 if !oneUse(r.Results[0],observe.store)||!oneUse(a.Inputs[0],assertion)||!oneUse(a.Results[0],value.store)||
    !oneUse(a.Results[1],flag.store)||!oneUse(eLoad.Results[0],errorCall){return fail()}
 // Optional nilness is an ordinary exact original observation use.
 // It grants neither an error type nor a branch shortcut.
 stage="exact optional checked observation nil use"
 knownObservation:=map[IRValueID]bool{r.Results[0]:true,a.Inputs[0]:true}
 var nilLoad,nilTest typedIRRecoverSite
 var nilReceipt *typedIRRecoverRuntimeErrorNilGuard
 if nilGuard!=nil{
  nilTest=nils[0];i,_:=opAt(nilTest)
  if len(i.Inputs)!=1||len(i.Results)!=1||i.Token!=token.EQL&&i.Token!=token.NEQ{return fail()}
  cond,ok:=ast.Unparen(nilGuard.Cond).(*ast.BinaryExpr)
  if !ok||cond.Op!=i.Token||i.Span!=p.SpanNode(cond)||!same(typ(i.Results[0]),source.Info.TypeOf(cond))||!same(typID(i.Type),typ(i.Results[0])){return fail()}
  nilLoad=defs[i.Inputs[0]];load,ok:=opAt(nilLoad)
  if !ok||nilLoad==assertLoad||!loadIs(load)||whole(load.Places[0])!=observe||load.Span!=p.SpanNode(nilID)||
     !typedIRRecoverDominates(f,observe.store,nilLoad)||!typedIRRecoverDominates(f,nilLoad,nilTest)||
     !oneUse(i.Inputs[0],nilTest)||!oneUse(i.Results[0],typedIRRecoverSite{f,nilTest.block,-1}){return fail()}
  term:=f.Blocks[nilTest.block].Term
  if term.Kind!=IRBranch||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=i.Results[0]||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||
     term.Span!=p.SpanNode(nilGuard){return fail()}
  nilEdge,nonnull:=term.Targets[0],term.Targets[1]
  if i.Token==token.NEQ{nilEdge,nonnull=nonnull,nilEdge}
  nilReceipt,ok=typedIRRecoverRuntimeErrorNilGuardSource(p,f,nilGuard,assertBinding,nilTest,assertLoad,term,i.Token)
  if !ok||nilReceipt==nil||nilReceipt.nilEdge!=nilEdge||nilReceipt.nonNilEdge!=nonnull{return fail()}
  // If the optional original nil guard is present in this first
  // profile, it is an independently exiting guard. Without such a
  // guard the comma-ok observation itself handles absent recovery.
  fromNil,ok:=typedIRRecoverProjectionReach(f,nilEdge,0,0,nil)
  fromNonNil,yes:=typedIRRecoverProjectionReach(f,nonnull,0,0,nil)
  withoutNonNil,nok:=typedIRRecoverProjectionReach(f,f.Entry,nilTest.block,nonnull,nil)
  if !ok||!yes||!nok||fromNil[assertion.block]||withoutNonNil[assertion.block]||!fromNonNil[assertion.block]||
      !typedIRRecoverDominates(f,recovery,nilTest)||!typedIRRecoverDominates(f,nilTest,assertion){return fail()}
  knownObservation[i.Inputs[0]]=true
 }
 for _,at:=range observeLoads{if at!=assertLoad&&at!=nilLoad{return fail()}}
 // Authenticate the actual source polarity and physical guard value.
 // Its success edge, not a merely nearby block/Boolean, must dominate
 // the entire Error receiver evaluation and invocation.
 stage="actual checked assertion bool guard and success edge"
 guardSite:=flag.load
 guardValue:=bLoad.Results[0]
 if inverted{
  if len(uses[guardValue])!=1{return fail()}
  guardSite=uses[guardValue][0];op,ok:=opAt(guardSite)
  if !ok||op.Op!=IRUnary||op.Token!=token.NOT||op.Callee!=0||len(op.Inputs)!=1||op.Inputs[0]!=guardValue||
     len(op.Results)!=1||len(op.Places)!=0||!same(typ(op.Results[0]),boolType)||!same(typID(op.Type),boolType)||
     op.Span!=p.SpanNode(ast.Unparen(guard.Cond))||!typedIRRecoverDominates(f,flag.load,guardSite){return fail()}
  guardValue=op.Results[0]
 }
 term:=f.Blocks[guardSite.block].Term
 if !oneUse(guardValue,typedIRRecoverSite{f,guardSite.block,-1})||term.Kind!=IRBranch||term.UseResultSlots||
    len(term.Inputs)!=1||term.Inputs[0]!=guardValue||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||
    term.Span!=p.SpanNode(guard)||!typedIRRecoverDominates(f,flag.store,guardSite)||!typedIRRecoverDominates(f,recovery,assertion){return fail()}
 success,failure:=term.Targets[0],term.Targets[1]
 if inverted{success,failure=failure,success}
 reach,ok:=typedIRRecoverProjectionReach(f,f.Entry,0,0,nil)
 without,yes:=typedIRRecoverProjectionReach(f,f.Entry,guardSite.block,success,nil)
 fromSuccess,sok:=typedIRRecoverProjectionReach(f,success,0,0,nil)
 fromFailure,fok:=typedIRRecoverProjectionReach(f,failure,0,0,nil)
 if !ok||!yes||!sok||!fok||!reach[guardSite.block]||!reach[value.load.block]||!reach[errorCall.block]||
    without[value.load.block]||without[errorCall.block]||fromFailure[value.load.block]||fromFailure[errorCall.block]||
    !fromSuccess[value.load.block]||!fromSuccess[errorCall.block]{return fail()}
 // Every actual private typed value remains in the closed observation
 // and runtime.Error roster; ordinary values retain their old ABI.
 stage="complete runtime.Error and observation SSA type census"
 knownError:=map[IRValueID]bool{a.Results[0]:true,eLoad.Results[0]:true}
 for _,v:=range f.Values[1:]{
  t:=typ(v.ID)
  if t==nil||typedIRRecoveryObservationType(t)&&!knownObservation[v.ID]||t==rt&&(!knownError[v.ID]||!provider.runtimeErrorTypeMetadata(v.Type))||same(t,errType){return fail()}
 }
 comma:=&typedIRRecoverRuntimeErrorCommaOK{typ:rt,errorSlot:value.id,okSlot:flag.id,receiver:eLoad.Results[0],ok:a.Results[1],
    errorValues:knownError,guard:guardSite,success:success,failure:failure,binding:assertBinding,condition:guard,nilGuard:nilReceipt}
 return &typedIRRecoverErrorProjection{owner:f,recovery:recovery,declaration:observe.decl,store:observe.store,
    nilLoad:nilLoad,nilTest:nilTest,assertLoad:assertLoad,assertion:assertion,errorCall:errorCall,
    assertionOp:typedIRRecoverCopiedInstruction(a),errorCallOp:typedIRRecoverCopiedInstruction(c),slot:observe.id,
    recoveryValue:r.Results[0],errorValue:a.Results[0],messageValue:c.Results[0],comma:comma},true
}
