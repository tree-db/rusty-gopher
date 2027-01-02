package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// This proof uses only the existing ordinary impossible-growth append
// route. The actual fresh descriptor has len=0 and cap=min(len(a),len(b)).
// At the checked loop header, both monotone counters dominate the number
// of previous appends. The true edge therefore has at least one spare
// element. It does not infer a capacity class or permit growth.
type typedIRMinMergeProof struct {
 d *typedIRMapRangeNoGrowth
 source *types.Info
 slots map[*types.Var]IRSymbolID
 tracked map[IRSymbolID]*types.Var
 writes map[typedIRStaticCallablePosition]bool
 blocks map[IRBlockID]bool
 reads map[IRSpan]*types.Var
 usedReads map[IRSpan]bool
 samples map[IRValueID]bool
}
func (m *typedIRMinMergeProof) use(e ast.Expr)*types.Var {
 if e==nil{return nil}
 id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil}
 return typedIRNoGrowthObject(m.source,id)
}
func (m *typedIRMinMergeProof) builtin(e ast.Expr,name string,n int)*ast.CallExpr{
 if e==nil{return nil}
 c,ok:=ast.Unparen(e).(*ast.CallExpr)
 if !ok||len(c.Args)!=n||!typedIRNoGrowthBuiltin(m.source,c,name){return nil};return c
}
func (m *typedIRMinMergeProof) def(e ast.Expr)*types.Var {
 id,ok:=e.(*ast.Ident);if !ok{return nil};v,_:=m.source.Defs[id].(*types.Var);return v
}
func (m *typedIRMinMergeProof) rowResult(op IRInstr,n ast.Node,typ types.Type) (IRValueID,bool) {
 if len(op.Results)!=1||!m.d.result(op.Results[0],typ,m.d.p.SpanNode(n))||op.Type!=m.d.f.Values[op.Results[0]].Type{return 0,false}
 return op.Results[0],true
}
func (m *typedIRMinMergeProof) exactConst(op IRInstr,n ast.Node,v int64)(IRValueID,bool){
 id,ok:=m.rowResult(op,n,types.Typ[types.Int]);if !ok||op.Constant==nil||op.Constant.Kind()!=constant.Int{return 0,false}
 c,ok:=constant.Int64Val(op.Constant)
 return id,ok&&c==v&&reflect.DeepEqual(op,IRInstr{Op:IRConst,Type:op.Type,Span:m.d.p.SpanNode(n),Results:op.Results,Constant:op.Constant})
}
func (m *typedIRMinMergeProof) load(op IRInstr,n ast.Expr,v *types.Var)(IRValueID,bool){
 // Source span is the identifier; independently rejoin lexical object.
 if v==nil||m.use(n)!=v{return 0,false}
 span:=m.d.p.SpanNode(n)
 if m.reads[span]!=v||m.usedReads[span]{return 0,false}
 id,ok:=m.d.load(op,n,m.slots[v],v.Type())
 if ok{m.usedReads[span]=true;m.samples[id]=true}
 return id,ok
}
func (m *typedIRMinMergeProof) length(rows []IRInstr,c *ast.CallExpr,v *types.Var)(IRValueID,bool){
 if len(rows)!=2||c==nil{return 0,false}
 x,ok:=m.load(rows[0],c.Args[0],v);if !ok{return 0,false}
 op:=rows[1];id,ok:=m.rowResult(op,c,types.Typ[types.Int])
 return id,ok&&typedIRNoGrowthIRBuiltin(m.d.p,op,"len")&&reflect.DeepEqual(op,IRInstr{Op:IRLen,Symbol:op.Symbol,Type:op.Type,Span:m.d.p.SpanNode(c),Inputs:[]IRValueID{x},Results:op.Results})
}
func (m *typedIRMinMergeProof) binary(op IRInstr,n ast.Node,tok token.Token,x,y IRValueID,typ types.Type)(IRValueID,bool){
 id,ok:=m.rowResult(op,n,typ)
 return id,ok&&reflect.DeepEqual(op,IRInstr{Op:IRBinary,Type:op.Type,Span:m.d.p.SpanNode(n),Inputs:[]IRValueID{x,y},Results:op.Results,Token:tok})
}
func (m *typedIRMinMergeProof) store(block IRBlockID,index int,n,place ast.Node,v *types.Var,value IRValueID)bool{
 op:=m.d.f.Blocks[block].Instrs[index]
 if !m.d.store(op,n,place,m.slots[v],value){return false}
 m.writes[typedIRStaticCallablePosition{block,index}]=true
 return true
}
func (m *typedIRMinMergeProof) increment(block IRBlockID,index int,inc *ast.IncDecStmt,v *types.Var)bool{
 rows:=m.d.f.Blocks[block].Instrs
 if inc==nil||inc.Tok!=token.INC||m.use(inc.X)!=v||index+4>len(rows){return false}
 load:=rows[index];id,ok:=m.rowResult(load,inc,types.Typ[types.Int])
 if !ok||len(load.Places)!=1{return false}
 pid:=load.Places[0];span:=m.d.p.SpanNode(inc.X)
 if m.reads[span]!=v||m.usedReads[span]||!m.d.place(pid,m.slots[v],span)||
 !reflect.DeepEqual(load,IRInstr{Op:IRLoad,Type:load.Type,Span:m.d.p.SpanNode(inc),Results:load.Results,Places:[]IRPlaceID{pid}}){return false}
 m.usedReads[span]=true;m.samples[id]=true
 one,ok:=m.exactConst(rows[index+1],inc,1);if !ok{return false}
 sum,ok:=m.binary(rows[index+2],inc,token.ADD,id,one,types.Typ[types.Int]);if !ok{return false}
 if !reflect.DeepEqual(rows[index+3],IRInstr{Op:IRStore,Span:m.d.p.SpanNode(inc),Inputs:[]IRValueID{sum},Places:[]IRPlaceID{pid}}){return false}
 m.writes[typedIRStaticCallablePosition{block,index+3}]=true
 return true
}
func (m *typedIRMinMergeProof) indexLoad(rows []IRInstr,n *ast.IndexExpr,a,k *types.Var,elem types.Type)(IRValueID,bool){
 if n==nil||len(rows)!=3{return 0,false}
 base,ok:=m.load(rows[0],n.X,a);if !ok{return 0,false}
 index,ok:=m.load(rows[1],n.Index,k);if !ok{return 0,false}
 op:=rows[2];value,ok:=m.rowResult(op,n,elem)
 if !ok||len(op.Places)!=1{return 0,false}
 pid:=op.Places[0];if pid==0||int(pid)>=len(m.d.f.Places)||m.d.places[pid]{return 0,false}
 span:=m.d.p.SpanNode(n)
 if !reflect.DeepEqual(m.d.f.Places[pid],IRPlace{ID:pid,Kind:IRPlaceIndex,Base:base,Index:index,Type:op.Type,Span:span})||
 !reflect.DeepEqual(op,IRInstr{Op:IRLoad,Type:op.Type,Span:span,Results:op.Results,Places:[]IRPlaceID{pid}}){return 0,false}
 m.d.places[pid]=true
 return value,true
}

// Validate only a straight-line predicate region. Its actual decision
// may be arbitrary: all three successor paths maintain the invariant.
// Checked indexed element samples may be passed by value to an ordinary
// direct call. No header/slot address, capture, store or escape is legal.
func (m *typedIRMinMergeProof) predicateRows(block IRBlockID,a,b,i,j *types.Var,indexes map[IRSpan]*ast.IndexExpr,sourceBounds []ast.Node,cond ast.Expr)bool{
 f,p:=m.d.f,m.d.p
 rows:=f.Blocks[block].Instrs
 for k:=0;k<len(rows);{
  op:=rows[k]
  contained:=false
  for _,n:=range sourceBounds{span:=p.SpanNode(n);if op.Span.File==span.File&&op.Span.Start>=span.Start&&op.Span.End<=span.End{contained=true}}
  if !contained{return false}
  if k+2<len(rows){
   if x:=indexes[rows[k+2].Span];x!=nil{
    obj,idx:=m.use(x.X),m.use(x.Index)
    if obj==a&&idx==i||obj==b&&idx==j{
     if _,ok:=m.indexLoad(rows[k:k+3],x,obj,idx,m.source.TypeOf(x));!ok{return false}
     k+=3;continue
    }
   }
  }
  // The only remaining direct effects are checked predicate local
  // computation, and optional by-value call over the element samples.
  // A nonzero graph instance is legitimate only for the separate
  // exact direct external receipt below; never a generic plain-op waiver.
  plain:=op;if op.Op==IRCall{plain.Instance=0}
  if !typedIRNoGrowthPlainOp(plain){return false}
  switch op.Op{
  case IRCall:
   // Only a directly checked, non-variadic function using exactly
   // the indexed element values proved above. This binds the call
   // to the actual source and physical arguments, but confers no
   // authority on the separately owned function implementation.
   var call *ast.CallExpr
   found:=0
   for _,n:=range sourceBounds{ast.Inspect(n,func(n ast.Node)bool{
    c,ok:=n.(*ast.CallExpr);if ok&&p.SpanNode(c)==op.Span{call=c;found++};return true
   })}
   if found!=1||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=len(op.Inputs)||len(op.Places)!=0||
    op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||len(op.Results)!=1{return false}
   var fn *types.Func
   switch callee:=ast.Unparen(call.Fun).(type){
   case *ast.Ident:fn,_=m.source.Uses[callee].(*types.Func)
   case *ast.SelectorExpr:
    if m.source.Selections[callee]!=nil{return false}
    ident,ok:=ast.Unparen(callee.X).(*ast.Ident);if !ok{return false}
    imported,ok:=m.source.Uses[ident].(*types.PkgName);if !ok{return false}
    fn,_=m.source.Uses[callee.Sel].(*types.Func)
    if fn==nil||fn.Pkg()!=imported.Imported(){return false}
   }
   if fn==nil||p.Symbols[op.Symbol].Object!=fn{return false}
   site,err:=typedIRCheckedDirectDependencyFunctionCall(m.d.b,f,block,k,fn)
   if err!=nil||site==nil||site.program!=p||site.bindings!=m.d.b||site.caller!=f||site.source!=m.d.src||site.expression!=call||
    site.origin!=fn||site.instance==nil||site.instance.ID!=op.Instance||site.symbol!=op.Symbol||site.block!=block||site.index!=k||
    !reflect.DeepEqual(site.instruction,op){return false}
   sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=len(op.Inputs)||sig.Results().Len()!=1||site.signature==nil||!types.Identical(site.signature,sig){return false}
   for h,arg:=range call.Args{
    x,ok:=ast.Unparen(arg).(*ast.IndexExpr)
    if !ok||indexes[p.SpanNode(x)]!=x||!m.d.values[op.Inputs[h]]{return false}
    row,ok:=typedIRNoGrowthProducer(f,op.Inputs[h])
    if !ok||row.block!=block||row.index>=k||row.op.Op!=IRLoad||row.op.Span!=p.SpanNode(x)||
     !types.Identical(typedIRNoGrowthValueType(p,f,op.Inputs[h]),sig.Params().At(h).Type()){return false}
   }
   if !types.Identical(typedIRNoGrowthValueType(p,f,op.Results[0]),sig.Results().At(0).Type()){return false}
  case IRConst,IRBinary,IRUnary,IRDeclare,IRLoad,IRStore:
  default:return false
  }
  if m.tracked[op.Symbol]!=nil{return false}
  for _,pid:=range op.Places{
   if pid==0||int(pid)>=len(f.Places)||m.tracked[f.Places[pid].Symbol]!=nil||
    f.Places[pid].Kind!=IRPlaceSymbol||f.Places[pid].Parent!=0{return false}
  }
  k++
 }
 if len(rows)==0||len(f.Blocks[block].Term.Inputs)!=1{return false}
 op:=rows[len(rows)-1]
 if len(op.Results)!=1||op.Results[0]!=f.Blocks[block].Term.Inputs[0]||op.Span!=p.SpanNode(cond){return false}
 typ:=typedIRNoGrowthValueType(p,f,op.Results[0]);return typ!=nil&&types.Identical(types.Default(typ),types.Typ[types.Bool])
}

func(e irRustEmitter) checkedOrdinaryMinBoundMergeAppend(op IRInstr)*typedIRCheckedNoGrowthAppendProof{
 p,f:=e.p,e.fn
 if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.Entry==0||len(p.TestRoots)!=0||
 p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
 e.sharedPointers!=nil||e.interfaces==nil||e.interfaces.familyBindings==nil||
 f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Decl==nil||f.Body!=f.Decl.Body||
 op.Op!=IRAppend||!typedIRNoGrowthPlainOp(op)||!typedIRNoGrowthIRBuiltin(p,op,"append")||
 len(op.Inputs)!=2||len(op.Results)!=1||len(op.Places)!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||
 verifyTypedIRFunction(p,f)!=nil{return nil}
 b:=e.interfaces.familyBindings
 if b.Program!=p||b.Graph==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return nil}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.External||inst.Origin==nil||inst.Decl!=f.Decl||inst.Package==nil||inst.Package!=p.SourcePackage(f.Package)||
 inst.Package.Type==nil||inst.Package.Info==nil{return nil}
 src:=inst.Package
 if e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex!=4||len(f.Blocks[e.block].Instrs)!=14||
 !reflect.DeepEqual(f.Blocks[e.block].Instrs[4],op){return nil}
 d:=&typedIRMapRangeNoGrowth{p:p,f:f,b:b,src:src,places:map[IRPlaceID]bool{},values:map[IRValueID]bool{}}
 m:=&typedIRMinMergeProof{d:d,source:src.Info,slots:map[*types.Var]IRSymbolID{},tracked:map[IRSymbolID]*types.Var{},writes:map[typedIRStaticCallablePosition]bool{},
 blocks:map[IRBlockID]bool{},reads:map[IRSpan]*types.Var{},usedReads:map[IRSpan]bool{},samples:map[IRValueID]bool{}}
 parents:=parentNodes(f.Body)
 var appendCall *ast.CallExpr
 appendCount:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  c,ok:=n.(*ast.CallExpr);if ok&&p.SpanNode(c)==op.Span&&m.builtin(c,"append",2)==c{appendCount++;appendCall=c}
  return true
 })
 if appendCall==nil||appendCount!=1{return nil}
 dst:=m.use(appendCall.Args[0])
 element,ok:=ast.Unparen(appendCall.Args[1]).(*ast.IndexExpr);if dst==nil||!ok{return nil}
 assign,ok:=parents[appendCall].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||m.use(assign.Lhs[0])!=dst{return nil}
 match,ok:=parents[assign].(*ast.BlockStmt);if !ok||len(match.List)!=3||match.List[0]!=assign{return nil}
 incA,ok:=match.List[1].(*ast.IncDecStmt);incB,yes:=match.List[2].(*ast.IncDecStmt);if !ok||!yes{return nil}
 choice,ok:=parents[match].(*ast.IfStmt);if !ok||choice.Init!=nil||choice.Body!=match{return nil}
 otherwise,ok:=choice.Else.(*ast.IfStmt);if !ok||otherwise.Init!=nil||len(otherwise.Body.List)!=1{return nil}
 last,ok:=otherwise.Else.(*ast.BlockStmt);if !ok||len(last.List)!=1{return nil}
 otherIncA,ok:=otherwise.Body.List[0].(*ast.IncDecStmt);otherIncB,yes:=last.List[0].(*ast.IncDecStmt);if !ok||!yes{return nil}
 body,ok:=parents[choice].(*ast.BlockStmt);if !ok||len(body.List)<1||len(body.List)>2||body.List[len(body.List)-1]!=choice{return nil}
 // Optional preceding straight-line predicate temporary, never a
 // mutation of one of the reservations' five lexical slots.
 var predicateNodes []ast.Node
 if len(body.List)==2{
  pre,ok:=body.List[0].(*ast.AssignStmt)
  if !ok||pre.Tok!=token.DEFINE||len(pre.Lhs)!=1||len(pre.Rhs)!=1||m.def(pre.Lhs[0])==nil{return nil}
  predicateNodes=append(predicateNodes,pre)
 }
 predicateNodes=append(predicateNodes,choice.Cond)
 loop,ok:=parents[body].(*ast.ForStmt);if !ok||loop.Init!=nil||loop.Post!=nil||loop.Body!=body{return nil}
 region,ok:=parents[loop].(*ast.BlockStmt);if !ok{return nil}
 pos:=-1
 for k,n:=range region.List{if n==loop{if pos!=-1{return nil};pos=k}}
 if pos<2{return nil}
 init,ok:=region.List[pos-2].(*ast.AssignStmt);counters,yes:=region.List[pos-1].(*ast.AssignStmt)
 if !ok||!yes||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||m.def(init.Lhs[0])!=dst||
 counters.Tok!=token.DEFINE||len(counters.Lhs)!=2||len(counters.Rhs)!=2{return nil}
 makeCall:=m.builtin(init.Rhs[0],"make",3)
 if makeCall==nil||!src.Info.Types[makeCall.Args[0]].IsType()||!types.Identical(src.Info.TypeOf(makeCall.Args[0]),dst.Type()){return nil}
 minCall:=m.builtin(makeCall.Args[2],"min",2);if minCall==nil{return nil}
 lenA,lenB:=m.builtin(minCall.Args[0],"len",1),m.builtin(minCall.Args[1],"len",1);if lenA==nil||lenB==nil{return nil}
 a,c:=m.use(lenA.Args[0]),m.use(lenB.Args[0]);i,j:=m.def(counters.Lhs[0]),m.def(counters.Lhs[1])
 for _,v:=range []*types.Var{dst,a,c,i,j}{
  sid:=d.slot(v)
  if v==nil||sid==0||m.slots[v]!=0||m.tracked[sid]!=nil||!types.Identical(d.actual(v.Type()),v.Type()){return nil}
  m.slots[v]=sid;m.tracked[sid]=v
 }
 for _,s:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){if m.tracked[s]!=nil{return nil}}
 if !types.Identical(i.Type(),types.Typ[types.Int])||!types.Identical(j.Type(),types.Typ[types.Int])||
 !types.Identical(a.Type(),dst.Type())||!types.Identical(c.Type(),dst.Type()){return nil}
 slice,ok:=types.Unalias(dst.Type()).Underlying().(*types.Slice);if !ok{return nil}
 if m.use(element.X)!=a||m.use(element.Index)!=i||m.use(incA.X)!=i||m.use(incB.X)!=j||m.use(otherIncA.X)!=i||m.use(otherIncB.X)!=j{return nil}
 for _,n:=range []*ast.IncDecStmt{incA,incB,otherIncA,otherIncB}{if n.Tok!=token.INC{return nil}}
 and,ok:=ast.Unparen(loop.Cond).(*ast.BinaryExpr);if !ok||and.Op!=token.LAND{return nil}
 lcond,ok:=ast.Unparen(and.X).(*ast.BinaryExpr);rcond,yes:=ast.Unparen(and.Y).(*ast.BinaryExpr)
 if !ok||!yes||lcond.Op!=token.LSS||rcond.Op!=token.LSS||m.use(lcond.X)!=i||m.use(rcond.X)!=j{return nil}
 guardA,guardB:=m.builtin(lcond.Y,"len",1),m.builtin(rcond.Y,"len",1)
 if guardA==nil||guardB==nil||m.use(guardA.Args[0])!=a||m.use(guardB.Args[0])!=c{return nil}
 for _,x:=range []ast.Expr{makeCall.Args[1],counters.Rhs[0],counters.Rhs[1]}{if z,ok:=typedIRNoGrowthLiteral(src.Info,x);!ok||z!=0{return nil}}
 // Complete lexical uses in the proof region. Predicate accesses only
 // exact paired index samples; none can expose the private header.
 allowed:=map[*ast.Ident]bool{}
 add:=func(x ast.Expr,v *types.Var,read bool)bool{
  id,ok:=ast.Unparen(x).(*ast.Ident);if !ok||m.use(id)!=v||allowed[id]{return false}
  allowed[id]=true
  if read{span:=p.SpanNode(id);if span.File==0||m.reads[span]!=nil{return false};m.reads[span]=v}
  return true
 }
 for _,x:=range []struct{x ast.Expr;v *types.Var;read bool}{
  {lenA.Args[0],a,true},{lenB.Args[0],c,true},{lcond.X,i,true},{rcond.X,j,true},
  {guardA.Args[0],a,true},{guardB.Args[0],c,true},{assign.Lhs[0],dst,false},{appendCall.Args[0],dst,true},
  {element.X,a,true},{element.Index,i,true},{incA.X,i,true},{incB.X,j,true},{otherIncA.X,i,true},{otherIncB.X,j,true},
 }{if !add(x.x,x.v,x.read){return nil}}
 predIndexes:=map[IRSpan]*ast.IndexExpr{}
 good:=true
 for _,n:=range append(append([]ast.Node(nil),predicateNodes...),otherwise.Cond){
  ast.Inspect(n,func(n ast.Node)bool{
   if !good{return false}
   switch x:=n.(type){
   case *ast.FuncLit:good=false;return false
   case *ast.IndexExpr:
    av,iv:=m.use(x.X),m.use(x.Index)
    if av==a&&iv==i||av==c&&iv==j{
     span:=p.SpanNode(x)
     good=predIndexes[span]==nil&&add(x.X,av,true)&&add(x.Index,iv,true)
     predIndexes[span]=x
    }
   }
   return good
  })
 }
 if !good{return nil}
 // Insist on exact actual lexical bindings, also detect missing Uses.
 // Outside this region a new iteration may reset a/c; no address of a
 // tracked slot is allowed anywhere in the owning lexical frame.
 ast.Inspect(f.Body,func(n ast.Node)bool{
  id,ok:=n.(*ast.Ident);if !ok||!good{return good}
  var v *types.Var
  for obj:=range m.slots{if id.Name==obj.Name(){
   scope:=src.Type.Scope().Innermost(id.Pos());if scope==nil{continue}
   _,object:=scope.LookupParent(id.Name,id.Pos());if object==obj{v=obj;break}
  }}
  actual,_:=src.Info.Uses[id].(*types.Var)
  if m.slots[actual]!=0&&actual!=v{good=false;return false}
  if v==nil||src.Info.Defs[id]==v{return true}
  if actual!=v{good=false;return false}
  if unary,ok:=parents[id].(*ast.UnaryExpr);ok&&unary.Op==token.AND{good=false;return false}
  if id.Pos()>=init.Pos()&&id.End()<=loop.End()&&!allowed[id]{good=false;return false}
  return true
 })
 if !good{return nil}
 // Discover the exact graph from actual branch targets, independent of
 // block allocation order. Every internal predecessor is enumerated.
 block:=func(id IRBlockID)*IRBlock{if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil};return &f.Blocks[id]}
 mark:=func(id IRBlockID)bool{if block(id)==nil||m.blocks[id]{return false};m.blocks[id]=true;return true}
 jump:=func(id IRBlockID,n ast.Node)(IRBlockID,bool){bb:=block(id);if bb==nil{return 0,false};t:=bb.Term
  if t.Kind!=IRJump||t.UseResultSlots||len(t.Inputs)!=0||len(t.Targets)!=1||t.Span!=p.SpanNode(n)||block(t.Targets[0])==nil{return 0,false};return t.Targets[0],true}
 branch:=func(id IRBlockID,n ast.Node)(IRBlockID,IRBlockID,bool){bb:=block(id);if bb==nil{return 0,0,false};t:=bb.Term
  if t.Kind!=IRBranch||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=2||t.Span!=p.SpanNode(n)||t.Targets[0]==t.Targets[1]||block(t.Targets[0])==nil||block(t.Targets[1])==nil{return 0,0,false};return t.Targets[0],t.Targets[1],true}
 app:=e.block
 join,ok:=jump(app,choice);if !ok||!mark(app)||!mark(join)||len(block(join).Instrs)!=0{return nil}
 back,ok:=jump(join,loop);if !ok||!mark(back)||len(block(back).Instrs)!=0{return nil}
 head,ok:=jump(back,loop);if !ok||!mark(head)||len(block(head).Instrs)!=7{return nil}
 rhs,skip,ok:=branch(head,and);if !ok||!mark(rhs)||!mark(skip)||len(block(rhs).Instrs)!=5||len(block(skip).Instrs)!=1{return nil}
 condJoin,ok:=jump(rhs,and);otherJoin,yes:=jump(skip,and);if !ok||!yes||otherJoin!=condJoin||!mark(condJoin)||len(block(condJoin).Instrs)!=1{return nil}
 bodyID,exit,ok:=branch(condJoin,loop);if !ok||!mark(bodyID)||m.blocks[exit]{return nil}
 first,elseID,ok:=branch(bodyID,choice);if !ok||first!=app||!mark(elseID){return nil}
 leftInc,rightInc,ok:=branch(elseID,otherwise);if !ok||!mark(leftInc)||!mark(rightInc)||len(block(leftInc).Instrs)!=4||len(block(rightInc).Instrs)!=4{return nil}
 endElse,ok:=jump(leftInc,otherwise);endElse2,yes:=jump(rightInc,otherwise);if !ok||!yes||endElse2!=endElse||!mark(endElse)||len(block(endElse).Instrs)!=0{return nil}
 if end,ok:=jump(endElse,choice);!ok||end!=join||m.blocks[exit]{return nil}
 incoming:=map[IRBlockID][]IRBlockID{}
 for _,bb:=range f.Blocks[1:]{for _,target:=range bb.Term.Targets{incoming[target]=append(incoming[target],bb.ID)}}
 var entry IRBlockID
 if len(incoming[head])!=2{return nil}
 for _,id:=range incoming[head]{if id!=back{entry=id}}
 if !mark(entry)||entry==exit||len(block(entry).Instrs)<15{return nil}
 if target,ok:=jump(entry,loop);!ok||target!=head{return nil}
 expected:=map[IRBlockID][]IRBlockID{head:{entry,back},rhs:{head},skip:{head},condJoin:{rhs,skip},bodyID:{condJoin},app:{bodyID},elseID:{bodyID},leftInc:{elseID},rightInc:{elseID},endElse:{leftInc,rightInc},join:{app,endElse},back:{join}}
 for id,want:=range expected{actual:=incoming[id];if len(actual)!=len(want){return nil};for _,w:=range want{n:=0;for _,a:=range actual{if a==w{n++}};if n!=1{return nil}}}
 if f.Entry!=entry&&m.blocks[f.Entry]{return nil}
 // Actual reservation and zero counters are contiguous at the
 // preheader suffix. Earlier effects cannot bypass this initialization.
 initRows:=block(entry).Instrs;start:=len(initRows)-15;rows:=initRows[start:]
 zero,ok:=m.exactConst(rows[0],makeCall.Args[1],0);if !ok{return nil}
 alen,ok:=m.length(rows[1:3],lenA,a);if !ok{return nil}
 blen,ok:=m.length(rows[3:5],lenB,c);if !ok{return nil}
 mi:=rows[5];minimum,ok:=m.rowResult(mi,minCall,types.Typ[types.Int])
 if !ok||!typedIRNoGrowthIRBuiltin(p,mi,"min")||!reflect.DeepEqual(mi,IRInstr{Op:IRCall,Symbol:mi.Symbol,Type:mi.Type,Span:p.SpanNode(minCall),Inputs:[]IRValueID{alen,blen},Results:mi.Results}){return nil}
 makeOp:=rows[6];made,ok:=m.rowResult(makeOp,makeCall,dst.Type())
 if !ok||!typedIRNoGrowthIRBuiltin(p,makeOp,"make")||!reflect.DeepEqual(makeOp,IRInstr{Op:IRMake,Symbol:makeOp.Symbol,Type:makeOp.Type,Span:p.SpanNode(makeCall),Inputs:[]IRValueID{zero,minimum},Results:makeOp.Results})||
 !d.declaration(rows[7],init,m.slots[dst])||!m.store(entry,start+8,init,init.Lhs[0],dst,made){return nil}
 iz,ok:=m.exactConst(rows[9],counters.Rhs[0],0);if !ok{return nil}
 jz,ok:=m.exactConst(rows[10],counters.Rhs[1],0);if !ok{return nil}
 if !d.declaration(rows[11],counters,m.slots[i])||!d.declaration(rows[12],counters,m.slots[j])||
 !m.store(entry,start+13,counters,counters.Lhs[0],i,iz)||!m.store(entry,start+14,counters,counters.Lhs[1],j,jz){return nil}
 // Real short-circuit AND: two checked comparisons and one actual
 // synthetic boolean slot. False goes straight to the conjunction
 // join; true alone evaluates the second bound.
 boolType:=func(v IRValueID)types.Type{t:=typedIRNoGrowthValueType(p,f,v);if t==nil||!types.Identical(types.Default(t),types.Typ[types.Bool]){return nil};return t}
 leftRows,rightRows:=block(head).Instrs,block(rhs).Instrs
 compare:=func(rows []IRInstr,cond *ast.BinaryExpr,lc *ast.CallExpr,v,x *types.Var)(IRValueID,bool){
  iv,ok:=m.load(rows[0],cond.X,v);if !ok{return 0,false}
  ln,ok:=m.length(rows[1:3],lc,x);if !ok||len(rows[3].Results)!=1{return 0,false}
  typ:=boolType(rows[3].Results[0]);checked:=d.actual(src.Info.TypeOf(cond));if typ==nil||checked==nil||!types.Identical(typ,checked){return 0,false}
  return m.binary(rows[3],cond,token.LSS,iv,ln,typ)
 }
 lb,ok:=compare(leftRows,lcond,guardA,i,a);if !ok||block(head).Term.Inputs[0]!=lb{return nil}
 rb,ok:=compare(rightRows,rcond,guardB,j,c);if !ok{return nil}
 checkedAnd:=d.actual(src.Info.TypeOf(and))
 if checkedAnd==nil||!types.Identical(types.Default(checkedAnd),types.Typ[types.Bool])||
 !types.Identical(typedIRNoGrowthValueType(p,f,lb),checkedAnd)||!types.Identical(typedIRNoGrowthValueType(p,f,rb),checkedAnd){return nil}
 decl:=leftRows[4];temp:=decl.Symbol
 if temp==0||int(temp)>=len(p.Symbols)||p.Symbols[temp].Object!=nil||p.Symbols[temp].Global||p.Symbols[temp].External||
 p.Symbols[temp].Kind!=IRSymbolVar||p.Symbols[temp].Type==0||int(p.Symbols[temp].Type)>=len(p.Types)||
 !types.Identical(p.Types[p.Symbols[temp].Type].Go,checkedAnd)||!d.declaration(decl,and,temp){return nil}
 span:=p.SpanNode(and);z:=leftRows[5];zv,ok:=m.rowResult(z,and,checkedAnd)
 if !ok||!reflect.DeepEqual(z,IRInstr{Op:IRZero,Type:z.Type,Span:span,Results:z.Results}){return nil}
 tempPlaces:=map[IRPlaceID]bool{}
 tempPlace:=func(pid IRPlaceID)bool{if pid==0||int(pid)>=len(f.Places){return false};pl:=f.Places[pid]
 if !reflect.DeepEqual(pl,IRPlace{ID:pid,Kind:IRPlaceSymbol,Symbol:temp,Type:p.Symbols[temp].Type,Span:span}){return false};tempPlaces[pid]=true;return true}
 tempStore:=func(row IRInstr,v IRValueID)bool{return len(row.Places)==1&&tempPlace(row.Places[0])&&reflect.DeepEqual(row,IRInstr{Op:IRStore,Span:span,Inputs:[]IRValueID{v},Places:row.Places})}
 if !tempStore(leftRows[6],zv)||!tempStore(rightRows[4],rb)||!tempStore(block(skip).Instrs[0],lb){return nil}
 final:=block(condJoin).Instrs[0];finished,ok:=m.rowResult(final,and,checkedAnd)
 if !ok||len(final.Places)!=1||!tempPlace(final.Places[0])||!reflect.DeepEqual(final,IRInstr{Op:IRLoad,Type:final.Type,Span:span,Results:final.Results,Places:final.Places})||block(condJoin).Term.Inputs[0]!=finished{return nil}
 if !m.predicateRows(bodyID,a,c,i,j,predIndexes,predicateNodes,choice.Cond)||
 !m.predicateRows(elseID,a,c,i,j,predIndexes,[]ast.Node{otherwise.Cond},otherwise.Cond){return nil}
 ar:=block(app).Instrs
 dstValue,ok:=m.load(ar[0],appendCall.Args[0],dst);if !ok{return nil}
 ev,ok:=m.indexLoad(ar[1:4],element,a,i,slice.Elem());if !ok{return nil}
 appended,ok:=m.rowResult(op,appendCall,dst.Type())
 if !ok||!reflect.DeepEqual(op,IRInstr{Op:IRAppend,Symbol:op.Symbol,Type:op.Type,Span:p.SpanNode(appendCall),Inputs:[]IRValueID{dstValue,ev},Results:op.Results})||
 !m.store(app,5,assign,assign.Lhs[0],dst,appended)||!m.increment(app,6,incA,i)||!m.increment(app,10,incB,j)||
 !m.increment(leftInc,0,otherIncA,i)||!m.increment(rightInc,0,otherIncB,j){return nil}
 if len(m.usedReads)!=len(m.reads){return nil}
 // All physical occurrences of the five slots across the frame:
 // no address/projection even outside the loop, and only the proved
 // loads and stores inside the reservation/progress region. All
 // sensitive load samples have exactly one consumer. No hidden
 // alternate use of the synthetic conjunction slot is allowed.
 sensitiveUses:=map[IRValueID]int{}
 count:=func(v IRValueID){if m.samples[v]{sensitiveUses[v]++}}
 for _,pl:=range f.Places[1:]{
  if pl.Parent!=0&&(int(pl.Parent)>=len(f.Places)||m.tracked[f.Places[pl.Parent].Symbol]!=nil||f.Places[pl.Parent].Symbol==temp){return nil}
  count(pl.Base);count(pl.Index)
  if pl.Symbol==temp&&!tempPlaces[pl.ID]{return nil}
  if m.tracked[pl.Symbol]!=nil&&pl.Kind!=IRPlaceSymbol{return nil}
 }
 for _,bb:=range f.Blocks[1:]{
  for k,row:=range bb.Instrs{
   inRegion:=m.blocks[bb.ID]&&(bb.ID!=entry||k>=start)
   here:=typedIRStaticCallablePosition{bb.ID,k}
   for _,pid:=range row.Places{
    if pid==0||int(pid)>=len(f.Places){return nil}
    pl:=f.Places[pid]
    if pl.Symbol==temp{
     if !(bb.ID==head&&k==6||bb.ID==rhs&&k==4||bb.ID==skip&&k==0||bb.ID==condJoin&&k==0){return nil}
    }
    if m.tracked[pl.Symbol]!=nil{
     if row.Op!=IRLoad&&row.Op!=IRStore{return nil}
     if inRegion&&(!d.places[pid]||row.Op==IRStore&&!m.writes[here]||row.Op==IRLoad&&(len(row.Results)!=1||!m.samples[row.Results[0]])){return nil}
    }
   }
   if row.Symbol==temp&&(bb.ID!=head||k!=4){return nil}
   if inRegion&&m.tracked[row.Symbol]!=nil&&!(bb.ID==entry&&(k==start+7||k==start+11||k==start+12)){return nil}
   for _,v:=range row.Inputs{count(v)};count(row.Callee)
   for _,sel:=range row.SelectCases{count(sel.Channel);count(sel.Send)}
  }
  for _,v:=range bb.Term.Inputs{count(v)}
 }
 for v:=range m.samples{if sensitiveUses[v]!=1{return nil}}
 return &typedIRCheckedNoGrowthAppendProof{Status:"checked_actual_min_bound_merge_no_growth_no_allocator_authority",Frame:f.Instance,GuardBlock:head,AppendBlock:app,AppendInstruction:e.instructionIndex,SliceSlot:m.slots[dst],Added:1}
}

