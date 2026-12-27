package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "testing"
)

// A mixed checked Go source select stages all channel/send operands
// before the concurrent commit. Measure an actual named fixed-array
// assignment, whose destination is Send-compatible, without implying
// a new transport or ordinary readiness-branch authority. The input
// occurrence and exact corresponding Send metadata are separately
// recorded roles of the one real commit; the current retained result
// proof conservatively excludes this context.
func TestTypedIRRetainedLaterFormalSelectResultContextBaseline(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Result [2]int
type Counter struct{ Rows []int }
func(c Counter) Add(n int) Result{
 c.Rows[0]+=n
 return Result{c.Rows[0],c.Rows[1]}
}
func apply(n int,f func(int) Result) Result{return f(n)}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=[]int{2,3}
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
 other:=make(chan [2]int,1)
 sink:=make(chan [2]int,1)
 select{
 case r:=<-other:println(r[0])
 case sink<-(apply(5,copied)):println(7)
 default:println(0)
 }
 println(old[0],(<-out).(uint16))
}
`)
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
 workers,commits:=0,0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRGo{workers++}
  if op.Op==IRSelectCommit{commits++}
  if op.Op==IRSelectReady||op.Op==IRSelectChoose{t.Fatal("actual mixed source unexpectedly uses ordinary readiness before commit")}
  if op.Op==IRMethodRef{
   if form.block!=0{t.Fatal("actual unique sampled bound method differs")}
   ctor=op;form=typedIRStaticCallablePosition{block.ID,j}
  }
  if op.Op!=IRCall||op.Callee!=0{continue}
  target,ok:=typedIRRegionDirectTarget(b,entry,op)
  if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="apply"{continue}
  if helper!=nil{t.Fatal("actual unique direct helper differs")}
  helper=target;call=op;invoke=typedIRStaticCallablePosition{block.ID,j}
 }}
 if workers!=1||commits!=1||form.block==0||helper==nil||len(call.Inputs)!=2||len(call.Results)!=1{
  t.Fatal("actual mixed worker, concurrent select and later formal call roster differs")
 }
 root,ok:=frame.initializeSlot(ctor,form)
 if !ok||root==nil||root.object.Name()!="root"{t.Fatal("actual immutable sampled root missing")}
 target,sig,ok:=typedIRRetainedBoundMethodConstructor(frame,ctor,form,root.rhs,root.actual)
 if !ok||target==nil||sig==nil||sig.Results().Len()!=1{t.Fatal("actual checked original bound method/body target missing")}
 var copied *typedIRRetainedSlotInitialization
 for _,id:=range frame.roots[root.slot]{
  uses:=frame.placeUses[id]
  if len(uses)!=1{t.Fatal("actual unique root whole place use differs")}
  op,ok:=frame.instruction(uses[0]);if !ok{t.Fatal("actual root physical use missing")}
  if op.Op!=IRLoad{continue}
  if copied!=nil{t.Fatal("actual root copy occurrence differs")}
  copied,ok=frame.initializeSlot(op,uses[0])
  if !ok||copied==nil||copied.object.Name()!="copied"||!types.Identical(copied.actual,sig){t.Fatal("actual immutable whole local copy origin missing")}
  rhs,yes:=copied.rhs.(*ast.Ident)
  if !yes||ix.base.source.Info.Uses[rhs]!=root.object{t.Fatal("actual original sampled copy checked RHS differs")}
 }
 if copied==nil||len(frame.roots[root.slot])!=2||len(frame.roots[copied.slot])!=2||
    len(census.checkedUses(ix.base.source,root.object))!=1||len(census.checkedUses(ix.base.source,copied.object))!=1{
  t.Fatal("actual unique private root/copy lexical and physical whole places differ")
 }
 sampled:=ix.positions[call.Inputs[1]]
 load,ok:=ix.producer(call.Inputs[1])
 if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=copied.slot||
    len(frame.inputUses[call.Inputs[1]])!=1||frame.inputUses[call.Inputs[1]][0]!=invoke||
    !frame.dominates(copied.store,sampled){t.Fatal("actual unique copied callable operand missing")}
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual checked original later-argument call missing")}
 ce:=expr.(*ast.CallExpr)
 id,yes:=ast.Unparen(ce.Args[1]).(*ast.Ident)
 direct,dOK:=ast.Unparen(ce.Fun).(*ast.Ident)
 if !yes||!dOK||source.Info.Uses[id]!=copied.object||source.Info.Uses[direct]!=source.Info.Defs[helper.Decl.Name]{
  t.Fatal("actual exact checked private helper and copied operand identity differs")
 }
 helperIndex:=newTypedIRStaticCallableIndex(b,helper,files)
 helperFrame:=newTypedIRRetainedMethodFrame(helperIndex,census)
 if helperIndex==nil||helperFrame==nil{t.Fatal("actual independently checked helper frame missing")}
 x:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
  switch f{case entry:return frame;case helper:return helperFrame};return nil
 }}
 if !x.actualReference(helper,typedIRParentRegionSite{entry,invoke.block,invoke.index})||len(x.references[helper.Symbol])!=1||
    len(census.checkedUses(source,source.Info.Uses[direct]))!=1{
  t.Fatal("actual unique physical and lexical direct helper incoming site differs")
 }
 formal,ok:=x.formalRoot(helperFrame,sig,1)
 if !ok||formal==nil||formal.slot!=helper.Params[1]{t.Fatal("actual original checked helper formal missing")}
 graph,ok:=helperFrame.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
 if !ok||graph==nil||len(graph.calls)!=1||len(graph.storage)!=1||graph.transfer!=nil{
  t.Fatal("actual independently checked formal/terminal storage graph differs")
 }
 context:=x.directResultContext(ix,ce)
 if context.send==nil||context.literal!=nil||context.operand!=context.send.Value||ast.Unparen(context.operand)!=ce||
    p.SpanNode(context.operand)==call.Span{t.Fatal("actual checked parenthesized select send operand missing")}
 block:=entry.Blocks[invoke.block]
 convertAt:=typedIRStaticCallablePosition{invoke.block,invoke.index+1}
 if convertAt.index>=len(block.Instrs){t.Fatal("actual result contextual conversion missing")}
 conversion:=block.Instrs[convertAt.index]
 if conversion.Op!=IRConvert||conversion.Span!=p.SpanNode(context.operand)||len(conversion.Inputs)!=1||
    conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1{t.Fatal("actual select result assignment original source/physical conversion differs")}
 result,value:=call.Results[0],conversion.Results[0]
 original:=typedIRMethodSiteValueType(p,entry,result)
 destination:=typedIRMethodSiteValueType(p,entry,value)
 named,nOK:=types.Unalias(original).(*types.Named)
 array,aOK:=types.Unalias(destination).(*types.Array)
 if !nOK||!aOK||array.Len()!=2||!types.Identical(named.Underlying(),array)||types.Identical(original,destination)||
    !types.AssignableTo(original,destination)||!types.Identical(source.Info.TypeOf(ce),original)||
    !types.Identical(sig.Results().At(0).Type(),original){
  t.Fatal("actual checked original named fixed array and unnamed Send-compatible element differ")
 }
 if len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=convertAt||frame.nonInput[result]||
    len(frame.inputUses[value])!=1||!frame.nonInput[value]{t.Fatal("actual original separate result conversion/input and non-input census differs")}
 commitAt:=frame.inputUses[value][0]
 commit,ok:=frame.instruction(commitAt)
 if !ok||commit.Op!=IRSelectCommit||commitAt.block!=invoke.block||!ix.dominates(convertAt,commitAt)||
    len(commit.SelectCases)!=2||len(commit.Inputs)!=3||len(commit.Results)!=3||!commit.SelectDefault||
    verifyTypedIRSelectCommitCandidate(p,entry,commit)!=nil{
  t.Fatal("actual independently verified concurrent selection commit differs")
 }
 var selected *ast.SelectStmt
 count:=0
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  if stmt,ok:=n.(*ast.SelectStmt);ok&&p.SpanNode(stmt)==commit.Span{selected=stmt;count++}
  return true
 })
 if count!=1||selected==nil||len(selected.Body.List)!=3{t.Fatal("actual unique original checked select statement missing")}
 first,ok:=selected.Body.List[0].(*ast.CommClause)
 second,yes:=selected.Body.List[1].(*ast.CommClause)
 fallback,fOK:=selected.Body.List[2].(*ast.CommClause)
 if !ok||!yes||!fOK||second.Comm!=context.send||fallback.Comm!=nil{t.Fatal("actual original source communication clause order differs")}
 assign,ok:=first.Comm.(*ast.AssignStmt)
 if !ok||len(assign.Rhs)!=1||len(assign.Lhs)!=1{t.Fatal("actual independent receive clause source differs")}
 receive,ok:=ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr)
 if !ok||receive.Op!=token.ARROW{t.Fatal("actual original receive-channel source missing")}
 a,z:=commit.SelectCases[0],commit.SelectCases[1]
 if a.Send!=0||a.Channel!=commit.Inputs[0]||z.Channel!=commit.Inputs[1]||z.Send!=value||commit.Inputs[2]!=value||
    a.Channel==z.Channel{t.Fatal("actual independent first receive and second exact send row/Input metadata differ")}
 checkedChannel:=source.Info.TypeOf(context.send.Chan)
 channel,ok:=types.Unalias(checkedChannel).Underlying().(*types.Chan)
 if !ok||!types.Identical(channel.Elem(),destination)||
    !typedIRThreadValue(checkedChannel,map[types.Type]bool{})||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,z.ChannelType),checkedChannel){
  t.Fatal("actual Send-compatible checked raw channel element identity differs")
 }
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invoke.block}
 firstArgument:=ix.positions[call.Inputs[0]]
 if !ix.dominates(ix.positions[a.Channel],ix.positions[z.Channel])||!ix.dominates(ix.positions[z.Channel],firstArgument)||
    !ix.dominates(firstArgument,sampled)||!ix.dominates(sampled,invoke)||
    !proof.value(receive.X,a.Channel,source.Info.TypeOf(receive.X),ix.positions[z.Channel],0,false)||
    !proof.value(context.send.Chan,z.Channel,checkedChannel,firstArgument,0,false)||
    !proof.value(ce.Args[0],call.Inputs[0],types.Typ[types.Int],sampled,0,true)||
    !typedIRCheckedSameBlockInvocationConversionTail(ix,sampled,invoke,nil,call){
  t.Fatal("actual complete original evaluated channel order and later call argument identity differs")
 }
 assigned,actual,ok:=proof.checkedAssignmentRoot(context.operand,p.SpanNode(context.operand),value,destination,commitAt)
 if !ok||assigned!=result||!types.Identical(actual,original)||!types.Identical(typedIRRetainedCheckedResultDestination(proof,context),destination){
  t.Fatal("actual independently checked selected result assignment and source destination missing")
 }
 // The only non-input occurrence is precisely the same selected
 // send role in the actual verified commit metadata; no place,
 // terminator, callee, other channel/case or physical use may borrow
 // it. This is evidence, not a general deduplication exemption.
 metadata:=0
 for _,place:=range entry.Places{if place.Base==value||place.Index==value{t.Fatal("unexpected non-input place use")}}
 for _,block:=range entry.Blocks{
  for _,v:=range block.Term.Inputs{if v==value{t.Fatal("unexpected non-input terminator use")}}
  for j,op:=range block.Instrs{
   if op.Callee==value{t.Fatal("unexpected non-input callable use")}
   for k,row:=range op.SelectCases{
    if row.Channel==value{t.Fatal("unexpected channel metadata use")}
    if row.Send==value{
     if (typedIRStaticCallablePosition{block.ID,j})!=commitAt||k!=1{t.Fatal("unexpected additional send metadata occurrence")}
     metadata++
    }
   }
  }
 }
 if metadata!=1{t.Fatal("actual one exact duplicated commit send metadata role missing")}
 expected:=map[typedIRStaticCallablePosition]bool{firstArgument:true,sampled:true,invoke:true,convertAt:true}
 if !x.completeDirectArgumentRows(ix,p.SpanNode(context.operand),expected){
  t.Fatal("actual original checked selected call+post-result conversion occurrence roster differs")
 }
 if x.orderedDirectArguments(ix,ce,call,directFamilySignature(p,helper.Signature),1,sampled,invoke){
  t.Fatal("actual prior source-only retained result context unexpectedly admitted the select")
 }
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("unrelated checked closure source inventory differs")}
 edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if accepted||edges!=nil||targets!=nil{t.Fatal("actual prior retained region source receipt unexpectedly admitted select context")}
 // Separately measured original source/physical distinction and old
 // refusal only. No transport, ordinary readiness branch, executed
 // select choice, general metadata exemption or unique cause claimed.
}
