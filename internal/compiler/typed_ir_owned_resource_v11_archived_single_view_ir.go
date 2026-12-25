package compiler

// Explicit archived single-result view/copy proof over actual reached frames.
// It cannot admit any operation: the final resource/dispatch binder supplies
// all concrete method and consumer identity/ownership proof and discharges
// every source site outside the checked observer. No default grant exists.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

type typedIROwnedArchivedViewOutsideDischarge func(*IRProgram,*typedIRInstanceBindings,typedIROwnedSingleViewOutsideUse)error
type typedIROwnedArchivedReadonlyConsumerIR func(*IRProgram,*typedIRInstanceBindings,*IRFunction,*types.Func,*types.Var,*typedIROwnedSingleViewSource)error

type typedIROwnedArchivedSingleViewSite struct {
 Declaration string `json:"declaration"`
 Instance IRInstanceID `json:"instance"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Span IRSpan `json:"span"`
}
type typedIROwnedArchivedSingleViewIRProof struct {
 Policy string `json:"policy"`
 ObserverSites []typedIROwnedArchivedSingleViewSite `json:"observer_sites"`
 ConsumerSites []typedIROwnedArchivedSingleViewSite `json:"consumer_sites"`
 OutsideDischarged int `json:"outside_discharged"`
 OutsideEntryOnlyUnentered int `json:"outside_entry_only_unentered,omitempty"`
 OutsideCombinedUnentered int `json:"outside_combined_unentered,omitempty"`
 combinedProgram *IRProgram
 combinedSource *IRProgram
 combinedBindings *typedIRInstanceBindings
 ForwardSite *typedIROwnedArchivedSingleViewSite `json:"forward_site,omitempty"`
 CopyViewSite *typedIROwnedArchivedSingleViewSite `json:"copy_view_site,omitempty"`
 CopyAppendSite *typedIROwnedArchivedSingleViewSite `json:"copy_append_site,omitempty"`
 appendFunction *IRFunction
 appendInstruction IRInstr
}
func (r *typedIROwnedArchivedSingleViewIRProof) matchesNilCopyAppend(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
 return r!=nil&&r.Policy=="actual-source-and-ir-nil-copy-checked-observer"&&r.CopyAppendSite!=nil&&f!=nil&&r.appendFunction==f&&
 r.CopyAppendSite.Instance==f.Instance&&r.CopyAppendSite.Block==block&&r.CopyAppendSite.Instruction==index&&r.CopyAppendSite.Span==i.Span&&
 i.Op==IRAppend&&i.Spread&&reflect.DeepEqual(r.appendInstruction,typedIROwnedTransientCopyCloneInstruction(i))
}
func typedIROwnedArchivedSingleViewIRFence(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 dispatch typedIROwnedTransientDispatchProof,readonly typedIROwnedArchivedReadonlyConsumerIR,discharge typedIROwnedArchivedViewOutsideDischarge)(*typedIROwnedArchivedSingleViewIRProof,error){
 return typedIROwnedArchivedSingleViewIRCore(p,b,source,dispatch,readonly,discharge,false)
}

// Entry-only observation deliberately returns a distinct policy. Its proof
// cannot match executable append rendering or discharge startup source.
func typedIROwnedArchivedSingleViewIREntryObservation(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 dispatch typedIROwnedTransientDispatchProof)(*typedIROwnedArchivedSingleViewIRProof,error){
 if dispatch==nil{return nil,fmt.Errorf("missing actual provisional interface dispatch")}
 both:=func(f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error{
  if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return fmt.Errorf("different actual provisional dispatch site")}
  if f.Blocks[block].Instrs[index].Op==IRCallInterface{return dispatch(f,block,index,call,declaration)}
  return typedIROwnedArchivedEntryDirectViewDispatch(p,b,source,f,block,index,call,declaration)
 }
 return typedIROwnedArchivedSingleViewIRCore(p,b,source,both,typedIROwnedArchivedReadonlyConsumerForSingleView,typedIROwnedArchivedOutsideViewEntryUnentered,true)
}

// Actual combined startup+caller/derived graph proof. The private combined
// credential is not an executable root disposition or renderer permission.
func typedIROwnedArchivedSingleViewIRCombinedObservation(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 dispatch typedIROwnedTransientDispatchProof)(*typedIROwnedArchivedSingleViewIRProof,error){
 if source==nil||source.program==nil||!typedIROwnedArchivedCombinedIRScope(p,b,source.program)||dispatch==nil{
  return nil,fmt.Errorf("missing actual combined source/IR and concrete dispatch")
 }
 both:=func(f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error{
  if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return fmt.Errorf("different actual combined dispatch site")}
  if f.Blocks[block].Instrs[index].Op==IRCallInterface{return dispatch(f,block,index,call,declaration)}
  return typedIROwnedArchivedDirectViewDispatchScope(p,b,source,f,block,index,call,declaration,true)
 }
 outside:=func(p *IRProgram,b *typedIRInstanceBindings,x typedIROwnedSingleViewOutsideUse)error{
  return typedIROwnedArchivedOutsideViewCombinedUnentered(p,b,source.program,x)
 }
 return typedIROwnedArchivedSingleViewIRCoreScope(p,b,source,both,typedIROwnedArchivedReadonlyConsumerForSingleView,outside,false,true)
}

// Authenticate the direct bound Unsafe view call in the original generated
// forward/Copy body, separately from the provisional concrete interface box.
func typedIROwnedArchivedEntryDirectViewDispatch(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string)error{
 return typedIROwnedArchivedDirectViewDispatchScope(p,b,source,f,block,index,call,declaration,false)
}
func typedIROwnedArchivedDirectViewDispatchScope(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 f *IRFunction,block IRBlockID,index int,call *ast.CallExpr,declaration string,combined bool)error{
 fail:=func(reason string)error{return fmt.Errorf("different actual provisional direct internal view dispatch: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||source==nil||source.view==nil||call==nil||declaration!=source.View.ID||
 f==nil||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||block==0||int(block)>=len(f.Blocks)||
 index<0||index>=len(f.Blocks[block].Instrs){return fail("checked function and view source identity")}
 q:=b.Graph
 if combined{
  if !typedIROwnedArchivedCombinedIRScope(p,b,source.program){return fail("complete private combined graph")}
 }else if q.selectedSourceProgram!=source.program||q.archiveCutObservation==nil||!q.archiveCutObservation.entryOnly||
  q.archiveCutObservation.program!=source.program||q.manualPlan!=nil||q.expanded!=len(q.instances){return fail("complete private entry-only graph")}
 i:=f.Blocks[block].Instrs[index]
 if i.Op!=IRCall||!typedIROwnedTransientViewOperands(i)||i.Span!=p.SpanNode(call){return fail("direct bound call operand/span")}
 pkg,frame:=typedIRMethodSiteSourceOwner(b,f,call)
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if pkg==nil||frame==nil||!ok||frame.Origin!=source.forward&&frame.Origin!=source.copyMethod||f.Receiver==0||
 int(f.Receiver)>=len(p.Symbols){return fail("actual original forward/Copy source frame")}
 ref,ok:=q.Resolve(f.Instance,call.Fun)
 selected:=pkg.Info.Selections[sel]
 if !ok||ref.DynamicInterface||ref.Kind!=typedIRBoundMethod||ref.Origin!=source.view||ref.Instance==0||
  ref.Selection!=selected||selected==nil||selected.Obj()!=source.view||ref.ReceiverBase!=sel.X||
  ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||len(selected.Index())!=1||ref.Signature==nil{return fail("actual exact selected concrete view reference")}
 target:=q.Instance(ref.Instance)
 sym:=b.functions[ref.Instance]
 if target==nil||target.External||target.Origin!=source.view||target.Signature==nil||target.Signature.Recv()==nil||
  q.archiveCutObservation.seen[ref.Instance]!=declaration||sym==0||int(sym)>=len(p.Symbols)||
  p.Symbols[sym].Object!=source.view{return fail("actual concrete hand cut shell and symbol")}
 producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,i.Callee)
 if !ok||pb!=block||pi>=index||!typedIRCheckedMethodInstructionShape(producer)||producer.Receiver!=IRReceiverPointer||
  producer.Instance!=ref.Instance||producer.Symbol!=sym||producer.Span!=p.SpanNode(call.Fun)||
  len(producer.FieldPath)!=0||producer.Results[0]!=i.Callee||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,producer.Type),ref.Signature)||
  !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Callee),ref.Signature)||
  !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,producer.Inputs[0]),target.Signature.Recv().Type()){return fail("actual checked same-block bound MethodRef producer")}
 receiverSym:=p.Symbols[f.Receiver]
 receiver,_:=receiverSym.Object.(*types.Var)
 ident,_:=ast.Unparen(sel.X).(*ast.Ident)
 if receiver==nil||ident==nil||pkg.Info.Uses[ident]!=receiver||receiverSym.ID!=f.Receiver||
  receiverSym.Global||receiverSym.External||receiverSym.Kind!=IRSymbolVar||receiverSym.Type==0||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,receiverSym.Type),target.Signature.Recv().Type()){
  return fmt.Errorf("different actual provisional internal view receiver source slot")
 }
 // The generic transient local-load helper deliberately excludes
 // f.Receiver (as it must for borrowed result/destination aliases).
 // Here authenticate only the actual explicit bound receiver place.
 at,sample,ok:=typedIRManualResourceProducer(f,producer.Inputs[0])
 if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||len(sample.Results)!=1||len(sample.Inputs)!=0||
  sample.Results[0]!=producer.Inputs[0]||at.block!=block||at.index>=pi||
  sample.Span!=producer.Span||sample.Span!=p.SpanNode(call.Fun)||sample.Places[0]==0||int(sample.Places[0])>=len(f.Places)||
  !typedIROwnedArchivedViewOneUse(f,producer.Inputs[0],typedIRManualResourceLocation{f,block,pi}){
  return fmt.Errorf("different actual provisional internal view receiver load")
 }
 place:=f.Places[sample.Places[0]]
 if place.ID!=sample.Places[0]||place.Kind!=IRPlaceSymbol||place.Symbol!=f.Receiver||
  place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=receiverSym.Type||
  place.Span!=p.SpanNode(ident){return fmt.Errorf("different actual provisional internal view direct receiver place")}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Params,f.Results,f.Locals}{
  for _,id:=range group{if id==f.Receiver{return fmt.Errorf("actual provisional receiver reused in another checked storage role")}}
 }
 // The checked bound callable is sampled once and invoked once.
 count:=0
 for _,pl:=range f.Places[1:]{if pl.Base==i.Callee||pl.Index==i.Callee{return fail("bound callable escapes through place")}}
 for _,bb:=range f.Blocks[1:]{
  for j,op:=range bb.Instrs{
   for _,v:=range op.Inputs{if v==i.Callee{return fail("bound callable escapes through input")}}
   for _,c:=range op.SelectCases{if c.Channel==i.Callee||c.Send==i.Callee{return fail("bound callable escapes through select")}}
   if op.Callee==i.Callee{if bb.ID!=block||j!=index{return fail("bound callable reused at another callsite")};count++}
  }
  for _,v:=range bb.Term.Inputs{if v==i.Callee{return fail("bound callable escapes through terminator")}}
 }
 if count!=1{return fail("bound callable not uniquely invoked")}
 return nil
}

func typedIROwnedArchivedSingleViewIRCore(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 dispatch typedIROwnedTransientDispatchProof,readonly typedIROwnedArchivedReadonlyConsumerIR,discharge typedIROwnedArchivedViewOutsideDischarge,entryOnly bool)(*typedIROwnedArchivedSingleViewIRProof,error){
 return typedIROwnedArchivedSingleViewIRCoreScope(p,b,source,dispatch,readonly,discharge,entryOnly,false)
}
func typedIROwnedArchivedSingleViewIRCoreScope(p *IRProgram,b *typedIRInstanceBindings,source *typedIROwnedSingleViewSource,
 dispatch typedIROwnedTransientDispatchProof,readonly typedIROwnedArchivedReadonlyConsumerIR,discharge typedIROwnedArchivedViewOutsideDischarge,entryOnly,combined bool)(*typedIROwnedArchivedSingleViewIRProof,error){
 fail:=func(reason string)(*typedIROwnedArchivedSingleViewIRProof,error){return nil,fmt.Errorf("unproved actual archived single-result resource view IR: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||source==nil||source.program==nil||source.view==nil||source.forward==nil||
 source.copyMethod==nil||source.consumer==nil||source.consumerParameter==nil||len(source.ObserverDeclarations)==0||dispatch==nil||readonly==nil||discharge==nil{return fail("exact checked source and binder callbacks")}
 if entryOnly&&combined{return fail("contradictory archived view proof scopes")}
 policy:="actual-source-and-ir-nil-copy-checked-observer"
 if entryOnly{
  original:=source.program
  q:=b.Graph
  if original==p||p.archiveSource!=nil||p.Compiler!=original.Compiler||q.selectedSourceProgram!=original||
   q.archiveCutObservation==nil||q.archiveCutObservation.program!=original||!q.archiveCutObservation.entryOnly||
   q.archiveCutObservation.startup!=nil||q.manualPlan!=nil||q.expanded!=len(q.instances){return fail("actual disposable entry-only graph/source custody")}
  if e:=typedIROwnedV11RecheckSourceOnly(original.ownedV7,original);e!=nil{return nil,e}
  for _,f:=range p.Functions{
   if f==nil||f.InitOwner||f.File==0||int(f.File)>=len(p.Files)||int(f.File)>=len(original.Files)||
    p.Files[f.File].AST!=original.Files[f.File].AST||p.Files[f.File].Path!=original.Files[f.File].Path||
    !reflect.DeepEqual(p.Files[f.File].Source,original.Files[f.File].Source)||
    p.SourcePackage(f.Package)!=original.SourcePackage(f.Package){return fail("actual disposable frame source custody")}
  }
  policy="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"
 }else if combined{
  original:=source.program
  if original==p||!typedIROwnedArchivedCombinedIRScope(p,b,original){return fail("actual complete combined source/IR graph")}
  if e:=typedIROwnedV11RecheckSourceOnly(original.ownedV7,original);e!=nil{return nil,e}
  for _,f:=range p.Functions{
   if f==nil{return fail("actual combined frame roster")}
   if f.InitOwner{
    if e:=typedIROwnedArchivedCombinedSyntheticResourceIRFence(p,b,original,f);e!=nil{return nil,e};continue
   }
   if f.File==0||int(f.File)>=len(p.Files)||int(f.File)>=len(original.Files)||
    p.Files[f.File].AST!=original.Files[f.File].AST||p.Files[f.File].Path!=original.Files[f.File].Path||
    !reflect.DeepEqual(p.Files[f.File].Source,original.Files[f.File].Source)||
    p.SourcePackage(f.Package)!=original.SourcePackage(f.Package){return fail("actual combined ordinary frame source custody")}
  }
  policy="combined-source-and-ir-nil-copy-checked-observer-no-execution"
 }else{
  if source.program!=p||p.archiveSource==nil||b.Graph.archiveCutObservation!=nil&&(b.Graph.archiveCutObservation.entryOnly||b.Graph.archiveCutObservation.combinedStartup!=nil){return fail("actual final archived source identity")}
  if e:=p.archiveSource.verify(p);e!=nil{return nil,e}
 }
 out:=&typedIROwnedArchivedSingleViewIRProof{Policy:policy,ObserverSites:[]typedIROwnedArchivedSingleViewSite{},ConsumerSites:[]typedIROwnedArchivedSingleViewSite{}}
 if combined{out.combinedProgram=p;out.combinedSource=source.program;out.combinedBindings=b}
 for _,outside:=range source.OutsideUses{
  if outside.node==nil||outside.SHA256==""||outside.GoFile==""||outside.Kind==""||p.SpanNode(outside.node)!=outside.Span{return fail("actual unresolved source occurrence custody")}
  if e:=discharge(p,b,outside);e!=nil{return nil,e};if entryOnly{out.OutsideEntryOnlyUnentered++}else if combined{out.OutsideCombinedUnentered++}else{out.OutsideDischarged++}
 }
 find:=func(span IRSpan,call *ast.CallExpr,decl string,method bool)(typedIRManualResourceLocation,IRInstr,error){
  var loc typedIRManualResourceLocation;var instr IRInstr;count:=0
  for _,f:=range p.Functions{
   if f==nil{continue}
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Span!=span||(i.Op!=IRCall&&i.Op!=IRCallInterface){continue}
    loc=typedIRManualResourceLocation{f,block.ID,j};instr=i;count++
   }}
  }
  if count!=1||call==nil||p.SpanNode(call)!=span||loc.function.ManualAdapter!=0||loc.function.InitOwner||loc.function.Closure!=0{return loc,instr,fmt.Errorf("different actual reached single-result observer call")}
  if method{if e:=dispatch(loc.function,loc.block,loc.index,call,decl);e!=nil{return loc,instr,e}}
  return loc,instr,nil
 }
 site:=func(decl string,loc typedIRManualResourceLocation,i IRInstr)typedIROwnedArchivedSingleViewSite{return typedIROwnedArchivedSingleViewSite{decl,loc.function.Instance,loc.block,loc.index,i.Span}}
 dominates:=func(f *IRFunction,a,z typedIRManualResourceLocation)bool{return a.function==f&&z.function==f&&typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{a.block,a.index},typedIRStaticCallablePosition{z.block,z.index})}
 fnByDecl:=func(origin *types.Func)(*IRFunction,error){
  if origin==nil{return nil,fmt.Errorf("missing actual checked declaration")}
  _,_,decl,e:=typedIROwnedLifecycleSource(p,origin);if e!=nil{return nil,e}
  var out *IRFunction
  for _,f:=range p.Functions{if f==nil||f.Decl!=decl{continue};if out!=nil||f.ManualAdapter!=0||f.Closure!=0||f.InitOwner{return nil,fmt.Errorf("different actual ordinary generated declaration frame")};out=f}
  if out==nil{return nil,fmt.Errorf("missing actual ordinary generated declaration frame")};return out,nil
 }
 cf,e:=fnByDecl(source.consumer);if e!=nil{return nil,e}
 if e=readonly(p,b,cf,source.consumer,source.consumerParameter,source);e!=nil{return nil,e}
 reachedForward,reachedCopy:=false,false
 for _,s:=range source.Calls{
  method,op,e:=find(s.Call,s.call,s.Method,true);if e!=nil{return nil,e}
  consume,cop,e:=find(s.Consume,s.consumer,source.Consumer.ID,false);if e!=nil{return nil,e}
  f:=method.function;expected,e:=fnByDecl(s.observer);if e!=nil{return nil,e}
  if expected!=f||f!=consume.function||!dominates(f,method,consume)||len(op.Results)!=1||
   !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,op.Results[0]))||
   cop.Op!=IRCall||cop.Callee!=0||cop.Symbol!=cf.Symbol||cop.Instance!=cf.Instance||cop.Receiver!=0||
   len(cop.Inputs)!=1||cop.Inputs[0]!=op.Results[0]||len(cop.Results)!=1||
   !types.Identical(typedIRMethodSiteValueType(p,f,cop.Results[0]),types.Typ[types.String])||
   !typedIROwnedArchivedViewOneUse(f,op.Results[0],consume){return fail("actual immediate readonly consumer identity/value/sole use")}
  switch s.Destination{
  case "none":
   if s.Method!=source.Forward.ID||!typedIROwnedTransientViewOperands(op){return fail("actual forwarded view operand shape")};reachedForward=true
  case "literal_nil":
   if s.Method!=source.Copy.ID{return fail("actual selected Copy declaration")}
   var nilArg IRValueID
   switch op.Op{
   case IRCallInterface:
    if len(op.Inputs)!=2||op.Inputs[0]==0||op.Callee!=0||op.Symbol==0||op.Instance!=0||op.Receiver!=IRReceiverInterface{return fail("actual interface Copy receiver/destination")}
    nilArg=op.Inputs[1]
   case IRCall:
    if len(op.Inputs)!=1||op.Callee==0||op.Symbol!=0||op.Instance!=0||op.Receiver!=0{return fail("actual direct bound Copy destination")}
    nilArg=op.Inputs[0]
   default:return fail("actual Copy dispatch")
   }
   at,zero,ok:=typedIRManualResourceProducer(f,nilArg)
   if !ok||zero.Op!=IRZero||len(zero.Results)!=1||len(zero.Inputs)!=0||len(zero.Places)!=0||
    !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,nilArg))||!dominates(f,at,method)||
    !typedIROwnedArchivedViewOneUse(f,nilArg,method){return fail("actual exact typed literal nil destination")}
   reachedCopy=true
  default:return fail("different checked source destination")
  }
  if e=typedIROwnedTransientIREpoch(f,method,consume,func(_ IRBlockID,_ int,i IRInstr)bool{return !typedIROwnedTransientIRPassive(i.Op)});e!=nil{return nil,e}
  out.ObserverSites=append(out.ObserverSites,site(s.Method,method,op));out.ConsumerSites=append(out.ConsumerSites,site(source.Consumer.ID,consume,cop))
 }
 if reachedForward{
  f,e:=fnByDecl(source.forward);if e!=nil{return nil,e}
  loc,i,e:=find(source.ForwardCall,source.forwardViewCall,source.View.ID,true);if e!=nil{return nil,e}
  if loc.function!=f||!typedIROwnedTransientViewOperands(i)||len(i.Results)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0])){return fail("actual generated forward view seed")}
  uses,terms,e:=typedIROwnedArchivedViewValueUses(f,i.Results[0]);if e!=nil{return nil,e}
  if len(uses)!=0||len(terms)!=1||terms[0]!=loc.block{return fail("actual generated forward sole same-block return")}
  block:=f.Blocks[loc.block]
  if block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1||loc.index+1!=len(block.Instrs){return fail("actual generated direct forward return and epoch")}
  value:=site(source.View.ID,loc,i);out.ForwardSite=&value
 }
 if reachedCopy{
  f,e:=fnByDecl(source.copyMethod);if e!=nil{return nil,e}
  loc,i,e:=find(source.CopyCall,source.copyViewCall,source.View.ID,true);if e!=nil{return nil,e}
  if loc.function!=f||!typedIROwnedTransientViewOperands(i)||len(i.Results)!=1||source.copyViewSlot==nil||source.copyDestination==nil||
   !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,i.Results[0])){return fail("actual generated Copy view seed")}
  seed:=i.Results[0];var store typedIRManualResourceLocation;stores:=0;loads:=map[IRValueID]typedIRManualResourceLocation{}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,pl:=range op.Places{
   obj,_,ok:=typedIROwnedTransientIRPlaceObject(p,f,pl);if !ok{continue}
   at:=typedIRManualResourceLocation{f,block.ID,j}
   if obj==source.copyDestination&&op.Op!=IRLoad{return fail("actual Copy destination changed or escapes")}
   if obj!=source.copyViewSlot{continue}
   switch op.Op{
   case IRStore:
    if len(op.Inputs)!=1||op.Inputs[0]!=seed||len(op.Places)!=1||!dominates(f,loc,at){return fail("actual Copy view slot rebind")}
    stores++;store=at
   case IRLoad:
    if len(op.Results)!=1||len(op.Places)!=1||!typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,op.Results[0])){return fail("actual Copy view slot load")}
    loads[op.Results[0]]=at
   default:return fail("actual Copy view slot address or escape")
   }
  }}}
  if stores!=1||len(loads)!=2||!typedIROwnedArchivedViewOneUse(f,seed,store){return fail("actual Copy unique local view slot")}
  nils,appends:=0,0
  var nilAt,appendAt typedIRManualResourceLocation
  var nilResult IRValueID
  for v,load:=range loads{
   if !dominates(f,store,load){return fail("actual Copy view loaded before store")}
   uses,terms,e:=typedIROwnedArchivedViewValueUses(f,v);if e!=nil{return nil,e}
   if len(uses)!=1||len(terms)!=0{return fail("actual Copy unique local view use")}
   at:=uses[0];op:=f.Blocks[at.block].Instrs[at.index]
   if !dominates(f,load,at){return fail("actual Copy use dominance")}
   switch op.Op{
   case IRIsNil:
    if len(op.Inputs)!=1||op.Token!=token.EQL||len(op.Results)!=1||source.copyNilGuard==nil||op.Span!=p.SpanNode(source.copyNilGuard){return fail("actual generated source nil test")}
    nilAt=at;nilResult=op.Results[0];nils++
   case IRAppend:
    if op.Span!=source.CopyAppend||!op.Spread||len(op.Inputs)!=2||op.Inputs[1]!=v||len(op.Results)!=1||out.CopyAppendSite!=nil{return fail("actual generated spread append shape")}
    dstAt,dst,ok:=typedIRManualResourceProducer(f,op.Inputs[0])
    if !ok||dst.Op!=IRSliceView||dst.BoundMask!=2||len(dst.Inputs)!=2||len(dst.Places)!=0||!dominates(f,dstAt,at){return fail("actual Copy dst slice")}
    zero,zok:=typedIROwnedTransientIRConstant(f,dst.Inputs[1]);param,paramLoad,pok:=typedIROwnedTransientIRLoadObject(p,f,dst.Inputs[0])
    if !zok||zero!=0||!pok||param!=source.copyDestination||!dominates(f,paramLoad,dstAt){return fail("actual original Copy dst[:0]")}
    resultUses,resultTerms,e:=typedIROwnedArchivedViewValueUses(f,op.Results[0]);if e!=nil{return nil,e}
    if len(resultUses)!=0||len(resultTerms)!=1||resultTerms[0]!=at.block||f.Blocks[at.block].Term.Kind!=IRReturn||
     len(f.Blocks[at.block].Term.Inputs)!=1||f.Blocks[at.block].Term.UseResultSlots{return fail("actual Copy array result unique return")}
    value:=site(source.Copy.ID,at,op);out.CopyAppendSite=&value;out.appendFunction=f;out.appendInstruction=typedIROwnedTransientCopyCloneInstruction(op);appendAt=at;appends++
   default:return fail("actual Copy view use escapes readonly nil/spread operation")
   }
   if e=typedIROwnedTransientIREpoch(f,loc,at,func(block IRBlockID,j int,op IRInstr)bool{
    if op.Op==IRStore{return (typedIRManualResourceLocation{f,block,j})!=store}
    return !typedIROwnedTransientIRPassive(op.Op)
   });e!=nil{return nil,e}
  }
  if nils!=1||appends!=1||source.copyNilReturn==nil{return fail("actual generated Copy nil/spread census")}
  guard:=f.Blocks[nilAt.block]
  if guard.Term.Kind!=IRBranch||len(guard.Term.Inputs)!=1||guard.Term.Inputs[0]!=nilResult||len(guard.Term.Targets)!=2||
   nilAt.index+1!=len(guard.Instrs)||guard.Term.Targets[0]==guard.Term.Targets[1]{return fail("actual generated Copy nil control split")}
  nilUses,nilTerms,e:=typedIROwnedArchivedViewValueUses(f,nilResult);if e!=nil{return nil,e}
  if len(nilUses)!=0||len(nilTerms)!=1||nilTerms[0]!=nilAt.block{return fail("actual generated Copy nil condition sole branch use")}
  trueID,falseID:=guard.Term.Targets[0],guard.Term.Targets[1]
  if trueID==0||falseID==0||int(trueID)>=len(f.Blocks)||int(falseID)>=len(f.Blocks){return fail("actual generated Copy nil split targets")}
  trueBlock:=f.Blocks[trueID]
  if trueBlock.Term.Kind!=IRReturn||trueBlock.Term.Span!=p.SpanNode(source.copyNilReturn)||trueBlock.Term.UseResultSlots||
   len(trueBlock.Term.Inputs)!=1||len(trueBlock.Instrs)!=1||trueBlock.Instrs[0].Op!=IRZero||
   len(trueBlock.Instrs[0].Results)!=1||trueBlock.Instrs[0].Results[0]!=trueBlock.Term.Inputs[0]||
   !typedIROwnedTransientBytes(typedIRMethodSiteValueType(p,f,trueBlock.Term.Inputs[0])){return fail("actual generated Copy true nil-only return")}
  if !dominates(f,nilAt,appendAt)||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{falseID,0},typedIRStaticCallablePosition{appendAt.block,appendAt.index}){
   return fail("actual generated Copy false branch must dominate append")
  }
  returns:=0
  for _,block:=range f.Blocks[1:]{if block.Term.Kind==IRReturn{if block.ID!=trueID&&block.ID!=appendAt.block{return fail("actual generated Copy alternate return")};returns++}}
  if returns!=2{return fail("actual generated Copy nil and append return census")}
  value:=site(source.View.ID,loc,i);out.CopyViewSite=&value
 }
 if !reachedForward&&!reachedCopy{return fail("no actual retained observer view/copy")}
 if combined{
  if !typedIROwnedArchivedCombinedIRScope(p,b,source.program){return fail("different final combined source/IR graph after proof")}
  if e:=typedIROwnedV11RecheckSourceOnly(source.program.ownedV7,source.program);e!=nil{return nil,e}
 }
 return out,nil
}
