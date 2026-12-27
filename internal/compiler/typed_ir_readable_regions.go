package compiler

import (
 "go/types"
 "math/bits"
)

// Region events contain actual physical block identities, never new
// operations. The virtual exit is analysis-only and cannot be emitted.
type typedIRReadableRegionEventKind uint8
const (
 typedIRReadableRegionBlock typedIRReadableRegionEventKind=iota+1
 typedIRReadableRegionIf
 typedIRReadableRegionElse
 typedIRReadableRegionEnd
)
type typedIRReadableRegionEvent struct{
 kind typedIRReadableRegionEventKind
 block IRBlockID
 join IRBlockID // exact immediate postdominator of the branch (If only)
}
type typedIRReadableRegionPlan struct{events []typedIRReadableRegionEvent}

type typedIRReadableCFG struct{
 exit IRBlockID
 successors,predecessors [][]IRBlockID
 order []IRBlockID
 branchOnly map[IRValueID]IRBlockID
}

// One deterministic topological census. Every physical block must be
// reachable from the actual entry and lead to a real return; cycles,
// dangling targets and unused physical tails retain the old renderer.
func typedIRReadableGraph(p *IRProgram,fn *IRFunction)*typedIRReadableCFG{
 if p==nil||fn==nil||fn.Entry!=1||len(fn.Blocks)<2||len(fn.Values)==0{return nil}
 n:=len(fn.Blocks)
 q:=&typedIRReadableCFG{
  exit:IRBlockID(n),successors:make([][]IRBlockID,n+1),predecessors:make([][]IRBlockID,n+1),
  branchOnly:make(map[IRValueID]IRBlockID),
 }
 if int(q.exit)!=n{return nil}
 degrees:=make([]int,n+1)
 for index:=1;index<n;index++{
  id:=IRBlockID(index)
  b:=fn.Blocks[index]
  t:=b.Term
  if b.ID!=id||t.UseResultSlots{return nil}
  var targets []IRBlockID
  switch t.Kind{
  case IRJump:
   if len(t.Targets)!=1||len(t.Inputs)!=0{return nil}
   targets=t.Targets
  case IRBranch:
   if len(t.Targets)!=2||t.Targets[0]==t.Targets[1]||len(t.Inputs)!=1||
    t.Inputs[0]==0||int(t.Inputs[0])>=len(fn.Values){return nil}
   cond:=t.Inputs[0]
   if typedIRReadableUntypedBool(p,fn.Values[cond].Type){
    if q.branchOnly[cond]!=0{return nil}
    q.branchOnly[cond]=id
   }
   targets=t.Targets
  case IRReturn:
   if len(t.Targets)!=0||len(t.Inputs)!=len(fn.Results){return nil}
   targets=[]IRBlockID{q.exit}
  default:return nil
  }
  for _,to:=range targets{
   if to==0||to==id||int(to)>n||to==q.exit&&t.Kind!=IRReturn{return nil}
   q.successors[id]=append(q.successors[id],to)
   q.predecessors[to]=append(q.predecessors[to],id)
   degrees[to]++
  }
 }
 if degrees[fn.Entry]!=0{return nil}
 q.order=append(q.order,fn.Entry)
 for cursor:=0;cursor<len(q.order);cursor++{
  id:=q.order[cursor]
  for _,to:=range q.successors[id]{
   degrees[to]--
   if degrees[to]==0{q.order=append(q.order,to)}
  }
 }
 if len(q.order)!=n||q.order[len(q.order)-1]!=q.exit{return nil}
 return q
}

// DAG dominance/postdominance is the LCA of the already visited parents
// in topological/reverse-topological order. Binary lifting gives bounded
// logarithmic ancestor work per edge, not repeated full function scans.
type typedIRReadableAncestors struct{
 up [][]IRBlockID
 depth []int
}
func typedIRReadableAncestorTree(q *typedIRReadableCFG,reverse bool)*typedIRReadableAncestors{
 n:=len(q.successors)
 a:=&typedIRReadableAncestors{up:make([][]IRBlockID,bits.Len(uint(n))),depth:make([]int,n)}
 for level:=range a.up{a.up[level]=make([]IRBlockID,n)}
 root:=q.order[0]
 if reverse{root=q.exit}
 for level:=range a.up{a.up[level][root]=root}
 for step:=1;step<len(q.order);step++{
  i:=step
  if reverse{i=len(q.order)-1-step}
  id:=q.order[i]
  incoming:=q.predecessors[id]
  if reverse{incoming=q.successors[id]}
  if len(incoming)==0{return nil}
  parent:=incoming[0]
  if a.up[0][parent]==0{return nil}
  for _,other:=range incoming[1:]{
   parent=a.lca(parent,other)
   if parent==0{return nil}
  }
  a.depth[id]=a.depth[parent]+1
  a.up[0][id]=parent
  for level:=1;level<len(a.up);level++{
   a.up[level][id]=a.up[level-1][a.up[level-1][id]]
  }
 }
 return a
}
func(a *typedIRReadableAncestors)lca(x,y IRBlockID)IRBlockID{
 if a==nil||x==0||y==0||int(x)>=len(a.depth)||int(y)>=len(a.depth)||a.up[0][x]==0||a.up[0][y]==0{return 0}
 if a.depth[x]<a.depth[y]{x,y=y,x}
 delta:=a.depth[x]-a.depth[y]
 for level:=0;delta!=0;level++{if delta&1!=0{x=a.up[level][x]};delta>>=1}
 if x==y{return x}
 for level:=len(a.up)-1;level>=0;level--{
  if a.up[level][x]!=a.up[level][y]{x,y=a.up[level][x],a.up[level][y]}
 }
 return a.up[0][x]
}

// Exact definition ownership and dominance for every actual use. An
// untyped condition remains usable only at its authenticated branch.
func typedIRReadableRegionValues(p *IRProgram,fn *IRFunction,q *typedIRReadableCFG,dom *typedIRReadableAncestors,slots map[IRSymbolID]bool)bool{
 type definition struct{block IRBlockID;instruction int}
 defs:=make([]definition,len(fn.Values))
 for index:=1;index<len(fn.Blocks);index++{
  block:=fn.Blocks[index]
  for i,op:=range block.Instrs{
   if !typedIRReadableScalarInstructionShape(p,fn,block.ID,op,slots,q.branchOnly){return false}
   for _,id:=range op.Results{
    if id==0||int(id)>=len(defs)||defs[id].block!=0{return false}
    defs[id]=definition{block.ID,i}
   }
  }
 }
 for _,d:=range defs[1:]{if d.block==0{return false}}
 use:=func(id IRValueID,block IRBlockID,index int,branch bool)bool{
  if id==0||int(id)>=len(defs){return false}
  if owner:=q.branchOnly[id];owner!=0&&(!branch||owner!=block){return false}
  d:=defs[id]
  if d.block==block{return d.instruction<index}
  return dom.lca(d.block,block)==d.block
 }
 for index:=1;index<len(fn.Blocks);index++{
  block:=fn.Blocks[index]
  for i,op:=range block.Instrs{
   for _,id:=range op.Inputs{if !use(id,block.ID,i,false){return false}}
  }
  for _,id:=range block.Term.Inputs{
   if !use(id,block.ID,len(block.Instrs),block.Term.Kind==IRBranch){return false}
  }
  if block.Term.Kind==IRBranch{
   v:=fn.Values[block.Term.Inputs[0]]
   b,ok:=p.Types[v.Type].Go.Underlying().(*types.Basic)
   if !ok||b.Info()&types.IsBoolean==0{return false}
  }
 }
 return true
}

type typedIRReadableRegionTask struct{
 start,stop IRBlockID
 event typedIRReadableRegionEvent // zero means a region task
}

// A sequence consumes actual jumps; a branch consumes disjoint arms
// up to its exact immediate postdominator, then continues there once.
// Use an explicit stack rather than recursion on source nesting depth.
func typedIRReadableBuildRegions(fn *IRFunction,q *typedIRReadableCFG,post *typedIRReadableAncestors)*typedIRReadableRegionPlan{
 plan:=&typedIRReadableRegionPlan{}
 seen:=make([]bool,len(fn.Blocks))
 count:=0
 tasks:=[]typedIRReadableRegionTask{{start:fn.Entry,stop:q.exit}}
 for len(tasks)!=0{
  task:=tasks[len(tasks)-1];tasks=tasks[:len(tasks)-1]
  if task.event.kind!=0{plan.events=append(plan.events,task.event);continue}
  id,stop:=task.start,task.stop
  if id==stop{continue}
  if id==0||int(id)>=len(fn.Blocks)||seen[id]{return nil}
  seen[id]=true;count++
  b:=fn.Blocks[id]
  plan.events=append(plan.events,typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:id})
  switch b.Term.Kind{
  case IRReturn:
   if stop!=q.exit{return nil}
  case IRJump:
   tasks=append(tasks,typedIRReadableRegionTask{start:b.Term.Targets[0],stop:stop})
  case IRBranch:
   join:=post.up[0][id]
   if join==0||join==id||post.lca(join,stop)!=stop{return nil}
   plan.events=append(plan.events,typedIRReadableRegionEvent{kind:typedIRReadableRegionIf,block:id,join:join})
   tasks=append(tasks,
    typedIRReadableRegionTask{start:join,stop:stop},
    typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionEnd,block:id}},
    typedIRReadableRegionTask{start:b.Term.Targets[1],stop:join},
    typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionElse,block:id}},
    typedIRReadableRegionTask{start:b.Term.Targets[0],stop:join})
  default:return nil
  }
 }
 if count!=len(fn.Blocks)-1{return nil}
 return plan
}

// Independently consume the event stream as an explicit checked CFG
// walk. Every event must match the actual successor edge, arm delimiter
// and immediate join; every physical block and outgoing edge is owned
// exactly once. The virtual exit may stop a walk, never be an event.
func typedIRReadableValidateRegions(fn *IRFunction,q *typedIRReadableCFG,post *typedIRReadableAncestors,plan *typedIRReadableRegionPlan)bool{
 if plan==nil{return false}
 cursor,count,edges:=0,0,0
 seen:=make([]bool,len(fn.Blocks))
 tasks:=[]typedIRReadableRegionTask{{start:fn.Entry,stop:q.exit}}
 take:=func(want typedIRReadableRegionEvent)bool{
  if cursor>=len(plan.events)||plan.events[cursor]!=want{return false}
  cursor++;return true
 }
 for len(tasks)!=0{
  task:=tasks[len(tasks)-1];tasks=tasks[:len(tasks)-1]
  if task.event.kind!=0{if !take(task.event){return false};continue}
  expected:=task.start
  for expected!=task.stop{
   if expected==0||int(expected)>=len(fn.Blocks)||seen[expected]||
    !take(typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:expected}){return false}
   seen[expected]=true;count++
   b:=fn.Blocks[expected]
   targets:=q.successors[expected]
   edges+=len(targets)
   switch b.Term.Kind{
   case IRReturn:
    if len(targets)!=1||targets[0]!=q.exit||task.stop!=q.exit{return false}
    expected=q.exit
   case IRJump:
    if len(targets)!=1||targets[0]!=b.Term.Targets[0]{return false}
    expected=targets[0]
   case IRBranch:
    join:=post.up[0][expected]
    if len(targets)!=2||targets[0]!=b.Term.Targets[0]||targets[1]!=b.Term.Targets[1]||
     join==0||join==expected||post.lca(join,task.stop)!=task.stop||
     !take(typedIRReadableRegionEvent{kind:typedIRReadableRegionIf,block:expected,join:join}){return false}
    tasks=append(tasks,
     typedIRReadableRegionTask{start:join,stop:task.stop},
     typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionEnd,block:expected}},
     typedIRReadableRegionTask{start:targets[1],stop:join},
     typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionElse,block:expected}},
     typedIRReadableRegionTask{start:targets[0],stop:join})
    expected=task.stop
   default:return false
   }
  }
 }
 wantEdges:=0
 for _,successors:=range q.successors{wantEdges+=len(successors)}
 return cursor==len(plan.events)&&count==len(fn.Blocks)-1&&edges==wantEdges
}

// General acyclic structured regions, not a catalogue of source shapes.
// Anything outside the existing scalar/effect and exact CFG proof keeps
// the same ordinary program-counter renderer.
func typedIRReadableRegions(p *IRProgram,fn *IRFunction,ownership *typedIRReadableModulePlan)*typedIRReadableRegionPlan{
 q:=typedIRReadableGraph(p,fn)
 if q==nil{return nil}
 slots,ok:=typedIRReadableScalarBody(p,fn,ownership,q.branchOnly)
 if !ok||!typedIRReadableBranchSources(p,fn,q.branchOnly){return nil}
 dom:=typedIRReadableAncestorTree(q,false)
 post:=typedIRReadableAncestorTree(q,true)
 if dom==nil||post==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots){return nil}
 plan:=typedIRReadableBuildRegions(fn,q,post)
 if !typedIRReadableValidateRegions(fn,q,post,plan){return nil}
 return plan
}
