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

func(x *typedIRRetainedFormalTransferIndex) registerDirectGroup(caller *typedIRRetainedMethodFrame,helper,target *IRFunction,sig *types.Signature,source *Package,origin *types.Func,sourceUse *ast.Ident,argument int,load,invocation,reference typedIRStaticCallablePosition,helperMethod bool)(*typedIRRetainedFormalTransfer,bool){
 if x==nil||x.frame==nil||x.bindings==nil||caller==nil||caller.index==nil||caller.census==nil||
    caller.index.bindings!=x.bindings||helper==nil||target==nil||sig==nil||source==nil||source.Info==nil||
    origin==nil||sourceUse==nil||source.Info.Uses[sourceUse]!=origin||argument<0||argument>=len(helper.Params){return nil,false}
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
 for helper,group:=range x.groups{
  if !x.attempted||!x.valid||helper==nil||group==nil||group.helper!=helper||p.Function(helper.Symbol)!=helper||
     group.target==nil||p.Function(group.target.Symbol)!=group.target||
     group.frame==nil||group.frame.census==nil||group.source==nil||group.source.Info==nil||group.origin==nil||
     group.graph==nil||group.graph.transfer!=nil||len(group.graph.storage)==0||len(group.graph.calls)==0||
     len(group.incoming)==0||x.literal&&len(group.incoming)!=1||len(group.lexical)!=len(group.incoming){return false}
  refs:=x.references[helper.Symbol]
  if len(refs)!=len(group.incoming){return false}
  lexical:=group.frame.census.checkedUses(group.source,group.origin)
  if len(lexical)!=len(group.lexical){return false}
  seen:=map[*ast.Ident]bool{}
  for _,id:=range lexical{if id==nil||seen[id]||!group.lexical[id]{return false};seen[id]=true}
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

// A multi-incoming group's actual caller frames and its helper may
// not be recursive. The parent region has already reconstructed all
// actual direct, checked method/literal and dynamic target edges.
// Inspect that finite graph once (iterative SCCs), not a search from
// every callsite. Singleton receipts keep their existing scope.
func typedIRRetainedMultiFormalNonrecursive(p *IRProgram,out map[*IRFunction][]*IRFunction,closures *typedIRRegionImmediateClosureEffects)bool{
 if p==nil||closures==nil{return false}
 needed:=map[*IRFunction]bool{}
 for _,receipt:=range closures.retainedMethodCopies{
  if receipt==nil{return false}
  if edge:=receipt.transfer;edge!=nil{
   if edge.group==nil{return false}
   if len(edge.group.incoming)>1{needed[edge.caller]=true;needed[edge.helper]=true}
  }
 }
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
