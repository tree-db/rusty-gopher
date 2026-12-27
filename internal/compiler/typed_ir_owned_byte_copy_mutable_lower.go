package compiler

// Candidate-only mutable lower binding for the shared checked byte-copy
// grammar. The explicit prior checked hand ABI/effect descriptor is an
// independently authenticated source input, not proof of executable owner,
// lower implementation, or original error behavior.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

type typedIROwnedByteCopyMutableLower struct {
    pkg *Package
    origin,view *types.Func
    copyRow,viewRow typedIROwnedV11AdapterSpec
    descriptor typedIROwnedArchiveLibraryOperation
    descriptorSHA256,snapshot string
}

func typedIROwnedByteCopyCandidateForAuthoredMutableLower(p *IRProgram,intentRaw []byte,profile *typedIROwnedBoolObserverFreshProfile,
    libraryRaw []byte,librarySHA,copyID,viewID,wrapper,child string)(*typedIROwnedByteCopyCandidate,error){
    fail:=func(detail string)(*typedIROwnedByteCopyCandidate,error){return nil,fmt.Errorf("unproved actual owned mutable byte-copy lower: %s",detail)}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||
        p.archiveSource.graph==nil||p.archiveSource.graph.checker==nil||p.archiveSource.graph.checker.c!=p.Compiler||
        p.ownedV7!=nil||p.Entry!=0||len(p.Functions)!=0||profile==nil||profile.Candidate==nil||
        profile.Schema!="go2rust-owned-observer-candidate-source-profile/v1"||profile.ExecutableOwnerAdmission||
        profile.CompleteHandAssetVerification||profile.IntentSHA256!=typedIRManualDigest(intentRaw){return fail("exact nonemitting owned source transaction")}
    if !typedIRManualCanonicalDigest(librarySHA)||typedIRManualDigest(libraryRaw)!=librarySHA{return fail("independently authenticated prior library descriptor bytes")}
    library,err:=typedIROwnedArchiveLibraryDecode(libraryRaw);if err!=nil{return nil,err}
    if library==nil||library.ResourceManifestSHA256!=profile.AuthoredSourceSHA256{return fail("actual prior library source manifest custody")}
    var intent,work typedIROwnedV11Manifest
    if err=json.Unmarshal(intentRaw,&intent);err!=nil{return nil,err}
    if err=json.Unmarshal(intentRaw,&work);err!=nil{return nil,err}
    if intent.Schema!=typedIROwnedV11Schema||intent.SourcePolicy!=typedIROwnedV11SourcePolicy{return fail("actual checked source intent")}
    // Recompute the source author on the actual checked graph. This does
    // not rerun code or derive hand/runtime semantics from a descriptor.
    authored,report:=typedIROwnedV11Author(p,work)
    if report==nil||len(report.Refusals)!=0||!reflect.DeepEqual(authored,profile.AuthoredSource){return fail("independent fresh checked source author")}
    canonical,err:=json.MarshalIndent(authored,"","  ");if err!=nil{return nil,err}
    canonical=append(canonical,'\n');report.ManifestSHA256=typedIRManualDigest(canonical)
    if report.ManifestSHA256!=profile.AuthoredSourceSHA256{return fail("actual source manifest digest")}
    allRows,err:=typedIROwnedBoolObserverFreshProfileRows(intent,authored,report,profile.Candidate)
    if err!=nil||!reflect.DeepEqual(allRows,profile.Rows){return fail("complete actual checked source ownership roster")}
    prior:=map[string]typedIROwnedArchiveLibraryOperation{}
    for _,row:=range append(append([]typedIROwnedArchiveLibraryOperation(nil),profile.Candidate.UnchangedPriorDescriptorCustody...),profile.Candidate.PriorDescriptor){
        if row.Declaration==""||prior[row.Declaration].Declaration!=""{return fail("unique prior descriptor source roster")}
        prior[row.Declaration]=row
    }
    if len(prior)!=len(library.Operations){return fail("complete independently pinned prior descriptor source roster")}
    for _,row:=range library.Operations{
        if other,ok:=prior[row.Declaration];!ok||!reflect.DeepEqual(row,other){return fail("actual prior descriptor identity and explicit access policy")}
    }
    var copyRow,viewRow typedIROwnedV11AdapterSpec
    for _,r:=range allRows{
        if r.Source.ID==copyID{
            if copyRow.ID!=""||r.Active||r.Disposition!="retained_source_only_nonactivated"{return fail("unique nonactivated copy row")}
            copyRow=r.Source
        }
        if r.Source.ID==viewID{
            if viewRow.ID!=""||r.Active||r.Disposition!="retained_source_only_nonactivated"{return fail("unique nonactivated lower row")}
            viewRow=r.Source
        }
    }
    if copyID==""||viewID==""||copyID==viewID||copyRow.ID!=copyID||viewRow.ID!=viewID||
        copyRow.Owner!="child"||copyRow.Mode!="generated_method"||copyRow.Hand!=""||copyRow.ResultPolicy!="original_generated_owned_copy"||
        viewRow.Owner!="child"||viewRow.Mode!="read_view_single"||viewRow.ResultPolicy!="transient_readonly_observer"||viewRow.Hand==""{
        return fail("actual generated upper and separate typed lower source rows")
    }
    descriptor,ok:=prior[viewID]
    if !ok||descriptor.Declaration!=viewID||descriptor.ABISHA256!=viewRow.ABISHA256||descriptor.Hand!=viewRow.Hand||
        descriptor.StateAccess!="parent_read_child_write"{return fail("explicit independently authenticated mutable child access")}
    if _,ok:=prior[copyID];ok{return fail("unexpected hand copy override")}
    functionFor:=func(row typedIROwnedV11AdapterSpec)(*types.Func,error){
        var found *typedIRDiagnosticDeclaration
        for _,obs:=range report.Operations{if obs.ID==row.ID{
            if found!=nil||obs.Source==nil||obs.Status!="checked_source_abi_shape_only"||obs.ABISHA256!=row.ABISHA256{return nil,fmt.Errorf("different actual source observation")}
            found=obs.Source
        }}
        if found==nil||found.origin==nil||found.decl==nil||found.decl.Body==nil||found.origin.Name()!=row.Function||
            found.GoFile!=row.GoFile||found.GoSHA256!=row.GoSHA256||found.DeclarationSHA256!=row.DeclarationSHA256||
            found.BodySHA256!=row.BodySHA256{return nil,fmt.Errorf("different exact actual checked declaration")}
        return found.origin,nil
    }
    origin,err:=functionFor(copyRow);if err!=nil{return nil,err}
    view,err:=functionFor(viewRow);if err!=nil{return nil,err}
    if origin.Pkg()==nil||origin.Pkg()!=view.Pkg(){return fail("same actual checked child package")}
    pkg:=p.SourcePackage(p.packageIDs[origin.Pkg()])
    if pkg==nil||pkg.Type!=origin.Pkg(){return fail("actual checked child source package")}
    captured:=map[*ast.File][]byte{}
    for _,f:=range pkg.Files{
        id:=p.fileIDs[f]
        if id==0||int(id)>=len(p.Files)||p.Files[id].AST!=f||p.Files[id].Package!=p.packageIDs[pkg.Type]{return fail("actual checked parser source receipt")}
        captured[f]=p.Files[id].Source
    }
    handModule:=""
    for _,row:=range authored.HandAssets{if row.RustFile==authored.Resource.RustFile{
        if handModule!=""||row.RustSHA256!=authored.Resource.RustSHA256||!typedIROwnedLifecycleRustIdent(row.Module){return fail("exact authored hand module source")}
        handModule=row.Module
    }}
    if handModule==""||!typedIROwnedLifecycleRustIdent(viewRow.Hand){return fail("exact independently declared hand snapshot symbol")}
    snapshot:="crate::"+handModule+"::"+viewRow.Hand
    lower:=&typedIROwnedByteCopyMutableLower{pkg:pkg,origin:origin,view:view,copyRow:copyRow,viewRow:viewRow,
        descriptor:descriptor,descriptorSHA256:librarySHA,snapshot:snapshot}
    return typedIROwnedByteCopyCandidateForLower(pkg,p.Compiler.fs,captured,origin,wrapper,child,snapshot,lower)
}
