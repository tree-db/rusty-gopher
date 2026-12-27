package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "os"
    "strings"
)

type typedIRActualOriginalDBFactoryEvidence struct {
    PriorDescriptorABI string `json:"prior_descriptor_abi"`
    PriorDescriptorSHA256 string `json:"prior_descriptor_sha256"`
    AuthoredManifestSHA256 string `json:"authored_manifest_sha256"`
    Candidate *typedIROwnedForwardedFactoryCandidate `json:"candidate"`
    Rendered *typedIROwnedForwardedFactoryRendered `json:"rendered,omitempty"`
    Projection *typedIROwnedFactoryPublicProjection `json:"public_projection,omitempty"`
}

// Actual independent source author and prior descriptor join, not an
// activated owner profile. The original checked source remains untouched.
func typedIRActualOriginalDBFactorySource(p *IRProgram,profile *typedIROwnedBoolObserverFreshProfile,libraryRaw []byte)([]byte,error){
    fail:=func(reason string)([]byte,error){return nil,fmt.Errorf("different actual original DB factory source: %s",reason)}
    const librarySHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
    if p==nil||profile==nil||typedIRManualDigest(libraryRaw)!=librarySHA||profile.AuthoredSourceSHA256!="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"||len(profile.Rows)!=17||
        profile.ExecutableOwnerAdmission||profile.CompleteHandAssetVerification{return fail("exact nonactivated source author and historical descriptor")}
    library,e:=typedIROwnedArchiveLibraryDecode(libraryRaw);if e!=nil{return nil,e}
    if len(library.Operations)!=13{return fail("exact historical descriptor roster")}
    manifest:=profile.AuthoredSource
    rawManifest,e:=json.MarshalIndent(manifest,"","  ");if e!=nil{return nil,e}
    rawManifest=append(rawManifest,'\n')
    binding:=typedIROwnedForwardedFactoryBinding{Manifest:rawManifest,Library:libraryRaw,ManifestSHA256:profile.AuthoredSourceSHA256,LibrarySHA256:librarySHA}
    owner,e:=typedIROwnedV11CheckedNamed(p,manifest.Resource.Package,manifest.Resource.Type);if e!=nil{return nil,e}
    child,e:=typedIROwnedV11CheckedNamed(p,manifest.Child.Package,manifest.Child.Type);if e!=nil{return nil,e}
    if owner.Obj().Pkg().Path()!="treedb.dev/readonly"||owner.Obj().Name()!="DB"||child.Obj().Pkg().Path()!="treedb.dev/internal/tree"||child.Obj().Name()!="Iterator"{return fail("exact source nominal owner and child")}
    ownerStruct,ok:=owner.Underlying().(*types.Struct)
    if !ok||ownerStruct.NumFields()<5{return fail("exact original owner fields")}
    treeField:=ownerStruct.Field(3)
    sysField:=ownerStruct.Field(4)
    if treeField.Name()!="tree"||sysField.Name()!="sysTree"||!types.Identical(treeField.Type(),sysField.Type()){return fail("exact distinct same-typed original user/system tree fields")}
    ptr,ok:=treeField.Type().(*types.Pointer);if !ok{return fail("actual tree pointer field")}
    tree,ok:=ptr.Elem().(*types.Named)
    if !ok||tree.Obj().Pkg().Path()!="treedb.dev/internal/tree"||tree.Obj().Name()!="Tree"{return fail("exact checked tree nominal")}
    errorRoot,ok:=owner.Obj().Pkg().Scope().Lookup("ErrClosed").(*types.Var)
    if !ok||len(manifest.ErrorRoots)!=1||manifest.ErrorRoots[0].Variable!="ErrClosed"{return fail("exact authored original ErrClosed source root")}
    methods:=func(n *types.Named,name string)*types.Func{
        sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
        if sel==nil||len(sel.Index())!=1{return nil}
        f,_:=sel.Obj().(*types.Func);return f
    }
    treeStruct,ok:=tree.Underlying().(*types.Struct);if !ok||treeStruct.NumFields()<17{return fail("actual tree root field roster")}
    rootField,wrongRootField:=treeStruct.Field(15),treeStruct.Field(16)
    if rootField.Name()!="rootPageID"||wrongRootField.Name()!="pageLimit"||!types.Identical(rootField.Type(),wrongRootField.Type()){return fail("actual distinct same-typed tree root fields")}
    rootSpec:=typedIROwnedFactoryRootInputSpec{Field:rootField,Loader:methods(tree,"loadNodeViewWithLoadKindInto")}
    if rootSpec.Loader==nil{return fail("actual selected loader")}
    type direction struct{name,id,priorABI,declSHA,bodySHA string}
    directions:=[]direction{
        {"Iterator","go.method/v1:treedb.dev/readonly#DB.Iterator","98ab6fe2264694e1cccea71c879ad04ec7d4f85ad35a2217fc7908894d4bf31f","0ab673ece9a7c081cae46537c7b23d9e85617711420c2f6e5b66e2673daec7a1","83767c560fdc6539f360ce17ce0ae74b0c3dcf19be520e9440515a61cf42e5e5"},
        {"ReverseIterator","go.method/v1:treedb.dev/readonly#DB.ReverseIterator","78879375b85447948cfbfd0c5f3ae68f9854a22cff0019bbb456f89e7935c53e","c443b9cf6afaccfffc8e13b56140ad91cddb0ff38e7b05c5e8b9ef74754c8c0f","53565fc9ed5d176734dace349f79f2bcea28d8f2b0a62ff32c5b2248918c1c64"},
    }
    evidence:=[]typedIRActualOriginalDBFactoryEvidence{}
    for i,d:=range directions{
        origin,lower:=methods(owner,d.name),methods(tree,d.name)
        otherLower:=methods(tree,directions[1-i].name)
        if origin==nil||lower==nil||otherLower==nil||otherLower==lower{return fail("distinct actual direction methods")}
        matches:=0
        var priorRow typedIROwnedV11AdapterSpec
        var priorDescriptor typedIROwnedArchiveLibraryOperation
        for j,row:=range manifest.Adapters{
            if row.ID!=d.id{continue};matches++;priorRow=row
            if row.Mode!="derive_interface"||row.Owner!="parent"||row.ResultPolicy!="selected_concrete_with_runtime_guard"||
                row.ABISHA256!=d.priorABI||row.GoSHA256!="3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"||
                row.DeclarationSHA256!=d.declSHA||row.BodySHA256!=d.bodySHA||profile.Rows[j].Active||
                !reflect.DeepEqual(profile.Rows[j].Source,row)||profile.Rows[j].Disposition!="retained_source_only_nonactivated"{return fail("different exact authored inactive factory row")}
            actual,decl,e:=typedIROwnedV11CheckedOperation(p,owner,child,row)
            if e!=nil{return nil,e}
            if decl==nil||decl.origin!=origin||!reflect.DeepEqual(actual,row){return fail("different actual checked source operation")}
            old:=0
            for _,op:=range library.Operations{
                if op.Declaration==d.id{old++;priorDescriptor=op;if op.ABISHA256!=d.priorABI||op.Hand!=row.Hand||op.StateAccess!="owner_read_derive"{return fail("different prior checked state-access descriptor")}}
            }
            if old!=1{return fail("missing unique actual prior descriptor")}
        }
        if matches!=1{return fail("missing unique actual source row")}
        contract,e:=typedIROwnedLifecycleContractFor(p,owner,origin,"derive_owned_interface",child);if e!=nil{return nil,e}
        candidate,e:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec);if e!=nil{return nil,e}
        if candidate.Declaration!=d.id||candidate.DeclarationSHA256!=d.declSHA||candidate.BodySHA256!=d.bodySHA||
            candidate.ForwardedDeclaration!="go.method/v1:treedb.dev/internal/tree#Tree."+d.name||candidate.FieldOrdinal!=3||
            candidate.PublicInterface!="treedb.dev/engine/iterator#Iterator"||len(candidate.Factory.Inventory.ConcreteAlternatives)<2||
            candidate.RootClassMethod.ID!="go.method/v1:treedb.dev/internal/node#Node.Type"||candidate.RootClassMethod.GoSHA256!="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"||
            candidate.RootClassMethod.DeclarationSHA256!="77f7e506adb48e0bb2893da311dcb43ab81480cafe75e0284d64950fe1861cd6"||candidate.RootClassMethod.BodySHA256!="b50f8d1bf4ac7dfed3ec670d94c2c33b54c916d40e358a9e52fc31f66ffd0420"||
            candidate.SourceABI==d.priorABI||candidate.CandidateABI==d.priorABI||candidate.CandidateABI==candidate.SourceABI||
            !candidate.Guard.RequiresSequentialCaller||candidate.Guard.SourceError!="treedb.dev/readonly#ErrClosed"||
            !candidate.NeedsIndependentOwnerGuard||!candidate.NeedsIndependentFactoryAdmission||!candidate.NeedsIndependentLiveParentChild||!candidate.NeedsIndependentErrorIdentity{return fail("different exact candidate ABI and inactive obligations")}
        if candidate.RootInput==nil||candidate.RootInput.FieldOrdinal!=15||!candidate.RootInput.NeedsIndependentRootLoadEffect||candidate.RootInput.Loader==nil||candidate.RootInput.Loader.GoSHA256!="ea6b6690eb6969d6dc8e35c9ef2229cafb3a520bdb84e02781983af6f4c0a097"||candidate.RootInput.Loader.DeclarationSHA256!="21384cdbed421f20ab04b28b9d2e559cc07f091e1a2998ea67016fb0b9666141"||candidate.RootInput.Loader.BodySHA256!="aac2b997299c16715e15c0cc6216b14fd5cf7313573e544b464b236d1b06947a"{return fail("actual selected root-load source receipt")}
        wrongRoot:=rootSpec;wrongRoot.Field=wrongRootField
        if got,err:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",errorRoot,treeField,lower,wrongRoot);err==nil||got!=nil{return fail("accepted actual same-typed unrelated root field")}
        // Actual same-typed direction and field substitutions are rejected
        // even when the result signature is identical.
        for _,other:=range []struct{f *types.Var;m *types.Func}{{treeField,otherLower},{sysField,lower}}{
            if got,err:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",errorRoot,other.f,other.m,rootSpec);err==nil||got!=nil{return fail("accepted wrong checked same-typed field/direction")}
        }
        // Swap the two same-typed source formal expressions in the actual
        // checked AST. Restore before any source state can be published.
        _,_,decl,e:=typedIROwnedLifecycleSource(p,origin);if e!=nil{return nil,e}
        ret:=decl.Body.List[1].(*ast.ReturnStmt)
        call:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
        call.Args[0],call.Args[1]=call.Args[1],call.Args[0]
        got,err:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec)
        call.Args[0],call.Args[1]=call.Args[1],call.Args[0]
        if err==nil||got!=nil{return fail("accepted reversed actual original bound operands")}
        restored,e:=typedIROwnedForwardedFactorySourceFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec)
        if e!=nil||!reflect.DeepEqual(candidate,restored){return fail("different restored actual source candidate")}
        var rendered *typedIROwnedForwardedFactoryRendered
        if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE")=="1"{
            wrapper:="generated_iterator"
            if i==1{wrapper="generated_reverse_iterator"}
            names:=typedIROwnedForwardedFactoryRenderNames{Wrapper:wrapper,ParentHandle:"Parent",ChildHandle:"Child",RootRole:"RootRole",
                HandModule:"hand_operations",ClosedObserver:"observe_factory_closed",SelectedClassObserver:"admit_factory_selected_class",LowerFactory:priorDescriptor.Hand}
            rendered,e=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,priorDescriptor,manifest.ErrorRoots[0],names,binding)
            if e!=nil{return nil,e}
            if rendered==nil||rendered.ExecutableOwnerAdmission||!reflect.DeepEqual(rendered.Checked,candidate)||
                !rendered.NeedsIndependentRetainedFreshBoundAdmission||!rendered.NeedsIndependentPublicInterfaceBox||
                !rendered.NeedsIndependentOriginalErrorIdentity||!rendered.NeedsIndependentLiveOwnerAndClass{return fail("different actual private source generated candidate obligations")}
            body:=rendered.Rust
            nilAt:=strings.Index(body,"ReceiverErrorPolicy { nil: Some(RootRole::ErrClosed), retired: Some(RootRole::ErrClosed) }")
            closedAt:=strings.Index(body,"if crate::hand_operations::observe_factory_closed(state) { return Outcome::SourceError(RootRole::ErrClosed); }")
            classAt:=strings.Index(body,"if !crate::hand_operations::admit_factory_selected_class(state)")
            startAt:=strings.Index(body,"let start = start.as_option();")
            endAt:=strings.Index(body,"let end = end.as_option();")
            lowerAt:=strings.Index(body,"match crate::hand_operations::"+priorDescriptor.Hand+"(state, start, end)")
            if nilAt<0||closedAt<=nilAt||classAt<=closedAt||startAt<=classAt||endAt<=startAt||lowerAt<=endAt||
                strings.Count(body,"65536usize")!=2||
                !strings.Contains(body,"Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported(\"lower source error outside original nil-error factory tail\"))")||
                strings.Contains(body,"Slice<u8>")||strings.Contains(body,"InterfaceValue")||!strings.Contains(body,"-> Outcome<Child, RootRole>"){
                return fail("different actual source-selected guarded private renderer body")
            }
            wrong:=priorRow;wrong.ByteInputs=append([]typedIROwnedV11ByteInput(nil),priorRow.ByteInputs...)
            wrong.ByteInputs[0].Mode="synchronous_readonly"
            if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,wrong,priorDescriptor,manifest.ErrorRoots[0],names,binding);e==nil||got!=nil{return fail("accepted changed retained fresh bound authority")}
            badDescriptor:=priorDescriptor;badDescriptor.StateAccess="owner_read"
            if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,badDescriptor,manifest.ErrorRoots[0],names,binding);e==nil||got!=nil{return fail("accepted wrong prior state access")}
            badRoot:=manifest.ErrorRoots[0];badRoot.RHSSHA256=strings.Repeat("0",64)
            if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,priorDescriptor,badRoot,names,binding);e==nil||got!=nil{return fail("accepted wrong original error root source")}
            for _,reserved:=range []string{"construct_derived_resource","Some"}{
                bad:=names;bad.Wrapper=reserved
                if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,priorDescriptor,manifest.ErrorRoots[0],bad,binding);e==nil||got!=nil{return fail("accepted generated wrapper shadowing lifecycle/prelude")}
            }
            badNames:=names;badNames.LowerFactory=otherLower.Name()
            if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,priorDescriptor,manifest.ErrorRoots[0],badNames,binding);e==nil||got!=nil{return fail("accepted wrong direction-specific explicit lower")}
            wrongModule:=names;wrongModule.HandModule="other_hand"
            if got,e:=typedIROwnedForwardedFactoryRenderFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,priorRow,priorDescriptor,manifest.ErrorRoots[0],wrongModule,binding);e==nil||got!=nil{return fail("unbound wrong hand module")}
        }
        var projection *typedIROwnedFactoryPublicProjection
        if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")=="1"{
            alternate,e:=typedIROwnedV11CheckedNamed(p,"treedb.dev/internal/tree","primaryIterator")
            if e!=nil{return nil,e}
            classes:=[]*types.Named{child,alternate}
            projection,e=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,classes)
            if e!=nil{return nil,e}
            if projection==nil||projection.FactorySourceABI!=candidate.CandidateABI||
                projection.Public.Nominal!="treedb.dev/engine/iterator#Iterator"||projection.Lower.Nominal!="treedb.dev/internal/iterator#UnsafeIterator"||
                len(projection.Public.Members)!=9||len(projection.Lower.Members)!=14||len(projection.Classes)!=2||
                projection.ProjectionABI==candidate.CandidateABI||!projection.NeedsIndependentLiveClass||!projection.NeedsIndependentPublicBox||
                !projection.NeedsIndependentMemberABIAndEffects||!projection.NeedsIndependentErrorAndLifetime{return fail("different exact actual public projection and independent admissions")}
            publicNames:=[]string{"Close","Error","Key","KeyCopy","Next","Seek","Valid","Value","ValueCopy"}
            lowerNames:=[]string{"Close","Domain","Error","IsDeleted","Key","KeyCopy","Next","Seek","UnsafeEntry","UnsafeKey","UnsafeValue","Valid","Value","ValueCopy"}
            for j,name:=range publicNames{if projection.Public.Members[j].Name!=name{return fail("different original public interface member roster")}}
            for j,name:=range lowerNames{if projection.Lower.Members[j].Name!=name{return fail("different original wider interface member roster")}}
            selectedClasses:=0
            for _,row:=range projection.Classes{
                if row.Nominal=="treedb.dev/internal/tree#Iterator"&&row.SelectedForCandidate{selectedClasses++}else if row.Nominal!="treedb.dev/internal/tree#primaryIterator"||row.SelectedForCandidate{return fail("different actual source class roles")}
                if len(row.Methods)!=len(lowerNames){return fail("different exact class method roster")}
                count:=0
                for j,m:=range row.Methods{
                    if m.Name!=lowerNames[j]||m.Declaration==""||m.DeclarationSHA256==""||m.BodySHA256==""{return fail("different actual concrete method source")}
                    if m.Public{count++}
                    if m.Public!=(len(m.PublicShape)!=0){return fail("different public vs private member shape")}
                }
                if count!=9{return fail("different exact concrete public method roster")}
            }
            if selectedClasses!=1{return fail("missing unique selected class")}
            // Input ordering cannot alter the stable returned-class inventory.
            reverse,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,[]*types.Named{alternate,child})
            if e!=nil||!reflect.DeepEqual(projection,reverse){return fail("different class order canonical projection")}
            for _,wrong:=range [][]*types.Named{{child},{child,child},{child,tree},{alternate,alternate}}{
                if got,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,wrong);e==nil||got!=nil{return fail("accepted missing, duplicate or unrelated actual concrete class")}
            }
            publicNamed:=types.Unalias(contract.Origin.Type().(*types.Signature).Results().At(0).Type()).(*types.Named)
            _,publicMethods,e:=typedIROwnedFactoryInterfaceSourceFor(p,publicNamed);if e!=nil{return nil,e}
            key,value:=publicMethods["Key"],publicMethods["Value"]
            if key==nil||value==nil||key==value||!types.Identical(key.Type(),value.Type()){return fail("missing exact same-signature checked public source method mutation control")}
            pubPkg:=p.SourcePackage(p.packageIDs[publicNamed.Obj().Pkg()])
            var keyID *ast.Ident
            for id,obj:=range pubPkg.Info.Defs{if obj==key{if keyID!=nil{return fail("duplicate original public source key identifier")};keyID=id}}
            if keyID==nil{return fail("missing exact actual source key identifier")}
            pubPkg.Info.Defs[keyID]=value
            got,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,classes)
            pubPkg.Info.Defs[keyID]=key
            if e==nil||got!=nil{return fail("accepted substituted same-signature actual public method source")}
            recovered,e:=typedIROwnedFactoryPublicProjectionFor(p,contract,"closed",errorRoot,treeField,lower,rootSpec,classes)
            if e!=nil||!reflect.DeepEqual(projection,recovered){return fail("different restored exact public projection")}
        }
        evidence=append(evidence,typedIRActualOriginalDBFactoryEvidence{d.priorABI,librarySHA,profile.AuthoredSourceSHA256,candidate,rendered,projection})
    }
    if evidence[0].Candidate.CandidateABI==evidence[1].Candidate.CandidateABI{return fail("conflated forward and reverse generated candidate identities")}
    if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE")=="1"&&(evidence[0].Rendered.GeneratedABI==evidence[1].Rendered.GeneratedABI||evidence[0].Rendered.SelectedLowerABI==evidence[1].Rendered.SelectedLowerABI){return fail("conflated generated direction ABI")}
    if os.Getenv("RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION")=="1"&&(evidence[0].Projection==nil||evidence[1].Projection==nil||evidence[0].Projection.ProjectionABI==evidence[1].Projection.ProjectionABI||!reflect.DeepEqual(evidence[0].Projection.Classes,evidence[1].Projection.Classes)){return fail("different direction/class projection receipts")}
    return json.Marshal(evidence)
}
