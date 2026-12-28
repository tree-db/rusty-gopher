package compiler

import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "slices"
)

// Proof of the checked captured local declaration's own zero writeback.
// A loop-local slot must be initialized on every admitted true-iteration
// route to its lexical callback, not just dominate it from function entry.
type typedIRPrivateCaptureInitialization struct{
 DeclarationBlock IRBlockID `json:"declaration_block"`
 DeclarationIndex int `json:"declaration_index"`
 ZeroValue IRValueID `json:"zero_value"`
 ZeroIndex int `json:"zero_index"`
 StoreIndex int `json:"store_index"`
 LoopHeader IRBlockID `json:"loop_header"`
 IterationEntry IRBlockID `json:"iteration_entry"`
 LoopExit IRBlockID `json:"loop_exit"`
}
func typedIRPrivateCallbackCaptureInitialization(p *IRProgram,f *IRFunction,def *ast.Ident,literal *ast.FuncLit,
 slot IRSymbolID,loopLocal bool,ctor typedIRArchiveRootCutProducer)(typedIRPrivateCaptureInitialization,error){
 fail:=func(reason string)(typedIRPrivateCaptureInitialization,error){return typedIRPrivateCaptureInitialization{},fmt.Errorf("private callback captured initialization: %s",reason)}
 if p==nil||f==nil||p.Function(f.Symbol)!=f||f.Decl==nil||f.Body!=f.Decl.Body||def==nil||literal==nil||
  slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].ID!=slot||p.Symbols[slot].Global||p.Symbols[slot].External||
  !slices.Contains(f.Locals,slot)||!slices.Contains(f.CapturedCells,slot)||len(f.Blocks)>257||
  ctor.block==0||int(ctor.block)>=len(f.Blocks)||ctor.index<0||ctor.index>=len(f.Blocks[ctor.block].Instrs)||
  !reflect.DeepEqual(ctor.op,f.Blocks[ctor.block].Instrs[ctor.index])||ctor.op.Op!=IRMakeClosure||ctor.op.Span!=p.SpanNode(literal){return fail("different exact checked captured local and lexical formation")}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil{return fail("missing actual checked source owner")}
 obj,ok:=source.Info.Defs[def].(*types.Var)
 typ:=p.Symbols[slot].Type
 if !ok||obj!=p.Symbols[slot].Object||typ==0||int(typ)>=len(p.Types)||!types.Identical(p.Types[typ].Go,obj.Type()){
  return fail("different actual checked captured object")
 }
 var owned,captured int
 for _,id:=range f.Locals{if id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==obj{if id!=slot{return fail("different canonical owned captured source object slot")};owned++}}
 for _,id:=range f.CapturedCells{if id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==obj{if id!=slot{return fail("different canonical captured cell source object slot")};captured++}}
 if owned!=1||captured!=1{return fail("different unique owned checked capture cell")}
 if _,ok:=obj.Type().Underlying().(*types.Slice);!ok{return fail("different exact captured slice descriptor")}
 parent:=parentNodes(f.Body)
 spec,ok:=parent[def].(*ast.ValueSpec)
 if !ok||len(spec.Values)!=0||spec.Type==nil||!slices.Contains(spec.Names,def){return fail("exact checked uninitialized local ValueSpec")}
 decl,ok:=parent[spec].(*ast.GenDecl)
 if !ok||decl.Tok!=token.VAR{return fail("exact checked local var declaration")}
 loopOf:=func(node ast.Node)ast.Node{
  for x:=parent[node];x!=nil;x=parent[x]{switch x.(type){case *ast.RangeStmt,*ast.ForStmt:return x}}
  return nil
 }
 loop:=loopOf(literal);definitionLoop:=loopOf(def)
 if loop==nil||loopLocal!=(definitionLoop==loop)||!loopLocal&&definitionLoop!=nil{return fail("different exact captured declaration/iteration source ancestry")}
 var header,entry,exit IRBlockID
 for _,b:=range f.Blocks[1:]{
  if b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(loop){
   if header!=0||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]==b.Term.Targets[1]{
    return fail("different unique physical checked loop branch")
   }
   header,entry,exit=b.ID,b.Term.Targets[0],b.Term.Targets[1]
  }
 }
 if header==0||entry==0||exit==0||int(entry)>=len(f.Blocks)||int(exit)>=len(f.Blocks){return fail("missing actual checked true iteration entry and exit")}
 whole:=func(id IRPlaceID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==typ&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 formUses:=0
 for _,id:=range ctor.op.Places{if whole(id){formUses++}}
 if formUses!=1{return fail("different actual lexical capture place")}
 for j,pl:=range f.Places{if j!=0&&(pl.Symbol==slot&&!whole(IRPlaceID(j))||pl.Parent!=0&&whole(pl.Parent)){return fail("unproved captured projected/aliased storage")}}
 var at IRBlockID;index:=-1
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRDeclare&&op.Symbol==slot{
   if at!=0||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||op.Callee!=0||op.Type!=typ||op.Span!=p.SpanNode(spec){return fail("different unique physical original captured declaration")}
   at,index=b.ID,j
  }
 }}
 if at==0||index+2>=len(f.Blocks[at].Instrs){return fail("missing contiguous captured zero initialization")}
 ops:=f.Blocks[at].Instrs
 zero,store:=ops[index+1],ops[index+2]
 if zero.Op!=IRZero||zero.Symbol!=0||zero.Callee!=0||len(zero.Places)!=0||len(zero.Inputs)!=0||len(zero.Results)!=1||
  zero.Type!=typ||zero.Span!=p.SpanNode(spec)||zero.Results[0]==0||int(zero.Results[0])>=len(f.Values)||
  f.Values[zero.Results[0]].Type!=typ||f.Values[zero.Results[0]].Span!=zero.Span||store.Op!=IRStore||store.Symbol!=0||
  store.Callee!=0||len(store.Places)!=1||!whole(store.Places[0])||len(store.Inputs)!=1||store.Inputs[0]!=zero.Results[0]||
  len(store.Results)!=0||store.Span!=p.SpanNode(spec){return fail("different actual captured zero value and whole-slot writeback")}
 // The original zero is a pure SSA result and must feed exactly
 // the original declaration writeback, never another implicit storage
 // or sampled descriptor consumer.
 zeroID:=zero.Results[0];definitions,uses:=0,0
 for _,b:=range f.Blocks[1:]{
  for _,id:=range b.Term.Inputs{if id==zeroID{uses++}}
  for _,op:=range b.Instrs{
   for _,id:=range op.Results{if id==zeroID{definitions++}}
   for _,id:=range op.Inputs{if id==zeroID{uses++}}
   if op.Callee==zeroID{uses++}
   for _,c:=range op.SelectCases{if c.Channel==zeroID{uses++};if c.Send==zeroID{uses++}}
  }
 }
 for _,pl:=range f.Places{if pl.Base==zeroID{uses++};if pl.Index==zeroID{uses++}}
 if definitions!=1||uses!=1{return fail("different exact sole zero descriptor writeback")}
 write:=typedIRArchiveRootCutProducer{op:store,block:at,index:index+2}
 if !typedIRRootObservationProducerDominates(f,write,ctor.block,ctor.index){return fail("captured initialization does not dominate lexical formation")}
 // Reachability cuts are physical block/edge identities, never matching
 // labels or assuming source block order. The true iteration corridor
 // stops at the checked loop header and exit.
 reachable:=func(start,target,banBlock,banFrom,banTo IRBlockID,inside bool)bool{
  seen:=map[IRBlockID]bool{};work:=[]IRBlockID{start}
  for len(work)>0{
   id:=work[len(work)-1];work=work[:len(work)-1]
   if id==0||int(id)>=len(f.Blocks)||seen[id]||id==banBlock||inside&&(id==header||id==exit){continue}
   if id==target{return true};seen[id]=true
   for _,next:=range f.Blocks[id].Term.Targets{if id!=banFrom||next!=banTo{work=append(work,next)}}
  }
  return false
 }
 if !reachable(entry,ctor.block,0,0,0,true)||reachable(f.Entry,ctor.block,0,header,entry,false){
  return fail("lexical formation does not belong to the exact true iteration edge")
 }
 if loopLocal{
  if !reachable(entry,at,0,0,0,true)||reachable(f.Entry,at,0,header,entry,false)||
   reachable(entry,ctor.block,at,0,0,true){return fail("loop-local initialization is not on every true iteration path to closure")}
  for _,next:=range f.Blocks[ctor.block].Term.Targets{if reachable(next,ctor.block,0,0,0,true){return fail("lexical callback formation reenters without the next checked iteration")}}
 }else{
  if reachable(entry,at,0,0,0,true)||!typedIRRootObservationProducerDominates(f,write,header,0){
   return fail("outer captured initialization does not precede the actual loop")
  }
 }
 // Every other address/capture of this root slot would invalidate the
 // closed direct-storage proof. Loop-local root writes are restricted
 // to this original initialization; child stores remain the existing
 // independently joined append/writeback proof. Outer root stores
 // outside the callback iteration retain their ordinary semantics.
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  slotUse:=op.Symbol==slot
  for _,id:=range op.Places{if whole(id){slotUse=true}}
  if !slotUse{continue}
  if b.ID==at&&(j==index||j==index+2){continue}
  if b.ID==ctor.block&&j==ctor.index&&op.Op==IRMakeClosure{continue}
  switch op.Op{
  case IRLoad:continue
  case IRStore:
   if !loopLocal&&!reachable(entry,b.ID,0,0,0,true){continue}
  }
  return fail("unregistered captured destination writer or alias formation")
 }}
 return typedIRPrivateCaptureInitialization{DeclarationBlock:at,DeclarationIndex:index,ZeroValue:zero.Results[0],ZeroIndex:index+1,StoreIndex:index+2,
  LoopHeader:header,IterationEntry:entry,LoopExit:exit},nil
}
