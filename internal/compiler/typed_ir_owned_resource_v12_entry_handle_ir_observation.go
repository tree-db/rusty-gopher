package compiler

// Actual disposable lowered entry IR resource-handle use observation.
// This is intentionally a narrow local-slot/direct-call profile. It
// does not install a terminal or prove dynamic concrete dispatch,
// private hand-body effects, startup ownership, or executable parity.
import(
 "fmt"
 "go/ast"
 "go/types"
)

type typedIROwnedV11EntryHandleCall struct{
 Caller string `json:"caller"`
 Source IRSpan `json:"source"`
 Target string `json:"target"`
 Kind string `json:"kind"`
}
type typedIROwnedV11EntryHandleIRReport struct{
 Status string `json:"status"`
 DirectHandCalls []typedIROwnedV11EntryHandleCall `json:"direct_hand_call_references"`
 ForwardingCalls []typedIROwnedV11EntryHandleCall `json:"direct_forwarding_call_references"`
 DynamicCalls []typedIROwnedV11EntryHandleCall `json:"dynamic_interface_calls_unresolved_concrete"`
 ProjectedFrames []string `json:"actual_projected_frame_declarations,omitempty"`
 ProjectedParentCalls []typedIROwnedV11EntryHandleCall `json:"actual_projected_generated_parent_calls,omitempty"`
 ConcreteChildCalls []typedIROwnedV11EntryHandleCall `json:"actual_generated_child_direct_view_receiver_calls,omitempty"`
 DiscardedRetiredChildCalls []IRSpan `json:"discarded_after_same_owner_close_source_calls"`
}

func typedIROwnedV11EntryHandleIRFence(p *IRProgram,m typedIROwnedV11Manifest,entry *typedIROwnedV11EntryIRReport,forwarded *typedIROwnedForwardedBoundsSource)(*typedIROwnedV11EntryHandleIRReport,error){
 return typedIROwnedV11HandleIRFenceScope(p,m,entry,forwarded,nil,nil)
}
func typedIROwnedV11CombinedHandleIRFence(p *IRProgram,m typedIROwnedV11Manifest,entry *typedIROwnedV11EntryIRReport,forwarded *typedIROwnedForwardedBoundsSource,
 views *typedIROwnedV11SingleViewSourceReport,proofs []*typedIROwnedArchivedSingleViewIRProof)(*typedIROwnedV11EntryHandleIRReport,error){
 return typedIROwnedV11HandleIRFenceScope(p,m,entry,forwarded,views,proofs)
}
func typedIROwnedV11HandleIRFenceScope(p *IRProgram,m typedIROwnedV11Manifest,entry *typedIROwnedV11EntryIRReport,forwarded *typedIROwnedForwardedBoundsSource,
 views *typedIROwnedV11SingleViewSourceReport,proofs []*typedIROwnedArchivedSingleViewIRProof)(*typedIROwnedV11EntryHandleIRReport,error){
 fail:=func(reason string)(*typedIROwnedV11EntryHandleIRReport,error){return nil,fmt.Errorf("unproved actual disposable entry handle IR: %s",reason)}
 if p==nil||entry==nil||entry.scratch==nil||entry.bindings==nil||
 entry.bindings.Program!=entry.scratch||entry.bindings.Graph==nil||entry.bindings.Graph.selectedSourceProgram!=p||
 entry.bindings.Graph.archiveCutObservation==nil{return fail("actual complete disposable IR")}
 scratch,q:=entry.scratch,entry.bindings.Graph
 combined:=typedIROwnedArchivedCombinedIRScope(scratch,entry.bindings,p)
 if combined{if entry.Status!="complete_combined_cfg_observation_not_execution"||views==nil||views.Status!="combined_source_observations_only_no_execution_or_omission_authority"||len(proofs)==0||len(proofs)!=len(views.Observations){return fail("actual complete combined CFG and exact selected generated child view proofs")}}else if !q.archiveCutObservation.entryOnly||entry.Status!="complete_entry_cfg_observation_not_execution"{return fail("actual complete entry-only CFG")}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 roster,err:=typedIROwnedV11CheckedInterfaceRoster(p,m);if err!=nil{return nil,err}
 ops:=map[*types.Func]typedIROwnedV11AdapterSpec{}
 for _,spec:=range m.Adapters{now,source,e:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if e!=nil{return nil,e};if source==nil||source.origin==nil||ops[source.origin].ID!=""||now.ABISHA256!=spec.ABISHA256{return fail("actual unique selected operation")};ops[source.origin]=spec}
 parentType:=types.NewPointer(owner);childType:=types.NewPointer(child)
 kind:=func(t types.Type)int{
  if t==nil{return 0};switch{case types.Identical(t,parentType):return 1;case types.Identical(t,roster.target):return 2;case types.Identical(t,childType):return 3};return 0
 }
 // Exact handle types are allowed in local slots. Containers, address
 // of a handle slot, function-valued owner captures and similar nested
 // carriers are separate and refused in this initial entry profile.
 var nested func(types.Type,map[types.Type]bool)bool
 nested=func(t types.Type,seen map[types.Type]bool)bool{
  if t==nil{return false}
  switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
  t=types.Unalias(t);if kind(t)!=0{return true};if seen[t]{return false};seen[t]=true
  switch x:=t.(type){
  case *types.Named:for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if nested(x.TypeArgs().At(j),seen){return true}};return nested(x.Underlying(),seen)
  case *types.Pointer:return nested(x.Elem(),seen)
  case *types.Array:return nested(x.Elem(),seen)
  case *types.Slice:return nested(x.Elem(),seen)
  case *types.Map:return nested(x.Key(),seen)||nested(x.Elem(),seen)
  case *types.Chan:return nested(x.Elem(),seen)
  case *types.Struct:for j:=0;j<x.NumFields();j++{if nested(x.Field(j).Type(),seen){return true}}
  case *types.Tuple:for j:=0;j<x.Len();j++{if nested(x.At(j).Type(),seen){return true}}
  case *types.Signature:return nested(x.Params(),seen)||nested(x.Results(),seen)
  case *types.Interface:x.Complete();for j:=0;j<x.NumMethods();j++{if nested(x.Method(j).Type(),seen){return true}};for j:=0;j<x.NumEmbeddeds();j++{if nested(x.EmbeddedType(j),seen){return true}}
  case *types.TypeParam:return nested(x.Constraint(),seen)
  case *types.Union:for j:=0;j<x.Len();j++{if nested(x.Term(j).Type(),seen){return true}}
  }
  return false
 }
 out:=&typedIROwnedV11EntryHandleIRReport{Status:"checked_disposable_entry_handle_ir_observer_only",DirectHandCalls:[]typedIROwnedV11EntryHandleCall{},ForwardingCalls:[]typedIROwnedV11EntryHandleCall{},DynamicCalls:[]typedIROwnedV11EntryHandleCall{},DiscardedRetiredChildCalls:[]IRSpan{}}
 if combined{out.Status="checked_disposable_combined_handle_ir_observer_only"}
 var projection *typedIRArchivedProjectedMethodsPlan
 var projectionGuard *typedIRArchivedGuardedOwnerProjectionIR
 var projectionField *typedIRArchivedProjectedResultFieldIR
 var getGuard *typedIRArchivedGuardedOwnerProjectionIR
 var getChild *typedIRArchivedNilAppendGetIR
 var getAppend *typedIRArchivedGetAppendProjectedIR
 var pointerIR *typedIRArchivedProjectedPointerAppendIR
 if combined{c:=q.archiveCutObservation.combinedStartup;projection=c.projected;projectionGuard=c.projectedGuardIR;projectionField=c.projectedResultIR;if projection!=nil&&(projectionGuard==nil||projectionField==nil||projectionGuard.source!=p||projectionGuard.program!=scratch||projectionGuard.bindings!=entry.bindings||projectionField.source!=p||projectionField.program!=scratch||projectionField.bindings!=entry.bindings||projectionGuard.frame==nil||projectionField.frame==nil||projectionGuard.Delegate==nil||projectionGuard.Delegate.Target!=projectionField.frame.Instance){return fail("exact separate projected terminal frame proofs")}
  if projection!=nil&&projection.Get!=nil{getGuard,getChild=c.getGuardIR,c.getChildIR;if getGuard==nil||getChild==nil||getGuard.source!=p||getChild.source!=p||getGuard.program!=scratch||getChild.program!=scratch||getGuard.bindings!=entry.bindings||getChild.bindings!=entry.bindings||getGuard.frame==nil||getChild.frame==nil||getGuard.Delegate==nil||getGuard.Delegate.Target!=getChild.Caller{return fail("exact separate bytes projected terminal frame proofs")}}
  if projection!=nil&&projection.Get!=nil&&projection.Get.GetAppend!=nil{getAppend=c.getAppendIR;if getAppend==nil||getAppend.SourceAuthority||getAppend.source!=p||getAppend.p!=scratch||getAppend.bindings!=entry.bindings||getAppend.frame==nil||getChild==nil||getChild.Lower!=getAppend.Caller||getAppend.LookupTuple==nil||getAppend.PointerTail==nil{return fail("exact separate generated GetAppend frame proof")}}
  if projection!=nil&&projection.Get!=nil&&projection.Get.GetAppend!=nil&&projection.Get.GetAppend.PointerAppend!=nil{pointerIR=c.pointerAppendIR;if pointerIR==nil||pointerIR.SourceAuthority||pointerIR.source!=p||pointerIR.p!=scratch||pointerIR.bindings!=entry.bindings||pointerIR.frame==nil||getAppend==nil||getAppend.PointerTail.Method.Target!=pointerIR.Caller||c.pointerAppendActive==nil||c.pointerAppendActive.proof!=pointerIR||c.pointerAppendActive.plan!=projection.Get.GetAppend.PointerAppend{return fail("exact separate generated original pointer helper frame proof")}}
 }
 for _,f:=range scratch.Functions{
  if f==nil||f.Instance==0{return fail("actual source frame")}
  if f.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceIRFence(scratch,entry.bindings,p,f);e!=nil{return nil,e};continue}
  if q.archiveCutObservation.seen[f.Instance]!=""{continue}
  if f.Closure!=0||f.Decl==nil{return fail("entry closure frame requires its own actual owner capture proof")}
  source,e:=typedIRDiagnosticDeclarationFor(p,f.File,f.Decl);if e!=nil{return nil,e}
  if projection!=nil&&(f==projectionGuard.frame||f==projectionField.frame){
   want:=projection.Promoted;if f==projectionField.frame{want=projection.Generated};if source.ID!=want{return fail("exact projected frame declaration")};out.ProjectedFrames=append(out.ProjectedFrames,want);continue
  }
  if getGuard!=nil&&(f==getGuard.frame||f==getChild.frame){want:=projection.Get.Promoted;if f==getChild.frame{want=projection.Get.Generated};if source.ID!=want{return fail("exact projected bytes frame declaration")};out.ProjectedFrames=append(out.ProjectedFrames,want);continue}
  if getAppend!=nil&&f==getAppend.frame{want:=projection.Get.GetAppend.Generated;if source.ID!=want{return fail("exact generated GetAppend frame declaration")};out.ProjectedFrames=append(out.ProjectedFrames,want);continue}
  if pointerIR!=nil&&f==pointerIR.frame{want:=projection.Get.GetAppend.PointerAppend.Generated;if source.ID!=want{return fail("exact generated original pointer helper frame declaration")};out.ProjectedFrames=append(out.ProjectedFrames,want);continue}
  typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(scratch.Types){return nil};return scratch.Types[id].Go}
  if combined&&f.Receiver!=0&&int(f.Receiver)<len(scratch.Symbols)&&kind(typeAt(scratch.Symbols[f.Receiver].Type))==3{
   actual,e:=typedIROwnedArchivedCombinedConcreteChildHandle(p,entry.bindings,source,f,ops,views,proofs,kind,nested)
   if e!=nil{return nil,e}
   out.ConcreteChildCalls=append(out.ConcreteChildCalls,actual)
   continue
  }
  valueType:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};return typeAt(f.Values[id].Type)}
  vk:=func(id IRValueID)int{return kind(valueType(id))}
  local:=map[IRSymbolID]bool{}
  parameters:=map[IRSymbolID]bool{};for _,id:=range f.Params{parameters[id]=true}
  for _,id:=range append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Locals...){
   if id==0||int(id)>=len(scratch.Symbols){return fail("actual local symbol")}
   row:=scratch.Symbols[id];t:=typeAt(row.Type)
   if kind(t)!=0{if row.Global||row.External||kind(t)==3{return fail("opaque child concrete/global handle slot")};local[id]=true}else if nested(t,map[types.Type]bool{}){return fail("nested handle storage or callable capture")}
  }
  placeHandle:=func(id IRPlaceID)(IRSymbolID,int){
   if id==0||int(id)>=len(f.Places){return 0,0};z:=f.Places[id]
   k:=kind(typeAt(z.Type));if k==0{return 0,0}
   if z.Kind!=IRPlaceSymbol||!local[z.Symbol]{return 0,k}
   return z.Symbol,k
  }
  for _,place:=range f.Places[1:]{if k:=kind(typeAt(place.Type));k!=0{if place.Kind!=IRPlaceSymbol||!local[place.Symbol]{return fail(fmt.Sprintf("nonlocal or aggregate handle place caller=%s instance=%d place=%d kind=%d symbol=%d source=%v",source.ID,f.Instance,place.ID,place.Kind,place.Symbol,place.Span))}}}
  sourceCalls:=map[IRSpan]*ast.CallExpr{}
  ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if c,ok:=n.(*ast.CallExpr);ok{sourceCalls[p.SpanNode(c)]=c};return true})
  type loc struct{block IRBlockID;index int;instr IRInstr}
  producers:=map[IRValueID]loc{}
  uses:=map[IRValueID]int{}
  for _,block:=range f.Blocks[1:]{
   for j,i:=range block.Instrs{
    if len(i.SelectCases)!=0{return fail("asynchronous selected operands in entry handle frame")}
    for _,v:=range i.Results{if _,exists:=producers[v];exists{return fail("duplicate actual IR value producer")};producers[v]=loc{block.ID,j,i}}
    for _,v:=range i.Inputs{uses[v]++};if i.Callee!=0{uses[i.Callee]++}
   }
   for _,v:=range block.Term.Inputs{if vk(v)!=0{return fail("actual generated terminator escapes a resource handle")};uses[v]++}
  }
  for _,v:=range f.Values[1:]{
   t:=typeAt(v.Type)
   if kind(t)==0&&nested(t,map[types.Type]bool{}){
    if _,ok:=types.Unalias(t).(*types.Signature);!ok{return fail("actual nested handle value carrier")}
    prod,ok:=producers[v.ID];if !ok||prod.instr.Op!=IRMethodRef{return fail("actual unsupported callable value carrying resource handle")}
   }
  }
  for _,z:=range f.Places[1:]{if vk(z.Base)!=0||vk(z.Index)!=0{return fail("actual resource handle used in a place projection")}}
  receiverSlot:=func(method IRInstr)(IRSymbolID,bool){
   if method.Op!=IRMethodRef||len(method.Inputs)!=1||vk(method.Inputs[0])!=1{return 0,false}
   ld,ok:=producers[method.Inputs[0]];if !ok||ld.instr.Op!=IRLoad||len(ld.instr.Places)!=1{return 0,false}
   sym,k:=placeHandle(ld.instr.Places[0]);return sym,sym!=0&&k==1
  }
  closeSites:=map[IRSymbolID][]typedIRStaticCallablePosition{}
  ownerStores:=map[IRSymbolID]int{}
  ownerStorePositions:=map[IRSymbolID]typedIRStaticCallablePosition{}
  ownerConstructed:=map[IRSymbolID]bool{}
  methodValues:=map[IRValueID]bool{}
  methodCalls:=map[IRValueID]bool{}
  type discarded struct{sym IRSymbolID;pos typedIRStaticCallablePosition;span IRSpan}
  discardedChild:=[]discarded{}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   inHandles:=0;outHandles:=0
   for _,v:=range i.Inputs{if vk(v)!=0{inHandles++}}
   for _,v:=range i.Results{if vk(v)!=0{outHandles++}}
   for _,place:=range i.Places{_,k:=placeHandle(place);if k!=0&&i.Op!=IRLoad&&i.Op!=IRStore{return fail("actual address or unsupported local handle place operation")}}
   switch i.Op{
   case IRZero:
    if outHandles!=0&&(outHandles!=1||len(i.Results)!=1||vk(i.Results[0])==3){return fail("actual zero handle shape")}
   case IRLoad:
    if outHandles!=0{if len(i.Places)!=1||len(i.Results)!=1{return fail("actual local handle load")};sym,k:=placeHandle(i.Places[0]);if sym==0||k!=vk(i.Results[0]){return fail("different actual loaded local handle slot")}}
   case IRStore:
    if inHandles!=0{
     if inHandles!=1||len(i.Inputs)!=1||len(i.Places)!=1{return fail("actual single local handle store")}
     sym,k:=placeHandle(i.Places[0]);if sym==0||k!=vk(i.Inputs[0]){return fail("different actual local handle store")}
     prod,ok:=producers[i.Inputs[0]];if !ok||prod.instr.Op!=IRCall&&prod.instr.Op!=IRZero{return fail("actual local handle must come from selected call result or nil")}
     if k==1{
      if parameters[sym]{return fail("actual forwarded owner formal reassignment")}
      ownerStores[sym]++;ownerStorePositions[sym]=typedIRStaticCallablePosition{block.ID,j};ownerConstructed[sym]=prod.instr.Op==IRCall
     }
    }
   case IRMethodRef:
    if inHandles!=0{
     if _,ok:=receiverSlot(i);!ok||len(i.Results)!=1||uses[i.Results[0]]!=1{return fail("actual immediate parent method value with one call use")}
     methodValues[i.Results[0]]=true
    }
   case IRIsNil:
    if inHandles!=0&&len(i.Inputs)!=1{return fail("actual direct nil handle test")}
   case IRCall,IRCallInterface:
    call:=sourceCalls[i.Span];if call==nil{if inHandles!=0||outHandles!=0{return fail("actual source-bound handle call span")};continue}
    ref,ok:=q.Resolve(f.Instance,call.Fun);if !ok{if inHandles!=0||outHandles!=0{return fail("actual handle call reference")};continue}
    if i.Op==IRCallInterface{
     if inHandles==0&&outHandles==0{continue}
     if !ref.DynamicInterface||len(i.Inputs)==0||vk(i.Inputs[0])!=2||inHandles!=1||outHandles!=0||ref.Origin==nil{return fail("actual selected interface receiver call without handle escape")}
     concrete:=roster.byMethod[ref.Origin.Origin()];spec,ok:=ops[concrete];if !ok{return fail("actual checked interface member has no selected concrete source row")}
     out.DynamicCalls=append(out.DynamicCalls,typedIROwnedV11EntryHandleCall{source.ID,i.Span,spec.ID,"actual_interface_call_unresolved_concrete"})
     continue
    }
    cutID:=q.archiveCutObservation.seen[ref.Instance]
    projectedCall:=projection!=nil&&cutID==""&&ref.Origin==projection.promote.origin&&ref.Instance==projectionGuard.frame.Instance
    projectedGetCall:=getGuard!=nil&&cutID==""&&ref.Origin==projection.Get.promote.origin&&ref.Instance==getGuard.frame.Instance
    if cutID!=""||projectedCall||projectedGetCall{
     wantID:=cutID;if projectedCall{wantID=projection.Promoted};if projectedGetCall{wantID=projection.Get.Promoted}
     spec,ok:=ops[ref.Origin];if !ok||spec.ID!=wantID||spec.Owner!="parent"{return fail("actual selected direct parent hand call source")}
     if spec.Mode=="construct_owned_projected"{
      if i.Callee!=0||outHandles!=1||len(i.Results)!=2||vk(i.Results[0])!=1||inHandles!=0{return fail("actual owned constructor call result")}
     }else{
      prod,ok:=producers[i.Callee];if !ok||prod.block!=block.ID||prod.index>=j||prod.instr.Instance!=ref.Instance||
     prod.instr.Symbol==0||int(prod.instr.Symbol)>=len(scratch.Symbols)||scratch.Symbols[prod.instr.Symbol].Object!=ref.Origin||
     !methodValues[i.Callee]||methodCalls[i.Callee]{return fail("actual immediate source selected method call")}
     methodCalls[i.Callee]=true
      sym,ok:=receiverSlot(prod.instr);if !ok||inHandles!=0{return fail("actual selected parent method receiver local")}
      if spec.Mode=="retire_idempotent_checked"{closeSites[sym]=append(closeSites[sym],typedIRStaticCallablePosition{block.ID,j})}
      if spec.Mode=="derive_interface"{
       if outHandles!=1||len(i.Results)!=2||vk(i.Results[0])!=2{return fail("actual derived interface call result")}
       if uses[i.Results[0]]==0{discardedChild=append(discardedChild,discarded{sym,typedIRStaticCallablePosition{block.ID,j},i.Span})}
      }else if outHandles!=0{return fail("unexpected actual handle result from selected operation")}
     }
     if projectedCall||projectedGetCall{out.ProjectedParentCalls=append(out.ProjectedParentCalls,typedIROwnedV11EntryHandleCall{source.ID,i.Span,spec.ID,"actual_direct_generated_projected_parent_reference"})}else{out.DirectHandCalls=append(out.DirectHandCalls,typedIROwnedV11EntryHandleCall{source.ID,i.Span,spec.ID,"actual_direct_proposed_hand_cut_reference"})}
    }else if inHandles!=0||outHandles!=0{
     if forwarded==nil||forwarded.Helper.origin==nil||ref.Origin!=forwarded.Helper.origin||i.Callee!=0||i.Instance!=ref.Instance||
     inHandles!=1||outHandles!=0||forwarded.OwnerParameter<0||forwarded.OwnerParameter>=len(i.Inputs)||vk(i.Inputs[forwarded.OwnerParameter])!=1{return fail("actual direct checked owner forwarding call")}
     out.ForwardingCalls=append(out.ForwardingCalls,typedIROwnedV11EntryHandleCall{source.ID,i.Span,forwarded.Helper.ID,"actual_direct_owner_forwarding_reference"})
    }
   default:
    if inHandles!=0||outHandles!=0{return fail("unsupported actual handle operation")}
   }
  }}
  if len(methodValues)!=len(methodCalls){return fail("actual owner-bound method value escaped its immediate selected call")}
  // A static single store may execute repeatedly in a loop. Require
  // its constructor store to dominate the earlier closes and discard,
  // and no reachable CFG successor from either close can reenter the
  // store block (including a self-loop). Conservative by design.
  storeReachableAfter:=func(from,store typedIRStaticCallablePosition)bool{
   if from.block==store.block&&store.index>from.index{return true}
   if from.block==0||int(from.block)>=len(f.Blocks){return true}
   todo:=append([]IRBlockID(nil),f.Blocks[from.block].Term.Targets...)
   seenBlocks:=map[IRBlockID]bool{}
   for len(todo)>0{
    k:=todo[len(todo)-1];todo=todo[:len(todo)-1]
    if k==store.block{return true}
    if seenBlocks[k]{continue};seenBlocks[k]=true
    if k==0||int(k)>=len(f.Blocks){return true}
    todo=append(todo,f.Blocks[k].Term.Targets...)
   }
   return false
  }
  for _,d:=range discardedChild{
   store:=ownerStorePositions[d.sym]
   if ownerStores[d.sym]!=1||!ownerConstructed[d.sym]||!typedIRStaticCallableDominates(f,store,d.pos){return fail("discarded derived result has ambiguous prior constructor slot identity")}
   before:=0
   for _,close:=range closeSites[d.sym]{
    if typedIRStaticCallableDominates(f,close,d.pos){
     if !typedIRStaticCallableDominates(f,store,close)||storeReachableAfter(close,store){return fail("possible owner slot reconstruction between selected close and discarded derive")}
     before++
    }
   }
   if before<2{return fail("discarded derived result not after two dominated same-owner closes")}
   out.DiscardedRetiredChildCalls=append(out.DiscardedRetiredChildCalls,d.span)
  }
 }
 if projection!=nil{want:=2;if projection.Get!=nil{want=4;if projection.Get.GetAppend!=nil{want=5;if projection.Get.GetAppend.PointerAppend!=nil{want=6}}};if len(out.ProjectedFrames)!=want||len(out.ProjectedParentCalls)==0{return fail("actual projected frame and parent call census")};if projection.Get!=nil{seen:=map[string]bool{};for _,row:=range out.ProjectedParentCalls{seen[row.Target]=true};if !seen[projection.Promoted]||!seen[projection.Get.Promoted]||len(seen)!=2{return fail("actual separate Has and bytes projected parent caller census")}}}
 return out,nil
}


// The actual combined graph includes generated concrete child method
// bodies, unlike the prior caller-only handle observation. Their sole
// original direct view receiver is a checked distinct IR storage role.
// Rejoin the actual combined View/Copy proof, then independently
// census ALL resource-valued slots/places/values/uses in this frame;
// no general concrete child handle or receiver escape is admitted.
func typedIROwnedArchivedCombinedConcreteChildHandle(source *IRProgram,b *typedIRInstanceBindings,row typedIRDiagnosticDeclaration,f *IRFunction,
 ops map[*types.Func]typedIROwnedV11AdapterSpec,views *typedIROwnedV11SingleViewSourceReport,proofs []*typedIROwnedArchivedSingleViewIRProof,
 kind func(types.Type)int,nested func(types.Type,map[types.Type]bool)bool)(typedIROwnedV11EntryHandleCall,error){
 var out typedIROwnedV11EntryHandleCall
 fail:=func(reason string)(typedIROwnedV11EntryHandleCall,error){return out,fmt.Errorf("unproved actual combined generated child receiver %s: %s",row.ID,reason)}
 if source==nil||b==nil||b.Program==nil||!typedIROwnedArchivedCombinedIRScope(b.Program,b,source)||f==nil||f.Receiver==0||f.Closure!=0||
 f.InitOwner||f.ManualAdapter!=0||f.Decl==nil||row.origin==nil||row.decl!=f.Decl||views==nil||len(proofs)!=len(views.Observations){return fail("same actual combined source/frame/view proof roster")}
 p,q:=b.Program,b.Graph
 inst:=q.Instance(f.Instance);spec,ok:=ops[row.origin]
 if !ok||spec.ID!=row.ID||spec.Owner!="child"||spec.Mode!="generated_method"||inst==nil||inst.Origin!=row.origin||
 inst.Decl!=f.Decl||inst.External||inst.Signature==nil||inst.Signature.Recv()==nil||p.Function(f.Symbol)!=f||
 q.archiveCutObservation.seen[f.Instance]!=""||int(f.Receiver)>=len(p.Symbols){return fail("actual selected original generated child declaration")}
 originalSignature,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||originalSignature.Recv()==nil||!types.Identical(originalSignature,inst.Signature)||!types.Identical(originalSignature.Recv().Type(),inst.Signature.Recv().Type()){return fail("actual selected source declaration receiver ABI")}
 recv:=p.Symbols[f.Receiver]
 if recv.ID!=f.Receiver||recv.Object!=originalSignature.Recv()||recv.Kind!=IRSymbolVar||recv.Global||recv.External||
 recv.Type==0||int(recv.Type)>=len(p.Types)||kind(p.Types[recv.Type].Go)!=3||!types.Identical(p.Types[recv.Type].Go,inst.Signature.Recv().Type()){
  return fail("actual direct concrete child receiver formal identity")
 }
 var view *typedIROwnedSingleViewSource
 var site *typedIROwnedArchivedSingleViewSite
 seen:=0;unobservedForward:=false
 for _,obs:=range views.Observations{
  if obs.Proof==nil||obs.Status!="checked_source_only"{return fail("actual complete checked combined view source roster")}
  src:=obs.Proof
  if src.program!=source||src.forward!=inst.Origin&&src.copyMethod!=inst.Origin{continue}
  for _,proof:=range proofs{
   if proof==nil||proof.Policy!="combined-source-and-ir-nil-copy-checked-observer-no-execution"||
    proof.combinedProgram!=p||proof.combinedSource!=source||proof.combinedBindings!=b{continue}
   chosen:=proof.CopyViewSite;unobserved:=false
   if src.forward==inst.Origin{
    chosen=proof.ForwardSite
    if chosen==nil&&proof.CopyViewSite!=nil&&proof.CopyViewSite.Declaration==src.View.ID{
     // A required concrete interface table method can be generated
     // even when the current original observer never calls it. Prove
     // its real source forward return/receiver separately; do not
     // fabricate a caller observer in the observed copy proof.
     copyInstance:=q.Instance(proof.CopyViewSite.Instance)
     if copyInstance!=nil&&copyInstance.Origin==src.copyMethod{
      var err error
      chosen,err=typedIROwnedArchivedCombinedUnobservedForwardSite(source,b,f,src,proof)
      if err!=nil{return out,err};unobserved=true
     }
    }
   }
   if chosen==nil||chosen.Instance!=f.Instance||chosen.Declaration!=src.View.ID{continue}
   seen++;view=src;site=chosen;unobservedForward=unobserved
  }
 }
 if seen!=1||view==nil||site==nil{return fail("unique same actual direct generated child view/copy site")}
 call:=view.copyViewCall;if inst.Origin==view.forward{call=view.forwardViewCall}
 if call==nil||source.SpanNode(call)!=site.Span{return fail("actual original physical direct view call")}
 if site.Block==0||int(site.Block)>=len(f.Blocks)||site.Instruction<0||site.Instruction>=len(f.Blocks[site.Block].Instrs){return fail("actual direct view call location")}
 if err:=typedIROwnedArchivedDirectViewDispatchScope(p,b,view,f,site.Block,site.Instruction,call,site.Declaration,true);err!=nil{return out,err}
 direct:=f.Blocks[site.Block].Instrs[site.Instruction]
 method,methodBlock,methodIndex,ok:=typedIRManualMethodValueProducer(f,direct.Callee)
 if !ok||methodBlock!=site.Block||methodIndex>=site.Instruction||len(method.Inputs)!=1{return fail("actual selected MethodRef receiver sample")}
 sampled:=method.Inputs[0]
 at,load,ok:=typedIRManualResourceProducer(f,sampled)
 if !ok||load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||load.Results[0]!=sampled||
  load.Places[0]==0||int(load.Places[0])>=len(f.Places){return fail("actual sole receiver load")}
 receiverPlace:=load.Places[0]
 typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
  for _,id:=range group{
   if id==0||id==f.Receiver||int(id)>=len(p.Symbols){return fail("unexpected resource receiver storage role")}
   t:=typeAt(p.Symbols[id].Type);if t==nil||nested(t,map[types.Type]bool{}){return fail("other local storage contains resource handle")}
  }
 }
 values,places,loads,uses:=0,0,0,0
 for _,v:=range f.Values[1:]{
  t:=typeAt(v.Type);if t==nil{return fail("unknown actual value type")}
  if k:=kind(t);k!=0{if k!=3||v.ID!=sampled{return fail("additional resource-typed SSA value")};values++}else if nested(t,map[types.Type]bool{}){return fail("nested actual resource SSA value")}
 }
 for _,pl:=range f.Places[1:]{
  t:=typeAt(pl.Type);if pl.Kind==IRPlaceBlank&&pl.Type==0{continue}
  if t==nil{return fail("unknown actual place type")}
  if k:=kind(t);k!=0{
   if k!=3||pl.ID!=receiverPlace||pl.Kind!=IRPlaceSymbol||pl.Symbol!=f.Receiver||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail("additional resource-typed place")}
   places++
  }else if nested(t,map[types.Type]bool{}){return fail("nested actual resource place")}
  if pl.Base==sampled||pl.Index==sampled{return fail("sampled child receiver used as projected place")}
 }
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Symbol==f.Receiver||len(i.SelectCases)!=0{return fail("unexpected direct receiver storage or asynchronous operation")}
  for _,pl:=range i.Places{if pl==receiverPlace{if i.Op!=IRLoad||block.ID!=at.block||j!=at.index{return fail("unexpected receiver place use")};loads++}}
  for _,v:=range i.Inputs{if v==sampled{if i.Op!=IRMethodRef||block.ID!=methodBlock||j!=methodIndex{return fail("unexpected actual sampled handle use")};uses++}}
  if i.Callee==sampled{return fail("sampled resource used as callable")}
  for _,v:=range i.Results{if v==sampled&&(i.Op!=IRLoad||block.ID!=at.block||j!=at.index){return fail("redefined sampled receiver")}}
 }}
 for _,block:=range f.Blocks[1:]{for _,v:=range block.Term.Inputs{if v==sampled||v==direct.Callee{return fail("actual concrete receiver/callable escape")}}}
 if values!=1||places!=1||loads!=1||uses!=1{return fail("complete sole original checked receiver place/value/load/use census")}
 status:="actual_generated_concrete_child_direct_view_receiver_reference"
 if unobservedForward{status="actual_unobserved_generated_concrete_child_forward_receiver_reference"}
 return typedIROwnedV11EntryHandleCall{row.ID,site.Span,site.Declaration,status},nil
}


func typedIROwnedArchivedCombinedUnobservedForwardSite(source *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
 view *typedIROwnedSingleViewSource,proof *typedIROwnedArchivedSingleViewIRProof)(*typedIROwnedArchivedSingleViewSite,error){
 fail:=func(detail string)(*typedIROwnedArchivedSingleViewSite,error){return nil,fmt.Errorf("unproved actual unobserved generated child forward body: %s",detail)}
 if source==nil||b==nil||b.Program==nil||!typedIROwnedArchivedCombinedIRScope(b.Program,b,source)||f==nil||view==nil||view.program!=source||
 view.forward==nil||view.forwardViewCall==nil||view.copyMethod==nil||view.view==nil||
 proof==nil||proof.Policy!="combined-source-and-ir-nil-copy-checked-observer-no-execution"||
 proof.combinedSource!=source||proof.combinedBindings!=b||proof.combinedProgram!=b.Program||proof.ForwardSite!=nil||
 proof.CopyViewSite==nil||proof.CopyAppendSite==nil||proof.CopyViewSite.Instance!=proof.CopyAppendSite.Instance||
 proof.CopyViewSite.Declaration!=view.View.ID{return fail("same actual combined selected source pair/observed Copy proof")}
 p,q:=b.Program,b.Graph
 if q.archiveCutObservation==nil||q.archiveCutObservation.dynamicRoots==nil||q.archiveCutObservation.dynamicRoots.roster==nil{return fail("actual required concrete method table source credential")}
 inst:=q.Instance(f.Instance);copyInstance:=q.Instance(proof.CopyViewSite.Instance)
 if inst==nil||inst.Origin!=view.forward||inst.Decl!=view.Forward.decl||f.Decl!=inst.Decl||
 f.InitOwner||f.Closure!=0||f.Receiver==0||q.archiveCutObservation.seen[f.Instance]!=""||
 copyInstance==nil||copyInstance.Origin!=view.copyMethod||proof.appendFunction==nil||proof.appendFunction.Instance!=copyInstance.ID{
  return fail("actual generated forward and same family observed generated Copy frame")
 }
 demanded:=0
 for _,root:=range q.archiveCutObservation.dynamicRoots.roots{if root.Func==inst.Origin&&len(root.TypeArgs)==0{demanded++}}
 if demanded!=1{return fail("exact unobserved generated forward still demanded by checked concrete method table")}
 for _,call:=range view.Calls{if call.Method==view.Forward.ID{return fail("actual forward caller observer already exists")}}
 for _,refs:=range q.refs{for _,ref:=range refs{
  if ref.Origin==inst.Origin||ref.DynamicInterface&&ref.Origin!=nil&&q.archiveCutObservation.dynamicRoots.roster.byMethod[ref.Origin.Origin()]==inst.Origin{
   return fail("unexpected direct/dynamic actual source reference to unobserved generated forward")
  }
 }}
 span:=source.SpanNode(view.forwardViewCall)
 if span!=view.ForwardCall{return fail("same checked original forward source call span")}
 var chosen *typedIROwnedArchivedSingleViewSite
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Span!=span{continue}
  if chosen!=nil||!typedIROwnedTransientViewOperands(i)||len(i.Results)!=1||
   !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0])){return fail("actual unique forward direct view call result carrier")}
  if e:=typedIROwnedArchivedDirectViewDispatchScope(p,b,view,f,block.ID,j,view.forwardViewCall,view.View.ID,true);e!=nil{return nil,e}
  uses,terms,e:=typedIROwnedArchivedViewValueUses(f,i.Results[0]);if e!=nil{return nil,e}
  if len(uses)!=0||len(terms)!=1||terms[0]!=block.ID||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
   len(block.Term.Inputs)!=1||block.Term.Inputs[0]!=i.Results[0]||j+1!=len(block.Instrs){return fail("actual original forward sole immediate return and value epoch")}
  chosen=&typedIROwnedArchivedSingleViewSite{Declaration:view.View.ID,Instance:f.Instance,Block:block.ID,Instruction:j,Span:i.Span}
 }}
 if chosen==nil{return fail("actual demanded generated forward body lacks direct view return")}
 return chosen,nil
}
