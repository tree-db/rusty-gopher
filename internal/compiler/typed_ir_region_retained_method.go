package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Whole local callable storage receives a separate ownership receipt.
// The source object, complete physical use census and all actual calls
// must agree; a matching function signature does not establish origin.
type typedIRRetainedMethodSymbol struct{
 owner,physical *IRFunction
 locals int
 prohibited,foreign bool
}
type typedIRRetainedMethodCensus struct{
 p *IRProgram
 rows map[IRSymbolID]typedIRRetainedMethodSymbol
 uses map[*Package]map[types.Object][]*ast.Ident
 methodOriginUses map[*Package]map[*types.Func][]*ast.Ident
}
func newTypedIRRetainedMethodCensus(p *IRProgram)*typedIRRetainedMethodCensus{
 if p==nil{return nil}
 c:=&typedIRRetainedMethodCensus{p:p,rows:map[IRSymbolID]typedIRRetainedMethodSymbol{},uses:map[*Package]map[types.Object][]*ast.Ident{}}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return nil}
  for _,id:=range f.Locals{
   row:=c.rows[id];row.locals++;row.owner=f;c.rows[id]=row
  }
  prohibit:=func(id IRSymbolID){if id!=0{row:=c.rows[id];row.prohibited=true;c.rows[id]=row}}
  prohibit(f.Receiver)
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range ids{prohibit(id)}}
  observe:=func(id IRSymbolID){
   if id==0{return}
   row:=c.rows[id];if row.physical!=nil&&row.physical!=f{row.foreign=true}
   row.physical=f;c.rows[id]=row
  }
  for _,pl:=range f.Places{observe(pl.Symbol)}
  for _,block:=range f.Blocks{for _,i:=range block.Instrs{observe(i.Symbol)}}
 }
 return c
}
func(c *typedIRRetainedMethodCensus) owns(f *IRFunction,id IRSymbolID)bool{
 if c==nil||c.p==nil||f==nil||id==0||int(id)>=len(c.p.Symbols)||c.p.Function(f.Symbol)!=f{return false}
 row:=c.rows[id];sy:=c.p.Symbols[id]
 return sy.ID==id&&sy.Kind==IRSymbolVar&&!sy.Global&&!sy.External&&
  row.locals==1&&row.owner==f&&row.physical==f&&!row.prohibited&&!row.foreign
}
func(c *typedIRRetainedMethodCensus) checkedUses(source *Package,object types.Object)[]*ast.Ident{
 if c==nil||source==nil||source.Info==nil||object==nil{return nil}
 rows:=c.uses[source]
 if rows==nil{
  rows=map[types.Object][]*ast.Ident{}
  for id,ob:=range source.Info.Uses{if ob!=nil{rows[ob]=append(rows[ob],id)}}
  c.uses[source]=rows
 }
 return rows[object]
}

// Complete original method-declaration lexical use census is separate
// from the raw object census used by slots and receiverless functions.
// Instantiated selectors can carry distinct go/types.Func objects.
func(c *typedIRRetainedMethodCensus) checkedMethodOriginUses(source *Package,origin *types.Func)[]*ast.Ident{
 if c==nil||source==nil||source.Info==nil||origin==nil||origin.Origin()!=origin{return nil}
 sig,ok:=origin.Type().(*types.Signature);if !ok||sig.Recv()==nil{return nil}
 if c.methodOriginUses==nil{c.methodOriginUses=map[*Package]map[*types.Func][]*ast.Ident{}}
 rows:=c.methodOriginUses[source]
 if rows==nil{
  rows=map[*types.Func][]*ast.Ident{}
  for id,obj:=range source.Info.Uses{
   method,ok:=obj.(*types.Func);if !ok||method==nil{continue}
   declaration:=method.Origin();if declaration==nil{continue}
   sig,ok:=declaration.Type().(*types.Signature);if !ok||sig.Recv()==nil{continue}
   rows[declaration]=append(rows[declaration],id)
  }
  c.methodOriginUses[source]=rows
 }
 return rows[origin]
}

// Per-frame exact operand/place census reuses the indexed callable
// producer/source/CFG proof. Each local candidate checks only its own
// physical root, and no select/terminator/projected use can disappear.
type typedIRRetainedMethodFrame struct{
 index *typedIRStaticCallableIndex
 census *typedIRRetainedMethodCensus
 inputUses map[IRValueID][]typedIRStaticCallablePosition
 nonInput map[IRValueID]bool
 roots map[IRSymbolID][]IRPlaceID
 placeUses map[IRPlaceID][]typedIRStaticCallablePosition
 projected map[IRPlaceID]bool
 symbolEffects map[IRSymbolID][]typedIRStaticCallablePosition
 declarations map[types.Object][]*ast.AssignStmt
 cfg *typedIRRetainedCFG
 cfgAttempted bool
 }
func newTypedIRRetainedMethodFrame(index *typedIRStaticCallableIndex,census *typedIRRetainedMethodCensus)*typedIRRetainedMethodFrame{
 if index==nil||index.base==nil||census==nil||census.p!=index.p||!index.matches(index.bindings,index.f){return nil}
 f:=index.f
 x:=&typedIRRetainedMethodFrame{index:index,census:census,inputUses:map[IRValueID][]typedIRStaticCallablePosition{},
  nonInput:map[IRValueID]bool{},roots:map[IRSymbolID][]IRPlaceID{},placeUses:map[IRPlaceID][]typedIRStaticCallablePosition{},
  projected:map[IRPlaceID]bool{},symbolEffects:map[IRSymbolID][]typedIRStaticCallablePosition{},declarations:map[types.Object][]*ast.AssignStmt{}}
 for j,pl:=range f.Places{
  if pl.ID!=IRPlaceID(j){return nil}
  if pl.Symbol!=0{x.roots[pl.Symbol]=append(x.roots[pl.Symbol],pl.ID)}
  if pl.Parent!=0{x.projected[pl.Parent]=true}
  for _,v:=range []IRValueID{pl.Base,pl.Index}{if v!=0{x.nonInput[v]=true}}
 }
 for _,block:=range f.Blocks{
  for _,v:=range block.Term.Inputs{if v!=0{x.nonInput[v]=true}}
  for j,i:=range block.Instrs{
   pos:=typedIRStaticCallablePosition{block.ID,j}
   for _,v:=range i.Inputs{x.inputUses[v]=append(x.inputUses[v],pos)}
   if i.Callee!=0{x.nonInput[i.Callee]=true}
   for _,row:=range i.SelectCases{if row.Channel!=0{x.nonInput[row.Channel]=true};if row.Send!=0{x.nonInput[row.Send]=true}}
   for _,id:=range i.Places{x.placeUses[id]=append(x.placeUses[id],pos)}
   if i.Symbol!=0{x.symbolEffects[i.Symbol]=append(x.symbolEffects[i.Symbol],pos)}
  }
 }
 // Actual short declarations in this checked source frame. A source
 // reference in a nested closure remains visible in checkedUses but
 // cannot borrow an ordinary callable receipt here.
 ast.Inspect(f.Body,func(n ast.Node)bool{
  a,ok:=n.(*ast.AssignStmt)
  if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||!index.base.frame[a.Lhs[0]]{return true}
  id,ok:=a.Lhs[0].(*ast.Ident)
  if !ok{return true}
  object:=index.base.source.Info.Defs[id]
  if object!=nil{x.declarations[object]=append(x.declarations[object],a)}
  return true
 })
 return x
}
func(x *typedIRRetainedMethodFrame) instruction(pos typedIRStaticCallablePosition)(IRInstr,bool){
 f:=x.index.f
 if pos.block==0||int(pos.block)>=len(f.Blocks)||f.Blocks[pos.block].ID!=pos.block||pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){return IRInstr{},false}
 return f.Blocks[pos.block].Instrs[pos.index],true
}
func(x *typedIRRetainedMethodFrame) graph()*typedIRRetainedCFG{
 if x==nil{return nil}
 if !x.cfgAttempted{x.cfgAttempted=true;x.cfg=newTypedIRRetainedCFG(x.index)}
 return x.cfg
}
func(x *typedIRRetainedMethodFrame) once(block IRBlockID)bool{return x.graph().once(block)}
func(x *typedIRRetainedMethodFrame) dominates(def,use typedIRStaticCallablePosition)bool{return x.graph().dominates(def,use)}
func typedIRRetainedPlainLocalEffect(i IRInstr)bool{
 return i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&
  len(i.FieldPath)==0&&!i.Spread&&!i.Ellipsis&&i.BoundMask==0&&len(i.CompositeKeys)==0&&i.Token==token.ILLEGAL&&
  i.Constant==nil&&i.Index==0&&len(i.SelectCases)==0&&!i.SelectDefault
}

// Certify one actual selected method sampled once by a private short
// declaration. The non-reentered initializing store dominates each
// physical load, every load's sole use is its own actual direct call
// (possibly after argument CFG evaluation; results may be discarded),
// and every checked lexical use of the local is accounted for. Calls
// may execute repeatedly after the one stable sample; the sample and
// slot themselves may not be reinitialized or reentered.
func(x *typedIRRetainedMethodFrame) prove(ctor IRInstr,position typedIRStaticCallablePosition)(*IRFunction,[]typedIRParentRegionSite,bool){
 receipt,ok:=x.proveMethod(ctor,position)
 if !ok||receipt==nil{return nil,nil,false}
 return receipt.target,receipt.sites,true
}

func(x *typedIRRetainedMethodFrame) proveMethod(ctor IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedLocalCallableReceipt,bool){
 return x.proveMethodWithTransfer(ctor,position,nil)
}
func(x *typedIRRetainedMethodFrame) proveMethodWithTransfer(ctor IRInstr,position typedIRStaticCallablePosition,transfer *typedIRRetainedFormalTransferIndex)(*typedIRRetainedLocalCallableReceipt,bool){
 if x==nil||x.index==nil||!typedIRCheckedMethodInstructionShape(ctor)||len(ctor.SelectCases)!=0||ctor.SelectDefault{return nil,false}
 return x.proveLocalCallableWithTransfer(ctor,position,typedIRRetainedBoundMethodConstructor,nil,transfer)
}

// Constructor-specific authority is separate from complete immutable
// local storage/use custody. The previous bound-method source/sampling
// proof is retained literally; the new capture-free literal supplies its
// own actual source constructor and stronger per-invocation proof.
type typedIRRetainedConstructorProof func(*typedIRRetainedMethodFrame,IRInstr,typedIRStaticCallablePosition,ast.Expr,types.Type)(*IRFunction,*types.Signature,bool)
type typedIRRetainedInvocationProof func(*typedIRRetainedMethodFrame,*IRFunction,*types.Signature,*ast.CallExpr,IRInstr,typedIRStaticCallablePosition,typedIRStaticCallablePosition)bool
type typedIRRetainedLocalCallableReceipt struct{
 owner,target *IRFunction
 slot IRSymbolID
 formation,declaration,store typedIRStaticCallablePosition
 // Only terminal callee loads have a call partner. Every physical
 // load (including a copy operand) also belongs to its storage row.
 loads,calls []typedIRStaticCallablePosition
 sites []typedIRParentRegionSite
 storage []typedIRRetainedCallableStorage
 method bool
 transfer *typedIRRetainedFormalTransfer
}
type typedIRRetainedCallableStorage struct{
 slot,from IRSymbolID
 sample,declaration,store typedIRStaticCallablePosition
 loads []typedIRStaticCallablePosition
 formal bool // initialized by the exact incoming ABI, never a fake local store
}
type typedIRRetainedCallableStorageGraph struct{
 storage []typedIRRetainedCallableStorage
 loads,calls []typedIRStaticCallablePosition
 transfer *typedIRRetainedFormalTransfer
}

func typedIRRetainedBoundMethodConstructor(x *typedIRRetainedMethodFrame,ctor IRInstr,position typedIRStaticCallablePosition,rhs ast.Expr,actual types.Type)(*IRFunction,*types.Signature,bool){
 fail:=func()(*IRFunction,*types.Signature,bool){return nil,nil,false}
 index:=x.index;b,p,f:=index.bindings,index.p,index.f;source:=index.base.source;result:=ctor.Results[0]
 // The retained constructor must itself satisfy the exact independent
 // checked frozen method formation and ordinary direct sampling proof.
 target,sig,err:=typedIRWorkerLocalMethodWithLookups(b,f,ctor,index.base.sourceLookup,index.base.resultLookup)
 if err!=nil||target==nil||sig==nil||sig.Variadic()||target.Package!=f.Package||
    !typedIRStaticCallableFamilyBody(b,target)||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||
    target.Closure!=0||len(target.Captures)+len(target.CapturedCells)!=0||
    !typedIRMethodSiteIdentical(actual,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,result),sig)||
    !typedIRRegionImmediateMethodData(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)){return fail()}
 for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{for j:=0;j<tuple.Len();j++{if !typedIRRegionImmediateMethodData(tuple.At(j).Type()){return fail()}}}
 expr,owner,parent,ok:=index.base.sourceLookup(ctor.Span,func(e ast.Expr)bool{return e==rhs})
 if !ok||owner!=source||parent==nil{return fail()}
 sel,ok:=expr.(*ast.SelectorExpr)
 if !ok{return fail()}
 ref,ok:=b.Graph.Resolve(f.Instance,sel)
 if !ok||ref.DynamicInterface||ref.Signature==nil||!types.Identical(ref.Signature,sig)||
    !typedIRStaticCallableMethodFormation(b,f,target,source,parent,sel,ref,ctor,position,index.definitions,x.dominates,index){return fail()}
 return target,sig,true
}

// A whole short-declared slot can be initialized from either the one
// original constructor or an authenticated load of a previous slot.
// This first receipt proves the initialization itself; it grants no
// callable target or use authority.
type typedIRRetainedSlotInitialization struct{
 slot IRSymbolID
 object *types.Var
 actual types.Type
 rhs ast.Expr
 root IRPlaceID
 sample,declaration,store typedIRStaticCallablePosition
 formal bool // only a separately checked direct-helper formal root
}
func(x *typedIRRetainedMethodFrame) initializeSlot(producer IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedSlotInitialization,bool){
 fail:=func()(*typedIRRetainedSlotInitialization,bool){return nil,false}
 if x==nil||x.index==nil||len(producer.Results)!=1||producer.Results[0]==0{return fail()}
 index:=x.index;b,p,f:=index.bindings,index.p,index.f;result:=producer.Results[0]
 if !index.instructionAt(position,producer)||index.positions[result]!=position||index.definitions[result]!=1||
    x.nonInput[result]||len(x.inputUses[result])!=1{return fail()}
 storePos:=x.inputUses[result][0]
 store,ok:=x.instruction(storePos)
 if !ok||store.Op!=IRStore||!typedIRRetainedPlainLocalEffect(store)||store.Symbol!=0||store.Type!=0||len(store.Results)!=0||
    len(store.Inputs)!=1||store.Inputs[0]!=result||len(store.Places)!=1||position.block!=storePos.block||
    !x.dominates(position,storePos)||!x.once(storePos.block){return fail()}
 rootID:=store.Places[0]
 if rootID==0||int(rootID)>=len(f.Places){return fail()}
 root:=f.Places[rootID];slot:=root.Symbol
 if !x.census.owns(f,slot){return fail()}
 sy:=p.Symbols[slot]
 object,ok:=sy.Object.(*types.Var)
 if !ok||object==nil||b.locals[f.Instance][object]!=slot{return fail()}
 source:=index.base.source
 actual,err:=b.Graph.ActualType(f.Instance,object.Type())
 if err!=nil||!typedIRMethodSiteIdentical(actual,typedIRMethodSiteType(p,sy.Type)){return fail()}
 decls:=x.declarations[object]
 if len(decls)!=1{return fail()}
 decl:=decls[0]
 rhs:=ast.Unparen(decl.Rhs[0])
 def,ok:=decl.Lhs[0].(*ast.Ident)
 if !ok||rhs==nil||source.Info.Defs[def]!=object||p.SpanNode(decl)!=store.Span||p.SpanNode(rhs)!=producer.Span||
    root.Span!=p.SpanNode(def){return fail()}
 effects:=x.symbolEffects[slot]
 if len(effects)!=1{return fail()}
 declare,ok:=x.instruction(effects[0])
 if !ok||declare.Op!=IRDeclare||!typedIRRetainedPlainLocalEffect(declare)||declare.Symbol!=slot||declare.Type!=sy.Type||
    declare.Span!=store.Span||len(declare.Inputs)+len(declare.Results)+len(declare.Places)!=0||
    effects[0].block!=storePos.block||!x.dominates(effects[0],storePos){return fail()}
 return &typedIRRetainedSlotInitialization{slot:slot,object:object,actual:actual,rhs:rhs,root:rootID,
  sample:position,declaration:effects[0],store:storePos},true
}

// One actual constructor origin may flow through an acyclic graph of
// distinct whole immutable private short slots. Every source use and
// physical load is partitioned into its own direct invocation or the
// unique initializing store of another checked local. No signature
// shortcut, rebind, projected use, general transfer or escape is
// allowed; every copy retains the original already sampled target.
func(x *typedIRRetainedMethodFrame) proveLocalCallable(ctor IRInstr,position typedIRStaticCallablePosition,constructor typedIRRetainedConstructorProof,invocationProof typedIRRetainedInvocationProof)(*typedIRRetainedLocalCallableReceipt,bool){
 return x.proveLocalCallableWithTransfer(ctor,position,constructor,invocationProof,nil)
}
func(x *typedIRRetainedMethodFrame) proveLocalCallableWithTransfer(ctor IRInstr,position typedIRStaticCallablePosition,constructor typedIRRetainedConstructorProof,invocationProof typedIRRetainedInvocationProof,transfer *typedIRRetainedFormalTransferIndex)(*typedIRRetainedLocalCallableReceipt,bool){
 fail:=func()(*typedIRRetainedLocalCallableReceipt,bool){return nil,false}
 if x==nil||x.index==nil||constructor==nil||len(ctor.Results)!=1||ctor.Results[0]==0||len(ctor.SelectCases)!=0||ctor.SelectDefault{return fail()}
 root,ok:=x.initializeSlot(ctor,position)
 if !ok{return fail()}
 target,sig,ok:=constructor(x,ctor,position,root.rhs,root.actual)
 if !ok||target==nil||sig==nil{return fail()}
 g,ok:=x.walkCallableStorage(root,target,sig,invocationProof,transfer)
 if !ok||g==nil{return fail()}
 f:=x.index.f
 receipt:=&typedIRRetainedLocalCallableReceipt{owner:f,target:target,slot:root.slot,formation:position,
  declaration:root.declaration,store:root.store,sites:[]typedIRParentRegionSite{{f,position.block,position.index}},
  method:ctor.Op==IRMethodRef,storage:g.storage,loads:g.loads,calls:g.calls,transfer:g.transfer}
 for _,pos:=range g.calls{receipt.sites=append(receipt.sites,typedIRParentRegionSite{f,pos.block,pos.index})}
 if g.transfer!=nil{
  if transfer==nil||receipt.method==transfer.literal||!receipt.method&&ctor.Op!=IRMakeClosure||
     g.transfer.helper==nil||g.transfer.graph==nil{return fail()}
  for _,pos:=range g.transfer.graph.calls{receipt.sites=append(receipt.sites,typedIRParentRegionSite{g.transfer.helper,pos.block,pos.index})}
 }
 return receipt,true
}

// A formal root has a separately checked real incoming ABI rather
// than a local initializing store. The remaining storage nodes use
// exactly the same source/physical graph walk. A local origin may
// have one checked direct transfer, but a formal root cannot forward
// farther in this first bounded scope.
func(x *typedIRRetainedMethodFrame) walkCallableStorage(root *typedIRRetainedSlotInitialization,target *IRFunction,sig *types.Signature,invocationProof typedIRRetainedInvocationProof,transfer *typedIRRetainedFormalTransferIndex)(*typedIRRetainedCallableStorageGraph,bool){
 fail:=func()(*typedIRRetainedCallableStorageGraph,bool){return nil,false}
 if x==nil||x.index==nil||root==nil||target==nil||sig==nil||root.slot==0||root.object==nil||root.actual==nil||root.formal&&transfer!=nil{return fail()}
 index:=x.index;b,p,f:=index.bindings,index.p,index.f;source:=index.base.source
 result:=&typedIRRetainedCallableStorageGraph{}
 type pendingSlot struct{init *typedIRRetainedSlotInitialization;from IRSymbolID}
 pending:=[]pendingSlot{{root,0}}
 discovered:=map[IRSymbolID]bool{root.slot:true}
 type terminalCall struct{source *ast.CallExpr;call IRInstr;load,invoke typedIRStaticCallablePosition}
 var terminals []terminalCall
 for k:=0;k<len(pending);k++{
  current:=pending[k];node:=current.init;slot:=node.slot;object:=node.object;sy:=p.Symbols[slot]
  row:=typedIRRetainedCallableStorage{slot:slot,from:current.from,sample:node.sample,declaration:node.declaration,store:node.store,formal:node.formal}
  seenSource:=map[*ast.Ident]bool{}
  stores:=0
  for _,id:=range x.roots[slot]{
   if id==0||int(id)>=len(f.Places)||x.projected[id]||len(x.placeUses[id])!=1{return fail()}
   pl:=f.Places[id]
   if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Type!=sy.Type||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail()}
   at:=x.placeUses[id][0]
   op,ok:=x.instruction(at)
   if !ok||len(op.Places)!=1||op.Places[0]!=id||!typedIRRetainedPlainLocalEffect(op)||op.Symbol!=0{return fail()}
   if op.Op==IRStore{
    if node.formal||id!=node.root||at!=node.store{return fail()};stores++;continue
   }
   if op.Op!=IRLoad||op.Type!=sy.Type||len(op.Inputs)!=0||len(op.Results)!=1{return fail()}
   if node.formal{if !x.graph().reachable(at.block){return fail()}}else if !x.dominates(node.store,at){return fail()}
   v:=op.Results[0]
   if v==0||index.definitions[v]!=1||index.positions[v]!=at||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig){return fail()}
   row.loads=append(row.loads,at)
   use:=index.base.uses[v]
   if use.forbidden{
    // A copy is not a call/effect edge. Its one actual input use
    // must be a whole, non-reentered, distinct local initialization
    // from this very checked identifier, not a converted value.
    if use.calls!=0||x.nonInput[v]||len(x.inputUses[v])!=1||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Decl.Name==nil||
       f.Receiver==0&&f.Decl.Name.Name=="init"||f.Package==0||int(f.Package)>=len(p.Packages){return fail()}
    // Explicit init declarations have InitOwner=false; independently
    // keep the actual selected package startup roster outside new
    // copy authority. This does not change singleton init receipts.
    for _,startup:=range p.Packages[f.Package].InitFuncs{if p.Function(startup)==f{return fail()}}
    next,yes:=x.initializeSlot(op,at)
    if yes{
     if next==nil||discovered[next.slot]||!types.Identical(next.actual,root.actual)||!x.dominates(at,next.store){return fail()}
     ident,yes:=next.rhs.(*ast.Ident)
     if !yes||seenSource[ident]||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=op.Span||pl.Span!=op.Span{return fail()}
     seenSource[ident]=true;discovered[next.slot]=true
     pending=append(pending,pendingSlot{next,slot})
     continue
    }
    // A direct private helper operand is a different real effect edge,
    // never a local copy store or a terminal invocation of the sampled
    // callable. Only the explicitly scoped transaction may prove it.
    if transfer==nil||result.transfer!=nil||root.formal{return fail()}
    edge,ident,yes:=transfer.prove(x,object,target,sig,op,at)
    if !yes||edge==nil||ident==nil||seenSource[ident]||source.Info.Uses[ident]!=object||
       p.SpanNode(ident)!=op.Span||pl.Span!=op.Span{return fail()}
    seenSource[ident]=true;result.transfer=edge
    continue
   }
   // Preserve the complete old direct-call proof for every terminal
   // use. The literal family supplies its own ordered arguments;
   // method copies additionally require that same materialized
   // checked argument/effect corridor below.
   call:=use.consumer;invocation:=typedIRStaticCallablePosition{use.block,use.index}
   if use.calls!=1||call.Op!=IRCall||call.Callee!=v||len(call.SelectCases)!=0||call.SelectDefault||
      !x.dominates(at,invocation)||!index.instructionAt(invocation,call)||
      len(call.Inputs)!=sig.Params().Len()||(len(call.Results)!=0&&len(call.Results)!=sig.Results().Len())||call.Ellipsis{return fail()}
   callSig,err:=typedIRWorkerLocalIndirectWithLookups(b,f,call,index.base.sourceLookup,index.producer)
   if err!=nil||callSig==nil||!types.Identical(callSig,sig){return fail()}
   for _,arg:=range call.Inputs{if index.definitions[arg]!=1||!x.dominates(index.positions[arg],invocation){return fail()}}
   for _,res:=range call.Results{if index.definitions[res]!=1||index.positions[res]!=invocation{return fail()}}
   ce,callSource,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||callSource!=source{return fail()}
   callExpr:=ce.(*ast.CallExpr)
   ident,ok:=ast.Unparen(callExpr.Fun).(*ast.Ident)
   if !ok||seenSource[ident]||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=op.Span||pl.Span!=op.Span{return fail()}
   if invocationProof!=nil&&!invocationProof(x,target,sig,callExpr,call,at,invocation){return fail()}
   seenSource[ident]=true
   result.loads=append(result.loads,at);result.calls=append(result.calls,invocation)
   terminals=append(terminals,terminalCall{callExpr,call,at,invocation})
  }
  uses:=x.census.checkedUses(source,object)
  if node.formal&&stores!=0||!node.formal&&stores!=1||len(row.loads)==0||len(uses)!=len(seenSource){return fail()}
  for _,id:=range uses{if !seenSource[id]{return fail()}}
  result.storage=append(result.storage,row)
 }
 if len(result.calls)==0&&result.transfer==nil||len(result.storage)!=len(discovered){return fail()}
 if len(result.storage)>1||root.formal||result.transfer!=nil{
  // The new copy route only materializes complete nonempty checked
  // results. The existing singleton bound-method receipt retains
  // its already qualified discarded/void and cross-block behavior.
  if sig.Results().Len()==0{return fail()}
  for _,terminal:=range terminals{
   if len(terminal.call.Results)!=sig.Results().Len(){return fail()}
   if invocationProof==nil&&!typedIRRetainedMaterializedInvocation(x,target,sig,terminal.source,terminal.call,terminal.load,terminal.invoke){return fail()}
  }
 }
 return result,true
}
