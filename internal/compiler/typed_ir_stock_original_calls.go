package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Private conceptual common original checked stock call snapshot. Fill once
// at the successful ordinary cfg.Check boundary before Package publication.
// This is custody, not a provider, operation grant, or startup proof.
type typedIRStockOriginalSelector struct { path, operation string }
// Immutable caller-owned selector roster. Capture has no readiness or
// provider admission effect; only explicit consumers may use these rows.
func typedIRStockOriginalSelectors()[]typedIRStockOriginalSelector{
 return []typedIRStockOriginalSelector{{"flag","Bool"},{"flag","String"},{"flag","Parse"},{"flag","Args"},{"flag","PrintDefaults"},{"sort","Search"},{"sort","Sort"},{"sort","Stable"},{"sort","Slice"},{"io","WriteString"},{"path","Join"},{"unicode","IsLetter"},{"unicode","IsDigit"},{"unicode","IsSpace"},{"log","SetFlags"},{"log","SetPrefix"},{"log","Printf"},{"log","Fatalf"}}
}
type typedIRStockOriginalTypeValue struct {
 present bool
 typ types.Type
 value bool
 constantKind constant.Kind
 constantText string
 flags [8]bool
}
type typedIRStockOriginalCheckedNode struct {
 tree typedIRLocalGenericASTSourceNode
 expr typedIRStockOriginalTypeValue
 usePresent,defPresent,implicitPresent,scopePresent,selectionPresent,instancePresent bool
 use,def,implicit types.Object
 scope *types.Scope
 selection *types.Selection
 instanceType types.Type
 instanceArgs []types.Type
}
type typedIRStockOriginalCall struct {
 file *ast.File
 owner ast.Decl
 ownerIndex int
 call *ast.CallExpr
 origin *types.Func
 qualifier *ast.Ident
 qualifierObject *types.PkgName
 node []typedIRStockOriginalCheckedNode
 lexical []typedIRStockOriginalLexical
 named []typedIRStockOriginalNamedArgument
}
type typedIRStockOriginalNamedArgument struct{
 argument *ast.Ident
 origin *types.Func
 declaration *ast.FuncDecl
 file *ast.File
 index int
 nodes []typedIRStockOriginalCheckedNode
}
type typedIRStockOriginalLexical struct{
 id *ast.Ident
 fileScope,scope *types.Scope
 object types.Object
}
type typedIRStockOriginalCalls struct{
 self *typedIRStockOriginalCalls
 source *Package
 checked *types.Package
 info *types.Info
 selectors []typedIRStockOriginalSelector
 files []*ast.File
 owners map[ast.Decl][]typedIRStockOriginalCheckedNode
 calls map[*ast.CallExpr]typedIRStockOriginalCall
 initOrder []typedIRStockOriginalInitRow
}
type typedIRStockOriginalInitBinding struct{
 variable *types.Var
 identifier *ast.Ident
 file *ast.File
 declaration *ast.GenDecl
 spec *ast.ValueSpec
 ownerIndex,specIndex,nameIndex int
}
type typedIRStockOriginalInitRow struct{
 row *types.Initializer
 rhs ast.Expr
 lhs []typedIRStockOriginalInitBinding
}
// Preserve the entire checker-order row sequence for relevant packages,
// rather than allowing later coordinated replacement of a source and IR
// initializer. Blank globals are recorded but never grant an owner.
func typedIRStockOriginalInitOrder(source *Package,checked *types.Package)([]typedIRStockOriginalInitRow,bool){
 if source==nil||source.Info==nil||checked==nil{return nil,false}
 bindings:=map[*types.Var]typedIRStockOriginalInitBinding{}
 for _,file:=range source.Files{if file==nil{return nil,false};for ownerIndex,d:=range file.Decls{
  decl,ok:=d.(*ast.GenDecl);if !ok||decl==nil||decl.Tok!=token.VAR{continue}
  for specIndex,s:=range decl.Specs{
   spec,ok:=s.(*ast.ValueSpec);if !ok||spec==nil{return nil,false}
   for nameIndex,id:=range spec.Names{
    if id==nil{return nil,false}
    v,_:=source.Info.Defs[id].(*types.Var)
    if v==nil||v.Pkg()!=checked{return nil,false}
    if id.Name!="_"&&(v.Name()!=id.Name||v.Parent()!=checked.Scope()||checked.Scope().Lookup(id.Name)!=v){return nil,false}
    if _,exists:=bindings[v];exists{return nil,false}
    bindings[v]=typedIRStockOriginalInitBinding{v,id,file,decl,spec,ownerIndex,specIndex,nameIndex}
   }
  }
 }}
 rows:=make([]typedIRStockOriginalInitRow,0,len(source.Info.InitOrder))
 seen:=map[*types.Initializer]bool{}
 for _,row:=range source.Info.InitOrder{
  if row==nil||row.Rhs==nil||len(row.Lhs)==0||seen[row]{return nil,false};seen[row]=true
  original:=typedIRStockOriginalInitRow{row:row,rhs:row.Rhs}
  for _,v:=range row.Lhs{
   b,ok:=bindings[v];if !ok{return nil,false}
   hasRHS:=false
   for _,value:=range b.spec.Values{if value==row.Rhs{hasRHS=true}}
   if !hasRHS{return nil,false}
   original.lhs=append(original.lhs,b)
  }
  rows=append(rows,original)
 }
 return rows,true
}
func typedIRStockOriginalSameInitOrder(a,b []typedIRStockOriginalInitRow)bool{
 if len(a)!=len(b){return false}
 for j,x:=range a{y:=b[j];if x.row!=y.row||x.rhs!=y.rhs||len(x.lhs)!=len(y.lhs){return false}
  for k,v:=range x.lhs{if v!=y.lhs[k]{return false}}
 }
 return true
}
// Only the exact original nonblank single-variable direct RHS call can
// nominate a flag registration initializer. Operation proof stays in
// the consumer and the full current source receipt must first rejoin.
func(r *typedIRStockOriginalCalls) initializerFor(source *Package,checked *types.Package,expected []typedIRStockOriginalSelector,call *ast.CallExpr,variable *types.Var)(*types.Initializer,bool){
 if call==nil||variable==nil||!r.matches(source,checked,expected){return nil,false}
 c,ok:=r.calls[call];if !ok{return nil,false}
 for _,row:=range r.initOrder{
  if row.rhs!=call||len(row.lhs)!=1{continue}
  b:=row.lhs[0]
  if b.variable==variable&&b.identifier.Name!="_"&&b.declaration==c.owner&&b.file==c.file&&b.ownerIndex==c.ownerIndex{return row.row,true}
 }
 return nil,false
}

func typedIRStockOriginalPresent(x any)bool{
 if x==nil{return false};v:=reflect.ValueOf(x);return v.Kind()!=reflect.Ptr||!v.IsNil()
}
func typedIRStockOriginalTypeSnapshot(info *types.Info,expr ast.Expr)typedIRStockOriginalTypeValue{
 tv,ok:=info.Types[expr]
 if !ok{return typedIRStockOriginalTypeValue{}}
 out:=typedIRStockOriginalTypeValue{present:true,typ:tv.Type,flags:[8]bool{tv.IsVoid(),tv.IsType(),tv.IsBuiltin(),tv.IsValue(),tv.IsNil(),tv.Addressable(),tv.Assignable(),tv.HasOk()}}
 if tv.Value!=nil{out.value=true;out.constantKind=tv.Value.Kind();out.constantText=tv.Value.ExactString()}
 return out
}
// The Go 1.26.3 checker explicitly records novalue as (*types.Tuple)(nil)
// (go/types/recording.go). Preserve that exact no-result call receipt;
// no other typed-nil type, contradictory value/mode, or non-call is valid.
func typedIRStockOriginalTypeValueValid(node ast.Node, r typedIRStockOriginalTypeValue)bool{
 if r.flags[0]{
  expr,ok:=node.(ast.Expr)
  if !ok||!r.present||r.value||r.flags!=[8]bool{true}{return false}
  call,ok:=ast.Unparen(expr).(*ast.CallExpr)
  tuple,tupleOK:=r.typ.(*types.Tuple)
  return ok&&call!=nil&&tupleOK&&tuple==nil
 }
 return r.typ==nil||typedIRStockOriginalPresent(r.typ)
}
func typedIRStockOriginalCheckedSubtree(info *types.Info,root ast.Node)([]typedIRStockOriginalCheckedNode,bool){
 if info==nil||root==nil{return nil,false}
 nodes,ok:=typedIRLocalGenericASTSubtree(root);if !ok{return nil,false}
 out:=make([]typedIRStockOriginalCheckedNode,0,len(nodes))
 for _,node:=range nodes{
  r:=typedIRStockOriginalCheckedNode{tree:node}
  r.implicit,r.implicitPresent=info.Implicits[node.node]
  r.scope,r.scopePresent=info.Scopes[node.node]
  if expr,ok:=node.node.(ast.Expr);ok{r.expr=typedIRStockOriginalTypeSnapshot(info,expr)}
  switch n:=node.node.(type){
  case *ast.Ident:
   r.use,r.usePresent=info.Uses[n];r.def,r.defPresent=info.Defs[n]
   if inst,ok:=info.Instances[n];ok{
    if !typedIRStockOriginalPresent(inst.Type)||inst.TypeArgs==nil||inst.TypeArgs.Len()==0{return nil,false}
    r.instancePresent=true;r.instanceType=inst.Type
    for j:=0;j<inst.TypeArgs.Len();j++{t:=inst.TypeArgs.At(j);if !typedIRStockOriginalPresent(t){return nil,false};r.instanceArgs=append(r.instanceArgs,t)}
   }
  case *ast.SelectorExpr:r.selection,r.selectionPresent=info.Selections[n]
  }
  if !typedIRStockOriginalTypeValueValid(node.node,r.expr)||r.use!=nil&&!typedIRStockOriginalPresent(r.use)||r.def!=nil&&!typedIRStockOriginalPresent(r.def)||r.implicit!=nil&&!typedIRStockOriginalPresent(r.implicit){return nil,false}
  out=append(out,r)
 }
 return out,true
}
func typedIRStockOriginalSameNodes(a,b []typedIRStockOriginalCheckedNode)bool{
 if len(a)!=len(b){return false}
 for j,x:=range a{y:=b[j]
  if x.tree!=y.tree||x.expr!=y.expr||x.usePresent!=y.usePresent||x.defPresent!=y.defPresent||
   x.implicitPresent!=y.implicitPresent||x.scopePresent!=y.scopePresent||x.selectionPresent!=y.selectionPresent||
   x.instancePresent!=y.instancePresent||x.use!=y.use||x.def!=y.def||x.implicit!=y.implicit||x.scope!=y.scope||
   x.selection!=y.selection||x.instanceType!=y.instanceType||len(x.instanceArgs)!=len(y.instanceArgs){return false}
  for k,t:=range x.instanceArgs{if t!=y.instanceArgs[k]{return false}}
 }
 return true
}
func typedIRStockOriginalLexicalAt(info *types.Info,file *ast.File,id *ast.Ident)(typedIRStockOriginalLexical,bool){
 var out typedIRStockOriginalLexical
 if info==nil||file==nil||id==nil||!id.Pos().IsValid(){return out,false}
 fs:=info.Scopes[file];if fs==nil{return out,false}
 inner:=fs.Innermost(id.Pos());if inner==nil{return out,false}
 scope,obj:=inner.LookupParent(id.Name,id.Pos())
 checked:=info.Uses[id]
 if scope==nil||!typedIRStockOriginalPresent(checked)||obj!=checked{return out,false}
 return typedIRStockOriginalLexical{id:id,fileScope:fs,scope:scope,object:obj},true
}
func typedIRStockOriginalCallOrigin(info *types.Info,checked *types.Package,call *ast.CallExpr)(*types.Func,*ast.Ident,*types.PkgName,bool){
 var id,qualifier *ast.Ident;var pkgName *types.PkgName
 switch fun:=ast.Unparen(call.Fun).(type){
 case *ast.Ident:id=fun
 case *ast.SelectorExpr:
  id=fun.Sel;qualifier,_=ast.Unparen(fun.X).(*ast.Ident);if qualifier==nil{return nil,nil,nil,false}
  pkgName,_=info.Uses[qualifier].(*types.PkgName);if pkgName==nil{return nil,nil,nil,false}
 default:return nil,nil,nil,false
 }
 fn,_:=info.Uses[id].(*types.Func)
 if !typedIRStockOriginalPresent(fn)||fn.Origin()!=fn||fn.Pkg()==nil||fn.Pkg()==checked||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return nil,nil,nil,false}
 if pkgName!=nil&&pkgName.Imported()!=fn.Pkg(){return nil,nil,nil,false}
 imports:=0;for _,dep:=range checked.Imports(){if dep==fn.Pkg(){imports++}}
 if imports!=1{return nil,nil,nil,false}
 return fn,qualifier,pkgName,true
}

// Selection receives immutable provenance-only rows owned by the ordinary
// loader; matching a canonical checked source call does not make it runnable.
func typedIRCaptureStockOriginalCalls(source *Package,checked *types.Package,selectors []typedIRStockOriginalSelector)(result *typedIRStockOriginalCalls,validResult bool){
 defer func(){if recover()!=nil{result=nil;validResult=false}}()
 if source==nil||checked==nil||source.Info==nil{return nil,false}
 result=&typedIRStockOriginalCalls{source:source,checked:checked,info:source.Info,selectors:append([]typedIRStockOriginalSelector(nil),selectors...),files:append([]*ast.File(nil),source.Files...),owners:map[ast.Decl][]typedIRStockOriginalCheckedNode{},calls:map[*ast.CallExpr]typedIRStockOriginalCall{}}
 result.self=result
 selected:=map[typedIRStockOriginalSelector]bool{}
 for _,row:=range selectors{if row.path==""||row.operation==""||selected[row]{return nil,false};selected[row]=true}
 // Cheap early exit for source packages with no relevant actual direct
 // import. No subtree analysis for unrelated ordinary packages.
 relevant,unicodeContact:=false,false
 for _,dep:=range checked.Imports(){for _,row:=range selectors{if dep.Path()==row.path{relevant=true;if row.path=="unicode"{unicodeContact=true}}}}
 if !relevant{return result,true}
 var initOK bool
 result.initOrder,initOK=typedIRStockOriginalInitOrder(source,checked);if !initOK{return nil,false}
 valid:=true
 for _,file:=range source.Files{
  if file==nil{return nil,false}
  for ownerIndex,owner:=range file.Decls{
  if owner==nil{return nil,false}
  // Capture every original checked declaration contacting the selected
  // Unicode package, not just nominated direct scalar call declarations.
  // A later erased table/contact cannot lend startup authority.
  if unicodeContact{
   contact:=false
   ast.Inspect(owner,func(n ast.Node)bool{
    id,ok:=n.(*ast.Ident);if !ok{return true}
    obj:=source.Info.Uses[id]
    if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="unicode"{contact=true}
    if q,ok:=obj.(*types.PkgName);ok&&q.Imported().Path()=="unicode"{contact=true}
    return !contact
   })
   if contact{rows,ok:=typedIRStockOriginalCheckedSubtree(source.Info,owner);if !ok{return nil,false};result.owners[owner]=rows}
  }
  ast.Inspect(owner,func(n ast.Node)bool{
   if !valid{return false}
   call,ok:=n.(*ast.CallExpr);if !ok{return true}
   fn,qualifier,pkgName,ok:=typedIRStockOriginalCallOrigin(source.Info,checked,call)
   if !ok||!selected[typedIRStockOriginalSelector{fn.Pkg().Path(),fn.Name()}]{return true}
   if _,exists:=result.calls[call];exists{valid=false;return false}
   nodes,ok:=typedIRStockOriginalCheckedSubtree(source.Info,call);if !ok{valid=false;return false}
   if _,exists:=result.owners[owner];!exists{whole,yes:=typedIRStockOriginalCheckedSubtree(source.Info,owner);if !yes{valid=false;return false};result.owners[owner]=whole}
   r:=typedIRStockOriginalCall{file:file,owner:owner,ownerIndex:ownerIndex,call:call,origin:fn,qualifier:qualifier,qualifierObject:pkgName,node:nodes}
   var lexical []*ast.Ident
   if qualifier!=nil{lexical=append(lexical,qualifier)}else if id,yes:=ast.Unparen(call.Fun).(*ast.Ident);yes{lexical=append(lexical,id)}
   for _,arg:=range call.Args{if id,yes:=ast.Unparen(arg).(*ast.Ident);yes{lexical=append(lexical,id)}}
   for _,id:=range lexical{row,yes:=typedIRStockOriginalLexicalAt(source.Info,file,id);if !yes{valid=false;return false};r.lexical=append(r.lexical,row)}
   // A lexical same-package direct named callback argument may have its
   // body outside the call subtree. Preserve that original declaration
   // too, without deciding which argument is a provider callable.
   for _,arg:=range call.Args{
    id,ok:=ast.Unparen(arg).(*ast.Ident);if !ok{continue}
    local,_:=source.Info.Uses[id].(*types.Func)
    if local==nil||local.Pkg()!=checked||local.Parent()!=checked.Scope()||local.Origin()!=local{continue}
    var body *ast.FuncDecl;var bodyFile *ast.File;bodyIndex:=-1
    for _,f:=range source.Files{for index,d:=range f.Decls{
     decl,ok:=d.(*ast.FuncDecl);if !ok||decl.Recv!=nil||source.Info.Defs[decl.Name]!=local{continue}
     if body!=nil{valid=false;return false};body=decl;bodyFile=f;bodyIndex=index
    }}
    if body==nil||body.Body==nil{valid=false;return false}
    nodes,ok:=typedIRStockOriginalCheckedSubtree(source.Info,body);if !ok{valid=false;return false}
    r.named=append(r.named,typedIRStockOriginalNamedArgument{argument:id,origin:local,declaration:body,file:bodyFile,index:bodyIndex,nodes:nodes})
   }
   result.calls[call]=r
   return true
  })
  if !valid{return nil,false}
  }
 }
 return result,true
}

func (r *typedIRStockOriginalCalls) matches(source *Package,checked *types.Package,expected []typedIRStockOriginalSelector)bool{
 if r==nil||r.self!=r||r.source!=source||r.checked!=checked||source==nil||r.info!=source.Info||len(expected)!=len(r.selectors)||len(source.Files)!=len(r.files){return false}
 for j,x:=range expected{if x!=r.selectors[j]{return false}}
 for j,f:=range source.Files{if f!=r.files[j]{return false}}
 now,ok:=typedIRCaptureStockOriginalCalls(source,checked,expected);if !ok||len(now.calls)!=len(r.calls)||len(now.owners)!=len(r.owners)||!typedIRStockOriginalSameInitOrder(r.initOrder,now.initOrder){return false}
 for d,rows:=range r.owners{if !typedIRStockOriginalSameNodes(rows,now.owners[d]){return false}}
 for key,a:=range r.calls{b,ok:=now.calls[key]
  if !ok||a.call!=b.call||a.file!=b.file||a.owner!=b.owner||a.ownerIndex!=b.ownerIndex||a.origin!=b.origin||a.qualifier!=b.qualifier||a.qualifierObject!=b.qualifierObject||
   !typedIRStockOriginalSameNodes(a.node,b.node)||len(a.named)!=len(b.named)||len(a.lexical)!=len(b.lexical){return false}
  for j,x:=range a.lexical{if x!=b.lexical[j]{return false}}
  for j,x:=range a.named{y:=b.named[j];if x.argument!=y.argument||x.origin!=y.origin||x.declaration!=y.declaration||x.file!=y.file||x.index!=y.index||!typedIRStockOriginalSameNodes(x.nodes,y.nodes){return false}}
 }
 return true
}
