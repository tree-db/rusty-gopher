package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
)

// One checker-owned body receipt is shared by the original local generic
// TypeSpecs in that actual enclosing declaration. This captures parser-
// owned expression types as well as direct checked indexed type uses:
// a copied aggregate or ordinary alias must not borrow another valid
// source occurrence merely because the two raw types have equal layout.
type typedIRLocalGenericBodyReceipt struct {
 file *ast.File
 declaration *ast.FuncDecl
 body *ast.BlockStmt
 owner *types.Func
 info *types.Info
 nodes []typedIRLocalGenericASTSourceNode
 bindings []typedIRLocalGenericASTBinding
 entries []typedIRLocalGenericBodyEntry
 origins map[*types.TypeName]*ast.TypeSpec
 rawUses map[*types.Named]*types.TypeName
}
type typedIRLocalGenericBodyEntry struct {
 node ast.Node
 typed types.TypeAndValue
 typedOK bool
 selection *types.Selection
 selectionOK bool
 implicit types.Object
 implicitOK bool
 scope *types.Scope
 scopeOK bool
}

func typedIRLocalGenericBodyEntries(nodes []typedIRLocalGenericASTSourceNode,info *types.Info)([]typedIRLocalGenericBodyEntry,bool){
 if info==nil||len(nodes)==0{return nil,false}
 result:=make([]typedIRLocalGenericBodyEntry,0,len(nodes))
 for _,row:=range nodes{
  n:=row.node
  if n==nil{return nil,false}
  var e typedIRLocalGenericBodyEntry
  e.node=n
  if x,ok:=n.(ast.Expr);ok{e.typed,e.typedOK=info.Types[x]}
  if x,ok:=n.(*ast.SelectorExpr);ok{e.selection,e.selectionOK=info.Selections[x]}
  e.implicit,e.implicitOK=info.Implicits[n]
  e.scope,e.scopeOK=info.Scopes[n]
  result=append(result,e)
 }
 return result,true
}
func typedIRLocalGenericBodyEntriesEqual(a,b []typedIRLocalGenericBodyEntry)(ok bool){
 defer func(){if recover()!=nil{ok=false}}()
 if len(a)==0||len(a)!=len(b){return false}
 for j,x:=range a{
  y:=b[j]
  // Checked TypeAndValue retains the original private operand mode,
  // exact checker Type and constant value; no name/shape comparison.
  if x.node!=y.node||x.typedOK!=y.typedOK||x.typed!=y.typed||
     x.selection!=y.selection||x.selectionOK!=y.selectionOK||
     x.implicit!=y.implicit||x.implicitOK!=y.implicitOK||
     x.scope!=y.scope||x.scopeOK!=y.scopeOK{return false}
 }
 return true
}
func typedIRLocalGenericBodyRawUses(entries []typedIRLocalGenericBodyEntry,bindings []typedIRLocalGenericASTBinding,origins map[*types.TypeName]*ast.TypeSpec)(map[*types.Named]*types.TypeName,bool){
 out:=map[*types.Named]*types.TypeName{}
 add:=func(t types.Type)bool{
  if !typedIRLocalGenericDeclarationTypePresent(t){return false}
  named,ok:=types.Unalias(t).(*types.Named)
  if !ok||named==nil{return true}
  origin:=named.Origin()
  if origin==nil||origin.Obj()==nil{return false}
  if origins[origin.Obj()]==nil{return true}
  if typedIRArgLen(named.TypeArgs())==0{return true} // template only
  if typedIRArgLen(named.TypeArgs())!=typedIRParamLen(origin.TypeParams()){return false}
  out[named]=origin.Obj()
  return true
 }
 for _,e:=range entries{
  if !e.typedOK{continue}
  // The checker records a no-result call as novalue with a typed nil
  // *types.Tuple. It has no value type to materialize; keep the exact
  // TypeAndValue in the body receipt, but do not walk it as a type use.
  if e.typed.IsVoid(){
   tuple,ok:=e.typed.Type.(*types.Tuple)
   if !ok||tuple!=nil||e.typed.Value!=nil{return nil,false}
   continue
  }
  if !add(e.typed.Type){return nil,false}
 }
 for _,b:=range bindings{
  if b.instanceOK{
   if !add(b.instanceType){return nil,false}
   // Actual inference may expose a direct checked local Named only in
   // this original ordered TypeArgs roster (the function instanceType
   // itself is a signature). These argument pointers are already joined
   // by the immutable checked AST binding receipt before every reuse.
   for _,arg:=range b.arguments{if !add(arg){return nil,false}}
  }
 }
 return out,true
}
func typedIRCaptureLocalGenericBodies(sources map[*ast.TypeSpec]typedIRLocalGenericRHSSource,info *types.Info){
 if len(sources)==0||info==nil{return}
 bodies:=map[*ast.FuncDecl]*typedIRLocalGenericBodyReceipt{}
 bad:=map[*ast.FuncDecl]bool{}
 for spec,source:=range sources{
  if spec==nil||spec.Name==nil||source.declaration==nil||source.file==nil||source.declaration.Body==nil||bad[source.declaration]{continue}
  obj,ok:=info.Defs[spec.Name].(*types.TypeName)
  if !ok||obj==nil||obj.IsAlias(){continue}
  named,ok:=obj.Type().(*types.Named)
  if !ok||named==nil||named.Origin()!=named||named.Obj()!=obj||typedIRParamLen(named.TypeParams())==0{continue}
  b:=bodies[source.declaration]
  if b==nil{
   owner,ok:=info.Defs[source.declaration.Name].(*types.Func)
   if !ok||owner==nil||owner.Origin()!=owner{continue}
   b=&typedIRLocalGenericBodyReceipt{file:source.file,declaration:source.declaration,body:source.declaration.Body,owner:owner,info:info,origins:map[*types.TypeName]*ast.TypeSpec{}}
   bodies[source.declaration]=b
  }
  if b.file!=source.file||b.origins[obj]!=nil{bad[source.declaration]=true;delete(bodies,source.declaration);continue}
  b.origins[obj]=spec
 }
 for _,b:=range bodies{
  var ok bool
  b.nodes,ok=typedIRLocalGenericASTSubtree(b.body);if !ok{continue}
  b.bindings,ok=typedIRLocalGenericASTBindings(b.nodes,info);if !ok{continue}
  b.entries,ok=typedIRLocalGenericBodyEntries(b.nodes,info);if !ok{continue}
  b.rawUses,ok=typedIRLocalGenericBodyRawUses(b.entries,b.bindings,b.origins);if !ok{continue}
  for _,spec:=range b.origins{
   source:=sources[spec]
   source.bodyReceipt=b
   sources[spec]=source
  }
 }
}
func (b *typedIRLocalGenericBodyReceipt) current(pkg *Package,decl *ast.FuncDecl)(ok bool){
 defer func(){if recover()!=nil{ok=false}}()
 if b==nil||pkg==nil||pkg.Info==nil||pkg.Info!=b.info||pkg.Type==nil||
    decl==nil||decl!=b.declaration||decl.Body!=b.body||b.owner==nil||b.owner.Pkg()!=pkg.Type||
    pkg.Info.Defs[decl.Name]!=b.owner||b.file==nil{return false}
 files,decls:=0,0
 for _,file:=range pkg.Files{if file==b.file{files++}}
 for _,d:=range b.file.Decls{if d==decl{decls++}}
 if files!=1||decls!=1||len(b.origins)==0{return false}
 for obj,spec:=range b.origins{
  if obj==nil||spec==nil||spec.Name==nil||pkg.Info.Defs[spec.Name]!=obj{return false}
  source,recorded:=pkg.typedIRLocalGenericRHS[spec]
  if !recorded||source.bodyReceipt!=b||!typedIRCurrentLocalGenericSource(pkg,decl,spec,source){return false}
 }
 nodes,valid:=typedIRLocalGenericASTSubtree(b.body)
 if !valid||!typedIRLocalGenericASTEqual(nodes,b.nodes){return false}
 bindings,valid:=typedIRLocalGenericASTBindings(nodes,pkg.Info)
 if !valid||!typedIRLocalGenericASTBindingsEqual(bindings,b.bindings){return false}
 entries,valid:=typedIRLocalGenericBodyEntries(nodes,pkg.Info)
 if !valid||!typedIRLocalGenericBodyEntriesEqual(entries,b.entries){return false}
 uses,valid:=typedIRLocalGenericBodyRawUses(entries,bindings,b.origins)
 if !valid||len(uses)!=len(b.rawUses){return false}
 for named,obj:=range uses{if b.rawUses[named]!=obj{return false}}
 return true
}

// First bounded families admit only independent closed constraints.
// This is not a range-storage predicate: constraint-only interfaces and
// unions are genuine checker metadata here, traversed for free params.
func typedIRLocalGenericConstraintClosed(t types.Type)bool{
 seen:=map[types.Type]bool{}
 var closed func(types.Type)bool
 closed=func(t types.Type)bool{
  if !typedIRLocalGenericDeclarationTypePresent(t){return false}
  t=types.Unalias(t)
  if !typedIRLocalGenericDeclarationTypePresent(t){return false}
  if seen[t]{return true};seen[t]=true
  switch x:=t.(type){
  case *types.TypeParam:return false
  case *types.Named:
   if typedIRArgLen(x.TypeArgs())!=typedIRParamLen(x.TypeParams()){return false}
   for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if !closed(x.TypeArgs().At(j)){return false}}
   return closed(x.Underlying())
  case *types.Basic:return x.Kind()!=types.Invalid
  case *types.Pointer:return closed(x.Elem())
  case *types.Slice:return closed(x.Elem())
  case *types.Array:return closed(x.Elem())
  case *types.Chan:return closed(x.Elem())
  case *types.Map:return closed(x.Key())&&closed(x.Elem())
  case *types.Struct:
   for j:=0;j<x.NumFields();j++{if !closed(x.Field(j).Type()){return false}};return true
  case *types.Interface:
   for j:=0;j<x.NumMethods();j++{if !closed(x.Method(j).Type()){return false}}
   for j:=0;j<x.NumEmbeddeds();j++{if !closed(x.EmbeddedType(j)){return false}};return true
  case *types.Union:
   for j:=0;j<x.Len();j++{if !closed(x.Term(j).Type()){return false}};return x.Len()!=0
  case *types.Signature:
   if typedIRParamLen(x.TypeParams())!=0||typedIRParamLen(x.RecvTypeParams())!=0{return false}
   if x.Recv()!=nil&&!closed(x.Recv().Type()){return false}
   for _,tuple:=range []*types.Tuple{x.Params(),x.Results()}{for j:=0;j<tuple.Len();j++{if !closed(tuple.At(j).Type()){return false}}}
   return true
  default:return false
  }
 }
 return closed(t)
}

type typedIRConcreteLocalGenericFamily struct{
 origin *types.Named
 args []types.Type
 concrete *types.Named
}
func (s *typedIRSubstitution) checkedLocalGenericFamily(x *types.Named)(result types.Type,err error){
 if x==nil||x.Origin()==nil||x.Origin().Obj()==nil{return nil,fmt.Errorf("missing local generic family")}
 origin,obj:=x.Origin(),x.Origin().Obj()
 fail:=func(reason string)(types.Type,error){return nil,fmt.Errorf("generic local type with its own type parameters is not yet lowered: %s (%s)",obj.Name(),reason)}
 if s.localGenericProgram==nil||!typedIRLocalGenericDeclarationOrdinary(s.localGenericProgram)||
    s.localGenericPackage==nil||s.localGenericPackage.Info==nil||s.localGenericPackage.Type==nil||s.owner==nil||s.templateLocalOwners[obj]!=s.owner||len(s.bindings)==0||
    s.localGenericProgram.SourcePackage(s.localGenericProgram.packageIDs[s.localGenericPackage.Type])!=s.localGenericPackage{
  return fail("missing actual ordinary enclosing owner")
 }
 // A distinct source-owned family can occur in an ordered type argument.
 // Re-entering the same origin or introducing any family while expanding
 // an underlying type remains closed; no recursive placeholders escape.
 if s.localGenericUnderlying||s.localGenericActive[origin]{return fail("recursive or nested owned local generic family")}
 n:=typedIRParamLen(origin.TypeParams())
 if n==0||typedIRArgLen(x.TypeArgs())!=n{return fail("unbound local type template")}
 var body *typedIRLocalGenericBodyReceipt
 for spec,source:=range s.localGenericPackage.typedIRLocalGenericRHS{
  if spec==nil||spec.Name==nil||s.localGenericPackage.Info.Defs[spec.Name]!=obj{continue}
  if body!=nil||source.declaration!=s.owner||source.bodyReceipt==nil{return fail("different original checked type declaration")}
  body=source.bodyReceipt
 }
 if body==nil||!body.current(s.localGenericPackage,s.owner)||body.rawUses[x]!=obj||
    s.localGenericBody!=nil&&s.localGenericBody!=body{return fail("different original checked concrete source occurrence")}
 for j:=0;j<n;j++{if !typedIRLocalGenericConstraintClosed(origin.TypeParams().At(j).Constraint()){return fail("dependent local generic constraint")}}

 // Resolve source arguments and verify the independently instantiated
 // checker shape before committing one new per-outer nominal identity.
 // On refusal no new family or partial substitution memo can escape.
 savedMemo:=map[types.Type]types.Type{}
 for k,v:=range s.memo{savedMemo[k]=v}
 savedMethods:=map[*types.Func]*types.Func{}
 for k,v:=range s.interfaceMethodOrigins{savedMethods[k]=v}
 savedFamilyCount:=len(s.localGenericFamilies)
 savedBody:=s.localGenericBody
 savedUnderlying:=s.localGenericUnderlying
 if s.localGenericActive==nil{s.localGenericActive=map[*types.Named]bool{}}
 s.localGenericActive[origin]=true
 committed:=false
 defer func(){
  delete(s.localGenericActive,origin)
  s.localGenericUnderlying=savedUnderlying
  if !committed{
   s.localGenericFamilies=s.localGenericFamilies[:savedFamilyCount]
   s.localGenericBody=savedBody
   for k:=range s.memo{delete(s.memo,k)}
   for k,v:=range savedMemo{s.memo[k]=v}
   for k:=range s.interfaceMethodOrigins{delete(s.interfaceMethodOrigins,k)}
   for k,v:=range savedMethods{s.interfaceMethodOrigins[k]=v}
  }
 }()
 args:=typedIRCopyTypeArgs(x.TypeArgs())
 for j,arg:=range args{
  actual,e:=s.Type(arg);if e!=nil{return nil,e};args[j]=actual
 }
 for _,family:=range s.localGenericFamilies{
  if family.origin==origin&&typedIRSameArgs(family.args,args){
   if family.concrete==nil{return fail("different committed family")}
   committed=true;return family.concrete,nil
  }
 }
 check,e:=types.Instantiate(s.context,origin,args,true)
 if e!=nil{return nil,e}
 ck,ok:=check.(*types.Named)
 if !ok||ck==nil||ck.Origin()!=origin||!typedIRSameArgs(typedIRCopyTypeArgs(ck.TypeArgs()),args){return fail("different checker instance")}
 if x.NumMethods()!=0||ck.NumMethods()!=0{return fail("local method materialization")}
 s.localGenericUnderlying=true
 underlying,e:=s.Type(x.Underlying());if e!=nil{return nil,e}
 rechecked,e:=s.Type(ck.Underlying());if e!=nil{return nil,e}
 if !types.Identical(underlying,rechecked){return fail("different independently materialized checker shape")}
 concrete:=types.NewNamed(types.NewTypeName(obj.Pos(),obj.Pkg(),obj.Name(),nil),underlying,nil)
 s.localGenericBody=body
 s.localGenericFamilies=append(s.localGenericFamilies,typedIRConcreteLocalGenericFamily{origin:origin,args:append([]types.Type(nil),args...),concrete:concrete})
 committed=true
 return concrete,nil
}
