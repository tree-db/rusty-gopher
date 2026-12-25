package compiler

// Source-only theorem/observation for an original constructor's local
// fresh allocation and ordinary return values. It proves no ownership
// of fields, error identity, effect equivalence, callback retention,
// host operation or runtime admission. In particular a selected bound
// method value escaping into an original sink is reported, not granted.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedFreshLocalRegion struct{
 Source IRSpan `json:"source"`
 SHA256 string `json:"sha256"`
}
type typedIROwnedFreshLocalReturn struct{
 Kind string `json:"kind"`
 Region typedIROwnedFreshLocalRegion `json:"region"`
 Cleanup *typedIROwnedFreshLocalRegion `json:"cleanup_declaration,omitempty"`
}
type typedIROwnedFreshLocalUnresolvedUse struct{
 Kind string `json:"kind"`
 Region typedIROwnedFreshLocalRegion `json:"region"`
 Callback string `json:"callback_declaration,omitempty"`
 Sink string `json:"sink_declaration,omitempty"`
 CallbackSource *typedIRDiagnosticDeclaration `json:"callback_source,omitempty"`
 SinkSource *typedIRDiagnosticDeclaration `json:"sink_source,omitempty"`
 SinkCall *typedIROwnedFreshLocalRegion `json:"sink_call,omitempty"`
}
type typedIROwnedFreshLocalProof struct{
 Declaration typedIRDiagnosticDeclaration `json:"declaration"`
 Owner string `json:"owner"`
 Allocation typedIROwnedFreshLocalRegion `json:"allocation"`
 Variable string `json:"local_variable"`
 Returns []typedIROwnedFreshLocalReturn `json:"returns"`
 Unresolved []typedIROwnedFreshLocalUnresolvedUse `json:"unresolved"`
 // True means every nonnil returned owner is the same fresh local
 // allocation and no other owner reference is admitted. It does not
 // assert that the error is nonnil exactly when the owner is nil.
 FreshOuterReturnOnly bool `json:"fresh_outer_return_only"`
}

func typedIROwnedFreshLocalConstructorSource(p *IRProgram,owner *types.Named,origin *types.Func)(*typedIROwnedFreshLocalProof,error){
 fail:=func(reason string)(*typedIROwnedFreshLocalProof,error){return nil,fmt.Errorf("unproved original local fresh resource return: %s",reason)}
 ownerID,ok:=typedIROwnedLifecycleNominal(owner)
 if !ok||p==nil||origin==nil||origin.Pkg()!=owner.Obj().Pkg()||origin.Origin()!=origin||
 origin.Parent()!=origin.Pkg().Scope()||origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail("actual canonical source owner")}
 if _,ok:=owner.Underlying().(*types.Struct);!ok{return fail("actual original nominal record")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 ptr:=types.NewPointer(owner);errorType:=types.Universe.Lookup("error").Type()
 resultShape:=func(sig *types.Signature)bool{
  return sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
   sig.Results().Len()==2&&types.Identical(sig.Results().At(0).Type(),ptr)&&types.Identical(sig.Results().At(1).Type(),errorType)
 }
 sig,_:=origin.Type().(*types.Signature)
 if !resultShape(sig)||row.origin!=origin||row.Role!="function"||row.Generic||row.BodySHA256==""{return fail("actual checked constructor signature/body")}
 unnamed:=func(t *ast.FuncType)bool{
  if t==nil||t.Results==nil{return false}
  for _,r:=range t.Results.List{if len(r.Names)!=0{return false}}
  return true
 }
 if !unnamed(decl.Type){return fail("explicit unnamed result slots")}
 info:=pkg.Info;parents:=typedIRDiagnosticParents(p.Files[file].AST)
 region:=func(n ast.Node)(typedIROwnedFreshLocalRegion,error){
  if n==nil{return typedIROwnedFreshLocalRegion{},fmt.Errorf("missing original fresh local source region")}
  span:=p.Span(file,n);sha,err:=typedIRManualMaintenanceRegionSHA(p,file,n)
  return typedIROwnedFreshLocalRegion{span,sha},err
 }
 climb:=func(n ast.Node)ast.Node{
  for{par,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||par.X!=n{return n};n=par}
 }
 canonicalNil:=func(e ast.Expr)bool{return typedIROwnedLifecycleNil(info,e)}
 // Exactly one source top-level short declaration of the original
 // owner pointer, initialized by a checked direct fresh literal.
 var variable *types.Var
 var allocation *ast.AssignStmt
 closures:=map[*types.Var]*ast.FuncLit{}
 for _,stmt:=range decl.Body.List{
  a,ok:=stmt.(*ast.AssignStmt)
  if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
  id,ok:=a.Lhs[0].(*ast.Ident);if !ok||id.Name=="_"{continue}
  v,_:=info.Defs[id].(*types.Var);if v==nil||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope(){continue}
  if lit,ok:=ast.Unparen(a.Rhs[0]).(*ast.FuncLit);ok{closures[v]=lit}
  if !types.Identical(v.Type(),ptr){continue}
  addr,ok:=ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr);if !ok||addr.Op!=token.AND||!types.Identical(info.TypeOf(addr),ptr){continue}
  lit,ok:=ast.Unparen(addr.X).(*ast.CompositeLit);if !ok||!types.Identical(info.TypeOf(lit),owner){continue}
  if allocation!=nil{return fail("multiple original local owner allocations")}
  variable,allocation=v,a
 }
 if variable==nil||allocation==nil{return fail("missing direct original local owner allocation")}
 allocated,err:=region(allocation);if err!=nil{return nil,err}
 proof:=&typedIROwnedFreshLocalProof{Declaration:row,Owner:ownerID,Allocation:allocated,Variable:variable.Name(),
 Returns:[]typedIROwnedFreshLocalReturn{},Unresolved:[]typedIROwnedFreshLocalUnresolvedUse{}}
 // A closure with an exact nil first result can account for an
 // original return cleanup(error) without inventing a returned owner.
 // This says nothing about closure effects, errors, order or cleanup.
 nilCleanup:=func(v *types.Var,lit *ast.FuncLit)bool{
  if lit==nil||!unnamed(lit.Type){return false}
  sig,_:=info.TypeOf(lit).(*types.Signature);if !resultShape(sig){return false}
  good,returns:=true,0
  ast.Inspect(lit.Body,func(n ast.Node)bool{
   if n==nil||!good{return false}
   if _,ok:=n.(*ast.FuncLit);ok{return false}
   if r,ok:=n.(*ast.ReturnStmt);ok{
    if len(r.Results)!=2||!canonicalNil(r.Results[0])||canonicalNil(r.Results[1]){good=false;return false}
    returns++;return false
   }
   return true
  })
  if !good||returns==0{return false}
  // No assignment, alias, closure capture or ordinary invocation
  // other than direct selected original calls in the constructor.
  ast.Inspect(decl.Body,func(n ast.Node)bool{
   if n==nil||!good{return false}
   id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=v{return true}
   node:=climb(id);call,ok:=parents.parent[node].(*ast.CallExpr)
   if !ok||call.Fun!=node||call.Ellipsis.IsValid(){good=false;return false}
   for anc:=parents.parent[call];anc!=nil;anc=parents.parent[anc]{
    switch anc.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:good=false;return false}
   }
   return true
  })
  return good
 }
 allow:=map[*ast.Ident]bool{}
 var issue error
 add:=func(kind string,n ast.Node) {
  if issue!=nil{return};pos,e:=region(n);if e!=nil{issue=e;return}
  proof.Unresolved=append(proof.Unresolved,typedIROwnedFreshLocalUnresolvedUse{Kind:kind,Region:pos})
 }
 success:=0
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil||issue!=nil{return false}
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if branch,ok:=n.(*ast.BranchStmt);ok&&branch.Tok==token.GOTO{add("goto_reenters_allocation_scope",branch);return true}
  r,ok:=n.(*ast.ReturnStmt);if !ok{return true}
  pos,e:=region(r);if e!=nil{issue=e;return false}
  ret:=typedIROwnedFreshLocalReturn{Region:pos}
  if len(r.Results)==2{
   id,ok:=ast.Unparen(r.Results[0]).(*ast.Ident)
   switch{
   case canonicalNil(r.Results[0])&&!canonicalNil(r.Results[1]):
    ret.Kind="nil_owner_error_expression"
   case ok&&info.Uses[id]==variable&&canonicalNil(r.Results[1])&&r.Pos()>allocation.End():
    ret.Kind="fresh_local_owner_success";allow[id]=true;success++
   default:ret.Kind="unproved_result";add("unproved_outer_return",r)
   }
  }else if len(r.Results)==1{
   call,ok:=ast.Unparen(r.Results[0]).(*ast.CallExpr)
   if ok{
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if ok{
     v,_:=info.Uses[id].(*types.Var);lit:=closures[v]
     if v!=nil&&lit!=nil&&nilCleanup(v,lit){
      clean,e:=region(lit);if e!=nil{issue=e;return false}
      ret.Kind="checked_local_cleanup_nil_owner";ret.Cleanup=&clean
     }
    }
   }
   if ret.Kind==""{ret.Kind="unproved_tuple_return";add("unproved_tuple_return",r)}
  }else{ret.Kind="unproved_result";add("unproved_outer_return",r)}
  proof.Returns=append(proof.Returns,ret);return false
 })
 if issue!=nil{return nil,issue}
 if success==0{return fail("missing exact fresh local owner success return")}
 // Capture all other actual uses of the allocated local owner. In
 // particular a checked bound method value passed into an original
 // sink remains an explicit unresolved source fact pending an
 // independent owned callback/effect proof. It is never accepted here.
 declSource:=func(fn *types.Func)*typedIRDiagnosticDeclaration{
  if fn==nil||fn.Pkg()==nil{return nil}
  _,fid,d,err:=typedIROwnedLifecycleSource(p,fn.Origin());if err!=nil{return nil}
  row,err:=typedIRDiagnosticDeclarationFor(p,fid,d);if err!=nil{return nil};return &row
 }
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil||issue!=nil{return false}
  id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=variable||allow[id]{return true}
  node:=climb(id)
  for anc:=parents.parent[node];anc!=nil;anc=parents.parent[anc]{
   if _,ok:=anc.(*ast.FuncLit);ok{add("owner_captured_by_closure",id);return true}
  }
  if sel,ok:=parents.parent[node].(*ast.SelectorExpr);ok&&sel.X==node{
   selected:=info.Selections[sel]
   if selected!=nil&&selected.Kind()==types.MethodVal&&len(selected.Index())==1{
    bound:=climb(sel)
    if call,ok:=parents.parent[bound].(*ast.CallExpr);ok&&call.Fun!=bound{
     for _,arg:=range call.Args{if arg!=bound{continue}
      fn,_:=selected.Obj().(*types.Func)
      var sink *types.Func
      if target,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);ok{
       if got:=info.Selections[target];got!=nil&&got.Kind()==types.MethodVal&&len(got.Index())==1{sink,_=got.Obj().(*types.Func)}
      }
      pos,e:=region(sel);if e!=nil{issue=e;return false}
      site,e:=region(call);if e!=nil{issue=e;return false}
      callbackSource,sinkSource:=declSource(fn),declSource(sink)
      found:=typedIROwnedFreshLocalUnresolvedUse{Kind:"bound_owner_method_value_argument",Region:pos,CallbackSource:callbackSource,SinkSource:sinkSource,SinkCall:&site}
      if callbackSource!=nil{found.Callback=callbackSource.ID};if sinkSource!=nil{found.Sink=sinkSource.ID}
      proof.Unresolved=append(proof.Unresolved,found)
      return true
     }
    }
   }
  }
  add("unproved_local_owner_use",id);return true
 })
 if issue!=nil{return nil,issue}
 sort.Slice(proof.Unresolved,func(i,j int)bool{a,b:=proof.Unresolved[i],proof.Unresolved[j];if a.Region.Source.Start!=b.Region.Source.Start{return a.Region.Source.Start<b.Region.Source.Start};return a.Kind<b.Kind})
 proof.FreshOuterReturnOnly=len(proof.Unresolved)==0
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 return proof,nil
}
