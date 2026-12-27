package compiler

import (
 "go/ast"
 "go/types"
)

// A private helper may receive several independently sampled callable
// values at genuinely distinct checked direct incoming sites. In this
// first finite group every sample must still select the same exact
// concrete bound method body and same actual formal. Never merge the
// samples into one callable value; only the helper's checked immutable
// formal/local graph and actual terminal target receipt are common.
type typedIRRetainedFormalTransferGroup struct{
 helper,target *IRFunction
 signature *types.Signature
 formal IRSymbolID
 argument int
 helperMethod bool
 frame *typedIRRetainedMethodFrame
 source *Package
 origin *types.Func
 graph *typedIRRetainedCallableStorageGraph
 incoming map[typedIRParentRegionSite]*typedIRRetainedFormalTransfer
 lexical map[*ast.Ident]bool
}

// Receiver forms have already independently established the actual
// concrete checked method target. Only their original lexical
// method identity is normalized; receiverless source uses retain
// the existing exact raw object contract.
func typedIRRetainedFormalSourceUseMatches(source *Package,id *ast.Ident,origin *types.Func,method bool)bool{
 if source==nil||source.Info==nil||id==nil||origin==nil{return false}
 raw,ok:=source.Info.Uses[id].(*types.Func)
 if !ok||raw==nil{return false}
 if !method{return raw==origin}
 sig,ok:=origin.Type().(*types.Signature)
 return ok&&sig.Recv()!=nil&&origin.Origin()==origin&&raw.Origin()==origin
}

func(x *typedIRRetainedFormalTransferIndex) registerDirectGroup(caller *typedIRRetainedMethodFrame,helper,target *IRFunction,sig *types.Signature,source *Package,origin *types.Func,sourceUse *ast.Ident,argument int,load,invocation,reference typedIRStaticCallablePosition,helperMethod bool)(*typedIRRetainedFormalTransfer,bool){
 if x==nil||x.frame==nil||x.bindings==nil||caller==nil||caller.index==nil||caller.census==nil||
    caller.index.bindings!=x.bindings||helper==nil||target==nil||sig==nil||source==nil||source.Info==nil||
    origin==nil||sourceUse==nil||!typedIRRetainedFormalSourceUseMatches(source,sourceUse,origin,helperMethod)||argument<0||argument>=len(helper.Params){return nil,false}
 owner:=caller.index.f
 site:=typedIRParentRegionSite{owner,reference.block,reference.index}
 if owner==nil||!x.actualReference(helper,site){return nil,false}
 frame:=x.frame(helper)
 if frame==nil||frame.index==nil||frame.index.f!=helper||frame.census!=caller.census{return nil,false}
 if x.groups==nil{x.groups=map[*IRFunction]*typedIRRetainedFormalTransferGroup{}}
 group:=x.groups[helper]
 if group==nil{
  formal,ok:=x.formalRootWithReceiver(frame,sig,argument,helperMethod)
  if !ok||formal==nil{return nil,false}
  graph,ok:=frame.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
  if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)==0||len(graph.calls)==0{return nil,false}
  group=&typedIRRetainedFormalTransferGroup{helper:helper,target:target,signature:sig,formal:formal.slot,argument:argument,helperMethod:helperMethod,
   frame:frame,source:source,origin:origin,graph:graph,incoming:map[typedIRParentRegionSite]*typedIRRetainedFormalTransfer{},lexical:map[*ast.Ident]bool{}}
  x.groups[helper]=group
 // The initial no-environment literal family retains one actual
 // incoming sample. Only the already checked method family admits a
 // multi-incoming homogeneous target group.
 }else if x.literal||group.helperMethod!=helperMethod||group.helper!=helper||group.target!=target||group.frame!=frame||group.source!=source||group.origin!=origin||
    group.argument!=argument||group.formal!=helper.Params[argument]||!types.Identical(group.signature,sig)||group.graph==nil{
  return nil,false
 }
 // Different actual specialized frames cannot silently multiply one
 // original lexical use in this first bounded group. Each source
 // identifier is the actual independently selected private helper use.
 if group.incoming[site]!=nil||group.lexical[sourceUse]{return nil,false}
 edge:=&typedIRRetainedFormalTransfer{caller:owner,helper:helper,load:load,call:invocation,reference:reference,helperMethod:helperMethod,
  formal:group.formal,argument:argument,graph:group.graph,group:group,sourceUse:sourceUse}
 group.incoming[site]=edge;group.lexical[sourceUse]=true
 return edge,true
}

// Do not publish any shared helper target effects until all original
// constructor roots have been checked and the actual physical and
// lexical incoming rosters are complete. Another reference, call
// operand, repeated source use or unknown original sample cannot
// borrow a helper effect merely because its signature matches.
func(x *typedIRRetainedFormalTransferIndex) completeDirectGroups()bool{
 if x==nil||x.bindings==nil||x.bindings.Program==nil{return false}
 p:=x.bindings.Program
 methodOrigins:=map[*types.Func]*IRFunction{}
 for helper,group:=range x.groups{
  if !x.attempted||!x.valid||helper==nil||group==nil||group.helper!=helper||p.Function(helper.Symbol)!=helper||
     group.target==nil||p.Function(group.target.Symbol)!=group.target||
     group.frame==nil||group.frame.census==nil||group.source==nil||group.source.Info==nil||group.origin==nil||
     group.graph==nil||group.graph.transfer!=nil||len(group.graph.storage)==0||len(group.graph.calls)==0||
     len(group.incoming)==0||x.literal&&len(group.incoming)!=1||len(group.lexical)!=len(group.incoming){return false}
  refs:=x.references[helper.Symbol]
  if len(refs)!=len(group.incoming){return false}
  lexical:=group.frame.census.checkedUses(group.source,group.origin)
  if group.helperMethod{
   // Initial method-helper scope is one actual concrete instance per
   // original method declaration, never a signature-only grant across
   // separate instantiations or duplicated specialized source AST.
   if previous:=methodOrigins[group.origin];previous!=nil&&previous!=helper{return false}
   methodOrigins[group.origin]=helper
   lexical=group.frame.census.checkedMethodOriginUses(group.source,group.origin)
  }
  if len(lexical)!=len(group.lexical){return false}
  seen:=map[*ast.Ident]bool{}
  for _,id:=range lexical{if id==nil||seen[id]||!group.lexical[id]||!typedIRRetainedFormalSourceUseMatches(group.source,id,group.origin,group.helperMethod){return false};seen[id]=true}
  for site:=range refs{
   edge:=group.incoming[site]
   if edge==nil||edge.group!=group||edge.graph!=group.graph||edge.helper!=helper||edge.caller!=site.f||
      edge.formal!=group.formal||edge.argument!=group.argument||edge.sourceUse==nil||!group.lexical[edge.sourceUse]||
      edge.reference!=(typedIRStaticCallablePosition{site.b,site.j})||edge.helperMethod!=group.helperMethod||
      site.f==nil||site.b==0||int(site.b)>=len(site.f.Blocks)||site.f.Blocks[site.b].ID!=site.b||
      site.j<0||site.j>=len(site.f.Blocks[site.b].Instrs){return false}
   i:=site.f.Blocks[site.b].Instrs[site.j]
   if edge.helperMethod{
    if i.Op!=IRMethodRef||i.Symbol!=helper.Symbol||len(i.Results)!=1||
       edge.call.block!=site.b||edge.call.index<0||edge.call.index>=len(site.f.Blocks[site.b].Instrs){return false}
    call:=site.f.Blocks[edge.call.block].Instrs[edge.call.index]
    if call.Op!=IRCall||call.Callee!=i.Results[0]||call.Symbol!=0{return false}
   }else if edge.call!=edge.reference||i.Op!=IRCall||i.Callee!=0||i.Symbol!=helper.Symbol{return false}
  }
 }
 return true
}

// Derive the real synchronous invocation adjacency from the
// already complete, independently checked parent effect-site roster.
// A box or callable formation owns its concrete target for the
// ordinary cut, but does not itself invoke that body. Retain every
// ownership edge in the caller's original calls/out/DSU transaction;
// the multi-incoming and repeated-captured recursion fences use actual invocation sites.
// The prior separate worker launch/ownership cut remains unchanged.
func typedIRRetainedMultiFormalInvocationsNonrecursive(p *IRProgram,calls map[typedIRParentRegionSite][]*IRFunction,closures *typedIRRegionImmediateClosureEffects)bool{
 if p==nil||closures==nil{return false}
 needed,ok:=typedIRRetainedInvocationNonrecursiveNeeded(closures)
 if !ok{return false}
 if len(needed)==0{return true}
 if len(calls)==0{return false}
 invocation:=map[*IRFunction][]*IRFunction{}
 for site,targets:=range calls{
  f:=site.f
  if f==nil||p.Function(f.Symbol)!=f||site.b==0||int(site.b)>=len(f.Blocks)||
     f.Blocks[site.b].ID!=site.b||site.j<0||site.j>=len(f.Blocks[site.b].Instrs)||len(targets)==0{return false}
  op:=f.Blocks[site.b].Instrs[site.j]
  seen:=map[*IRFunction]bool{}
  for _,target:=range targets{
   if target==nil||p.Function(target.Symbol)!=target||seen[target]{return false}
   seen[target]=true
  }
  switch op.Op{
  case IRCall:
   if len(targets)!=1||op.Callee==0&&(op.Symbol==0||p.Function(op.Symbol)!=targets[0]){return false}
   // A direct target or original checked indirect terminal
   // invocation was established by the parent effect scan.
  case IRCallInterface:
   if op.Symbol==0||op.Callee!=0||op.Receiver!=IRReceiverInterface{return false}
   // The parent dynamic receipt owns the exact finite concrete
   // invocation target set, not every demanded adapter.
  case IRBox:
   // Demand-bearing concrete adapter registration is not a call.
   continue
  case IRMethodRef,IRMakeClosure:
   if len(targets)!=1{return false}
   // Evaluation of constructor operands was already lowered as
   // its own physical checked operations, not target invocation.
   continue
  default:return false
  }
  invocation[f]=append(invocation[f],targets...)
 }
 return typedIRRetainedInvocationNonrecursive(p,invocation,needed)
}

// Only a genuine multi-incoming retained method group or genuine
// repeated captured terminal extends the inter-frame recursion
// fence. For the repeated captured mode the original lexical owner,
// private helper, and literal target all remain nonrecursive.
func typedIRRetainedInvocationNonrecursiveNeeded(closures *typedIRRegionImmediateClosureEffects)(map[*IRFunction]bool,bool){
 if closures==nil{return nil,false}
 needed:=map[*IRFunction]bool{}
 for _,receipt:=range closures.retainedMethodCopies{
  if receipt==nil{return nil,false}
  if edge:=receipt.transfer;edge!=nil{
   if edge.group==nil{return nil,false}
   if len(edge.group.incoming)>1{needed[edge.caller]=true;needed[edge.helper]=true}
  }
 }
 for target,receipt:=range closures.directLiteralFormals{
  if receipt==nil||receipt.transfer==nil{return nil,false}
  edge:=receipt.transfer
  if len(edge.repeatedCapturedTerminals)==0{continue}
  if !receipt.captured||!edge.capturedLiteral||!edge.directLiteral||!edge.helperMethod||
     target==nil||receipt.target!=target||receipt.owner==nil||edge.caller!=receipt.owner||edge.helper==nil||
     edge.group==nil||edge.group.helper!=edge.helper||edge.group.target!=target||
     len(edge.group.incoming)!=1{return nil,false}
  needed[receipt.owner]=true;needed[edge.helper]=true;needed[target]=true
 }
 return needed,true
}

// Preserve the existing direct graph query API. Both selected
// families use the same actual synchronous invocation SCC solver.
func typedIRRetainedMultiFormalNonrecursive(p *IRProgram,out map[*IRFunction][]*IRFunction,closures *typedIRRegionImmediateClosureEffects)bool{
 needed,ok:=typedIRRetainedInvocationNonrecursiveNeeded(closures)
 return p!=nil&&ok&&typedIRRetainedInvocationNonrecursive(p,out,needed)
}

// The independently resolved finite invocation graph is examined
// once (iterative SCCs), never a search per terminal.
func typedIRRetainedInvocationNonrecursive(p *IRProgram,out map[*IRFunction][]*IRFunction,needed map[*IRFunction]bool)bool{
 if p==nil||needed==nil{return false}
 if len(needed)==0{return true}
 known:=map[*IRFunction]bool{}
 reverse:=map[*IRFunction][]*IRFunction{}
 self:=map[*IRFunction]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||known[f]{return false}
  known[f]=true
 }
 for f:=range needed{if !known[f]{return false}}
 for f,targets:=range out{
  if !known[f]{return false}
  for _,target:=range targets{
   if !known[target]{return false}
   reverse[target]=append(reverse[target],f)
   if target==f{self[f]=true}
  }
 }
 type walk struct{f *IRFunction;next int}
 seen:=map[*IRFunction]bool{}
 var order []*IRFunction
 for _,f:=range p.Functions{
  if seen[f]{continue}
  work:=[]walk{{f,0}};seen[f]=true
  for len(work)>0{
   at:=&work[len(work)-1]
   if at.next<len(out[at.f]){
    target:=out[at.f][at.next];at.next++
    if !seen[target]{seen[target]=true;work=append(work,walk{target,0})}
    continue
   }
   order=append(order,at.f);work=work[:len(work)-1]
  }
 }
 if len(order)!=len(known){return false}
 assigned:=map[*IRFunction]bool{}
 for j:=len(order)-1;j>=0;j--{
  f:=order[j]
  if assigned[f]{continue}
  todo:=[]*IRFunction{f};assigned[f]=true
  count:=0;selected,loop:=false,false
  for len(todo)>0{
   next:=todo[len(todo)-1];todo=todo[:len(todo)-1]
   count++;selected=selected||needed[next];loop=loop||self[next]
   for _,previous:=range reverse[next]{if !assigned[previous]{assigned[previous]=true;todo=append(todo,previous)}}
  }
  if selected&&(count>1||loop){return false}
 }
 return len(assigned)==len(known)
}
