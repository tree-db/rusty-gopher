package compiler

import(
 "fmt"
 "go/ast"
 "go/constant"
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
 if !typedIRPrivateCallbackIterationGate(p,f,source.Info,loop,header){return fail("different actual checked iteration branch operand")}
 // Complete physical loop region includes the header itself, the
 // backedge and any preceding condition-evaluation blocks on reentry.
 // The exit is a real boundary; genuinely post-loop writes remain
 // ordinary outer-capture behavior.
 loopBlocks:=map[IRBlockID]bool{};work:=[]IRBlockID{header}
 for len(work)>0{
  id:=work[len(work)-1];work=work[:len(work)-1]
  if id==0||int(id)>=len(f.Blocks)||id==exit||loopBlocks[id]{continue}
  loopBlocks[id]=true;work=append(work,f.Blocks[id].Term.Targets...)
 }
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
   if !loopLocal&&!loopBlocks[b.ID]{continue}
  }
  return fail("unregistered captured destination writer or alias formation")
 }}
 return typedIRPrivateCaptureInitialization{DeclarationBlock:at,DeclarationIndex:index,ZeroValue:zero.Results[0],ZeroIndex:index+1,StoreIndex:index+2,
  LoopHeader:header,IterationEntry:entry,LoopExit:exit},nil
}

// Authenticate the actual success result at the loop branch, not
// just a source span on a physically valid arbitrary boolean. Both
// currently measured ordinary slice range lowerings have exact
// source-derived state. Unproved classic/other range shapes refuse.
func typedIRPrivateCallbackIterationGate(p *IRProgram,f *IRFunction,info *types.Info,loop ast.Node,header IRBlockID)bool{
 source,ok:=loop.(*ast.RangeStmt)
 if p==nil||f==nil||info==nil||!ok||header==0||int(header)>=len(f.Blocks){return false}
 t:=info.TypeOf(source.X);if t==nil{return false}
 if _,ok:=types.Unalias(t).Underlying().(*types.Slice);!ok{return false}
 span:=p.SpanNode(source);head:=f.Blocks[header]
 if head.Term.Kind!=IRBranch||head.Term.Span!=span||len(head.Term.Inputs)!=1||len(head.Term.Targets)!=2{return false}
 points:=map[IRValueID]typedIRArchiveRootCutProducer{}
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,id:=range op.Results{
  if _,exists:=points[id];exists{return false};points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
 }}}
 typ:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types){return nil};return p.Types[t].Go}
 uses:=func(v IRValueID)int{
  n:=0
  for _,b:=range f.Blocks[1:]{for _,id:=range b.Term.Inputs{if id==v{n++}};for _,op:=range b.Instrs{
   for _,id:=range op.Inputs{if id==v{n++}};if op.Callee==v{n++}
   for _,c:=range op.SelectCases{if c.Channel==v{n++};if c.Send==v{n++}}
  }}
  for _,pl:=range f.Places{if pl.Base==v{n++};if pl.Index==v{n++}}
  return n
 }
 gate:=head.Term.Inputs[0]
 at,ok:=points[gate]
 if !ok||at.block!=header||at.op.Span!=span||!types.Identical(typ(gate),types.Typ[types.Bool])||uses(gate)!=1||
  at.op.Symbol!=0||at.op.Callee!=0||len(at.op.Places)!=0||len(at.op.Results)==0||at.op.Results[0]!=gate{return false}
 // No sampled range initializer may be physically reentered by the
 // same iteration. Traverse from the exact loop header but never
 // cross that loop's actual false exit to an enclosing iteration.
 falseExit:=head.Term.Targets[1];if falseExit==0||int(falseExit)>=len(f.Blocks)||falseExit==header{return false}
 iterationRegion:=map[IRBlockID]bool{}
 pending:=[]IRBlockID{header}
 for len(pending)>0{
  b:=pending[len(pending)-1];pending=pending[:len(pending)-1]
  if b==falseExit||iterationRegion[b]{continue}
  if b==0||int(b)>=len(f.Blocks){return false};iterationRegion[b]=true
  pending=append(pending,f.Blocks[b].Term.Targets...)
 }
 arity:=irRangeArity(source)
 // The source range expression is sampled once before the matching
 // iterator initialization or count bound. Reuse the existing checked
 // source-to-physical operand proof, never infer identity by type.
 sourceSample:=func(v IRValueID,at typedIRArchiveRootCutProducer)bool{
  q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:at.block,points:points}
  _,ok:=q.value(v,source.X,-1,at.index,0);return ok
 }
 if arity==2{
  if at.op.Op!=IRRangeNext||at.op.Index!=arity||len(at.op.Inputs)!=1||len(at.op.Results)!=arity+1{return false}
  state:=at.op.Inputs[0];init,ok:=points[state]
  if !ok||init.op.Op!=IRRangeInit||init.op.Span!=span||init.op.Index!=arity||len(init.op.Inputs)!=1||len(init.op.Results)!=1||init.op.Results[0]!=state||
   iterationRegion[init.block]||init.op.Type!=at.op.Type||init.op.Symbol!=0||init.op.Callee!=0||len(init.op.Places)!=0||uses(state)!=1||
   !typedIRRootObservationProducerDominates(f,init,header,at.index)||!sourceSample(init.op.Inputs[0],init){return false}
  st:=init.op.Type
  return st!=0&&int(st)<len(p.Types)&&p.Types[st].Kind==IRTypeRangeState&&p.Types[st].RangeSource!=0&&int(p.Types[st].RangeSource)<len(p.Types)&&types.Identical(p.Types[p.Types[st].RangeSource].Go,t)&&
   typedIRPrivateCallbackRangeBindings(p,f,info,source,head.Term.Targets[0],iterationRegion,at.op.Results[1:],false)
 }
 // Slice index-only/zero-value range is countRange in the actual
 // ordinary lowerer: one source len snapshot, synthetic index from
 // zero, exact checked i < len and post increment of the same slot.
 if arity<0||arity>1||at.op.Op!=IRBinary||at.op.Token!=token.LSS||len(at.op.Inputs)!=2||len(at.op.Results)!=1{return false}
 index,bound:=at.op.Inputs[0],at.op.Inputs[1]
 atIndex,ok:=points[index];atBound,ok2:=points[bound]
 if !ok||!ok2||atIndex.block!=header||atIndex.index>=at.index||atIndex.op.Op!=IRLoad||atIndex.op.Span!=span||
  len(atIndex.op.Places)!=1||len(atIndex.op.Inputs)!=0||len(atIndex.op.Results)!=1||atIndex.op.Results[0]!=index||
  atBound.op.Op!=IRLen||atBound.op.Span!=span||atBound.op.Symbol!=0||atBound.op.Callee!=0||
  len(atBound.op.Inputs)!=1||len(atBound.op.Places)!=0||len(atBound.op.Results)!=1||atBound.op.Results[0]!=bound||uses(bound)!=1||
  !types.Identical(typ(index),types.Typ[types.Int])||!types.Identical(typ(bound),types.Typ[types.Int])||
  iterationRegion[atBound.block]||!typedIRRootObservationProducerDominates(f,atBound,header,at.index)||!sourceSample(atBound.op.Inputs[0],atBound){return false}
 plid:=atIndex.op.Places[0];if plid==0||int(plid)>=len(f.Places){return false}
 slot:=f.Places[plid].Symbol
 if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=nil||p.Symbols[slot].Kind!=IRSymbolVar||
  p.Symbols[slot].Global||p.Symbols[slot].External||!slices.Contains(f.Locals,slot){return false}
 sameSlot:=func(id IRPlaceID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==p.Symbols[slot].Type&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 if !sameSlot(plid){return false}
 var declaration,implicitZeroStore,zeroStore,incrementStore typedIRArchiveRootCutProducer
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Symbol==slot{
   if declaration.block!=0||op.Op!=IRDeclare||op.Span!=span||op.Type!=p.Symbols[slot].Type||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0{return false}
   declaration=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
  }
  for _,pl:=range op.Places{if sameSlot(pl){
   if op.Span!=span||len(op.Places)!=1||op.Symbol!=0||op.Callee!=0{return false}
   if op.Op==IRLoad{if len(op.Inputs)!=0||len(op.Results)!=1{return false};continue}
   if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Results)!=0{return false}
   input,ok:=points[op.Inputs[0]]
   if !ok||input.block!=b.ID||input.index>=j||input.op.Span!=span{return false}
   if input.op.Op==IRZero&&input.op.Symbol==0&&input.op.Callee==0&&len(input.op.Places)==0&&len(input.op.Inputs)==0&&len(input.op.Results)==1&&
      input.op.Results[0]==op.Inputs[0]&&types.Identical(typ(op.Inputs[0]),types.Typ[types.Int])&&uses(op.Inputs[0])==1{
    if implicitZeroStore.block!=0{return false};implicitZeroStore=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
   }else if input.op.Op==IRConst&&input.op.Constant!=nil&&input.op.Constant.Kind()==constant.Int&&input.op.Constant.ExactString()=="0"&&
      input.op.Symbol==0&&input.op.Callee==0&&len(input.op.Places)==0&&len(input.op.Inputs)==0&&len(input.op.Results)==1&&
      input.op.Results[0]==op.Inputs[0]&&types.Identical(typ(op.Inputs[0]),types.Typ[types.Int])&&uses(op.Inputs[0])==1{
    if zeroStore.block!=0{return false};zeroStore=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
   }else if input.op.Op==IRBinary&&input.op.Token==token.ADD&&len(input.op.Inputs)==2{
    if incrementStore.block!=0{return false}
    prev,ok1:=points[input.op.Inputs[0]];one,ok2:=points[input.op.Inputs[1]]
    if !ok1||!ok2||prev.block!=b.ID||one.block!=b.ID||prev.index>=one.index||one.index>=input.index||
     prev.op.Op!=IRLoad||prev.op.Span!=span||len(prev.op.Places)!=1||!sameSlot(prev.op.Places[0])||
     one.op.Op!=IRConst||one.op.Span!=span||one.op.Constant==nil||one.op.Constant.Kind()!=constant.Int||one.op.Constant.ExactString()!="1"||
     b.Term.Kind!=IRJump||len(b.Term.Targets)!=1||b.Term.Targets[0]!=header{return false}
    incrementStore=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
   }else{return false}
  }}
 }}
 // Ordinary temporary declaration itself writes a zero value, then
 // countRange separately initializes the index with constant zero.
 // Both actual initial stores must be distinct and precisely ordered.
 if declaration.block==0||implicitZeroStore.block==0||zeroStore.block==0||incrementStore.block==0||
  declaration.block!=implicitZeroStore.block||declaration.block!=zeroStore.block||
  implicitZeroStore.op.Places[0]==zeroStore.op.Places[0]||
  declaration.index+2!=implicitZeroStore.index||implicitZeroStore.index+2!=zeroStore.index||
  points[implicitZeroStore.op.Inputs[0]].index!=declaration.index+1||
  points[zeroStore.op.Inputs[0]].index!=implicitZeroStore.index+1||
  zeroStore.block==incrementStore.block||iterationRegion[zeroStore.block]||!iterationRegion[incrementStore.block]||
  !typedIRRootObservationProducerDominates(f,zeroStore,header,at.index){return false}
 // Every actual header predecessor is either the initial snapshot
 // block or the single verified post-increment block. In particular,
 // a copied alternate backedge cannot bypass the increment.
 predecessors:=map[IRBlockID]bool{}
 for _,b:=range f.Blocks[1:]{for _,target:=range b.Term.Targets{if target==header{predecessors[b.ID]=true}}}
 if len(predecessors)!=2||!predecessors[zeroStore.block]||!predecessors[incrementStore.block]{return false}
 firstEdge:=f.Blocks[zeroStore.block].Term
 if firstEdge.Kind!=IRJump||firstEdge.Span!=span||len(firstEdge.Inputs)!=0||
  len(firstEdge.Targets)!=1||firstEdge.Targets[0]!=header{return false}
 if arity==0{return uses(index)==1}
 return typedIRPrivateCallbackRangeBindings(p,f,info,source,head.Term.Targets[0],iterationRegion,[]IRValueID{index},true)
}

// The ordinary lowerer binds current range row values into the actual
// checked lexical destinations before any body statement. Authenticate
// those source objects, their canonical owned slots, and the exact true
// edge declarations/stores; correct branch shape alone is insufficient.
func typedIRPrivateCallbackRangeBindings(p *IRProgram,f *IRFunction,info *types.Info,source *ast.RangeStmt,
 entry IRBlockID,region map[IRBlockID]bool,values []IRValueID,counted bool)bool{
 if p==nil||f==nil||info==nil||source==nil||entry==0||int(entry)>=len(f.Blocks)||!region[entry]||
  len(values)!=irRangeArity(source)||len(values)>2||source.Tok!=token.DEFINE&&source.Tok!=token.ASSIGN{return false}
 fresh:=false
 if source.Tok==token.DEFINE{owner:=p.SourcePackage(f.Package);if owner==nil||owner.Info!=info{return false};var e error;fresh,e=typedIRLoopFresh(owner,source);if e!=nil{return false}}
 span:=p.SpanNode(source)
 owned:=map[IRSymbolID]bool{}
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range group{owned[id]=true}}
 if f.Receiver!=0{owned[f.Receiver]=true}
 type binding struct{slot IRSymbolID;typ IRTypeID;value IRValueID}
 bindings:=[]binding{};seenSlots:=map[IRSymbolID]bool{}
 expectedUses:=map[IRValueID]int{}
 lhs:=[]ast.Expr{source.Key,source.Value}
 for j,value:=range values{
  if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||f.Values[value].Span!=span{return false}
  if _,ok:=expectedUses[value];ok{return false}
  expectedUses[value]=0;if counted{expectedUses[value]=1}
  if !irRangeVar(lhs[j]){continue}
  id,ok:=ast.Unparen(lhs[j]).(*ast.Ident);if !ok{return false}
  var obj *types.Var
  if source.Tok==token.DEFINE{obj,_=info.Defs[id].(*types.Var)}else{obj,_=info.Uses[id].(*types.Var)}
  if obj==nil{return false}
  slot:=IRSymbolID(0)
  for candidate:=range owned{
   if candidate==0||int(candidate)>=len(p.Symbols){return false}
   if p.Symbols[candidate].Object!=obj{continue}
   if slot!=0{return false};slot=candidate
  }
  if slot==0||seenSlots[slot]||source.Tok==token.DEFINE&&!slices.Contains(f.Locals,slot){return false}
  seenSlots[slot]=true
  row:=p.Symbols[slot];typ:=row.Type
  if row.Kind!=IRSymbolVar||row.Global||row.External||typ==0||int(typ)>=len(p.Types)||
   !types.Identical(p.Types[typ].Go,obj.Type())||f.Values[value].Type!=typ{return false}
  bindings=append(bindings,binding{slot:slot,typ:typ,value:value});expectedUses[value]++
 }
 whole:=func(id IRPlaceID,b binding)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==b.slot&&pl.Type==b.typ&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 ops:=f.Blocks[entry].Instrs
 stores:=0
 if fresh{stores=len(bindings)}
 if len(ops)<stores+len(bindings){return false}
 for j,b:=range bindings{
  if fresh{
   decl:=ops[j]
   if decl.Op!=IRDeclare||decl.Span!=span||decl.Symbol!=b.slot||decl.Type!=b.typ||decl.Callee!=0||
    len(decl.Inputs)!=0||len(decl.Results)!=0||len(decl.Places)!=0{return false}
  }
  store:=ops[stores+j]
  if store.Op!=IRStore||store.Span!=span||store.Symbol!=0||store.Callee!=0||len(store.Inputs)!=1||store.Inputs[0]!=b.value||
   len(store.Results)!=0||len(store.Places)!=1||!whole(store.Places[0],b){return false}
 }
 for _,pl:=range f.Places[1:]{for _,b:=range bindings{if pl.Symbol==b.slot&&!whole(pl.ID,b){return false}}}
 rooted:=func(id IRPlaceID,b binding)bool{
  for steps:=0;id!=0&&steps<len(f.Places);steps++{
   if int(id)>=len(f.Places){return false}
   if whole(id,b){return true};id=f.Places[id].Parent
  }
  return false
 }
 uses:=map[IRValueID]int{}
 addresses:=map[IRValueID]bool{}
 sample:=func(id IRValueID){if _,ok:=expectedUses[id];ok{uses[id]++}}
 for _,pl:=range f.Places{sample(pl.Base);sample(pl.Index)}
 for _,block:=range f.Blocks[1:]{
  for _,id:=range block.Term.Inputs{sample(id)}
  for j,op:=range block.Instrs{
   for _,id:=range op.Inputs{sample(id)};sample(op.Callee)
   for _,c:=range op.SelectCases{sample(c.Channel);sample(c.Send)}
   if !region[block.ID]{continue}
   for k,b:=range bindings{
    if op.Symbol==b.slot&&!(fresh&&block.ID==entry&&j==k&&op.Op==IRDeclare){return false}
    for _,place:=range op.Places{
     if !rooted(place,b){continue}
     if op.Op==IRStore&&!(block.ID==entry&&j==stores+k&&whole(place,b)){return false}
     if op.Op!=IRStore&&op.Op!=IRLoad&&op.Op!=IRAddress{return false}
     if op.Op==IRLoad||op.Op==IRAddress{
      write:=typedIRArchiveRootCutProducer{op:ops[stores+k],block:entry,index:stores+k}
      if !typedIRRootObservationProducerDominates(f,write,block.ID,j){return false}
     }
     if op.Op==IRAddress{
      if len(op.Results)!=1||addresses[op.Results[0]]{return false};addresses[op.Results[0]]=true
     }
    }
   }
  }
 }
 for id,n:=range expectedUses{if uses[id]!=n{return false}}
 // The bounded callback route can sample an address of a range value
 // for its actual ordinary concrete bound receiver, but no other
 // storage/address consumer may escape or overwrite that value.
 if len(addresses)>0{
  consumed:=map[IRValueID]int{}
  for _,pl:=range f.Places{if addresses[pl.Base]||addresses[pl.Index]{return false}}
  for _,block:=range f.Blocks[1:]{
   for _,id:=range block.Term.Inputs{if addresses[id]{return false}}
   for _,op:=range block.Instrs{
    if addresses[op.Callee]{return false}
    for _,c:=range op.SelectCases{if addresses[c.Channel]||addresses[c.Send]{return false}}
    for j,id:=range op.Inputs{if addresses[id]{
     if op.Op!=IRMethodRef||j!=0||len(op.Inputs)!=1{return false};consumed[id]++
    }}
   }
  }
  for id:=range addresses{if consumed[id]!=1{return false}}
 }
 return true
}
