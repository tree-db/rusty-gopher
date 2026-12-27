package compiler

import ("reflect";"slices")

// The alternate startup no-worker walk has exactly one extra checked
// callable family. It records only reached materialized capture-free
// immediate literal formation/invocation rows, independently traversing
// their actual targets under the unchanged no-worker operation fence.
type typedIRStartupLiteralLookup func(*IRFunction,IRBlockID,int,IRInstr)*IRFunction

type typedIRRegionStartupLiteralSite struct{
 instruction IRInstr
 target *IRFunction
}
type typedIRRegionStartupReceipt struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 strict,complete bool
 sites map[typedIRParentRegionSite]typedIRRegionStartupLiteralSite
 walk *typedIRRegionStartupWalkCensus
}

func(r *typedIRRegionStartupReceipt) matches(p *IRProgram,b *typedIRInstanceBindings)bool{
 if r==nil||!r.complete||p==nil||b==nil||b.Program!=p||b.Graph==nil||r.program!=p||r.bindings!=b{return false}
 if r.strict{return len(r.sites)==0&&r.walk==nil}
 if len(r.sites)==0||r.walk==nil||len(r.walk.roots)==0||len(r.walk.frames)==0||len(r.walk.resolved)<len(r.sites){return false}
 for site,row:=range r.sites{if row.target==nil||r.walk.resolved[site]!=row.target{return false}}
 return true
}

// Snapshot the complete reached startup graph during the alternate
// walk, including ordered real roots, DFS frame identity/order, each
// actual row/terminator, resolved target at each real formation/call
// site, Value and Place. The old strict
// entry points do not allocate or record this census.
type typedIRRegionStartupWalkCensus struct{
 roots []IRSymbolID
 order []*IRFunction
 frames map[*IRFunction]*IRFunction
 resolved map[typedIRParentRegionSite]*IRFunction
}
func newTypedIRRegionStartupWalkCensus()*typedIRRegionStartupWalkCensus{
 return &typedIRRegionStartupWalkCensus{frames:map[*IRFunction]*IRFunction{},resolved:map[typedIRParentRegionSite]*IRFunction{}}
}
func typedIRRegionStartupCloneBlock(block IRBlock)IRBlock{
 out:=block
 out.Instrs=make([]IRInstr,len(block.Instrs))
 for j,i:=range block.Instrs{out.Instrs[j]=typedIRRegionCloneInstruction(i)}
 out.Term.Inputs=slices.Clone(block.Term.Inputs);out.Term.Targets=slices.Clone(block.Term.Targets)
 return out
}
func(c *typedIRRegionStartupWalkCensus) recordFrame(f *IRFunction)bool{
 if c==nil||f==nil||len(f.Blocks)<2||c.frames[f]!=nil{return false}
 copy:=*f
 copy.Captures=slices.Clone(f.Captures);copy.CapturedCells=slices.Clone(f.CapturedCells)
 copy.Params=slices.Clone(f.Params);copy.Results=slices.Clone(f.Results);copy.Locals=slices.Clone(f.Locals)
 copy.Values=slices.Clone(f.Values);copy.Places=slices.Clone(f.Places)
 for j:=range copy.Places{copy.Places[j].Field=slices.Clone(f.Places[j].Field)}
 copy.Blocks=make([]IRBlock,1,len(f.Blocks));copy.Blocks[0]=typedIRRegionStartupCloneBlock(f.Blocks[0])
 c.frames[f]=&copy;c.order=append(c.order,f);return true
}
func(c *typedIRRegionStartupWalkCensus) recordBlock(f *IRFunction,block IRBlock)bool{
 copy:=c.frames[f]
 if copy==nil||int(block.ID)!=len(copy.Blocks){return false}
 copy.Blocks=append(copy.Blocks,typedIRRegionStartupCloneBlock(block));return true
}
// A target may already have been reached through another edge. Record
// the actual resolved target at every physical site, not just its first
// visit; independent replay must compare exact target identity per site.
func(c *typedIRRegionStartupWalkCensus) recordTarget(f *IRFunction,block IRBlockID,j int,target *IRFunction)bool{
 if c==nil||f==nil||target==nil||c.resolved==nil{return false}
 copy:=c.frames[f]
 if copy==nil||block==0||int(block)>=len(copy.Blocks)||copy.Blocks[block].ID!=block||
    j<0||j>=len(copy.Blocks[block].Instrs){return false}
 switch copy.Blocks[block].Instrs[j].Op{case IRMakeClosure,IRCall:default:return false}
 site:=typedIRParentRegionSite{f,block,j}
 if _,exists:=c.resolved[site];exists{return false}
 c.resolved[site]=target
 return true
}
func(c *typedIRRegionStartupWalkCensus) equal(other *typedIRRegionStartupWalkCensus)bool{
 if c==nil||other==nil||!slices.Equal(c.roots,other.roots)||!slices.Equal(c.order,other.order)||
    len(c.frames)!=len(other.frames)||len(c.resolved)!=len(other.resolved){return false}
 for _,f:=range c.order{if c.frames[f]==nil||!reflect.DeepEqual(c.frames[f],other.frames[f]){return false}}
 for site,target:=range c.resolved{if target==nil||other.resolved[site]!=target{return false}}
 return true
}

// Authenticate the actual immutable constructor, sole invocation, and
// exact independently checked target. No startup synthetic literal,
// hidden environment, discarded nonvoid or retained callable authority
// is inferred even if another ordinary parent path can prove it.
func typedIRRegionStartupLiteralSourceTarget(b *typedIRInstanceBindings,c *typedIRRegionImmediateClosureEffects,f *IRFunction,block IRBlockID,j int,i IRInstr)*IRFunction{
 if b==nil||b.Program==nil||c==nil||c.bindings!=b||f==nil||b.Program.Function(f.Symbol)!=f||
    f.InitOwner||f.Closure!=0||f.Decl==nil||f.Receiver!=0{return nil}
 p:=b.Program;site:=typedIRParentRegionSite{f,block,j};target:=c.edges[site];ix:=c.indices[f]
 if target==nil||!c.targets[target]||p.Function(target.Symbol)!=target||target.InitOwner||target.Closure==0||target.Receiver!=0||
    len(target.Captures)+len(target.CapturedCells)!=0||len(target.Results)==0||ix==nil||!ix.matches(b,f){return nil}
 var value IRValueID
 switch i.Op{
 case IRMakeClosure:
  if len(i.Results)!=1{return nil};value=i.Results[0]
 case IRCall:
  if i.Callee==0{return nil};value=i.Callee
 default:return nil
 }
 ctor,ok:=ix.producer(value);form:=ix.positions[value]
 u:=ix.base.uses[value];invoke:=typedIRStaticCallablePosition{u.block,u.index};call:=u.consumer
 if !ok||ctor.Op!=IRMakeClosure||ctor.Symbol!=target.Symbol||ctor.Closure!=target.Closure||
    len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||ctor.Results[0]!=value||
    u.forbidden||u.calls!=1||call.Op!=IRCall||call.Callee!=value||len(call.Results)!=len(target.Results)||
    form.block!=invoke.block||!ix.dominates(form,invoke)||!ix.instructionAt(form,ctor)||!ix.instructionAt(invoke,call){
  return nil
 }
 formSite:=typedIRParentRegionSite{f,form.block,form.index};callSite:=typedIRParentRegionSite{f,invoke.block,invoke.index}
 if c.edges[formSite]!=target||c.edges[callSite]!=target||c.invocations[callSite]!=target{return nil}
 if i.Op==IRMakeClosure{if site!=formSite||!reflect.DeepEqual(i,ctor){return nil}
 }else if site!=callSite||!reflect.DeepEqual(i,call){return nil}
 return target
}

func prepareTypedIRRegionStartupLiterals(b *typedIRInstanceBindings,c *typedIRRegionImmediateClosureEffects)(*typedIRRegionStartupReceipt,bool){
 if b==nil||b.Program==nil||b.Graph==nil||c==nil||c.bindings!=b{return nil,false}
 p:=b.Program;r:=&typedIRRegionStartupReceipt{program:p,bindings:b,sites:map[typedIRParentRegionSite]typedIRRegionStartupLiteralSite{},walk:newTypedIRRegionStartupWalkCensus()}
 lookup:=func(f *IRFunction,block IRBlockID,j int,i IRInstr)*IRFunction{
  target:=typedIRRegionStartupLiteralSourceTarget(b,c,f,block,j,i)
  site:=typedIRParentRegionSite{f,block,j}
  if target==nil||r.sites[site].target!=nil{return nil}
  r.sites[site]=typedIRRegionStartupLiteralSite{instruction:typedIRRegionCloneInstruction(i),target:target}
  return target
 }
 if !typedIRStartupNoWorkersWalk(p,true,lookup,r.walk)||len(r.sites)==0{return nil,false}
 counts:=map[*IRFunction]int{}
 for _,row:=range r.sites{counts[row.target]++}
 for _,count:=range counts{if count!=2{return nil,false}} // exact source ctor + call
 r.complete=true
 return r,true
}

// Keep the early strict or alternate proof with exactly one immutable
// planner transaction. Record-demotion retries recompute actual ordinary
// ownership, not the source/physical/no-worker proof. The legacy public
// startup entry points remain strict.
func(e *typedIRRegionMethodEvidence) resolveStartup(b *typedIRInstanceBindings)(*typedIRRegionStartupReceipt,bool){
 if e==nil{e=&typedIRRegionMethodEvidence{}}
 if b==nil||b.Program==nil||b.Graph==nil||e.b!=nil&&(e.b!=b||!e.closureBound){return nil,false}
 if e.startupBound{
  if e.startupB!=b{return nil,false}
  return e.startup,e.startupOK
 }
 e.startupBound=true;e.startupB=b
 if typedIRRegionStartupNoWorkers(b.Program){
  e.startup=&typedIRRegionStartupReceipt{program:b.Program,bindings:b,strict:true,complete:true}
  e.startupOK=true
  return e.startup,true
 }
 _,_,closures,ok:=e.resolveWithClosures(b)
 if !ok{return nil,false}
 e.startup,e.startupOK=prepareTypedIRRegionStartupLiterals(b,closures)
 return e.startup,e.startupOK
}

// An immutable physical row for a reached startup literal may be
// consumed by a final ordinary region only at that exact containing
// function, block, instruction and independently surviving target.
func typedIRRegionStartupSiteActual(p *IRProgram,site typedIRParentRegionSite,row typedIRRegionStartupLiteralSite)bool{
 target:=row.target;f:=site.f
 if p==nil||f==nil||p.Function(f.Symbol)!=f||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Receiver!=0||
    site.b==0||int(site.b)>=len(f.Blocks)||f.Blocks[site.b].ID!=site.b||site.j<0||site.j>=len(f.Blocks[site.b].Instrs)||
    target==nil||p.Function(target.Symbol)!=target||target.Closure==0||target.InitOwner||target.Receiver!=0||
    len(target.Captures)+len(target.CapturedCells)!=0||len(target.Results)==0{return false}
 i:=f.Blocks[site.b].Instrs[site.j]
 if !reflect.DeepEqual(typedIRRegionCloneInstruction(i),row.instruction){return false}
 switch i.Op{
 case IRMakeClosure:
  return i.Symbol==target.Symbol&&i.Closure==target.Closure&&len(i.Inputs)+len(i.Places)==0&&len(i.Results)==1
 case IRCall:
  return i.Symbol==0&&i.Closure==0&&i.Callee!=0&&i.Receiver==IRReceiverNone&&len(i.Results)==len(target.Results)
 }
 return false
}

func(r *typedIRParentRegion) startupLiteralTarget(f *IRFunction,block IRBlockID,j int,i IRInstr)*IRFunction{
 if r==nil||r.p==nil||f==nil||!r.owns(f)||r.mixed[f]{return nil}
 site:=typedIRParentRegionSite{f,block,j};row:=r.startupLiterals[site]
 if row.target==nil||!r.owns(row.target)||!typedIRRegionStartupSiteActual(r.p,site,row)||
    !reflect.DeepEqual(typedIRRegionCloneInstruction(i),row.instruction){return nil}
 return row.target
}

// The independent frozen-worker global validator repeats the original
// no-worker traversal on the same physical startup graph using only
// the final ordinary receipt. Its own checked source/write/root and
// actual worker census remain unchanged.
func typedIRRegionStartupNoWorkersWithRegion(p *IRProgram,r *typedIRParentRegion)bool{
 if r==nil||r.p!=p{return false}
 if len(r.startupLiterals)==0{return r.startupWalk==nil&&typedIRRegionStartupNoWorkers(p)}
 if r.startupWalk==nil{return false}
 reached:=newTypedIRRegionStartupWalkCensus()
 seen:=map[typedIRParentRegionSite]bool{}
 lookup:=func(f *IRFunction,block IRBlockID,j int,i IRInstr)*IRFunction{
  site:=typedIRParentRegionSite{f,block,j}
  target:=r.startupLiteralTarget(f,block,j,i)
  if target==nil||seen[site]{return nil};seen[site]=true;return target
 }
 return typedIRStartupNoWorkersWalk(p,true,lookup,reached)&&len(seen)==len(r.startupLiterals)&&r.startupWalk.equal(reached)
}
