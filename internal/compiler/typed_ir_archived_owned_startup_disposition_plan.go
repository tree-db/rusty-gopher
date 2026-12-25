package compiler

// Full original source root ledger for a separate combined graph
// observation. This constructor cannot authorize execution or omission.
// All selected original source and opaque startup package rows remain
// explicit. A future executable disposition must prove exact observable
// effects and actual retained graph/IR dependencies independently.
import (
    "fmt"
    "go/ast"
    "go/types"
    "sort"
)

type typedIROwnedArchivedStartupRootDisposition struct {
    Source typedIROwnedArchivedRetainedRootRequest `json:"source"`
    NativePackageIndex int `json:"native_package_index"`
    SelectedForObservation bool `json:"selected_for_nonemitting_combined_observation"`
    SourceFact string `json:"source_fact"`
    Disposition string `json:"disposition"`
    StartupBodylessSourceID string `json:"startup_bodyless_source_id,omitempty"`
    OpaqueRegistrationSourceID string `json:"opaque_registration_source_id,omitempty"`
    AggregateShape *typedIRArchivedConstantAggregateFact `json:"aggregate_shape,omitempty"`
    root typedIROwnedArchivedRetainedRoot
}
type typedIROwnedArchivedStartupOpaqueDisposition struct {
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    Disposition string `json:"disposition"`
    Standard bool `json:"selected_standard"`
    GORoot bool `json:"selected_goroot"`
    GoFiles []string `json:"selected_go_files_metadata_only"`
    AssemblyFiles []string `json:"selected_assembly_files_metadata_only"`
    SelectedExportPresent bool `json:"selected_export_path_present_metadata_only"`
}
type typedIROwnedArchivedStartupDispositionPlan struct {
    program *IRProgram
    selection *typedIROwnedArchivedRetainedStartupSelection
    executionReady bool // deliberately false in this observation-only constructor
    Status string `json:"status"`
    AllOriginalRootRows []typedIROwnedArchivedStartupRootDisposition `json:"all_original_root_rows"`
    OpaqueOwners []typedIROwnedArchivedStartupOpaqueDisposition `json:"opaque_startup_owners"`
    InitializerCount int `json:"original_variable_initializer_count"`
    ExplicitCount int `json:"original_explicit_init_count"`
    RetainedProjectionCount int `json:"selected_nonemitting_root_count"`
    ExecutionAuthority bool `json:"execution_authority"`
    OmissionAuthority bool `json:"omission_authority"`
}
type typedIROwnedArchivedStartupDispositionKey struct {
    pkg,kind string
    ordinal int
}
func typedIROwnedArchivedStartupDispositionForObservation(p *IRProgram,selected *typedIROwnedArchivedRetainedStartupSelection,
        startup *typedIRArchivedOwnedStartupAdapterPlan,registration *typedIRArchivedOwnedCallableRegistrationPlan)(*typedIROwnedArchivedStartupDispositionPlan,error){
    fail:=func(reason string)(*typedIROwnedArchivedStartupDispositionPlan,error){return nil,fmt.Errorf("unproved actual complete original startup disposition observation: %s",reason)}
    if p==nil||selected==nil||selected.program!=p||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||
        p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||selected.full==nil||
        !selected.full.Complete||selected.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"{return fail("actual exact retained source registry")}
    if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
    report:=p.archiveSource.graph.ownedSource.report
    if report==nil||report.StartupRoots!=selected.full||selected.AllOriginalRoots!=selected.full||
        (p.ownedV7.archiveStartup!=nil)!=(startup!=nil)||(p.ownedV7.archiveRegistration!=nil)!=(registration!=nil)||
        startup!=nil&&startup.program!=p||registration!=nil&&registration.program!=p{return fail("actual original source inventory and explicit source supplements")}
    out:=&typedIROwnedArchivedStartupDispositionPlan{program:p,selection:selected,
        Status:"complete_original_startup_source_disposition_observation_no_execution_or_omission_authority",
        AllOriginalRootRows:[]typedIROwnedArchivedStartupRootDisposition{},OpaqueOwners:[]typedIROwnedArchivedStartupOpaqueDisposition{}}
    type sourceReceipt struct {pkg,kind string; index,ordinal int; owner,file,fileSHA,rootSHA,id string}
    startupByRoot:=map[typedIROwnedArchivedStartupDispositionKey]sourceReceipt{}
    registrationByRoot:=map[typedIROwnedArchivedStartupDispositionKey]sourceReceipt{}
    if startup!=nil{
        if len(startup.byOrigin)!=len(startup.Receipts){return fail("complete startup source adapter roster")}
        for fn,b:=range startup.byOrigin{
            if fn==nil||b==nil||b.origin!=fn||b.call==nil||b.use==nil||b.source==nil||b.receipt.Status!="source_bound_startup_only_observation_no_provider_or_execution"{return fail("actual startup source binding")}
            r:=b.receipt.Source;k:=typedIROwnedArchivedStartupDispositionKey{r.Package,r.RootKind,r.RootOrdinal}
            if _,dup:=startupByRoot[k];dup||r.BodylessID==""{return fail("unique exact startup source root")}
            startupByRoot[k]=sourceReceipt{r.Package,r.RootKind,r.NativePackageIndex,r.RootOrdinal,r.RootOwner,r.RootGoFile,r.RootGoSHA256,r.RootSHA256,r.BodylessID}
        }
    }
    if registration!=nil{
        if len(registration.byOrigin)!=len(registration.rows){return fail("complete opaque registration source roster")}
        for fn,b:=range registration.byOrigin{
            if fn==nil||b==nil||b.origin!=fn||b.assignment==nil||b.use==nil||b.global==nil||b.receipt.Status!="exact_checked_source_registration_opaque_callable_storage_and_effect_unresolved_no_linkage_or_provider"{return fail("actual opaque callable registration source binding")}
            r:=b.receipt.Spec;k:=typedIROwnedArchivedStartupDispositionKey{r.Package,"explicit_init_function",r.RootOrdinal}
            if _,dup:=registrationByRoot[k];dup||r.BodylessID==""{return fail("unique actual registration source root")}
            registrationByRoot[k]=sourceReceipt{r.Package,"explicit_init_function",r.NativePackageIndex,r.RootOrdinal,r.RootOwner,r.GoFile,r.GoSHA256,r.RootSHA256,r.BodylessID}
        }
    }
    roots:=make([]typedIROwnedArchivedRetainedRoot,0,len(selected.allInitializers)+len(selected.allExplicit))
    for _,r:=range selected.allInitializers{roots=append(roots,r)}
    for _,r:=range selected.allExplicit{roots=append(roots,r)}
    sort.Slice(roots,func(i,j int)bool{
        a,b:=roots[i],roots[j]
        if a.NativePackageIndex!=b.NativePackageIndex{return a.NativePackageIndex<b.NativePackageIndex}
        if a.Request.Kind!=b.Request.Kind{return a.Request.Kind=="variable_initializer"}
        return a.Request.Ordinal<b.Request.Ordinal
    })
    seen:=map[typedIROwnedArchivedStartupDispositionKey]bool{}
    for _,root:=range roots{
        req:=root.Request;k:=typedIROwnedArchivedStartupDispositionKey{req.Package,req.Kind,req.Ordinal}
        if seen[k]||root.pkg==nil||root.pkg.Type==nil||root.pkg.Type.Path()!=req.Package||
            root.NativePackageIndex<0||root.NativePackageIndex>=len(selected.full.Packages){return fail("complete unique original pointer root roster")}
        seen[k]=true;native:=selected.full.Packages[root.NativePackageIndex]
        if native.Index!=root.NativePackageIndex||native.Package!=req.Package||native.Status!="source_startup_roots_checked"{return fail("exact native source owner order")}
        row:=typedIROwnedArchivedStartupRootDisposition{Source:req,NativePackageIndex:root.NativePackageIndex,SourceFact:"unresolved_source_root_effect",Disposition:"retained_original_root_unresolved_no_effect_or_omission_authority",root:root}
        switch req.Kind{
        case "variable_initializer":
            yes,e:=selected.checkedInitializer(root.pkg,req.Ordinal,root.initializer);if e!=nil{return nil,e}
            row.SelectedForObservation=yes;out.InitializerCount++
            if req.Ordinal<0||req.Ordinal>=len(native.Initializers){return fail("actual native initializer ordinal")}
            original:=native.Initializers[req.Ordinal]
            if original.Owner!=req.Owner||original.GoFile!=req.GoFile||original.GoSHA256!=req.GoSHA256||original.SHA256!=req.RootSHA256{return fail("actual source initializer extent")}
            if original.RHSIsCheckerConstant{row.SourceFact="actual_checker_constant_rhs_source_only"}
            if original.RHSIsCheckedTextErrorConstructor{row.SourceFact="actual_checked_canonical_text_error_root_source_only"}
            init:=root.initializer
            if len(init.Lhs)==1&&init.Lhs[0]!=nil&&init.Lhs[0].Name()!="_"&&init.Lhs[0].Parent()==root.pkg.Type.Scope()&&
                root.pkg.Type.Scope().Lookup(init.Lhs[0].Name())==init.Lhs[0]&&root.pkg.Info.TypeOf(init.Rhs)!=nil&&types.Identical(root.pkg.Info.TypeOf(init.Rhs),init.Lhs[0].Type()){
                if fact,ok:=typedIRArchivedCheckedConstantAggregate(root.pkg.Info,init.Rhs);ok{row.SourceFact="actual_checked_constant_array_record_rhs_source_only";row.AggregateShape=&fact}
            }
        case "explicit_init_function":
            if req.Ordinal<0||req.Ordinal>=len(native.InitFunctions)||native.InitFunctions[req.Ordinal]!=req.Owner{return fail("actual original explicit initializer owner")}
            yes,e:=selected.checkedExplicit(root.pkg,req.Ordinal,root.explicit,root.decl);if e!=nil{return nil,e}
            row.SelectedForObservation=yes;out.ExplicitCount++
        default:return fail("actual source root kind")
        }
        exact:=func(r sourceReceipt)bool{return r.pkg==req.Package&&r.kind==req.Kind&&r.index==root.NativePackageIndex&&
            r.ordinal==req.Ordinal&&r.owner==req.Owner&&r.file==req.GoFile&&r.fileSHA==req.GoSHA256&&r.rootSHA==req.RootSHA256}
        if r,ok:=startupByRoot[k];ok{
            if !exact(r){return fail("different explicit startup adapter root physical custody")}
            row.SourceFact="explicit_selected_startup_bodyless_source_observation_not_runtime_provider";row.StartupBodylessSourceID=r.id;delete(startupByRoot,k)
        }
        if r,ok:=registrationByRoot[k];ok{
            if !exact(r)||row.StartupBodylessSourceID!=""{return fail("different opaque callable registration root physical custody")}
            row.SourceFact="explicit_opaque_callable_registration_source_only_no_linkage";row.OpaqueRegistrationSourceID=r.id;delete(registrationByRoot,k)
        }
        if row.SelectedForObservation{out.RetainedProjectionCount++;row.Disposition="selected_for_separate_nonemitting_root_observation_no_execution_authority"}
        out.AllOriginalRootRows=append(out.AllOriginalRootRows,row)
    }
    opaque:=map[string]bool{}
    for _,name:=range p.archiveSource.graph.opaque{if name==""||opaque[name]{return fail("unique actual opaque selected source owners")};opaque[name]=true}
    selectedOpaque:=map[string]typedIRSelectedListPackage{}
    for _,row:=range p.archiveSource.rows{
        if !opaque[row.ImportPath]{continue}
        if selectedOpaque[row.ImportPath].ImportPath!=""||!row.Standard||!row.Goroot||!row.DepOnly||row.ForTest!=""||!p.StockPaths[row.ImportPath]{return fail("actual opaque selected stock owner metadata")}
        selectedOpaque[row.ImportPath]=row
    }
    for ordinal,owner:=range selected.full.Packages{
        if owner.Index!=ordinal{return fail("exact full native package order")}
        if owner.Status=="opaque_startup_unprobed"{
            row,ok:=selectedOpaque[owner.Package]
            if !ok||len(owner.Initializers)!=0||len(owner.InitFunctions)!=0{return fail("actual opaque source remains unprobed")}
            out.OpaqueOwners=append(out.OpaqueOwners,typedIROwnedArchivedStartupOpaqueDisposition{
                Package:owner.Package,NativePackageIndex:ordinal,Disposition:"retained_opaque_original_startup_effect_unprobed",
                Standard:row.Standard,GORoot:row.Goroot,GoFiles:append([]string(nil),row.GoFiles...),AssemblyFiles:append([]string(nil),row.SFiles...),
                SelectedExportPresent:row.Export!=""})
            delete(selectedOpaque,owner.Package)
        }
    }
    if len(selectedOpaque)!=0||len(out.OpaqueOwners)!=len(opaque){return fail("complete original opaque startup metadata, no source effects inferred")}

    if len(startupByRoot)!=0||len(registrationByRoot)!=0||out.InitializerCount!=selected.AllVariableInitializers||
        out.ExplicitCount!=selected.AllExplicitInits||out.RetainedProjectionCount!=len(selected.Rows){return fail("complete original source and supplement root census")}
    return out,nil
}
func(p *typedIROwnedArchivedStartupDispositionPlan) checkedInitializer(pkg *Package,ordinal int,root *types.Initializer)(bool,error){
    if p==nil||p.program==nil||p.selection==nil||p.selection.program!=p.program||p.executionReady||p.ExecutionAuthority||p.OmissionAuthority||
        p.Status!="complete_original_startup_source_disposition_observation_no_execution_or_omission_authority"{return false,fmt.Errorf("different source-only combined original startup disposition")}
    return p.selection.checkedInitializer(pkg,ordinal,root)
}
func(p *typedIROwnedArchivedStartupDispositionPlan) checkedExplicit(pkg *Package,ordinal int,fn *types.Func,d *ast.FuncDecl)(bool,error){
    if p==nil||p.program==nil||p.selection==nil||p.selection.program!=p.program||p.executionReady||p.ExecutionAuthority||p.OmissionAuthority||
        p.Status!="complete_original_startup_source_disposition_observation_no_execution_or_omission_authority"{return false,fmt.Errorf("different source-only combined original startup disposition")}
    return p.selection.checkedExplicit(pkg,ordinal,fn,d)
}

// Build the initial combined source-root observation request set from the
// actual generated global/source census and exact explicit startup source
// receipts. Later actual combined IR dependency discovery may supply
// additional physical root requests; they are rejoined by the same
// checked source selector. No source name is an implicit root/grant.
func typedIROwnedArchivedStartupObservationRequests(p *IRProgram,globals *typedIROwnedArchiveLibraryGlobalPlan,
    startup *typedIRArchivedOwnedStartupAdapterPlan,additional []typedIROwnedArchivedRetainedRootRequest)([]typedIROwnedArchivedRetainedRootRequest,error){
    fail:=func(reason string)([]typedIROwnedArchivedRetainedRootRequest,error){return nil,fmt.Errorf("unproved actual combined startup source root requests: %s",reason)}
    if p==nil||globals==nil||globals.source!=p||p.ownedV7==nil||
        (p.ownedV7.archiveStartup!=nil)!=(startup!=nil)||startup!=nil&&startup.program!=p{return fail("actual source/global census and explicit source startup plan")}
    actual,err:=typedIROwnedArchivedRetainedStartupRequestsFromGlobals(globals);if err!=nil{return nil,err}
    requests:=map[typedIROwnedArchivedStartupDispositionKey]typedIROwnedArchivedRetainedRootRequest{}
    add:=func(r typedIROwnedArchivedRetainedRootRequest)bool{
        key:=typedIROwnedArchivedStartupDispositionKey{r.Package,r.Kind,r.Ordinal}
        if old,exists:=requests[key];exists{return old==r}
        if r.Package==""||r.Ordinal<0||r.Owner==""||r.GoFile==""||!typedIRManualCanonicalDigest(r.GoSHA256)||!typedIRManualCanonicalDigest(r.RootSHA256)||
            r.Kind!="variable_initializer"&&r.Kind!="explicit_init_function"{return false}
        requests[key]=r;return true
    }
    for _,r:=range actual{if !add(r){return fail("different actual generated global root")}}
    if startup!=nil{
        if len(startup.byOrigin)!=len(startup.Receipts){return fail("complete actual explicit startup source plan")}
        for _,binding:=range startup.byOrigin{
            if binding==nil||binding.receipt.Status!="source_bound_startup_only_observation_no_provider_or_execution"{return fail("actual explicit source adapter observation")}
            r:=binding.receipt.Source
            req:=typedIROwnedArchivedRetainedRootRequest{r.Package,r.RootKind,r.RootOrdinal,r.RootOwner,r.RootGoFile,r.RootGoSHA256,r.RootSHA256}
            if !add(req){return fail("different exact explicit source adapter root")}
        }
    }
    for _,r:=range additional{if !add(r){return fail("different additional actual dependency source root")}}
    out:=make([]typedIROwnedArchivedRetainedRootRequest,0,len(requests))
    for _,r:=range requests{out=append(out,r)}
    sort.Slice(out,func(i,j int)bool{
        a,b:=out[i],out[j];if a.Package!=b.Package{return a.Package<b.Package}
        if a.Kind!=b.Kind{return a.Kind=="variable_initializer"}
        return a.Ordinal<b.Ordinal
    })
    // Independently bind all requested physical root keys against current
    // real checker objects; the combined graph selects by these pointers.
    if _,err:=typedIROwnedArchivedRetainedStartupSelect(p,out);err!=nil{return nil,err}
    return out,nil
}
