package compiler

// Same actual combined graph and CFG reference observation. A complete
// syntactic/IR direct-use census is not an omission/effect proof. Exact
// hand source bodies, unentered source, opaque external effects and
// dynamic/closure observers remain separately explicit. C's final
// pure-effect and whole-domain proof must independently discharge them.
import (
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedArchivedCombinedGlobalReference struct{
 Owner string `json:"source_owner"`
 Instance IRInstanceID `json:"instance"`
 Span IRSpan `json:"source"`
 Access string `json:"syntactic_access"`
}
type typedIROwnedArchivedCombinedGlobalIRReference struct{
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Span IRSpan `json:"source"`
 Op IROp `json:"op"`
 Place IRPlaceID `json:"place,omitempty"`
 Symbol IRSymbolID `json:"global_symbol"`
}
type typedIROwnedArchivedCombinedGlobalObserver struct{
 Source typedIRArchiveDiagnosticGlobalDeclaration `json:"source"`
 InitializerOwner string `json:"original_initializer_owner,omitempty"`
 SelectedInitializer bool `json:"initializer_selected_combined"`
 ActualSource []typedIROwnedArchivedCombinedGlobalReference `json:"actual_combined_source_references"`
 ActualIR []typedIROwnedArchivedCombinedGlobalIRReference `json:"actual_combined_ir_references"`
 HandSource []typedIRArchiveDiagnosticSourceReference `json:"hand_owned_source_body_references_unprobed"`
 OutsideSource []typedIRArchiveDiagnosticSourceReference `json:"outside_combined_source_references_unentered_only"`
 Status string `json:"status"`
}
type typedIROwnedArchivedCombinedObserverCensus struct{
 Status string `json:"status"`
 Globals []typedIROwnedArchivedCombinedGlobalObserver `json:"all_checked_original_globals"`
 OpaqueInstances []typedIROwnedV11ObservedInstance `json:"actual_opaque_callables_unresolved_effects"`
 DynamicSites int `json:"actual_dynamic_interface_sites_unresolved_effects"`
 HandBodies []string `json:"actual_hand_owned_source_bodies_unprobed"`
 ClosureFrames int `json:"actual_closure_frames"`
 Scope string `json:"scope"`
}

func typedIROwnedArchivedCombinedObserverCensusFor(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport)(*typedIROwnedArchivedCombinedObserverCensus,error){
 fail:=func(detail string)(*typedIROwnedArchivedCombinedObserverCensus,error){return nil,fmt.Errorf("unproved actual combined source/IR direct global observer census: %s",detail)}
 if source==nil||dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||dynamic.IR==nil||
 dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||dynamic.planner==nil||
 typedIROwnedArchivedCombinedIRPlanner(dynamic.IR.scratch,dynamic.IR.bindings,source)!=dynamic.planner{return fail("actual same complete combined source and IR")}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 p,b:=dynamic.IR.scratch,dynamic.IR.bindings;q:=b.Graph;cut:=q.archiveCutObservation;c:=cut.combinedStartup
 report:=source.archiveSource.graph.ownedSource.report
 if report==nil||report.SourceReferences==nil||!report.SourceReferences.Complete||report.StartupRoots!=c.disposition.selection.full{return fail("actual exact complete original physical source reference inventory")}
 out:=&typedIROwnedArchivedCombinedObserverCensus{Status:"checked_actual_combined_direct_global_source_and_ir_observation_no_effect_or_omission_authority",
 Scope:"actual selected combined generated and retained startup frames; hand/opaque/dynamic/outside source explicitly unresolved"}
 files:=map[string]IRFile{}
 for _,file:=range source.Files[1:]{if file.Path==""||files[file.Path].ID!=0{return fail("unique physical source file roster")};files[file.Path]=file}
 byID:=map[string]*typedIROwnedArchivedCombinedGlobalObserver{}
 objects:=map[*types.Var]*typedIROwnedArchivedCombinedGlobalObserver{}
 for _,src:=range report.SourceReferences.Globals{
  pkg:=source.Compiler.pkgs[src.Package];if pkg==nil||pkg.Type==nil||pkg.Info==nil||byID[src.ID]!=nil{return fail("actual unique checked source global package/row")}
  v,_:=pkg.Type.Scope().Lookup(src.Name).(*types.Var)
  if v==nil||typedIRArchiveDiagnosticGlobalID(v)!=src.ID||objects[v]!=nil{return fail("actual exact global object stable identity")}
  file:=files[src.GoFile];tf:=source.Compiler.fs.File(v.Pos());if file.ID==0||file.AST==nil||tf==nil||tf!=source.Compiler.fs.File(file.AST.Pos())||tf.Size()!=len(file.Source)||
   src.Start<0||src.End<=src.Start||src.End>len(file.Source)||tf.Offset(v.Pos())<src.Start||tf.Offset(v.Pos())>=src.End||
   typedIRManualDigest(file.Source)!=src.GoSHA256||typedIRManualDigest(file.Source[src.Start:src.End])!=src.SHA256{return fail("actual original physical global declaration extent")}
  row:=&typedIROwnedArchivedCombinedGlobalObserver{Source:src,ActualSource:[]typedIROwnedArchivedCombinedGlobalReference{},ActualIR:[]typedIROwnedArchivedCombinedGlobalIRReference{},HandSource:[]typedIRArchiveDiagnosticSourceReference{},OutsideSource:[]typedIRArchiveDiagnosticSourceReference{}}
  byID[src.ID]=row;objects[v]=row
 }
 for _,disposition:=range c.disposition.AllOriginalRootRows{
  root:=disposition.root
  if root.initializer==nil{continue}
  for _,v:=range root.initializer.Lhs{
   if v==nil{return fail("actual original initializer lhs")}
   if v.Name()=="_"{continue}
   g:=objects[v];if g==nil||g.InitializerOwner!=""||root.Request.Owner!=disposition.Source.Owner{return fail("unique original initializer global source identity")}
   g.InitializerOwner=root.Request.Owner;g.SelectedInitializer=disposition.SelectedForObservation
  }
 }
 type referenceKey struct{owner,target,file string;start,end int}
 physical:=map[referenceKey]typedIRArchiveDiagnosticSourceReference{}
 for _,r:=range report.SourceReferences.Sites{
  if byID[r.Target]==nil{continue}
  key:=referenceKey{r.Owner,r.Target,r.GoFile,r.Start,r.End}
  if physical[key].Target!=""{return fail("duplicate original global source reference physical identity")}
  physical[key]=r
 }
 hand:=map[string]bool{}
 for _,id:=range cut.seen{if id==""||hand[id]{return fail("actual distinct hand source body instances")};hand[id]=true;out.HandBodies=append(out.HandBodies,id)}
 expandedRefs:=map[referenceKey]int{}
 type ownerRange struct{file string;start,end int}
 sourceOwners:=map[string][]ownerRange{}
 for _,inst:=range q.Instances(){
  if inst==nil{return fail("actual ordered combined graph instance")}
  if inst.External{
   row:=typedIROwnedV11ObservedInstance{Instance:inst.ID,Status:"external_effect_observer_not_discharged",CheckedCallableReferences:len(q.refs[inst.ID])}
   if inst.Origin!=nil&&inst.Origin.Pkg()!=nil{row.Package=inst.Origin.Pkg().Path();row.Function=inst.Origin.Name()}
   out.OpaqueInstances=append(out.OpaqueInstances,row);continue
  }
  if cut.seen[inst.ID]!=""{continue}
  if inst.Package==nil||inst.Package.Info==nil{return fail("actual combined local source package")}
  type nodeRow struct{node ast.Node;owner string}
  nodes:=[]nodeRow{}
  if inst.InitOwner{
   if q.Initializer(inst.Package.Type)!=inst.ID{return fail("actual selected original initializer owner")}
   for ordinal,init:=range inst.Package.Info.InitOrder{
    keep,e:=cut.checkedProjectedInitializer(inst.Package,ordinal,init);if e!=nil{return nil,e};if !keep{continue}
    r,ok:=cut.retainedStartup.allInitializers[init];if !ok||r.pkg!=inst.Package||r.Request.Owner==""{return fail("exact original initializer source identity")}
    nodes=append(nodes,nodeRow{init.Rhs,r.Request.Owner})
   }
  }else{
   if inst.Decl==nil||inst.Decl.Body==nil||len(inst.Args)!=0{return fail("actual nongeneric combined source declaration")}
   span:=source.SpanNode(inst.Decl);if span.File==0{return fail("actual combined physical source declaration")}
   row,e:=typedIRDiagnosticDeclarationFor(source,span.File,inst.Decl);if e!=nil{return nil,e}
   body,e:=typedIRArchivedProjectedGetAppendActiveSourceBody(source,q,inst);if e!=nil{return nil,e}
   nodes=append(nodes,nodeRow{body,row.ID})
  }
  for _,n:=range nodes{
   if n.node==nil||n.owner==""{return fail("actual physical generated source owner")}
   span:=source.SpanNode(n.node)
   if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].AST==nil{return fail("actual original source body physical extent")}
   file:=source.Files[span.File]
   for _,prior:=range sourceOwners[n.owner]{if prior.file==file.Path&&span.Start<prior.end&&prior.start<span.End{return fail("overlapping actual generated source owner physical ranges")}}
   sourceOwners[n.owner]=append(sourceOwners[n.owner],ownerRange{file.Path,span.Start,span.End})
   parents:=typedIRDiagnosticParents(file.AST)
   invalid:=""
   ast.Inspect(n.node,func(node ast.Node)bool{
    if node==nil||invalid!=""{return false}
    if _,ok:=node.(*ast.FuncLit);ok{invalid="actual unresolved closure source reference domain";return false}
    id,ok:=node.(*ast.Ident);if !ok{return true}
    v,ok:=inst.Package.Info.Uses[id].(*types.Var);if !ok||objects[v]==nil{return true}
    g:=objects[v];expr:=typedIRArchiveDiagnosticReferenceExpr(id,inst.Package.Info,parents)
    sp:=source.SpanNode(expr);if parents.ambiguous[id]||parents.ambiguous[expr]||sp.File!=span.File||sp.Start<0||sp.Start<span.Start||sp.End>len(file.Source)||sp.End>span.End||sp.End<=sp.Start{invalid="actual global reference outside source owner";return false}
    key:=referenceKey{n.owner,g.Source.ID,file.Path,sp.Start,sp.End};r,ok:=physical[key]
    access:=typedIRArchiveDiagnosticGlobalAccess(expr,parents)
    if !ok||r.Access!=access||r.GoSHA256!=typedIRManualDigest(file.Source)||r.SHA256!=typedIRManualDigest(file.Source[sp.Start:sp.End])||expandedRefs[key]!=0{
     invalid="different actual source global reference physical object/owner/access";return false
    }
    expandedRefs[key]++
    g.ActualSource=append(g.ActualSource,typedIROwnedArchivedCombinedGlobalReference{n.owner,inst.ID,sp,access})
    return true
   })
   if invalid!=""{return fail(invalid)}
  }
 }
 for key,r:=range physical{
  if expandedRefs[key]!=0{continue}
  g:=byID[r.Target]
  for _,rg:=range sourceOwners[r.Owner]{if rg.file==r.GoFile&&rg.start<=r.Start&&r.End<=rg.end{return fail("actual combined generated source owner range has missing global reference")}}
  if hand[r.Owner]{g.HandSource=append(g.HandSource,r)}else{g.OutsideSource=append(g.OutsideSource,r)}
 }
 // Exact IR global place/symbol references; no symbol fallback. A
 // projected place is traced through its actual parent location, and
 // value-based indirect alias effects remain explicitly unresolved.
 for _,f:=range p.Functions{
  if f==nil||f.Instance==0{return fail("actual combined IR frame")}
  if cut.seen[f.Instance]!=""{continue}
  if f.Closure!=0{out.ClosureFrames++;return fail("actual unresolved closure IR reference domain")}
  globalSymbol:=func(id IRSymbolID)(*typedIROwnedArchivedCombinedGlobalObserver,error){
   if id==0||int(id)>=len(p.Symbols){return nil,fmt.Errorf("invalid actual IR symbol")}
   s:=p.Symbols[id];if s.Kind!=IRSymbolVar||!s.Global{return nil,nil}
   v,ok:=s.Object.(*types.Var);if !ok||objects[v]==nil||s.External{return nil,fmt.Errorf("unbound actual global IR symbol")}
   return objects[v],nil
  }
  globalPlace:=func(id IRPlaceID)(*typedIROwnedArchivedCombinedGlobalObserver,IRSymbolID,error){
   for prior:=IRPlaceID(0);id!=0;{
    if int(id)>=len(f.Places)||prior!=0&&id>=prior{return nil,0,fmt.Errorf("invalid actual global place parent")}
    place:=f.Places[id]
    if place.Kind==IRPlaceSymbol{g,e:=globalSymbol(place.Symbol);return g,place.Symbol,e}
    if place.Symbol!=0{return nil,0,fmt.Errorf("invalid symbol-bearing projected place")}
    prior,id=id,place.Parent
   }
   return nil,0,nil
  }
  for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
   if i.Op==IRCallInterface{out.DynamicSites++}
   if len(i.SelectCases)!=0{return fail("actual unresolved select operand global domain")}
   if i.Symbol!=0{
    g,e:=globalSymbol(i.Symbol);if e!=nil{return nil,e}
    if g!=nil{g.ActualIR=append(g.ActualIR,typedIROwnedArchivedCombinedGlobalIRReference{f.Instance,block.ID,index,i.Span,i.Op,0,i.Symbol})}
   }
   for _,id:=range i.Places{
    if id==0{return fail("actual invalid IR place operand")}
    g,sym,e:=globalPlace(id);if e!=nil{return nil,e}
    if g!=nil{g.ActualIR=append(g.ActualIR,typedIROwnedArchivedCombinedGlobalIRReference{f.Instance,block.ID,index,i.Span,i.Op,id,sym})}
   }
  }}
 }
 sort.Strings(out.HandBodies)
 for _,g:=range byID{
  g.Status="no_direct_combined_reference_observed_effect_and_external_observers_unresolved"
  if len(g.ActualSource)!=0||len(g.ActualIR)!=0{g.Status="actual_combined_direct_global_reference_observed"}
  sort.Slice(g.HandSource,func(i,j int)bool{a,b:=g.HandSource[i],g.HandSource[j];if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.Start<b.Start})
  sort.Slice(g.OutsideSource,func(i,j int)bool{a,b:=g.OutsideSource[i],g.OutsideSource[j];if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.Start<b.Start})
  out.Globals=append(out.Globals,*g)
 }
 sort.Slice(out.Globals,func(i,j int)bool{return out.Globals[i].Source.ID<out.Globals[j].Source.ID})
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 return out,nil
}
