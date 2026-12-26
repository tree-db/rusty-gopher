package compiler

// Source-only first narrow owner-state projection: an original checked
// nil/closed guard followed by one direct forwarded method on an exact
// private pointer field belonging to the same owner. This constructs no
// terminal layout, hand provider, pointer, runtime or emission grant.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIRArchivedOwnerProjectionSite struct{
 Owner string `json:"declaration,omitempty"`
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 Kind string `json:"kind"`
 Target string `json:"checked_target,omitempty"`
}
type typedIRArchivedGuardedProjectedDelegateShape struct{
 receiver *types.Var
 field *types.Var
 child *types.Named
 method *types.Func
 fieldExpr *ast.SelectorExpr
 call *ast.CallExpr
 returns *ast.ReturnStmt
 index int
}
type typedIRArchivedGuardedOwnerProjectionSource struct{
 Status string `json:"status"`
 ParentDeclaration string `json:"parent_declaration"`
 ChildDeclaration string `json:"projected_child_declaration"`
 FieldName string `json:"projected_field"`
 FieldIndex int `json:"projected_field_index"`
 FieldType string `json:"checked_projected_pointer_type"`
 FieldSite typedIRArchivedOwnerProjectionSite `json:"actual_field_source"`
 DelegateSite typedIRArchivedOwnerProjectionSite `json:"actual_forwarded_call_source"`
 BytesDelegation *typedIRArchivedGuardedProjectedBytesSourceReceipt `json:"checked_original_bytes_error_delegation,omitempty"`
 SourceGuard *typedIROwnedAtomicGuard `json:"checked_original_nil_closed_guard"`
 RetirePrefix *typedIROwnedAtomicRetirePrefix `json:"checked_original_retirement_prefix"`
 AllFieldSites []typedIRArchivedOwnerProjectionSite `json:"all_original_checked_field_source_sites"`
 SequentialOnly bool `json:"sequential_only"`
 OwnershipAuthority bool `json:"ownership_authority"`
 source *IRProgram
 shape *typedIRArchivedGuardedProjectedDelegateShape
 bytesShape *typedIRArchivedGuardedProjectedBytesDelegateShape
 constructor *types.Func
 constructorField *ast.KeyValueExpr
 guardContract,retireContract *typedIROwnedLifecycleContract
}

// Actual Go type and AST objects are passed in, never synthesized from
// identifier spelling. This pure checked shape helper does not prove
// the guard or constructor; those exact joins are required separately.
func typedIRArchivedGuardedProjectedDelegateShapeFor(info *types.Info,decl *ast.FuncDecl,origin *types.Func,guard *ast.IfStmt,
 field *types.Var,child *types.Named,target *types.Func)(*typedIRArchivedGuardedProjectedDelegateShape,error){
 fail:=func(reason string)(*typedIRArchivedGuardedProjectedDelegateShape,error){return nil,fmt.Errorf("unproved original checked guarded projected delegation: %s",reason)}
 if info==nil||decl==nil||decl.Name==nil||origin==nil||info.Defs[decl.Name]!=origin||origin.Origin()!=origin||
 guard==nil||decl.Body==nil||len(decl.Body.List)!=2||decl.Body.List[0]!=guard||field==nil||field.Exported()||field.Embedded()||
 child==nil||target==nil||target.Pkg()==nil||target.Origin()!=target{return fail("exact checked source declaration and explicit selected field/method")}
 sig,ok:=origin.Type().(*types.Signature);if !ok||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail("actual original nongeneric pointer receiver")}
 parent,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return fail("actual source pointer receiver")}
 named,ok:=parent.Elem().(*types.Named);if !ok{return fail("actual named source owner")}
 record,ok:=named.Underlying().(*types.Struct);if !ok{return fail("actual checked owner record")}
 if !types.Identical(field.Type(),types.NewPointer(child)){return fail("actual exact projected nominal pointer field")}
 childSig,ok:=target.Type().(*types.Signature);if !ok||childSig.Recv()==nil||!types.Identical(childSig.Recv().Type(),field.Type())||
 childSig.Variadic()||typedIRParamLen(childSig.TypeParams())!=0||typedIRParamLen(childSig.RecvTypeParams())!=0||
 !types.Identical(sig.Params(),childSig.Params())||!types.Identical(sig.Results(),childSig.Results())||sig.Params().Len()==0||
 sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||
 !types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type()){
  return fail("actual equal forwarded checked signature and bool/error result")
 }
 ret,ok:=decl.Body.List[1].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("sole source forwarded result tuple")}
 call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=sig.Params().Len()||info.TypeOf(call)==nil||!types.Identical(info.TypeOf(call),sig.Results()){return fail("actual direct forwarded call and tuple")}
 methodExpr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual selected direct method")}
 methodSelection:=info.Selections[methodExpr];exact:=types.NewMethodSet(field.Type()).Lookup(target.Pkg(),target.Name())
 if methodSelection==nil||methodSelection.Kind()!=types.MethodVal||len(methodSelection.Index())!=1||methodSelection.Obj()!=target||
 exact==nil||exact.Obj()!=target||!types.Identical(methodSelection.Recv(),field.Type()){return fail("exact checked projected target method selection")}
 fieldExpr,ok:=ast.Unparen(methodExpr.X).(*ast.SelectorExpr);if !ok||!typedIROwnedLifecycleLocal(info,fieldExpr.X,sig.Recv()){return fail("same actual source receiver field")}
 selection:=info.Selections[fieldExpr]
 if selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=field||len(selection.Index())!=1||!types.Identical(selection.Recv(),sig.Recv().Type()){return fail("exact private field selection without promotion")}
 index:=selection.Index()[0];if index<0||index>=record.NumFields()||record.Field(index)!=field{return fail("actual checked owner field ordinal")}
 for i,arg:=range call.Args{
  if !typedIROwnedLifecycleLocal(info,arg,sig.Params().At(i))||!types.Identical(info.TypeOf(arg),childSig.Params().At(i).Type()){return fail("unchanged exact forwarded source formal order")}
 }
 return &typedIRArchivedGuardedProjectedDelegateShape{sig.Recv(),field,child,target,fieldExpr,call,ret,index},nil
}

// Every checked field object use inside its actual owning source package
// is accounted for. A single keyed source construction is recorded,
// and other direct method consumers stay explicit (not execution or
// equivalence grants). Any field store, address, raw read, method-value
// escape, promoted use or unknown nested use refuses.
func typedIRArchivedGuardedOwnerFieldInventory(source *IRProgram,pkg *Package,constructor *types.Func,shape *typedIRArchivedGuardedProjectedDelegateShape)(
 []typedIRArchivedOwnerProjectionSite,*ast.KeyValueExpr,error){
 fail:=func(reason string)([]typedIRArchivedOwnerProjectionSite,*ast.KeyValueExpr,error){return nil,nil,fmt.Errorf("unproved original projected owner field inventory: %s",reason)}
 if source==nil||pkg==nil||pkg.Info==nil||shape==nil||constructor==nil||constructor.Pkg()!=pkg.Type{return fail("exact original source package and constructor")}
 _,_,ctor,err:=typedIROwnedLifecycleSource(source,constructor);if err!=nil{return nil,nil,err}
 rows:=[]typedIRArchivedOwnerProjectionSite{};var initialized *ast.KeyValueExpr;found:=0
 for _,file:=range pkg.Files{
  fid:=source.fileIDs[file];if fid==0||int(fid)>=len(source.Files)||source.Files[fid].AST!=file{return fail("actual original checked source file")}
  parents:=typedIRDiagnosticParents(file)
  if len(parents.ambiguous)!=0{return fail("ambiguous actual source AST parent relation")}
  var problem error
  ast.Inspect(file,func(n ast.Node)bool{
   if problem!=nil{return false}
   id,ok:=n.(*ast.Ident);if !ok||pkg.Info.Uses[id]!=shape.field{return true}
   site:=typedIRArchivedOwnerProjectionSite{};var sourceNode ast.Node=id
   enclosing:=func(node ast.Node)(*ast.FuncDecl,error){
    for x:=node;x!=nil;x=parents.parent[x]{
     if _,ok:=x.(*ast.FuncLit);ok{return nil,fmt.Errorf("projected field captured in nested closure")}
     if d,ok:=x.(*ast.FuncDecl);ok{return d,nil}
    }
    return nil,fmt.Errorf("projected field without actual source declaration")
   }
   declaration,e:=enclosing(id);if e!=nil{problem=e;return false}
   f,_:=pkg.Info.Defs[declaration.Name].(*types.Func);if f==nil{problem=fmt.Errorf("projected source field declaration");return false}
   row,e:=typedIRDiagnosticDeclarationFor(source,fid,declaration);if e!=nil{problem=e;return false};site.Owner=row.ID
   switch use:=parents.parent[id].(type){
   case *ast.KeyValueExpr:
    literal,ok:=parents.parent[use].(*ast.CompositeLit)
    recv:=shape.receiver.Type().(*types.Pointer)
    if !ok||use.Key!=id||declaration!=ctor||f!=constructor||initialized!=nil||!types.Identical(pkg.Info.TypeOf(literal),recv.Elem())||
     !types.Identical(pkg.Info.TypeOf(use.Value),shape.field.Type()){problem=fmt.Errorf("different exact constructor keyed projected field");return false}
    initialized=use;sourceNode=use;site.Kind="exact_original_constructor_field_initializer"
   case *ast.SelectorExpr:
    selection:=pkg.Info.Selections[use]
    methodExpr,ok:=parents.parent[use].(*ast.SelectorExpr)
    if !ok||use.Sel!=id||selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=shape.field||
     len(selection.Index())!=1||selection.Index()[0]!=shape.index||!types.Identical(selection.Recv(),shape.receiver.Type())||methodExpr.X!=use{problem=fmt.Errorf("unsupported projected field write/address/raw or indirect use");return false}
    sig,_:=f.Type().(*types.Signature)
    if sig==nil||sig.Recv()==nil||!typedIROwnedLifecycleLocal(pkg.Info,use.X,sig.Recv()){problem=fmt.Errorf("projected field is not the actual checked owner receiver");return false}
    call,ok:=parents.parent[methodExpr].(*ast.CallExpr);methodSelection:=pkg.Info.Selections[methodExpr]
    if !ok||call.Fun!=methodExpr||methodSelection==nil||methodSelection.Kind()!=types.MethodVal||len(methodSelection.Index())!=1||
     !types.Identical(methodSelection.Recv(),shape.field.Type()){problem=fmt.Errorf("unsupported projected field method value or promoted use");return false}
    target,ok:=methodSelection.Obj().(*types.Func);if !ok||target.Origin()!=target{problem=fmt.Errorf("different projected field actual checked method");return false}
    exact:=types.NewMethodSet(shape.field.Type()).Lookup(target.Pkg(),target.Name())
    if exact==nil||exact.Obj()!=target{problem=fmt.Errorf("different actual projected source method selection");return false}
    if use==shape.fieldExpr{
     if call!=shape.call||target!=shape.method{problem=fmt.Errorf("different exact selected projected call");return false}
     found++;site.Kind="exact_selected_guarded_projected_delegation"
    }else{site.Kind="other_original_direct_field_method_source_unresolved"}
    site.Target=target.FullName();sourceNode=call
   default:problem=fmt.Errorf("unclassified projected field reference");return false
   }
   site.Span=source.Span(fid,sourceNode);site.SHA256,e=typedIRManualMaintenanceRegionSHA(source,fid,sourceNode)
   if e!=nil{problem=e;return false}
   rows=append(rows,site);return true
  })
  if problem!=nil{return nil,nil,problem}
 }
 if initialized==nil||found!=1{return fail("unique actual constructor field initializer and selected projection")}
 sort.Slice(rows,func(i,j int)bool{if rows[i].Span.File!=rows[j].Span.File{return rows[i].Span.File<rows[j].Span.File};return rows[i].Span.Start<rows[j].Span.Start})
 return rows,initialized,nil
}

func typedIRArchivedGuardedOwnerProjectionSourceFor(source *IRProgram,guardContract,retireContract *typedIROwnedLifecycleContract,
 closedField,mutexField string,closedRoot *types.Var,constructor *types.Func,projectedField *types.Var,
 child *types.Named,target *types.Func)(*typedIRArchivedGuardedOwnerProjectionSource,error){
 return typedIRArchivedGuardedOwnerProjectionSourceCore(source,guardContract,retireContract,closedField,mutexField,closedRoot,constructor,projectedField,child,target,false)
}

func typedIRNeutralGuardedOwnerProjectionSourceFor(source *IRProgram,guardContract,retireContract *typedIROwnedLifecycleContract,
 closedField,mutexField string,closedRoot *types.Var,constructor *types.Func,projectedField *types.Var,
 child *types.Named,target *types.Func)(*typedIRArchivedGuardedOwnerProjectionSource,error){
 return typedIRArchivedGuardedOwnerProjectionSourceCore(source,guardContract,retireContract,closedField,mutexField,closedRoot,constructor,projectedField,child,target,true)
}

func typedIRArchivedGuardedOwnerBytesProjectionSourceFor(source *IRProgram,guardContract,retireContract *typedIROwnedLifecycleContract,
 closedField,mutexField string,closedRoot *types.Var,constructor *types.Func,projectedField *types.Var,
 child *types.Named,target *types.Func,missing *types.Var,canonicalIs *types.Func,neutral bool)(*typedIRArchivedGuardedOwnerProjectionSource,error){
 return typedIRArchivedGuardedOwnerProjectionSourceCore(source,guardContract,retireContract,closedField,mutexField,closedRoot,constructor,projectedField,child,target,neutral,&typedIRArchivedGuardedProjectedBytesSpec{missing:missing,canonicalIs:canonicalIs})
}
func typedIRArchivedGuardedOwnerProjectionSourceCore(source *IRProgram,guardContract,retireContract *typedIROwnedLifecycleContract,
 closedField,mutexField string,closedRoot *types.Var,constructor *types.Func,projectedField *types.Var,
 child *types.Named,target *types.Func,neutral bool,bytesSpecs ...*typedIRArchivedGuardedProjectedBytesSpec)(*typedIRArchivedGuardedOwnerProjectionSource,error){
 fail:=func(reason string)(*typedIRArchivedGuardedOwnerProjectionSource,error){return nil,fmt.Errorf("unproved original guarded owner projection source: %s",reason)}
 if source==nil||guardContract==nil||retireContract==nil||guardContract.Owner!=retireContract.Owner||
 guardContract.Origin==nil||retireContract.Origin==nil||guardContract.Origin==retireContract.Origin{return fail("same exact original selected owner and retirement contracts")}
 if len(bytesSpecs)>1||len(bytesSpecs)==1&&bytesSpecs[0]==nil{return fail("one exact distinct bytes delegation source scope")}
 var bytesSpec *typedIRArchivedGuardedProjectedBytesSpec
 if len(bytesSpecs)==1{bytesSpec=bytesSpecs[0]}
 var guard *typedIROwnedAtomicGuard
 var retire *typedIROwnedAtomicRetirePrefix
 var err error
 if neutral{
  if source.ownedV7!=nil||source.archiveSource!=nil||source.manualPlan!=nil||source.archiveDisposableTerminal!=nil||source.archiveStartupPreview!=nil{return fail("distinct ordinary neutral source registry")}
  if bytesSpec!=nil{guard,err=typedIROwnedLifecycleAtomicProjectedGeneratedBytesGuardFor(source,guardContract,closedField,closedRoot,false)}else{guard,err=typedIROwnedLifecycleAtomicNeutralProjectedGeneratedGuardFor(source,guardContract,closedField,closedRoot)}
  if err==nil{retire,err=typedIROwnedLifecycleAtomicRetirePrefixFor(source,retireContract,closedField,mutexField)}
 }else{
  if bytesSpec!=nil{guard,err=typedIROwnedLifecycleAtomicProjectedGeneratedBytesGuardFor(source,guardContract,closedField,closedRoot,true)}else{guard,err=typedIROwnedLifecycleAtomicArchivedProjectedGeneratedGuardFor(source,guardContract,closedField,closedRoot)}
  if err==nil{retire,err=typedIROwnedLifecycleAtomicRetirePrefixForArchiveSource(source,retireContract,closedField,mutexField)}
 }
 if err!=nil{return nil,err}
 if guard==nil||retire==nil||guard.Closed.variable!=retire.Closed.variable||!guard.RequiresSequentialCaller||!retire.RequiresSequentialCaller||retire.CleanupAuthority{return fail("same actual source-only atomic Load/Swap retirement field")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(source,guardContract.Origin);if err!=nil{return nil,err}
 var shape *typedIRArchivedGuardedProjectedDelegateShape
 var bytesShape *typedIRArchivedGuardedProjectedBytesDelegateShape
 var bytesReceipt *typedIRArchivedGuardedProjectedBytesSourceReceipt
 if bytesSpec!=nil{
  // Canonical errors package must be the actual selected compiler
  // object, not merely a user package with the same name or signature.
  canonical,e:=source.Compiler.ext.Import("errors");if e!=nil{return nil,e}
  if canonical==nil||canonical.Scope().Lookup("Is")!=bytesSpec.canonicalIs{return fail("actual canonical errors.Is source object")}
  bytesShape,err=typedIRArchivedGuardedProjectedBytesDelegateShapeFor(pkg.Info,decl,guardContract.Origin,guard.guard,projectedField,child,target,bytesSpec)
  if err!=nil{return nil,err};shape=bytesShape.base
  bytesReceipt,err=typedIRArchivedGuardedProjectedBytesReceiptFor(source,file,guardContract.Declaration.ID,bytesShape);if err!=nil{return nil,err}
 }else{shape,err=typedIRArchivedGuardedProjectedDelegateShapeFor(pkg.Info,decl,guardContract.Origin,guard.guard,projectedField,child,target);if err!=nil{return nil,err}}
 rows,init,err:=typedIRArchivedGuardedOwnerFieldInventory(source,pkg,constructor,shape);if err!=nil{return nil,err}
 targetPkg,targetFile,targetDecl,err:=typedIROwnedLifecycleSource(source,target);if err!=nil{return nil,err}
 targetRow,err:=typedIRDiagnosticDeclarationFor(source,targetFile,targetDecl);if err!=nil||targetPkg.Type!=target.Pkg(){return fail("actual original projected method body")}
 fieldSHA,err:=typedIRManualMaintenanceRegionSHA(source,file,shape.fieldExpr);if err!=nil{return nil,err}
 callSHA,err:=typedIRManualMaintenanceRegionSHA(source,file,shape.call);if err!=nil{return nil,err}
 status:="actual_original_guarded_owner_projection_source_candidate_no_authority"
 if neutral{
  if err:=source.checkSourceSnapshot();err!=nil{return nil,err}
  status="actual_neutral_guarded_owner_projection_source_candidate_no_authority"
 }else if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 return &typedIRArchivedGuardedOwnerProjectionSource{Status:status,ParentDeclaration:guardContract.Declaration.ID,
 ChildDeclaration:targetRow.ID,FieldName:projectedField.Name(),FieldIndex:shape.index,FieldType:typedIRDiagnosticTypeDisplay(projectedField.Type()),
 FieldSite:typedIRArchivedOwnerProjectionSite{Owner:guardContract.Declaration.ID,Span:source.Span(file,shape.fieldExpr),SHA256:fieldSHA,Kind:"checked_projected_source_field"},
 DelegateSite:typedIRArchivedOwnerProjectionSite{Owner:guardContract.Declaration.ID,Span:source.Span(file,shape.call),SHA256:callSHA,Kind:"checked_direct_projected_method",Target:targetRow.ID},
 BytesDelegation:bytesReceipt,SourceGuard:guard,RetirePrefix:retire,AllFieldSites:rows,SequentialOnly:true,source:source,shape:shape,bytesShape:bytesShape,constructor:constructor,constructorField:init,
 guardContract:guardContract,retireContract:retireContract},nil
}
