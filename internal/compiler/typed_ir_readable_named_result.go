package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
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
 origin *typedIRReadableGlobalOrigin
 terms map[IRBlockID]IRSpan
}

func typedIRReadableNamedResultReceiptFor(p *IRProgram,fn *IRFunction)*typedIRReadableNamedResultReceipt{
 if fn==nil{return nil}
 if len(fn.Results)<=1{return typedIRReadableNamedResultSourceReceiptFor(p,fn)}
 origin:=fn.readableGlobalOrigin
 if !origin.valid(p,fn){return nil}
 receipt:=typedIRReadableNamedResultSourceReceiptFor(p,fn)
 if receipt==nil{return nil}
 receipt.origin=origin
 return receipt
}

// Independent checked source/operand proof. A multi-result receipt
// from here has no origin authority and cannot validate as a region
// receipt until the actual original physical-body custody is joined.
func typedIRReadableNamedResultSourceReceiptFor(p *IRProgram,fn *IRFunction)*typedIRReadableNamedResultReceipt{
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
 var callOrder map[IRSpan]int
 if count>1{
  callOrder=make(map[IRSpan]int)
  nodes:=0
  if !typedIRReadableGlobalSourcePostorder(fn.Body,func(n ast.Node)bool{
   nodes++;if nodes>4096{return false}
   call,ok:=n.(*ast.CallExpr)
   if !ok||pkg.Info.Types[call.Fun].IsType()||pkg.Info.Types[call].Value!=nil{return true}
   span:=p.Span(fn.File,call)
   if span.File!=fn.File||span.Start>=span.End||callOrder[span]!=0{return false}
   callOrder[span]=len(callOrder)+1
   return true
  }){return nil}
 }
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
 defs:=make(map[IRValueID]typedIRReadableNamedResultDefinition)
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=fn.Blocks[bi]
  if block.ID!=IRBlockID(bi){return nil}
  for index,op:=range block.Instrs{
   for _,id:=range op.Results{
    if id==0||int(id)>=len(fn.Values){return nil}
    if _,exists:=defs[id];exists{return nil}
    defs[id]=typedIRReadableNamedResultDefinition{block.ID,index}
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
  if count>1&&!typedIRReadableNamedResultOperands(p,fn,pkg.Info,block,firstStore,expressions,defs,callOrder){return nil}
  r.terms[block.ID]=term.Span
  delete(returns,term.Span)
 }
 if nextInit!=count||len(returns)!=0||len(r.terms)==0{return nil}
 for _,n:=range declares{if n!=1{return nil}}
 return r
}


// Actual source ordinal proof for the bounded multi-result profile.
// The old single-result path does not acquire this additional scope.
type typedIRReadableNamedResultDefinition struct{block IRBlockID;index int}

// Visit only checked evaluated source expression roots. Go's checker
// may fold a parent whose children are not themselves constant (e.g.
// len of an array expression whose elements are not evaluated). The
// ordinary lowerer emits IRConst for that exact checked parent; no
// descendant operation or call should be invented for the receipt.
func typedIRReadableNamedResultEvaluatedPostorder(info *types.Info,root ast.Expr,after func(ast.Node)bool)bool{
 if info==nil||root==nil{return false}
 valid:=true
 var stack []ast.Node
 ast.Inspect(root,func(node ast.Node)bool{
  if !valid{return false}
  if node==nil{
   if len(stack)==0{valid=false;return false}
   last:=stack[len(stack)-1];stack=stack[:len(stack)-1]
   valid=after(last)
   return valid
  }
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  if expr,ok:=node.(ast.Expr);ok{
   // Lowering unparents first; the physical constant is stamped on
   // that actual inner expression, not a parenthesis wrapper.
   if _,paren:=expr.(*ast.ParenExpr);!paren{
    if tv,known:=info.Types[expr];known&&tv.Type!=nil&&tv.Value!=nil{
     valid=after(expr)
     return false
    }
   }
  }
  stack=append(stack,node)
  return true
 })
 return valid&&len(stack)==0
}

func typedIRReadableNamedResultOperands(p *IRProgram,fn *IRFunction,info *types.Info,block IRBlock,firstStore int,expressions []ast.Expr,defs map[IRValueID]typedIRReadableNamedResultDefinition,callOrder map[IRSpan]int)bool{
 const maxWork=4096
 work:=0
 expected:=[]IRSpan{}
 actualCalls:=map[IRSpan]int{}
 dependencyInstructions:=map[int]bool{}
 earliest:=firstStore
 for position,expr:=range expressions{
  scope:=p.Span(fn.File,expr)
  if scope.File!=fn.File||scope.Start>=scope.End{return false}
  contains:=func(span IRSpan)bool{return span.File==scope.File&&span.Start>=scope.Start&&span.End<=scope.End&&span.Start<span.End}
  idents:=map[IRSpan]*ast.Ident{}
  type checkedOperator struct{kind IROp;operator token.Token}
  operators:=map[IRSpan]checkedOperator{}
  type checkedFolded struct{typ types.Type;value constant.Value}
  folded:=map[IRSpan]checkedFolded{}
  recordOperator:=func(expr ast.Expr,kind IROp,operator token.Token)bool{
   tv,known:=info.Types[expr]
   if !known||tv.Type==nil{return false}
   // Folded checked constants have no physical operator producer.
   if tv.Value!=nil{return true}
   span:=p.Span(fn.File,expr)
   if _,exists:=operators[span];exists||!contains(span){return false}
   operators[span]=checkedOperator{kind,operator}
   return true
  }
  // Use the existing checked source expression postorder: nested call
  // arguments precede their actual call, and operands stay source ordered.
  if !typedIRReadableNamedResultEvaluatedPostorder(info,expr,func(n ast.Node)bool{
   work++;if work>maxWork{return false}
   if e,ok:=n.(ast.Expr);ok{
    if _,paren:=e.(*ast.ParenExpr);!paren{
     if tv,known:=info.Types[e];known&&tv.Type!=nil&&tv.Value!=nil{
      span:=p.Span(fn.File,e)
      if _,duplicate:=folded[span];duplicate||!contains(span){return false}
      folded[span]=checkedFolded{tv.Type,tv.Value}
      return true
     }
    }
   }
   switch x:=n.(type){
   case *ast.BinaryExpr:
    // A merge-block temporary load is not proof of a same-block
    // evaluated short-circuit expression.
    if x.Op==token.LAND||x.Op==token.LOR{return false}
    if !recordOperator(x,IRBinary,x.Op){return false}
   case *ast.UnaryExpr:
    // Authenticate the existing scalar unary operations only. No
    // receive, address or other expression authority is introduced.
    switch x.Op{case token.ADD,token.SUB,token.XOR,token.NOT:default:return false}
    if !recordOperator(x,IRUnary,x.Op){return false}
   case *ast.Ident:
    span:=p.Span(fn.File,x)
    if idents[span]!=nil{return false}
    idents[span]=x
   case *ast.CallExpr:
    // Checked conversions or folded constants have no actual call.
    if !info.Types[x.Fun].IsType()&&info.Types[x].Value==nil{
     span:=p.Span(fn.File,x)
     if !contains(span){return false}
     expected=append(expected,span)
    }
   }
   return true
  }){return false}
  store:=block.Instrs[firstStore+position]
  stack:=[]IRValueID{store.Inputs[0]}
  seen:=map[IRValueID]bool{}
  for len(stack)!=0{
   work++;if work>maxWork{return false}
   last:=len(stack)-1;id:=stack[last];stack=stack[:last]
   if seen[id]{continue}
   seen[id]=true
   def,known:=defs[id]
   if id==0||int(id)>=len(fn.Values)||!known||def.block!=block.ID||def.index<0||def.index>=firstStore{return false}
   value:=fn.Values[id]
   op:=block.Instrs[def.index]
   if value.ID!=id||len(op.Results)!=1||op.Results[0]!=id||op.Span!=value.Span||!contains(op.Span){return false}
   dependencyInstructions[def.index]=true
   if def.index<earliest{earliest=def.index}
   if op.Op==IRLoad{
    // Actual source variable load only, not a hidden merge temporary.
    if len(op.Places)!=1||len(op.Inputs)!=0{return false}
    placeID:=op.Places[0]
    if placeID==0||int(placeID)>=len(fn.Places){return false}
    place:=fn.Places[placeID];ident:=idents[op.Span]
    object,ok:=info.Uses[ident].(*types.Var)
    if ident==nil||!ok||object==nil||place.ID!=placeID||place.Kind!=IRPlaceSymbol||
     place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=object||
     place.Type!=value.Type||place.Span!=op.Span||p.Symbols[place.Symbol].Type!=value.Type||
     place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return false}
   }
   if op.Op==IRConst{
    expected,known:=folded[op.Span]
    if !known||op.Constant==nil||expected.value==nil||expected.value.Kind()!=op.Constant.Kind()||
     !constant.Compare(op.Constant,token.EQL,expected.value)||op.Type!=value.Type||value.Type==0||int(value.Type)>=len(p.Types)||
     p.Types[value.Type].Go==nil||!types.AssignableTo(expected.typ,p.Types[value.Type].Go){return false}
    delete(folded,op.Span)
   }
   if op.Op==IRBinary||op.Op==IRUnary{
    expected,known:=operators[op.Span]
    if !known||expected.kind!=op.Op||expected.operator!=op.Token{return false}
    delete(operators,op.Span)
   }
   if op.Op==IRCall{
    if _,exists:=actualCalls[op.Span];exists{return false}
    actualCalls[op.Span]=def.index
   }
   if len(op.Inputs)>maxWork-work-len(stack){return false}
   stack=append(stack,op.Inputs...)
  }
  if len(operators)!=0||len(folded)!=0{return false}
 }
 // Every actual instruction in the evaluated RHS corridor must be
 // owned by those source operands. No preceding discarded call, local
 // write or unrelated operation may interleave with that evaluation.
 if earliest>=firstStore{return false}
 for index:=earliest;index<firstStore;index++{if !dependencyInstructions[index]{return false}}
 // All actual calls in this same return block follow checked source
 // order, including preceding discarded calls outside the corridor;
 // no order is inferred across mutually exclusive physical blocks.
 ordinal,lastSource:=0,0
 for index,op:=range block.Instrs[:firstStore]{
  if op.Op!=IRCall{continue}
  sourceOrdinal:=callOrder[op.Span]
  if sourceOrdinal==0||sourceOrdinal<=lastSource{return false}
  lastSource=sourceOrdinal
  actual,known:=actualCalls[op.Span]
  if !known{continue}
  if actual!=index||ordinal>=len(expected)||expected[ordinal]!=op.Span{return false}
  ordinal++
 }
 return ordinal==len(expected)&&len(actualCalls)==len(expected)
}

func(r *typedIRReadableNamedResultReceipt) valid(p *IRProgram,fn *IRFunction)bool{
 if r==nil||r.program!=p||r.function!=fn{return false}
 if len(r.symbols)>1&&(r.origin==nil||fn.readableGlobalOrigin!=r.origin||!r.origin.valid(p,fn)){return false}
 actual:=typedIRReadableNamedResultSourceReceiptFor(p,fn)
 if actual==nil||!slices.Equal(actual.symbols,r.symbols)||len(actual.terms)!=len(r.terms){return false}
 for id,span:=range r.terms{if actual.terms[id]!=span{return false}}
 return true
}
