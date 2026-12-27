package compiler

import (
 "go/ast"
 "go/types"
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
 return x.proveDirectOrigin(caller,object,nil,target,sig,load,position)
}

// The original source constructor and its exact no-environment Graph
// target have been checked separately. The actual direct operand is
// not a sampled local load and never creates an artificial local slot.
func(x *typedIRRetainedFormalTransferIndex) proveLiteralOperand(caller *typedIRRetainedMethodFrame,literal *ast.FuncLit,target *IRFunction,sig *types.Signature,ctor IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedFormalTransfer,bool){
 if literal==nil{return nil,false}
 edge,_,ok:=x.proveDirectOrigin(caller,nil,literal,target,sig,ctor,position)
 return edge,ok
}

func(x *typedIRRetainedFormalTransferIndex) proveDirectOrigin(caller *typedIRRetainedMethodFrame,object types.Object,literal *ast.FuncLit,target *IRFunction,sig *types.Signature,load IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedFormalTransfer,*ast.Ident,bool){
 fail:=func()(*typedIRRetainedFormalTransfer,*ast.Ident,bool){return nil,nil,false}
 if x==nil||x.frame==nil||caller==nil||caller.index==nil||caller.census==nil||target==nil||sig==nil||
    sig.Results().Len()==0||len(load.Results)!=1{return fail()}
 if literal!=nil{
  if !x.literal||object!=nil||load.Op!=IRMakeClosure||len(load.Inputs)+len(load.Places)!=0||
     load.Symbol!=target.Symbol||load.Closure==0||load.Closure!=target.Closure{return fail()}
 }else if object==nil||load.Op!=IRLoad||len(load.Places)!=1{return fail()}
 ix:=caller.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b!=x.bindings||f==nil||p.Function(target.Symbol)!=target||f.Closure!=0||f.InitOwner||
    f.Decl==nil||f.Decl.Name==nil||f.Receiver==0&&f.Decl.Name.Name=="init"||f.Package==0||int(f.Package)>=len(p.Packages){return fail()}
 if x.literal{
  // The caller's actual independently checked no-environment literal
  // construction has already been proved. Rejoin the actual Graph
  // target rather than selecting any same-signature callable.
  if b.Graph==nil||target.Receiver!=0||target.Closure==0||target.Instance!=f.Instance||
     target.Package!=f.Package||target.InitOwner||len(target.Captures)+len(target.CapturedCells)!=0{return fail()}
  closure:=b.Graph.Closure(target.Closure)
  if closure==nil||closure.Literal==nil||closure.Range!=nil||closure.Parent!=0||
     closure.Instance!=f.Instance||closure.Literal.Body!=target.Body||len(closure.Captures)!=0||
     b.closures[closure.ID]!=target.Symbol||literal!=nil&&(closure.Literal!=literal||p.SpanNode(literal)!=load.Span){return fail()}
 }else if target.Receiver==0||target.Closure!=0{return fail()}
 for _,startup:=range p.Packages[f.Package].InitFuncs{if p.Function(startup)==f{return fail()}}
 v:=load.Results[0];uses:=caller.inputUses[v]
 if len(uses)!=1||caller.nonInput[v]||ix.base.uses[v].calls!=0||!ix.base.uses[v].forbidden||
    ix.definitions[v]!=1||ix.positions[v]!=position||!ix.instructionAt(position,load){return fail()}
 invocation:=uses[0];call,ok:=caller.instruction(invocation)
 if !ok||invocation.block!=position.block||!caller.once(invocation.block)||!ix.dominates(position,invocation)||call.Op!=IRCall||call.Ellipsis||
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
  // The shared static formation receipt binds the actual method
  // selection and ABI, but its original receiver source span alone
  // cannot distinguish a physically substituted same-type root.
  // Reuse the complete checked source value/place producer proof
  // for this new helper route before consuming either callable.
  if !typedIRRetainedBoundSampledReceiver(ix,actualMethod.ref,constructor,reference){return fail()}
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
 if helperMethod{
  selector,ok:=fun.(*ast.SelectorExpr)
  if !ok||actualMethod.sourceCall!=actualCall{return fail()}
  selection:=source.Info.Selections[selector]
  if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
     selection.Obj()!=actualMethod.ref.Origin{return fail()}
  helperID=selector.Sel
 }else{
  var ok bool;helperID,ok=fun.(*ast.Ident)
  if !ok{return fail()}
 }
 origin,ok:=source.Info.Uses[helperID].(*types.Func)
 if !ok||origin==nil||origin.Exported()||origin.Pkg()!=source.Type||
    !helperMethod&&origin.Parent()!=source.Type.Scope()||source.Info.Defs[helper.Decl.Name]!=origin{return fail()}
 site:=typedIRParentRegionSite{f,reference.block,reference.index}
 if !x.actualReference(helper,site){return fail()}
 var ident *ast.Ident
 if literal!=nil{
  if ast.Unparen(actualCall.Args[argument])!=literal{return fail()}
 }else{
  var ok bool;ident,ok=ast.Unparen(actualCall.Args[argument]).(*ast.Ident)
  if !ok||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=load.Span{return fail()}
 }
 // The first-operand receipt retains its original lower bound and
 // exact later windows. The new later-operand route must independently
 // discover and prove the complete actual source argument corridor.
 if argument==0{
  // All later data expressions and their physical evaluation rows
  // belong to this exact direct call, not merely the same signature.
  previous:=position
  var converted []IRValueID
  proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:source,
   activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
  for k:=1;k<len(actualCall.Args);k++{
   proof.after=previous;proof.operandBlock=position.block
   original,ok:=proof.assignedValue(actualCall.Args[k],p.SpanNode(actualCall),call.Inputs[k],helperSig.Params().At(k).Type(),invocation,0,true)
   if !ok||!ix.dominates(previous,ix.positions[original])||
      !typedIRExplicitSameBlockArgumentEvents(ix,actualCall.Args[k],original,previous,invocation){return fail()}
   if original!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
   previous=ix.positions[original]
  }
  // Only the independently checked direct helper above can reach
  // this common physical tail. The indirect receipt remains distinct.
  if !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invocation,converted,call){return fail()}
 }else if !x.orderedDirectArguments(ix,actualCall,call,helperSig,argument,position,invocation){return fail()}
 edge,ok:=x.registerDirectGroup(caller,helper,target,sig,source,origin,helperID,argument,position,invocation,reference,helperMethod)
 if !ok||edge==nil{return fail()}
 edge.directLiteral=literal!=nil
 return edge,ident,true
}

// A bound method's actual lowerer samples an addressable checked
// receiver with selectedReceiver: make the Place from the original
// receiver expression, then load it at the full selector source node.
// Ordinary non-addressable value evaluation instead retains the
// receiver expression's own span. Authenticate the distinction and
// reuse the complete checked physical place/value proof, never span
// identity alone. The caller has independently established the
// actual concrete method selection, target and formation.
func typedIRRetainedBoundSampledReceiver(ix *typedIRStaticCallableIndex,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 if ix==nil||ix.base==nil||ix.bindings==nil||ix.p==nil||ix.f==nil||ix.base.source==nil||
    ix.base.source.Info==nil||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
    ref.ReceiverBase==nil||ref.ReceiverType==nil||ref.DeclaredReceiver==nil||len(ref.ReceiverPath)!=0||
    !types.Identical(ref.ReceiverType,ref.DeclaredReceiver)||ctor.Op!=IRMethodRef||len(ctor.Inputs)!=1||
    len(ctor.FieldPath)!=0||ctor.Span.File==0||!ix.instructionAt(formation,ctor){return false}
 expr:=ref.ReceiverBase;want:=ref.DeclaredReceiver
 proof:=&typedIRExplicitReceiverStorage{b:ix.bindings,p:ix.p,f:ix.f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:formation.block}
 if !typedIRMethodSiteIdentical(proof.actual(expr),want){return false}
 value:=ctor.Inputs[0]
 if !ix.base.source.Info.Types[ast.Unparen(expr)].Addressable(){
  return proof.value(expr,value,want,formation,0,true)
 }
 sample,ok:=ix.producer(value);at:=ix.positions[value]
 if !ok||ix.definitions[value]!=1||sample.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(sample)||
    sample.Symbol!=0||len(sample.Inputs)!=0||len(sample.Places)!=1||len(sample.Results)!=1||sample.Results[0]!=value||
    sample.Span!=ctor.Span||at.block!=formation.block||!ix.dominates(at,formation)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(ix.p,ix.f,value),want)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(ix.p,sample.Type),want){return false}
 return proof.place(expr,sample.Places[0],want,at,0)
}
