package compiler

import (
 _ "embed"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

//go:embed runtime/typed_ir_sort_interface.rs
var typedIRStockSortInterfaceRuntime []byte

// Direct ordinary sort.Sort: canonical source, one evaluated concrete
// interface box, and exact ordinary dynamic method demand. The stock
// provider never detaches values or assumes effects/purity of Less/Swap.
type typedIRStockSortInterfaceReceipt struct {
 call *typedIRCheckedExternalFunctionSite
 original *typedIRStockOriginalCalls
 argument ast.Expr
 variable *types.Var
 concrete types.Type
 box,sample IRInstr
 boxAt,sampleAt typedIRStaticCallablePosition
 place IRPlace
 dynamic IRTypeID
 methods [3]*types.Func
 keys [3]typedIRMethodID
}

func typedIRStockSortInterfaceABI(origin *types.Func)(types.Type,[3]*types.Func,bool){
 var methods [3]*types.Func
 fail:=func()(types.Type,[3]*types.Func,bool){return nil,methods,false}
 if origin==nil||origin.Origin()!=origin||origin.Pkg()==nil||(origin.Name()!="Sort"&&origin.Name()!="Stable")||origin.Parent()!=origin.Pkg().Scope()||origin.Pkg().Path()!="sort"||origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail()}
 owner,_:=origin.Pkg().Scope().Lookup("Interface").(*types.TypeName)
 if owner==nil||owner.Pkg()!=origin.Pkg()||!typedIRStockSortPresent(owner.Type()){return fail()}
 target:=owner.Type()
 it,_:=target.Underlying().(*types.Interface)
 sig,_:=origin.Type().(*types.Signature)
 if it==nil||sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Params().Len()!=1||sig.Results().Len()!=0||!types.Identical(sig.Params().At(0).Type(),target)||it.Complete().NumMethods()!=3{return fail()}
 for i,name:=range []string{"Len","Less","Swap"}{
  sel:=types.NewMethodSet(target).Lookup(nil,name);if sel==nil{return fail()}
  method,_:=sel.Obj().(*types.Func);if method==nil||method.Pkg()!=origin.Pkg(){return fail()}
  signature:=typedIRSignatureWithoutReceiver(sel.Type());if signature==nil||signature.Variadic()||typedIRParamLen(signature.TypeParams())!=0||typedIRParamLen(signature.RecvTypeParams())!=0{return fail()}
  params,results:=2,1
  switch i{case 0:params=0;case 2:results=0}
  if signature.Params().Len()!=params||signature.Results().Len()!=results{return fail()}
  for k:=0;k<params;k++{if !types.Identical(signature.Params().At(k).Type(),types.Typ[types.Int]){return fail()}}
  if i==0&&!types.Identical(signature.Results().At(0).Type(),types.Typ[types.Int])||i==1&&!types.Identical(signature.Results().At(0).Type(),types.Typ[types.Bool]){return fail()}
  methods[i]=method
 }
 return target,methods,true
}

func typedIRStockSortInterfaceSite(s *preparedTypedIRStock,f *IRFunction,block IRBlockID,index int,origin *types.Func)(typedIRStockSortInterfaceReceipt,error){
 var r typedIRStockSortInterfaceReceipt
 fail:=func()(typedIRStockSortInterfaceReceipt,error){
  if f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return r,fmt.Errorf("missing actual ordinary stock Sort interface site")}
  return r,irUnsupported(f.Blocks[block].Instrs[index].Span,"unproved actual direct Sort interface source/receiver geometry")
 }
 if s==nil||s.program==nil||s.bindings==nil||s.owner==nil||s.bindings.Program!=s.program||s.owner.program!=s.program||s.bindings.Graph==nil||f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return fail()}
 target,canonical,ok:=typedIRStockSortInterfaceABI(origin);if !ok{return fail()}
 p,b:=s.program,s.bindings
 site,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,origin);if err!=nil||site==nil||site.source==nil||site.source.Info==nil||len(site.expression.Args)!=1||len(site.params)!=1||len(site.results)!=0{return fail()}
 source:=site.source
 original:=source.typedIRStockOriginalCalls
 if original==nil||!original.matches(source,source.Type,typedIRStockOriginalSelectors()){return fail()}
 row,ok:=original.calls[site.expression];if !ok||row.origin!=origin||row.call!=site.expression{return fail()}
 op:=site.instruction
 if op.Op!=IRCall||len(op.Inputs)!=1||len(op.Results)!=0{return fail()}
 physical:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||!typedIRStockSortPresent(p.Types[id].Go){return nil};return p.Types[id].Go}
 actual:=func(e ast.Expr)types.Type{t:=source.Info.TypeOf(ast.Unparen(e));if !typedIRStockSortPresent(t){return nil};out,err:=b.Graph.ActualType(f.Instance,t);if err!=nil||!typedIRStockSortPresent(out){return nil};return out}
 sameType:=func(a,b types.Type)bool{return typedIRStockSortPresent(a)&&typedIRStockSortPresent(b)&&types.Identical(a,b)}
 arg:=ast.Unparen(site.expression.Args[0]);concrete:=actual(arg)
 if !typedIRStockSortPresent(concrete)||!sameType(physical(site.params[0]),target)||!types.AssignableTo(concrete,target){return fail()}
 // First physical receiver families: an ordinary named-slice value or a
 // pointer to a named struct, passed as a direct lexical value/address.
 switch t:=types.Unalias(concrete).(type){
 case *types.Named:
  if _,ok:=t.Underlying().(*types.Slice);!ok{return fail()}
 case *types.Pointer:
  n,ok:=types.Unalias(t.Elem()).(*types.Named);if !ok{return fail()}
  if _,ok:=n.Underlying().(*types.Struct);!ok{return fail()}
 default:return fail()
 }
 boxed:=op.Inputs[0];box,boxAt,ok:=typedIRStockSearchProducer(f,boxed)
 if !ok||boxAt.block!=block||boxAt.index+1!=index||box.Type!=site.params[0]||f.Values[boxed].Type!=box.Type||len(box.Inputs)!=1||
   !reflect.DeepEqual(box,IRInstr{Op:IRBox,Type:site.params[0],Inputs:append([]IRValueID(nil),box.Inputs...),Results:[]IRValueID{boxed},Span:p.SpanNode(site.expression)}){return fail()}
 sampleID:=box.Inputs[0];sample,sampleAt,ok:=typedIRStockSearchProducer(f,sampleID)
 if !ok||!typedIRStaticCallableDominates(f,sampleAt,boxAt)||!sameType(physical(sample.Type),concrete)||f.Values[sampleID].Type!=sample.Type||len(sample.Places)!=1{return fail()}
 var id *ast.Ident;var wantOp IROp
 switch x:=arg.(type){
 case *ast.Ident:id=x;wantOp=IRLoad
 case *ast.UnaryExpr:if x.Op!=token.AND{return fail()};id,_=ast.Unparen(x.X).(*ast.Ident);wantOp=IRAddress
 default:return fail()
 }
 if id==nil{return fail()}
 variable,_:=source.Info.Uses[id].(*types.Var)
 if variable==nil||variable.Pkg()==nil||!typedIRStockSortLiveBinding(source,id,variable){return fail()}
 desired:=actual(id);if !typedIRStockSortPresent(desired){return fail()}
 if wantOp==IRLoad&&!sameType(desired,concrete){return fail()}
 if wantOp==IRAddress{ptr,ok:=types.Unalias(concrete).(*types.Pointer);if !ok||!sameType(ptr.Elem(),desired){return fail()}}
 if !reflect.DeepEqual(sample,IRInstr{Op:wantOp,Type:sample.Type,Places:append([]IRPlaceID(nil),sample.Places...),Results:[]IRValueID{sampleID},Span:p.SpanNode(arg)}){return fail()}
 global:=variable.Parent()==variable.Pkg().Scope()
 slot:=b.locals[f.Instance][variable];owner:=f.Package
 if global{slot=p.symbolIDs[variable];owner=p.packageIDs[variable.Pkg()]}else if variable.Pkg()!=source.Type{return fail()}
 placeID:=sample.Places[0]
 if slot==0||int(slot)>=len(p.Symbols)||owner==0||placeID==0||int(placeID)>=len(f.Places){return fail()}
 sym:=p.Symbols[slot];pl:=f.Places[placeID]
 if sym.ID!=slot||sym.Kind!=IRSymbolVar||sym.Object!=variable||sym.Package!=owner||sym.External||sym.Global!=global||
  pl.ID!=placeID||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(id)||!sameType(physical(pl.Type),desired){return fail()}
 // This box is the evaluated one direct call operand, not a detached
 // receiver or a retained/mutated arbitrary interface value.
 uses:=0
 for _,bb:=range f.Blocks[1:]{for j,x:=range bb.Instrs{
  if x.Callee==boxed{return fail()}
  for k,v:=range x.Inputs{if v==boxed{if bb.ID!=block||j!=index||k!=0{return fail()};uses++}}
  for _,c:=range x.SelectCases{if c.Channel==boxed||c.Send==boxed{return fail()}}
 };for _,v:=range bb.Term.Inputs{if v==boxed{return fail()}}}
 for _,place:=range f.Places{if place.Base==boxed||place.Index==boxed{return fail()}}
 if uses!=1{return fail()}
 // Existing ordinary interface inventory is the one dynamic receiver
 // owner. Demand canonical methods only after exact source/physical
 // proof. Existing ordinary graph fixed-point adds their real bodies.
 if !s.owner.boxed[sample.Type]{return fail()}
 plan,err:=s.owner.Box(concrete,target);if err!=nil||plan==nil||plan.Dynamic==nil||plan.Dynamic.ID!=sample.Type||plan.Nil||plan.ReuseDynamic||len(plan.Required)!=3{return fail()}
 r=typedIRStockSortInterfaceReceipt{call:site,original:original,argument:arg,variable:variable,concrete:concrete,box:typedIRMethodSiteCloneInstruction(box),sample:typedIRMethodSiteCloneInstruction(sample),boxAt:boxAt,sampleAt:sampleAt,place:pl,dynamic:plan.Dynamic.ID}
 for i,canonicalMethod:=range canonical{
  selectMethod:=types.NewMethodSet(concrete).Lookup(nil,canonicalMethod.Name());if selectMethod==nil||len(selectMethod.Index())!=1{return fail()}
  method,_:=selectMethod.Obj().(*types.Func);if method==nil||method.Pkg()!=source.Type||method.Origin()!=method{return fail()}
  invocation,err:=s.owner.MethodFor(target,canonicalMethod);if err!=nil||invocation==nil||invocation.Method==0{return fail()}
  found:=0
  for _,m:=range plan.Dynamic.Methods{if m.ID==invocation.Method&&m.Selection!=nil&&m.Selection.Obj()==method&&len(m.Selection.Index())==1{found++}}
  if found!=1{return fail()}
  r.methods[i]=method;r.keys[i]=invocation.Method
 }
 return r,nil
}

func(a typedIRStockSortInterfaceReceipt)same(b typedIRStockSortInterfaceReceipt)bool{
 return a.call!=nil&&a.call.same(b.call)&&a.original==b.original&&a.argument==b.argument&&a.variable==b.variable&&a.concrete==b.concrete&&
  reflect.DeepEqual(a.box,b.box)&&reflect.DeepEqual(a.sample,b.sample)&&a.boxAt==b.boxAt&&a.sampleAt==b.sampleAt&&reflect.DeepEqual(a.place,b.place)&&a.dynamic==b.dynamic&&a.methods==b.methods&&a.keys==b.keys
}

func(a typedIRStockSortInterfaceReceipt)finalMethods(q *typedIRInterfacePlanner)bool{
 if q==nil||q.program==nil||q.inventoryPending||q.methodSymbols==nil||a.dynamic==0{return false}
 var d *typedIRDynamicType;for _,row:=range q.dynamic{if row!=nil&&row.ID==a.dynamic{if d!=nil{return false};d=row}}
 if d==nil||!types.Identical(d.Go,a.concrete)||!q.boxed[d.ID]{return false}
 for j,key:=range a.keys{
  found:=0
  for _,m:=range d.Methods{
   if m.ID!=key||m.Selection==nil||m.Selection.Obj()!=a.methods[j]{continue}
   id:=q.methodSymbols[m.Selection]
   if id==0||int(id)>=len(q.program.Symbols)||q.program.Symbols[id].Object!=a.methods[j]{return false}
   f:=q.program.Function(id);if f==nil||f.Symbol!=id||f.Receiver==0||f.Entry==0{return false}
   found++
  }
  if found!=1||!q.demanded[key]{return false}
 }
 return true
}

func(q *typedIRStockSortIntsProvider)sortInterfaceInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if q==nil{return "",false,nil}
 origin:=q.interfaceCallOrigin(q.symbol(i.Symbol));if origin==nil{return "",false,nil}
 if !q.stock.matches(e.p,e.interfaces)||!typedIRExternalCallableValueSynchronousProgram(e.p){return "",true,fmt.Errorf("different final ordinary Sort interface transaction")}
 for _,old:=range q.interfaceSites[e.fn]{
  if old.call==nil||!reflect.DeepEqual(old.call.instruction,i){continue}
  current,err:=typedIRStockSortInterfaceSite(q.stock,e.fn,old.call.block,old.call.index,origin)
  if err!=nil||!old.same(current)||!current.finalMethods(e.interfaces)||!q.owns(old.call.source.Type,origin.Pkg()){return "",true,fmt.Errorf("different final checked Sort interface receiver/method receipt")}
  kernel:="crate::go_sort_interface::sort_interface"
  if origin.Name()=="Stable"{kernel="crate::go_sort_stable_interface::stable_interface"}
  expr:=fmt.Sprintf("{ let _g_sort_data = (%s).clone(); let _g_sort_len = _g_sort_data.bind_method::<(),i64>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call(()); %s(_g_sort_len, |a,b| _g_sort_data.bind_method::<(i64,i64),bool>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call((a,b)), |a,b| _g_sort_data.bind_method::<(i64,i64),()>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call((a,b))); }",e.value(i.Inputs[0]),current.keys[0],kernel,current.keys[1],current.keys[2])
  code,err:=e.callableAssign(i,expr)
  return code,true,err
 }
 return "",true,irUnsupported(i.Span,"missing sealed stock Sort interface site")
}
