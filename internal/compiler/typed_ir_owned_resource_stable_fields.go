package compiler

// The preview runtime owns closed state and an immutable captured
// parent, while user hand code owns unrelated resource data. The
// earlier layout fence intentionally excludes hand body internals;
// this independent checked-source theorem prevents that exemption
// from hiding changes to bridge-owned lifecycle identity.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

func typedIROwnedLifecycleStableFields(p *IRProgram,owner,child *types.Named,
 contracts []*typedIROwnedLifecycleContract,parent *types.Var,
 ownerClose,childClose *typedIROwnedLifecycleGuard)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved stable bridge-owned resource lifecycle fields: %s",reason)}
 if p==nil||owner==nil||ownerClose==nil||ownerClose.Contract==nil||ownerClose.Contract.Owner!=owner||
  ownerClose.Closed==nil||child==owner{return fail("actual owner/retirement identity")}
 if (child==nil)!=(childClose==nil)||(child==nil)!=(parent==nil){return fail("actual optional derived parent identity")}
 if child!=nil&&(childClose.Contract==nil||childClose.Contract.Owner!=child||childClose.Closed==nil){return fail("actual child retirement identity")}
 protected:=map[*types.Var]bool{ownerClose.Closed:true}
 closed:=map[*types.Named]*types.Var{owner:ownerClose.Closed}
 if child!=nil{protected[parent]=true;protected[childClose.Closed]=true;closed[child]=childClose.Closed}
 selected:=map[*types.Func]*typedIROwnedLifecycleContract{}
 for _,c:=range contracts{
  if c==nil||c.Origin==nil||c.Declaration.decl==nil||(c.Owner!=owner&&c.Owner!=child)||selected[c.Origin]!=nil{return fail("actual checked contract roster")}
  selected[c.Origin]=c
 }
 if selected[ownerClose.Contract.Origin]!=ownerClose.Contract||childClose!=nil&&selected[childClose.Contract.Origin]!=childClose.Contract{
  return fail("actual checked retirement roster")
 }
 isNominal:=func(t types.Type)bool{return t!=nil&&(types.Identical(t,owner)||child!=nil&&types.Identical(t,child))}
 isPointer:=func(t types.Type)bool{return t!=nil&&(types.Identical(t,types.NewPointer(owner))||child!=nil&&types.Identical(t,types.NewPointer(child)))}
 contains:=func(t types.Type)bool{
  seen:=map[types.Type]bool{}
  var visit func(types.Type)bool
  visit=func(t types.Type)bool{
   if t==nil{return false}
   if isNominal(t)||isPointer(t){return true}
   switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
   t=types.Unalias(t);if seen[t]{return false};seen[t]=true
   switch x:=t.(type){
   case *types.Named:return visit(x.Underlying())
   case *types.Pointer:return visit(x.Elem())
   case *types.Slice:return visit(x.Elem())
   case *types.Array:return visit(x.Elem())
   case *types.Map:return visit(x.Key())||visit(x.Elem())
   case *types.Chan:return visit(x.Elem())
   case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
   case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
   }
   return false
  }
  return visit(t)
 }
 for _,c:=range contracts{
  pkg,_,decl,err:=typedIROwnedLifecycleSource(p,c.Origin)
  if err!=nil{return err}
  if pkg==nil||pkg.Info==nil||decl!=c.Declaration.decl||decl.Body==nil{return fail("actual original body")}
  info:=pkg.Info
  sig,ok:=c.Origin.Type().(*types.Signature);if !ok{return fail("actual checked signature")}
  recv:=sig.Recv()
  parents:=typedIRManualLocalReadonlyParents(decl.Body)
  climb:=func(node ast.Node)ast.Node{
   for {q,ok:=parents[node].(*ast.ParenExpr);if !ok||q.X!=node{return node};node=q}
  }
  directCall:=func(expr ast.Expr,selection *types.Selection)bool{
   if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return false}
   fn,ok:=selection.Obj().(*types.Func);if !ok{return false}
   target:=selected[fn.Origin()]
   if target==nil||target.Origin!=fn||target.Mode=="retire_idempotent"||target.Mode=="construct_owned"{return false}
   node:=climb(expr);call,ok:=parents[node].(*ast.CallExpr)
   return ok&&call.Fun==node
  }
  var constructed *types.Named
  switch c.Mode{case "construct_owned":constructed=owner;case "derive_owned_interface":constructed=child}
  returnedLiteral:=func(lit *ast.CompositeLit)bool{
   if lit==nil||constructed==nil||!types.Identical(info.TypeOf(lit),constructed){return false}
   node:=climb(lit);addr,ok:=parents[node].(*ast.UnaryExpr)
   if !ok||addr.Op!=token.AND||addr.X!=node||!types.Identical(info.TypeOf(addr),types.NewPointer(constructed)){return false}
   out:=climb(addr);ret,ok:=parents[out].(*ast.ReturnStmt)
   if !ok||len(ret.Results)!=2||ret.Results[0]!=out{return false}
   for _,elt:=range lit.Elts{
    kv,ok:=elt.(*ast.KeyValueExpr);if !ok{return false}
    id,ok:=kv.Key.(*ast.Ident);if !ok{return false}
    field,ok:=info.Uses[id].(*types.Var);if !ok||!field.IsField(){return false}
    if field==closed[constructed]&&!typedIROwnedLifecycleBoolZero(info,kv.Value){return false}
   }
   return true
  }
  receiverUse:=func(e ast.Expr,allowCapture bool)bool{
   node:=climb(e)
   switch x:=parents[node].(type){
   case *ast.BinaryExpr:
    return (x.Op==token.EQL||x.Op==token.NEQ)&&
     (x.X==node&&typedIROwnedLifecycleNil(info,x.Y)||x.Y==node&&typedIROwnedLifecycleNil(info,x.X))
   case *ast.SelectorExpr:
    if x.X!=node{return false}
    sel:=info.Selections[x];if sel==nil{return false}
    if sel.Kind()==types.FieldVal{return len(sel.Index())==1}
    return directCall(x,sel)
   case *ast.KeyValueExpr:
    if !allowCapture||constructed!=child||child==nil||x.Value!=node{return false}
    id,ok:=x.Key.(*ast.Ident);if !ok||info.Uses[id]!=parent{return false}
    lit,ok:=parents[x].(*ast.CompositeLit)
    return ok&&returnedLiteral(lit)
   }
   return false
  }
  var retireAssignment *ast.AssignStmt
  if c==ownerClose.Contract||childClose!=nil&&c==childClose.Contract{
   if len(decl.Body.List)!=3{return fail("exact existing retire statement")}
   retireAssignment,_=decl.Body.List[1].(*ast.AssignStmt)
   if retireAssignment==nil{return fail("exact existing retire assignment")}
  }
  var problem ast.Node
  ast.Inspect(decl.Body,func(node ast.Node)bool{
   if node==nil||problem!=nil{return false}
   switch n:=node.(type){
   case *ast.GoStmt,*ast.DeferStmt:
    problem=node;return false
   case *ast.CallExpr:
    // Closed preview domain: conversions, original checked builtins,
    // and direct selected non-retire method calls only. Unknown calls
    // could change bridge-owned private fields through a hidden alias.
    if tv,ok:=info.Types[n.Fun];ok&&tv.IsType(){break}
    switch f:=ast.Unparen(n.Fun).(type){
    case *ast.Ident:
     builtin,ok:=info.Uses[f].(*types.Builtin)
     if !ok||builtin.Pkg()!=nil{problem=node;return false}
    case *ast.SelectorExpr:
     if !directCall(f,info.Selections[f]){problem=node;return false}
    default:problem=node;return false
    }
   case *ast.SelectorExpr:
    sel:=info.Selections[n]
    field,ok:=func()(*types.Var,bool){if sel==nil||sel.Kind()!=types.FieldVal{return nil,false};v,ok:=sel.Obj().(*types.Var);return v,ok}()
    if ok&&protected[field]{
     expr:=climb(n)
     switch x:=parents[expr].(type){
     case *ast.AssignStmt:
      for _,lhs:=range x.Lhs{if lhs==expr&&(x!=retireAssignment||field!=closed[c.Owner]){problem=node;return false}}
     case *ast.IncDecStmt:
      problem=node;return false
     case *ast.RangeStmt:
      if x.Tok==token.ASSIGN&&(x.Key==expr||x.Value==expr){problem=node;return false}
     case *ast.UnaryExpr:
      if x.Op==token.AND{problem=node;return false}
     }
    }
   }
   e,ok:=node.(ast.Expr);if !ok{return true}
   tv,ok:=info.Types[e];if !ok||tv.Type==nil||tv.IsType(){return true}
   if !contains(tv.Type){return true}
   if typedIROwnedLifecycleNil(info,e){return true}
   if _,ok:=e.(*ast.ParenExpr);ok{return true}
   // Checked selector/key identifiers are not independent values;
   // their owning full selector/literal is checked separately.
   if id,ok:=e.(*ast.Ident);ok{
    if sel,ok:=parents[id].(*ast.SelectorExpr);ok&&sel.Sel==id{return true}
    if key,ok:=parents[id].(*ast.KeyValueExpr);ok&&key.Key==id{
     if lit,ok:=parents[key].(*ast.CompositeLit);ok&&returnedLiteral(lit)&&info.Uses[id]==parent{return true}
    }
   }
   if isPointer(tv.Type){
    switch x:=e.(type){
    case *ast.Ident:
     if recv!=nil&&info.Uses[x]==recv&&receiverUse(x,true){return true}
    case *ast.SelectorExpr:
     sel:=info.Selections[x]
     if parent!=nil&&sel!=nil&&sel.Kind()==types.FieldVal&&sel.Obj()==parent&&
      recv!=nil&&c.Owner==child&&typedIROwnedLifecycleLocal(info,x.X,recv)&&receiverUse(x,false){return true}
    case *ast.UnaryExpr:
     lit,ok:=ast.Unparen(x.X).(*ast.CompositeLit)
     if x.Op==token.AND&&ok&&returnedLiteral(lit){return true}
    }
   }else if isNominal(tv.Type){
    if lit,ok:=e.(*ast.CompositeLit);ok&&returnedLiteral(lit){return true}
   }
   problem=node;return false
  })
  if problem!=nil{return fail("selected original body can change or escape bridge-owned state")}
 }
 return nil
}
