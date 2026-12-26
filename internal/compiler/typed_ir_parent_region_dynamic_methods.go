package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "sort"
)

type typedIRRegionDynamicEffects struct{
 edges map[typedIRParentRegionSite][]*IRFunction
 targets map[*IRFunction]bool
}

func typedIRRegionSortedTargets(set map[*IRFunction]bool)[]*IRFunction{
 out:=make([]*IRFunction,0,len(set));for f:=range set{out=append(out,f)}
 sort.Slice(out,func(i,j int)bool{return out[i].Symbol<out[j].Symbol})
 return out
}

// The existing, completed interface inventory owns the real method key,
// concrete nominal descriptor and translated concrete body. This phase
// only reads it. There is no new promotion, receiver adaptation, pointer
// receiver fault behavior, stock provider or dynamic callable formation.
func typedIRRegionDynamicValueMethod(b *typedIRInstanceBindings,q *typedIRInterfacePlanner,d *typedIRDynamicType,m typedIRMethodBinding,key typedIRMethodIdentity)(*IRFunction,bool){
 if b==nil||q==nil||d==nil||d.Go==nil||m.ID!=key.ID||m.Method==nil||m.Selection==nil||
    m.Signature==nil||!types.Identical(m.Signature,key.Signature)||m.SignatureID!=key.SignatureID||
    !typedIRRegionImmediateMethodData(d.Go){return nil,false}
 p:=b.Program
 if _,pointer:=types.Unalias(d.Go).Underlying().(*types.Pointer);pointer{return nil,false}
 if m.Selection.Kind()!=types.MethodVal||len(m.Index)!=1||m.Indirect||m.Selection.Indirect()||
    !types.Identical(m.Receiver,d.Go)||!types.Identical(m.Selection.Recv(),d.Go)||
    types.Id(m.Method.Pkg(),m.Method.Name())!=key.IDName{return nil,false}
 actual:=types.NewMethodSet(d.Go).Lookup(m.Method.Pkg(),m.Method.Name())
 if actual==nil||actual.Kind()!=types.MethodVal||actual.Indirect()||
    len(actual.Index())!=1||actual.Index()[0]!=m.Index[0]||
    !typedIRSameMethodSitePath(actual.Index(),m.Selection.Index())||
    !types.Identical(typedIRSignatureWithoutReceiver(actual.Type()),key.Signature){return nil,false}
 method,ok:=actual.Obj().(*types.Func);if !ok||method.Origin()!=m.Method.Origin(){return nil,false}
 root,declaring,fields,dynamic,err:=typedIRRootForSelection(m.Selection)
 if err!=nil||dynamic||len(fields)!=0||root.Func==nil||!types.Identical(declaring,d.Go){return nil,false}
 symbol:=q.methodSymbols[m.Selection]
 target:=p.Function(symbol)
 if target==nil||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||target.Package!=1||
    !typedIRStaticCallableFamilyBody(b,target)||target.Closure!=0||len(target.Captures)+len(target.CapturedCells)!=0{return nil,false}
 inst:=b.Graph.Instance(target.Instance)
 if inst==nil||inst.Origin!=root.Func||!typedIRSameArgs(inst.Args,root.TypeArgs)||inst.Signature==nil||
    inst.Signature.Recv()==nil||!types.Identical(inst.Signature.Recv().Type(),d.Go)||
    !types.Identical(typedIRSignatureWithoutReceiver(inst.Signature),key.Signature)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),d.Go){return nil,false}
 for _,tuple:=range []*types.Tuple{key.Signature.Params(),key.Signature.Results()}{
  for j:=0;j<tuple.Len();j++{if !typedIRRegionImmediateMethodData(tuple.At(j).Type()){return nil,false}}
 }
 return target,true
}

// Recover the actual source-selected direct runtime interface method,
// its exact receiver producer and finite nonnil concrete origin row.
// A top row, remembered type name or unrelated identical signature is
// not a target proof. This first scope does not grant retained method
// values, a nil-interface invocation, unknown projection or an external
// dynamic producer.
func typedIRRegionDynamicCall(b *typedIRInstanceBindings,q *typedIRInterfacePlanner,o *typedIRParentDynamicOrigins,local *typedIRRegionLocalNonnil,f *IRFunction,i IRInstr,keys map[typedIRMethodID]typedIRMethodIdentity)(typedIRMethodID,map[IRTypeID]bool,bool){
 return typedIRRegionDynamicCallWithFileIndex(b,q,o,local,f,i,keys,nil)
}

func typedIRRegionDynamicCallWithFileIndex(b *typedIRInstanceBindings,q *typedIRInterfacePlanner,o *typedIRParentDynamicOrigins,local *typedIRRegionLocalNonnil,f *IRFunction,i IRInstr,keys map[typedIRMethodID]typedIRMethodIdentity,files *typedIRRecursiveMethodFileIndex)(typedIRMethodID,map[IRTypeID]bool,bool){
 fail:=func()(typedIRMethodID,map[IRTypeID]bool,bool){return 0,nil,false}
 if b==nil||q==nil||o==nil||f==nil||i.Op!=IRCallInterface||i.Receiver!=IRReceiverInterface||
    i.Symbol==0||i.Callee!=0||i.Instance!=0||i.Closure!=0||i.DeclaringReceiver!=0||
    len(i.Inputs)==0||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.SelectCases)!=0||
    i.Spread||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0{return fail()}
 p:=b.Program
 expr,src,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes},files)
 if !ok||src==nil||src.Info==nil{return fail()}
 call:=expr.(*ast.CallExpr)
 if call.Ellipsis.IsValid()!=i.Ellipsis{return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail()}
 checked:=src.Info.Selections[sel]
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
 if checked==nil||checked.Kind()!=types.MethodVal||!ok||ref.Kind!=typedIRBoundMethod||
    !ref.DynamicInterface||ref.ReceiverMode!=typedIRInterfaceReceiver||ref.Selection!=checked||ref.ReceiverBase!=sel.X||
    ref.Origin==nil||ref.Signature==nil||len(ref.ReceiverPath)!=0{return fail()}
 method,err:=irInterfaceMethodObject(p,i.Symbol)
 if err!=nil||method!=ref.Origin{return fail()}
 recv,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil||recv==nil{return fail()}
 actualRecv:=src.Info.TypeOf(sel.X);if actualRecv==nil{return fail()}
 actualRecv,err=b.Graph.ActualType(f.Instance,actualRecv)
 if err!=nil||!types.Identical(actualRecv,recv)||!types.Identical(ref.ReceiverType,recv){return fail()}
 iface,ok:=typedIRRuntimeInterface(recv);if !ok||iface.NumMethods()==0{return fail()}
 selected:=types.NewMethodSet(recv).Lookup(method.Pkg(),method.Name())
 if selected==nil||!types.Identical(typedIRSignatureWithoutReceiver(selected.Type()),ref.Signature){return fail()}
 selectedMethod,ok:=selected.Obj().(*types.Func)
 if !ok||selectedMethod.Origin()!=method.Origin(){return fail()}
 sig:=ref.Signature
 if !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig)||i.Ellipsis&&!sig.Variadic()||
    len(i.Inputs)!=sig.Params().Len()+1||len(i.Results)!=0&&len(i.Results)!=sig.Results().Len(){return fail()}
 for j,v:=range i.Inputs[1:]{t,e:=irInterfaceValueType(p,f,v);if e!=nil||!types.Identical(t,sig.Params().At(j).Type())||!typedIRRegionImmediateMethodData(t){return fail()}}
 for j,v:=range i.Results{t,e:=irInterfaceValueType(p,f,v);if e!=nil||!types.Identical(t,sig.Results().At(j).Type())||!typedIRRegionImmediateMethodData(t){return fail()}}
 var key typedIRMethodID
 for id,k:=range keys{
  if k.IDName==types.Id(method.Pkg(),method.Name())&&types.Identical(k.Signature,sig){
   if key!=0{return fail()};key=id
  }
 }
 if key==0||!q.demanded[key]{return fail()}
 node:=o.node(f,i.Inputs[0]);row:=o.rows[node]
 if row==nil||row.top||!types.Identical(row.goType,recv)||len(row.tags)==0{return fail()}
 prod,ok:=o.producer[node]
 if !ok||len(prod.Results)!=1||prod.Results[0]!=i.Inputs[0]{return fail()}
 // A true local whole-slot load has a separate actual CFG must-nonnil
 // proof. For all other checked source producers keep the original
 // direct chooser/box/rebox restriction and finite nonnil origin.
 if prod.Op==IRLoad{
  if !local.receiver(f,src,sel.X,i.Inputs[0],prod){return fail()}
 }else{
  if row.tags[0]||prod.Span!=p.SpanNode(sel.X)&&prod.Span!=p.SpanNode(ast.Unparen(sel.X)){return fail()}
  switch prod.Op{
  case IRCall:if _,ok:=typedIRRegionDirectTarget(b,f,prod);!ok{return fail()}
  case IRBox,IRConvert:
  default:return fail()
  }
 }
 // Keep the entire original concrete may-tag set. A certified local
 // header load can remove only nil, never infer a narrower concrete
 // type or donate ownership from a different receiver.
 tags:=map[IRTypeID]bool{}
 for id,on:=range row.tags{
  if !on{return fail()}
  if id==0{continue}
  if o.boxed[id]==nil||!types.AssignableTo(o.boxed[id].Go,recv){return fail()}
  tags[id]=true
 }
 if len(tags)==0{return fail()}
 return key,tags,true
}

func prepareTypedIRRegionDynamicEffects(b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRRegionDynamicEffects,bool){
 fail:=func()(*typedIRRegionDynamicEffects,bool){return nil,false}
 if b==nil||q==nil||b.Program==nil||q.program!=b.Program||q.inventoryPending||q.familyBindings!=b{return fail()}
 plan:=&typedIRRegionDynamicEffects{edges:map[typedIRParentRegionSite][]*IRFunction{},targets:map[*IRFunction]bool{}}
 hasDemand:=false;for _,v:=range q.demanded{hasDemand=hasDemand||v}
 if !hasDemand{return plan,true}
 p:=b.Program
 if len(q.fmtNestedMethods)!=0||len(q.nativeStringReaderMethods)!=0||len(q.nativeNumErrorMethods)!=0||len(q.standardUses)!=0{return fail()}
 o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{return fail()}
 local:=newTypedIRRegionLocalNonnil(b,o);if local==nil{return fail()}
 keys:=map[typedIRMethodID]typedIRMethodIdentity{}
 for j,k:=range q.methods{
  if k.ID!=typedIRMethodID(j+1)||k.Signature==nil||k.SignatureID==0||int(k.SignatureID)>=len(p.Types)||
     !typedIRMethodSiteIdentical(p.Types[k.SignatureID].Go,k.Signature){return fail()}
  keys[k.ID]=k
 }
 for id,v:=range q.demanded{if v&&keys[id].ID!=id{return fail()}}
 byTag:=map[IRTypeID]map[typedIRMethodID]*IRFunction{}
 bound:=map[*types.Selection]bool{}
 for id,d:=range o.boxed{
  // Rejoin all actual demanded selections of the concrete Go method
  // set, not only the recorded adapter rows that happen to be present.
  expected:=map[typedIRMethodID]bool{}
  set:=types.NewMethodSet(d.Go)
  for j:=0;j<set.Len();j++{
   selected:=set.At(j);fn,ok:=selected.Obj().(*types.Func);if !ok{return fail()}
   sig:=typedIRSignatureWithoutReceiver(selected.Type())
   for key,k:=range keys{
    if !q.demanded[key]||k.IDName!=types.Id(fn.Pkg(),fn.Name())||!types.Identical(k.Signature,sig){continue}
    if expected[key]{return fail()};expected[key]=true
   }
  }
  for _,m:=range d.Methods{
   if !q.demanded[m.ID]{continue}
   if !expected[m.ID]{return fail()};delete(expected,m.ID)
   target,ok:=typedIRRegionDynamicValueMethod(b,q,d,m,keys[m.ID])
   if !ok||bound[m.Selection]{return fail()}
   if byTag[id]==nil{byTag[id]=map[typedIRMethodID]*IRFunction{}}
   if byTag[id][m.ID]!=nil{return fail()}
   byTag[id][m.ID]=target;bound[m.Selection]=true;plan.targets[target]=true
  }
  if len(expected)!=0{return fail()}
 }
 if len(bound)!=len(q.methodSymbols){return fail()}
 for selection:=range q.methodSymbols{if !bound[selection]{return fail()}}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 actualDemand:=map[typedIRMethodID]bool{}
 actualBoxes:=map[IRTypeID]bool{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  site:=typedIRParentRegionSite{f,block.ID,j}
  set:=map[*IRFunction]bool{}
  switch i.Op{
  case IRCallInterface:
   key,tags,ok:=typedIRRegionDynamicCallWithFileIndex(b,q,o,local,f,i,keys,files)
   if !ok{return fail()}
   actualDemand[key]=true
   for id:=range tags{target:=byTag[id][key];if target==nil{return fail()};set[target]=true}
  case IRBox:
   // Every concrete box of every demand-bearing descriptor binds the
   // adapters emitted by the ordinary BoxBuilder, even when a
   // particular invocation has a smaller possible dynamic tag set.
   if len(i.Inputs)!=1||len(i.Results)!=1{return fail()}
   source,e:=irInterfaceValueType(p,f,i.Inputs[0]);dst,e2:=irInterfaceValueType(p,f,i.Results[0])
   if e!=nil||e2!=nil||source==nil||dst==nil{return fail()}
   node:=o.node(f,i.Results[0])
   id:=o.concreteBoxes[node]
   if id==0{
    // Nil and verified interface reboxes do not create a concrete
    // dynamic descriptor. A concrete box must have the actual origin
    // producer's unique checked canonical tag, not a guessed type.
    if _,iface:=typedIRRuntimeInterface(source);iface||types.Identical(source,types.Typ[types.UntypedNil]){continue}
    return fail()
   }
   d:=o.boxed[id];if d==nil||!types.Identical(d.Go,types.Default(source)){return fail()}
   if len(byTag[id])==0{continue}
   row:=o.rows[node]
   if row==nil||row.top||len(row.tags)!=1||!row.tags[id]||!types.Identical(dst,row.goType)||
      len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
      len(i.FieldPath)!=0||len(i.SelectCases)!=0||len(i.CompositeKeys)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||
      i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||i.Type!=f.Values[i.Results[0]].Type||
      !types.AssignableTo(source,dst)||!reflect.DeepEqual(o.producer[node],i){return fail()}
   actualBoxes[id]=true
   for _,target:=range byTag[id]{set[target]=true}
  default:continue
  }
  if len(set)==0{return fail()}
  plan.edges[site]=typedIRRegionSortedTargets(set)
 }}}
 for id,v:=range q.demanded{if v&&!actualDemand[id]{return fail()}}
 for id:=range byTag{if !actualBoxes[id]{return fail()}}
 return plan,true
}
