package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// New presentation receipts do not extend the scalar type class used
// by lexical SSA or local declaration relocation. Keep all original
// string and float storage and ordinary instructions, including clone/drop order.
type typedIRReadableExtraReceipt struct {
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 stringParams map[IRSymbolID]types.Object
 stringValues map[IRValueID]bool
 expressions map[IRSpan]ast.Expr
 remainders map[IRSpan]typedIRReadableRemainderProof
 divisions map[IRSpan]typedIRReadableRemainderProof
 float *typedIRReadableFloatCastReceipt
 localDivisors *typedIRReadableLocalDivisorReceipt
 literalPanics *typedIRReadableLiteralPanicReceipt
}

type typedIRReadableRemainderProof struct{
 typ IRTypeID
 left,right,result IRValueID
 producerBlock IRBlockID
 producerIndex int
 value constant.Value
 operator token.Token
}

type typedIRReadableExtraDefinition struct{
 instruction IRInstr
 block IRBlockID
 index int
}

func typedIRReadableExactString(p *IRProgram,id IRTypeID)bool{
 return p!=nil&&id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&
  types.Identical(p.Types[id].Go,types.Typ[types.String])
}

func(r *typedIRReadableExtraReceipt) floatParam(p *IRProgram,fn *IRFunction,id IRSymbolID)bool{
 return r!=nil&&r.float.param(p,fn,id)
}
func(r *typedIRReadableExtraReceipt) floatValue(p *IRProgram,fn *IRFunction,id IRValueID)bool{
 return r!=nil&&r.float.value(p,fn,id)
}
func typedIRReadableConstantDivisorOperation(op IRInstr)bool{
 return op.Op==IRBinary&&(op.Token==token.REM||op.Token==token.QUO)
}
func typedIRReadableExactInteger(p *IRProgram,id IRTypeID)bool{
 if !typedIRReadableScalarType(p,id){return false}
 b,ok:=p.Types[id].Go.Underlying().(*types.Basic)
 return ok&&b.Info()&types.IsInteger!=0
}

func(r *typedIRReadableExtraReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r!=nil&&r.program==p&&r.function==fn&&r.owner==owner
}

func(r *typedIRReadableExtraReceipt) stringValue(p *IRProgram,fn *IRFunction,id IRValueID)bool{
 return r!=nil&&r.program==p&&r.function==fn&&id!=0&&int(id)<len(fn.Values)&&
  fn.Values[id].ID==id&&r.stringValues[id]&&typedIRReadableExactString(p,fn.Values[id].Type)
}

func(r *typedIRReadableExtraReceipt) stringParam(p *IRProgram,fn *IRFunction,id IRSymbolID)bool{
 return r!=nil&&r.program==p&&r.function==fn&&id!=0&&int(id)<len(p.Symbols)&&
  r.stringParams[id]!=nil&&p.Symbols[id].ID==id&&p.Symbols[id].Object==r.stringParams[id]&&
  typedIRReadableExactString(p,p.Symbols[id].Type)
}

func typedIRReadableStringOperation(p *IRProgram,fn *IRFunction,i IRInstr)bool{
 if typedIRReadableExactString(p,i.Type){return true}
 if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&typedIRReadableExactString(p,p.Symbols[i.Symbol].Type){return true}
 for _,ids:=range [][]IRValueID{i.Inputs,i.Results}{
  for _,id:=range ids{if id!=0&&int(id)<len(fn.Values)&&typedIRReadableExactString(p,fn.Values[id].Type){return true}}
 }
 for _,id:=range i.Places{if id!=0&&int(id)<len(fn.Places)&&typedIRReadableExactString(p,fn.Places[id].Type){return true}}
 return false
}

// Build once per actual structured function, not per instruction or
// call. No other source expressions acquire authority from this map.
func typedIRReadableExtras(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)(*typedIRReadableExtraReceipt,bool){
 if p==nil||fn==nil||owner==nil||owner.program!=p||fn.Decl==nil||fn.Body==nil||
  owner.declarations[fn.Decl]!=fn.File||fn.Decl.Body!=fn.Body||fn.Decl.Type==nil||fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols)||len(fn.Values)==0||len(fn.Blocks)==0{return nil,false}
 need:=false
 for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Locals}{
  for _,id:=range group{if id!=0&&int(id)<len(p.Symbols)&&(typedIRReadableExactString(p,p.Symbols[id].Type)||typedIRReadableExactFloat64(p,p.Symbols[id].Type)){need=true}}
 }
 for _,v:=range fn.Values[1:]{if typedIRReadableExactString(p,v.Type)||typedIRReadableExactFloat64(p,v.Type){need=true}}
 for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{if typedIRReadableConstantDivisorOperation(op){need=true}}}
 if !need{return nil,true}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||fn.Decl.Name==nil{return nil,false}
 object,ok:=p.Symbols[fn.Symbol].Object.(*types.Func)
 if !ok||object==nil||pkg.Info.Defs[fn.Decl.Name]!=object{return nil,false}
 sig,ok:=object.Type().(*types.Signature)
 if !ok||sig.Params().Len()!=len(fn.Params)||sig.Results().Len()!=len(fn.Results){return nil,false}
 r:=&typedIRReadableExtraReceipt{program:p,function:fn,owner:owner,
  stringParams:make(map[IRSymbolID]types.Object),stringValues:make(map[IRValueID]bool),
  expressions:make(map[IRSpan]ast.Expr),remainders:make(map[IRSpan]typedIRReadableRemainderProof),divisions:make(map[IRSpan]typedIRReadableRemainderProof)}
 r.float,ok=typedIRReadableFloatCasts(p,fn,owner)
 if !ok{return nil,false}
 named:=make(map[types.Object]bool)
 if fn.Decl.Type.Params!=nil{
  for _,field:=range fn.Decl.Type.Params.List{for _,name:=range field.Names{if obj:=pkg.Info.Defs[name];obj!=nil{named[obj]=true}}}
 }
 for j,id:=range fn.Params{
  if id==0||int(id)>=len(p.Symbols){return nil,false}
  if !typedIRReadableExactString(p,p.Symbols[id].Type){continue}
  actual:=sig.Params().At(j)
  if !named[actual]||p.Symbols[id].Object!=actual||!types.Identical(actual.Type(),types.Typ[types.String]){return nil,false}
  r.stringParams[id]=actual
 }
 // No string result or local cell relocation. Only readonly formals.
 for _,group:=range [][]IRSymbolID{fn.Results,fn.Locals}{
  for _,id:=range group{
   if id==0||int(id)>=len(p.Symbols)||typedIRReadableExactString(p,p.Symbols[id].Type){return nil,false}
  }
 }
 wanted:=make(map[IRSpan]bool)
 for j:=1;j<len(fn.Values);j++{
  v:=fn.Values[j]
  if !typedIRReadableExactString(p,v.Type){continue}
  if v.ID!=IRValueID(j)||v.Span.File!=fn.File||v.Span.Start>=v.Span.End{return nil,false}
  r.stringValues[v.ID]=true
  wanted[v.Span]=true
 }
 defs:=make(map[IRValueID]typedIRReadableExtraDefinition)
 duplicate:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if typedIRReadableConstantDivisorOperation(op){
    if len(op.Inputs)!=2||op.Span.File!=fn.File||op.Span.Start>=op.Span.End||op.Inputs[1]==0||int(op.Inputs[1])>=len(fn.Values){return nil,false}
    wanted[op.Span]=true
    wanted[fn.Values[op.Inputs[1]].Span]=true
   }
   for _,id:=range op.Results{if _,ok:=defs[id];ok{duplicate[id]=true};defs[id]=typedIRReadableExtraDefinition{op,block.ID,index}}
  }
 }
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,literal:=n.(*ast.FuncLit);literal{return false}
  expr,ok:=n.(ast.Expr)
  if !ok{return true}
  if _,paren:=expr.(*ast.ParenExpr);paren{return true}
  span:=p.Span(fn.File,expr)
  if !wanted[span]{return true}
  if r.expressions[span]!=nil{valid=false;return false}
  r.expressions[span]=expr
  return true
 })
 if !valid||len(r.expressions)!=len(wanted){return nil,false}
 var localOps []IRInstr
 seenDivisors:=make(map[IRSpan]bool)
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if !typedIRReadableConstantDivisorOperation(op){continue}
   if seenDivisors[op.Span]{return nil,false};seenDivisors[op.Span]=true
   target:=r.remainders
   if op.Token==token.QUO{target=r.divisions}
   if _,exists:=target[op.Span];exists{return nil,false}
   proof,ok:=typedIRReadableRemainderReceipt(p,fn,pkg.Info,r,op,defs,duplicate)
   if !ok{localOps=append(localOps,op);continue}
   target[op.Span]=proof
  }
 }
 if len(localOps)!=0{
  r.localDivisors,ok=typedIRReadableLocalDivisors(p,fn,owner,pkg.Info,r.expressions,defs,duplicate,localOps)
  if !ok{return nil,false}
 }
 r.literalPanics=typedIRReadableLiteralPanics(p,fn,owner,r,defs,duplicate)
 return r,true
}

func typedIRReadableRemainderReceipt(p *IRProgram,fn *IRFunction,info *types.Info,r *typedIRReadableExtraReceipt,op IRInstr,defs map[IRValueID]typedIRReadableExtraDefinition,duplicate map[IRValueID]bool)(typedIRReadableRemainderProof,bool){
 var no typedIRReadableRemainderProof
 if !typedIRReadableConstantDivisorOperation(op)||len(op.Inputs)!=2||len(op.Results)!=1||!typedIRReadableExactInteger(p,op.Type){return no,false}
 result:=op.Results[0]
 if result==0||int(result)>=len(fn.Values)||fn.Values[result].ID!=result||fn.Values[result].Type!=op.Type||fn.Values[result].Span!=op.Span{return no,false}
 expr,ok:=r.expressions[op.Span].(*ast.BinaryExpr)
 if !ok||expr.Op!=op.Token||!typedIRReadableCallSameType(info.TypeOf(expr),p.Types[op.Type].Go){return no,false}
 for j,src:=range []ast.Expr{expr.X,expr.Y}{
  id:=op.Inputs[j]
  if id==0||int(id)>=len(fn.Values){return no,false}
  v:=fn.Values[id]
  if v.ID!=id||v.Type!=op.Type||v.Span!=p.Span(fn.File,ast.Unparen(src)){return no,false}
 }
 id:=op.Inputs[1]
 right:=ast.Unparen(expr.Y)
 checked,ok:=info.Types[right]
 definition,found:=defs[id]
 producer:=definition.instruction
 if !ok||checked.Value==nil||checked.Value.Kind()!=constant.Int||constant.Sign(checked.Value)==0||
  !found||duplicate[id]||producer.Op!=IRConst||len(producer.Results)!=1||producer.Results[0]!=id||
  producer.Type!=op.Type||producer.Span!=fn.Values[id].Span||producer.Constant==nil||
  producer.Constant.Kind()!=constant.Int||!constant.Compare(producer.Constant,token.EQL,checked.Value){return no,false}
 return typedIRReadableRemainderProof{op.Type,op.Inputs[0],id,result,definition.block,definition.index,checked.Value,op.Token},true
}

// The actual original divisor definition is checked again at use;
// no span-only or stale receipt can authorize another physical operand.
func(r *typedIRReadableExtraReceipt) remainderAllowed(p *IRProgram,fn *IRFunction,op IRInstr)bool{
 return op.Token==token.REM&&r.constantDivisorAllowed(p,fn,op)
}
// RegionValues first validates every local initializer against the
// actual CFG; only then may this exact operator occurrence be used.
func(r *typedIRReadableExtraReceipt) divisorAllowed(p *IRProgram,fn *IRFunction,op IRInstr)bool{
 return r.constantDivisorAllowed(p,fn,op)||r!=nil&&r.localDivisors.allows(p,fn,op)
}
func(r *typedIRReadableExtraReceipt) constantDivisorAllowed(p *IRProgram,fn *IRFunction,op IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn||!typedIRReadableConstantDivisorOperation(op)||
  len(op.Inputs)!=2||len(op.Results)!=1{return false}
 target:=r.remainders
 if op.Token==token.QUO{target=r.divisions}
 proof,ok:=target[op.Span]
 if !ok||proof.operator!=op.Token||proof.typ!=op.Type||proof.left!=op.Inputs[0]||proof.right!=op.Inputs[1]||proof.result!=op.Results[0]||
  proof.right==0||int(proof.right)>=len(fn.Values)||proof.producerBlock==0||int(proof.producerBlock)>=len(fn.Blocks)||
  proof.producerIndex<0||proof.producerIndex>=len(fn.Blocks[proof.producerBlock].Instrs){return false}
 producer:=fn.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 return producer.Op==IRConst&&len(producer.Results)==1&&producer.Results[0]==proof.right&&
  producer.Type==proof.typ&&producer.Span==fn.Values[proof.right].Span&&producer.Constant!=nil&&
  producer.Constant.Kind()==constant.Int&&constant.Compare(producer.Constant,token.EQL,proof.value)
}

func typedIRReadableStringInstruction(p *IRProgram,fn *IRFunction,r *typedIRReadableExtraReceipt,i IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn||!typedIRReadableInstructionMetadata(i)||
  !typedIRReadableExactString(p,i.Type)||i.Symbol!=0||len(i.Results)!=1||
  !r.stringValue(p,fn,i.Results[0])||fn.Values[i.Results[0]].Span!=i.Span{return false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return false}
 expr:=r.expressions[i.Span]
 if expr==nil||pkg.Info.TypeOf(expr)==nil||!typedIRReadableCallSameType(types.Default(pkg.Info.TypeOf(expr)),types.Typ[types.String]){return false}
 switch i.Op{
 case IRConst:
  value,known:=pkg.Info.Types[expr]
  return len(i.Inputs)==0&&len(i.Places)==0&&i.Constant!=nil&&i.Constant.Kind()==constant.String&&
   known&&value.Value!=nil&&value.Value.Kind()==constant.String&&constant.StringVal(value.Value)==constant.StringVal(i.Constant)
 case IRLoad:
  if len(i.Inputs)!=0||len(i.Places)!=1{return false}
  id:=i.Places[0]
  if id==0||int(id)>=len(fn.Places){return false}
  place:=fn.Places[id]
  ident,ok:=expr.(*ast.Ident)
  return ok&&place.ID==id&&place.Kind==IRPlaceSymbol&&r.stringParam(p,fn,place.Symbol)&&
   place.Type==i.Type&&pkg.Info.Uses[ident]==p.Symbols[place.Symbol].Object
 case IRBinary:
  bin,ok:=expr.(*ast.BinaryExpr)
  if !ok||bin.Op!=token.ADD||i.Token!=token.ADD||len(i.Inputs)!=2||len(i.Places)!=0{return false}
  for j,src:=range []ast.Expr{bin.X,bin.Y}{
   id:=i.Inputs[j]
   if !r.stringValue(p,fn,id)||fn.Values[id].Type!=i.Type||fn.Values[id].Span!=p.Span(fn.File,ast.Unparen(src)){return false}
  }
  return true
 }
 return false
}
