package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
)

// The sampled error predicate must control the original checked source
// return branch, not merely exist as a verified SSA boolean. This
// bounded proof mirrors ordinary direct-if and left-associated
// short-circuit lowering, without admitting arbitrary control flow.
func typedIRPrivateBroadErrorGuardControl(p *IRProgram,f *IRFunction,info *types.Info,parents map[ast.Node]ast.Node,
 guard *ast.BinaryExpr,at typedIRArchiveRootCutProducer)bool{
 if p==nil||f==nil||info==nil||guard==nil||at.block==0||int(at.block)>=len(f.Blocks)||len(f.Blocks)>257||
  at.index<0||at.index>=len(f.Blocks[at.block].Instrs)||at.op.Op!=IRIsNil||len(at.op.Results)!=1||
  at.op.Span!=p.SpanNode(guard)||at.op.Token!=guard.Op{return false}
 points:=map[IRValueID]typedIRArchiveRootCutProducer{}
 uses:=map[IRValueID]int{}
 for _,b:=range f.Blocks[1:]{
  if b.ID==0||int(b.ID)>=len(f.Blocks){return false}
  for _,v:=range b.Term.Inputs{uses[v]++}
  for j,op:=range b.Instrs{
   for _,id:=range op.Results{if _,ok:=points[id];ok{return false};points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}
   for _,id:=range op.Inputs{uses[id]++};if op.Callee!=0{uses[op.Callee]++}
   for _,c:=range op.SelectCases{if c.Channel!=0{uses[c.Channel]++};if c.Send!=0{uses[c.Send]++}}
  }
 }
 for _,pl:=range f.Places{if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++}}
 valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
 predecessors:=func(target IRBlockID,want ...IRBlockID)bool{
  actual:=map[IRBlockID]bool{}
  for _,block:=range f.Blocks[1:]{for _,to:=range block.Term.Targets{if !valid(to){return false};if to==target{actual[block.ID]=true}}}
  if len(actual)!=len(want){return false};for _,id:=range want{if !actual[id]{return false}};return true
 }
 valueType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};t:=f.Values[id].Type
  if t==0||int(t)>=len(p.Types){return nil};return p.Types[t].Go
 }
 boolType:=func(t types.Type)bool{return types.Identical(t,types.Typ[types.Bool])||types.Identical(t,types.Typ[types.UntypedBool])}
 value:=at.op.Results[0];point,ok:=points[value]
 if !ok||point.block!=at.block||point.index!=at.index||!boolType(valueType(value)){return false}
 var current ast.Expr=guard
 // Only a direct condition or the left spine of actual &&/|| checked
 // source is supported. The independent right expressions are
 // ordinary checked boolean operands, not additional unknown CFG.
 for depth:=0;depth<32;depth++{
  parent:=parents[current]
  if paren,ok:=parent.(*ast.ParenExpr);ok{current=paren;continue}
  block:=f.Blocks[point.block];term:=block.Term
  if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=value||len(term.Targets)!=2||
   !valid(term.Targets[0])||!valid(term.Targets[1])||term.Targets[0]==term.Targets[1]{return false}
  switch source:=parent.(type){
  case *ast.BinaryExpr:
   if (source.Op!=token.LOR&&source.Op!=token.LAND)||source.X!=current||term.Span!=p.SpanNode(source)||uses[value]!=2||
    point.index+4!=len(block.Instrs){return false}
   span:=p.SpanNode(source)
   decl,zero,initial:=block.Instrs[point.index+1],block.Instrs[point.index+2],block.Instrs[point.index+3]
   if decl.Op!=IRDeclare||decl.Span!=span||decl.Symbol==0||int(decl.Symbol)>=len(p.Symbols)||
    len(decl.Inputs)!=0||len(decl.Results)!=0||len(decl.Places)!=0||decl.Callee!=0{return false}
   slot:=decl.Symbol;typ:=p.Symbols[slot].Type
   if typ==0||int(typ)>=len(p.Types)||p.Symbols[slot].ID!=slot||p.Symbols[slot].Kind!=IRSymbolVar||p.Symbols[slot].Package!=f.Package||
    p.Symbols[slot].Span!=span||p.Symbols[slot].Object!=nil||p.Symbols[slot].Global||p.Symbols[slot].External||
    decl.Type!=typ||!boolType(p.Types[typ].Go)||!types.Identical(p.Types[typ].Go,valueType(value)){return false}
   owned:=0;for _,id:=range f.Locals{if id==slot{owned++}};if owned!=1{return false}
   whole:=func(id IRPlaceID)bool{
    if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
    return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==typ&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
   }
   stored:=func(op IRInstr,id IRValueID)bool{
    return op.Op==IRStore&&op.Span==span&&op.Symbol==0&&op.Callee==0&&len(op.Results)==0&&len(op.Inputs)==1&&op.Inputs[0]==id&&
     len(op.Places)==1&&whole(op.Places[0])
   }
   if zero.Op!=IRZero||zero.Span!=span||zero.Type!=typ||zero.Symbol!=0||zero.Callee!=0||len(zero.Places)!=0||len(zero.Inputs)!=0||
    len(zero.Results)!=1||uses[zero.Results[0]]!=1||!stored(initial,zero.Results[0]){return false}
   skip,rhs:=term.Targets[0],term.Targets[1]
   if source.Op==token.LAND{rhs,skip=skip,rhs}
   if !predecessors(skip,block.ID)||!predecessors(rhs,block.ID){return false}
   left,right:=f.Blocks[skip],f.Blocks[rhs]
   if len(left.Instrs)!=1||!stored(left.Instrs[0],value)||len(right.Instrs)<2{return false}
   rightStoreIndex:=len(right.Instrs)-1;rightStore:=right.Instrs[rightStoreIndex]
   if len(rightStore.Inputs)!=1||!stored(rightStore,rightStore.Inputs[0])||uses[rightStore.Inputs[0]]!=1||
    rightStore.Places[0]!=left.Instrs[0].Places[0]{return false}
   q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:rhs,points:points}
   if !typedIRPrivateBroadGuardBoolOperand(q,rightStore.Inputs[0],source.Y,rightStoreIndex){return false}
   joinOf:=func(b IRBlock)(IRBlockID,bool){
    t:=b.Term
    if t.Kind!=IRJump||t.Span!=span||len(t.Inputs)!=0||len(t.Targets)!=1||!valid(t.Targets[0]){return 0,false};return t.Targets[0],true
   }
   join,a:=joinOf(left);other,b:=joinOf(right)
   if !a||!b||join!=other||join==block.ID||join==skip||join==rhs||!predecessors(join,skip,rhs)||len(f.Blocks[join].Instrs)==0{return false}
   load:=f.Blocks[join].Instrs[0]
   if load.Op!=IRLoad||load.Span!=span||load.Symbol!=0||load.Callee!=0||len(load.Inputs)!=0||len(load.Results)!=1||
    len(load.Places)!=1||load.Places[0]!=rightStore.Places[0]||!whole(load.Places[0])||
    !types.Identical(valueType(load.Results[0]),p.Types[typ].Go){return false}
   // This synthetic short-circuit result slot must have exactly the
   // ordinary init, skip/right stores and joined load, no intervening
   // or alternate direct/projected operations.
   for _,pl:=range f.Places[1:]{if pl.Symbol==slot&&!whole(pl.ID)||pl.Parent!=0&&whole(pl.Parent){return false}}
   for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
    own:=op.Symbol==slot;for _,id:=range op.Places{if whole(id){own=true}}
    if !own{continue}
    if bb.ID==block.ID&&(j==point.index+1||j==point.index+3)||bb.ID==skip&&j==0||bb.ID==rhs&&j==rightStoreIndex||bb.ID==join&&j==0{continue}
    return false
   }}
   current=source;value=load.Results[0];point=points[value]
   if point.block!=join||point.index!=0{return false}
  case *ast.IfStmt:
   if source.Cond!=current||source.Else!=nil||source.Body==nil||len(source.Body.List)!=1||
    term.Span!=p.SpanNode(source)||uses[value]!=1||point.index+1!=len(block.Instrs){return false}
   ret,ok:=source.Body.List[0].(*ast.ReturnStmt);if !ok{return false}
   yes,no:=term.Targets[0],term.Targets[1]
   if !predecessors(yes,block.ID)||!predecessors(no,block.ID){return false}
   y,n:=f.Blocks[yes],f.Blocks[no]
   if y.Term.Kind!=IRReturn||y.Term.Span!=p.SpanNode(ret)||y.Term.UseResultSlots||len(y.Term.Targets)!=0||
    len(y.Term.Inputs)!=len(ret.Results)||len(n.Instrs)!=0||n.Term.Kind!=IRJump||n.Term.Span!=p.SpanNode(source)||
    len(n.Term.Inputs)!=0||len(n.Term.Targets)!=1||!valid(n.Term.Targets[0])||n.Term.Targets[0]==yes||n.Term.Targets[0]==no||n.Term.Targets[0]==block.ID{return false}
   // A true early return leaves exactly the original false
   // continuation into the next lexical statement in this block. No
   // arbitrary distinct successor or nested arm of that statement.
   enclosing,ok:=parents[source].(*ast.BlockStmt);if !ok{return false}
   nextIndex:=-1;for j,stmt:=range enclosing.List{if stmt==source{if nextIndex>=0{return false};nextIndex=j+1}}
   if nextIndex<0||nextIndex>=len(enclosing.List){return false}
   next:=enclosing.List[nextIndex];continuation:=n.Term.Targets[0]
   if !predecessors(continuation,no){return false}
   first:=f.Blocks[continuation].Term.Span
   if len(f.Blocks[continuation].Instrs)>0{first=f.Blocks[continuation].Instrs[0].Span}
   contained:=func(node ast.Node)bool{
    if node==nil{return false};sp:=p.SpanNode(node)
    return first.File==sp.File&&first.Start>=sp.Start&&first.End<=sp.End&&first.End>first.Start
   }
   switch next:=next.(type){
   case *ast.IfStmt:
    if !contained(next.Cond)&&(next.Init==nil||!contained(next.Init)){return false}
   case *ast.AssignStmt,*ast.ReturnStmt:
    if !contained(next){return false}
   default:return false
   }
   q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:yes,points:points};floor:=-1
   for j,expr:=range ret.Results{
    id:=y.Term.Inputs[j]
    if nilID,ok:=ast.Unparen(expr).(*ast.Ident);ok&&info.Uses[nilID]==types.Universe.Lookup("nil"){
     sample,ok:=q.point(id,floor,len(y.Instrs));if !ok||sample.op.Op!=IRZero||sample.op.Span!=p.SpanNode(nilID)||
      sample.op.Symbol!=0||sample.op.Callee!=0||len(sample.op.Inputs)!=0||len(sample.op.Places)!=0{return false}
     t:=valueType(id);if t==nil{return false}
     switch types.Unalias(t).Underlying().(type){case *types.Slice,*types.Pointer,*types.Interface,*types.Map,*types.Signature,*types.Chan:default:return false}
     floor=sample.index;continue
    }
    next,ok:=q.value(id,expr,floor,len(y.Instrs),0);if !ok{return false};floor=next
   }
   return true
  default:return false
  }
 }
 return false
}

func typedIRPrivateBroadGuardBoolOperand(q *typedIRPrivateCallbackOperands,id IRValueID,expr ast.Expr,before int)bool{
 if q==nil||expr==nil{return false}
 expr=ast.Unparen(expr)
 at,ok:=q.point(id,-1,before);if !ok||at.op.Span!=q.span(expr)||q.f.Values[id].Span!=q.span(expr){return false}
 op:=at.op;typ:=q.goType(op.Type)
 plain:=op.Symbol==0&&op.Callee==0&&len(op.Places)==0
 if !types.Identical(typ,types.Typ[types.Bool])&&!types.Identical(typ,types.Typ[types.UntypedBool]){return false}
 switch x:=expr.(type){
 case *ast.UnaryExpr:
  if !plain||x.Op!=token.NOT||op.Op!=IRUnary||op.Token!=x.Op||len(op.Inputs)!=1{return false}
  _,ok:=q.value(op.Inputs[0],x.X,-1,at.index,0);return ok
 case *ast.BinaryExpr:
  switch x.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
  if !plain||op.Op!=IRBinary||op.Token!=x.Op||len(op.Inputs)!=2{return false}
  left,ok:=q.value(op.Inputs[0],x.X,-1,at.index,0);if !ok{return false}
  _,ok=q.value(op.Inputs[1],x.Y,left,at.index,0);return ok
 }
 _,ok=q.value(id,expr,-1,before,0);return ok
}
