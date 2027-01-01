package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

// Original parser-owned TypeSpec capture at successful source checking.
// Every subtree node, direct child slot, extent and enclosing lexical
// owner is immutable for this declaration-only proof. Equal checked types
// or a valid neighboring checked occurrence cannot change ownership.
type typedIRLocalGenericRHSSource struct{
 file *ast.File
 declaration *ast.FuncDecl
 lexical ast.Node
 path []typedIRLocalGenericASTSourceNode // exact function body through TypeSpec
 subtree []typedIRLocalGenericASTSourceNode
 bindings []typedIRLocalGenericASTBinding
 bodyReceipt *typedIRLocalGenericBodyReceipt
}
type typedIRLocalGenericASTSourceNode struct {
 node ast.Node
 parent,field,index int
 pos,end token.Pos
 scalars string
}
type typedIRLocalGenericASTBinding struct{
 id *ast.Ident
 def,use types.Object
 defOK,useOK,instanceOK bool
 instanceType types.Type
 arguments []types.Type
}

// Record every parser scalar/token and direct-child container shape, not
// just the outer extent. A same-length identifier/literal edit must not
// become "original" merely because its live checked map was also changed.
func typedIRLocalGenericASTScalars(n ast.Node)(string,bool){
 v:=reflect.ValueOf(n)
 if v.Kind()!=reflect.Ptr||v.IsNil(){return "",false}
 v=v.Elem()
 if v.Kind()!=reflect.Struct{return "",false}
 var b strings.Builder
 for i:=0;i<v.NumField();i++{
  x:=v.Field(i)
  fmt.Fprintf(&b,"%d:%s:",i,x.Kind())
  switch x.Kind(){
  case reflect.String:
   fmt.Fprintf(&b,"%d:%s;",len(x.String()),x.String())
  case reflect.Bool:fmt.Fprintf(&b,"%t;",x.Bool())
  case reflect.Int,reflect.Int8,reflect.Int16,reflect.Int32,reflect.Int64:
   fmt.Fprintf(&b,"%d;",x.Int())
  case reflect.Uint,reflect.Uint8,reflect.Uint16,reflect.Uint32,reflect.Uint64:
   fmt.Fprintf(&b,"%d;",x.Uint())
  case reflect.Slice:
   fmt.Fprintf(&b,"%t:%d;",x.IsNil(),x.Len())
  case reflect.Ptr,reflect.Interface:
   // The language AST's ordered child pointers are authenticated by
   // the independent subtree/path receipt. Do not chase checker objects.
   fmt.Fprintf(&b,"%t;",x.IsNil())
  default:return "",false
  }
 }
 return b.String(),true
}
func typedIRLocalGenericASTBindings(rows []typedIRLocalGenericASTSourceNode,info *types.Info)([]typedIRLocalGenericASTBinding,bool){
 if info==nil{return nil,false}
 var out []typedIRLocalGenericASTBinding
 for _,row:=range rows{
  id,ok:=row.node.(*ast.Ident);if !ok{continue}
  if id==nil{return nil,false}
  def,defOK:=info.Defs[id];use,useOK:=info.Uses[id]
  instance,instanceOK:=info.Instances[id]
  entry:=typedIRLocalGenericASTBinding{id:id,def:def,use:use,defOK:defOK,useOK:useOK,instanceOK:instanceOK}
  if instanceOK{
   if !typedIRLocalGenericDeclarationTypePresent(instance.Type){return nil,false}
   entry.instanceType=instance.Type
   for j:=0;j<typedIRArgLen(instance.TypeArgs);j++{
    arg:=instance.TypeArgs.At(j)
    if !typedIRLocalGenericDeclarationTypePresent(arg){return nil,false}
    entry.arguments=append(entry.arguments,arg)
   }
  }
  out=append(out,entry)
 }
 return out,len(out)>0
}
func typedIRLocalGenericASTBindingsEqual(a,b []typedIRLocalGenericASTBinding)bool{
 if len(a)==0||len(a)!=len(b){return false}
 for i,x:=range a{
  y:=b[i]
  if x.id!=y.id||x.def!=y.def||x.use!=y.use||x.defOK!=y.defOK||x.useOK!=y.useOK||
     x.instanceOK!=y.instanceOK||x.instanceType!=y.instanceType||len(x.arguments)!=len(y.arguments){return false}
  for j,arg:=range x.arguments{if arg!=y.arguments[j]{return false}}
 }
 return true
}

// Recover the exact direct AST child slot generically. ast.Inspect gives
// the language AST's actual child traversal; the field and slice index
// distinguish different roles even when their traversal order is equal.
func typedIRLocalGenericASTChild(parent,child ast.Node)(field,index int,ok bool){
 field,index=-1,-1
 v:=reflect.ValueOf(parent)
 if v.Kind()!=reflect.Ptr||v.IsNil(){return field,index,false}
 v=v.Elem()
 if v.Kind()!=reflect.Struct{return field,index,false}
 found:=0
 match:=func(x reflect.Value,i,j int){
  if !x.CanInterface(){return}
  if n,yes:=x.Interface().(ast.Node);yes&&n==child{field,index=i,j;found++}
 }
 for i:=0;i<v.NumField();i++{
  x:=v.Field(i)
  if x.Kind()==reflect.Slice{
   for j:=0;j<x.Len();j++{match(x.Index(j),i,j)}
  }else{match(x,i,-1)}
 }
 return field,index,found==1
}

// Only actual language AST nodes participate; non-child checker objects
// are not traversed or treated as source identity. Invalid copied ASTs
// fail closed within this observation, without changing other lowering.
func typedIRLocalGenericASTSubtree(root ast.Node)(rows []typedIRLocalGenericASTSourceNode,ok bool){
 defer func(){if recover()!=nil{rows=nil;ok=false}}()
 stack:=[]int{}
 seen:=map[ast.Node]bool{}
 valid:=true
 ast.Inspect(root,func(n ast.Node)bool{
  if n==nil{
   if len(stack)==0{valid=false;return false}
   stack=stack[:len(stack)-1];return false
  }
  if !valid{return false}
  v:=reflect.ValueOf(n)
  if v.Kind()!=reflect.Ptr||v.IsNil()||seen[n]{valid=false;return false}
  seen[n]=true
  scalars,scalarOK:=typedIRLocalGenericASTScalars(n)
  if !scalarOK{valid=false;return false}
  row:=typedIRLocalGenericASTSourceNode{node:n,parent:-1,field:-1,index:-1,pos:n.Pos(),end:n.End(),scalars:scalars}
  if len(stack)>0{
   row.parent=stack[len(stack)-1]
   var found bool
   row.field,row.index,found=typedIRLocalGenericASTChild(rows[row.parent].node,n)
   if !found{valid=false;return false}
  }
  stack=append(stack,len(rows))
  rows=append(rows,row)
  return true
 })
 return rows,valid&&len(stack)==0&&len(rows)>0
}
func typedIRLocalGenericASTPath(nodes []ast.Node)([]typedIRLocalGenericASTSourceNode,bool){
 rows:=make([]typedIRLocalGenericASTSourceNode,0,len(nodes))
 for i,n:=range nodes{
  if n==nil{return nil,false}
  scalars,scalarOK:=typedIRLocalGenericASTScalars(n)
  if !scalarOK{return nil,false}
  row:=typedIRLocalGenericASTSourceNode{node:n,parent:i-1,field:-1,index:-1,pos:n.Pos(),end:n.End(),scalars:scalars}
  if i>0{
   var ok bool
   row.field,row.index,ok=typedIRLocalGenericASTChild(nodes[i-1],n)
   if !ok{return nil,false}
  }
  rows=append(rows,row)
 }
 return rows,len(rows)>0
}
func typedIRLocalGenericASTEqual(a,b []typedIRLocalGenericASTSourceNode)bool{
 if len(a)==0||len(a)!=len(b){return false}
 for i:=range a{if a[i]!=b[i]{return false}}
 return true
}

// Snapshot only checked generic TypeSpecs, in their genuine parser tree,
// immediately after cfg.Check and before publishing the checked package.
// No package-level or initializer-closure authority is added.
func typedIRCaptureLocalGenericSources(files []*ast.File,info *types.Info)map[*ast.TypeSpec]typedIRLocalGenericRHSSource{
 if info==nil{return nil}
 wanted:=map[*ast.TypeSpec]bool{}
 for n,scope:=range info.Scopes{
  if spec,ok:=n.(*ast.TypeSpec);ok&&spec!=nil&&scope!=nil&&spec.TypeParams!=nil&&spec.Type!=nil{wanted[spec]=true}
 }
 if len(wanted)==0{return nil}
 out:=map[*ast.TypeSpec]typedIRLocalGenericRHSSource{}
 for _,file:=range files{
  if file==nil{continue}
  stack:=[]ast.Node{}
  ast.Inspect(file,func(n ast.Node)bool{
   if n==nil{stack=stack[:len(stack)-1];return false}
   if spec,ok:=n.(*ast.TypeSpec);ok&&wanted[spec]{
    if _,duplicate:=out[spec];duplicate{out[spec]=typedIRLocalGenericRHSSource{}}else{
     var decl *ast.FuncDecl
     var lexical ast.Node
     start:=-1
     for j,ancestor:=range stack{
      switch x:=ancestor.(type){
      case *ast.FuncDecl:decl=x;lexical=x;start=j+1
      case *ast.FuncLit:lexical=x
      }
     }
     if decl!=nil&&start>=0&&start<len(stack)&&stack[start]==decl.Body{
      pathNodes:=append(append([]ast.Node(nil),stack[start:]...),spec)
      path,pathOK:=typedIRLocalGenericASTPath(pathNodes)
      subtree,subtreeOK:=typedIRLocalGenericASTSubtree(spec)
      bindings,bindingOK:=typedIRLocalGenericASTBindings(subtree,info)
      if pathOK&&subtreeOK&&bindingOK{
       out[spec]=typedIRLocalGenericRHSSource{file:file,declaration:decl,lexical:lexical,path:path,subtree:subtree,bindings:bindings}
      }else{out[spec]=typedIRLocalGenericRHSSource{}}
     }
    }
   }
   stack=append(stack,n)
   return true
  })
 }
 typedIRCaptureLocalGenericBodies(out,info)
 return out
}

// One existing per-template body walk now authenticates the exact original
// ancestry, not merely membership. Do not cache a possibly mutated AST.
func typedIRCurrentLocalGenericSource(pkg *Package,decl *ast.FuncDecl,spec *ast.TypeSpec,original typedIRLocalGenericRHSSource)(ok bool){
 defer func(){if recover()!=nil{ok=false}}()
 if pkg==nil||decl==nil||decl.Body==nil||original.file==nil||original.declaration!=decl||original.lexical==nil{return false}
 files,decls:=0,0
 for _,file:=range pkg.Files{if file==original.file{files++}}
 for _,d:=range original.file.Decls{if d==decl{decls++}}
 if files!=1||decls!=1{return false}
 subtree,valid:=typedIRLocalGenericASTSubtree(spec)
 if !valid||!typedIRLocalGenericASTEqual(subtree,original.subtree){return false}
 bindings,bindingOK:=typedIRLocalGenericASTBindings(subtree,pkg.Info)
 if !bindingOK||!typedIRLocalGenericASTBindingsEqual(bindings,original.bindings){return false}
 stack:=[]ast.Node{}
 seen:=map[ast.Node]bool{}
 validTree:=true
 matches:=0
 pathOK:=false
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil{stack=stack[:len(stack)-1];return false}
  if seen[n]{validTree=false;return false}
  seen[n]=true
  if n==spec{
   matches++
   nodes:=append(append([]ast.Node(nil),stack...),spec)
   path,valid:=typedIRLocalGenericASTPath(nodes)
   var lexical ast.Node=decl
   for _,parent:=range stack{if lit,ok:=parent.(*ast.FuncLit);ok{lexical=lit}}
   pathOK=valid&&lexical==original.lexical&&typedIRLocalGenericASTEqual(path,original.path)
  }
  stack=append(stack,n)
  return true
 })
 return validTree&&matches==1&&pathOK
}

// The actual shell may be a literal or a synthetic range callback even
// when it shares the enclosing instance ID. Recover the nearest current
// callback from original ancestry, never another same-instance body.
func typedIRLocalGenericLoweringOwner(l *irASTLower,inst *typedIRInstance,original typedIRLocalGenericRHSSource)bool{
 if l==nil||l.fn==nil||l.binding==nil||l.binding.Graph==nil||inst==nil||original.declaration!=inst.Decl{return false}
 q:=l.binding.Graph
 owner:=IRClosureID(0)
 var literal *ast.FuncLit
 var r *ast.RangeStmt
 for i:=len(original.path)-2;i>=0;i--{
  switch x:=original.path[i].node.(type){
  case *ast.FuncLit:
   if original.path[i+1].node!=x.Body||original.lexical!=x{return false}
   literal=x;owner=q.closureIDs[inst.ID][x]
   if owner==0{return false}
  case *ast.RangeStmt:
   if original.path[i+1].node!=x.Body{continue}
   id:=q.rangeIDs[inst.ID][x]
   if id==0{continue}
   r=x;owner=id
  }
  if owner!=0{break}
 }
 if owner!=l.fn.Closure{return false}
 if owner==0{return original.lexical==inst.Decl&&l.fn.Decl==inst.Decl&&!l.fn.InitOwner}
 c:=q.Closure(owner)
 if c==nil||c.Instance!=inst.ID||c.Package!=inst.Package||l.fn.InitOwner{return false}
 if literal!=nil{return c.Literal==literal&&c.Range==nil}
 return r!=nil&&c.Range==r&&c.Literal==nil&&c.LexicalOwner==original.lexical
}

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
 if !typedIRLocalGenericLoweringOwner(l,inst,l.p.typedIRLocalGenericRHS[spec]){return true,fmt.Errorf("different current local generic type template owner")}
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
// type literals require a fresh lexical type-and-occurrence receipt too.
func typedIRLocalGenericDeclarationRHS(fset *token.FileSet,pkg *Package,scope *types.Scope,expr ast.Expr,want types.Type)bool{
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
  return typedIRLocalGenericDeclarationStructuralRHS(fset,pkg,expr,want)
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
     !typedIRLocalGenericDeclarationRHS(fset,pkg,scope,arg,tv.Type){return false}
  args[i]=tv.Type
 }
 actual,err:=types.Instantiate(nil,obj.Type(),args,true)
 return err==nil&&typedIRLocalGenericDeclarationTypePresent(actual)&&types.Identical(actual,want)
}

// Fresh CheckExpr uses the actual checked lexical position, including the
// local type-parameter scope. It does not impose a new structural grammar.
// Compare fresh anonymous types by Go identity, not freshly created field
// Def pointers. Every nested lexical reference and explicit instance must
// be current, rather than borrowing the checked outer layout.
func typedIRLocalGenericDeclarationStructuralRHS(fset *token.FileSet,pkg *Package,expr ast.Expr,want types.Type)bool{
 if fset==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||expr==nil||
    !typedIRLocalGenericDeclarationTypePresent(want)||!expr.Pos().IsValid()||expr.End()<=expr.Pos(){return false}
 file:=fset.File(expr.Pos())
 if file==nil||fset.File(expr.End()-1)!=file{return false}
 fresh:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Instances:map[*ast.Ident]types.Instance{}}
 if err:=types.CheckExpr(fset,pkg.Type,expr.Pos(),expr,fresh);err!=nil{return false}
 checked,ok:=fresh.Types[expr]
 if !ok||!checked.IsType()||!typedIRLocalGenericDeclarationTypePresent(checked.Type)||!types.Identical(checked.Type,want){return false}
 sameType:=func(a,b types.Type)bool{
  return typedIRLocalGenericDeclarationTypePresent(a)&&typedIRLocalGenericDeclarationTypePresent(b)&&types.Identical(a,b)
 }
 // CheckExpr creates new lexical objects for declarations inside the
 // expression (such as parameters in an unevaluated array-length
 // operand). Only the exact same declaration node may map a fresh
 // object to the original checked object. Enclosing bindings remain
 // pointer-identical, and the original checker receipt is independent.
 internal:=map[types.Object]types.Object{}
 reverse:=map[types.Object]types.Object{}
 for node:=range ast.Preorder(expr){
  id,ok:=node.(*ast.Ident);if !ok{continue}
  actual,prior:=fresh.Defs[id],pkg.Info.Defs[id]
  if actual==nil&&prior==nil{continue}
  if actual==nil||prior==nil||reflect.TypeOf(actual)!=reflect.TypeOf(prior)||
     actual.Name()!=prior.Name()||actual.Pos()!=prior.Pos()||actual.Pkg()!=prior.Pkg()||
     actual.Name()!=id.Name||actual.Pos()!=id.Pos(){return false}
  if actual.Type()!=nil||prior.Type()!=nil{
   if !sameType(actual.Type(),prior.Type()){return false}
  }
  if old,ok:=internal[actual];ok&&old!=prior{return false}
  if other,ok:=reverse[prior];ok&&other!=actual{return false}
  internal[actual]=prior
  reverse[prior]=actual
 }
 for node:=range ast.Preorder(expr){
  if id,ok:=node.(*ast.Ident);ok{
   actualUse,priorUse:=fresh.Uses[id],pkg.Info.Uses[id]
   if actualUse!=priorUse{
    if actualUse==nil||priorUse==nil||internal[actualUse]!=priorUse{return false}
   }
   actual,actualOK:=fresh.Instances[id]
   prior,priorOK:=pkg.Info.Instances[id]
   if actualOK!=priorOK{return false}
   if actualOK{
    if !sameType(actual.Type,prior.Type)||typedIRArgLen(actual.TypeArgs)!=typedIRArgLen(prior.TypeArgs){return false}
    for j:=0;j<typedIRArgLen(actual.TypeArgs);j++{
     if !sameType(actual.TypeArgs.At(j),prior.TypeArgs.At(j)){return false}
    }
   }
  }
  if child,ok:=node.(ast.Expr);ok{
   actual,actualOK:=fresh.Types[child]
   prior,priorOK:=pkg.Info.Types[child]
   if actualOK&&actual.IsType()||priorOK&&prior.IsType(){
    if !actualOK||!priorOK||!actual.IsType()||!prior.IsType()||!sameType(actual.Type,prior.Type){return false}
   }
   // Type syntax can contain value operands (for example an array length).
   // Rejoin exact checked constant presence, type, kind and value too.
   if actualOK&&actual.Value!=nil||priorOK&&prior.Value!=nil{
    if !actualOK||!priorOK||!actual.IsValue()||!prior.IsValue()||
       actual.Value==nil||prior.Value==nil||!sameType(actual.Type,prior.Type)||
       actual.Value.Kind()!=prior.Value.Kind()||actual.Value.ExactString()!=prior.Value.ExactString(){return false}
   }
  }
 }
 return true
}

// Go's checked TypeParam.Constraint wraps a concrete source type in
// an implicit single-embedded-type interface (go/types TypeParam.iface).
// This is a source type-set normalization only; it creates no physical
// concrete type demand, and the exact original source occurrence has
// already been independently rejoined by the declaration RHS proof.
func typedIRLocalGenericDeclarationEffectiveConstraint(source,checked types.Type)bool{
 if !typedIRLocalGenericDeclarationTypePresent(source)||!typedIRLocalGenericDeclarationTypePresent(checked){return false}
 actual:=types.Unalias(source)
 if !typedIRLocalGenericDeclarationTypePresent(actual){return false}
 if _,ok:=actual.(*types.TypeParam);ok{return false}
 u:=actual.Underlying()
 if !typedIRLocalGenericDeclarationTypePresent(u){return false}
 if basic,ok:=u.(*types.Basic);ok&&basic.Kind()==types.Invalid{return false}
 if _,ok:=u.(*types.Interface);ok{return types.Identical(source,checked)}
 effective,ok:=checked.(*types.Interface)
 if !ok||effective==nil||!effective.IsImplicit()||effective.NumExplicitMethods()!=0||
    effective.NumEmbeddeds()!=1||!typedIRLocalGenericDeclarationTypePresent(effective.EmbeddedType(0))||
    !types.Identical(effective.EmbeddedType(0),source){return false}
 expected:=types.NewInterfaceType(nil,[]types.Type{source})
 expected.MarkImplicit()
 expected.Complete()
 return types.Identical(expected,effective)
}

func typedIRCheckedLocalGenericDeclaration(b *typedIRInstanceBindings,inst *typedIRInstance,spec *ast.TypeSpec)error{
 fail:=func()error{return fmt.Errorf("different current local generic type template")}
 if b==nil||!typedIRLocalGenericDeclarationOrdinary(b.Program)||b.Program.Compiler==nil||b.Program.Compiler.fs==nil||b.Graph==nil||inst==nil||inst.Package==nil||inst.Decl==nil||inst.Decl.Body==nil||
    inst.Package.Info==nil||inst.Package.Type==nil||inst.sub==nil||inst.Origin==nil||inst.External||inst.InitOwner||
    inst.Manual!=nil||inst.LocalResource!=nil||spec==nil||spec.Name==nil||spec.Name.Name=="_"||spec.Type==nil||
    spec.TypeParams==nil||spec.Assign.IsValid()||b.Graph.Instance(inst.ID)!=inst||inst.sub.owner!=inst.Decl||
    b.Program.SourcePackage(b.Program.packageIDs[inst.Package.Type])!=inst.Package{return fail()}
 pkg:=inst.Package
 original,registered:=pkg.typedIRLocalGenericRHS[spec]
 if !registered||!typedIRCurrentLocalGenericSource(pkg,inst.Decl,spec,original){return fail()}
 obj,ok:=pkg.Info.Defs[spec.Name].(*types.TypeName)
 if !ok||obj==nil||obj.IsAlias()||obj.Name()!=spec.Name.Name||obj.Pos()!=spec.Name.Pos()||
    obj.Pkg()!=pkg.Type||obj.Parent()==nil||obj.Parent().Lookup(obj.Name())!=obj{return fail()}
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
    !typedIRLocalGenericDeclarationRHS(b.Program.Compiler.fs,pkg,scope,spec.Type,rhs.Type){return fail()}
 j:=0
 for _,field:=range spec.TypeParams.List{
  if field==nil||len(field.Names)==0||field.Type==nil{return fail()}
  constraint:=ast.Unparen(field.Type)
  if constraint==nil{return fail()}
  tv,present:=pkg.Info.Types[constraint]
  if !present||!tv.IsType()||!typedIRLocalGenericDeclarationTypePresent(tv.Type){return fail()}
  // Named/qualified aliases, explicit interfaces and concrete shorthand
  // source types rejoin the same exact lexical/type proof as a template RHS.
  // The checked effective type set is independently normalized below.
  if !typedIRLocalGenericDeclarationRHS(b.Program.Compiler.fs,pkg,scope,constraint,tv.Type){return fail()}
  for _,id:=range field.Names{
   if id==nil||j>=named.TypeParams().Len(){return fail()}
   param:=named.TypeParams().At(j)
   if param==nil||param.Index()!=j||!typedIRLocalGenericDeclarationTypePresent(param.Constraint())||
      !typedIRLocalGenericDeclarationEffectiveConstraint(tv.Type,param.Constraint()){return fail()}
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
