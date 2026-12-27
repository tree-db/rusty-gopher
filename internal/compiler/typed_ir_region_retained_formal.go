package compiler

import (
 "go/ast"
 "go/types"
 "slices"
)

// The new edge transfers an already sampled local callable value into
// one actual private direct helper's immutable formal. It is not a
// call to the sampled target. Keep the real helper frame, exact direct
// transfer position and separate source-proved formal/local graph;
// only actual terminal calls supply the original target effect edges.
type typedIRRetainedFormalTransfer struct{
 caller,helper *IRFunction
 load,call typedIRStaticCallablePosition
 reference typedIRStaticCallablePosition // actual helper source reference; same as real call for receiverless functions
 helperMethod bool
 formal IRSymbolID
 argument int
 graph *typedIRRetainedCallableStorageGraph
 group *typedIRRetainedFormalTransferGroup
 sourceUse *ast.Ident
 directLiteral bool // actual constructor operand, never a fake local load
 capturedLiteral bool // exact private direct captured constructor, never a retained slot
 repeatedCapturedTerminals map[typedIRStaticCallablePosition]bool // exact stable terminal CFG reentry, not caller/formation reentry
}
type typedIRRetainedFormalTransferIndex struct{
 bindings *typedIRInstanceBindings
 frame func(*IRFunction)*typedIRRetainedMethodFrame
 // Only an independently authenticated retained capture-free literal
 // transaction selects the literal family. The existing method path
 // keeps its own default source/target and incoming group semantics.
 literal bool
 references map[IRSymbolID]map[typedIRParentRegionSite]bool
 groups map[*IRFunction]*typedIRRetainedFormalTransferGroup
 argumentRows map[*IRFunction][]typedIRRetainedFormalArgumentOccurrence
 resultContexts map[*IRFunction]map[*ast.CallExpr]typedIRRetainedFormalResultConsumer
 attempted,valid bool
}

// The complete physical reference census is independent of the
// graph's traversal order and cached once in its immutable region
// transaction. Membership alone never grants a formal; all actual
// references must later be accounted for by the complete direct group.
func(x *typedIRRetainedFormalTransferIndex) actualReference(target *IRFunction,site typedIRParentRegionSite)bool{
 if x==nil||x.bindings==nil||x.bindings.Program==nil||target==nil{return false}
 p:=x.bindings.Program
 if !x.attempted{
  x.attempted=true
  rows:=map[IRSymbolID]map[typedIRParentRegionSite]bool{}
  for _,f:=range p.Functions{
   if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2{return false}
   for k,block:=range f.Blocks[1:]{
    if block.ID!=IRBlockID(k+1){return false}
    for j,i:=range block.Instrs{
     if i.Symbol==0{continue}
     if int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].ID!=i.Symbol{return false}
     if p.Symbols[i.Symbol].Kind==IRSymbolFunc{
      site:=typedIRParentRegionSite{f,block.ID,j}
      if rows[i.Symbol]==nil{rows[i.Symbol]=map[typedIRParentRegionSite]bool{}}
      if rows[i.Symbol][site]{return false}
      rows[i.Symbol][site]=true
     }
    }
   }
  }
  x.references=rows;x.valid=true
 }
 if !x.valid||p.Function(target.Symbol)!=target{return false}
 return x.references[target.Symbol][site]
}

// For an unchanged direct source callable with a real ABI parameter,
// this is an independently owned formal, not a newly declared local.
// Actual parameter identity, original lexical source and whole
// frame census must agree before the storage graph may read it.
func(x *typedIRRetainedFormalTransferIndex) formalRoot(frame *typedIRRetainedMethodFrame,sig *types.Signature,argument int)(*typedIRRetainedSlotInitialization,bool){
 return x.formalRootWithReceiver(frame,sig,argument,false)
}

// The independently authenticated concrete method helper has a real
// distinct receiver ABI symbol, outside the visible Params roster.
func(x *typedIRRetainedFormalTransferIndex) formalRootWithReceiver(frame *typedIRRetainedMethodFrame,sig *types.Signature,argument int,method bool)(*typedIRRetainedSlotInitialization,bool){
 if x==nil||frame==nil||frame.index==nil||frame.census==nil||sig==nil{return nil,false}
 ix:=frame.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b!=x.bindings||f==nil||argument<0||argument>=len(f.Params)||(f.Receiver!=0)!=method||f.InitOwner||f.Closure!=0||f.Decl==nil||
    f.Decl.Type==nil||f.Decl.Type.Params==nil||len(f.Captures)+len(f.CapturedCells)!=0{return nil,false}
 if method{
  if f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||f.Receiver==f.Params[argument]||
     f.Decl.Recv==nil||len(f.Decl.Recv.List)!=1||len(f.Decl.Recv.List[0].Names)!=1||
     ix.base.source==nil||ix.base.source.Info==nil{return nil,false}
  receiver:=p.Symbols[f.Receiver];def:=f.Decl.Recv.List[0].Names[0]
  object,ok:=receiver.Object.(*types.Var);row:=frame.census.rows[f.Receiver]
  if !ok||object==nil||ix.base.source.Info.Defs[def]!=object||b.locals[f.Instance][object]!=f.Receiver||
     receiver.ID!=f.Receiver||receiver.Kind!=IRSymbolVar||receiver.Global||receiver.External||
     !row.prohibited||row.locals!=0||row.owner!=nil||row.physical!=f||row.foreign||
     len(frame.symbolEffects[f.Receiver])!=0{return nil,false}
 }
 // The selected actual argument index belongs to the flattened
 // checked declaration, including grouped data names. Match its
 // original formal object rather than borrowing another same-type
 // ABI slot or assuming a particular source parameter position.
 var def *ast.Ident
 count:=0
 for _,field:=range f.Decl.Type.Params.List{
  if field==nil||field.Type==nil{return nil,false}
  if len(field.Names)==0{count++;continue}
  for _,name:=range field.Names{
   if name==nil{return nil,false}
   if count==argument{def=name}
   count++
  }
 }
 if count!=len(f.Params)||def==nil||def.Name=="_"{return nil,false}
 id:=f.Params[argument]
 if id==0||int(id)>=len(p.Symbols)||len(frame.symbolEffects[id])!=0{return nil,false}
 sy:=p.Symbols[id];row:=frame.census.rows[id]
 object,ok:=sy.Object.(*types.Var)
 source:=ix.base.source
 if !ok||object==nil||source==nil||source.Info==nil||source.Info.Defs[def]!=object||b.locals[f.Instance][object]!=id||
    sy.ID!=id||sy.Kind!=IRSymbolVar||sy.Global||sy.External||!row.prohibited||row.locals!=0||row.owner!=nil||row.physical!=f||row.foreign{
  return nil,false
 }
 actual,err:=b.Graph.ActualType(f.Instance,object.Type())
 if err!=nil||!types.Identical(actual,sig)||!typedIRMethodSiteIdentical(actual,typedIRMethodSiteType(p,sy.Type)){return nil,false}
 return &typedIRRetainedSlotInitialization{slot:id,object:object,actual:actual,formal:true},true
}

// One non-reentered direct helper site transfers the immutable
// callable as one actual operand/formal. Preserve the independently
// checked first-operand path; a later operand additionally requires
// complete original producer order and a physical source-occurrence
// census for the whole actual same-block invocation.
func(x *typedIRRetainedFormalTransferIndex) prove(caller *typedIRRetainedMethodFrame,object types.Object,target *IRFunction,sig *types.Signature,load IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedFormalTransfer,*ast.Ident,bool){
 return x.proveDirectOrigin(caller,object,nil,target,sig,load,position,nil)
}

// The original source constructor and its exact no-environment Graph
// target have been checked separately. The actual direct operand is
// not a sampled local load and never creates an artificial local slot.
func(x *typedIRRetainedFormalTransferIndex) proveLiteralOperand(caller *typedIRRetainedMethodFrame,literal *ast.FuncLit,target *IRFunction,sig *types.Signature,ctor IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedFormalTransfer,bool){
 if literal==nil{return nil,false}
 edge,_,ok:=x.proveDirectOrigin(caller,nil,literal,target,sig,ctor,position,nil)
 return edge,ok
}

// A captured direct literal has a separately checked private lexical
// cell receipt. The only new helper form is a concrete sampled method
// with its immutable first visible formal. No stored or escaping
// capture value acquires the existing independent no-environment mode.
func(x *typedIRRetainedFormalTransferIndex) proveCapturedLiteralOperand(caller *typedIRRetainedMethodFrame,literal *ast.FuncLit,target *IRFunction,sig *types.Signature,ctor IRInstr,position typedIRStaticCallablePosition,capture typedIRRegionImmediateCaptureReceipt)(*typedIRRetainedFormalTransfer,bool){
 if literal==nil||capture.owner==nil{return nil,false}
 edge,_,ok:=x.proveDirectOrigin(caller,nil,literal,target,sig,ctor,position,&capture)
 return edge,ok
}

func(x *typedIRRetainedFormalTransferIndex) proveDirectOrigin(caller *typedIRRetainedMethodFrame,object types.Object,literal *ast.FuncLit,target *IRFunction,sig *types.Signature,load IRInstr,position typedIRStaticCallablePosition,capture *typedIRRegionImmediateCaptureReceipt)(*typedIRRetainedFormalTransfer,*ast.Ident,bool){
 fail:=func()(*typedIRRetainedFormalTransfer,*ast.Ident,bool){return nil,nil,false}
 if x==nil||x.frame==nil||caller==nil||caller.index==nil||caller.census==nil||target==nil||sig==nil||
    sig.Results().Len()==0||len(load.Results)!=1{return fail()}
 if literal!=nil{
  if !x.literal||object!=nil||load.Op!=IRMakeClosure||len(load.Inputs)!=0||(capture!=nil)!=(len(load.Places)!=0)||
     load.Symbol!=target.Symbol||load.Closure==0||load.Closure!=target.Closure{return fail()}
 }else if capture!=nil||object==nil||load.Op!=IRLoad||len(load.Places)!=1{return fail()}
 ix:=caller.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b!=x.bindings||f==nil||p.Function(target.Symbol)!=target||f.Closure!=0||f.InitOwner||
    f.Decl==nil||f.Decl.Name==nil||f.Receiver==0&&f.Decl.Name.Name=="init"||f.Package==0||int(f.Package)>=len(p.Packages){return fail()}
 if x.literal{
  // The caller's actual independently checked literal construction
  // has already been proved. Private cells are separately authenticated. Rejoin the actual Graph
  // target rather than selecting any same-signature callable.
  if b.Graph==nil||target.Receiver!=0||target.Closure==0||target.Instance!=f.Instance||
     target.Package!=f.Package||target.InitOwner||len(target.CapturedCells)!=0||
     (capture!=nil)!=(len(target.Captures)!=0){return fail()}
  if capture!=nil{
   if literal==nil||capture.owner!=f||len(capture.set)!=len(target.Captures)||
      !slices.Equal(capture.slots,target.Captures)||len(load.Places)!=len(capture.slots){return fail()}
   for _,slot:=range capture.slots{if !capture.set[slot]{return fail()}}
  }
  closure:=b.Graph.Closure(target.Closure)
  if closure==nil||closure.Literal==nil||closure.Range!=nil||closure.Parent!=0||
     closure.Instance!=f.Instance||closure.Literal.Body!=target.Body||len(closure.Captures)!=len(target.Captures)||
     b.closures[closure.ID]!=target.Symbol||literal!=nil&&(closure.Literal!=literal||p.SpanNode(literal)!=load.Span){return fail()}
 }else if target.Receiver==0||target.Closure!=0{return fail()}
 for _,startup:=range p.Packages[f.Package].InitFuncs{if p.Function(startup)==f{return fail()}}
 v:=load.Results[0];uses:=caller.inputUses[v]
 if len(uses)!=1||caller.nonInput[v]||ix.base.uses[v].calls!=0||!ix.base.uses[v].forbidden||
    ix.definitions[v]!=1||ix.positions[v]!=position||!ix.instructionAt(position,load){return fail()}
 invocation:=uses[0];call,ok:=caller.instruction(invocation)
 if !ok||x.literal&&invocation.block!=position.block||!caller.once(position.block)||!caller.once(invocation.block)||!ix.dominates(position,invocation)||call.Op!=IRCall||call.Ellipsis||
    len(call.Inputs)==0||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig){return fail()}
 argument:=-1
 for k,input:=range call.Inputs{if input==v{if argument>=0{return fail()};argument=k}}
 // First literal scope is one independently checked actual direct
 // helper with the already sampled literal as its first operand.
 // Other positions/context families retain the separate old boundary.
 if argument<0||x.literal&&argument!=0{return fail()}
 // Receiver-method helper support is a separate exact direct literal
 // operand route, not permission for arbitrary indirect helpers.
 helperMethod:=call.Callee!=0
 if capture!=nil&&!helperMethod{return fail()}
 reference:=invocation
 var helper *IRFunction
 var actualMethod *typedIRStaticCallableEdge
 if helperMethod{
  if !x.literal||literal==nil||argument!=0{return fail()}
  var err error
  actualMethod,err=typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,ix)
  if err!=nil||actualMethod==nil||actualMethod.ref.Kind!=typedIRBoundMethod||actualMethod.ref.DynamicInterface||
     actualMethod.target==nil||actualMethod.sourceCall==nil||
     actualMethod.callBlock!=invocation.block||actualMethod.callIndex!=invocation.index{return fail()}
  helper=actualMethod.target
  reference=typedIRStaticCallablePosition{actualMethod.constructorBlock,actualMethod.constructorIndex}
  constructor,ok:=caller.instruction(reference)
  // Exact sampled receiver precedes the first visible literal.
  // This initial scope admits no intervening unowned source stage.
  if !ok||constructor.Op!=IRMethodRef||constructor.Symbol!=helper.Symbol||
     len(constructor.Results)!=1||constructor.Results[0]!=call.Callee||len(constructor.Inputs)!=1||
     reference.block!=position.block||reference.index+1!=position.index||!caller.once(reference.block)||
     !ix.dominates(reference,position)||len(constructor.FieldPath)!=0||
     helper.Receiver==0||int(helper.Receiver)>=len(p.Symbols)||
     !typedIRRegionImmediateMethodData(typedIRMethodSiteType(p,p.Symbols[helper.Receiver].Type)){return fail()}
  // The shared checked static method receipt above now owns the
  // exact receiver source value/Place and complete physical sample
  // evaluation window. The literal transfer keeps its separate
  // actual callback formation, argument and helper formal proof.
 }else{
  var ok bool;helper,ok=typedIRRegionDirectTarget(b,f,call)
  if !ok{return fail()}
 }
 if helper==nil||helper==f||helper==target||(helper.Receiver!=0)!=helperMethod||helper.Closure!=0||helper.InitOwner||helper.Package!=f.Package||
    helper.Decl==nil||helper.Decl.Name==nil||helper.Decl.Name.Name=="init"||len(helper.Captures)+len(helper.CapturedCells)!=0{return fail()}
 helperSig:=directFamilySignature(p,helper.Signature)
 if helperSig==nil||helperSig.Recv()!=nil||helperSig.Variadic()||helperSig.Params().Len()==0||helperSig.Results().Len()==0||
    len(helper.Params)!=helperSig.Params().Len()||len(helper.Results)!=helperSig.Results().Len()||
    len(call.Inputs)!=helperSig.Params().Len()||len(call.Results)!=helperSig.Results().Len()||
    !types.Identical(helperSig.Params().At(argument).Type(),sig)||
    helperMethod&&!types.Identical(actualMethod.ref.Signature,helperSig){return fail()}
 for k:=0;k<helperSig.Params().Len();k++{if k!=argument&&!typedIRRegionImmediateMethodData(helperSig.Params().At(k).Type()){return fail()}}
 for k:=0;k<helperSig.Results().Len();k++{if !typedIRRegionImmediateMethodData(helperSig.Results().At(k).Type()){return fail()}}
 for _,res:=range call.Results{if ix.definitions[res]!=1||ix.positions[res]!=invocation{return fail()}}
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source||source==nil||source.Info==nil{return fail()}
 actualCall:=expr.(*ast.CallExpr)
 if actualCall.Ellipsis.IsValid()||len(actualCall.Args)!=len(call.Inputs){return fail()}
 fun:=ast.Unparen(actualCall.Fun)
 switch e:=fun.(type){case *ast.IndexExpr:fun=ast.Unparen(e.X);case *ast.IndexListExpr:fun=ast.Unparen(e.X)}
 var helperID *ast.Ident
 var origin *types.Func
 if helperMethod{
  selector,ok:=fun.(*ast.SelectorExpr)
  if !ok||actualMethod.sourceCall!=actualCall{return fail()}
  selection:=source.Info.Selections[selector]
  if selection==nil||selection!=actualMethod.ref.Selection||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return fail()}
  selected,ok:=selection.Obj().(*types.Func)
  origin=actualMethod.ref.Origin
  inst:=b.Graph.Instance(helper.Instance)
  if !ok||selected==nil||origin==nil||origin.Origin()!=origin||selected.Origin()!=origin||
     inst==nil||inst.Origin!=origin||inst.Decl!=helper.Decl||inst.Signature==nil||inst.Signature.Recv()==nil||
     helper.Symbol==0||int(helper.Symbol)>=len(p.Symbols)||p.Symbols[helper.Symbol].Object!=origin||
     !typedIRMethodSiteIdentical(inst.Signature.Recv().Type(),actualMethod.ref.DeclaredReceiver)||
     !types.Identical(typedIRSignatureWithoutReceiver(inst.Signature),helperSig){return fail()}
  helperID=selector.Sel
 }else{
  var ok bool;helperID,ok=fun.(*ast.Ident)
  if !ok{return fail()}
  origin,ok=source.Info.Uses[helperID].(*types.Func)
  if !ok{return fail()}
 }
 if origin==nil||origin.Exported()||origin.Pkg()!=source.Type||
    !helperMethod&&origin.Parent()!=source.Type.Scope()||source.Info.Defs[helper.Decl.Name]!=origin||
    !typedIRRetainedFormalSourceUseMatches(source,helperID,origin,helperMethod){return fail()}
 site:=typedIRParentRegionSite{f,reference.block,reference.index}
 if !x.actualReference(helper,site){return fail()}
 var ident *ast.Ident
 if literal!=nil{
  if ast.Unparen(actualCall.Args[argument])!=literal{return fail()}
 }else{
  var ok bool;ident,ok=ast.Unparen(actualCall.Args[argument]).(*ast.Ident)
  if !ok||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=load.Span{return fail()}
 }
 // Preserve both independently checked same-block routes.
 // Only a separately complete actual expression CFG receipt can
 // authorize a genuine original cross-block data argument.
 proved:=false
 if position.block==invocation.block{
  if argument==0{
   proved=x.orderedFirstDirectArguments(ix,actualCall,call,helperSig,position,invocation)
  }else{
   proved=x.orderedDirectArguments(ix,actualCall,call,helperSig,argument,position,invocation)
  }
 }
 if !proved&&(x.literal||!x.orderedCrossBlockDirectArguments(caller,actualCall,call,helperSig,argument,position,invocation)){return fail()}
 edge,ok:=x.registerDirectGroup(caller,helper,target,sig,source,origin,helperID,argument,position,invocation,reference,helperMethod)
 if !ok||edge==nil{return fail()}
 edge.directLiteral=literal!=nil
 if capture!=nil{
  if !edge.directLiteral||!edge.helperMethod||edge.group==nil||edge.group.frame==nil||edge.graph==nil{return fail()}
  repeated,ok:=typedIRCapturedFormalTerminalReentry(edge)
  if !ok{return fail()}
  edge.repeatedCapturedTerminals=repeated
  edge.capturedLiteral=true
 }
 return edge,ident,true
}


// Reentered terminal calls are a distinct private captured-formal
// scope. The original caller formation still executes once, the
// existing independently authenticated immutable formal/copy
// graph has no other terminal target or escape, and every local
// slot initialization remains outside reentry and dominates its
// own loads. This retains the same captured cell objects across
// repeated invocations, never a repeated constructor or slot store.
// The final ordinary region independently fences inter-frame
// recursive reentry using the actual synchronous invocation SCC.
func typedIRCapturedFormalTerminalReentry(edge *typedIRRetainedFormalTransfer)(map[typedIRStaticCallablePosition]bool,bool){
 fail:=func()(map[typedIRStaticCallablePosition]bool,bool){return nil,false}
 if edge==nil||!edge.directLiteral||!edge.helperMethod||edge.group==nil||edge.group.frame==nil||
    edge.graph==nil||edge.graph.transfer!=nil||edge.graph!=edge.group.graph||edge.helper!=edge.group.helper||
    edge.group.frame.index==nil||edge.group.frame.index.f!=edge.helper||edge.helper==nil||
    edge.formal==0||edge.formal!=edge.group.formal||len(edge.graph.calls)==0||
    len(edge.graph.calls)!=len(edge.graph.loads){return fail()}
 frame:=edge.group.frame
 g:=frame.graph()
 if g==nil{return fail()}
 repeated:=map[typedIRStaticCallablePosition]bool{}
 for k,at:=range edge.graph.calls{
  loadAt:=edge.graph.loads[k]
  if !g.reachable(at.block)||!g.reachable(loadAt.block)||!frame.dominates(loadAt,at){return fail()}
  if frame.once(at.block){continue}
  if !g.cyclic[at.block]||repeated[at]{return fail()}
  repeated[at]=true
 }
 // Exactly preserve the prior nonreentered-terminal receipt.
 if len(repeated)==0{return nil,true}
 if !g.once(edge.helper.Entry)||len(edge.graph.storage)==0{return fail()}
 slots:=map[IRSymbolID]bool{}
 terminalLoads:=map[typedIRStaticCallablePosition]bool{}
 for _,row:=range edge.graph.storage{
  if row.slot==0||slots[row.slot]||len(row.loads)==0{return fail()}
  if row.formal{
   if row.slot!=edge.formal||row.from!=0||row.declaration.block!=0||row.store.block!=0||
      row.sample.block!=0||len(frame.symbolEffects[row.slot])!=0{return fail()}
  }else{
   if row.from==0||!slots[row.from]||!frame.census.owns(edge.helper,row.slot)||
      !g.once(row.declaration.block)||!g.once(row.store.block)||!frame.dominates(row.declaration,row.store)||
      row.sample.block!=row.store.block||!frame.dominates(row.sample,row.store){return fail()}
   effects:=frame.symbolEffects[row.slot]
   if len(effects)!=1||effects[0]!=row.declaration{return fail()}
   decl,ok:=frame.instruction(row.declaration);store,yes:=frame.instruction(row.store)
   sample,have:=frame.instruction(row.sample)
   if !ok||!yes||!have||decl.Op!=IRDeclare||decl.Symbol!=row.slot||store.Op!=IRStore||
      len(store.Places)!=1||len(store.Inputs)!=1||sample.Op!=IRLoad||len(sample.Results)!=1||len(sample.Places)!=1||
      store.Inputs[0]!=sample.Results[0]||frame.nonInput[sample.Results[0]]||
      len(frame.inputUses[sample.Results[0]])!=1||frame.inputUses[sample.Results[0]][0]!=row.store{return fail()}
   id,from:=store.Places[0],sample.Places[0]
   if id==0||from==0||int(id)>=len(edge.helper.Places)||int(from)>=len(edge.helper.Places){return fail()}
   pl,src:=edge.helper.Places[id],edge.helper.Places[from]
   if pl.Kind!=IRPlaceSymbol||pl.Symbol!=row.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
      src.Kind!=IRPlaceSymbol||src.Symbol!=row.from||src.Parent!=0||src.Base!=0||src.Index!=0||len(src.Field)!=0{return fail()}
  }
  slots[row.slot]=true
  for _,at:=range row.loads{
   if !g.reachable(at.block)||!row.formal&&!frame.dominates(row.store,at)||terminalLoads[at]{return fail()}
   load,ok:=frame.instruction(at)
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1{return fail()}
   id:=load.Places[0];if id==0||int(id)>=len(edge.helper.Places){return fail()}
   pl:=edge.helper.Places[id]
   if pl.Kind!=IRPlaceSymbol||pl.Symbol!=row.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail()}
   terminalLoads[at]=true
  }
 }
 if !slots[edge.formal]{return fail()}
 for k,at:=range edge.graph.calls{
  if !repeated[at]{continue}
  loadAt:=edge.graph.loads[k]
  load,ok:=frame.instruction(loadAt);call,yes:=frame.instruction(at)
  if !terminalLoads[loadAt]||!ok||!yes||load.Op!=IRLoad||len(load.Results)!=1||
     call.Op!=IRCall||call.Callee!=load.Results[0]||len(call.Results)==0||
     loadAt.block!=at.block||!frame.dominates(loadAt,at){return fail()}
 }
 return repeated,true
}
