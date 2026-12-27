package compiler

import (
 "go/ast"
 "go/types"
)

// A single original checked scalar result is a named storage slot, not
// an SSA return operand. This receipt only admits its already-existing
// ordinary renderer for explicit source returns, with original storage.
type typedIRReadableNamedResultReceipt struct{
 program *IRProgram
 function *IRFunction
 symbol IRSymbolID
 terms map[IRBlockID]IRSpan
}

func typedIRReadableNamedResultReceiptFor(p *IRProgram,fn *IRFunction)*typedIRReadableNamedResultReceipt{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||fn==nil||fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols)||p.Function(fn.Symbol)!=fn||
  fn.Decl==nil||fn.Decl.Name==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  fn.Decl.Type==nil||fn.Decl.Type.Results==nil||fn.Decl.Recv!=nil||fn.Receiver!=0||fn.Closure!=0||fn.InitOwner||
  fn.ManualAdapter!=0||fn.localResource!=nil||fn.RangeDeferOwner!=0||len(fn.Captures)!=0||len(fn.CapturedCells)!=0||
  fn.Entry==0||int(fn.Entry)>=len(fn.Blocks)||len(fn.Results)!=1||
  fn.File==0||int(fn.File)>=len(p.Files){return nil}
 pkg:=p.SourcePackage(fn.Package);file:=p.Files[fn.File]
 callable,ok:=p.Symbols[fn.Symbol].Object.(*types.Func)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||!ok||callable==nil||callable.Pkg()!=pkg.Type||
  pkg.Info.Defs[fn.Decl.Name]!=callable||file.Package!=fn.Package||file.AST==nil||file.Source==nil||
  p.Compiler.fs.File(fn.Decl.Pos())==nil||p.Compiler.fs.File(fn.Decl.Pos())!=p.Compiler.fs.File(file.AST.Pos()){return nil}
 sig,ok:=callable.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Results().Len()!=1{return nil}
 object:=sig.Results().At(0)
 id:=fn.Results[0]
 if id==0||int(id)>=len(p.Symbols)||object.Name()==""{return nil}
 // These are concrete function-local instance symbols, not the global
 // object-to-symbol index. Authenticate the checked object and exact
 // unique result/local slot in its actual owner instead.
 localCount:=0
 for _,local:=range fn.Locals{if local==id{localCount++}}
 for _,param:=range fn.Params{if param==id{return nil}}
 if localCount!=1{return nil}
 checked:=false
 for _,field:=range fn.Decl.Type.Results.List{
  for _,name:=range field.Names{
   if pkg.Info.Defs[name]==object{if checked{return nil};checked=true}
  }
 }
 sym:=p.Symbols[id]
 if !checked||sym.ID!=id||sym.Object!=object||sym.Kind!=IRSymbolVar||sym.Package!=fn.Package||sym.Global||sym.External||
  !typedIRReadableScalarType(p,sym.Type)||!types.Identical(p.Types[sym.Type].Go,object.Type()){return nil}
 declSpan:=p.Span(fn.File,fn.Decl)
 returns:=make(map[IRSpan]ast.Expr)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  switch a:=n.(type){
  case *ast.FuncLit,*ast.DeferStmt,*ast.GoStmt:valid=false;return false
  case *ast.ReturnStmt:
   span:=p.Span(fn.File,a)
   if len(a.Results)!=1||returns[span]!=nil{valid=false;return false}
   returns[span]=ast.Unparen(a.Results[0])
  }
  return true
 })
 if !valid||len(returns)==0{return nil}
 placeFor:=func(op IRInstr)bool{
  if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{return false}
  target:=op.Places[0]
  if target==0||int(target)>=len(fn.Places){return false}
  place:=fn.Places[target]
  return place.ID==target&&place.Kind==IRPlaceSymbol&&place.Symbol==id&&place.Type==sym.Type&&place.Span==op.Span&&
   place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
 }
 valueFor:=func(input IRValueID,span IRSpan)bool{
  return input!=0&&int(input)<len(fn.Values)&&fn.Values[input].ID==input&&fn.Values[input].Type==sym.Type&&fn.Values[input].Span==span
 }
 r:=&typedIRReadableNamedResultReceipt{program:p,function:fn,symbol:id,terms:make(map[IRBlockID]IRSpan)}
 declares,initializations:=0,0
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=fn.Blocks[bi]
  if block.ID!=IRBlockID(bi){return nil}
  for i,op:=range block.Instrs{
   if op.Op==IRDeclare&&op.Symbol==id{
    if block.ID!=fn.Entry||op.Type!=sym.Type||op.Span!=declSpan||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0{return nil}
    declares++
   }
   touchesResult:=false
   if op.Op==IRStore{for _,pID:=range op.Places{if pID!=0&&int(pID)<len(fn.Places)&&fn.Places[pID].Symbol==id{touchesResult=true}}}
   if !touchesResult{continue}
   if !placeFor(op){return nil}
   if op.Span==declSpan{
    if block.ID!=fn.Entry||i<2{return nil}
    decl,zero:=block.Instrs[i-2],block.Instrs[i-1]
    if decl.Op!=IRDeclare||decl.Symbol!=id||decl.Type!=sym.Type||decl.Span!=declSpan||
     zero.Op!=IRZero||zero.Span!=declSpan||len(zero.Results)!=1||zero.Results[0]!=op.Inputs[0]||
     !valueFor(op.Inputs[0],declSpan){return nil}
    initializations++
   }else if !block.Term.UseResultSlots||i!=len(block.Instrs)-1||op.Span!=block.Term.Span{return nil}
  }
  term:=block.Term
  if term.Kind!=IRReturn{
   if term.UseResultSlots{return nil}
   continue
  }
  expr:=returns[term.Span]
  if !term.UseResultSlots||len(term.Inputs)!=0||len(term.Targets)!=0||expr==nil||len(block.Instrs)==0{return nil}
  store:=block.Instrs[len(block.Instrs)-1]
  if store.Span!=term.Span||!placeFor(store)||
   !valueFor(store.Inputs[0],p.Span(fn.File,expr)){return nil}
  sourceType:=pkg.Info.TypeOf(expr)
  if sourceType==nil||!types.AssignableTo(sourceType,object.Type()){return nil}
  r.terms[block.ID]=term.Span
  delete(returns,term.Span)
 }
 if declares!=1||initializations!=1||len(returns)!=0||len(r.terms)==0{return nil}
 return r
}

func(r *typedIRReadableNamedResultReceipt) valid(p *IRProgram,fn *IRFunction)bool{
 if r==nil||r.program!=p||r.function!=fn{return false}
 actual:=typedIRReadableNamedResultReceiptFor(p,fn)
 if actual==nil||actual.symbol!=r.symbol||len(actual.terms)!=len(r.terms){return false}
 for id,span:=range r.terms{if actual.terms[id]!=span{return false}}
 return true
}
