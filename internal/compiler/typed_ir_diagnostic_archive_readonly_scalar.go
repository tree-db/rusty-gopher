package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)

// This is an explicit private, nonemitting source/physical profile. It
// recognizes scalar statement and expression roles from checked objects,
// not application declarations. Mutable foreign storage is never owned:
// the separate shared imported-read proof authenticates each use.
type typedIRArchiveReadOnlyScalarSource struct {
 signature *types.Signature
 locals map[*types.Var]*ast.AssignStmt
 statements []ast.Stmt
}
type typedIRArchiveReadOnlyScalarReceipt struct {
 ScalarReads []typedIRRootCutImportedScalarReceipt `json:"scalar_global_reads"`
 LocalSymbols []IRSymbolID `json:"local_symbols"`
 GuardBlocks []IRBlockID `json:"guard_blocks"`
 ReturnBlocks []IRBlockID `json:"return_blocks"`
 CheckedExpressionValues int `json:"checked_expression_values"`
}
func typedIRArchiveReadOnlyScalarSignature(sig *types.Signature)bool{
 if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
  sig.Params().Len()==0||sig.Params().Len()>8||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
  !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return false}
 for i:=0;i<sig.Params().Len();i++{v:=sig.Params().At(i);if v.Name()==""||v.Name()=="_"||!typedIRRootCutImportedScalar(v.Type()){return false}}
 return true
}
func typedIRArchiveScalarComparison(t token.Token)bool{
 switch t{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:return true};return false
}
func typedIRArchiveScalarExpressionType(t types.Type)bool{
 if typedIRRootCutImportedScalar(t){return true}
 return types.Identical(t,types.Typ[types.UntypedInt])||types.Identical(t,types.Typ[types.UntypedBool])
}
func typedIRArchiveCheckReadOnlyScalarSource(plan *typedIRArchiveFocusRootObservationPlan,sig *types.Signature)(*typedIRArchiveReadOnlyScalarSource,error){
 fail:=func(reason string)(*typedIRArchiveReadOnlyScalarSource,error){return nil,fmt.Errorf("unproved private receiverless scalar source: %s",reason)}
 if plan==nil||plan.root==nil||plan.root.decl==nil||plan.root.decl.Body==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
  !typedIRArchiveReadOnlyScalarSignature(sig)||plan.formal!=nil||len(plan.targets)!=0||len(plan.scalarReads)==0||len(plan.scalarReads)>32||
  len(plan.root.decl.Body.List)==0||len(plan.root.decl.Body.List)>32{return fail("bounded zero-cut checked scalar profile")}
 info:=plan.root.owner.Info;env:=map[*types.Var]bool{};for i:=0;i<sig.Params().Len();i++{env[sig.Params().At(i)]=true}
 out:=&typedIRArchiveReadOnlyScalarSource{signature:sig,locals:map[*types.Var]*ast.AssignStmt{},statements:plan.root.decl.Body.List}
 seen:=map[*ast.SelectorExpr]bool{}
 var value func(ast.Expr,int,bool)bool
 value=func(x ast.Expr,depth int,allowComparison bool)bool{
  if x==nil||depth>32{return false};x=ast.Unparen(x);tv,ok:=info.Types[x]
  if !ok||!typedIRArchiveScalarExpressionType(tv.Type){return false}
  // Only Go's already checked constants can fold, not inferred
  // string patterns, calls, or mutable values. Global identifiers
  // and source call census were independently authenticated above.
  if tv.Value!=nil{return true}
  switch q:=x.(type){
  case *ast.Ident:
   obj,ok:=info.Uses[q].(*types.Var);return ok&&env[obj]
  case *ast.SelectorExpr:
   read:=plan.scalarReads[q];if read.expr!=q||seen[q]{return false};seen[q]=true;return true
  case *ast.UnaryExpr:
   if q.Op!=token.ADD&&q.Op!=token.SUB&&q.Op!=token.XOR{return false}
   return value(q.X,depth+1,false)
  case *ast.BinaryExpr:
   if typedIRArchiveScalarComparison(q.Op){
    if !allowComparison{return false}
    return value(q.X,depth+1,false)&&value(q.Y,depth+1,false)
   }
   switch q.Op{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR:default:return false}
   return value(q.X,depth+1,false)&&value(q.Y,depth+1,false)
  case *ast.CallExpr:
   return len(q.Args)==1&&!q.Ellipsis.IsValid()&&info.Types[q.Fun].IsType()&&
    typedIRRootCutImportedScalar(info.TypeOf(q.Fun))&&value(q.Args[0],depth+1,false)
  default:return false
  }
 }
 ret:=func(s ast.Stmt)bool{
  r,ok:=s.(*ast.ReturnStmt);return ok&&len(r.Results)==1&&
   types.AssignableTo(info.TypeOf(r.Results[0]),types.Typ[types.Bool])&&value(r.Results[0],0,true)
 }
 for i,stmt:=range out.statements{
  if i==len(out.statements)-1{if !ret(stmt){return fail("exact explicit terminal scalar result")};continue}
  switch q:=stmt.(type){
  case *ast.AssignStmt:
   if q.Tok!=token.DEFINE||len(q.Lhs)!=1||len(q.Rhs)!=1||!value(q.Rhs[0],0,false){return fail("checked single immutable scalar definition")}
   id,ok:=q.Lhs[0].(*ast.Ident);if !ok||id.Name=="_"{return fail("checked local variable definition")}
   obj,ok:=info.Defs[id].(*types.Var)
   if !ok||env[obj]||obj.Pkg()!=plan.root.owner.Type||obj.Parent()==obj.Pkg().Scope()||!typedIRRootCutImportedScalar(obj.Type())||
    !types.AssignableTo(info.TypeOf(q.Rhs[0]),obj.Type()){return fail("canonical fresh scalar local")}
   env[obj]=true;out.locals[obj]=q
  case *ast.IfStmt:
   if q.Init!=nil||q.Else!=nil||q.Body==nil||len(q.Body.List)!=1||
    !types.AssignableTo(info.TypeOf(q.Cond),types.Typ[types.Bool])||!value(q.Cond,0,true)||!ret(q.Body.List[0]){return fail("checked scalar early-return guard")}
  default:return fail("unsupported read-only scalar source statement")
  }
 }
 if len(seen)!=len(plan.scalarReads){return fail("complete exact mutable scalar source reads")}
 return out,nil
}

func typedIRArchiveVerifiedReadOnlyScalarIR(p *IRProgram,f *IRFunction,source *typedIRArchiveReadOnlyScalarSource,
 info *types.Info,points map[IRValueID]typedIRArchiveRootCutProducer,allowed map[IRPlaceID]bool,reads []typedIRRootCutImportedScalarReceipt)(*typedIRArchiveReadOnlyScalarReceipt,error){
 fail:=func(reason string)(*typedIRArchiveReadOnlyScalarReceipt,error){return nil,fmt.Errorf("unproved private receiverless scalar physical IR: %s",reason)}
 if p==nil||f==nil||source==nil||info==nil||!typedIRArchiveReadOnlyScalarSignature(source.signature)||f.Receiver!=0||f.Closure!=0||f.InitOwner||f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil||
  f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,source.signature)||len(f.Params)!=source.signature.Params().Len()||len(f.Results)!=1||len(f.Locals)!=len(source.locals)||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||len(reads)==0||len(allowed)!=len(reads){return fail("bounded exact private scalar frame")}
 owned:=map[IRSymbolID]bool{};slots:=map[*types.Var]IRSymbolID{}
 claim:=func(id IRSymbolID,obj *types.Var)bool{
  if obj==nil||id==0||int(id)>=len(p.Symbols)||owned[id]||slots[obj]!=0{return false}
  s:=p.Symbols[id];if s.ID!=id||s.Package!=f.Package||s.Kind!=IRSymbolVar||s.Global||s.External||s.Object!=obj||
   s.Type==0||int(s.Type)>=len(p.Types)||!types.Identical(p.Types[s.Type].Go,obj.Type()){return false}
  owned[id]=true;slots[obj]=id;return true
 }
 for i,id:=range f.Params{if !claim(id,source.signature.Params().At(i)){return fail("exact canonical scalar formal cell")}}
 result:=f.Results[0];if result==0||int(result)>=len(p.Symbols){return fail("missing unnamed result signature slot")};resultRow:=p.Symbols[result]
 if resultRow.ID!=result||resultRow.Package!=f.Package||owned[result]||resultRow.Object!=source.signature.Results().At(0)||resultRow.Kind!=IRSymbolVar||resultRow.Global||resultRow.External||resultRow.Type==0||int(resultRow.Type)>=len(p.Types)||!types.Identical(p.Types[resultRow.Type].Go,types.Typ[types.Bool]){return fail("different unnamed boolean result signature slot")}
 out:=&typedIRArchiveReadOnlyScalarReceipt{ScalarReads:reads,LocalSymbols:[]IRSymbolID{},GuardBlocks:[]IRBlockID{},ReturnBlocks:[]IRBlockID{}}
 for _,id:=range f.Locals{
  if id==0||int(id)>=len(p.Symbols){return fail("missing exact lexical scalar local")}
  obj,ok:=p.Symbols[id].Object.(*types.Var);if !ok||source.locals[obj]==nil||!claim(id,obj){return fail("exact canonical immutable scalar local cell")}
  out.LocalSymbols=append(out.LocalSymbols,id)
 }
 if owned[result]{return fail("unnamed result is not writable local storage")}
 for _,pl:=range f.Places[1:]{
  if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail("only exact whole scalar places")}
  if allowed[pl.ID]{continue}
  if !owned[pl.Symbol]||pl.Type!=p.Symbols[pl.Symbol].Type{return fail("unproved or duplicate scalar source cell")}
 }
 type coord struct{block IRBlockID;index int}
 used:=map[coord]bool{};reached:=map[IRBlockID]bool{};usePlace:=map[IRPlaceID]bool{}
 plain:=func(op IRInstr)bool{return op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==0&&op.DeclaringReceiver==0&&op.Index==0&&
  op.BoundMask==0&&!op.Spread&&!op.Ellipsis&&len(op.FieldPath)==0&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault}
 // After an exact checked source expression/ordered-operand rejoin,
 // consume every actual producer recursively. No hidden operation can
 // survive the inverse physical census.
 var consume func(IRValueID,IRBlockID)bool
 consume=func(id IRValueID,block IRBlockID)bool{
  at,ok:=points[id];key:=coord{at.block,at.index};if !ok||at.block!=block||used[key]||id==0||int(id)>=len(f.Values){return false}
  op:=at.op;if !plain(op)||op.Symbol!=0||len(op.Results)!=1||op.Results[0]!=id||op.Type!=f.Values[id].Type{return false}
  switch op.Op{case IRConst:if len(op.Places)!=0||len(op.Inputs)!=0||op.Token!=token.ILLEGAL||op.Constant==nil{return false}
   case IRUnary,IRBinary:if len(op.Places)!=0||op.Constant!=nil||op.Token==token.ILLEGAL{return false}
   case IRConvert:if len(op.Places)!=0||op.Constant!=nil||op.Token!=token.ILLEGAL||len(op.Inputs)!=1{return false}
   case IRLoad:if len(op.Places)!=1||len(op.Inputs)!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false};usePlace[op.Places[0]]=true
   default:return false}
  used[key]=true;out.CheckedExpressionValues++
  for _,x:=range op.Inputs{if !consume(x,block){return false}}
  return true
 }
 expression:=func(id IRValueID,x ast.Expr,block IRBlockID,after,before int)(int,bool){
  q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:block,points:points}
  n:=ast.Unparen(x);at,ok:=q.point(id,after,before);if !ok{return 0,false}
  if cmp,ok:=n.(*ast.BinaryExpr);ok&&typedIRArchiveScalarComparison(cmp.Op)&&info.Types[cmp].Value==nil{
   op:=at.op;actual:=q.goType(op.Type);want:=info.TypeOf(cmp)
   if op.Op!=IRBinary||op.Token!=cmp.Op||op.Symbol!=0||op.Callee!=0||len(op.Inputs)!=2||len(op.Places)!=0||
    op.Span!=p.SpanNode(cmp)||f.Values[id].Span!=op.Span||
    !types.AssignableTo(want,actual)||(!types.Identical(actual,types.Typ[types.Bool])&&!types.Identical(actual,types.Typ[types.UntypedBool])){return 0,false}
   left,ok:=q.value(op.Inputs[0],cmp.X,after,at.index,0);if !ok{return 0,false}
   if _,ok=q.value(op.Inputs[1],cmp.Y,left,at.index,0);!ok{return 0,false}
  }else if _,ok:=q.value(id,x,after,before,0);!ok{return 0,false}
  if !consume(id,block){return 0,false};return at.index,true
 }
 visit:=func(block IRBlockID)bool{
  if block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||reached[block]{return false}
  reached[block]=true;return true
 }
 doReturn:=func(block IRBlockID,r *ast.ReturnStmt,after int)bool{
  if block==0||int(block)>=len(f.Blocks)||r==nil{return false};b:=f.Blocks[block];term:=b.Term
  if term.Kind!=IRReturn||term.Span!=p.SpanNode(r)||term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=0{return false}
  if _,ok:=expression(term.Inputs[0],r.Results[0],block,after,len(b.Instrs));!ok{return false}
  out.ReturnBlocks=append(out.ReturnBlocks,block);return true
 }
 block:=f.Entry;if !visit(block){return fail("exact scalar entry")};floor:=-1
 for i,stmt:=range source.statements{
  b:=f.Blocks[block]
  switch x:=stmt.(type){
  case *ast.AssignStmt:
   id:=x.Lhs[0].(*ast.Ident);obj,_:=info.Defs[id].(*types.Var);symbol:=slots[obj];decl,store:=-1,-1
   for j,op:=range b.Instrs{
    if op.Span!=p.SpanNode(x){continue}
    if op.Op==IRDeclare&&op.Symbol==symbol{if decl>=0{return fail("duplicate scalar definition")};decl=j}
    if op.Op==IRStore&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==symbol{if store>=0{return fail("duplicate scalar store")};store=j}
   }
   if decl<=floor||store!=decl+1{return fail("exact immutable scalar definition order")}
   d,w:=b.Instrs[decl],b.Instrs[store]
   if !plain(d)||!plain(w)||d.Type!=p.Symbols[symbol].Type||d.Token!=token.ILLEGAL||d.Constant!=nil||len(d.Inputs)!=0||len(d.Places)!=0||len(d.Results)!=0||
    w.Symbol!=0||w.Type!=0||w.Token!=token.ILLEGAL||w.Constant!=nil||len(w.Inputs)!=1||len(w.Results)!=0||len(w.Places)!=1||w.Inputs[0]==0||int(w.Inputs[0])>=len(f.Values)||f.Values[w.Inputs[0]].Type!=p.Symbols[symbol].Type{return fail("exact immutable scalar declaration/store")}
   place:=f.Places[w.Places[0]]
   if place.Kind!=IRPlaceSymbol||place.Symbol!=symbol||place.Span!=p.SpanNode(id)||place.Type!=p.Symbols[symbol].Type{return fail("exact original scalar destination")}
   if _,ok:=expression(w.Inputs[0],x.Rhs[0],block,floor,decl);!ok{return fail("exact original scalar definition producer")}
   used[coord{block,decl}]=true;used[coord{block,store}]=true;usePlace[place.ID]=true;floor=store
  case *ast.IfStmt:
   term:=b.Term
   if term.Kind!=IRBranch||term.Span!=p.SpanNode(x)||len(term.Inputs)!=1||len(term.Targets)!=2||term.UseResultSlots||term.Targets[0]==term.Targets[1]{return fail("exact checked guard branch")}
   if _,ok:=expression(term.Inputs[0],x.Cond,block,floor,len(b.Instrs));!ok{return fail("exact original scalar guard producer")}
   yes,no:=term.Targets[0],term.Targets[1]
   if !visit(yes)||!visit(no)||!doReturn(yes,x.Body.List[0].(*ast.ReturnStmt),-1){return fail("exact true guarded result")}
   n:=f.Blocks[no];if len(n.Instrs)!=0||n.Term.Kind!=IRJump||n.Term.Span!=p.SpanNode(x)||len(n.Term.Inputs)!=0||len(n.Term.Targets)!=1||n.Term.UseResultSlots{return fail("exact false continuation")}
   out.GuardBlocks=append(out.GuardBlocks,block);block=n.Term.Targets[0];if !visit(block){return fail("unique checked continuation ownership")};floor=-1
  case *ast.ReturnStmt:
   if i!=len(source.statements)-1||!doReturn(block,x,floor){return fail("exact final scalar return")}
  default:return fail("different physical scalar source statement")
  }
 }
 if len(reached)!=len(f.Blocks)-1||len(usePlace)!=len(f.Places)-1||len(points)!=out.CheckedExpressionValues{return fail("complete scalar block/place/value census")}
 n:=0;for _,b:=range f.Blocks[1:]{for i:=range b.Instrs{n++;if !used[coord{b.ID,i}]{return fail("unexpected physical scalar operation")}}}
 if n!=len(used){return fail("complete unique scalar physical operation census")}
 return out,nil
}
