package compiler

import "go/types"

// This first bound-method region admits only the actual direct receiver
// and argument/result data graph. Channel headers, runtime interfaces and
// callable data retain their independent ownership/effect proofs; none
// may be hidden in this new method boundary.
func typedIRRegionImmediateMethodData(t types.Type)bool{
 todo:=[]types.Type{t};seen:=map[types.Type]bool{}
 for len(todo)!=0{
  t=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if t==nil{return false}
  t=types.Unalias(t)
  if seen[t]{continue};seen[t]=true
  switch x:=t.Underlying().(type){
  case *types.Basic:
   if x.Kind()==types.Invalid||x.Kind()==types.UnsafePointer||x.Info()&types.IsUntyped!=0{return false}
  case *types.Pointer:todo=append(todo,x.Elem())
  case *types.Slice:todo=append(todo,x.Elem())
  case *types.Array:todo=append(todo,x.Elem())
  case *types.Map:todo=append(todo,x.Key(),x.Elem())
  case *types.Struct:for j:=0;j<x.NumFields();j++{todo=append(todo,x.Field(j).Type())}
  default:return false
  }
 }
 return true
}

// Rejoin actual checked method formations and their invocations. The
// existing immediate static edge remains unchanged; a separately
// proved private immutable local callable may retain that same sampled
// receiver. Both paths must independently establish every actual target
// and call. The ownership solver treats all certified sites as effect
// edges, granting neither if the receiver, data or target is shared.
func typedIRRegionImmediateMethods(b *typedIRInstanceBindings)(map[typedIRParentRegionSite]*IRFunction,map[*IRFunction]bool,bool){
 return typedIRRegionImmediateMethodsWithClosures(b,nil)
}
func typedIRRegionImmediateMethodsWithClosures(b *typedIRInstanceBindings,closures *typedIRRegionImmediateClosureEffects)(map[typedIRParentRegionSite]*IRFunction,map[*IRFunction]bool,bool){
 fail:=func()(map[typedIRParentRegionSite]*IRFunction,map[*IRFunction]bool,bool){return nil,nil,false}
 if b==nil||b.Program==nil||b.Graph==nil||closures!=nil&&closures.bindings!=b{return fail()}
 p:=b.Program;edges:=map[typedIRParentRegionSite]*IRFunction{};targets:=map[*IRFunction]bool{}
 // A separately completed direct-literal transfer can supply one
 // exact concrete method helper formation and its actual invocation.
 // Its literal formation and terminal callback effects remain in the
 // independent closure inventory; never map the method call to that
 // callback or infer a target from its signature.
 if closures!=nil{
  for _,receipt:=range closures.directLiteralFormals{
   if receipt==nil||receipt.transfer==nil{return fail()}
   edge:=receipt.transfer
   if !edge.helperMethod{continue}
   owner,helper:=receipt.owner,edge.helper
   if owner==nil||helper==nil||!edge.directLiteral||edge.caller!=owner||helper.Receiver==0||
      edge.group==nil||!edge.group.helperMethod||edge.group.helper!=helper||
      edge.group.incoming[typedIRParentRegionSite{owner,edge.reference.block,edge.reference.index}]!=edge||
      edge.reference.block==0||edge.reference.block!=edge.call.block||
      int(edge.reference.block)>=len(owner.Blocks)||owner.Blocks[edge.reference.block].ID!=edge.reference.block{return fail()}
   block:=owner.Blocks[edge.reference.block]
   if edge.reference.index<0||edge.reference.index>=len(block.Instrs)||edge.call.index<0||edge.call.index>=len(block.Instrs){return fail()}
   ctor,call:=block.Instrs[edge.reference.index],block.Instrs[edge.call.index]
   a,z:=typedIRParentRegionSite{owner,edge.reference.block,edge.reference.index},typedIRParentRegionSite{owner,edge.call.block,edge.call.index}
   if ctor.Op!=IRMethodRef||ctor.Symbol!=helper.Symbol||len(ctor.Results)!=1||len(ctor.Inputs)!=1||
      call.Op!=IRCall||call.Callee!=ctor.Results[0]||call.Symbol!=0||a==z||
      edges[a]!=nil||edges[z]!=nil||closures.edges[a]!=nil||closures.edges[z]!=nil{return fail()}
   edges[a]=helper;edges[z]=helper;targets[helper]=true
  }
 }
 var methodCopies map[typedIRParentRegionSite]*typedIRRetainedLocalCallableReceipt
 if closures!=nil{methodCopies=map[typedIRParentRegionSite]*typedIRRetainedLocalCallableReceipt{}}
 var files *typedIRRecursiveMethodFileIndex
 if closures!=nil&&closures.files!=nil{files=closures.files}else{files=newTypedIRRecursiveMethodFileIndex(p)}
 var retainedCensus *typedIRRetainedMethodCensus
 indices:=map[*IRFunction]*typedIRStaticCallableIndex{}
 attempted:=map[*IRFunction]bool{}
 frames:=map[*IRFunction]*typedIRRetainedMethodFrame{}
 getIndex:=func(f *IRFunction)*typedIRStaticCallableIndex{
  if !attempted[f]{
   attempted[f]=true
   var index *typedIRStaticCallableIndex
   if closures!=nil{index=closures.indices[f]}
   if index==nil{index=newTypedIRStaticCallableIndex(b,f,files)}
   indices[f]=index
  }
  return indices[f]
 }
 getFrame:=func(f *IRFunction)*typedIRRetainedMethodFrame{
  if old:=frames[f];old!=nil{return old}
  index:=getIndex(f);if index==nil{return nil}
  if retainedCensus==nil{retainedCensus=newTypedIRRetainedMethodCensus(p)}
  frame:=newTypedIRRetainedMethodFrame(index,retainedCensus)
  if frame!=nil{frames[f]=frame}
  return frame
 }
 transfer:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:getFrame}
 // Discover every actual stored original before resolving any
 // indirect call. A helper's separately owned formal terminals may
 // live in a function listed before its original caller.
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail()}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRMethodRef||len(i.Results)!=1{continue}
   index:=getIndex(f)
   if index==nil||!index.base.uses[i.Results[0]].forbidden{continue}
   frame:=getFrame(f);if frame==nil{return fail()}
   formation:=typedIRStaticCallablePosition{block.ID,j}
   receipt,ok:=frame.proveMethodWithTransfer(i,formation,transfer)
   if !ok||receipt==nil||receipt.target==nil||len(receipt.sites)<2||receipt.formation!=formation{return fail()}
   target:=receipt.target
   ownSites:=receipt.sites
   if edge:=receipt.transfer;edge!=nil{
    // A genuinely distinct source sample owns its own formation and
    // terminal caller effects, not another invocation of the helper
    // formal. Rejoin its group receipt, but publish the actual common
    // terminal effect sites only once after complete incoming custody.
    group:=edge.group
    count:=len(receipt.calls)+1
    if group==nil||group.graph==nil||group.graph!=edge.graph||group.target!=target||group.helper!=edge.helper||
       len(receipt.sites)!=count+len(group.graph.calls){return fail()}
    for k,pos:=range group.graph.calls{
     if receipt.sites[count+k]!=(typedIRParentRegionSite{group.helper,pos.block,pos.index}){return fail()}
    }
    ownSites=receipt.sites[:count]
   }
   for _,site:=range ownSites{if site.f!=f||edges[site]!=nil{return fail()};edges[site]=target}
   targets[target]=true
   if closures!=nil&&(len(receipt.storage)>1||receipt.transfer!=nil){
    site:=typedIRParentRegionSite{f,formation.block,formation.index}
    if methodCopies[site]!=nil{return fail()}
    methodCopies[site]=receipt
   }
  }}
 }
 if !transfer.completeDirectGroups(){return fail()}
 for _,group:=range transfer.groups{
  if group==nil||group.graph==nil||group.target==nil||!targets[group.target]{return fail()}
  for _,pos:=range group.graph.calls{
   site:=typedIRParentRegionSite{group.helper,pos.block,pos.index}
   if edges[site]!=nil{return fail()}
   edges[site]=group.target
  }
 }
 for _,f:=range p.Functions{
  var index *typedIRStaticCallableIndex
  retained:=frames[f]
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRCall||i.Callee==0{continue}
   site:=typedIRParentRegionSite{f,block.ID,j}
   // This method census never infers a closure from its signature.
   // Only the already complete, independently checked actual closure
   // invocation roster can supply this separate callable origin.
   if closures!=nil&&closures.invocations[site]!=nil{continue}
   if edges[site]!=nil{continue} // complete retained-call receipt above
   index=getIndex(f)
   // Explicit method expressions have no sampled hidden receiver:
   // their checked first normal operand supplies the actual receiver.
   // Keep their distinct immediate receipt separate from bound calls.
   if index!=nil{
    ctor,ok:=index.producer(i.Callee)
    if ok&&ctor.Op==IRMethodRef&&ctor.Receiver==IRReceiverExplicit{
     if index.positions[i.Callee].block!=block.ID{
      if retainedCensus==nil{retainedCensus=newTypedIRRetainedMethodCensus(p)}
      if index.explicitOriginFlow(retainedCensus,retained)==nil{return fail()}
     }
     edge,ok:=typedIRRegionImmediateExplicitMethod(b,f,i,index)
     if !ok||edge==nil||edge.target==nil||edge.invocation!=(typedIRStaticCallablePosition{block.ID,j}){return fail()}
     formation:=typedIRParentRegionSite{f,edge.constructor.block,edge.constructor.index}
     invocation:=typedIRParentRegionSite{f,block.ID,j}
     if edges[formation]!=nil||edges[invocation]!=nil{return fail()}
     edges[formation]=edge.target;edges[invocation]=edge.target;targets[edge.target]=true
     continue
    }
   }
   edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,i,index)
   if err!=nil||edge==nil||edge.bindings!=b||edge.caller!=f||edge.target==nil||
      edge.constructorBlock!=block.ID||edge.callBlock!=block.ID||edge.callIndex!=j||
      edge.constructorIndex<0||edge.constructorIndex>=j||len(i.SelectCases)!=0{return fail()}
   ctor:=block.Instrs[edge.constructorIndex]
   if ctor.Op!=IRMethodRef||len(ctor.SelectCases)!=0||len(ctor.Inputs)!=1||len(ctor.Results)!=1||ctor.Results[0]!=i.Callee{return fail()}
   var target *IRFunction
   var sig,actual *types.Signature
   if index!=nil{target,sig,err=typedIRWorkerLocalMethodWithLookups(b,f,ctor,index.base.sourceLookup,index.base.resultLookup)
   }else{target,sig,err=typedIRWorkerLocalMethod(b,f,ctor)}
   if err!=nil||target!=edge.target||sig==nil||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||
      target.Package!=f.Package||target.Closure!=0||len(target.Captures)+len(target.CapturedCells)!=0{return fail()}
   if index!=nil{actual,err=typedIRWorkerLocalIndirectWithLookups(b,f,i,index.base.sourceLookup,index.producer)
   }else{actual,err=typedIRWorkerLocalIndirect(b,f,i)}
   if err!=nil||actual==nil||!types.Identical(actual,sig){return fail()}
   if !typedIRRegionImmediateMethodData(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)){return fail()}
   for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
    for k:=0;k<tuple.Len();k++{if !typedIRRegionImmediateMethodData(tuple.At(k).Type()){return fail()}}
   }
   // The static edge already censuses the complete ordinary SSA use
   // and place graph. Include the dedicated select-row references as
   // well: a call constructor is not an admissible transport header.
   if index==nil{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{for _,row:=range op.SelectCases{
    if row.Channel==i.Callee||row.Send==i.Callee{return fail()}
   }}}}
   // The reusable index's forbidden-use census includes select rows,
   // so its checked static edge already proved this same boundary.
   formation:=typedIRParentRegionSite{f,block.ID,edge.constructorIndex}
   invocation:=typedIRParentRegionSite{f,block.ID,j}
   if edges[formation]!=nil||edges[invocation]!=nil{return fail()}
   edges[formation]=target;edges[invocation]=target;targets[target]=true
  }}
 }
 // Every physical method-value formation must have one complete
 // independently checked immediate or immutable-local receipt above.
 // An arbitrary/dead/escaped callable still has no effect summary.
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRMethodRef&&edges[typedIRParentRegionSite{f,block.ID,j}]==nil{return fail()}
 }}}
 if closures!=nil{closures.retainedMethodCopies=methodCopies}
 return edges,targets,true
}

// A record-layout conflict retries the region ownership fixed point.
// Only its blocked type set changes; the immutable checked method
// source/IR and target ownership evidence may be reused in this one
// region-planning transaction. A separate caller receives fresh evidence.
type typedIRRegionMethodEvidence struct{
 b *typedIRInstanceBindings
 edges map[typedIRParentRegionSite]*IRFunction
 targets map[*IRFunction]bool
 ok bool
 closureBound bool
 closures *typedIRRegionImmediateClosureEffects
 startupBound bool
 startupB *typedIRInstanceBindings
 startup *typedIRRegionStartupReceipt
 startupOK bool
 dynamicBound bool
 dynamicQ *typedIRInterfacePlanner
 dynamic *typedIRRegionDynamicEffects
 dynamicOK bool
}
func(e *typedIRRegionMethodEvidence) resolve(b *typedIRInstanceBindings)(map[typedIRParentRegionSite]*IRFunction,map[*IRFunction]bool,bool){
 if e==nil{return typedIRRegionImmediateMethods(b)}
 if e.b!=nil{
  if e.b!=b||e.closureBound{return nil,nil,false}
  return e.edges,e.targets,e.ok
 }
 e.b=b;e.edges,e.targets,e.ok=typedIRRegionImmediateMethods(b)
 return e.edges,e.targets,e.ok
}

// The parent-region candidate uses the separate checked immediate
// closure inventory together with the unchanged method-only recipe.
// Do not mix this cached transaction with a method-only caller.
func(e *typedIRRegionMethodEvidence) resolveWithClosures(b *typedIRInstanceBindings)(map[typedIRParentRegionSite]*IRFunction,map[*IRFunction]bool,*typedIRRegionImmediateClosureEffects,bool){
 if e==nil{e=&typedIRRegionMethodEvidence{}}
 if b==nil||b.Program==nil||b.Graph==nil{return nil,nil,nil,false}
 if e.b!=nil{
  if e.b!=b||!e.closureBound{return nil,nil,nil,false}
  return e.edges,e.targets,e.closures,e.ok
 }
 e.b=b;e.closureBound=true
 var good bool;e.closures,good=prepareTypedIRRegionImmediateClosures(b)
 if !good{return nil,nil,nil,false}
 e.edges,e.targets,e.ok=typedIRRegionImmediateMethodsWithClosures(b,e.closures)
 return e.edges,e.targets,e.closures,e.ok
}

// Record demotion changes only the candidate's blocked-record closure.
// This evidence belongs to one immutable exact planner transaction.
// Cache failure as well as success; every retry still recomputes the
// actual ownership/effect/ABI cut against the new blocked types.
func(e *typedIRRegionMethodEvidence) resolveDynamic(b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRRegionDynamicEffects,bool){
 if e==nil{return prepareTypedIRRegionDynamicEffects(b,q)}
 if b==nil||q==nil||e.b!=b||b.Program==nil||q.program!=b.Program||q.familyBindings!=b||q.inventoryPending{return nil,false}
 if e.dynamicBound{
  if e.dynamicQ!=q{return nil,false}
  return e.dynamic,e.dynamicOK
 }
 e.dynamicBound=true;e.dynamicQ=q
 e.dynamic,e.dynamicOK=prepareTypedIRRegionDynamicEffects(b,q)
 return e.dynamic,e.dynamicOK
}
