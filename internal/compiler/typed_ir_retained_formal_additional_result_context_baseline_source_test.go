package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// A later-position direct formal transfer already has an exact real
// callable target and argument corridor. Measure two independent
// original checked post-result assignment contexts at the existing
// source boundary; neither is a transport or aggregate grant. This
// expected-refusal measurement belongs only to the frozen diagnostic.
func TestTypedIRRetainedLaterFormalAdditionalResultContextBaseline(t *testing.T){
 common:=`package main
type Result []int
type Counter struct{Rows Result}
func(c Counter) Add(n int) Result{c.Rows[0]+=n;return c.Rows}
func apply(n int, f func(int) Result) Result{return f(n)}
func channel(sink chan []int) chan []int{return sink}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
`
 for _,tc:=range []struct{name,body string}{
  {"structural-literal",`
 alternate:=[]int{8,9}
 pair:=[][]int{apply(5,copied),alternate}
 println(pair[0][0],pair[1][0],old[0],(<-out).(uint16))
`},
  {"computed-standalone-channel",`
 sink:=make(chan []int,1)
 channel(sink)<-apply(5,copied)
 recv:=<-sink
 println(recv[0],old[0],(<-out).(uint16))
`},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,common+tc.body+"}\n")
   entry:=p.Function(p.Entry)
   if entry==nil{t.Fatal("actual original caller missing")}
   files:=newTypedIRRecursiveMethodFileIndex(p)
   ix:=newTypedIRStaticCallableIndex(b,entry,files)
   census:=newTypedIRRetainedMethodCensus(p)
   frame:=newTypedIRRetainedMethodFrame(ix,census)
   if ix==nil||census==nil||frame==nil{t.Fatal("actual checked caller physical/source census missing")}
   var ctor,call IRInstr
   var form,invoke typedIRStaticCallablePosition
   var helper *IRFunction
   workers:=0
   for _,bb:=range entry.Blocks[1:]{for j,op:=range bb.Instrs{
    if op.Op==IRMethodRef{
     if form.block!=0{t.Fatal("multiple original method samples")}
     ctor=op;form=typedIRStaticCallablePosition{bb.ID,j}
    }
    if op.Op==IRGo{workers++}
    if op.Op!=IRCall||op.Callee!=0{continue}
    target,ok:=typedIRRegionDirectTarget(b,entry,op)
    if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="apply"{continue}
    if helper!=nil{t.Fatal("multiple direct selected helper invocations")}
    helper=target;call=op;invoke=typedIRStaticCallablePosition{bb.ID,j}
   }}
   if form.block==0||helper==nil||invoke.block==0||workers!=1||len(call.Results)!=1||len(call.Inputs)!=2||
      len(helper.Params)!=2||len(ctor.Results)!=1{t.Fatal("actual distinct bound root/direct helper/worker roster differs")}
   root,ok:=frame.initializeSlot(ctor,form)
   if !ok||root==nil||root.object.Name()!="root"{t.Fatal("actual private whole constructor origin missing")}
   target,sig,ok:=typedIRRetainedBoundMethodConstructor(frame,ctor,form,root.rhs,root.actual)
   if !ok||target==nil||sig==nil||sig.Results().Len()!=1{t.Fatal("actual independently checked bound method body missing")}
   var copyRoot *typedIRRetainedSlotInitialization
   for _,id:=range frame.roots[root.slot]{
    uses:=frame.placeUses[id]
    if len(uses)!=1{t.Fatal("different original root place use")}
    at:=uses[0];op,yes:=frame.instruction(at)
    if !yes{t.Fatal("original root physical use missing")}
    if op.Op!=IRLoad{continue}
    if copyRoot!=nil{t.Fatal("multiple root copy producers")}
    copyRoot,yes=frame.initializeSlot(op,at)
    if !yes||copyRoot==nil||copyRoot.object.Name()!="copied"||
       !types.Identical(copyRoot.actual,sig){t.Fatal("actual immutable short-slot copy origin missing")}
    id,yes:=copyRoot.rhs.(*ast.Ident)
    if !yes||ix.base.source.Info.Uses[id]!=root.object{t.Fatal("copy RHS does not refer to actual original root")}
   }
   if copyRoot==nil||len(frame.roots[root.slot])!=2||len(frame.roots[copyRoot.slot])!=2||
      len(census.checkedUses(ix.base.source,root.object))!=1||
      len(census.checkedUses(ix.base.source,copyRoot.object))!=1{
    t.Fatal("actual unique private whole copy and original lexical use roster missing")
   }
   sampled:=ix.positions[call.Inputs[1]]
   load,ok:=ix.producer(call.Inputs[1])
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=copyRoot.slot||
      len(frame.inputUses[call.Inputs[1]])!=1||frame.inputUses[call.Inputs[1]][0]!=invoke||
      !frame.dominates(copyRoot.store,sampled){t.Fatal("actual unique copied value passed to selected private helper missing")}
   expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||source!=ix.base.source{t.Fatal("actual checked original helper invocation missing")}
   ce:=expr.(*ast.CallExpr)
   copied,ok:=ast.Unparen(ce.Args[1]).(*ast.Ident)
   direct,yes:=ast.Unparen(ce.Fun).(*ast.Ident)
   if !ok||!yes||source.Info.Uses[copied]!=copyRoot.object||source.Info.Uses[direct]!=source.Info.Defs[helper.Decl.Name]{
    t.Fatal("original source copy/direct helper objects differ")
   }
   helperIndex:=newTypedIRStaticCallableIndex(b,helper,files)
   helperFrame:=newTypedIRRetainedMethodFrame(helperIndex,census)
   if helperIndex==nil||helperFrame==nil{t.Fatal("actual checked helper formal frame missing")}
   x:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
    switch f{case entry:return frame;case helper:return helperFrame};return nil
   }}
   if !x.soleReference(helper,typedIRParentRegionSite{entry,invoke.block,invoke.index})||
      len(census.checkedUses(source,source.Info.Uses[direct]))!=1{t.Fatal("actual unique incoming helper source/physical use missing")}
   formal,ok:=x.formalRoot(helperFrame,sig,1)
   if !ok||formal==nil||formal.slot!=helper.Params[1]{t.Fatal("actual independently checked selected formal producer missing")}
   graph,ok:=helperFrame.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
   if !ok||graph==nil||len(graph.calls)!=1||len(graph.storage)!=1||graph.transfer!=nil{
    t.Fatal("actual independent helper terminal invocation/storage source proof missing")
   }
   first:=ix.positions[call.Inputs[0]]
   if first.block!=invoke.block||!ix.dominates(first,sampled)||!ix.dominates(sampled,invoke)||
      !frame.once(invoke.block)||!typedIRCheckedSameBlockInvocationConversionTail(ix,sampled,invoke,nil,call){
    t.Fatal("ordinary original argument/call order differs")
   }
   data:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invoke.block}
   if !data.value(ce.Args[0],call.Inputs[0],types.Typ[types.Int],sampled,0,true){
    t.Fatal("actual checked original first argument producer missing")
   }
   block:=entry.Blocks[invoke.block]
   if invoke.index+1>=len(block.Instrs){t.Fatal("actual result conversion missing")}
   at:=typedIRStaticCallablePosition{invoke.block,invoke.index+1}
   conversion:=block.Instrs[at.index]
   if conversion.Op!=IRConvert||conversion.Span!=call.Span||len(conversion.Inputs)!=1||
      conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1{t.Fatal("actual source-bound post-result conversion differs")}
   v:=conversion.Results[0]
   original:=typedIRMethodSiteValueType(p,entry,call.Results[0])
   destination:=typedIRMethodSiteValueType(p,entry,v)
   named,nOK:=types.Unalias(original).(*types.Named)
   slice,sOK:=types.Unalias(destination).(*types.Slice)
   if !nOK||!sOK||!types.Identical(named.Underlying(),slice)||types.Identical(original,destination)||
      !types.AssignableTo(original,destination)||!types.Identical(source.Info.TypeOf(ce),original)||
      !types.Identical(sig.Results().At(0).Type(),original){t.Fatal("actual defined result/unnamed destination/context types differ")}
   if len(frame.inputUses[call.Results[0]])!=1||frame.inputUses[call.Results[0]][0]!=at||
      len(frame.inputUses[v])!=1||frame.nonInput[call.Results[0]]||frame.nonInput[v]{
    t.Fatal("actual unique original conversion and consumer use census differs")
   }
   consumerAt:=frame.inputUses[v][0]
   consumer,ok:=frame.instruction(consumerAt)
   if !ok||!ix.dominates(at,consumerAt){t.Fatal("actual selected physical post-result consumer missing")}
   assigned,actual,ok:=data.checkedAssignmentRoot(ce,call.Span,v,destination,consumerAt)
   if !ok||assigned!=call.Results[0]||!types.Identical(actual,original){
    t.Fatal("actual existing checked assignment root for original invocation missing")
   }
   switch tc.name{
   case "structural-literal":
    var literal *ast.CompositeLit
    count:=0
    ast.Inspect(entry.Body,func(node ast.Node)bool{
     if z,ok:=node.(*ast.CompositeLit);ok&&len(z.Elts)==2&&ast.Unparen(z.Elts[0])==ce{literal=z;count++};return true
    })
    if count!=1||literal==nil||consumer.Op!=IRComposite||consumer.Span!=p.SpanNode(literal)||
       len(consumer.Results)!=1||len(consumer.Inputs)!=2||consumer.Inputs[0]!=v||len(consumer.CompositeKeys)!=2||
       len(consumer.CompositeKeys[0])!=1||consumer.CompositeKeys[0][0]!=0||
       len(consumer.CompositeKeys[1])!=1||consumer.CompositeKeys[1][0]!=1||consumer.Index!=2{
     t.Fatal("actual original literal/ordered structural operand and physical index identities differ")
    }
    litType,ok:=types.Unalias(source.Info.TypeOf(literal)).Underlying().(*types.Slice)
    if !ok||!types.Identical(litType.Elem(),destination)||
       !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,entry,consumer.Results[0]),source.Info.TypeOf(literal))||
       !data.value(literal.Elts[1],consumer.Inputs[1],destination,consumerAt,0,false)||
       !ix.dominates(at,ix.positions[consumer.Inputs[1]])||x.directSendContext(ix,ce)!=nil{
     t.Fatal("actual full ordered literal result context or existing non-send boundary differs")
    }
   case "computed-standalone-channel":
    stmt:=x.directSendContext(ix,ce)
    if stmt==nil||ast.Unparen(stmt.Value)!=ce||consumer.Op!=IRChanSend||len(consumer.Inputs)!=2||
       consumer.Inputs[1]!=v||consumer.Span!=p.SpanNode(stmt)||consumerAt.index!=at.index+1{
     t.Fatal("actual original computed send statement/sole physical consumer differs")
    }
    channelExpr,ok:=ast.Unparen(stmt.Chan).(*ast.CallExpr)
    channelOp,yes:=ix.producer(consumer.Inputs[0])
    channelTarget,direct:=typedIRRegionDirectTarget(b,entry,channelOp)
    channelType,chanOK:=types.Unalias(source.Info.TypeOf(stmt.Chan)).Underlying().(*types.Chan)
    if !ok||!yes||!direct||channelTarget==nil||channelTarget.Decl==nil||channelTarget.Decl.Name.Name!="channel"||
       !chanOK||!types.Identical(channelType.Elem(),destination)||channelOp.Span!=p.SpanNode(channelExpr)||
       !ix.dominates(ix.positions[consumer.Inputs[0]],first)||
       !data.value(stmt.Chan,consumer.Inputs[0],source.Info.TypeOf(stmt.Chan),first,0,true)||
       data.value(stmt.Chan,consumer.Inputs[0],source.Info.TypeOf(stmt.Chan),first,0,false){
     t.Fatal("actual earlier checked computed channel source vs existing noncomputed boundary differs")
    }
   default:t.Fatal("unknown source diagnostic")
   }
   expected:=map[typedIRStaticCallablePosition]bool{first:true,sampled:true,invoke:true}
   if x.addDirectPostResultConversion(ix,ce,call,directFamilySignature(p,helper.Signature),first,invoke,expected){
    t.Fatal("actual prior post-result context unexpectedly admitted")
   }
   if len(expected)!=3||expected[at]||x.completeDirectArgumentRows(ix,call.Span,expected){
    t.Fatal("unowned actual result conversion unexpectedly hidden by the prior whole-call roster")
   }
   expected[at]=true
   if !x.completeDirectArgumentRows(ix,call.Span,expected){
    t.Fatal("actual checked original argument, invocation and post-result conversion physical roster differs")
   }
   if x.orderedDirectArguments(ix,ce,call,directFamilySignature(p,helper.Signature),1,sampled,invoke){
    t.Fatal("actual prior later-pos source argument receipt unexpectedly admitted the context")
   }
   closures,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||closures==nil{t.Fatal("unrelated ordinary closure source inventory differs")}
   edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if accepted||edges!=nil||targets!=nil{t.Fatal("actual prior region source-method receipt unexpectedly admitted the context")}
   // Separate observed source restrictions only; neither establishes
   // channel transport, aggregate runtime, or a unique downstream blocker.
  })
 }
}
