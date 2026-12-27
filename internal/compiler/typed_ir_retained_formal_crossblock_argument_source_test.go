package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Reuse the independently established checked data origin CFG
// corridor for the actual private direct helper, including a genuine
// short-circuit data operand before or after its sampled callable.
// The two prior source boundary shapes now require a complete
// original ordinary retained source receipt, with the checked
// branch orientation preserved.
func TestTypedIRRetainedFormalShortCircuitArguments(t *testing.T){
 for _,tc:=range []struct{name,formal,args string;data,callable int;token token.Token; constants [2]int64; flags [2]bool;rowZero bool}{
  {"later-callable-after-and","ok bool,f func(int)int","tick(marks,1,false)&&tick(marks,2,true),copied",0,1,token.LAND,[2]int64{1,2},[2]bool{false,true},false},
  {"first-callable-before-or","f func(int)int,ok bool","copied,tick(marks,3,true)||tick(marks,4,false)",1,0,token.LOR,[2]int64{3,4},[2]bool{true,false},false},
  {"later-callable-real-row-zero","ok bool,f func(int)int","tick(marks,5,true)&&tick(marks,6,false),copied",0,1,token.LAND,[2]int64{5,6},[2]bool{true,false},true},
 }{
  t.Run(tc.name,func(t *testing.T){
   invokeSource:="result:=apply("+tc.args+")\n println(result,old[0],marks[1],(<-out).(uint16))"
   if tc.rowZero{
    // Branch into a genuinely separate non-reentered block. A bare
    // println argument introduces no result-local declaration before
    // the earliest independently checked operand producer.
    invokeSource="if old[0]>0{println(apply("+tc.args+"))}\n println(old[0],marks[1],(<-out).(uint16))"
   }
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
 `+invokeSource+`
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
   // is a real preceding physical instruction, except the genuine
   // row-zero case whose checked first producer has no predecessor.
   footprint:=typedIRCheckedArgumentProducerFootprint(ix,binary.X,leftValue,typedIRStaticCallablePosition{decl.block,-1},invoke)
   if footprint==nil||len(footprint.physicalProducers)==0{t.Fatal("actual original left source producer footprint missing")}
   earliest:=footprint.end.index
   for pos:=range footprint.physicalProducers{
    if pos.block!=decl.block||pos.index<0{t.Fatal("actual left original physical producer crosses condition block")}
    if pos.index<earliest{earliest=pos.index}
   }
   boundary:=typedIRStaticCallablePosition{decl.block,earliest-1}
   if tc.rowZero{
    first:=typedIRStaticCallablePosition{decl.block,0}
    if earliest!=0||boundary.index!=-1||decl.block==entry.Entry||!frame.once(decl.block)||
       !footprint.physicalProducers[first]||len(branch.Instrs)==0||
       branch.Instrs[0].Op!=IRLoad||len(branch.Instrs[0].Results)!=1{
     t.Fatal("actual first argument producer is not physical row zero in a distinct non-reentered block")
    }
    originalLeft,ok:=ix.producer(leftValue)
    if !ok||len(originalLeft.Inputs)!=3||ix.positions[originalLeft.Inputs[0]]!=first||
       branch.Instrs[0].Results[0]!=originalLeft.Inputs[0]{
     t.Fatal("actual row-zero source audit-map producer must be used by the checked first operand")
    }
   }else if boundary.index<0{t.Fatal("actual real preceding instruction boundary missing")}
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
   if !corridor.completeFromBoundary(ix,frame,boundary,invoke,tc.rowZero)||
      !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invoke,nil,call){
    t.Fatal("actual independently complete all-path checked expression corridor and original invocation tail differs")
   }
   if tc.callable==1&&x.orderedDirectArguments(ix,ce,call,directFamilySignature(p,helper.Signature),1,sampled,invoke){
    t.Fatal("actual old same-block later direct argument receipt unexpectedly supports cross-block operand")
   }
   if !x.orderedCrossBlockDirectArguments(frame,ce,call,directFamilySignature(p,helper.Signature),tc.callable,sampled,invoke){
    t.Fatal("actual reusable complete cross-block original direct argument receipt missing")
   }
   inspect:=func(){
    t.Helper()
    closures,ok:=prepareTypedIRRegionImmediateClosures(b)
    if !ok||closures==nil{t.Fatal("unrelated checked closure source inventory differs")}
    edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
    if !accepted||len(edges)!=2||len(targets)!=1||!targets[target]||len(closures.retainedMethodCopies)!=1{
     t.Fatal("actual retained source receipt did not admit genuine complete cross-block original operand")
    }
    for _,receipt:=range closures.retainedMethodCopies{
     if receipt==nil||receipt.owner!=entry||receipt.target!=target||receipt.transfer==nil||
        receipt.transfer.helper!=helper||receipt.transfer.argument!=tc.callable||receipt.transfer.load!=sampled||
        receipt.transfer.call!=invoke||receipt.transfer.graph==nil||len(receipt.transfer.graph.calls)!=1{
      t.Fatal("actual final independently checked selected original source/physical direct transfer differs")
     }
    }
   }
   inspect()
   // The actual branch's two targets form a valid checked diamond
   // either way. Change only their orientation (same SSA and stores)
   // so the proof must derive source &&/|| evaluation order.
   originalTerm:=entry.Blocks[decl.block].Term
   wrong:=originalTerm;wrong.Targets=append([]IRBlockID(nil),originalTerm.Targets...)
   wrong.Targets[0],wrong.Targets[1]=wrong.Targets[1],wrong.Targets[0]
   entry.Blocks[decl.block].Term=wrong
   restore:=func(){entry.Blocks[decl.block].Term=originalTerm};defer restore()
   if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual reversed checked branch target mutant must remain verifier-valid",e)}
   invalid,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||invalid==nil{t.Fatal("unrelated closure source inventory changed")}
   edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,invalid)
   if accepted||edges!=nil||targets!=nil{t.Fatal("wrong source short-circuit branch orientation borrowed ordinary direct transfer authority")}
   restore()
   if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original complete source IR did not restore",e)}
   inspect()
   if tc.callable==0{
    // Move the independently identified original immutable callable
    // load onto the wrong side of this exact short-circuit merge.
    // Retain the physical result, span, place and real call input.
    // Its new position is still a valid SSA predecessor of the
    // invocation, not an invalid missing/duplicate producer mutant.
    if sampled.block==mergeAt.block||sampled.index<0||mergeAt.index!=0||load.Op!=IRLoad||len(load.Results)!=1||
       load.Results[0]!=call.Inputs[0]{t.Fatal("actual prior sampled callable movement controls missing")}
    fromBlock,toBlock:=&entry.Blocks[sampled.block],&entry.Blocks[mergeAt.block]
    originalFrom,originalTo:=fromBlock.Instrs,toBlock.Instrs
    if sampled.index>=len(originalFrom)||mergeAt.index>=len(originalTo)||
       !ix.instructionAt(sampled,load)||!ix.instructionAt(mergeAt,merged){
     t.Fatal("actual independent source load and merge row differ before mutation")
    }
    moved:=originalFrom[sampled.index]
    left:=append([]IRInstr(nil),originalFrom[:sampled.index]...)
    left=append(left,originalFrom[sampled.index+1:]...)
    right:=append([]IRInstr(nil),originalTo[:mergeAt.index+1]...)
    right=append(right,moved);right=append(right,originalTo[mergeAt.index+1:]...)
    fromBlock.Instrs,toBlock.Instrs=left,right
    restoreLoad:=func(){fromBlock.Instrs,toBlock.Instrs=originalFrom,originalTo};defer restoreLoad()
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual wrong-side load must remain otherwise verifier-valid",e)}
    fresh:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
    if fresh==nil{t.Fatal("actual mutated checked physical index missing")}
    movedAt:=fresh.positions[moved.Results[0]]
    boolAt:=fresh.positions[boolRoot]
    callAt:=fresh.positions[call.Results[0]]
    if movedAt!=(typedIRStaticCallablePosition{mergeAt.block,mergeAt.index+1})||
       boolAt!=mergeAt||!fresh.dominates(boolAt,movedAt)||!fresh.dominates(movedAt,callAt)||
       !fresh.instructionAt(movedAt,moved)||!fresh.instructionAt(callAt,call){
     t.Fatal("actual wrong-side load must still dominate the exact unchanged invocation")
    }
    altered,ok:=prepareTypedIRRegionImmediateClosures(b)
    if !ok||altered==nil{t.Fatal("unrelated closure source inventory changed")}
    wrongEdges,wrongTargets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,altered)
    if accepted||wrongEdges!=nil||wrongTargets!=nil{t.Fatal("wrong-side sampled callable load acquired original ordered transfer receipt")}
    restoreLoad()
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original callable load did not restore",e)}
    inspect()
   }
  })
 }
}

// Separate fresh planned whole-command source: one short-circuit
// before a later callable and another after a first callable, both
// with independently deferred named-slice argument assignment in
// the real final block. Actual ordinary shared-cut and emitted source,
// no application execution here.
func TestTypedIRRetainedCrossBlockArgumentPlannedParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-crossblock-argument-parity","main.go"))
 if e!=nil||len(raw)!=1150||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="8aef8a0718b75e43a7b8191cb649939b975daa1f"{
  t.Fatal("different planned fresh cross-block argument source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual checked command caller missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.mixed[entry]{
  t.Fatal("actual independent ordinary cross-block argument/shared worker region missing",e)
 }
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("actual unrelated closure source inventory missing")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(edges)!=4||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
  t.Fatal("actual two independent sampled roots/direct private helper terminal edges missing")
 }
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if index==nil{t.Fatal("actual checked caller index missing")}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:index.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 seen:=map[string]bool{}
 for _,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||receipt.owner!=entry||receipt.target==nil||!plan.region.owns(receipt.target)||
     receipt.transfer==nil||receipt.transfer.helper==nil||!plan.region.owns(receipt.transfer.helper)||
     receipt.transfer.graph==nil||len(receipt.transfer.graph.calls)!=1{
   t.Fatal("actual final independent ordinary sampled target/formal graph differs")
  }
  edge:=receipt.transfer
  name:=edge.helper.Decl.Name.Name
  dataArg,boolArg,callableArg:=2,0,1
  if name=="after"{dataArg,boolArg,callableArg=1,2,0}else if name!="before"{t.Fatal("actual distinct selected original helper differs")}
  if seen[name]||edge.argument!=callableArg{t.Fatal("actual selected original helper argument identity differs")}
  seen[name]=true
  call:=entry.Blocks[edge.call.block].Instrs[edge.call.index]
  if len(call.Inputs)!=3||len(call.Results)!=1||!plan.region.at(entry,edge.call.block,edge.call.index,call)||
     !plan.region.value(entry,call.Inputs[callableArg]){t.Fatal("actual selected direct call/callable physical ordinary custody differs")}
  expr,source,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||source!=index.base.source{t.Fatal("actual original checked direct helper call missing")}
  ce:=expr.(*ast.CallExpr)
  binary,ok:=ast.Unparen(ce.Args[boolArg]).(*ast.BinaryExpr)
  if !ok||name=="before"&&binary.Op!=token.LAND||name=="after"&&binary.Op!=token.LOR||
     source.Info.Types[binary].Value!=nil{t.Fatal("actual original distinct nonconstant short-circuit data argument differs")}
  boolAt:=index.positions[call.Inputs[boolArg]]
  if boolAt.block!=edge.call.block||boolAt.index!=0||name=="before"&&
      (edge.load.block!=edge.call.block||!index.dominates(boolAt,edge.load))||name=="after"&&
      (edge.load.block==edge.call.block||!index.dominates(edge.load,boolAt)){
   t.Fatal("actual source BEFORE/AFTER evaluated bool and independently sampled callable position differs")
  }
  destination:=directFamilySignature(p,edge.helper.Signature).Params().At(dataArg).Type()
  converted:=call.Inputs[dataArg]
  original,actual,ok:=proof.checkedAssignmentRoot(ce.Args[dataArg],call.Span,converted,destination,edge.call)
  if !ok||actual==nil||destination==nil{t.Fatal("actual deferred assignment source root missing")}
  named,nOK:=types.Unalias(actual).(*types.Named)
  slice,sOK:=types.Unalias(destination).(*types.Slice)
  if !ok||!nOK||!sOK||!types.Identical(named.Underlying(),slice)||original==converted||
     index.positions[converted]!=(typedIRStaticCallablePosition{edge.call.block,edge.call.index-1})||
     !index.dominates(boolAt,index.positions[converted])||!plan.region.value(entry,converted){
   t.Fatal("actual original named-slice data assignment is not exactly deferred to final invocation after short-circuit")
  }
  if name=="after"&&!index.dominates(index.positions[original],boolAt){
   t.Fatal("actual independent named-slice source argument must precede later bool evaluation")
  }
 }
 if len(seen)!=2{t.Fatal("actual two distinct original direct helpers missing")}
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_map::Map<i64, i64>","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual cross-block ordinary/shared source emission missing",marker)}
 }
}
