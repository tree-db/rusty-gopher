package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Only the actual ordinary lexical captured scalar, after its completed
// nonretained synchronous callback. No general escaped-slot authority.
type typedIRPlainPanicCapturedReadReceipt struct{
 formation typedIRStaticCallablePosition
}

func typedIRPlainPanicScalarCellPlace(p *IRProgram,f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
 if p==nil||f==nil||slot==0||int(slot)>=len(p.Symbols)||id==0||int(id)>=len(f.Places){return false}
 s,pl:=p.Symbols[slot],f.Places[id]
 return s.ID==slot&&s.Kind==IRSymbolVar&&!s.Global&&!s.External&&pl.ID==id&&pl.Kind==IRPlaceSymbol&&
  pl.Symbol==slot&&pl.Type==s.Type&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
}

// Exact complete physical SSA-use census. Include saved place and select
// operands as well as instruction and terminator input/callee rows.
func typedIRPlainPanicCapturedValueUses(f *IRFunction,v IRValueID)int{
 if f==nil||v==0{return -1}
 n:=0
 use:=func(x IRValueID){if x==v{n++}}
 for _,pl:=range f.Places[1:]{use(pl.Base);use(pl.Index)}
 for _,b:=range f.Blocks[1:]{
  for _,x:=range b.Term.Inputs{use(x)}
  for _,op:=range b.Instrs{
   use(op.Callee);for _,x:=range op.Inputs{use(x)}
   for _,s:=range op.SelectCases{use(s.Channel);use(s.Send)}
  }
 }
 return n
}

// Every actual access to the selected slot must be one of the checked
// instruction positions, in its actual owner or literal. Include inline
// parent paths; a derived, addressed or whole-slot use is not inferred.
func typedIRPlainPanicCapturedCellCensus(p *IRProgram,slot IRSymbolID,expected map[*IRFunction]map[typedIRStaticCallablePosition]bool)bool{
 if p==nil||slot==0||int(slot)>=len(p.Symbols){return false}
 seen:=0;want:=0
 for _,rows:=range expected{want+=len(rows)}
 for _,f:=range p.Functions{
  if f==nil||len(f.Places)==0{return false}
  for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells,f.Locals}{
   for _,s:=range group{if s==slot&&expected[f]==nil{return false}}
  }
  if f.Receiver==slot{return false}
  for _,b:=range f.Blocks[1:]{for row,op:=range b.Instrs{
   related:=op.Symbol==slot
   for _,pid:=range op.Places{
    original:=pid;visited:=map[IRPlaceID]bool{}
    for pid!=0{
     if int(pid)>=len(f.Places)||visited[pid]{return false}
     visited[pid]=true;pl:=f.Places[pid]
     if pl.Symbol==slot{
      if pid!=original||!typedIRPlainPanicScalarCellPlace(p,f,pid,slot){return false}
      related=true
     }
     pid=pl.Parent
    }
   }
   if related{
    pos:=typedIRStaticCallablePosition{b.ID,row}
    if !expected[f][pos]{return false}
    seen++
   }
  }}
 }
 return seen==want
}

func typedIRPlainPanicCapturedLoad(p *IRProgram,f *IRFunction,ix *typedIRStaticCallableIndex,pos typedIRStaticCallablePosition,slot IRSymbolID,span IRSpan)(IRValueID,bool){
 if ix==nil||pos.block==0||int(pos.block)>=len(f.Blocks)||pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){return 0,false}
 op:=f.Blocks[pos.block].Instrs[pos.index]
 if op.Op!=IRLoad||op.Span!=span||len(op.Inputs)!=0||len(op.Results)!=1||len(op.Places)!=1||op.Symbol!=0||
  !typedIRPlainPanicScalarCellPlace(p,f,op.Places[0],slot)||op.Type!=p.Symbols[slot].Type{return 0,false}
 v:=op.Results[0]
 if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type!=op.Type||f.Values[v].Span!=span||
  ix.definitions[v]!=1||ix.positions[v]!=pos||typedIRPlainPanicCapturedValueUses(f,v)!=1{return 0,false}
 return v,true
}

func typedIRPlainPanicCapturedConst(p *IRProgram,f *IRFunction,ix *typedIRStaticCallableIndex,pos typedIRStaticCallablePosition,src *Package,e ast.Expr,typ IRTypeID)(IRValueID,bool){
 if src==nil||src.Info==nil||e==nil||ix==nil||pos.block==0||int(pos.block)>=len(f.Blocks)||pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){return 0,false}
 op:=f.Blocks[pos.block].Instrs[pos.index]
 tv,ok:=src.Info.Types[ast.Unparen(e)]
 if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int||op.Op!=IRConst||op.Span!=p.SpanNode(e)||
  op.Constant==nil||op.Constant.Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,op.Constant)||
  op.Type!=typ||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=1{return 0,false}
 v:=op.Results[0]
 if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type!=typ||f.Values[v].Span!=op.Span||
  ix.definitions[v]!=1||ix.positions[v]!=pos||typedIRPlainPanicCapturedValueUses(f,v)!=1{return 0,false}
 return v,true
}

// Match the source literal's actual typed scalar update, not a sampled
// value from another closure or same-typed lexical slot. First bounded
// arithmetic update profile: ordinary plus/minus/multiply and bitwise
// compound assignments of one int capture by the actual int formal.
func typedIRPlainPanicCapturedLiteralUpdate(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction,src *Package,lit *ast.FuncLit,variable *types.Var,slot IRSymbolID,files *typedIRRecursiveMethodFileIndex)bool{
 if target==nil||lit==nil||src==nil||src.Info==nil||target.Body!=lit.Body||len(lit.Body.List)!=1||
  len(target.Captures)!=1||target.Captures[0]!=slot||len(target.CapturedCells)!=0||len(target.Params)!=1||
  len(target.Results)!=0||target.Entry==0||len(target.Blocks)!=2{return false}
 stmt,ok:=lit.Body.List[0].(*ast.AssignStmt);if !ok||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1{return false}
 lhs,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident);if !ok||src.Info.Uses[lhs]!=variable{return false}
 rhs,ok:=ast.Unparen(stmt.Rhs[0]).(*ast.Ident);if !ok{return false}
 formal:=target.Params[0];if formal==0||int(formal)>=len(p.Symbols){return false}
 actualFormal,ok:=p.Symbols[formal].Object.(*types.Var)
 if !ok||src.Info.Uses[rhs]!=actualFormal||b.locals[target.Instance][actualFormal]!=formal||
  p.Symbols[formal].Type!=p.Symbols[slot].Type{return false}
 tok:=token.ILLEGAL
 switch stmt.Tok{case token.ADD_ASSIGN:tok=token.ADD;case token.SUB_ASSIGN:tok=token.SUB;case token.MUL_ASSIGN:tok=token.MUL;case token.AND_ASSIGN:tok=token.AND;case token.OR_ASSIGN:tok=token.OR;case token.XOR_ASSIGN:tok=token.XOR;case token.AND_NOT_ASSIGN:tok=token.AND_NOT;default:return false}
 // The declaration-only static callable index intentionally refuses
 // literal frames. Rejoin the independently authenticated actual
 // literal root and use the existing checked-expression index and
 // physical producer census, as in checked method-expression owners.
 actualSource,parent,roots:=typedIRMethodSiteSourceRoots(b,target)
 graphClosure:=b.Graph.Closure(target.Closure)
 if actualSource!=src||parent==nil||parent!=b.Graph.Instance(target.Instance)||
  len(roots)!=1||roots[0]!=lit.Body||target.Body!=lit.Body||target.Closure==0||
  graphClosure==nil||graphClosure.Literal!=lit||graphClosure.Range!=nil||
  graphClosure.Instance!=target.Instance||graphClosure.Package!=src||b.closures[graphClosure.ID]!=target.Symbol||
  target.File==0||int(target.File)>=len(p.Files)||files==nil{return false}
 file:=p.Files[target.File]
 if file.ID!=target.File||file.Package!=target.Package||file.AST==nil||file.Source==nil||
  p.fileIDs[file.AST]!=target.File||b.sourceFile(src,lit.Body)!=target.File{return false}
 spans:=files.expressions(p,target.File)
 if spans==nil{return false}
 base:=newTypedIRCheckedMethodExpressionIndex(b,p,target,src,parent,spans,roots,target.File)
 ix:=newTypedIRStaticCallableIndexFromCheckedBase(b,target,base)
 if ix==nil{return false}
 block:=target.Blocks[target.Entry]
 if !ix.reachable[block.ID]||len(block.Instrs)!=4||block.Term.Kind!=IRReturn||len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0{return false}
 r,ok:=typedIRPlainPanicCapturedLoad(p,target,ix,typedIRStaticCallablePosition{block.ID,0},formal,p.SpanNode(rhs));if !ok{return false}
 l,ok:=typedIRPlainPanicCapturedLoad(p,target,ix,typedIRStaticCallablePosition{block.ID,1},slot,p.SpanNode(stmt));if !ok{return false}
 calc,store:=block.Instrs[2],block.Instrs[3]
 if calc.Op!=IRBinary||calc.Token!=tok||calc.Span!=p.SpanNode(stmt)||calc.Type!=p.Symbols[slot].Type||
  len(calc.Inputs)!=2||calc.Inputs[0]!=l||calc.Inputs[1]!=r||len(calc.Results)!=1||len(calc.Places)!=0||
  store.Op!=IRStore||store.Span!=p.SpanNode(stmt)||len(store.Inputs)!=1||store.Inputs[0]!=calc.Results[0]||
  len(store.Results)!=0||len(store.Places)!=1||!typedIRPlainPanicScalarCellPlace(p,target,store.Places[0],slot){return false}
 v:=calc.Results[0]
 return v!=0&&int(v)<len(target.Values)&&target.Values[v].ID==v&&target.Values[v].Type==calc.Type&&target.Values[v].Span==calc.Span&&
  ix.definitions[v]==1&&ix.positions[v]==(typedIRStaticCallablePosition{block.ID,2})&&typedIRPlainPanicCapturedValueUses(target,v)==1
}

// Independent source and physical inverse for the actual immutable
// callback formal. A single lexical ordinary call can execute repeatedly
// in synchronous CFG, but no store, copy, capture, retention or forwarding.
func typedIRPlainPanicSynchronousFormal(p *IRProgram,b *typedIRInstanceBindings,method *IRFunction,sig *types.Signature,files *typedIRRecursiveMethodFileIndex)bool{
 if method==nil||sig==nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0||
  len(method.Params)!=1||len(method.Results)!=0||method.Decl==nil||method.Body!=method.Decl.Body||
  method.Closure!=0||method.InitOwner||len(method.Captures)!=0||len(method.CapturedCells)!=0||
  !typedIRStaticCallableFamilyBody(b,method)||!typedIRWorkerLocalCells(b,method){return false}
 formal:=method.Params[0];if formal==0||int(formal)>=len(p.Symbols){return false}
 varObj,ok:=p.Symbols[formal].Object.(*types.Var);if !ok||b.locals[method.Instance][varObj]!=formal{return false}
 src:=p.SourcePackage(method.Package);if src==nil||src.Info==nil||method.Decl.Type==nil||
  method.Decl.Type.Params==nil||len(method.Decl.Type.Params.List)!=1||
  len(method.Decl.Type.Params.List[0].Names)!=1||
  src.Info.Defs[method.Decl.Type.Params.List[0].Names[0]]!=varObj{return false}
 actualSig:=directFamilySignature(p,method.Signature)
 if actualSig==nil||actualSig.Variadic()||actualSig.Params().Len()!=1||actualSig.Results().Len()!=0||
  !types.Identical(actualSig.Params().At(0).Type(),sig)||!types.Identical(typedIRMethodSiteType(p,p.Symbols[formal].Type),sig){return false}
 var call *ast.CallExpr
 var fun *ast.Ident
 count:=0
 ast.Inspect(method.Body,func(n ast.Node)bool{
  if x,ok:=n.(*ast.CallExpr);ok{
   if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&src.Info.Uses[id]==varObj{call=x;fun=id;count++}
  }
  return true
 })
 if count!=1||call==nil||fun==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
 count=0;valid:=true
 ast.Inspect(method.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&src.Info.Uses[id]==varObj{count++;if id!=fun{valid=false}}
  return true
 })
 if !valid||count!=1{return false}
 // First mode accepts a checked ordinary identifier sample (e.g. a
 // range value), not an arbitrary expression evaluation authority.
 arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident);if !ok{return false}
 argVar,ok:=src.Info.Uses[arg].(*types.Var)
 if !ok||argVar==varObj{return false}
 argSlot:=b.locals[method.Instance][argVar]
 if argSlot==0||int(argSlot)>=len(p.Symbols)||p.Symbols[argSlot].Object!=argVar{return false}
 ix:=newTypedIRStaticCallableIndex(b,method,files);if ix==nil{return false}
 expected:=map[typedIRStaticCallablePosition]bool{};calls:=0
 for _,block:=range method.Blocks[1:]{for row,op:=range block.Instrs{
  if op.Op==IRMakeClosure||op.Op==IRAddress||op.Op==IRDefer||op.Op==IRCallInterface{return false}
  if op.Op!=IRCall{continue}
  if op.Span!=p.SpanNode(call){return false}
  if row<2||len(op.Inputs)!=1||len(op.Results)!=0||op.Callee==0{return false}
  checked,e:=typedIRWorkerLocalIndirect(b,method,op)
  if e!=nil||checked==nil||checked.Params().Len()!=1||checked.Results().Len()!=0||
   !types.Identical(checked.Params().At(0).Type(),sig.Params().At(0).Type()){return false}
  loadAt:=typedIRStaticCallablePosition{block.ID,row-2}
  fv,ok:=typedIRPlainPanicCapturedLoad(p,method,ix,loadAt,formal,p.SpanNode(fun));if !ok||op.Callee!=fv{return false}
  av,ok:=typedIRPlainPanicCapturedLoad(p,method,ix,typedIRStaticCallablePosition{block.ID,row-1},argSlot,p.SpanNode(arg))
  if !ok||op.Inputs[0]!=av||!ix.reachable[block.ID]{return false}
  expected[loadAt]=true;calls++
 }}
 return calls==1&&typedIRPlainPanicCapturedCellCensus(p,formal,map[*IRFunction]map[typedIRStaticCallablePosition]bool{method:expected})
}

func typedIRPlainPanicCapturedRead(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,src *Package,source *ast.CallExpr,arg *ast.Ident,variable *types.Var,slot IRSymbolID,sample IRValueID,sampleAt typedIRStaticCallablePosition)*typedIRPlainPanicCapturedReadReceipt{
 if p==nil||q==nil||q.familyBindings==nil||f==nil||src==nil||src.Info==nil||f.Decl==nil||f.Body!=f.Decl.Body||
  f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=1||f.CapturedCells[0]!=slot||
  variable==nil||src.Info.Uses[arg]!=variable||source==nil||slot==0||int(slot)>=len(p.Symbols)||
  p.Symbols[slot].Object!=variable||!types.Identical(typedIRMethodSiteType(p,p.Symbols[slot].Type),types.Typ[types.Int]){return nil}
 b:=q.familyBindings
 if b.locals[f.Instance][variable]!=slot||!typedIRWorkerLocalCells(b,f){return nil}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,f,files);if ix==nil{return nil}
 if v,ok:=typedIRPlainPanicCapturedLoad(p,f,ix,sampleAt,slot,p.SpanNode(arg));!ok||v!=sample{return nil}
 // Exact source sequencing: initialized private cell, synchronous
 // direct literal operand to checked method, then the checked If.
 // This does not authorize other control flow or stored callables.
 var decl *ast.AssignStmt
 var invoke *ast.CallExpr
 var condition *ast.IfStmt
 var lit *ast.FuncLit
 var condID *ast.Ident
 var initExpr,compareExpr ast.Expr
 hits:=0
 for j,s:=range f.Body.List{
  cur,ok:=s.(*ast.IfStmt);if !ok||j<2||cur.Init!=nil||cur.Else!=nil{continue}
  found:=false;ast.Inspect(cur.Body,func(n ast.Node)bool{if n==source{found=true};return true})
  if !found{continue}
  prev,ok:=f.Body.List[j-1].(*ast.ExprStmt);if !ok{return nil}
  c,ok:=ast.Unparen(prev.X).(*ast.CallExpr);if !ok||len(c.Args)!=1||c.Ellipsis.IsValid(){return nil}
  literal,ok:=ast.Unparen(c.Args[0]).(*ast.FuncLit);if !ok{return nil}
  before,ok:=f.Body.List[j-2].(*ast.AssignStmt)
  if !ok||before.Tok!=token.DEFINE||len(before.Lhs)!=1||len(before.Rhs)!=1{return nil}
  id,ok:=ast.Unparen(before.Lhs[0]).(*ast.Ident);if !ok||src.Info.Defs[id]!=variable{return nil}
  compare,ok:=ast.Unparen(cur.Cond).(*ast.BinaryExpr)
  if !ok||compare.Op!=token.NEQ&&compare.Op!=token.EQL{return nil}
  cid,ok:=ast.Unparen(compare.X).(*ast.Ident);if !ok||src.Info.Uses[cid]!=variable{return nil}
  decl,invoke,condition,lit,condID,initExpr,compareExpr=before,c,cur,literal,cid,before.Rhs[0],compare.Y
  hits++
 }
 if hits!=1||decl==nil||lit==nil||condition==nil{return nil}
 // Every source use of the captured Var must be the checked condition,
 // actual snapshot sample, or the one literal's update LHS.
 if len(lit.Body.List)!=1{return nil}
 update,ok:=lit.Body.List[0].(*ast.AssignStmt);if !ok||len(update.Lhs)!=1{return nil}
 updateID,ok:=ast.Unparen(update.Lhs[0]).(*ast.Ident);if !ok||src.Info.Uses[updateID]!=variable{return nil}
 seen:=map[*ast.Ident]int{};valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&src.Info.Uses[id]==variable{
   if id!=arg&&id!=condID&&id!=updateID{valid=false};seen[id]++
  }
  return true
 })
 if !valid||len(seen)!=3||seen[arg]!=1||seen[condID]!=1||seen[updateID]!=1{return nil}
 // Exact physical construction, use and subsequent source-conditioned
 // sampling. The first mode completes the call in the caller entry
 // block, preventing repeated construction or branch bypass.
 actualCalls:=0
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRCall&&op.Span==p.SpanNode(invoke){actualCalls++}}}
 if actualCalls!=1{return nil}
 for _,block:=range f.Blocks[1:]{for row,op:=range block.Instrs{
  if op.Op!=IRCall||op.Span!=p.SpanNode(invoke){continue}
  if block.ID!=f.Entry||row<6||len(op.Inputs)!=1||len(op.Results)!=0||op.Callee==0{return nil}
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,op,ix)
  if e!=nil||edge==nil||edge.sourceCall!=invoke||edge.target==nil||edge.ref.Kind!=typedIRBoundMethod||
   edge.ref.DynamicInterface||edge.ref.ReceiverMode!=typedIRCopyReceiver||edge.constructorBlock!=block.ID||
   edge.constructorIndex!=row-2||edge.callBlock!=block.ID||edge.callIndex!=row{return nil}
  formation:=typedIRStaticCallablePosition{block.ID,row-1};ctor:=block.Instrs[row-1]
  if ctor.Op!=IRMakeClosure||ctor.Span!=p.SpanNode(lit)||len(ctor.Results)!=1||ctor.Results[0]!=op.Inputs[0]||
   len(ctor.Places)!=1||!typedIRPlainPanicScalarCellPlace(p,f,ctor.Places[0],slot)||
   ix.definitions[ctor.Results[0]]!=1||ix.positions[ctor.Results[0]]!=formation||
   typedIRPlainPanicCapturedValueUses(f,ctor.Results[0])!=1{return nil}
  target,sig,e:=typedIRWorkerLocalClosure(b,f,ctor)
  if e!=nil||target==nil||sig==nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0||
   !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])||
   !typedIRStaticCallableFamilyBody(b,target)||!typedIRPlainPanicCapturedLiteralUpdate(p,b,target,src,lit,variable,slot,files){return nil}
  actual:=b.Graph.Closure(ctor.Closure)
  if actual==nil||actual.Literal!=lit||actual.Parent!=0||len(actual.Captures)!=1||actual.Captures[0].Var!=variable||
   actual.Captures[0].Owner!=f.Decl||actual.Captures[0].Iteration!=typedIRCaptureOrdinary||
   !actual.Captures[0].SharedCell||b.Graph.captureFrame(f.Instance,actual.Captures[0])!=f.Decl{return nil}
  count:=0
  for _,g:=range b.Graph.closures{if g!=nil&&g.Instance==f.Instance{for _,c:=range g.Captures{if c.Var==variable{
   if g!=actual{return nil};count++
  }}}}
  if count!=1||!typedIRPlainPanicSynchronousFormal(p,b,edge.target,sig,files){return nil}
  // Initialization before receiver, literal and completed call.
  initAt:=typedIRStaticCallablePosition{block.ID,row-6}
  v,ok:=typedIRPlainPanicCapturedConst(p,f,ix,initAt,src,initExpr,p.Symbols[slot].Type);if !ok{return nil}
  dec,store:=block.Instrs[row-5],block.Instrs[row-4]
  if dec.Op!=IRDeclare||dec.Symbol!=slot||dec.Span!=p.SpanNode(decl)||len(dec.Inputs)!=0||len(dec.Results)!=0||len(dec.Places)!=0||
   store.Op!=IRStore||store.Span!=p.SpanNode(decl)||len(store.Inputs)!=1||store.Inputs[0]!=v||len(store.Results)!=0||
   len(store.Places)!=1||!typedIRPlainPanicScalarCellPlace(p,f,store.Places[0],slot){return nil}
  // Entry's only continuation is the actual comparison/branch, and
  // its selected true successor is the actual formatter sample block.
  if row+4!=len(block.Instrs)||block.Term.Kind!=IRBranch||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2||
   block.Term.Targets[0]!=sampleAt.block||block.Term.Targets[1]==sampleAt.block||sampleAt.block==block.ID{return nil}
  conditionAt:=typedIRStaticCallablePosition{block.ID,row+1}
  cv,ok:=typedIRPlainPanicCapturedLoad(p,f,ix,conditionAt,slot,p.SpanNode(condID));if !ok{return nil}
  cmpv,ok:=typedIRPlainPanicCapturedConst(p,f,ix,typedIRStaticCallablePosition{block.ID,row+2},src,compareExpr,p.Symbols[slot].Type);if !ok{return nil}
  cmp:=block.Instrs[row+3]
  srcCmp:=ast.Unparen(condition.Cond).(*ast.BinaryExpr)
  if cmp.Op!=IRBinary||cmp.Token!=srcCmp.Op||cmp.Span!=p.SpanNode(srcCmp)||len(cmp.Inputs)!=2||
   cmp.Inputs[0]!=cv||cmp.Inputs[1]!=cmpv||len(cmp.Results)!=1||cmp.Results[0]!=block.Term.Inputs[0]||
   !ix.dominates(typedIRStaticCallablePosition{block.ID,row},sampleAt)||
   !ix.dominates(conditionAt,sampleAt){return nil}
  // No edge can reenter the once-only formation block, nor bypass the
  // only predecessor of the source-selected panic block.
  for _,bb:=range f.Blocks[1:]{for _,t:=range bb.Term.Targets{
   if t==block.ID||t==sampleAt.block&&bb.ID!=block.ID{return nil}
  }}
  ownerRows:=map[typedIRStaticCallablePosition]bool{
   {block.ID,row-5}:true,{block.ID,row-4}:true,formation:true,conditionAt:true,sampleAt:true}
  literalRows:=map[typedIRStaticCallablePosition]bool{{target.Entry,1}:true,{target.Entry,3}:true}
  if !typedIRPlainPanicCapturedCellCensus(p,slot,map[*IRFunction]map[typedIRStaticCallablePosition]bool{f:ownerRows,target:literalRows}){return nil}
  return &typedIRPlainPanicCapturedReadReceipt{formation:formation}
 }}
 return nil
}
