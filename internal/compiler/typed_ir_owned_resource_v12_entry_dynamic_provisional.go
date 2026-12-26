package compiler

// Actual provisional concrete method demand from the checked selected
// child interface. The planner and second instance graph are disposable;
// no box is installed in the real program and no hand shell is executable.
import (
 "fmt"
 "go/ast"
 "go/types"
 "sort"
 "strings"
)

type typedIROwnedV12EntryDynamicRoots struct {
 program *IRProgram
 roster *typedIROwnedV11InterfaceRoster
 owner *types.Named
 planner *typedIRInterfacePlanner
 roots []typedIRRoot
 layout *typedIROwnedV11EntryLayoutReport
}

type typedIROwnedV12EntryDynamicMethod struct {
 Declaration string `json:"declaration"`
 Mode string `json:"mode"`
 Method typedIRMethodID `json:"method"`
 Instance IRInstanceID `json:"instance"`
 Symbol IRSymbolID `json:"symbol"`
 ActualCallSites int `json:"actual_interface_call_sites"`
}
type typedIROwnedV12EntryOpaqueInterfaceSite struct{
 File string `json:"go_file"`
 Source IRSpan `json:"source"`
 SHA256 string `json:"source_sha256"`
 Caller IRInstanceID `json:"caller_instance"`
 Block IRBlockID `json:"block"`
 Index int `json:"instruction"`
 Status string `json:"status"`
}

type typedIROwnedV12EntryManualShell struct {
 Declaration string `json:"declaration"`
 SourceABI string `json:"checked_source_abi_sha256"`
 Instance IRInstanceID `json:"instance"`
 Symbol IRSymbolID `json:"symbol"`
 Receiver IRTypeID `json:"receiver,omitempty"`
 Params []IRTypeID `json:"params"`
 Results []IRTypeID `json:"results"`
}
type typedIROwnedV12EntryDynamicReport struct {
 Status string `json:"status"`
 Graph *typedIROwnedV11GraphReport `json:"graph,omitempty"`
 IR *typedIROwnedV11EntryIRReport `json:"ir,omitempty"`
 SourceLayout *typedIROwnedV11EntryLayoutReport `json:"source_layout,omitempty"`
 IRLayout *typedIROwnedV11EntryIRLayoutReport `json:"ir_layout,omitempty"`
 OwnerTerminal IRTypeID `json:"owner_terminal_type,omitempty"`
 ChildTerminal IRTypeID `json:"child_terminal_type,omitempty"`
 ProjectedTerminal IRTypeID `json:"projected_receiver_terminal_type,omitempty"`
 PointerStoreTerminal IRTypeID `json:"projected_concrete_appender_terminal_type,omitempty"`
 ProjectedGuardIR *typedIRArchivedGuardedOwnerProjectionIR `json:"actual_projected_owner_guard_ir,omitempty"`
 ProjectedFieldIR *typedIRArchivedProjectedResultFieldIR `json:"actual_projected_result_field_ir,omitempty"`
 ProjectedGetGuardIR *typedIRArchivedGuardedOwnerProjectionIR `json:"actual_projected_bytes_owner_guard_ir,omitempty"`
 ProjectedGetChildIR *typedIRArchivedNilAppendGetIR `json:"actual_projected_nil_append_get_ir,omitempty"`
 ProjectedGetAppendIR *typedIRArchivedGetAppendProjectedIR `json:"actual_projected_generated_get_append_ir,omitempty"`
 ProjectedPointerAppendIR *typedIRArchivedProjectedPointerAppendIR `json:"actual_projected_generated_pointer_append_ir,omitempty"`
 ProjectedPointerInterfaceSites []typedIROwnedV12EntryOpaqueInterfaceSite `json:"actual_projected_pointer_interface_sites,omitempty"`
 Methods []typedIROwnedV12EntryDynamicMethod `json:"methods"`
 Sites []typedIROwnedV10DynamicSite `json:"sites"`
 OpaqueErrorInterfaceSites []typedIROwnedV12EntryOpaqueInterfaceSite `json:"opaque_builtin_error_interface_sites"`
 HandShells []typedIROwnedV12EntryManualShell `json:"provisional_checked_hand_shells"`
 Failure string `json:"failure,omitempty"`
 planner *typedIRInterfacePlanner
}

func typedIROwnedV12ProvisionalEntryBox(scratch *IRProgram,roster *typedIROwnedV11InterfaceRoster)(*typedIRInterfacePlanner,*typedIRInterfaceBox,error){
 fail:=func(reason string)(*typedIRInterfacePlanner,*typedIRInterfaceBox,error){return nil,nil,fmt.Errorf("unproved provisional checked entry child box: %s",reason)}
 if scratch==nil||scratch.ownedV7!=nil||scratch.manualPlan!=nil||roster==nil||roster.child==nil||roster.target==nil||len(roster.byMethod)==0{return fail("disposable checked source registry and selected interface")}
 q:=newTypedIRInterfacePlanner(scratch)
 if q==nil{return fail("actual disposable interface planner")}
 box,err:=q.Box(types.NewPointer(roster.child),roster.target)
 if err!=nil{return nil,nil,err}
 if box==nil||box.Dynamic==nil||box.Nil||box.ReuseDynamic||!types.Identical(box.Source,types.NewPointer(roster.child))||
 !types.Identical(box.Target,roster.target)||len(box.Required)!=len(roster.byMethod){return fail("exact checked concrete child/interface box")}
 concrete:=map[*types.Func]bool{}
 for _,fn:=range roster.byMethod{concrete[fn]=true}
 required:=map[typedIRMethodID]bool{}
 for _,id:=range box.Required{if id==0||required[id]{return fail("unique required interface method")};required[id]=true;q.demanded[id]=true}
 for _,method:=range box.Dynamic.Methods{
  if !required[method.ID]{continue}
  if method.Method==nil||!concrete[method.Method]||method.Selection==nil||method.Selection.Obj()!=method.Method||
  len(method.Selection.Index())!=1||!types.Identical(method.Selection.Recv(),types.NewPointer(roster.child)){return fail("exact selected concrete interface member")}
  delete(concrete,method.Method)
 }
 if len(concrete)!=0{return fail("complete selected concrete method demand")}
 return q,box,nil
}

// The ordinary builtin error interface is not the selected child
// interface. Observe its actual canonical Error call separately; no
// concrete error type, native provider or initialized sentinel grant.
func typedIROwnedV12CanonicalErrorInterfaceMethod(receiver types.Type,method *types.Func)bool{
 obj:=types.Universe.Lookup("error")
 if obj==nil||receiver==nil||method==nil||!types.Identical(receiver,obj.Type()){return false}
 iface,ok:=obj.Type().Underlying().(*types.Interface)
 if !ok||iface.NumMethods()!=1||iface.Method(0)!=method||method.Name()!="Error"||method.Pkg()!=nil{return false}
 sig,ok:=method.Type().(*types.Signature)
 return ok&&sig.Params().Len()==0&&sig.Results().Len()==1&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.String])&&!sig.Variadic()
}

func typedIROwnedV12ObserveEntryDynamic(p *IRProgram,m typedIROwnedV11Manifest,roster *typedIROwnedV11InterfaceRoster,entry *typedIROwnedV11EntryIRReport)(*typedIROwnedV12EntryDynamicReport,error){
 var out *typedIROwnedV12EntryDynamicReport
 fail:=func(reason string)(*typedIROwnedV12EntryDynamicReport,error){
  err:=fmt.Errorf("unproved actual provisional dynamic entry observation: %s",reason)
  if out!=nil{out.Failure=err.Error();return out,nil}
  return nil,err
 }
 if p==nil||p.ownedV7==nil||p.ownedV7.program!=nil||roster==nil||entry==nil||entry.scratch==nil||entry.bindings==nil||
 entry.Status!="complete_entry_cfg_observation_not_execution"||entry.bindings.Graph==nil||
 entry.bindings.Graph.selectedSourceProgram!=p||entry.bindings.Graph.archiveCutObservation==nil||
 !entry.bindings.Graph.archiveCutObservation.entryOnly||entry.bindings.Graph.archiveCutObservation.dynamicRoots!=nil{return fail("actual complete original entry CFG with no terminal authority")}
 out=&typedIROwnedV12EntryDynamicReport{Status:"refused",Methods:[]typedIROwnedV12EntryDynamicMethod{},Sites:[]typedIROwnedV10DynamicSite{},OpaqueErrorInterfaceSites:[]typedIROwnedV12EntryOpaqueInterfaceSite{},HandShells:[]typedIROwnedV12EntryManualShell{}}
 // Provisional Box in the prior disposable registry only; derive the
 // actual common planner roots, never guess method names or signatures.
 rootPlanner,_,e:=typedIROwnedV12ProvisionalEntryBox(entry.scratch,roster)
 if e!=nil{out.Failure=e.Error();return out,nil}
 roots,e:=rootPlanner.dynamicMethodRoots()
 if e!=nil{out.Failure=e.Error();return out,nil}
 if len(roots)!=len(roster.byMethod){return fail("actual complete selected interface method roots")}
 selected:=map[*types.Func]bool{}
 for _,fn:=range roster.byMethod{selected[fn]=true}
 for _,root:=range roots{if root.Func==nil||!selected[root.Func]||len(root.TypeArgs)!=0{return fail("exact distinct checked concrete method root")};delete(selected,root.Func)}
 owner,e:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type)
 if e!=nil{return fail(e.Error())}
 selection:=&typedIROwnedV12EntryDynamicRoots{program:p,roster:roster,owner:owner,planner:rootPlanner,roots:roots}
 graph,e:=typedIROwnedV11ObserveGraphScopeWithDynamicRoots(p,m,true,nil,selection,nil)
 if e!=nil{out.Failure=e.Error();return out,nil}
 out.Graph=graph
 if graph==nil||graph.graph==nil||graph.Status!="complete_source_graph_observation_not_execution"{out.Failure="actual provisional concrete source graph incomplete";return out,nil}
 return typedIROwnedV12BindDynamicGraph(p,m,roster,owner,selection,graph,out)
}

func typedIROwnedV12BindDynamicGraph(p *IRProgram,m typedIROwnedV11Manifest,roster *typedIROwnedV11InterfaceRoster,owner *types.Named,selection *typedIROwnedV12EntryDynamicRoots,graph *typedIROwnedV11GraphReport,out *typedIROwnedV12EntryDynamicReport)(*typedIROwnedV12EntryDynamicReport,error){
 fail:=func(reason string)(*typedIROwnedV12EntryDynamicReport,error){
  prefix:="unproved actual provisional dynamic entry observation";if graph!=nil&&graph.graph!=nil&&typedIROwnedArchivedCombinedSourceScope(p,graph.graph){prefix="unproved actual provisional combined dynamic observation"}
  err:=fmt.Errorf("%s: %s",prefix,reason)
  if out!=nil{out.Failure=err.Error();return out,nil};return nil,err
 }
 if p==nil||roster==nil||owner==nil||selection==nil||selection.layout!=nil||graph==nil||graph.graph==nil||out==nil||out.Graph!=graph{return fail("actual same selected source roots and graph")}
 combined:=typedIROwnedArchivedCombinedSourceScope(p,graph.graph)
 if combined{
  if graph.Status!="complete_combined_source_graph_observation_not_execution"||graph.graph.archiveCutObservation.combinedStartup.dynamic!=selection{return fail("same actual complete combined graph source candidate")}
 }else if graph.Status!="complete_source_graph_observation_not_execution"||!graph.graph.archiveCutObservation.entryOnly{return fail("actual complete entry-only source graph")}
 layout,e:=typedIROwnedV11EntryLayoutSourceFence(p,m,graph.graph)
 if e!=nil{out.Failure=e.Error();return out,nil}
 selection.layout=layout;out.SourceLayout=layout
 ir,e:=typedIROwnedV11ObserveEntryIR(p,graph.graph)
 if e!=nil{out.Failure=e.Error();return out,nil}
 out.IR=ir
 if ir==nil||combined&&ir.Status!="complete_combined_cfg_observation_not_execution"||!combined&&ir.Status!="complete_entry_cfg_observation_not_execution"{out.Failure="actual provisional concrete entry CFG incomplete";if combined{out.Failure="actual provisional concrete combined CFG incomplete"};return out,nil}
 scratch,b:=ir.scratch,ir.bindings
 terminal:=scratch.archiveDisposableTerminal
 if terminal==nil||terminal.scratch!=scratch||terminal.selection!=selection||terminal.graph!=graph.graph{return fail("actual private provisional terminal credential")}
 var projected *typedIRArchivedProjectedMethodsPlan
 if combined{projected=graph.graph.archiveCutObservation.combinedStartup.projected}
 var pointerPlan *typedIRArchivedProjectedPointerAppendPlan
 if projected!=nil&&projected.Get!=nil&&projected.Get.GetAppend!=nil{pointerPlan=projected.Get.GetAppend.PointerAppend}
 for _,row:=range scratch.Types[1:]{
  if pointerPlan!=nil&&row.Go==pointerPlan.store{if row.Kind!=IRTypeNamed||row.Underlying!=0||out.PointerStoreTerminal!=0{return fail("actual distinct concrete appender terminal row")};out.PointerStoreTerminal=row.ID}
  if projected!=nil&&row.Go==projected.child{if row.Kind!=IRTypeNamed||row.Underlying!=0||out.ProjectedTerminal!=0{return fail("actual distinct projected receiver terminal row")};out.ProjectedTerminal=row.ID}
  if row.Go==owner{if row.Kind!=IRTypeNamed||row.Underlying!=0||out.OwnerTerminal!=0{return fail("actual owner opaque terminal row")};out.OwnerTerminal=row.ID}
  if row.Go==roster.child{if row.Kind!=IRTypeNamed||row.Underlying!=0||out.ChildTerminal!=0{return fail("actual child opaque terminal row")};out.ChildTerminal=row.ID}
 }
 if out.OwnerTerminal==0||out.ChildTerminal==0{return fail("actual both nominal terminal rows interned")}
 if (pointerPlan!=nil)!=(out.PointerStoreTerminal!=0)||pointerPlan!=nil&&(out.PointerStoreTerminal==out.OwnerTerminal||out.PointerStoreTerminal==out.ChildTerminal||out.PointerStoreTerminal==out.ProjectedTerminal){return fail("actual separate concrete appender shell-only terminal row")}
 if projected!=nil{
  if out.ProjectedTerminal==0||out.ProjectedTerminal==out.OwnerTerminal||out.ProjectedTerminal==out.ChildTerminal{return fail("actual additional projected-only receiver nominal, not ordinary resource")}
  c:=graph.graph.archiveCutObservation.combinedStartup
  if c.projectedGuardIR!=nil||c.projectedResultIR!=nil{return fail("fresh actual projected source/IR proof")}
  guard,er:=typedIRArchivedGuardedOwnerProjectionIRFor(p,ir,projected.SourceGuard,projected.NonNil);if er!=nil{return fail(er.Error())}
  field,er:=typedIRArchivedProjectedResultFieldIRFor(p,ir,projected.ProjectedField,projected.Lower.Declaration);if er!=nil{return fail(er.Error())}
  if guard==nil||field==nil||guard.Delegate==nil||guard.Delegate.Target!=field.Caller||field.Callee==0||guard.program!=scratch||field.program!=scratch||
   guard.bindings!=b||field.bindings!=b{return fail("same actual combined generated projected owner/child/lower source registry")}
  c.projectedGuardIR,c.projectedResultIR=guard,field
  out.ProjectedGuardIR,out.ProjectedFieldIR=guard,field
  if projected.Get!=nil{
   get:=projected.Get
   if c.getGuardIR!=nil||c.getChildIR!=nil{return fail("fresh actual bytes projection source/IR proofs")}
   ownerProof,ownerErr:=typedIRArchivedGuardedOwnerBytesProjectionIRFor(p,ir,get.SourceGuard,get.NonNil)
   var childProof *typedIRArchivedNilAppendGetIR;var childErr error
   if get.GetAppend==nil{childProof,childErr=typedIRArchivedNilAppendGetIRFor(p,scratch,b,get.ChildSource,get.Lower.Declaration,false)}else{childProof,childErr=typedIRArchivedNilAppendGetGeneratedIRFor(p,scratch,b,get.ChildSource,get.GetAppend)}
   diagnostics:=[]string{};if ownerErr!=nil{diagnostics=append(diagnostics,"actual bytes owner: "+ownerErr.Error())};if childErr!=nil{diagnostics=append(diagnostics,"actual nil-append child: "+childErr.Error())}
   if len(diagnostics)!=0{return fail(strings.Join(diagnostics,"; "))}
   if ownerProof==nil||childProof==nil||ownerProof.Delegate==nil||ownerProof.Delegate.Target!=childProof.Caller||childProof.Lower==0||
    ownerProof.program!=scratch||childProof.program!=scratch||ownerProof.bindings!=b||childProof.bindings!=b{return fail("same actual combined bytes owner/child/lower source registry")}
   if get.LowerCapacity==nil{return fail("actual nil-only capacity source profile")}
   if get.GetAppend==nil{if !get.LowerCapacity.matchesActual(p,scratch,b,childProof){return fail("actual nil-only lower capacity source profile and no entered other original receiver mutation")}}else{
    plan:=get.GetAppend
    if plan.source!=p||plan.get!=get||plan.SourceAuthority||plan.lookup==nil||plan.pointer==nil||plan.stats==nil||plan.record==nil||plan.revision==nil||plan.statsGuard==nil||get.has.missingSource==nil||c.getAppendIR!=nil{return fail("exact additional generated GetAppend source")}
    appendFrame:=scratch.Function(b.functions[childProof.Lower]);if appendFrame==nil||appendFrame.Instance!=childProof.Lower||appendFrame.Decl!=plan.generated.decl{return fail("actual generated original GetAppend lower frame")}
    var pointerRequest []*typedIRArchivedProjectedPointerAppendPlan
    if plan.PointerAppend!=nil{pointerRequest=append(pointerRequest,plan.PointerAppend)}
    appendProof,e:=typedIRArchivedGetAppendProjectedIRFor(p,scratch,b,appendFrame,plan.lookup.origin,plan.pointer.origin,plan.stats.origin,get.has.missingSource.variable,plan.statsGuard,plan.record,plan.revision,get.LowerCapacity.spec,false,pointerRequest...)
    if e!=nil{return fail(e.Error())};if appendProof==nil||appendProof.Caller!=childProof.Lower||appendProof.frame!=appendFrame{return fail("same actual generated nil-only GetAppend frame")}
    if plan.PointerAppend==nil{
     if !get.LowerCapacity.matchesActualGenerated(p,scratch,b,childProof,appendProof,plan){return fail("actual generated nil-only GetAppend and two selected raw lower capacity/source proofs")}
    }else{
     pointer:=plan.PointerAppend
     if c.pointerAppendIR!=nil||c.pointerAppendActive!=nil||appendProof.PointerTail==nil||pointer.provider==nil||pointer.stats==nil||pointer.store==nil||pointer.statsGuard==nil{return fail("actual exact distinct generated pointer helper source")}
     frame:=scratch.Function(b.functions[appendProof.PointerTail.Method.Target])
     if frame==nil||frame.Decl!=pointer.generated.decl||frame.Instance!=appendProof.PointerTail.Method.Target{return fail("actual generated original pointer append frame")}
     proof,e:=typedIRArchivedProjectedPointerAppendIRFor(p,scratch,b,frame,pointer.provider.origin,pointer.stats.origin,pointer.statsGuard,pointer.appender,pointer.keyAppender,pointer.keyReader,pointer.store,false)
     if e!=nil{return fail(e.Error())}
     active,e:=typedIRArchivedProjectedPointerAppendActiveCallsFor(p,scratch,b,appendProof,proof,pointer)
     if e!=nil{return fail(e.Error())}
     if proof==nil||active==nil||!get.LowerCapacity.matchesActualGeneratedPointer(p,scratch,b,childProof,appendProof,plan,active){return fail("actual generated nil-only GetAppend, pointer helper, conditional interface and source capacity proofs")}
     c.pointerAppendIR,c.pointerAppendActive=proof,active;out.ProjectedPointerAppendIR=proof
    }
    c.getAppendIR=appendProof;out.ProjectedGetAppendIR=appendProof
   }
   c.getGuardIR,c.getChildIR=ownerProof,childProof;out.ProjectedGetGuardIR,out.ProjectedGetChildIR=ownerProof,childProof
  }
 }
 irLayout,e:=typedIROwnedV11EntryIRLayoutFence(p,m,ir)
 if e!=nil{out.Failure=e.Error();return out,nil}
 out.IRLayout=irLayout
 planner,box,e:=typedIROwnedV12ProvisionalEntryBox(scratch,roster)
 if e!=nil{out.Failure=e.Error();return out,nil}
 planner.familyBindings=b
 if e:=planner.bindDynamicMethods(b);e!=nil{out.Failure=e.Error();return out,nil}
 out.planner=planner
 if combined{c:=graph.graph.archiveCutObservation.combinedStartup;if c.program!=scratch||c.bindings!=b||c.planner!=nil{return fail("actual same combined IR planner registry")};c.planner=planner}
 type operation struct{spec typedIROwnedV11AdapterSpec;row *typedIRDiagnosticDeclaration}
 byOrigin:=map[*types.Func]operation{}
 for _,spec:=range m.Adapters{
  now,row,e:=typedIROwnedV11CheckedOperation(p,owner,roster.child,spec)
  if e!=nil{return fail(e.Error())}
  if row==nil||row.origin==nil||now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256||byOrigin[row.origin].row!=nil{return fail("exact checked source/ABI operation rejoin")}
  byOrigin[row.origin]=operation{spec,row}
 }
 if projected!=nil{
  if byOrigin[projected.lower.origin].row!=nil||byOrigin[projected.target.origin].row!=nil{return fail("distinct actual original projected lower declaration")}
  byOrigin[projected.lower.origin]=operation{spec:typedIROwnedV11AdapterSpec{ID:projected.Lower.Declaration,ABISHA256:projected.Lower.ABISHA256,Owner:"projected",Mode:"projected_lower_hand"},row:projected.lower}
  if projected.Get!=nil{get:=projected.Get;if byOrigin[get.lower.origin].row!=nil||byOrigin[get.target.origin].row!=nil{return fail("distinct exact additional projected nil-only lower declaration")};if get.GetAppend==nil{byOrigin[get.lower.origin]=operation{spec:typedIROwnedV11AdapterSpec{ID:get.Lower.Declaration,ABISHA256:get.Lower.ABISHA256,Owner:"projected",Mode:"projected_nil_only_lower_hand"},row:get.lower}}else{
   plan:=get.GetAppend;if byOrigin[plan.lookup.origin].row!=nil||byOrigin[plan.pointer.origin].row!=nil||byOrigin[plan.stats.origin].row!=nil{return fail("distinct exact original new lower/statistics declarations")}
   byOrigin[plan.lookup.origin]=operation{spec:typedIROwnedV11AdapterSpec{ID:plan.Lookup.Declaration,ABISHA256:plan.Lookup.ABISHA256,Owner:"projected",Mode:"projected_get_append_lookup_hand"},row:plan.lookup}
   if plan.PointerAppend==nil{byOrigin[plan.pointer.origin]=operation{spec:typedIROwnedV11AdapterSpec{ID:plan.Pointer.Declaration,ABISHA256:plan.Pointer.ABISHA256,Owner:"projected",Mode:"projected_get_append_pointer_hand"},row:plan.pointer}}else{
    pointer:=plan.PointerAppend
    if byOrigin[pointer.provider.origin].row!=nil||byOrigin[pointer.stats.origin].row!=nil{return fail("distinct exact selected concrete appender and generated pointer stats source declarations")}
    byOrigin[pointer.provider.origin]=operation{spec:typedIROwnedV11AdapterSpec{ID:pointer.Provider.Declaration,ABISHA256:pointer.Provider.ABISHA256,Owner:"projected",Mode:"projected_pointer_concrete_interface_hand"},row:pointer.provider}
   }
  }}
 }
 required:=map[typedIRMethodID]bool{}
 for _,id:=range box.Required{required[id]=true}
 byID:=map[typedIRMethodID]int{}
 for _,method:=range box.Dynamic.Methods{
  if !required[method.ID]{continue}
  op:=byOrigin[method.Method];sym:=planner.methodSymbols[method.Selection]
  if op.row==nil||op.spec.Owner!="child"||sym==0||int(sym)>=len(scratch.Symbols)||scratch.Symbols[sym].Object!=method.Method{return fail("exact actual child method shell")}
  f:=scratch.Function(sym)
  if f==nil||f.Instance==0||b.Graph.Instance(f.Instance)==nil||b.Graph.Instance(f.Instance).Origin!=method.Method{return fail("actual concrete child instance")}
  if op.spec.Mode=="generated_method"{
   if graph.graph.archiveCutObservation.seen[f.Instance]!=""||len(f.Blocks)<2{return fail("actual generated child body retained")}
  }else if graph.graph.archiveCutObservation.seen[f.Instance]!=op.spec.ID{return fail("actual selected hand shell retained")}
  byID[method.ID]=len(out.Methods)
  out.Methods=append(out.Methods,typedIROwnedV12EntryDynamicMethod{op.spec.ID,op.spec.Mode,method.ID,f.Instance,sym,0})
 }
 if len(out.Methods)!=len(box.Required){return fail("complete selected child method table")}
 // Real ordinary typed local formals/receiver/results, not an invented
 // Rust ABI or a fake IRManualInvoke. Hand source remains unlowered.
 for _,f:=range scratch.Functions{
  id:=graph.graph.archiveCutObservation.seen[f.Instance]
  if id==""{continue}
  inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.Origin==nil{return fail("actual hand shell origin")}
  op:=byOrigin[inst.Origin]
  if inst.External||inst.InitOwner||inst.Decl==nil||inst.Decl.Body==nil||op.row==nil||op.spec.ID!=id||f.Symbol==0||int(f.Symbol)>=len(scratch.Symbols)||scratch.Symbols[f.Symbol].Object!=inst.Origin||
  f.Decl!=op.row.decl||f.Body!=inst.Decl.Body||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Path!=op.row.GoFile||f.Signature==0||int(f.Signature)>=len(scratch.Types)||!types.Identical(scratch.Types[f.Signature].Go,inst.Signature)||
  f.ManualAdapter!=0||len(f.Locals)!=0||len(f.Captures)!=0||len(f.Blocks)!=2||len(f.Blocks[1].Instrs)!=0{return fail("actual pristine proposed hand shell")}
  row:=typedIROwnedV12EntryManualShell{Declaration:id,SourceABI:op.spec.ABISHA256,Instance:f.Instance,Symbol:f.Symbol,Params:[]IRTypeID{},Results:[]IRTypeID{}}
  slot:=func(symbol IRSymbolID,obj *types.Var)(IRTypeID,bool){
   if symbol==0||int(symbol)>=len(scratch.Symbols)||obj==nil{return 0,false}
   x:=scratch.Symbols[symbol]
   return x.Type,x.ID==symbol&&x.Kind==IRSymbolVar&&!x.Global&&x.Object==obj&&x.Type!=0&&int(x.Type)<len(scratch.Types)&&types.Identical(scratch.Types[x.Type].Go,obj.Type())
  }
  if inst.Signature.Recv()!=nil{t,ok:=slot(f.Receiver,inst.Signature.Recv());if !ok{return fail("actual hand receiver formal")};row.Receiver=t}else if f.Receiver!=0{return fail("unexpected constructor receiver")}
  for _,g:=range []struct{ids []IRSymbolID;tuple *types.Tuple;out *[]IRTypeID}{{f.Params,inst.Signature.Params(),&row.Params},{f.Results,inst.Signature.Results(),&row.Results}}{
   if len(g.ids)!=g.tuple.Len(){return fail("actual manual shell ordered formal count")}
   for k,id:=range g.ids{t,ok:=slot(id,g.tuple.At(k));if !ok{return fail("actual hand ordered formal slot")};*g.out=append(*g.out,t)}
  }
  out.HandShells=append(out.HandShells,row)
 }
 if len(out.HandShells)!=ir.HandCutShells{return fail("complete checked hand shell census")}
 var pointerActive *typedIRArchivedProjectedPointerAppendActiveCalls
 if combined{pointerActive=graph.graph.archiveCutObservation.combinedStartup.pointerAppendActive}
 // Join actual dynamic instructions to the original checked MethodVal
 // and actual provisional planner method table; no inferred execution.
 for _,f:=range scratch.Functions{
  if graph.graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  calls:=map[IRSpan]*ast.CallExpr{};duplicate:=false
  roots:=[]ast.Node{}
  if f.InitOwner{
   if !combined{return fail("unexpected synthetic owner in entry-only source frame")}
   inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.Package==nil||inst.Package.Info==nil{return fail("actual synthetic startup source instance")}
   for ordinal,root:=range inst.Package.Info.InitOrder{keep,e:=b.Graph.archiveCutObservation.checkedProjectedInitializer(inst.Package,ordinal,root);if e!=nil{return fail(e.Error())};if keep{roots=append(roots,root.Rhs)}}
  }else{roots=append(roots,f.Body)}
  for _,root:=range roots{ast.Inspect(root,func(n ast.Node)bool{
   if n==nil{return false}
   if lit,ok:=n.(*ast.FuncLit);ok&&lit.Body!=f.Body{return false}
   if call,ok:=n.(*ast.CallExpr);ok{span:=p.SpanNode(call);if calls[span]!=nil||span.File==0||span.End<=span.Start{duplicate=true}else{calls[span]=call}}
   return true
  })}
  if duplicate{return fail("actual unique physical call source spans")}
  expectedSites:=map[IRSpan]int{}
  for span,call:=range calls{
   ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
   if !ok||!ref.DynamicInterface{continue}
   if ref.Selection==nil||ref.Origin==nil{return fail("actual checked dynamic call selection")}
   if types.Identical(ref.Selection.Recv(),roster.target)&&roster.byMethod[ref.Origin]!=nil{expectedSites[span]=1
   }else if typedIROwnedV12CanonicalErrorInterfaceMethod(ref.Selection.Recv(),ref.Origin){expectedSites[span]=2
   }else if pointerActive!=nil&&f==pointerActive.proof.frame&&(pointerActive.isProviderSourceCall(b.Graph.Instance(f.Instance),call)||pointerActive.isInactiveSourceCall(b.Graph.Instance(f.Instance),call)){expectedSites[span]=3
   }else{return fail("unexpected actual checked dynamic source call")}
  }
  seenSites:=map[IRSpan]bool{}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRCallInterface{continue}
   if len(i.Inputs)==0||i.Receiver!=IRReceiverInterface||i.Callee!=0||i.Instance!=0||i.Closure!=0||len(i.FieldPath)!=0{return fail("actual direct interface call shape")}
   recv,e:=irInterfaceValueType(scratch,f,i.Inputs[0]);if e!=nil{return fail(e.Error())}
   call:=calls[i.Span];kind:=expectedSites[i.Span]
   if call==nil||kind==0||seenSites[i.Span]{return fail("actual unique original interface call source")};seenSites[i.Span]=true
   pkg,frame:=typedIRMethodSiteSourceOwner(b,f,call);selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
   if pkg==nil||frame==nil||frame!=b.Graph.Instance(f.Instance)||selector==nil{return fail("actual checked interface source frame")}
   sel:=pkg.Info.Selections[selector]
   method,e:=irInterfaceMethodObject(scratch,i.Symbol);if e!=nil{return fail(e.Error())}
   if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=method||!types.Identical(sel.Recv(),recv){return fail("actual exact interface MethodVal")}
   ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
   if !ok||!ref.DynamicInterface||ref.Selection!=sel||ref.Origin!=method||ref.ReceiverBase!=selector.X||ref.Signature==nil{return fail("actual common graph dynamic reference")}
   if kind==2{
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    if !typedIROwnedV12CanonicalErrorInterfaceMethod(recv,method)||sig==nil||len(i.Inputs)!=1||len(i.Results)!=1||
     !types.Identical(ref.Signature,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(scratch,i.Type),sig)||
     !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(scratch,f,i.Results[0]),types.Typ[types.String]){return fail("actual canonical builtin error.Error interface ABI")}
    sha,e:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,call);if e!=nil{return fail(e.Error())}
    out.OpaqueErrorInterfaceSites=append(out.OpaqueErrorInterfaceSites,typedIROwnedV12EntryOpaqueInterfaceSite{p.Files[i.Span.File].Path,i.Span,sha,f.Instance,block.ID,j,"actual_builtin_error_interface_unresolved_concrete_and_provider"})
    continue
   }
   if kind==3{
    if pointerActive==nil||f!=pointerActive.proof.frame{return fail("actual complete conditional original pointer interface frame")}
    sig:=typedIRSignatureWithoutReceiver(method.Type())
    if sig==nil||!types.Identical(ref.Signature,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(scratch,i.Type),sig)||len(i.Inputs)!=sig.Params().Len()+1||len(i.Results)!=sig.Results().Len(){return fail("same actual checked originally typed pointer interface signature")}
    for k,v:=range i.Inputs[1:]{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(scratch,f,v),sig.Params().At(k).Type()){return fail("actual checked pointer interface argument type")}}
    for k,v:=range i.Results{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(scratch,f,v),sig.Results().At(k).Type()){return fail("actual checked pointer interface result type")}}
    status:=""
    if pointerActive.isProviderCall(f,block.ID,j,i)&&pointerActive.isProviderSourceCall(b.Graph.Instance(f.Instance),call){status="actual_conditional_selected_concrete_interface_provider_no_execution_authority"}else if pointerActive.isInactiveInstruction(f,block.ID,j,i)&&pointerActive.isInactiveSourceCall(b.Graph.Instance(f.Instance),call){status="actual_conditional_infeasible_interface_call_no_provider_authority"}else{return fail("same actual reached or conditionally infeasible pointer interface source and IR")}
    sha,e:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,call);if e!=nil{return fail(e.Error())}
    out.ProjectedPointerInterfaceSites=append(out.ProjectedPointerInterfaceSites,typedIROwnedV12EntryOpaqueInterfaceSite{p.Files[i.Span.File].Path,i.Span,sha,f.Instance,block.ID,j,status});continue
   }
   if kind!=1||!types.Identical(recv,roster.target)||roster.byMethod[method]==nil{return fail("actual selected child interface member")}
   beforeTypes,beforeMethods:=len(scratch.Types),len(planner.methods)
   invoke,e:=planner.MethodFor(recv,method);if e!=nil{return fail(e.Error())}
   if invoke==nil||len(scratch.Types)!=beforeTypes||len(planner.methods)!=beforeMethods{return fail("sealed provisional method identity")}
   k,ok:=byID[invoke.Method];if !ok{return fail("selected actual concrete target")}
   row:=&out.Methods[k]
   if len(i.Inputs)!=invoke.Signature.Params().Len()+1||len(i.Results)!=invoke.Signature.Results().Len()||
   !types.Identical(ref.Signature,invoke.Signature)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(scratch,i.Type),invoke.Signature){return fail("actual typed dynamic invocation signature")}
   for a,v:=range i.Inputs[1:]{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(scratch,f,v),invoke.Signature.Params().At(a).Type()){return fail("actual dynamic argument type")}}
   for a,v:=range i.Results{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(scratch,f,v),invoke.Signature.Results().At(a).Type()){return fail("actual dynamic result type")}}
   sha,e:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,call);if e!=nil{return fail(e.Error())}
   row.ActualCallSites++
   out.Sites=append(out.Sites,typedIROwnedV10DynamicSite{File:p.Files[i.Span.File].Path,Span:i.Span,SHA256:sha,Declaration:row.Declaration,Caller:f.Instance,Block:block.ID,Index:j,Method:row.Method,Symbol:row.Symbol,call:call,function:f})
  }}
  if len(seenSites)!=len(expectedSites){return fail("actual complete original interface source/IR call census")}
 }
 if pointerActive!=nil&&len(out.ProjectedPointerInterfaceSites)!=4{return fail("exact four actual original pointer interface sites, one reached and three infeasible")}
 if len(out.Sites)==0{return fail("actual nonempty interface sites")}
 sort.Slice(out.Sites,func(i,j int)bool{a,b:=out.Sites[i],out.Sites[j];if a.File!=b.File{return a.File<b.File};return a.Span.Start<b.Span.Start})
 sort.Slice(out.OpaqueErrorInterfaceSites,func(i,j int)bool{a,b:=out.OpaqueErrorInterfaceSites[i],out.OpaqueErrorInterfaceSites[j];if a.File!=b.File{return a.File<b.File};return a.Source.Start<b.Source.Start})
 sort.Slice(out.HandShells,func(i,j int)bool{return out.HandShells[i].Instance<out.HandShells[j].Instance})
 out.Status="actual_provisional_dynamic_entry_cfg_bound_not_executable"
 if combined{out.Status="actual_provisional_dynamic_combined_cfg_bound_not_executable"}
 return out,nil
}

func (r *typedIROwnedV12EntryDynamicReport) dispatch(f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error{
 if r==nil||r.IR==nil||r.planner==nil||r.IR.scratch==nil||r.planner.program!=r.IR.scratch||f==nil||call==nil{return fmt.Errorf("missing same actual provisional dynamic dispatch observation")}
 if r.Status!="actual_provisional_dynamic_entry_cfg_bound_not_executable"{
  if r.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||r.IR.bindings==nil||r.IR.bindings.Graph==nil||
  typedIROwnedArchivedCombinedIRPlanner(r.IR.scratch,r.IR.bindings,r.IR.bindings.Graph.selectedSourceProgram)!=r.planner{return fmt.Errorf("missing same actual combined provisional dynamic dispatch observation")}
 }
 count:=0
 for _,row:=range r.Sites{if row.function==f&&row.Block==block&&row.Index==index&&row.call==call&&row.Declaration==declaration{count++}}
 if count!=1{return fmt.Errorf("different actual provisional dynamic dispatch site")}
 return nil
}

 // Only this private disposable registry may intern the selected original
 // nominal pointees as terminals. It cannot be reused as ordinary
 // source or emission authority; the actual source checker remains intact.
type typedIROwnedV12DisposableTerminal struct{
 scratch *IRProgram
 graph *typedIRInstanceGraph
 selection *typedIROwnedV12EntryDynamicRoots
}
func (t *typedIROwnedV12DisposableTerminal) terminal(p *IRProgram,n *types.Named)bool{
 if t==nil||p==nil||n==nil||t.scratch!=p||p.archiveDisposableTerminal!=t||p.ownedV7!=nil||
 p.archiveSource!=nil||p.manualPlan!=nil||t.graph==nil||t.selection==nil||t.selection.owner==nil||
 t.selection.roster==nil||t.selection.layout==nil||t.selection.program==nil||t.selection.program==p||
 t.selection.layout.program!=t.selection.program||t.selection.layout.graph!=t.graph||
 t.graph.selectedSourceProgram!=t.selection.program||t.graph.archiveCutObservation==nil||
 t.graph.archiveCutObservation.dynamicRoots!=t.selection||
 t.graph.manualPlan!=nil||t.graph.expanded!=len(t.graph.instances){return false}
 if t.graph.archiveCutObservation.entryOnly{
  if t.selection.layout.Status!="checked_entry_source_layout_only"{return false}
 }else if !typedIROwnedArchivedCombinedSourceScope(t.selection.program,t.graph)||t.selection.layout.Status!="checked_combined_source_layout_only"||
 t.graph.archiveCutObservation.combinedStartup.program!=p||p.archiveStartupPreview!=t.graph.archiveCutObservation.retainedStartup{return false}
 if !t.graph.archiveCutObservation.entryOnly{
  c:=t.graph.archiveCutObservation.combinedStartup
  if c!=nil&&c.projected!=nil&&c.projected.source==t.selection.program&&c.projected.child==n&&
   c.projected.SourceGuard!=nil&&c.projected.NonNil!=nil&&c.projected.ProjectedField!=nil{return true}
  if c!=nil&&c.projected!=nil&&c.projected.source==t.selection.program&&c.projected.Get!=nil&&c.projected.Get.GetAppend!=nil&&c.projected.Get.GetAppend.PointerAppend!=nil{
   pointer:=c.projected.Get.GetAppend.PointerAppend
   if pointer.source==t.selection.program&&!pointer.SourceAuthority&&pointer.provider!=nil&&pointer.store==n&&t.graph.archiveCutObservation.rows[pointer.provider.origin].ID==pointer.Provider.Declaration{return true}
  }
 }
 return n==t.selection.owner||n==t.selection.roster.child
}
