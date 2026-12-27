package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

// A repository-local source-only author transaction. There is no original
// TreeDB checkout, hand execution, Cargo, runtime resource or external asset.
// Exercise the real authored mutable lower including its explicit access
// descriptor, not a synthetic lower receipt supplied directly to renderer.
func TestTypedIROwnedAuthoredMutableByteCopySource(t *testing.T){
    archiveTestProfile(t)
    source:=[]byte(`package main
import ("errors"; "example.test/middle")
var _ = middle.SelectedMarker
type Config struct { Dir string }
type Parent struct { marker int }
type Child struct { visible bool; failure error; value []byte }
type View interface { Healthy() bool }
var ErrClosed=errors.New("closed")
func Open(c Config)(*Parent,error){return &Parent{},nil}
func (p *Parent) Get(k []byte)([]byte,error){return nil,nil}
func (p *Parent) Derive(start,end []byte)(View,error){return &Child{},nil}
func (p *Parent) Close()error{return nil}
func (c *Child) Healthy()bool{return c.visible && c.failure==nil}
func (c *Child) UnsafeValue()[]byte{ if c.visible { c.visible=false }; return c.value }
func (c *Child) Copy(dst []byte)[]byte{ v:=c.UnsafeValue(); if v==nil{return nil};return append(dst[:0],v...) }
func (c *Child) Close()error{return nil}
func main(){}
`)
    // The actual archive-owned source author requires a genuine selected
    // versioned external module graph. Reuse the normal repository-local
    // file proxy fixture; Go computes real go.sum/archive receipts. The
    // tiny donor data is inert and neither network nor replacement is used.
    root:=archiveTestMakeFixture(t,archiveTestVariation{
        mainModule:"example.test/authored-mutable",
        main:string(source),
        base:"package base\nconst Marker = 1\n",
        middle:"package middle\nimport \"example.test/base\"\nconst SelectedMarker = base.Marker\n",
    })
    retainedSource:=[]byte("package main\nfunc (p *Parent) Has(k []byte)(bool,error){return false,nil}\n")
    if err:=os.WriteFile(filepath.Join(root,"retained.go"),retainedSource,0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIROwnedArchiveAuthor(root,".")
    if err!=nil||p==nil{t.Fatal("actual neutral source author selection",err)}
    const pkgPath="example.test/authored-mutable"
    owner,err:=typedIROwnedV11CheckedNamed(p,pkgPath,"Parent");if err!=nil{t.Fatal(err)}
    child,err:=typedIROwnedV11CheckedNamed(p,pkgPath,"Child");if err!=nil{t.Fatal(err)}
    pkg:=p.SourcePackage(p.packageIDs[child.Obj().Pkg()])
    copied:=map[*ast.File][]byte{}
    for _,f:=range pkg.Files{id:=p.fileIDs[f];if id==0{t.Fatal("actual neutral parser source")};copied[f]=p.Files[id].Source}
    origin:=types.NewMethodSet(types.NewPointer(child)).Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
    generated,err:=typedIROwnedBoolObserverCandidateFor(pkg,p.Compiler.fs,copied,origin,"generated_healthy","Child","crate::hand_operations::observations")
    if err!=nil{t.Fatal(err)}
    oldHand:=[]byte("pub(crate) fn valid(c:&Cursor)->bool { c.core.valid() }\n")
    snapshotHand:=[]byte("pub(crate) fn observations(c:&Cursor)->(bool,bool) { (c.core.current(),c.core.clean()) }\n")
    hand:=append(append([]byte(nil),oldHand...),snapshotHand...)
    reader:=[]byte("neutral source-only reader provenance\n")
    qualifiedReader:=append(append([]byte(nil),reader...),[]byte("separately pinned appended reader observation\n")...)
    originalHandPin:=typedIRManualDigest(oldHand)
    handPin:=typedIRManualDigest(hand)
    readerPin:=typedIRManualDigest(reader)
    auxiliaryOriginal,auxiliaryCandidate:=[]byte("retained auxiliary original source\n"),[]byte("explicit separately updated auxiliary source\n")
    auxiliaryPin:=typedIRManualDigest(auxiliaryOriginal)
    cargoPin:=typedIRManualDigest([]byte("neutral source-only Cargo provenance"))
    lockPin:=typedIRManualDigest([]byte("neutral source-only lock provenance"))
    lower:=typedIROwnedBoolObserverLowerInput{OriginalHand:oldHand,QualifiedHand:hand,OriginalReader:reader,QualifiedReader:qualifiedReader,RemovedHand:oldHand,
        ExpectedOriginalHandSHA256:originalHandPin,ExpectedQualifiedHandSHA256:handPin,ExpectedOriginalReaderSHA256:readerPin,ExpectedReaderSHA256:typedIRManualDigest(qualifiedReader),ExpectedRemovedHandSHA256:typedIRManualDigest(oldHand),
        ExpectedGeneratedABI:generated.GeneratedABI,ExpectedSnapshotABI:generated.SnapshotABI}
    sourcePin:=typedIRManualDigest(source)
    m:=typedIROwnedV11Manifest{Schema:typedIROwnedV11Schema,SourcePolicy:typedIROwnedV11SourcePolicy,
        Resource:typedIROwnedV7ResourceSpec{Package:pkgPath,Type:"Parent",GoFile:"same.go",GoSHA256:sourcePin,RustFile:"hand.rs",RustSHA256:originalHandPin,State:"ParentState"},
        Child:typedIROwnedV10ChildSpec{Package:pkgPath,Type:"Child",GoFile:"same.go",GoSHA256:sourcePin,State:"ChildState"},
        HandAssets:[]typedIROwnedV11HandAsset{{RustFile:"hand.rs",RustSHA256:originalHandPin,Module:"hand_operations"},{RustFile:"reader.rs",RustSHA256:readerPin,Module:"reader"},{RustFile:"auxiliary.rs",RustSHA256:auxiliaryPin,Module:"auxiliary"}},
        Cargo:typedIROwnedV11CargoInput{ManifestFile:"Cargo.toml",ManifestSHA256:cargoPin,LockFile:"Cargo.lock",LockSHA256:lockPin},
        ErrorRoots:[]typedIROwnedV7RootSpec{{Variable:"ErrClosed",GoFile:"same.go",GoSHA256:sourcePin}}}
    visible:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"synchronous_readonly",Maximum:16}}
    retained:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"retained_fresh_bound",Maximum:16},{Parameter:1,Mode:"retained_fresh_bound",Maximum:16}}
    type rowSpec struct{owner,name,mode,hand,result,access string;fields []typedIROwnedProjectionFieldSpec;inputs []typedIROwnedV11ByteInput}
    rows:=[]rowSpec{
        {"parent","Open","construct_owned_projected","open_fields","owned_pointer","construct_owner",[]typedIROwnedProjectionFieldSpec{{Name:"Dir",Mode:"raw_string_bytes"}},nil},
        {"parent","Get","read_owned_observed","get","observer_owned_bytes","owner_read",nil,visible},
        {"parent","Has","read_scalar_error","has","scalar_error","owner_read",nil,visible},
        {"parent","Derive","derive_interface","derive","selected_concrete_with_runtime_guard","owner_read_derive",nil,retained},
        {"parent","Close","retire_idempotent_checked","close_parent","source_error_roots","owner_retire",nil,nil},
        {"child","Healthy","observe_scalar","valid","scalar","parent_read_child_read",nil,nil},
        {"child","UnsafeValue","read_view_single","unsafe_value","transient_readonly_observer","parent_read_child_write",nil,nil},
        {"child","Copy","generated_method","","original_generated_owned_copy","",nil,nil},
        {"child","Close","retire_checked","close_child","source_error_roots","child_retire",nil,nil},
    }
    var descriptors []typedIROwnedArchiveLibraryOperation
    var selectedID,copyID,viewID string
    for _,r:=range rows{
        exact,decl,e:=typedIROwnedV11CheckedOperation(p,owner,child,typedIROwnedV11AdapterSpec{Owner:r.owner,Function:r.name,Mode:r.mode,Hand:r.hand,ResultPolicy:r.result,ProjectedFields:r.fields,ByteInputs:r.inputs})
        if e!=nil||decl==nil{t.Fatalf("actual neutral checked operation %s/%s: %v",r.owner,r.name,e)}
        wantFile,wantSHA:="same.go",sourcePin
        if r.name=="Has"{wantFile,wantSHA="retained.go",typedIRManualDigest(retainedSource)}
        if exact.GoFile!=wantFile||exact.GoSHA256!=wantSHA{t.Fatal("different neutral source file")}
        if r.hand!=""{descriptors=append(descriptors,typedIROwnedArchiveLibraryOperation{Declaration:exact.ID,ABISHA256:exact.ABISHA256,Hand:r.hand,StateAccess:r.access})}
        switch r.name{case "Healthy":selectedID=exact.ID;case "Copy":copyID=exact.ID;case "UnsafeValue":viewID=exact.ID}
        // Only the actual checked stable source pins are carried into the
        // unauthored intent. The independent author must recompute all ABIs.
        exact.ABISHA256=""
        m.Adapters=append(m.Adapters,exact)
    }
    intentRaw,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
    makeProfile:=func(ops []typedIROwnedArchiveLibraryOperation)(*typedIROwnedBoolObserverFreshProfile,[]byte){
        t.Helper()
        profile,report,e:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,ops,selectedID,"generated_healthy","Child","crate::hand_operations::observations",lower)
        if e!=nil||profile==nil||report==nil{t.Fatalf("actual neutral authored source profile %v %+v",e,report)}
        spec:=typedIROwnedArchiveLibrarySpec{Schema:typedIROwnedArchiveLibrarySchema,SourcePolicy:typedIROwnedArchiveLibraryPolicy,
            ResourceManifestFile:"adapters.json",ResourceManifestSHA256:profile.AuthoredSourceSHA256,CargoLibraryFile:"Cargo.toml",CargoLibrarySHA256:cargoPin,NilCopyMaximum:16,Operations:ops}
        raw,e:=json.Marshal(spec);if e!=nil{t.Fatal(e)}
        if _,e=typedIROwnedArchiveLibraryDecode(raw);e!=nil{t.Fatal(e)}
        return profile,raw
    }
    profile,raw:=makeProfile(descriptors)
    check:=func(profile *typedIROwnedBoolObserverFreshProfile,raw []byte)(*typedIROwnedByteCopyCandidate,error){
        return typedIROwnedByteCopyCandidateForAuthoredMutableLower(p,intentRaw,profile,raw,typedIRManualDigest(raw),copyID,viewID,"generated_copy","Child")
    }
    proof,err:=check(profile,raw)
    if err!=nil||proof==nil||proof.LowerStateAccess!="parent_read_child_write"||proof.LowerDescriptorSHA256!=typedIRManualDigest(raw)||
        !proof.NeedsIndependentLowerEffectAdmission||!strings.Contains(proof.Rust,"checked_derived_write(")||
        strings.Contains(proof.Rust,"checked_derived_read(")||!strings.Contains(proof.Rust,"crate::hand_operations::unsafe_value(parent, state)"){
        t.Fatalf("different actual neutral mutable byte-copy source receipt %v",err)
    }
    for _,name:=range []string{"checked_derived_read","checked_derived_write"}{
        if got,e:=typedIROwnedByteCopyCandidateForAuthoredMutableLower(p,intentRaw,profile,raw,typedIRManualDigest(raw),copyID,viewID,name,"Child");e==nil||got!=nil{
            t.Fatal("authored mutable copy wrapper shadowed a runtime helper",name)
        }
    }
    wrong:=append([]typedIROwnedArchiveLibraryOperation(nil),descriptors...)
    changed:=0
    for j:=range wrong{if wrong[j].Declaration==viewID{wrong[j].StateAccess="parent_read_child_read";changed++}}
    if changed!=1{t.Fatal("missing actual neutral mutable lower descriptor")}
    // Independently re-author the adjacent profile and recompute its prior
    // descriptor bytes/pin. It still must not grant the mutable lower.
    wrongProfile,wrongRaw:=makeProfile(wrong)
    if got,e:=check(wrongProfile,wrongRaw);got!=nil||e==nil||!strings.Contains(e.Error(),"explicit independently authenticated mutable child access"){
        t.Fatalf("adjacent matching-but-read-only descriptor acquired mutable effect: %v",e)
    }
    // A forged retained sibling access is invalid even with the exact
    // actual ABI/hand and complete source roster.
    forgedSibling:=append([]typedIROwnedArchiveLibraryOperation(nil),descriptors...)
    siblings:=0
    for j,d:=range forgedSibling{if d.Hand=="get"{forgedSibling[j].StateAccess="child_retire";siblings++}}
    if siblings!=1{t.Fatal("missing unique checked sibling access control")}
    if got,_,e:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,forgedSibling,selectedID,"generated_healthy","Child","crate::hand_operations::observations",lower);e==nil||got!=nil||!strings.Contains(e.Error(),"prior descriptor ABI or state access"){t.Fatal("forged retained sibling source descriptor custody",e)}
    // Exercise the full physical overlay from the real authored profile.
    // All fixtures are source-only; no Rust compiler or historical product.
    replacement:=typedIROwnedObserverOverlayReplacement{Module:"auxiliary",OriginalSHA256:auxiliaryPin,CandidateSHA256:typedIRManualDigest(auxiliaryCandidate)}
    assets:=[]typedIROwnedObserverOverlayAsset{
        {Module:"hand_operations",Original:oldHand,Candidate:snapshotHand,CandidateSHA256:typedIRManualDigest(snapshotHand)},
        {Module:"reader",Original:reader,Candidate:qualifiedReader,CandidateSHA256:typedIRManualDigest(qualifiedReader)},
        {Module:"auxiliary",Original:auxiliaryOriginal,Candidate:auxiliaryCandidate,CandidateSHA256:replacement.CandidateSHA256},
    }
    template:=[]byte("neutral independent Cargo template provenance\n")
    overlay:=func(current *IRProgram,profile *typedIROwnedBoolObserverFreshProfile,inputs []typedIROwnedObserverOverlayAsset)(*typedIROwnedObserverPhysicalOverlay,error){
        return typedIROwnedObserverPhysicalOverlayFor(current,intentRaw,profile,inputs,"reader",replacement,template,typedIRManualDigest(template))
    }
    physical,err:=overlay(p,profile,assets)
    if err!=nil||physical==nil||!physical.OriginalHandSourceBytesVerified||physical.ExecutableOwnerAdmission||
        physical.SnapshotProvider.OriginalHandSHA256!=originalHandPin||physical.SnapshotProvider.OriginalReaderSHA256!=readerPin||!strings.Contains(string(physical.files["src/go/same.rs"]),"type Child=DerivedHandle<")||!strings.Contains(string(physical.files["src/go/same.rs"]),"pub(crate) fn generated_healthy(receiver: &Child)"){t.Fatal("actual checked source physical overlay",err)}
    // An internally self-consistent qualified reader prefix is not
    // authority for a different authored physical reader original.
    foreignReader:=lower;foreignReader.OriginalReader=reader[:len(reader)-1];foreignReader.ExpectedOriginalReaderSHA256=typedIRManualDigest(foreignReader.OriginalReader)
    wrongReader,_,e:=typedIROwnedBoolObserverFreshProfileFor(p,intentRaw,descriptors,selectedID,"generated_healthy","Child","crate::hand_operations::observations",foreignReader)
    if e!=nil||wrongReader==nil{t.Fatal("missing internally consistent but unauthenticated reader prefix control",e)}
    if got,e:=overlay(p,wrongReader,assets);e==nil||got!=nil||!strings.Contains(e.Error(),"authored original and independently pinned qualified reader"){t.Fatal("wrong original reader acquired physical asset custody",e)}
    // Recomputed candidate self-hash cannot change source ownership.
    bad:=*profile;badCandidate:=*profile.Candidate;badGenerated:=*badCandidate.Generated
    badGenerated.Rust+="\n// foreign candidate source\n"
    badCandidate.Generated=&badGenerated;badCandidate.GeneratedSourceSHA256=typedIRManualDigest([]byte(badGenerated.Rust+badCandidate.CallerRust));bad.Candidate=&badCandidate
    if got,e:=overlay(p,&bad,assets);e==nil||got!=nil{t.Fatal("foreign candidate body with recomputed digest")}
    // Independently checked p2 has identical selected observer source but
    // a changed retained method in a different physical source file.
    changedSource:=[]byte("package main\nfunc (p *Parent) Has(k []byte)(bool,error){return true,nil}\n")
    if err:=os.WriteFile(filepath.Join(root,"retained.go"),changedSource,0600);err!=nil{t.Fatal(err)}
    p2,err:=loadTypedIROwnedArchiveAuthor(root,".")
    if err!=nil||p2==nil{t.Fatal("actual changed adjacent source author",err)}
    owner2,err:=typedIROwnedV11CheckedNamed(p2,pkgPath,"Parent");if err!=nil{t.Fatal(err)}
    child2,err:=typedIROwnedV11CheckedNamed(p2,pkgPath,"Child");if err!=nil{t.Fatal(err)}
    selected2,_,err:=typedIROwnedV11CheckedOperation(p2,owner2,child2,profile.Candidate.PriorSource)
    if err!=nil||!reflect.DeepEqual(selected2,profile.Candidate.PriorSource){t.Fatal("different unchanged observer source in adjacent actual graph",err)}
    retainedChecks:=0
    for _,r:=range profile.AuthoredSource.Adapters{
        if r.Function!="Has"{continue}
        _,actual,e:=typedIROwnedV11CheckedOperation(p2,owner2,child2,r)
        if e==nil||actual==nil||actual.GoFile!="retained.go"||actual.GoSHA256!=typedIRManualDigest(changedSource)||actual.BodySHA256==r.BodySHA256{t.Fatal("missing changed actual retained source",e)}
        retainedChecks++
    }
    if retainedChecks!=1{t.Fatal("missing unique retained source control")}
    if got,e:=overlay(p2,profile,assets);e==nil||got!=nil||!strings.Contains(e.Error(),"independently reauthored actual complete source"){t.Fatal("stale full roster on a different checked program",e)}

}
