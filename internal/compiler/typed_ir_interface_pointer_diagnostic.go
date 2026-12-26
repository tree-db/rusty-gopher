package compiler

import (
 "go/types"
)

// A direct interface data diagnostic observes a location, not just Go
// pointer equality. The ordinary Rust record representation does not
// establish Go physical field offsets, nor does an empty Vec sentinel
// stand for a Go zero-byte allocation. Keep those origins outside the
// diagnostic profile until independently represented.
func typedIRDiagnosticPointerType(t types.Type)(*types.Pointer,bool){
 if t==nil{return nil,false}
 x,ok:=types.Unalias(t).Underlying().(*types.Pointer);return x,ok
}
func typedIRDiagnosticPointerTypeAt(p *IRProgram,id IRTypeID)types.Type{
 if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
 return p.Types[id].Go
}
type typedIRDiagnosticZeroOrigin struct{
 f *IRFunction
 symbol IRSymbolID
 block IRBlockID
 index int
}
func typedIRDiagnosticOneShotFrame(p *IRProgram,f *IRFunction)bool{
 if p==nil||f==nil||p.Function(f.Symbol)!=f||f.Package==0||int(f.Package)>=len(p.Packages){return false}
 return f.Symbol==p.Entry||f.InitOwner&&p.Packages[f.Package].InitFunction==f.Symbol
}
func typedIRDiagnosticOneShotBlock(f *IRFunction,id IRBlockID)bool{
 if f==nil||id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||f.Entry==0{return false}
 reachable:=map[IRBlockID]bool{};todo:=[]IRBlockID{f.Entry}
 for len(todo)>0{
  k:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if k==0||int(k)>=len(f.Blocks)||f.Blocks[k].ID!=k{return false}
  if reachable[k]{continue};reachable[k]=true;todo=append(todo,f.Blocks[k].Term.Targets...)
 }
 if !reachable[id]{return false}
 seen:=map[IRBlockID]bool{};todo=append([]IRBlockID(nil),f.Blocks[id].Term.Targets...)
 for len(todo)>0{
  k:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if k==id||k==0||int(k)>=len(f.Blocks)||f.Blocks[k].ID!=k{return false}
  if seen[k]{continue};seen[k]=true;todo=append(todo,f.Blocks[k].Term.Targets...)
 }
 return true
}
func typedIRDiagnosticZeroSymbol(p *IRProgram,f *IRFunction,id IRSymbolID)(typedIRDiagnosticZeroOrigin,bool){
 var bad typedIRDiagnosticZeroOrigin
 if p==nil||f==nil||id==0||int(id)>=len(p.Symbols){return bad,false}
 s:=p.Symbols[id]
 if s.ID!=id||s.Kind!=IRSymbolVar||s.External||s.Package==0||int(s.Package)>=len(p.Packages){return bad,false}
 obj,ok:=s.Object.(*types.Var);if !ok||obj==nil{return bad,false}
 if s.Global{
  owner:=p.SourcePackage(s.Package)
  if owner==nil||owner.Type==nil||obj.Pkg()!=owner.Type||obj.Parent()!=owner.Type.Scope()||owner.Type.Scope().Lookup(obj.Name())!=obj{return bad,false}
  return typedIRDiagnosticZeroOrigin{symbol:id},true
 }
 if !typedIRDiagnosticOneShotFrame(p,f){return bad,false}
 locals:=0;for _,local:=range f.Locals{if local==id{locals++}}
 if locals!=1{return bad,false}
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,v:=range group{if v==id{return bad,false}}}
 if f.Receiver==id{return bad,false}
 declarations:=0
 for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRDeclare&&i.Symbol==id{
   if !typedIRDiagnosticOneShotBlock(f,block.ID){return bad,false};declarations++
  }
 }}
 if declarations!=1{return bad,false}
 return typedIRDiagnosticZeroOrigin{f:f,symbol:id},true
}

// Complete physical producer census of the printable pointer type and
// related checked pointer conversions. A zero-sized diagnostic also
// considers every other zero-sized pointer type: two different Go heap
// types may refer to the same zerobase. Only one possible actual
// one-shot storage origin is currently admitted, not an allocator claim.
func typedIRInterfaceDiagnosticPointerScope(p *IRProgram,target types.Type)bool{
 ptr,ok:=typedIRDiagnosticPointerType(target);if p==nil||p.GoSizes==nil||!ok{return false}
 width:=p.GoSizes.Sizeof(ptr.Elem());if width<0{return false}
 zero:=width==0
 related:=map[IRTypeID]bool{};targetFound:=false
 for j,row:=range p.Types[1:]{
  if row.ID!=IRTypeID(j+1){return false}
  x,yes:=typedIRDiagnosticPointerType(row.Go);if !yes{continue}
  if types.Identical(row.Go,target){targetFound=true}
  if zero&&p.GoSizes.Sizeof(x.Elem())==0||types.Identical(row.Go,target)||
   types.AssignableTo(row.Go,target)||types.AssignableTo(target,row.Go)||
   types.ConvertibleTo(row.Go,target)||types.ConvertibleTo(target,row.Go){related[row.ID]=true}
 }
 if !targetFound{return false}
 validValue:=func(f *IRFunction,id IRValueID)bool{return f!=nil&&id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&p.Types[f.Values[id].Type].ID==f.Values[id].Type}
 valueType:=func(f *IRFunction,id IRValueID)types.Type{
  if !validValue(f,id){return nil}
  return typedIRDiagnosticPointerTypeAt(p,f.Values[id].Type)
 }
 // Close actual pointer conversion edges as well as canonical aliases.
 for changed:=true;changed;{
  changed=false
  for _,f:=range p.Functions{if f==nil||p.Function(f.Symbol)!=f{return false}
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1{continue}
    a,b:=i.Inputs[0],i.Results[0];if !validValue(f,a)||!validValue(f,b){return false}
    if !related[f.Values[b].Type]{continue}
    src,dst:=valueType(f,a),valueType(f,b);if src==nil||dst==nil{return false}
    if _,fromPtr:=typedIRDiagnosticPointerType(src);fromPtr&&types.ConvertibleTo(src,dst)&&!related[f.Values[a].Type]{related[f.Values[a].Type]=true;changed=true}
   }}
  }
 }
 onceSymbols:=map[IRSymbolID]bool{p.Entry:true}
 for _,pkg:=range p.Packages[1:]{if pkg.InitFunction!=0{onceSymbols[pkg.InitFunction]=true}}
 origins:=map[typedIRDiagnosticZeroOrigin]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return false}
  produced:=map[IRValueID]int{}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   // No possible reentry/opaque callable may make a one-shot local
   // zero-sized source allocation execute twice.
   if zero&&(i.Callee!=0||onceSymbols[i.Symbol]||i.Op==IRCallInterface||i.Op==IRGoIndirect){return false}
   for _,v:=range i.Results{
    if !validValue(f,v){return false}
    id:=f.Values[v].Type;if !related[id]{continue}
    result:=valueType(f,v);if result==nil{return false}
    produced[v]++
    x,isPtr:=typedIRDiagnosticPointerType(result);if !isPtr{return false}
    n:=p.GoSizes.Sizeof(x.Elem());if n<0{return false}
    form:=func()bool{return len(i.Results)==1&&i.Results[0]==v&&i.Type==id}
    recordOrigin:=func(o typedIRDiagnosticZeroOrigin)bool{
     if n!=0{return true}
     origins[o]=true;return len(origins)<=1
    }
    switch i.Op{
    case IRZero:
     if !form()||len(i.Inputs)!=0||len(i.Places)!=0{return false}
    case IRAddress:
     if !form()||len(i.Inputs)!=0||len(i.Places)!=1{return false}
     at:=i.Places[0];if at==0||int(at)>=len(f.Places){return false}
     place:=f.Places[at]
     t:=typedIRDiagnosticPointerTypeAt(p,place.Type)
     if place.ID!=at||t==nil||!types.Identical(t,x.Elem())||place.Parent!=0||place.Index!=0||len(place.Field)!=0{return false}
     switch place.Kind{
     case IRPlaceSymbol:
      if place.Base!=0||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return false}
      sym:=p.Symbols[place.Symbol]
      if sym.ID!=place.Symbol||sym.Kind!=IRSymbolVar||sym.External||sym.Type!=place.Type{return false}
      if n==0{o,ok:=typedIRDiagnosticZeroSymbol(p,f,place.Symbol);if !ok||!recordOrigin(o){return false}}
     case IRPlaceDeref:
      if place.Base==0||place.Symbol!=0{return false}
      base:=valueType(f,place.Base);bp,ok:=typedIRDiagnosticPointerType(base)
      if !ok||!types.Identical(bp.Elem(),t)||!related[f.Values[place.Base].Type]{return false}
     default:return false // no physical field/index-offset equivalence
     }
    case IRNew,IRComposite:
     if !form()||len(i.Places)!=0{return false}
     if i.Op==IRNew&&len(i.Inputs)>1{return false}
     if n==0&&(!typedIRDiagnosticOneShotFrame(p,f)||!typedIRDiagnosticOneShotBlock(f,block.ID)||
      !recordOrigin(typedIRDiagnosticZeroOrigin{f:f,block:block.ID,index:j+1})){return false}
    case IRConvert:
     if !form()||len(i.Inputs)!=1||len(i.Places)!=0{return false}
     source:=valueType(f,i.Inputs[0]);if source==nil{return false}
     if types.Identical(source,types.Typ[types.UntypedNil]){continue}
     if _,ok:=typedIRDiagnosticPointerType(source);!ok||!related[f.Values[i.Inputs[0]].Type]||!types.ConvertibleTo(source,result){return false}
    case IRLoad,IRExtract,IRChanRecv,IRTypeAssert,IRSelectCommit:
     // Existing checked value copies, receives and assertions never
     // create a new physical pointee. Closed source owns all producers.
    case IRCall:
     if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].External||
      p.Symbols[i.Symbol].Kind!=IRSymbolFunc||p.Function(i.Symbol)==nil{return false}
    default:return false
    }
   }
  }}
  for _,v:=range f.Values[1:]{if related[v.Type]&&produced[v.ID]!=1{return false}}
 }
 return true
}
