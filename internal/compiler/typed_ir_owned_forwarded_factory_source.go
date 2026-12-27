package compiler

// Checked forwarded interface-factory source only. This does not grant
// an implementation of the source's atomic guard, dynamic class exclusion,
// returned handle lifetime, hand lower, error identity, or concurrent use.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
)

type typedIROwnedForwardedFactoryCandidate struct {
    Declaration string `json:"declaration"`
    SourceABI string `json:"source_abi"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    ForwardedDeclaration string `json:"forwarded_declaration"`
    ForwardedBodySHA256 string `json:"forwarded_body_sha256"`
    Field string `json:"field"`
    FieldOrdinal int `json:"field_ordinal"`
    ArgumentOrdinals []int `json:"argument_ordinals"`
    PublicInterface string `json:"public_interface"`
    LowerInterface string `json:"lower_interface"`
    Guard *typedIROwnedAtomicGuard `json:"source_guard"`
    Factory *typedIROwnedV11FactorySourceObservation `json:"factory_alternatives"`
    ForwardSpan IRSpan `json:"forward_span"`
    ForwardSHA256 string `json:"forward_sha256"`
    CandidateABI string `json:"candidate_abi"`
    NeedsIndependentOwnerGuard bool `json:"needs_independent_owner_guard"`
    NeedsIndependentFactoryAdmission bool `json:"needs_independent_factory_admission"`
    NeedsIndependentLiveParentChild bool `json:"needs_independent_live_parent_child"`
    NeedsIndependentErrorIdentity bool `json:"needs_independent_error_identity"`
}

func typedIROwnedForwardedFactorySourceFor(p *IRProgram, contract *typedIROwnedLifecycleContract, closed string, errorRoot, field *types.Var, lower *types.Func)(*typedIROwnedForwardedFactoryCandidate,error){
    fail:=func(reason string)(*typedIROwnedForwardedFactoryCandidate,error){return nil,fmt.Errorf("unproved checked forwarded interface factory: %s",reason)}
    if p==nil||contract==nil||contract.Mode!="derive_owned_interface"||contract.Owner==nil||contract.Origin==nil||contract.Derived==nil||
        field==nil||field.Embedded()||field.Exported()||lower==nil||errorRoot==nil{return fail("exact selected source owner, child, field, lower and error root")}
    now,err:=typedIROwnedLifecycleContractFor(p,contract.Owner,contract.Origin,contract.Mode,contract.Derived)
    if err!=nil{return nil,err}
    if now.ABI!=contract.ABI||now.Declaration.decl!=contract.Declaration.decl||now.Declaration.BodySHA256!=contract.Declaration.BodySHA256{
        return fail("different checked contract")
    }
    pkg,file,decl,err:=typedIROwnedLifecycleSource(p,now.Origin)
    if err!=nil{return nil,err}
    sig:=now.Origin.Type().(*types.Signature)
    bytesType:=types.NewSlice(types.Typ[types.Uint8])
    if len(decl.Body.List)!=2||sig.Params().Len()!=2||sig.Results().Len()!=2||now.Interface==nil||
        !types.Identical(sig.Params().At(0).Type(),bytesType)||!types.Identical(sig.Params().At(1).Type(),bytesType){
        return fail("exact guard and direct byte bounds forwarding shape")
    }
    guard,err:=typedIROwnedLifecycleAtomicGuardFor(p,now,closed,errorRoot)
    if err!=nil{return nil,err}
    ret,ok:=decl.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=2||!typedIROwnedLifecycleZero(pkg.Info,ret.Results[1],sig.Results().At(1).Type()){
        return fail("exact successful result and nil error")
    }
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2{return fail("one direct forwarded lower with two original arguments")}
    target,sel:=typedIROwnedFactoryTarget(pkg.Info,call)
    if target!=lower||sel==nil||target.Origin()!=target{return fail("different actual direct lower")}
    selected:=pkg.Info.Selections[sel]
    fieldExpr,ok:=ast.Unparen(sel.X).(*ast.SelectorExpr)
    if !ok||!typedIROwnedLifecycleLocal(pkg.Info,fieldExpr.X,sig.Recv()){return fail("different original receiver field path")}
    fieldSel:=pkg.Info.Selections[fieldExpr]
    st,ok:=now.Owner.Underlying().(*types.Struct)
    if !ok||fieldSel==nil||fieldSel.Kind()!=types.FieldVal||fieldSel.Obj()!=field||len(fieldSel.Index())!=1||
        !types.Identical(fieldSel.Recv(),sig.Recv().Type())||!types.Identical(pkg.Info.TypeOf(fieldExpr),field.Type()){
        return fail("different checked receiver field object")
    }
    idx:=fieldSel.Index()[0]
    if idx<0||idx>=st.NumFields()||st.Field(idx)!=field{return fail("different original owner field ordinal")}
    lsig,ok:=target.Type().(*types.Signature)
    if !ok||lsig.Recv()==nil||lsig.Variadic()||lsig.Params().Len()!=2||lsig.Results().Len()!=1||
        !types.Identical(lsig.Recv().Type(),field.Type())||selected==nil||selected.Kind()!=types.MethodVal||
        selected.Obj()!=target||len(selected.Index())!=1||!types.Identical(selected.Recv(),field.Type()){
        return fail("exact selected lower receiver and signature")
    }
    for j,arg:=range call.Args {
        if !types.Identical(lsig.Params().At(j).Type(),bytesType)||!typedIROwnedLifecycleLocal(pkg.Info,arg,sig.Params().At(j)){
            return fail("different ordered actual original byte bound formal")
        }
    }
    lowerResult:=lsig.Results().At(0).Type()
    publicResult:=sig.Results().At(0).Type()
    lowerIface,ok:=lowerResult.Underlying().(*types.Interface)
    if !ok||lowerIface.NumMethods()<=now.Interface.NumMethods()||!types.AssignableTo(lowerResult,publicResult)||
        !types.Identical(pkg.Info.TypeOf(call),lowerResult)||!types.Implements(types.NewPointer(now.Derived),lowerIface){
        return fail("exact wider checked lower interface assignable to public result")
    }
    lowerNode,err:=typedIROwnedFactoryNodeFor(p,lower)
    if err!=nil{return nil,err}
    factory,err:=typedIROwnedV11ObserveFactorySource(p,now.Origin,now.Derived)
    if err!=nil{return nil,err}
    if factory==nil||factory.Inventory==nil||factory.RootGate==nil||factory.Inventory.OwnershipAuthority||
        !factory.RequiresActualRuntimeRootClass||!factory.RequiresActualCursorLifetime||!factory.Inventory.RequiresRuntimeAlternativeExclusion{
        return fail("missing separate actual class/lifetime obligation")
    }
    span:=p.Span(file,ret)
    sha,err:=typedIRManualMaintenanceRegionSHA(p,file,ret)
    if err!=nil{return nil,err}
    // The checked named result objects and actual assignability establish
    // the projection; no executable ABI is granted to extra methods of
    // the wider interface. The public method/selected child ABI remains
    // in the existing lifecycle contract.
    publicNamed,ok:=types.Unalias(publicResult).(*types.Named);if !ok{return fail("exact named public interface")}
    publicID,ok:=typedIROwnedLifecycleNominal(publicNamed);if !ok{return fail("exact public interface identity")}
    lowerNamed,ok:=types.Unalias(lowerResult).(*types.Named);if !ok{return fail("exact named lower interface")}
    lowerID,ok:=typedIROwnedLifecycleNominal(lowerNamed);if !ok||lowerID==publicID{return fail("exact distinct lower interface identity")}
    raw,err:=json.Marshal([]any{"go2rust-checked-forwarded-interface-factory-source/v1",now.ABI,guard.ABISHA256,
        lowerNode.row.ID,lowerNode.row.BodySHA256,idx,[]int{0,1},publicID,lowerID})
    if err!=nil{return nil,err}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return &typedIROwnedForwardedFactoryCandidate{Declaration:now.Declaration.ID,SourceABI:now.ABI,
        DeclarationSHA256:now.Declaration.DeclarationSHA256,BodySHA256:now.Declaration.BodySHA256,
        ForwardedDeclaration:lowerNode.row.ID,ForwardedBodySHA256:lowerNode.row.BodySHA256,Field:field.Name(),FieldOrdinal:idx,
        ArgumentOrdinals:[]int{0,1},PublicInterface:publicID,
        LowerInterface:lowerID,Guard:guard,Factory:factory,
        ForwardSpan:span,ForwardSHA256:sha,CandidateABI:typedIRManualDigest(raw),NeedsIndependentOwnerGuard:true,
        NeedsIndependentFactoryAdmission:true,NeedsIndependentLiveParentChild:true,NeedsIndependentErrorIdentity:true},nil
}
