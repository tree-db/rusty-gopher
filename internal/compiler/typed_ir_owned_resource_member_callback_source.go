package compiler

// Source-only owned-member callback witness. An original fresh local
// constructor may attach the owner's bound method to a private field
// of an independently fresh member. Even a complete direct setter and
// field-use census does NOT prove the member's other forwarding,
// callbacks, effects, retention, initialization or Rust ABI authority.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedMemberCallbackFieldUse struct{
 File string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Region typedIROwnedFreshLocalRegion `json:"region"`
 Kind string `json:"kind"`
}
type typedIROwnedMemberCallbackSourceProof struct{
 Owner string `json:"owner"`
 Member string `json:"member"`
 MemberVariable string `json:"member_local"`
 MemberField string `json:"owner_member_field"`
 MemberFieldIndex int `json:"owner_member_field_index"`
 CallbackField string `json:"member_callback_field"`
 CallbackFieldIndex int `json:"member_callback_field_index"`
 MemberAllocation typedIROwnedFreshLocalRegion `json:"member_allocation"`
 OwnerMember typedIROwnedFreshLocalRegion `json:"owner_member_initializer"`
 Factory typedIRDiagnosticDeclaration `json:"member_factory"`
 Callback typedIRDiagnosticDeclaration `json:"callback"`
 Setter typedIRDiagnosticDeclaration `json:"setter"`
 Attachment typedIROwnedFreshLocalRegion `json:"attachment"`
 FieldUses []typedIROwnedMemberCallbackFieldUse `json:"actual_private_callback_field_uses"`
 OtherMemberUses []typedIROwnedMemberCallbackFieldUse `json:"unresolved_other_member_uses"`
 WholeMemberUses []typedIROwnedMemberCallbackFieldUse `json:"unresolved_whole_member_value_uses"`
}

func typedIROwnedMemberCallbackSource(p *IRProgram,owner *types.Named,origin *types.Func)(*typedIROwnedMemberCallbackSourceProof,error){
 fail:=func(reason string)(*typedIROwnedMemberCallbackSourceProof,error){return nil,fmt.Errorf("unproved original owned-member callback source: %s",reason)}
 fresh,err:=typedIROwnedFreshLocalConstructorSource(p,owner,origin);if err!=nil{return nil,err}
 if fresh==nil||len(fresh.Unresolved)!=1||fresh.Unresolved[0].Kind!="bound_owner_method_value_argument"||
 fresh.Unresolved[0].CallbackSource==nil||fresh.Unresolved[0].SinkSource==nil||fresh.Unresolved[0].SinkCall==nil{return fail("exact one unresolved checked bound owner method and selected sink")}
 edge:=fresh.Unresolved[0]
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
 info:=pkg.Info
 parents:=typedIRDiagnosticParents(p.Files[file].AST)
 region:=func(fid IRFileID,n ast.Node)(typedIROwnedFreshLocalRegion,error){
  if n==nil{return typedIROwnedFreshLocalRegion{},fmt.Errorf("missing original member callback source region")}
  span:=p.Span(fid,n);sha,err:=typedIRManualMaintenanceRegionSHA(p,fid,n);return typedIROwnedFreshLocalRegion{span,sha},err
 }
 var allocation *ast.AssignStmt;var callback *ast.SelectorExpr;var attach *ast.CallExpr
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil{return false}
  if a,ok:=n.(*ast.AssignStmt);ok&&p.Span(file,a)==fresh.Allocation.Source{allocation=a}
  if a,ok:=n.(*ast.SelectorExpr);ok&&p.Span(file,a)==edge.Region.Source{callback=a}
  if a,ok:=n.(*ast.CallExpr);ok&&p.Span(file,a)==edge.SinkCall.Source{attach=a}
  return true
 })
 if allocation==nil||callback==nil||attach==nil||attach.Pos()<=allocation.End()||len(allocation.Lhs)!=1||len(allocation.Rhs)!=1||len(attach.Args)!=1||
 ast.Unparen(attach.Args[0])!=callback||attach.Ellipsis.IsValid(){return fail("actual original owner allocation and one callback attachment")}
 ownerID:=fresh.Owner
 ownerLocal,_:=ast.Unparen(allocation.Lhs[0]).(*ast.Ident)
 if ownerLocal==nil{return fail("actual canonical owner local")}
 ownerVar,_:=info.Defs[ownerLocal].(*types.Var)
 callbackRecv,_:=ast.Unparen(callback.X).(*ast.Ident)
 if ownerVar==nil||callbackRecv==nil||info.Uses[callbackRecv]!=ownerVar{return fail("actual fresh allocated owner callback receiver")}
 cbSel:=info.Selections[callback]
 if cbSel==nil||cbSel.Kind()!=types.MethodVal||len(cbSel.Index())!=1||!types.Identical(cbSel.Recv(),types.NewPointer(owner))||
 cbSel.Obj()!=edge.CallbackSource.origin{return fail("actual checked owner callback selection")}
 setterExpr,ok:=ast.Unparen(attach.Fun).(*ast.SelectorExpr);if !ok{return fail("actual direct member sink method")}
 setterSel:=info.Selections[setterExpr];memberIDExpr,_:=ast.Unparen(setterExpr.X).(*ast.Ident)
 if setterSel==nil||setterSel.Kind()!=types.MethodVal||len(setterSel.Index())!=1||setterSel.Obj()!=edge.SinkSource.origin||memberIDExpr==nil{return fail("actual checked sink selection")}
 memberVar,_:=info.Uses[memberIDExpr].(*types.Var)
 if memberVar==nil||memberVar.Pkg()!=pkg.Type||memberVar.Parent()==nil||memberVar.Parent()==pkg.Type.Scope(){return fail("actual member local")}
 memberPtr,ok:=types.Unalias(memberVar.Type()).(*types.Pointer);if !ok{return fail("actual member pointer")}
 member,ok:=memberPtr.Elem().(*types.Named);if !ok||member==owner{return fail("actual distinct member nominal")}
 memberID,ok:=typedIROwnedLifecycleNominal(member);if !ok||!types.Identical(setterSel.Recv(),memberPtr){return fail("actual canonical member receiver")}
 setter:=edge.SinkSource.origin
 ssig,_:=setter.Type().(*types.Signature)
 if ssig==nil||ssig.Recv()==nil||!types.Identical(ssig.Recv().Type(),memberPtr)||ssig.Variadic()||
 ssig.Params().Len()!=1||ssig.Results().Len()!=0||!types.Identical(info.TypeOf(callback),ssig.Params().At(0).Type()){return fail("actual exact one callback formal")}
 if _,ok:=types.Unalias(ssig.Params().At(0).Type()).(*types.Signature);!ok{return fail("actual callback function value")}
 // Same actual local member must be the receiver and the exact
 // checked private owner-pointer-field value in its fresh literal.
 addr,ok:=ast.Unparen(allocation.Rhs[0]).(*ast.UnaryExpr);if !ok{return fail("actual owner pointer literal")}
 lit,ok:=ast.Unparen(addr.X).(*ast.CompositeLit);if !ok{return fail("actual owner literal")}
 ost,ok:=owner.Underlying().(*types.Struct);if !ok{return fail("original owner fields")}
 var field *types.Var;var memberInit *ast.KeyValueExpr;var memberValue *ast.Ident;fieldIndex:=-1
 for _,raw:=range lit.Elts{
  kv,ok:=raw.(*ast.KeyValueExpr);if !ok{return fail("exact keyed owner literal")}
  key,ok:=kv.Key.(*ast.Ident);if !ok{return fail("actual keyed owner field")}
  val,ok:=ast.Unparen(kv.Value).(*ast.Ident)
  if !ok||info.Uses[val]!=memberVar{continue}
  f,_:=info.Uses[key].(*types.Var)
  if f==nil||f.Exported()||f.Embedded()||!types.Identical(f.Type(),memberPtr)||field!=nil{return fail("unique private actual owner member field")}
  for j:=0;j<ost.NumFields();j++{if ost.Field(j)==f{fieldIndex=j}}
  if fieldIndex<0{return fail("actual original owner field identity")}
  field,memberInit,memberValue=f,kv,val
 }
 if field==nil{return fail("actual same local member stored in owner")}
 // Member's source factory must itself directly allocate a fresh
 // concrete member record. Other uses of this local are evidence,
 // not silently admitted ownership or arbitrary effect closure.
 var memberAllocation *ast.AssignStmt;var factoryCall *ast.CallExpr
 for _,stmt:=range decl.Body.List{
  a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
  id,ok:=a.Lhs[0].(*ast.Ident);if !ok||info.Defs[id]!=memberVar{continue}
  call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||memberAllocation!=nil||a.Pos()>=allocation.Pos(){return fail("direct earlier member factory")}
  memberAllocation,factoryCall=a,call
 }
 if memberAllocation==nil||factoryCall==nil||factoryCall.Ellipsis.IsValid(){return fail("one actual local member allocation")}
 var factory *types.Func
 switch f:=ast.Unparen(factoryCall.Fun).(type){
 case *ast.Ident:factory,_=info.Uses[f].(*types.Func)
 case *ast.SelectorExpr:
  if info.Selections[f]!=nil{return fail("actual receiverless member factory")}
  qual,ok:=ast.Unparen(f.X).(*ast.Ident);if !ok{return fail("actual factory package")}
  imp,ok:=info.Uses[qual].(*types.PkgName);if !ok{return fail("actual factory package")}
  factory,_=info.Uses[f.Sel].(*types.Func);if factory==nil||factory.Pkg()!=imp.Imported(){return fail("actual factory package")}
 }
 if factory==nil||factory.Origin()!=factory||factory.Pkg()==nil||factory.Parent()!=factory.Pkg().Scope()||
 factory.Pkg().Scope().Lookup(factory.Name())!=factory{return fail("actual canonical factory")}
 fsig,_:=factory.Type().(*types.Signature)
 if fsig==nil||fsig.Recv()!=nil||fsig.Variadic()||typedIRParamLen(fsig.TypeParams())!=0||
 fsig.Results().Len()!=1||!types.Identical(fsig.Results().At(0).Type(),memberPtr){return fail("actual fresh member factory signature")}
 fp,ff,fd,err:=typedIROwnedLifecycleSource(p,factory);if err!=nil{return nil,err}
 if len(fd.Body.List)!=1{return fail("actual direct member factory body")}
 fr,ok:=fd.Body.List[0].(*ast.ReturnStmt);if !ok||len(fr.Results)!=1{return fail("actual direct member factory return")}
 freshAddr,ok:=ast.Unparen(fr.Results[0]).(*ast.UnaryExpr);if !ok||freshAddr.Op!=token.AND||!types.Identical(fp.Info.TypeOf(freshAddr),memberPtr){return fail("actual fresh member pointer")}
 freshLit,ok:=ast.Unparen(freshAddr.X).(*ast.CompositeLit)
 if !ok||!types.Identical(fp.Info.TypeOf(freshLit),member){return fail("actual fresh member literal")}
 factoryRow,err:=typedIRDiagnosticDeclarationFor(p,ff,fd);if err!=nil{return nil,err}
 // Setter is exactly the private field assignment to its own formal.
 sp,_,sd,err:=typedIROwnedLifecycleSource(p,setter);if err!=nil{return nil,err}
 if len(sd.Body.List)!=1||sd.Recv==nil||len(sd.Recv.List)!=1||len(sd.Recv.List[0].Names)!=1||
 sp.Info.Defs[sd.Recv.List[0].Names[0]]!=ssig.Recv(){return fail("actual exact private setter source")}
 set,ok:=sd.Body.List[0].(*ast.AssignStmt)
 if !ok||set.Tok!=token.ASSIGN||len(set.Lhs)!=1||len(set.Rhs)!=1{return fail("actual one private setter assignment")}
 lhs,ok:=ast.Unparen(set.Lhs[0]).(*ast.SelectorExpr);rhs,rok:=ast.Unparen(set.Rhs[0]).(*ast.Ident)
 if !ok||!rok||sp.Info.Uses[rhs]!=ssig.Params().At(0)||!typedIROwnedLifecycleLocal(sp.Info,lhs.X,ssig.Recv()){return fail("actual setter receiver and callback formal")}
 fs:=sp.Info.Selections[lhs]
 if fs==nil||fs.Kind()!=types.FieldVal||len(fs.Index())!=1||!types.Identical(fs.Recv(),memberPtr){return fail("actual setter member field")}
 callbackField,_:=fs.Obj().(*types.Var)
 if callbackField==nil||callbackField.Exported()||callbackField.Embedded()||!types.Identical(callbackField.Type(),ssig.Params().At(0).Type()){return fail("actual private callback field")}
 mst,_:=member.Underlying().(*types.Struct);if mst==nil{return fail("actual member record")}
 callbackIndex:=-1;for j:=0;j<mst.NumFields();j++{if mst.Field(j)==callbackField{callbackIndex=j}}
 if callbackIndex<0{return fail("actual callback field index")}
 var explicitNilKey *ast.Ident
 for _,raw:=range freshLit.Elts{
  kv,ok:=raw.(*ast.KeyValueExpr);if !ok{return fail("actual keyed fresh member literal")}
  key,ok:=kv.Key.(*ast.Ident);if !ok{return fail("actual member field key")}
  if fp.Info.Uses[key]==callbackField{
   if explicitNilKey!=nil||!typedIROwnedLifecycleNil(fp.Info,kv.Value){return fail("actual member callback initially nil")};explicitNilKey=key
  }
 }
 memberRegion,err:=region(file,memberAllocation);if err!=nil{return nil,err}
 initRegion,err:=region(file,memberInit);if err!=nil{return nil,err}
 attachRegion,err:=region(file,attach);if err!=nil{return nil,err}
 out:=&typedIROwnedMemberCallbackSourceProof{ownerID,memberID,memberVar.Name(),field.Name(),fieldIndex,callbackField.Name(),callbackIndex,
 memberRegion,initRegion,factoryRow,*edge.CallbackSource,*edge.SinkSource,attachRegion,
 []typedIROwnedMemberCallbackFieldUse{},[]typedIROwnedMemberCallbackFieldUse{},[]typedIROwnedMemberCallbackFieldUse{}}
 // Whole selected source field/sink reference census. This covers
 // actual direct selections and keyed initializers, not opaque unsafe
 // memory, whole-record mutation/aliases, external callback behavior
 // or arbitrary receiver effects. Explicit whole member values below
 // are unresolved evidence independent of the direct field census.
 setterRefs:=0;setterWrites:=0;nilObservations:=0;invocations:=0
 for _,f:=range p.Files[1:]{
  source:=p.SourcePackage(f.Package)
  if source==nil||source.Info==nil||f.AST==nil{return fail("actual selected source roster")}
  sourceParents:=typedIRDiagnosticParents(f.AST)
  climb:=func(n ast.Node)ast.Node{for {x,ok:=sourceParents.parent[n].(*ast.ParenExpr);if !ok||x.X!=n{return n};n=x}}
  var issue error
  ast.Inspect(f.AST,func(n ast.Node)bool{
   if n==nil||issue!=nil{return false}
   if id,ok:=n.(*ast.Ident);ok{
    if source.Info.Uses[id]==setter{
     if id!=setterExpr.Sel{issue=fmt.Errorf("unexpected alternate setter reference");return false};setterRefs++
    }
    if source.Info.Uses[id]==callbackField{
     if sel,ok:=sourceParents.parent[id].(*ast.SelectorExpr);ok&&sel.Sel==id{return true}
     if id!=explicitNilKey{issue=fmt.Errorf("alternate callback field initializer/reference");return false}
    }
   }
   if e,ok:=n.(ast.Expr);ok&&e!=freshLit{
    if tv,known:=source.Info.Types[e];known&&!tv.IsType()&&tv.Type!=nil&&types.Identical(tv.Type,member){
     if _,paren:=e.(*ast.ParenExpr);!paren{
      kind:="unresolved_whole_member_value"
      node:=climb(e)
      if a,ok:=sourceParents.parent[node].(*ast.AssignStmt);ok{for _,lhs:=range a.Lhs{if lhs==node{kind="unresolved_whole_member_replacement"}}}
      r,e:=region(f.ID,e);if e!=nil{issue=e;return false}
      out.WholeMemberUses=append(out.WholeMemberUses,typedIROwnedMemberCallbackFieldUse{f.Path,typedIRManualDigest(f.Source),r,kind})
     }
    }
   }
   selector,ok:=n.(*ast.SelectorExpr);if !ok{return true}
   sel:=source.Info.Selections[selector];if sel==nil||sel.Obj()!=callbackField{return true}
   if sel.Kind()!=types.FieldVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),memberPtr){issue=fmt.Errorf("different direct callback field receiver");return false}
   node:=climb(selector)
   for par:=sourceParents.parent[node];par!=nil;par=sourceParents.parent[par]{
    switch par.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:issue=fmt.Errorf("escaping callback field use");return false}
   }
   kind:=""
   switch use:=sourceParents.parent[node].(type){
   case *ast.AssignStmt:if selector==lhs&&use==set{kind="private_setter_write";setterWrites++}
   case *ast.BinaryExpr:
    if use.Op==token.EQL||use.Op==token.NEQ{
     other:=use.X;if other==node{other=use.Y};if typedIROwnedLifecycleNil(source.Info,other){kind="nil_observation";nilObservations++}
    }
   case *ast.CallExpr:if use.Fun==node{kind="direct_callback_invocation";invocations++}
   }
   if kind==""{issue=fmt.Errorf("unproved callback field read/write/escape");return false}
   r,e:=region(f.ID,selector);if e!=nil{issue=e;return false}
   out.FieldUses=append(out.FieldUses,typedIROwnedMemberCallbackFieldUse{f.Path,typedIRManualDigest(f.Source),r,kind})
   return true
  })
  if issue!=nil{return fail(issue.Error())}
 }
 if setterRefs!=1||setterWrites!=1||nilObservations==0||invocations==0{return fail("complete actual setter and direct callback field-use census")}
 // Independently retain every other original member local use,
 // including cleanup closures and direct/indirect forwarding.
 var issue error
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil||issue!=nil{return false}
  id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=memberVar||id==memberValue||id==memberIDExpr{return true}
  node:=ast.Node(id)
  for {par,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
  switch use:=parents.parent[node].(type){
  case *ast.AssignStmt:for _,lhs:=range use.Lhs{if lhs==node{issue=fmt.Errorf("member local pointer rebound");return false}}
  case *ast.RangeStmt:if use.Tok==token.ASSIGN&&(use.Key==node||use.Value==node){issue=fmt.Errorf("member local range rebound");return false}
  case *ast.UnaryExpr:if use.Op==token.AND{issue=fmt.Errorf("member local pointer slot address");return false}
  }
  r,e:=region(file,id);if e!=nil{issue=e;return false}
  kind:="unresolved_member_use"
  for par:=parents.parent[id];par!=nil;par=parents.parent[par]{if _,ok:=par.(*ast.FuncLit);ok{kind="unresolved_member_cleanup_or_closure_capture";break}}
  out.OtherMemberUses=append(out.OtherMemberUses,typedIROwnedMemberCallbackFieldUse{p.Files[file].Path,typedIRManualDigest(p.Files[file].Source),r,kind})
  return true
 })
 if issue!=nil{return nil,issue}
 sort.Slice(out.FieldUses,func(i,j int)bool{a,b:=out.FieldUses[i],out.FieldUses[j];if a.File!=b.File{return a.File<b.File};return a.Region.Source.Start<b.Region.Source.Start})
 sort.Slice(out.WholeMemberUses,func(i,j int)bool{a,b:=out.WholeMemberUses[i],out.WholeMemberUses[j];if a.File!=b.File{return a.File<b.File};return a.Region.Source.Start<b.Region.Source.Start})
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 return out,nil
}
