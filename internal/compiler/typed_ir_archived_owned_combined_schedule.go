package compiler

// Held candidate source scheduler, separate from final runtime authority.
// Uses one actual combined registry and exact native package source
// order. Unknown source and opaque owners remain explicit; this helper
// does not install a startup scheduler or call a function.
import (
 "fmt"
 "go/types"
)

type typedIROwnedArchivedCombinedScheduleStep struct{
 NativeIndex int `json:"native_index"`
 Package string `json:"package"`
 Kind string `json:"kind"`
 SourceRoots []typedIROwnedArchivedRetainedRootRequest `json:"selected_original_source_roots,omitempty"`
 Instance IRInstanceID `json:"actual_instance,omitempty"`
 Symbol IRSymbolID `json:"actual_symbol,omitempty"`
 UnresolvedSource []typedIROwnedArchivedRetainedRootRequest `json:"unresolved_original_source_roots,omitempty"`
}
type typedIROwnedArchivedCombinedSchedule struct{
 Status string `json:"status"`
 OriginalRootOrder []typedIROwnedArchivedStartupRootDisposition `json:"complete_original_source_root_order_ledger"`
 Steps []typedIROwnedArchivedCombinedScheduleStep `json:"candidate_source_order"`
 SelectedRoots int `json:"selected_original_roots"`
 UnresolvedRoots int `json:"unresolved_original_roots"`
 OpaqueOwners int `json:"opaque_owners_unresolved"`
}

func typedIROwnedArchivedCombinedScheduleFor(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport)(*typedIROwnedArchivedCombinedSchedule,error){
 fail:=func(detail string)(*typedIROwnedArchivedCombinedSchedule,error){return nil,fmt.Errorf("unproved actual combined original source startup order: %s",detail)}
 if source==nil||dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||dynamic.IR==nil||
 dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||dynamic.planner==nil||
 typedIROwnedArchivedCombinedIRPlanner(dynamic.IR.scratch,dynamic.IR.bindings,source)!=dynamic.planner{return fail("same complete actual combined source/IR")}
 p,b:=dynamic.IR.scratch,dynamic.IR.bindings;q:=b.Graph;cut:=q.archiveCutObservation;c:=cut.combinedStartup
 selected:=c.disposition.selection
 if selected==nil||selected.full==nil||!selected.full.Complete{return fail("actual complete original root schedule")}
 allByNative:=map[int][]typedIROwnedArchivedStartupRootDisposition{}
 for _,row:=range c.disposition.AllOriginalRootRows{allByNative[row.NativePackageIndex]=append(allByNative[row.NativePackageIndex],row)}
 opaque:=map[int]typedIROwnedArchivedStartupOpaqueDisposition{}
 for _,row:=range c.disposition.OpaqueOwners{if opaque[row.NativePackageIndex].Package!=""{return fail("duplicate actual opaque startup owner")};opaque[row.NativePackageIndex]=row}
 out:=&typedIROwnedArchivedCombinedSchedule{Status:"candidate_original_source_order_no_effect_or_execution_authority",OriginalRootOrder:append([]typedIROwnedArchivedStartupRootDisposition(nil),c.disposition.AllOriginalRootRows...),Steps:[]typedIROwnedArchivedCombinedScheduleStep{}}
 seenSymbols:=map[IRSymbolID]bool{}
 for ordinal,owner:=range selected.full.Packages{
  if owner.Index!=ordinal||owner.Package==""{return fail("actual original native package index/order")}
  if row:=opaque[ordinal];row.Package!=""{
   if row.Package!=owner.Package||len(allByNative[ordinal])!=0{return fail("exact original opaque owner identity")}
   out.Steps=append(out.Steps,typedIROwnedArchivedCombinedScheduleStep{NativeIndex:ordinal,Package:owner.Package,Kind:"opaque_original_startup_owner_unresolved"});out.OpaqueOwners++
   continue
  }
  pkg:=source.Compiler.pkgs[owner.Package]
  if pkg==nil||pkg.Type==nil||pkg.Info==nil{return fail("actual original source startup owner")}
  rows:=allByNative[ordinal]
  selectedInit:=[]typedIROwnedArchivedRetainedRootRequest{}
  selectedExplicit:=[]typedIROwnedArchivedStartupRootDisposition{}
  unresolved:=[]typedIROwnedArchivedRetainedRootRequest{}
  initOrdinal,explicitOrdinal:=0,0
  for _,row:=range rows{
   root:=row.root
   if root.pkg!=pkg||root.Request!=row.Source||row.Source.Package!=owner.Package{return fail("exact original source root ownership")}
   var keep bool;var err error
   if root.initializer!=nil{
    if row.Source.Kind!="variable_initializer"||row.Source.Ordinal!=initOrdinal{return fail("actual original variable initialization order")};initOrdinal++
    keep,err=cut.checkedProjectedInitializer(pkg,row.Source.Ordinal,root.initializer)
    if keep{selectedInit=append(selectedInit,row.Source)}
   }else{
    if row.Source.Kind!="explicit_init_function"||row.Source.Ordinal!=explicitOrdinal||root.explicit==nil||root.decl==nil{return fail("actual original explicit init source order")};explicitOrdinal++
    keep,err=cut.checkedProjectedExplicit(pkg,row.Source.Ordinal,root.explicit,root.decl)
    if keep{selectedExplicit=append(selectedExplicit,row)}
   }
   if err!=nil{return nil,err}
   if keep!=row.SelectedForObservation{return fail("exact original selected source disposition")}
   if keep{out.SelectedRoots++}else{out.UnresolvedRoots++;unresolved=append(unresolved,row.Source)}
  }
  // The full original explicit-init inventory and selected-only
  // schedule are different rosters. Rejoin both; never schedule a root
  // simply because it appears in the full ledger.
  allExplicitCount:=0
  for fn,root:=range selected.allExplicit{
   if root.pkg!=pkg{continue}
   if fn==nil||root.explicit!=fn||root.Request.Ordinal<0||root.Request.Ordinal>=len(owner.InitFunctions)||
    owner.InitFunctions[root.Request.Ordinal]!=root.Request.Owner{return fail("exact full original explicit init pointer and order census")}
   allExplicitCount++
  }
  if initOrdinal!=len(pkg.Info.InitOrder)||initOrdinal!=len(owner.Initializers)||
   explicitOrdinal!=len(owner.InitFunctions)||explicitOrdinal!=allExplicitCount{return fail("complete actual source startup root census")}
  if len(selectedInit)!=len(selected.byPackage[pkg.Type])||len(selectedExplicit)!=len(selected.explicitByPackage[pkg.Type]){return fail("complete actual selected source startup root census")}
  for i,x:=range selected.byPackage[pkg.Type]{
   root,ok:=selected.allInitializers[x]
   if !ok||root.pkg!=pkg||root.initializer!=x||root.Request!=selectedInit[i]{return fail("exact selected original initializer schedule order")}
  }
  for i,fn:=range selected.explicitByPackage[pkg.Type]{
   if selectedExplicit[i].root.explicit!=fn{return fail("exact selected original explicit init schedule order")}
  }
  if len(unresolved)!=0{out.Steps=append(out.Steps,typedIROwnedArchivedCombinedScheduleStep{NativeIndex:ordinal,Package:owner.Package,Kind:"original_source_roots_unresolved_not_scheduled_or_omitted",UnresolvedSource:unresolved})}
  if len(selectedInit)!=0{
   id:=q.Initializer(pkg.Type);sym:=b.functions[id];fn:=p.Function(sym)
   if id==0||sym==0||seenSymbols[sym]||fn==nil||fn.Instance!=id||!fn.InitOwner||q.Instance(id)==nil||q.Instance(id).Package!=pkg{return fail("actual original combined synthetic owner")}
   seenSymbols[sym]=true
   out.Steps=append(out.Steps,typedIROwnedArchivedCombinedScheduleStep{NativeIndex:ordinal,Package:owner.Package,Kind:"candidate_original_generated_variable_initializer_owner",SourceRoots:selectedInit,Instance:id,Symbol:sym})
  }else if q.Initializer(pkg.Type)!=0{return fail("unexpected original synthetic owner for unselected roots")}
  for _,row:=range selectedExplicit{
   root:=row.root;ids:=q.byOrigin[root.explicit]
   if len(ids)!=1{return fail("exact concrete original explicit init instance")}
   id:=ids[0];symbol:=b.functions[id];fn:=p.Function(symbol);inst:=q.Instance(id)
   if symbol==0||seenSymbols[symbol]||fn==nil||fn.InitOwner||fn.Instance!=id||inst==nil||inst.Origin!=root.explicit||inst.Decl!=root.decl||
    inst.Package!=pkg||inst.External||inst.Signature==nil||inst.Signature.Recv()!=nil||inst.Signature.Params().Len()!=0||
    inst.Signature.Results().Len()!=0||!types.Identical(inst.Signature,root.explicit.Type()){return fail("actual original explicit init source/ABI")}
   seenSymbols[symbol]=true
   out.Steps=append(out.Steps,typedIROwnedArchivedCombinedScheduleStep{NativeIndex:ordinal,Package:owner.Package,Kind:"candidate_original_explicit_init_function",SourceRoots:[]typedIROwnedArchivedRetainedRootRequest{row.Source},Instance:id,Symbol:symbol})
  }
 }
 if out.SelectedRoots!=len(selected.Rows)||out.SelectedRoots+out.UnresolvedRoots!=len(c.disposition.AllOriginalRootRows)||
 out.OpaqueOwners!=len(c.disposition.OpaqueOwners){return fail("actual complete original source and opaque schedule status census")}
 return out,nil
}
