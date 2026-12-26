package compiler

// Disposable actual CFG lowering of the complete entry-only common
// source graph observation. No startup, opaque callable, resource
// terminal, manual body, provider, interface box or emission grant is
// installed. Proposed hand-cut source shells are kept as ordinary
// typed call references and never lowered. This is distinct from the
// real whole-program graph and cannot authorize executable output.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11EntryIRCall struct{
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Op IROp `json:"op"`
 Source IRSpan `json:"source"`
 CallSHA256 string `json:"call_sha256,omitempty"`
 Kind string `json:"kind"`
 Target string `json:"target_declaration,omitempty"`
 TargetInstance IRInstanceID `json:"target_instance,omitempty"`
 ProposedHandCut bool `json:"proposed_hand_cut_reference"`
 Inputs []IRValueID `json:"inputs"`
 Results []IRValueID `json:"results"`
}
type typedIROwnedV11EntryIRFrame struct{
 Instance IRInstanceID `json:"instance"`
 Closure IRClosureID `json:"closure,omitempty"`
 Declaration string `json:"declaration,omitempty"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Status string `json:"status"`
 Blocks int `json:"blocks"`
 Operations int `json:"operations"`
 Calls []typedIROwnedV11EntryIRCall `json:"calls"`
 Failure string `json:"failure,omitempty"`
}
type typedIROwnedV11EntryIRReport struct{
 Schema string `json:"schema"`
 RootScope string `json:"root_scope"`
 Status string `json:"status"`
 Frames []typedIROwnedV11EntryIRFrame `json:"frames"`
 Blocks int `json:"blocks"`
 Operations int `json:"operations"`
 HandCutShells int `json:"proposed_hand_cut_shells_not_lowered"`
 Failure string `json:"failure,omitempty"`
 scratch *IRProgram
 bindings *typedIRInstanceBindings
}

func typedIROwnedV11LowerOneEntryIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(err error){
 defer func(){if x:=recover();x!=nil{
  if failure,ok:=x.(irLowerFailure);ok{err=failure}else{panic(x)}
 }}()
 return lowerIRFunction(p,b,f)
}

func typedIROwnedV11ObserveEntryIR(p *IRProgram,q *typedIRInstanceGraph)(*typedIROwnedV11EntryIRReport,error){
 fail:=func(reason string)(*typedIROwnedV11EntryIRReport,error){return nil,fmt.Errorf("unproved actual disposable entry-only IR observation: %s",reason)}
 if p==nil||p.Compiler==nil||p.GoSizes==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||
 q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||
 q.manualPlan!=nil||q.expanded!=len(q.instances){
  return fail("actual complete source graph and source-only registry")
 }
 combined:=typedIROwnedArchivedCombinedSourceScope(p,q)
 if !combined&&(!q.archiveCutObservation.entryOnly||q.archiveCutObservation.startup!=nil){return fail("actual explicit entry-only source or combined candidate scope")}
 // Fresh IR tables, no shared mutable program, terminal or provider
 // state. Only the actual immutable checked source objects/file bytes
 // and authoritative target sizes are retained. q is the observed
 // source graph, not an executable graph.
 width:=p.GoSizes.Sizeof(types.Typ[types.Int])*8
 if (width!=32&&width!=64)||p.IntBits!=0&&int64(p.IntBits)!=width{return fail("actual checker target int width")}
 scratch:=&IRProgram{Compiler:p.Compiler,Packages:append([]IRPackage(nil),p.Packages...),Files:append([]IRFile(nil),p.Files...),
 Types:make([]IRType,1),Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:p.GoSizes,
 StockPaths:map[string]bool{},packageIDs:map[*types.Package]IRPackageID{},fileIDs:map[*ast.File]IRFileID{},
 symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
 for k,v:=range p.StockPaths{scratch.StockPaths[k]=v}
 for k,v:=range p.packageIDs{scratch.packageIDs[k]=v}
 for k,v:=range p.fileIDs{scratch.fileIDs[k]=v}
 for j:=1;j<len(scratch.Packages);j++{
  row:=&scratch.Packages[j];row.Globals=nil;row.InitFuncs=nil;row.InitFunction=0
 }
 if selection:=q.archiveCutObservation.dynamicRoots;selection!=nil{
  if selection.program!=p||selection.layout==nil||selection.owner==nil||selection.roster==nil||selection.roster.child==nil{return fail("actual checked provisional source-layout credential")}
  scratch.archiveDisposableTerminal=&typedIROwnedV12DisposableTerminal{scratch:scratch,graph:q,selection:selection}
 }
 if combined{
  c:=q.archiveCutObservation.combinedStartup
  if c.program!=nil||c.bindings!=nil||scratch.archiveDisposableTerminal==nil{return fail("fresh combined IR candidate registry")}
  scratch.archiveStartupPreview=c.disposition.selection;c.program=scratch
 }
 b,err:=newTypedIRInstanceBindings(scratch,q);if err!=nil{return nil,err}
 if combined{q.archiveCutObservation.combinedStartup.bindings=b}
 rootScope:="entry_only_disposable_ir_without_startup_or_terminal_authority"
 if q.archiveCutObservation.dynamicRoots!=nil{rootScope="entry_only_disposable_ir_with_provisional_concrete_method_roots"}
 if combined{rootScope="combined_disposable_ir_selected_original_startup_and_concrete_roots_no_execution"}
 out:=&typedIROwnedV11EntryIRReport{Schema:"go2rust-owned-archive-entry-ir-observation/v1",RootScope:rootScope,Status:"refused",Frames:[]typedIROwnedV11EntryIRFrame{},scratch:scratch,bindings:b}
 if err:=b.AddConcreteBodies();err!=nil{out.Failure=err.Error();return out,nil}
 bodies:=[]*IRFunction{}
 for _,f:=range scratch.Functions{
  if f==nil||f.InitOwner&&!combined||f.Instance==0{return fail("actual selected source function shell")}
  inst:=q.Instance(f.Instance);if inst==nil||inst.External{return fail("actual checked entry-only local shell")}
  if q.archiveCutObservation.seen[f.Instance]!=""{
   out.HandCutShells++
   continue
  }
  bodies=append(bodies,f)
 }
 if len(bodies)==0{return fail("actual nonempty generated entry IR frame roster")}
 for _,f:=range bodies{
  inst:=q.Instance(f.Instance)
  if f.File==0||int(f.File)>=len(p.Files)||inst.Package==nil{return fail("actual physical source frame")}
  file:=p.Files[f.File]
  frame:=typedIROwnedV11EntryIRFrame{Instance:f.Instance,Closure:f.Closure,GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),Status:"refused",Calls:[]typedIROwnedV11EntryIRCall{}}
  if f.Decl!=nil{row,e:=typedIRDiagnosticDeclarationFor(p,f.File,f.Decl);if e!=nil{frame.Failure=e.Error();out.Frames=append(out.Frames,frame);continue};frame.Declaration=row.ID}
  if err:=typedIROwnedV11LowerOneEntryIR(scratch,b,f);err!=nil{frame.Failure=err.Error();out.Frames=append(out.Frames,frame);continue}
  if combined{if err:=verifyTypedIRFunction(scratch,f);err!=nil{frame.Failure=err.Error();out.Frames=append(out.Frames,frame);continue}}
  frame.Status="lowered_entry_cfg_not_executable"
  if combined{frame.Status="lowered_combined_cfg_not_executable"}
  frame.Blocks=len(f.Blocks)-1
  calls:=map[IRSpan]*ast.CallExpr{}
  roots:=[]ast.Node{}
  if f.InitOwner{
   if !combined||f.Body!=nil||q.Initializer(inst.Package.Type)!=f.Instance{return fail("actual combined synthetic initializer shell")}
   for ordinal,root:=range inst.Package.Info.InitOrder{
    keep,e:=q.archiveCutObservation.checkedProjectedInitializer(inst.Package,ordinal,root);if e!=nil{return nil,e};if keep{roots=append(roots,root.Rhs)}
   }
  }else{roots=append(roots,f.Body)}
  for _,root:=range roots{ast.Inspect(root,func(n ast.Node)bool{
   if n==nil{return false}
   if lit,ok:=n.(*ast.FuncLit);ok&&lit.Body!=f.Body{return false}
   if call,ok:=n.(*ast.CallExpr);ok{calls[p.SpanNode(call)]=call}
   return true
  })}
  for _,block:=range f.Blocks[1:]{
   frame.Operations+=len(block.Instrs)
   for j,i:=range block.Instrs{
    if i.Op!=IRCall&&i.Op!=IRCallInterface{continue}
    fact:=typedIROwnedV11EntryIRCall{Block:block.ID,Instruction:j,Op:i.Op,Source:i.Span,Kind:"actual_call_reference_unresolved",Inputs:append([]IRValueID{},i.Inputs...),Results:append([]IRValueID{},i.Results...)}
    if call:=calls[i.Span];call!=nil{
     sha,e:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,call);if e!=nil{return nil,e};fact.CallSHA256=sha
     if ref,ok:=q.Resolve(f.Instance,call.Fun);ok{
      if ref.DynamicInterface||i.Op==IRCallInterface{fact.Kind="actual_interface_call_unresolved_concrete"}else if ref.Instance!=0{
       fact.Kind="actual_checked_direct_call_reference";fact.TargetInstance=ref.Instance
       if id:=q.archiveCutObservation.seen[ref.Instance];id!=""{fact.ProposedHandCut=true;fact.Target=id}
      }else{fact.Kind="actual_indirect_or_opaque_call_reference"}
     }
    }
    frame.Calls=append(frame.Calls,fact)
   }
  }
  out.Blocks+=frame.Blocks;out.Operations+=frame.Operations
  out.Frames=append(out.Frames,frame)
 }
 out.Status="complete_entry_cfg_observation_not_execution";want:="lowered_entry_cfg_not_executable";partial:="partial_entry_cfg_observation_refused"
 if combined{out.Status="complete_combined_cfg_observation_not_execution";want="lowered_combined_cfg_not_executable";partial="partial_combined_cfg_observation_refused"}
 for _,f:=range out.Frames{if f.Status!=want{out.Status=partial;break}}
 sort.Slice(out.Frames,func(i,j int)bool{a,b:=out.Frames[i],out.Frames[j];if a.Instance!=b.Instance{return a.Instance<b.Instance};return a.Closure<b.Closure})
 return out,nil
}
