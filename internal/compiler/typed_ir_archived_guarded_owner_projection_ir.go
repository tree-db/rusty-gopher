package compiler

// Actual disposable combined IR observation of the first projected
// owner shape. Rejoin original checked source selections, actual
// terminal field places and bound-method producer chains, exact nil
// short-circuit flow, and no escaping intermediate SSA. This is not a
// renderer, provider grant, omission, or execution credential.
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

type typedIRArchivedOwnerProjectionIRPoint struct{
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Span IRSpan `json:"span"`
}
type typedIRArchivedOwnerProjectionIRCall struct{
 Kind string `json:"kind"`
 Call typedIRArchivedOwnerProjectionIRPoint `json:"actual_projected_call"`
 MethodRef typedIRArchivedOwnerProjectionIRPoint `json:"actual_bound_method"`
 FieldSample typedIRArchivedOwnerProjectionIRPoint `json:"actual_field_sample"`
 OwnerSample typedIRArchivedOwnerProjectionIRPoint `json:"actual_owner_sample"`
 OwnerValue IRValueID `json:"actual_owner_value"`
 FieldValue IRValueID `json:"actual_intermediate_field_value"`
 MethodValue IRValueID `json:"actual_intermediate_method_value"`
 FieldPlace IRPlaceID `json:"actual_field_place"`
 DerefPlace IRPlaceID `json:"actual_owner_deref_place"`
 Results []IRValueID `json:"actual_call_results"`
 Target IRInstanceID `json:"actual_target_instance"`
 TargetSymbol IRSymbolID `json:"actual_target_symbol"`
 originalCall,originalMethod,originalField IRInstr
}
type typedIRArchivedGuardedOwnerProjectionIR struct{
 Status string `json:"status"`
 Load *typedIRArchivedOwnerProjectionIRCall `json:"actual_closed_discriminant_call"`
 Delegate *typedIRArchivedOwnerProjectionIRCall `json:"actual_same_owner_delegate_call"`
 NilBranch IRBlockID `json:"actual_nil_short_circuit_branch"`
 GuardBranch IRBlockID `json:"actual_closed_or_nil_guard_branch"`
 GuardReturn IRBlockID `json:"actual_closed_or_nil_source_return"`
 Bytes *typedIRArchivedGuardedOwnerBytesIRReceipt `json:"actual_bytes_error_tail,omitempty"`
 RendererAuthority bool `json:"renderer_authority"`
 source,program *IRProgram
 bindings *typedIRInstanceBindings
 frame *IRFunction
 checked *typedIRArchivedGuardedOwnerProjectionSource
 nonnil *typedIRArchivedProjectedOwnerNonNilSource
}
type typedIRArchivedOwnerProjectionActualInstr struct{
 b IRBlockID
 i int
 op IRInstr
}
func typedIRArchivedOwnerProjectionPoint(s typedIRArchivedOwnerProjectionActualInstr)typedIRArchivedOwnerProjectionIRPoint{
 return typedIRArchivedOwnerProjectionIRPoint{s.b,s.i,s.op.Span}
}
func typedIRArchivedOwnerProjectionType(p *IRProgram,id IRTypeID)types.Type{
 if p==nil||id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go
}
func typedIRArchivedOwnerProjectionValueType(p *IRProgram,f *IRFunction,id IRValueID)types.Type{
 if f==nil||id==0||int(id)>=len(f.Values){return nil};return typedIRArchivedOwnerProjectionType(p,f.Values[id].Type)
}
func typedIRArchivedOwnerProjectionSame(t,u types.Type)bool{return t!=nil&&u!=nil&&types.Identical(t,u)}

type typedIRArchivedOwnerProjectionUse struct{b IRBlockID;i int;kind string;place IRPlaceID}
func typedIRArchivedOwnerProjectionUses(f *IRFunction,v IRValueID)[]typedIRArchivedOwnerProjectionUse{
 uses:=[]typedIRArchivedOwnerProjectionUse{}
 for _,b:=range f.Blocks[1:]{
  for j,op:=range b.Instrs{
   for _,x:=range op.Inputs{if x==v{uses=append(uses,typedIRArchivedOwnerProjectionUse{b.ID,j,"input",0})}}
   if op.Callee==v{uses=append(uses,typedIRArchivedOwnerProjectionUse{b.ID,j,"callee",0})}
  }
  for _,x:=range b.Term.Inputs{if x==v{uses=append(uses,typedIRArchivedOwnerProjectionUse{b.ID,len(b.Instrs),"term",0})}}
 }
 for _,p:=range f.Places[1:]{
  if p.Base==v{uses=append(uses,typedIRArchivedOwnerProjectionUse{kind:"place_base",place:p.ID})}
  if p.Index==v{uses=append(uses,typedIRArchivedOwnerProjectionUse{kind:"place_index",place:p.ID})}
 }
 return uses
}
func typedIRArchivedOwnerProjectionOneUse(f *IRFunction,v IRValueID,want typedIRArchivedOwnerProjectionUse)bool{
 uses:=typedIRArchivedOwnerProjectionUses(f,v);return len(uses)==1&&uses[0]==want
}

func typedIRArchivedOwnerProjectionIRCallFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,inst *typedIRInstance,
 producers map[IRValueID]typedIRArchivedOwnerProjectionActualInstr,call *ast.CallExpr,fieldExpr *ast.SelectorExpr,field *types.Var,index int,target *types.Func,address bool)(
 *typedIRArchivedOwnerProjectionIRCall,error){
 fail:=func(reason string)(*typedIRArchivedOwnerProjectionIRCall,error){return nil,fmt.Errorf("unproved actual projected owner call IR: %s",reason)}
 if f==nil||inst==nil||call==nil||fieldExpr==nil||field==nil||target==nil||inst.Package==nil||inst.Package.Info==nil{return fail("actual source call/field and original generated frame")}
 info:=inst.Package.Info
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun);methodExpr,methodOK:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok||!methodOK||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin!=target||ref.Instance==0||ref.Closure!=0||
 ref.ReceiverBase!=fieldExpr||ref.Selection!=info.Selections[methodExpr]||len(ref.ReceiverPath)!=0||
 !typedIRArchivedOwnerProjectionSame(ref.ReceiverType,field.Type())||!typedIRArchivedOwnerProjectionSame(ref.DeclaredReceiver,target.Type().(*types.Signature).Recv().Type()){
  return fail("exact ordinary bound method source resolution; no native/indirect/alternate path")
 }
 targetInst:=b.Graph.Instance(ref.Instance);sym:=b.functions[ref.Instance]
 if targetInst==nil||targetInst.Origin!=target||sym==0||int(sym)>=len(p.Symbols)||targetInst.External!=address{return fail("actual selected external closed method or local projected method instance")}
 if b.Graph.archiveCutObservation!=nil&&b.Graph.archiveCutObservation.seen[ref.Instance]!=""{return fail("projected method cannot be a hand-cut shell")}
 if !address{
  reached:=p.Function(sym)
  if reached==nil||reached.Instance!=ref.Instance||reached.InitOwner||reached.Closure!=0||reached.ManualAdapter!=0||
   reached.Decl!=targetInst.Decl||reached.Body==nil||reached.Decl==nil||reached.Body!=reached.Decl.Body{return fail("actual generated original projected child frame")}
 }
 span:=source.SpanNode(call);methodSpan:=source.SpanNode(call.Fun)
 var actual typedIRArchivedOwnerProjectionActualInstr;found:=0
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRCall&&i.Span==span{
  actual=typedIRArchivedOwnerProjectionActualInstr{block.ID,j,i};found++
 }}}
 op:=actual.op
 if found!=1||op.Callee==0||op.Symbol!=0||op.Instance!=0||op.Receiver!=IRReceiverNone||op.Closure!=0||len(op.FieldPath)!=0||
 len(op.Places)!=0||op.Spread||op.Ellipsis||len(op.SelectCases)!=0||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),ref.Signature)||
 len(op.Inputs)!=len(call.Args)||len(op.Results)!=ref.Signature.Results().Len(){return fail("unique actual ordinary immediate bound method call")}
 for i,v:=range op.Results{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),ref.Signature.Results().At(i).Type()){return fail("actual exact declared result carriers")}}
 method,ok:=producers[op.Callee];m:=method.op
 if !ok||method.b!=actual.b||method.i>=actual.i||m.Op!=IRMethodRef||m.Span!=methodSpan||m.Instance!=ref.Instance||m.Symbol!=sym||
 m.Receiver!=irCallableReceiverMode(ref.ReceiverMode)||m.Callee!=0||m.Closure!=0||m.DeclaringReceiver!=0||len(m.FieldPath)!=0||
 len(m.Results)!=1||m.Results[0]!=op.Callee||len(m.Inputs)!=1||len(m.Places)!=0||
 !typedIRArchivedOwnerProjectionOneUse(f,op.Callee,typedIRArchivedOwnerProjectionUse{actual.b,actual.i,"callee",0}){
  return fail("exact sole current MethodRef producer and immediate use")
 }
 fieldValue:=m.Inputs[0];sample,ok:=producers[fieldValue];fs:=sample.op
 want:=IRLoad;if address{want=IRAddress}
 if !ok||sample.b!=method.b||sample.i>=method.i||fs.Op!=want||fs.Span!=methodSpan||len(fs.Results)!=1||fs.Results[0]!=fieldValue||
 len(fs.Places)!=1||len(fs.Inputs)!=0||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,fieldValue),ref.DeclaredReceiver)||
 !typedIRArchivedOwnerProjectionOneUse(f,fieldValue,typedIRArchivedOwnerProjectionUse{method.b,method.i,"input",0}){
  return fail("sole actual projected field address/load sampled for this MethodRef")
 }
 place:=fs.Places[0]
 if place==0||int(place)>=len(f.Places){return fail("actual projected field place index")}
 fp:=f.Places[place]
 if fp.Kind!=IRPlaceField||fp.Parent==0||int(fp.Parent)>=len(f.Places)||fp.Base!=0||fp.Index!=0||fp.Symbol!=0||
 len(fp.Field)!=1||fp.Field[0]!=index||fp.Span!=source.SpanNode(fieldExpr)||
 !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,fp.Type),field.Type()){return fail("exact checked terminal owner field descriptor and original field index")}
 dp:=f.Places[fp.Parent]
 if dp.Kind!=IRPlaceDeref||dp.Base==0||dp.Parent!=0||dp.Index!=0||dp.Symbol!=0||len(dp.Field)!=0||dp.Span!=fp.Span{return fail("exact sampled terminal owner dereference place")}
 ownerValue:=dp.Base;owner,ok:=producers[ownerValue];ol:=owner.op
 if !ok||owner.b!=sample.b||owner.i>=sample.i||ol.Op!=IRLoad||len(ol.Places)!=1||len(ol.Results)!=1||ol.Results[0]!=ownerValue||len(ol.Inputs)!=0||
 ol.Span!=source.SpanNode(fieldExpr.X)||!typedIRArchivedOwnerProjectionOneUse(f,ownerValue,typedIRArchivedOwnerProjectionUse{kind:"place_base",place:fp.Parent}){
  return fail("actual sole owner receiver sample")
 }
 oslot:=ol.Places[0];if oslot==0||int(oslot)>=len(f.Places)||f.Receiver==0||int(f.Receiver)>=len(p.Symbols){return fail("actual checked original receiver slot")}
 slot:=f.Places[oslot]
 if inst.Signature==nil{return fail("actual concrete source signature")}
 recv:=inst.Signature.Recv()
 if recv==nil||p.Symbols[f.Receiver].Object!=recv||slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Receiver||slot.Parent!=0||slot.Base!=0||slot.Index!=0||
 !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,slot.Type),recv.Type())||
 !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,ownerValue),recv.Type()){return fail("same actual receiver pointer symbol and value")}
 ptr,ok:=types.Unalias(recv.Type()).(*types.Pointer)
 if !ok||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,dp.Type),ptr.Elem()){return fail("actual private terminal owner type")}
 for _,x:=range f.Places[1:]{if x.Parent==place||x.Parent==fp.Parent&&x.ID!=place{return fail("projected terminal place has extra aggregate use")}}
 count:=0
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{for _,x:=range i.Places{
  if x==fp.Parent{return fail("terminal owner dereference sampled independently")}
  if x==place{if block.ID!=sample.b||j!=sample.i{return fail("projected field place has another use")};count++}
 }}}
 if count!=1{return fail("exact sole projected field place sampling")}
 // Between sample and immediate actual call the only allowed operations
 // are the exact MethodRef and original formal reads. Thus callback
 // formation is not moved across any evaluation effect.
 for i:=sample.i+1;i<actual.i;i++{
  instr:=f.Blocks[actual.b].Instrs[i]
  if i==method.i{continue}
  if instr.Op!=IRLoad||len(instr.Places)!=1||len(instr.Results)!=1||len(instr.Inputs)!=0{return fail("unsupported intervening effect in projected method call")}
  matched:=false
  for j,arg:=range op.Inputs{
   if arg!=instr.Results[0]{continue}
   if j>=len(f.Params)||instr.Places[0]==0||int(instr.Places[0])>=len(f.Places)||f.Places[instr.Places[0]].Kind!=IRPlaceSymbol||
    f.Places[instr.Places[0]].Symbol!=f.Params[j]||instr.Span!=source.SpanNode(call.Args[j]){return fail("actual original simple forwarded formal sample")}
   if !typedIRArchivedOwnerProjectionOneUse(f,arg,typedIRArchivedOwnerProjectionUse{actual.b,actual.i,"input",0}){return fail("forwarded formal sampled value escapes")}
   matched=true
  }
  if !matched{return fail("unrelated extra argument evaluation")}
 }
 for _,arg:=range op.Inputs{d,ok:=producers[arg];if !ok||d.b!=actual.b||d.i<=method.i||d.i>=actual.i{return fail("actual ordered formal samples after direct receiver formation")}}
 kind:="same_owner_projected_child_method";if address{kind="source_closed_discriminant_method"}
 return &typedIRArchivedOwnerProjectionIRCall{Kind:kind,Call:typedIRArchivedOwnerProjectionPoint(actual),MethodRef:typedIRArchivedOwnerProjectionPoint(method),FieldSample:typedIRArchivedOwnerProjectionPoint(sample),
 OwnerSample:typedIRArchivedOwnerProjectionPoint(owner),OwnerValue:ownerValue,FieldValue:fieldValue,MethodValue:op.Callee,FieldPlace:place,DerefPlace:fp.Parent,
 Results:append([]IRValueID(nil),op.Results...),Target:ref.Instance,TargetSymbol:sym,originalCall:op,originalMethod:m,originalField:fs},nil
}

func typedIRArchivedGuardedOwnerProjectionIRFor(source *IRProgram,entry *typedIROwnedV11EntryIRReport,checked *typedIRArchivedGuardedOwnerProjectionSource,
 nonnil *typedIRArchivedProjectedOwnerNonNilSource)(*typedIRArchivedGuardedOwnerProjectionIR,error){
 fail:=func(reason string)(*typedIRArchivedGuardedOwnerProjectionIR,error){return nil,fmt.Errorf("unproved actual guarded owner projection IR: %s",reason)}
 if source==nil||entry==nil||entry.Status!="complete_combined_cfg_observation_not_execution"||entry.scratch==nil||entry.bindings==nil||
 !typedIROwnedArchivedCombinedIRScope(entry.scratch,entry.bindings,source){return fail("same actual combined source registry")}
 return typedIRArchivedGuardedOwnerProjectionIRCore(source,entry.scratch,entry.bindings,checked,nonnil,false)
}

// Shared actual CFG proof. Ordinary neutral observation is distinct
// from the archived source cut; it may have no archive credential and
// does not suppress the selected lower source body during graph build.
func typedIRArchivedGuardedOwnerBytesProjectionIRFor(source *IRProgram,entry *typedIROwnedV11EntryIRReport,checked *typedIRArchivedGuardedOwnerProjectionSource,nonnil *typedIRArchivedProjectedOwnerNonNilSource)(*typedIRArchivedGuardedOwnerProjectionIR,error){
 if source==nil||entry==nil||entry.Status!="complete_combined_cfg_observation_not_execution"||entry.scratch==nil||entry.bindings==nil||
 !typedIROwnedArchivedCombinedIRScope(entry.scratch,entry.bindings,source){return nil,fmt.Errorf("unproved actual guarded owner bytes projection IR: same actual combined source registry")}
 return typedIRArchivedGuardedOwnerProjectionIRCore(source,entry.scratch,entry.bindings,checked,nonnil,false,true)
}
func typedIRArchivedGuardedOwnerProjectionIRCore(source,p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedGuardedOwnerProjectionSource,
 nonnil *typedIRArchivedProjectedOwnerNonNilSource,neutral bool,bytesProjected ...bool)(*typedIRArchivedGuardedOwnerProjectionIR,error){
 fail:=func(reason string)(*typedIRArchivedGuardedOwnerProjectionIR,error){return nil,fmt.Errorf("unproved actual guarded owner projection IR: %s",reason)}
 if source==nil||p==nil||b==nil||b.Program!=p||checked==nil||checked.source!=source||checked.shape==nil||checked.SourceGuard==nil||checked.guardContract==nil||
 nonnil==nil||nonnil.source!=source||nonnil.projection!=checked||nonnil.OwnershipAuthority||checked.OwnershipAuthority{return fail("same checked source-only field/non-nil facts")}
 if len(bytesProjected)>1||len(bytesProjected)==1&&!bytesProjected[0]{return fail("distinct explicit checked bytes CFG profile")}
 isBytes:=len(bytesProjected)==1
 if isBytes!=(checked.bytesShape!=nil)||isBytes!=(checked.BytesDelegation!=nil){return fail("same exact selected bool or bytes source shape")}
 q:=b.Graph
 if q==nil||q.expanded!=len(q.instances){return fail("complete actual source registry")}
 if neutral{
  if checked.Status!="actual_neutral_guarded_owner_projection_source_candidate_no_authority"||nonnil.Status!="actual_neutral_projected_owner_non_nil_field_source_only"{return fail("exact neutral source-only credentials")}
  if source!=p||q.archiveCutObservation!=nil||q.manualPlan!=nil||(q.selectedSourceProgram!=nil&&q.selectedSourceProgram!=source)||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil{return fail("ordinary neutral source and graph only")}
 }else if checked.Status!="actual_original_guarded_owner_projection_source_candidate_no_authority"||nonnil.Status!="actual_original_projected_owner_non_nil_field_source_only"||q.selectedSourceProgram!=source||q.archiveCutObservation==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source){return fail("same complete actual combined registry")}
 ids:=q.byOrigin[checked.guardContract.Origin]
 if len(ids)!=1{return fail("unique actual original guarded generated body")}
 id:=ids[0];f:=p.Function(b.functions[id]);inst:=q.Instance(id)
 if f==nil||inst==nil||inst.External||q.archiveCutObservation!=nil&&q.archiveCutObservation.seen[id]!=""||f.Decl!=checked.guardContract.Declaration.decl||f.Body!=f.Decl.Body||
 f.InitOwner||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.ManualAdapter!=0{return fail("actual original generated guarded owner frame")}
 if err:=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
 producers:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if len(i.SelectCases)!=0||i.SelectDefault{return fail("unmodeled selected operation")}
  for _,v:=range i.Results{if v==0||producers[v].b!=0{return fail("unique actual SSA producer")};producers[v]=typedIRArchivedOwnerProjectionActualInstr{block.ID,j,i}}
 }}
 loadCall:=checked.SourceGuard.Load.call;loadMethod,ok:=ast.Unparen(loadCall.Fun).(*ast.SelectorExpr)
 if !ok{return fail("actual checked closed method selector")};loadField,ok:=ast.Unparen(loadMethod.X).(*ast.SelectorExpr);if !ok{return fail("actual checked closed field selector")}
 load,err:=typedIRArchivedOwnerProjectionIRCallFor(source,p,b,f,inst,producers,loadCall,loadField,checked.SourceGuard.Closed.variable,checked.SourceGuard.Closed.Index,checked.SourceGuard.Load.origin,true)
 if err!=nil{return nil,err}
 delegate,err:=typedIRArchivedOwnerProjectionIRCallFor(source,p,b,f,inst,producers,checked.shape.call,checked.shape.fieldExpr,checked.shape.field,checked.shape.index,checked.shape.method,false)
 if err!=nil{return nil,err}
 // These are the only terminal field and address chains in the
 // original generated owner frame. The distinct bytes tail has an
 // independently exact canonical error operation and local result slots.
 for _,place:=range f.Places[1:]{switch place.Kind{
 case IRPlaceField:if place.ID!=load.FieldPlace&&place.ID!=delegate.FieldPlace{return fail("additional projected field place")}
 case IRPlaceDeref:if place.ID!=load.DerefPlace&&place.ID!=delegate.DerefPlace{return fail("additional terminal dereference")}
 case IRPlaceIndex:return fail("unexpected aggregate projection")
 }}
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{switch i.Op{
 case IRCall:if (block.ID!=load.Call.Block||j!=load.Call.Instruction)&&(block.ID!=delegate.Call.Block||j!=delegate.Call.Instruction)&&(!isBytes||i.Span!=source.SpanNode(checked.bytesShape.missingCall)){return fail("additional actual call")}
 case IRMethodRef:if (block.ID!=load.MethodRef.Block||j!=load.MethodRef.Instruction)&&(block.ID!=delegate.MethodRef.Block||j!=delegate.MethodRef.Instruction){return fail("additional bound method")}
 case IRAddress:if block.ID!=load.FieldSample.Block||j!=load.FieldSample.Instruction{return fail("additional address escape")}
 case IRDefer,IRMakeClosure,IRCallInterface,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return fail("unexpected resource escape/effect")
 }}}
 guard:=checked.SourceGuard.guard;cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
 if !ok||cond.Op!=token.LOR{return fail("actual source short-circuit expression")}
 nilSpan:=source.SpanNode(cond.X);orSpan:=source.SpanNode(cond)
 var nilPoint typedIRArchivedOwnerProjectionActualInstr;found:=0
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRIsNil&&i.Token==token.EQL&&i.Span==nilSpan{nilPoint=typedIRArchivedOwnerProjectionActualInstr{block.ID,j,i};found++}
 }}
 if found!=1||nilPoint.b!=f.Entry||len(nilPoint.op.Inputs)!=1||len(nilPoint.op.Results)!=1{return fail("unique actual original nil test")}
 nilInput:=nilPoint.op.Inputs[0];sample,ok:=producers[nilInput]
 if !ok||sample.b!=nilPoint.b||sample.i>=nilPoint.i||sample.op.Op!=IRLoad||len(sample.op.Places)!=1||!typedIRArchivedOwnerProjectionOneUse(f,nilInput,typedIRArchivedOwnerProjectionUse{nilPoint.b,nilPoint.i,"input",0})||
 sample.op.Places[0]==0||int(sample.op.Places[0])>=len(f.Places)||f.Places[sample.op.Places[0]].Kind!=IRPlaceSymbol||
 f.Places[sample.op.Places[0]].Symbol!=f.Receiver{return fail("actual same checked owner nil-tested receiver")}
 term:=f.Blocks[nilPoint.b].Term;left:=nilPoint.op.Results[0]
 if term.Kind!=IRBranch||term.Span!=orSpan||!reflect.DeepEqual(term.Inputs,[]IRValueID{left})||len(term.Targets)!=2||
 term.Targets[1]!=load.Call.Block{return fail("actual nil true skips closed field, false enters exact Load")}
 skip,rhs:=term.Targets[0],term.Targets[1]
 if skip==0||int(skip)>=len(f.Blocks)||rhs==0||int(rhs)>=len(f.Blocks)||skip==rhs{return fail("actual short-circuit branch identities")}
 pred:=map[IRBlockID][]IRBlockID{}
 for _,block:=range f.Blocks[1:]{for _,target:=range block.Term.Targets{pred[target]=append(pred[target],block.ID)}}
 exactly:=func(id IRBlockID,expected ...IRBlockID)bool{
  actual:=pred[id];if len(actual)!=len(expected){return false}
  used:=map[IRBlockID]bool{}
  for _,x:=range actual{if used[x]{return false};used[x]=true}
  for _,x:=range expected{if !used[x]{return false}}
  return true
 }
 if len(pred[nilPoint.b])!=0||!exactly(skip,nilPoint.b)||!exactly(rhs,nilPoint.b){return fail("no alternate actual source path bypasses the nil guard")}
 leftBlock,rightBlock:=f.Blocks[skip],f.Blocks[rhs]
 if leftBlock.Term.Kind!=IRJump||rightBlock.Term.Kind!=IRJump||len(leftBlock.Term.Targets)!=1||len(rightBlock.Term.Targets)!=1||
 leftBlock.Term.Targets[0]!=rightBlock.Term.Targets[0]||len(leftBlock.Instrs)!=1||len(load.Results)!=1{return fail("actual short-circuit common result join")}
 tempStore:=leftBlock.Instrs[0]
 if tempStore.Op!=IRStore||tempStore.Span!=orSpan||!reflect.DeepEqual(tempStore.Inputs,[]IRValueID{left})||len(tempStore.Places)!=1||
 tempStore.Places[0]==0||int(tempStore.Places[0])>=len(f.Places)||f.Places[tempStore.Places[0]].Kind!=IRPlaceSymbol{return fail("exact nil-branch temporary store")}
 if load.Call.Instruction+1>=len(rightBlock.Instrs){return fail("actual closed result temporary store")}
 rightStore:=rightBlock.Instrs[load.Call.Instruction+1]
 if load.Call.Instruction+2!=len(rightBlock.Instrs)||rightStore.Op!=IRStore||rightStore.Span!=orSpan||!reflect.DeepEqual(rightStore.Places,tempStore.Places)||!reflect.DeepEqual(rightStore.Inputs,load.Results)||
 !typedIRArchivedOwnerProjectionOneUse(f,load.Results[0],typedIRArchivedOwnerProjectionUse{rhs,load.Call.Instruction+1,"input",0}){return fail("actual closed result rejoins same OR temp")}
 leftUses:=typedIRArchivedOwnerProjectionUses(f,left);wantedLeft:=map[typedIRArchivedOwnerProjectionUse]bool{{nilPoint.b,len(f.Blocks[nilPoint.b].Instrs),"term",0}:true,{skip,0,"input",0}:true}
 if len(leftUses)!=2{return fail("actual nil result only controls branch and skip store")}
 for _,use:=range leftUses{if !wantedLeft[use]{return fail("unexpected actual nil test result use")};delete(wantedLeft,use)}
 if len(wantedLeft)!=0{return fail("complete actual nil test result census")}
 done:=leftBlock.Term.Targets[0];if done==0||int(done)>=len(f.Blocks)||!exactly(done,skip,rhs){return fail("actual OR result block without bypass")}
 joined:=f.Blocks[done]
 if len(joined.Instrs)!=1||joined.Instrs[0].Op!=IRLoad||joined.Instrs[0].Span!=orSpan||!reflect.DeepEqual(joined.Instrs[0].Places,tempStore.Places)||len(joined.Instrs[0].Results)!=1||
 joined.Term.Kind!=IRBranch||joined.Term.Span!=source.SpanNode(guard)||!reflect.DeepEqual(joined.Term.Inputs,joined.Instrs[0].Results)||len(joined.Term.Targets)!=2{
  return fail("actual joined nil-or-closed test controls original terminating guard")
 }
 if !typedIRArchivedOwnerProjectionOneUse(f,joined.Instrs[0].Results[0],typedIRArchivedOwnerProjectionUse{done,len(joined.Instrs),"term",0}){return fail("actual joined guard boolean only controls the original if")}
 yes,no:=joined.Term.Targets[0],joined.Term.Targets[1]
 if yes==0||no==0||int(yes)>=len(f.Blocks)||int(no)>=len(f.Blocks)||yes==no||!exactly(yes,done)||!exactly(no,done){return fail("actual guard branch destinations without bypass")}
 guardReturn:=f.Blocks[yes].Term;originalReturn:=guard.Body.List[0]
 if guardReturn.Kind!=IRReturn||guardReturn.UseResultSlots||guardReturn.Span!=source.SpanNode(originalReturn)||len(guardReturn.Inputs)!=2{return fail("actual original source guard returns without projected method")}
 zero,zok:=producers[guardReturn.Inputs[0]];root,rok:=producers[guardReturn.Inputs[1]]
 if !zok||zero.b!=yes||!rok||root.b!=yes||root.op.Op!=IRLoad||len(root.op.Places)!=1||root.op.Places[0]==0||int(root.op.Places[0])>=len(f.Places){return fail("actual zero result and source error root result")}
 if isBytes{if zero.op.Op!=IRZero||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,guardReturn.Inputs[0]),types.NewSlice(types.Typ[types.Uint8])){return fail("actual nil slice guard result")}}else if zero.op.Op!=IRConst||zero.op.Constant==nil||zero.op.Constant.Kind()!=constant.Bool||constant.BoolVal(zero.op.Constant){return fail("actual zero bool guard result")}
 rootPlace:=f.Places[root.op.Places[0]]
 if !typedIRArchivedOwnerProjectionOneUse(f,guardReturn.Inputs[0],typedIRArchivedOwnerProjectionUse{yes,len(f.Blocks[yes].Instrs),"term",0})||
 !typedIRArchivedOwnerProjectionOneUse(f,guardReturn.Inputs[1],typedIRArchivedOwnerProjectionUse{yes,len(f.Blocks[yes].Instrs),"term",0}){return fail("actual guard return values do not escape")}
 if rootPlace.Kind!=IRPlaceSymbol||rootPlace.Symbol==0||int(rootPlace.Symbol)>=len(p.Symbols)||!p.Symbols[rootPlace.Symbol].Global||p.Symbols[rootPlace.Symbol].Object!=checked.SourceGuard.errorRoot{return fail("actual exact original closed source error root identity")}
 // Follow only the false guard path to the unique forwarded result;
 // any intervening branching/effect is deliberately out of scope.
 seen:=map[IRBlockID]bool{}
 for no!=delegate.Call.Block{
  if seen[no]||no==0||int(no)>=len(f.Blocks)||len(f.Blocks[no].Instrs)!=0||f.Blocks[no].Term.Kind!=IRJump||len(f.Blocks[no].Term.Targets)!=1{return fail("actual guard-false-only direct continuation")}
  seen[no]=true;next:=f.Blocks[no].Term.Targets[0];if !exactly(next,no){return fail("alternate actual projected continuation predecessor")};no=next
 }
 var bytesReceipt *typedIRArchivedGuardedOwnerBytesIRReceipt
 var bytesPoints []typedIRArchivedOwnerProjectionActualInstr
 if isBytes{bytesReceipt,bytesPoints,err=typedIRArchivedGuardedOwnerBytesTailIRFor(source,p,b,f,inst,checked.bytesShape,delegate,producers,pred);if err!=nil{return nil,err}}else{
  final:=f.Blocks[delegate.Call.Block].Term
  if final.Kind!=IRReturn||final.UseResultSlots||final.Span!=source.SpanNode(checked.shape.returns)||!reflect.DeepEqual(final.Inputs,delegate.Results)||delegate.Call.Instruction+1!=len(f.Blocks[delegate.Call.Block].Instrs){return fail("actual original immediate projected method result return")}
  for _,v:=range delegate.Results{if !typedIRArchivedOwnerProjectionOneUse(f,v,typedIRArchivedOwnerProjectionUse{delegate.Call.Block,len(f.Blocks[delegate.Call.Block].Instrs),"term",0}){return fail("actual delegated result has alternate SSA consumer")}}
 }
 // Account for every actual remaining instruction in this first narrow
 // source profile, not just the projected chains. The common
 // temp is initialized once by ordinary declare/zero/store; no other
 // stores, calls, allocation, conversion or side effects are admitted.
 type point struct{block IRBlockID;index int}
 expected:=map[point]bool{}
 add:=func(block IRBlockID,index int){expected[point{block,index}]=true}
 for _,proof:=range []*typedIRArchivedOwnerProjectionIRCall{load,delegate}{
  for _,site:=range []typedIRArchivedOwnerProjectionIRPoint{proof.OwnerSample,proof.FieldSample,proof.MethodRef,proof.Call}{add(site.Block,site.Instruction)}
  call:=f.Blocks[proof.Call.Block].Instrs[proof.Call.Instruction]
  for _,v:=range call.Inputs{d:=producers[v];add(d.b,d.i)}
 }
 for _,site:=range []typedIRArchivedOwnerProjectionActualInstr{sample,nilPoint,zero,root}{add(site.b,site.i)}
 add(skip,0);add(rhs,load.Call.Instruction+1);add(done,0)
 for _,site:=range bytesPoints{add(site.b,site.i)}
 tempSymbol:=f.Places[tempStore.Places[0]].Symbol
 if tempSymbol==0||int(tempSymbol)>=len(p.Symbols)||p.Symbols[tempSymbol].Global{return fail("actual local short-circuit temporary symbol")}
 declared,zeroed,initialized:=-1,-1,-1
 for j,op:=range f.Blocks[nilPoint.b].Instrs{
  if expected[point{nilPoint.b,j}]{continue}
  switch op.Op{
  case IRDeclare:
   if declared!=-1||op.Symbol!=tempSymbol||op.Span!=orSpan||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),types.Typ[types.Bool]){return fail("unexpected original local declaration")}
   declared=j
  case IRZero:
   if zeroed!=-1||len(op.Results)!=1||op.Span!=orSpan||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,op.Results[0]),types.Typ[types.Bool]){return fail("unexpected original temporary zero")}
   zeroed=j
  case IRStore:
   if initialized!=-1||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||f.Places[op.Places[0]].Kind!=IRPlaceSymbol||
    f.Places[op.Places[0]].Symbol!=tempSymbol||len(op.Inputs)!=1||op.Span!=orSpan{return fail("unexpected original temporary initialization")}
   initialized=j
  default:return fail("unaccounted original instruction before guard branch")
  }
 }
 if declared<0||zeroed<=declared||initialized<=zeroed{return fail("actual ordinary zero-initialized short-circuit temporary")}
 zeroValue:=f.Blocks[nilPoint.b].Instrs[zeroed].Results[0];init:=f.Blocks[nilPoint.b].Instrs[initialized]
 if !reflect.DeepEqual(init.Inputs,[]IRValueID{zeroValue})||!typedIRArchivedOwnerProjectionOneUse(f,zeroValue,typedIRArchivedOwnerProjectionUse{nilPoint.b,initialized,"input",0}){return fail("same actual temporary zero initialization")}
 add(nilPoint.b,declared);add(nilPoint.b,zeroed);add(nilPoint.b,initialized)
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  if !expected[point{block.ID,j}]{return fail(fmt.Sprintf("unaccounted actual original instruction %d/%d",block.ID,j))}
 }}
 status:="actual_guarded_owner_projection_ir_only_no_renderer_authority";if isBytes{status="actual_guarded_owner_bytes_projection_ir_only_no_renderer_authority"}
 return &typedIRArchivedGuardedOwnerProjectionIR{Status:status,Load:load,Delegate:delegate,NilBranch:nilPoint.b,GuardBranch:done,GuardReturn:yes,Bytes:bytesReceipt,
 source:source,program:p,bindings:b,frame:f,checked:checked,nonnil:nonnil},nil
}
