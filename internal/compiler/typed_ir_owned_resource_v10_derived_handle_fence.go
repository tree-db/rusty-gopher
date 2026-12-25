package compiler

// Explicit initial derived-owner source fence. The actual retained child
// interface is the only additional handle carrier. Complete source/IR
// transient consumer and final dynamic method proofs are separate.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

func typedIROwnedDerivedHandleFence(p *IRProgram,owner,child,target *types.Named,
 contracts []*typedIROwnedLifecycleContract,derive,generated *typedIROwnedLifecycleContract)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved checked derived owned-resource handle use: %s",reason)}
 if p==nil||owner==nil||child==nil||owner==child||target==nil||derive==nil||generated==nil||
 derive.Owner!=owner||derive.Derived!=child||derive.Mode!="derive_owned_interface"||
 generated.Owner!=child||generated.Mode!="generated_method"{return fail("actual original owner, child, interface and generated method")}
 if actual,ok:=typedIRRuntimeInterface(target);!ok||actual!=derive.Interface||
 !types.Identical(derive.Origin.Type().(*types.Signature).Results().At(0).Type(),target){return fail("actual derived result interface")}
 if err:=typedIROwnedLifecycleLayoutFence(p,owner,child,contracts);err!=nil{return err}
 parentPtr,childPtr:=types.NewPointer(owner),types.NewPointer(child)
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 // 1 = parent, 2 = original interface, 3 = concrete child.
 kind:=func(t types.Type)int{
  if same(t,parentPtr){return 1};if same(t,target){return 2};if same(t,childPtr){return 3};return 0
 }
 contains:=func(t types.Type)bool{return typedIROwnedLifecycleMentions(owner,t)||
 typedIROwnedLifecycleMentions(child,t)||typedIROwnedLifecycleMentions(target,t)}
 selected:=map[*types.Func]*typedIROwnedLifecycleContract{}
 sourceBodies:=map[*ast.FuncDecl]bool{}
 var construct *typedIROwnedLifecycleContract
 for _,c:=range contracts{
  if c==nil||c.Origin==nil||c.Owner!=owner&&c.Owner!=child||selected[c.Origin]!=nil{return fail("actual selected operation")}
  selected[c.Origin]=c;sourceBodies[c.Declaration.decl]=true
  if c.Mode=="construct_owned"{if construct!=nil||c.Owner!=owner{return fail("one actual parent constructor")};construct=c}
 }
 if construct==nil||selected[derive.Origin]!=derive||selected[generated.Origin]!=generated{return fail("complete actual operation roster")}
 interfaceMethods:=map[*types.Func]bool{}
 for j:=0;j<derive.Interface.NumMethods();j++{interfaceMethods[derive.Interface.Method(j).Origin()]=true}

 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package)
  if pkg==nil||pkg.Info==nil||file.AST==nil{return fail("actual selected source")}
  info:=pkg.Info;parents:=typedIRDiagnosticParents(file.AST)
  local:=func(e ast.Expr,k int)bool{
   id,ok:=ast.Unparen(e).(*ast.Ident);if !ok||id.Name=="_"{return false}
   v,_:=info.ObjectOf(id).(*types.Var)
   return v!=nil&&kind(v.Type())==k&&v.Pkg()==pkg.Type&&v.Parent()!=nil&&v.Parent()!=pkg.Type.Scope()
  }
  localScalar:=func(e ast.Expr,t types.Type)bool{
   id,ok:=ast.Unparen(e).(*ast.Ident);if !ok||id.Name=="_"{return false}
   v,_:=info.ObjectOf(id).(*types.Var)
   return v!=nil&&same(v.Type(),t)&&v.Pkg()==pkg.Type&&v.Parent()!=nil&&v.Parent()!=pkg.Type.Scope()
  }
  climb:=func(node ast.Node)ast.Node{
   for {par,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||par.X!=node{return node};node=par}
  }
  safeAncestry:=func(n ast.Node)bool{
   for par:=parents.parent[n];par!=nil;par=parents.parent[par]{
    switch par.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return false}
   }
   return true
  }
  directCall:=func(expr ast.Expr,fn *types.Func)bool{
   if fn==nil{return false}
   if _,ok:=fn.Type().(*types.Signature);!ok{return false}
   chosen:=selected[fn.Origin()]
   if interfaceMethods[fn.Origin()]||chosen!=nil&&chosen.Mode!="construct_owned"{
    selector,ok:=ast.Unparen(expr).(*ast.SelectorExpr);if !ok{return false}
    sel:=info.Selections[selector];if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||sel.Obj()!=fn{return false}
   }
   node:=climb(expr);call,ok:=parents.parent[node].(*ast.CallExpr)
   return ok&&call.Fun==node&&safeAncestry(call)&&(selected[fn.Origin()]!=nil||interfaceMethods[fn.Origin()])
  }
  object:=func(call *ast.CallExpr)*types.Func{
   switch f:=ast.Unparen(call.Fun).(type){
   case *ast.Ident:fn,_:=info.Uses[f].(*types.Func);return fn
   case *ast.SelectorExpr:
    if sel:=info.Selections[f];sel!=nil{
     if sel.Kind()!=types.MethodVal||len(sel.Index())!=1{return nil};fn,_:=sel.Obj().(*types.Func);return fn
    }
    qual,ok:=ast.Unparen(f.X).(*ast.Ident);if !ok{return nil}
    imp,ok:=info.Uses[qual].(*types.PkgName);if !ok{return nil}
    fn,_:=info.Uses[f.Sel].(*types.Func)
    if fn!=nil&&fn.Pkg()==imp.Imported(){return fn}
   }
   return nil
  }
  assertion:=func(a *ast.TypeAssertExpr)bool{
   if a==nil||a.Type==nil||!local(a.X,2)||!same(info.TypeOf(a.Type),childPtr)||!safeAncestry(a){return false}
   node:=climb(a);assign,ok:=parents.parent[node].(*ast.AssignStmt)
   if !ok||len(assign.Rhs)!=1||assign.Rhs[0]!=node||len(assign.Lhs)!=2{return false}
   blank,ok:=assign.Lhs[0].(*ast.Ident)
   return ok&&blank.Name=="_"&&localScalar(assign.Lhs[1],types.Typ[types.Bool])
  }
  materialize:=func(call *ast.CallExpr,k int)bool{
   fn:=object(call);if fn==nil||!safeAncestry(call){return false}
   if k==1&&fn.Origin()!=construct.Origin||k==2&&fn.Origin()!=derive.Origin{return false}
   node:=climb(call);a,ok:=parents.parent[node].(*ast.AssignStmt)
   return ok&&len(a.Rhs)==1&&a.Rhs[0]==node&&len(a.Lhs)==2&&local(a.Lhs[0],k)&&
   localScalar(a.Lhs[1],types.Universe.Lookup("error").Type())
  }
  // Check every write to an original handle slot, including assignments
  // whose unrelated concrete RHS does not itself mention either owner.
  slotKind:=func(e ast.Expr)int{
   if e==nil{return 0}
   id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return kind(info.TypeOf(e))}
   v,_:=info.ObjectOf(id).(*types.Var);if v==nil{return 0};return kind(v.Type())
  }
  aliasOrNil:=func(e ast.Expr,k int)bool{return local(e,k)||typedIROwnedLifecycleNil(info,e)}
  writes:=func(lhs,rhs []ast.Expr)bool{
   for j,l:=range lhs{
    k:=slotKind(l);if k==0{continue}
    if k==3&&j==0&&len(lhs)==2&&len(rhs)==1{
     id,ok:=ast.Unparen(l).(*ast.Ident);a,asserted:=ast.Unparen(rhs[0]).(*ast.TypeAssertExpr)
     if ok&&id.Name=="_"&&asserted&&assertion(a){continue}
    }
    if k==3||!local(l,k){return false}
    if len(rhs)==0{continue}
    if len(lhs)==len(rhs){if !aliasOrNil(rhs[j],k){return false};continue}
    if len(lhs)!=2||len(rhs)!=1||j!=0{return false}
    call,ok:=ast.Unparen(rhs[0]).(*ast.CallExpr)
    if !ok||!materialize(call,k){return false}
   }
   return true
  }
  allowedAssertionBlank:=func(id *ast.Ident)bool{
   a,ok:=parents.parent[id].(*ast.AssignStmt)
   if !ok||id.Name!="_"||len(a.Lhs)!=2||a.Lhs[0]!=id||len(a.Rhs)!=1{return false}
   x,ok:=ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr);return ok&&assertion(x)
  }
  var problem ast.Node
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if n==nil||problem!=nil{return false}
   bad:=func()bool{problem=n;return false}
   switch x:=n.(type){
   case *ast.FuncDecl:
    // Every selected hand body has independent stable-guard proof;
    // generated method is scanned by the separate exact Copy theorem.
    if sourceBodies[x]{return false}
    if fn,ok:=info.Defs[x.Name].(*types.Func);ok&&contains(fn.Type()){return bad()}
   case *ast.TypeSpec:
    if obj,ok:=info.Defs[x.Name].(*types.TypeName);ok{
     if obj==owner.Obj()||obj==child.Obj()||obj==target.Obj(){return false}
     if contains(obj.Type()){return bad()}
    }
   case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return bad()
   case *ast.AssignStmt:if !writes(x.Lhs,x.Rhs){return bad()}
   case *ast.ValueSpec:
    lhs:=make([]ast.Expr,len(x.Names));for j,id:=range x.Names{lhs[j]=id}
    if !writes(lhs,x.Values){return bad()}
   case *ast.RangeStmt:if slotKind(x.Key)!=0||slotKind(x.Value)!=0{return bad()}
   case *ast.TypeAssertExpr:
    if kind(info.TypeOf(x.X))==2{
     if !assertion(x){return bad()}
    }
   case *ast.Ident:
    if v,ok:=info.Defs[x].(*types.Var);ok&&contains(v.Type()){
     if !allowedAssertionBlank(x)&&(!local(x,kind(v.Type()))||kind(v.Type())==0||kind(v.Type())==3){return bad()}
    }
    if fn,ok:=info.Uses[x].(*types.Func);ok&&(selected[fn.Origin()]!=nil||interfaceMethods[fn.Origin()]){
     ref:=ast.Expr(x)
     if sel,ok:=parents.parent[x].(*ast.SelectorExpr);ok&&sel.Sel==x{ref=sel}
     if !directCall(ref,fn){return bad()}
    }
   }
   e,ok:=n.(ast.Expr);if !ok{return true}
   tv,ok:=info.Types[e];if !ok||tv.IsType()||tv.Type==nil{return true}
   if tuple,ok:=types.Unalias(tv.Type).(*types.Tuple);ok&&contains(tuple){
    switch inner:=ast.Unparen(e).(type){
    case *ast.CallExpr:
     if tuple.Len()!=2||kind(tuple.At(0).Type())==0||kind(tuple.At(0).Type())==3||
     !same(tuple.At(1).Type(),types.Universe.Lookup("error").Type())||!materialize(inner,kind(tuple.At(0).Type())){return bad()}
     return true
    case *ast.TypeAssertExpr:if assertion(inner){return true}
    }
    return bad()
   }
   k:=kind(tv.Type)
   if k!=0{
    if _,ok:=e.(*ast.ParenExpr);ok{return true}
    if a,ok:=e.(*ast.TypeAssertExpr);ok&&k==3&&assertion(a){return true}
    if id,ok:=e.(*ast.Ident);ok&&k==3&&allowedAssertionBlank(id){return true}
    if !local(e,k)||k==3{return bad()}
    node:=climb(e)
    switch par:=parents.parent[node].(type){
    case *ast.AssignStmt:
     for j,rhs:=range par.Rhs{if rhs==node&&len(par.Rhs)==len(par.Lhs)&&local(par.Lhs[j],k){return true}}
     for _,lhs:=range par.Lhs{if lhs==node{return true}}
    case *ast.ValueSpec:
     for j,v:=range par.Values{if v==node&&len(par.Values)==len(par.Names)&&local(par.Names[j],k){return true}}
    case *ast.BinaryExpr:
     if par.Op==token.EQL||par.Op==token.NEQ{
      other:=par.X;if other==node{other=par.Y}
      if typedIROwnedLifecycleNil(info,other)||local(other,k){return true}
     }
    case *ast.SelectorExpr:
     if par.X==node{
      sel:=info.Selections[par]
      if sel!=nil&&sel.Kind()==types.MethodVal&&len(sel.Index())==1{
       fn,ok:=sel.Obj().(*types.Func)
       if ok&&directCall(par,fn)&&((k==1&&selected[fn.Origin()]!=nil&&selected[fn.Origin()].Owner==owner)||(k==2&&interfaceMethods[fn.Origin()])){return true}
      }
     }
    case *ast.TypeAssertExpr:if k==2&&par.X==node&&assertion(par){return true}
    }
    return bad()
   }
   if _,ok:=types.Unalias(tv.Type).(*types.Signature);!ok&&contains(tv.Type){return bad()}
   return true
  })
  if problem!=nil{return fail(p.Compiler.fs.PositionFor(problem.Pos(),false).String())}
 }
 return nil
}
