package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

// This private two-frame observation is not a cut implementation, callback
// lifetime/escape proof for Rust, heap credential or emission authority.
type typedIRArchiveFocusRootCallbackPlan struct{
 root,cut *typedIRArchiveFocusDecl
 focus *typedIRArchiveDiagnosticFocusedCalls
 call *ast.CallExpr
 literal *ast.FuncLit
 selection *types.Selection
 signature *types.Signature
 param *types.Var
 receiver *types.Var
 captures []*types.Var
 appends []*ast.CallExpr
 terminals int
}
type typedIRArchiveRootCallbackReceipt struct{
 Cut typedIRArchiveDiagnosticSourceDeclaration `json:"cut"`
 Instance IRInstanceID `json:"instance"`
 Closure IRClosureID `json:"closure"`
 RootSymbol IRSymbolID `json:"root_symbol"`
 ClosureSymbol IRSymbolID `json:"closure_symbol"`
 RootOperations int `json:"root_operations"`
 ClosureOperations int `json:"closure_operations"`
 SourceTerminals int `json:"source_terminals"`
 CaptureSlots []IRSymbolID `json:"capture_slots"`
 AppendValues []IRValueID `json:"append_values"`
}
func typedIRArchiveRootCallbackRequested(focus *typedIRArchiveDiagnosticFocusedCalls)bool{
 if focus!=nil{for _,row:=range focus.Sites{if row.Site.ClosureDepth>0{return true}}}
 return false
}
func typedIRArchiveRootCallbackSource(l *typedIRLoader,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusRootCallbackPlan,error){
 fail:=func(reason string)(*typedIRArchiveFocusRootCallbackPlan,error){return nil,fmt.Errorf("focused root callback source: %s",reason)}
 if l==nil||l.c==nil||root==nil||budget==nil||focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||
  focus.Status!="complete_root_cut_census"||focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||
  len(focus.CutDeclarations)!=1||len(cutRefs)!=1||len(focus.Sites)!=3||focus.VisitedNodes<=0||focus.VisitedNodes>4096||root.row.End-root.row.Start>64<<10{return fail("bounded exact root and callback cut")}
 sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
 if e!=nil||sig==nil||owner!=nil||sig.Recv()!=nil||sig.Variadic(){return fail("checked receiverless root")}
 row:=focus.CutDeclarations[0];cut:=cutRefs[row.ID]
 if cut==nil||cut==root||cut.row!=row||cut.owner!=root.owner||cut.decl==nil||cut.decl.Body==nil||cut.origin==nil||
  cut.origin.Origin()!=cut.origin||cut.owner.Info.Defs[cut.decl.Name]!=cut.origin||row.Generic||row.Status!="source_checked_unprobed"{return fail("checked same-owner cut")}
 cs,ok:=cut.origin.Type().(*types.Signature)
 errorType:=types.Universe.Lookup("error").Type()
 if !ok||cs.Recv()==nil||cs.Variadic()||typedIRParamLen(cs.TypeParams())!=0||typedIRParamLen(cs.RecvTypeParams())!=0||
  cs.Params().Len()!=1||cs.Results().Len()!=1||!types.Identical(cs.Results().At(0).Type(),errorType){return fail("exact method callback ABI")}
 cb,ok:=cs.Params().At(0).Type().(*types.Signature)
 if !ok||cb.Recv()!=nil||cb.Variadic()||cb.Params().Len()!=1||cb.Results().Len()!=1||
  !types.Identical(cb.Results().At(0).Type(),errorType){return fail("exact callback ABI")}
 n,ok:=types.Unalias(cb.Params().At(0).Type()).(*types.Named)
 if !ok||n.Obj().Pkg()!=root.owner.Type||typedIRParamLen(n.TypeParams())!=0{return fail("checked nominal callback record")}
 st,ok:=n.Underlying().(*types.Struct)
 if !ok||st.NumFields()==0||st.NumFields()>16{return fail("bounded callback value record")}
 if !typedIRArchiveFocusReferenceFreeRangeElement(n){return fail("bounded reference-free callback value record")}
 checked,e:=budget.typeText(cs);if e!=nil||checked!=row.Signature{return fail("actual checked cut signature")}
 terminals,e:=typedIRArchiveCallbackCutTerminals(cut,cs,cb);if e!=nil{return fail(e.Error())}
 info:=root.owner.Info
 parents:=parentNodes(root.decl.Body)
 bad:=false
 identObject:=func(x ast.Expr,o types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==o}
 tf:=l.c.fs.File(root.file.Pos());if tf==nil||tf.Size()!=len(root.raw.raw){return fail("exact root physical file")}
 sites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
 for _,edge:=range focus.Sites{
  s:=edge.Site;k:=[2]int{s.Start,s.End}
  if s.Owner!=root.row.ID||s.GoFile!=root.row.GoFile||s.GoSHA256!=root.fileSHA||s.Invocation!="call"||s.Generic||
   s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End||sites[k].Site.Owner!=""{return fail("exact checked source site roster")};sites[k]=edge
 }
 plan:=&typedIRArchiveFocusRootCallbackPlan{root:root,cut:cut,focus:focus,signature:cb,terminals:terminals}
 parents=parentNodes(root.decl.Body)
 matched:=map[[2]int]bool{};localDefs:=map[*types.Var]*ast.Ident{}
 ast.Inspect(root.decl.Body,func(node ast.Node)bool{
  if bad{return false};if node==nil{return true}
  switch x:=node.(type){
  case *ast.FuncLit:
   if plan.literal!=x{bad=true;return false}
  case *ast.RangeStmt,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt,*ast.TypeSwitchStmt,*ast.SwitchStmt:bad=true;return false
  case *ast.Ident:
   if v,ok:=info.Defs[x].(*types.Var);ok{localDefs[v]=x}
   if v,ok:=info.Uses[x].(*types.Var);ok&&!v.IsField()&&v.Parent()==root.owner.Type.Scope(){bad=true;return false}
  case *ast.CallExpr:
   if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf||x.Ellipsis.IsValid(){bad=true;return false}
   k:=[2]int{tf.Offset(x.Pos()),tf.Offset(x.End())};edge,ok:=sites[k]
   if e:=budget.spendHash(k[1]-k[0]);e!=nil{bad=true;return false}
   if !ok||matched[k]||externalSHA(root.raw.raw[k[0]:k[1]])!=edge.Site.SHA256{bad=true;return false};matched[k]=true
   obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
   if generic||kind!=edge.Site.Kind{bad=true;return false}
   switch kind{
   case "direct_method":
    if plan.call!=nil||obj!=cut.origin||sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=cut.origin||
     !typedIRArchiveClosureSelectionMatches(sel,edge.Site)||len(x.Args)!=1||edge.Site.ClosureDepth!=0||edge.Boundary!="explicit_root_cut"||edge.Site.Target!=row.ID{bad=true;return false}
    lit,ok:=ast.Unparen(x.Args[0]).(*ast.FuncLit);if !ok||!types.Identical(info.TypeOf(lit),cb){bad=true;return false}
    ls,ok:=info.TypeOf(lit).(*types.Signature);if !ok||ls.Params().Len()!=1{bad=true;return false}
    method,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{bad=true;return false}
    base,ok:=ast.Unparen(method.X).(*ast.Ident);if !ok{bad=true;return false}
    receiver,ok:=info.Uses[base].(*types.Var);if !ok{bad=true;return false}
    found:=false;for j:=0;j<sig.Params().Len();j++{if sig.Params().At(j)==receiver{found=true}}
    if !found{bad=true;return false}
    plan.call=x;plan.literal=lit;plan.selection=sel;plan.param=ls.Params().At(0);plan.receiver=receiver
   case "builtin":
    if plan.literal==nil||obj!=types.Universe.Lookup("append")||edge.Site.ClosureDepth!=1||edge.Boundary!="nested_closure"||
     x.Pos()<plan.literal.Body.Pos()||x.End()>plan.literal.Body.End()||len(x.Args)!=2{bad=true;return false}
    base,ok:=ast.Unparen(x.Args[0]).(*ast.Ident);if !ok{bad=true;return false}
    v,ok:=info.Uses[base].(*types.Var);if !ok||slices.Contains(plan.captures,v){bad=true;return false}
    d:=localDefs[v];if d==nil||d.Pos()>=plan.literal.Pos(){bad=true;return false}
    sl,ok:=types.Unalias(v.Type()).Underlying().(*types.Slice);if !ok{bad=true;return false}
    assign,ok:=parents[x].(*ast.AssignStmt);if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=x||!identObject(assign.Lhs[0],v){bad=true;return false}
    switch elt:=ast.Unparen(x.Args[1]).(type){
    case *ast.Ident:if info.Uses[elt]!=plan.param||!types.Identical(sl.Elem(),plan.param.Type()){bad=true;return false}
    case *ast.SelectorExpr:
     selected:=info.Selections[elt];if !identObject(elt.X,plan.param)||selected==nil||selected.Kind()!=types.FieldVal||selected.Indirect()||len(selected.Index())!=1||!types.Identical(selected.Obj().Type(),sl.Elem()){bad=true;return false}
    default:bad=true;return false
    }
    plan.captures=append(plan.captures,v);plan.appends=append(plan.appends,x)
   default:bad=true;return false
   }
  }
  return true
 })
 if bad||len(matched)!=3||plan.call==nil||plan.literal==nil||len(plan.captures)!=2{return fail("checked literal and distinct local captured append sources")}
 // Every external variable used in the literal is one of the two exact
 // captured slice header objects. No source-based callback escape grant.
 ast.Inspect(plan.literal.Body,func(node ast.Node)bool{
  id,ok:=node.(*ast.Ident);if !ok{return true};v,ok:=info.Uses[id].(*types.Var)
  if ok&&!v.IsField()&&v!=plan.param&&!slices.Contains(plan.captures,v){if d:=localDefs[v];d==nil||d.Pos()<plan.literal.Pos(){bad=true;return false}}
  return !bad
 })
 if bad{return fail("unregistered callback capture")}
 return plan,nil
}
func(s *typedIRArchiveFocusRootCallbackPlan) matchesRoot(root *typedIRArchiveFocusDecl)bool{
 return s!=nil&&s.root==root&&s.cut!=nil&&s.call!=nil&&s.literal!=nil&&len(s.captures)==2&&len(s.appends)==2&&s.terminals>0
}
func(s *typedIRArchiveFocusRootCallbackPlan) matchesGraph(q *typedIRInstanceGraph,root *typedIRArchiveFocusDecl)bool{
 if !s.matchesRoot(root)||q==nil||len(q.decls)!=1||len(q.initOwners)!=0||len(q.closures)!=1||len(q.instances)!=2||q.expanded!=2{return false}
 id,ok:=q.concreteOrigin(root.origin,nil);cut,yes:=q.concreteOrigin(s.cut.origin,nil);if !ok||!yes||id==cut{return false}
 a,b:=q.Instance(id),q.Instance(cut)
 if a==nil||b==nil||a.External||a.Decl!=root.decl||a.Package!=root.owner||!b.External||b.Decl!=nil||b.Origin!=s.cut.origin||a.InitOwner||b.InitOwner||a.Manual!=nil||b.Manual!=nil{return false}
 ref,ok:=q.Resolve(id,s.call.Fun);lit,yes:=q.Resolve(id,s.literal)
 if !ok||!yes||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Selection!=s.selection||ref.Instance!=cut||len(ref.ReceiverPath)!=0||
  lit.Kind!=typedIRClosureValue||lit.Closure==0{return false}
 cl:=q.Closure(lit.Closure)
 if cl==nil||cl.Literal!=s.literal||cl.Instance!=id||cl.Parent!=0||cl.Range!=nil||cl.Package!=root.owner||len(cl.Captures)!=2{return false}
 seen:=map[*types.Var]bool{}
 for _,c:=range cl.Captures{if !slices.Contains(s.captures,c.Var)||seen[c.Var]||!c.SharedCell||c.Owner!=root.decl{return false};seen[c.Var]=true}
 return true
}

func(s *typedIRArchiveFocusRootCallbackPlan) verifiedIR(p *IRProgram,b *typedIRInstanceBindings,result typedIRBodyDiagnosticResult,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootObservationIRReport,error){
 fail:=func(reason string)(*typedIRArchiveRootObservationIRReport,error){return nil,fmt.Errorf("focused root callback physical IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||!s.matchesGraph(b.Graph,s.root)||result.bindings!=b||result.stage!="local_ir_checked"||
  len(result.frames)!=2||len(p.Functions)!=2||result.frames[0]!=result.function||p.Entry!=0||len(p.InitPackages)!=0||
  len(p.Types)>4097||len(p.Symbols)>8193{return fail("exact bounded private two-frame result")}
 root,body:=result.frames[0],result.frames[1]
 if root!=p.Functions[0]||body!=p.Functions[1]||root.Decl!=s.root.decl||root.Body!=s.root.decl.Body||root.Closure!=0||
  body.Decl!=nil||body.Body!=s.literal.Body||body.Instance!=root.Instance||body.Closure==0||len(root.CapturedCells)!=2||len(body.Captures)!=2||
  len(body.Params)!=1||len(body.Results)!=1{return fail("different actual private frame identities")}
 cl:=b.Graph.Closure(body.Closure)
 if cl==nil||cl.Literal!=s.literal||len(cl.Captures)!=2{return fail("different lexical callback")}
 symbol:=func(id IRSymbolID)types.Object{if id==0||int(id)>=len(p.Symbols){return nil};return p.Symbols[id].Object}
 if symbol(body.Params[0])!=s.param{return fail("different callback parameter object")}
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};x:=f.Places[id]
  return x.ID==id&&x.Kind==IRPlaceSymbol&&x.Symbol==slot&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
 }
 ref,ok:=b.Graph.Resolve(root.Instance,s.call.Fun);litRef,yes:=b.Graph.Resolve(root.Instance,s.literal)
 if !ok||!yes||litRef.Closure!=body.Closure{return fail("different actual source call/closure refs")}
 cutSymbol,e:=b.FunctionSymbol(ref.Instance)
 if e!=nil||cutSymbol==0||p.Function(cutSymbol)!=nil||symbol(cutSymbol)!=s.cut.origin{return fail("different unexpanded method symbol")}
 type point struct{block IRBlockID;index int;op IRInstr}
 var method,ctor,call point
 rootCount,closureCount:=0,0
 for _,f:=range result.frames{
  if typedIRFocusedLocalExtent(f)!=nil||f.InitOwner||f.ManualAdapter!=0||p.Function(f.Symbol)!=f{return fail("different verified private frame extent")}
  for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceSymbol{if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].External{return fail("unregistered nonlocal storage")}}}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   pt:=point{block.ID,j,op}
   if f==root{rootCount++;switch op.Op{
    case IRMethodRef:if method.block!=0{return fail("extra method ref")};method=pt
    case IRMakeClosure:if ctor.block!=0{return fail("extra closure")};ctor=pt
    case IRCall:if call.block!=0{return fail("extra call")};call=pt
    case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRIsNil,IRAddress:
    default:return fail(fmt.Sprintf("unproved root operation %d",op.Op))
   }}else{closureCount++;switch op.Op{
    case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRIsNil,IRAppend:
    default:return fail(fmt.Sprintf("unproved closure operation %d",op.Op))
   }}
  }}
 }
 if method.block==0||method.block!=ctor.block||method.block!=call.block||method.index>=ctor.index||ctor.index>=call.index||
  method.op.Symbol!=cutSymbol||method.op.Instance!=ref.Instance||method.op.Span!=p.SpanNode(s.call.Fun)||len(method.op.Inputs)!=1||len(method.op.Results)!=1||
  ctor.op.Symbol!=body.Symbol||ctor.op.Closure!=body.Closure||ctor.op.Span!=p.SpanNode(s.literal)||len(ctor.op.Places)!=2||len(ctor.op.Inputs)!=0||len(ctor.op.Results)!=1||
  call.op.Span!=p.SpanNode(s.call)||call.op.Symbol!=0||call.op.Instance!=0||call.op.Callee!=method.op.Results[0]||len(call.op.Inputs)!=1||
  call.op.Inputs[0]!=ctor.op.Results[0]||len(call.op.Results)!=1{return fail("different actual bound method, formed closure and operand chronology")}
 if call.op.Type==0||int(call.op.Type)>=len(p.Types)||!types.Identical(p.Types[call.op.Type].Go,ref.Signature){return fail("different physical callback call signature")}
 var receiverSlot IRSymbolID
 for _,id:=range root.Params{if symbol(id)==s.receiver{if receiverSlot!=0{return fail("duplicate actual receiver formal")};receiverSlot=id}}
 if receiverSlot==0||ref.ReceiverMode!=typedIRPointerReceiver||method.op.Receiver!=IRReceiverPointer{return fail("different sampled pointer receiver")}
 sampled:=method.op.Inputs[0]
 if sampled==0||int(sampled)>=len(root.Values)||root.Values[sampled].Type==0||!types.Identical(p.Types[root.Values[sampled].Type].Go,ref.DeclaredReceiver){return fail("different receiver ABI")}
 copies:=0
 for _,op:=range root.Blocks[method.block].Instrs[:method.index]{if len(op.Results)==1&&op.Results[0]==sampled{
  if (op.Op!=IRAddress&&op.Op!=IRLoad)||len(op.Places)!=1||!whole(root,op.Places[0],receiverSlot)||op.Span!=p.SpanNode(s.call.Fun){return fail("different source receiver sample")}
  copies++
 }}
 if copies!=1{return fail("missing actual sampled receiver producer")}
 slots:=map[*types.Var]IRSymbolID{}
 for j,id:=range body.Captures{
  v,ok:=symbol(id).(*types.Var)
  if !ok||!slices.Contains(s.captures,v)||slots[v]!=0||!slices.Contains(root.CapturedCells,id)||!whole(root,ctor.op.Places[j],id)||
   cl.Captures[j].Var!=v||!cl.Captures[j].SharedCell{return fail("different actual source captured slice cell")}
  slots[v]=id
 }
 out:=&typedIRArchiveRootCallbackReceipt{Cut:s.cut.row,Instance:ref.Instance,Closure:body.Closure,RootSymbol:root.Symbol,ClosureSymbol:body.Symbol,
  RootOperations:rootCount,ClosureOperations:closureCount,SourceTerminals:s.terminals}
 captureSlots,appendValues,e:=s.verifiedAppendStores(p,body,slots);if e!=nil{return fail(e.Error())}
 out.CaptureSlots=captureSlots;out.AppendValues=appendValues
 if e:=budget.spendReceipt(4,s.root.row.ID,s.cut.row.ID);e!=nil{return fail(e.Error())}
 return &typedIRArchiveRootObservationIRReport{Schema:"go2rust-archive-diagnostic-root-observation/v1",Root:s.root.row.ID,Declaration:&s.root.row,
  Status:"local_callback_ir_observed",RootCallback:out},nil
}

// Same independently checked synchronous nonescaping formal-use contract
// for local and cross-owner caller cuts. No cut body is lowered here.
func typedIRArchiveCallbackCutTerminals(cut *typedIRArchiveFocusDecl,cs,cb *types.Signature)(int,error){
 if cut==nil||cut.owner==nil||cut.owner.Info==nil||cut.decl==nil||cut.decl.Body==nil||cs==nil||cb==nil||cs.Params().Len()!=1||cb.Params().Len()!=1{return 0,fmt.Errorf("exact synchronous nonescaping guarded callback formal uses")}
 errorType:=types.Universe.Lookup("error").Type()
 info:=cut.owner.Info
 bounded:=0
 for range ast.Preorder(cut.decl.Body){bounded++;if bounded>4096{return 0,fmt.Errorf("exact synchronous nonescaping guarded callback formal uses")}}
 parents:=parentNodes(cut.decl.Body)
 terminals:=0;nodes:=0;bad:=false
 identObject:=func(x ast.Expr,o types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==o}
 ast.Inspect(cut.decl.Body,func(node ast.Node)bool{
  if bad{return false};if node==nil{return true};nodes++;if nodes>4096{bad=true;return false}
  switch node.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:bad=true;return false}
  id,ok:=node.(*ast.Ident);if !ok||info.Uses[id]!=cs.Params().At(0){return true}
  call,ok:=parents[id].(*ast.CallExpr)
  if !ok||call.Fun!=id||len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(info.TypeOf(call.Args[0]),cb.Params().At(0).Type()){bad=true;return false}
  assign,ok:=parents[call].(*ast.AssignStmt)
  if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=call{bad=true;return false}
  name,ok:=assign.Lhs[0].(*ast.Ident);if !ok{bad=true;return false};errObj:=info.Defs[name]
  guard,ok:=parents[assign].(*ast.IfStmt)
  if !ok||guard.Init!=assign||guard.Else!=nil||len(guard.Body.List)!=1||errObj==nil||!types.Identical(errObj.Type(),errorType){bad=true;return false}
  cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
  ret,rok:=guard.Body.List[0].(*ast.ReturnStmt)
  if !ok||cond.Op!=token.NEQ||!identObject(cond.X,errObj)||!identObject(cond.Y,types.Universe.Lookup("nil"))||
   !rok||len(ret.Results)!=1||!identObject(ret.Results[0],errObj){bad=true;return false}
  terminals++;return true
 })
 if bad||terminals<1||terminals>16{return 0,fmt.Errorf("exact synchronous nonescaping guarded callback formal uses")}
 return terminals,nil
}

// The ordinary verified closure frame must write each exact sampled
// header through the checked append and its same-slot store. This is
// shared by the narrow and broader nonemitting callback observations.
func(s *typedIRArchiveFocusRootCallbackPlan) verifiedAppendStores(p *IRProgram,body *IRFunction,slots map[*types.Var]IRSymbolID)([]IRSymbolID,[]IRValueID,error){
 fail:=func(reason string)([]IRSymbolID,[]IRValueID,error){return nil,nil,fmt.Errorf("%s",reason)}
 type point struct{block IRBlockID;index int;op IRInstr}
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};x:=f.Places[id]
  return x.ID==id&&x.Kind==IRPlaceSymbol&&x.Symbol==slot&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
 }
 producers:=map[IRValueID]point{}
 for _,block:=range body.Blocks[1:]{for j,op:=range block.Instrs{for _,v:=range op.Results{
  if _,dup:=producers[v];dup{return fail("duplicate actual closure value")};producers[v]=point{block.ID,j,op}
 }}}
 stores:=map[IRSymbolID]point{}
 operandStarts:=map[IRSymbolID]point{}
 totalAppends:=0
 for _,block:=range body.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRAppend{totalAppends++}
  if op.Op==IRDeclare||op.Op==IRZero{
   for _,id:=range slots{if op.Symbol==id{return fail("extra direct captured slot initialization")}}
   if len(op.Places)!=0{return fail("unproved projected closure initialization")}
  }
  if op.Op!=IRStore{continue}
  if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(body.Places)||body.Places[op.Places[0]].Kind!=IRPlaceSymbol{return fail("unproved projected callback store")}
  var slot IRSymbolID
  for _,id:=range slots{if whole(body,op.Places[0],id){slot=id}}
  if slot==0{continue}
  if len(op.Inputs)!=1||stores[slot].block!=0{return fail("different captured slot store roster")}
  prod:=producers[op.Inputs[0]]
  if prod.block!=block.ID||prod.index>=j||prod.op.Op!=IRAppend||prod.op.Spread||len(prod.op.Inputs)!=2||len(prod.op.Results)!=1{return fail("different actual captured append result store")}
  base,elt:=producers[prod.op.Inputs[0]],producers[prod.op.Inputs[1]]
  if base.block!=prod.block||elt.block!=prod.block||base.index>=elt.index||elt.index>=prod.index||
   base.op.Op!=IRLoad||len(base.op.Places)!=1||!whole(body,base.op.Places[0],slot)||elt.op.Op!=IRLoad||len(elt.op.Places)!=1{return fail("different appended descriptor/element chronology")}
  var source *ast.CallExpr
  for i,v:=range s.captures{if slots[v]==slot{source=s.appends[i]}}
  if source==nil||prod.op.Span!=p.SpanNode(source)||base.op.Span!=p.SpanNode(ast.Unparen(source.Args[0]))||
   elt.op.Span!=p.SpanNode(ast.Unparen(source.Args[1])){return fail("different checked source append operand spans")}
  switch x:=ast.Unparen(source.Args[1]).(type){
  case *ast.Ident:if !whole(body,elt.op.Places[0],body.Params[0]){return fail("different record value place")}
  case *ast.SelectorExpr:
   selected:=s.root.owner.Info.Selections[x];pl:=body.Places[elt.op.Places[0]]
   if selected==nil||pl.Kind!=IRPlaceField||!slices.Equal(pl.Field,selected.Index())||!whole(body,pl.Parent,body.Params[0]){return fail("different record source field place")}
  default:return fail("different appended source operand")
  }
  stores[slot]=point{block.ID,j,op};operandStarts[slot]=base
 }}
 if totalAppends!=2||len(stores)!=2{return fail("complete captured source append/store roster")}
 captureSlots:=[]IRSymbolID{};appendValues:=[]IRValueID{}
 for j,v:=range s.captures{
  slot:=slots[v];st:=stores[slot]
  if j>0{before:=stores[slots[s.captures[j-1]]];next:=operandStarts[slot];if before.block!=st.block||before.block!=next.block||before.index>=next.index||before.index>=st.index{return fail("different actual captured append operand/source order")}}
  captureSlots=append(captureSlots,slot);appendValues=append(appendValues,st.op.Inputs[0])
 }
 return captureSlots,appendValues,nil
}
