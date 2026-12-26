package compiler

import (
 "fmt"
 "go/types"
 "sort"
 "strings"
)

// A fingerprint is only a necessary partition of Go type identity.
// It is never the equality proof. Exact types.Identical still decides
// every candidate, including duplicates; any unclassified shape is
// compared through the original full-scan fallback.
type typedIRParentOriginTypeKey struct{
 kind uint8
 n int64
 object *types.TypeName
 parts string
}
type typedIRParentOriginTypeIndex struct{
 boxed map[IRTypeID]*typedIRDynamicType
 all,fallback []IRTypeID
 buckets map[int][]IRTypeID
 keys map[typedIRParentOriginTypeKey]int
 memo map[types.Type]int
 active map[types.Type]bool
}
func newTypedIRParentOriginTypeIndex(boxed map[IRTypeID]*typedIRDynamicType)*typedIRParentOriginTypeIndex{
 x:=&typedIRParentOriginTypeIndex{boxed:boxed,buckets:map[int][]IRTypeID{},keys:map[typedIRParentOriginTypeKey]int{},memo:map[types.Type]int{},active:map[types.Type]bool{}}
 for id:=range boxed{x.all=append(x.all,id)}
 sort.Slice(x.all,func(i,j int)bool{return x.all[i]<x.all[j]})
 for _,id:=range x.all{
  d:=boxed[id];k:=0
  if d!=nil{k=x.fingerprint(d.Go,0)}
  if k==0{x.fallback=append(x.fallback,id)}else{x.buckets[k]=append(x.buckets[k],id)}
 }
 return x
}

// Only shapes with an explicit identity invariant get a bucket.
// Nominal types stop at the actual declaring TypeName and arguments,
// never their underlying layout or a name string. Child bucket IDs
// avoid expanding repeated structural subgraphs in the key. Signatures,
// interfaces, type parameters and unclassified/recursive shapes remain
// in the exact fallback, including when nested in an ordinary aggregate.
func(x *typedIRParentOriginTypeIndex) fingerprint(t types.Type,depth int)int{
 if t==nil||depth>64{return 0}
 t=types.Unalias(t)
 if t==nil||x.active[t]{return 0}
 if key,ok:=x.memo[t];ok{return key}
 x.active[t]=true;defer delete(x.active,t)
 child:=func(a types.Type)int{return x.fingerprint(a,depth+1)}
 var key typedIRParentOriginTypeKey
 valid:=true
 switch a:=t.(type){
 case *types.Basic:
  key.kind=1;key.n=int64(a.Kind())
 case *types.Named:
  key.kind=2;origin:=a.Origin()
  if origin==nil||origin.Obj()==nil{valid=false;break}
  key.object=origin.Obj()
  var parts strings.Builder
  if args:=a.TypeArgs();args!=nil{
   key.n=int64(args.Len())
   for j:=0;j<args.Len();j++{id:=child(args.At(j));if id==0{valid=false;break};fmt.Fprintf(&parts,"%d;",id)}
  }
  key.parts=parts.String()
 case *types.Pointer:
  key.kind=3;id:=child(a.Elem());valid=id!=0;key.n=int64(id)
 case *types.Slice:
  key.kind=4;id:=child(a.Elem());valid=id!=0;key.n=int64(id)
 case *types.Array:
  key.kind=5;key.n=a.Len();id:=child(a.Elem());valid=id!=0;key.parts=fmt.Sprint(id)
 case *types.Map:
  key.kind=6;k,v:=child(a.Key()),child(a.Elem());valid=k!=0&&v!=0;key.parts=fmt.Sprintf("%d;%d",k,v)
 case *types.Chan:
  key.kind=7;key.n=int64(a.Dir());id:=child(a.Elem());valid=id!=0;key.parts=fmt.Sprint(id)
 case *types.Struct:
  key.kind=8;key.n=int64(a.NumFields());var parts strings.Builder
  for j:=0;j<a.NumFields();j++{
   f:=a.Field(j);if f==nil{valid=false;break}
   id:=child(f.Type());if id==0{valid=false;break}
   // Go identity includes field order, identity of unexported names,
   // embedding and exact tags. Quoted fields delimit the bucket key.
   fmt.Fprintf(&parts,"%q;%t;%q;%d;",types.Id(f.Pkg(),f.Name()),f.Embedded(),a.Tag(j),id)
  }
  key.parts=parts.String()
 default:valid=false
 }
 id:=0
 if valid{
  id=x.keys[key]
  if id==0{id=len(x.keys)+1;x.keys[key]=id}
 }
 x.memo[t]=id
 return id
}

func(x *typedIRParentOriginTypeIndex) lookup(t types.Type)IRTypeID{
 if x==nil||t==nil{return 0}
 id:=IRTypeID(0)
 observe:=func(rows []IRTypeID)bool{
  for _,candidate:=range rows{
   d:=x.boxed[candidate]
   if d==nil||d.Go==nil||!types.Identical(d.Go,t){continue}
   if id!=0{return false}
   id=candidate
  }
  return true
 }
 k:=x.fingerprint(t,0)
 if k==0{
  if !observe(x.all){return 0}
 }else{
  // A fallback descriptor could be structurally identical to an
  // indexed query (e.g. a bounded traversal stopped earlier).
  if !observe(x.buckets[k])||!observe(x.fallback){return 0}
 }
 return id
}
