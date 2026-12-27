package compiler

import (
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

// A fresh actual repository-local checked source-author graph (not a
// historical original module or runtime). It proves two private factory
// candidates, both actual source-returned concrete method rosters, and a
// selected-only direct public local caller. No executable owner, interface
// box, class, lower effect, error identity or lifetime is admitted.
func TestTypedIROwnedAuthoredFactoryAndSelectedPublicCallerSource(t *testing.T){
    archiveTestProfile(t)
    source:=[]byte(`package main
import ("errors"; "sync/atomic"; "example.test/middle")
var _ = middle.SelectedMarker
type Config struct{ Dir string }
type Parent struct { closed atomic.Bool; tree *Tree; other *Tree }
type Root struct { kind int; otherKind int }
type Tree struct { root Root; opaque Wide; otherRoot Root; other *Tree; rootPageID uint64; otherPageID uint64 }
type Public interface {
    Valid() bool
    KeyCopy([]byte) []byte
    ValueCopy([]byte) []byte
    Next()
    Error() error
}
type Wide interface {
    Valid() bool
    KeyCopy([]byte) []byte
    ValueCopy([]byte) []byte
    Next()
    Error() error
    UnsafeKey() []byte
}
type Cursor struct { visible bool; failure error; key []byte }
func (c *Cursor) Valid() bool { return c.visible&&c.failure==nil }
func (c *Cursor) KeyCopy(dst []byte) []byte { v:=c.UnsafeKey(); if v==nil{return nil};return append(dst[:0],v...) }
func (c *Cursor) ValueCopy(dst []byte) []byte { return append(dst[:0],c.key...) }
func (c *Cursor) Next() { c.visible=false }
func (c *Cursor) Error() error { return c.failure }
func (c *Cursor) UnsafeKey() []byte { if c.key==nil{return nil};return c.key }
func (c *Cursor) Close() error { return nil }
type otherCursor struct { key []byte }
func (c *otherCursor) Valid() bool{return false}
func (c *otherCursor) KeyCopy(dst []byte) []byte{return append(dst[:0],c.key...)}
func (c *otherCursor) ValueCopy(dst []byte) []byte{return append(dst[:0],c.key...)}
func (c *otherCursor) Next(){}
func (c *otherCursor) Error() error{return nil}
func (c *otherCursor) UnsafeKey() []byte{return c.key}
func (tr *Tree) alternate(root *Root) (*otherCursor,error) {
    if root.Kind()!=AlternateClass { return nil,nil }
    return &otherCursor{},nil
}
func (tr *Tree) Iterator(start,end []byte) Wide { return tr.cursor(start,end) }
func (tr *Tree) ReverseIterator(start,end []byte) Wide { return tr.cursor(start,end) }
var ErrClosed=errors.New("closed")
func Open(c Config)(*Parent,error){return &Parent{},nil}
func (p *Parent) Get(k []byte)([]byte,error){return nil,nil}
func (p *Parent) Has(k []byte)(bool,error){return false,nil}
func (p *Parent) Iterator(start,end []byte)(Public,error) {
    if p==nil||p.closed.Load(){return nil,ErrClosed}
    return p.tree.Iterator(start,end),nil
}
func (p *Parent) ReverseIterator(start,end []byte)(Public,error) {
    if p==nil||p.closed.Load(){return nil,ErrClosed}
    return p.tree.ReverseIterator(start,end),nil
}
func (p *Parent) Close()error{return nil}
func observe_public(it Public)(bool,[]byte,bool,bool){
    initial:=it.Valid()
    key:=it.KeyCopy(nil)
    it.Next()
    return initial,key,it.Valid(),it.Error()==nil
}
func main(){}
`)
    root:=archiveTestMakeFixture(t,archiveTestVariation{mainModule:"example.test/owned-factory-caller",main:string(source),
        base:"package base\nconst Marker = 1\n",middle:"package middle\nimport \"example.test/base\"\nconst SelectedMarker = base.Marker\n"})
    getterFile:=filepath.Join(root,"root_class_method.go")
    getterBytes:=[]byte("package main\nfunc (r *Root) Kind() int { return r.kind }\n")
    if err:=os.WriteFile(getterFile,getterBytes,0600);err!=nil{t.Fatal(err)}
    cursorFile:=filepath.Join(root,"cursor_source.go")
    cursorBytes:=[]byte(`package main
func (tr *Tree) cursor(start,end []byte) Wide {
    alternate,err:=tr.alternate(&tr.root)
    if err==nil&&alternate!=nil {return alternate}
    return &Cursor{visible:true,key:start}
}
`)
    if err:=os.WriteFile(cursorFile,cursorBytes,0600);err!=nil{t.Fatal(err)}
    gateFile:=filepath.Join(root,"gate_class.go")
    gateBytes:=[]byte("package main\nconst AlternateClass=7\n")
    if err:=os.WriteFile(gateFile,gateBytes,0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIROwnedArchiveAuthor(root,".")
    if err!=nil||p==nil{t.Fatal("fresh neutral actual checked source author",err)}
    const path="example.test/owned-factory-caller"
    owner,err:=typedIROwnedV11CheckedNamed(p,path,"Parent");if err!=nil{t.Fatal(err)}
    child,err:=typedIROwnedV11CheckedNamed(p,path,"Cursor");if err!=nil{t.Fatal(err)}
    alternate,err:=typedIROwnedV11CheckedNamed(p,path,"otherCursor");if err!=nil{t.Fatal(err)}
    tree,err:=typedIROwnedV11CheckedNamed(p,path,"Tree");if err!=nil{t.Fatal(err)}
    pkg:=p.SourcePackage(p.packageIDs[owner.Obj().Pkg()])
    if pkg==nil||pkg.Type!=owner.Obj().Pkg(){t.Fatal("actual neutral source package")}
    record:=owner.Underlying().(*types.Struct)
    treeField,otherField:=record.Field(1),record.Field(2)
    if treeField.Name()!="tree"||otherField.Name()!="other"||!types.Identical(treeField.Type(),otherField.Type()){t.Fatal("actual same-typed neutral fields")}
    rootError,ok:=pkg.Type.Scope().Lookup("ErrClosed").(*types.Var);if !ok{t.Fatal("actual neutral error root")}
    observe,ok:=pkg.Type.Scope().Lookup("observe_public").(*types.Func);if !ok{t.Fatal("actual neutral local caller")}
    sourcePin:=typedIRManualDigest(source)
    handPin:=typedIRManualDigest([]byte("neutral source-only hand provenance"))
    cargoPin:=typedIRManualDigest([]byte("neutral source-only Cargo provenance"))
    lockPin:=typedIRManualDigest([]byte("neutral source-only lock provenance"))
    m:=typedIROwnedV11Manifest{Schema:typedIROwnedV11Schema,SourcePolicy:typedIROwnedV11SourcePolicy,
        Resource:typedIROwnedV7ResourceSpec{Package:path,Type:"Parent",GoFile:"same.go",GoSHA256:sourcePin,RustFile:"hand.rs",RustSHA256:handPin,State:"ParentState"},
        Child:typedIROwnedV10ChildSpec{Package:path,Type:"Cursor",GoFile:"same.go",GoSHA256:sourcePin,State:"ChildState"},
        HandAssets:[]typedIROwnedV11HandAsset{{RustFile:"hand.rs",RustSHA256:handPin,Module:"hand_operations"}},
        Cargo:typedIROwnedV11CargoInput{ManifestFile:"Cargo.toml",ManifestSHA256:cargoPin,LockFile:"Cargo.lock",LockSHA256:lockPin},
        ErrorRoots:[]typedIROwnedV7RootSpec{{Variable:"ErrClosed",GoFile:"same.go",GoSHA256:sourcePin}}}
    visible:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"synchronous_readonly",Maximum:16}}
    retained:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"retained_fresh_bound",Maximum:16},{Parameter:1,Mode:"retained_fresh_bound",Maximum:16}}
    rows:=[]struct{owner,name,mode,hand,result,access string; fields []typedIROwnedProjectionFieldSpec; inputs []typedIROwnedV11ByteInput}{
        {"parent","Open","construct_owned_projected","open_fields","owned_pointer","construct_owner",[]typedIROwnedProjectionFieldSpec{{Name:"Dir",Mode:"raw_string_bytes"}},nil},
        {"parent","Get","read_owned_observed","get","observer_owned_bytes","owner_read",nil,visible},
        {"parent","Has","read_scalar_error","has","scalar_error","owner_read",nil,visible},
        {"parent","Iterator","derive_interface","iterator","selected_concrete_with_runtime_guard","owner_read_derive",nil,retained},
        {"parent","ReverseIterator","derive_interface","reverse_iterator","selected_concrete_with_runtime_guard","owner_read_derive",nil,retained},
        {"parent","Close","retire_idempotent_checked","close_parent","source_error_roots","owner_retire",nil,nil},
        {"child","Valid","observe_scalar","valid","scalar","parent_read_child_read",nil,nil},
        {"child","Next","operate_void","next","void","parent_read_child_write",nil,nil},
        {"child","Error","observe_error","error","source_error_roots","parent_read_child_read",nil,nil},
        {"child","KeyCopy","generated_method","","original_generated_owned_copy","",nil,nil},
        {"child","ValueCopy","generated_method","","original_generated_owned_copy","",nil,nil},
        {"child","UnsafeKey","read_view_single","unsafe_key","transient_readonly_observer","parent_read_child_read",nil,nil},
        {"child","Close","retire_checked","close_child","source_error_roots","child_retire",nil,nil},
    }
    descriptors:=map[string]typedIROwnedArchiveLibraryOperation{}
    for _,r:=range rows{
        checked,decl,e:=typedIROwnedV11CheckedOperation(p,owner,child,typedIROwnedV11AdapterSpec{Owner:r.owner,Function:r.name,Mode:r.mode,Hand:r.hand,
            ResultPolicy:r.result,ProjectedFields:r.fields,ByteInputs:r.inputs})
        if e!=nil||decl==nil||checked.GoFile!="same.go"||checked.GoSHA256!=sourcePin{t.Fatalf("actual neutral operation %s/%s: %v",r.owner,r.name,e)}
        if r.hand!=""{descriptors[checked.ID]=typedIROwnedArchiveLibraryOperation{Declaration:checked.ID,ABISHA256:checked.ABISHA256,Hand:r.hand,StateAccess:r.access}}
        checked.ABISHA256=""
        m.Adapters=append(m.Adapters,checked)
    }
    authored,report:=typedIROwnedV11Author(p,m)
    if report==nil||len(report.Refusals)!=0||len(authored.Adapters)!=len(rows){t.Fatalf("actual neutral source author refusal %+v",report)}
    rawManifest,err:=json.MarshalIndent(authored,"","  ");if err!=nil{t.Fatal(err)}
    rawManifest=append(rawManifest,'\n')
    library:=typedIROwnedArchiveLibrarySpec{Schema:typedIROwnedArchiveLibrarySchema,SourcePolicy:typedIROwnedArchiveLibraryPolicy,
        ResourceManifestFile:"adapters.json",ResourceManifestSHA256:typedIRManualDigest(rawManifest),CargoLibraryFile:"Cargo.toml",CargoLibrarySHA256:cargoPin,NilCopyMaximum:16}
    for _,r:=range authored.Adapters{if r.Hand!=""{library.Operations=append(library.Operations,descriptors[r.ID])}}
    rawLibrary,err:=json.Marshal(library);if err!=nil{t.Fatal(err)}
    binding:=typedIROwnedForwardedFactoryBinding{Manifest:rawManifest,Library:rawLibrary,ManifestSHA256:typedIRManualDigest(rawManifest),LibrarySHA256:typedIRManualDigest(rawLibrary)}
    methods:=func(n *types.Named,name string)*types.Func{
        t.Helper();x:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
        if x==nil||len(x.Index())!=1{t.Fatal("missing exact neutral method",name)}
        f,ok:=x.Obj().(*types.Func);if !ok{t.Fatal("different exact neutral method",name)};return f
    }
    directRoot:=typedIROwnedFactoryRootInputSpec{Field:tree.Underlying().(*types.Struct).Field(0)}
    classes:=[]*types.Named{child,alternate}
    directions:=[]string{"Iterator","ReverseIterator"}
    var projections []*typedIROwnedFactoryPublicProjection
    var candidates []*typedIROwnedForwardedFactoryCandidate
    var renders []*typedIROwnedForwardedFactoryRendered
    for i,d:=range directions{
        origin,lower:=methods(owner,d),methods(tree,d)
        contract,e:=typedIROwnedLifecycleContractFor(p,owner,origin,"derive_owned_interface",child);if e!=nil{t.Fatal(e)}
        candidate,e:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",rootError,treeField,lower,directRoot)
        if e!=nil||candidate==nil||candidate.FieldOrdinal!=1||!reflect.DeepEqual(candidate.ArgumentOrdinals,[]int{0,1})||
            candidate.PublicInterface!=path+"#Public"||candidate.LowerInterface!=path+"#Wide"||
            candidate.Factory.SelectedConcrete!=path+"#Cursor"||candidate.Factory.ExcludedClassValue!="7"||
            len(candidate.Factory.Inventory.ConcreteAlternatives)!=2||candidate.Factory.Inventory.OwnershipAuthority||
            !candidate.NeedsIndependentFactoryAdmission||!candidate.NeedsIndependentOwnerGuard||
            !candidate.NeedsIndependentLiveParentChild||!candidate.NeedsIndependentErrorIdentity{t.Fatalf("actual neutral directional factory source %s: %v",d,e)}
        candidates=append(candidates,candidate)
        var prior typedIROwnedV11AdapterSpec
        count:=0
        for _,r:=range authored.Adapters{if r.ID==candidate.Declaration{prior=r;count++}}
        if count!=1||descriptors[prior.ID].ABISHA256!=prior.ABISHA256{t.Fatal("actual prior authored factory source row",d)}
        names:=typedIROwnedForwardedFactoryRenderNames{Wrapper:"generated_"+strings.ToLower(d),ParentHandle:"Parent",ChildHandle:"Child",
            RootRole:"RootRole",HandModule:"hand_operations",ClosedObserver:"observe_closed",SelectedClassObserver:"admit_class",LowerFactory:prior.Hand}
        rendered,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",rootError,treeField,lower,directRoot,prior,descriptors[prior.ID],authored.ErrorRoots[0],names,binding)
        if e!=nil||rendered==nil||rendered.ExecutableOwnerAdmission||!reflect.DeepEqual(rendered.Checked,candidate)||
            !rendered.NeedsIndependentRetainedFreshBoundAdmission||!rendered.NeedsIndependentPublicInterfaceBox||
            !rendered.NeedsIndependentOriginalErrorIdentity||!rendered.NeedsIndependentLiveOwnerAndClass||
            rendered.PriorManifestSHA256!=binding.ManifestSHA256||rendered.PriorLibrarySHA256!=binding.LibrarySHA256||
            len(candidate.AlternateGateProof)==0||!strings.Contains(rendered.Rust,"admit_class(state)")||!strings.Contains(rendered.Rust,"crate::hand_operations::"+prior.Hand+"(state, start, end)"){t.Fatalf("actual private neutral render %s: %v",d,e)}
        renders=append(renders,rendered)
        // Three matching caller strings are not independent authorization.
        wrongPrior,wrongDescriptor,wrongNames:=prior,descriptors[prior.ID],names
        otherHand:="reverse_iterator";if prior.Hand==otherHand{otherHand="iterator"}
        wrongPrior.Hand=otherHand;wrongDescriptor.Hand=otherHand;wrongNames.LowerFactory=otherHand
        if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",rootError,treeField,lower,directRoot,wrongPrior,wrongDescriptor,authored.ErrorRoots[0],wrongNames,binding);e==nil||got!=nil{t.Fatal("unbound matching hand names")}
        wrongModule:=names;wrongModule.HandModule="other_hand"
        if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",rootError,treeField,lower,directRoot,prior,descriptors[prior.ID],authored.ErrorRoots[0],wrongModule,binding);e==nil||got!=nil{t.Fatal("unbound matching hand name in another module")}
        projection,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",rootError,treeField,lower,directRoot,classes)
        if e!=nil||projection==nil||len(projection.Public.Members)!=5||len(projection.Lower.Members)!=6||len(projection.Classes)!=2||
            !projection.NeedsIndependentPublicBox||!projection.NeedsIndependentLiveClass||!projection.NeedsIndependentMemberABIAndEffects||!projection.NeedsIndependentErrorAndLifetime{
            t.Fatalf("actual neutral checked class/public source %s: %v",d,e)
        }
        projections=append(projections,projection)
        for _,bad:=range []struct{field *types.Var;fn *types.Func}{{otherField,lower},{treeField,methods(tree,directions[1-i])}}{
            if got,e:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",rootError,bad.field,bad.fn,directRoot);e==nil||got!=nil{t.Fatal("same-typed wrong neutral source field/direction")}
        }
        if got,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",rootError,treeField,lower,directRoot,[]*types.Named{child});e==nil||got!=nil{t.Fatal("omitted actual alternate source class")}
    }
    if len(projections)!=2||projections[0].ProjectionABI==projections[1].ProjectionABI||!reflect.DeepEqual(projections[0].Classes,projections[1].Classes){t.Fatal("actual neutral distinct direction/same class roster")}
    roles:=typedIROwnedSelectedPublicCallerRoles{"Valid","KeyCopy","Next","Error"}
    caller,err:=typedIROwnedSelectedPublicCallerFor(p,authored,observe,roles)
    if err!=nil||caller==nil||caller.PublicInterface!=path+"#Public"||caller.SelectedConcrete!=path+"#Cursor"||len(caller.Members)!=4||
        caller.GeneralInterfaceBox||caller.ErrorField!="failure"||caller.ErrorOrdinal!=1||!caller.NeedsIndependentLiveSelectedClass||
        !caller.NeedsIndependentMemberImplementations||!caller.NeedsIndependentErrorNilObservation{t.Fatal("actual checked neutral selected-only public caller",err)}
    renderNames:=typedIROwnedSelectedPublicRenderNames{"readonly_candidate","cursor_candidate","hand_operations","generated_valid","generated_copy","next","observe_error_nil"}
    nilBinding:=typedIROwnedSelectedPublicErrorNilBinding{SourceABI:caller.ErrorNilSnapshotABI,QualifiedSymbol:"crate::hand_operations::observe_error_nil"}
    nilBindingSHA,err:=typedIROwnedSelectedPublicErrorNilBindingSHA(nilBinding);if err!=nil{t.Fatal(err)}
    rust,err:=typedIROwnedSelectedPublicCallerRust(caller,renderNames,nilBinding,nilBindingSHA)
    if err!=nil||!strings.Contains(rust,"crate::cursor_candidate::generated_copy(&it.child, Slice::default(), classes)")||
        !strings.Contains(rust,"checked_derived_write(&it.child, policy(), policy(), crate::hand_operations::next)")||
        !strings.Contains(rust,"checked_derived_read(&it.child, policy(), policy(), crate::hand_operations::observe_error_nil)")||!strings.Contains(rust,"let error_nil = match")||!strings.Contains(rust,"Outcome::Success(value) => value,")||strings.Contains(rust,"Outcome::Success(()) => true")||
        strings.Contains(rust,"InterfaceValue"){t.Fatal("actual neutral private selected source caller render",err)}
    if !typedIRManualCanonicalDigest(caller.ErrorNilSnapshotABI)||caller.ErrorNilSnapshotABI==caller.Members[3].ABISHA256{t.Fatal("distinct private nilness observer ABI")}
    oldBinding:=nilBinding;oldBinding.SourceABI=caller.Members[3].ABISHA256
    if got,e:=typedIROwnedSelectedPublicCallerRust(caller,renderNames,oldBinding,nilBindingSHA);e==nil||got!=""{t.Fatal("old Error ABI cannot bind independent nilness observer")}
    wrongObserver:=renderNames;wrongObserver.ErrorNilObserver="error"
    if got,e:=typedIROwnedSelectedPublicCallerRust(caller,wrongObserver,nilBinding,nilBindingSHA);e==nil||got!=""{t.Fatal("unbound qualified observer name")}
    wrongBinding:=nilBinding;wrongBinding.QualifiedSymbol="crate::hand_operations::error"
    if got,e:=typedIROwnedSelectedPublicCallerRust(caller,wrongObserver,wrongBinding,nilBindingSHA);e==nil||got!=""{t.Fatal("both names changed without independent authorization")}
    wrong:=roles;wrong.Copy="ValueCopy"
    if got,e:=typedIROwnedSelectedPublicCallerFor(p,authored,observe,wrong);e==nil||got!=nil{t.Fatal("same-signature wrong actual neutral source member")}
    _,_,decl,err:=typedIROwnedLifecycleSource(p,observe);if err!=nil{t.Fatal(err)}
    decl.Body.List[1],decl.Body.List[2]=decl.Body.List[2],decl.Body.List[1]
    got,e:=typedIROwnedSelectedPublicCallerFor(p,authored,observe,roles)
    decl.Body.List[1],decl.Body.List[2]=decl.Body.List[2],decl.Body.List[1]
    if e==nil||got!=nil{t.Fatal("changed actual neutral copy/move order")}
    restored,err:=typedIROwnedSelectedPublicCallerFor(p,authored,observe,roles)
    if err!=nil||!reflect.DeepEqual(restored,caller){t.Fatal("different restored actual neutral source caller",err)}
    if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
    // Each alternative is freshly typechecked from a new source graph.
    loadedMode:=false
    freshFactory:=func()(*typedIROwnedForwardedFactoryCandidate,*typedIROwnedFactoryPublicProjection,*typedIROwnedForwardedFactoryRendered,error){
        q,e:=loadTypedIROwnedArchiveAuthor(root,".");if e!=nil{return nil,nil,nil,e}
        o,e:=typedIROwnedV11CheckedNamed(q,path,"Parent");if e!=nil{return nil,nil,nil,e}
        c,e:=typedIROwnedV11CheckedNamed(q,path,"Cursor");if e!=nil{return nil,nil,nil,e}
        alt,e:=typedIROwnedV11CheckedNamed(q,path,"otherCursor");if e!=nil{return nil,nil,nil,e}
        tr,e:=typedIROwnedV11CheckedNamed(q,path,"Tree");if e!=nil{return nil,nil,nil,e}
        contract,e:=typedIROwnedLifecycleContractFor(q,o,methods(o,"Iterator"),"derive_owned_interface",c);if e!=nil{return nil,nil,nil,e}
        qp:=q.SourcePackage(q.packageIDs[o.Obj().Pkg()])
        rootError:=qp.Type.Scope().Lookup("ErrClosed").(*types.Var)
        field:=o.Underlying().(*types.Struct).Field(1)
        lower:=methods(tr,"Iterator")
        rootInput:=typedIROwnedFactoryRootInputSpec{Field:tr.Underlying().(*types.Struct).Field(0)}
        if loadedMode{rootInput.Field=tr.Underlying().(*types.Struct).Field(4);rootInput.Loader=methods(tr,"loadRoot")}
        candidate,e:=typedIROwnedForwardedFactorySourceFor(q,contract,"closed",rootError,field,lower,rootInput)
        if e!=nil{return nil,nil,nil,e}
        projection,e:=typedIROwnedFactoryPublicProjectionFor(q,contract,"closed",rootError,field,lower,rootInput,[]*types.Named{c,alt})
        if e!=nil{return nil,nil,nil,e}
        prior,descriptor,names:=renders[0].PriorSource,renders[0].PriorDescriptor,renders[0].Names
        rendered,e:=typedIROwnedForwardedFactoryRenderFor(q,contract,"closed",rootError,field,lower,rootInput,prior,descriptor,authored.ErrorRoots[0],names,binding)
        return candidate,projection,rendered,e
    }
    if err=os.WriteFile(gateFile,[]byte("package main\nconst AlternateClass=8\n"),0600);err!=nil{t.Fatal(err)}
    changed,changedProjection,changedRender,e:=freshFactory()
    if e!=nil||changed==nil||changed.Factory.ExcludedClassValue!="8"||changed.CandidateABI==projections[0].FactorySourceABI||changedProjection==nil||changedProjection.ProjectionABI==projections[0].ProjectionABI||changedRender==nil||changedRender.ClassObservationABI==renders[0].ClassObservationABI{t.Fatal("fresh excluded class value changes candidate ABI",e)}
    if err=os.WriteFile(gateFile,gateBytes,0600);err!=nil{t.Fatal(err)}
    changedBody:=strings.Replace(string(cursorBytes),"visible:true","visible:false",1)
    if changedBody==string(cursorBytes){t.Fatal("intermediate source edit anchor")}
    if err=os.WriteFile(cursorFile,[]byte(changedBody),0600);err!=nil{t.Fatal(err)}
    changed,changedProjection,changedRender,e=freshFactory()
    if e!=nil||changed==nil||changed.SourceABI!=candidates[0].SourceABI||changed.ForwardedBodySHA256!=candidates[0].ForwardedBodySHA256||
        changed.Factory.RootGate.GuardSHA256!=candidates[0].Factory.RootGate.GuardSHA256||
        changed.FactoryChainSHA256==candidates[0].FactoryChainSHA256||changed.CandidateABI==candidates[0].CandidateABI||changedProjection==nil||changedProjection.ProjectionABI==projections[0].ProjectionABI||changedRender==nil||changedRender.ClassObservationABI==renders[0].ClassObservationABI{
        t.Fatal("intermediate-only changed source chain must change candidate ABI",e)
    }
    for _,bad:=range []struct{source,reason string}{
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    gate:=tr.alternate; _,_=gate(&Root{kind:AlternateClass})\n    alternate,err:=tr.alternate(&tr.root)",1),"unproved selected factory method reference"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    _=(*Tree).alternate\n    alternate,err:=tr.alternate(&tr.root)",1),"unproved selected factory method reference"},
        {strings.Replace(string(cursorBytes),"&tr.root","&Root{kind:AlternateClass}",1),"different checked direct root field"},
        {strings.Replace(string(cursorBytes),"&tr.root","&tr.otherRoot",1),"different checked direct root field"},
        {strings.Replace(string(cursorBytes),"tr.alternate(&tr.root)","tr.other.alternate(&tr.other.root)",1),"different actual lower receiver"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    tr=&Tree{}\n    alternate,err:=tr.alternate(&tr.root)",1),"changed lower receiver/root field"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    alias:=tr;alias.root=Root{kind:AlternateClass}\n    alternate,err:=tr.alternate(&tr.root)",1),"unproved lower receiver alias or escape"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    tr.root.kind=AlternateClass\n    alternate,err:=tr.alternate(&tr.root)",1),"changed lower receiver/root field"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    tr.other.root.kind=AlternateClass\n    alternate,err:=tr.alternate(&tr.root)",1),"changed lower receiver/root field"},
        {strings.Replace(string(cursorBytes),"func (tr *Tree) cursor(start,end []byte) Wide {","func (tr *Tree) reclassify(){tr.root.kind=AlternateClass}\nfunc (tr *Tree) cursor(start,end []byte) Wide {\n    tr.reclassify()",1),"unproved receiver-derived field or method access"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    go tr.alternate(&tr.root)\n    alternate,err:=tr.alternate(&tr.root)",1),"actual forwarding chain without asynchronous calls"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    alias:=tr.other;alias.root.kind=AlternateClass\n    alternate,err:=tr.alternate(&tr.root)",1),"changed lower receiver/root field"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    alias:=&tr.other.root;alias.kind=AlternateClass\n    alternate,err:=tr.alternate(&tr.root)",1),"unproved receiver-derived field or method access"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    tr.root=Root{kind:AlternateClass}\n    alternate,err:=tr.alternate(&tr.root)",1),"changed lower receiver/root field"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    if len(start)==1{return tr.opaque}\n    alternate,err:=tr.alternate(&tr.root)",1),"complete actual resolved return source roster"},
        {strings.Replace(string(cursorBytes),"    alternate,err:=tr.alternate(&tr.root)","    if len(start)==1{return &otherCursor{}}\n    alternate,err:=tr.alternate(&tr.root)",1),"alternate return not proved"},
        {strings.Replace(string(cursorBytes),"func (tr *Tree) cursor(start,end []byte) Wide {","func forceAlternate(out *Wide){*out=&otherCursor{}}\nfunc (tr *Tree) cursor(start,end []byte) (result Wide) {\n    defer forceAlternate(&result)",1),"unnamed forwarding result custody"},
        {strings.Replace(string(cursorBytes),"func (tr *Tree) cursor(start,end []byte) Wide {","func cleanup(){}\nfunc (tr *Tree) cursor(start,end []byte) Wide {\n    defer cleanup()",1),"without deferred result effects"},
    }{
        if bad.source==string(cursorBytes){t.Fatal("neutral adverse source anchor")}
        if err=os.WriteFile(cursorFile,[]byte(bad.source),0600);err!=nil{t.Fatal(err)}
        if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),bad.reason){t.Fatal("unproved fresh alternate source accepted or wrong refusal",e)}
    }
    if err=os.WriteFile(cursorFile,cursorBytes,0600);err!=nil{t.Fatal(err)}
    // Distinct freshly checked loader corridor. The exact checked body is
    // source custody only, not a grant of the loader effect.
    loadedSource:=strings.Replace(string(cursorBytes),"tr.alternate(&tr.root)","tr.loadedAlternate()",1)+
        `
func (tr *Tree) loadedAlternate() (*otherCursor,error) {
    var root Root
    if err:=tr.loadRoot(&root,tr.rootPageID,true,true);err!=nil{return nil,err}
    return tr.alternate(&root)
}
func (tr *Tree) loadRoot(dst *Root,id uint64,a,b bool) error { dst.kind=int(id);return nil }
`
    loadedMode=true
    if err=os.WriteFile(cursorFile,[]byte(loadedSource),0600);err!=nil{t.Fatal(err)}
    loaded,_,_,err:=freshFactory()
    if err!=nil||loaded==nil||loaded.RootInput==nil||loaded.RootInput.FieldOrdinal!=4||loaded.RootInput.Loader==nil||!loaded.RootInput.NeedsIndependentRootLoadEffect||loaded.CandidateABI==candidates[0].CandidateABI{t.Fatal("actual explicitly selected loader corridor",err)}
    for _,bad:=range []string{strings.Replace(loadedSource,"tr.rootPageID","tr.otherPageID",1),strings.Replace(loadedSource,"tr.rootPageID,true,true","99,true,true",1),strings.Replace(loadedSource,"tr.rootPageID,true,true","tr.rootPageID,false,true",1),strings.Replace(loadedSource,"tr.loadRoot(&root","tr.other.loadRoot(&root",1)}{
        if bad==loadedSource{t.Fatal("missing distinct adverse loader source anchor")}
        if err=os.WriteFile(cursorFile,[]byte(bad),0600);err!=nil{t.Fatal(err)}
        if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),"different checked root loader corridor"){t.Fatal("wrong loader source accepted or wrong refusal",e)}
    }
    extraLoad:=strings.Replace(loadedSource,"    alternate,err:=tr.loadedAlternate()","    var other Root; loader:=tr.loadRoot; _=loader(&other,tr.otherPageID,true,true)\n    alternate,err:=tr.loadedAlternate()",1)
    if extraLoad==loadedSource{t.Fatal("missing loader method-value control anchor")}
    if err=os.WriteFile(cursorFile,[]byte(extraLoad),0600);err!=nil{t.Fatal(err)}
    if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),"unproved selected factory method reference"){t.Fatal("unproved selected bound loader reference accepted",e)}
    // The source-digest-bound loader is not a forwarding declaration,
    // but selected factory references in its actual body still cannot
    // bypass the independent selected-reference census.
    loaderMethodValue:=strings.Replace(loadedSource,"{ dst.kind=int(id);return nil }","{ selected:=tr.alternate;_ = selected;dst.kind=int(id);return nil }",1)
    if loaderMethodValue==loadedSource{t.Fatal("missing loader-body selected method control")}
    if err=os.WriteFile(cursorFile,[]byte(loaderMethodValue),0600);err!=nil{t.Fatal(err)}
    if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),"unproved selected factory method reference"){t.Fatal("selected method in loader body not refused",e)}
    loadedMode=false
    if err=os.WriteFile(cursorFile,cursorBytes,0600);err!=nil{t.Fatal(err)}
    // The actual class accessor is in a separate source file and is not
    // in the interface-returning forwarding inventory. Only its body
    // changes; the checked class gate and complete chain stay identical.
    changedGetter:=[]byte("package main\nfunc (r *Root) Kind() int { return r.otherKind }\n")
    if err=os.WriteFile(getterFile,changedGetter,0600);err!=nil{t.Fatal(err)}
    changed,changedProjection,changedRender,e=freshFactory()
    if e!=nil||changed==nil||changed.RootClassMethod.ID!=candidates[0].RootClassMethod.ID||
        changed.RootClassMethod.BodySHA256==candidates[0].RootClassMethod.BodySHA256||changed.RootClassField.Field!="otherKind"||changed.RootClassField.Ordinal!=1||
        changed.RootClassField.Type!="int"||changed.RootClassField.OwnerDeclarationSHA256!=candidates[0].RootClassField.OwnerDeclarationSHA256||
        changed.FactoryChainSHA256!=candidates[0].FactoryChainSHA256||changed.Factory.RootGate.GuardSHA256!=candidates[0].Factory.RootGate.GuardSHA256||
        changed.CandidateABI==candidates[0].CandidateABI||changedProjection==nil||changedProjection.ProjectionABI==projections[0].ProjectionABI||
        changedRender==nil||changedRender.ClassObservationABI==renders[0].ClassObservationABI{
        t.Fatal("accessor body-only edit must change source and class-observer ABI",e)
    }
    // The actual getter's separate checked direct-field contract also
    // refuses a selected method reference inside its own source body.
    getterMethodValue:=[]byte("package main\nfunc (r *Root) Kind() int { selected:=(*Tree).alternate;_ = selected;return r.kind }\n")
    if err=os.WriteFile(getterFile,getterMethodValue,0600);err!=nil{t.Fatal(err)}
    if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),"unproved checked original root class accessor source"){t.Fatal("selected method in class accessor source accepted",e)}
    // The same accessor source with a separately changed checked constant
    // dependency must never issue a direct-field source/ABI credential.
    dependentGetter:=[]byte("package main\nfunc (r *Root) Kind() int { return r.kind+ClassOffset }\n")
    if err=os.WriteFile(getterFile,dependentGetter,0600);err!=nil{t.Fatal(err)}
    offsetFile:=filepath.Join(root,"class_offset.go")
    for _,offset:=range []string{"0","1"}{
        if err=os.WriteFile(offsetFile,[]byte("package main\nconst ClassOffset="+offset+"\n"),0600);err!=nil{t.Fatal(err)}
        if candidate,projection,render,e:=freshFactory();e==nil||candidate!=nil||projection!=nil||render!=nil||!strings.Contains(e.Error(),"unproved checked original root class accessor source"){t.Fatal("unbound checked cross-file class accessor dependency",e)}
    }
    if err=os.Remove(offsetFile);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(getterFile,getterBytes,0600);err!=nil{t.Fatal(err)}
    restoredFactory,restoredProjection,restoredRender,e:=freshFactory()
    if e!=nil||restoredFactory==nil||restoredFactory.CandidateABI!=projections[0].FactorySourceABI||restoredProjection==nil||restoredProjection.ProjectionABI!=projections[0].ProjectionABI||restoredRender==nil||restoredRender.ClassObservationABI!=renders[0].ClassObservationABI{t.Fatal("restored fresh factory source",e)}
}
