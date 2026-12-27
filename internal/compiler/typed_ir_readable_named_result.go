package compiler

import (
 "go/ast"
 "go/types"
 "slices"
)

// Original checked scalar results are ordered named storage slots, not
// SSA return operands. This receipt only admits their already-existing
// ordinary renderer for explicit source returns, with original storage.
type typedIRReadableNamedResultReceipt struct{
 program *IRProgram
 function *IRFunction
 symbols []IRSymbolID
 terms map[IRBlockID]IRSpan
}

func typedIRReadableNamedResultReceiptFor(p *IRProgram,fn *IRFunction)*typedIRReadableNamedResultReceipt{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||fn==nil||fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols)||p.Function(fn.Symbol)!=fn||
  fn.Decl==nil||fn.Decl.Name==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  fn.Decl.Type==nil||fn.Decl.Type.Results==nil||fn.Decl.Recv!=nil||fn.Receiver!=0||fn.Closure!=0||fn.InitOwner||
  fn.ManualAdapter!=0||fn.localResource!=nil||fn.RangeDeferOwner!=0||len(fn.Captures)!=0||len(fn.CapturedCells)!=0||
  fn.Entry==0||int(fn.Entry)>=len(fn.Blocks)||len(fn.Results)==0||
  fn.File==0||int(fn.File)>=len(p.Files){return nil}
 pkg:=p.SourcePackage(fn.Package);file:=p.Files[fn.File]
 callable,ok:=p.Symbols[fn.Symbol].Object.(*types.Func)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||!ok||callable==nil||callable.Pkg()!=pkg.Type||
  pkg.Info.Defs[fn.Decl.Name]!=callable||file.Package!=fn.Package||file.AST==nil||file.Source==nil||
  p.Compiler.fs.File(fn.Decl.Pos())==nil||p.Compiler.fs.File(fn.Decl.Pos())!=p.Compiler.fs.File(file.AST.Pos()){return nil}
 sig,ok:=callable.Type().(*types.Signature)
 count:=len(fn.Results)
 if !ok||sig.Recv()!=nil||sig.Results().Len()!=count{return nil}
 // These are concrete function-local instance symbols, not global IDs.
 localCounts:=map[IRSymbolID]int{}
 params:=map[IRSymbolID]bool{}
 for _,local:=range fn.Locals{localCounts[local]++}
 for _,param:=range fn.Params{params[param]=true}
 checked:=map[types.Object]int{}
 for _,field:=range fn.Decl.Type.Results.List{
  for _,name:=range field.Names{if object:=pkg.Info.Defs[name];object!=nil{checked[object]++}}
 }
 positions:=map[IRSymbolID]int{}
 for position,id:=range fn.Results{
  object:=sig.Results().At(position)
  if id==0||int(id)>=len(p.Symbols)||object.Name()==""||localCounts[id]!=1||params[id]||checked[object]!=1{return nil}
  if _,exists:=positions[id];exists{return nil}
  sym:=p.Symbols[id]
  if sym.ID!=id||sym.Object!=object||sym.Kind!=IRSymbolVar||sym.Package!=fn.Package||sym.Global||sym.External||
   !typedIRReadableScalarType(p,sym.Type)||!types.Identical(p.Types[sym.Type].Go,object.Type()){return nil}
  positions[id]=position
 }
 declSpan:=p.Span(fn.File,fn.Decl)
 returns:=make(map[IRSpan][]ast.Expr)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  switch a:=n.(type){
  case *ast.FuncLit,*ast.DeferStmt,*ast.GoStmt:valid=false;return false
  case *ast.ReturnStmt:
   span:=p.Span(fn.File,a)
   if len(a.Results)!=count||returns[span]!=nil{valid=false;return false}
   expressions:=make([]ast.Expr,count)
   for i,expr:=range a.Results{expressions[i]=ast.Unparen(expr)}
   returns[span]=expressions
  }
  return true
 })
 if !valid||len(returns)==0{return nil}
 placeFor:=func(op IRInstr,position int)bool{
  if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{return false}
  target:=op.Places[0]
  if target==0||int(target)>=len(fn.Places){return false}
  place:=fn.Places[target]
  sym:=p.Symbols[fn.Results[position]]
  return place.ID==target&&place.Kind==IRPlaceSymbol&&place.Symbol==sym.ID&&place.Type==sym.Type&&place.Span==op.Span&&
   place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
 }
 valueFor:=func(input IRValueID,span IRSpan,position int)bool{
  typ:=p.Symbols[fn.Results[position]].Type
  return input!=0&&int(input)<len(fn.Values)&&fn.Values[input].ID==input&&fn.Values[input].Type==typ&&fn.Values[input].Span==span
 }
 // Index actual definitions before inspecting any return block. The
 // existing CFG proof checks dominance across blocks; within a return
 // block every evaluated RHS must precede the first result-slot write.
 type definition struct{block IRBlockID;index int}
 defs:=make(map[IRValueID]definition)
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=fn.Blocks[bi]
  if block.ID!=IRBlockID(bi){return nil}
  for index,op:=range block.Instrs{
   for _,id:=range op.Results{
    if id==0||int(id)>=len(fn.Values){return nil}
    if _,exists:=defs[id];exists{return nil}
    defs[id]=definition{block.ID,index}
   }
  }
 }
 r:=&typedIRReadableNamedResultReceipt{program:p,function:fn,symbols:slices.Clone(fn.Results),terms:make(map[IRBlockID]IRSpan)}
 declares:=make([]int,count)
 nextInit:=0
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=fn.Blocks[bi]
  firstStore:=len(block.Instrs)-count
  for i,op:=range block.Instrs{
   position,declaresResult:=positions[op.Symbol]
   if op.Op==IRDeclare&&declaresResult{
    sym:=p.Symbols[fn.Results[position]]
    if block.ID!=fn.Entry||op.Type!=sym.Type||op.Span!=declSpan||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0{return nil}
    declares[position]++
   }
   touched:=-1
   if op.Op==IRStore{
    for _,pID:=range op.Places{
     if pID!=0&&int(pID)<len(fn.Places){
      if position,known:=positions[fn.Places[pID].Symbol];known{if touched!=-1{return nil};touched=position}
     }
    }
   }
   if touched<0{continue}
   if !placeFor(op,touched){return nil}
   sym:=p.Symbols[fn.Results[touched]]
   if op.Span==declSpan{
    if block.ID!=fn.Entry||i<2||touched!=nextInit{return nil}
    decl,zero:=block.Instrs[i-2],block.Instrs[i-1]
    if decl.Op!=IRDeclare||decl.Symbol!=sym.ID||decl.Type!=sym.Type||decl.Span!=declSpan||
     zero.Op!=IRZero||zero.Span!=declSpan||len(zero.Results)!=1||zero.Results[0]!=op.Inputs[0]||
     !valueFor(op.Inputs[0],declSpan,touched){return nil}
    nextInit++
   }else if !block.Term.UseResultSlots||i!=firstStore+touched||op.Span!=block.Term.Span{return nil}
  }
  term:=block.Term
  if term.Kind!=IRReturn{
   if term.UseResultSlots{return nil}
   continue
  }
  expressions:=returns[term.Span]
  if !term.UseResultSlots||len(term.Inputs)!=0||len(term.Targets)!=0||len(expressions)!=count||firstStore<0{return nil}
  previous:=-1
  for position,expr:=range expressions{
   store:=block.Instrs[firstStore+position]
   if store.Span!=term.Span||!placeFor(store,position)||!valueFor(store.Inputs[0],p.Span(fn.File,expr),position){return nil}
   sourceType:=pkg.Info.TypeOf(expr)
   if sourceType==nil||!types.AssignableTo(sourceType,sig.Results().At(position).Type()){return nil}
   def,known:=defs[store.Inputs[0]]
   if !known||def.block==block.ID&&def.index>=firstStore{return nil}
   // Multiple explicit operands need one actual ordered sampling
   // block in this bounded profile. A complex cross-block operand
   // retains the old dispatcher; single-result dominance is unchanged.
   if count>1{
    if def.block!=block.ID||def.index<=previous{return nil}
    previous=def.index
   }
  }
  r.terms[block.ID]=term.Span
  delete(returns,term.Span)
 }
 if nextInit!=count||len(returns)!=0||len(r.terms)==0{return nil}
 for _,n:=range declares{if n!=1{return nil}}
 return r
}

func(r *typedIRReadableNamedResultReceipt) valid(p *IRProgram,fn *IRFunction)bool{
 if r==nil||r.program!=p||r.function!=fn{return false}
 actual:=typedIRReadableNamedResultReceiptFor(p,fn)
 if actual==nil||!slices.Equal(actual.symbols,r.symbols)||len(actual.terms)!=len(r.terms){return false}
 for id,span:=range r.terms{if actual.terms[id]!=span{return false}}
 return true
}
