package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// Concat's exact selected SDK inventory and iter init transaction remain
// owned by preparedTypedIRSlicesSort. This receipt admits only fresh,
// nonescaping scalar result descriptors whose capacity is unobservable.
func typedIRSlicesConcatActual(s *preparedTypedIRStock,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
 var out typedIRSlicesSortCall
 bad:=func()(typedIRSlicesSortCall,error){return out,fmt.Errorf("stock Concat requires its actual concrete ordinary scalar variadic slice")}
 if s==nil||s.program==nil||s.bindings==nil||s.bindings.Graph==nil||fn==nil||i.Symbol==0||int(i.Symbol)>=len(s.program.Symbols){return bad()}
 p:=s.program;row:=p.Symbols[i.Symbol]
 if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
    len(p.Packages)!=2||row.Type==0||int(row.Type)>=len(p.Types)||fn.Name()!="Concat"||row.Object!=fn{return bad()}
 if err:=s.checkExternalInstance(i);err!=nil{return out,err}
 declared,sig:=typedIRStockFunctionSignatures(fn,p.Types[row.Type].Go)
 if declared==nil||sig==nil||!declared.Variadic()||!sig.Variadic()||typedIRParamLen(declared.TypeParams())!=2||typedIRParamLen(sig.TypeParams())!=0||
    declared.Params().Len()!=1||declared.Results().Len()!=1||sig.Params().Len()!=1||sig.Results().Len()!=1{return bad()}
 dp,ok:=declared.Params().At(0).Type().(*types.Slice)
 if !ok||!types.Identical(dp.Elem(),declared.TypeParams().At(0))||!types.Identical(declared.Results().At(0).Type(),declared.TypeParams().At(0)){return bad()}
 result:=sig.Results().At(0).Type();slice,ok:=result.Underlying().(*types.Slice)
 if !ok{return bad()}
 elem:=slice.Elem();basic,ok:=elem.Underlying().(*types.Basic)
 if !ok{return bad()}
 switch basic.Kind(){
 case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64,types.String:
 default:return bad()
 }
 pack:=sig.Params().At(0).Type();outer,ok:=pack.Underlying().(*types.Slice)
 if !ok||!types.Identical(outer.Elem(),result){return bad()}
 inst:=s.bindings.Graph.Instance(i.Instance)
 if inst==nil||len(inst.Args)!=2||!types.Identical(inst.Args[0],result)||!types.Identical(inst.Args[1],elem){return bad()}
 actual,err:=types.Instantiate(types.NewContext(),declared,inst.Args,true)
 if err!=nil||!types.Identical(actual,sig){return bad()}
 out=typedIRSlicesSortCall{symbol:i.Symbol,instance:i.Instance,origin:fn,signature:row.Type,scalarConcat:true,basic:basic.Kind()}
 out.params[0],err=typedIRSlicesExistingType(p,pack);if err!=nil{return out,err}
 out.params[1],err=typedIRSlicesExistingType(p,result);if err!=nil{return out,err}
 out.elem,err=typedIRSlicesExistingType(p,elem)
 return out,err
}

func typedIRSlicesConcatUseCount(f *IRFunction,id IRValueID)int{
 if f==nil||id==0{return 0}
 n:=0
 for _,pl:=range f.Places[1:]{if pl.Base==id{n++};if pl.Index==id{n++}}
 for _,block:=range f.Blocks[1:]{
  for _,op:=range block.Instrs{
   for _,in:=range op.Inputs{if in==id{n++}}
   if op.Callee==id{n++}
   for _,sc:=range op.SelectCases{if sc.Channel==id{n++};if sc.Send==id{n++}}
  }
  for _,in:=range block.Term.Inputs{if in==id{n++}}
 }
 return n
}
func typedIRSlicesConcatParents(root ast.Node)map[ast.Node]ast.Node{
 out:=map[ast.Node]ast.Node{};stack:=[]ast.Node{}
 ast.Inspect(root,func(n ast.Node)bool{
  if n==nil{stack=stack[:len(stack)-1];return true}
  if len(stack)>0{out[n]=stack[len(stack)-1]}
  stack=append(stack,n);return true
 })
 return out
}
func typedIRSlicesConcatValueParent(parents map[ast.Node]ast.Node,e ast.Expr)(ast.Expr,ast.Node){
 for {p,ok:=parents[e].(*ast.ParenExpr);if !ok{return e,parents[e]};e=p}
}
// Refuse descriptor escape, copying, capacity observation, slicing,
// append, and captured lifetime. Scalar indexed reads/writes, range,
// len and explicit nil comparisons cannot observe allocator rounding.
func typedIRSlicesConcatResultUses(p *IRProgram,src *Package,f *IRFunction,v *types.Var,parents map[ast.Node]ast.Node)map[IRSpan]ast.Expr{
 uses:=map[IRSpan]ast.Expr{}
 for id,obj:=range src.Info.Uses{
  if obj!=v{continue}
  if parents[id]==nil{return nil}
  for n:=ast.Node(id);n!=nil;n=parents[n]{if _,closure:=n.(*ast.FuncLit);closure{return nil}}
  e,parent:=typedIRSlicesConcatValueParent(parents,id)
  switch x:=parent.(type){
  case *ast.CallExpr:
   if !typedIRNoGrowthBuiltin(src.Info,x,"len")||len(x.Args)!=1||x.Args[0]!=e{return nil}
  case *ast.RangeStmt:
   if x.X!=e{return nil}
  case *ast.IndexExpr:
   if x.X!=e{return nil}
   _,outer:=typedIRSlicesConcatValueParent(parents,x)
   if u,ok:=outer.(*ast.UnaryExpr);ok&&u.Op==token.AND{return nil}
  case *ast.BinaryExpr:
   if x.Op!=token.EQL&&x.Op!=token.NEQ{return nil}
   var other ast.Expr
   if x.X==e{other=x.Y}else if x.Y==e{other=x.X}else{return nil}
   nilID,ok:=ast.Unparen(other).(*ast.Ident)
   if !ok||src.Info.Uses[nilID]!=types.Universe.Lookup("nil"){return nil}
  default:return nil
  }
  span:=p.SpanNode(id)
  if _,dup:=uses[span];dup{return nil};uses[span]=id
 }
 if len(uses)==0{return nil};return uses
}

func typedIRSlicesConcatSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,src *Package,v *types.Var)IRSymbolID{
 if v==nil||v.Pkg()!=src.Type||v.Parent()==src.Type.Scope(){return 0}
 slot:=b.locals[f.Instance][v]
 if slot==0||int(slot)>=len(p.Symbols){return 0}
 sym:=p.Symbols[slot]
 if sym.ID!=slot||sym.Object!=v||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,v.Type()){return 0}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,id:=range group{if id==slot{return 0}}}
 n:=0;for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,id:=range group{if id==slot{n++}}}
 if n!=1{return 0};return slot
}

// The exact actual result initialization store is the sole descriptor
// write. Every subsequent sample is its checker-bound local identifier,
// and every physical consumption remains a permitted observable operation.
func typedIRSlicesConcatPhysicalResult(p *IRProgram,f *IRFunction,src *Package,v *types.Var,slot IRSymbolID,uses map[IRSpan]ast.Expr,initBlock IRBlockID,initIndex int,initPlace IRPlaceID)bool{
 loads:=map[IRValueID]bool{};seen:=map[IRSpan]int{};places:=map[IRPlaceID]bool{}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot{
  if pl.ID==0||pl.Kind!=IRPlaceSymbol||!reflect.DeepEqual(pl,IRPlace{ID:pl.ID,Kind:IRPlaceSymbol,Symbol:slot,Type:pl.Type,Span:pl.Span}){return false};places[pl.ID]=true
 }}
 for _,block:=range f.Blocks[1:]{for index,op:=range block.Instrs{
  for _,pid:=range op.Places{if places[pid]{
   if block.ID==initBlock&&index==initIndex&&pid==initPlace{continue}
   if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1{return false}
   id:=op.Results[0];source:=uses[op.Span];if source==nil{return false}
   row,ok:=typedIRNoGrowthDirectLoad(p,f,id,source,v,slot)
   if !ok||row.block!=block.ID||row.index!=index||loads[id]{return false}
   loads[id]=true;seen[op.Span]++
  }}
 }}
 if len(loads)!=len(uses)||len(seen)!=len(uses){return false}
 for _,n:=range seen{if n!=1{return false}}
 for _,pl:=range f.Places[1:]{
  if places[pl.Parent]||loads[pl.Index]{return false}
  if loads[pl.Base]{
   if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||pl.Index==0{return false}
   n:=0
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,pid:=range op.Places{if pid==pl.ID{if op.Op!=IRLoad&&op.Op!=IRStore{return false};n++}}}}
   if n==0{return false}
  }
 }
 for _,block:=range f.Blocks[1:]{
  for _,op:=range block.Instrs{
   if loads[op.Callee]{return false}
   for _,sc:=range op.SelectCases{if loads[sc.Channel]||loads[sc.Send]{return false}}
   for _,id:=range op.Inputs{if loads[id]{
    switch op.Op {
    case IRLen:
     if len(op.Inputs)!=1||!typedIRNoGrowthIRBuiltin(p,op,"len"){return false}
    case IRIsNil:
     if len(op.Inputs)!=1||op.Token!=token.EQL&&op.Token!=token.NEQ{return false}
    case IRRangeInit:
     if len(op.Inputs)!=1||op.Index!=2{return false}
    default:return false
    }
   }}
  }
  for _,id:=range block.Term.Inputs{if loads[id]{return false}}
 }
 for id:=range loads{if typedIRSlicesConcatUseCount(f,id)==0{return false}}
 return true
}

func typedIRSlicesConcatSite(s *preparedTypedIRStock,f *IRFunction,i IRInstr,c typedIRSlicesSortCall)error{
 fail:=func()error{return fmt.Errorf("stock Concat requires exact sampled scalar variadic descriptors and an unescaped capacity-unobserved result")}
 p,b:=s.program,s.bindings
 if f==nil||f.Decl==nil||f.Body==nil||f.Closure!=0||verifyTypedIRFunction(p,f)!=nil||i.Op!=IRCall||len(i.Inputs)!=1||len(i.Results)!=1||
    i.Token!=token.ILLEGAL||i.Constant!=nil||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0{return fail()}
 // Existing provider checkSite has already authenticated owner and
 // actual direct callable metadata without giving startup authority.
 expr,source,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source==nil||source.Info==nil||source.Type==nil{return fail()}
 call,ok:=expr.(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)==0{return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok||source.Info.Selections[sel]!=nil||source.Info.Uses[sel.Sel]!=c.origin{return fail()}
 name,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return fail()}
 pkg,ok:=source.Info.Uses[name].(*types.PkgName);if !ok||pkg.Imported()!=c.origin.Pkg(){return fail()}
 inst:=b.Graph.Instance(i.Instance);checked,ok:=source.Info.Instances[sel.Sel]
 if !ok||inst==nil||len(inst.Args)!=2||checked.TypeArgs==nil||checked.TypeArgs.Len()!=2||!types.Identical(checked.Type,inst.Signature){return fail()}
 for j,a:=range inst.Args{if !types.Identical(checked.TypeArgs.At(j),a){return fail()}}
 parents:=typedIRSlicesConcatParents(f.Body)
 assign,ok:=parents[call].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=call{return fail()}
 lhs,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail()}
 result,_:=source.Info.Defs[lhs].(*types.Var)
 slot:=typedIRSlicesConcatSlot(p,b,f,source,result)
 if slot==0||!types.Identical(result.Type(),inst.Args[0]){return fail()}
 // Only the checked lexical result local; no parameter/borrowed slot.
 local:=false;for _,x:=range f.Locals{if x==slot{local=true}};if !local{return fail()}
 uses:=typedIRSlicesConcatResultUses(p,source,f,result,parents)
 if uses==nil{return fail()}
 packID,resultID:=i.Inputs[0],i.Results[0]
 pack,ok:=typedIRNoGrowthProducer(f,packID);if !ok||pack.block==0||int(pack.block)>=len(f.Blocks)||pack.index<0{return fail()}
 n:=len(call.Args)
 block:=f.Blocks[pack.block]
 if pack.index<n||pack.index+3>=len(block.Instrs)||!reflect.DeepEqual(block.Instrs[pack.index+1],i){return fail()}
 if !types.Identical(typedIRNoGrowthValueType(p,f,packID),p.Types[c.params[0]].Go)||!types.Identical(typedIRNoGrowthValueType(p,f,resultID),inst.Args[0])||
    f.Values[packID].Span!=i.Span||f.Values[resultID].Span!=i.Span||typedIRSlicesConcatUseCount(f,packID)!=1||typedIRSlicesConcatUseCount(f,resultID)!=1||
    len(pack.op.Inputs)!=n{return fail()}
 keys:=make([][]int,n);for j:=range keys{keys[j]=[]int{j}}
 if !reflect.DeepEqual(pack.op,IRInstr{Op:IRComposite,Type:f.Values[packID].Type,Span:i.Span,Inputs:pack.op.Inputs,Results:[]IRValueID{packID},CompositeKeys:keys,Index:n}){return fail()}
 for j,a:=range call.Args{
  id,ok:=ast.Unparen(a).(*ast.Ident);if !ok{return fail()}
  variable,_:=source.Info.Uses[id].(*types.Var)
  inSlot:=typedIRSlicesConcatSlot(p,b,f,source,variable);if inSlot==0{return fail()}
  child:=pack.op.Inputs[j]
  sample,ok:=typedIRNoGrowthDirectLoad(p,f,child,a,variable,inSlot)
  if !ok||sample.block!=pack.block||sample.index!=pack.index-n+j||!types.Identical(variable.Type(),inst.Args[0])||typedIRSlicesConcatUseCount(f,child)!=1{return fail()}
 }
 declare,store:=block.Instrs[pack.index+2],block.Instrs[pack.index+3]
 if !reflect.DeepEqual(declare,IRInstr{Op:IRDeclare,Symbol:slot,Type:p.Symbols[slot].Type,Span:p.SpanNode(assign)})||len(store.Places)!=1{return fail()}
 pid:=store.Places[0]
 if !typedIRDefaultGlobalAppendPlace(p,f,pid,result,p.SpanNode(lhs),false)||f.Places[pid].Symbol!=slot||
    !reflect.DeepEqual(store,IRInstr{Op:IRStore,Span:p.SpanNode(assign),Places:[]IRPlaceID{pid},Inputs:[]IRValueID{resultID}}){return fail()}
 if !typedIRSlicesConcatPhysicalResult(p,f,source,result,slot,uses,pack.block,pack.index+3,pid){return fail()}
 return nil
}

// Preserve the prior selected source transaction. Only complete
// original declaration-wide Concat-only use census in a single local
// ordinary package may use this new route; no mixed roots or dormant
// function-value contacts acquire startup permission.
func typedIRSlicesConcatCensus(q *preparedTypedIRSlicesSort)error{
 fail:=func()error{return fmt.Errorf("stock Concat refuses mixed or unowned selected slices source contacts")}
 if q==nil||q.stock==nil||q.stock.program==nil{return fail()}
 p:=q.stock.program;dep:=q.owner
 active:=false
 for _,c:=range q.calls{if c.scalarConcat{active=true}}
 if !active{return nil}
 if len(p.Packages)!=2||dep==nil{return fail()}
 for _,c:=range q.calls{if !c.scalarConcat{return fail()}}
 source:=p.SourcePackage(1)
 if source==nil||source.Type==nil||source.Info==nil||len(source.Type.Imports())!=1||source.Type.Imports()[0]!=dep{return fail()}
 origin,_:=dep.Scope().Lookup("Concat").(*types.Func);if origin==nil{return fail()}
 parents:=map[ast.Node]ast.Node{}
 for _,f:=range p.Files{if f.Package==1&&f.AST!=nil{for a,b:=range typedIRSlicesConcatParents(f.AST){parents[a]=b}}}
 targets:=map[IRSpan]int{}
 for id,obj:=range source.Info.Uses{
  if obj==nil{continue}
  if obj.Pkg()==dep{
   if obj!=origin{return fail()}
   sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.Sel!=id||source.Info.Selections[sel]!=nil{return fail()}
   call,ok:=parents[sel].(*ast.CallExpr);if !ok||call.Fun!=sel||call.Ellipsis.IsValid(){return fail()}
   sp:=p.SpanNode(call);if targets[sp]!=0{return fail()};targets[sp]=1
  }
  if name,ok:=obj.(*types.PkgName);ok&&name.Imported()==dep{
   sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.X!=id||source.Info.Uses[sel.Sel]!=origin{return fail()}
  }
 }
 seen:=map[IRSpan]int{}
 for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
  obj:=p.Symbols[i.Symbol].Object;if obj==nil||obj.Pkg()!=dep{continue}
  c,ok:=q.calls[i.Symbol]
  if i.Op!=IRCall||obj!=origin||!ok||!c.scalarConcat||targets[i.Span]!=1{return fail()}
  seen[i.Span]++
 }}}}
 if len(seen)==0||len(seen)!=len(targets){return fail()}
 for _,n:=range seen{if n!=1{return fail()}}
 return nil
}

func typedIRSlicesConcatExpr(args []string)(string,error){
 if len(args)!=1{return "",fmt.Errorf("different actual direct Concat argument")}
 // The only allocation is fresh backing; zero concatenated length is
 // typed nil, including named S. Capacity of this inline allocation
 // is unobservable under the exact checked result receipt. Scope is
 // normal successful allocation and representable lengths.
 return "{ let _g_concat_pack = "+args[0]+"; let mut _g_concat_size: i64 = 0; let mut _g_concat_j: i64 = 0; while _g_concat_j < _g_concat_pack.len() { _g_concat_size = _g_concat_size.checked_add(_g_concat_pack.get(_g_concat_j).len()).expect(\"Go Concat length overflow\"); _g_concat_j += 1; } if _g_concat_size == 0 { crate::go_memory::Slice::default() } else { let mut _g_concat_values = ::std::vec::Vec::with_capacity(_g_concat_size as usize); _g_concat_j = 0; while _g_concat_j < _g_concat_pack.len() { let _g_concat_part = _g_concat_pack.get(_g_concat_j); let mut _g_concat_i: i64 = 0; while _g_concat_i < _g_concat_part.len() { _g_concat_values.push(_g_concat_part.get(_g_concat_i)); _g_concat_i += 1; } _g_concat_j += 1; } crate::go_memory::Slice::literal(_g_concat_values) } }",nil
}
