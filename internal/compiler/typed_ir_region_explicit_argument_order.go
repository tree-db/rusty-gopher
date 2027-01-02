package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// The existing ordinary effect planner owns every admitted argument
// operation. Here we authenticate evaluation order, not grant a new
// argument operation or indirect target. The lowerer evaluates actual
// arguments in source order, then applies any checked implicit
// assignment conversions at the whole call span. Follow such a
// conversion back to the original evaluated source value so its later
// placement cannot conceal an earlier out-of-order evaluation.
func(x *typedIRExplicitReceiverStorage) checkedAssignmentRoot(expr ast.Expr,conversionSpan IRSpan,id IRValueID,want types.Type,before typedIRStaticCallablePosition)(IRValueID,types.Type,bool){
 fail:=func()(IRValueID,types.Type,bool){return 0,nil,false}
 if expr==nil||want==nil||id==0{return fail()}
 actual:=x.actual(expr)
 if actual==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,id),want){return fail()}
 op,ok:=x.index.producer(id);at:=x.index.positions[id]
 if !ok||len(op.Results)!=1||op.Results[0]!=id||!x.index.dominates(at,before)||
    x.operandBlock!=0&&x.operandBlock!=at.block{return fail()}
 if x.span(expr,op.Span){
  if typedIRMethodSiteIdentical(actual,want){return id,want,true}
  if !types.AssignableTo(actual,want){return fail()}
  // Contextual nil and constants may already have the destination
  // type at their checked original source span.
  if source,ok:=ast.Unparen(expr).(*ast.Ident);ok&&x.source.Info.Uses[source]==types.Universe.Lookup("nil"){
   if !typedIRMethodSiteIdentical(actual,types.Typ[types.UntypedNil])||op.Op!=IRZero||op.Symbol!=0||
      !typedIRRetainedPlainLocalEffect(op)||len(op.Inputs)+len(op.Places)!=0||
      !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return fail()}
   return id,want,true
  }
  v:=x.source.Info.Types[ast.Unparen(expr)].Value
  basic,isBasic:=types.Unalias(actual).Underlying().(*types.Basic)
  if isBasic&&basic.Info()&types.IsUntyped!=0&&v!=nil&&v.Kind()!=constant.Unknown&&op.Op==IRConst{
   plain:=op;plain.Constant=nil
   if op.Constant==nil||v.Kind()!=op.Constant.Kind()||!constant.Compare(v,token.EQL,op.Constant)||
      !typedIRRetainedPlainLocalEffect(plain)||op.Symbol!=0||len(op.Inputs)+len(op.Places)!=0||
      !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return fail()}
   return id,want,true
  }
 }
 // A checked implicit assignment has an exact context-specific span:
 // the entire call at argument conversion, the original operand at
 // a composite field/element or map key. No other conversion is
 // authenticated by this proof.
 if conversionSpan.File==0||op.Op!=IRConvert||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||
    op.Span!=conversionSpan||len(op.Inputs)!=1||len(op.Places)!=0||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want)||
    typedIRMethodSiteIdentical(actual,want)||!types.AssignableTo(actual,want){return fail()}
 original:=op.Inputs[0];producer,ok:=x.index.producer(original)
 if !ok||len(producer.Results)!=1||producer.Results[0]!=original||!x.span(expr,producer.Span)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,original),actual)||
    !x.index.dominates(x.index.positions[original],at){return fail()}
 return original,actual,true
}

// Complete the original value origin independently of any checked
// contextual assignment conversion and record that actual conversion
// as a successful physical occurrence only with a proved source input.
func(x *typedIRExplicitReceiverStorage) assignedValue(expr ast.Expr,span IRSpan,id IRValueID,want types.Type,before typedIRStaticCallablePosition,depth int,computed bool)(IRValueID,bool){
 original,actual,ok:=x.checkedAssignmentRoot(expr,span,id,want,before)
 if !ok{return 0,false}
 limit:=before
 if original!=id{limit=x.index.positions[id]}
 if !x.value(expr,original,actual,limit,depth,computed){return 0,false}
 if original!=id&&x.authenticated!=nil{x.authenticated[x.index.positions[id]]=true}
 return original,true
}

func(x *typedIRExplicitReceiverStorage) sameBlockArgumentRoot(expr ast.Expr,call *ast.CallExpr,id IRValueID,want types.Type,invocation typedIRStaticCallablePosition)(IRValueID,bool){
 if call==nil{return 0,false}
 root,_,ok:=x.checkedAssignmentRoot(expr,x.p.SpanNode(call),id,want,invocation)
 return root,ok
}

// Every actual evaluated operand contributing to a later same-block
// argument must follow the previous original argument result. Rejoin
// the complete physical producer graph, including evaluated callable
// and place base/index/parent operands, before checking any admitted
// argument's final result. The checked source span bounds its footprint;
// strict actual dominance prevents a hidden earlier helper effect.
// This graph receives no new effect/ownership authority.
type typedIRExplicitArgumentFootprint struct{
 index *typedIRStaticCallableIndex
 source IRSpan
 after,end typedIRStaticCallablePosition
 seenValues map[IRValueID]bool
 physicalProducers map[typedIRStaticCallablePosition]bool
 seenPlaces map[IRPlaceID]map[typedIRStaticCallablePosition]bool
 events map[ast.Expr]typedIRStaticCallablePosition
}
func(x *typedIRExplicitArgumentFootprint) contains(span IRSpan)bool{
 return x.source.File!=0&&span.File==x.source.File&&span.Start>=x.source.Start&&span.End<=x.source.End&&span.Start<span.End
}
func(x *typedIRExplicitArgumentFootprint) value(id IRValueID,before typedIRStaticCallablePosition,depth int)bool{
 if depth>64||id==0{return false}
 index:=x.index;op,ok:=index.producer(id);at:=index.positions[id]
 if !ok||at.block!=x.after.block||!index.dominates(x.after,at)||!index.dominates(at,before)||!x.contains(op.Span){return false}
 count:=0;for _,v:=range op.Results{if v==id{count++}}
 if count!=1{return false}
 if x.seenValues[id]{return x.physicalProducers[at]}
 // A strictly earlier value cannot recursively depend on a value
 // currently being examined. Memoize only a completed footprint.
 for _,v:=range op.Inputs{if !x.value(v,at,depth+1){return false}}
 if op.Callee!=0&&!x.value(op.Callee,at,depth+1){return false}
 for _,place:=range op.Places{if !x.place(place,at,depth+1){return false}}
 for _,row:=range op.SelectCases{
  if !x.value(row.Channel,at,depth+1)||row.Send!=0&&!x.value(row.Send,at,depth+1){return false}
 }
 if !x.recordEffect(op,at){return false}
 // Record the exact physical instruction only after completing its
 // full original producer/place dependency proof. Multiple sampled
 // results of one instruction still account for one occurrence.
 if x.physicalProducers==nil{x.physicalProducers=map[typedIRStaticCallablePosition]bool{}}
 x.physicalProducers[at]=true;x.seenValues[id]=true;return true
}
func(x *typedIRExplicitArgumentFootprint) place(id IRPlaceID,before typedIRStaticCallablePosition,depth int)bool{
 f:=x.index.f
 if depth>64||id==0||int(id)>=len(f.Places){return false}
 p:=f.Places[id]
 if p.ID!=id||!x.contains(p.Span){return false}
 switch p.Kind{case IRPlaceSymbol,IRPlaceField,IRPlaceIndex,IRPlaceDeref:default:return false}
 if x.seenPlaces[id][before]{return true}
 if p.Parent!=0&&(p.Parent>=id||!x.place(p.Parent,before,depth+1)){return false}
 if p.Base!=0&&!x.value(p.Base,before,depth+1){return false}
 if p.Index!=0&&!x.value(p.Index,before,depth+1){return false}
 if x.seenPlaces[id]==nil{x.seenPlaces[id]=map[typedIRStaticCallablePosition]bool{}}
 x.seenPlaces[id][before]=true;return true
}

// Both explicit method arguments and literal closure arguments use
// their already authenticated original source value. This additional
// receipt compares the complete same-block source and physical event
// window rather than granting any new value origin or callable effect.
func typedIRExplicitSameBlockArgumentEvents(index *typedIRStaticCallableIndex,arg ast.Expr,root IRValueID,after,invocation typedIRStaticCallablePosition)bool{
 footprint:=typedIRCheckedArgumentProducerFootprint(index,arg,root,after,invocation)
 return footprint!=nil&&footprint.orderedEffects(arg)
}

// Build the complete checked original producer graph separately from
// proving its exact contiguous physical window. Existing callers
// immediately require that window as before; a checked direct caller
// may discover its first original operand boundary from this graph.
func typedIRCheckedArgumentProducerFootprint(index *typedIRStaticCallableIndex,arg ast.Expr,root IRValueID,after,invocation typedIRStaticCallablePosition)*typedIRExplicitArgumentFootprint{
 if index==nil||index.p==nil||index.f==nil||arg==nil||root==0{return nil}
 end:=index.positions[root]
 if after.block!=end.block||!index.dominates(after,end)||!index.dominates(end,invocation){return nil}
 footprint:=&typedIRExplicitArgumentFootprint{index:index,source:index.p.SpanNode(arg),after:after,end:end,
  seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},
  events:map[ast.Expr]typedIRStaticCallablePosition{}}
 if !footprint.value(root,invocation,0){return nil}
 return footprint
}

func typedIRExplicitSameBlockArgumentTail(index *typedIRStaticCallableIndex,previous,invocation typedIRStaticCallablePosition,converted []IRValueID)bool{
 if index==nil||index.f==nil||invocation.block==0||int(invocation.block)>=len(index.f.Blocks)||
    invocation.index<0||invocation.index>=len(index.f.Blocks[invocation.block].Instrs){return false}
 invoke:=index.f.Blocks[invocation.block].Instrs[invocation.index]
 // Existing explicit/retained indirect-call receipts still require
 // an actual callee value. They gain no direct invocation authority.
 if invoke.Op!=IRCall||invoke.Callee==0{return false}
 return typedIRCheckedSameBlockInvocationConversionTail(index,previous,invocation,converted,invoke)
}

// This is only the physical argument-tail receipt, not a callable
// origin or target proof. Each caller independently authenticates
// the exact invocation and its original evaluated arguments first.
func typedIRCheckedSameBlockInvocationConversionTail(index *typedIRStaticCallableIndex,previous,invocation typedIRStaticCallablePosition,converted []IRValueID,invoke IRInstr)bool{
 return typedIRCheckedSameBlockOperationConversionTail(index,previous,invocation,converted,invoke,IRCall)
}

// Data-only receipt of original deferred assignment conversions, for
// a separately authenticated exact call or append builtin. Existing
// callable consumers keep the original call-only entry point.
func typedIRCheckedSameBlockOperationConversionTail(index *typedIRStaticCallableIndex,previous,invocation typedIRStaticCallablePosition,converted []IRValueID,invoke IRInstr,kind IROp)bool{
 if index==nil||index.f==nil||previous.block!=invocation.block||!index.dominates(previous,invocation)||
    previous.index<0||(kind!=IRCall&&kind!=IRAppend)||invoke.Op!=kind||!index.instructionAt(invocation,invoke){return false}
 // The original arguments have already been authenticated. The
 // checked lowerer emits only their original deferred contextual
 // assignments, in actual call-input order, before this invocation.
 // A conversion must uniquely produce that already-proved argument;
 // an unrelated row is not justified merely by being effect-free or
 // by dominating the call.
 for _,id:=range invoke.Inputs{
  if index.definitions[id]!=1||!index.dominates(index.positions[id],invocation){return false}
 }
 // These are precisely the deferred conversion result IDs identified
 // by the checked original argument origins, not an inference from
 // which call inputs happen to be produced in the tail. A hoisted
 // otherwise-authentic conversion is still required here.
 next:=previous.index+1
 input:=0
 for _,id:=range converted{
  for input<len(invoke.Inputs)&&invoke.Inputs[input]!=id{input++}
  if input==len(invoke.Inputs){return false};input++
  at:=index.positions[id]
  if at.block!=invocation.block||at.index!=next||at.index>=invocation.index{return false}
  conversion,ok:=index.producer(id)
  if !ok||conversion.Op!=IRConvert||conversion.Symbol!=0||!typedIRRetainedPlainLocalEffect(conversion)||
     len(conversion.Inputs)!=1||len(conversion.Results)!=1||conversion.Results[0]!=id||
     len(conversion.Places)!=0||conversion.Span!=invoke.Span{return false}
  next++
 }
 return next==invocation.index
}

func typedIRRegionExplicitSameBlockArguments(b *typedIRInstanceBindings,f *IRFunction,index *typedIRStaticCallableIndex,source *Package,ce *ast.CallExpr,call IRInstr,sig *types.Signature,constructor,invocation typedIRStaticCallablePosition)bool{
 if b==nil||index==nil||source==nil||ce==nil||sig==nil||len(call.Inputs)==0||
    len(ce.Args)!=len(call.Inputs)||len(call.Inputs)!=sig.Params().Len()||constructor.block!=invocation.block{return false}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:index,source:source}
 // The first received value still passed the exact original storage
 // proof. Independently account for every physical source event
 // between the constructor and that receiver result just as for
 // later explicit arguments, including otherwise unused effects.
 previous:=index.positions[call.Inputs[0]]
 if previous.block!=invocation.block||!index.dominates(constructor,previous)||!index.dominates(previous,invocation)||
    !typedIRExplicitSameBlockArgumentEvents(index,ce.Args[0],call.Inputs[0],constructor,invocation){return false}
 var converted []IRValueID
 for j:=1;j<len(ce.Args);j++{
  arg:=ce.Args[j]
  root,ok:=proof.sameBlockArgumentRoot(arg,ce,call.Inputs[j],sig.Params().At(j).Type(),invocation)
  if !ok{return false}
  if !typedIRExplicitSameBlockArgumentEvents(index,arg,root,previous,invocation){return false}
  if root!=call.Inputs[j]{converted=append(converted,call.Inputs[j])}
  previous=index.positions[root]
 }
 return typedIRExplicitSameBlockArgumentTail(index,previous,invocation,converted)
}
