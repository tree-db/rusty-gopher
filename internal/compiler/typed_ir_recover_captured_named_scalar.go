package compiler

import (
 "go/ast"
 "go/constant"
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
    f==nil||p.Function(f.Symbol)!=f||!typedIRRecoverCapturedCurrentType(t)||len(q.demanded)!=0{return false}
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
    if ts.Name.Name!=obj.Name()||ts.Name.Pos()!=obj.Pos()||ts.Assign.IsValid()||ts.TypeParams!=nil&&ts.TypeParams.NumFields()!=0||ts.Type==nil{return false}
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


// Recovery type comparisons and checked source conversions must reject
// a nil concrete go/types pointer carried in a nonnil interface before
// calling Identical, Default, AssignableTo, or Unalias. This is not used
// to reinterpret an actual resultless call's valid empty tuple.
func typedIRRecoverCapturedCurrentType(t types.Type)bool{
 if t==nil{return false}
 v:=reflect.ValueOf(t)
 return v.Kind()==reflect.Ptr&&!v.IsNil()
}
// Current source definitions differ from uses: a local variable is not
// in lexical scope until the end of its declaration. Bind the exact
// checked Def, original position/name and direct declaring scope instead
// of performing an incorrect LookupParent at the defining token.
func typedIRRecoverCurrentLexicalObjectDef(pkg *Package,id *ast.Ident,object types.Object)bool{
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||id==nil||!id.Pos().IsValid()||object==nil{return false}
 v:=reflect.ValueOf(object)
 if v.Kind()!=reflect.Ptr||v.IsNil()||id.Name!=object.Name()||id.Pos()!=object.Pos()||
    pkg.Info.Defs[id]!=object||pkg.Info.Uses[id]!=nil||object.Parent()==nil{return false}
 return object.Parent().Lookup(id.Name)==object
}

// Fresh current type-expression identity within the existing checked
// lexical world. This is not an alternate type grammar or a second
// declaration checker: existing admitted types remain those from the
// raw original signature or declaration, with a fresh Go type-expression
// check and complete current nested reference/instance comparison.
func typedIRRecoverCurrentTypeExpression(p *IRProgram,pkg *Package,expr ast.Expr,want types.Type)bool{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||expr==nil||
    !typedIRRecoverCapturedCurrentType(want){return false}
 expr=ast.Unparen(expr)
 if expr==nil||!expr.Pos().IsValid()||expr.End()<=expr.Pos(){return false}
 file:=p.Compiler.fs.File(expr.Pos());if file==nil||p.Compiler.fs.File(expr.End()-1)!=file{return false}
 old,known:=pkg.Info.Types[expr]
 if !known||!old.IsType()||!typedIRRecoverTransparentSame(old.Type,want){return false}
 fresh:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Uses:map[*ast.Ident]types.Object{},Instances:map[*ast.Ident]types.Instance{}}
 if err:=types.CheckExpr(p.Compiler.fs,pkg.Type,expr.Pos(),expr,fresh);err!=nil{return false}
 actual,known:=fresh.Types[expr]
 if !known||!actual.IsType()||!typedIRRecoverTransparentSame(actual.Type,want){return false}
 valid:=true
 ast.Inspect(expr,func(node ast.Node)bool{
  if id,ok:=node.(*ast.Ident);ok{
   if fresh.Uses[id]!=pkg.Info.Uses[id]{valid=false;return false}
   freshInst,fok:=fresh.Instances[id];oldInst,ook:=pkg.Info.Instances[id]
   if fok!=ook||fok&&(!typedIRRecoverTransparentSame(freshInst.Type,oldInst.Type)||typedIRArgLen(freshInst.TypeArgs)!=typedIRArgLen(oldInst.TypeArgs)){valid=false;return false}
   if fok{for j:=0;j<typedIRArgLen(freshInst.TypeArgs);j++{if !typedIRRecoverTransparentSame(freshInst.TypeArgs.At(j),oldInst.TypeArgs.At(j)){valid=false;return false}}}
  }
  if sub,ok:=node.(ast.Expr);ok{
   a,ak:=fresh.Types[sub];b,bk:=pkg.Info.Types[sub]
   if ak&&a.IsType()||bk&&b.IsType(){if !ak||!bk||!a.IsType()||!b.IsType()||!typedIRRecoverTransparentSame(a.Type,b.Type){valid=false;return false}}
  }
  return valid
 })
 return valid&&typedIRRecoverOriginalLocalTypeDependencies(p,pkg,expr)
}

// Prove the actual named function's original source declaration and
// ordered parameter/result fields before any concrete specialization.
// Grouped declarations share one original type expression, but every
// named definition must still identify its actual original tuple Var.
func typedIRRecoverCurrentSignatureSource(p *IRProgram,pkg *Package,decl *ast.FuncDecl,origin *types.Func,sig *types.Signature)bool{
 if decl==nil||decl.Type==nil||origin==nil||sig==nil||
    !typedIRRecoverCurrentLexicalObjectDef(pkg,decl.Name,origin)||origin.Type()!=sig||
    !typedIRRecoverCurrentSourceRole(p,pkg,decl.Name)||!typedIRRecoverCurrentSourceRole(p,pkg,decl.Type){return false}
 fields:=func(list *ast.FieldList,tuple *types.Tuple)bool{
  if list==nil{return tuple.Len()==0}
  ordinal:=0
  for _,field:=range list.List{
   if field==nil||field.Type==nil||ordinal>=tuple.Len(){return false}
   width:=len(field.Names);if width==0{width=1}
   if ordinal+width>tuple.Len(){return false}
   want:=tuple.At(ordinal).Type()
   if !typedIRRecoverCurrentTypeExpression(p,pkg,field.Type,want){return false}
   for j:=0;j<width;j++{
    obj:=tuple.At(ordinal+j)
    if obj==nil||!typedIRRecoverTransparentSame(obj.Type(),want){return false}
    if len(field.Names)==0{if obj.Name()!=""{return false}}else if id:=field.Names[j];id!=nil&&id.Name=="_"{
     // The actual blank signature tuple variable has a checked Def and
     // original defining position but is intentionally not scope-bound.
     if !id.Pos().IsValid()||obj.Name()!="_"||obj.Pos()!=id.Pos()||obj.Pkg()!=pkg.Type||
        pkg.Info.Defs[id]!=obj||pkg.Info.Uses[id]!=nil{return false}
    }else if !typedIRRecoverCurrentLexicalObjectDef(pkg,id,obj){return false}
   }
   ordinal+=width
  }
  return ordinal==tuple.Len()
 }
 return fields(decl.Type.Params,sig.Params())&&fields(decl.Type.Results,sig.Results())
}

// Recheck the current declared constraint syntax in its original lexical
// context. A shorthand type term (~T, A|B, or T) is Go's implicit
// interface constraint, not an ordinary expression; use precisely that
// context for the fresh checker without mutating the original AST, cached
// Info, or physical graph. Named interface constraints also retain the
// original checked nominal identity, not just their type set.
func typedIRRecoverCurrentTypeParamConstraints(p *IRProgram,pkg *Package,decl *ast.FuncDecl,sig *types.Signature)bool{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||decl==nil||decl.Type==nil||sig==nil{return false}
 fields:=decl.Type.TypeParams
 count:=typedIRParamLen(sig.TypeParams())
 if fields==nil{return count==0}
 if count==0{return false}
 ordinal:=0
 for _,field:=range fields.List{
  if field==nil||field.Type==nil||len(field.Names)==0{return false}
  expr:=field.Type
  if !expr.Pos().IsValid()||expr.End()<=expr.Pos()||p.Compiler.fs.File(expr.Pos())==nil{return false}
  // This synthetic outer context has no authority of its own: its
  // embedded expression is the exact current source AST instance.
  context:=&ast.InterfaceType{Interface:expr.Pos(),Methods:&ast.FieldList{
   Opening:expr.Pos(),List:[]*ast.Field{{Type:expr}},Closing:expr.End(),
  }}
  fresh:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Uses:map[*ast.Ident]types.Object{}}
  if err:=types.CheckExpr(p.Compiler.fs,pkg.Type,expr.Pos(),context,fresh);err!=nil{return false}
  actual,has:=fresh.Types[context]
  if !has||!actual.IsType()||!typedIRRecoverCapturedCurrentType(actual.Type){return false}
  // Bind every checked identifier to its original object, including
  // all local term names and names inside explicit interface syntax.
  sameUses:=true
  ast.Inspect(expr,func(node ast.Node)bool{
   if id,ok:=node.(*ast.Ident);ok&&fresh.Uses[id]!=pkg.Info.Uses[id]{sameUses=false}
   return sameUses
  })
  if !sameUses||!typedIRRecoverOriginalLocalTypeDependencies(p,pkg,expr){return false}
  // Direct interface constraints keep nominal identity. Shorthand
  // type terms are compared through their Go-checker implicit interface.
  checkedExpr,checkedKnown:=pkg.Info.Types[expr]
  freshExpr,freshKnown:=fresh.Types[expr]
  if checkedKnown!=freshKnown{return false}
  if checkedKnown&&(!checkedExpr.IsType()||!freshExpr.IsType()||!typedIRRecoverTransparentSame(checkedExpr.Type,freshExpr.Type)){return false}
  for _,name:=range field.Names{
   if name==nil||ordinal>=count{return false}
   tp:=sig.TypeParams().At(ordinal);ordinal++
   if tp==nil||tp.Obj()==nil||pkg.Info.Defs[name]!=tp.Obj()||name.Name!=tp.Obj().Name()||name.Pos()!=tp.Obj().Pos()||
      !typedIRRecoverCapturedCurrentType(tp.Constraint())||!typedIRRecoverTransparentSame(actual.Type,tp.Constraint().Underlying()){return false}
   if freshKnown{
    if _,directInterface:=freshExpr.Type.Underlying().(*types.Interface);directInterface&&
       !typedIRRecoverTransparentSame(freshExpr.Type,tp.Constraint()){return false}
   }
  }
 }
 return ordinal==count
}

// A copied TypeAndValue is not lexical type identity.
func typedIRRecoverCapturedTypeUse(source *Package,id *ast.Ident,want types.Type)bool{
 if source==nil||source.Info==nil||source.Type==nil||id==nil||!typedIRRecoverCapturedCurrentType(want){return false}
 obj,ok:=source.Info.Uses[id].(*types.TypeName)
 tv,has:=source.Info.Types[id]
 if !ok||obj==nil||id.Name!=obj.Name()||!has||!tv.IsType()||
    !typedIRRecoverCapturedCurrentType(obj.Type())||!typedIRRecoverCapturedCurrentType(tv.Type)||
    !types.Identical(obj.Type(),want)||!types.Identical(tv.Type,want){return false}
 scope:=source.Type.Scope().Innermost(id.Pos())
 if scope==nil{return false}
 _,actual:=scope.LookupParent(id.Name,id.Pos())
 return actual==obj
}
func typedIRRecoverCapturedNamedConversion(source *Package,expr ast.Expr,want types.Type)bool{
 call,ok:=ast.Unparen(expr).(*ast.CallExpr)
 if !ok||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||!typedIRRecoverCapturedTypeUse(source,id,want){return false}
 tv,known:=source.Info.Types[call]
 if !known||!tv.IsValue()||tv.Value==nil||!typedIRRecoverCapturedCurrentType(tv.Type)||!types.Identical(tv.Type,want){return false}
 // An outer folded constant is not a proof of its inner source uses.
 // Only the original direct scalar token conversion is owned here;
 // signed, nested, arithmetic and named-constant expressions remain held.
 arg:=ast.Unparen(call.Args[0])
 var value constant.Value
 switch x:=arg.(type){
 case *ast.BasicLit:
  if x==nil||(x.Kind!=token.INT&&x.Kind!=token.STRING){return false}
  value=constant.MakeFromLiteral(x.Value,x.Kind,0)
 case *ast.Ident:
  if x==nil||(x.Name!="true"&&x.Name!="false"){return false}
  obj,ok:=types.Universe.Lookup(x.Name).(*types.Const)
  scope:=source.Type.Scope().Innermost(x.Pos())
  if !ok||obj==nil||scope==nil||source.Info.Uses[x]!=obj{return false}
  _,actual:=scope.LookupParent(x.Name,x.Pos())
  if actual!=obj{return false}
  value=obj.Val()
 default:return false
 }
 checked,has:=source.Info.Types[arg]
 if value==nil||value.Kind()==constant.Unknown||!has||!checked.IsValue()||checked.Value==nil||
    !typedIRRecoverCapturedCurrentType(checked.Type)||!types.Identical(checked.Type,want)||
    checked.Value.Kind()!=value.Kind()||tv.Value.Kind()!=value.Kind(){return false}
 return constant.Compare(value,token.EQL,checked.Value)&&constant.Compare(value,token.EQL,tv.Value)
}
// A fresh checker instance and explicit type arguments must independently
// agree with the already resolved physical callable for either nominal box
// or nominal assertion result.
// Nongeneric direct named-result leaves retain their checked source call.
func typedIRRecoverCapturedNamedTransfer(p *IRProgram,source *Package,call *ast.CallExpr,id *ast.Ident,inst *typedIRInstance,target *IRFunction,i IRInstr)bool{
 if p==nil||source==nil||source.Type==nil||source.Info==nil||call==nil||id==nil||inst==nil||inst.Origin==nil||
    inst.Signature==nil||target==nil||target.Decl==nil||target.Decl.Name==nil||inst.Decl!=target.Decl||inst.Package!=source||
    id.Name!=inst.Origin.Name()||source.Info.Uses[id]!=inst.Origin||target.Decl.Name.Name!=inst.Origin.Name()||
    target.Decl.Name.Pos()!=inst.Origin.Pos()||source.Info.Defs[target.Decl.Name]!=inst.Origin||inst.Origin.Pkg()!=source.Type||
    inst.Origin.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(inst.Origin.Name())!=inst.Origin{return false}
 scope:=source.Type.Scope().Innermost(id.Pos())
 if scope==nil{return false}
 _,actual:=scope.LookupParent(id.Name,id.Pos())
 if actual!=inst.Origin{return false}
 sig,ok:=inst.Origin.Type().(*types.Signature)
 physical,physicalOK:=typedIRRecoverFormalType(p,i.Type).(*types.Signature)
 fun:=ast.Unparen(call.Fun);ftv,has:=source.Info.Types[fun]
 checked,checkedOK:=ftv.Type.(*types.Signature)
 if !ok||sig==nil||sig.Recv()!=nil||typedIRParamLen(sig.RecvTypeParams())!=0||
    !physicalOK||physical==nil||!has||!ftv.IsValue()||!checkedOK||checked==nil||
    !types.Identical(physical,inst.Signature)||!types.Identical(checked,inst.Signature){return false}
 count:=typedIRParamLen(sig.TypeParams())
 if count==0{
  _,hasInstance:=source.Info.Instances[id]
  return fun==id&&!hasInstance&&len(inst.Args)==0&&types.Identical(sig,inst.Signature)
 }
 var args []ast.Expr
 switch x:=fun.(type){
 case *ast.IndexExpr:if ast.Unparen(x.X)!=id{return false};args=[]ast.Expr{x.Index}
 case *ast.IndexListExpr:if ast.Unparen(x.X)!=id{return false};args=x.Indices
 default:return false
 }
 ci,exists:=source.Info.Instances[id]
 ciSig,ciOK:=ci.Type.(*types.Signature)
 if !exists||ci.TypeArgs==nil||ci.TypeArgs.Len()!=count||len(args)!=count||len(inst.Args)!=count||
    !ciOK||ciSig==nil||!types.Identical(ciSig,inst.Signature){return false}
 for j,arg:=range args{
  argID,ok:=ast.Unparen(arg).(*ast.Ident)
  if !ok||!typedIRRecoverCapturedCurrentType(ci.TypeArgs.At(j))||
     !typedIRRecoverCapturedTypeUse(source,argID,inst.Args[j])||!types.Identical(ci.TypeArgs.At(j),inst.Args[j]){return false}
 }
 rebuilt,err:=types.Instantiate(nil,sig,inst.Args,true)
 fresh,ok:=rebuilt.(*types.Signature)
 return err==nil&&ok&&fresh!=nil&&types.Identical(fresh,inst.Signature)
}
// Bind the original assertion target identifier before specialization.
// If it names a type parameter, the checked object must be the exact
// origin's source declaration and signature parameter, not the result's
// cached concrete type or another same-underlying nominal name.
func typedIRRecoverCapturedAssertionTypeUse(source *Package,inst *typedIRInstance,expr ast.Expr,want types.Type)bool{
 id,ok:=ast.Unparen(expr).(*ast.Ident)
 if !ok||!typedIRRecoverCapturedTypeUse(source,id,want){return false}
 tp,parameter:=want.(*types.TypeParam)
 if !parameter{return true}
 if tp==nil||inst==nil||inst.Origin==nil||inst.Decl==nil||inst.Decl.Type==nil||inst.Decl.Type.TypeParams==nil{return false}
 sig,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||sig==nil{return false}
 obj:=tp.Obj()
 if obj==nil||source.Info.Uses[id]!=obj{return false}
 count:=0
 for j:=0;j<typedIRParamLen(sig.TypeParams());j++{if sig.TypeParams().At(j)==tp{count++}}
 if count!=1{return false}
 declarations:=0
 for _,field:=range inst.Decl.Type.TypeParams.List{for _,name:=range field.Names{
  if source.Info.Defs[name]==obj{
   if name.Name!=obj.Name()||name.Pos()!=obj.Pos(){return false}
   declarations++
  }
 }}
 return declarations==1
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
       fd.Recv==nil||len(fd.Recv.List)!=1||!typedIRRecoverCurrentMethodSource(p,source,fd,fn,declared){return false}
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
