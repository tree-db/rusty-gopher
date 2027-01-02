package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// The first ordinary sort.Slice family passes an actual lexical slice
// descriptor and an inline, generated Go callback. The callback can
// observe and mutate captures; the sorted backing is the separately
// evaluated first operand. No reflect, unsafe, or stored callable grant.
type typedIRStockSortSliceReceipt struct{
 caller,target *IRFunction
 call *typedIRCheckedExternalFunctionSite
 variable *types.Var
 ident *ast.Ident
 literal *ast.FuncLit
 slot IRSymbolID
 sample,boxed,fn IRValueID
 sampleAt,boxAt,fnAt typedIRStaticCallablePosition
 load,box,ctor IRInstr
 captureSlots []IRPlaceID
 captureSymbols []IRSymbolID
 captureVars []*types.Var
}

func typedIRStockSortSliceSignature(t types.Type)bool{
 if !typedIRStockSortPresent(t){return false}
 sig,ok:=t.(*types.Signature)
 if !ok||sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Params().Len()!=2||sig.Results().Len()!=0{return false}
 if !types.Identical(sig.Params().At(0).Type(),types.Universe.Lookup("any").Type()){return false}
 cb,ok:=sig.Params().At(1).Type().(*types.Signature)
 return ok&&cb!=nil&&cb.Recv()==nil&&!cb.Variadic()&&typedIRParamLen(cb.TypeParams())==0&&typedIRParamLen(cb.RecvTypeParams())==0&&cb.Params().Len()==2&&cb.Results().Len()==1&&types.Identical(cb.Params().At(0).Type(),types.Typ[types.Int])&&types.Identical(cb.Params().At(1).Type(),types.Typ[types.Int])&&types.Identical(cb.Results().At(0).Type(),types.Typ[types.Bool])
}

// The exact three sampled values may only be consumed at their actual
// physical box/call sites. The provider retains the pre-box Go descriptor
// solely for indexed swapping, while the ordinary box remains emitted.
func typedIRStockSortSliceSingleUse(f *IRFunction,id IRValueID,at typedIRStaticCallablePosition,arg int)bool{
 uses:=0
 for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
  for k,v:=range op.Inputs{if v==id{if bb.ID!=at.block||j!=at.index||k!=arg{return false};uses++}}
  if op.Callee==id{return false}
  for _,c:=range op.SelectCases{if c.Channel==id||c.Send==id{return false}}
 };for _,v:=range bb.Term.Inputs{if v==id{return false}}}
 for _,pl:=range f.Places[1:]{if pl.Base==id||pl.Index==id{return false}}
 return uses==1
}

func typedIRStockSortSliceSite(s *preparedTypedIRStock,f *IRFunction,block IRBlockID,index int,origin *types.Func)(typedIRStockSortSliceReceipt,error){
 var v typedIRStockSortSliceReceipt
 bad:=func()(typedIRStockSortSliceReceipt,error){
  if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return v,fmt.Errorf("missing actual ordinary stock sort.Slice site")}
  return v,irUnsupported(f.Blocks[block].Instrs[index].Span,"unproved original sort.Slice sampled slice/inline callback geometry")
 }
 if s==nil||s.program==nil||s.bindings==nil||s.bindings.Graph==nil||s.bindings.Program!=s.program||s.owner==nil||s.owner.program!=s.program||f==nil||block==0||int(block)>=len(f.Blocks)||index<3||index>=len(f.Blocks[block].Instrs)||origin==nil||origin.Pkg()==nil||origin.Pkg().Path()!="sort"||origin.Pkg().Scope().Lookup("Slice")!=origin||origin.Origin()!=origin||origin.Parent()!=origin.Pkg().Scope()||!typedIRStockSortSliceSignature(origin.Type()){return bad()}
 p,b:=s.program,s.bindings
 row:=f.Blocks[block].Instrs[index]
 if row.Symbol==0||int(row.Symbol)>=len(p.Symbols){return bad()}
 for _,tid:=range []IRTypeID{row.Type,p.Symbols[row.Symbol].Type}{
  if tid==0||int(tid)>=len(p.Types)||!typedIRStockSortPresent(p.Types[tid].Go){return bad()}
  for _,t:=range append(append([]IRTypeID(nil),p.Types[tid].Params...),p.Types[tid].Results...){if t==0||int(t)>=len(p.Types)||!typedIRStockSortPresent(p.Types[t].Go){return bad()}}
 }
 site,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,origin)
 if err!=nil||site==nil||site.source==nil||site.source.Info==nil||!typedIRStockSortSliceSignature(site.signature)||len(site.expression.Args)!=2||len(site.params)!=2||len(site.results)!=0||row.Op!=IRCall||len(row.Inputs)!=2||len(row.Results)!=0{return bad()}
 source:=site.source
 original:=source.typedIRStockOriginalCalls
 if original==nil||!original.matches(source,source.Type,typedIRStockOriginalSelectors()){return bad()}
 old,ok:=original.calls[site.expression];if !ok||old.call!=site.expression||old.origin!=origin{return bad()}
 sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
 if !ok||source.Info.Selections[sel]!=nil||source.Info.Uses[sel.Sel]!=origin{return bad()}
 qual,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return bad()}
 pkg,ok:=source.Info.Uses[qual].(*types.PkgName);if !ok||pkg.Imported()!=origin.Pkg()||!typedIRStockSortLiveBinding(source,qual,pkg){return bad()}
 id,ok:=ast.Unparen(site.expression.Args[0]).(*ast.Ident);if !ok{return bad()}
 literal,ok:=ast.Unparen(site.expression.Args[1]).(*ast.FuncLit);if !ok{return bad()}
 variable,ok:=source.Info.Uses[id].(*types.Var)
 if !ok||variable==nil||variable.Pkg()!=source.Type||variable.Parent()==source.Type.Scope()||!typedIRStockSortLiveBinding(source,id,variable){return bad()}
 sourceType:=source.Info.TypeOf(id);if !typedIRStockSortPresent(sourceType)||!typedIRStockSortPresent(variable.Type())||!types.Identical(sourceType,variable.Type()){return bad()}
 actual,err:=b.Graph.ActualType(f.Instance,sourceType)
 if err!=nil||!typedIRStockSortPresent(actual){return bad()}
 if _,ok:=types.Unalias(actual).(*types.Slice);!ok{return bad()}
 slot:=b.locals[f.Instance][variable]
 if slot==0||int(slot)>=len(p.Symbols){return bad()}
 boxed,fn:=row.Inputs[0],row.Inputs[1]
 box,boxAt,ok:=typedIRStockSearchProducer(f,boxed)
 ctor,fnAt,ok2:=typedIRStockSearchProducer(f,fn)
 if !ok||!ok2||len(box.Inputs)!=1||boxAt!=(typedIRStaticCallablePosition{block,index-1})||fnAt!=(typedIRStaticCallablePosition{block,index-2})||box.Type!=site.params[0]||f.Values[boxed].Type!=box.Type||f.Values[fn].Type!=site.params[1]||
 !reflect.DeepEqual(box,IRInstr{Op:IRBox,Type:site.params[0],Inputs:append([]IRValueID(nil),box.Inputs...),Results:[]IRValueID{boxed},Span:p.SpanNode(site.expression)}){return bad()}
 sample:=box.Inputs[0];load,sampleAt,ok:=typedIRStockSearchProducer(f,sample)
 if !ok||sampleAt!=(typedIRStaticCallablePosition{block,index-3})||len(load.Places)!=1{return bad()}
 typ:=f.Values[sample].Type
 physical,err:=irInterfaceValueType(p,f,sample)
 if err!=nil||!typedIRStockSortPresent(physical)||!types.Identical(physical,actual){return bad()}
 pid:=load.Places[0];sym:=p.Symbols[slot]
 if pid==0||int(pid)>=len(f.Places)||!reflect.DeepEqual(load,IRInstr{Op:IRLoad,Type:typ,Results:[]IRValueID{sample},Places:[]IRPlaceID{pid},Span:p.SpanNode(id)}){return bad()}
 pl:=f.Places[pid]
 if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=typ||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(id)||sym.ID!=slot||sym.Object!=variable||sym.Type!=typ||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package{return bad()}
 callAt:=typedIRStaticCallablePosition{block,index}
 if !typedIRStockSortSliceSingleUse(f,sample,boxAt,0)||!typedIRStockSortSliceSingleUse(f,boxed,callAt,0)||!typedIRStockSortSliceSingleUse(f,fn,callAt,1){return bad()}
 cb:=site.signature.Params().At(1).Type()
 ref,ok:=b.Graph.Resolve(f.Instance,literal)
 if !ok||!typedIRStockSortPresent(ref.Signature)||!types.Identical(ref.Signature,cb)||ctor.Span!=p.SpanNode(literal)||ctor.Type!=site.params[1]||
  ctor.Symbol==0||int(ctor.Symbol)>=len(p.Symbols)||ctor.Instance==0||ctor.Callee!=0||ctor.Receiver!=IRReceiverNone||
  ctor.DeclaringReceiver!=0||ctor.Token!=token.ILLEGAL||ctor.Constant!=nil||ctor.Index!=0||ctor.BoundMask!=0||
  len(ctor.CompositeKeys)!=0||len(ctor.SelectCases)!=0||ctor.SelectDefault||ctor.Spread||ctor.Ellipsis||
  len(ctor.Inputs)!=0||len(ctor.FieldPath)!=0{return bad()}
 target:=p.Function(ctor.Symbol)
 if !typedIRStaticCallableFamilyBody(b,target){return bad()}
 closure:=b.Graph.Closure(ctor.Closure)
 if ref.Kind!=typedIRClosureValue||ctor.Op!=IRMakeClosure||ctor.Closure==0||ref.Closure!=ctor.Closure||target.Closure!=ctor.Closure||ctor.Instance!=f.Instance||closure==nil||closure.Range!=nil||closure.Literal!=literal||closure.Parent!=f.Closure||closure.Instance!=f.Instance||closure.Package!=source||len(closure.Captures)!=len(target.Captures)||len(ctor.Places)!=len(target.Captures){return bad()}
 v=typedIRStockSortSliceReceipt{caller:f,target:target,call:site,variable:variable,ident:id,literal:literal,slot:slot,sample:sample,boxed:boxed,fn:fn,sampleAt:sampleAt,boxAt:boxAt,fnAt:fnAt,load:typedIRMethodSiteCloneInstruction(load),box:typedIRMethodSiteCloneInstruction(box),ctor:typedIRMethodSiteCloneInstruction(ctor),captureSlots:append([]IRPlaceID(nil),ctor.Places...),captureSymbols:append([]IRSymbolID(nil),target.Captures...)}
 for j,cp:=range ctor.Places{
  if cp==0||int(cp)>=len(f.Places){return bad()}
  pplace:=f.Places[cp];capt:=target.Captures[j]
  if capt==0||int(capt)>=len(p.Symbols)||pplace.ID!=cp||pplace.Kind!=IRPlaceSymbol||pplace.Symbol!=capt||pplace.Type!=p.Symbols[capt].Type||pplace.Parent!=0||pplace.Base!=0||pplace.Index!=0||len(pplace.Field)!=0||p.Symbols[capt].Object!=closure.Captures[j].Var||b.locals[f.Instance][closure.Captures[j].Var]!=capt{return bad()}
  v.captureVars=append(v.captureVars,closure.Captures[j].Var)
 }
 return v,nil
}

func(a typedIRStockSortSliceReceipt)same(b typedIRStockSortSliceReceipt)bool{
 if a.call==nil||b.call==nil||!a.call.same(b.call)||a.caller!=b.caller||a.target!=b.target||a.variable!=b.variable||a.ident!=b.ident||a.literal!=b.literal||a.slot!=b.slot||a.sample!=b.sample||a.boxed!=b.boxed||a.fn!=b.fn||a.sampleAt!=b.sampleAt||a.boxAt!=b.boxAt||a.fnAt!=b.fnAt||
 !reflect.DeepEqual(a.load,b.load)||!reflect.DeepEqual(a.box,b.box)||!reflect.DeepEqual(a.ctor,b.ctor)||!reflect.DeepEqual(a.captureSlots,b.captureSlots)||!reflect.DeepEqual(a.captureSymbols,b.captureSymbols)||len(a.captureVars)!=len(b.captureVars){return false}
 for j,variable:=range a.captureVars{if b.captureVars[j]!=variable{return false}}
 return true
}

func(q *typedIRStockSortIntsProvider)sliceInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if q==nil||q.sliceOrigin==nil||q.symbol(i.Symbol)!=q.sliceOrigin{return "",false,nil}
 if q.stock==nil||!q.stock.matches(e.p,e.interfaces)||!typedIRExternalCallableValueSynchronousProgram(e.p){return "",true,fmt.Errorf("different final stock sort.Slice transaction")}
 for _,old:=range q.sliceSites[e.fn]{
  if old.call==nil||old.call.block!=e.block||old.call.index!=e.instructionIndex||!reflect.DeepEqual(old.call.instruction,i){continue}
  current,err:=typedIRStockSortSliceSite(q.stock,e.fn,old.call.block,old.call.index,q.sliceOrigin)
  if err!=nil||!old.same(current)||!q.owns(old.call.source.Type,q.sliceOrigin.Pkg()){return "",true,fmt.Errorf("different final checked stock sort.Slice sampled descriptor/callback")}
  // Go evaluates the descriptor before the callback closure, and its
  // Swapper retains that backing even if the callback changes the lexical
  // source variable. No borrowed element survives a predicate call.
  expr:=fmt.Sprintf("{ let _g_sort_slice = (%s).clone(); let _g_sort_less = (%s).clone(); let _g_sort_len = _g_sort_slice.len(); crate::go_sort_interface::sort_interface(_g_sort_len, |a,b| _g_sort_less.call_or((a,b), crate::go_callable::nil_call), |a,b| { if a != b { let x = _g_sort_slice.get(a); let y = _g_sort_slice.get(b); _g_sort_slice.index_place(a).store(y); _g_sort_slice.index_place(b).store(x); } }); }",e.value(current.sample),e.value(current.fn))
  code,err:=e.callableAssign(i,expr)
  return code,true,err
 }
 return "",true,irUnsupported(i.Span,"missing sealed stock sort.Slice site")
}
