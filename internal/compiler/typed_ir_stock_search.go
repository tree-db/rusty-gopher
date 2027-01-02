package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Stock sort.Search direct ordinary capability. Its original Go 1.26.3
// body and initialization closure are authenticated by the shared sort
// inventory. The callback remains the actual checked callable, never a
// reconstructed predicate or detached comparison.
func typedIRStockSearchSignature(t types.Type)bool{
 if !typedIRStockSortPresent(t){return false}
 sig,ok:=t.(*types.Signature)
 if !ok||sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
    sig.Params().Len()!=2||sig.Results().Len()!=1{return false}
 for _,t:=range []types.Type{sig.Params().At(0).Type(),sig.Params().At(1).Type(),sig.Results().At(0).Type()}{if !typedIRStockSortPresent(t){return false}}
 cb,_:=sig.Params().At(1).Type().(*types.Signature)
 if cb==nil||cb.Params().Len()!=1||cb.Results().Len()!=1||!typedIRStockSortPresent(cb.Params().At(0).Type())||!typedIRStockSortPresent(cb.Results().At(0).Type()){return false}
 return cb!=nil&&cb.Recv()==nil&&!cb.Variadic()&&typedIRParamLen(cb.TypeParams())==0&&typedIRParamLen(cb.RecvTypeParams())==0&&
    cb.Params().Len()==1&&cb.Results().Len()==1&&types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int])&&
    types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])&&types.Identical(cb.Params().At(0).Type(),types.Typ[types.Int])&&types.Identical(cb.Results().At(0).Type(),types.Typ[types.Bool])
}
func typedIRStockSearchProducer(f *IRFunction,id IRValueID)(IRInstr,typedIRStaticCallablePosition,bool){
 var op IRInstr;var at typedIRStaticCallablePosition;n:=0
 if f==nil||id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return op,at,false}
 for j:=1;j<len(f.Blocks);j++{b:=f.Blocks[j];if b.ID!=IRBlockID(j){return op,at,false}
  for k,row:=range b.Instrs{for _,r:=range row.Results{if r==id{op=row;at=typedIRStaticCallablePosition{b.ID,k};n++}}}
 }
 return op,at,n==1&&len(op.Results)==1&&op.Span==f.Values[id].Span
}
type typedIRStockSearchReceipt struct{
 caller,target *IRFunction
 call *typedIRCheckedExternalFunctionSite
 nvar *types.Var
 nExpr,predicate ast.Expr
 nConstant constant.Value
 sourceLen *typedIRStockSearchLenReceipt
 captureSlots []IRPlaceID
 captureVars []*types.Var
 captureSymbols []IRSymbolID
 n,fn IRValueID
 nAt,fnAt typedIRStaticCallablePosition
 load,ctor IRInstr
 literal *ast.FuncLit
 captures int
}
// A length argument is a real checked built-in call over a sampled slice
// descriptor, not a source-pattern constant. The first family accepts a
// lexical slice variable or one direct checked struct field (value or
// pointer root), enough to compose ordinary field-bearing library calls.
// All physical producers and field/root identities are retained.
type typedIRStockSearchLenReceipt struct{
 call *ast.CallExpr
 selection *types.Selection
 variables []*types.Var
 operations []IRInstr
 places []IRPlace
}
func typedIRStockSearchSliceLen(b *typedIRInstanceBindings,f *IRFunction,site *typedIRCheckedExternalFunctionSite,expr ast.Expr,n IRValueID,op IRInstr,at,callbackAt typedIRStaticCallablePosition)(*typedIRStockSearchLenReceipt,bool){
 fail:=func()(*typedIRStockSearchLenReceipt,bool){return nil,false}
 if b==nil||b.Program==nil||b.Graph==nil||site==nil||site.source==nil||site.source.Info==nil||f==nil{return fail()}
 p,source:=b.Program,site.source
 call,ok:=ast.Unparen(expr).(*ast.CallExpr)
 if !ok||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return fail()}
 name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 builtin,_:=types.Universe.Lookup("len").(*types.Builtin)
 if !ok||name==nil||builtin==nil||source.Info.Uses[name]!=builtin||!typedIRStockSortLiveBinding(source,name,builtin){return fail()}
 // Actual source-builtin lowering retains the canonical interned Go
 // builtin symbol (unlike compiler-generated range length). Join that
 // exact checker object and physical symbol, never an observed number.
 if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.symbolIDs[builtin]!=op.Symbol{return fail()}
 symbol:=p.Symbols[op.Symbol]
 if symbol.ID!=op.Symbol||symbol.Object!=builtin||symbol.Kind!=IRSymbolBuiltin||symbol.Name!=builtin.Name()||symbol.Package!=0||symbol.Global||symbol.External{return fail()}
 if len(op.Inputs)!=1||!typedIRStaticCallableDominates(f,at,callbackAt)||
  !reflect.DeepEqual(op,IRInstr{Op:IRLen,Type:site.params[0],Symbol:op.Symbol,Inputs:append([]IRValueID(nil),op.Inputs...),Results:[]IRValueID{n},Span:p.SpanNode(call)}){return fail()}
 actual:=func(e ast.Expr)types.Type{
  checked:=source.Info.TypeOf(ast.Unparen(e));if !typedIRStockSortPresent(checked){return nil}
  t,err:=b.Graph.ActualType(f.Instance,checked);if err!=nil||!typedIRStockSortPresent(t){return nil};return t
 }
 physical:=func(t IRTypeID)types.Type{if t==0||int(t)>=len(p.Types)||!typedIRStockSortPresent(p.Types[t].Go){return nil};return p.Types[t].Go}
 equal:=func(x,y types.Type)bool{return typedIRStockSortPresent(x)&&typedIRStockSortPresent(y)&&types.Identical(x,y)}
 arg:=ast.Unparen(call.Args[0]);sliceType:=actual(arg)
 if !typedIRStockSortPresent(sliceType){return fail()}
 if _,ok:=types.Unalias(sliceType).Underlying().(*types.Slice);!ok{return fail()}
 value:=op.Inputs[0];sample,sampleAt,ok:=typedIRStockSearchProducer(f,value)
 if !ok||!typedIRStaticCallableDominates(f,sampleAt,at)||!equal(physical(sample.Type),sliceType)||f.Values[value].Type!=sample.Type||len(sample.Places)!=1||
  !reflect.DeepEqual(sample,IRInstr{Op:IRLoad,Type:sample.Type,Results:[]IRValueID{value},Places:append([]IRPlaceID(nil),sample.Places...),Span:p.SpanNode(arg)}){return fail()}
 proof:=&typedIRStockSearchLenReceipt{call:call,operations:[]IRInstr{typedIRMethodSiteCloneInstruction(sample),typedIRMethodSiteCloneInstruction(op)}}
 remember:=func(pl IRPlace){pl.Field=append([]int(nil),pl.Field...);proof.places=append(proof.places,pl)}
 readPlace:=func(id IRPlaceID)(IRPlace,bool){if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return IRPlace{},false};return f.Places[id],true}
 slotAt:=func(id *ast.Ident,placeID IRPlaceID,want types.Type)bool{
  if id==nil{return false};obj,_:=source.Info.Uses[id].(*types.Var)
  if obj==nil||obj.Pkg()==nil||!typedIRStockSortLiveBinding(source,id,obj)||!equal(actual(id),want){return false}
  global:=obj.Parent()==obj.Pkg().Scope();slot:=b.locals[f.Instance][obj];owner:=f.Package
  if global{slot=p.symbolIDs[obj];owner=p.packageIDs[obj.Pkg()]}else if obj.Pkg()!=source.Type{return false}
  if slot==0||int(slot)>=len(p.Symbols)||owner==0{return false}
  pl,ok:=readPlace(placeID);if !ok{return false};symbol:=p.Symbols[slot]
  if symbol.ID!=slot||symbol.Kind!=IRSymbolVar||symbol.Object!=obj||symbol.Package!=owner||symbol.External||symbol.Global!=global||
   pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=symbol.Type||pl.Span!=p.SpanNode(id)||!equal(physical(pl.Type),want){return false}
  proof.variables=append(proof.variables,obj);remember(pl);return true
 }
 switch x:=arg.(type){
 case *ast.Ident:
  if !slotAt(x,sample.Places[0],sliceType){return fail()}
 case *ast.SelectorExpr:
  selection:=source.Info.Selections[x]
  root,ok:=ast.Unparen(x.X).(*ast.Ident)
  if !ok||root==nil||selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||source.Info.Uses[x.Sel]!=selection.Obj(){return fail()}
  baseType:=actual(root);if !typedIRStockSortPresent(baseType){return fail()}
  recordType:=baseType
  if selection.Indirect(){ptr,ok:=types.Unalias(baseType).Underlying().(*types.Pointer);if !ok||ptr==nil{return fail()};recordType=ptr.Elem()}
  record,ok:=types.Unalias(recordType).Underlying().(*types.Struct);ordinal:=selection.Index()[0]
  if !ok||record==nil||ordinal<0||ordinal>=record.NumFields()||!equal(record.Field(ordinal).Type(),sliceType){return fail()}
  field,ok:=readPlace(sample.Places[0]);if !ok||field.Kind!=IRPlaceField||field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=ordinal||field.Span!=p.SpanNode(x)||!equal(physical(field.Type),sliceType){return fail()}
  parent,ok:=readPlace(field.Parent);if !ok||!equal(physical(parent.Type),recordType){return fail()}
  if selection.Indirect(){
   if parent.Kind!=IRPlaceDeref||parent.Base==0||parent.Symbol!=0||parent.Parent!=0||parent.Index!=0||len(parent.Field)!=0||
      (parent.Span!=p.SpanNode(root)&&parent.Span!=p.SpanNode(x)){return fail()}
   rootLoad,rootAt,ok:=typedIRStockSearchProducer(f,parent.Base)
   if !ok||!typedIRStaticCallableDominates(f,rootAt,sampleAt)||len(rootLoad.Places)!=1||
      !reflect.DeepEqual(rootLoad,IRInstr{Op:IRLoad,Type:rootLoad.Type,Results:[]IRValueID{parent.Base},Places:append([]IRPlaceID(nil),rootLoad.Places...),Span:p.SpanNode(root)})||
      f.Values[parent.Base].Type!=rootLoad.Type||!equal(physical(rootLoad.Type),baseType)||!slotAt(root,rootLoad.Places[0],baseType){return fail()}
   proof.operations=append([]IRInstr{typedIRMethodSiteCloneInstruction(rootLoad)},proof.operations...);remember(parent)
  }else if !slotAt(root,parent.ID,baseType){return fail()}
  proof.selection=selection;remember(field)
 default:return fail()
 }
 return proof,true
}
func(a *typedIRStockSearchLenReceipt)same(b *typedIRStockSearchLenReceipt)bool{
 if a==nil||b==nil{return a==b}
 if a.call!=b.call||a.selection!=b.selection||len(a.variables)!=len(b.variables)||!reflect.DeepEqual(a.operations,b.operations)||!reflect.DeepEqual(a.places,b.places){return false}
 for j,v:=range a.variables{if v!=b.variables[j]{return false}}
 return true
}
func typedIRStockSearchSite(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,index int,origin *types.Func)(typedIRStockSearchReceipt,error){
 bad:=func()(typedIRStockSearchReceipt,error){return typedIRStockSearchReceipt{},fmt.Errorf("unproved original Search source/physical callback geometry")}
 if b==nil||b.Program==nil||b.Graph==nil||origin==nil||!typedIRStockSearchSignature(origin.Type()){return bad()}
 p:=b.Program
 if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return bad()}
 row:=f.Blocks[block].Instrs[index]
 if row.Symbol==0||int(row.Symbol)>=len(p.Symbols){return bad()}
 for _,tid:=range []IRTypeID{row.Type,p.Symbols[row.Symbol].Type}{if tid==0||int(tid)>=len(p.Types)||!typedIRStockSortPresent(p.Types[tid].Go){return bad()}
  for _,t:=range append(append([]IRTypeID(nil),p.Types[tid].Params...),p.Types[tid].Results...){if t==0||int(t)>=len(p.Types)||!typedIRStockSortPresent(p.Types[t].Go){return bad()}}
 }
 site,e:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,origin);if e!=nil{return typedIRStockSearchReceipt{},e}
 original:=site.source.typedIRStockOriginalCalls
 if original==nil||!original.matches(site.source,site.source.Type,typedIRStockOriginalSelectors()){return bad()}
 originalCall,ok:=original.calls[site.expression];if !ok||originalCall.call!=site.expression||originalCall.origin!=origin{return bad()}
 if !typedIRStockSearchSignature(site.signature)||len(site.expression.Args)!=2||len(row.Inputs)!=2||len(site.params)!=2||len(site.results)!=1||len(row.Results)>1{return bad()}
 sig:=site.signature;cb,_:=sig.Params().At(1).Type().(*types.Signature)
 if len(row.Results)==0{
  file:=p.Files[row.Span.File].AST
  parent,ok:=parentNodes(file)[site.expression].(*ast.ExprStmt)
  if !ok||parent.X!=site.expression{return bad()}
 }
 switch fun:=ast.Unparen(site.expression.Fun).(type){
 case *ast.SelectorExpr:
  id,_:=ast.Unparen(fun.X).(*ast.Ident);if id==nil||site.source.Info.Uses[fun.Sel]!=origin{return bad()}
  q,_:=site.source.Info.Uses[id].(*types.PkgName);if q==nil||q.Imported()!=origin.Pkg()||!typedIRStockSortLiveBinding(site.source,id,q){return bad()}
 case *ast.Ident:if !typedIRStockSortLiveBinding(site.source,fun,origin){return bad()}
 default:return bad()
 }
 nExpr:=ast.Unparen(site.expression.Args[0]);tv,known:=site.source.Info.Types[nExpr]
 if !known||!typedIRStockSortPresent(tv.Type){return bad()}
 n,fn:=row.Inputs[0],row.Inputs[1];load,nAt,ok:=typedIRStockSearchProducer(f,n);ctor,fnAt,ok2:=typedIRStockSearchProducer(f,fn)
 callAt:=typedIRStaticCallablePosition{block,index}
 if !ok||!ok2||!typedIRStaticCallableDominates(f,fnAt,callAt)||
    f.Values[n].Type!=site.params[0]||f.Values[fn].Type!=site.params[1]{return bad()}
 var nv *types.Var
 var sourceLen *typedIRStockSearchLenReceipt
 if tv.Value!=nil{
  if tv.Value.Kind()!=constant.Int{return bad()}
  // Only a checker-folded integer constant whose actual pure producer
  // and any contextual assignment conversion rejoin the source.
  // Full expression and named arbitrary callable operands are later work.
  switch x:=nExpr.(type){
  case *ast.BasicLit:
   val:=constant.MakeFromLiteral(x.Value,token.INT,0)
   if x.Kind!=token.INT||val.Kind()!=constant.Int||!constant.Compare(val,token.EQL,tv.Value){return bad()}
  case *ast.UnaryExpr:
   if x.Op!=token.ADD&&x.Op!=token.SUB{return bad()}
   v,ok:=ast.Unparen(x.X).(*ast.BasicLit);if !ok||v.Kind!=token.INT{return bad()}
   val:=constant.MakeFromLiteral(v.Value,token.INT,0)
   if val.Kind()!=constant.Int||!constant.Compare(constant.UnaryOp(x.Op,val,0),token.EQL,tv.Value){return bad()}
  case *ast.Ident:obj,ok:=site.source.Info.Uses[x].(*types.Const);if !ok||!typedIRStockSortLiveBinding(site.source,x,obj)||obj.Val().Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,obj.Val()){return bad()}
  default:return bad()
  }
  frame:=typedIRStockScalarProducerFrame(p,f,nil)
  if frame==nil{return bad()}
  _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,row,typedIRFormatFloatPoint{block,index},nExpr,n,types.Typ[types.Int],true)
  if !ok||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{sample.block,sample.row},fnAt){return bad()}
 }else if _,isLength:=nExpr.(*ast.CallExpr);isLength{
  var ok bool
  sourceLen,ok=typedIRStockSearchSliceLen(b,f,site,nExpr,n,load,nAt,fnAt);if !ok{return bad()}
 }else{
  ni,_:=nExpr.(*ast.Ident);if ni==nil{return bad()}
  nv,_=site.source.Info.Uses[ni].(*types.Var)
  if nv==nil||!typedIRStockSortLiveBinding(site.source,ni,nv)||!typedIRStockSortPresent(nv.Type())||!types.Identical(nv.Type(),types.Typ[types.Int])||
    !typedIRStaticCallableDominates(f,nAt,fnAt)||len(load.Places)!=1{return bad()}
  pid:=load.Places[0];slot:=b.locals[f.Instance][nv]
  global:=nv.Pkg()!=nil&&nv.Parent()==nv.Pkg().Scope()
  owner:=f.Package
  if global{slot=p.symbolIDs[nv];owner=p.packageIDs[nv.Pkg()]}else if nv.Pkg()!=site.source.Type{return bad()}
  if pid==0||int(pid)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols)||owner==0||
   !reflect.DeepEqual(load,IRInstr{Op:IRLoad,Type:site.params[0],Results:[]IRValueID{n},Places:[]IRPlaceID{pid},Span:p.SpanNode(ni)}){return bad()}
  place,sym:=f.Places[pid],p.Symbols[slot]
  if place.ID!=pid||place.Kind!=IRPlaceSymbol||place.Symbol!=slot||place.Type!=site.params[0]||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=p.SpanNode(ni)||
   sym.Object!=nv||sym.ID!=slot||sym.Type!=site.params[0]||sym.Kind!=IRSymbolVar||sym.Global!=global||sym.External||sym.Package!=owner{return bad()}
 }
 expr:=ast.Unparen(site.expression.Args[1]);ref,ok:=b.Graph.Resolve(f.Instance,expr)
 if !ok||!typedIRStockSortPresent(ref.Signature)||!types.Identical(ref.Signature,cb)||ctor.Span!=p.SpanNode(expr)||ctor.Type!=site.params[1]||
  ctor.Symbol==0||int(ctor.Symbol)>=len(p.Symbols)||ctor.Instance==0||ctor.Callee!=0||ctor.Receiver!=IRReceiverNone||
  ctor.DeclaringReceiver!=0||ctor.Token!=token.ILLEGAL||ctor.Constant!=nil||ctor.Index!=0||ctor.BoundMask!=0||
  len(ctor.CompositeKeys)!=0||len(ctor.SelectCases)!=0||ctor.SelectDefault||ctor.Spread||ctor.Ellipsis||
  len(ctor.Inputs)!=0||len(ctor.FieldPath)!=0{return bad()}
 // This is the original direct ephemeral callable sample only. No
 // additional copied/retained physical consumer inherits this proof.
 uses:=0
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  for k,v:=range op.Inputs{if v==fn{
   if bb.ID!=block||j!=index||k!=1{return bad()};uses++
  }}
  if op.Callee==fn{return bad()}
  for _,c:=range op.SelectCases{if c.Channel==fn||c.Send==fn{return bad()}}
 };for _,v:=range bb.Term.Inputs{if v==fn{return bad()}}}
 for _,pl:=range f.Places[1:]{if pl.Base==fn||pl.Index==fn{return bad()}}
 if uses!=1{return bad()}
 target:=p.Function(ctor.Symbol)
 if !typedIRStaticCallableFamilyBody(b,target){return bad()}
 v:=typedIRStockSearchReceipt{caller:f,target:target,call:site,nvar:nv,nExpr:nExpr,nConstant:tv.Value,sourceLen:sourceLen,predicate:expr,n:n,fn:fn,nAt:nAt,fnAt:fnAt,load:typedIRMethodSiteCloneInstruction(load),ctor:typedIRMethodSiteCloneInstruction(ctor)}
 switch x:=expr.(type){
 case *ast.FuncLit:
  c:=b.Graph.Closure(ctor.Closure)
  if ref.Kind!=typedIRClosureValue||ctor.Op!=IRMakeClosure||ctor.Closure==0||ref.Closure!=ctor.Closure||
   target.Closure!=ctor.Closure||ctor.Instance!=f.Instance||c==nil||c.Range!=nil||c.Literal!=x||c.Parent!=f.Closure||c.Instance!=f.Instance||c.Package!=site.source||
   len(c.Captures)!=len(target.Captures)||len(ctor.Places)!=len(target.Captures){return bad()}
  for j,id:=range ctor.Places{
   if id==0||int(id)>=len(f.Places){return bad()}
   pl:=f.Places[id];capt:=target.Captures[j]
   if capt==0||int(capt)>=len(p.Symbols)||pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=capt||pl.Type!=p.Symbols[capt].Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
    p.Symbols[capt].Object!=c.Captures[j].Var||b.locals[f.Instance][c.Captures[j].Var]!=capt{return bad()}
  }
  v.literal=x;v.captures=len(c.Captures)
  v.captureSlots=append([]IRPlaceID(nil),ctor.Places...);v.captureSymbols=append([]IRSymbolID(nil),target.Captures...)
  for _,capture:=range c.Captures{v.captureVars=append(v.captureVars,capture.Var)}
 case *ast.Ident:
  obj,_:=site.source.Info.Uses[x].(*types.Func)
  if obj==nil||!typedIRStockSortLiveBinding(site.source,x,obj)||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance!=ctor.Instance||ctor.Op!=IRFuncRef||ctor.Closure!=0||
    target.Closure!=0||target.Instance!=ctor.Instance||target.Receiver!=0||len(ctor.Places)!=0{return bad()}
 default:return bad()
 }
 return v,nil
}


func(a typedIRStockSearchReceipt)same(b typedIRStockSearchReceipt)bool{
 if !a.call.same(b.call)||a.caller!=b.caller||a.target!=b.target||a.nvar!=b.nvar||a.nExpr!=b.nExpr||a.predicate!=b.predicate||a.literal!=b.literal||
   a.n!=b.n||a.fn!=b.fn||a.nAt!=b.nAt||a.fnAt!=b.fnAt||a.captures!=b.captures||
   !reflect.DeepEqual(a.load,b.load)||!reflect.DeepEqual(a.ctor,b.ctor)||!reflect.DeepEqual(a.captureSlots,b.captureSlots)||
   !reflect.DeepEqual(a.captureSymbols,b.captureSymbols)||len(a.captureVars)!=len(b.captureVars){return false}
 for j,v:=range a.captureVars{if b.captureVars[j]!=v{return false}}
 if !a.sourceLen.same(b.sourceLen)||(a.nConstant==nil)!=(b.nConstant==nil){return false}
 return a.nConstant==nil||a.nConstant.Kind()==b.nConstant.Kind()&&constant.Compare(a.nConstant,token.EQL,b.nConstant)
}
func(q *typedIRStockSortIntsProvider) searchInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if q==nil||q.searchOrigin==nil||q.symbol(i.Symbol)!=q.searchOrigin{return "",false,nil}
 if q.stock==nil||!q.stock.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different final stock Search graph")}
 for _,site:=range q.searchSites[e.fn]{
  if site.call.block!=e.block||site.call.index!=e.instructionIndex||!reflect.DeepEqual(site.call.instruction,i){continue}
  now,err:=typedIRStockSearchSite(q.stock.bindings,e.fn,site.call.block,site.call.index,q.searchOrigin)
  if err!=nil{return "",true,err}
  if !site.same(now){return "",true,fmt.Errorf("different final checked stock Search sampled callback")}
  // Go 1.26.3 search.go Search: no monotonicity/purity assumption,
  // midpoint is unsigned shift of wrapping target-int addition.
  // Sample both already lowered Go operands before the actual loop.
  expr:=fmt.Sprintf("{ let _g_search_n: i64 = %s; let _g_search_pred = (%s).clone(); let mut _g_search_i: i64 = 0; let mut _g_search_j = _g_search_n; while _g_search_i < _g_search_j { let _g_search_h = ((_g_search_i.wrapping_add(_g_search_j) as u64) >> 1) as i64; if !_g_search_pred.call_or((_g_search_h,), crate::go_callable::nil_call) { _g_search_i = _g_search_h.wrapping_add(1); } else { _g_search_j = _g_search_h; } } _g_search_i }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
  code,err:=e.callableAssign(i,expr)
  return code,true,err
 }
 return "",true,fmt.Errorf("missing actual emitted stock Search site")
}
