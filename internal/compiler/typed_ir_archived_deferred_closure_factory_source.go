package compiler
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "sort"
)
// Exact returned-closure factory source effect. A checked constant or
// nil input leads directly to a deferred literal; optional exact
// dormant runtime CPU-count branch or local callable substitution is
// classified from actual checker objects, not executed or installed.
type typedIROwnedArchivedDeferredClosureFactorySource struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 Global string `json:"actual_original_global"`
 Factory string `json:"actual_checked_source_factory"`
 FactorySpan,ClosureSpan IRSpan
 FactorySHA,ClosureSHA string
 ArgumentKind string `json:"checked_root_argument_kind"`
 ArgumentValue string `json:"checked_root_argument_value,omitempty"`
 ArgumentType string `json:"actual_checked_factory_formal_type"`
 ClosureType string `json:"actual_checked_deferred_closure_type"`
 GuardKind string `json:"checked_eager_guard_kind,omitempty"`
 SubstitutedCallable string `json:"checked_deferred_substituted_callable,omitempty"`
 SubstitutedCallableSpan *IRSpan `json:"actual_checked_substituted_callable_source_span,omitempty"`
 SubstitutedCallableSHA string `json:"actual_checked_substituted_callable_source_sha256,omitempty"`
 CaptureReferences int `json:"actual_parameter_use_sites_in_deferred_closure"`
 DeferredPackageReferences []string `json:"checked_deferred_package_object_references,omitempty"`
 DeferredBodyInvocationUnresolved bool `json:"deferred_body_invocation_unresolved"`
 Status string `json:"status"`
}
func typedIROwnedArchivedDeferredClosureFactorySourceFor(source *IRProgram,root typedIROwnedArchivedRetainedRoot)(*typedIROwnedArchivedDeferredClosureFactorySource,error){
 fail:=func(why string)(*typedIROwnedArchivedDeferredClosureFactorySource,error){return nil,fmt.Errorf("unproved original returned closure factory source: %s",why)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.Compiler==nil||source.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||init==nil||init.Rhs==nil||len(init.Lhs)!=1||
 root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||pkg.Info.InitOrder[root.Request.Ordinal]!=init||
 root.Request.Package!=pkg.Type.Path(){return fail("actual checked original source root")}
 global:=init.Lhs[0]
 if global==nil||global.Name()=="_"||global.Pkg()!=pkg.Type||global.Parent()!=pkg.Type.Scope()||typedIRArchiveDiagnosticGlobalID(global)==""{return fail("actual original global destination")}
 info:=pkg.Info
 obj:=func(e ast.Expr)types.Object{id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil};return info.Uses[id]}
 nilUse:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&id.Name=="nil"&&info.Uses[id]==types.Universe.Lookup("nil")}
 call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
 if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail("actual single-argument direct factory")}
 fn,ok:=obj(call.Fun).(*types.Func);if !ok||fn==nil||fn.Pkg()!=pkg.Type{return fail("same-package checked direct factory object")}
 sig,ok:=fn.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
 typedIRParamLen(sig.TypeParams())!=0||!types.Identical(sig.Results().At(0).Type(),global.Type())||!types.Identical(info.TypeOf(call),global.Type()){return fail("actual one-parameter source function result carrier")}
 result,ok:=types.Unalias(global.Type()).Underlying().(*types.Signature);if !ok{return fail("actual deferred callable result type")}
 var decl *ast.FuncDecl
 for _,f:=range source.Files[1:]{if f.AST==nil{continue};for _,raw:=range f.AST.Decls{
  d,ok:=raw.(*ast.FuncDecl);if !ok||info.Defs[d.Name]!=fn{continue};if decl!=nil{return fail("unique actual checked source declaration")};decl=d
 }}
 if decl==nil||decl.Body==nil||len(decl.Body.List)<1||len(decl.Body.List)>2{return fail("exact one return or guarded parameter substitution factory body")}
 param:=sig.Params().At(0);arg:=call.Args[0]
 out:=&typedIROwnedArchivedDeferredClosureFactorySource{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(global),Factory:fn.FullName(),
 ArgumentType:types.TypeString(param.Type(),func(p *types.Package)string{return p.Path()}),
 DeferredBodyInvocationUnresolved:true,Status:"checked_actual_returned_closure_factory_eager_source_effect_only_no_ownership"}
 var value constant.Value
 if nilUse(arg){
  if _,ok:=types.Unalias(param.Type()).Underlying().(*types.Signature);!ok{return fail("actual nil callable formal")}
  out.ArgumentKind="universe_nil_callable"
 }else{
  value=info.Types[arg].Value
  if value==nil||value.Kind()!=constant.Int&&value.Kind()!=constant.Bool||!types.AssignableTo(info.TypeOf(arg),param.Type()){return fail("checked scalar constant source argument")}
  out.ArgumentKind="checked_scalar_constant";out.ArgumentValue=value.ExactString()
 }
 if len(decl.Body.List)==2{
  guard,ok:=decl.Body.List[0].(*ast.IfStmt)
  if !ok||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1{return fail("exact one parameter-only guard")}
  cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
  if !ok||obj(cond.X)!=param{return fail("guard exact actual parameter object")}
  assignment,ok:=guard.Body.List[0].(*ast.AssignStmt)
  if !ok||assignment.Tok!=token.ASSIGN||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1||obj(assignment.Lhs[0])!=param{return fail("guard exact same parameter assignment")}
  if cond.Op==token.LEQ&&value!=nil&&value.Kind()==constant.Int{
   zero:=info.Types[cond.Y].Value;if zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0||constant.Sign(value)<=0{return fail("actual dormant nonpositive argument guard")}
   // The exact dormant source call is still pinned, never executed
   // or granted as a general runtime provider.
   dormant,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.CallExpr);if !ok||len(dormant.Args)!=1||dormant.Ellipsis.IsValid(){return fail("actual dormant one-arg runtime call")}
   sel,ok:=ast.Unparen(dormant.Fun).(*ast.SelectorExpr);if !ok{return fail("actual dormant source selector identity")}
   selected,ok:=info.Uses[sel.Sel].(*types.Func)
   if !ok||selected.Pkg()==nil||selected.Pkg().Path()!="runtime"||selected.Name()!="GOMAXPROCS"||!source.StockPaths["runtime"]||
    selected.Pkg().Scope().Lookup(selected.Name())!=selected{return fail("exact canonical dormant runtime function")}
   ps,ok:=selected.Type().(*types.Signature);if !ok||ps.Recv()!=nil||ps.Params().Len()!=1||ps.Results().Len()!=1||
    !types.Identical(ps.Params().At(0).Type(),types.Typ[types.Int])||!types.Identical(ps.Results().At(0).Type(),param.Type()){return fail("canonical dormant runtime callable ABI")}
   z:=info.Types[dormant.Args[0]].Value;if z==nil||z.Kind()!=constant.Int||constant.Sign(z)!=0{return fail("actual dormant runtime argument zero")}
   out.GuardKind="checked_false_dormant_runtime_cpu_count_branch_no_invocation"
  }else if cond.Op==token.EQL&&nilUse(arg)&&nilUse(cond.Y){
   fn,ok:=obj(assignment.Rhs[0]).(*types.Func);if !ok||fn==nil||fn.Pkg()!=pkg.Type||!types.AssignableTo(fn.Type(),param.Type()){return fail("actual direct same-package callable substitution value")}
   ms,ok:=fn.Type().(*types.Signature);if !ok||ms.Recv()!=nil||typedIRParamLen(ms.TypeParams())!=0{return fail("actual receiverless substituted callable value")}
   // Bind the exact original deferred callable object to its own
   // physical source declaration; do not execute that declaration.
   var target *ast.FuncDecl
   for _,f:=range source.Files[1:]{if f.AST==nil{continue};for _,raw:=range f.AST.Decls{
    d,ok:=raw.(*ast.FuncDecl);if !ok||info.Defs[d.Name]!=fn{continue};if target!=nil{return fail("unique actual deferred callable source")};target=d
   }}
   if target==nil||target.Body==nil{return fail("actual deferred callable source body")}
   ts:=source.SpanNode(target);if ts.File==0||int(ts.File)>=len(source.Files)||ts.Start<0||ts.End<=ts.Start||ts.End>len(source.Files[ts.File].Source){return fail("actual deferred callable physical source")}
   out.SubstitutedCallableSpan=&ts;out.SubstitutedCallableSHA=typedIRManualDigest(source.Files[ts.File].Source[ts.Start:ts.End])
   out.GuardKind="checked_true_exact_callable_value_substitution_no_invocation";out.SubstitutedCallable=fn.FullName()
  }else{return fail("actual checked guard form")}
 }
 ret,ok:=decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("sole returned deferred closure")}
 closure,ok:=ast.Unparen(ret.Results[0]).(*ast.FuncLit)
 if !ok||closure.Body==nil||!types.Identical(info.TypeOf(closure),result)||!types.AssignableTo(info.TypeOf(closure),global.Type()){return fail("exact returned source closure signature")}
 out.ClosureType=types.TypeString(info.TypeOf(closure),func(p *types.Package)string{return p.Path()})
 foreignLocal:=false;deferredPackage:=map[string]bool{}
 ast.Inspect(closure.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok{
  switch v:=info.Uses[id].(type){
  case *types.Var:
   if v==param{out.CaptureReferences++;break}
   if v.IsField(){break} // selected field is not a free local capture
   if v.Pkg()!=nil&&v.Parent()==v.Pkg().Scope(){
    stable:=typedIRArchiveDiagnosticGlobalID(v);if stable==""{foreignLocal=true}else{deferredPackage[stable]=true}
   }else if v.Pos()<closure.Pos()||v.Pos()>=closure.End(){foreignLocal=true}
  case *types.Func:
   if v.Pkg()!=nil{deferredPackage[v.FullName()]=true}
  }
 };return true})
 if foreignLocal||out.CaptureReferences==0{return fail("exact actual captured formal and no other eager local storage")}
 for id:=range deferredPackage{out.DeferredPackageReferences=append(out.DeferredPackageReferences,id)};sort.Strings(out.DeferredPackageReferences)
 pin:=func(n ast.Node)(IRSpan,string,bool){sp:=source.SpanNode(n);if sp.File==0||int(sp.File)>=len(source.Files)||sp.Start<0||sp.End<=sp.Start||sp.End>len(source.Files[sp.File].Source){return IRSpan{},"",false};return sp,typedIRManualDigest(source.Files[sp.File].Source[sp.Start:sp.End]),true}
 var good bool
 out.FactorySpan,out.FactorySHA,good=pin(decl);if !good{return fail("actual physical factory source")}
 out.ClosureSpan,out.ClosureSHA,good=pin(closure);if !good||out.ClosureSpan.File!=out.FactorySpan.File||out.ClosureSpan.Start<out.FactorySpan.Start||out.ClosureSpan.End>out.FactorySpan.End{return fail("actual exact deferred source closure extent")}
 sp,sha,good:=pin(init.Rhs);if !good||sp.File==0||source.Files[sp.File].Path!=root.Request.GoFile||
 typedIRManualDigest(source.Files[sp.File].Source)!=root.Request.GoSHA256||sha!=root.Request.RootSHA256{return fail("exact actual original factory invocation physical source")}
 return out,nil
}
