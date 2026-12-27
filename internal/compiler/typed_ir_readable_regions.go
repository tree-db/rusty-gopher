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
 typedIRReadableRegionLoop
 typedIRReadableRegionLoopEnd
 typedIRReadableRegionContinue
 typedIRReadableRegionBreak
 typedIRReadableRegionBody
 typedIRReadableRegionBodyEnd
 typedIRReadableRegionBodyExit
)
type typedIRReadableRegionEvent struct{
 kind typedIRReadableRegionEventKind
 block IRBlockID
 join IRBlockID // analysis graph immediate postdominator (If only)
 target IRBlockID // actual edge target (Continue/Break only)
 edge int // actual successor ordinal (Continue/Break/BodyExit only)
 label IRBlockID // actual loop header for a checked BodyExit
}
type typedIRReadableRegionPlan struct{
 events []typedIRReadableRegionEvent
 program *IRProgram // set only after full actual CFG proof
 owner *IRFunction
 dominators *typedIRReadableAncestors // exact original physical CFG, after full proof
 moduleOwner *typedIRReadableModulePlan
 pointer *typedIRReadablePointerReceipt // exact validated acyclic memory region only
}

type typedIRReadableCFG struct{
 extra *typedIRReadableExtraReceipt // immutable actual source/physical receipt, never projected as code
 globals *typedIRReadableGlobalReceipt // exact optional original global places; not local declaration slots
 named *typedIRReadableNamedResultReceipt // exact original named result return slots, not SSA inputs
 logical *typedIRReadableLogicalReceipt // exact original hidden untyped logical condition slots and uses
 pointer *typedIRReadablePointerReceipt // exact fresh local scalar-record pointer only
 exit IRBlockID
 successors,predecessors [][]IRBlockID
 order []IRBlockID
 branchOnly map[IRValueID]IRBlockID
}

// Exact actual physical edge census. Return contributes only an
// analysis-only exit edge. Reachability is required even in cyclic CFGs.
func typedIRReadablePhysicalGraph(p *IRProgram,fn *IRFunction)*typedIRReadableCFG{
 if p==nil||fn==nil||fn.Entry!=1||len(fn.Blocks)<2||len(fn.Values)==0{return nil}
 n:=len(fn.Blocks)
 q:=&typedIRReadableCFG{
  exit:IRBlockID(n),successors:make([][]IRBlockID,n+1),predecessors:make([][]IRBlockID,n+1),
  branchOnly:make(map[IRValueID]IRBlockID),
 }
 if int(q.exit)!=n{return nil}
 for index:=1;index<n;index++{
  id:=IRBlockID(index)
  b:=fn.Blocks[index]
  t:=b.Term
  if b.ID!=id{return nil}
  if t.UseResultSlots{
   if q.named==nil{q.named=typedIRReadableNamedResultReceiptFor(p,fn)}
   if q.named==nil||q.named.terms[id]!=t.Span{return nil}
  }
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
   if len(t.Targets)!=0{return nil}
   if t.UseResultSlots{if len(t.Inputs)!=0{return nil}}else if len(t.Inputs)!=len(fn.Results){return nil}
   targets=[]IRBlockID{q.exit}
  default:return nil
  }
  for _,to:=range targets{
   if to==0||int(to)>n||to==q.exit&&t.Kind!=IRReturn{return nil}
   q.successors[id]=append(q.successors[id],to)
   q.predecessors[to]=append(q.predecessors[to],id)
  }
 }
 reached:=make([]bool,n+1)
 queue:=[]IRBlockID{fn.Entry}
 reached[fn.Entry]=true
 for cursor:=0;cursor<len(queue);cursor++{
  for _,to:=range q.successors[queue[cursor]]{
   if !reached[to]{reached[to]=true;queue=append(queue,to)}
  }
 }
 if len(queue)!=n{return nil}
 return q
}

// Deterministic complete DAG census, used on the physical acyclic graph
// and each independently checked contracted/cut loop region graph.
func typedIRReadableTopological(q *typedIRReadableCFG,entry IRBlockID)bool{
 degrees:=make([]int,len(q.successors))
 for id:=1;id<len(degrees);id++{degrees[id]=len(q.predecessors[id])}
 q.order=nil
 if entry==0||int(entry)>=len(degrees)||degrees[entry]!=0{return false}
 q.order=append(q.order,entry)
 for cursor:=0;cursor<len(q.order);cursor++{
  for _,to:=range q.successors[q.order[cursor]]{
   degrees[to]--
   if degrees[to]==0{q.order=append(q.order,to)}
  }
 }
 if len(q.order)!=len(degrees)-1||q.order[len(q.order)-1]!=q.exit{q.order=nil;return false}
 return true
}
func typedIRReadableGraph(p *IRProgram,fn *IRFunction)*typedIRReadableCFG{
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil||!typedIRReadableTopological(q,fn.Entry){return nil}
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
func typedIRReadableRegionValues(p *IRProgram,fn *IRFunction,q *typedIRReadableCFG,dom *typedIRReadableAncestors,slots map[IRSymbolID]bool,ownership *typedIRReadableModulePlan)bool{
 if q.extra!=nil&&(!q.extra.valid(p,fn,ownership)||q.extra.float!=nil&&!q.extra.float.valid(p,fn,ownership))||q.globals!=nil&&!q.globals.valid(p,fn,ownership)||q.named!=nil&&!q.named.valid(p,fn){return false}
 if q.extra!=nil&&q.extra.localDivisors!=nil&&!q.extra.localDivisors.valid(p,fn,ownership,dom){return false}
 if q.extra!=nil&&q.extra.literalPanics!=nil&&!q.extra.literalPanics.valid(p,fn,ownership){return false}
 if q.logical!=nil&&!q.logical.valid(p,fn,ownership,q,q.extra){return false}
 if q.pointer!=nil&&!q.pointer.valid(p,fn,ownership,dom){return false}
 calls,ok:=typedIRReadableCallSites(p,fn,ownership)
 if !ok{return false}
 type definition struct{block IRBlockID;instruction int}
 defs:=make([]definition,len(fn.Values))
 var vectorUses []uint16 // lazily authenticated once per actual body
 for index:=1;index<len(fn.Blocks);index++{
  block:=fn.Blocks[index]
  for i,op:=range block.Instrs{
   if !typedIRReadableGlobalInstruction(p,fn,ownership,q.globals,block.ID,i,op){return false}
   if q.pointer.owns(block.ID,i){
    if q.logical.owns(block.ID,i)||!q.pointer.instruction(p,fn,block.ID,i,op){return false}
   }else if q.logical.owns(block.ID,i){
    if !q.logical.instruction(p,fn,block.ID,i,op){return false}
   }else if op.Op==IRCall{
    if len(op.Results)>1{
     if vectorUses==nil{vectorUses=typedIRReadableVectorCallUses(p,fn);if vectorUses==nil{return false}}
     if !typedIRReadableVectorCallAssignment(p,fn,ownership,block,i,calls[op.Span],q.extra,slots,vectorUses){return false}
    }else if !typedIRReadableCallInstructionReceipt(p,fn,ownership,op,calls[op.Span],q.extra){return false}
    delete(calls,op.Span)
   }else if typedIRReadableFloatOperation(p,fn,op){
    if q.extra==nil||!q.extra.float.instruction(p,fn,block.ID,i,op){return false}
   }else if typedIRReadableStringOperation(p,fn,op){
    if !typedIRReadableStringInstruction(p,fn,q.extra,op){return false}
   }else if !typedIRReadableScalarInstructionReceipt(p,fn,block.ID,op,slots,q.branchOnly,q.extra.divisorAllowed(p,fn,op)){return false}
   for _,id:=range op.Results{
    if id==0||int(id)>=len(defs)||defs[id].block!=0{return false}
    defs[id]=definition{block.ID,i}
   }
  }
 }
 if len(calls)!=0{return false}
 for _,d:=range defs[1:]{if d.block==0{return false}}
 use:=func(id IRValueID,block IRBlockID,index int,branch bool)bool{
  if id==0||int(id)>=len(defs){return false}
  if q.pointer.value(p,fn,id){
   if q.logical.value(p,fn,id)||!q.pointer.use(p,fn,id,block,index,branch){return false}
  }else if q.logical.value(p,fn,id){
   if !q.logical.use(p,fn,id,block,index,branch){return false}
  }else if owner:=q.branchOnly[id];owner!=0&&(!branch||owner!=block){return false}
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
   if !use(id,block.ID,len(block.Instrs),block.Term.Kind==IRBranch)||typedIRReadableExactString(p,fn.Values[id].Type)||typedIRReadableExactFloat64(p,fn.Values[id].Type){return false}
  }
  if block.Term.Kind==IRBranch{
   v:=fn.Values[block.Term.Inputs[0]]
   b,ok:=p.Types[v.Type].Go.Underlying().(*types.Basic)
   if !ok||b.Info()&types.IsBoolean==0{return false}
  }
 }
 return true
}

// Abstract graph nodes distinguish actual physical body events, a
// previously checked contracted loop expansion, and an action terminal.
// Analysis node IDs never index the physical IR in the emitter.
type typedIRReadableRegionNode struct{
 event typedIRReadableRegionEvent
 expanded []typedIRReadableRegionEvent
 branch IRBlockID
 terminal bool
 loopHeader IRBlockID
}
type typedIRReadableRegionGraph struct{
 cfg *typedIRReadableCFG
 entry IRBlockID
 nodes []typedIRReadableRegionNode
 cutBody bool // only a verified natural-loop body may escape a local join
 latchBody bool // unique-latch body with authenticated labeled exits
 ancestorEscapes bool // verified named child-to-ancestor terminal actions
}
func typedIRReadableActualRegionNode(block IRBlock)typedIRReadableRegionNode{
 node:=typedIRReadableRegionNode{
  event:typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:block.ID},
  terminal:block.Term.Kind==IRReturn,
 }
 if block.Term.Kind==IRBranch{node.branch=block.ID}
 return node
}
func typedIRReadableActualRegionGraph(fn *IRFunction,q *typedIRReadableCFG)*typedIRReadableRegionGraph{
 g:=&typedIRReadableRegionGraph{cfg:q,entry:fn.Entry,nodes:make([]typedIRReadableRegionNode,len(q.successors))}
 for _,block:=range fn.Blocks[1:]{g.nodes[block.ID]=typedIRReadableActualRegionNode(block)}
 return g
}
// In a cut loop-body DAG an authenticated break may escape a
// conditional before its shared continuing path. Compute postdominance
// only on paths that reach an authenticated Continue terminal, never by
// inventing a physical node or changing branch target order.
type typedIRReadableRegionJoins struct{
 strict,continued *typedIRReadableAncestors
 continuing []bool
 graph *typedIRReadableRegionGraph
 budget uint64
 stampsLeft,stampsRight []uint64
 generation uint64
 rank []int
}
func typedIRReadableRegionJoinPolicy(g *typedIRReadableRegionGraph,strict *typedIRReadableAncestors)*typedIRReadableRegionJoins{
 if strict==nil{return nil}
 policy:=&typedIRReadableRegionJoins{strict:strict,graph:g}
 if !g.cutBody{return policy}
 q:=g.cfg
 if g.latchBody{
  budget,ok:=typedIRReadableGraphWorkBudget(q)
  if !ok{return nil}
  policy.budget=budget
  policy.stampsLeft=make([]uint64,len(g.nodes))
  policy.stampsRight=make([]uint64,len(g.nodes))
  policy.rank=make([]int,len(g.nodes))
  for index,id:=range q.order{policy.rank[id]=index}
  return policy
 }
 reach:=make([]bool,len(g.nodes))
 for position:=len(q.order)-1;position>=0;position--{
  id:=q.order[position]
  if id==q.exit{continue}
  node:=g.nodes[id]
  if node.terminal{
   switch node.event.kind{
   case typedIRReadableRegionContinue:reach[id]=true
   case typedIRReadableRegionBreak:
   case typedIRReadableRegionBodyExit:
    if !g.ancestorEscapes||node.event.label==0{return nil}
   default:return nil
   }
  }else{
   for _,to:=range q.successors[id]{if reach[to]{reach[id]=true}}
  }
 }
 if !reach[g.entry]{return nil}
 restricted:=&typedIRReadableCFG{
  exit:q.exit,successors:make([][]IRBlockID,len(g.nodes)),predecessors:make([][]IRBlockID,len(g.nodes)),
 }
 for _,id:=range q.order{
  if id==q.exit{restricted.order=append(restricted.order,id);continue}
  if !reach[id]{continue}
  restricted.order=append(restricted.order,id)
  for _,to:=range q.successors[id]{
   if reach[to]||to==q.exit&&g.nodes[id].event.kind==typedIRReadableRegionContinue{
    restricted.successors[id]=append(restricted.successors[id],to)
    restricted.predecessors[to]=append(restricted.predecessors[to],id)
   }
  }
  if len(restricted.successors[id])==0{return nil}
 }
 policy.continued=typedIRReadableAncestorTree(restricted,true)
 if policy.continued==nil{return nil}
 policy.continuing=reach
 return policy
}

// Find an earliest real common reachable continuation inside the
// enclosing region. This is only a candidate: the independent region
// walk must still own every physical block and edge, or refuse. Stop
// exploration at the enclosing stop and every exact action terminal.
// Both traversal directions share a graph-sized work budget; no full
// per-branch allocation or unbounded quadratic reachability table.
func(p *typedIRReadableRegionJoins)latchJoin(id,stop IRBlockID)IRBlockID{
 q:=p.graph.cfg
 targets:=q.successors[id]
 if len(targets)!=2||p.generation==^uint64(0){return 0}
 p.generation++
 generation:=p.generation
 spend:=func()bool{if p.budget==0{return false};p.budget--;return true}
 best:=IRBlockID(0)
 walk:=func(start IRBlockID,stamps []uint64,second bool)bool{
  stack:=[]IRBlockID{start}
  for len(stack)!=0{
   node:=stack[len(stack)-1];stack=stack[:len(stack)-1]
   if stamps[node]==generation{continue}
   if !spend(){return false}
   stamps[node]=generation
   if second&&p.stampsLeft[node]==generation&&
    (node==stop||p.graph.nodes[node].event.kind==typedIRReadableRegionBlock){
    if best==0||p.rank[node]<p.rank[best]{best=node}
   }
   if node==stop||node==q.exit||p.graph.nodes[node].terminal{continue}
   for _,to:=range q.successors[node]{
    if !spend(){return false}
    if stamps[to]!=generation{stack=append(stack,to)}
   }
  }
  return true
 }
 if !walk(targets[0],p.stampsLeft,false)||!walk(targets[1],p.stampsRight,true){return 0}
 if best==0{best=stop} // independent walk proves each arm reaches it or an exact escape
 if best==id{return 0}
 return best
}

// A candidate join's continuing paths must meet the enclosing continuing
// stop. Break-only paths may terminate before that stop. Every proposed
// path is still checked by the region walker and the independent event
// validator; overlapping or unowned physical nodes refuse presentation.
func(p *typedIRReadableRegionJoins)join(id,stop IRBlockID)IRBlockID{
 q:=p.graph.cfg
 join:=p.strict.up[0][id]
 if !p.graph.cutBody{
  if join==0||join==id||p.strict.lca(join,stop)!=stop{return 0}
  return join
 }
 if p.graph.latchBody{return p.latchJoin(id,stop)}
 targets:=q.successors[id]
 if len(targets)!=2{return 0}
 left,right:=p.continuing[targets[0]],p.continuing[targets[1]]
 if left||right{
  switch{
  case left&&right:join=p.continued.up[0][id]
  case left:join=targets[0]
  case right:join=targets[1]
  }
  if join==0||join==id{return 0}
  if stop!=q.exit&&(!p.continuing[stop]||join==q.exit||p.continued.lca(join,stop)!=stop){return 0}
  return join
 }
 if join==0||join==id{return 0}
 if stop!=q.exit&&p.continuing[stop]{
  if join==q.exit{return stop} // both actual paths escape through break
  if p.continuing[join]{return 0}
  return join
 }
 if p.strict.lca(join,stop)!=stop{return 0}
 return join
}
func typedIRReadableTerminalEscapes(g *typedIRReadableRegionGraph,node typedIRReadableRegionNode,stop IRBlockID)bool{
 if stop==g.cfg.exit{return true}
 if !g.cutBody{return false}
 if g.latchBody{return node.event.kind==typedIRReadableRegionBodyExit||node.event.kind==typedIRReadableRegionBreak}
 return node.event.kind==typedIRReadableRegionContinue||node.event.kind==typedIRReadableRegionBreak||
  g.ancestorEscapes&&node.event.kind==typedIRReadableRegionBodyExit&&node.event.label!=0
}

type typedIRReadableRegionTask struct{
 start,stop IRBlockID
 event typedIRReadableRegionEvent // zero means a region task
}

// A sequence consumes checked jumps; a branch consumes disjoint arms
// up to its immediate postdominator, then continues there once.
// Use an explicit stack rather than recursion on graph nesting depth.
func typedIRReadableBuildRegionGraph(g *typedIRReadableRegionGraph,post *typedIRReadableAncestors)*typedIRReadableRegionPlan{
 q:=g.cfg
 joins:=typedIRReadableRegionJoinPolicy(g,post)
 if joins==nil{return nil}
 plan:=&typedIRReadableRegionPlan{}
 seen:=make([]bool,len(g.nodes))
 count:=0
 tasks:=[]typedIRReadableRegionTask{{start:g.entry,stop:q.exit}}
 for len(tasks)!=0{
  task:=tasks[len(tasks)-1];tasks=tasks[:len(tasks)-1]
  if task.event.kind!=0{plan.events=append(plan.events,task.event);continue}
  id,stop:=task.start,task.stop
  if id==stop{continue}
  if id==0||id==q.exit||int(id)>=len(g.nodes)||seen[id]{return nil}
  seen[id]=true;count++
  node:=g.nodes[id]
  if node.event.kind!=0{plan.events=append(plan.events,node.event)}else{plan.events=append(plan.events,node.expanded...)}
  targets:=q.successors[id]
  switch{
  case node.terminal:
   if len(targets)!=1||targets[0]!=q.exit||!typedIRReadableTerminalEscapes(g,node,stop){return nil}
  case node.branch!=0:
   if len(targets)!=2{return nil}
   join:=joins.join(id,stop)
   if join==0{return nil}
   plan.events=append(plan.events,typedIRReadableRegionEvent{kind:typedIRReadableRegionIf,block:node.branch,join:join})
   tasks=append(tasks,
    typedIRReadableRegionTask{start:join,stop:stop},
    typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionEnd,block:node.branch}},
    typedIRReadableRegionTask{start:targets[1],stop:join},
    typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionElse,block:node.branch}},
    typedIRReadableRegionTask{start:targets[0],stop:join})
  default:
   if len(targets)!=1{return nil}
   tasks=append(tasks,typedIRReadableRegionTask{start:targets[0],stop:stop})
  }
 }
 if count!=len(g.nodes)-2{return nil}
 return plan
}

// Independently consume the event stream as an explicit checked CFG
// walk. Every event must match successor edges, arm delimiters and
// immediate joins; every node and outgoing edge is owned exactly once.
func typedIRReadableValidateRegionGraph(g *typedIRReadableRegionGraph,post *typedIRReadableAncestors,plan *typedIRReadableRegionPlan)bool{
 if plan==nil{return false}
 q:=g.cfg
 joins:=typedIRReadableRegionJoinPolicy(g,post)
 if joins==nil{return false}
 cursor,count,edges:=0,0,0
 seen:=make([]bool,len(g.nodes))
 tasks:=[]typedIRReadableRegionTask{{start:g.entry,stop:q.exit}}
 take:=func(want typedIRReadableRegionEvent)bool{
  if cursor>=len(plan.events)||plan.events[cursor]!=want{return false}
  cursor++;return true
 }
 for len(tasks)!=0{
  task:=tasks[len(tasks)-1];tasks=tasks[:len(tasks)-1]
  if task.event.kind!=0{if !take(task.event){return false};continue}
  expected:=task.start
  for expected!=task.stop{
   if expected==0||expected==q.exit||int(expected)>=len(g.nodes)||seen[expected]{return false}
   node:=g.nodes[expected]
   if node.event.kind!=0{
    if len(node.expanded)!=0||!take(node.event){return false}
   }else{
    if len(node.expanded)==0{return false}
    for _,event:=range node.expanded{if !take(event){return false}}
   }
   seen[expected]=true;count++
   targets:=q.successors[expected]
   edges+=len(targets)
   switch{
   case node.terminal:
    if len(targets)!=1||targets[0]!=q.exit||!typedIRReadableTerminalEscapes(g,node,task.stop){return false}
    expected=task.stop
   case node.branch!=0:
    join:=joins.join(expected,task.stop)
    if len(targets)!=2||join==0||
     !take(typedIRReadableRegionEvent{kind:typedIRReadableRegionIf,block:node.branch,join:join}){return false}
    tasks=append(tasks,
     typedIRReadableRegionTask{start:join,stop:task.stop},
     typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionEnd,block:node.branch}},
     typedIRReadableRegionTask{start:targets[1],stop:join},
     typedIRReadableRegionTask{event:typedIRReadableRegionEvent{kind:typedIRReadableRegionElse,block:node.branch}},
     typedIRReadableRegionTask{start:targets[0],stop:join})
    expected=task.stop
   default:
    if len(targets)!=1{return false}
    expected=targets[0]
   }
  }
 }
 wantEdges:=0
 for _,successors:=range q.successors{wantEdges+=len(successors)}
 return cursor==len(plan.events)&&count==len(g.nodes)-2&&edges==wantEdges
}

// The ordinary acyclic graph independently retains exact physical
// terminator order before using the shared abstract region solver.
func typedIRReadableBuildRegions(fn *IRFunction,q *typedIRReadableCFG,post *typedIRReadableAncestors)*typedIRReadableRegionPlan{
 return typedIRReadableBuildRegionGraph(typedIRReadableActualRegionGraph(fn,q),post)
}
func typedIRReadableActualEdges(fn *IRFunction,q *typedIRReadableCFG)bool{
 for _,block:=range fn.Blocks[1:]{
  targets:=q.successors[block.ID]
  if block.Term.Kind==IRReturn{
   if len(targets)!=1||targets[0]!=q.exit{return false}
  }else{
   if len(targets)!=len(block.Term.Targets){return false}
   for i,target:=range targets{if target!=block.Term.Targets[i]{return false}}
  }
 }
 return true
}
func typedIRReadableValidateRegions(fn *IRFunction,q *typedIRReadableCFG,post *typedIRReadableAncestors,plan *typedIRReadableRegionPlan)bool{
 return typedIRReadableActualEdges(fn,q)&&typedIRReadableValidateRegionGraph(typedIRReadableActualRegionGraph(fn,q),post,plan)
}

// General checked structured regions, not a catalogue of source shapes.
// Anything outside scalar/effect and exact CFG proofs keeps the ordinary
// program-counter renderer.
func typedIRReadableRegions(p *IRProgram,fn *IRFunction,ownership *typedIRReadableModulePlan)*typedIRReadableRegionPlan{
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{return nil}
 extra,ok:=typedIRReadableExtras(p,fn,ownership)
 if !ok{return nil}
 q.extra=extra
 globals,ok:=typedIRReadableGlobals(p,fn,ownership)
 if !ok{return nil}
 q.globals=globals
 logical,ok:=typedIRReadableLogicalConditions(p,fn,ownership,q,extra)
 if !ok{return nil}
 q.logical=logical
 pointer,ok:=typedIRReadablePointers(p,fn,ownership)
 if !ok{return nil}
 q.pointer=pointer
 slots,ok:=typedIRReadablePresentationBodyPointers(p,fn,ownership,q.branchOnly,extra,globals,logical,pointer)
 if !ok||!typedIRReadableBranchSourcesWithLogical(p,fn,q.branchOnly,logical){return nil}
 if !typedIRReadableTopological(q,fn.Entry){
  // Initial pointer receipt is bounded acyclic source only.
  if pointer!=nil{return nil}
  plan:=typedIRReadableLoopRegions(p,fn,q,slots,ownership)
  if plan!=nil{plan.program,plan.owner,plan.moduleOwner=p,fn,ownership}
  return plan
 }
 dom:=typedIRReadableAncestorTree(q,false)
 post:=typedIRReadableAncestorTree(q,true)
 if dom==nil||post==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots,ownership){return nil}
 plan:=typedIRReadableBuildRegions(fn,q,post)
 if !typedIRReadableValidateRegions(fn,q,post,plan){return nil}
 plan.program,plan.owner,plan.moduleOwner=p,fn,ownership
 plan.dominators=dom
 plan.pointer=q.pointer
 return plan
}
