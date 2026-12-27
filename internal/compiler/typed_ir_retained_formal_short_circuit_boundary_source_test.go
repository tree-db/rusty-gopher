package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Measure a genuinely block-crossing original data operand to the
// one actual private direct helper before or after its immutable
// sampled callable argument. Existing checked short-circuit origin
// and complete physical CFG evidence is established independently;
// the prior retained direct transfer receipt is separately observed
// to refuse this shape. No runtime or new cross-frame authority.
func TestTypedIRRetainedFormalShortCircuitArgumentBaseline(t *testing.T){
 for _,tc:=range []struct{name,formal,args string;data,callable int;token token.Token; constants [2]int64; flags [2]bool}{
  {"later-callable-after-and","ok bool,f func(int)int","tick(marks,1,false)&&tick(marks,2,true),copied",0,1,token.LAND,[2]int64{1,2},[2]bool{false,true}},
  {"first-callable-before-or","f func(int)int,ok bool","copied,tick(marks,3,true)||tick(marks,4,false)",1,0,token.LOR,[2]int64{3,4},[2]bool{true,false}},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Counter struct{ Rows []int }
func(c Counter) Add(n int)int{c.Rows[0]+=n;return c.Rows[0]}
func tick(marks map[int]int,n int,answer bool)bool{
 marks[1]=marks[1]*10+n
 return answer
}
func apply(`+tc.formal+`)int{
 n:=2
 if ok{n=5}
 return f(n)
}
func worker(out chan any){out<-uint16(6)}
func main(){
 marks:=map[int]int{1:1}
 old:=[]int{4,5}
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
 result:=apply(`+tc.args+`)
 println(result,old[0],marks[1],(<-out).(uint16))
}
`)
   entry:=p.Function(p.Entry)
   if entry==nil{t.Fatal("actual original caller missing")}
   files:=newTypedIRRecursiveMethodFileIndex(p)
   ix:=newTypedIRStaticCallableIndex(b,entry,files)
   census:=newTypedIRRetainedMethodCensus(p)
   frame:=newTypedIRRetainedMethodFrame(ix,census)
   if ix==nil||census==nil||frame==nil{t.Fatal("actual checked caller index/census missing")}
   var ctor,call IRInstr
   var form,invoke typedIRStaticCallablePosition
   var helper *IRFunction
   workers:=0
   for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
    if op.Op==IRGo{workers++}
    if op.Op==IRMethodRef{
     if form.block!=0{t.Fatal("actual unique sampled original differs")}
     ctor=op;form=typedIRStaticCallablePosition{block.ID,j}
    }
    if op.Op!=IRCall||op.Callee!=0{continue}
    target,ok:=typedIRRegionDirectTarget(b,entry,op)
    if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="apply"{continue}
    if helper!=nil{t.Fatal("actual unique private direct helper differs")}
    helper=target;call=op;invoke=typedIRStaticCallablePosition{block.ID,j}
   }}
   if workers!=1||form.block==0||helper==nil||invoke.block==0||len(call.Inputs)!=2||len(call.Results)!=1{
    t.Fatal("actual sampled original, direct helper and separate worker roster missing")
   }
   root,ok:=frame.initializeSlot(ctor,form)
   if !ok||root==nil||root.object.Name()!="root"{t.Fatal("actual immutable original sampled root missing")}
   target,sig,ok:=typedIRRetainedBoundMethodConstructor(frame,ctor,form,root.rhs,root.actual)
   if !ok||target==nil||sig==nil{t.Fatal("actual independently checked selected concrete method target missing")}
   var copied *typedIRRetainedSlotInitialization
   for _,id:=range frame.roots[root.slot]{
    uses:=frame.placeUses[id];if len(uses)!=1{t.Fatal("actual unique root physical place use differs")}
    op,ok:=frame.instruction(uses[0]);if !ok{t.Fatal("actual root physical use missing")}
    if op.Op!=IRLoad{continue}
    if copied!=nil{t.Fatal("actual unique root copy differs")}
    copied,ok=frame.initializeSlot(op,uses[0])
    if !ok||copied==nil||copied.object.Name()!="copied"||!types.Identical(copied.actual,sig){t.Fatal("actual checked immutable short copy missing")}
    id,yes:=copied.rhs.(*ast.Ident)
    if !yes||ix.base.source.Info.Uses[id]!=root.object{t.Fatal("actual unmodified copy source root differs")}
   }
   if copied==nil||len(frame.roots[root.slot])!=2||len(frame.roots[copied.slot])!=2||
      len(census.checkedUses(ix.base.source,root.object))!=1||len(census.checkedUses(ix.base.source,copied.object))!=1{
    t.Fatal("actual original whole/private root and copy census differs")
   }
   sampled:=ix.positions[call.Inputs[tc.callable]]
   load,ok:=ix.producer(call.Inputs[tc.callable])
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=copied.slot||
      len(frame.inputUses[call.Inputs[tc.callable]])!=1||frame.inputUses[call.Inputs[tc.callable]][0]!=invoke||
      !frame.dominates(copied.store,sampled)||!frame.dominates(sampled,invoke)||!frame.once(sampled.block)||!frame.once(invoke.block){
    t.Fatal("actual unique sampled local direct-helper operand order differs")
   }
   expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||source!=ix.base.source{t.Fatal("actual checked original direct invocation missing")}
   ce:=expr.(*ast.CallExpr)
   id,ok:=ast.Unparen(ce.Args[tc.callable]).(*ast.Ident)
   direct,yes:=ast.Unparen(ce.Fun).(*ast.Ident)
   binary,bOK:=ast.Unparen(ce.Args[tc.data]).(*ast.BinaryExpr)
   if !ok||!yes||!bOK||binary.Op!=tc.token||source.Info.Types[binary].Value!=nil||
      source.Info.Uses[id]!=copied.object||source.Info.Uses[direct]!=source.Info.Defs[helper.Decl.Name]{
    t.Fatal("actual original checked nonconstant short-circuit/direct helper/immutable operand identities differ")
   }
   helperIndex:=newTypedIRStaticCallableIndex(b,helper,files)
   helperFrame:=newTypedIRRetainedMethodFrame(helperIndex,census)
   if helperIndex==nil||helperFrame==nil{t.Fatal("actual independently checked helper formal source frame missing")}
   x:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
    switch f{case entry:return frame;case helper:return helperFrame};return nil
   }}
   if !x.actualReference(helper,typedIRParentRegionSite{entry,invoke.block,invoke.index})||
      len(x.references[helper.Symbol])!=1||len(census.checkedUses(source,source.Info.Uses[direct]))!=1{
    t.Fatal("actual unique direct helper physical/lexical incoming site differs")
   }
   formal,ok:=x.formalRoot(helperFrame,sig,tc.callable)
   if !ok||formal==nil||formal.slot!=helper.Params[tc.callable]{t.Fatal("actual independently checked flattened selected callable formal missing")}
   graph,ok:=helperFrame.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
   if !ok||graph==nil||len(graph.storage)!=1||len(graph.calls)!=1||graph.transfer!=nil{
    t.Fatal("actual independently checked helper terminal/materialized storage graph differs")
   }
   // Recover the actual checked short-circuit merge root and its
   // physical temporary/CFG, not an authored truth table.
   boolRoot:=call.Inputs[tc.data]
   merged,ok:=ix.producer(boolRoot);mergeAt:=ix.positions[boolRoot]
   if !ok||merged.Op!=IRLoad||len(merged.Places)!=1||mergeAt.index!=0||
      !types.Identical(typedIRMethodSiteValueType(p,entry,boolRoot),types.Typ[types.Bool]){
    t.Fatal("actual short-circuit merge bool load differs")
   }
   temporary:=entry.Places[merged.Places[0]].Symbol
   if temporary==0||p.Symbols[temporary].Object!=nil||len(frame.symbolEffects[temporary])!=1{
    t.Fatal("actual original private checker short-circuit temp differs")
   }
   decl:=frame.symbolEffects[temporary][0]
   branch:=entry.Blocks[decl.block]
   if branch.Term.Kind!=IRBranch||len(branch.Term.Inputs)!=1||len(branch.Term.Targets)!=2||
      branch.Term.Span!=p.SpanNode(binary)||decl.block==mergeAt.block{t.Fatal("actual checked original short-circuit branch/merge differs")}
   leftValue:=branch.Term.Inputs[0]
   rhs,skip:=branch.Term.Targets[0],branch.Term.Targets[1]
   if binary.Op==token.LOR{rhs,skip=skip,rhs}
   if rhs==skip||rhs==mergeAt.block||skip==mergeAt.block||rhs==decl.block||skip==decl.block{t.Fatal("actual source branch orientation differs")}
   var rightValue IRValueID
   stores:=0
   for _,place:=range frame.roots[temporary]{for _,pos:=range frame.placeUses[place]{
    op,ok:=frame.instruction(pos);if !ok{t.Fatal("actual short-circuit temp physical use missing")}
    if op.Op!=IRStore{continue}
    stores++
    if pos.block==skip&&(len(op.Inputs)!=1||op.Inputs[0]!=leftValue){t.Fatal("actual skipped-arm store does not preserve original left")}
    if pos.block==rhs{
     if len(op.Inputs)!=1||rightValue!=0{t.Fatal("actual RHS temp store differs")};rightValue=op.Inputs[0]
    }
   }}
   if stores!=3||rightValue==0||entry.Blocks[skip].Term.Kind!=IRJump||entry.Blocks[rhs].Term.Kind!=IRJump||
      len(entry.Blocks[skip].Term.Targets)!=1||len(entry.Blocks[rhs].Term.Targets)!=1||
      entry.Blocks[skip].Term.Targets[0]!=mergeAt.block||entry.Blocks[rhs].Term.Targets[0]!=mergeAt.block{
    t.Fatal("actual checked independent short-circuit phi stores/join differ")
   }
   var tick *IRFunction
   for k,operand:=range []ast.Expr{binary.X,binary.Y}{
    arg,ok:=ast.Unparen(operand).(*ast.CallExpr)
    v:=[]IRValueID{leftValue,rightValue}[k]
    op,label:=ix.producer(v)
    selected,yes:=typedIRRegionDirectTarget(b,entry,op)
    if !ok||!label||!yes||selected==nil||selected.Decl==nil||selected.Decl.Name.Name!="tick"||
       len(op.Inputs)!=3||len(op.Results)!=1||op.Results[0]!=v||op.Span!=p.SpanNode(arg)||
       ix.positions[v].block!=[]IRBlockID{decl.block,rhs}[k]{t.Fatal("actual independently checked original left/RHS helper producer differs")}
    if tick!=nil&&tick!=selected{t.Fatal("actual independent source effect target differs")};tick=selected
    mark,ok:=ix.producer(op.Inputs[0]);ident,yes:=ast.Unparen(arg.Args[0]).(*ast.Ident)
    if !ok||!yes||mark.Op!=IRLoad||len(mark.Places)!=1||entry.Places[mark.Places[0]].Symbol==0||
       p.Symbols[entry.Places[mark.Places[0]].Symbol].Object!=source.Info.Uses[ident]||ident.Name!="marks"{
     t.Fatal("actual same original source audit map load differs")
    }
    number,ok:=ix.producer(op.Inputs[1]);truth,yes:=ix.producer(op.Inputs[2])
    if !ok||!yes||number.Op!=IRConst||number.Constant==nil||truth.Op!=IRConst||truth.Constant==nil||
       truth.Constant.Kind()!=constant.Bool||constant.BoolVal(truth.Constant)!=tc.flags[k]{
     t.Fatal("actual distinct source effect/answer constants differ")
    }
    n,ok:=constant.Int64Val(number.Constant);if !ok||n!=tc.constants[k]{t.Fatal("actual exact ordered audit effect constant differs")}
   }
   // Discover the actual earliest evaluated original left operand
   // producer from its existing complete checked graph. The boundary
   // is a real preceding physical instruction, not a source guess.
   footprint:=typedIRCheckedArgumentProducerFootprint(ix,binary.X,leftValue,typedIRStaticCallablePosition{decl.block,-1},invoke)
   if footprint==nil||len(footprint.physicalProducers)==0{t.Fatal("actual original left source producer footprint missing")}
   earliest:=footprint.end.index
   for pos:=range footprint.physicalProducers{
    if pos.block!=decl.block||pos.index<0{t.Fatal("actual left original physical producer crosses condition block")}
    if pos.index<earliest{earliest=pos.index}
   }
   boundary:=typedIRStaticCallablePosition{decl.block,earliest-1}
   if boundary.index<0{t.Fatal("actual real preceding instruction boundary missing")}
   footprint.after=boundary
   if !footprint.orderedEffectsFromActualBoundary(binary.X,true)||ix.explicitOriginFlow(nil,frame)==nil{
    t.Fatal("actual left physical/event order and existing checked CFG proof missing")
   }
   if tc.callable==0{
    if sampled!=boundary||sampled.block==invoke.block{t.Fatal("actual callable sampled before distinct condition/merge invocation blocks differs")}
   }else if sampled.block!=invoke.block||sampled.block!=mergeAt.block||!ix.dominates(mergeAt,sampled){
    t.Fatal("actual callable after original short-circuit merge differs")
   }
   corridor:=&typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},edges:map[IRBlockID]IRTerminator{}}
   proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:boundary,
    authenticated:corridor.rows,corridor:corridor}
   if !proof.value(ce.Args[tc.data],boolRoot,types.Typ[types.Bool],invoke,0,true){
    t.Fatal("actual existing checked explicit short-circuit origin/temp/physical CFG proof missing")
   }
   previous:=mergeAt
   if tc.callable==1{
    if corridor.rows[sampled]{t.Fatal("original independent callable load unexpectedly borrowed by boolean proof")}
    corridor.rows[sampled]=true // independently authenticated whole immutable source load above
    previous=sampled
   }
   if !corridor.complete(ix,frame,boundary,invoke)||
      !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invoke,nil,call){
    t.Fatal("actual independently complete all-path checked expression corridor and original invocation tail differs")
   }
   if tc.callable==1&&x.orderedDirectArguments(ix,ce,call,directFamilySignature(p,helper.Signature),1,sampled,invoke){
    t.Fatal("actual old same-block later direct argument receipt unexpectedly supports cross-block operand")
   }
   closures,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||closures==nil{t.Fatal("unrelated checked closure source inventory differs")}
   edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if accepted||edges!=nil||targets!=nil{t.Fatal("actual old retained source receipt unexpectedly admitted cross-block operand")}
   // Separate source-only evidence. No product, region/runtime or
   // unique cause beyond these measured source receipts is claimed.
  })
 }
}
