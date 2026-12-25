package compiler

// Actual common graph and CFG observation of explicitly retained
// original startup roots. Selection does not omit any root from the
// real whole graph. This second registry never emits or executes Rust.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedArchivedRetainedStartupStore struct{
 Owner string `json:"root_owner"`
 Ordinal int `json:"original_ordinal"`
 Global string `json:"global_id"`
 Source IRSpan `json:"source"`
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Symbol IRSymbolID `json:"global_symbol"`
}
type typedIROwnedArchivedRetainedStartupFrame struct{
 Instance IRInstanceID `json:"instance"`
 Package string `json:"package"`
 Kind string `json:"kind"`
 Declaration string `json:"declaration,omitempty"`
 Status string `json:"status"`
 Blocks int `json:"blocks"`
 Operations int `json:"operations"`
 Failure string `json:"failure,omitempty"`
}
type typedIROwnedArchivedRetainedStartupPreview struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 Selection *typedIROwnedArchivedRetainedStartupSelection `json:"selection"`
 Instances int `json:"actual_source_instances"`
 Expanded int `json:"actual_expanded_instances"`
 Frames []typedIROwnedArchivedRetainedStartupFrame `json:"actual_frames"`
 OpaqueExternal []typedIROwnedV11ObservedInstance `json:"opaque_external_source_instances_unresolved"`
 Stores []typedIROwnedArchivedRetainedStartupStore `json:"actual_original_initializer_stores"`
 Failure string `json:"failure,omitempty"`
 graph *typedIRInstanceGraph
 scratch *IRProgram
 bindings *typedIRInstanceBindings
}

func typedIROwnedArchivedRetainedStartupRequestsFromGlobals(plan *typedIROwnedArchiveLibraryGlobalPlan)([]typedIROwnedArchivedRetainedRootRequest,error){
 if plan==nil||plan.source==nil||plan.scratch==nil||plan.bindings==nil||plan.bindings.Graph==nil||plan.bindings.Graph.selectedSourceProgram!=plan.source||plan.bindings.Program!=plan.scratch||plan.Startup==nil||!plan.Startup.Complete{return nil,fmt.Errorf("missing actual compile-only generated global/source startup census")}
 out:=[]typedIROwnedArchivedRetainedRootRequest{};seen:=map[string]bool{}
 for _,row:=range plan.Rows{
  if row.Startup==nil{continue} // actual zero declaration has no InitOrder RHS
  root:=row.Startup;key:=fmt.Sprintf("%s:%d",row.Source.Package,root.Index)
  if seen[key]{continue};seen[key]=true
  out=append(out,typedIROwnedArchivedRetainedRootRequest{row.Source.Package,"variable_initializer",root.Index,root.Owner,root.GoFile,root.GoSHA256,root.SHA256})
 }
 if len(out)==0{return nil,fmt.Errorf("no actual generated global with original retained startup initializer")}
 return out,nil
}

func typedIROwnedArchivedObserveRetainedStartup(p *IRProgram,m typedIROwnedV11Manifest,requests []typedIROwnedArchivedRetainedRootRequest)(*typedIROwnedArchivedRetainedStartupPreview,error){
 var out *typedIROwnedArchivedRetainedStartupPreview
 fail:=func(reason string)(*typedIROwnedArchivedRetainedStartupPreview,error){
  err:=fmt.Errorf("unproved actual retained startup root CFG observation: %s",reason)
  if out!=nil{out.Status="refused";out.Failure=err.Error();return out,nil}
  return nil,err
 }
 selected,err:=typedIROwnedArchivedRetainedStartupSelect(p,requests);if err!=nil{return nil,err}
 out=&typedIROwnedArchivedRetainedStartupPreview{Schema:"go2rust-archived-retained-startup-cfg-observation/v1",Status:"refused",Selection:selected,Frames:[]typedIROwnedArchivedRetainedStartupFrame{},OpaqueExternal:[]typedIROwnedV11ObservedInstance{},Stores:[]typedIROwnedArchivedRetainedStartupStore{}}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 cut:=&typedIROwnedV11GraphObservation{program:p,retainedStartup:selected,rows:map[*types.Func]typedIRDiagnosticDeclaration{},seen:map[IRInstanceID]string{}}
 for _,spec:=range m.Adapters{
  actual,row,e:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if e!=nil{return nil,e}
  if row==nil||row.origin==nil||actual.ID!=spec.ID||actual.ABISHA256!=spec.ABISHA256{return fail("actual original explicit hand-cut roster")}
  if spec.Mode!="generated_method"{if cut.rows[row.origin].ID!=""{return fail("duplicate actual original hand source")};cut.rows[row.origin]=*row}
 }
 order:=[]*Package{}
 for _,pid:=range p.InitPackages{pkg:=p.SourcePackage(pid);if pkg==nil||pkg.Type==nil{return fail("actual original source initialization package order")};order=append(order,pkg)}
 q,graphErr:=buildTypedIRInstanceGraphWithArchiveCutObservation(order,nil,nil,p,cut)
 out.graph=q
 if q!=nil{
  out.Instances=len(q.instances);out.Expanded=q.expanded
  for _,inst:=range q.Instances(){if inst!=nil&&inst.External{
   row:=typedIROwnedV11ObservedInstance{Instance:inst.ID,Status:"opaque_external_callable_source_signature_provider_unresolved",CheckedCallableReferences:len(q.refs[inst.ID])}
   if inst.Origin!=nil&&inst.Origin.Pkg()!=nil{row.Package=inst.Origin.Pkg().Path();row.Function=inst.Origin.Name()}
   out.OpaqueExternal=append(out.OpaqueExternal,row)
  }}
 }
 if graphErr!=nil{out.Failure=graphErr.Error();return out,nil}
 if q==nil||q.expanded!=len(q.instances)||q.archiveCutObservation!=cut||len(q.instances)==0{return fail("actual complete separate retained source-root graph")}
 if p.GoSizes==nil{return fail("actual checked target sizes")}
 width:=p.GoSizes.Sizeof(types.Typ[types.Int])*8
 if width!=64{return fail("actual selected retained startup target width")}
 // Private fresh registry. Nothing here can become an ordinary
 // executable initializer owner; the common ordinary emitter refuses.
 scratch:=&IRProgram{Compiler:p.Compiler,Packages:append([]IRPackage(nil),p.Packages...),Files:append([]IRFile(nil),p.Files...),
 Types:make([]IRType,1),Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:p.GoSizes,archiveStartupPreview:selected,
 StockPaths:map[string]bool{},packageIDs:map[*types.Package]IRPackageID{},fileIDs:map[*ast.File]IRFileID{},symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
 for k,v:=range p.StockPaths{scratch.StockPaths[k]=v}
 for k,v:=range p.packageIDs{scratch.packageIDs[k]=v};for k,v:=range p.fileIDs{scratch.fileIDs[k]=v}
 for j:=1;j<len(scratch.Packages);j++{row:=&scratch.Packages[j];row.Globals=nil;row.InitFuncs=nil;row.InitFunction=0}
 bindings,e:=newTypedIRInstanceBindings(scratch,q);if e!=nil{out.Failure=e.Error();return out,nil}
 out.scratch=scratch;out.bindings=bindings
 if e:=bindings.AddConcreteBodies();e!=nil{out.Failure=e.Error();return out,nil}
 for _,f:=range scratch.Functions{
  if f==nil||f.Instance==0||f.Closure!=0||f.File==0||int(f.File)>=len(p.Files){return fail("actual retained startup local nonclosure frame")}
  inst:=q.Instance(f.Instance)
  if inst==nil||inst.Package==nil||inst.Package.Type==nil||inst.External{return fail("actual retained startup local source frame")}
  if id:=cut.seen[f.Instance];id!=""||cut.rows[inst.Origin].ID!=""{
   out.Frames=append(out.Frames,typedIROwnedArchivedRetainedStartupFrame{Instance:f.Instance,Package:inst.Package.Type.Path(),Kind:"selected_hand_shell_unresolved",Status:"refused",Failure:"retained startup cannot lower selected original handwritten body"})
   return fail("actual retained startup reached selected hand body without startup authority")
  }
  frame:=typedIROwnedArchivedRetainedStartupFrame{Instance:f.Instance,Package:inst.Package.Type.Path(),Kind:"actual_source_dependency_body",Status:"refused"}
  if f.InitOwner{frame.Kind="projected_original_variable_initializer_owner"}else if f.Decl!=nil{
   row,e:=typedIRDiagnosticDeclarationFor(p,f.File,f.Decl);if e!=nil{frame.Failure=e.Error();out.Frames=append(out.Frames,frame);continue};frame.Declaration=row.ID
   if original,ok:=selected.allExplicit[inst.Origin];ok&&original.Status=="selected_for_nonemitting_retained_root_projection"{frame.Kind="selected_original_explicit_init"}
  }
  if e:=typedIROwnedV11LowerOneEntryIR(scratch,bindings,f);e!=nil{frame.Failure=e.Error();out.Frames=append(out.Frames,frame);continue}
  if e:=verifyTypedIRFunction(scratch,f);e!=nil{frame.Failure=e.Error();out.Frames=append(out.Frames,frame);continue}
  frame.Status="actual_lowered_retained_startup_cfg_not_executable";frame.Blocks=len(f.Blocks)-1
  for _,block:=range f.Blocks[1:]{frame.Operations+=len(block.Instrs)}
  out.Frames=append(out.Frames,frame)
 }
 for _,frame:=range out.Frames{if frame.Status!="actual_lowered_retained_startup_cfg_not_executable"{out.Failure="actual retained startup CFG partially refused";return out,nil}}
 // Exact actual synthetic owner store identity for every selected
 // nonblank original InitOrder LHS. This verifies root order/physical
 // source assignment operations, not actual runtime startup effects.
 for _,row:=range selected.Rows{
  if row.initializer==nil{continue}
  init:=row.initializer;pkg:=row.pkg
  id:=q.initOwners[pkg.Type];sym:=bindings.functions[id];f:=scratch.Function(sym)
  if id==0||sym==0||f==nil||!f.InitOwner||f.Instance!=id{return fail("actual selected synthetic initializer owner")}
  span:=p.SpanNode(init.Rhs)
  expected:=map[*types.Var]bool{}
  for _,v:=range init.Lhs{if v.Name()!="_"{if expected[v]{return fail("duplicate checked initializer LHS")};expected[v]=true}}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRStore||i.Span!=span{continue}
   for _,id:=range i.Places{
    if id==0||int(id)>=len(f.Places){return fail("actual initializer store place")}
    place:=f.Places[id];if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(scratch.Symbols){continue}
    sym:=scratch.Symbols[place.Symbol];if !sym.Global{continue}
    v,_:=sym.Object.(*types.Var)
    if v==nil||!expected[v]||sym.External||sym.Package!=p.packageIDs[pkg.Type]||sym.Type!=place.Type{return fail("different actual initializer destination global")}
    global:=typedIRArchiveDiagnosticGlobalID(v);if global==""{return fail("actual source global identity")}
    out.Stores=append(out.Stores,typedIROwnedArchivedRetainedStartupStore{row.Request.Owner,row.Request.Ordinal,global,span,f.Instance,block.ID,j,place.Symbol})
    delete(expected,v)
   }
  }}
  if len(expected)!=0{return fail("actual selected original initializer stores incomplete")}
 }
 sort.SliceStable(out.Stores,func(i,j int)bool{a,b:=out.Stores[i],out.Stores[j];if a.Instance!=b.Instance{return a.Instance<b.Instance};if a.Block!=b.Block{return a.Block<b.Block};return a.Instruction<b.Instruction})
 out.Status="actual_retained_startup_cfg_observation_no_execution_or_omission_authority"
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return fail(err.Error())}
 return out,nil
}
