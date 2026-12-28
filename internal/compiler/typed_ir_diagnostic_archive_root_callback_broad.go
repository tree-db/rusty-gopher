package compiler

import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

// A broader explicitly nonemitting observation of a bounded actual root
// with one lexical callback, checked callees, ordinary loops, and captured
// local header cells. This is deliberately separate from the narrower
// private fragment authority.
type typedIRArchiveRootCallbackBroadCall struct{
 node *ast.CallExpr
 edge typedIRArchiveDiagnosticFocusedCall
 origin *types.Func
 selection *types.Selection
 signature *types.Signature
 args []types.Type
 stock bool
}
type typedIRArchiveFocusRootCallbackBroadPlan struct{
 root,callbackCut *typedIRArchiveFocusDecl
 focus *typedIRArchiveDiagnosticFocusedCalls
 literal *ast.FuncLit
 callbackCall *ast.CallExpr
 signature *types.Signature
 param *types.Var
 calls map[*ast.CallExpr]typedIRArchiveRootCallbackBroadCall
 captures []*types.Var
 captureDefs map[*types.Var]*ast.Ident
 captureAppends []*ast.CallExpr
 captureLoopLocal map[*types.Var]bool
 stockReceivers map[*types.Var]bool
 terminals int
}
type typedIRArchiveRootCallbackBroadFrame struct{
 Symbol IRSymbolID `json:"symbol"`
 Closure IRClosureID `json:"closure"`
 Entry IRBlockID `json:"entry"`
 Blocks int `json:"blocks"`
 Instructions int `json:"instructions"`
 Values int `json:"values"`
 Places int `json:"places"`
 Operations map[string]int `json:"operations"`
}
type typedIRArchiveRootCallbackBroadSite struct{
 Source typedIRArchiveDiagnosticSourceCall `json:"source"`
 Frame IRSymbolID `json:"frame"`
 Block IRBlockID `json:"block"`
 Index int `json:"instruction"`
 Op string `json:"op"`
 Opcode int `json:"opcode"`
 TargetInstance IRInstanceID `json:"target_instance,omitempty"`
 TargetSymbol IRSymbolID `json:"target_symbol,omitempty"`
 MethodValue IRValueID `json:"method_value,omitempty"`
 ReceiverValue IRValueID `json:"receiver_value,omitempty"`
 Instance IRInstanceID `json:"instance,omitempty"`
 Symbol IRSymbolID `json:"symbol,omitempty"`
 Callee IRValueID `json:"callee,omitempty"`
 Inputs []IRValueID `json:"inputs"`
 Results []IRValueID `json:"results"`
}
type typedIRArchiveRootCallbackBroadCapture struct{
 Symbol IRSymbolID `json:"symbol"`
 Type string `json:"go_type"`
 Source typedIRArchiveLocalIRSpan `json:"source_span"`
 LoopLocal bool `json:"loop_local"`
 DeclareBlock IRBlockID `json:"declare_block"`
 DeclareIndex int `json:"declare_index"`
 AppendValue IRValueID `json:"append_value"`
 Initialization *typedIRPrivateCaptureInitialization `json:"initialization,omitempty"`
}
type typedIRArchiveRootCallbackBroadReceipt struct{
 Cut typedIRArchiveDiagnosticSourceDeclaration `json:"callback_cut"`
 CallbackInstance IRInstanceID `json:"callback_instance"`
 CallbackClosure IRClosureID `json:"callback_closure"`
 SourceTerminals int `json:"source_terminals"`
 Frames []typedIRArchiveRootCallbackBroadFrame `json:"frames"`
 Sites []typedIRArchiveRootCallbackBroadSite `json:"sites"`
 Captures []typedIRArchiveRootCallbackBroadCapture `json:"captures"`
}
func typedIRArchiveRootCallbackBroadRequested(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)bool{
 if root==nil||root.decl==nil||root.decl.Body==nil||!typedIRArchiveRootCallbackRequested(focus)||focus.VisitedNodes<=0||focus.VisitedNodes>4096{return false}
 nodes:=0;for range ast.Preorder(root.decl.Body){nodes++;if nodes>4096{return false}}
 parents:=parentNodes(root.decl.Body);found:=false
 ast.Inspect(root.decl.Body,func(n ast.Node)bool{
  if lit,ok:=n.(*ast.FuncLit);ok{for x:=parents[lit];x!=nil;x=parents[x]{switch x.(type){case *ast.RangeStmt,*ast.ForStmt:found=true;return false}}}
  return !found
 })
 return found
}
func typedIRArchiveRootCallbackBroadSource(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusRootCallbackBroadPlan,error){
 fail:=func(reason string)(*typedIRArchiveFocusRootCallbackBroadPlan,error){return nil,fmt.Errorf("focused broad callback source: %s",reason)}
 if l==nil||l.c==nil||root==nil||budget==nil||focus==nil||!focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||
  focus.Status!="complete_root_cut_census"||focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||
  len(focus.CutDeclarations)!=len(cutRefs)||len(cutRefs)==0||len(cutRefs)>32||len(focus.Sites)==0||len(focus.Sites)>128||
  focus.VisitedNodes<=0||focus.VisitedNodes>4096||root.row.End-root.row.Start>64<<10{return fail("bounded complete checked source and finite cut roster")}
 sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
 if e!=nil||sig==nil||owner!=nil||sig.Recv()!=nil||sig.Variadic(){return fail("ordinary checked receiverless root")}
 cutByOrigin:=map[*types.Func]*typedIRArchiveFocusDecl{}
 checkedTypes:=[]types.Type{sig}
 for _,row:=range focus.CutDeclarations{
   d:=cutRefs[row.ID]
   if d==nil||d.row!=row||d.origin==nil||d.origin.Origin()!=d.origin||d.origin==root.origin||d.owner==nil||d.owner.Type==nil||
      d.owner.Info==nil||d.decl==nil||d.owner.Info.Defs[d.decl.Name]!=d.origin||d.origin.Pkg()!=d.owner.Type||d.decl.Body==nil||
      row.Generic||row.Status!="source_checked_unprobed"||cutByOrigin[d.origin]!=nil{return fail("exact checked unexpanded direct cut")}
   cs,ok:=d.origin.Type().(*types.Signature)
   if !ok||cs.Variadic()||typedIRParamLen(cs.TypeParams())!=0||typedIRParamLen(cs.RecvTypeParams())!=0{return fail("nongeneric checked direct cut ABI")}
   shown,e:=budget.typeText(cs);if e!=nil||shown!=row.Signature{return fail("different actual checked cut signature")}
   cutByOrigin[d.origin]=d;checkedTypes=append(checkedTypes,cs)
 }
 tf:=l.c.fs.File(root.file.Pos());if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual checked physical source file")}
 info:=root.owner.Info;parents:=parentNodes(root.decl.Body);errorType:=types.Universe.Lookup("error").Type()
 plan:=&typedIRArchiveFocusRootCallbackBroadPlan{root:root,focus:focus,calls:map[*ast.CallExpr]typedIRArchiveRootCallbackBroadCall{},
   captureDefs:map[*types.Var]*ast.Ident{},captureLoopLocal:map[*types.Var]bool{},stockReceivers:map[*types.Var]bool{}}
 sites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
 for _,edge:=range focus.Sites{
  s:=edge.Site;k:=[2]int{s.Start,s.End}
  if s.Owner!=root.row.ID||s.GoFile!=root.row.GoFile||s.GoSHA256!=root.fileSHA||s.Invocation!="call"||s.ClosureDepth<0||s.ClosureDepth>1||
   s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End||sites[k].Site.Owner!=""{return fail("exact checked source call roster")}
  sites[k]=edge
 }
 localDefs:=map[*types.Var]*ast.Ident{}
 globals:=map[*types.Var]bool{}
 matched:=map[[2]int]bool{};usedCuts:=map[*types.Func]bool{}
 bad:="";var loop ast.Node
 forRangeAncestor:=func(n ast.Node)ast.Node{for x:=parents[n];x!=nil;x=parents[x]{switch x.(type){case *ast.RangeStmt,*ast.ForStmt:return x}};return nil}
 identObject:=func(x ast.Expr,o types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==o}
 ast.Inspect(root.decl.Body,func(n ast.Node)bool{
  if bad!=""{return false};if n==nil{return true}
  if expr,ok:=n.(ast.Expr);ok{if tv,exists:=info.Types[expr];exists&&tv.Type!=nil{
    if signature,ok:=tv.Type.(*types.Signature);ok&&(typedIRParamLen(signature.TypeParams())!=0||typedIRParamLen(signature.RecvTypeParams())!=0){
       // The generic declaration's open signature is not runtime data;
       // the concrete checked call signature and type arguments join below.
    }else if t,ok:=tv.Type.(*types.Basic);!ok||t.Kind()!=types.Invalid{checkedTypes=append(checkedTypes,tv.Type)}
  }}
  switch x:=n.(type){
  case *ast.FuncLit:if plan.literal!=x{bad="unregistered lexical callback";return false}
  case *ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt,*ast.TypeSwitchStmt:
   bad="unproved root asynchronous or dynamic scope";return false
  case *ast.Ident:
   if v,ok:=info.Defs[x].(*types.Var);ok{localDefs[v]=x}
   if v,ok:=info.Uses[x].(*types.Var);ok&&!v.IsField()&&v.Pkg()!=nil&&v.Parent()==v.Pkg().Scope(){globals[v]=true}
  case *ast.CallExpr:
   if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf||x.Ellipsis.IsValid(){bad="unproved actual call span/ellipsis";return false}
   k:=[2]int{tf.Offset(x.Pos()),tf.Offset(x.End())};edge,ok:=sites[k]
   if e:=budget.spendHash(k[1]-k[0]);e!=nil{bad=e.Error();return false}
   if !ok||matched[k]||externalSHA(root.raw.raw[k[0]:k[1]])!=edge.Site.SHA256{bad="different exact actual checked call occurrence";return false};matched[k]=true
   depth:=0;if plan.literal!=nil&&x.Pos()>=plan.literal.Body.Pos()&&x.End()<=plan.literal.Body.End(){depth=1}
   if edge.Site.ClosureDepth!=depth{bad="different checked actual callback source ancestry";return false}
   obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
   if generic!=edge.Site.Generic||(kind!=edge.Site.Kind&&edge.Site.Kind!="opaque_callable"){bad="different actual checked callable kind";return false}
   row:=typedIRArchiveRootCallbackBroadCall{node:x,edge:edge,selection:sel}
   switch kind{
   case "builtin","conversion":
    want:="";if depth==1{want="nested_closure"}
    if edge.Boundary!=want||edge.Site.Target!=""||generic{bad="different ordinary source operation boundary";return false}
    if kind=="builtin"{
     if obj==nil||obj!=types.Universe.Lookup(obj.Name())||edge.Site.Name!=obj.Name(){bad="different canonical builtin identity";return false}
     switch obj.Name(){case "len","cap","make","append","copy":default:bad="unproved root builtin";return false}
     if depth==1&&obj==types.Universe.Lookup("append"){
       if plan.literal==nil||len(x.Args)!=2{bad="different callback append arity";return false}
       base,ok:=ast.Unparen(x.Args[0]).(*ast.Ident);if !ok{bad="different callback header source";return false}
       v,ok:=info.Uses[base].(*types.Var);if !ok||slices.Contains(plan.captures,v){bad="different unique callback captured header";return false}
       d:=localDefs[v];if d==nil||d.Pos()>=plan.literal.Pos(){bad="different checked root capture definition";return false}
       sl,ok:=types.Unalias(v.Type()).Underlying().(*types.Slice);if !ok{bad="different captured slice type";return false}
       assign,ok:=parents[x].(*ast.AssignStmt);if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=x||!identObject(assign.Lhs[0],v){bad="different checked captured append writeback";return false}
       switch elt:=ast.Unparen(x.Args[1]).(type){
       case *ast.Ident:if info.Uses[elt]!=plan.param||!types.Identical(sl.Elem(),plan.param.Type()){bad="different callback value operand";return false}
       case *ast.SelectorExpr:
        selected:=info.Selections[elt];if !identObject(elt.X,plan.param)||selected==nil||selected.Kind()!=types.FieldVal||selected.Indirect()||len(selected.Index())!=1||
          !types.Identical(selected.Obj().Type(),sl.Elem()){bad="different checked callback record field";return false}
       default:bad="unproved callback append operand";return false
       }
       plan.captures=append(plan.captures,v);plan.captureDefs[v]=d;plan.captureLoopLocal[v]=loop!=nil&&forRangeAncestor(d)==loop;plan.captureAppends=append(plan.captureAppends,x)
     }
    }
   case "direct_function","direct_method":
    fn,ok:=obj.(*types.Func);if !ok||fn.Pkg()==nil{bad="different actual callable object";return false};fn=fn.Origin()
    if fn.Pkg().Path()!=edge.Site.Package||fn.Name()!=edge.Site.Name{bad="different exact checked callable origin";return false}
    if kind=="direct_method"{
     if sel==nil||sel.Kind()!=types.MethodVal||!typedIRArchiveClosureSelectionMatches(sel,edge.Site){bad="different actual checked method selection";return false}
    }else if sel!=nil{bad="different exact direct function selection";return false}
    signature,ok:=info.TypeOf(x.Fun).(*types.Signature);if !ok||signature.Variadic(){bad="different ordinary checked call signature";return false}
    row.origin=fn;row.signature=signature;checkedTypes=append(checkedTypes,signature)
    if edge.Site.Kind=="opaque_callable"{
     if edge.Boundary!="opaque_package"||edge.Site.Target!=""||depth!=0||entries[fn.Pkg().Path()]!=nil||!rows[fn.Pkg().Path()].Standard||!rows[fn.Pkg().Path()].Goroot{
      bad="different exact selected SDK source boundary";return false}
     actual,e:=l.check(fn.Pkg().Path());if e!=nil||actual!=fn.Pkg()||!actual.Complete(){bad="different actual canonical selected SDK owner";return false}
     row.stock=true
     switch fn.Pkg().Path(){
     case "slices":
      if sel!=nil||!generic||fn.Pkg().Scope().Lookup(fn.Name())!=fn{bad="different canonical generic SDK source";return false}
      switch fn.Name(){case "Sort","Compact","BinarySearch":default:bad="unproved observed SDK generic operation";return false}
      se,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{bad="different actual checked generic SDK call syntax";return false}
      inst,ok:=info.Instances[se.Sel];if !ok||inst.TypeArgs==nil||inst.TypeArgs.Len()==0||inst.TypeArgs.Len()>4{bad="different actual checked SDK type arguments";return false}
      for j:=0;j<inst.TypeArgs.Len();j++{row.args=append(row.args,inst.TypeArgs.At(j));checkedTypes=append(checkedTypes,inst.TypeArgs.At(j))}
     case "encoding/binary":
      if sel==nil||generic||sel.Indirect()||len(sel.Index())!=1{bad="different canonical endian receiver selection";return false}
      switch fn.Name(){case "PutUint16","PutUint32","PutUint64","Uint16","Uint32","Uint64":default:bad="unproved observed endian operation";return false}
      method,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{bad="different SDK method syntax";return false}
      receiver,ok:=ast.Unparen(method.X).(*ast.SelectorExpr);if !ok||info.Selections[receiver]!=nil{bad="different SDK receiver syntax";return false}
      variable,ok:=info.Uses[receiver.Sel].(*types.Var)
      if !ok||variable.Pkg()!=fn.Pkg()||fn.Pkg().Scope().Lookup(variable.Name())!=variable||(variable.Name()!="LittleEndian"&&variable.Name()!="BigEndian")||
        !types.Identical(variable.Type(),sel.Recv()){bad="different canonical selected SDK receiver";return false}
      plan.stockReceivers[variable]=true
     default:bad="unproved observed SDK source package";return false
     }
    }else{
     cut:=cutByOrigin[fn];want:="explicit_root_cut";if depth==1{want="nested_closure"}
     if cut==nil||generic||edge.Site.Target!=cut.row.ID||edge.Boundary!=want{bad="different exact checked direct source cut";return false}
     usedCuts[fn]=true
     if len(x.Args)==1{
      if lit,ok:=ast.Unparen(x.Args[0]).(*ast.FuncLit);ok{
       if plan.literal!=nil||depth!=0||sel==nil||kind!="direct_method"{bad="different sole direct callback method site";return false}
       cs:=cut.origin.Type().(*types.Signature)
       if cs.Params().Len()!=1||cs.Results().Len()!=1||!types.Identical(cs.Results().At(0).Type(),errorType){bad="different actual callback cut ABI";return false}
       cb,ok:=cs.Params().At(0).Type().(*types.Signature)
       ls,lok:=info.TypeOf(lit).(*types.Signature)
       if !ok||!lok||!types.Identical(cb,ls)||cb.Variadic()||cb.Params().Len()!=1||cb.Results().Len()!=1||!types.Identical(cb.Results().At(0).Type(),errorType){
        bad="different exact source literal callback ABI";return false}
       record,ok:=types.Unalias(cb.Params().At(0).Type()).(*types.Named)
       if !ok||record.Obj().Pkg()==nil||entries[record.Obj().Pkg().Path()]==nil||entries[record.Obj().Pkg().Path()].Status!="source_typechecked"||
         !typedIRArchiveFocusReferenceFreeRangeElement(record){bad="different checked reference-free callback value owner";return false}
       actual,e:=l.check(record.Obj().Pkg().Path());if e!=nil||actual!=record.Obj().Pkg(){bad="different checked callback value type package";return false}
       if _,ok:=record.Underlying().(*types.Struct);!ok{bad="different actual callback nominal record";return false}
       terminals,e:=typedIRArchiveCallbackCutTerminals(cut,cs,cb);if e!=nil{bad=e.Error();return false}
       plan.literal=lit;plan.callbackCut=cut;plan.callbackCall=x;plan.signature=cb;plan.param=ls.Params().At(0);plan.terminals=terminals
       loop=forRangeAncestor(lit)
      }
     }
    }
   default:bad="unproved dynamic or arbitrary source call";return false
   }
   plan.calls[x]=row
  }
  return true
 })
 if bad!=""{return fail(bad)}
 if len(matched)!=len(sites)||len(usedCuts)!=len(cutByOrigin)||plan.literal==nil||plan.callbackCut==nil||len(plan.captures)!=2||loop==nil{return fail("complete finite direct cut and ordinary loop callback source roster")}
 local,outer:=0,0;for _,v:=range plan.captures{if plan.captureLoopLocal[v]{local++}else{outer++}}
 if local!=1||outer!=1{return fail("distinct per-iteration and outer captured local descriptors")}
 for v:=range globals{if !plan.stockReceivers[v]{return fail("unregistered checked global variable")}}
 ast.Inspect(plan.literal.Body,func(n ast.Node)bool{
  id,ok:=n.(*ast.Ident);if !ok{return true}
  v,ok:=info.Uses[id].(*types.Var)
  if ok&&!v.IsField()&&v!=plan.param&&!slices.Contains(plan.captures,v){
   if d:=localDefs[v];d==nil||d.Pos()<plan.literal.Pos(){bad="unregistered lexical callback capture";return false}
  };return bad==""
 })
 if bad!=""{return fail(bad)}
 if e:=typedIRArchiveRootCutTypeExtent(checkedTypes);e!=nil{return fail(e.Error())}
 return plan,nil
}

func(s *typedIRArchiveFocusRootCallbackBroadPlan)matchesRoot(root *typedIRArchiveFocusDecl)bool{
 return s!=nil&&s.root==root&&s.callbackCut!=nil&&s.callbackCall!=nil&&s.literal!=nil&&s.signature!=nil&&len(s.captures)==2&&len(s.captureAppends)==2&&s.terminals>0
}
func(s *typedIRArchiveFocusRootCallbackBroadPlan)matchesGraph(q *typedIRInstanceGraph,root *typedIRArchiveFocusDecl)bool{
 if !s.matchesRoot(root)||q==nil||len(q.decls)!=1||len(q.initOwners)!=0||len(q.closures)!=1||
  len(q.instances)<2||len(q.instances)>129||q.expanded!=len(q.instances){return false}
 id,ok:=q.concreteOrigin(root.origin,nil);if !ok{return false}
 origin:=q.Instance(id);if origin==nil||origin.External||origin.Decl!=root.decl||origin.Package!=root.owner||origin.InitOwner||origin.Manual!=nil{return false}
 declared,ok:=q.decls[root.origin];if !ok||declared.decl!=root.decl||declared.p!=root.owner{return false}
 seen:=map[IRInstanceID]bool{id:true}
 for call,row:=range s.calls{
  if row.origin==nil{continue}
  ref,ok:=q.Resolve(id,call.Fun)
  if !ok||ref.Origin!=row.origin||ref.Instance==0||ref.DynamicInterface||ref.Signature==nil||
    !types.Identical(ref.Signature,row.signature){return false}
  inst:=q.Instance(ref.Instance)
  if inst==nil||inst.Origin!=row.origin||!inst.External||inst.Decl!=nil||inst.InitOwner||inst.Manual!=nil||inst.LocalResource!=nil||
    !typedIRSameArgs(inst.Args,row.args){return false}
  if row.selection==nil{if ref.Kind!=typedIRDirectFunction||ref.Selection!=nil{return false}
  }else if ref.Kind!=typedIRBoundMethod||ref.Selection!=row.selection{return false}
  seen[ref.Instance]=true
 }
 if len(seen)!=len(q.instances){return false}
 lit,ok:=q.Resolve(id,s.literal);if !ok||lit.Kind!=typedIRClosureValue||lit.Closure==0{return false}
 cl:=q.Closure(lit.Closure)
 if cl==nil||cl.Literal!=s.literal||cl.Parent!=0||cl.Range!=nil||cl.Instance!=id||cl.Package!=root.owner||
  !types.Identical(cl.Signature,s.signature)||len(cl.Captures)!=2{return false}
 captured:=map[*types.Var]bool{}
 for _,c:=range cl.Captures{
  if !slices.Contains(s.captures,c.Var)||captured[c.Var]||!c.SharedCell||c.Owner!=root.decl||!q.CapturedCell(id,c.Var){return false}
  captured[c.Var]=true
 }
 return true
}
func(s *typedIRArchiveFocusRootCallbackBroadPlan)verifiedIR(p *IRProgram,b *typedIRInstanceBindings,result typedIRBodyDiagnosticResult,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootObservationIRReport,error){
 fail:=func(reason string)(*typedIRArchiveRootObservationIRReport,error){return nil,fmt.Errorf("focused broad callback physical IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||!s.matchesGraph(b.Graph,s.root)||result.bindings!=b||result.stage!="local_ir_checked"||
  len(result.frames)!=2||len(p.Functions)!=2||p.Entry!=0||len(p.InitPackages)!=0||len(p.Types)>4097||len(p.Symbols)>8193||budget==nil{
  return fail("exact bounded verified private root/closure graph")}
 root,child:=result.frames[0],result.frames[1]
 if root!=p.Functions[0]||child!=p.Functions[1]||result.function!=root||root.Decl!=s.root.decl||root.Body!=s.root.decl.Body||root.Closure!=0||
  child.Decl!=nil||child.Body!=s.literal.Body||child.Instance!=root.Instance||child.Closure==0||len(root.CapturedCells)!=2||len(child.Captures)!=2||len(child.Params)!=1{return fail("different actual root and lexical closure frames")}
 cl:=b.Graph.Closure(child.Closure)
 if cl==nil||cl.Literal!=s.literal||len(cl.Captures)!=2||p.Symbols[child.Params[0]].Object!=s.param{return fail("different actual checked closure body ABI")}
 callback,ok:=b.Graph.Resolve(root.Instance,s.callbackCall.Fun)
 if !ok||callback.Origin!=s.callbackCut.origin||callback.Instance==0{return fail("different explicit caller-owned callback cut graph")}
 out:=&typedIRArchiveRootCallbackBroadReceipt{Cut:s.callbackCut.row,CallbackInstance:callback.Instance,CallbackClosure:child.Closure,SourceTerminals:s.terminals,
  Frames:[]typedIRArchiveRootCallbackBroadFrame{},Sites:[]typedIRArchiveRootCallbackBroadSite{},Captures:[]typedIRArchiveRootCallbackBroadCapture{}}
 type pt struct{block IRBlockID;index int;op IRInstr}
 bySpan:=map[IRSpan]typedIRArchiveRootCallbackBroadCall{}
 for call,row:=range s.calls{span:=p.SpanNode(call);if span.File==0||span.File!=root.File||bySpan[span].node!=nil{return fail("different unique checked source call span")};bySpan[span]=row}
 seen:=map[*ast.CallExpr]bool{}
 parents:=parentNodes(s.root.decl.Body)
 var ctor,outerMethod,outerCall pt
 for _,f:=range result.frames{
  if typedIRFocusedLocalExtent(f)!=nil||f.InitOwner||f.ManualAdapter!=0||p.Function(f.Symbol)!=f{return fail("different private frame extent")}
  frameRow:=typedIRArchiveRootCallbackBroadFrame{Symbol:f.Symbol,Closure:f.Closure,Entry:f.Entry,Blocks:len(f.Blocks)-1,
   Values:len(f.Values)-1,Places:len(f.Places)-1,Operations:map[string]int{}}
  points:=map[IRValueID]pt{};sourcePoints:=map[IRValueID]typedIRArchiveRootCutProducer{};usedMethod:=map[IRValueID]bool{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,id:=range op.Results{
    if _,dup:=points[id];dup{return fail("duplicate actual frame value producer")};points[id]=pt{block.ID,i,op};sourcePoints[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}
  }}}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
   frameRow.Instructions++;name:=typedIRArchiveLocalOpName(op.Op)
   switch op.Op{case IRMakeClosure:name="make_closure";case IRMethodRef:name="method_ref";case IRAppend:name="append";case IRMake:name="make";case IRCopy:name="copy";case IRComposite:name="composite";case IRAddress:name="address";case IRTuple:name="tuple";case IRExtract:name="extract"}
   frameRow.Operations[name]++
   if op.Op==IRFuncRef||op.Op==IRCallInterface||op.Op==IRDefer{return fail("unregistered physical callable operation")}
   if op.Op==IRLoad{
    for _,id:=range op.Places{pl:=f.Places[id];if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&(p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].External){
      object,ok:=p.Symbols[pl.Symbol].Object.(*types.Var);if !ok||!s.stockReceivers[object]{return fail("unregistered actual physical global load")}
    }}
   }
   if op.Op==IRMakeClosure{
    if f!=root||ctor.block!=0||op.Closure!=child.Closure||op.Symbol!=child.Symbol||op.Instance!=root.Instance||op.Span!=p.SpanNode(s.literal)||
      len(op.Places)!=2||len(op.Inputs)!=0||len(op.Results)!=1{return fail("different exact physical callback formation")}
    ctor=pt{block.ID,i,op};continue
   }
   if op.Op==IRDeclare||op.Op==IRZero||op.Op==IRStore{
    if op.Symbol!=0&&(p.Symbols[op.Symbol].Global||p.Symbols[op.Symbol].External){return fail("unregistered global write")}
    for _,id:=range op.Places{pl:=f.Places[id];if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&(p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].External){return fail("unregistered global symbol store")}}
   }
   row,has:=bySpan[op.Span]
   targetInstance:=IRInstanceID(0);targetSymbol:=IRSymbolID(0);methodValue,receiverValue:=IRValueID(0),IRValueID(0)
   if op.Op!=IRCall{
    // Canonical builtins and conversions may share spans with physical
    // setup rows; match only their checked actual lowering operation.
    if !has||row.origin!=nil{continue}
    switch row.edge.Site.Kind{
    case "builtin":
     expected:=map[string]IROp{"len":IRLen,"cap":IRCap,"make":IRMake,"append":IRAppend,"copy":IRCopy}
     want,ok:=expected[row.edge.Site.Name];if !ok{return fail("unproved observed builtin lowering")}
     if op.Op!=want{
      if op.Op!=IRConst||s.root.owner.Info.Types[row.node].Value==nil{continue}
     }
    case "conversion":
     if op.Op!=IRConvert&&(op.Op!=IRConst||s.root.owner.Info.Types[row.node].Value==nil){continue}
    default:continue
    }
    if op.Op==IRConst{
     actual:=s.root.owner.Info.Types[row.node].Value
     if actual==nil||op.Constant==nil||actual.ExactString()!=op.Constant.ExactString()||len(op.Inputs)!=0{return fail("different physical folded checked operation")}
    }
   }else{
    if !has||row.origin==nil{return fail("unproved physical actual call")}
    ref,ok:=b.Graph.Resolve(f.Instance,row.node.Fun)
    if !ok||ref.Origin!=row.origin||ref.Signature==nil||len(op.Inputs)!=ref.Signature.Params().Len()||
      op.Type==0||int(op.Type)>=len(p.Types)||!types.Identical(p.Types[op.Type].Go,ref.Signature)||op.Ellipsis||op.Spread||len(op.Places)!=0{return fail("different physical checked callable signature")}
    discarded:=false;if parent,ok:=parents[row.node].(*ast.ExprStmt);ok&&ast.Unparen(parent.X)==row.node{discarded=ref.Signature.Results().Len()>0}
    if !typedIRRootObservationResultArity(ref.Signature.Results().Len(),len(op.Results),discarded){return fail("different actual call result arity")}
    symbol,e:=b.FunctionSymbol(ref.Instance);if e!=nil{return nil,e}
    if symbol==0||p.Function(symbol)!=nil||p.Symbols[symbol].Object!=row.origin{return fail("different actual unexpanded function symbol")}
    targetInstance,targetSymbol=ref.Instance,symbol
    if row.selection==nil{
     if op.Symbol!=symbol||op.Instance!=ref.Instance||op.Callee!=0{return fail("different actual direct call")}
    }else{
     method,ok:=points[op.Callee]
     if !ok||usedMethod[op.Callee]||method.block!=block.ID||method.index>=i||method.op.Op!=IRMethodRef||
       method.op.Symbol!=symbol||method.op.Instance!=ref.Instance||method.op.Span!=p.SpanNode(row.node.Fun)||len(method.op.Inputs)!=1{return fail("different actual sampled bound method")}
     methodValue=op.Callee;receiverValue=method.op.Inputs[0]
     sampled:=&typedIRPrivateCallbackOperands{p:p,f:f,info:s.root.owner.Info,block:block.ID,points:sourcePoints}
     if !sampled.receiver(row.node,row,receiverValue,method.index){return fail("different original checked bound method receiver provenance")}
     usedMethod[op.Callee]=true
     if row.node==s.callbackCall{outerMethod=method;outerCall=pt{block.ID,i,op}}
    }
    for j,id:=range op.Inputs{if id==0||int(id)>=len(f.Values)||!types.Identical(p.Types[f.Values[id].Type].Go,ref.Signature.Params().At(j).Type()){return fail("different actual checked argument physical type")}}
    for j,id:=range op.Results{if id==0||int(id)>=len(f.Values)||!types.Identical(p.Types[f.Values[id].Type].Go,ref.Signature.Results().At(j).Type()){return fail("different actual checked result physical type")}}
   }
   if seen[row.node]||(f==root)!=(row.edge.Site.ClosureDepth==0){return fail("different unique exact physical checked source call frame")}
   seen[row.node]=true
   if e:=budget.spendReceipt(len(op.Inputs)+len(op.Results),row.edge.Site.SHA256,name);e!=nil{return nil,e}
   out.Sites=append(out.Sites,typedIRArchiveRootCallbackBroadSite{Source:row.edge.Site,Frame:f.Symbol,Block:block.ID,Index:i,Op:name,Opcode:int(op.Op),TargetInstance:targetInstance,TargetSymbol:targetSymbol,MethodValue:methodValue,ReceiverValue:receiverValue,
      Instance:op.Instance,Symbol:op.Symbol,Callee:op.Callee,Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...)})
  }}
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRMethodRef&&(len(op.Results)!=1||!usedMethod[op.Results[0]]){return fail("unregistered actual bound method value")}}}
  out.Frames=append(out.Frames,frameRow)
 }
 if len(seen)!=len(s.calls)||ctor.block==0||outerMethod.block!=ctor.block||outerCall.block!=ctor.block||outerMethod.index>=ctor.index||ctor.index>=outerCall.index||
  len(outerCall.op.Inputs)!=1||outerCall.op.Inputs[0]!=ctor.op.Results[0]||outerCall.op.Callee!=outerMethod.op.Results[0]{return fail("complete exact source call and lexical callback argument roster")}
 slots:=map[*types.Var]IRSymbolID{}
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 for j,id:=range child.Captures{
  v,ok:=p.Symbols[id].Object.(*types.Var)
  if !ok||!slices.Contains(s.captures,v)||slots[v]!=0||!slices.Contains(root.CapturedCells,id)||!whole(root,ctor.op.Places[j],id)||
   cl.Captures[j].Var!=v||!cl.Captures[j].SharedCell{return fail("different exact physical captured descriptor cell")}
  slots[v]=id
 }
 // Reuse the exact checked capture append/store relation from the
 // narrower two-frame observation, not a separate callback lowerer.
 shared:=&typedIRArchiveFocusRootCallbackPlan{root:s.root,captures:s.captures,appends:s.captureAppends}
 captureSlots,appendValues,e:=shared.verifiedAppendStores(p,child,slots);if e!=nil{return fail(e.Error())}
 for j,v:=range s.captures{
  init,e:=typedIRPrivateCallbackCaptureInitialization(p,root,s.captureDefs[v],s.literal,captureSlots[j],s.captureLoopLocal[v],
   typedIRArchiveRootCutProducer{op:ctor.op,block:ctor.block,index:ctor.index})
  if e!=nil{return fail(e.Error())}
  span:=p.SpanNode(s.captureDefs[v]);display,e:=budget.typeText(v.Type());if e!=nil{return nil,e}
  if span.File!=root.File||span.Start<s.root.row.Start||span.End> s.root.row.End{return fail("different physical original captured definition")}
  out.Captures=append(out.Captures,typedIRArchiveRootCallbackBroadCapture{Symbol:captureSlots[j],Type:display,
    Source:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},LoopLocal:s.captureLoopLocal[v],DeclareBlock:init.DeclarationBlock,DeclareIndex:init.DeclarationIndex,AppendValue:appendValues[j],Initialization:&init})
 }
 return &typedIRArchiveRootObservationIRReport{Schema:"go2rust-archive-diagnostic-root-observation/v1",Root:s.root.row.ID,
  Declaration:&s.root.row,Status:"local_callback_broad_ir_observed",RootCallbackBroad:out},nil
}
