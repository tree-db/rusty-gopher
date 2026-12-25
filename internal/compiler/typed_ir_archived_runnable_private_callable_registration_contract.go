package compiler

import(
    "fmt"
    "go/token"
    "go/types"
    "sort"
)

// Exact V13 private callable storage registration candidate consumed
// only in the final bounded observer ownership transaction. The
// original assignment stores an opaque callable value; it does not
// invoke the foreign/linkname target. No native linkage or provider,
// universal callable behavior or original startup equivalence follows.
type typedIROwnedArchivedRunnablePrivateCallableRegistration struct{
    Root typedIROwnedArchivedRetainedRootRequest `json:"actual_original_explicit_init_root"`
    Registration typedIRArchivedOwnedCallableRegistrationReceipt `json:"actual_checked_source_registration"`
    Global typedIROwnedArchivedCombinedGlobalObserver `json:"actual_original_private_callable_storage_observers"`
    UnenteredOriginalReferences []typedIRArchiveDiagnosticSourceReference `json:"original_unentered_callable_storage_references"`
}
func typedIROwnedArchivedRunnablePrivateRegistrationsFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation)([]typedIROwnedArchivedRunnablePrivateCallableRegistration,error){
    fail:=func(detail string)([]typedIROwnedArchivedRunnablePrivateCallableRegistration,error){return nil,fmt.Errorf("unproved exact bounded private startup callable registration: %s",detail)}
    if source==nil||observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.Observers==nil||observed.candidate==nil||
        observed.candidate.source!=source||observed.candidate.registration!=nil||observed.sourceRegistration==nil||observed.sourceRegistration.program!=source||
        observed.candidate.disposition==nil||observed.candidate.disposition.program!=source||
        typedIROwnedArchivedCombinedIRPlanner(observed.Dynamic.IR.scratch,observed.Dynamic.IR.bindings,source)!=observed.Dynamic.planner{
        return fail("actual exact combined generated/retained source registry and V13 plan")
    }
    c:=observed.candidate;q:=observed.Dynamic.IR.bindings.Graph;plan:=observed.sourceRegistration
    if q==nil||q.archiveCutObservation==nil||q.archiveCutObservation.combinedStartup!=c||q.archiveCutObservation.registration!=nil{return fail("actual separate source registration custody, no graph registration authority")}
    if len(plan.rows)==0||len(plan.rows)!=len(plan.byOrigin){return fail("actual complete explicit source registration roster")}
    roots:=map[string]typedIROwnedArchivedStartupRootDisposition{}
    for _,row:=range c.disposition.AllOriginalRootRows{
        if row.OpaqueRegistrationSourceID==""{continue}
        if roots[row.OpaqueRegistrationSourceID].OpaqueRegistrationSourceID!=""{return fail("unique actual opaque registration root")}
        roots[row.OpaqueRegistrationSourceID]=row
    }
    globals:=map[string]typedIROwnedArchivedCombinedGlobalObserver{}
    for _,row:=range observed.Observers.Globals{if globals[row.Source.ID].Source.ID!=""{return fail("unique actual global observer")};globals[row.Source.ID]=row}
    entered:=map[*types.Func]bool{}
    for _,inst:=range q.Instances(){if inst==nil{return fail("actual graph instance")};if inst.Origin!=nil{entered[inst.Origin]=true}}
    out:=[]typedIROwnedArchivedRunnablePrivateCallableRegistration{}
    for origin,binding:=range plan.byOrigin{
        if binding==nil||origin==nil||binding.origin!=origin||binding.global==nil||binding.assignment==nil||binding.use==nil{
            return fail("actual exact registration source objects")
        }
        spec:=binding.receipt.Spec;row,ok:=roots[spec.BodylessID]
        if !ok||row.SelectedForObservation||row.Source.Kind!="explicit_init_function"||row.Source.Package!=spec.Package||
            row.NativePackageIndex!=spec.NativePackageIndex||row.Source.Ordinal!=spec.RootOrdinal||row.Source.Owner!=spec.RootOwner||
            row.Source.GoFile!=spec.GoFile||row.Source.GoSHA256!=spec.GoSHA256||row.Source.RootSHA256!=spec.RootSHA256||
            binding.receipt.Status!="exact_checked_source_registration_opaque_callable_storage_and_effect_unresolved_no_linkage_or_provider"{
            continue
        }
        root:=row.root;g,ok:=globals[spec.GlobalID]
        if !ok||root.decl==nil||root.decl.Body==nil||root.pkg==nil||root.pkg.Info==nil||root.pkg.Type==nil||root.explicit==nil||
            len(root.decl.Body.List)!=1||root.decl.Body.List[0]!=binding.assignment||binding.assignment.Tok!=token.ASSIGN||
            len(binding.assignment.Lhs)!=1||len(binding.assignment.Rhs)!=1||binding.assignment.Rhs[0]!=binding.use||
            root.pkg.Info.Uses[binding.use]!=origin||origin.Pkg()!=root.pkg.Type||binding.global.Pkg()!=root.pkg.Type||
            binding.global.Exported()||typedIRArchiveDiagnosticGlobalID(binding.global)!=spec.GlobalID||
            typedIRStockRootExprObject(binding.assignment.Lhs[0],root.pkg.Info)!=binding.global||
            entered[origin]||len(g.ActualSource)!=0||len(g.ActualIR)!=0||g.InitializerOwner!=""||g.SelectedInitializer{
            continue
        }
        if _,ok:=binding.global.Type().(*types.Signature);!ok||!types.Identical(origin.Type(),binding.global.Type()){continue}
        if id,ok:=plan.checkUse(origin,binding.use);!ok||id!=spec.BodylessID{continue}
        type refKey struct{Owner,Access,File,FileSHA,SHA string;Start,End int}
        expected:=map[refKey]bool{}
        for _,ref:=range spec.GlobalReferences{
            k:=refKey{ref.Owner,ref.Access,ref.GoFile,ref.GoSHA256,ref.SHA256,ref.Start,ref.End}
            if expected[k]{return fail("duplicate exact registration global reference")};expected[k]=true
        }
        all:=append(append([]typedIRArchiveDiagnosticSourceReference(nil),g.HandSource...),g.OutsideSource...)
        if len(all)!=len(expected){continue}
        valid:=true
        for _,ref:=range all{
            k:=refKey{ref.Owner,ref.Access,ref.GoFile,ref.GoSHA256,ref.SHA256,ref.Start,ref.End}
            if ref.Target!=spec.GlobalID||!expected[k]{valid=false;break};delete(expected,k)
        }
        if !valid||len(expected)!=0{continue}
        sort.Slice(all,func(i,j int)bool{if all[i].GoFile!=all[j].GoFile{return all[i].GoFile<all[j].GoFile};return all[i].Start<all[j].Start})
        out=append(out,typedIROwnedArchivedRunnablePrivateCallableRegistration{row.Source,binding.receipt,g,all})
    }
    sort.Slice(out,func(i,j int)bool{a,b:=out[i].Root,out[j].Root;if a.Package!=b.Package{return a.Package<b.Package};return a.Ordinal<b.Ordinal})
    return out,nil
}
