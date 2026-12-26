package compiler

// Bounded source-only nonnil provenance for an exact projected owner
// field. This records an actual fresh/delegating pointer factory and
// exhaustive simple branch assignment before the unique owner field
// initialization. It neither executes constructors nor proves their
// effects, arbitrary callers, ownership, aliasing or runtime behavior.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

type typedIRArchivedProjectedNonNilFactorySource struct{
 Declaration typedIRDiagnosticDeclaration `json:"declaration"`
 Kind string `json:"non_nil_source_kind"`
 LocalInitializer typedIRArchivedOwnerProjectionSite `json:"local_initializer"`
 Returns []typedIRArchivedOwnerProjectionSite `json:"actual_non_nil_local_returns"`
 origin *types.Func
 nominal *types.Named
 program *IRProgram
}
type typedIRArchivedProjectedOwnerNonNilSource struct{
 Status string `json:"status"`
 Constructor typedIRDiagnosticDeclaration `json:"owner_constructor"`
 FieldInitializer typedIRArchivedOwnerProjectionSite `json:"field_initializer"`
 BranchAssignments []typedIRArchivedOwnerProjectionSite `json:"exhaustive_branch_assignments"`
 Factories []typedIRArchivedProjectedNonNilFactorySource `json:"selected_non_nil_pointer_factories"`
 SuccessfulReturn typedIRArchivedOwnerProjectionSite `json:"exact_non_nil_owner_return"`
 CallbackStorage *typedIRArchivedProjectedOwnerCallbackStorage `json:"actual_nonexecuting_owner_callback_storage,omitempty"`
 NilOwnerReturns []typedIRArchivedOwnerProjectionSite `json:"other_original_nil_owner_returns"`
 OwnershipAuthority bool `json:"ownership_authority"`
 source *IRProgram
 projection *typedIRArchivedGuardedOwnerProjectionSource
}

func typedIRArchivedProjectedOwnerSourceSite(p *IRProgram,file IRFileID,owner,kind,target string,n ast.Node)(typedIRArchivedOwnerProjectionSite,error){
 if p==nil||n==nil{return typedIRArchivedOwnerProjectionSite{},fmt.Errorf("missing actual projected owner source extent")}
 sha,err:=typedIRManualMaintenanceRegionSHA(p,file,n);if err!=nil{return typedIRArchivedOwnerProjectionSite{},err}
 return typedIRArchivedOwnerProjectionSite{Owner:owner,Span:p.Span(file,n),SHA256:sha,Kind:kind,Target:target},nil
}

// Explicit return expressions are assigned to named result slots before
// deferred calls run. A selected local pointer can therefore cease to be
// the returned pointer even when that local never changes. Rejoin actual
// checked named slots to their declaration objects and reject any source
// use of a result slot (including by a nested/deferred call). Untouched
// named slots and unrelated cleanup are not a separate refusal.
func typedIRArchivedProjectedUnusedResultSlots(info *types.Info,typ *ast.FuncType,body *ast.BlockStmt,sig *types.Signature)bool{
 if info==nil||typ==nil||typ.Results==nil||body==nil||sig==nil||sig.Results()==nil{return false}
 named:=map[*types.Var]bool{}
 ordinal:=0
 for _,field:=range typ.Results.List{
  if field==nil||field.Type==nil{return false}
  checked:=info.TypeOf(field.Type)
  if checked==nil{return false}
  if len(field.Names)==0{
   if ordinal>=sig.Results().Len(){return false}
   slot:=sig.Results().At(ordinal)
   if slot==nil||slot.Name()!=""||!types.Identical(slot.Type(),checked){return false}
   ordinal++;continue
  }
  for _,name:=range field.Names{
   if name==nil||ordinal>=sig.Results().Len(){return false}
   slot:=sig.Results().At(ordinal)
   if slot==nil||slot.Name()!=name.Name||info.Defs[name]!=slot||named[slot]||!types.Identical(slot.Type(),checked){return false}
   named[slot]=true;ordinal++
  }
 }
 if ordinal!=sig.Results().Len(){return false}
 untouched:=true
 ast.Inspect(body,func(n ast.Node)bool{
  if !untouched{return false}
  id,ok:=n.(*ast.Ident);if !ok{return true}
  if v,ok:=info.Uses[id].(*types.Var);ok&&named[v]{untouched=false}
  return untouched
 })
 return untouched
}

// A recovered panic can return zero result slots before any explicit
// return. This proof-only profile permits deferred cleanup only when the
// actual direct same-package source helper is body-backed and contains no
// calls or further deferred/dynamic activations. No recovery semantics or
// broader side-effect equivalence is inferred.
func typedIRArchivedProjectedNoRecoveryDefers(p *IRProgram,pkg *Package,body *ast.BlockStmt)bool{
 if p==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||body==nil{return false}
 valid:=true
 ast.Inspect(body,func(n ast.Node)bool{
  if !valid{return false}
  d,ok:=n.(*ast.DeferStmt);if !ok{return true}
  if d.Call==nil||d.Call.Ellipsis.IsValid(){valid=false;return false}
  id,ok:=ast.Unparen(d.Call.Fun).(*ast.Ident);if !ok{valid=false;return false}
  fn,ok:=pkg.Info.Uses[id].(*types.Func)
  if !ok||fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type{valid=false;return false}
  sig,ok:=fn.Type().(*types.Signature)
  if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{valid=false;return false}
  owner,_,decl,e:=typedIROwnedLifecycleSource(p,fn)
  if e!=nil||owner!=pkg||decl==nil||decl.Name==nil||pkg.Info.Defs[decl.Name]!=fn||decl.Body==nil{valid=false;return false}
  ast.Inspect(decl.Body,func(child ast.Node)bool{
   if !valid{return false}
   switch child.(type){
   case *ast.CallExpr,*ast.FuncLit,*ast.DeferStmt,*ast.GoStmt:valid=false;return false
   }
   return true
  })
  return valid
 })
 return valid
}

// The only supported pre-return use of the fresh owner besides its final
// return is an exact bound callback stored by a separate, checked object's
// one-assignment setter. The setter does not invoke the callback. The
// callback's own original receiver references also may not access the
// projected field, use the whole receiver, or escape it. This source
// receipt is not an execution/effect proof for later callback invocation,
// alias mutation or concurrency; only the exact noninvoking source tail is
// admitted before the constructor's original explicit return.
type typedIRArchivedProjectedOwnerCallbackStorage struct{
 Storage typedIRArchivedOwnerProjectionSite `json:"exact_tail_storage_call"`
 Setter typedIRDiagnosticDeclaration `json:"exact_noninvoking_setter"`
 Callback typedIRDiagnosticDeclaration `json:"exact_checked_callback"`
 SetterOwnerField string `json:"separate_keyed_setter_owner_field"`
}

func typedIRArchivedProjectedOwnerCallbackStorageFor(p *IRProgram,pkg *Package,constructor *ast.FuncDecl,ownerIndex int,
 literal *ast.CompositeLit,owner,projected,closed *types.Var,closedLoad *types.Func,ownerUse *ast.Ident,parents typedIRDiagnosticSourceParents)(
 *typedIRArchivedProjectedOwnerCallbackStorage,error){
 fail:=func(reason string)(*typedIRArchivedProjectedOwnerCallbackStorage,error){return nil,fmt.Errorf("unproved exact nonexecuting owner callback storage: %s",reason)}
 if p==nil||pkg==nil||pkg.Info==nil||constructor==nil||constructor.Body==nil||literal==nil||owner==nil||projected==nil||closed==nil||closedLoad==nil||ownerUse==nil||
  pkg.Info.Uses[ownerUse]!=owner||ownerIndex!=len(constructor.Body.List)-3{return fail("sole exact tail after fresh owner and before final return")}
 info:=pkg.Info
 // Both optional condition and setter receiver must already be distinct
 // checked locals assigned to another actual keyed field in this owner.
 keyedField:=func(expr ast.Expr)(*types.Var,bool){
  id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil,false}
  v,ok:=info.Uses[id].(*types.Var)
  if !ok||v==owner||v.Pkg()!=pkg.Type||v.Parent()==pkg.Type.Scope(){return nil,false}
  var found *types.Var
  for _,elem:=range literal.Elts{
   kv,ok:=elem.(*ast.KeyValueExpr);if !ok{continue}
   key,ok:=kv.Key.(*ast.Ident);if !ok{continue}
   field,ok:=info.Uses[key].(*types.Var);if !ok||field==projected||!field.IsField(){continue}
   rhs,ok:=ast.Unparen(kv.Value).(*ast.Ident)
   if !ok||info.Uses[rhs]!=v{continue}
   if found!=nil||!types.Identical(field.Type(),v.Type()){return nil,false}
   found=field
  }
  return found,found!=nil
 }
 var stmt ast.Stmt=constructor.Body.List[ownerIndex+1]
 if conditional,ok:=stmt.(*ast.IfStmt);ok{
  if conditional.Init!=nil||conditional.Else!=nil||conditional.Body==nil||len(conditional.Body.List)!=1{return fail("exact optional pure nil condition and one setter")}
  cond,ok:=ast.Unparen(conditional.Cond).(*ast.BinaryExpr)
  if !ok||cond.Op!=token.NEQ||!typedIROwnedLifecycleNil(info,cond.Y){return fail("actual optional checked local not-nil condition")}
  if _,ok=keyedField(cond.X);!ok{return fail("actual condition local is another initialized owner field")}
  stmt=conditional.Body.List[0]
 }
 es,ok:=stmt.(*ast.ExprStmt);if !ok{return fail("exact sole direct setter statement")}
 call,ok:=ast.Unparen(es.X).(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return fail("exact one nonexecuting callback setter argument")}
 bound,ok:=parents.parent[ownerUse].(*ast.SelectorExpr)
 if !ok||bound.X!=ownerUse||ast.Unparen(call.Args[0])!=bound{return fail("owner local only exact bound callback storage, no other selector or call")}
 selection:=info.Selections[bound]
 if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||!types.Identical(selection.Recv(),owner.Type()){
  return fail("exact checked owner method value")}
 cb,ok:=selection.Obj().(*types.Func)
 if !ok||cb==nil||cb.Pkg()!=pkg.Type||cb.Origin()!=cb{return fail("actual original same-package callback method")}
 cbSig,ok:=cb.Type().(*types.Signature)
 if !ok||cbSig.Recv()==nil||!types.Identical(cbSig.Recv().Type(),owner.Type())||cbSig.Variadic()||
  typedIRParamLen(cbSig.TypeParams())!=0||typedIRParamLen(cbSig.RecvTypeParams())!=0{return fail("actual direct callback method ABI")}
 setterExpr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual direct checked setter selector")}
 setterField,ok:=keyedField(setterExpr.X)
 if !ok{return fail("actual separate initialized local setter receiver")}
 if _,ok:=types.Unalias(setterField.Type()).(*types.Pointer);!ok{return fail("actual checked setter pointer receiver, not a copied value")}
 sel:=info.Selections[setterExpr]
 if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),setterField.Type()){return fail("actual direct separate setter method")}
 setter,ok:=sel.Obj().(*types.Func)
 if !ok||setter==nil||setter.Pkg()!=pkg.Type||setter.Origin()!=setter||setter==cb{return fail("actual checked same-package setter identity")}
 sig,ok:=setter.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),setterField.Type())||sig.Params().Len()!=1||sig.Results().Len()!=0||
  sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
  !types.Identical(sig.Params().At(0).Type(),info.TypeOf(bound)){return fail("exact checked noninvoking setter callback ABI")}
 sp,sf,sd,e:=typedIROwnedLifecycleSource(p,setter)
 if e!=nil{return nil,e}
 if sp!=pkg||sd.Body==nil||len(sd.Body.List)!=1{return fail("actual setter body is exactly one assignment")}
 assign,ok:=sd.Body.List[0].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("only direct noninvoking callback field store")}
 fieldExpr,ok:=ast.Unparen(assign.Lhs[0]).(*ast.SelectorExpr)
 if !ok||!typedIROwnedLifecycleLocal(info,fieldExpr.X,sig.Recv())||!typedIROwnedLifecycleLocal(info,assign.Rhs[0],sig.Params().At(0)){
  return fail("exact setter receiver field and callback parameter")}
 fieldSelection:=info.Selections[fieldExpr]
 if fieldSelection==nil||fieldSelection.Kind()!=types.FieldVal||len(fieldSelection.Index())!=1||
  !types.Identical(fieldSelection.Recv(),sig.Recv().Type())||!types.Identical(info.TypeOf(fieldExpr),sig.Params().At(0).Type()){
  return fail("exact direct checked callback field assignment")}
 sr,e:=typedIRDiagnosticDeclarationFor(p,sf,sd);if e!=nil{return nil,e}
 cp,cf,cd,e:=typedIROwnedLifecycleSource(p,cb);if e!=nil{return nil,e}
 if cp!=pkg||cd.Body==nil{return fail("actual checked callback source body")}
 cbParents:=typedIRDiagnosticParents(p.Files[cf].AST)
 if len(cbParents.ambiguous)!=0{return fail("actual callback source parent relation")}
 ownerPointer,ok:=types.Unalias(owner.Type()).(*types.Pointer)
 if !ok{return fail("actual callback owner pointer type")}
 valid:=true
 failure:="callback receiver must only observe direct nonprojected fields or nil, no owner escape/mutation"
 ast.Inspect(cd.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,ok:=n.(*ast.FuncLit);ok{valid=false;return false}
  id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=cbSig.Recv(){return true}
  switch x:=cbParents.parent[id].(type){
  case *ast.BinaryExpr:
   valid=(x.Op==token.EQL||x.Op==token.NEQ)&&
    (x.X==id&&typedIROwnedLifecycleNil(info,x.Y)||x.Y==id&&typedIROwnedLifecycleNil(info,x.X))
  case *ast.SelectorExpr:
   selected:=info.Selections[x]
   field,ok:=info.Uses[x.Sel].(*types.Var)
   valid=x.X==id&&ok&&field.IsField()&&field!=projected&&
    !types.Identical(field.Type(),owner.Type())&&!types.Identical(field.Type(),ownerPointer.Elem())&&selected!=nil&&selected.Obj()==field&&
    selected.Kind()==types.FieldVal&&len(selected.Index())==1&&types.Identical(selected.Recv(),owner.Type())&&
    typedIRArchiveDiagnosticGlobalAccess(x,cbParents)=="read"
   // The protected lifecycle discriminant is not an ordinary field read.
   // Preserve only the exact previously checked canonical bound Load
   // operation, not Store/Swap/other methods. Other field method effects
   // remain outside this noninvoking source receipt.
   if valid&&field==closed{
    method,ok:=cbParents.parent[x].(*ast.SelectorExpr)
    valid=ok&&method.X==x
    if valid{
     selected:=info.Selections[method]
     call,ok:=cbParents.parent[method].(*ast.CallExpr)
     valid=selected!=nil&&selected.Kind()==types.MethodVal&&len(selected.Index())==1&&selected.Obj()==closedLoad&&
      types.Identical(selected.Recv(),closed.Type())&&ok&&call.Fun==method&&!call.Ellipsis.IsValid()&&len(call.Args)==0
    }
    if !valid{failure="protected callback lifecycle field requires exact canonical checked Load"}
   }
  default:valid=false
  }
  return valid
 })
 if !valid{return fail(failure)}
 cr,e:=typedIRDiagnosticDeclarationFor(p,cf,cd);if e!=nil{return nil,e}
 cfID:=p.SpanNode(constructor).File
 if cfID==0{return fail("actual constructor source file")}
 constructorRow,e:=typedIRDiagnosticDeclarationFor(p,cfID,constructor);if e!=nil{return nil,e}
 site,e:=typedIRArchivedProjectedOwnerSourceSite(p,cfID,constructorRow.ID,"actual_noninvoking_tail_callback_store",sr.ID,call)
 if e!=nil{return nil,e}
 return &typedIRArchivedProjectedOwnerCallbackStorage{Storage:site,Setter:sr,Callback:cr,SetterOwnerField:setterField.Name()},nil
}

func typedIRArchivedProjectedNonNilFactoryFor(p *IRProgram,origin *types.Func,nominal *types.Named,
 earlier map[*types.Func]*typedIRArchivedProjectedNonNilFactorySource)(*typedIRArchivedProjectedNonNilFactorySource,error){
 fail:=func(reason string)(*typedIRArchivedProjectedNonNilFactorySource,error){return nil,fmt.Errorf("unproved original projected nonnil pointer factory: %s",reason)}
 if p==nil||origin==nil||nominal==nil{return fail("actual selected source factory identity")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 sig,ok:=origin.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||sig.Results().Len()!=1||
 !types.Identical(sig.Results().At(0).Type(),types.NewPointer(nominal))||decl.Body==nil||len(decl.Body.List)<2{return fail("actual nongeneric single pointer result")}
 if !typedIRArchivedProjectedUnusedResultSlots(pkg.Info,decl.Type,decl.Body,sig){return fail("actual checked result slots must not be directly referenced or captured")}
 if !typedIRArchivedProjectedNoRecoveryDefers(p,pkg,decl.Body){return fail("unproved deferred recovery behavior before explicit nonnil return")}
 first,ok:=decl.Body.List[0].(*ast.AssignStmt);if !ok||first.Tok!=token.DEFINE||len(first.Lhs)!=1||len(first.Rhs)!=1{return fail("exact first local pointer definition")}
 id,ok:=first.Lhs[0].(*ast.Ident);if !ok{return fail("one checked local pointer definition")}
 local,ok:=pkg.Info.Defs[id].(*types.Var);if !ok||local==nil||!types.Identical(local.Type(),sig.Results().At(0).Type()){return fail("actual checked result local")}
 kind,target:="",""
 switch x:=ast.Unparen(first.Rhs[0]).(type){
 case *ast.UnaryExpr:
  composite,ok:=ast.Unparen(x.X).(*ast.CompositeLit)
  if x.Op!=token.AND||!ok||!types.Identical(pkg.Info.TypeOf(composite),nominal){return fail("actual fresh address of selected nominal composite")}
  kind="fresh_checked_nominal_pointer"
 case *ast.CallExpr:
  fn,_:=typedIROwnedFactoryTarget(pkg.Info,x);prior:=earlier[fn]
  if prior==nil||prior.program!=p||prior.origin!=fn||prior.nominal!=nominal||x.Ellipsis.IsValid(){return fail("exact direct previously checked nonnil pointer factory")}
  kind="direct_prior_non_nil_factory";target=prior.Declaration.ID
 default:return fail("unsupported pointer factory initializer")
 }
 if !types.Identical(pkg.Info.TypeOf(first.Rhs[0]),local.Type()){return fail("exact checked local pointer type")}
 init,err:=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,kind,target,first);if err!=nil{return nil,err}
 out:=&typedIRArchivedProjectedNonNilFactorySource{Declaration:row,Kind:kind,LocalInitializer:init,Returns:[]typedIRArchivedOwnerProjectionSite{},origin:origin,nominal:nominal,program:p}
 parents:=typedIRDiagnosticParents(p.Files[file].AST);if len(parents.ambiguous)!=0{return fail("ambiguous actual source AST parent relation")};var problem error
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if problem!=nil{return false}
  switch x:=n.(type){
  case *ast.FuncLit,*ast.LabeledStmt:problem=fmt.Errorf("unmodeled nested pointer or control transfer");return false
  case *ast.BranchStmt:if x.Tok==token.GOTO{problem=fmt.Errorf("unmodeled pointer definition bypass");return false}
  case *ast.ReturnStmt:
   if len(x.Results)!=1||!typedIROwnedLifecycleLocal(pkg.Info,x.Results[0],local){problem=fmt.Errorf("pointer factory returns a different local or nil");return false}
   site,e:=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,"same_non_nil_local_return","",x);if e!=nil{problem=e;return false};out.Returns=append(out.Returns,site)
  case *ast.Ident:
   if pkg.Info.Uses[x]!=local{return true}
   switch use:=parents.parent[x].(type){
   case *ast.ReturnStmt:if len(use.Results)!=1||use.Results[0]!=x{problem=fmt.Errorf("different local return use")}
   case *ast.SelectorExpr:
    sel:=pkg.Info.Selections[use]
    if use.X!=x||sel==nil||sel.Kind()!=types.FieldVal{problem=fmt.Errorf("unsupported local pointer method/escape")}
   default:problem=fmt.Errorf("local pointer reassignment/address/alias/other use")
   }
  }
  return problem==nil
 })
 if problem!=nil{return nil,problem}
 if len(out.Returns)==0{return fail("actual complete nonnil local return census")}
 return out,nil
}

// The selected source constructor is still hand-owned; this theorem
// only accounts for pointer-field nonnil provenance on its successful
// source return. Each other original outer return must explicitly
// carry nil owner, including a tightly checked local cleanup closure.
func typedIRArchivedProjectedOwnerNonNilSourceFor(p *IRProgram,projection *typedIRArchivedGuardedOwnerProjectionSource,
 factories []*types.Func)(*typedIRArchivedProjectedOwnerNonNilSource,error){
 return typedIRArchivedProjectedOwnerNonNilSourceCore(p,projection,factories,false)
}
func typedIRNeutralProjectedOwnerNonNilSourceFor(p *IRProgram,projection *typedIRArchivedGuardedOwnerProjectionSource,
 factories []*types.Func)(*typedIRArchivedProjectedOwnerNonNilSource,error){
 return typedIRArchivedProjectedOwnerNonNilSourceCore(p,projection,factories,true)
}
func typedIRArchivedProjectedOwnerNonNilSourceCore(p *IRProgram,projection *typedIRArchivedGuardedOwnerProjectionSource,
 factories []*types.Func,neutral bool)(*typedIRArchivedProjectedOwnerNonNilSource,error){
 fail:=func(reason string)(*typedIRArchivedProjectedOwnerNonNilSource,error){return nil,fmt.Errorf("unproved original nonnil projected owner field: %s",reason)}
 if p==nil||projection==nil||projection.source!=p||projection.shape==nil||projection.SourceGuard==nil||projection.constructor==nil||projection.constructorField==nil||len(factories)==0{return fail("exact original field source and explicit selected factories")}
 status:="actual_original_projected_owner_non_nil_field_source_only"
 if neutral{
  if p.ownedV7!=nil||p.archiveSource!=nil||p.manualPlan!=nil||projection.Status!="actual_neutral_guarded_owner_projection_source_candidate_no_authority"{return fail("distinct ordinary neutral checked source")}
  status="actual_neutral_projected_owner_non_nil_field_source_only"
 }else if projection.Status!="actual_original_guarded_owner_projection_source_candidate_no_authority"{return fail("distinct original archived checked source")}
 earlier:=map[*types.Func]*typedIRArchivedProjectedNonNilFactorySource{}
 out:=&typedIRArchivedProjectedOwnerNonNilSource{Status:status,Factories:[]typedIRArchivedProjectedNonNilFactorySource{},source:p,projection:projection,BranchAssignments:[]typedIRArchivedOwnerProjectionSite{},NilOwnerReturns:[]typedIRArchivedOwnerProjectionSite{}}
 for _,fn:=range factories{
  if fn==nil||earlier[fn]!=nil{return fail("unique explicit actual factory order")}
  proof,e:=typedIRArchivedProjectedNonNilFactoryFor(p,fn,projection.shape.child,earlier);if e!=nil{return nil,e}
  earlier[fn]=proof;out.Factories=append(out.Factories,*proof)
 }
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,projection.constructor);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err};out.Constructor=row
 sig,ok:=projection.constructor.Type().(*types.Signature);parent:=projection.guardContract.Owner
 if !ok||sig.Recv()!=nil||sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),types.NewPointer(parent))||
 !types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type())||decl.Body==nil{return fail("actual source owner constructor result ABI")}
 if !typedIRArchivedProjectedUnusedResultSlots(pkg.Info,decl.Type,decl.Body,sig){return fail("actual checked result slots must not be directly referenced or captured")}
 if !typedIRArchivedProjectedNoRecoveryDefers(p,pkg,decl.Body){return fail("unproved deferred recovery behavior before explicit nonnil return")}
 field:=projection.constructorField;value,ok:=ast.Unparen(field.Value).(*ast.Ident);if !ok{return fail("actual keyed projected field initialized from local")}
 local,ok:=pkg.Info.Uses[value].(*types.Var);if !ok||!types.Identical(local.Type(),projection.shape.field.Type()){return fail("actual exact projected pointer local")}
 parents:=typedIRDiagnosticParents(p.Files[file].AST)
 if len(parents.ambiguous)!=0{return fail("ambiguous actual source AST parent relation")}
 literal,ok:=parents.parent[field].(*ast.CompositeLit);if !ok||!types.Identical(pkg.Info.TypeOf(literal),parent){return fail("actual owner composite type")}
 address,ok:=parents.parent[literal].(*ast.UnaryExpr);if !ok||address.Op!=token.AND||address.X!=literal{return fail("actual nonnil owner composite address")}
 ownerAssign,ok:=parents.parent[address].(*ast.AssignStmt);if !ok||ownerAssign.Tok!=token.DEFINE||len(ownerAssign.Lhs)!=1||len(ownerAssign.Rhs)!=1{return fail("actual owner local pointer definition")}
 ownerID,ok:=ownerAssign.Lhs[0].(*ast.Ident);if !ok{return fail("actual owner local identifier")}
 owner,ok:=pkg.Info.Defs[ownerID].(*types.Var);if !ok||!types.Identical(owner.Type(),sig.Results().At(0).Type()){return fail("exact checked owner pointer local")}
 declared,branchIndex,ownerIndex:=-1,-1,-1
 var branch *ast.IfStmt;allowedLHS:=map[*ast.Ident]bool{}
 usedFactories:=map[*types.Func]bool{}
 for i,stmt:=range decl.Body.List{
  if stmt==ownerAssign{ownerIndex=i}
  if ds,ok:=stmt.(*ast.DeclStmt);ok{
   gen,ok:=ds.Decl.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
   for _,raw:=range gen.Specs{vs,ok:=raw.(*ast.ValueSpec);if !ok{continue}
    for _,id:=range vs.Names{if pkg.Info.Defs[id]==local{
     if declared!=-1||len(vs.Names)!=1||len(vs.Values)!=0{return fail("unique actual zero-declared projected pointer local")}
     declared=i
    }}
   }
  }
  q,ok:=stmt.(*ast.IfStmt);if !ok||q.Init!=nil||q.Body==nil||len(q.Body.List)!=1{continue}
  other,ok:=q.Else.(*ast.BlockStmt);if !ok||len(other.List)!=1{continue}
  assigned:=[]*ast.AssignStmt{};lhsIDs:=[]*ast.Ident{};fns:=[]*types.Func{}
  for _,arm:=range []ast.Stmt{q.Body.List[0],other.List[0]}{
   a,ok:=arm.(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{break}
   id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok||pkg.Info.Uses[id]!=local{break}
   call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||!types.Identical(pkg.Info.TypeOf(call),local.Type()){break}
   fn,_:=typedIROwnedFactoryTarget(pkg.Info,call);proof:=earlier[fn];if proof==nil{break}
   assigned=append(assigned,a);lhsIDs=append(lhsIDs,id);fns=append(fns,fn)
  }
  if len(assigned)!=2{continue}
  if branch!=nil{return fail("unique exhaustive actual pointer assignment branch")}
  branch=q;branchIndex=i
  for j,a:=range assigned{allowedLHS[lhsIDs[j]]=true;usedFactories[fns[j]]=true
   site,e:=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,"exact_branch_non_nil_factory_assignment",earlier[fns[j]].Declaration.ID,a);if e!=nil{return nil,e};out.BranchAssignments=append(out.BranchAssignments,site)}
 }
 if declared<0||branchIndex<=declared||ownerIndex<=branchIndex||len(usedFactories)==0{return fail("actual source local definition and exhaustive assignment before owner composite")}
 // Every explicitly named factory must either be directly selected by
 // an arm or is the earlier direct factory of a selected factory.
 for _,proof:=range out.Factories{if proof.Kind=="direct_prior_non_nil_factory"{
  for fn,prior:=range earlier{if prior.Declaration.ID==proof.LocalInitializer.Target{usedFactories[fn]=true}}
 }}
 if len(usedFactories)!=len(earlier){return fail("no unrelated nonnil factory source")}
 init,err:=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,"actual_projected_field_initialized_from_non_nil_local","",field);if err!=nil{return nil,err};out.FieldInitializer=init
 final,ok:=decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
 if !ok||len(final.Results)!=2||!typedIROwnedLifecycleLocal(pkg.Info,final.Results[0],owner)||!typedIROwnedLifecycleNil(pkg.Info,final.Results[1]){return fail("exact final nonnil owner return")}
 out.SuccessfulReturn,err=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,"actual_non_nil_owner_return","",final);if err!=nil{return nil,err}
 // A local cleanup function may return nil owner plus an error. It is
 // accepted only when its actual function-literal definition is a
 // single exact nil-owner return and the local function value is
 // never reassigned or passed outside a direct call.
 cleanup:=map[*types.Var]*ast.FuncLit{}
 for _,stmt:=range decl.Body.List{
  a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
  id,ok:=a.Lhs[0].(*ast.Ident);if !ok{continue}
  fn,ok:=pkg.Info.Defs[id].(*types.Var);if !ok{continue}
  lit,ok:=ast.Unparen(a.Rhs[0]).(*ast.FuncLit);if !ok||lit.Body==nil||len(lit.Body.List)!=1{continue}
  ret,ok:=lit.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=2||!typedIROwnedLifecycleNil(pkg.Info,ret.Results[0]){continue}
  typ,ok:=fn.Type().(*types.Signature);if !ok||!types.Identical(typ.Results(),sig.Results())||
   !typedIRArchivedProjectedUnusedResultSlots(pkg.Info,lit.Type,lit.Body,typ){continue}
  cleanup[fn]=lit
 }
 var problem error
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if problem!=nil{return false}
  switch x:=n.(type){
  case *ast.LabeledStmt:problem=fmt.Errorf("unsupported owner construction branch bypass");return false
  case *ast.BranchStmt:if x.Tok==token.GOTO{problem=fmt.Errorf("unsupported owner construction branch bypass");return false}
  case *ast.Ident:
   obj:=pkg.Info.Uses[x]
   if obj==local&&x!=value&&!allowedLHS[x]{problem=fmt.Errorf("projected pointer local has another write/read/address/escape");return false}
   if obj==owner{
    if x==final.Results[0]{return true}
    if out.CallbackStorage!=nil{problem=fmt.Errorf("multiple source owner pre-return uses");return false}
    proof,e:=typedIRArchivedProjectedOwnerCallbackStorageFor(p,pkg,decl,ownerIndex,literal,owner,projection.shape.field,projection.SourceGuard.Closed.variable,projection.SourceGuard.Load.origin,x,parents)
    if e!=nil{problem=e;return false}
    out.CallbackStorage=proof
   }
   if v,ok:=obj.(*types.Var);ok&&cleanup[v]!=nil{
    call,ok:=parents.parent[x].(*ast.CallExpr);if !ok||call.Fun!=x{problem=fmt.Errorf("cleanup function value is not a direct local call");return false}
   }
  case *ast.ReturnStmt:
   if x==final{return true}
   for n:=ast.Node(x);n!=nil;n=parents.parent[n]{if _,ok:=n.(*ast.FuncLit);ok{return true}}
   nilOwner:=len(x.Results)==2&&typedIROwnedLifecycleNil(pkg.Info,x.Results[0])
   if len(x.Results)==1{
    call,ok:=ast.Unparen(x.Results[0]).(*ast.CallExpr);if ok{
     id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if ok{v,_:=pkg.Info.Uses[id].(*types.Var);nilOwner=cleanup[v]!=nil}
    }
   }
   if !nilOwner{problem=fmt.Errorf("another outer source constructor return could carry nonnil owner");return false}
   site,e:=typedIRArchivedProjectedOwnerSourceSite(p,file,row.ID,"other_exact_nil_owner_source_return","",x);if e!=nil{problem=e;return false};out.NilOwnerReturns=append(out.NilOwnerReturns,site)
  }
  return problem==nil
 })
 if problem!=nil{return nil,problem}
 if neutral{if err:=p.checkSourceSnapshot();err!=nil{return nil,err}}else if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 return out,nil
}
