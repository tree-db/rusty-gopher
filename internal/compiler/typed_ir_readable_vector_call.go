package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
)

// Only a complete original single tuple call followed by its source
// assignment stores is a physical candidate. This is not admission.
func typedIRReadableVectorCallShape(block IRBlock,at int)bool{
 if at<0||at>=len(block.Instrs){return false}
 op:=block.Instrs[at]
 count:=len(op.Results)
 if op.Op!=IRCall||count<2||count>256||count>len(block.Instrs)-at-1{return false}
 for j,id:=range op.Results{
  store:=block.Instrs[at+1+j]
  if store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=id||
   len(store.Results)!=0||len(store.Places)!=1||store.Span!=block.Instrs[at+1].Span{return false}
 }
 return true
}

// Bounded cheap prefilter only in combined layout, before the common
// immutable original-body capture. A result-vector caller does not
// require a second copy of the original body if another proof owns it.
func typedIRReadableVectorCallOriginCandidate(fn *IRFunction)bool{
 if fn==nil||len(fn.Blocks)>64||len(fn.Values)>512||len(fn.Places)>512{return false}
 remaining:=512
 for _,block:=range fn.Blocks{
  if len(block.Instrs)>remaining{return false};remaining-=len(block.Instrs)
  for i,op:=range block.Instrs{
   if op.Op==IRCall&&len(op.Results)>1&&typedIRReadableVectorCallShape(block,i){return true}
  }
 }
 return false
}

// The original physical origin is checked once before any vector grant.
// Count every actual use, including place operands and terminators. A
// result of this call is admitted only for its exact one source store.
func typedIRReadableVectorCallUses(p *IRProgram,fn *IRFunction)[]uint16{
 if fn==nil||fn.readableGlobalOrigin==nil||!fn.readableGlobalOrigin.valid(p,fn){return nil}
 uses:=make([]uint16,len(fn.Values))
 one:=func(id IRValueID)bool{
  if id==0||int(id)>=len(uses)||uses[id]==65535{return false}
  uses[id]++;return true
 }
 for _,place:=range fn.Places{
  if place.Base!=0&&!one(place.Base)||place.Index!=0&&!one(place.Index){return nil}
 }
 for _,block:=range fn.Blocks{
  for _,op:=range block.Instrs{
   if op.Callee!=0&&!one(op.Callee){return nil}
   for _,id:=range op.Inputs{if !one(id){return nil}}
  }
  for _,id:=range block.Term.Inputs{if !one(id){return nil}}
 }
 return uses
}

// The separately checked source assignment binds each tuple result to
// its exact physical operand and bare local destination, in Go source
// order. No new renderer, implicit conversions, short declarations,
// blank stores, derived or global places, or tuple return are granted.
func typedIRReadableVectorCallAssignment(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,block IRBlock,at int,site typedIRReadableCallSite,extra *typedIRReadableExtraReceipt,slots map[IRSymbolID]bool,uses []uint16)bool{
 if p==nil||fn==nil||owner==nil||site.assignment==nil||site.call==nil||site.discarded||
  !typedIRReadableVectorCallShape(block,at)||len(uses)!=len(fn.Values){return false}
 assignment,call:=site.assignment,site.call
 op:=block.Instrs[at]
 count:=len(op.Results)
 if assignment.Tok!=token.ASSIGN||len(assignment.Rhs)!=1||ast.Unparen(assignment.Rhs[0])!=call||
  len(assignment.Lhs)!=count||!typedIRReadableCallInstructionArity(p,fn,owner,op,site,extra,count){return false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return false}
 tuple,ok:=pkg.Info.TypeOf(call).(*types.Tuple)
 if !ok||tuple.Len()!=count{return false}
 span:=p.Span(fn.File,assignment)
 for j,id:=range op.Results{
  // Each physical result has its sole actual use in this ordered
  // store. Repeated destinations remain legal; results cannot alias.
  if id==0||int(id)>=len(uses)||uses[id]!=1{return false}
  left,ok:=ast.Unparen(assignment.Lhs[j]).(*ast.Ident)
  if !ok||left.Name=="_"{return false}
  object,ok:=pkg.Info.Uses[left].(*types.Var)
  if !ok||object==nil||object.IsField(){return false}
  store:=block.Instrs[at+1+j]
  if store.Span!=span||!typedIRReadableInstructionMetadata(store){return false}
  placeID:=store.Places[0]
  if placeID==0||int(placeID)>=len(fn.Places){return false}
  place:=fn.Places[placeID]
  if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Span!=p.Span(fn.File,left)||
   place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||!slots[place.Symbol]||
   place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
   !typedIRReadableScalarType(p,place.Type){return false}
  symbol:=p.Symbols[place.Symbol]
  if symbol.ID!=place.Symbol||symbol.Object!=object||symbol.Kind!=IRSymbolVar||symbol.Global||symbol.External||
   symbol.Package!=fn.Package||symbol.Type!=place.Type||
   !typedIRReadableCallSameType(object.Type(),tuple.At(j).Type())||
   !typedIRReadableCallSameType(object.Type(),typedIRReadableCallType(p,place.Type))||
   !typedIRReadableCallSameType(object.Type(),typedIRReadableCallValue(p,fn,id,op.Span)){return false}
 }
 return true
}
