package compiler

import (
 "fmt"
 "go/types"
 "reflect"
)

// Separately checked source and selected export packages are never merged.
// Cross-owner named identity is anchored in the two actual package scopes,
// not type spelling or structural equality alone. Values and bodies still
// come from the checked original source; exports corroborate API shape only.
type typedIRSDKInitTypePair struct{left,right types.Type}
type typedIRSDKInitObjectPair struct{left,right types.Object}
type typedIRSDKInitExportReceipt struct{objects map[typedIRSDKInitObjectPair]bool}
type typedIRSDKInitExportJoin struct{
 left,right *types.Package
 active,done map[typedIRSDKInitTypePair]bool
 names,reverse map[*types.TypeName]*types.TypeName
 objects map[typedIRSDKInitObjectPair]bool
}
func(j *typedIRSDKInitExportJoin)record(a,b types.Object){j.objects[typedIRSDKInitObjectPair{a,b}]=true}
func typedIRSDKInitTypeLive(t types.Type)bool{
 return t!=nil&&reflect.ValueOf(t).Kind()==reflect.Ptr&&!reflect.ValueOf(t).IsNil()
}
func(j *typedIRSDKInitExportJoin)owner(a,b *types.Package)bool{
 return a==nil&&b==nil||a==j.left&&b==j.right
}
func(j *typedIRSDKInitExportJoin)named(a,b *types.TypeName)bool{
 if a==nil||b==nil||a.Name()!=b.Name()||a.IsAlias()!=b.IsAlias(){return false}
 if a.Pkg()==nil||b.Pkg()==nil{return a==b&&types.Universe.Lookup(a.Name())==a}
 if a.Pkg()!=j.left||b.Pkg()!=j.right||j.left.Scope().Lookup(a.Name())!=a{return false}
 // Export data may retain otherwise unexported named declarations only
 // through a visible type graph. A visible root must be the actual scope
 // object; a hidden reached name still has a unique canonical pair.
 if actual:=j.right.Scope().Lookup(b.Name());actual!=nil||b.Exported(){if actual!=b{return false}}
 if old:=j.names[a];old!=nil&&old!=b{return false};if old:=j.reverse[b];old!=nil&&old!=a{return false}
 j.names[a]=b;j.reverse[b]=a;j.record(a,b);return true
}
func(j *typedIRSDKInitExportJoin)tuple(a,b *types.Tuple)bool{
 if a.Len()!=b.Len(){return false}
 for i:=0;i<a.Len();i++{x,y:=a.At(i),b.At(i);if x==nil||y==nil||!j.equal(x.Type(),y.Type()){return false}}
 return true
}
func(j *typedIRSDKInitExportJoin)equal(a,b types.Type)bool{
 if !typedIRSDKInitTypeLive(a)||!typedIRSDKInitTypeLive(b){return false}
 // Universe aliases such as byte/rune are represented by their actual
 // unaliased basic type; package-owned aliases retain lexical identity.
 if x,ok:=a.(*types.Alias);ok&&x.Obj().Pkg()==nil{
  if types.Universe.Lookup(x.Obj().Name())!=x.Obj(){return false};a=types.Unalias(a)
 }
 if y,ok:=b.(*types.Alias);ok&&y.Obj().Pkg()==nil{
  if types.Universe.Lookup(y.Obj().Name())!=y.Obj(){return false};b=types.Unalias(b)
 }
 if !typedIRSDKInitTypeLive(a)||!typedIRSDKInitTypeLive(b){return false}
 switch x:=a.(type){
 case *types.Basic:
  y,ok:=b.(*types.Basic);return ok&&x.Kind()!=types.Invalid&&x.Kind()!=types.UnsafePointer&&x.Kind()!=types.UntypedNil&&types.Identical(x,y)
 case *types.Named:
  y,ok:=b.(*types.Named)
  if !ok||!j.named(x.Obj(),y.Obj())||x.Origin()!=x||y.Origin()!=y||
   x.TypeArgs().Len()!=0||y.TypeArgs().Len()!=0||x.TypeParams().Len()!=0||y.TypeParams().Len()!=0{return false}
  if x.Obj().Pkg()==nil{return x==y}
  pair:=typedIRSDKInitTypePair{x,y}
  if j.done[pair]||j.active[pair]{return true}
  j.active[pair]=true;defer delete(j.active,pair)
  if !j.equal(x.Underlying(),y.Underlying())||x.NumMethods()!=y.NumMethods(){return false}
  methods:=map[string]*types.Func{}
  for i:=0;i<y.NumMethods();i++{m:=y.Method(i);if m==nil||m.Pkg()!=j.right||methods[m.Name()]!=nil{return false};methods[m.Name()]=m}
  for i:=0;i<x.NumMethods();i++{m:=x.Method(i);if m==nil||m.Pkg()!=j.left{return false};other:=methods[m.Name()];if other==nil||m.Origin()!=m||other.Origin()!=other||!j.equal(m.Type(),other.Type()){return false};j.record(m,other);delete(methods,m.Name())}
  if len(methods)!=0{return false};j.done[pair]=true;return true
 case *types.Alias:
  y,ok:=b.(*types.Alias);return ok&&j.named(x.Obj(),y.Obj())&&x.Origin()==x&&y.Origin()==y&&x.TypeArgs().Len()==0&&y.TypeArgs().Len()==0&&x.TypeParams().Len()==0&&y.TypeParams().Len()==0&&j.equal(x.Rhs(),y.Rhs())
 case *types.Pointer:
  y,ok:=b.(*types.Pointer);return ok&&j.equal(x.Elem(),y.Elem())
 case *types.Slice:
  y,ok:=b.(*types.Slice);return ok&&j.equal(x.Elem(),y.Elem())
 case *types.Array:
  y,ok:=b.(*types.Array);return ok&&x.Len()==y.Len()&&j.equal(x.Elem(),y.Elem())
 case *types.Map:
  y,ok:=b.(*types.Map);return ok&&j.equal(x.Key(),y.Key())&&j.equal(x.Elem(),y.Elem())
 case *types.Chan:
  y,ok:=b.(*types.Chan);return ok&&x.Dir()==y.Dir()&&j.equal(x.Elem(),y.Elem())
 case *types.Struct:
  y,ok:=b.(*types.Struct);if !ok||x.NumFields()!=y.NumFields(){return false}
  for i:=0;i<x.NumFields();i++{u,v:=x.Field(i),y.Field(i);if u==nil||v==nil||u.Name()!=v.Name()||u.Embedded()!=v.Embedded()||!j.owner(u.Pkg(),v.Pkg())||x.Tag(i)!=y.Tag(i)||!j.equal(u.Type(),v.Type()){return false};j.record(u,v)}
  return true
 case *types.Tuple:
  y,ok:=b.(*types.Tuple);return ok&&j.tuple(x,y)
 case *types.Signature:
  y,ok:=b.(*types.Signature);if !ok||x.Variadic()!=y.Variadic()||x.TypeParams().Len()!=0||y.TypeParams().Len()!=0||x.RecvTypeParams().Len()!=0||y.RecvTypeParams().Len()!=0||(x.Recv()==nil)!=(y.Recv()==nil){return false}
  if x.Recv()!=nil&&!j.equal(x.Recv().Type(),y.Recv().Type()){return false}
  return j.tuple(x.Params(),y.Params())&&j.tuple(x.Results(),y.Results())
 case *types.Interface:
  y,ok:=b.(*types.Interface);if !ok||!x.IsMethodSet()||!y.IsMethodSet()||x.NumMethods()!=y.NumMethods(){return false}
  for i:=0;i<x.NumMethods();i++{u,v:=x.Method(i),y.Method(i);if u==nil||v==nil||u.Name()!=v.Name()||!j.owner(u.Pkg(),v.Pkg())||!j.equal(u.Type(),v.Type()){return false};j.record(u,v)}
  return true
 }
 return false // no unproved generic constraint or foreign nominal owner
}
func typedIRSDKInitCompareExport(source,exported *types.Package)(*typedIRSDKInitExportReceipt,error){
 if source==nil||exported==nil||source==exported||!source.Complete()||!exported.Complete()||source.Path()!=exported.Path()||source.Name()!=exported.Name()||len(source.Imports())!=0||len(exported.Imports())!=0{return nil,fmt.Errorf("different actual initialized SDK source/export owner")}
 j:=&typedIRSDKInitExportJoin{left:source,right:exported,active:map[typedIRSDKInitTypePair]bool{},done:map[typedIRSDKInitTypePair]bool{},names:map[*types.TypeName]*types.TypeName{},reverse:map[*types.TypeName]*types.TypeName{},objects:map[typedIRSDKInitObjectPair]bool{}}
 for _,name:=range source.Scope().Names(){
  a:=source.Scope().Lookup(name);if a==nil||a.Pkg()!=source{return nil,fmt.Errorf("different checked initialized SDK source declaration")}
  if !a.Exported(){continue}
  b:=exported.Scope().Lookup(name)
  if b==nil||b.Pkg()!=exported||b.Name()!=a.Name()||!j.equal(a.Type(),b.Type()){return nil,fmt.Errorf("different checked/exported initialized SDK declaration: %s",name)}
  j.record(a,b)
  switch x:=a.(type){
  case *types.Const:y,ok:=b.(*types.Const);if !ok||x.Val().Kind()!=y.Val().Kind()||x.Val().ExactString()!=y.Val().ExactString(){return nil,fmt.Errorf("different checked/exported SDK constant %s",name)}
  case *types.Var:if _,ok:=b.(*types.Var);!ok{return nil,fmt.Errorf("different checked/exported SDK variable %s",name)}
  case *types.TypeName:y,ok:=b.(*types.TypeName);if !ok||!j.named(x,y){return nil,fmt.Errorf("different checked/exported SDK type name %s",name)}
  case *types.Func:y,ok:=b.(*types.Func);if !ok||x.Origin()!=x||y.Origin()!=y{return nil,fmt.Errorf("different checked/exported SDK function %s",name)}
  default:return nil,fmt.Errorf("unsupported checked SDK export declaration %s",name)
  }
 }
 for _,name:=range exported.Scope().Names(){b:=exported.Scope().Lookup(name);if b==nil||b.Pkg()!=exported{return nil,fmt.Errorf("different selected SDK export declaration")};if b.Exported()&&source.Scope().Lookup(name)==nil{return nil,fmt.Errorf("missing checked initialized SDK export %s",name)}}
 return &typedIRSDKInitExportReceipt{objects:j.objects},nil
}
