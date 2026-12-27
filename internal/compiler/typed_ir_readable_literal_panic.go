package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "maps"
)

// Exact original literal string panic presentation receipt only.
// The ordinary panic emitter and all recovery/unwind semantics are
// unchanged. A string formal or another string expression is not a
// source literal receipt.
type typedIRReadableLiteralPanicProof struct{
 value IRValueID
 typ IRTypeID
 span,callSpan IRSpan
 producerBlock,callBlock IRBlockID
 producerIndex,callIndex int
 literal *ast.BasicLit
 text string
}

type typedIRReadableLiteralPanicReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 calls map[IRSpan]typedIRReadableLiteralPanicProof
}

func typedIRReadableLiteralPanics(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,r *typedIRReadableExtraReceipt,defs map[IRValueID]typedIRReadableExtraDefinition,duplicates map[IRValueID]bool)*typedIRReadableLiteralPanicReceipt{
 if p==nil||fn==nil||owner==nil||r==nil||!r.valid(p,fn,owner)||len(r.stringValues)==0{return nil}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return nil}
 wanted:=make(map[IRValueID]typedIRReadableLiteralPanicProof)
 multiple:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||
    len(op.Inputs)!=1||len(op.Results)!=0{continue}
   id:=op.Inputs[0]
   if !r.stringValue(p,fn,id)||duplicates[id]{continue}
   value:=fn.Values[id]
   literal,ok:=r.expressions[value.Span].(*ast.BasicLit)
   if !ok||literal.Kind!=token.STRING{continue}
   checked,known:=pkg.Info.Types[literal]
   parsed:=constant.MakeFromLiteral(literal.Value,token.STRING,0)
   if !known||checked.Value==nil||checked.Value.Kind()!=constant.String||parsed.Kind()!=constant.String||!constant.Compare(parsed,token.EQL,checked.Value){continue}
   definition,known:=defs[id]
   producer:=definition.instruction
   if !known||definition.block==0||producer.Op!=IRConst||len(producer.Results)!=1||producer.Results[0]!=id||
    !typedIRReadableStringInstruction(p,fn,r,producer){continue}
   if _,duplicate:=wanted[id];duplicate{multiple[id]=true;continue}
   wanted[id]=typedIRReadableLiteralPanicProof{value:id,typ:value.Type,span:value.Span,callSpan:op.Span,
    producerBlock:definition.block,producerIndex:definition.index,callBlock:block.ID,callIndex:index,
    literal:literal,text:constant.StringVal(checked.Value)}
  }
 }
 if len(wanted)==0{return nil}
 // A single body census proves the actual literal's sole physical use
 // at the checked panic call. No per-call source/IR scans.
 uses:=make(map[IRValueID]int)
 one:=func(id IRValueID){if _,ok:=wanted[id];ok{uses[id]++}}
 for _,place:=range fn.Places{one(place.Base);one(place.Index)}
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if len(op.SelectCases)!=0{return nil}
   one(op.Callee)
   for _,id:=range op.Inputs{one(id)}
  }
  for _,id:=range block.Term.Inputs{one(id)}
 }
 receipt:=&typedIRReadableLiteralPanicReceipt{program:p,function:fn,owner:owner,calls:make(map[IRSpan]typedIRReadableLiteralPanicProof)}
 for id,row:=range wanted{
  if multiple[id]||uses[id]!=1{continue}
  if _,duplicate:=receipt.calls[row.callSpan];duplicate{return nil}
  receipt.calls[row.callSpan]=row
 }
 if len(receipt.calls)==0{return nil}
 return receipt
}

// Fresh whole-body census once before the existing region value proof.
// A stale extra occurrence cannot borrow the previous sole-use grant.
func(r *typedIRReadableLiteralPanicReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 if r==nil||r.program!=p||r.function!=fn||r.owner!=owner{return false}
 fresh,ok:=typedIRReadableExtras(p,fn,owner)
 return ok&&fresh!=nil&&fresh.literalPanics!=nil&&maps.Equal(r.calls,fresh.literalPanics.calls)
}

// Called by the existing exact builtin receipt, after the actual
// source argument and type have already been matched. The whole-body
// sole-use receipt is separately revalidated in RegionValues.
func(r *typedIRReadableExtraReceipt) literalPanicAllowed(p *IRProgram,fn *IRFunction,op IRInstr,arg ast.Expr)bool{
 if r==nil||r.literalPanics==nil||r.program!=p||r.function!=fn||r.literalPanics.program!=p||r.literalPanics.function!=fn||
  op.Op!=IRCall||len(op.Inputs)!=1||len(op.Results)!=0{return false}
 proof,ok:=r.literalPanics.calls[op.Span]
 literal,source:=ast.Unparen(arg).(*ast.BasicLit)
 if !ok||!source||literal!=proof.literal||literal.Kind!=token.STRING||proof.value!=op.Inputs[0]||
  proof.value==0||int(proof.value)>=len(fn.Values)||!r.stringValue(p,fn,proof.value)||fn.Values[proof.value].Type!=proof.typ||
  fn.Values[proof.value].Span!=proof.span||r.expressions[proof.span]!=literal||p.Span(fn.File,literal)!=proof.span||
  proof.producerBlock==0||int(proof.producerBlock)>=len(fn.Blocks)||proof.producerIndex<0||proof.producerIndex>=len(fn.Blocks[proof.producerBlock].Instrs)||
  proof.callBlock==0||int(proof.callBlock)>=len(fn.Blocks)||proof.callIndex<0||proof.callIndex>=len(fn.Blocks[proof.callBlock].Instrs){return false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return false}
 checked,known:=pkg.Info.Types[literal]
 parsed:=constant.MakeFromLiteral(literal.Value,token.STRING,0)
 if !known||checked.Value==nil||checked.Value.Kind()!=constant.String||parsed.Kind()!=constant.String||!constant.Compare(parsed,token.EQL,checked.Value)||constant.StringVal(checked.Value)!=proof.text{return false}
 producer:=fn.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 call:=fn.Blocks[proof.callBlock].Instrs[proof.callIndex]
 return producer.Op==IRConst&&len(producer.Results)==1&&producer.Results[0]==proof.value&&producer.Type==proof.typ&&producer.Span==proof.span&&
  producer.Constant!=nil&&producer.Constant.Kind()==constant.String&&constant.StringVal(producer.Constant)==proof.text&&
  typedIRReadableStringInstruction(p,fn,r,producer)&&call.Op==IRCall&&call.Span==op.Span&&call.Symbol==op.Symbol&&
  len(call.Inputs)==1&&call.Inputs[0]==proof.value&&len(call.Results)==0
}
