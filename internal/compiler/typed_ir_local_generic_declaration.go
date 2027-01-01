package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
)

// A checked local generic declaration is a type template, not an immediate
// storage demand. Keep the existing actual-type path for every concrete use.
func typedIRLocalGenericDeclarationOnly(l *irASTLower,spec *ast.TypeSpec)(bool,error){
 if spec==nil||spec.TypeParams==nil{return false,nil}
 if l==nil||l.binding==nil||l.binding.Graph==nil||l.fn==nil||!typedIRLocalGenericDeclarationOrdinary(l.program){return false,nil}
 inst:=l.binding.Graph.Instance(l.fn.Instance)
 if inst==nil||inst.Package==nil||inst.Decl==nil||inst.Decl.Body==nil||inst.External||inst.InitOwner||
    inst.Manual!=nil||inst.LocalResource!=nil||inst.Package!=l.p||l.program!=l.binding.Program{return false,nil}
 if spec.Assign.IsValid(){return false,nil} // generic aliases are separate
 if err:=typedIRCheckedLocalGenericDeclaration(l.binding,inst,spec);err!=nil{return true,err}
 return true,nil
}

func typedIRLocalGenericDeclarationOrdinary(p *IRProgram)bool{
 return typedIRNativeReturnedOrdinaryProfile(p)&&p.archiveSource==nil&&p.pureSDKDiagnostic==nil&&p.ownedV7==nil&&
  p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil&&p.selectedSourceModules==nil&&
  !p.constantEarlyReturnExplicitAppend&&len(p.TestRoots)==0&&p.TestingPackage==nil&&p.TestingType==nil
}

func typedIRLocalGenericDeclarationTypePresent(t types.Type)bool{
 if t==nil{return false}
 v:=reflect.ValueOf(t)
 return v.Kind()==reflect.Ptr&&!v.IsNil()
}

// Rejoin a direct type-name RHS before comparing its underlying layout.
// For an indexed name, the actual checked instance and explicit source
// argument occurrences must reproduce the same nominal type. Structural
// type literals continue through the existing checked underlying proof.
func typedIRLocalGenericDeclarationRHS(pkg *Package,scope *types.Scope,expr ast.Expr,want types.Type)bool{
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||scope==nil||expr==nil||!typedIRLocalGenericDeclarationTypePresent(want){return false}
 expr=ast.Unparen(expr)
 name:=func(base ast.Expr)(*ast.Ident,*types.TypeName){
  switch x:=ast.Unparen(base).(type){
  case *ast.Ident:
   if x==nil{return nil,nil}
   obj,_:=pkg.Info.Uses[x].(*types.TypeName)
   _,live:=scope.LookupParent(x.Name,x.Pos())
   if obj==nil||obj.Name()!=x.Name||live!=obj{return nil,nil}
   return x,obj
  case *ast.SelectorExpr:
   if x==nil||x.Sel==nil{return nil,nil}
   qualifier,_:=ast.Unparen(x.X).(*ast.Ident)
   if qualifier==nil{return nil,nil}
   imported,_:=pkg.Info.Uses[qualifier].(*types.PkgName)
   _,live:=scope.LookupParent(qualifier.Name,qualifier.Pos())
   if imported==nil||live!=imported||imported.Name()!=qualifier.Name||imported.Imported()==nil{return nil,nil}
   obj,_:=pkg.Info.Uses[x.Sel].(*types.TypeName)
   if obj==nil||obj.Name()!=x.Sel.Name||obj.Pkg()!=imported.Imported()||
      imported.Imported().Scope().Lookup(x.Sel.Name)!=obj{return nil,nil}
   return x.Sel,obj
  default:return nil,nil
  }
 }
 var base ast.Expr
 var arguments []ast.Expr
 switch x:=expr.(type){
 case *ast.Ident,*ast.SelectorExpr:
  id,obj:=name(expr)
  if id==nil||obj==nil||!typedIRLocalGenericDeclarationTypePresent(obj.Type()){return false}
  if _,instantiated:=pkg.Info.Instances[id];instantiated{return false}
  return types.Identical(obj.Type(),want)
 case *ast.IndexExpr:
  if x==nil{return false}
  base,arguments=x.X,[]ast.Expr{x.Index}
 case *ast.IndexListExpr:
  if x==nil{return false}
  base,arguments=x.X,x.Indices
 default:
  // The existing exact checked underlying type is the structural
  // receipt. This helper adds nominal/source-instance freshness only.
  return true
 }
 id,obj:=name(base)
 if id==nil||obj==nil||!typedIRLocalGenericDeclarationTypePresent(obj.Type())||len(arguments)==0{return false}
 count:=0
 switch origin:=obj.Type().(type){
 case *types.Named:
  if origin==nil||origin.Origin()!=origin{return false}
  count=typedIRParamLen(origin.TypeParams())
 case *types.Alias:
  if origin==nil||origin.Origin()!=origin{return false}
  count=typedIRParamLen(origin.TypeParams())
 default:return false
 }
 checked,ok:=pkg.Info.Instances[id]
 if !ok||count!=len(arguments)||typedIRArgLen(checked.TypeArgs)!=count||
    !typedIRLocalGenericDeclarationTypePresent(checked.Type)||!types.Identical(checked.Type,want){return false}
 args:=make([]types.Type,count)
 for i,arg:=range arguments{
  if arg==nil{return false}
  tv,ok:=pkg.Info.Types[ast.Unparen(arg)]
  actual:=checked.TypeArgs.At(i)
  if !ok||!tv.IsType()||!typedIRLocalGenericDeclarationTypePresent(tv.Type)||
     !typedIRLocalGenericDeclarationTypePresent(actual)||!types.Identical(tv.Type,actual)||
     !typedIRLocalGenericDeclarationRHS(pkg,scope,arg,tv.Type){return false}
  args[i]=tv.Type
 }
 actual,err:=types.Instantiate(nil,obj.Type(),args,true)
 return err==nil&&typedIRLocalGenericDeclarationTypePresent(actual)&&types.Identical(actual,want)
}

func typedIRCheckedLocalGenericDeclaration(b *typedIRInstanceBindings,inst *typedIRInstance,spec *ast.TypeSpec)error{
 fail:=func()error{return fmt.Errorf("different current local generic type template")}
 if b==nil||!typedIRLocalGenericDeclarationOrdinary(b.Program)||b.Graph==nil||inst==nil||inst.Package==nil||inst.Decl==nil||inst.Decl.Body==nil||
    inst.Package.Info==nil||inst.Package.Type==nil||inst.sub==nil||inst.Origin==nil||inst.External||inst.InitOwner||
    inst.Manual!=nil||inst.LocalResource!=nil||spec==nil||spec.Name==nil||spec.Name.Name=="_"||spec.Type==nil||
    spec.TypeParams==nil||spec.Assign.IsValid()||b.Graph.Instance(inst.ID)!=inst||inst.sub.owner!=inst.Decl||
    b.Program.SourcePackage(b.Program.packageIDs[inst.Package.Type])!=inst.Package{return fail()}
 pkg:=inst.Package
 obj,ok:=pkg.Info.Defs[spec.Name].(*types.TypeName)
 if !ok||obj==nil||obj.IsAlias()||obj.Name()!=spec.Name.Name||obj.Pos()!=spec.Name.Pos()||
    obj.Pkg()!=pkg.Type||obj.Parent()==nil||obj.Parent().Lookup(obj.Name())!=obj{return fail()}
 matches:=0
 for node:=range ast.Preorder(inst.Decl.Body){if node==spec{matches++}}
 if matches!=1{return fail()}
 // Type template in a concrete generic function is still owned by that
 // exact lexical declaration. In a nongeneric enclosing function the
 // checked Go Named origin is already the actual nominal identity.
 if owner:=b.Graph.templateLocalOwners[obj];owner!=nil&&owner!=inst.Decl{return fail()}
 named,ok:=obj.Type().(*types.Named)
 if !ok||named==nil||named.Origin()!=named||named.Obj()!=obj||typedIRArgLen(named.TypeArgs())!=0||
    typedIRParamLen(named.TypeParams())==0{return fail()}
 scope:=pkg.Info.Scopes[spec]
 if scope==nil||scope.Parent()!=obj.Parent(){return fail()}
 rhs,known:=pkg.Info.Types[ast.Unparen(spec.Type)]
 if !known||!rhs.IsType()||!typedIRLocalGenericDeclarationTypePresent(rhs.Type)||
    !typedIRLocalGenericDeclarationTypePresent(named.Underlying())||
    !types.Identical(rhs.Type.Underlying(),named.Underlying())||
    !typedIRLocalGenericDeclarationRHS(pkg,scope,spec.Type,rhs.Type){return fail()}
 j:=0
 for _,field:=range spec.TypeParams.List{
  if field==nil||len(field.Names)==0||field.Type==nil{return fail()}
  constraint,ok:=ast.Unparen(field.Type).(*ast.Ident)
  if !ok||constraint==nil{return fail()}
  cobj,ok:=pkg.Info.Uses[constraint].(*types.TypeName)
  tv,present:=pkg.Info.Types[constraint]
  if !ok||cobj==nil||!present||!tv.IsType()||!typedIRLocalGenericDeclarationTypePresent(tv.Type)||
     !typedIRLocalGenericDeclarationTypePresent(cobj.Type())||!types.Identical(tv.Type,cobj.Type()){return fail()}
  _,bound:=scope.LookupParent(constraint.Name,constraint.Pos())
  if bound!=cobj||cobj.Name()!=constraint.Name{return fail()}
  for _,id:=range field.Names{
   if id==nil||j>=named.TypeParams().Len(){return fail()}
   param:=named.TypeParams().At(j)
   if param==nil||param.Index()!=j||!typedIRLocalGenericDeclarationTypePresent(param.Constraint())||
      !types.Identical(param.Constraint(),tv.Type){return fail()}
   p:=param.Obj()
   if p==nil||p.Name()!=id.Name||p.Pos()!=id.Pos()||p.Pkg()!=pkg.Type||pkg.Info.Defs[id]!=p||
      !types.Identical(p.Type(),param){return fail()}
   if id.Name=="_"{
    // Go's checker records the Def but does not introduce a binding.
    if scope.Lookup("_")!=nil||p.Parent()!=nil{return fail()}
   }else if p.Parent()!=scope||scope.Lookup(id.Name)!=p{return fail()}
   j++
  }
 }
 if j!=named.TypeParams().Len(){return fail()}
 return nil
}
