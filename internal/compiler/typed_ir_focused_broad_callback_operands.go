package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Exact source identity and chronological physical producer proof for
// private multi-frame cut/stock operands. The ordinary typed lowering
// remains the expression engine; this profile only admits the checked
// source shapes it independently rejoins.
type typedIRPrivateCallbackOperands struct{
 p *IRProgram
 f *IRFunction
 info *types.Info
 block IRBlockID
 points map[IRValueID]typedIRArchiveRootCutProducer
 literal *ast.FuncLit
 closure IRClosureID
 closureSymbol IRSymbolID
}
func(q *typedIRPrivateCallbackOperands) goType(id IRTypeID)types.Type{
 if id==0||int(id)>=len(q.p.Types){return nil};return q.p.Types[id].Go
}
func(q *typedIRPrivateCallbackOperands) span(n ast.Node)IRSpan{return q.p.SpanNode(n)}
func(q *typedIRPrivateCallbackOperands) point(id IRValueID,after,before int)(typedIRArchiveRootCutProducer,bool){
 at,ok:=q.points[id]
 if !ok||id==0||int(id)>=len(q.f.Values)||q.f.Values[id].ID!=id||
  at.block!=q.block||at.index<=after||at.index>=before||len(at.op.Results)!=1||at.op.Results[0]!=id||
  at.op.Type!=q.f.Values[id].Type||q.goType(at.op.Type)==nil{return at,false}
 return at,true
}
func(q *typedIRPrivateCallbackOperands) place(id IRPlaceID,x ast.Expr,after,before,depth int)bool{
 if depth>32||x==nil||id==0||int(id)>=len(q.f.Places){return false}
 x=ast.Unparen(x);pl:=q.f.Places[id]
 if pl.ID!=id||pl.Span!=q.span(x)||q.goType(pl.Type)==nil||!types.Identical(q.goType(pl.Type),q.info.TypeOf(x)){return false}
 whole:=func(obj types.Object)bool{return obj!=nil&&pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&int(pl.Symbol)<len(q.p.Symbols)&&
  q.p.Symbols[pl.Symbol].Object==obj&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0}
 switch a:=x.(type){
 case *ast.Ident:return whole(q.info.Uses[a])
 case *ast.SelectorExpr:
  selection:=q.info.Selections[a]
  if selection==nil{return whole(q.info.Uses[a.Sel])}
  if selection.Kind()!=types.FieldVal||selection.Indirect()||len(selection.Index())!=1||pl.Kind!=IRPlaceField||pl.Symbol!=0||
   pl.Index!=0||len(pl.Field)!=1||pl.Field[0]!=selection.Index()[0]{return false}
  if pl.Parent!=0&&pl.Base==0{return q.place(pl.Parent,a.X,after,before,depth+1)}
  if pl.Parent==0&&pl.Base!=0{_,ok:=q.value(pl.Base,a.X,after,before,depth+1);return ok}
 }
 return false
}
func(q *typedIRPrivateCallbackOperands) value(id IRValueID,x ast.Expr,after,before,depth int)(int,bool){
 if depth>32||x==nil{return 0,false}
 raw:=x;x=ast.Unparen(x)
 at,ok:=q.point(id,after,before);if !ok{return 0,false}
 op:=at.op;typ:=q.goType(op.Type);value:=q.f.Values[id]
 span:=q.span(x);rawSpan:=q.span(raw)
 if (op.Span!=span&&op.Span!=rawSpan)||(value.Span!=span&&value.Span!=rawSpan){return 0,false}
 tv,ok:=q.info.Types[x];if !ok||tv.Type==nil||!types.AssignableTo(tv.Type,typ){return 0,false}
 done:=func(good bool)(int,bool){return at.index,good}
 plain:=op.Symbol==0&&op.Callee==0&&len(op.Places)==0
 if tv.Value!=nil{
  if op.Op==IRConvert&&plain&&len(op.Inputs)==1&&!types.Identical(tv.Type,typ){
   _,ok:=q.value(op.Inputs[0],x,after,at.index,depth+1);return done(ok)
  }
  return done(op.Op==IRConst&&plain&&len(op.Inputs)==0&&op.Constant!=nil&&op.Constant.Kind()==tv.Value.Kind()&&constant.Compare(op.Constant,token.EQL,tv.Value))
 }
 // An ordinary contextual numeric conversion retains the original source
 // expression span. The inner actual sampled value still joins it.
 if op.Op==IRConvert&&plain&&len(op.Inputs)==1&&!types.Identical(tv.Type,typ){
  _,ok:=q.value(op.Inputs[0],x,after,at.index,depth+1);return done(ok)
 }
 verifyInputs:=func(args []ast.Expr,inputs []IRValueID,floor int)bool{
  if len(args)!=len(inputs){return false}
  for j,arg:=range args{next,ok:=q.value(inputs[j],arg,floor,at.index,depth+1);if !ok{return false};floor=next}
  return true
 }
 switch a:=x.(type){
 case *ast.Ident,*ast.SelectorExpr:
  return done(op.Op==IRLoad&&op.Symbol==0&&op.Callee==0&&len(op.Inputs)==0&&len(op.Places)==1&&q.place(op.Places[0],x,after,at.index,depth+1))
 case *ast.SliceExpr:
  if op.Op!=IRSliceView||op.Symbol!=0||op.Callee!=0||a.Slice3{return done(false)}
  args:=[]ast.Expr{};mask:=uint8(0)
  if len(op.Places)==1{
   if _,ok:=q.info.TypeOf(a.X).Underlying().(*types.Array);!ok||!q.info.Types[a.X].Addressable()||
    !q.place(op.Places[0],a.X,after,at.index,depth+1){return done(false)}
  }else if len(op.Places)==0{args=append(args,a.X)}else{return done(false)}
  for j,bound:=range []ast.Expr{a.Low,a.High}{if bound!=nil{mask|=1<<uint(j);args=append(args,bound)}}
  return done(op.BoundMask==mask&&verifyInputs(args,op.Inputs,after))
 case *ast.BinaryExpr:
  switch a.Op{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.SHL,token.SHR:default:return done(false)}
  return done(op.Op==IRBinary&&plain&&op.Token==a.Op&&verifyInputs([]ast.Expr{a.X,a.Y},op.Inputs,after))
 case *ast.UnaryExpr:
  switch a.Op{case token.ADD,token.SUB,token.XOR:default:return done(false)}
  return done(op.Op==IRUnary&&plain&&op.Token==a.Op&&verifyInputs([]ast.Expr{a.X},op.Inputs,after))
 case *ast.CallExpr:
  if len(a.Args)!=1||a.Ellipsis.IsValid(){return done(false)}
  if q.info.Types[a.Fun].IsType(){
   return done(op.Op==IRConvert&&plain&&verifyInputs(a.Args,op.Inputs,after))
  }
  fun,ok:=ast.Unparen(a.Fun).(*ast.Ident);if !ok||op.Symbol==0||int(op.Symbol)>=len(q.p.Symbols)||op.Callee!=0||len(op.Places)!=0{return done(false)}
  want:=IROp(0);switch fun.Name{case "len":want=IRLen;case "cap":want=IRCap;default:return done(false)}
  return done(op.Op==want&&q.info.Uses[fun]==types.Universe.Lookup(fun.Name)&&q.p.Symbols[op.Symbol].Object==q.info.Uses[fun]&&verifyInputs(a.Args,op.Inputs,after))
 case *ast.FuncLit:
  return done(a==q.literal&&op.Op==IRMakeClosure&&op.Symbol==q.closureSymbol&&op.Closure==q.closure&&op.Instance==q.f.Instance&&
   op.Callee==0&&len(op.Inputs)==0&&len(op.Places)==2)
 }
 return done(false)
}
func(q *typedIRPrivateCallbackOperands) receiver(call *ast.CallExpr,row typedIRArchiveRootCallbackBroadCall,id IRValueID,method int)bool{
 at,ok:=q.point(id,-1,method)
 selector,ok2:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok||!ok2||row.selection==nil||row.selection.Indirect()||len(row.selection.Index())!=1||
  at.op.Span!=q.span(call.Fun)||q.f.Values[id].Span!=at.op.Span||at.op.Symbol!=0||at.op.Callee!=0||len(at.op.Inputs)!=0||
  len(at.op.Places)!=1||!q.place(at.op.Places[0],selector.X,-1,at.index,0){return false}
 actual:=q.goType(at.op.Type);source:=q.info.TypeOf(selector.X)
 if types.Identical(actual,source){return at.op.Op==IRLoad}
 ptr,ok:=actual.Underlying().(*types.Pointer)
 return ok&&at.op.Op==IRAddress&&types.Identical(ptr.Elem(),source)&&q.info.Types[ast.Unparen(selector.X)].Addressable()
}
func(q *typedIRPrivateCallbackOperands) arguments(call *ast.CallExpr,op IRInstr,after,before int)bool{
 if len(call.Args)!=len(op.Inputs)||call.Ellipsis.IsValid(){return false}
 for j,arg:=range call.Args{
  next,ok:=q.value(op.Inputs[j],arg,after,before,0);if !ok{return false};after=next
 }
 return true
}
