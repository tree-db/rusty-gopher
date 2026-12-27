package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
)

const typedIRActualPublicCallerNativeSHA = "7a0a46d96feddfc19b43e7c9d27e1dc1cecee451b3faf9bcb2a348e9c4fb7fc2"

type typedIRActualPublicCallerEvidence struct {
    Source *typedIROwnedSelectedPublicCallerSource `json:"source"`
    KeyCopy *typedIROwnedByteCopyCandidate `json:"key_copy"`
    PriorDescriptorSHA256 string `json:"prior_descriptor_sha256"`
    AuthoredManifestSHA256 string `json:"authored_manifest_sha256"`
    FactoryProjectionABIs []string `json:"factory_projection_abis"`
    ValidABI string `json:"valid_abi"`
    ErrorNilQualifiedSymbol string `json:"error_nil_qualified_symbol"`
    ErrorNilBindingSHA256 string `json:"error_nil_binding_sha256"`
    Rust string `json:"rust"`
    RustSHA256 string `json:"rust_sha256"`
    GeneralInterfaceBox bool `json:"general_interface_box"`
}

func typedIRActualOriginalPublicCallerSource(p *IRProgram,profile *typedIROwnedBoolObserverFreshProfile,libraryRaw []byte,
    factories []typedIRActualOriginalDBFactoryEvidence)([]byte,error){
    fail:=func(reason string)([]byte,error){return nil,fmt.Errorf("unproved actual selected original public caller: %s",reason)}
    const librarySHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
    if p==nil||profile==nil||profile.Candidate==nil||profile.Candidate.Generated==nil||profile.ExecutableOwnerAdmission||
        profile.CompleteHandAssetVerification||profile.AuthoredSourceSHA256!="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"||
        typedIRManualDigest(libraryRaw)!=librarySHA||len(factories)!=2{return fail("actual independently authored selected source and descriptor")}
    library,err:=typedIROwnedArchiveLibraryDecode(libraryRaw);if err!=nil{return nil,err}
    descriptor:=map[string]typedIROwnedArchiveLibraryOperation{}
    for _,r:=range library.Operations{descriptor[r.Declaration]=r}
    prior:=map[string]typedIROwnedV11AdapterSpec{}
    for _,r:=range profile.AuthoredSource.Adapters{prior[r.ID]=r}
    var origin *types.Func
    for _,r:=range p.Packages[1:]{
        pkg:=p.SourcePackage(r.ID)
        if pkg==nil||pkg.Type==nil||pkg.Type.Path()!="treedb.dev/cmd/rustygopher_source_author_valid"{continue}
        f,ok:=pkg.Type.Scope().Lookup("observe_public").(*types.Func);if !ok||origin!=nil{return fail("unique exact actual fresh checked public caller")}
        origin=f
    }
    if origin==nil{return fail("missing actual fresh public caller")}
    roles:=typedIROwnedSelectedPublicCallerRoles{"Valid","KeyCopy","Next","Error"}
    checked,err:=typedIROwnedSelectedPublicCallerFor(p,profile.AuthoredSource,origin,roles)
    if err!=nil{return nil,err}
    if checked.GoSHA256!=typedIRActualPublicCallerNativeSHA||
        checked.DeclarationSHA256!="6a6b15a061dfd0f0f65e5b05fabbcdb627165f75f20410f43fbbaa90b99f0397"||
        checked.BodySHA256!="146811605a9f9c0d30316bbab09e6b986749305d07c5be0a0172bad63fc00200"||
        checked.PublicInterface!="treedb.dev/engine/iterator#Iterator"||checked.SelectedConcrete!="treedb.dev/internal/tree#Iterator"||
        checked.Samples!=2||!typedIRManualCanonicalDigest(checked.ErrorNilSnapshotABI)||checked.ErrorNilSnapshotABI==checked.Members[3].ABISHA256||checked.ErrorField!="err"||checked.ErrorOrdinal!=12||checked.GeneralInterfaceBox||
        checked.ErrorField!=profile.Candidate.Generated.ErrorField||checked.ErrorOrdinal!=profile.Candidate.Generated.ErrorOrdinal{return fail("exact actual caller source and selected error-nil field")}
    projectionABIs:=[]string{}
    for _,r:=range factories{
        if r.Projection==nil||r.Rendered==nil||!typedIRManualCanonicalDigest(r.Projection.ProjectionABI)||
            r.Projection.Public.Nominal!=checked.PublicInterface||r.Projection.Lower.Nominal!="treedb.dev/internal/iterator#UnsafeIterator"||r.Rendered.ExecutableOwnerAdmission||
            !r.Rendered.NeedsIndependentPublicInterfaceBox{return fail("actual prior selected class source and generated private factory")}
        projectionABIs=append(projectionABIs,r.Projection.ProjectionABI)
        classes:=0
        for _,c:=range r.Projection.Classes{
            if !c.SelectedForCandidate{continue};classes++
            if c.Nominal!=checked.SelectedConcrete{return fail("different selected class")}
            for _,m:=range checked.Members{
                count:=0
                for _,actual:=range c.Methods{if actual.Name==m.Name{count++;if !actual.Public||actual.Declaration!=m.ConcreteID||
                    actual.DeclarationSHA256!=m.Source.DeclarationSHA256||actual.BodySHA256!=m.Source.BodySHA256{return fail("different actual selected public method class source")}}}
                if count!=1{return fail("missing unique selected public method in actual class projection")}
            }
        }
        if classes!=1{return fail("missing exact one selected class")}
    }
    if len(projectionABIs)!=2||projectionABIs[0]==projectionABIs[1]{return fail("distinct actual current direction projection identities")}
    for _,m:=range checked.Members{
        old:=prior[m.ConcreteID]
        if old.ID!=m.ConcreteID||old.ABISHA256!=m.ABISHA256||old.Mode!=m.Mode{return fail("different actual source authored public member")}
    }
    for _,row:=range []struct{name,hand,access string}{{"Valid","valid","parent_read_child_read"},{"Next","next","parent_read_child_write"},{"Error","error","parent_read_child_read"},{"UnsafeKey","unsafe_key","parent_read_child_read"}}{
        id:="go.method/v1:treedb.dev/internal/tree#Iterator."+row.name
        old,d:=prior[id],descriptor[id]
        if old.ID!=id||d.Declaration!=id||d.ABISHA256!=old.ABISHA256||old.Hand!=row.hand||d.Hand!=row.hand||d.StateAccess!=row.access||
            !typedIROwnedArchiveLibraryOperationMode(old,d.StateAccess){return fail("different exact independent selected member hand descriptor")}
    }
    valid:=profile.Candidate.Generated
    if valid.Declaration!="go.method/v1:treedb.dev/internal/tree#Iterator.Valid"||
        valid.GeneratedABI!="4069f6678f503993263aeb346fffca804d63dfad5a1c87b2ff2662b978839f05"||
        strings.Count(valid.Rust,"pub(crate) fn generated_iterator_valid(")!=1{return fail("exact selected generated original Valid source")}
    child,err:=typedIROwnedV11CheckedNamed(p,profile.AuthoredSource.Child.Package,profile.AuthoredSource.Child.Type);if err!=nil{return nil,err}
    pkg:=p.SourcePackage(p.packageIDs[child.Obj().Pkg()])
    captured:=map[*ast.File][]byte{}
    for _,f:=range pkg.Files{id:=p.fileIDs[f];if id==0||int(id)>=len(p.Files)||p.Files[id].AST!=f{return fail("exact actual selected child parser bytes")};captured[f]=p.Files[id].Source}
    sel:=types.NewMethodSet(types.NewPointer(child)).Lookup(pkg.Type,"KeyCopy")
    if sel==nil||len(sel.Index())!=1{return fail("exact actual selected KeyCopy declaration")}
    key,ok:=sel.Obj().(*types.Func);if !ok{return fail("exact selected KeyCopy object")}
    copy,err:=typedIROwnedByteCopyCandidateFor(pkg,p.Compiler.fs,captured,key,"generated_iterator_key_copy","Child","crate::hand_operations::unsafe_key")
    if err!=nil{return nil,err}
    if copy.Declaration!="go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy"||
        copy.ViewDeclaration!="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeKey"||
        copy.GeneratedABI!="b56a2741058684f7e0ac44948d7e81e215b4b6f81bf7eda0a19c76e499a8ab91"||
        copy.SnapshotABI!="c9c4b6a358d3e0ccbbbbf4fd505bfd6047a8823b9f7a90cb2d96aaf2025b936a"||
        typedIRManualDigest([]byte(copy.Rust))!="7b2885e57df2fad922e4432333e8afd3d76607876e978481501b79d1b4134604"||
        !copy.NeedsIndependentLiveOwnerSnapshot||!copy.NeedsQualifiedByteGrowth||copy.NeedsIndependentLowerEffectAdmission{return fail("exact prior checked original generated KeyCopy and independent lower")}
    names:=typedIROwnedSelectedPublicRenderNames{"original_readonly","original_iterator","hand_operations","generated_iterator_valid","generated_iterator_key_copy","next","observe_error_nil"}
    // Authored independent role for the exact physically pinned new lower
    // observation; it is not derived from the proposed names.
    binding:=typedIROwnedSelectedPublicErrorNilBinding{SourceABI:checked.ErrorNilSnapshotABI,QualifiedSymbol:"crate::hand_operations::observe_error_nil"}
    bindingSHA,err:=typedIROwnedSelectedPublicErrorNilBindingSHA(binding);if err!=nil{return nil,err}
    rust,err:=typedIROwnedSelectedPublicCallerRust(checked,names,binding,bindingSHA);if err!=nil{return nil,err}
    wrongNames:=names;wrongNames.ErrorNilObserver="error"
    if got,e:=typedIROwnedSelectedPublicCallerRust(checked,wrongNames,binding,bindingSHA);e==nil||got!=""{return fail("unbound wrong qualified bool observer")}
    if typedIRManualDigest([]byte(rust))!="e66154195f108f92e349561a1afe123be7f6eafbac054a82106175b02b735576"||strings.Count(rust,"generated_iterator_valid(&it.child)")!=3||strings.Count(rust,"generated_iterator_key_copy(&it.child, Slice::default(), classes)")!=2||
        !strings.Contains(rust,"checked_derived_write(&it.child, policy(), policy(), crate::hand_operations::next)")||
        !strings.Contains(rust,"checked_derived_read(&it.child, policy(), policy(), crate::hand_operations::observe_error_nil)")||
        strings.Contains(rust,"InterfaceValue")||strings.Contains(rust,"dyn "){return fail("different private selected-only emitted local caller")}
    wrong:=roles;wrong.Copy="ValueCopy"
    if got,e:=typedIROwnedSelectedPublicCallerFor(p,profile.AuthoredSource,origin,wrong);e==nil||got!=nil{return fail("same-signature wrong public copy member")}
    _,_,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
    decl.Body.List[1],decl.Body.List[2]=decl.Body.List[2],decl.Body.List[1]
    got,e:=typedIROwnedSelectedPublicCallerFor(p,profile.AuthoredSource,origin,roles)
    decl.Body.List[1],decl.Body.List[2]=decl.Body.List[2],decl.Body.List[1]
    if e==nil||got!=nil{return fail("changed actual copy-before-movement source order")}
    restored,err:=typedIROwnedSelectedPublicCallerFor(p,profile.AuthoredSource,origin,roles)
    if err!=nil||!reflect.DeepEqual(checked,restored){return fail("different restored actual caller source")}
    evidence:=typedIRActualPublicCallerEvidence{Source:checked,KeyCopy:copy,PriorDescriptorSHA256:librarySHA,AuthoredManifestSHA256:profile.AuthoredSourceSHA256,
        FactoryProjectionABIs:projectionABIs,ValidABI:valid.GeneratedABI,ErrorNilQualifiedSymbol:binding.QualifiedSymbol,ErrorNilBindingSHA256:bindingSHA,Rust:rust,RustSHA256:typedIRManualDigest([]byte(rust))}
    return json.Marshal(evidence)
}
