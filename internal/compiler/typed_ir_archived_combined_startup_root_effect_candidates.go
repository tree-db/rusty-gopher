package compiler

// After the actual single combined graph/CFG, classify bounded original
// startup value-construction effects and their exact direct observer
// census. All original roots remain explicit. Literal value effects do
// not decide final runtime ownership: outside/unentered source, opaque,
// hand, dynamic and transitive effects must be discharged independently.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "sort"
)

type typedIROwnedArchivedRootObserverJoin struct {
    GlobalID string `json:"global_id"`
    Exported bool `json:"source_exported"`
    ActualSource int `json:"actual_combined_source_references"`
    ActualIR int `json:"actual_combined_ir_references"`
    HandSource int `json:"hand_source_references_unprobed"`
    OutsideSource int `json:"outside_source_references_unentered"`
    NonReadSourceUses int `json:"syntactic_write_or_address_uses"`
}
type typedIROwnedArchivedRootEffectCandidate struct {
    Source typedIROwnedArchivedRetainedRootRequest `json:"source"`
    NativePackageIndex int `json:"native_package_index"`
    OriginalSourceFact string `json:"original_source_fact"`
    Selected bool `json:"selected_in_actual_combined_graph"`
    SourceEffect string `json:"checked_source_effect_candidate"`
    CheckedValueType string `json:"checked_value_type,omitempty"`
    CheckedConstant string `json:"actual_checker_constant_exact_value,omitempty"`
    CheckedTextError string `json:"actual_checked_canonical_text_error_message,omitempty"`
    CheckedValueBytes int64 `json:"checked_finite_value_layout_bytes,omitempty"`
    CheckedValueSlots int `json:"checked_finite_value_layout_slots,omitempty"`
    ObserverJoin []typedIROwnedArchivedRootObserverJoin `json:"actual_source_ir_observer_join"`
    ObservedByHandCutOnly bool `json:"observed_by_hand_cut_only"`
    ObservedByHandAndOutside bool `json:"observed_by_hand_and_outside_unentered"`
    SourceEffectOwnershipCandidate string `json:"source_effect_ownership_candidate_no_runtime_grant"`
    Disposition string `json:"root_disposition_no_omission_authority"`
    ConservativeSourceRootDependencies []string `json:"all_syntactic_potential_original_initializer_dependencies"`
    ConservativeSourceUnknownCalls int `json:"all_syntactic_unresolved_call_sites"`
    ConservativeSourceOpaqueCalls int `json:"all_syntactic_opaque_call_sites"`
    ConservativeSourceBodylessCalls int `json:"all_syntactic_bodyless_call_sites"`
    ConservativeRetainedDependencyClosure bool `json:"in_conservative_source_retained_effect_dependency_closure"`
}
type typedIROwnedArchivedRootEffectCandidates struct {
    Status string `json:"status"`
    AllRoots []typedIROwnedArchivedRootEffectCandidate `json:"all_original_source_root_effect_candidates"`
    RootCount int `json:"all_original_source_root_count"`
    OpaqueStartupOwners int `json:"opaque_startup_owners_unresolved"`
    OpaqueStartupRows []typedIROwnedArchivedStartupOpaqueDisposition `json:"all_original_opaque_startup_rows_unresolved"`
    OpaqueCallables int `json:"actual_opaque_callables_unresolved_effects"`
    OpaqueCallableRows []typedIROwnedV11ObservedInstance `json:"actual_opaque_callable_rows_unresolved"`
    DynamicSites int `json:"actual_dynamic_sites_unresolved_effects"`
    HandBodies int `json:"actual_hand_source_bodies_unprobed"`
    HandBodyIDs []string `json:"actual_hand_source_body_ids_unprobed"`
    ClosureFrames int `json:"actual_closure_frames"`
    SourceValueEffects int `json:"bounded_checked_value_assignment_source_effect_candidates"`
    SourceTextErrorEffects int `json:"checked_canonical_text_error_allocation_source_effect_candidates"`
    SelectedOriginalRoots int `json:"actual_selected_original_roots"`
    DependencyClosureScope string `json:"source_retained_dependency_closure_scope"`
    ConservativeRetainedRootClosureCount int `json:"source_retained_dependency_closure_root_count"`
    SourceEffectCandidatesOutsideClosure int `json:"source_effect_candidates_outside_conservative_closure_no_omission_grant"`
    AdditionalOriginalRootPreviewRequests []typedIROwnedArchivedRetainedRootRequest `json:"additional_original_value_root_preview_requests_no_execution_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
    OmissionAuthority bool `json:"omission_authority"`
}

// Complete finite value layout, including all omitted array/record
// slots. This does not infer generated representation or external
// effects; it rejects pointer-bearing/opaque value leaves instead of
// treating immediate zero-element counts as full type proof.
func typedIROwnedArchivedFiniteStartupValueLayout(p *IRProgram,t types.Type)(int64,int,bool){
    if p==nil||p.Compiler==nil||p.GoSizes==nil||t==nil{return 0,0,false}
    const capSlots=16384
    const capBytes=16<<20
    var count func(types.Type,map[types.Type]bool)(int,bool)
    count=func(t types.Type,seen map[types.Type]bool)(int,bool){
        if t==nil{return 0,false};t=types.Unalias(t)
        if seen[t]{return 0,false}
        if n,ok:=t.(*types.Named);ok{
            obj:=n.Obj()
            if obj==nil||obj.Pkg()==nil||p.Compiler.pkgs[obj.Pkg().Path()]==nil||
                p.Compiler.pkgs[obj.Pkg().Path()].Type!=obj.Pkg()||obj.Type()!=n.Origin(){return 0,false}
            seen[t]=true;v,ok:=count(n.Underlying(),seen);delete(seen,t);return v,ok
        }
        switch x:=t.(type){
        case *types.Basic:
            if x.Info()&types.IsConstType==0||x.Info()&types.IsUntyped!=0||x.Kind()==types.UnsafePointer{return 0,false}
            return 1,true
        case *types.Array:
            if x.Len()<0||x.Len()>capSlots{return 0,false}
            seen[t]=true;per,ok:=count(x.Elem(),seen);delete(seen,t)
            if !ok||per<0||per>capSlots||per!=0&&x.Len()>int64(capSlots/per){return 0,false}
            return int(x.Len())*per,true
        case *types.Struct:
            if x.NumFields()>capSlots{return 0,false}
            seen[t]=true;total:=0
            for i:=0;i<x.NumFields();i++{n,ok:=count(x.Field(i).Type(),seen);if !ok||n<0||n>capSlots-total{delete(seen,t);return 0,false};total+=n}
            delete(seen,t);return total,true
        default:return 0,false
        }
    }
    slots,ok:=count(t,map[types.Type]bool{});if !ok{return 0,0,false}
    bytes:=p.GoSizes.Sizeof(t)
    if bytes<0||bytes>capBytes{return 0,0,false}
    return bytes,slots,true
}
func typedIROwnedArchivedRootEffectsFor(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport,errorsPlan *typedIROwnedArchivedCombinedErrorPlan)(*typedIROwnedArchivedRootEffectCandidates,error){
    fail:=func(reason string)(*typedIROwnedArchivedRootEffectCandidates,error){return nil,fmt.Errorf("unproved actual original startup effect/observer candidate join: %s",reason)}
    if source==nil||dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||
        dynamic.IR==nil||dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||dynamic.IR.bindings==nil||
        dynamic.IR.bindings.Graph==nil{return fail("actual same complete combined graph and CFG")}
    q:=dynamic.IR.bindings.Graph;cut:=q.archiveCutObservation
    if cut==nil||cut.combinedStartup==nil||cut.combinedStartup.disposition==nil{return fail("complete original source root disposition")}
    disposition:=cut.combinedStartup.disposition
    if disposition.program!=source||disposition.selection==nil||disposition.selection.program!=source||
        disposition.executionReady||disposition.ExecutionAuthority||disposition.OmissionAuthority{return fail("distinct nonemitting complete startup source plan")}
    if errorsPlan==nil||errorsPlan.Status!="checked_actual_combined_error_operations_source_only_no_startup_authority"||
        errorsPlan.source!=source||errorsPlan.program!=dynamic.IR.scratch||errorsPlan.bindings!=dynamic.IR.bindings||errorsPlan.planner!=dynamic.planner||
        errorsPlan.stock==nil||errorsPlan.constructor==nil||errorsPlan.dependency==nil||errorsPlan.constructor.source==nil||
        errorsPlan.constructor.source.graph!=errorsPlan.dependency||errorsPlan.constructor.exportedNew==nil{return fail("actual exact canonical checked text-error constructor source proof")}
    if err:=errorsPlan.dependency.revalidateSource();err!=nil{return nil,err}
    obs,err:=typedIROwnedArchivedCombinedObserverCensusFor(source,dynamic);if err!=nil{return nil,err}
    if obs==nil||obs.Status!="checked_actual_combined_direct_global_source_and_ir_observation_no_effect_or_omission_authority"{return fail("actual complete same-graph direct observer census")}
    out:=&typedIROwnedArchivedRootEffectCandidates{Status:"actual_original_source_root_effect_and_direct_observer_candidates_no_execution_or_omission_authority",
        AllRoots:[]typedIROwnedArchivedRootEffectCandidate{},OpaqueStartupOwners:len(disposition.OpaqueOwners),
        OpaqueStartupRows:append([]typedIROwnedArchivedStartupOpaqueDisposition(nil),disposition.OpaqueOwners...),
        OpaqueCallables:len(obs.OpaqueInstances),OpaqueCallableRows:append([]typedIROwnedV11ObservedInstance(nil),obs.OpaqueInstances...),
        DynamicSites:obs.DynamicSites,HandBodies:len(obs.HandBodies),HandBodyIDs:append([]string(nil),obs.HandBodies...),ClosureFrames:obs.ClosureFrames,
        AdditionalOriginalRootPreviewRequests:[]typedIROwnedArchivedRetainedRootRequest{},
        DependencyClosureScope:"selected_unresolved_effect_actual_direct_hand_exported_mutable_blank_seeded_all_syntactic_reference_closure_outside_only_still_unresolved_no_omission"}
    globals:=map[string]typedIROwnedArchivedCombinedGlobalObserver{}
    for _,row:=range obs.Globals{
        if row.Source.ID==""||globals[row.Source.ID].Source.ID!=""{return fail("unique actual original global observer roster")}
        globals[row.Source.ID]=row
    }
    sourceRoster:=source.archiveSource.graph.ownedSource.report.SourceReferences
    if sourceRoster==nil||!sourceRoster.Complete||len(globals)!=len(sourceRoster.Globals){return fail("actual original global roster completeness")}
    seen:=map[string]bool{}
    for _,r:=range disposition.AllOriginalRootRows{
        root:=r.root;key:=r.Source.Owner+fmt.Sprintf(":%s:%d",r.Source.Kind,r.Source.Ordinal)
        if seen[key]||root.pkg==nil||root.pkg.Type==nil||root.pkg.Info==nil||root.Request!=r.Source{return fail("unique actual original root source pointer")}
        seen[key]=true
        row:=typedIROwnedArchivedRootEffectCandidate{Source:r.Source,NativePackageIndex:r.NativePackageIndex,OriginalSourceFact:r.SourceFact,
            Selected:r.SelectedForObservation,SourceEffect:"unresolved_original_source_effect",ObserverJoin:[]typedIROwnedArchivedRootObserverJoin{},
            Disposition:"retain_original_unresolved_effect_owner_no_omission_authority"}
        if row.Selected{out.SelectedOriginalRoots++}
        actualDirect,hand,outside,nonRead,exported,blank:=0,0,0,0,false,false
        switch r.Source.Kind{
        case "variable_initializer":
            yes,e:=disposition.checkedInitializer(root.pkg,r.Source.Ordinal,root.initializer);if e!=nil||yes!=row.Selected{return fail("actual checked original initializer pointer")}
            init:=root.initializer
            for _,v:=range init.Lhs{
                if v==nil||v.Pkg()!=root.pkg.Type{return fail("actual original initializer output object")}
                if v.Name()=="_"{blank=true;continue}
                id:=typedIRArchiveDiagnosticGlobalID(v);o,ok:=globals[id]
                if !ok||id==""||o.InitializerOwner!=r.Source.Owner||o.SelectedInitializer!=row.Selected||o.Source.Package!=r.Source.Package||
                    o.Source.Name!=v.Name(){return fail("actual exact initializer/global observer join")}
                j:=typedIROwnedArchivedRootObserverJoin{GlobalID:id,Exported:v.Exported(),ActualSource:len(o.ActualSource),ActualIR:len(o.ActualIR),
                    HandSource:len(o.HandSource),OutsideSource:len(o.OutsideSource)}
                for _,ref:=range o.ActualSource{if ref.Access!="read"{j.NonReadSourceUses++}}
                for _,ref:=range o.HandSource{if ref.Access!="read"{j.NonReadSourceUses++}}
                for _,ref:=range o.OutsideSource{if ref.Access!="read"{j.NonReadSourceUses++}}
                actualDirect+=j.ActualSource+j.ActualIR;hand+=j.HandSource;outside+=j.OutsideSource;nonRead+=j.NonReadSourceUses
                exported=exported||j.Exported;row.ObserverJoin=append(row.ObserverJoin,j)
            }
            if len(init.Lhs)==1&&!blank{
                v:=init.Lhs[0];t:=v.Type()
                if root.pkg.Info.TypeOf(init.Rhs)!=nil{
                    if r.SourceFact=="actual_checker_constant_rhs_source_only"{
                        tv:=root.pkg.Info.Types[init.Rhs]
                        layoutBytes,slots,finite:=typedIROwnedArchivedFiniteStartupValueLayout(source,t)
                        if finite&&slots==1&&tv.Value!=nil&&tv.Value.Kind()!=constant.Unknown{
                            if basic,ok:=types.Unalias(t).Underlying().(*types.Basic);ok&&basic.Info()&types.IsConstType!=0{
                                row.SourceEffect="checked_constant_unboxed_value_assignment_only_source_effect_candidate"
                                row.CheckedValueType=typedIRDiagnosticTypeDisplay(t);row.CheckedConstant=tv.Value.ExactString()
                                row.CheckedValueBytes=layoutBytes;row.CheckedValueSlots=slots;out.SourceValueEffects++
                            }
                        }
                    }else if r.SourceFact=="actual_checked_constant_array_record_rhs_source_only"&&r.AggregateShape!=nil&&types.Identical(root.pkg.Info.TypeOf(init.Rhs),t){
                        again,ok:=typedIRArchivedCheckedConstantAggregate(root.pkg.Info,init.Rhs)
                        layoutBytes,slots,finite:=typedIROwnedArchivedFiniteStartupValueLayout(source,t)
                        if ok&&again==*r.AggregateShape&&finite{
                            row.SourceEffect="checked_finite_constant_array_record_value_assignment_only_source_effect_candidate"
                            row.CheckedValueType=typedIRDiagnosticTypeDisplay(t);row.CheckedValueBytes=layoutBytes;row.CheckedValueSlots=slots;out.SourceValueEffects++
                        }
                    }else if r.SourceFact=="actual_checked_canonical_text_error_root_source_only"{
                        // Actual pinned canonical New source constructor
                        // has independently checked fresh errorString
                        // allocation shape. Rejoin each actual original
                        // RHS pointer/object and constant message; no
                        // opaque stock startup/provider or identity
                        // omission is inferred from this source effect.
                        call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
                        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail("actual canonical text-error initializer call")}
                        obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(root.pkg.Info,call.Fun)
                        arg:=root.pkg.Info.Types[ast.Unparen(call.Args[0])]
                        builtinError:=types.Universe.Lookup("error")
                        if obj!=errorsPlan.constructor.exportedNew||sel!=nil||generic||kind!="direct_function"||
                            arg.Value==nil||arg.Value.Kind()!=constant.String||builtinError==nil||!types.Identical(t,builtinError.Type()){
                            return fail("actual canonical text-error constructor/object/constant source identity")
                        }
                        row.SourceEffect="checked_canonical_text_error_unique_allocation_only_source_effect_candidate"
                        row.CheckedValueType=typedIRDiagnosticTypeDisplay(t);row.CheckedTextError=constant.StringVal(arg.Value);out.SourceTextErrorEffects++
                    }
                }
            }
        case "explicit_init_function":
            yes,e:=disposition.checkedExplicit(root.pkg,r.Source.Ordinal,root.explicit,root.decl)
            if e!=nil||yes!=row.Selected{return fail("actual checked original explicit-init pointer")}
        default:return fail("actual root kind")
        }
        row.ObservedByHandCutOnly=hand>0&&actualDirect==0&&outside==0
        row.ObservedByHandAndOutside=hand>0&&outside>0
        row.SourceEffectOwnershipCandidate="unresolved_original_source_effect_ownership"
        if row.SourceEffect!="unresolved_original_source_effect"{
            if row.Selected{row.SourceEffectOwnershipCandidate="selected_original_source_value_effect_retained_in_actual_preview"}else{
                // Prefer material generation over an unproved omission:
                // an exact current root request can be added to the
                // next nonemitting combined CFG observation, not
                // automatically executed or omitted.
                out.AdditionalOriginalRootPreviewRequests=append(out.AdditionalOriginalRootPreviewRequests,row.Source)
                switch{
                case actualDirect!=0:row.SourceEffectOwnershipCandidate="actual_generated_or_retained_value_observer_requires_original_root"
                case row.ObservedByHandCutOnly:row.SourceEffectOwnershipCandidate="hand_cut_only_source_value_observer_requires_explicit_effect_owner"
                case row.ObservedByHandAndOutside:row.SourceEffectOwnershipCandidate="hand_and_outside_source_value_observers_unresolved"
                case exported||blank||nonRead!=0:row.SourceEffectOwnershipCandidate="exported_blank_or_mutable_original_source_value_effect_retained"
                case outside!=0:row.SourceEffectOwnershipCandidate="outside_original_source_value_observers_unentered_effect_ownership_unproved"
                default:row.SourceEffectOwnershipCandidate="no_direct_source_value_observer_but_external_transitive_effect_ownership_unproved"
                }
            }
        }
        if row.Selected{row.Disposition="actual_selected_original_root_retained_no_execution_authority"}else if actualDirect!=0{
            row.Disposition="actual_generated_or_retained_root_observer_requires_preservation"
        }else if blank||exported||nonRead!=0{
            row.Disposition="blank_exported_or_mutable_source_global_effect_observer_unproved_retain"
        }else if hand!=0{
            row.Disposition="actual_hand_cut_source_observer_requires_explicit_hand_effect_ownership"
        }else if outside!=0{
            row.Disposition="outside_original_source_observers_unentered_not_discharged_retain"
        }else if len(row.ObserverJoin)!=0{
            row.Disposition="no_direct_checked_global_observer_in_current_census_external_and_transitive_effects_unproved_retain"
        }
        out.AllRoots=append(out.AllRoots,row)
    }
    out.RootCount=len(out.AllRoots)
    if out.RootCount!=disposition.InitializerCount+disposition.ExplicitCount||out.RootCount!=len(disposition.AllOriginalRootRows)||
        out.SelectedOriginalRoots!=disposition.RetainedProjectionCount{return fail("actual complete original effect-root roster")}
    // Conservative dependence closure: every selected original root,
    // still-unresolved source effect, actually observed global, hand
    // observer, exported/blank/mutable source place remains a seed.
    // Read every direct syntactic original startup projection (including
    // nested closure syntax) and preserve any referenced original
    // initializer root. Unknown indirect/opaque effects are never
    // discharged by this closure.
    proposed:=[]string{}
    for _,row:=range cut.rows{if row.ID!=""{proposed=append(proposed,row.ID)}}
    sort.Strings(proposed)
    report:=source.archiveSource.graph.ownedSource.report
    projected,err:=typedIRArchivedOwnedStartupCandidateCensus(report,proposed);if err!=nil{return nil,err}
    if len(projected.Roots)!=len(out.AllRoots)||len(projected.OpaqueStartupPackages)!=out.OpaqueStartupOwners{return fail("complete conservative original source startup projection")}
    keyFor:=func(owner,kind string,ordinal int)string{return fmt.Sprintf("%s:%s:%d",owner,kind,ordinal)}
    byKey:=map[string]*typedIROwnedArchivedRootEffectCandidate{}
    globalRoot:=map[string]string{}
    retained:=map[string]bool{};queue:=[]string{}
    for i:=range out.AllRoots{
        row:=&out.AllRoots[i];key:=keyFor(row.Source.Owner,row.Source.Kind,row.Source.Ordinal)
        if byKey[key]!=nil{return fail("unique exact effect root dependency identity")};byKey[key]=row
        for _,g:=range row.ObserverJoin{if globalRoot[g.GlobalID]!=""{return fail("unique actual global initializer dependency")};globalRoot[g.GlobalID]=key}
        seed:=row.Selected||row.SourceEffect=="unresolved_original_source_effect"||
            row.Disposition=="actual_generated_or_retained_root_observer_requires_preservation"||
            row.Disposition=="actual_hand_cut_source_observer_requires_explicit_hand_effect_ownership"||
            row.Disposition=="blank_exported_or_mutable_source_global_effect_observer_unproved_retain"
        if seed{retained[key]=true;queue=append(queue,key)}
        row.ConservativeSourceRootDependencies=[]string{}
    }
    consumed:=map[string]bool{}
    for _,sourceRoot:=range projected.Roots{
        key:=keyFor(sourceRoot.Owner,sourceRoot.Kind,sourceRoot.Index);row:=byKey[key]
        if row==nil||consumed[key]||sourceRoot.Package!=row.Source.Package||sourceRoot.PackageIndex!=row.NativePackageIndex||
            sourceRoot.GoFile!=row.Source.GoFile||sourceRoot.GoSHA256!=row.Source.GoSHA256||sourceRoot.SHA256!=row.Source.RootSHA256{return fail("actual original physical root projection identity")}
        consumed[key]=true
        deps:=map[string]bool{}
        for _,ix:=range sourceRoot.All.References{
            if ix<0||ix>=len(report.SourceReferences.Sites){return fail("actual original source projection reference index")}
            ref:=report.SourceReferences.Sites[ix]
            if ref.Kind!="global"{continue}
            if dep:=globalRoot[ref.Target];dep!=""&&dep!=key{deps[dep]=true}
        }
        for dep:=range deps{row.ConservativeSourceRootDependencies=append(row.ConservativeSourceRootDependencies,dep)}
        sort.Strings(row.ConservativeSourceRootDependencies)
        row.ConservativeSourceUnknownCalls=len(sourceRoot.All.Unknown)
        row.ConservativeSourceOpaqueCalls=len(sourceRoot.All.Opaque)
        row.ConservativeSourceBodylessCalls=len(sourceRoot.All.Bodyless)
    }
    if len(consumed)!=len(byKey){return fail("complete conservative root source dependency roster")}
    for i:=0;i<len(queue);i++{
        owner:=byKey[queue[i]]
        for _,dep:=range owner.ConservativeSourceRootDependencies{
            if byKey[dep]==nil{return fail("actual original source initializer dependency")}
            if !retained[dep]{retained[dep]=true;queue=append(queue,dep)}
        }
    }
    for key,row:=range byKey{
        row.ConservativeRetainedDependencyClosure=retained[key]
        if retained[key]{out.ConservativeRetainedRootClosureCount++}else if row.SourceEffect!="unresolved_original_source_effect"{
            out.SourceEffectCandidatesOutsideClosure++
        }
    }
    return out,nil
}

// Prefer genuine generated original root stores over an unproved
// omission. Before the next combined worklist, derive exact additional
// rooted source units from the complete current checked source plan.
// Selection is only a nonemitting CFG request; the later actual
// canonical constructor/IR/source observer effect proof remains
// independently mandatory and may refuse.
func typedIROwnedArchivedStartupMaterialRootRequests(source *IRProgram,base *typedIROwnedArchivedStartupDispositionPlan)([]typedIROwnedArchivedRetainedRootRequest,error){
    fail:=func(reason string)([]typedIROwnedArchivedRetainedRootRequest,error){return nil,fmt.Errorf("unproved material original startup root preview requests: %s",reason)}
    if source==nil||base==nil||base.program!=source||base.selection==nil||base.selection.program!=source||
        base.executionReady||base.ExecutionAuthority||base.OmissionAuthority||source.archiveSource==nil||source.archiveSource.graph==nil||
        source.archiveSource.graph.checker==nil{return fail("actual complete source-only startup disposition")}
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    if len(base.AllOriginalRootRows)!=base.InitializerCount+base.ExplicitCount{return fail("complete actual original root roster")}
    out:=[]typedIROwnedArchivedRetainedRootRequest{}
    for _,row:=range base.AllOriginalRootRows{
        if row.SelectedForObservation||row.Source.Kind!="variable_initializer"{continue}
        root:=row.root
        yes,e:=base.checkedInitializer(root.pkg,row.Source.Ordinal,root.initializer)
        if e!=nil||yes{return fail("different actual unselected source root")}
        init:=root.initializer
        if len(init.Lhs)!=1||init.Lhs[0]==nil||init.Lhs[0].Name()=="_"||typedIRArchiveDiagnosticGlobalID(init.Lhs[0])==""{continue}
        v:=init.Lhs[0];t:=v.Type();rhs:=root.pkg.Info.TypeOf(init.Rhs)
        if t==nil||rhs==nil{continue}
        selected:=false
        switch row.SourceFact{
        case "actual_checker_constant_rhs_source_only":
            tv:=root.pkg.Info.Types[init.Rhs];_,slots,finite:=typedIROwnedArchivedFiniteStartupValueLayout(source,t)
            if scalar,ok:=types.Unalias(t).Underlying().(*types.Basic);ok&&scalar.Info()&types.IsConstType!=0&&
                tv.Value!=nil&&tv.Value.Kind()!=constant.Unknown&&finite&&slots==1{selected=true}
        case "actual_checked_constant_array_record_rhs_source_only":
            again,ok:=typedIRArchivedCheckedConstantAggregate(root.pkg.Info,init.Rhs)
            _,_,finite:=typedIROwnedArchivedFiniteStartupValueLayout(source,t)
            if row.AggregateShape!=nil&&ok&&again==*row.AggregateShape&&finite&&types.Identical(rhs,t){selected=true}
        case "actual_checked_canonical_text_error_root_source_only":
            // Actual selected source checker proof only here. The later
            // actual canonical constructor source/IR binding independently
            // confirms fresh allocation semantics and distinct identity.
            if typedIRArchiveDiagnosticCheckedTextErrorRoot(source.archiveSource.graph.checker,root.pkg,init){selected=true}
        }
        if selected{out=append(out,row.Source)}
    }
    return out,nil
}
