package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
)

// Immutable private corpus selection. These records choose original selected
// bytes under the common authenticated Go1.26.3 linux/amd64 v1 profile, not
// functions, operations, input values or runtime implementations.
type typedIRPureSDKSpec struct{
 path,name,file,digest string
 bytes int
 constraints,nominalRecords bool
}
func typedIRPureSDKSpecForKey(key string)(typedIRPureSDKSpec,bool){
 switch key{
 case "unicode/utf16":return typedIRPureSDKSpec{"unicode/utf16","utf16","utf16.go","6b8b3037015f41351d4a323513b57b8ac90caa69f69be31eaf02ca2a4632d0cd",4027,false,false},true
 case "container/list":return typedIRPureSDKSpec{"container/list","list","list.go","88d1eadd6ac199fe42872bf52ff71264235fa51b0c5034be3d099fcfddcf640e",6428,false,true},true
 case "cmp":return typedIRPureSDKSpec{"cmp","cmp","cmp.go","9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b",2063,true,false},true
 }
 return typedIRPureSDKSpec{},false
}

// Independent actual source/export type correspondence for only the
// receiverless constraint-only source class. Do not merge owners or
// compare type spellings. A recursive/unknown shape fails closed.
type typedIRPureSDKConstraintJoin struct{
 left,right *types.Package
 params map[*types.TypeParam]*types.TypeParam
 used map[*types.TypeParam]bool
 visits int
}

func typedIRPureSDKCompareConstraintTypes(left,right *types.Package,a,b types.Type,constraint bool)bool{
 j:=&typedIRPureSDKConstraintJoin{left:left,right:right,params:map[*types.TypeParam]*types.TypeParam{},used:map[*types.TypeParam]bool{}}
 return j.equal(a,b,constraint,0)
}
func (j *typedIRPureSDKConstraintJoin)equal(a,b types.Type,constraint bool,depth int)bool{
 j.visits++
 if a==nil||b==nil||depth>32||j.visits>512{return false}
 // Predeclared aliases are canonical, not independently named source
 // declarations. Nonuniverse aliases are not part of this proof family.
 if x,ok:=a.(*types.Alias);ok&&x.Obj().Pkg()!=nil{return false}
 if y,ok:=b.(*types.Alias);ok&&y.Obj().Pkg()!=nil{return false}
 a,b=types.Unalias(a),types.Unalias(b)
 switch x:=a.(type){
 case *types.Basic:
  y,ok:=b.(*types.Basic)
  return ok&&x.Kind()!=types.Invalid&&x.Kind()!=types.UnsafePointer&&x.Kind()!=types.UntypedNil&&types.Identical(x,y)
 case *types.TypeParam:
  y,ok:=b.(*types.TypeParam);return ok&&j.params[x]==y&&j.used[y]
 case *types.Slice:
  y,ok:=b.(*types.Slice);return ok&&!constraint&&j.equal(x.Elem(),y.Elem(),false,depth+1)
 case *types.Tuple:
  y,ok:=b.(*types.Tuple);if !ok||constraint||x.Len()!=y.Len(){return false}
  for i:=0;i<x.Len();i++{if !j.equal(x.At(i).Type(),y.At(i).Type(),false,depth+1){return false}}
  return true
 case *types.Signature:
  y,ok:=b.(*types.Signature)
  if !ok||constraint||depth!=0||x.Recv()!=nil||y.Recv()!=nil||x.Variadic()!=y.Variadic()||x.TypeParams().Len()!=y.TypeParams().Len(){return false}
  for i:=0;i<x.TypeParams().Len();i++{
   u,v:=x.TypeParams().At(i),y.TypeParams().At(i)
   if u==nil||v==nil||u.Index()!=i||v.Index()!=i||j.params[u]!=nil||j.used[v]{return false}
   j.params[u]=v;j.used[v]=true
  }
  for i:=0;i<x.TypeParams().Len();i++{if !j.equal(x.TypeParams().At(i).Constraint(),y.TypeParams().At(i).Constraint(),true,depth+1){return false}}
  return j.equal(x.Params(),y.Params(),false,depth+1)&&j.equal(x.Results(),y.Results(),false,depth+1)
 case *types.Named:
  y,ok:=b.(*types.Named)
  if !ok||!constraint||x.Obj()==nil||y.Obj()==nil{return false}
  comparable:=types.Universe.Lookup("comparable")
  if x.Obj()==comparable||y.Obj()==comparable{return x.Obj()==comparable&&y.Obj()==comparable&&types.Identical(x,y)}
  if x.Obj().Pkg()!=j.left||y.Obj().Pkg()!=j.right||x.Obj().Name()!=y.Obj().Name()||
   j.left.Scope().Lookup(x.Obj().Name())!=x.Obj()||j.right.Scope().Lookup(y.Obj().Name())!=y.Obj()||
   x.TypeParams().Len()!=0||y.TypeParams().Len()!=0||x.TypeArgs().Len()!=0||y.TypeArgs().Len()!=0||x.NumMethods()!=0||y.NumMethods()!=0{return false}
  xi,ok:=x.Underlying().(*types.Interface);yi,yok:=y.Underlying().(*types.Interface)
  if !ok||!yok||xi.IsMethodSet()||yi.IsMethodSet(){return false}
  return j.equal(xi,yi,true,depth+1)
 case *types.Interface:
  y,ok:=b.(*types.Interface)
  if !ok||!constraint||x.NumExplicitMethods()!=0||y.NumExplicitMethods()!=0||x.NumMethods()!=0||y.NumMethods()!=0||
   x.NumEmbeddeds()!=y.NumEmbeddeds()||x.IsComparable()!=y.IsComparable()||x.IsMethodSet()!=y.IsMethodSet(){return false}
  for i:=0;i<x.NumEmbeddeds();i++{if !j.equal(x.EmbeddedType(i),y.EmbeddedType(i),true,depth+1){return false}}
  return true
 case *types.Union:
  y,ok:=b.(*types.Union);if !ok||!constraint||x.Len()!=y.Len()||x.Len()==0{return false}
  for i:=0;i<x.Len();i++{
   xt,yt:=x.Term(i),y.Term(i);if xt==nil||yt==nil||xt.Tilde()!=yt.Tilde(){return false}
   if _,ok:=types.Unalias(xt.Type()).(*types.Basic);!ok{return false}
   if _,ok:=types.Unalias(yt.Type()).(*types.Basic);!ok{return false}
   if !j.equal(xt.Type(),yt.Type(),true,depth+1){return false}
  }
  return true
 }
 return false
}

func typedIRPureSDKCompareConstraintPackage(source,exported *types.Package)error{
 if source==nil||exported==nil||source==exported||!source.Complete()||!exported.Complete()||source.Path()!=exported.Path()||source.Name()!=exported.Name()||len(source.Imports())!=0||len(exported.Imports())!=0{return fmt.Errorf("different actual checked constraint SDK owner")}
 for _,name:=range source.Scope().Names(){
  obj:=source.Scope().Lookup(name)
  if obj==nil||obj.Pkg()!=source{return fmt.Errorf("different checked constraint declaration")}
  other:=obj;right:=source
  if obj.Exported(){other=exported.Scope().Lookup(name);right=exported}
  if other==nil||other.Pkg()!=right{return fmt.Errorf("missing actual corroborating constraint SDK export %s",name)}
  switch x:=obj.(type){
  case *types.Const:
   y,ok:=other.(*types.Const)
   if !ok||!typedIRPureSDKDiagnosticType(x.Type())||!types.Identical(x.Type(),y.Type())||x.Val().ExactString()!=y.Val().ExactString(){return fmt.Errorf("different checked constraint SDK constant %s",name)}
  case *types.TypeName:
   y,ok:=other.(*types.TypeName);if !ok||x.IsAlias()||y.IsAlias()||!typedIRPureSDKCompareConstraintTypes(source,right,x.Type(),y.Type(),true){return fmt.Errorf("different checked SDK constraint type %s",name)}
  case *types.Func:
   y,ok:=other.(*types.Func);if !ok||x.Origin()!=x||y.Origin()!=y||!typedIRPureSDKCompareConstraintTypes(source,right,x.Type(),y.Type(),false){return fmt.Errorf("different checked generic SDK signature %s",name)}
  default:return fmt.Errorf("unsupported checked constraint SDK declaration %s",name)
  }
 }
 for _,name:=range exported.Scope().Names(){if ast.IsExported(name)&&source.Scope().Lookup(name)==nil{return fmt.Errorf("missing actual checked constraint SDK export %s",name)}}
 return nil
}
