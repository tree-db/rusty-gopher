package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// A captured ordinary empty-interface carrier may preserve the exact
// identity of a closed methodless named scalar. This does not authorize
// method dispatch, general interface ownership or a new descriptor row.
// The existing capture and assertion proofs still own all effects.
func typedIRRecoverCapturedScalar(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,t types.Type,boxed bool)bool{
 if typedIRRecoverTransparentScalar(t){return true}
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
    f==nil||p.Function(f.Symbol)!=f||t==nil||len(q.demanded)!=0{return false}
 n,ok:=types.Unalias(t).(*types.Named)
 if !ok||n==nil||n.Origin()!=n||n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return false}
 methodless:=n.NumMethods()==0&&types.NewMethodSet(n).Len()==0&&types.NewMethodSet(types.NewPointer(n)).Len()==0
 basic,ok:=n.Underlying().(*types.Basic)
 if !ok||!typedIRRecoverTransparentScalar(basic){return false}
 source:=p.SourcePackage(f.Package)
 obj:=n.Obj()
 if source==nil||source.Type==nil||source.Info==nil||!source.Type.Complete()||obj==nil||obj.IsAlias()||
    obj.Pkg()!=source.Type||obj.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(obj.Name())!=obj||
    !typedIRRecoverTransparentSame(obj.Type(),n){return false}
 declarations:=0
 for _,file:=range source.Files{
  if file==nil{return false}
  for _,decl:=range file.Decls{
   gen,ok:=decl.(*ast.GenDecl)
   if !ok||gen.Tok!=token.TYPE{continue}
   for _,spec:=range gen.Specs{
    ts,ok:=spec.(*ast.TypeSpec)
    if !ok||ts.Name==nil||source.Info.Defs[ts.Name]!=obj{continue}
    if ts.Assign.IsValid()||ts.TypeParams!=nil&&ts.TypeParams.NumFields()!=0||ts.Type==nil{return false}
    id,ok:=ast.Unparen(ts.Type).(*ast.Ident)
    if !ok||id==nil{return false}
    tv,known:=source.Info.Types[id]
    // This first carrier supports a direct predeclared scalar definition,
    // not a same-underlying replacement of its actual checked type name.
    typeObj,ok:=source.Info.Uses[id].(*types.TypeName)
    if !ok||typeObj==nil||types.Universe.Lookup(id.Name)!=typeObj||!known||!tv.IsType()||
       !typedIRRecoverTransparentSame(typeObj.Type(),tv.Type)||!typedIRRecoverTransparentSame(tv.Type,basic){return false}
    declarations++
   }
  }
 }
 if declarations!=1{return false}
 name,ok:=typedIRRecoverInterfaceTypeName(n)
 if !ok{return false}
 var d *typedIRDynamicType
 for _,candidate:=range q.dynamic{
  if candidate!=nil&&typedIRRecoverTransparentSame(candidate.Go,n){
   if d!=nil{return false};d=candidate
  }
 }
 if d==nil||d.ID==0||int(d.ID)>=len(p.Types)||d.Name!=name||
    !d.Comparable||!types.Comparable(n)||boxed&&!q.boxed[d.ID]{return false}
 if methodless{if len(d.Methods)!=0{return false}}else if !typedIRRecoverCapturedDormantMethods(p,q,source,n,d){return false}
 for _,candidate:=range q.dynamic{
  if candidate!=nil&&candidate.ID==d.ID&&candidate!=d{return false}
 }
 row:=p.Types[d.ID]
 if row.ID!=d.ID||row.Kind!=IRTypeNamed||!typedIRRecoverTransparentSame(row.Go,n)||
    row.Underlying==0||int(row.Underlying)>=len(p.Types){return false}
 under:=p.Types[row.Underlying]
 if under.ID!=row.Underlying||under.Kind!=IRTypeBasic||under.Basic!=basic.Kind()||
    !typedIRRecoverTransparentSame(under.Go,basic){return false}
 count:=0
 for _,other:=range p.Types{
  if typedIRRecoverTransparentSame(other.Go,n){if other.ID!=d.ID{return false};count++}
 }
 return count==1
}


// A complete nominal method roster may be retained as identity data;
// this does not grant a method body, a dynamic call or method dispatch.
func typedIRRecoverCapturedDormantMethods(p *IRProgram,q *typedIRInterfacePlanner,source *Package,n *types.Named,d *typedIRDynamicType)bool{
 if p==nil||q==nil||source==nil||source.Info==nil||source.Type==nil||n==nil||d==nil||
    n.NumMethods()==0||!typedIRRecoverCapturedNoActiveMethods(p,q){return false}
 set:=types.NewMethodSet(n);pointer:=types.NewMethodSet(types.NewPointer(n))
 if set.Len()!=n.NumMethods()||pointer.Len()!=set.Len()||len(d.Methods)!=set.Len(){return false}
 seen:=map[*types.Func]bool{}
 for k:=0;k<set.Len();k++{
  sel:=set.At(k);fn,ok:=sel.Obj().(*types.Func)
  if !ok||fn==nil||seen[fn]||fn.Pkg()!=source.Type||sel.Kind()!=types.MethodVal||
     !typedIRRecoverTransparentSame(sel.Recv(),n)||sel.Indirect(){return false}
  seen[fn]=true
  index:=sel.Index()
  if len(index)!=1||index[0]<0||index[0]>=n.NumMethods()||n.Method(index[0])!=fn{return false}
  pc:=0
  for j:=0;j<pointer.Len();j++{if pointer.At(j).Obj()==fn{pc++}}
  if pc!=1{return false}
  var binding *typedIRMethodBinding
  for j:=range d.Methods{m:=&d.Methods[j];if m.Method==fn{if binding!=nil{return false};binding=m}}
  if binding==nil||binding.ID==0||binding.Selection==nil||binding.Selection.Obj()!=fn||
     binding.Selection.Kind()!=sel.Kind()||!typedIRRecoverTransparentSame(binding.Selection.Recv(),sel.Recv())||
     !typedIRRecoverTransparentSame(binding.Selection.Type(),sel.Type())||
     !reflect.DeepEqual(binding.Selection.Index(),index)||!reflect.DeepEqual(binding.Index,index)||
     binding.Selection.Indirect()!=sel.Indirect()||binding.Indirect!=sel.Indirect()||q.demanded[binding.ID]||
     q.methodSymbols[binding.Selection]!=0||q.fmtNestedMethods[d.ID]!=0{return false}
  declared,ok:=fn.Type().(*types.Signature)
  if !ok||declared==nil||declared.Recv()==nil||declared.TypeParams().Len()!=0||declared.RecvTypeParams().Len()!=0||
     !typedIRRecoverTransparentSame(declared.Recv().Type(),n)||!typedIRRecoverTransparentSame(binding.Receiver,n){return false}
  declarations:=0
  for _,file:=range source.Files{
   if file==nil{return false}
   for _,raw:=range file.Decls{
    fd,ok:=raw.(*ast.FuncDecl)
    if !ok||fd.Name==nil||source.Info.Defs[fd.Name]!=fn{continue}
    if fd.Name.Name!=fn.Name()||!fd.Name.Pos().IsValid()||fd.Name.Pos()!=fn.Pos()||
       fd.Recv==nil||len(fd.Recv.List)!=1{return false}
    receiver,ok:=ast.Unparen(fd.Recv.List[0].Type).(*ast.Ident)
    if !ok||receiver==nil||receiver.Name!=n.Obj().Name()||!receiver.Pos().IsValid()||source.Info.Uses[receiver]!=n.Obj(){return false}
    tv,known:=source.Info.Types[receiver]
    if !known||!tv.IsType()||!typedIRRecoverTransparentSame(tv.Type,n){return false}
    declarations++
   }
  }
  if declarations!=1{return false}
  signature:=typedIRSignatureWithoutReceiver(sel.Type())
  if signature==nil||signature.Recv()!=nil||signature.TypeParams().Len()!=0||
     !typedIRRecoverTransparentSame(binding.Signature,signature)||
     !typedIRRecoverCapturedMethodSignature(p,binding.SignatureID,signature){return false}
  name:=types.Id(fn.Pkg(),fn.Name());identities:=0
  for _,id:=range q.methods{
   same:=id.IDName==name&&typedIRRecoverTransparentSame(id.Signature,signature)
   if same||id.ID==binding.ID{
    if !same||id.ID!=binding.ID||id.SignatureID!=binding.SignatureID{return false}
    identities++
   }
  }
  if identities!=1{return false}
 }
 return len(seen)==len(d.Methods)
}

func typedIRRecoverCapturedMethodSignature(p *IRProgram,id IRTypeID,sig *types.Signature)bool{
 if p==nil||sig==nil||id==0||int(id)>=len(p.Types){return false}
 row:=p.Types[id]
 if row.ID!=id||row.Kind!=IRTypeSignature||row.Receiver!=0||row.Variadic!=sig.Variadic()||
    !typedIRRecoverTransparentSame(row.Go,sig)||len(row.Params)!=sig.Params().Len()||len(row.Results)!=sig.Results().Len(){return false}
 for j,child:=range row.Params{if !typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,child),sig.Params().At(j).Type()){return false}}
 for j,child:=range row.Results{if !typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,child),sig.Results().At(j).Type()){return false}}
 return true
}

// No-demand is necessary but not sufficient: a static direct method
// call has no dynamic demand entry yet still owns an actual method frame.
func typedIRRecoverCapturedNoActiveMethods(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
    q.familyBindings.Graph==nil||len(q.demanded)!=0||len(q.methodSymbols)!=0||len(q.nativeNumErrorMethods)!=0||
    len(q.nativeStringReaderMethods)!=0||len(q.fmtNestedMethods)!=0{return false}
 graph:=q.familyBindings.Graph
 noMethodObject:=func(id IRSymbolID)bool{
  if id==0{return true}
  if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
  if fn,ok:=p.Symbols[id].Object.(*types.Func);ok{
   sig,ok:=fn.Type().(*types.Signature);return ok&&sig!=nil&&sig.Recv()==nil
  }
  return true
 }
 noMethodInstance:=func(id IRInstanceID)bool{
  if id==0{return false}
  inst:=graph.Instance(id)
  return inst!=nil&&inst.Signature!=nil&&inst.Signature.Recv()==nil
 }
 for _,f:=range p.Functions{
  if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.Receiver!=0||f.Body==nil||
     !noMethodObject(f.Symbol)||!noMethodInstance(f.Instance){return false}
  source:=p.SourcePackage(f.Package)
  if source==nil||source.Info==nil{return false}
  if f.Decl!=nil{
   if f.Decl.Recv!=nil&&f.Decl.Recv.NumFields()!=0||f.Decl.Name==nil{return false}
   obj,ok:=source.Info.Defs[f.Decl.Name].(*types.Func)
   if !ok||obj==nil{return false}
   sig,ok:=obj.Type().(*types.Signature)
   if !ok||sig==nil||sig.Recv()!=nil{return false}
  }
  // Only actual lowered source bodies, with nested literals represented
  // by their own actual frames, are part of the executed source census.
  noSelection:=true
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if _,nested:=n.(*ast.FuncLit);nested{return false}
   if x,ok:=n.(*ast.SelectorExpr);ok{
    if sel:=source.Info.Selections[x];sel!=nil&&(sel.Kind()==types.MethodVal||sel.Kind()==types.MethodExpr){noSelection=false;return false}
   }
   return noSelection
  })
  if !noSelection{return false}
  for _,block:=range f.Blocks[1:]{
   for _,i:=range block.Instrs{
    if i.Op==IRMethodRef||i.Op==IRCallInterface||i.Op==IRGoMethod||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
       !noMethodObject(i.Symbol)||i.Instance!=0&&!noMethodInstance(i.Instance){return false}
   }
  }
 }
 return true
}
