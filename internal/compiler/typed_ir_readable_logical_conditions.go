package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "maps"
)

// Separate exact source/physical receipt for the original untyped
// logical condition temporary. It owns no general untyped scalar,
// relocation, new operation rendering or synthetic CFG edge.
type typedIRReadableLogicalOpKey struct{block IRBlockID;index int}
type typedIRReadableLogicalUse struct{value IRValueID;block IRBlockID;index int;branch bool}
type typedIRReadableLogicalOp struct{
 op IROp
 span IRSpan
 typ IRTypeID
 token token.Token
 symbol IRSymbolID
 inputs [2]IRValueID
 inputCount int
 result IRValueID
 resultCount int
 place IRPlaceID
 placeCount int
}
type typedIRReadableLogicalSlot struct{typ IRTypeID;span IRSpan}
type typedIRReadableLogicalValue struct{typ IRTypeID;span IRSpan}
type typedIRReadableLogicalReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 slots map[IRSymbolID]typedIRReadableLogicalSlot
 places map[IRPlaceID]IRSymbolID
 values map[IRValueID]typedIRReadableLogicalValue
 ops map[typedIRReadableLogicalOpKey]typedIRReadableLogicalOp
 uses map[typedIRReadableLogicalUse]int
 branches map[IRValueID]IRBlockID
}

func typedIRReadableLogicalOpFor(op IRInstr)(typedIRReadableLogicalOp,bool){
 var no typedIRReadableLogicalOp
 if !typedIRReadableInstructionMetadata(op)||len(op.Inputs)>2||len(op.Results)>1||len(op.Places)>1{return no,false}
 row:=typedIRReadableLogicalOp{op:op.Op,span:op.Span,typ:op.Type,token:op.Token,symbol:op.Symbol,
  inputCount:len(op.Inputs),resultCount:len(op.Results),placeCount:len(op.Places)}
 copy(row.inputs[:],op.Inputs)
 if len(op.Results)!=0{row.result=op.Results[0]}
 if len(op.Places)!=0{row.place=op.Places[0]}
 return row,true
}

func(r *typedIRReadableLogicalReceipt) identityValid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r!=nil&&r.program==p&&r.function==fn&&r.owner==owner
}
func(r *typedIRReadableLogicalReceipt) slot(p *IRProgram,fn *IRFunction,id IRSymbolID)bool{
 if r==nil||r.program!=p||r.function!=fn||id==0||int(id)>=len(p.Symbols){return false}
 row,ok:=r.slots[id];symbol:=p.Symbols[id]
 return ok&&symbol.ID==id&&symbol.Kind==IRSymbolVar&&!symbol.Global&&!symbol.External&&symbol.Object==nil&&
  symbol.Package==fn.Package&&symbol.Type==row.typ&&symbol.Span==row.span&&typedIRReadableUntypedBool(p,row.typ)
}
func(r *typedIRReadableLogicalReceipt) place(p *IRProgram,fn *IRFunction,id IRPlaceID)bool{
 if r==nil||r.program!=p||r.function!=fn||id==0||int(id)>=len(fn.Places){return false}
 symbol,ok:=r.places[id]
 if !ok||!r.slot(p,fn,symbol){return false}
 place:=fn.Places[id]
 row:=r.slots[symbol]
 return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==symbol&&place.Type==row.typ&&place.Span==row.span&&
  place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
}
func(r *typedIRReadableLogicalReceipt) value(p *IRProgram,fn *IRFunction,id IRValueID)bool{
 if r==nil||r.program!=p||r.function!=fn||id==0||int(id)>=len(fn.Values){return false}
 row,ok:=r.values[id];value:=fn.Values[id]
 return ok&&value.ID==id&&value.Type==row.typ&&value.Span==row.span&&typedIRReadableUntypedBool(p,row.typ)
}
func(r *typedIRReadableLogicalReceipt) owns(block IRBlockID,index int)bool{
 if r==nil{return false}
 _,ok:=r.ops[typedIRReadableLogicalOpKey{block,index}]
 return ok
}
func(r *typedIRReadableLogicalReceipt) instruction(p *IRProgram,fn *IRFunction,block IRBlockID,index int,op IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn{return false}
 expected,known:=r.ops[typedIRReadableLogicalOpKey{block,index}]
 actual,ok:=typedIRReadableLogicalOpFor(op)
 return known&&ok&&actual==expected
}
func(r *typedIRReadableLogicalReceipt) use(p *IRProgram,fn *IRFunction,id IRValueID,block IRBlockID,index int,branch bool)bool{
 return r.value(p,fn,id)&&r.uses[typedIRReadableLogicalUse{id,block,index,branch}]==1
}
func(r *typedIRReadableLogicalReceipt) branch(p *IRProgram,fn *IRFunction,id IRValueID,block IRBlockID)bool{
 if !r.value(p,fn,id)||r.branches[id]!=block||block==0||int(block)>=len(fn.Blocks){return false}
 term:=fn.Blocks[block].Term
 return term.Kind==IRBranch&&len(term.Inputs)==1&&term.Inputs[0]==id
}

// Direct nonconstant untyped LAND/LOR conditions with two independently
// checked scalar comparisons. The generic region solver still owns the
// whole actual CFG and emission; this receipt proves only the original
// short-circuit condition slot and exact source evaluation/use edges.
func typedIRReadableLogicalConditions(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,q *typedIRReadableCFG,extra *typedIRReadableExtraReceipt)(*typedIRReadableLogicalReceipt,bool){
 if p==nil||fn==nil||owner==nil||owner.program!=p||q==nil||fn.Body==nil||fn.Decl==nil||fn.Body!=fn.Decl.Body{return nil,false}
 // Typed bool expressions need no new receipt; unrelated functions
 // never perform another source or physical traversal.
 candidates:=make(map[IRSymbolID]int)
 for _,id:=range fn.Locals{
  if id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==nil&&typedIRReadableUntypedBool(p,p.Symbols[id].Type){candidates[id]++}
 }
 if len(candidates)==0{return nil,true}
 if len(q.successors)!=len(fn.Blocks)+1||len(q.predecessors)!=len(fn.Blocks)+1||!typedIRReadableActualEdges(fn,q){return nil,false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return nil,false}
 type condition struct{expr *ast.BinaryExpr;parent IRSpan}
 source:=make(map[IRSpan]condition)
 valid:=true
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if !valid{return false}
  var expr ast.Expr
  switch n:=node.(type){
  case *ast.FuncLit:return false
  case *ast.IfStmt:expr=n.Cond
  case *ast.ForStmt:expr=n.Cond
  default:return true
  }
  bin,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
  if !ok||bin.Op!=token.LAND&&bin.Op!=token.LOR{return true}
  tv,known:=pkg.Info.Types[bin]
  if !known||tv.Type==nil{valid=false;return false}
  if tv.Value!=nil||!types.Identical(tv.Type,types.Typ[types.UntypedBool]){return true}
  span,parent:=p.Span(fn.File,bin),p.Span(fn.File,node)
  if span.File!=fn.File||span.Start>=span.End||parent.File!=fn.File||parent.Start>=parent.End||source[span].expr!=nil{valid=false;return false}
  source[span]=condition{bin,parent}
  return true
 })
 if !valid{return nil,false}
 if len(source)==0{return nil,true}
 defs:=make(map[IRValueID]typedIRReadableGlobalDefinition)
 duplicates:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   for _,id:=range op.Results{
    if _,found:=defs[id];found{duplicates[id]=true}
    defs[id]=typedIRReadableGlobalDefinition{block.ID,index}
   }
  }
 }
 r:=&typedIRReadableLogicalReceipt{program:p,function:fn,owner:owner,
  slots:make(map[IRSymbolID]typedIRReadableLogicalSlot),places:make(map[IRPlaceID]IRSymbolID),
  values:make(map[IRValueID]typedIRReadableLogicalValue),ops:make(map[typedIRReadableLogicalOpKey]typedIRReadableLogicalOp),
  uses:make(map[typedIRReadableLogicalUse]int),branches:make(map[IRValueID]IRBlockID)}
 addOp:=func(block IRBlockID,index int,op IRInstr)bool{
  key:=typedIRReadableLogicalOpKey{block,index}
  if _,exists:=r.ops[key];exists{return false}
  row,ok:=typedIRReadableLogicalOpFor(op)
  if !ok{return false}
  r.ops[key]=row
  return true
 }
 addValue:=func(id IRValueID,span IRSpan,typ IRTypeID)bool{
  if id==0||int(id)>=len(fn.Values)||duplicates[id]||!typedIRReadableUntypedBool(p,typ){return false}
  if _,exists:=r.values[id];exists{return false}
  value:=fn.Values[id]
  if value.ID!=id||value.Type!=typ||value.Span!=span{return false}
  r.values[id]=typedIRReadableLogicalValue{typ,span}
  return true
 }
 addUse:=func(id IRValueID,block IRBlockID,index int,branch bool)bool{
  key:=typedIRReadableLogicalUse{id,block,index,branch}
  if !r.value(p,fn,id)||r.uses[key]!=0{return false}
  r.uses[key]=1
  if branch{
   if r.branches[id]!=0||q.branchOnly[id]!=block{return false}
   r.branches[id]=block
  }
  return true
 }
 // The existing bounded checked scalar producer tree authenticates
 // each comparison's operands. Its optional divisor callback is
 // only the already-checked local/constant receipt; RegionValues
 // independently authenticates actual local initialization dominance.
 claimed:=make(map[typedIRReadableLogicalOpKey]bool)
 compare:=func(expr ast.Expr,id IRValueID,block IRBlock,before int)(int,int,bool){
  bin,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
  if !ok||!typedIRReadableComparison(bin.Op)||id==0||int(id)>=len(fn.Values)||duplicates[id]{return 0,0,false}
  checked,known:=pkg.Info.Types[bin]
  if !known||checked.Type==nil||checked.Value!=nil||!types.Identical(checked.Type,types.Typ[types.UntypedBool]){return 0,0,false}
  def,known:=defs[id]
  if !known||def.block!=block.ID||def.index<0||def.index>=before{return 0,0,false}
  op:=block.Instrs[def.index]
  span:=p.Span(fn.File,bin)
  if op.Op!=IRBinary||op.Token!=bin.Op||len(op.Inputs)!=2||len(op.Results)!=1||op.Results[0]!=id||len(op.Places)!=0||
   op.Span!=span||!addValue(id,span,op.Type)||!addOp(block.ID,def.index,op){return 0,0,false}
  seen:=make(map[IRValueID]bool)
  first,last:=-1,-1
  for j,operand:=range []ast.Expr{bin.X,bin.Y}{
   proofs,ok:=typedIRReadableScalarSourceRHS(p,fn,pkg.Info,operand,op.Inputs[j],defs,duplicates,seen,
    func(op IRInstr)bool{return extra.divisorAllowed(p,fn,op)})
   if !ok||len(proofs)==0{return 0,0,false}
   for _,proof:=range proofs{
    key:=typedIRReadableLogicalOpKey{proof.producerBlock,proof.producerIndex}
    if proof.producerBlock!=block.ID||proof.producerIndex>=def.index||claimed[key]||
     last>=0&&proof.producerIndex!=last+1{return 0,0,false}
    claimed[key]=true
    if first<0{first=proof.producerIndex}
    last=proof.producerIndex
   }
  }
  if first<0||last+1!=def.index{return 0,0,false}
  return first,def.index,true
 }
 exactStore:=func(op IRInstr,span IRSpan,id IRValueID)bool{
  return op.Op==IRStore&&op.Span==span&&len(op.Inputs)==1&&op.Inputs[0]==id&&len(op.Results)==0&&len(op.Places)==1
 }
 actualBlock:=func(id IRBlockID)bool{return id!=0&&int(id)<len(fn.Blocks)&&fn.Blocks[id].ID==id}
 for _,block:=range fn.Blocks[1:]{
  term:=block.Term
  row,known:=source[term.Span]
  if term.Kind!=IRBranch||!known{continue}
  delete(source,term.Span)
  if len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||len(block.Instrs)<4{return nil,false}
  span:=term.Span
  left:=term.Inputs[0]
  _,leftIndex,ok:=compare(row.expr.X,left,block,len(block.Instrs))
  if !ok||leftIndex+4!=len(block.Instrs){return nil,false}
  declareIndex,zeroIndex,initIndex:=leftIndex+1,leftIndex+2,leftIndex+3
  declare,zero,init:=block.Instrs[declareIndex],block.Instrs[zeroIndex],block.Instrs[initIndex]
  symbol,typ:=declare.Symbol,declare.Type
  if candidates[symbol]!=1||!typedIRReadableLocalDeclareShape(declare)||declare.Span!=span||!typedIRReadableUntypedBool(p,typ)||
   symbol==0||int(symbol)>=len(p.Symbols){return nil,false}
  for _,id:=range fn.Params{if id==symbol{return nil,false}}
  for _,id:=range fn.Results{if id==symbol{return nil,false}}
  if _,exists:=r.slots[symbol];exists{return nil,false}
  r.slots[symbol]=typedIRReadableLogicalSlot{typ,span}
  if !r.slot(p,fn,symbol)||zero.Op!=IRZero||zero.Type!=typ||zero.Span!=span||len(zero.Results)!=1||
   len(zero.Inputs)!=0||len(zero.Places)!=0||!addValue(zero.Results[0],span,typ)||
   !exactStore(init,span,zero.Results[0])||!addOp(block.ID,declareIndex,declare)||!addOp(block.ID,zeroIndex,zero)||
   !addOp(block.ID,initIndex,init)||!addUse(zero.Results[0],block.ID,initIndex,false){return nil,false}
  // Go && enters RHS on true; || enters RHS on false. Check the
  // actual successor ordinals, not a reconstructed source CFG.
  skipID,rhsID:=term.Targets[0],term.Targets[1]
  if row.expr.Op==token.LAND{skipID,rhsID=rhsID,skipID}
  if !actualBlock(skipID)||!actualBlock(rhsID)||skipID==block.ID||rhsID==block.ID||
   len(q.predecessors[skipID])!=1||q.predecessors[skipID][0]!=block.ID||
   len(q.predecessors[rhsID])!=1||q.predecessors[rhsID][0]!=block.ID{return nil,false}
  skip,rhs:=fn.Blocks[skipID],fn.Blocks[rhsID]
  if skip.Term.Kind!=IRJump||rhs.Term.Kind!=IRJump||skip.Term.Span!=span||rhs.Term.Span!=span||
   len(skip.Term.Targets)!=1||len(rhs.Term.Targets)!=1||skip.Term.Targets[0]!=rhs.Term.Targets[0]||
   len(skip.Instrs)!=1||len(rhs.Instrs)<2{return nil,false}
  doneID:=skip.Term.Targets[0]
  if !actualBlock(doneID)||doneID==block.ID||doneID==skipID||doneID==rhsID||len(q.predecessors[doneID])!=2||
   !(q.predecessors[doneID][0]==skipID&&q.predecessors[doneID][1]==rhsID||q.predecessors[doneID][0]==rhsID&&q.predecessors[doneID][1]==skipID){return nil,false}
  skipStore:=skip.Instrs[0]
  rhsStoreIndex:=len(rhs.Instrs)-1
  rhsStore:=rhs.Instrs[rhsStoreIndex]
  if !exactStore(skipStore,span,left)||len(rhsStore.Inputs)!=1||!exactStore(rhsStore,span,rhsStore.Inputs[0])||
   skipStore.Places[0]!=rhsStore.Places[0]||init.Places[0]==skipStore.Places[0]{return nil,false}
  right:=rhsStore.Inputs[0]
  first,rightIndex,ok:=compare(row.expr.Y,right,rhs,rhsStoreIndex)
  if !ok||first!=0||rightIndex+1!=rhsStoreIndex||!addOp(skipID,0,skipStore)||!addOp(rhsID,rhsStoreIndex,rhsStore)||
   !addUse(left,block.ID,len(block.Instrs),true)||!addUse(left,skipID,0,false)||!addUse(right,rhsID,rhsStoreIndex,false){return nil,false}
  for _,id:=range []IRPlaceID{init.Places[0],skipStore.Places[0]}{
   if id==0||int(id)>=len(fn.Places){return nil,false}
   if _,exists:=r.places[id];exists{return nil,false}
   r.places[id]=symbol
   if !r.place(p,fn,id){return nil,false}
  }
  done:=fn.Blocks[doneID]
  if len(done.Instrs)!=1||done.Term.Kind!=IRBranch||done.Term.Span!=row.parent||len(done.Term.Inputs)!=1||
   len(done.Term.Targets)!=2||done.Term.Targets[0]==done.Term.Targets[1]{return nil,false}
  load:=done.Instrs[0];joined:=done.Term.Inputs[0]
  if load.Op!=IRLoad||load.Span!=span||load.Type!=typ||len(load.Inputs)!=0||len(load.Results)!=1||
   load.Results[0]!=joined||len(load.Places)!=1||load.Places[0]!=skipStore.Places[0]||
   !addValue(joined,span,typ)||!addOp(doneID,0,load)||!addUse(joined,doneID,1,true){return nil,false}
 }
 if len(source)!=0||len(r.slots)==0{return nil,false}

 // Independently compare the entire original physical use and place
 // census against the exact source-authorized logical occurrences.
 actualUses:=make(map[typedIRReadableLogicalUse]int)
 expectedPlaces,actualPlaces:=make(map[IRPlaceID]int),make(map[IRPlaceID]int)
 for _,row:=range r.ops{if row.placeCount!=0{expectedPlaces[row.place]++}}
 for index,place:=range fn.Places{
  id:=IRPlaceID(index)
  if _,owned:=r.slots[place.Symbol];owned&&!r.place(p,fn,id){return nil,false}
  if place.Parent!=0{
   if int(place.Parent)>=len(fn.Places){return nil,false}
   if _,owned:=r.slots[fn.Places[place.Parent].Symbol];owned{return nil,false}
  }
  if r.value(p,fn,place.Base)||r.value(p,fn,place.Index){return nil,false}
 }
 one:=func(id IRValueID,block IRBlockID,index int,branch bool){
  if r.value(p,fn,id){actualUses[typedIRReadableLogicalUse{id,block,index,branch}]++}
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if len(op.SelectCases)!=0{return nil,false}
   if _,owned:=r.slots[op.Symbol];owned&&!r.instruction(p,fn,block.ID,index,op){return nil,false}
   for _,id:=range op.Places{
    if _,owned:=r.places[id];owned{
     if !r.instruction(p,fn,block.ID,index,op){return nil,false}
     actualPlaces[id]++
    }
   }
   one(op.Callee,block.ID,index,false)
   for _,id:=range op.Inputs{one(id,block.ID,index,false)}
  }
  for _,id:=range block.Term.Inputs{one(id,block.ID,len(block.Instrs),block.Term.Kind==IRBranch)}
 }
 if !maps.Equal(r.uses,actualUses)||!maps.Equal(expectedPlaces,actualPlaces){return nil,false}
 return r,true
}

func(r *typedIRReadableLogicalReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,q *typedIRReadableCFG,extra *typedIRReadableExtraReceipt)bool{
 if !r.identityValid(p,fn,owner){return false}
 fresh,ok:=typedIRReadableLogicalConditions(p,fn,owner,q,extra)
 return ok&&fresh!=nil&&maps.Equal(r.slots,fresh.slots)&&maps.Equal(r.places,fresh.places)&&maps.Equal(r.values,fresh.values)&&
  maps.Equal(r.ops,fresh.ops)&&maps.Equal(r.uses,fresh.uses)&&maps.Equal(r.branches,fresh.branches)
}
