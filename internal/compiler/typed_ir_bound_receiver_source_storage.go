package compiler

import "go/ast"

// A bound receiver is evaluated before its callable formation. Rejoin
// the complete actual same-block evaluation window, not merely a
// dominating final sample or a matching source span. The caller has
// independently authenticated the actual source method selection,
// target, receiver type and MethodRef formation.
func typedIRBoundSampledReceiverSourceStorage(ix *typedIRStaticCallableIndex,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 if ix==nil||ix.base==nil||ix.bindings==nil||ix.p==nil||ix.f==nil||ix.base.source==nil||
    ix.base.source.Info==nil||!ix.matches(ix.bindings,ix.f)||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
    ref.ReceiverBase==nil||ref.ReceiverType==nil||ref.DeclaredReceiver==nil||len(ref.ReceiverPath)!=0||
    !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver)||ctor.Op!=IRMethodRef||len(ctor.Inputs)!=1||
    len(ctor.FieldPath)!=0||ctor.Span.File==0||formation.index<=0||!ix.instructionAt(formation,ctor){return false}
 expr:=ref.ReceiverBase;want:=ref.DeclaredReceiver
 actualRows:=map[typedIRStaticCallablePosition]bool{}
 proof:=&typedIRExplicitReceiverStorage{b:ix.bindings,p:ix.p,f:ix.f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:formation.block,authenticated:actualRows}
 if !typedIRMethodSiteIdentical(proof.actual(expr),want){return false}
 value:=ctor.Inputs[0]
 sample,ok:=ix.producer(value);at:=ix.positions[value]
 // The real selectedReceiver returns its final value immediately
 // before emitting MethodRef. No store, resultless effect or hoisted
 // sampled value may be inserted between those physical occurrences.
 if !ok||ix.definitions[value]!=1||at.block!=formation.block||at.index<0||at.index+1!=formation.index||
    !ix.dominates(at,formation)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(ix.p,ix.f,value),want){return false}
 addressable:=ix.base.source.Info.Types[ast.Unparen(expr)].Addressable()
 if addressable{
  // Actual selectedReceiver constructs the receiver's checked Place
  // from the original expression and emits its final load at the
  // complete method selector node. Neither span can stand in for
  // the source identity and actual physical data dependencies.
  if sample.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(sample)||sample.Symbol!=0||len(sample.Inputs)!=0||
     len(sample.Places)!=1||len(sample.Results)!=1||sample.Results[0]!=value||sample.Span!=ctor.Span||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(ix.p,sample.Type),want)||
     !proof.place(expr,sample.Places[0],want,at,0){return false}
  actualRows[at]=true
 }else if !proof.value(expr,value,want,formation,0,true){return false}
 if !actualRows[at]{return false}
 // Discover the first actual authenticated producer. No source
 // expression span or guessed row index is used as a window bound.
 first:=at
 for pos,yes:=range actualRows{
  if !yes||pos.block!=at.block||pos.index<0||pos.index>at.index||
     pos.index>=len(ix.f.Blocks[pos.block].Instrs){return false}
  if pos.index<first.index{first=pos}
 }
 boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
 // Independently rebuild the actual value/Place producer footprint,
 // including all checked source events at their real physical sites.
 // For an addressable receiver, the selector-spanned final load was
 // authenticated separately above; all of its real Place operands
 // are still in the receiver expression's own source footprint.
 footprint:=&typedIRExplicitArgumentFootprint{index:ix,source:ix.p.SpanNode(expr),after:boundary,end:at,
  seenValues:map[IRValueID]bool{},physicalProducers:map[typedIRStaticCallablePosition]bool{},
  seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{},events:map[ast.Expr]typedIRStaticCallablePosition{}}
 if addressable{
  if !footprint.place(sample.Places[0],at,0){return false}
  footprint.physicalProducers[at]=true
 }else if !footprint.value(value,formation,0){return false}
 if len(footprint.physicalProducers)!=len(actualRows){return false}
 for pos:=range actualRows{if !footprint.physicalProducers[pos]{return false}}
 // The independently checked AST event census and exact contiguous
 // physical producer window also reject a projected base sample
 // hoisted across an unrelated reassignment with its final load
 // left adjacent to the method constructor. A virtual row -1 is
 // available only for a real first producer at physical row zero.
 return footprint.orderedEffectsFromActualBoundary(expr,first.index==0)
}
