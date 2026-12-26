package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
)

const typedIROwnedV12Schema="go2rust-manual-adapters/v12"
const typedIROwnedV12SourcePolicy="ordinary-archived-owned-cut-with-startup-v1"

func (in *typedIROwnedV7Input) archiveSourceIntent()bool{
 if in==nil||in.archiveCut==nil||in.archiveCut.Schema!=typedIROwnedV11Schema||in.archiveCut.SourcePolicy!=typedIROwnedV11SourcePolicy{return false}
 switch in.manifest.Schema{
 case typedIROwnedV11Schema:return in.archiveStartup==nil&&len(in.archiveStartupRaw)==0&&in.archiveResourceManifestPath==""&&in.archiveRegistration==nil&&len(in.archiveRegistrationRaw)==0&&in.archiveStartupManifestPath==""
 case typedIROwnedV12Schema:
  return in.archiveStartup!=nil&&in.archiveStartup.Schema==typedIROwnedV12Schema&&in.archiveStartup.SourcePolicy==typedIROwnedV12SourcePolicy&&
   len(in.archiveStartupRaw)>0&&in.archiveResourceManifestPath!=""&&in.archiveResourceManifestPath!=in.path&&in.archiveRegistration==nil&&len(in.archiveRegistrationRaw)==0&&in.archiveStartupManifestPath==""
 case typedIROwnedV13Schema:
  return in.archiveRegistration!=nil&&in.archiveRegistration.Schema==typedIROwnedV13Schema&&in.archiveRegistration.SourcePolicy==typedIROwnedV13SourcePolicy&&
    len(in.archiveRegistrationRaw)>0&&in.archiveStartupManifestPath!=""&&in.archiveStartupManifestPath!=in.path&&
    in.archiveStartup!=nil&&in.archiveStartup.Schema==typedIROwnedV12Schema&&in.archiveStartup.SourcePolicy==typedIROwnedV12SourcePolicy&&len(in.archiveStartupRaw)>0&&
    in.archiveResourceManifestPath!=""&&in.archiveResourceManifestPath!=in.path&&in.archiveResourceManifestPath!=in.archiveStartupManifestPath
 default:return false
 }
}

func typedIROwnedV11PhysicalInput(root,relative,sha string)error{
 if !typedIRProjectRelative(relative){return fmt.Errorf("noncanonical explicit hand dependency path")}
 full:=filepath.Join(root,filepath.FromSlash(relative))
 if !in(root,full){return fmt.Errorf("explicit hand dependency outside manifest directory")}
 actual,err:=filepath.EvalSymlinks(full)
 if err!=nil||actual!=full{return fmt.Errorf("noncanonical physical hand dependency %s",relative)}
 info,err:=os.Lstat(actual)
 if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular physical hand dependency %s",relative)}
 raw,err:=os.ReadFile(actual)
 if err!=nil{return err}
 if typedIRManualDigest(raw)!=sha{return fmt.Errorf("changed explicit hand dependency %s",relative)}
 return nil
}

func typedIROwnedV11CheckAssets(root string,m typedIROwnedV11Manifest)error{
 for _,asset:=range m.HandAssets{
  physical,raw,err:=typedIRManualRustBytes(root,asset.RustFile)
  if err!=nil{return err}
  if physical==""||typedIRManualDigest(raw)!=asset.RustSHA256{return fmt.Errorf("changed explicit hand asset %s",asset.RustFile)}
 }
 if err:=typedIROwnedV11PhysicalInput(root,m.Cargo.ManifestFile,m.Cargo.ManifestSHA256);err!=nil{return err}
 return typedIROwnedV11PhysicalInput(root,m.Cargo.LockFile,m.Cargo.LockSHA256)
}

func typedIROwnedV11RecheckSourceOnly(in *typedIROwnedV7Input,p *IRProgram)error{
 if in==nil||!in.archiveSourceIntent()||p==nil||p.Compiler==nil||p.ownedV7!=in||
 in.program!=nil||in.owner!=nil||in.typeNode!=nil||in.typeFile!=0||in.derived!=nil||len(in.operations)!=0||in.modules==nil||
 p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil{
  return fmt.Errorf("different actual source-only archived owned resource snapshot")
 }
 path,current,err:=typedIRManualInputBytes(p,in.path)
 if err!=nil||path!=in.path{return fmt.Errorf("different actual archived owned manifest input path")}
 if in.archiveStartup==nil{
  if !bytes.Equal(current,in.raw){return fmt.Errorf("changed actual archived owned manifest input")}
 }else{
  if in.archiveRegistration!=nil{
   if !bytes.Equal(current,in.archiveRegistrationRaw){return fmt.Errorf("changed explicit opaque registration supplement input")}
   actual,physical,e:=typedIRReadArchivedOwnedCallableStartupManifest(in.root,in.archiveRegistration)
   if e!=nil||physical!=in.archiveStartupManifestPath||!bytes.Equal(actual,in.archiveStartupRaw){return fmt.Errorf("changed retained explicit startup manifest")}
  }else if !bytes.Equal(current,in.archiveStartupRaw){return fmt.Errorf("changed explicit startup supplement input")}
  actual,physical,e:=typedIRReadArchivedOwnedStartupResourceManifest(in.root,in.archiveStartup)
  if e!=nil||physical!=in.archiveResourceManifestPath||!bytes.Equal(actual,in.raw){return fmt.Errorf("changed retained original archived resource manifest")}
 }
 if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,in.modules);err!=nil{return fmt.Errorf("archived owned source module snapshot: %w",err)}
 if err:=p.archiveSource.verify(p);err!=nil{return fmt.Errorf("archived owned authenticated source snapshot: %w",err)}
 return nil
}

type typedIROwnedV11CutRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Emission string `json:"emission"`
 Source *typedIROwnedV11AuthorReport `json:"source"`
 Operations []typedIROwnedV11OperationObservation `json:"operation_boundaries"`
 Startup string `json:"startup"`
 Projection *typedIROwnedProjectionSource `json:"projection_source,omitempty"`
 InterfaceRoster *typedIROwnedV11InterfaceRoster `json:"interface_roster,omitempty"`
 RequiredErrorRoots []typedIRArchivedOwnedRequiredErrorRoot `json:"required_error_roots,omitempty"`
 SourceProofRefusals []string `json:"source_proof_refusals"`
 InstanceGraph *typedIROwnedV11GraphReport `json:"instance_graph,omitempty"`
 ProjectedDeferredStartupGraph *typedIROwnedV11GraphReport `json:"projected_deferred_startup_graph,omitempty"`
 ProjectedDeferredStartupFailure string `json:"projected_deferred_startup_failure,omitempty"`
 EntryGraph *typedIROwnedV11GraphReport `json:"entry_only_graph,omitempty"`
 ObservedByteResults []*typedIROwnedObservedByteSource `json:"entry_only_observed_byte_results,omitempty"`
 SingleViewSources *typedIROwnedV11SingleViewSourceReport `json:"entry_only_single_view_sources,omitempty"`
 ByteInputSources *typedIROwnedV11ByteInputSourceReport `json:"entry_only_byte_input_sources,omitempty"`
 LifecycleSources *typedIROwnedV11LifecycleSourceReport `json:"entry_only_lifecycle_sources,omitempty"`
 EntryLayout *typedIROwnedV11EntryLayoutReport `json:"entry_only_source_layout,omitempty"`
 EntryIR *typedIROwnedV11EntryIRReport `json:"entry_only_ir,omitempty"`
 EntryDynamic *typedIROwnedV12EntryDynamicReport `json:"entry_only_provisional_dynamic,omitempty"`
 Combined *typedIROwnedArchivedCombinedObservation `json:"combined_candidate,omitempty"`
 CombinedRefusal string `json:"combined_candidate_refusal,omitempty"`
 EntryGlobalObservation *typedIROwnedArchiveLibraryGlobalPlan `json:"entry_only_global_source_observation,omitempty"`
 RetainedStartupPreview *typedIROwnedArchivedRetainedStartupPreview `json:"retained_startup_cfg_preview,omitempty"`
 RetainedStartupPreviewRefusal string `json:"retained_startup_cfg_preview_refusal,omitempty"`
 EntryHandles *typedIROwnedV11EntryHandleIRReport `json:"entry_only_handle_ir,omitempty"`
 EntrySingleViewIR []*typedIROwnedArchivedSingleViewIRProof `json:"entry_only_single_view_ir,omitempty"`
 EntryIRLayout *typedIROwnedV11EntryIRLayoutReport `json:"entry_only_ir_layout,omitempty"`
 ObservedByteIR []*typedIROwnedV11ObservedByteIRReport `json:"entry_only_observed_byte_ir,omitempty"`
 ByteInputIR *typedIROwnedV11ByteInputIRReport `json:"entry_only_byte_input_ir,omitempty"`
 ReadonlyConsumerIR []typedIROwnedV11ReadonlyConsumerIRObservation `json:"entry_only_readonly_consumer_ir,omitempty"`
 EntryIRRefusals []string `json:"entry_only_ir_refusals"`
 EntrySourceRefusals []string `json:"entry_only_source_refusals"`
 StartupSupplementSHA256 string `json:"startup_supplement_sha256,omitempty"`
 RetainedResourceManifestSHA256 string `json:"retained_resource_manifest_sha256,omitempty"`
 StartupAdapters []typedIRArchivedOwnedStartupAdapterReceipt `json:"startup_adapters_source_observations,omitempty"`
 OpaqueRegistrationSupplementSHA256 string `json:"opaque_registration_supplement_sha256,omitempty"`
 OpaqueCallableRegistrations []typedIRArchivedOwnedCallableRegistrationReceipt `json:"opaque_callable_registration_source_observations,omitempty"`
}
func (r *typedIROwnedV11CutRefusal)Error()string{
 raw,err:=json.Marshal(r);if err!=nil{return "refused explicit archived resource cut before emission"}
 return string(raw)
}

// This prebind intentionally cannot admit terminals or generate a partial
// crate. It runs actual independent checked source/ABI joins and the
// available projected-constructor source proof, retaining all original
// startup roots as unresolved. Future operation-specific executable
// proofs must replace these precise refusal boundaries, not bypass them.
func (in *typedIROwnedV7Input) bindArchiveSourceCut(p *IRProgram)error{
 return in.observeArchiveSourceCut(p,false)
}
func (in *typedIROwnedV7Input) observeArchiveSourceCut(p *IRProgram,libraryOnly bool,projections ...*typedIRArchivedProjectedMethodsPlan)error{
 if in==nil||in.archiveLibrary!=nil&&in.archiveCombined!=nil||libraryOnly!=(in.archiveLibrary!=nil||in.archiveCombined!=nil){return fmt.Errorf("different explicit private source observation mode")}
 combinedOnly:=in.archiveCombined!=nil
 if len(projections)>1||len(projections)==1&&(!combinedOnly||projections[0]==nil||projections[0].source!=p||projections[0].input==nil||projections[0].input.observer==nil||projections[0].input.observer.combined!=in.archiveCombined){return fmt.Errorf("different actual explicit projected source observation scope")}
 if !in.archiveSourceIntent()||p==nil||p.Compiler==nil||p.ownedV7!=in||in.program!=nil||in.owner!=nil||
 p.archiveSource==nil||in.modules==nil||p.manualOrdinaryResources!=nil||len(p.Files)<2{return fmt.Errorf("missing exact archived owned source registry")}
 if err:=typedIROwnedV11CheckAssets(in.root,*in.archiveCut);err!=nil{return err}
 if err:=typedIROwnedV11RecheckSourceOnly(in,p);err!=nil{return err}
 // Deep-copy input through the closed decoded form. Author observations
 // must not mutate the authenticated input or grant an emitter profile.
 spec,err:=typedIROwnedV11Decode(in.raw);if err!=nil{return err}
 recomputed,report:=typedIROwnedV11Author(p,spec)
 if report==nil||len(report.Operations)!=len(spec.Adapters){return fmt.Errorf("incomplete actual archived owned source operation observations")}
 want,err:=json.Marshal(in.archiveCut);if err!=nil{return err}
 got,err:=json.Marshal(recomputed);if err!=nil{return err}
 if !bytes.Equal(want,got){report.Refusals=append(report.Refusals,"actual checked source ABI/manifest differs")}
 out:=&typedIROwnedV11CutRefusal{Schema:"go2rust-owned-archive-cut-refusal/v1",Stage:"source_prebind",Emission:"refused_before_terminal_or_ir_grant",Source:report,Operations:[]typedIROwnedV11OperationObservation{},Startup:"all checked source initializers retained; no effect ownership or execution authority assigned",SourceProofRefusals:[]string{},EntrySourceRefusals:[]string{},EntryIRRefusals:[]string{}}
 owner,ownerErr:=typedIROwnedV11CheckedNamed(p,spec.Resource.Package,spec.Resource.Type)
 child,childErr:=typedIROwnedV11CheckedNamed(p,spec.Child.Package,spec.Child.Type)
 for j,op:=range spec.Adapters{
  obs:=report.Operations[j]
  if obs.Status=="refused"{out.Operations=append(out.Operations,obs);continue}
  obs.Status="refused_unimplemented_executable_contract"
  switch op.Mode{
  case "construct_owned_projected":
   obs.Detail="actual projected-constructor source proof does not yet authorize original fresh-owner callback/cleanup effects or actual projected IR"
   if ownerErr==nil&&obs.Source!=nil{
    projection,e:=typedIROwnedProjectionSourceFenceWithArchiveObservation(p,owner,obs.Source.origin,op.ProjectedFields,true)
    if e!=nil{obs.Detail="existing projection source/snapshot theorem at prebind: "+e.Error()+"; "+obs.Detail;out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else{
     if out.Projection!=nil{return fmt.Errorf("duplicate actual archived owned projected constructor proof")}
     out.Projection=projection
     obs.Detail="actual original projected constructor field/literal source and archived source snapshot checked; fresh-owner callback/cleanup effects and actual projected IR remain unproved"
    }
   }
  case "read_owned_observed":obs.Detail="actual observer-bounded byte result ownership and synchronous argument IR proof required"
  case "read_scalar_error":obs.Detail="actual checked atomic lifecycle/error and synchronous argument IR proof required"
  case "derive_interface":obs.Detail="actual cross-package concrete alternatives, regular-root runtime guard and retained bound lineage/IR proof required"
  case "retire_idempotent_checked":obs.Detail="actual original atomic/lock/cleanup lifecycle contract required"
  case "retire_checked":obs.Detail="actual original selected cursor retirement/effect contract required"
  case "observe_scalar","operate_void","observe_error":obs.Detail="actual selected derived dynamic/reached dispatch and lifecycle contract required"
  case "read_view_single":obs.Detail="actual transient single-result observer lifetime/IR proof required"
  case "generated_method":obs.Detail="actual generated original delegate or growing Copy consumer/heap contract required"
  default:obs.Detail="unsupported explicit operation mode"
  }
  // Exercise the existing executable-profile source theorems on the
  // genuine original declarations where their checked signature fits.
  // A successful narrow theorem is not a later-stage executable grant;
  // a failure is the actual measured source boundary, not a guessed
  // package-shaped refusal.
  if ownerErr==nil&&childErr==nil&&obs.Source!=nil&&op.Mode!="construct_owned_projected"{
   n:=owner;if op.Owner=="child"{n=child}
   oldMode:=""
   switch op.Mode{
   case "read_owned_observed","read_scalar_error":oldMode="read_owned"
   case "derive_interface":oldMode="derive_owned_interface"
   case "retire_idempotent_checked","retire_checked":oldMode="retire_idempotent"
   case "observe_scalar","operate_void","observe_error","generated_method":oldMode=op.Mode
   }
   if oldMode!=""{
    derived:=child;if oldMode!="derive_owned_interface"{derived=nil}
    c,e:=typedIROwnedLifecycleContractFor(p,n,obs.Source.origin,oldMode,derived)
    if e==nil{
     switch op.Mode{
     case "read_owned_observed":e=typedIROwnedLifecycleFreshByteReturns(p,c)
     case "read_scalar_error":_,e=typedIROwnedLifecycleGuardFor(p,c,nil,nil)
     case "derive_interface":e=typedIROwnedLifecycleDirectFreshReturns(p,c)
     case "retire_idempotent_checked","retire_checked":
      g,guardErr:=typedIROwnedLifecycleGuardFor(p,c,nil,nil)
      if guardErr!=nil{e=guardErr}else{e=typedIROwnedLifecycleDirectBoolRetire(p,g)}
     }
    }
    if e!=nil{obs.Detail=e.Error()+"; "+obs.Detail}
   }
  }
  out.Operations=append(out.Operations,obs)
 }
 // The normal compiler cannot emit from this observation. Exact
 // original source-interface and required error-root identity facts
 // precede a graph exploration with the proposed hand body cut. No
 // startup root or opaque owner is omitted.
 if len(report.Refusals)==0{
  roster,e:=typedIROwnedV11CheckedInterfaceRoster(p,spec)
  if e!=nil{out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else{out.InterfaceRoster=roster}
  roots,e:=typedIRArchivedOwnedRequiredErrorRoots(p,in.archiveCut)
  if e!=nil{out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else{out.RequiredErrorRoots=roots}
  var startup *typedIRArchivedOwnedStartupAdapterPlan
  if in.archiveStartup!=nil{
   out.StartupSupplementSHA256=typedIRManualDigest(in.archiveStartupRaw)
   out.RetainedResourceManifestSHA256=typedIRManualDigest(in.raw)
   selected,e:=typedIRBindArchivedOwnedStartupAdapters(p,in.root,in.archiveStartup,in.raw)
   if e!=nil{out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else if selected==nil{
    out.SourceProofRefusals=append(out.SourceProofRefusals,"missing actual source-bound startup adapter observation")
   }else{startup=selected;out.StartupAdapters=append([]typedIRArchivedOwnedStartupAdapterReceipt(nil),selected.Receipts...)}
  }
  var registration *typedIRArchivedOwnedCallableRegistrationPlan
  if in.archiveRegistration!=nil{
   out.OpaqueRegistrationSupplementSHA256=typedIRManualDigest(in.archiveRegistrationRaw)
   selected,e:=typedIRBindArchivedOwnedCallableRegistrations(p,in.archiveRegistration)
   if e!=nil{out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else if selected==nil{
    out.SourceProofRefusals=append(out.SourceProofRefusals,"missing actual source-bound opaque callable registration observation")
   }else{registration=selected;out.OpaqueCallableRegistrations=selected.receipts()}
  }
  if out.InterfaceRoster!=nil&&len(out.RequiredErrorRoots)==len(spec.ErrorRoots)&&(in.archiveStartup==nil||startup!=nil)&&(in.archiveRegistration==nil||registration!=nil){
   out.Stage="instance_graph_observation"
   if !libraryOnly{
    graph,e:=typedIROwnedV11ObserveGraphScopeWithDynamicRoots(p,spec,false,startup,nil,registration)
    if e!=nil{out.SourceProofRefusals=append(out.SourceProofRefusals,e.Error())}else{out.InstanceGraph=graph}
    // A distinct source-value demand projection retains all startup roots,
    // but never replaces the actual eager graph above or qualifies IR.
    // Only the explicit archived registration diagnostic profile opts in.
    if in.archiveRegistration!=nil&&out.InstanceGraph!=nil{
     projected,e:=typedIROwnedV11ObserveProjectedDeferredStartupGraph(p,spec,startup,registration)
     if e!=nil{out.ProjectedDeferredStartupFailure=e.Error()}else{out.ProjectedDeferredStartupGraph=projected}
    }
   }else{
    out.Stage="private_compile_only_source_observation"
    out.Startup="all original checked source initialization roots retained unexecuted; whole-program graph and execution not authorized by private library"
    if combinedOnly{out.Stage="explicit_combined_candidate_source_observation";out.Startup="all original checked source initialization roots retained; selected combined graph is candidate-only, no effect or execution ownership"}
   }
   // Separate entry-only diagnostic expressly excludes startup
   // expansion. It does not replace or qualify the full graph above.
   // Source observer candidates require an actual complete entry
   // observation; an incomplete entry graph remains explicit.
   entry,e:=typedIROwnedV11ObserveEntryGraph(p,spec)
   if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{
    out.EntryGraph=entry
    if entry.Status=="complete_source_graph_observation_not_execution"&&entry.graph!=nil&&entry.RootScope=="entry_only_diagnostic_without_startup_authority"&&!entry.StartupRootsQueued{
     bytes,e:=typedIROwnedV11ObserveOwnedByteSources(p,spec,entry.graph)
     if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{out.ObservedByteResults=bytes}
     views,e:=typedIROwnedV11ObserveSingleViewSources(p,spec,entry.graph)
     if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{out.SingleViewSources=views}
     inputs,e:=typedIROwnedV11ObserveByteInputs(p,spec,entry.graph)
     if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{out.ByteInputSources=inputs}
     lifecycle,e:=typedIROwnedV11ObserveLifecycleSources(p,spec,entry.graph)
     if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{out.LifecycleSources=lifecycle}
     layout,e:=typedIROwnedV11EntryLayoutSourceFence(p,spec,entry.graph)
     if e!=nil{out.EntrySourceRefusals=append(out.EntrySourceRefusals,e.Error())}else{out.EntryLayout=layout}
     // Actual disposable CFG of the four generated entry frames;
     // proposed hand source shells remain unlowered, no terminal or
     // provider state installed. Whole startup refusal retained above.
     ir,e:=typedIROwnedV11ObserveEntryIR(p,entry.graph)
     if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{
      out.EntryIR=ir
      if ir.Status=="complete_entry_cfg_observation_not_execution"{
       irLayout,e:=typedIROwnedV11EntryIRLayoutFence(p,spec,ir)
       if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.EntryIRLayout=irLayout}
       for _,source:=range out.ObservedByteResults{
        proof,e:=typedIROwnedV11ObservedByteResultIRFor(p,ir,source)
        if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.ObservedByteIR=append(out.ObservedByteIR,proof)}
       }
       if out.ByteInputSources!=nil{
        proof,e:=typedIROwnedV11ByteInputIRFor(p,ir,out.ByteInputSources)
        if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.ByteInputIR=proof}
       }
       consumers,e:=typedIROwnedV11ObserveReadonlyConsumerIR(ir,out.ObservedByteResults)
       if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.ReadonlyConsumerIR=consumers}
       if out.ByteInputSources!=nil{
        handles,e:=typedIROwnedV11EntryHandleIRFence(p,spec,ir,out.ByteInputSources.ForwardedBounds)
        if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.EntryHandles=handles}
       }
       dynamic,e:=typedIROwnedV12ObserveEntryDynamic(p,spec,out.InterfaceRoster,ir)
       if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{
        out.EntryDynamic=dynamic
        if combinedOnly&&dynamic!=nil&&dynamic.Status=="actual_provisional_dynamic_entry_cfg_bound_not_executable"{
         combined,e:=typedIROwnedArchivedObserveCombinedCandidate(p,in.archiveCombined,spec,out,startup,registration,projections...)
         if e!=nil{out.CombinedRefusal=e.Error()}else{out.Combined=combined}
        }
        // Separate nonemitting retained original startup root preview,
        // derived only from actual generated global slot uses. The
        // ordinary whole source graph and full original root inventory
        // remain separately unresolved; no runtime startup permission.
        if !libraryOnly&&in.archiveRegistration!=nil&&dynamic!=nil&&dynamic.Status=="actual_provisional_dynamic_entry_cfg_bound_not_executable"{
         globalPlan,e:=typedIROwnedArchivedEntryGlobalObservation(p,dynamic)
         if e!=nil{out.RetainedStartupPreviewRefusal=e.Error()}else{
          out.EntryGlobalObservation=globalPlan
          requests,e:=typedIROwnedArchivedRetainedStartupRequestsFromGlobals(globalPlan)
          if e!=nil{out.RetainedStartupPreviewRefusal=e.Error()}else{
           preview,e:=typedIROwnedArchivedObserveRetainedStartup(p,spec,requests)
           if e!=nil{out.RetainedStartupPreviewRefusal=e.Error()}else{out.RetainedStartupPreview=preview}
          }
         }
        }
        if dynamic!=nil&&dynamic.Status=="actual_provisional_dynamic_entry_cfg_bound_not_executable"&&out.SingleViewSources!=nil{
         for _,source:=range out.SingleViewSources.Observations{
          if source.Proof==nil{continue}
          proof,e:=typedIROwnedArchivedSingleViewIREntryObservation(dynamic.IR.scratch,dynamic.IR.bindings,source.Proof,dynamic.dispatch)
          if e!=nil{out.EntryIRRefusals=append(out.EntryIRRefusals,e.Error())}else{out.EntrySingleViewIR=append(out.EntrySingleViewIR,proof)}
         }
        }
       }
      }else{out.EntryIRRefusals=append(out.EntryIRRefusals,"actual disposable entry CFG incomplete; final entry IR use observations not probed")}
     }
    }else{out.EntrySourceRefusals=append(out.EntrySourceRefusals,"actual entry-only graph incomplete; observer source census not probed")}
   }
  }
 }
 return out
}
