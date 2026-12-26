package compiler

// Actual generated source-frame layout fence for the complete entry
// observation only. The full original source registry remains checked;
// selected hand bodies and unentered private source are explicitly
// not claimed generated. Final executable scope also needs all actual
// retained startup/dynamic/closure frames and IR use/effects proof.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11EntryLayoutReport struct{
 Status string `json:"status"`
 CheckedGeneratedDeclarations []string `json:"checked_generated_declarations"`
 HandCutDeclarations []string `json:"hand_cut_unprobed_bodies"`
 OutsideSourceUnprobed bool `json:"outside_source_unprobed"`
 program *IRProgram
 graph *typedIRInstanceGraph
}
func typedIROwnedV11EntryLayoutSourceFence(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)(*typedIROwnedV11EntryLayoutReport,error){
 fail:=func(reason string)(*typedIROwnedV11EntryLayoutReport,error){return nil,fmt.Errorf("unproved actual entry-only resource layout source: %s",reason)}
 if p==nil||q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||q.manualPlan!=nil||q.expanded!=len(q.instances){return fail("actual complete common graph observation")}
 combined:=typedIROwnedArchivedCombinedSourceScope(p,q)
 if !q.archiveCutObservation.entryOnly&&!combined{return fail("actual explicit entry or separate combined source graph observation")}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 if _,_,err:=typedIROwnedProjectionNominal(p,owner);err!=nil{return nil,err}
 if _,_,err:=typedIROwnedProjectionNominal(p,child);err!=nil{return nil,err}
 selected:=map[*types.Func]bool{}
 for _,spec:=range m.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||selected[row.origin]||now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256{return fail("actual distinct selected source operation")}
  selected[row.origin]=true
 }
 var projected *typedIRArchivedProjectedMethodsPlan
 var closedSelector,delegateSelector,lowerSelector *ast.SelectorExpr
 var getClosedSelector,getDelegateSelector,getLowerSelector *ast.SelectorExpr
 var appendLookupSelector,appendPointerSelector *ast.SelectorExpr
 var pointerPlan *typedIRArchivedProjectedPointerAppendPlan
 if combined{projected=q.archiveCutObservation.combinedStartup.projected}
 if projected!=nil{
  if projected.source!=p||projected.owner!=owner||projected.child==nil||projected.SourceGuard==nil||projected.ProjectedField==nil||
   projected.promote==nil||projected.target==nil||projected.lower==nil{return fail("actual exact projected source overlay")}
  loadMethod,ok:=ast.Unparen(projected.SourceGuard.SourceGuard.Load.call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked projected atomic selector")}
  closedSelector,ok=ast.Unparen(loadMethod.X).(*ast.SelectorExpr);if !ok{return fail("actual checked projected atomic field")}
  delegateSelector,ok=ast.Unparen(projected.SourceGuard.shape.call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked projected delegation selector")}
  lowerSelector,ok=ast.Unparen(projected.ProjectedField.call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked projected lower selector")}
  selected[projected.target.origin]=true;selected[projected.lower.origin]=true
  if projected.Get!=nil{
   get:=projected.Get
   if get.SourceGuard==nil||get.SourceGuard.shape==nil||get.ChildSource==nil||get.promote==nil||get.target==nil||get.lower==nil{return fail("actual exact additional projected bytes source facts")}
   m,ok:=ast.Unparen(get.SourceGuard.SourceGuard.Load.call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked bytes atomic selector")}
   getClosedSelector,ok=ast.Unparen(m.X).(*ast.SelectorExpr);if !ok{return fail("actual checked bytes atomic field")}
   getDelegateSelector,ok=ast.Unparen(get.SourceGuard.shape.call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked bytes delegation selector")}
   getLowerSelector,ok=ast.Unparen(get.ChildSource.appendCall.Fun).(*ast.SelectorExpr);if !ok{return fail("actual checked nil-append lower selector")}
   selected[get.target.origin]=true;selected[get.lower.origin]=true
   if get.GetAppend!=nil{
    plan:=get.GetAppend
    if plan.generated!=get.lower||plan.lookup==nil||plan.pointer==nil||plan.generated.decl==nil||plan.generated.decl.Body==nil||len(plan.generated.decl.Body.List)!=8{return fail("actual exact generated GetAppend source shape")}
    body:=plan.generated.decl.Body.List
    assign,ok:=body[0].(*ast.AssignStmt);if !ok||len(assign.Rhs)!=1{return fail("actual exact lookup tuple source")}
    lookup,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr);if !ok{return fail("actual exact lookup call source")}
    appendLookupSelector,ok=ast.Unparen(lookup.Fun).(*ast.SelectorExpr);if !ok{return fail("actual exact lookup receiver selector")}
    guard,ok:=body[4].(*ast.IfStmt);if !ok||guard.Body==nil||len(guard.Body.List)!=1{return fail("actual exact pointer branch source")}
    ret,ok:=guard.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("actual exact pointer tuple return")}
    pointer,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok{return fail("actual exact pointer call source")}
    appendPointerSelector,ok=ast.Unparen(pointer.Fun).(*ast.SelectorExpr);if !ok{return fail("actual exact pointer receiver selector")}
    selected[plan.lookup.origin]=true;selected[plan.pointer.origin]=true
    if plan.PointerAppend!=nil{pointerPlan=plan.PointerAppend;if pointerPlan.source!=p||pointerPlan.getAppend!=plan||pointerPlan.SourceAuthority||pointerPlan.generated!=plan.pointer||pointerPlan.appender==nil||pointerPlan.keyAppender==nil||pointerPlan.keyReader==nil||pointerPlan.reader==nil||pointerPlan.provider==nil{return fail("actual exact selected original pointer source fields")};selected[pointerPlan.provider.origin]=true}
   }
  }
 }
 projectedHandle:=func(t types.Type)bool{return projected!=nil&&t!=nil&&types.Identical(t,types.NewPointer(projected.child))}
 isValue:=func(t types.Type)bool{return t!=nil&&(types.Identical(t,owner)||types.Identical(t,child)||projected!=nil&&types.Identical(t,projected.child))}
 isHandle:=func(t types.Type)bool{if t==nil{return false};ptr,ok:=types.Unalias(t).(*types.Pointer);return ok&&isValue(ptr.Elem())}
 fields:=map[*types.Var]bool{}
 nominals:=[]*types.Named{owner,child};if projected!=nil{nominals=append(nominals,projected.child)}
 for _,n:=range nominals{st,ok:=n.Underlying().(*types.Struct);if !ok{return fail("actual opaque checked original record")};for j:=0;j<st.NumFields();j++{fields[st.Field(j)]=true}}
 cache:=map[types.Type]bool{}
 containsLayout:=func(t types.Type)bool{
  seen:=map[types.Type]bool{}
  var visit func(types.Type)bool
  visit=func(t types.Type)bool{
   if t==nil{return false}
   switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
   t=types.Unalias(t)
   if isValue(t)||projectedHandle(t){return true}
   if isHandle(t)||seen[t]{return false};seen[t]=true
   switch x:=t.(type){
   case *types.Named:for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if visit(x.TypeArgs().At(j)){return true}};return visit(x.Underlying())
   case *types.Pointer:return visit(x.Elem())
   case *types.Array:return visit(x.Elem())
   case *types.Slice:return visit(x.Elem())
   case *types.Map:return visit(x.Key())||visit(x.Elem())
   case *types.Chan:return visit(x.Elem())
   case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
   case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
   case *types.Signature:return visit(x.Params())||visit(x.Results())
   case *types.Interface:x.Complete();for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}};for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
   case *types.TypeParam:return visit(x.Constraint())
   case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
   }
   return false
  }
  if known,ok:=cache[t];ok{return known};got:=visit(t);cache[t]=got;return got
 }
 out:=&typedIROwnedV11EntryLayoutReport{Status:"checked_entry_source_layout_only",CheckedGeneratedDeclarations:[]string{},HandCutDeclarations:[]string{},OutsideSourceUnprobed:true,program:p,graph:q}
 if combined{out.Status="checked_combined_source_layout_only"}
 seen:=map[*ast.FuncDecl]bool{}
 for _,x:=range q.Instances(){
  if x==nil||x.InitOwner&&!combined{return fail("actual selected source frame roster")}
  if cut:=q.archiveCutObservation.seen[x.ID];cut!=""{out.HandCutDeclarations=append(out.HandCutDeclarations,cut);continue}
  if x.External{continue}
  if x.Package==nil||x.Package.Info==nil||x.Package.Type==nil||len(x.Args)!=0{return fail("actual nongeneric generated source frame")}
  nodes:=[]ast.Node{}
  ids:=[]string{}
  if x.InitOwner{
   if q.Initializer(x.Package.Type)!=x.ID||q.archiveCutObservation.retainedStartup==nil{return fail("exact combined original initializer owner")}
   selectedRoots:=q.archiveCutObservation.retainedStartup
   for ordinal,root:=range x.Package.Info.InitOrder{
    keep,e:=q.archiveCutObservation.checkedProjectedInitializer(x.Package,ordinal,root);if e!=nil{return nil,e};if !keep{continue}
    if root==nil||root.Rhs==nil{return fail("exact selected original initializer RHS")}
    for _,lhs:=range root.Lhs{if lhs==nil||containsLayout(lhs.Type()){return fail("original initializer global opaque by-value layout")}}
    span:=p.SpanNode(root.Rhs);if span.File==0||int(span.File)>=len(p.Files){return fail("exact original initializer source extent")}
    row,ok:=selectedRoots.allInitializers[root];if !ok||row.pkg!=x.Package||row.initializer!=root||row.Request.Ordinal!=ordinal||row.Request.Owner==""{return fail("exact checked original startup root source owner")}
    nodes=append(nodes,root.Rhs);ids=append(ids,row.Request.Owner)
   }
   if len(nodes)==0{return fail("nonempty exact selected combined initializer source frame")}
  }else{
   if x.Decl==nil||x.Origin==nil{return fail("actual generated declaration frame")}
   if seen[x.Decl]{continue};seen[x.Decl]=true
   var file IRFileID
   for _,f:=range x.Package.Files{for _,d:=range f.Decls{if d==x.Decl{file=p.fileIDs[f];break}};if file!=0{break}}
   if file==0||int(file)>=len(p.Files){return fail("actual generated physical source frame")}
   row,e:=typedIRDiagnosticDeclarationFor(p,file,x.Decl);if e!=nil{return nil,e}
   nodes=append(nodes,x.Decl);ids=append(ids,row.ID)
  }
  info:=x.Package.Info;var violation ast.Node
  pointerFrame:=pointerPlan!=nil&&x.Origin==pointerPlan.generated.origin&&x.Decl==pointerPlan.generated.decl&&x.Signature!=nil&&x.Signature.Recv()!=nil
  pointerField:=func(expr *ast.SelectorExpr,sel *types.Selection)bool{
   if !pointerFrame||expr==nil||sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),types.NewPointer(projected.child)){return false}
   field,ok:=sel.Obj().(*types.Var);receiver,yes:=ast.Unparen(expr.X).(*ast.Ident)
   return ok&&yes&&info.Uses[receiver]==x.Signature.Recv()&&(field==pointerPlan.appender||field==pointerPlan.keyAppender||field==pointerPlan.keyReader||field==pointerPlan.reader)
  }
  pointerFieldOperands:=map[ast.Expr]bool{}
  if pointerFrame{ast.Inspect(x.Decl.Body,func(n ast.Node)bool{if expr,ok:=n.(*ast.SelectorExpr);ok&&pointerField(expr,info.Selections[expr]){pointerFieldOperands[expr.X]=true};return true});if len(pointerFieldOperands)==0{return fail("actual original direct pointer-helper interface field operands")}}
  for _,node:=range nodes{
  ast.Inspect(node,func(n ast.Node)bool{
   if n==nil||violation!=nil{return false}
   switch a:=n.(type){
   case *ast.FuncLit:
    violation=n;return false // actual closure frame needs separate proof
   case *ast.SelectorExpr:
    if sel:=info.Selections[a];sel!=nil{
     if f,ok:=sel.Obj().(*types.Var);ok&&fields[f]{
      originalField:=projected!=nil&&x.Origin==projected.promote.origin&&(a==closedSelector||a==projected.SourceGuard.shape.fieldExpr)
      bytesField:=projected!=nil&&projected.Get!=nil&&x.Origin==projected.Get.promote.origin&&(a==getClosedSelector||a==projected.Get.SourceGuard.shape.fieldExpr)
      if !pointerField(a,sel)&&(!originalField&&!bytesField||sel.Kind()!=types.FieldVal||!types.Identical(sel.Recv(),types.NewPointer(owner))||len(sel.Index())!=1){violation=n;return false}
      // The two exact projected field selectors are checked above,
      // and are fields rather than calls. Still descend into their
      // operands and apply the checked expression type census below.
     }else{
     if projectedHandle(sel.Recv()){
      hasMethod:=x.Origin==projected.promote.origin&&a==delegateSelector||x.Origin==projected.target.origin&&a==lowerSelector
      getMethod:=projected.Get!=nil&&(x.Origin==projected.Get.promote.origin&&a==getDelegateSelector||x.Origin==projected.Get.target.origin&&a==getLowerSelector)
      appendMethod:=projected.Get!=nil&&projected.Get.GetAppend!=nil&&x.Origin==projected.Get.GetAppend.generated.origin&&(a==appendLookupSelector||a==appendPointerSelector)
      if !hasMethod&&!getMethod&&!appendMethod{violation=n;return false}
     }
     direct:=isValue(sel.Recv())||isHandle(sel.Recv())
     fn,ok:=sel.Obj().(*types.Func);originReceiver:=false
     if ok{sig,_:=fn.Type().(*types.Signature);if sig!=nil&&sig.Recv()!=nil{originReceiver=isValue(sig.Recv().Type())||isHandle(sig.Recv().Type())}}
     if direct||originReceiver{if !ok||!selected[fn.Origin()]||len(sel.Index())!=1{violation=n;return false}}
     }
    }
   case *ast.CallExpr:
    if id,ok:=ast.Unparen(a.Fun).(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("new")&&isHandle(info.TypeOf(a)){violation=n;return false}
   case *ast.Ident:
    if v,ok:=info.Defs[a].(*types.Var);ok&&containsLayout(v.Type()){
     allowedReceiver:=projected!=nil&&(x.Origin==projected.target.origin||projected.Get!=nil&&(x.Origin==projected.Get.target.origin||projected.Get.GetAppend!=nil&&x.Origin==projected.Get.GetAppend.generated.origin))
     if pointerFrame{allowedReceiver=true}
     if !allowedReceiver||x.Signature==nil||v!=x.Signature.Recv()||!projectedHandle(v.Type()){violation=n;return false}
    }
    if obj:=info.Uses[a];obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="unsafe"{violation=n;return false}
   }
   if e,ok:=n.(ast.Expr);ok{if tv,known:=info.Types[e];known&&!tv.IsType()&&containsLayout(tv.Type){
    // The additional projected receiver has no independent value or
    // aggregate layout. Only the exact checked source field operand in
    // the parent and one lower receiver operand in the generated child
    // may carry that pointer in generated source.
    if !projectedHandle(tv.Type){violation=n;return false}
    hasValue:=x.Origin==projected.promote.origin&&e==projected.SourceGuard.shape.fieldExpr||x.Origin==projected.target.origin&&e==lowerSelector.X
    getValue:=projected.Get!=nil&&(x.Origin==projected.Get.promote.origin&&e==projected.Get.SourceGuard.shape.fieldExpr||x.Origin==projected.Get.target.origin&&e==getLowerSelector.X)
    appendValue:=projected.Get!=nil&&projected.Get.GetAppend!=nil&&x.Origin==projected.Get.GetAppend.generated.origin&&(e==appendLookupSelector.X||e==appendPointerSelector.X)
    if !hasValue&&!getValue&&!appendValue&&!(pointerFrame&&pointerFieldOperands[e]){violation=n;return false}
   }}
   return true
  })
  if violation!=nil{return fail(fmt.Sprintf("%s",p.Compiler.fs.PositionFor(violation.Pos(),false)))}
  }
  out.CheckedGeneratedDeclarations=append(out.CheckedGeneratedDeclarations,ids...)
 }
 if len(out.CheckedGeneratedDeclarations)==0{return fail("actual nonempty generated frame roster")}
 sort.Strings(out.CheckedGeneratedDeclarations);sort.Strings(out.HandCutDeclarations)
 return out,nil
}
