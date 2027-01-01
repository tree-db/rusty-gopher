package compiler

import (
 "bytes"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "reflect"
)

// The ordinary recovery source receipt owns no lowering capability. It
// captures the original checked AST pointers and parent field/ordinals before
// the IRProgram leaves construction. Each reached file is then independently
// reparsed once from its immutable original bytes. Subsequent proof checks
// rejoin current source bytes, owner, pointer path, and actual syntax, never a
// cached boolean. There is no loader-side registry.
type typedIRRecoverSourceOwners struct {
 program *IRProgram
 files map[IRFileID]*typedIRRecoverSourceFile
}
type typedIRRecoverSourceStep struct {
 parent ast.Node
 field,index int // -1 means a direct field rather than a slice element
}
type typedIRRecoverSourceNode struct {
 parsed ast.Node
 path []typedIRRecoverSourceStep
}
type typedIRRecoverSourceFile struct {
 pkg *Package
 info *types.Info
 checked *types.Package
 fset *token.FileSet
 tokenFile *token.File
 root,parsed *ast.File
 physical,path string
 source []byte
 nodes map[ast.Node]typedIRRecoverSourceNode
 defs,uses map[*ast.Ident]types.Object
}

func typedIRRecoverSourceNodeValue(v reflect.Value)ast.Node{
 if !v.IsValid()||!v.CanInterface(){return nil}
 n,ok:=v.Interface().(ast.Node);if !ok||n==nil{return nil}
 x:=reflect.ValueOf(n)
 if x.Kind()!=reflect.Ptr||x.IsNil(){return nil}
 return n
}
func typedIRRecoverSourceChild(n ast.Node,field,index int)ast.Node{
 v:=reflect.ValueOf(n)
 if v.Kind()!=reflect.Ptr||v.IsNil()||v.Elem().Kind()!=reflect.Struct||field<0||field>=v.Elem().NumField(){return nil}
 child:=v.Elem().Field(field)
 if index>=0{
  if child.Kind()!=reflect.Slice||index>=child.Len(){return nil}
  child=child.Index(index)
 }
 return typedIRRecoverSourceNodeValue(child)
}
func typedIRRecoverIndexSourceNodes(r *typedIRRecoverSourceFile,live ast.Node,path []typedIRRecoverSourceStep)bool{
 if live==nil{return false}
 // Comments are part of the independently parsed syntax comparison, but
 // comment lists can also contain parser bookkeeping aliases. Only actual
 // semantic AST children have source ownership paths.
 switch live.(type){case *ast.Comment,*ast.CommentGroup:return true}
 if _,duplicate:=r.nodes[live];duplicate{return false}
 r.nodes[live]=typedIRRecoverSourceNode{path:append([]typedIRRecoverSourceStep(nil),path...)}
 if id,ok:=live.(*ast.Ident);ok{r.defs[id]=r.info.Defs[id];r.uses[id]=r.info.Uses[id]}
 v:=reflect.ValueOf(live).Elem()
 for field:=0;field<v.NumField();field++{
  if _,file:=live.(*ast.File);file{
   // File.Decls is the actual owning path. These are auxiliary parser
   // indexes, not independent source occurrences.
   switch v.Type().Field(field).Name{case "Imports","Unresolved","Comments","Scope":continue}
  }
  child:=v.Field(field)
  if child.Kind()==reflect.Slice{
   for index:=0;index<child.Len();index++{
    n:=typedIRRecoverSourceNodeValue(child.Index(index));if n==nil{continue}
    step:=typedIRRecoverSourceStep{live,field,index}
    if !typedIRRecoverIndexSourceNodes(r,n,append(path,step)){return false}
   }
  }else if n:=typedIRRecoverSourceNodeValue(child);n!=nil{
   step:=typedIRRecoverSourceStep{live,field,-1}
   if !typedIRRecoverIndexSourceNodes(r,n,append(path,step)){return false}
  }
 }
 return true
}

// Capture programs with an actual original checked recover use or an
// actual generic type-parameter assertion occurrence, whose standalone
// shared leaf source proof is also used without a recovery plan. This
// is source custody only; the actual recovery trigger remains unchanged.
// No file acquires lowering/emit authority by capture.
func typedIRRecoverCaptureOriginalSourceOwners(p *IRProgram){
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.recoverSourceOwners!=nil{return}
 trigger:=false
 for _,row:=range p.Packages[1:]{
  if row.Source==nil||row.Source.Info==nil{continue}
  for _,obj:=range row.Source.Info.Uses{if obj==types.Universe.Lookup("recover"){trigger=true;break}}
  if !trigger{
   for expr,tv:=range row.Source.Info.Types{
    assertion,ok:=expr.(*ast.TypeAssertExpr)
    if !ok||assertion==nil||assertion.Type==nil||!tv.IsValue(){continue}
    target,known:=row.Source.Info.Types[ast.Unparen(assertion.Type)]
    if known&&target.IsType(){if parameter,ok:=target.Type.(*types.TypeParam);ok&&parameter!=nil{trigger=true;break}}
   }
  }
 }
 if !trigger{return}
 cache:=&typedIRRecoverSourceOwners{p,map[IRFileID]*typedIRRecoverSourceFile{}}
 for i:=1;i<len(p.Files);i++{
  row:=p.Files[i];pkg:=p.SourcePackage(row.Package)
  if row.ID!=IRFileID(i)||row.AST==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||p.fileIDs[row.AST]!=row.ID||len(row.Source)==0{continue}
  tf:=p.Compiler.fs.File(row.AST.Pos());if tf==nil||tf.Size()!=len(row.Source){continue}
  r:=&typedIRRecoverSourceFile{pkg:pkg,info:pkg.Info,checked:pkg.Type,fset:p.Compiler.fs,tokenFile:tf,root:row.AST,
   physical:row.Physical,path:row.Path,source:append([]byte(nil),row.Source...),
   nodes:map[ast.Node]typedIRRecoverSourceNode{},defs:map[*ast.Ident]types.Object{},uses:map[*ast.Ident]types.Object{}}
  if typedIRRecoverIndexSourceNodes(r,row.AST,nil){cache.files[row.ID]=r}
 }
 p.recoverSourceOwners=cache
}

func typedIRRecoverOriginalSourceFile(p *IRProgram,pkg *Package,id IRFileID)(*typedIRRecoverSourceFile,bool){
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||
    id==0||int(id)>=len(p.Files){return nil,false}
 row:=p.Files[id]
 if row.ID!=id||row.AST==nil||p.SourcePackage(row.Package)!=pkg||p.fileIDs[row.AST]!=id||len(row.Source)==0{return nil,false}
 owners:=0;for _,f:=range pkg.Files{if f==row.AST{owners++}}
 if owners!=1{return nil,false}
 tf:=p.Compiler.fs.File(row.AST.Pos())
 if tf==nil||tf.Size()!=len(row.Source){return nil,false}
 cache:=p.recoverSourceOwners
 if cache==nil||cache.program!=p{return nil,false}
 r:=cache.files[id]
 if r==nil||r.pkg!=pkg||r.info!=pkg.Info||r.checked!=pkg.Type||r.fset!=p.Compiler.fs||r.tokenFile!=tf||r.root!=row.AST||r.path!=row.Path||r.physical!=row.Physical||!bytes.Equal(r.source,row.Source){return nil,false}
 if r.parsed!=nil{return r,true}
 // First-use parsing must not certify borrowed same-span nodes already
 // substituted after program construction, even when DeepEqual is true.
 for live:=range r.nodes{if !r.currentPath(live){return nil,false}}
 for id,d:=range r.defs{if r.info.Defs[id]!=d||r.info.Uses[id]!=r.uses[id]{return nil,false}}
 fs:=token.NewFileSet()
 // Reproduce the exact original token.Pos coordinate system, including
 // explicit source offsets, without modifying the compiler's FileSet.
 if tf.Base()>1{fs.AddFile("",1,tf.Base()-2)}
 original,err:=parser.ParseFile(fs,tf.Name(),r.source,parser.ParseComments|parser.SkipObjectResolution)
 if err!=nil||original==nil||!reflect.DeepEqual(row.AST,original){return nil,false}
 counterparts:=map[ast.Node]ast.Node{}
 for live,occurrence:=range r.nodes{
  current:=ast.Node(original)
  for _,step:=range occurrence.path{current=typedIRRecoverSourceChild(current,step.field,step.index);if current==nil{return nil,false}}
  if reflect.TypeOf(live)!=reflect.TypeOf(current){return nil,false}
  counterparts[live]=current
 }
 for live,current:=range counterparts{occurrence:=r.nodes[live];occurrence.parsed=current;r.nodes[live]=occurrence}
 r.parsed=original
 return r,true
}
func(r *typedIRRecoverSourceFile) currentPath(node ast.Node)bool{
 if r==nil||node==nil{return false}
 occurrence,known:=r.nodes[node];if !known{return false}
 current:=ast.Node(r.root)
 for _,step:=range occurrence.path{
  if current!=step.parent{return false}
  current=typedIRRecoverSourceChild(current,step.field,step.index)
 }
 return current==node
}
func(r *typedIRRecoverSourceFile) current(node ast.Node)bool{
 if !r.currentPath(node)||r.parsed==nil||r.nodes[node].parsed==nil||!reflect.DeepEqual(node,r.nodes[node].parsed){return false}
 valid:=true
 ast.Inspect(node,func(n ast.Node)bool{
  if n==nil{return valid}
  switch n.(type){case *ast.Comment,*ast.CommentGroup:return valid}
  if !r.currentPath(n){valid=false;return false}
  if id,ok:=n.(*ast.Ident);ok{
   d,dk:=r.defs[id];u,uk:=r.uses[id]
   if !dk||!uk||r.info.Defs[id]!=d||r.info.Uses[id]!=u{valid=false}
  }
  return valid
 })
 return valid
}
func typedIRRecoverCurrentSourceRole(p *IRProgram,pkg *Package,node ast.Node)bool{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||node==nil||!node.Pos().IsValid()||node.End()<=node.Pos(){return false}
 tf:=p.Compiler.fs.File(node.Pos());if tf==nil||p.Compiler.fs.File(node.End()-1)!=tf{return false}
 var id IRFileID
 for i:=1;i<len(p.Files);i++{
  row:=p.Files[i]
  if row.AST==nil||p.Compiler.fs.File(row.AST.Pos())!=tf{continue}
  if id!=0||row.ID!=IRFileID(i){return false};id=row.ID
 }
 r,ok:=typedIRRecoverOriginalSourceFile(p,pkg,id)
 return ok&&r.current(node)
}

// A cached local checked declaration can depend on any original owner
// file (aliases, embedded type constraints, inherited Const/iota, etc.).
// Rejoin the entire original source package rather than invent a partial
// dependency evaluator or a second package checker at each proof boundary.
func typedIRRecoverOriginalDeclarationPackage(p *IRProgram,pkg *Package)bool{
 if p==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil{return false}
 var owner *IRPackage
 for i:=1;i<len(p.Packages);i++{
  if p.Packages[i].Source!=pkg{continue}
  if owner!=nil{return false};owner=&p.Packages[i]
 }
 if owner==nil||len(owner.Files)!=len(pkg.Files)||len(pkg.Files)==0{return false}
 seen:=map[*ast.File]bool{}
 for _,id:=range owner.Files{
  r,ok:=typedIRRecoverOriginalSourceFile(p,pkg,id)
  if !ok||seen[r.root]||!r.current(r.root){return false}
  seen[r.root]=true
 }
 for _,f:=range pkg.Files{if !seen[f]{return false}}
 // No foreign constant declaration authority is added. All original
 // owner source files must still occupy their exact independent roster.
 return true
}
// Direct fresh type-expression checking still uses the old checked
// package's local TypeName object graph. If the expression reaches a local
// declared type (not a lexical type parameter or Universe name), rejoin
// all original owner source declaration syntax and original checked uses.
// This closes alias/embedded dependency edits without following guessed
// type-set expression forms or affecting foreign package policy.
func typedIRRecoverOriginalLocalTypeDependencies(p *IRProgram,pkg *Package,expr ast.Expr)bool{
 if p==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||expr==nil{return false}
 local,valid:=false,true
 ast.Inspect(expr,func(node ast.Node)bool{
  id,ok:=node.(*ast.Ident);if !ok{return valid}
  name,ok:=pkg.Info.Uses[id].(*types.TypeName);if !ok{return valid}
  if name==nil||!typedIRRecoverCapturedCurrentType(name.Type()){valid=false;return false}
  if name.Pkg()!=pkg.Type{return valid}
  if _,param:=name.Type().(*types.TypeParam);!param{local=true}
  return valid
 })
 return valid&&(!local||typedIRRecoverOriginalDeclarationPackage(p,pkg))
}

// A dormant method is checked at its original declaration, not a
// lexical function binding. Its receiver and signature source roles
// are enough for identity; an unused method body is not inspected here.
func typedIRRecoverCurrentMethodSource(p *IRProgram,pkg *Package,decl *ast.FuncDecl,method *types.Func,sig *types.Signature)bool{
 if p==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||decl==nil||decl.Name==nil||decl.Recv==nil||decl.Type==nil||
    method==nil||sig==nil||method.Type()!=sig||method.Pkg()!=pkg.Type||sig.Recv()==nil||
    pkg.Info.Defs[decl.Name]!=method||pkg.Info.Uses[decl.Name]!=nil||decl.Name.Name!=method.Name()||decl.Name.Pos()!=method.Pos(){return false}
 return typedIRRecoverCurrentSourceRole(p,pkg,decl.Name)&&typedIRRecoverCurrentSourceRole(p,pkg,decl.Recv)&&
  typedIRRecoverCurrentSourceRole(p,pkg,decl.Type)&&typedIRRecoverOriginalLocalTypeDependencies(p,pkg,decl.Type)
}

// A struct field is a checked definition, not a lexical scope binding.
// Rejoin its exact original field-name occurrence and actual struct
// member ownership; never exempt a generic origin or a borrowed Def.
func typedIRRecoverCurrentStructMemberDef(p *IRProgram,pkg *Package,id *ast.Ident,object types.Object)bool{
 v,ok:=object.(*types.Var)
 if !ok||v==nil||!v.IsField()||v.Parent()!=nil||id==nil||pkg==nil||pkg.Info==nil||v.Pkg()!=pkg.Type||
    v.Name()!=id.Name||v.Pos()!=id.Pos()||pkg.Info.Defs[id]!=v||pkg.Info.Uses[id]!=nil||!typedIRRecoverCurrentSourceRole(p,pkg,id){return false}
 r,ok:=typedIRRecoverOriginalSourceFile(p,pkg,p.SpanNode(id).File);if !ok{return false}
 occurrence,ok:=r.nodes[id];if !ok||len(occurrence.path)<3{return false}
 steps:=occurrence.path;field,fok:=steps[len(steps)-1].parent.(*ast.Field)
 list,lok:=steps[len(steps)-2].parent.(*ast.FieldList)
 owner,ook:=steps[len(steps)-3].parent.(*ast.StructType)
 if !fok||!lok||!ook||field==nil||list==nil||owner==nil||owner.Fields!=list{return false}
 count:=0;for _,name:=range field.Names{if name==id{count++}}
 return count==1&&r.current(field)
}

// An explicit interface member is not a lexical definition. Rejoin the
// original owning syntax and the actual checked explicit method object,
// never exempt an arbitrary same-name function or an actual origin use.
func typedIRRecoverCurrentInterfaceMemberDef(p *IRProgram,pkg *Package,id *ast.Ident,object types.Object)bool{
 method,ok:=object.(*types.Func)
 if !ok||method==nil||method.Parent()!=nil||id==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||method.Pkg()!=pkg.Type||
    method.Name()!=id.Name||method.Pos()!=id.Pos()||pkg.Info.Defs[id]!=method||pkg.Info.Uses[id]!=nil||!typedIRRecoverCurrentSourceRole(p,pkg,id){return false}
 if sig,ok:=method.Type().(*types.Signature);!ok||sig==nil{return false}
 r,ok:=typedIRRecoverOriginalSourceFile(p,pkg,p.SpanNode(id).File);if !ok{return false}
 occurrence,ok:=r.nodes[id];if !ok||len(occurrence.path)<3{return false}
 steps:=occurrence.path;field,fok:=steps[len(steps)-1].parent.(*ast.Field)
 list,lok:=steps[len(steps)-2].parent.(*ast.FieldList)
 owner,ook:=steps[len(steps)-3].parent.(*ast.InterfaceType)
 if !fok||!lok||!ook||field==nil||list==nil||owner==nil||owner.Methods!=list||len(field.Names)!=1||field.Names[0]!=id{return false}
 if typ,ok:=field.Type.(*ast.FuncType);!ok||typ==nil{return false}
 if !r.current(owner){return false}
 tv,known:=pkg.Info.Types[owner]
 if !known||!tv.IsType()||tv.Type==nil||!typedIRRecoverCapturedCurrentType(tv.Type){return false}
 iface,ok:=types.Unalias(tv.Type).Underlying().(*types.Interface);if !ok||iface==nil{return false}
 matches:=0
 for n:=0;n<iface.NumExplicitMethods();n++{if iface.ExplicitMethod(n)==method{matches++}}
 return matches==1
}

func typedIRRecoverOriginalConstantDependencies(p *IRProgram,pkg *Package,expr ast.Expr)bool{
 if p==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||expr==nil{return false}
 checkedPackage:=false
 visited:=map[*types.Const]bool{}
 var check func(*ast.Ident,*types.Const)bool
 check=func(use *ast.Ident,c *types.Const)bool{
  if use==nil||c==nil||use.Name!=c.Name()||pkg.Info.Uses[use]!=c{return false}
  scope:=pkg.Type.Scope().Innermost(use.Pos());if scope==nil{return false}
  _,actual:=scope.LookupParent(use.Name,use.Pos());if actual!=c{return false}
  if c.Pkg()==nil{return types.Universe.Lookup(c.Name())==c}
  if c.Pkg()!=pkg.Type{return false}
  if !checkedPackage{
   if !typedIRRecoverOriginalDeclarationPackage(p,pkg){return false};checkedPackage=true
  }
  if visited[c]{return true};visited[c]=true
  var def *ast.Ident
  for id,obj:=range pkg.Info.Defs{
   if obj!=c{continue}
   if def!=nil{return false};def=id
  }
  if !typedIRRecoverCurrentLexicalObjectDef(pkg,def,c)||!typedIRRecoverCurrentSourceRole(p,pkg,def){return false}
  row:=p.SpanNode(def)
  r,ok:=typedIRRecoverOriginalSourceFile(p,pkg,row.File);if !ok{return false}
  occurrence,ok:=r.nodes[def];if !ok||len(occurrence.path)<2{return false}
  spec,ok:=occurrence.path[len(occurrence.path)-1].parent.(*ast.ValueSpec)
  group,gok:=occurrence.path[len(occurrence.path)-2].parent.(*ast.GenDecl)
  if !ok||!gok||group.Tok!=token.CONST||!r.current(group){return false}
  names:=0;for _,id:=range spec.Names{if id==def{names++}}
  if names!=1{return false}
  valid:=true
  ast.Inspect(group,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{
    if dependency,yes:=pkg.Info.Uses[id].(*types.Const);yes&&!check(id,dependency){valid=false}
   }
   return valid
  })
  return valid
 }
 valid:=true
 ast.Inspect(expr,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok{
   if c,yes:=pkg.Info.Uses[id].(*types.Const);yes&&!check(id,c){valid=false}
  }
  return valid
 })
 return valid
}
