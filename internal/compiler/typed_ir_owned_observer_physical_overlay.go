package compiler

import (
    "bytes"
    "fmt"
    "path"
    "reflect"
    "sort"
    "strings"
)

// Each original authored hand-source digest is independently supplied
// from physical source. Candidate bytes have separate explicit pins.
type typedIROwnedObserverOverlayAsset struct {
    Module string
    Original, Candidate []byte
    CandidateSHA256 string
}
// Independent explicit current source replacement: unlike the asset's
// candidate digest, this is a separate checked input disposition.
type typedIROwnedObserverOverlayReplacement struct {
    Module, OriginalSHA256, CandidateSHA256 string
}
type typedIROwnedObserverOverlayFile struct {
    Path, Role, SHA256 string
    Bytes int
}
type typedIROwnedObserverOverlaySpan struct {
    Path string
    Start, End int
    SHA256 string
}
type typedIROwnedObserverPhysicalOverlay struct {
    Schema, Declaration, OriginalABI, GeneratedABI, SnapshotABI, AuthoredSourceSHA256 string
    GoFile, GoSHA256, DeclarationSHA256, BodySHA256 string
    OriginalDeclaration, OriginalBody, GeneratedBody, CallerBoundary typedIROwnedObserverOverlaySpan
    SnapshotProvider typedIROwnedBoolObserverSnapshotProvider
    AuthorizedReplacement typedIROwnedObserverOverlayReplacement
    Rows []typedIROwnedBoolObserverFreshProfileRow
    Files []typedIROwnedObserverOverlayFile
    OriginalHandSourceBytesVerified, ExecutableOwnerAdmission, CargoLockAuthored bool
    ActivationBlockers []string
    files map[string][]byte
}

// Physical source ownership replacement, not an active archive binding.
// The actual checked source author is the only source declaration input.
// All output names and spans are derived from that checked source and
// the already authenticated separate source/caller/snapshot components.
func typedIROwnedObserverPhysicalOverlayFor(p *IRProgram,intentRaw []byte,
    profile *typedIROwnedBoolObserverFreshProfile, assets []typedIROwnedObserverOverlayAsset, readerModule string,
    replacement typedIROwnedObserverOverlayReplacement,
    cargoTemplate []byte,expectedTemplateSHA string)(*typedIROwnedObserverPhysicalOverlay,error){
    fail:=func(detail string)(*typedIROwnedObserverPhysicalOverlay,error){return nil,fmt.Errorf("unproved original observer candidate physical overlay: %s",detail)}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||p.ownedV7!=nil||p.Entry!=0||len(p.Functions)!=0||
        profile==nil||profile.Candidate==nil||profile.SourceReport==nil||profile.ExecutableOwnerAdmission||
        profile.Schema!="go2rust-owned-observer-candidate-source-profile/v1"||
        profile.AuthoredSourceSHA256!=profile.SourceReport.ManifestSHA256||profile.CompleteHandAssetVerification||profile.IntentSHA256!=typedIRManualDigest(intentRaw){return fail("actual fresh non-executable source author and profile")}
    c:=profile.Candidate
    if c.Generated==nil||c.Generated.Declaration!=c.PriorSource.ID||c.OriginalGeneratedCandidate==false||c.OldOriginalHandExecutable||
        !c.NeedsIndependentAuthoredOwnerAdmission||c.SnapshotProvider.HasOriginalGoDeclaration||
        !c.SnapshotProvider.NeedsIndependentLiveOwnerSnapshot{return fail("distinct generated candidate and separate snapshot")}
    // Reauthor the complete actual source program and rederive the selected
    // candidate from its immutable private physical inputs. The supplied
    // report and roster are not independent authority for a different p.
    priorRoster:=append(append([]typedIROwnedArchiveLibraryOperation(nil),c.UnchangedPriorDescriptorCustody...),c.PriorDescriptor)
    fresh,_,err:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,priorRoster,c.PriorSource.ID,c.Generated.Wrapper,c.Generated.Child,c.Generated.Snapshot,c.lowerInput)
    if err!=nil||fresh==nil||!reflect.DeepEqual(fresh.AuthoredSource,profile.AuthoredSource)||
        fresh.AuthoredSourceSHA256!=profile.AuthoredSourceSHA256||!reflect.DeepEqual(fresh.Rows,profile.Rows)||
        !reflect.DeepEqual(fresh.SourceReport,profile.SourceReport)||!reflect.DeepEqual(fresh.Candidate,c){return fail("independently reauthored actual complete source and candidate roster")}
    c=fresh.Candidate
    rows:=fresh.Rows
    var source *typedIRDiagnosticDeclaration
    for _,obs:=range fresh.SourceReport.Operations{if obs.ID==c.PriorSource.ID{if source!=nil{return fail("duplicate checked selected declaration")};source=obs.Source}}
    if source==nil||source.origin==nil||source.decl==nil||source.decl.Body==nil||source.origin.Name()!=c.PriorSource.Function||
        !typedIRManualRelative(source.GoFile,".go")||source.GoFile!=c.PriorSource.GoFile{return fail("exact selected checked physical source declaration")}
    decl,body:=p.SpanNode(source.decl),p.SpanNode(source.decl.Body)
    if decl.File==0||int(decl.File)>=len(p.Files)||body.File!=decl.File{return fail("actual checked selected parser file")}
    f:=p.Files[decl.File]
    if f.Path!=source.GoFile||typedIRManualDigest(f.Source)!=source.GoSHA256||decl.Start<0||decl.End>len(f.Source)||
        decl.Start>=decl.End||body.Start<decl.Start||body.End>decl.End||body.Start>=body.End||
        typedIRManualDigest(f.Source[decl.Start:decl.End])!=source.DeclarationSHA256||
        typedIRManualDigest(f.Source[body.Start:body.End])!=source.BodySHA256{return fail("exact selected original declaration and body byte ranges")}
    out:=&typedIROwnedObserverPhysicalOverlay{Schema:"go2rust-owned-observer-physical-source-candidate/v1",Declaration:source.ID,
        OriginalABI:c.PriorSource.ABISHA256,GeneratedABI:c.Generated.GeneratedABI,SnapshotABI:c.SnapshotProvider.SnapshotABI,
        AuthoredSourceSHA256:profile.AuthoredSourceSHA256,
        GoFile:source.GoFile,GoSHA256:source.GoSHA256,DeclarationSHA256:source.DeclarationSHA256,BodySHA256:source.BodySHA256,
        OriginalDeclaration:typedIROwnedObserverOverlaySpan{source.GoFile,decl.Start,decl.End,source.DeclarationSHA256},
        OriginalBody:typedIROwnedObserverOverlaySpan{source.GoFile,body.Start,body.End,source.BodySHA256},
        SnapshotProvider:c.SnapshotProvider,Rows:rows,files:map[string][]byte{},
        ActivationBlockers:[]string{
            "fresh_locked_dependency_and_runtime_source_binding",
            "actual_explicit_parent_and_derived_owner_admission",
            "actual_same_live_owner_snapshot_provider_binding",
            "complete_actual_retained_effective_caller_and_wrapper_ownership",
        }}
    add:=func(name,role string,raw []byte)bool{
        if name==""||path.Clean(name)!=name||strings.HasPrefix(name,"/")||strings.HasPrefix(name,"../")||len(raw)==0||out.files[name]!=nil{return false}
        out.files[name]=append([]byte(nil),raw...)
        out.Files=append(out.Files,typedIROwnedObserverOverlayFile{name,role,typedIRManualDigest(raw),len(raw)})
        return true
    }
    m:=profile.AuthoredSource
    if len(m.HandAssets)==0||len(assets)!=len(m.HandAssets){return fail("complete independently supplied original hand source assets")}
    original:=map[string]typedIROwnedV11HandAsset{}
    handModule:=""
    for _,row:=range m.HandAssets{
        if !typedIROwnedLifecycleRustIdent(row.Module)||original[row.Module].Module!=""||!typedIRManualCanonicalDigest(row.RustSHA256){return fail("unique authored hand source module")}
        original[row.Module]=row
        if row.RustFile==m.Resource.RustFile{
            if handModule!=""||row.RustSHA256!=m.Resource.RustSHA256{return fail("exact authored resource hand module")}
            handModule=row.Module
        }
    }
    if handModule==""||readerModule==handModule||original[readerModule].Module!=readerModule||!typedIROwnedLifecycleRustIdent(m.Resource.State)||!typedIROwnedLifecycleRustIdent(m.Child.State)||
        c.Generated.Child!="Child"||c.Generated.Snapshot!=c.SnapshotProvider.RustFunction{return fail("exact independently named snapshot owner module")}
    snapshotParts:=strings.Split(c.SnapshotProvider.RustFunction,"::")
    if len(snapshotParts)!=3||snapshotParts[0]!="crate"||snapshotParts[1]!=handModule||!typedIROwnedLifecycleRustIdent(snapshotParts[2]){return fail("exact direct module snapshot binding")}
    if replacement.Module==handModule||replacement.Module==readerModule||original[replacement.Module].Module!=replacement.Module||
        !typedIRManualCanonicalDigest(replacement.OriginalSHA256)||!typedIRManualCanonicalDigest(replacement.CandidateSHA256)||
        replacement.OriginalSHA256==replacement.CandidateSHA256{return fail("independent exact changed retained asset disposition")}
    seenHand,seenReader,seenReplacement:=false,false,false
    for _,a:=range assets{
        row,ok:=original[a.Module]
        if !ok||len(a.Original)==0||typedIRManualDigest(a.Original)!=row.RustSHA256||
            len(a.Candidate)==0||!typedIRManualCanonicalDigest(a.CandidateSHA256)||typedIRManualDigest(a.Candidate)!=a.CandidateSHA256{
            return fail("exact original and current candidate hand source bytes")
        }
        delete(original,a.Module)
        if a.Module==handModule{
            if seenHand||!bytes.Equal(a.Original,c.lowerInput.OriginalHand)||row.RustSHA256!=c.SnapshotProvider.OriginalHandSHA256||
                !bytes.Equal(a.Candidate,c.handSource)||a.CandidateSHA256!=c.SnapshotProvider.CandidateHandSHA256{return fail("exact authored original and retired public hand observer with separate snapshot")}
            if _,_,err:=typedIROwnedHandRustItem(a.Candidate,c.PriorSource.Hand,false);err!=nil{return nil,err}
            if _,_,err:=typedIROwnedHandRustItem(a.Candidate,snapshotParts[2],true);err!=nil{return nil,err}
            seenHand=true
        }
        if a.Module==readerModule{
            if seenReader||!bytes.Equal(a.Original,c.lowerInput.OriginalReader)||row.RustSHA256!=c.SnapshotProvider.OriginalReaderSHA256||!bytes.Equal(a.Candidate,c.readerSource)||a.CandidateSHA256!=c.SnapshotProvider.ReaderSHA256{return fail("exact authored original and independently pinned qualified reader source module")};seenReader=true
        }
        if a.Module==replacement.Module{
            if seenReplacement||row.RustSHA256!=replacement.OriginalSHA256||a.CandidateSHA256!=replacement.CandidateSHA256||
                bytes.Equal(a.Original,a.Candidate){return fail("exact separately authorized changed retained source bytes")}
            seenReplacement=true
        }else if a.Module!=handModule&&a.Module!=readerModule&&!bytes.Equal(a.Original,a.Candidate){
            return fail("retained source must remain exact original bytes")
        }
        if !add("src/"+a.Module+".rs","retained_handwritten_candidate_source",a.Candidate){return fail("unique candidate hand source path")}
    }
    if len(original)!=0||!seenHand||!seenReader||!seenReplacement{return fail("complete original hand source assets and present independent snapshot/reader")}
    out.AuthorizedReplacement=replacement
    out.OriginalHandSourceBytesVerified=true
    if !typedIRManualCanonicalDigest(expectedTemplateSHA)||typedIRManualDigest(cargoTemplate)!=expectedTemplateSHA||
        !add("Cargo.library.template.toml","tracked_dependency_template_not_active_lock",cargoTemplate){return fail("explicit current dependency template, not reconstructed old lock")}
    // The source counterpart preserves the actual original path; imports
    // name only the separately bound candidate carrier and runtime ABI.
    imports:=fmt.Sprintf("use crate::generated_resource::RootRole;\nuse crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,checked_derived_read};\nuse crate::go_native_readonly_snapshot::LocalResourceOperationFault;\ntype Child=DerivedHandle<crate::%s::%s,crate::%s::%s>;\n",handModule,m.Resource.State,handModule,m.Child.State)
    candidateBody,caller:=[]byte(c.Generated.Rust),[]byte(c.CallerRust)
    raw:=append(append([]byte(imports),candidateBody...),caller...)
    if len(candidateBody)==0||len(caller)==0||typedIRManualDigest(caller)!=c.CallerRustSHA256||
        typedIRManualDigest(append(append([]byte(nil),candidateBody...),caller...))!=c.GeneratedSourceSHA256{return fail("exact checked generated body and separate caller ABI boundary")}
    rustPath:="src/go/"+strings.TrimSuffix(source.GoFile,".go")+".rs"
    if !add(rustPath,"compiler_generated_original_declaration_candidate",raw){return fail("unique original generated candidate source counterpart")}
    out.GeneratedBody=typedIROwnedObserverOverlaySpan{rustPath,len(imports),len(imports)+len(candidateBody),typedIRManualDigest(candidateBody)}
    out.CallerBoundary=typedIROwnedObserverOverlaySpan{rustPath,out.GeneratedBody.End,len(raw),c.CallerRustSHA256}
    sort.Slice(out.Files,func(i,j int)bool{return out.Files[i].Path<out.Files[j].Path})
    return out,nil
}
