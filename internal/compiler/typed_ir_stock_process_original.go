package compiler

// Capture only the checker-owned canonical process occurrences relevant to
// the inherited process ABI, before the checked package is published.
// This is source custody, not a stock or renderer admission decision.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

type typedIRProcessOriginalOccurrence struct{
 file *ast.File
 id *ast.Ident
 object types.Object
 name string
 start,end token.Pos
 parent,outer ast.Node
 selector *ast.SelectorExpr
 qualifier *ast.Ident
 qualifierObject *types.PkgName
 qualifierName string
 qualifierStart,qualifierEnd token.Pos
 fileScope,lexicalScope *types.Scope
 lexicalObject types.Object
}
type typedIRProcessOriginalExitArgument struct{
 call *ast.CallExpr
 raw,expr ast.Expr
 file *ast.File
 start,end token.Pos
 typ types.Type
 value,spelling string
 object types.Object
 fileScope,lexicalScope *types.Scope
 lexicalObject types.Object
}
type typedIRProcessOriginalSources struct{
 self *typedIRProcessOriginalSources
 owner *Package
 checked *types.Package
 info *types.Info
 files []*ast.File
 targets map[types.Object]bool
 osOwners map[*types.Package]bool // original direct os import; census all its checked observations
 occurrences map[*ast.Ident]typedIRProcessOriginalOccurrence
 exitArguments map[*ast.CallExpr]typedIRProcessOriginalExitArgument
}

func typedIRProcessTypePresent(t types.Type)bool{
 if t==nil{return false};v:=reflect.ValueOf(t);return v.Kind()==reflect.Ptr&&!v.IsNil()
}
func typedIRProcessIdentical(a,b types.Type)bool{return typedIRProcessTypePresent(a)&&typedIRProcessTypePresent(b)&&types.Identical(a,b)}
func typedIRProcessObjectPresent(obj types.Object)bool{if obj==nil{return false};v:=reflect.ValueOf(obj);return v.Kind()==reflect.Ptr&&!v.IsNil()}

func typedIRProcessLexicalBinding(info *types.Info,file *ast.File,id *ast.Ident)(*types.Scope,*types.Scope,types.Object){
 if info==nil||file==nil||id==nil{return nil,nil,nil}
 root:=info.Scopes[file];if root==nil{return nil,nil,nil}
 scope:=root.Innermost(id.Pos());if scope==nil{return root,nil,nil}
 _,obj:=scope.LookupParent(id.Name,id.Pos())
 return root,scope,obj
}
func typedIRCaptureProcessOriginalSources(source *Package,checked *types.Package)*typedIRProcessOriginalSources{
 if source==nil||source.Info==nil||checked==nil{return nil}
 targets:=map[types.Object]bool{};osOwners:=map[*types.Package]bool{}
 for _,dep:=range checked.Imports(){
  if dep==nil||dep.Scope()==nil{continue}
  var names []string
  switch dep.Path(){case "os":osOwners[dep]=true;names=[]string{"Exit","Stdout","Stderr"};case "fmt":names=[]string{"Fprintf"}}
  for _,name:=range names{if obj:=dep.Scope().Lookup(name);obj!=nil&&obj.Pkg()==dep{targets[obj]=true}}
 }
 if len(targets)==0{return nil}
 r:=&typedIRProcessOriginalSources{owner:source,checked:checked,info:source.Info,files:append([]*ast.File(nil),source.Files...),targets:targets,osOwners:osOwners,occurrences:map[*ast.Ident]typedIRProcessOriginalOccurrence{},exitArguments:map[*ast.CallExpr]typedIRProcessOriginalExitArgument{}}
 r.self=r
 for _,file:=range source.Files{
  if file==nil{continue}
  parents:=parentNodes(file)
  ast.Inspect(file,func(n ast.Node)bool{
   if call,ok:=n.(*ast.CallExpr);ok&&len(call.Args)==1&&!call.Ellipsis.IsValid(){
    var use *ast.Ident
    switch fn:=ast.Unparen(call.Fun).(type){case *ast.Ident:use=fn;case *ast.SelectorExpr:use=fn.Sel}
    fn,_:=source.Info.Uses[use].(*types.Func)
    if fn!=nil&&osOwners[fn.Pkg()]&&fn.Pkg().Scope().Lookup("Exit")==fn{
     raw:=call.Args[0];expr:=ast.Unparen(raw);tv:=source.Info.Types[expr]
     row:=typedIRProcessOriginalExitArgument{call:call,raw:raw,expr:expr,file:file,start:expr.Pos(),end:expr.End(),typ:tv.Type}
     if tv.Value!=nil&&tv.Value.Kind()==constant.Int{row.value=tv.Value.ExactString()}
     switch v:=expr.(type){
     case *ast.BasicLit:row.spelling=v.Value
     case *ast.Ident:
      row.spelling=v.Name;row.object=source.Info.Uses[v]
      row.fileScope,row.lexicalScope,row.lexicalObject=typedIRProcessLexicalBinding(source.Info,file,v)
     }
     r.exitArguments[call]=row
    }
   }
   id,ok:=n.(*ast.Ident);if !ok{return true}
   obj:=source.Info.Uses[id];if typedIRProcessObjectPresent(obj)&&osOwners[obj.Pkg()]{targets[obj]=true}
   if !targets[obj]{return true}
   row:=typedIRProcessOriginalOccurrence{file:file,id:id,object:obj,name:id.Name,start:id.Pos(),end:id.End(),parent:parents[id],outer:parents[parents[id]]}
   lexical:=id
   if sel,ok:=parents[id].(*ast.SelectorExpr);ok&&sel.Sel==id{
    row.selector=sel
    if base,ok:=ast.Unparen(sel.X).(*ast.Ident);ok{
     row.qualifier=base;row.qualifierObject,_=source.Info.Uses[base].(*types.PkgName)
     row.qualifierName,row.qualifierStart,row.qualifierEnd=base.Name,base.Pos(),base.End();lexical=base
    }
   }
   row.fileScope,row.lexicalScope,row.lexicalObject=typedIRProcessLexicalBinding(source.Info,file,lexical)
   r.occurrences[id]=row
   return true
  })
 }
 return r
}
func(r *typedIRProcessOriginalSources)validate(source *Package)error{
 bad:=func()error{return fmt.Errorf("different original checked process source occurrence/lexical owner")}
 if r==nil||r.self!=r||source==nil||r.owner!=source||r.checked!=source.Type||r.info!=source.Info||len(r.files)!=len(source.Files){return bad()}
 fresh:=typedIRCaptureProcessOriginalSources(source,source.Type)
 if fresh==nil||len(r.targets)!=len(fresh.targets)||len(r.osOwners)!=len(fresh.osOwners)||len(r.occurrences)!=len(fresh.occurrences)||len(r.exitArguments)!=len(fresh.exitArguments){return bad()}
 for owner:=range r.osOwners{if !fresh.osOwners[owner]{return bad()}}
 for j,file:=range r.files{if file!=source.Files[j]||file!=fresh.files[j]{return bad()}}
 for obj:=range r.targets{if !fresh.targets[obj]{return bad()}}
 for id,old:=range r.occurrences{now,ok:=fresh.occurrences[id];if !ok||old!=now{return bad()}}
 for call,old:=range r.exitArguments{now,ok:=fresh.exitArguments[call];if !ok||old!=now{return bad()}}
 for id,obj:=range source.Info.Uses{if r.targets[obj]||typedIRProcessObjectPresent(obj)&&r.osOwners[obj.Pkg()]{if old,ok:=r.occurrences[id];!ok||old.object!=obj{return bad()}}}
 return nil
}
func(r *typedIRProcessOriginalSources)owns(file *ast.File,id *ast.Ident,obj types.Object,selector *ast.SelectorExpr,qualifier *types.PkgName)bool{
 if r==nil||r.self!=r||id==nil||obj==nil{return false}
 x,ok:=r.occurrences[id]
 if !ok||x.file!=file||x.object!=obj||x.selector!=selector||x.name!=obj.Name()||x.fileScope==nil||x.lexicalScope==nil{return false}
 if selector==nil{return qualifier==nil&&x.qualifier==nil&&x.lexicalObject==obj}
 return x.qualifier!=nil&&qualifier!=nil&&x.qualifierObject==qualifier&&x.lexicalObject==qualifier&&x.qualifierName==qualifier.Name()
}
