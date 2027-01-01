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
    !types.Identical(rhs.Type.Underlying(),named.Underlying()){return fail()}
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
