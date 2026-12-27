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
 if x==nil||x.index==nil||!typedIRCheckedMethodInstructionShape(ctor)||len(ctor.SelectCases)!=0||ctor.SelectDefault{return nil,nil,false}
 receipt,ok:=x.proveLocalCallable(ctor,position,typedIRRetainedBoundMethodConstructor,nil)
 if !ok||receipt==nil{return nil,nil,false}
 return receipt.target,receipt.sites,true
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
 loads,calls []typedIRStaticCallablePosition
 sites []typedIRParentRegionSite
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

// All original checked local declaration, complete place/use census,
// actual load/sole invocation signature and CFG dominance conditions.
func(x *typedIRRetainedMethodFrame) proveLocalCallable(ctor IRInstr,position typedIRStaticCallablePosition,constructor typedIRRetainedConstructorProof,invocationProof typedIRRetainedInvocationProof)(*typedIRRetainedLocalCallableReceipt,bool){
 fail:=func()(*typedIRRetainedLocalCallableReceipt,bool){return nil,false}
 if x==nil||x.index==nil||constructor==nil||len(ctor.Results)!=1||ctor.Results[0]==0||len(ctor.SelectCases)!=0||ctor.SelectDefault{return fail()}
 index:=x.index;b,p,f:=index.bindings,index.p,index.f
 result:=ctor.Results[0]
 if !index.instructionAt(position,ctor)||index.positions[result]!=position||index.definitions[result]!=1||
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
 if !ok||rhs==nil||source.Info.Defs[def]!=object||p.SpanNode(decl)!=store.Span||p.SpanNode(rhs)!=ctor.Span||
    root.Span!=p.SpanNode(def){return fail()}
 target,sig,ok:=constructor(x,ctor,position,rhs,actual)
 if !ok||target==nil||sig==nil{return fail()}
 effects:=x.symbolEffects[slot]
 if len(effects)!=1{return fail()}
 declare,ok:=x.instruction(effects[0])
 if !ok||declare.Op!=IRDeclare||!typedIRRetainedPlainLocalEffect(declare)||declare.Symbol!=slot||declare.Type!=sy.Type||
    declare.Span!=store.Span||len(declare.Inputs)+len(declare.Results)+len(declare.Places)!=0||
    effects[0].block!=storePos.block||!x.dominates(effects[0],storePos){return fail()}
 seenSource:=map[*ast.Ident]bool{}
 sites:=[]typedIRParentRegionSite{{f,position.block,position.index}}
 var loads,invocations []typedIRStaticCallablePosition
 stores:=0
 for _,id:=range x.roots[slot]{
  if id==0||int(id)>=len(f.Places)||x.projected[id]||len(x.placeUses[id])!=1{return fail()}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Type!=sy.Type||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail()}
  at:=x.placeUses[id][0]
  op,ok:=x.instruction(at)
  if !ok||len(op.Places)!=1||op.Places[0]!=id||!typedIRRetainedPlainLocalEffect(op)||op.Symbol!=0{return fail()}
  if op.Op==IRStore{
   if id!=rootID||at!=storePos{return fail()};stores++;continue
  }
  if op.Op!=IRLoad||op.Type!=sy.Type||len(op.Inputs)!=0||len(op.Results)!=1||!x.dominates(storePos,at){return fail()}
  v:=op.Results[0]
  if index.definitions[v]!=1||index.positions[v]!=at||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig){return fail()}
  use:=index.base.uses[v]
  call:=use.consumer;invocation:=typedIRStaticCallablePosition{use.block,use.index}
  if use.forbidden||use.calls!=1||call.Op!=IRCall||call.Callee!=v||len(call.SelectCases)!=0||call.SelectDefault||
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
  loads=append(loads,at);invocations=append(invocations,invocation)
  sites=append(sites,typedIRParentRegionSite{f,invocation.block,invocation.index})
 }
 uses:=x.census.checkedUses(source,object)
 if stores!=1||len(sites)<2||len(uses)!=len(seenSource){return fail()}
 for _,id:=range uses{if !seenSource[id]{return fail()}}
 return &typedIRRetainedLocalCallableReceipt{owner:f,target:target,slot:slot,formation:position,declaration:effects[0],store:storePos,
  loads:loads,calls:invocations,sites:sites},true
}
