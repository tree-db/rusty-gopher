package compiler

import (
 "go/ast"
 "go/token"
)

// Only actual checked function literal callsites with a complete data
// ABI belong to this receipt. Immediate forms may have no environment
// or separately proved private lexical cells; the separate immutable
// local retained form is capture-free and materializes its results.
// Escaping, spawned and opaque callable origins keep their independent
// boundaries. This source/IR evidence is cached
// for one immutable region-planning transaction, not itself a grant
// of either ordinary or shared representation.
type typedIRRegionImmediateClosureEffects struct{
 bindings *typedIRInstanceBindings
 edges map[typedIRParentRegionSite]*IRFunction
 invocations map[typedIRParentRegionSite]*IRFunction
 targets map[*IRFunction]bool
 captures map[*IRFunction]typedIRRegionImmediateCaptureReceipt
 captureOwners map[IRSymbolID]*IRFunction
 captureLocals map[*IRFunction]map[IRSymbolID]bool
 retained map[*IRFunction]*typedIRRetainedLocalCallableReceipt
 directLiteralFormals map[*IRFunction]*typedIRDirectLiteralFormalReceipt
 // Method copies may share an actual method body but never a sampled
 // receiver. Keep these graph receipts keyed by original formation.
 retainedMethodCopies map[typedIRParentRegionSite]*typedIRRetainedLocalCallableReceipt
 files *typedIRRecursiveMethodFileIndex
 indices map[*IRFunction]*typedIRStaticCallableIndex
}

// A directly transferred literal is an SSA constructor
// operand, not an immutable local slot. Its separate source receipt
// rejoins the same complete private helper formal storage graph.
type typedIRDirectLiteralFormalReceipt struct{
 owner,target *IRFunction
 formation typedIRStaticCallablePosition
 transfer *typedIRRetainedFormalTransfer
 sites []typedIRParentRegionSite
 captured bool // only exact direct receiver-helper private lexical cell mode
}

func prepareTypedIRRegionImmediateClosures(b *typedIRInstanceBindings)(*typedIRRegionImmediateClosureEffects,bool){
 if b==nil||b.Program==nil||b.Graph==nil{return nil,false}
 p:=b.Program
 result:=&typedIRRegionImmediateClosureEffects{bindings:b,edges:map[typedIRParentRegionSite]*IRFunction{},
  invocations:map[typedIRParentRegionSite]*IRFunction{},targets:map[*IRFunction]bool{},indices:map[*IRFunction]*typedIRStaticCallableIndex{},
  captures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},captureOwners:map[IRSymbolID]*IRFunction{},captureLocals:map[*IRFunction]map[IRSymbolID]bool{},
  retained:map[*IRFunction]*typedIRRetainedLocalCallableReceipt{},
  directLiteralFormals:map[*IRFunction]*typedIRDirectLiteralFormalReceipt{},
  retainedMethodCopies:map[typedIRParentRegionSite]*typedIRRetainedLocalCallableReceipt{}}
 var retainedCensus *typedIRRetainedMethodCensus
 retainedFrames:=map[*IRFunction]*typedIRRetainedMethodFrame{}
 getFrame:=func(f *IRFunction)*typedIRRetainedMethodFrame{
  if old:=retainedFrames[f];old!=nil{return old}
  if result.files==nil{result.files=newTypedIRRecursiveMethodFileIndex(p)}
  ix:=result.indices[f]
  if ix==nil{
   ix=newTypedIRStaticCallableIndex(b,f,result.files)
   if ix==nil{return nil};result.indices[f]=ix
  }
  if retainedCensus==nil{retainedCensus=newTypedIRRetainedMethodCensus(p)}
  frame:=newTypedIRRetainedMethodFrame(ix,retainedCensus)
  if frame!=nil{retainedFrames[f]=frame}
  return frame
 }
 transfer:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:getFrame,literal:true}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
  for _,block:=range f.Blocks[1:]{for j,ctor:=range block.Instrs{
   if ctor.Op!=IRMakeClosure{continue}
   if f.Closure!=0||f.InitOwner||f.Decl==nil||f.Body==nil||ctor.Closure==0||ctor.Instance!=f.Instance||
      ctor.Callee!=0||ctor.Receiver!=IRReceiverNone||ctor.DeclaringReceiver!=0||len(ctor.FieldPath)!=0||
      len(ctor.Inputs)!=0||len(ctor.Results)!=1||ctor.Results[0]==0||
      ctor.Spread||ctor.Ellipsis||ctor.BoundMask!=0||len(ctor.CompositeKeys)!=0||ctor.Token!=token.ILLEGAL||
      ctor.Index!=0||ctor.Constant!=nil||len(ctor.SelectCases)!=0||ctor.SelectDefault{return nil,false}
   if result.files==nil{result.files=newTypedIRRecursiveMethodFileIndex(p)}
   ix:=result.indices[f]
   if ix==nil{
    ix=newTypedIRStaticCallableIndex(b,f,result.files)
    if ix==nil{return nil,false}
    result.indices[f]=ix
   }
   value:=ctor.Results[0];formation:=typedIRStaticCallablePosition{block.ID,j}
   if ix.positions[value]!=formation||!ix.instructionAt(formation,ctor){return nil,false}
   use:=ix.base.uses[value]
   if use.forbidden{
    retainedFrame:=getFrame(f)
    if retainedFrame==nil{return nil,false}
    // A direct call's actual first literal operand has a distinct
    // formation receipt. Never try to counterfeit an initializing
    // short-local store or fall back after an unproved direct origin.
    if positions:=retainedFrame.inputUses[value];len(positions)==1&&!retainedFrame.nonInput[value]{
     actualCall,exists:=retainedFrame.instruction(positions[0])
     if !exists{return nil,false}
     if actualCall.Op==IRCall{
      expr,source,_,ok:=ix.base.sourceLookup(ctor.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.FuncLit);return yes})
      if !ok||source!=ix.base.source{return nil,false}
      literal:=expr.(*ast.FuncLit)
      actual,err:=b.Graph.ActualType(f.Instance,source.Info.Types[literal].Type)
      if err!=nil||actual==nil{return nil,false}
      captured:=len(ctor.Places)!=0
      // Private captured operands have exactly the independently
      // proved concrete receiver method helper route. No stored
      // captured literal or receiverless helper inherits this mode.
      if captured&&actualCall.Callee==0{return nil,false}
      target,sig,ok:=typedIRRetainedLiteralConstructor(retainedFrame,ctor,formation,literal,actual,captured)
      if !ok||target==nil||sig==nil||result.targets[target]{return nil,false}
      var edge *typedIRRetainedFormalTransfer
      if captured{
       closure:=b.Graph.Closure(ctor.Closure)
       if closure==nil||!result.addCaptureReceipt(f,target,closure,ctor)||!result.capturesTarget(target){return nil,false}
       edge,ok=transfer.proveCapturedLiteralOperand(retainedFrame,literal,target,sig,ctor,formation,result.captures[target])
      }else{
       edge,ok=transfer.proveLiteralOperand(retainedFrame,literal,target,sig,ctor,formation)
      }
      if !ok||edge==nil||!edge.directLiteral||edge.capturedLiteral!=captured||edge.load!=formation||edge.call!=positions[0]||
         edge.group==nil||edge.graph==nil||len(edge.graph.calls)==0{return nil,false}
      site:=typedIRParentRegionSite{f,formation.block,formation.index}
      if result.edges[site]!=nil||result.invocations[site]!=nil{return nil,false}
      receipt:=&typedIRDirectLiteralFormalReceipt{owner:f,target:target,formation:formation,transfer:edge,sites:[]typedIRParentRegionSite{site},captured:captured}
      for _,pos:=range edge.graph.calls{receipt.sites=append(receipt.sites,typedIRParentRegionSite{edge.helper,pos.block,pos.index})}
      result.directLiteralFormals[target]=receipt;result.targets[target]=true;result.edges[site]=target
      continue
     }
    }
    receipt,ok:=retainedFrame.proveLocalCallableWithTransfer(ctor,formation,typedIRRetainedCapturefreeLiteralConstructor,typedIRRetainedCapturefreeLiteralInvocation,transfer)
    if !ok||receipt==nil||receipt.method||receipt.owner!=f||receipt.target==nil||result.targets[receipt.target]||
       receipt.formation!=formation{return nil,false}
    target:=receipt.target
    count:=len(receipt.calls)+1
    ownSites:=receipt.sites
    if edge:=receipt.transfer;edge!=nil{
     // Retain the real direct helper edge as a direct call. Only its
     // independently authenticated terminal calls select this literal.
     group:=edge.group
     if group==nil||group.graph==nil||edge.graph!=group.graph||group.target!=target||group.helper!=edge.helper||
        len(group.graph.calls)==0||len(receipt.sites)!=count+len(group.graph.calls){return nil,false}
     for k,pos:=range group.graph.calls{
      if receipt.sites[count+k]!=(typedIRParentRegionSite{group.helper,pos.block,pos.index}){return nil,false}
     }
     ownSites=receipt.sites[:count]
    }else if len(receipt.calls)==0||len(receipt.sites)!=count{return nil,false}
    for k,site:=range ownSites{
     if site.f!=f||result.edges[site]!=nil||result.invocations[site]!=nil{return nil,false}
     result.edges[site]=target
     if k!=0{result.invocations[site]=target}
    }
    result.retained[target]=receipt;result.targets[target]=true
    continue
   }
   invocation:=typedIRStaticCallablePosition{use.block,use.index};call:=use.consumer
   if use.forbidden||use.calls!=1||invocation.block!=formation.block||!ix.dominates(formation,invocation)||
      !ix.instructionAt(invocation,call)||call.Op!=IRCall||call.Callee!=value||call.Ellipsis||
      len(call.SelectCases)!=0||call.SelectDefault{return nil,false}
   edge,err:=typedIRCheckedStaticCallableEdgeWithResultMode(b,f,call,ix,true)
   if err!=nil||edge==nil||edge.bindings!=b||edge.caller!=f||edge.sourceCall==nil||
      edge.constructorBlock!=formation.block||edge.constructorIndex!=formation.index||
      edge.callBlock!=invocation.block||edge.callIndex!=invocation.index||edge.ref.Kind!=typedIRClosureValue||
      edge.target==nil{return nil,false}
   target:=edge.target;closure:=b.Graph.Closure(ctor.Closure)
   if target==f||target.Package!=f.Package||target.Receiver!=0||target.Closure!=ctor.Closure||
      !typedIRStaticCallableFamilyBody(b,target)||len(target.CapturedCells)!=0||
      closure==nil||closure.Range!=nil||closure.Literal==nil||len(closure.Captures)!=len(target.Captures)||
      result.targets[target]||target.Symbol!=ctor.Symbol{return nil,false}
   // Private lexical cells retain the measured materialized-result
   // boundary. Genuine void (matching zero arity) is distinct from
   // discarded nonvoid, so the latter's existing check is insufficient.
   if len(target.Captures)!=0&&len(call.Results)==0{return nil,false}
   if !result.addCaptureReceipt(f,target,closure,ctor){return nil,false}
   sig:=edge.ref.Signature
   if sig==nil||sig.Recv()!=nil||sig.Variadic()||edge.sourceCall.Ellipsis.IsValid()||
      len(edge.sourceCall.Args)!=sig.Params().Len()||len(call.Inputs)!=sig.Params().Len(){
    return nil,false
   }
   if edge.discardedResults{
    if len(call.Results)!=0||sig.Results().Len()==0||!ix.base.frame[edge.sourceCall]||ix.base.discardedCalls[edge.sourceCall]!=1{return nil,false}
   }else if len(call.Results)!=sig.Results().Len(){return nil,false}
   for k:=0;k<sig.Params().Len();k++{if !typedIRRegionImmediateMethodData(sig.Params().At(k).Type()){return nil,false}}
   for k:=0;k<sig.Results().Len();k++{if !typedIRRegionImmediateMethodData(sig.Results().At(k).Type()){return nil,false}}
   // The certified constructor either has no environment or samples
   // only whole private lexical cells. All explicit actual arguments
   // are checked original data evaluations
   // after that constructor, using the existing bounded value-origin
   // and contextual-assignment proofs rather than signature authority.
   previous:=formation
   var converted []IRValueID
   proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:ix.base.source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
   for k,arg:=range edge.sourceCall.Args{
    proof.after=previous;proof.operandBlock=formation.block
    original,ok:=proof.assignedValue(arg,p.SpanNode(edge.sourceCall),call.Inputs[k],sig.Params().At(k).Type(),invocation,0,true)
    if !ok||!ix.dominates(previous,ix.positions[original])||
       !typedIRExplicitSameBlockArgumentEvents(ix,arg,original,previous,invocation){return nil,false}
    if original!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
    previous=ix.positions[original]
   }
   if !typedIRExplicitSameBlockArgumentTail(ix,previous,invocation,converted){return nil,false}
   a:=typedIRParentRegionSite{f,formation.block,formation.index}
   z:=typedIRParentRegionSite{f,invocation.block,invocation.index}
   if result.edges[a]!=nil||result.edges[z]!=nil||result.invocations[z]!=nil{return nil,false}
   result.edges[a]=target;result.edges[z]=target;result.invocations[z]=target;result.targets[target]=true
  }}
 }
 if !transfer.completeDirectGroups(){return nil,false}
 // Publish helper terminals only after the exact physical and lexical
 // incoming census is complete. Early samples cannot borrow a target.
 for _,group:=range transfer.groups{
  if group==nil||group.graph==nil||group.target==nil||len(group.incoming)!=1||
     !result.targets[group.target]{return nil,false}
  retained,direct:=result.retained[group.target],result.directLiteralFormals[group.target]
  if direct!=nil{
   if retained!=nil||direct.transfer==nil||!direct.transfer.directLiteral||direct.transfer.capturedLiteral!=direct.captured||direct.transfer.group!=group||
      direct.captured&&(!direct.transfer.helperMethod||!result.capturesTarget(group.target)){return nil,false}
  }else if retained==nil||retained.method||retained.transfer==nil||retained.transfer.directLiteral||retained.transfer.group!=group{return nil,false}
  for _,pos:=range group.graph.calls{
   site:=typedIRParentRegionSite{group.helper,pos.block,pos.index}
   if result.edges[site]!=nil||result.invocations[site]!=nil{return nil,false}
   result.edges[site]=group.target;result.invocations[site]=group.target
  }
 }
 if !result.completeCaptureCensus(){return nil,false}
 return result,true
}
