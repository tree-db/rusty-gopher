package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// A contextual assignment of the selected helper's actual result is
// not an evaluated argument. Authenticate the real original send
// statement and consuming conversion without granting channel
// transport or another representation to the surrounding program.
func TestTypedIRRetainedLaterFormalContextualSendResult(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Result []int
type Counter struct{Rows Result}
func(c Counter) Add(n int) Result{c.Rows[0]+=n;return c.Rows}
func apply(n int, f func(int) Result) Result{return f(n)}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 alternate:=[]int{8,9}
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 out:=make(chan any,1);go worker(out)
 sink:=make(chan []int,1)
 sink<-apply(5,copied)
 recv:=<-sink
 println(recv[0],alternate[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual source caller missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  t.Helper();ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual later-formal send checked source/physical index missing")}
  return ix
 }
 inspect:=func()*typedIRRetainedFormalTransfer{
  t.Helper();closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual no-literal source roster differs")}
  edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
   t.Fatal("actual later-formal source receipt with contextual result conversion missing",ok,len(edges),len(targets))
  }
  for _,receipt:=range closures.retainedMethodCopies{
   if receipt==nil||receipt.owner!=entry||!receipt.method||receipt.target==nil||!targets[receipt.target]||
      receipt.transfer==nil||receipt.transfer.argument!=1||receipt.transfer.graph==nil||
      len(receipt.transfer.graph.calls)!=1||len(receipt.transfer.graph.storage)!=1||
      len(receipt.storage)!=2||receipt.transfer.helper==nil||len(receipt.transfer.helper.Params)!=2||
      receipt.transfer.formal!=receipt.transfer.helper.Params[1]{t.Fatal("actual independently checked direct formal target/slot differs")}
   return receipt.transfer
  }
  t.Fatal("actual unique later-formal source receipt missing");return nil
 }
 ix:=newIndex();edge:=inspect()
 block:=&entry.Blocks[edge.call.block]
 call:=block.Instrs[edge.call.index]
 selected,ok:=typedIRRegionDirectTarget(b,entry,call)
 if !ok||selected!=edge.helper||call.Callee!=0||len(call.Inputs)!=2||len(call.Results)!=1||
    edge.call.index+2>=len(block.Instrs){t.Fatal("actual selected direct invocation/result differs")}
 convertAt:=typedIRStaticCallablePosition{edge.call.block,edge.call.index+1}
 sendAt:=typedIRStaticCallablePosition{edge.call.block,edge.call.index+2}
 conversion,send:=block.Instrs[convertAt.index],block.Instrs[sendAt.index]
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual selected direct invocation AST missing")}
 ce:=expr.(*ast.CallExpr)
 var stmt *ast.SendStmt
 count:=0
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  if s,ok:=n.(*ast.SendStmt);ok&&ast.Unparen(s.Value)==ce{stmt=s;count++}
  return true
 })
 if count!=1||stmt==nil||p.SpanNode(stmt.Value)!=call.Span||p.SpanNode(stmt)!=send.Span||
    conversion.Op!=IRConvert||conversion.Span!=call.Span||len(conversion.Inputs)!=1||
    conversion.Inputs[0]!=call.Results[0]||len(conversion.Results)!=1||send.Op!=IRChanSend||
    len(send.Inputs)!=2||send.Inputs[1]!=conversion.Results[0]{
  t.Fatal("actual exact original send-value conversion context or physical consumer differs")
 }
 original:=typedIRMethodSiteValueType(p,entry,call.Results[0])
 destination:=typedIRMethodSiteValueType(p,entry,conversion.Results[0])
 named,nOK:=types.Unalias(original).(*types.Named);slice,sOK:=types.Unalias(destination).(*types.Slice)
 channel,chanOK:=types.Unalias(source.Info.TypeOf(stmt.Chan)).Underlying().(*types.Chan)
 if !nOK||!sOK||!chanOK||!types.Identical(named.Underlying(),slice)||types.Identical(original,destination)||
    !types.AssignableTo(original,destination)||!types.Identical(channel.Elem(),destination)||
    !types.Identical(source.Info.TypeOf(ce),original){t.Fatal("actual checked named result/unnamed send element identity differs")}
 census:=newTypedIRRetainedMethodCensus(p);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if frame==nil{t.Fatal("actual complete caller source/physical use roster missing")}
 result,value:=call.Results[0],conversion.Results[0]
 if len(frame.inputUses[result])!=1||frame.inputUses[result][0]!=convertAt||frame.nonInput[result]||
    len(frame.inputUses[value])!=1||frame.inputUses[value][0]!=sendAt||frame.nonInput[value]||
    !ix.dominates(ix.positions[send.Inputs[0]],ix.positions[call.Inputs[0]]){t.Fatal("actual ordered channel, result and sole send use census differs")}
 // Select the already evaluated, independently checked unnamed
 // alternate slice from its real private initializing store. Rewire
 // only the actual send operand; the original invocation/conversion
 // remain physically and type-correct but the post-result conversion
 // is now unused, so it cannot borrow the checked original consumer.
 var alternate IRValueID
 for _,bb:=range entry.Blocks[1:]{for _,op:=range bb.Instrs{
  if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
  pl:=entry.Places[op.Places[0]]
  if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object==nil||p.Symbols[pl.Symbol].Object.Name()!="alternate"{continue}
  if alternate!=0{t.Fatal("actual unique alternate slice initialization differs")}
  alternate=op.Inputs[0]
 }}
 if alternate==0||alternate==value||!types.Identical(typedIRMethodSiteValueType(p,entry,alternate),destination)||
    !ix.dominates(ix.positions[alternate],sendAt){t.Fatal("actual independently evaluated same-type alternate send value missing")}
 bad:=send;bad.Inputs=append([]IRValueID(nil),send.Inputs...);bad.Inputs[1]=alternate
 block.Instrs[sendAt.index]=bad
 restore:=func(){block.Instrs[sendAt.index]=send}
 defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("wrong contextual result consumer mutant must remain verifier-valid",e)}
 changed:=newIndex()
 actual,ok:=typedIRRegionDirectTarget(b,entry,call)
 if !ok||actual!=selected||!changed.instructionAt(convertAt,conversion)||changed.positions[result]!=edge.call||changed.positions[value]!=convertAt{
  t.Fatal("actual original direct selected target/result conversion changed")
 }
 mc,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||mc==nil{t.Fatal("unrelated source inventory changed on consumer mutation")}
 invalid,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,mc)
 if accepted||invalid!=nil||targets!=nil{t.Fatal("unused post-invocation conversion borrowed unrelated send authority")}
 restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original checked contextual send graph did not restore",e)}
 inspect()
 // Deliberately no transport/region/emission grant is asserted:
 // independent channel carrier admission still owns those effects.
}
