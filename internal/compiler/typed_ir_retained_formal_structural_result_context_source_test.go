package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// These are distinct original checked consumer shapes, not a
// source-name whitelist. Each actual later formal transfer has one
// independently sampled method and copied private value. The original
// result's contextual assignment is consumed exactly once by its
// actual checked structural operand or standalone send.
func TestTypedIRRetainedLaterFormalStructuralAndComputedResultContexts(t *testing.T){
 common:=`package main
type Result []int
type Pair struct{ A,B []int }
type Counter struct{Rows Result}
func(c Counter) Add(n int) Result{c.Rows[0]+=n;return c.Rows}
func apply(n int, f func(int) Result) Result{return f(n)}
func channel(sink chan []int) chan []int{return sink}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 alternate:=[]int{8,9}
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
`
 for _,tc:=range []struct{name,body string; literal,computed,parenthesized bool; selected,ordinal int}{
  {"slice-first",`
 pair:=[][]int{apply(5,copied),alternate}
 println(pair[0][0],pair[1][0],old[0],(<-out).(uint16))
`,true,false,false,0,0},
  {"keyed-array-later",`
 pair:=[2][]int{1:alternate,0:(apply(5,copied))}
 println(pair[0][0],pair[1][0],old[0],(<-out).(uint16))
`,true,false,true,1,0},
  {"keyed-record-later",`
 pair:=Pair{B:alternate,A:(apply(5,copied))}
 println(pair.A[0],pair.B[0],old[0],(<-out).(uint16))
`,true,false,true,1,0},
  {"standalone-local-parenthesized",`
 sink:=make(chan []int,1)
 sink<-(apply(5,copied))
 recv:=<-sink
 println(recv[0],alternate[0],old[0],(<-out).(uint16))
`,false,false,true,0,0},
  {"standalone-computed",`
 sink:=make(chan []int,1)
 channel(sink)<-apply(5,copied)
 recv:=<-sink
 println(recv[0],alternate[0],old[0],(<-out).(uint16))
`,false,true,false,0,0},
  {"standalone-computed-parenthesized",`
 sink:=make(chan []int,1)
 channel(sink)<-(apply(5,copied))
 recv:=<-sink
 println(recv[0],alternate[0],old[0],(<-out).(uint16))
`,false,true,true,0,0},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,common+tc.body+"}\n")
   entry:=p.Function(p.Entry)
   if entry==nil{t.Fatal("actual original caller missing")}
   inspect:=func()*typedIRRetainedFormalTransfer{
    t.Helper()
    closures,ok:=prepareTypedIRRegionImmediateClosures(b)
    if !ok||closures==nil{t.Fatal("actual independent closure source inventory missing")}
    edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
    if !ok||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
     t.Fatal("actual exact selected bound method/formal/terminal receipt missing",ok,len(edges),len(targets))
    }
    for _,receipt:=range closures.retainedMethodCopies{
     if receipt==nil||receipt.owner!=entry||!receipt.method||receipt.target==nil||!targets[receipt.target]||
        len(receipt.storage)!=2||receipt.storage[1].from!=receipt.slot||
        receipt.transfer==nil||receipt.transfer.argument!=1||receipt.transfer.helper==nil||
        receipt.transfer.graph==nil||len(receipt.transfer.graph.calls)!=1||len(receipt.transfer.graph.storage)!=1||
        receipt.transfer.formal!=receipt.transfer.helper.Params[1]{t.Fatal("actual independent immutable local copy and private formal/body differs")}
     return receipt.transfer
    }
    t.Fatal("actual unique retained receipt missing");return nil
   }
   edge:=inspect()
   block:=&entry.Blocks[edge.call.block]
   call:=block.Instrs[edge.call.index]
   actual,ok:=typedIRRegionDirectTarget(b,entry,call)
   if !ok||actual!=edge.helper||len(call.Results)!=1||len(call.Inputs)!=2{t.Fatal("actual selected helper invocation differs")}
   ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
   if ix==nil{t.Fatal("actual checked caller index missing")}
   expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||source!=ix.base.source{t.Fatal("actual original helper expression missing")}
   ce:=expr.(*ast.CallExpr)
   x:=&typedIRRetainedFormalTransferIndex{bindings:b}
   context:=x.directResultContext(ix,ce)
   if context.operand==nil||ast.Unparen(context.operand)!=ce||
      (p.SpanNode(context.operand)!=call.Span)!=tc.parenthesized{
    t.Fatal("actual checked original context operand/bare call span identity differs")
   }
   convertAt:=typedIRStaticCallablePosition{edge.call.block,edge.call.index+1}
   conversion:=block.Instrs[convertAt.index]
   if conversion.Op!=IRConvert||conversion.Span!=p.SpanNode(context.operand)||len(conversion.Inputs)!=1||
      conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1{t.Fatal("actual contextual result conversion original source identity differs")}
   result,value:=call.Results[0],conversion.Results[0]
   original:=typedIRMethodSiteValueType(p,entry,result)
   destination:=typedIRMethodSiteValueType(p,entry,value)
   named,nOK:=types.Unalias(original).(*types.Named)
   slice,sOK:=types.Unalias(destination).(*types.Slice)
   if !nOK||!sOK||!types.Identical(named.Underlying(),slice)||types.Identical(original,destination)||
      !types.AssignableTo(original,destination)||!types.Identical(source.Info.TypeOf(ce),original){
    t.Fatal("actual checked named result/unnamed field or element assignment differs")
   }
   frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
   if frame==nil||len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=convertAt||
      len(frame.inputUses[value])!=1||frame.nonInput[result]||frame.nonInput[value]{t.Fatal("actual unique conversion/result consumer physical use census differs")}
   consumerAt:=frame.inputUses[value][0]
   consumer,ok:=frame.instruction(consumerAt)
   if !ok||consumerAt.block!=edge.call.block||!ix.dominates(convertAt,consumerAt){t.Fatal("actual exact following consumer differs")}
   wrong:=consumer;wrong.Inputs=append([]IRValueID(nil),consumer.Inputs...)
   if tc.literal{
    literal:=context.literal
    if literal==nil||context.send!=nil||len(literal.Elts)!=2||consumer.Op!=IRComposite||
       consumer.Span!=p.SpanNode(literal)||len(consumer.Results)!=1||len(consumer.Inputs)!=2||
       consumer.Inputs[tc.selected]!=value||len(consumer.CompositeKeys)!=2||
       len(consumer.CompositeKeys[tc.selected])!=1||consumer.CompositeKeys[tc.selected][0]!=tc.ordinal{
     t.Fatal("actual direct literal selected structural operand/ordinal differs")
    }
    operand:=literal.Elts[tc.selected]
    if key,ok:=operand.(*ast.KeyValueExpr);ok{operand=key.Value}
    if operand!=context.operand{t.Fatal("actual selected source literal operand differs")}
    other:=consumer.Inputs[1-tc.selected]
    if other==value||!types.Identical(typedIRMethodSiteValueType(p,entry,other),destination)||
       !ix.dominates(ix.positions[other],consumerAt)||tc.selected==0&&!ix.dominates(convertAt,ix.positions[other])||
       tc.selected==1&&!ix.dominates(ix.positions[other],ix.positions[call.Inputs[0]]){
     t.Fatal("actual independent ordered same-typed literal operand differs")
    }
    wrong.Inputs[tc.selected]=other
   }else{
    stmt:=context.send
    if stmt==nil||context.literal!=nil||stmt.Value!=context.operand||consumer.Op!=IRChanSend||
       len(consumer.Inputs)!=2||consumer.Inputs[1]!=value||consumer.Span!=p.SpanNode(stmt)||
       !ix.dominates(ix.positions[consumer.Inputs[0]],ix.positions[call.Inputs[0]]){
     t.Fatal("actual standalone earlier channel producer and checked send statement differs")
    }
    if tc.computed{
     channel,ok:=ix.producer(consumer.Inputs[0])
     target,yes:=typedIRRegionDirectTarget(b,entry,channel)
     if !ok||!yes||target==nil||target.Decl==nil||target.Decl.Name.Name!="channel"||
        len(channel.Inputs)!=1||len(channel.Results)!=1||channel.Span!=p.SpanNode(stmt.Chan)||
        !types.Identical(typedIRMethodSiteValueType(p,entry,channel.Inputs[0]),typedIRMethodSiteValueType(p,entry,consumer.Inputs[0])){
      t.Fatal("actual checked computed channel and same-typed earlier input differs")
     }
     // Keep the original result conversion and unique send value
     // use intact; only the checked computed channel's origin changes.
     wrong.Inputs[0]=channel.Inputs[0]
    }else{
     var alternate IRValueID
     for _,bb:=range entry.Blocks[1:]{for _,op:=range bb.Instrs{
      if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
      pl:=entry.Places[op.Places[0]]
      if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object==nil||p.Symbols[pl.Symbol].Object.Name()!="alternate"{continue}
      if alternate!=0{t.Fatal("actual unique alternate source value differs")};alternate=op.Inputs[0]
     }}
     if alternate==0||alternate==value||!types.Identical(typedIRMethodSiteValueType(p,entry,alternate),destination)||
        !ix.dominates(ix.positions[alternate],consumerAt){t.Fatal("actual independently evaluated same-type alternate value missing")}
     wrong.Inputs[1]=alternate
    }
   }
   reject:=func(label string){
    t.Helper()
    if e:=verifyTypedIR(p);e!=nil{t.Fatal(label+" mutant must remain verifier-valid",e)}
    closures,ok:=prepareTypedIRRegionImmediateClosures(b)
    if !ok||closures==nil{t.Fatal("unrelated closure source inventory changed")}
    edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
    if ok||edges!=nil||targets!=nil{t.Fatal(label+" borrowed contextual result authority")}
   }
   restore:=func(){block.Instrs[consumerAt.index]=consumer;block.Instrs[convertAt.index]=conversion};defer restore()
   block.Instrs[consumerAt.index]=wrong
   reject("wrong same-typed real consumer operand")
   restore()
   if tc.parenthesized{
    // An otherwise well-formed conversion stamped only at the
    // inner call cannot borrow the checked outer operand's span.
    forged:=conversion;forged.Span=call.Span
    block.Instrs[convertAt.index]=forged
    reject("wrong original wrapper conversion span")
    restore()
   }
   if tc.name=="slice-first"{
    // Both the original post-call assignment and the following
    // alternate slice load are independent physical SSA producers
    // consumed by the later literal. Shift only their order and
    // give the conversion the enclosing literal's valid span. The
    // selected source still requires its actual contextual result
    // conversion: it cannot disappear outside bare/wrapper census.
    other:=ix.positions[consumer.Inputs[1]]
    if other.block!=convertAt.block||other.index!=convertAt.index+1||other.index>=consumerAt.index{
     t.Fatal("actual consecutive independent next literal operand missing")
    }
    row:=block.Instrs[other.index]
    if row.Op!=IRLoad||len(row.Results)!=1||row.Results[0]!=consumer.Inputs[1]||len(row.Inputs)!=0{
     t.Fatal("actual independent evaluated alternative load differs")
    }
    moved:=conversion;moved.Span=p.SpanNode(context.literal)
    // Restore both physical rows even if the adverse proof reports.
    restoreMove:=func(){block.Instrs[convertAt.index]=conversion;block.Instrs[other.index]=row};defer restoreMove()
    block.Instrs[convertAt.index]=row
    block.Instrs[other.index]=moved
    changed:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
    if changed==nil||!typedIRCheckedSameBlockInvocationConversionTail(changed,edge.load,edge.call,nil,call){
     t.Fatal("actual original direct arguments/tail must remain exact under result mutation")
    }
    first:=changed.positions[call.Inputs[0]]
    rows:=map[typedIRStaticCallablePosition]bool{first:true,edge.load:true,edge.call:true}
    oldWindow:=&typedIRRetainedFormalTransferIndex{bindings:b}
    if !oldWindow.completeDirectArgumentRows(changed,p.SpanNode(context.operand),rows){
     t.Fatal("actual original bare/wrapper span roster would already reject moved conversion")
    }
    reject("moved contextual conversion with enclosing source span")
    restoreMove()
   }
   if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original checked source did not restore",e)}
   inspect()
  })
 }
}

// The exact checked source may require no implicit assignment at
// all. Preserve the existing selected formal call receipt when its
// named result already has the original structural element type.
func TestTypedIRRetainedSameTypedLiteralResultNeedsNoConversion(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Result []int
type Ledger struct{ Rows Result }
func(l Ledger) Add(n int) Result{l.Rows[0]+=n;return l.Rows}
func apply(n int,f func(int) Result) Result{return f(n)}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 alternate:=Result{8,9}
 owner:=Ledger{Rows:old}
 root:=owner.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
 pair:=[]Result{(apply(5,copied)),alternate}
 println(pair[0][0],pair[1][0],old[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual ordinary caller missing")}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("actual no-literal callable inventory missing")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
  t.Fatal("identical checked structural destination should preserve original selected formal source receipt")
 }
 var edge *typedIRRetainedFormalTransfer
 for _,receipt:=range closures.retainedMethodCopies{if receipt!=nil{edge=receipt.transfer}}
 if edge==nil||edge.caller!=entry||edge.argument!=1{t.Fatal("actual retained later formal call missing")}
 call:=entry.Blocks[edge.call.block].Instrs[edge.call.index]
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if index==nil||len(call.Results)!=1{t.Fatal("actual selected result index missing")}
 expr,source,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=index.base.source{t.Fatal("actual selected checked original invocation missing")}
 x:=&typedIRRetainedFormalTransferIndex{bindings:b}
 context:=x.directResultContext(index,expr.(*ast.CallExpr))
 if context.literal==nil||context.operand==nil||p.SpanNode(context.operand)==call.Span{
  t.Fatal("actual original parenthesized literal operand differs")
 }
 frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
 if frame==nil||len(frame.inputUses[call.Results[0]])!=1{t.Fatal("actual unique direct literal result consumer missing")}
 consumer,ok:=frame.instruction(frame.inputUses[call.Results[0]][0])
 literalType,yes:=types.Unalias(source.Info.TypeOf(context.literal)).Underlying().(*types.Slice)
 if !ok||!yes||consumer.Op!=IRComposite||len(consumer.Inputs)!=2||consumer.Inputs[0]!=call.Results[0]||
    !types.Identical(literalType.Elem(),source.Info.TypeOf(context.operand))||
    !types.Identical(literalType.Elem(),typedIRMethodSiteValueType(p,entry,call.Results[0])){
  t.Fatal("actual identical original type and result consumed directly without contextual conversion differs")
 }
}

// Go gives an inner pointer-elided literal the checked pointer type;
// the lowerer finds its concrete element layout before binding keyed
// fields. Preserve a same-typed direct result under that existing
// source route, including the original instantiated field identity.
// A converted pointer-elided aggregate remains outside the separate
// structural result-conversion representation proof.
func TestTypedIRRetainedPointerElidedLiteralDestination(t *testing.T){
 for _,tc:=range []struct{name,rowType string;converted bool}{
  {"identical-pointer-elided-field","Result",false},
  {"converted-pointer-elided-field","[]int",true},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Result []int
type Row[T any] struct{ Pad int; Value T }
type Ledger struct{ Rows Result }
func(l Ledger) Add(n int) Result{l.Rows[0]+=n;return l.Rows}
func apply(n int,f func(int) Result) Result{return f(n)}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 owner:=Ledger{Rows:old}
 root:=owner.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
 pair:=[]*Row[`+tc.rowType+`]{{Value:(apply(5,copied))}}
 println(pair[0].Value[0],old[0],(<-out).(uint16))
}
`)
   entry:=p.Function(p.Entry)
   if entry==nil{t.Fatal("actual original caller missing")}
   index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
   if index==nil{t.Fatal("actual checked caller index missing")}
   var call IRInstr
   var invocation typedIRStaticCallablePosition
   for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
    if op.Op!=IRCall||op.Callee!=0{continue}
    target,ok:=typedIRRegionDirectTarget(b,entry,op)
    if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="apply"{continue}
    if invocation.block!=0{t.Fatal("actual unique selected invocation differs")}
    call=op;invocation=typedIRStaticCallablePosition{block.ID,j}
   }}
   if invocation.block==0||len(call.Results)!=1||len(call.Inputs)!=2{t.Fatal("actual direct helper result missing")}
   expr,source,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||source!=index.base.source{t.Fatal("actual original checked invocation missing")}
   ce:=expr.(*ast.CallExpr)
   x:=&typedIRRetainedFormalTransferIndex{bindings:b}
   context:=x.directResultContext(index,ce)
   if context.literal==nil||context.operand==nil||ast.Unparen(context.operand)!=ce||len(context.literal.Elts)!=1||
      p.SpanNode(context.operand)==call.Span{t.Fatal("actual original keyed pointer-elided source operand missing")}
   keyed,ok:=context.literal.Elts[0].(*ast.KeyValueExpr)
   if !ok||keyed.Value!=context.operand{t.Fatal("actual keyed literal operand differs")}
   key,ok:=ast.Unparen(keyed.Key).(*ast.Ident)
   if !ok{t.Fatal("actual checked field key missing")}
   object,ok:=source.Info.Uses[key].(*types.Var)
   if !ok||object==nil||!object.IsField(){t.Fatal("actual original checked field object missing")}
   proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invocation.block}
   originalPointer,ok:=types.Unalias(source.Info.TypeOf(context.literal)).Underlying().(*types.Pointer)
   concretePointer,yes:=types.Unalias(proof.actual(context.literal)).Underlying().(*types.Pointer)
   if !ok||!yes{t.Fatal("actual original/concrete checker pointer-elided literal types differ")}
   original,ok:=types.Unalias(originalPointer.Elem()).Underlying().(*types.Struct)
   concrete,yes:=types.Unalias(concretePointer.Elem()).Underlying().(*types.Struct)
   if !ok||!yes||original.NumFields()!=2||concrete.NumFields()!=2||
      original.Field(1)!=object&&original.Field(1).Origin()!=object.Origin(){
    t.Fatal("actual checked original instantiated field layout/object differs")
   }
   ordinal,ok:=proof.literalField(context.literal,keyed.Key,concrete)
   destination:=typedIRRetainedCheckedResultDestination(proof,context)
   if !ok||ordinal!=1||!typedIRMethodSiteIdentical(destination,concrete.Field(1).Type()){
    t.Fatal("actual checked keyed pointer-elided concrete destination differs")
   }
   result:=call.Results[0]
   actual:=typedIRMethodSiteValueType(p,entry,result)
   if types.Identical(actual,destination)==tc.converted||!types.AssignableTo(actual,destination){
    t.Fatal("actual original direct result assignment requirement differs")
   }
   frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
   if frame==nil||len(frame.inputUses[result])!=1{t.Fatal("actual unique original result use differs")}
   consumerAt:=frame.inputUses[result][0]
   value:=result
   if tc.converted{
    convert,ok:=frame.instruction(consumerAt)
    if !ok||convert.Op!=IRConvert||convert.Span!=p.SpanNode(context.operand)||len(convert.Inputs)!=1||
       convert.Inputs[0]!=result||len(convert.Results)!=1||len(frame.inputUses[convert.Results[0]])!=1{
     t.Fatal("actual adjacent unsupported pointer-elided contextual conversion differs")
    }
    value=convert.Results[0];consumerAt=frame.inputUses[value][0]
   }
   consumer,ok:=frame.instruction(consumerAt)
   if !ok||consumer.Op!=IRComposite||consumer.Span!=p.SpanNode(context.literal)||len(consumer.Results)!=1||
      len(consumer.Inputs)!=1||consumer.Inputs[0]!=value||len(consumer.CompositeKeys)!=1||
      len(consumer.CompositeKeys[0])!=1||consumer.CompositeKeys[0][0]!=1||
      !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,entry,consumer.Results[0]),proof.actual(context.literal)){
    t.Fatal("actual indexed pointer-elided IRComposite selected original field differs")
   }
   closures,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||closures==nil{t.Fatal("actual independent closure source inventory missing")}
   edges,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if tc.converted{
    if accepted||edges!=nil||targets!=nil{t.Fatal("converted pointer-elided representation unexpectedly granted")};return
   }
   if !accepted||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
    t.Fatal("actual identical-typed pointer-elided literal should preserve the old direct result source route")
   }
   for _,receipt:=range closures.retainedMethodCopies{
    if receipt==nil||receipt.transfer==nil||receipt.transfer.call!=invocation||receipt.transfer.argument!=1||
       len(receipt.storage)!=2||receipt.transfer.graph==nil||len(receipt.transfer.graph.calls)!=1{
     t.Fatal("actual unchanged independently retained callable/formal receipt differs")
    }
   }
  })
 }
}

// A distinct ordinary positive command has independently ordered
// other literal operand calls before and after the actual selected
// direct call and its parenthesized contextual assignment. It keeps
// the old slice alias and separate worker across the final cut.
func TestTypedIRRetainedStructuralResultPlannedParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-structural-result-context-parity","main.go"))
 if e!=nil||len(raw)!=1146||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="8b6cf7379932af85f1131267de14a56d225c0bd7"{
  t.Fatal("different planned fresh structural result-context source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual caller missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independent ordinary structural result/shared worker partition missing",e)}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("actual independent source inventory missing")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(edges)!=3||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
  t.Fatal("actual source selected formation and two helper terminal effects missing")
 }
 var edge *typedIRRetainedFormalTransfer
 for _,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||receipt.owner!=entry||receipt.target==nil||!plan.region.owns(receipt.target)||
     receipt.transfer==nil||receipt.transfer.helper==nil||!plan.region.owns(receipt.transfer.helper)||
     receipt.transfer.argument!=1||receipt.transfer.graph==nil||len(receipt.transfer.graph.calls)!=2{t.Fatal("actual independently ordinary target and direct helper differs")}
  edge=receipt.transfer
 }
 if edge==nil{t.Fatal("actual unique retained direct receipt missing")}
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if index==nil{t.Fatal("actual checked caller source index missing")}
 call:=entry.Blocks[edge.call.block].Instrs[edge.call.index]
 if !plan.region.at(entry,edge.call.block,edge.call.index,call)||len(call.Inputs)!=3||len(call.Results)!=1||
    !plan.region.value(entry,call.Inputs[1]){t.Fatal("actual caller retained value/direct transfer loses ordinary custody")}
 conversion:=entry.Blocks[edge.call.block].Instrs[edge.call.index+1]
 if conversion.Op!=IRConvert||len(conversion.Inputs)!=1||conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1{
  t.Fatal("actual planned contextual result conversion differs")
 }
 frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
 if frame==nil||len(frame.inputUses[conversion.Results[0]])!=1{t.Fatal("actual contextual conversion consumer missing")}
 at:=frame.inputUses[conversion.Results[0]][0]
 literal,ok:=frame.instruction(at)
 if !ok||literal.Op!=IRComposite||len(literal.Inputs)!=3||literal.Inputs[1]!=conversion.Results[0]||
    !plan.region.at(entry,at.block,at.index,literal){t.Fatal("actual ordinary selected middle literal consumer differs")}
 before,ok:=index.producer(literal.Inputs[0]);after,yes:=index.producer(literal.Inputs[2])
 left,lOK:=typedIRRegionDirectTarget(b,entry,before);right,rOK:=typedIRRegionDirectTarget(b,entry,after)
 if !ok||!yes||!lOK||!rOK||left==nil||left!=right||left.Decl==nil||left.Decl.Name.Name!="side"||
    !index.dominates(index.positions[literal.Inputs[0]],index.positions[call.Inputs[0]])||
    !index.dominates(index.positions[conversion.Results[0]],index.positions[literal.Inputs[2]]){
  t.Fatal("actual independently checked other literal effect order differs")
 }
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_map::Map<i64, i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary structural result/shared-worker source emission missing",marker)}
 }
}
