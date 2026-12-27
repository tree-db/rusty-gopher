package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "testing"
)

// Independently exercise an actual deferred assignment conversion on
// the checked direct callable transfer, not an indirect method call.
// The original evaluated slice header must retain its checked nominal
// identity and only convert after the last original argument is ready.
func TestTypedIRRetainedFormalTransferDeferredConversionOrder(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Values []int
type Counter struct{Rows []int}
func(c Counter) Add(n int)int{c.Rows[0]+=n;return c.Rows[0]}
func apply(f func(int)int, values []int, n int)int{return f(n)+values[0]}
func worker(out chan any){out<-uint16(6)}
func main(){
 rows:=[]int{5,9}
 data:=Values{3,4}
 owner:=Counter{Rows:rows}
 root:=owner.Add
 retained:=root
 out:=make(chan any,1);go worker(out)
 result:=apply(retained,data,7)
 println(result,rows[0],data[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual direct transfer owner missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  t.Helper()
  ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual direct conversion source/physical census missing")}
  return ix
 }
 inspect:=func()*typedIRRetainedFormalTransfer{
  t.Helper()
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("unrelated literal source roster changed")}
  methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(methods)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{
   t.Fatal("actual deferred-conversion direct transfer not certified",ok,len(methods),len(targets))
  }
  for _,receipt:=range closures.retainedMethodCopies{
   if receipt==nil||receipt.owner!=entry||!receipt.method||len(receipt.storage)!=2||len(receipt.calls)!=0||
      receipt.target==nil||!targets[receipt.target]||receipt.transfer==nil||receipt.transfer.graph==nil||
      len(receipt.transfer.graph.calls)!=1||len(receipt.transfer.graph.storage)!=1{
    t.Fatal("actual original sampled bound target/real formal receipt differs")
   }
   helper:=receipt.transfer.helper
   if helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="apply"||len(helper.Params)!=3||
      receipt.transfer.formal!=helper.Params[0]||!receipt.transfer.graph.storage[0].formal{
    t.Fatal("actual distinct private direct helper formal differs")
   }
   return receipt.transfer
  }
  t.Fatal("actual unique direct transfer receipt missing");return nil
 }
 ix:=newIndex();edge:=inspect()
 call:=entry.Blocks[edge.call.block].Instrs[edge.call.index]
 selected,ok:=typedIRRegionDirectTarget(b,entry,call)
 if !ok||selected!=edge.helper||call.Op!=IRCall||call.Callee!=0||len(call.Inputs)!=3||len(call.Results)!=1{
  t.Fatal("actual independently checked direct helper and ABI differ")
 }
 helperSig:=directFamilySignature(p,selected.Signature)
 if helperSig==nil||helperSig.Params().Len()!=3{t.Fatal("actual helper three-operand signature missing")}
 want:=helperSig.Params().At(1).Type()
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual checked direct source call missing")}
 ce:=expr.(*ast.CallExpr)
 if len(ce.Args)!=3{t.Fatal("actual checked direct source operands differ")}
 id,ok:=ast.Unparen(ce.Args[1]).(*ast.Ident)
 object,okObject:=source.Info.Uses[id].(*types.Var)
 varABI:=typedIRMethodSiteValueType(p,entry,call.Inputs[1])
 if !ok||!okObject||object==nil||!types.Identical(varABI,want){t.Fatal("actual original named slice source/formal type missing")}
 convertID,finalID:=call.Inputs[1],call.Inputs[2]
 verifyOrigin:=func(index *typedIRStaticCallableIndex)IRValueID{
  t.Helper()
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:index,source:source,after:edge.load,
    operandBlock:edge.call.block,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
  original,actual,ok:=proof.checkedAssignmentRoot(ce.Args[1],p.SpanNode(ce),convertID,want,edge.call)
  named,namedOK:=types.Unalias(actual).(*types.Named)
  plain,plainOK:=types.Unalias(want).(*types.Slice)
  if !ok||!namedOK||!plainOK||!types.Identical(actual,object.Type())||!types.Identical(named.Underlying(),plain)||
     types.Identical(actual,want)||!types.AssignableTo(actual,want)||original==convertID{
   t.Fatal("actual checked distinct named slice to unnamed slice assignment origin differs")
  }
  cv,cok:=index.producer(convertID);op,lok:=index.producer(original)
  if !cok||cv.Op!=IRConvert||cv.Span!=call.Span||len(cv.Inputs)!=1||cv.Inputs[0]!=original||
     len(cv.Results)!=1||cv.Results[0]!=convertID||!lok||op.Op!=IRLoad||op.Span!=p.SpanNode(id)||
     len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(entry.Places)||
     p.Symbols[entry.Places[op.Places[0]].Symbol].Object!=object{
   t.Fatal("actual exact original checked data-slot load and physical conversion differ")
  }
  authenticated,ok:=proof.assignedValue(ce.Args[1],p.SpanNode(ce),convertID,want,edge.call,0,true)
  if !ok||authenticated!=original{t.Fatal("original slice header value/projection proof lost")}
  return original
 }
 original:=verifyOrigin(ix)
 final,ok:=ix.producer(finalID)
 if !ok||final.Op!=IRConst||final.Constant==nil||final.Span!=p.SpanNode(ce.Args[2]){t.Fatal("actual independent final argument producer missing")}
 n,isInt:=constant.Int64Val(final.Constant);if !isInt||n!=7{t.Fatal("actual final source value changed")}
 dataAt,finalAt,conversionAt:=ix.positions[original],ix.positions[finalID],ix.positions[convertID]
 if dataAt.block!=edge.call.block||finalAt.block!=edge.call.block||conversionAt.block!=edge.call.block||
    !ix.dominates(edge.load,dataAt)||!ix.dominates(dataAt,finalAt)||
    finalAt.index+1!=conversionAt.index||conversionAt.index+1!=edge.call.index||
    typedIRExplicitSameBlockArgumentTail(ix,finalAt,edge.call,[]IRValueID{convertID})||
    !typedIRCheckedSameBlockInvocationConversionTail(ix,finalAt,edge.call,[]IRValueID{convertID},call){
  t.Fatal("actual source order and exact deferred direct conversion tail differ")
 }
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(selected)||
    !plan.region.at(entry,edge.call.block,edge.call.index,call){t.Fatal("actual independent ordinary transfer and shared worker partition missing",e)}
 // Move the one real conversion across the independent final datum.
 // Its original operand, result IDs, source metadata and direct call
 // survive unchanged, and the ordinary IR verifier permits the swap.
 block:=&entry.Blocks[edge.call.block]
 before:=append([]IRInstr(nil),block.Instrs...)
 block.Instrs[finalAt.index],block.Instrs[conversionAt.index]=block.Instrs[conversionAt.index],block.Instrs[finalAt.index]
 restore:=func(){block.Instrs=before}
 defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("deferred conversion hoist must remain valid physical IR",e)}
 changed:=newIndex()
 direct,ok:=typedIRRegionDirectTarget(b,entry,call)
 if !ok||direct!=selected||verifyOrigin(changed)!=original||
    changed.positions[convertID]!=finalAt||changed.positions[finalID]!=conversionAt{
  t.Fatal("conversion hoist altered independent source/target custody")
 }
 if typedIRCheckedSameBlockInvocationConversionTail(changed,changed.positions[finalID],edge.call,[]IRValueID{convertID},call){
  t.Fatal("otherwise valid hoisted conversion acquired deferred-tail authority")
 }
 mc,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||mc==nil{t.Fatal("unrelated literal source census changed on conversion hoist")}
 bad,targets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,mc)
 if accepted||bad!=nil||targets!=nil{t.Fatal("hoisted contextual conversion acquired real direct formal authority")}
 restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("original direct conversion graph did not restore",e)}
 inspect()
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
}
