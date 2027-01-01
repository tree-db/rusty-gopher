package compiler

import (
 "go/types"
 "reflect"
)

// Only the early range-operand storage gate uses this classifier. An
// interface method signature describes callable metadata, not the
// physical storage of an ordinary runtime interface value. Actual
// dynamic boxes/calls remain checked by the original complex planner.
// Arrays, slices, maps, channels and pointer referents retain the
// conservative recursive storage restriction even for index-only range.
func typedIRRangePhysicalContainsComplex(t types.Type)bool{
 // Boundness is separate from physical complex reachability. A phantom
 // Named argument may contain a type parameter without occupying bytes;
 // conversely a concrete phantom complex argument is not stored complex.
 type visit struct{ t types.Type; signature, storage bool }
 seen:=map[visit]bool{}
 present:=func(t types.Type)bool{
  if t==nil{return false}
  v:=reflect.ValueOf(t)
  return v.Kind()==reflect.Ptr&&!v.IsNil()
 }
 var has func(types.Type,bool,bool)bool
 has=func(t types.Type,signature,storage bool)bool{
  if !present(t){return true}
  t=types.Unalias(t)
  if !present(t){return true}
  if _,ok:=t.(*types.TypeParam);ok{return true} // concrete actual range only
  key:=visit{t,signature,storage}
  if seen[key]{return false}
  seen[key]=true
  if n,ok:=t.(*types.Named);ok{
   if n==nil||typedIRParamLen(n.TypeParams())!=typedIRArgLen(n.TypeArgs()){return true}
   // Check the actual arguments for closure independently of storage.
   for j:=0;j<typedIRArgLen(n.TypeArgs());j++{if has(n.TypeArgs().At(j),true,false){return true}}
  }
  underlying:=t.Underlying()
  if !present(underlying){return true}
  child:=func(x types.Type)bool{return has(x,signature,storage)}
  switch x:=underlying.(type){
  case *types.Basic:
   return x.Kind()==types.Invalid||(storage&&x.Info()&types.IsComplex!=0)
  case *types.Pointer:return child(x.Elem())
  case *types.Array:return child(x.Elem())
  case *types.Slice:return child(x.Elem())
  case *types.Chan:return child(x.Elem())
  case *types.Map:return child(x.Key())||child(x.Elem())
  case *types.Struct:
   for j:=0;j<x.NumFields();j++{f:=x.Field(j);if f==nil||child(f.Type()){return true}}
   return false
  case *types.Signature:
   // A range-over-function is a callable protocol, not an aggregate
   // interface-storage case. Keep its full signature restriction.
   if typedIRParamLen(x.TypeParams())!=0{return true}
   if x.Recv()!=nil&&has(x.Recv().Type(),true,storage){return true}
   // go/types uses a typed nil *Tuple for the empty tuple.
   for _,tuple:=range []*types.Tuple{x.Params(),x.Results()}{
    for j:=0;j<tuple.Len();j++{v:=tuple.At(j);if v==nil||has(v.Type(),true,storage){return true}}
   }
   return false
  case *types.Interface:
   if x==nil||!x.IsMethodSet(){return true} // constraint/type-set only
   if storage&&!signature{return false}
   // Within a callable protocol keep the previous method/embedded
   // signature traversal, including actual complex callback arguments.
   for j:=0;j<x.NumMethods();j++{m:=x.Method(j);if m==nil||has(m.Type(),true,storage){return true}}
   for j:=0;j<x.NumEmbeddeds();j++{if has(x.EmbeddedType(j),true,storage){return true}}
   return false
  default:
   // Tuple/union and unrecognized forms are never a concrete ordinary
   // physical range storage type. No new grant for an unknown shape.
   return true
  }
 }
 return has(t,true,false)||has(t,false,true)
}
