package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "io"
    "reflect"
)

// A fresh checked source-only author result. This is intentionally not an
// installable v11 manifest, active library/owner transaction or asset grant.
type typedIROwnedBoolObserverFreshProfile struct {
    Schema string
    IntentSHA256 string
    AuthoredSource typedIROwnedV11Manifest
    AuthoredSourceSHA256 string
    SourceReport *typedIROwnedV11AuthorReport
    Rows []typedIROwnedBoolObserverFreshProfileRow
    Candidate *typedIROwnedBoolObserverPromotion
    CompleteHandAssetVerification bool
    ExecutableOwnerAdmission bool
}

type typedIROwnedBoolObserverFreshProfileRow struct {
    Source typedIROwnedV11AdapterSpec
    Disposition string
    CandidateGeneratedABI string
    IndependentSnapshotABI string
    Active bool
}

// The original intent determines the allowed source descriptor change:
// fill the two nominal TypeSpec pins, actual ABI pins, and checked error
// root pins. No retained row may disappear, be renamed or reclassified.
func typedIROwnedBoolObserverFreshProfileRows(intent,authored typedIROwnedV11Manifest,
    report *typedIROwnedV11AuthorReport, promotion *typedIROwnedBoolObserverPromotion) ([]typedIROwnedBoolObserverFreshProfileRow,error) {
    fail:=func(detail string)([]typedIROwnedBoolObserverFreshProfileRow,error){return nil,fmt.Errorf("unproved fresh observer source profile: %s",detail)}
    if report==nil||report.Schema!="go2rust-owned-archive-cut-author-report/v1"||len(report.Refusals)!=0||
        len(intent.Adapters)==0||len(authored.Adapters)!=len(intent.Adapters)||len(report.Operations)!=len(authored.Adapters)||
        len(authored.ErrorRoots)!=len(intent.ErrorRoots)||promotion==nil||promotion.Generated==nil||
        !promotion.PriorAuthoredIntent||!promotion.OriginalGeneratedCandidate||promotion.OldOriginalHandExecutable||
        !promotion.NeedsIndependentAuthoredOwnerAdmission||promotion.SnapshotProvider.HasOriginalGoDeclaration||
        !promotion.SnapshotProvider.NeedsIndependentLiveOwnerSnapshot{return fail("actual source author and candidate receipts")}
    raw,err:=json.MarshalIndent(authored,"","  ");if err!=nil{return nil,err}
    raw=append(raw,'\n')
    if report.ManifestSHA256!=typedIRManualDigest(raw){return fail("exact authored source descriptor digest")}
    if _,err=typedIROwnedV11Decode(raw);err!=nil{return nil,err}
    // Compare all non-authorization inputs, not just the selected row.
    normalized:=authored
    normalized.Adapters=append([]typedIROwnedV11AdapterSpec(nil),authored.Adapters...)
    normalized.ErrorRoots=append([]typedIROwnedV7RootSpec(nil),authored.ErrorRoots...)
    if authored.Resource.TypeSHA256==""||authored.Child.TypeSHA256==""||
        !typedIROwnedV11Pinned(intent.Resource.TypeSHA256,authored.Resource.TypeSHA256)||
        !typedIROwnedV11Pinned(intent.Child.TypeSHA256,authored.Child.TypeSHA256){return fail("actual checked owner and child nominal source")}
    normalized.Resource.TypeSHA256=intent.Resource.TypeSHA256
    normalized.Child.TypeSHA256=intent.Child.TypeSHA256
    for j,r:=range authored.ErrorRoots{
        old:=intent.ErrorRoots[j]
        if r.DeclarationSHA256==""||r.RHSSHA256==""||
            !typedIROwnedV11Pinned(old.DeclarationSHA256,r.DeclarationSHA256)||
            !typedIROwnedV11Pinned(old.RHSSHA256,r.RHSSHA256){return fail("actual checked error root source")}
        normalized.ErrorRoots[j].DeclarationSHA256=old.DeclarationSHA256
        normalized.ErrorRoots[j].RHSSHA256=old.RHSSHA256
    }
    descriptors:=map[string]typedIROwnedArchiveLibraryOperation{}
    for _,d:=range append(append([]typedIROwnedArchiveLibraryOperation(nil),promotion.UnchangedPriorDescriptorCustody...),promotion.PriorDescriptor){
        if d.Declaration==""{return fail("prior descriptor identity")}
        if _,ok:=descriptors[d.Declaration];ok{return fail("duplicate prior descriptor identity")}
        descriptors[d.Declaration]=d
    }
    seen:=map[string]bool{}
    result:=make([]typedIROwnedBoolObserverFreshProfileRow,0,len(authored.Adapters))
    selected:=0
    for j,row:=range authored.Adapters{
        old:=intent.Adapters[j];obs:=report.Operations[j]
        if row.ID==""||seen[row.ID]||old.ABISHA256!=""||row.ABISHA256==""||
            obs.ID!=row.ID||obs.Owner!=row.Owner||obs.Function!=row.Function||obs.Status!="checked_source_abi_shape_only"||
            obs.Source==nil||obs.Detail!=""||obs.ABISHA256!=row.ABISHA256||obs.Source.ID!=row.ID||
            obs.Source.GoFile!=row.GoFile||obs.Source.GoSHA256!=row.GoSHA256||
            obs.Source.DeclarationSHA256!=row.DeclarationSHA256||obs.Source.BodySHA256!=row.BodySHA256{
            return fail("unique checked original operation source and ABI")
        }
        seen[row.ID]=true
        normalized.Adapters[j].ABISHA256=old.ABISHA256
        // Historical library rows are independently matched against the
        // newly checked source ABI, but their asset and runtime authority
        // are neither inferred here nor activated by this profile.
        d,had:=descriptors[row.ID]
        if row.Hand==""{
            if had||row.Mode!="generated_method"{return fail("unexpected prior hand descriptor on generated source row")}
        }else{
            if !had||d.Hand!=row.Hand||d.ABISHA256!=row.ABISHA256||!typedIROwnedArchiveLibraryOperationMode(row,d.StateAccess){return fail("different newly authored prior descriptor ABI or state access")}
            delete(descriptors,row.ID)
        }
        effective:=typedIROwnedBoolObserverFreshProfileRow{Source:row,Disposition:"retained_source_only_nonactivated"}
        if row.ID==promotion.Generated.Declaration{
            if !reflect.DeepEqual(row,promotion.PriorSource)||row.Hand==""||
                promotion.Generated.GeneratedABI==""||promotion.SnapshotProvider.SnapshotABI==""||
                promotion.Generated.GeneratedABI==row.ABISHA256||promotion.SnapshotProvider.SnapshotABI==row.ABISHA256||
                promotion.Generated.GeneratedABI==promotion.SnapshotProvider.SnapshotABI{return fail("exact selected generated ownership and independent snapshot ABI")}
            selected++
            effective.Disposition="generated_candidate_nonactivated"
            effective.CandidateGeneratedABI=promotion.Generated.GeneratedABI
            effective.IndependentSnapshotABI=promotion.SnapshotProvider.SnapshotABI
        }
        result=append(result,effective)
    }
    if selected!=1||len(descriptors)!=0||!reflect.DeepEqual(normalized,intent){return fail("complete unchanged retained source roster")}
    return result,nil
}

// Consume only the actual dedicated source-author graph (which returns
// before ordinary instance/lowering or emission). The tracked source
// intent's hand/cargo pins remain provenance, not verified asset custody.
func typedIROwnedBoolObserverFreshProfileFor(p *IRProgram,intentRaw []byte,
    priorRoster []typedIROwnedArchiveLibraryOperation, selectedID,wrapper,child,snapshot string,
    lower typedIROwnedBoolObserverLowerInput)(*typedIROwnedBoolObserverFreshProfile,*typedIROwnedV11AuthorReport,error){
    fail:=func(detail string)(*typedIROwnedBoolObserverFreshProfile,*typedIROwnedV11AuthorReport,error){return nil,nil,fmt.Errorf("unproved actual fresh observer source author: %s",detail)}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||
        p.archiveSource.graph==nil||p.archiveSource.graph.checker==nil||
        p.archiveSource.graph.checker.c!=p.Compiler||p.ownedV7!=nil||p.Entry!=0||len(p.Functions)!=0{return fail("exact non-emitting owned source author registry")}
    d:=json.NewDecoder(bytes.NewReader(intentRaw))
    if err:=typedIRManualJSONValue(d);err!=nil{return nil,nil,err}
    if _,err:=d.Token();err!=io.EOF{return fail("trailing exact source intent")}
    var intent,work typedIROwnedV11Manifest
    d=json.NewDecoder(bytes.NewReader(intentRaw));d.DisallowUnknownFields()
    if err:=d.Decode(&intent);err!=nil{return nil,nil,err}
    if err:=json.Unmarshal(intentRaw,&work);err!=nil{return nil,nil,err}
    if intent.Schema!=typedIROwnedV11Schema||intent.SourcePolicy!=typedIROwnedV11SourcePolicy{return fail("exact checked source intent policy")}
    authored,report:=typedIROwnedV11Author(p,work)
    if report==nil||len(report.Refusals)!=0{return nil,report,fmt.Errorf("fresh source author refused exact original operation or nominal")}
    raw,err:=json.MarshalIndent(authored,"","  ");if err!=nil{return nil,report,err}
    raw=append(raw,'\n');report.ManifestSHA256=typedIRManualDigest(raw)
    nominal,err:=typedIROwnedV11CheckedNamed(p,authored.Child.Package,authored.Child.Type);if err!=nil{return nil,report,err}
    var prior typedIROwnedV11AdapterSpec
    selected:=0
    for _,r:=range authored.Adapters{if r.ID==selectedID{prior=r;selected++}}
    if selected!=1||prior.Owner!="child"{return nil,report,fmt.Errorf("missing exact authored selected child source row")}
    sel:=types.NewMethodSet(types.NewPointer(nominal)).Lookup(nominal.Obj().Pkg(),prior.Function)
    if sel==nil||len(sel.Index())!=1{return nil,report,fmt.Errorf("missing exact authored selected direct child method")}
    origin,ok:=sel.Obj().(*types.Func);if !ok{return nil,report,fmt.Errorf("missing exact authored selected method object")}
    pkg:=p.SourcePackage(p.packageIDs[nominal.Obj().Pkg()])
    captured:=map[*ast.File][]byte{}
    if pkg==nil||pkg.Type!=nominal.Obj().Pkg(){return nil,report,fmt.Errorf("different checked selected child source package")}
    for _,f:=range pkg.Files{
        id:=p.fileIDs[f];if id==0||int(id)>=len(p.Files)||p.Files[id].AST!=f||p.Files[id].Package!=p.packageIDs[pkg.Type]{return nil,report,fmt.Errorf("different physical checked child parser source")}
        captured[f]=p.Files[id].Source
    }
    if lower.ExpectedOriginalHandSHA256!=authored.Resource.RustSHA256||typedIRManualDigest(lower.OriginalHand)!=authored.Resource.RustSHA256{return nil,report,fmt.Errorf("different actual authored original hand source digest")}
    promotion,err:=typedIROwnedBoolObserverPromotionFor(pkg,p.Compiler.fs,captured,p.Compiler.root,origin,prior,priorRoster,wrapper,child,snapshot,lower)
    if err!=nil{return nil,report,err}
    rows,err:=typedIROwnedBoolObserverFreshProfileRows(intent,authored,report,promotion)
    if err!=nil{return nil,report,err}
    return &typedIROwnedBoolObserverFreshProfile{Schema:"go2rust-owned-observer-candidate-source-profile/v1",
        IntentSHA256:typedIRManualDigest(intentRaw),AuthoredSource:authored,AuthoredSourceSHA256:report.ManifestSHA256,
        SourceReport:report,Rows:rows,Candidate:promotion},report,nil
}
