package compiler

import "go/types"

// This finite ordinary representation owns each cell with Rc. Admit only
// initialization of a fresh, previously unobservable cell or clearing to
// proved nil. Ordinary pointer headers in nonaddressable local/parameter
// slots do not themselves create a heap edge. Every operation capable of
// creating an observable address of such a slot is refused by the caller.
type typedIRRecursivePointerSite struct{
 block IRBlockID
 row int
 op IRInstr
}
func(r *typedIRRecursivePointerPlan) acyclicStores(f *IRFunction,related map[IRTypeID]bool) bool {
 if r==nil||r.program==nil||f==nil{return false}
 p:=r.program
 points:=map[IRValueID]typedIRRecursivePointerSite{}
 uses:=map[IRValueID]int{}
 placeUses:=map[IRPlaceID]int{}
 stores:=map[IRSymbolID][]typedIRRecursivePointerSite{}
 declarations:=map[IRSymbolID][]typedIRRecursivePointerSite{}
 reads:=map[IRSymbolID][]typedIRRecursivePointerSite{}
 typ:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 valueType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return typ(f.Values[id].Type)
 }
 pointerType:=func(t types.Type)bool{
  if t==nil{return false};_,ok:=types.Unalias(t).Underlying().(*types.Pointer);return ok
 }
 place:=func(id IRPlaceID)(IRPlace,bool){
  if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return IRPlace{},false};return f.Places[id],true
 }
 whole:=func(id IRPlaceID)(IRSymbolID,bool){
  pl,ok:=place(id)
  if !ok||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Parent!=0||
   pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type{return 0,false}
  return pl.Symbol,true
 }
 canonicalLocal:=func(id IRSymbolID)bool{
  if id==0||int(id)>=len(p.Symbols){return false}
  s:=p.Symbols[id]
  obj,ok:=s.Object.(*types.Var);if !ok||s.Global||s.External||s.Package!=f.Package||!types.Identical(obj.Type(),typ(s.Type)){return false}
  owned:=0
  for _,x:=range f.Locals{
   if x==0||int(x)>=len(p.Symbols){return false}
   if p.Symbols[x].Object==obj{if x!=id{return false};owned++}
  }
  for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,x:=range group{
   if x==id||x!=0&&int(x)<len(p.Symbols)&&p.Symbols[x].Object==obj{return false}
  }}
  return owned==1
 }
 for _,pl:=range f.Places[1:]{
  if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++}
  if pl.Parent!=0{placeUses[pl.Parent]++}
 }
 for _,b:=range f.Blocks{
  for _,v:=range b.Term.Inputs{uses[v]++}
  for j,op:=range b.Instrs{
   point:=typedIRRecursivePointerSite{b.ID,j,op}
   for _,c:=range op.SelectCases{
    if c.Channel==0||related[c.ChannelType]||int(c.Channel)>=len(f.Values)||related[f.Values[c.Channel].Type]||
       c.Send!=0&&(int(c.Send)>=len(f.Values)||related[f.Values[c.Send].Type]){return false}
    uses[c.Channel]++;if c.Send!=0{uses[c.Send]++}
   }
   for _,id:=range op.Results{if id==0||points[id].block!=0{return false};points[id]=point}
   if op.Callee!=0{uses[op.Callee]++};for _,id:=range op.Inputs{uses[id]++}
   for _,id:=range op.Places{placeUses[id]++}
   if op.Op==IRDeclare&&op.Symbol!=0{declarations[op.Symbol]=append(declarations[op.Symbol],point)}
   switch op.Op{
   case IRLoad,IRStore:
    if len(op.Places)!=1{continue}
    if id,ok:=whole(op.Places[0]);ok{
     if op.Op==IRLoad{reads[id]=append(reads[id],point)}else{stores[id]=append(stores[id],point)}
    }
   }
  }
 }
 before:=func(a,b typedIRRecursivePointerSite)bool{return a.block!=0&&a.block==b.block&&a.row<b.row}
 singleResult:=func(q typedIRRecursivePointerSite,v IRValueID)bool{return q.block!=0&&len(q.op.Results)==1&&q.op.Results[0]==v}
 directZero:=func(v IRValueID,q typedIRRecursivePointerSite)bool{
  a:=points[v]
  return before(a,q)&&singleResult(a,v)&&a.op.Op==IRZero&&a.op.Symbol==0&&a.op.Callee==0&&
   len(a.op.Inputs)==0&&len(a.op.Places)==0&&pointerType(valueType(v))
 }
 // The nil-only path for an existing target permits a direct pointer zero,
 // or a sample of a canonical local whose sole whole write is its exact
 // zero initialization earlier in this physical block. No parameter or
 // potentially aliased nil is inferred.
 nilValue:=func(v IRValueID,q typedIRRecursivePointerSite)bool{
  // Contextual conversion preserves nil only for the exact checked
  // pointer element identity and assignable/convertible header pair.
  for depth:=0;depth<8;depth++{
   cv:=points[v]
   if cv.op.Op!=IRConvert{break}
   if !before(cv,q)||!singleResult(cv,v)||len(cv.op.Inputs)!=1||len(cv.op.Places)!=0||cv.op.Symbol!=0||cv.op.Callee!=0{return false}
   a,b:=valueType(cv.op.Inputs[0]),valueType(v)
   if a==nil||b==nil||!types.AssignableTo(a,b)&&!types.ConvertibleTo(a,b){return false}
   pa,ok:=types.Unalias(a).Underlying().(*types.Pointer);pb,ok2:=types.Unalias(b).Underlying().(*types.Pointer)
   if !ok||!ok2||!types.Identical(pa.Elem(),pb.Elem()){return false}
   v,q=cv.op.Inputs[0],cv
  }
  if directZero(v,q){return true}
  sample:=points[v]
  if !before(sample,q)||!singleResult(sample,v)||sample.op.Op!=IRLoad||len(sample.op.Places)!=1||
   len(sample.op.Inputs)!=0||sample.op.Callee!=0{return false}
  slot,ok:=whole(sample.op.Places[0])
  if !ok||!canonicalLocal(slot)||len(stores[slot])!=1||len(declarations[slot])!=1{return false}
  init,decl:=stores[slot][0],declarations[slot][0]
  return before(decl,init)&&before(init,sample)&&len(init.op.Inputs)==1&&directZero(init.op.Inputs[0],init)
 }
 fresh:=func(target IRPlace,store typedIRRecursivePointerSite)bool{
  // Only a sampled whole local is admitted as the fresh target. Its
  // allocation result's sole consumer is the original whole init store.
  // The sampled cell header has exactly one dereference-place use, itself
  // used only by this store. No read of that local may precede this
  // publication after allocation, even if the read would be discarded.
  if target.Base==0||uses[target.Base]!=1||placeUses[target.ID]!=1{return false}
  sample:=points[target.Base]
  if !before(sample,store)||!singleResult(sample,target.Base)||sample.op.Op!=IRLoad||
   len(sample.op.Inputs)!=0||len(sample.op.Places)!=1||sample.op.Callee!=0{return false}
  slot,ok:=whole(sample.op.Places[0])
  if !ok||!canonicalLocal(slot)||len(stores[slot])!=1||len(declarations[slot])!=1{return false}
  init,decl:=stores[slot][0],declarations[slot][0]
  if !before(decl,init)||!before(init,sample)||len(init.op.Inputs)!=1{return false}
  allocated:=init.op.Inputs[0];a:=points[allocated]
  if !before(a,init)||!singleResult(a,allocated)||a.op.Op!=IRNew||
   len(a.op.Inputs)!=0||len(a.op.Places)!=0||a.op.Callee!=0||uses[allocated]!=1||
   !types.Identical(valueType(allocated),valueType(target.Base)){return false}
  // By construction this fresh allocation is only in its single local
  // before the first private dereference store. All other reads in this
  // block must occur after that write, so its RHS cannot indirectly
  // receive or retain the new cell. There is no jump between these
  // ordered same-block operations; other blocks cannot observe it earlier.
  found:=0
  for _,read:=range reads[slot]{
   if read.block==sample.block&&read.row==sample.row{found++;continue}
   if read.block==store.block&&read.row<=store.row{return false}
  }
  return found==1
 }
 for _,b:=range f.Blocks{
  for j,op:=range b.Instrs{
   if op.Op!=IRStore{continue}
   if len(op.Places)!=1{return false}
   pl,ok:=place(op.Places[0]);if !ok{return false}
   if !related[pl.Type]{continue}
   if len(op.Inputs)!=1||len(op.Results)!=0||op.Callee!=0{return false}
   if _,ok:=whole(pl.ID);ok{continue}
   if pl.Kind!=IRPlaceDeref||pl.Symbol!=0||pl.Parent!=0||pl.Base==0||pl.Index!=0||len(pl.Field)!=0{return false}
   store:=typedIRRecursivePointerSite{b.ID,j,op}
   if !nilValue(op.Inputs[0],store)&&!fresh(pl,store){return false}
  }
 }
 return true
}
