package compiler

import (
 "go/constant"
 "go/types"
)

// Bounds are independent of the backing's mutable scalar elements: a
// copied header's length/capacity never changes, and this profile admits
// no grow, address-of-header, or opaque callable. Unknown means that no
// numerical bound has been proved, not that the slice has zero extent.
type typedIRSharedSliceExtent struct{ length, capacity int64 }
var typedIRUnknownSharedExtent=typedIRSharedSliceExtent{-1,-1}

type typedIRSharedSliceBoundsKey struct{ f *IRFunction; v IRValueID }
type typedIRSharedSliceBoundsProducer struct{ block IRBlockID; at int; i IRInstr }
type typedIRSharedSliceBounds struct{
 p *IRProgram
 producers map[typedIRSharedSliceBoundsKey]typedIRSharedSliceBoundsProducer
 active map[typedIRSharedSliceBoundsKey]bool
 memo map[typedIRSharedSliceBoundsKey]typedIRSharedSliceExtent
}
func(s *typedIRSharedSliceBounds) sliceType(f *IRFunction,v IRValueID)(types.Type,bool){
 if f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil,false}
 id:=f.Values[v].Type
 if id==0||int(id)>=len(s.p.Types)||s.p.Types[id].ID!=id{return nil,false}
 return typedIRSharedScalarSlice(s.p.Types[id].Go,s.p.GoSizes)
}
func(s *typedIRSharedSliceBounds) integer(f *IRFunction,v IRValueID)(int64,bool){
 pr,ok:=s.producers[typedIRSharedSliceBoundsKey{f,v}]
 if !ok||pr.i.Op!=IRConst||pr.i.Constant==nil||pr.i.Constant.Kind()!=constant.Int||len(pr.i.Results)!=1||len(pr.i.Inputs)+len(pr.i.Places)!=0{return 0,false}
 t,err:=irInterfaceValueType(s.p,f,v);if err!=nil||t==nil{return 0,false}
 basic,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok||basic.Info()&types.IsInteger==0{return 0,false}
 return constant.Int64Val(pr.i.Constant)
}
func(s *typedIRSharedSliceBounds) slot(f *IRFunction,id IRPlaceID)(IRSymbolID,bool){
 if id==0||int(id)>=len(f.Places){return 0,false};pl:=f.Places[id]
 if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||int(pl.Symbol)>=len(s.p.Symbols){return 0,false}
 sym:=s.p.Symbols[pl.Symbol]
 if sym.ID!=pl.Symbol||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Type!=pl.Type{return 0,false}
 if pl.Type==0||int(pl.Type)>=len(s.p.Types){return 0,false}
 if _,ok:=typedIRSharedScalarSlice(s.p.Types[pl.Type].Go,s.p.GoSizes);!ok{return 0,false}
 return pl.Symbol,true
}
func(s *typedIRSharedSliceBounds) allocation(f *IRFunction,i IRInstr,v IRValueID)(typedIRSharedSliceExtent,bool){
 elem,ok:=s.sliceType(f,v);if !ok||len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=0{return typedIRUnknownSharedExtent,false}
 // Deliberately bound even a statically known capacity; no new
 // allocator-size/failure semantics are introduced by this proof.
 width:=s.p.GoSizes.Sizeof(elem)
 if width<=0{return typedIRUnknownSharedExtent,false}
 const maxBytes int64=1<<20
 var n,c int64
 switch i.Op{
 case IRMake:
  if len(i.Inputs)<1||len(i.Inputs)>2{return typedIRUnknownSharedExtent,false}
  n,ok=s.integer(f,i.Inputs[0]);if !ok{return typedIRUnknownSharedExtent,false};c=n
  if len(i.Inputs)==2{c,ok=s.integer(f,i.Inputs[1]);if !ok{return typedIRUnknownSharedExtent,false}}
 case IRComposite:
  if i.Index<0||len(i.CompositeKeys)!=len(i.Inputs){return typedIRUnknownSharedExtent,false}
  n,c=int64(i.Index),int64(i.Index)
  seen:=map[int]bool{};max:=-1
  for _,key:=range i.CompositeKeys{if len(key)!=1||key[0]<0||int64(key[0])>=n||seen[key[0]]{return typedIRUnknownSharedExtent,false};seen[key[0]]=true;if key[0]>max{max=key[0]}}
  if int64(max)+1!=n{return typedIRUnknownSharedExtent,false}
 default:return typedIRUnknownSharedExtent,false
 }
 if n<0||c<n||c>maxBytes/width{return typedIRUnknownSharedExtent,false}
 return typedIRSharedSliceExtent{n,c},true
}
func(s *typedIRSharedSliceBounds) view(f *IRFunction,i IRInstr)(typedIRSharedSliceExtent,bool){
 if !typedIRSharedScalarSliceView(s.p,f,i){return typedIRUnknownSharedExtent,false}
 b:=s.extent(f,i.Inputs[0]);limits:=[3]int64{0,b.length,b.capacity};at:=1
 for bit:=uint(0);bit<3;bit++{if i.BoundMask&(1<<bit)==0{continue};v,ok:=s.integer(f,i.Inputs[at]);if !ok||v<0{return typedIRUnknownSharedExtent,false};limits[bit]=v;at++}
 low,high,max:=limits[0],limits[1],limits[2]
 lowerCap:=int64(0)
 if b.length>=0{lowerCap=b.length}
 if b.capacity>=0{lowerCap=b.capacity}
 // An omitted high/max is the original header len/cap. Prove
 // comparisons against their invariant lower bounds if unknown.
 if high<0{if low!=0{return typedIRUnknownSharedExtent,false}}else if low>high{return typedIRUnknownSharedExtent,false}
 if i.BoundMask&4!=0{
  if max<0||max>lowerCap||high<0||high>max{return typedIRUnknownSharedExtent,false}
 }else if i.BoundMask&2!=0&&high>lowerCap{return typedIRUnknownSharedExtent,false}
 result:=typedIRUnknownSharedExtent
 if high>=0{result.length=high-low}
 if max>=0{result.capacity=max-low}
 return result,true
}
func(s *typedIRSharedSliceBounds) formal(f *IRFunction,id IRSymbolID)typedIRSharedSliceExtent{
 pos:=-1
 for j,slot:=range f.Params{if slot==id{if pos!=-1{return typedIRUnknownSharedExtent};pos=j}}
 if pos<0{return typedIRUnknownSharedExtent}
 // No local header mutation or redeclaration of this incoming slot.
 for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRDeclare&&i.Symbol==id{return typedIRUnknownSharedExtent}
  if i.Op==IRStore||i.Op==IRAddress{for _,at:=range i.Places{if x,ok:=s.slot(f,at);ok&&x==id{return typedIRUnknownSharedExtent}}}
 }}
 found:=false;result:=typedIRUnknownSharedExtent
 for _,caller:=range s.p.Functions{for _,block:=range caller.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Symbol!=f.Symbol{continue}
  if (i.Op!=IRCall&&i.Op!=IRGo)||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||len(i.Inputs)!=len(f.Params){return typedIRUnknownSharedExtent}
  if _,ok:=s.sliceType(caller,i.Inputs[pos]);!ok{return typedIRUnknownSharedExtent}
  e:=s.extent(caller,i.Inputs[pos]);if !found{result=e;found=true}else{if result.length!=e.length{result.length=-1};if result.capacity!=e.capacity{result.capacity=-1}}
 }}}
 return result
}
func(s *typedIRSharedSliceBounds) extent(f *IRFunction,v IRValueID)typedIRSharedSliceExtent{
 k:=typedIRSharedSliceBoundsKey{f,v}
 if e,ok:=s.memo[k];ok{return e}
 if s.active[k]{return typedIRUnknownSharedExtent}
 s.active[k]=true;defer delete(s.active,k)
 e:=typedIRUnknownSharedExtent
 defer func(){s.memo[k]=e}()
 if _,ok:=s.sliceType(f,v);!ok{return e}
 pr,ok:=s.producers[k];if !ok||len(pr.i.Results)!=1||pr.i.Results[0]!=v{return e}
 i:=pr.i
 switch i.Op{
 case IRZero:
  if len(i.Places)+len(i.Inputs)==0{e=typedIRSharedSliceExtent{0,0}}
 case IRMake,IRComposite:e,_=s.allocation(f,i,v)
 case IRSliceView:e,_=s.view(f,i)
 case IRConvert:
  if hit,ok:=typedIRSharedScalarSliceConversion(s.p,f,i);hit&&ok{
   actual,err:=irInterfaceValueType(s.p,f,i.Inputs[0]);if err==nil&&types.Identical(actual,types.Typ[types.UntypedNil]){e=typedIRSharedSliceExtent{0,0}}else{e=s.extent(f,i.Inputs[0])}
  }
 case IRLoad:
  if len(i.Places)!=1||len(i.Inputs)!=0{return e}
  slot,ok:=s.slot(f,i.Places[0]);if !ok{return e}
  // A same-block sampled header load sees the nearest preceding
  // whole-slot store/declaration on every execution of this block.
  for j:=pr.at-1;j>=0;j--{
   before:=f.Blocks[pr.block].Instrs[j]
   if before.Op==IRDeclare&&before.Symbol==slot{return e}
   if before.Op!=IRStore{continue}
   for _,at:=range before.Places{if id,ok:=s.slot(f,at);ok&&id==slot{
    if len(before.Inputs)!=1||len(before.Places)!=1{return e}
    e=s.extent(f,before.Inputs[0]);return e
   }}
  }
  e=s.formal(f,slot)
 }
 return e
}
func typedIRSharedScalarSliceBoundsSafe(p *IRProgram)bool{
 if p==nil||p.GoSizes==nil{return false}
 s:=&typedIRSharedSliceBounds{p:p,producers:map[typedIRSharedSliceBoundsKey]typedIRSharedSliceBoundsProducer{},active:map[typedIRSharedSliceBoundsKey]bool{},memo:map[typedIRSharedSliceBoundsKey]typedIRSharedSliceExtent{}}
 // Exact physical SSA definition census. Header addresses remain
 // explicitly outside this proof independently of the type checker.
 for _,f:=range p.Functions{if f==nil{return false};for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
  for _,v:=range i.Results{
   k:=typedIRSharedSliceBoundsKey{f,v};if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return false};if _,ok:=s.producers[k];ok{return false}
   s.producers[k]=typedIRSharedSliceBoundsProducer{block.ID,at,i}
  }
  if i.Op==IRAddress{for _,pl:=range i.Places{if _,ok:=s.slot(f,pl);ok{return false}}}
 }}}
 for _,f:=range p.Functions{
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if (i.Op==IRMake||i.Op==IRComposite)&&len(i.Results)==1{if _,hit:=s.sliceType(f,i.Results[0]);hit{if _,ok:=s.allocation(f,i,i.Results[0]);!ok{return false}}}
   if i.Op==IRSliceView{if _,ok:=s.view(f,i);!ok{return false}}
  }}
  for _,pl:=range f.Places[1:]{
   if pl.Kind!=IRPlaceIndex||pl.Base==0{continue}
   if _,hit:=s.sliceType(f,pl.Base);!hit{continue}
   if pl.Parent!=0||pl.Index==0{return false}
   at,ok:=s.integer(f,pl.Index);e:=s.extent(f,pl.Base)
   if !ok||at<0||e.length<0||at>=e.length{return false}
  }
 }
 return true
}
