package compiler

// Source-only checked bytes/error owner delegation. The nil/closed
// guard, exact owner field and constructor lifetime are shared with the
// checked bool/error projection; the original missing normalization
// is distinct and must subsequently rejoin its actual CFG and stock
// canonical errors.Is provider in the same final registry.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

type typedIRArchivedGuardedProjectedBytesSpec struct{
 missing *types.Var
 canonicalIs *types.Func
}
type typedIRArchivedGuardedProjectedBytesDelegateShape struct{
 base *typedIRArchivedGuardedProjectedDelegateShape
 spec *typedIRArchivedGuardedProjectedBytesSpec
 assignment *ast.AssignStmt
 value,errorValue *types.Var
 errorGuard,missingGuard *ast.IfStmt
 missingCall *ast.CallExpr
 missingReturn,errorReturn,successReturn *ast.ReturnStmt
}
type typedIRArchivedGuardedProjectedBytesSourceReceipt struct{
 Status string `json:"status"`
 MissingGlobal string `json:"actual_checked_missing_error_global"`
 CanonicalIs string `json:"actual_checked_canonical_error_operation"`
 Assignment typedIRArchivedOwnerProjectionSite `json:"actual_forwarded_tuple_assignment"`
 ErrorGuard typedIRArchivedOwnerProjectionSite `json:"actual_error_nonnil_guard"`
 MissingCall typedIRArchivedOwnerProjectionSite `json:"actual_canonical_missing_call"`
 MissingReturn typedIRArchivedOwnerProjectionSite `json:"actual_missing_nil_return"`
 ErrorReturn typedIRArchivedOwnerProjectionSite `json:"actual_other_error_return"`
 SuccessReturn typedIRArchivedOwnerProjectionSite `json:"actual_success_bytes_return"`
 ExecutionAuthority bool `json:"execution_authority"`
}
func typedIRArchivedGuardedProjectedBytesDelegateShapeFor(info *types.Info,decl *ast.FuncDecl,origin *types.Func,guard *ast.IfStmt,
 field *types.Var,child *types.Named,target *types.Func,spec *typedIRArchivedGuardedProjectedBytesSpec)(*typedIRArchivedGuardedProjectedBytesDelegateShape,error){
 fail:=func(reason string)(*typedIRArchivedGuardedProjectedBytesDelegateShape,error){return nil,fmt.Errorf("unproved actual checked guarded bytes delegation: %s",reason)}
 if info==nil||decl==nil||decl.Name==nil||origin==nil||info.Defs[decl.Name]!=origin||origin.Origin()!=origin||
 guard==nil||decl.Body==nil||len(decl.Body.List)!=4||decl.Body.List[0]!=guard||field==nil||field.Exported()||field.Embedded()||
 child==nil||target==nil||target.Pkg()==nil||target.Origin()!=target||spec==nil||spec.missing==nil||spec.canonicalIs==nil{return fail("exact source declarations, guard and explicit missing role")}
 byteType,errorType:=types.NewSlice(types.Typ[types.Uint8]),types.Universe.Lookup("error").Type()
 sig,ok:=origin.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail("actual original nongeneric pointer receiver")}
 ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return fail("actual original pointer owner type")}
 parent,ok:=ptr.Elem().(*types.Named);if !ok{return fail("actual original named owner type")}
 record,ok:=parent.Underlying().(*types.Struct);if !ok||!types.Identical(field.Type(),types.NewPointer(child)){return fail("actual owner record and exact projected child pointer")}
 childSig,ok:=target.Type().(*types.Signature)
 if !ok||childSig.Recv()==nil||!types.Identical(childSig.Recv().Type(),field.Type())||childSig.Variadic()||
 typedIRParamLen(childSig.TypeParams())!=0||typedIRParamLen(childSig.RecvTypeParams())!=0||
 !types.Identical(sig.Params(),childSig.Params())||!types.Identical(sig.Results(),childSig.Results())||
 sig.Params().Len()!=1||!types.Identical(sig.Params().At(0).Type(),byteType)||sig.Results().Len()!=2||
 !types.Identical(sig.Results().At(0).Type(),byteType)||!types.Identical(sig.Results().At(1).Type(),errorType){return fail("same checked byte-slice/error delegation ABI")}
 missing:=spec.missing
 if missing.Pkg()!=target.Pkg()||missing.Parent()!=target.Pkg().Scope()||target.Pkg().Scope().Lookup(missing.Name())!=missing||
 !types.Identical(missing.Type(),errorType){return fail("actual checked original projected child singleton role")}
 is:=spec.canonicalIs
 isSig,ok:=is.Type().(*types.Signature)
 if is.Pkg()==nil||is.Pkg().Path()!="errors"||is.Pkg().Scope().Lookup("Is")!=is||is.Origin()!=is||
 !ok||isSig.Recv()!=nil||isSig.Variadic()||typedIRParamLen(isSig.TypeParams())!=0||isSig.Params().Len()!=2||isSig.Results().Len()!=1||
 !types.Identical(isSig.Params().At(0).Type(),errorType)||!types.Identical(isSig.Params().At(1).Type(),errorType)||!types.Identical(isSig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("exact checked canonical errors.Is operation identity")}
 assign,ok:=decl.Body.List[1].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=2||len(assign.Rhs)!=1{return fail("actual sole forwarded tuple local assignment")}
 vid,vok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident);eid,eok:=ast.Unparen(assign.Lhs[1]).(*ast.Ident)
 if !vok||!eok{return fail("actual unique byte/error tuple local identifiers")}
 value,vok:=info.Defs[vid].(*types.Var);errValue,eok:=info.Defs[eid].(*types.Var)
 if !vok||!eok||value==errValue||!types.Identical(value.Type(),byteType)||!types.Identical(errValue.Type(),errorType){return fail("actual checked newly declared result locals")}
 call,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1||info.TypeOf(call)==nil||!types.Identical(info.TypeOf(call),sig.Results())||!typedIROwnedLifecycleLocal(info,call.Args[0],sig.Params().At(0)){return fail("actual unchanged checked key and forwarded tuple call")}
 methodExpr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual direct projected method selector")}
 methodSel:=info.Selections[methodExpr];methodSet:=types.NewMethodSet(field.Type()).Lookup(target.Pkg(),target.Name())
 if methodSel==nil||methodSel.Kind()!=types.MethodVal||len(methodSel.Index())!=1||methodSel.Obj()!=target||
 methodSet==nil||methodSet.Obj()!=target||!types.Identical(methodSel.Recv(),field.Type()){return fail("exact checked projected child method selection")}
 fieldExpr,ok:=ast.Unparen(methodExpr.X).(*ast.SelectorExpr)
 if !ok||!typedIROwnedLifecycleLocal(info,fieldExpr.X,sig.Recv()){return fail("actual same source owner field")}
 sel:=info.Selections[fieldExpr]
 if sel==nil||sel.Kind()!=types.FieldVal||sel.Obj()!=field||len(sel.Index())!=1||!types.Identical(sel.Recv(),sig.Recv().Type()){return fail("exact unpromoted owner field")}
 index:=sel.Index()[0];if index<0||index>=record.NumFields()||record.Field(index)!=field{return fail("actual checked owner field ordinal")}
 outer,ok:=decl.Body.List[2].(*ast.IfStmt)
 if !ok||outer.Init!=nil||outer.Else!=nil||outer.Body==nil||len(outer.Body.List)!=2{return fail("actual error nonnil branch and two terminal alternatives")}
 cond,ok:=ast.Unparen(outer.Cond).(*ast.BinaryExpr)
 if !ok||cond.Op!=token.NEQ||!typedIROwnedLifecycleLocal(info,cond.X,errValue)||!typedIROwnedLifecycleNil(info,cond.Y){return fail("actual direct nonnil error slot condition")}
 inner,ok:=outer.Body.List[0].(*ast.IfStmt)
 if !ok||inner.Init!=nil||inner.Else!=nil||inner.Body==nil||len(inner.Body.List)!=1{return fail("actual checked missing condition and sole nil return")}
 check,ok:=ast.Unparen(inner.Cond).(*ast.CallExpr)
 if !ok||check.Ellipsis.IsValid()||len(check.Args)!=2||!typedIROwnedLifecycleLocal(info,check.Args[0],errValue){return fail("actual checked error and singleton canonical comparison")}
 targetObj,_,_,_:=typedIRArchiveDiagnosticCallObject(info,check.Fun)
 if targetObj!=is{return fail("actual exact canonical errors.Is call")}
 // The original singleton is a package global, possibly selected
 // through the checked imported package selector, never a text match.
 missingArg:=ast.Unparen(check.Args[1]);var missingObj types.Object
 switch a:=missingArg.(type){case *ast.Ident:missingObj=info.Uses[a];case *ast.SelectorExpr:if info.Selections[a]==nil{missingObj=info.Uses[a.Sel]}}
 if missingObj!=missing||info.TypeOf(missingArg)==nil||!types.Identical(info.TypeOf(missingArg),errorType){return fail("actual same original missing singleton argument")}
 missingReturn,mok:=inner.Body.List[0].(*ast.ReturnStmt)
 errorReturn,eok:=outer.Body.List[1].(*ast.ReturnStmt)
 successReturn,sok:=decl.Body.List[3].(*ast.ReturnStmt)
 if !mok||!eok||!sok||len(missingReturn.Results)!=2||len(errorReturn.Results)!=2||len(successReturn.Results)!=2||
 !typedIROwnedLifecycleNil(info,missingReturn.Results[0])||!typedIROwnedLifecycleNil(info,missingReturn.Results[1])||
 !typedIROwnedLifecycleNil(info,errorReturn.Results[0])||!typedIROwnedLifecycleLocal(info,errorReturn.Results[1],errValue)||
 !typedIROwnedLifecycleLocal(info,successReturn.Results[0],value)||!typedIROwnedLifecycleNil(info,successReturn.Results[1]){return fail("actual nil missing, original other error and successful bytes returns")}
 base:=&typedIRArchivedGuardedProjectedDelegateShape{sig.Recv(),field,child,target,fieldExpr,call,successReturn,index}
 return &typedIRArchivedGuardedProjectedBytesDelegateShape{base:base,spec:spec,assignment:assign,value:value,errorValue:errValue,errorGuard:outer,missingGuard:inner,missingCall:check,missingReturn:missingReturn,errorReturn:errorReturn,successReturn:successReturn},nil
}
func typedIRArchivedGuardedProjectedBytesReceiptFor(p *IRProgram,file IRFileID,owner string,shape *typedIRArchivedGuardedProjectedBytesDelegateShape)(*typedIRArchivedGuardedProjectedBytesSourceReceipt,error){
 if p==nil||shape==nil||shape.spec==nil{return nil,fmt.Errorf("missing actual projected bytes source shape")}
 out:=&typedIRArchivedGuardedProjectedBytesSourceReceipt{Status:"actual_checked_forwarded_bytes_missing_source_only_no_execution_authority",MissingGlobal:typedIRArchiveDiagnosticGlobalID(shape.spec.missing),CanonicalIs:shape.spec.canonicalIs.FullName()}
 if out.MissingGlobal==""{return nil,fmt.Errorf("missing actual original singleton source identity")}
 rows:=[]struct{dest *typedIRArchivedOwnerProjectionSite;kind string;node ast.Node}{
  {&out.Assignment,"exact_forwarded_bytes_error_pair",shape.assignment},{&out.ErrorGuard,"exact_nonnil_error_guard",shape.errorGuard},
  {&out.MissingCall,"exact_canonical_missing_operation",shape.missingCall},{&out.MissingReturn,"exact_missing_nil_pair",shape.missingReturn},
  {&out.ErrorReturn,"exact_original_other_error",shape.errorReturn},{&out.SuccessReturn,"exact_forwarded_success_bytes",shape.successReturn},
 }
 for _,r:=range rows{site,e:=typedIRArchivedProjectedOwnerSourceSite(p,file,owner,r.kind,"",r.node);if e!=nil{return nil,e};*r.dest=site}
 return out,nil
}
