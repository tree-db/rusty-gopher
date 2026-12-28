package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
)

// One checked direct self-return site; this receipt changes only stack
// representation in an otherwise already admitted ordinary function.
type typedIRSelfRecursionPlan struct {
 block IRBlockID
 index int
 inputs []IRValueID
 post bool
 add IRInstr
}

func typedIRSelfRecursionInteger(t types.Type) bool {
 b,ok:=t.(*types.Basic)
 return ok&&b.Info()&types.IsInteger!=0&&b.Info()&types.IsUntyped==0
}
func typedIRSelfRecursionType(t types.Type) bool {
 if t==nil{return false}
 if typedIRSelfRecursionInteger(t){return true}
 _,ok:=t.Underlying().(*types.Pointer)
 return ok
}

// The complete emitted direct-helper graph must be stack-unobservable.
// This deliberately excludes other recursive SCCs, providers, arbitrary
// callable values, frame addresses, workers, and defer/recover. It does
// not authorize any new operation or storage representation.
func typedIRSelfRecursionClosed(p *IRProgram,root *IRFunction) bool {
 if len(p.Functions)>4096{return false}
 visiting:=map[*IRFunction]bool{};done:=map[*IRFunction]bool{};budget:=65536
 var walk func(*IRFunction,int)bool
 walk=func(f *IRFunction,depth int)bool{
  if f==nil||depth>64||visiting[f]||f.Decl==nil||f.Body!=f.Decl.Body||f.Closure!=0||f.Receiver!=0||
   f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return false}
  if done[f]{return true};visiting[f]=true
  for _,b:=range f.Blocks[1:]{
   for _,i:=range b.Instrs{
    budget--;if budget<0{return false}
    switch i.Op{
    case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRNew,IRIsNil:
    case IRCall:
     if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Spread||i.Ellipsis{return false}
     sym:=p.Symbols[i.Symbol]
     if builtin,ok:=sym.Object.(*types.Builtin);ok{
      if builtin!=types.Universe.Lookup(builtin.Name())||(builtin.Name()!="print"&&builtin.Name()!="println"){return false}
      continue
     }
     next:=p.Function(i.Symbol)
     if next==nil||sym.External||next.Instance==0||i.Instance!=next.Instance{return false}
     if next==root&&f==root{continue}
     if !walk(next,depth+1){return false}
    default:return false
    }
    if i.Callee!=0||len(i.SelectCases)!=0||i.SelectDefault{return false}
   }
  }
  delete(visiting,f);done[f]=true;return true
 }
 return walk(root,0)
}

func prepareTypedIRSelfRecursion(p *IRProgram,bindings *typedIRInstanceBindings,f *IRFunction)*typedIRSelfRecursionPlan {
 if p==nil||bindings==nil||bindings.Program!=p||bindings.Graph==nil||f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
  f.Instance==0||bindings.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||
  f.Decl.Recv!=nil||f.Receiver!=0||f.Decl.Type.TypeParams!=nil||len(f.Params)<1||len(f.Params)>8||len(f.Results)!=1||
  len(f.Blocks)>1024||len(f.Values)>8192||len(f.Places)>8192{return nil}
 owner:=p.SourcePackage(f.Package);if owner==nil||owner.Info==nil||owner.Type==nil{return nil}
 obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
 if !ok||obj.Pkg()!=owner.Type||obj.Parent()!=owner.Type.Scope()||owner.Info.Defs[f.Decl.Name]!=obj{return nil}
 sig,ok:=obj.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=len(f.Params)||sig.Results().Len()!=1||
  sig.Results().At(0).Name()!=""||!typedIRSelfRecursionType(sig.Results().At(0).Type()){return nil}
 for n,id:=range f.Params{
  if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=sig.Params().At(n)||bindings.locals[f.Instance][sig.Params().At(n)]!=id||
   !typedIRSelfRecursionType(sig.Params().At(n).Type()){return nil}
 }
 resultID:=f.Results[0];if resultID==0||int(resultID)>=len(p.Symbols){return nil}
 resultType:=p.Symbols[resultID].Type
 if resultType==0||int(resultType)>=len(p.Types)||!types.Identical(p.Types[resultType].Go,sig.Results().At(0).Type()){return nil}
 // One use of the actual checked self object, and one lexical return
 // whose only result is that exact immediate call or call + literal.
 var selfID *ast.Ident;var selfCall *ast.CallExpr;var ret *ast.ReturnStmt;var add *ast.BinaryExpr
 uses,calls,returns,nodes:=0,0,0,0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{return true};nodes++;if nodes>16384{return false}
  switch x:=n.(type){
  case *ast.Ident:if owner.Info.Uses[x]==obj{uses++;selfID=x}
  case *ast.CallExpr:
   if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&owner.Info.Uses[id]==obj{calls++;selfCall=x}
  case *ast.ReturnStmt:
   if len(x.Results)!=1{return true}
   switch v:=ast.Unparen(x.Results[0]).(type){
   case *ast.CallExpr:
    if id,ok:=ast.Unparen(v.Fun).(*ast.Ident);ok&&owner.Info.Uses[id]==obj{returns++;ret=x;add=nil}
   case *ast.BinaryExpr:
    if c,ok:=ast.Unparen(v.X).(*ast.CallExpr);ok{
     if id,ok:=ast.Unparen(c.Fun).(*ast.Ident);ok&&owner.Info.Uses[id]==obj{returns++;ret=x;add=v}
    }
   }
  }
  return true
 })
 if nodes>16384||uses!=1||calls!=1||returns!=1||selfID==nil||selfCall==nil||ret==nil||
  ast.Unparen(selfCall.Fun)!=selfID||selfCall.Ellipsis.IsValid()||len(selfCall.Args)!=len(f.Params){return nil}
 ref,ok:=bindings.Graph.Resolve(f.Instance,selfCall.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=f.Instance||ref.Origin!=obj{return nil}
 if add!=nil {
  literal,ok:=ast.Unparen(add.Y).(*ast.BasicLit)
  if !ok||literal.Kind!=token.INT||add.Op!=token.ADD||!typedIRSelfRecursionInteger(sig.Results().At(0).Type())||
   ast.Unparen(add.X)!=selfCall{return nil}
 }else if ast.Unparen(ret.Results[0])!=selfCall{return nil}

 type point struct{block IRBlockID;index int;i IRInstr}
 producers:=map[IRValueID]point{};consumers:=map[IRValueID]int{};var site point;count:=0
 for _,b:=range f.Blocks[1:]{
  for j,i:=range b.Instrs{
   if i.Symbol==f.Symbol||i.Instance==f.Instance{
    if i.Op!=IRCall||i.Symbol!=f.Symbol||i.Instance!=f.Instance{return nil}
    count++;site=point{b.ID,j,i}
   }
   for _,v:=range i.Results{if v==0||int(v)>=len(f.Values){return nil};if _,found:=producers[v];found{return nil};producers[v]=point{b.ID,j,i}}
   for _,v:=range i.Inputs{consumers[v]++};if i.Callee!=0{consumers[i.Callee]++}
  }
  for _,v:=range b.Term.Inputs{consumers[v]++}
 }
 for _,pl:=range f.Places[1:]{if pl.Base!=0{consumers[pl.Base]++};if pl.Index!=0{consumers[pl.Index]++}}
 if count!=1||site.block==0||int(site.block)>=len(f.Blocks)||site.i.Span!=p.SpanNode(selfCall)||
  site.i.Type!=f.Signature||len(site.i.Results)!=1||len(site.i.Inputs)!=len(f.Params)||len(site.i.Places)!=0||
  site.i.Callee!=0||site.i.Spread||site.i.Ellipsis||site.i.Receiver!=0||len(site.i.FieldPath)!=0{return nil}
 rv:=site.i.Results[0]
 if f.Values[rv].Type!=resultType||consumers[rv]!=1{return nil}
 // Rejoin each bounded argument expression to its original checked
 // object/constant/operator or direct helper call and sampled IR tree.
 // A same-span copied root cannot retain authority from type alone.
 argBudget:=256
 // Go evaluates actual calls in lexical source evaluation order. The
 // same monotone physical call census spans sibling arguments and all
 // nested argument subtrees, after their own argument calls.
 lastHelperCall:=-1
 var proveArg func(ast.Expr,IRValueID,int,int)bool
 proveArg=func(expr ast.Expr,v IRValueID,before,depth int)bool{
  argBudget--;if argBudget<0||depth>8||v==0||int(v)>=len(f.Values){return false}
  q,found:=producers[v];if !found||q.block!=site.block||q.index>=before||q.i.Span!=p.SpanNode(expr)||len(q.i.Results)!=1||q.i.Results[0]!=v{return false}
  in:=q.i;ty:=f.Values[v].Type;if ty==0||int(ty)>=len(p.Types){return false}
  expr=ast.Unparen(expr);info:=owner.Info
  switch x:=expr.(type){
  case *ast.Ident:
   obj,ok:=info.Uses[x].(*types.Var);if !ok||in.Op!=IRLoad||in.Type!=ty||len(in.Places)!=1||len(in.Inputs)!=0{return false}
   id:=in.Places[0];if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
   slot:=bindings.locals[f.Instance][obj]
   return slot!=0&&int(slot)<len(p.Symbols)&&p.Symbols[slot].Object==obj&&p.Symbols[slot].Type==ty&&
    pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==ty&&pl.Span==p.SpanNode(x)&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
  case *ast.BasicLit:
   tv:=info.Types[x];return tv.Value!=nil&&tv.Value.Kind()==constant.Int&&in.Op==IRConst&&in.Constant!=nil&&in.Constant.Kind()==constant.Int&&
    constant.Compare(tv.Value,token.EQL,in.Constant)&&in.Type==ty&&len(in.Places)==0&&len(in.Inputs)==0
  case *ast.BinaryExpr:
   if in.Op!=IRBinary||in.Token!=x.Op||in.Type!=ty||len(in.Inputs)!=2||len(in.Places)!=0{return false}
   left,ok:=producers[in.Inputs[0]];if !ok{return false};right,ok:=producers[in.Inputs[1]];if !ok||left.index>=right.index{return false}
   return proveArg(x.X,in.Inputs[0],q.index,depth+1)&&proveArg(x.Y,in.Inputs[1],q.index,depth+1)
  case *ast.StarExpr:
   if in.Op!=IRLoad||in.Type!=ty||len(in.Places)!=1||len(in.Inputs)!=0{return false}
   id:=in.Places[0];if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
   return pl.Kind==IRPlaceDeref&&pl.Type==ty&&pl.Span==p.SpanNode(x)&&pl.Parent==0&&pl.Symbol==0&&pl.Index==0&&len(pl.Field)==0&&
    proveArg(x.X,pl.Base,q.index,depth+1)
  case *ast.CallExpr:
   fun,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok||x.Ellipsis.IsValid()||in.Op!=IRCall||in.Callee!=0||
    len(in.Places)!=0||len(in.Inputs)!=len(x.Args)||in.Spread||in.Ellipsis||in.Receiver!=0{return false}
   obj,ok:=info.Uses[fun].(*types.Func);if !ok{return false}
   ref,ok:=bindings.Graph.Resolve(f.Instance,x.Fun);if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance==f.Instance||
    ref.Instance!=in.Instance||bindings.functions[ref.Instance]!=in.Symbol||in.Symbol==0||int(in.Symbol)>=len(p.Symbols)||p.Symbols[in.Symbol].Object!=obj{return false}
   target:=p.Function(in.Symbol);if target==nil||target.Instance!=in.Instance||target.Signature!=in.Type||len(target.Params)!=len(in.Inputs)||len(target.Results)!=1{return false}
   last:=-1
   for j,arg:=range x.Args{
    src,ok:=producers[in.Inputs[j]];if !ok||src.index<=last||!proveArg(arg,in.Inputs[j],q.index,depth+1){return false}
    last=src.index
   }
   if q.index<=lastHelperCall{return false}
   lastHelperCall=q.index
   return true
  }
  return false
 }
 // Independent source argument root identities, physical sampling
 // order and exact formal/result types. A contextual conversion with
 // a wider enclosing span is conservatively not selected.
 prev:=-1
 for n,v:=range site.i.Inputs{
  point,ok:=producers[v]
  if !ok||point.block!=site.block||point.index<=prev||point.index>=site.index||
   point.i.Span!=p.SpanNode(selfCall.Args[n])||len(point.i.Results)!=1||
   f.Values[v].Type!=p.Symbols[f.Params[n]].Type||!proveArg(selfCall.Args[n],v,site.index,0){return nil}
  prev=point.index
 }
 for _,row:=range f.Blocks[1:]{if row.Term.Kind==IRReturn{if row.Term.UseResultSlots||len(row.Term.Inputs)!=1||len(row.Term.Targets)!=0||row.Term.Inputs[0]==0||int(row.Term.Inputs[0])>=len(f.Values)||f.Values[row.Term.Inputs[0]].Type!=resultType{return nil}}}
 b:=f.Blocks[site.block];t:=b.Term
 if t.Kind!=IRReturn||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=0||t.Span!=p.SpanNode(ret){return nil}
 plan:=&typedIRSelfRecursionPlan{block:site.block,index:site.index,inputs:append([]IRValueID(nil),site.i.Inputs...)}
 if add==nil{
  if len(b.Instrs)!=site.index+1||t.Inputs[0]!=rv{return nil}
 }else{
  if len(b.Instrs)!=site.index+3{return nil}
  c:=b.Instrs[site.index+1];a:=b.Instrs[site.index+2]
  tv:=owner.Info.Types[ast.Unparen(add.Y)]
  if tv.Value==nil||tv.Value.Kind()!=constant.Int||c.Op!=IRConst||c.Constant==nil||c.Constant.Kind()!=constant.Int||!constant.Compare(c.Constant,token.EQL,tv.Value)||
   c.Span!=p.SpanNode(add.Y)||len(c.Results)!=1||len(c.Inputs)!=0||len(c.Places)!=0||c.Type!=resultType||
   f.Values[c.Results[0]].Type!=resultType||consumers[c.Results[0]]!=1||
   a.Op!=IRBinary||a.Token!=token.ADD||a.Span!=p.SpanNode(add)||a.Type!=resultType||len(a.Inputs)!=2||
   a.Inputs[0]!=rv||a.Inputs[1]!=c.Results[0]||len(a.Results)!=1||a.Results[0]!=t.Inputs[0]||
   f.Values[a.Results[0]].Type!=resultType||consumers[a.Results[0]]!=1||len(a.Places)!=0{return nil}
  plan.post=true;plan.add=c
 }
 if !typedIRSelfRecursionClosed(p,f){return nil}
 return plan
}

func (p *typedIRSelfRecursionPlan) next(e irRustEmitter)(string,error){
 args:=make([]string,len(p.inputs))
 for j,v:=range p.inputs{args[j]=e.value(v)+".clone()"}
 payload:=typedIRSelfRecursionTuple(args)
 if p.post{
  literal,err:=e.constantExpr(p.add.Type,p.add.Constant);if err!=nil{return "",err}
  return "return GoRecursiveStep::Next("+payload+", "+literal+");\n",nil
 }
 return "return GoRecursiveStep::Next("+payload+");\n",nil
}
func typedIRSelfRecursionTuple(xs []string)string{
 return "("+strings.Join(xs,", ")+",)"
}
func (p *typedIRSelfRecursionPlan) prefix(e irRustEmitter,fn *IRFunction,params []string,ret string)(string,error){
 types:=make([]string,len(fn.Params));stepParams:=make([]string,len(fn.Params))
 for n,id:=range fn.Params{
  ty,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return "",err};types[n]=ty
  // Readable templates issue a distinct typed hole for each physical
  // occurrence. Wrapper and step scopes share the same checked Go
  // binding identity, but must not duplicate an already issued hole.
  stepParams[n]="mut "+e.local(id)+": "+ty
 }
 tuple:=typedIRSelfRecursionTuple(types)
 next:=tuple;if p.post{next+=", "+ret}
 return fmt.Sprintf("pub fn %s(%s) -> %s {\nenum GoRecursiveStep { Next(%s), Done(%s) }\nfn go_recursive_step(%s) -> GoRecursiveStep {\n",
  e.unqualified(fn.Symbol),strings.Join(params,", "),ret,next,ret,strings.Join(stepParams,", ")),nil
}
func (p *typedIRSelfRecursionPlan) suffix(e irRustEmitter,fn *IRFunction,ret string)string{
 args:=make([]string,len(fn.Params));fields:=make([]string,len(fn.Params))
 for n,id:=range fn.Params{args[n]=e.local(id);fields[n]=fmt.Sprintf("go_recursive_args.%d",n)}
 var b strings.Builder
 fmt.Fprintf(&b,"let mut go_recursive_args = %s;\n",typedIRSelfRecursionTuple(args))
 if p.post{fmt.Fprintf(&b,"let mut go_recursive_pending: Vec<%s> = Vec::new();\n",ret)}
 fmt.Fprintf(&b,"loop {\nmatch go_recursive_step(%s) {\n",strings.Join(fields,", "))
 if p.post{
  b.WriteString("GoRecursiveStep::Next(next, add) => { go_recursive_args = next; go_recursive_pending.push(add); },\n")
  b.WriteString("GoRecursiveStep::Done(mut result) => { while let Some(add) = go_recursive_pending.pop() { result = result.wrapping_add(add); } return result; },\n")
 }else{
  b.WriteString("GoRecursiveStep::Next(next) => { go_recursive_args = next; },\nGoRecursiveStep::Done(result) => return result,\n")
 }
 b.WriteString("}\n}\n}\n")
 return b.String()
}
