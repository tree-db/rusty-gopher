package compiler

import(
 "go/ast"
 "go/types"
 "reflect"
)

// Exact actual combined bound resource method call rejoin for the
// final observer/effect owner proof. This is not a grant for arbitrary
// indirect callables/method values, nor an executable provider alone.
func typedIROwnedArchivedRunnableBoundMethodCallee(observed *typedIROwnedArchivedCombinedObservation,f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
 if observed==nil||observed.candidate==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.Handles==nil||
 observed.Handles.Status!="checked_disposable_combined_handle_ir_observer_only"||f==nil||f.InitOwner||f.Closure!=0||
 block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs)||
 !reflect.DeepEqual(f.Blocks[block].Instrs[index],i)||i.Op!=IRCall||i.Callee==0||i.Symbol!=0||i.Instance!=0||i.Receiver!=IRReceiverNone||
 i.Closure!=0||i.DeclaringReceiver!=0||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.SelectCases)!=0{return false}
 source:=observed.candidate.source;d:=observed.Dynamic;p,b:=d.IR.scratch,d.IR.bindings
 if !typedIROwnedArchivedCombinedIRScope(p,b,source)||typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=d.planner||
 p.Function(f.Symbol)!=f||b.Graph.archiveCutObservation.seen[f.Instance]!=""{return false}
 row,err:=typedIRDiagnosticDeclarationFor(source,f.File,f.Decl);if err!=nil{return false}
 var call *ast.CallExpr;duplicate:=false
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{return false};if _,ok:=n.(*ast.FuncLit);ok{return false}
  if c,ok:=n.(*ast.CallExpr);ok&&source.SpanNode(c)==i.Span{if call!=nil{duplicate=true};call=c}
  return true
 })
 if duplicate||call==nil{return false}
 pkg,frame:=typedIRMethodSiteSourceOwner(b,f,call)
 selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if pkg==nil||frame==nil||!ok||frame!=b.Graph.Instance(f.Instance){return false}
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
 if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin==nil||ref.Instance==0||ref.ReceiverMode!=typedIRPointerReceiver||
 ref.Selection==nil||ref.Selection!=pkg.Info.Selections[selector]||ref.Selection.Kind()!=types.MethodVal||
 ref.Selection.Obj()!=ref.Origin||ref.ReceiverBase!=selector.X||len(ref.ReceiverPath)!=0||ref.Signature==nil{return false}
 target:=b.Graph.Instance(ref.Instance);sym:=b.functions[ref.Instance]
 id:=b.Graph.archiveCutObservation.seen[ref.Instance]
 projected:=observed.candidate.projected
 generatedParent:=id==""&&projected!=nil&&observed.ProjectedActive!=nil&&observed.ProjectedActive.guard!=nil&&observed.ProjectedActive.guard.frame!=nil&&ref.Origin==projected.promote.origin&&ref.Instance==observed.ProjectedActive.guard.frame.Instance
 generatedBytes:=id==""&&projected!=nil&&projected.Get!=nil&&observed.candidate.getGuardIR!=nil&&observed.candidate.getGuardIR.frame!=nil&&ref.Origin==projected.Get.promote.origin&&ref.Instance==observed.candidate.getGuardIR.frame.Instance
 if id==""&&!generatedParent&&!generatedBytes||target==nil||target.External||target.Origin!=ref.Origin||sym==0||int(sym)>=len(p.Symbols)||p.Symbols[sym].Object!=ref.Origin{return false}
 count:=0
 if generatedParent||generatedBytes{want:=projected.Promoted;if generatedBytes{want=projected.Get.Promoted};for _,x:=range observed.Handles.ProjectedParentCalls{if x.Caller==row.ID&&x.Source==i.Span&&x.Target==want&&x.Kind=="actual_direct_generated_projected_parent_reference"{count++}}}else{
 for _,x:=range observed.Handles.DirectHandCalls{if x.Caller==row.ID&&x.Source==i.Span&&x.Target==id&&x.Kind=="actual_direct_proposed_hand_cut_reference"{count++}}
 for _,x:=range observed.Handles.ConcreteChildCalls{if x.Caller==row.ID&&x.Source==i.Span&&x.Target==id&&
  (x.Kind=="actual_generated_concrete_child_direct_view_receiver_reference"||x.Kind=="actual_unobserved_generated_concrete_child_forward_receiver_reference"){count++}}
 }
 if count!=1{return false}
 producer,pb,pi,ok:=typedIRManualMethodValueProducer(f,i.Callee)
 if !ok||pb!=block||pi>=index||!typedIRCheckedMethodInstructionShape(producer)||producer.Receiver!=IRReceiverPointer||
 producer.Instance!=ref.Instance||producer.Symbol!=sym||producer.Span!=source.SpanNode(call.Fun)||len(producer.FieldPath)!=0||
 producer.Results[0]!=i.Callee||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,producer.Type),ref.Signature)||
 !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Callee),ref.Signature){return false}
 v:=i.Callee;uses,defs:=0,0
 for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return false}}
 for _,bb:=range f.Blocks[1:]{
  for j,op:=range bb.Instrs{
   if len(op.SelectCases)!=0{return false}
   for _,input:=range op.Inputs{if input==v{return false}}
   for _,res:=range op.Results{if res==v{if bb.ID!=pb||j!=pi||op.Op!=IRMethodRef{return false};defs++}}
   if op.Callee==v{if bb.ID!=block||j!=index{return false};uses++}
  }
  for _,input:=range bb.Term.Inputs{if input==v{return false}}
 }
 return defs==1&&uses==1
}
