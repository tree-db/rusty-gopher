package compiler

import "go/types"

// Separate fixed-capacity scalar shared-slice provider. It does not make
// slices part of the existing general shared pointer/interface predicate.
func typedIRSharedScalarSliceElement(t types.Type,sizes types.Sizes)bool{
 if t==nil||sizes==nil{return false}
 b,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return false}
 switch b.Kind(){
 case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
  types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:
 default:return false
 }
 layout,ok:=concreteGoMemoryLayout(t,sizes)
 return ok&&layout.Width>0&&!layout.Scan&&sizes.Sizeof(t)==layout.Width
}
func typedIRSharedScalarSlice(t types.Type,sizes types.Sizes)(types.Type,bool){
 if t==nil{return nil,false}
 s,ok:=types.Unalias(t).Underlying().(*types.Slice)
 if !ok||!typedIRSharedScalarSliceElement(s.Elem(),sizes){return nil,false}
 return s.Elem(),true
}
func typedIRSharedScalarSliceTransport(t types.Type,sizes types.Sizes)bool{
 if t==nil{return false}
 if _,ok:=typedIRSharedScalarSlice(t,sizes);ok{return true}
 c,ok:=types.Unalias(t).Underlying().(*types.Chan)
 if !ok{return false}
 _,ok=typedIRSharedScalarSlice(c.Elem(),sizes);return ok
}
func typedIRSharedScalarSliceCarrier(t types.Type,sizes types.Sizes,storage bool)bool{
 if typedIRSharedScalarSliceTransport(t,sizes){return true}
 if storage||t==nil{return false}
 row,ok:=types.Unalias(t).Underlying().(*types.Tuple);if !ok{return false}
 found:=false
 for j:=0;j<row.Len();j++{
  member:=row.At(j).Type()
  if typedIRSharedScalarSliceTransport(member,sizes){found=true;continue}
  if !typedIRSharedCarrierValue(member,sizes,map[types.Type]bool{},false,false){return false}
 }
 return found
}
func typedIRSharedScalarSliceView(p *IRProgram,f *IRFunction,i IRInstr)bool{
 if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRSliceView||len(i.Results)!=1||len(i.Inputs)==0||len(i.Places)!=0||
    i.BoundMask&^7!=0||i.BoundMask&4!=0&&i.BoundMask&2==0{return false}
 result:=i.Results[0];if result==0||int(result)>=len(f.Values)||f.Values[result].Type!=i.Type{return false}
 src,e:=irInterfaceValueType(p,f,i.Inputs[0]);dst,e2:=irInterfaceValueType(p,f,result)
 if e!=nil||e2!=nil||!types.Identical(src,dst){return false}
 if _,ok:=typedIRSharedScalarSlice(src,p.GoSizes);!ok{return false}
 at:=1
 for bit:=uint(0);bit<3;bit++{
  if i.BoundMask&(1<<bit)==0{continue}
  if at>=len(i.Inputs){return false}
  bound,e:=irInterfaceValueType(p,f,i.Inputs[at]);if e!=nil||bound==nil{return false}
  b,ok:=types.Unalias(bound).Underlying().(*types.Basic);if !ok||b.Info()&types.IsInteger==0{return false}
  at++
 }
 return at==len(i.Inputs)
}
func typedIRSharedScalarSliceConversion(p *IRProgram,f *IRFunction,i IRInstr)(bool,bool){
 if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0{return true,false}
 src,e:=irInterfaceValueType(p,f,i.Inputs[0]);dst,e2:=irInterfaceValueType(p,f,i.Results[0])
 if e!=nil||e2!=nil||src==nil||dst==nil{return true,false}
 a,as:=typedIRSharedScalarSlice(src,p.GoSizes);b,bs:=typedIRSharedScalarSlice(dst,p.GoSizes)
 if !as&&!bs{return false,true}
 if bs&&types.Identical(src,types.Typ[types.UntypedNil]){return true,types.AssignableTo(src,dst)}
 return true,as&&bs&&types.Identical(a,b)&&types.ConvertibleTo(src,dst)
}

// Only direct address formation from a sampled scalar slice descriptor;
// never an array view or pointer to the shared header itself. Its
// existing transient projection fence remains in force.
func typedIRSharedScalarSliceAddress(p *IRProgram,f *IRFunction,i IRInstr)bool{
 if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRAddress||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1{return false}
 at:=i.Places[0];v:=i.Results[0]
 if at==0||int(at)>=len(f.Places)||v==0||int(v)>=len(f.Values)||f.Values[v].Type!=i.Type{return false}
 place:=f.Places[at]
 if place.ID!=at||place.Kind!=IRPlaceIndex||place.Parent!=0||place.Base==0||place.Index==0||place.Symbol!=0||len(place.Field)!=0||
    place.Type==0||int(place.Type)>=len(p.Types)||p.Types[place.Type].ID!=place.Type{return false}
 src,e:=irInterfaceValueType(p,f,place.Base);dst,e2:=irInterfaceValueType(p,f,v)
 if e!=nil||e2!=nil||src==nil||dst==nil{return false}
 elem,ok:=typedIRSharedScalarSlice(src,p.GoSizes);if !ok{return false}
 ptr,ok:=types.Unalias(dst).Underlying().(*types.Pointer);if !ok||!types.Identical(elem,ptr.Elem())||
   !types.Identical(elem,p.Types[place.Type].Go){return false}
 index,e:=irInterfaceValueType(p,f,place.Index);if e!=nil||index==nil{return false}
 basic,ok:=types.Unalias(index).Underlying().(*types.Basic)
 return ok&&basic.Info()&types.IsInteger!=0
}
