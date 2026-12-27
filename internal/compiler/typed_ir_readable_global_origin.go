package compiler

import (
 "reflect"
 "slices"
)

// This optional presentation receipt is captured at original checked
// body lowering, never at a later graph pass or presentation planner.
type typedIRReadableGlobalOrigin struct{
 program *IRProgram
 function *IRFunction
 body IRFunction
}

// Bound retained work before allocating or traversing operand slices.
// Other bodies keep their existing dispatcher presentation.
func typedIRReadableGlobalOriginBounded(fn *IRFunction)bool{
 if fn==nil||len(fn.Blocks)>64||len(fn.Values)>512||len(fn.Places)>512||
  len(fn.Params)>256||len(fn.Results)>256||len(fn.Locals)>256||
  len(fn.Captures)!=0||len(fn.CapturedCells)!=0{return false}
 instructions,operands:=0,0
 for _,place:=range fn.Places{if len(place.Field)!=0{return false}}
 for _,block:=range fn.Blocks{
  if len(block.Instrs)>512-instructions{return false}
  instructions+=len(block.Instrs)
  if len(block.Term.Inputs)>4096-operands{return false};operands+=len(block.Term.Inputs)
  if len(block.Term.Targets)>4096-operands{return false};operands+=len(block.Term.Targets)
  for _,op:=range block.Instrs{
   if len(op.SelectCases)!=0||len(op.FieldPath)!=0||len(op.CompositeKeys)!=0{return false}
   if len(op.Inputs)>4096-operands{return false};operands+=len(op.Inputs)
   if len(op.Results)>4096-operands{return false};operands+=len(op.Results)
   if len(op.Places)>4096-operands{return false};operands+=len(op.Places)
  }
 }
 return true
}

func captureTypedIRReadableGlobalOrigin(p *IRProgram,fn *IRFunction){
 if p==nil||p.Compiler==nil||!p.Compiler.typedIRReadableLocals||!p.Compiler.typedIRReadableModules||fn==nil||fn.readableGlobalOrigin!=nil||fn.Decl==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  fn.InitOwner||fn.Closure!=0||fn.Receiver!=0||fn.ManualAdapter!=0||fn.localResource!=nil||
  fn.RangeDeferOwner!=0||len(fn.Places)>512{return}
 hasGlobal:=false
 for _,place:=range fn.Places{
  if place.Kind==IRPlaceSymbol&&typedIRReadableGlobalSymbol(p,place.Symbol)&&typedIRReadableScalarType(p,place.Type){
   hasGlobal=true;break
  }
 }
 if !hasGlobal||!typedIRReadableGlobalOriginBounded(fn){return}
 // Own every mutable physical slice. AST and constant values are
 // original checked identities; nested nonempty aggregate slices refuse.
 body:=*fn
 body.Params=slices.Clone(fn.Params);body.Results=slices.Clone(fn.Results);body.Locals=slices.Clone(fn.Locals)
 body.Captures=slices.Clone(fn.Captures);body.CapturedCells=slices.Clone(fn.CapturedCells)
 body.Values=slices.Clone(fn.Values)
 body.Places=slices.Clone(fn.Places)
 for i:=range body.Places{body.Places[i].Field=slices.Clone(fn.Places[i].Field)}
 body.Blocks=slices.Clone(fn.Blocks)
 for i:=range body.Blocks{
  block:=&body.Blocks[i];actual:=&fn.Blocks[i]
  block.Term.Inputs=slices.Clone(actual.Term.Inputs);block.Term.Targets=slices.Clone(actual.Term.Targets)
  block.Instrs=slices.Clone(actual.Instrs)
  for j:=range block.Instrs{
   op:=&block.Instrs[j];source:=&actual.Instrs[j]
   op.Inputs=slices.Clone(source.Inputs);op.Results=slices.Clone(source.Results);op.Places=slices.Clone(source.Places)
   op.SelectCases=slices.Clone(source.SelectCases);op.FieldPath=slices.Clone(source.FieldPath);op.CompositeKeys=slices.Clone(source.CompositeKeys)
  }
 }
 fn.readableGlobalOrigin=&typedIRReadableGlobalOrigin{program:p,function:fn,body:body}
}

// Recheck the original physical IR at admission, not per instruction.
// Every physical instruction and terminator edge is compared, including
// guard producers and exact source-owner pointers. This is not an AST
// fingerprint: the global receipt separately checks the live checked source.
func(o *typedIRReadableGlobalOrigin) valid(p *IRProgram,fn *IRFunction)bool{
 if o==nil||fn==nil||o.program!=p||o.function!=fn||fn.readableGlobalOrigin!=o||
  fn.Decl!=o.body.Decl||fn.Body!=o.body.Body||!typedIRReadableGlobalOriginBounded(fn){return false}
 body:=*fn
 body.readableGlobalOrigin=nil
 return reflect.DeepEqual(body,o.body)
}
