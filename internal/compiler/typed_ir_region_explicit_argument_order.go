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
func(x *typedIRExplicitReceiverStorage) sameBlockArgumentRoot(expr ast.Expr,call *ast.CallExpr,id IRValueID,want types.Type,invocation typedIRStaticCallablePosition)(IRValueID,bool){
 if expr==nil||call==nil||want==nil||id==0{return 0,false}
 actual:=x.actual(expr)
 if actual==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,id),want){return 0,false}
 op,ok:=x.index.producer(id);at:=x.index.positions[id]
 if !ok||len(op.Results)!=1||op.Results[0]!=id||!x.index.dominates(at,invocation){return 0,false}
 if x.span(expr,op.Span){
  if typedIRMethodSiteIdentical(actual,want){return id,true}
  if !types.AssignableTo(actual,want){return 0,false}
  // Contextual nil and constants may already have the destination
  // type at their checked original source span. They still have no
  // evaluated child, and their actual lowered origin is explicit.
  if source,ok:=ast.Unparen(expr).(*ast.Ident);ok&&x.source.Info.Uses[source]==types.Universe.Lookup("nil"){
   valid:=typedIRMethodSiteIdentical(actual,types.Typ[types.UntypedNil])&&
    op.Op==IRZero&&op.Symbol==0&&typedIRRetainedPlainLocalEffect(op)&&len(op.Inputs)+len(op.Places)==0&&
    typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want)
   return id,valid
  }
  v:=x.source.Info.Types[ast.Unparen(expr)].Value
  basic,isBasic:=types.Unalias(actual).Underlying().(*types.Basic)
  plain:=op;plain.Constant=nil
  valid:=isBasic&&basic.Info()&types.IsUntyped!=0&&v!=nil&&v.Kind()!=constant.Unknown&&op.Op==IRConst&&op.Constant!=nil&&
   v.Kind()==op.Constant.Kind()&&constant.Compare(v,token.EQL,op.Constant)&&typedIRRetainedPlainLocalEffect(plain)&&
   op.Symbol==0&&len(op.Inputs)+len(op.Places)==0&&typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want)
  return id,valid
 }
 if op.Op!=IRConvert||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||
    op.Span!=x.p.SpanNode(call)||len(op.Inputs)!=1||len(op.Places)!=0||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want)||
    typedIRMethodSiteIdentical(actual,want)||!types.AssignableTo(actual,want){return 0,false}
 original:=op.Inputs[0];producer,ok:=x.index.producer(original)
 if !ok||len(producer.Results)!=1||producer.Results[0]!=original||!x.span(expr,producer.Span)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,original),actual)||
    !x.index.dominates(x.index.positions[original],at){return 0,false}
 return original,true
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
 after typedIRStaticCallablePosition
 seenValues map[IRValueID]bool
 seenPlaces map[IRPlaceID]map[typedIRStaticCallablePosition]bool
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
 if x.seenValues[id]{return true}
 // A strictly earlier value cannot recursively depend on a value
 // currently being examined. Memoize only a completed footprint.
 for _,v:=range op.Inputs{if !x.value(v,at,depth+1){return false}}
 if op.Callee!=0&&!x.value(op.Callee,at,depth+1){return false}
 for _,place:=range op.Places{if !x.place(place,at,depth+1){return false}}
 for _,row:=range op.SelectCases{
  if !x.value(row.Channel,at,depth+1)||row.Send!=0&&!x.value(row.Send,at,depth+1){return false}
 }
 x.seenValues[id]=true;return true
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

func typedIRRegionExplicitSameBlockArguments(b *typedIRInstanceBindings,f *IRFunction,index *typedIRStaticCallableIndex,source *Package,ce *ast.CallExpr,call IRInstr,sig *types.Signature,constructor,invocation typedIRStaticCallablePosition)bool{
 if b==nil||index==nil||source==nil||ce==nil||sig==nil||len(call.Inputs)==0||
    len(ce.Args)!=len(call.Inputs)||len(call.Inputs)!=sig.Params().Len()||constructor.block!=invocation.block{return false}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:index,source:source}
 // The first received value already passed the exact original
 // storage/value-origin proof, including all recursive evaluation
 // before that final receiver result and after the constructor.
 previous:=index.positions[call.Inputs[0]]
 if !index.dominates(constructor,previous)||!index.dominates(previous,invocation){return false}
 for j:=1;j<len(ce.Args);j++{
  arg:=ce.Args[j]
  root,ok:=proof.sameBlockArgumentRoot(arg,ce,call.Inputs[j],sig.Params().At(j).Type(),invocation)
  if !ok{return false}
  footprint:=&typedIRExplicitArgumentFootprint{index:index,source:b.Program.SpanNode(arg),after:previous,
   seenValues:map[IRValueID]bool{},seenPlaces:map[IRPlaceID]map[typedIRStaticCallablePosition]bool{}}
  if !footprint.value(root,invocation,0){return false}
  previous=index.positions[root]
 }
 return index.dominates(previous,invocation)
}
