package compiler

import "math/bits"

// Reverse postorder of the complete actual reachable cyclic graph.
// Explicit stack avoids source-depth recursion.
func typedIRReadableRPO(q *typedIRReadableCFG,entry IRBlockID)[]IRBlockID{
 type frame struct{id IRBlockID;next int}
 seen:=make([]bool,len(q.successors))
 seen[entry]=true
 stack:=[]frame{{id:entry}}
 var finish []IRBlockID
 for len(stack)!=0{
  f:=&stack[len(stack)-1]
  if f.next==len(q.successors[f.id]){
   finish=append(finish,f.id);stack=stack[:len(stack)-1];continue
  }
  to:=q.successors[f.id][f.next];f.next++
  if !seen[to]{seen[to]=true;stack=append(stack,frame{id:to})}
 }
 if len(finish)!=len(q.successors)-1{return nil}
 for i,j:=0,len(finish)-1;i<j;i,j=i+1,j-1{finish[i],finish[j]=finish[j],finish[i]}
 return finish
}

// Iterative RPO immediate dominators on the actual graph, not the
// graph obtained by cutting loop backedges. Reject failure to converge
// or an inconsistent fixed point; the normal dispatcher remains valid.
// Shared graph-scale work bound; exhaustion changes only optional
// readable admission, never the ordinary program-counter renderer.
func typedIRReadableGraphWorkBudget(q *typedIRReadableCFG)(uint64,bool){
 if q==nil{return 0,false}
 const max=^uint64(0)
 work:=uint64(len(q.successors))
 for _,targets:=range q.successors{
  count:=uint64(len(targets))
  if work>max-count{return 0,false}
  work+=count
 }
 scale:=uint64(bits.Len(uint(len(q.successors))))*8
 if scale==0||work>max/scale{return 0,false}
 return work*scale,true
}
func typedIRReadableCyclicDominators(q *typedIRReadableCFG,rpo []IRBlockID)*typedIRReadableAncestors{
 budget,ok:=typedIRReadableGraphWorkBudget(q)
 if !ok{return nil}
 return typedIRReadableCyclicDominatorsWithBudget(q,rpo,&budget)
}

func typedIRReadableCyclicDominatorsWithBudget(q *typedIRReadableCFG,rpo []IRBlockID,budget *uint64)*typedIRReadableAncestors{
 if q==nil||budget==nil||len(rpo)!=len(q.successors)-1||len(rpo)==0{return nil}
 spend:=func()bool{
  if *budget==0{return false}
  *budget=*budget-1
  return true
 }
 n:=len(q.successors)
 index:=make([]int,n)
 for i,id:=range rpo{index[id]=i}
 parent:=make([]IRBlockID,n)
 root:=rpo[0]
 parent[root]=root
 intersect:=func(x,y IRBlockID)IRBlockID{
  if x==0||y==0||parent[x]==0||parent[y]==0{return 0}
  for x!=y{
   if !spend(){return 0}
   if index[x]>index[y]{x=parent[x]}else if index[y]>index[x]{y=parent[y]}else{return 0}
   if x==0||y==0{return 0}
  }
  return x
 }
 immediate:=func(id IRBlockID)IRBlockID{
  var result IRBlockID
  for _,pred:=range q.predecessors[id]{
   if !spend(){return 0}
   if parent[pred]==0{continue}
   if result==0{result=pred}else{
    result=intersect(result,pred)
    if result==0{return 0}
   }
  }
  return result
 }
 stable:=false
 for pass:=0;pass<len(rpo);pass++{
  changed:=false
  for _,id:=range rpo[1:]{
   next:=immediate(id)
   if next==0||next==id||index[next]>=index[id]{return nil}
   if parent[id]!=next{parent[id]=next;changed=true}
  }
  if !changed{stable=true;break}
 }
 if !stable{return nil}
 a:=&typedIRReadableAncestors{up:make([][]IRBlockID,bits.Len(uint(n))),depth:make([]int,n)}
 for level:=range a.up{a.up[level]=make([]IRBlockID,n);a.up[level][root]=root}
 for _,id:=range rpo[1:]{
  p:=parent[id]
  if p==0||immediate(id)!=p||a.up[0][p]==0{return nil}
  a.depth[id]=a.depth[p]+1
  a.up[0][id]=p
  for level:=1;level<len(a.up);level++{a.up[level][id]=a.up[level-1][a.up[level-1][id]]}
 }
 return a
}

// Kosaraju SCC ownership. Members are subsequently collected in actual
// physical ID order, independent of traversal stack order.
func typedIRReadableSCCs(q *typedIRReadableCFG,rpo []IRBlockID)([]int,[][]IRBlockID){
 owner:=make([]int,len(q.successors))
 groups:=[][]IRBlockID{nil}
 for _,start:=range rpo{
  if owner[start]!=0{continue}
  id:=len(groups);groups=append(groups,nil)
  owner[start]=id
  stack:=[]IRBlockID{start}
  for len(stack)!=0{
   from:=stack[len(stack)-1];stack=stack[:len(stack)-1]
   for _,to:=range q.predecessors[from]{
    if owner[to]==0{owner[to]=id;stack=append(stack,to)}
   }
  }
 }
 for id:=1;id<len(owner);id++{
  if owner[id]==0{return nil,nil}
  groups[owner[id]]=append(groups[owner[id]],IRBlockID(id))
 }
 return owner,groups
}

type typedIRReadableLoop struct{
 component int
 header,exit IRBlockID
 members []IRBlockID
 projection *typedIRReadableLoopProjection
 plan *typedIRReadableRegionPlan
 latch IRBlockID // optional unique real backedge block factored after body
 bodyPlan *typedIRReadableRegionPlan
}

// Whole-actual-graph reverse dominance supplies effective continuation
// evidence; every actual node must reach the virtual return exit.
func typedIRReadableCyclicPostdominators(q *typedIRReadableCFG)*typedIRReadableAncestors{
 reverse:=&typedIRReadableCFG{successors:q.predecessors,predecessors:q.successors}
 rpo:=typedIRReadableRPO(reverse,q.exit)
 if rpo==nil{return nil}
 return typedIRReadableCyclicDominators(reverse,rpo)
}

// One effective real exit may have multiple physical exit edges (a
// source break often lowers to its own real jump block). Absorb only
// exclusively header-dominated acyclic singleton exit corridors up to
// their common actual postdominator. The expanded region must have no
// outside entries except its original header and no other exit target.
func typedIRReadableDiscoverLoops(q *typedIRReadableCFG,dom,post *typedIRReadableAncestors,entry IRBlockID,sccOwner []int,groups [][]IRBlockID)([]*typedIRReadableLoop,[]int){
 if post==nil{return nil,nil}
 owner:=append([]int(nil),sccOwner...)
 loops:=make([]*typedIRReadableLoop,len(groups))
 cyclic:=make([]bool,len(groups))
 for component,members:=range groups[1:]{
  component++
  cyclic[component]=len(members)>1
  if len(members)==1{
   for _,to:=range q.successors[members[0]]{if to==members[0]{cyclic[component]=true}}
  }
 }
 for component,members:=range groups[1:]{
  component++
  if !cyclic[component]{continue}
  loop:=&typedIRReadableLoop{component:component,members:append([]IRBlockID(nil),members...)}
  if sccOwner[entry]==component{loop.header=entry}
  var outgoing []IRBlockID
  for _,id:=range members{
   if id==q.exit{return nil,nil}
   for _,pred:=range q.predecessors[id]{
    if sccOwner[pred]!=component{
     if loop.header!=0&&loop.header!=id{return nil,nil}
     loop.header=id
    }
   }
   for _,to:=range q.successors[id]{
    if sccOwner[to]!=component{outgoing=append(outgoing,to)}
   }
  }
  if loop.header==0||len(outgoing)==0{return nil,nil}
  join:=outgoing[0]
  for _,to:=range outgoing[1:]{join=post.lca(join,to);if join==0{return nil,nil}}
  if join==0||join==q.exit||sccOwner[join]==component{return nil,nil}
  loop.exit=join
  // Queue real corridor blocks only; no synthetic physical IR and
  // no traversal across the common continuation or another SCC.
  queue:=append([]IRBlockID(nil),outgoing...)
  for cursor:=0;cursor<len(queue);cursor++{
   id:=queue[cursor]
   if id==join{continue}
   if id==0||id==q.exit||int(id)>=len(sccOwner){return nil,nil}
   original:=sccOwner[id]
   if original==0||cyclic[original]||
    dom.lca(loop.header,id)!=loop.header||post.lca(join,id)!=join{return nil,nil}
   if owner[id]==component{continue}
   if owner[id]!=original{return nil,nil} // another expanded region owns it
   owner[id]=component
   loop.members=append(loop.members,id)
   queue=append(queue,q.successors[id]...)
  }
  for _,id:=range loop.members{
   if dom.lca(loop.header,id)!=loop.header{return nil,nil}
   if id!=loop.header{
    for _,pred:=range q.predecessors[id]{if owner[pred]!=component{return nil,nil}}
   }
   for _,to:=range q.successors[id]{
    if owner[to]!=component&&to!=loop.exit{return nil,nil}
   }
  }
  loops[component]=loop
 }
 // A later region must never claim an earlier region's continuation.
 for _,loop:=range loops{
  if loop==nil{continue}
  if owner[loop.exit]!=sccOwner[loop.exit]{return nil,nil}
 }
 return loops,owner
}

// Each projected node has a distinct analysis ID. Physical, contracted
// loop, and edge-action terminal nodes are explicit and never confused.
type typedIRReadableLoopProjection struct{
 graph *typedIRReadableRegionGraph
 physical map[IRBlockID]IRBlockID // original actual node -> analysis node
}
func newTypedIRReadableLoopProjection()*typedIRReadableLoopProjection{
 return &typedIRReadableLoopProjection{
  graph:&typedIRReadableRegionGraph{
   cfg:&typedIRReadableCFG{successors:[][]IRBlockID{nil},predecessors:[][]IRBlockID{nil}},
   nodes:[]typedIRReadableRegionNode{{}},
  },
  physical:make(map[IRBlockID]IRBlockID),
 }
}
func(p *typedIRReadableLoopProjection)add(node typedIRReadableRegionNode)IRBlockID{
 id:=IRBlockID(len(p.graph.nodes))
 p.graph.nodes=append(p.graph.nodes,node)
 p.graph.cfg.successors=append(p.graph.cfg.successors,nil)
 p.graph.cfg.predecessors=append(p.graph.cfg.predecessors,nil)
 return id
}
func(p *typedIRReadableLoopProjection)edge(from,to IRBlockID)bool{
 if from==0||to==0||int(from)>=len(p.graph.nodes)||int(to)>=len(p.graph.nodes){return false}
 p.graph.cfg.successors[from]=append(p.graph.cfg.successors[from],to)
 p.graph.cfg.predecessors[to]=append(p.graph.cfg.predecessors[to],from)
 return true
}

func typedIRReadableCutLoop(fn *IRFunction,q *typedIRReadableCFG,owner []int,loop *typedIRReadableLoop)*typedIRReadableLoopProjection{
 p:=newTypedIRReadableLoopProjection()
 p.graph.cutBody=true
 for _,id:=range loop.members{
  p.physical[id]=p.add(typedIRReadableActualRegionNode(fn.Blocks[id]))
 }
 p.graph.entry=p.physical[loop.header]
 var actions []IRBlockID
 for _,id:=range loop.members{
  for ordinal,to:=range q.successors[id]{
   target:=p.physical[to]
   var kind typedIRReadableRegionEventKind
   if owner[to]!=loop.component{
    if to!=loop.exit{return nil}
    kind=typedIRReadableRegionBreak
   }else if to==loop.header{
    kind=typedIRReadableRegionContinue
   }
   if kind!=0{
    target=p.add(typedIRReadableRegionNode{
     event:typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal},
     terminal:true,
    })
    actions=append(actions,target)
   }
   if !p.edge(p.physical[id],target){return nil}
  }
 }
 if len(actions)==0{return nil}
 p.graph.cfg.exit=p.add(typedIRReadableRegionNode{})
 for _,id:=range actions{if !p.edge(id,p.graph.cfg.exit){return nil}}
 if !typedIRReadableTopological(p.graph.cfg,p.graph.entry){return nil}
 return p
}

// A unique actual backedge jump block is a structural latch. When the
// direct cut-body proof cannot express shared fallthrough before it,
// model each incoming actual edge as a distinct labeled body escape.
// The real latch remains one physical block, executed after that body.
func typedIRReadableTryLatchBody(fn *IRFunction,q *typedIRReadableCFG,owner []int,loop *typedIRReadableLoop)bool{
 var latch IRBlockID
 for _,id:=range loop.members{
  for _,to:=range q.successors[id]{
   if to==loop.header{
    if latch!=0{return false}
    latch=id
   }
  }
 }
 if latch==0||latch==loop.header||fn.Blocks[latch].Term.Kind!=IRJump||
  len(q.successors[latch])!=1||q.successors[latch][0]!=loop.header{return false}
 p:=newTypedIRReadableLoopProjection()
 p.graph.cutBody=true
 p.graph.latchBody=true
 for _,id:=range loop.members{
  if id!=latch{p.physical[id]=p.add(typedIRReadableActualRegionNode(fn.Blocks[id]))}
 }
 p.graph.entry=p.physical[loop.header]
 var actions []IRBlockID
 for _,id:=range loop.members{
  if id==latch{continue}
  for ordinal,to:=range q.successors[id]{
   target:=p.physical[to]
   var kind typedIRReadableRegionEventKind
   var label IRBlockID
   if to==latch{
    kind=typedIRReadableRegionBodyExit
    label=loop.header
   }else if owner[to]!=loop.component{
    if to!=loop.exit{return false}
    kind=typedIRReadableRegionBreak
    label=loop.header
   }else if to==loop.header{return false}
   if kind!=0{
    target=p.add(typedIRReadableRegionNode{
     event:typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal,label:label},
     terminal:true,
    })
    actions=append(actions,target)
   }
   if !p.edge(p.physical[id],target){return false}
  }
 }
 if len(actions)==0{return false}
 p.graph.cfg.exit=p.add(typedIRReadableRegionNode{})
 for _,id:=range actions{if !p.edge(id,p.graph.cfg.exit){return false}}
 if !typedIRReadableTopological(p.graph.cfg,p.graph.entry){return false}
 post:=typedIRReadableAncestorTree(p.graph.cfg,true)
 if post==nil{return false}
 body:=typedIRReadableBuildRegionGraph(p.graph,post)
 if !typedIRReadableValidateRegionGraph(p.graph,post,body){return false}
 events:=[]typedIRReadableRegionEvent{{kind:typedIRReadableRegionBody,block:loop.header}}
 events=append(events,body.events...)
 events=append(events,
  typedIRReadableRegionEvent{kind:typedIRReadableRegionBodyEnd,block:loop.header},
  typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:latch},
  typedIRReadableRegionEvent{kind:typedIRReadableRegionContinue,block:latch,target:loop.header})
 loop.latch=latch
 loop.bodyPlan=body
 loop.projection=p
 loop.plan=&typedIRReadableRegionPlan{events:events}
 return true
}

func typedIRReadableContractLoops(fn *IRFunction,q *typedIRReadableCFG,owner []int,loops []*typedIRReadableLoop)*typedIRReadableLoopProjection{
 p:=newTypedIRReadableLoopProjection()
 for _,block:=range fn.Blocks[1:]{
  loop:=loops[owner[block.ID]]
  if loop==nil{
   p.physical[block.ID]=p.add(typedIRReadableActualRegionNode(block))
  }else if block.ID==loop.header{
   open:=typedIRReadableRegionEvent{kind:typedIRReadableRegionLoop,block:loop.header}
   if loop.latch!=0{open.label=loop.header}
   events:=[]typedIRReadableRegionEvent{open}
   events=append(events,loop.plan.events...)
   events=append(events,typedIRReadableRegionEvent{kind:typedIRReadableRegionLoopEnd,block:loop.header})
   p.physical[loop.header]=p.add(typedIRReadableRegionNode{expanded:events,loopHeader:loop.header})
  }
 }
 p.graph.entry=p.physical[fn.Entry]
 p.graph.cfg.exit=p.add(typedIRReadableRegionNode{})
 for _,block:=range fn.Blocks[1:]{
  id:=p.physical[block.ID]
  if id==0{continue}
  loop:=loops[owner[block.ID]]
  targets:=q.successors[block.ID]
  if loop!=nil{targets=[]IRBlockID{loop.exit}}
  for _,to:=range targets{
   target:=p.physical[to]
   if to==q.exit{target=p.graph.cfg.exit}
   if !p.edge(id,target){return nil}
  }
 }
 if !typedIRReadableTopological(p.graph.cfg,p.graph.entry){return nil}
 return p
}

func typedIRReadableSameActualNode(block IRBlock,node typedIRReadableRegionNode)bool{
 want:=typedIRReadableActualRegionNode(block)
 return node.event==want.event&&node.branch==want.branch&&node.terminal==want.terminal&&
  node.loopHeader==0&&len(node.expanded)==0
}

// Sentinel and exit are analysis-only. Verify the projected graph's
// inverse edge inventory independently as well as its explicit node role.
func typedIRReadableProjectionEnvelope(p *typedIRReadableLoopProjection)bool{
 if p==nil||p.graph==nil||p.graph.cfg==nil{return false}
 g:=p.graph
 n:=len(g.nodes)
 if n<3||len(g.cfg.successors)!=n||len(g.cfg.predecessors)!=n||g.cfg.exit!=IRBlockID(n-1)||
  g.entry==0||g.entry==g.cfg.exit||int(g.entry)>=n{return false}
 blank:=func(node typedIRReadableRegionNode)bool{
  return node.event==(typedIRReadableRegionEvent{})&&len(node.expanded)==0&&node.branch==0&&!node.terminal&&node.loopHeader==0
 }
 if !blank(g.nodes[0])||!blank(g.nodes[g.cfg.exit])||
  len(g.cfg.successors[0])!=0||len(g.cfg.predecessors[0])!=0||len(g.cfg.successors[g.cfg.exit])!=0{return false}
 inverse:=make([][]IRBlockID,n)
 for from,targets:=range g.cfg.successors{
  for _,to:=range targets{
   if to==0||int(to)>=n{return false}
   inverse[to]=append(inverse[to],IRBlockID(from))
  }
 }
 // The edge builder's append order may differ from ascending projected
 // source ID (actions come after bodies). Compare exact multiplicities.
 for id,want:=range inverse{
  actual:=g.cfg.predecessors[id]
  if len(actual)!=len(want){return false}
  if len(want)==0{continue}
  if len(want)==1{if actual[0]!=want[0]{return false};continue}
  counts:=make(map[IRBlockID]int,len(want))
  for _,from:=range want{counts[from]++}
  for _,from:=range actual{if counts[from]==0{return false};counts[from]--}
 }
 return true
}

// Independent projection custody: every actual physical node and
// original successor edge maps exactly once. Every cut action terminal
// belongs to a unique original edge and may not own a physical block.
// Every contracted loop contains the already verified body expansion.
func typedIRReadableVerifyLoopProjections(fn *IRFunction,q *typedIRReadableCFG,owner []int,loops []*typedIRReadableLoop,outer *typedIRReadableLoopProjection)bool{
 if !typedIRReadableActualEdges(fn,q)||!typedIRReadableProjectionEnvelope(outer)||
  outer.graph.cutBody||outer.graph.ancestorEscapes||outer.graph.entry!=outer.physical[fn.Entry]{return false}
 seen:=make([]bool,len(fn.Blocks))
 count:=0
 edges:=0
 mark:=func(id IRBlockID)bool{
  if id==0||int(id)>=len(seen)||seen[id]{return false}
  seen[id]=true;count++;edges+=len(q.successors[id]);return true
 }
 outerNodes:=0
 for id:=IRBlockID(1);int(id)<len(fn.Blocks);id++{
  block:=fn.Blocks[id]
  loop:=loops[owner[id]]
  physical:=outer.physical[id]
  if loop==nil{
   if physical==0||int(physical)>=len(outer.graph.nodes)||!mark(id)||!typedIRReadableSameActualNode(block,outer.graph.nodes[physical]){return false}
   targets:=outer.graph.cfg.successors[physical]
   if len(targets)!=len(q.successors[id]){return false}
   for ordinal,to:=range q.successors[id]{
    want:=outer.physical[to]
    if to==q.exit{want=outer.graph.cfg.exit}
    if want==0||targets[ordinal]!=want{return false}
   }
   outerNodes++
  }else if id==loop.header{
   if physical==0||int(physical)>=len(outer.graph.nodes){return false}
   node:=outer.graph.nodes[physical]
   open:=typedIRReadableRegionEvent{kind:typedIRReadableRegionLoop,block:id}
   if loop.latch!=0{open.label=id}
   if node.loopHeader!=id||node.event!=(typedIRReadableRegionEvent{})||node.terminal||node.branch!=0||
    len(node.expanded)!=len(loop.plan.events)+2||
    node.expanded[0]!=open||
    node.expanded[len(node.expanded)-1]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionLoopEnd,block:id}){return false}
   for i,event:=range loop.plan.events{if node.expanded[i+1]!=event{return false}}
   targets:=outer.graph.cfg.successors[physical]
   if len(targets)!=1||targets[0]!=outer.physical[loop.exit]||targets[0]==0{return false}
   outerNodes++
  }else if physical!=0{return false}
 }
 if len(outer.physical)!=outerNodes||len(outer.graph.nodes)!=outerNodes+2{return false}
 for _,loop:=range loops{
  if loop==nil{continue}
  p:=loop.projection
  actions:=make(map[IRBlockID]bool)
  if !typedIRReadableProjectionEnvelope(p)||!p.graph.cutBody||p.graph.ancestorEscapes||p.graph.entry!=p.physical[loop.header]{return false}
  memberCount:=len(loop.members)
  if loop.latch!=0{
   latch:=loop.latch
   if !p.graph.latchBody||loop.bodyPlan==nil||latch==loop.header||int(latch)>=len(fn.Blocks)||
    owner[latch]!=loop.component||p.physical[latch]!=0||fn.Blocks[latch].Term.Kind!=IRJump||
    len(q.successors[latch])!=1||q.successors[latch][0]!=loop.header||!mark(latch){return false}
   countBackedges:=0
   for _,id:=range loop.members{
    for _,to:=range q.successors[id]{
     if to==loop.header{if id!=latch{return false};countBackedges++}
    }
   }
   if countBackedges!=1{return false}
   post:=typedIRReadableAncestorTree(p.graph.cfg,true)
   if post==nil||!typedIRReadableValidateRegionGraph(p.graph,post,loop.bodyPlan){return false}
   events:=loop.plan.events
   n:=len(events)
   if n!=len(loop.bodyPlan.events)+4||
    events[0]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBody,block:loop.header})||
    events[n-3]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBodyEnd,block:loop.header})||
    events[n-2]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:latch})||
    events[n-1]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionContinue,block:latch,target:loop.header}){return false}
   for i,event:=range loop.bodyPlan.events{if events[i+1]!=event{return false}}
   memberCount--
  }else if p.graph.latchBody||loop.bodyPlan!=nil{return false}
  if len(p.physical)!=memberCount{return false}
  for _,id:=range loop.members{
   if id==loop.latch{continue}
   physical:=p.physical[id]
   if owner[id]!=loop.component||physical==0||int(physical)>=len(p.graph.nodes)||
    !mark(id)||!typedIRReadableSameActualNode(fn.Blocks[id],p.graph.nodes[physical]){return false}
   targets:=p.graph.cfg.successors[physical]
   if len(targets)!=len(q.successors[id]){return false}
   for ordinal,to:=range q.successors[id]{
    target:=targets[ordinal]
    var kind typedIRReadableRegionEventKind
    var label IRBlockID
    if loop.latch!=0&&to==loop.latch{
     kind=typedIRReadableRegionBodyExit
     label=loop.header
    }else if owner[to]!=loop.component{
     if to!=loop.exit{return false}
     kind=typedIRReadableRegionBreak
     if loop.latch!=0{label=loop.header}
    }else if to==loop.header{
     if loop.latch!=0{return false}
     kind=typedIRReadableRegionContinue
    }
    if kind==0{
     if target!=p.physical[to]||target==0{return false}
     continue
    }
    if target==0||int(target)>=len(p.graph.nodes)||actions[target]{return false}
    actions[target]=true
    action:=p.graph.nodes[target]
    next:=p.graph.cfg.successors[target]
    if action.event!=(typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal,label:label})||
     !action.terminal||action.branch!=0||action.loopHeader!=0||len(action.expanded)!=0||
     len(next)!=1||next[0]!=p.graph.cfg.exit||len(p.graph.cfg.predecessors[target])!=1||
     p.graph.cfg.predecessors[target][0]!=physical{return false}
   }
  }
  if len(p.graph.nodes)!=memberCount+len(actions)+2{return false}
 }
 wantEdges:=0
 for _,targets:=range q.successors{wantEdges+=len(targets)}
 return count==len(fn.Blocks)-1&&edges==wantEdges
}

func typedIRReadableLoopRegions(p *IRProgram,fn *IRFunction,q *typedIRReadableCFG,slots map[IRSymbolID]bool,ownership *typedIRReadableModulePlan)*typedIRReadableRegionPlan{
 rpo:=typedIRReadableRPO(q,fn.Entry)
 if rpo==nil{return nil}
 dom:=typedIRReadableCyclicDominators(q,rpo)
 if dom==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots,ownership){return nil}
 owner,groups:=typedIRReadableSCCs(q,rpo)
 if owner==nil{return nil}
 post:=typedIRReadableCyclicPostdominators(q)
 loops,owner:=typedIRReadableDiscoverLoops(q,dom,post,fn.Entry,owner,groups)
 if loops==nil{return nil}
 count:=0
 for _,loop:=range loops{
  if loop==nil{continue}
  count++
  loop.projection=typedIRReadableCutLoop(fn,q,owner,loop)
  if loop.projection==nil{return typedIRReadableNestedRegions(p,fn,q,dom,post,groups,loops,owner)}
  graph:=loop.projection.graph
  post:=typedIRReadableAncestorTree(graph.cfg,true)
  if post==nil{return nil}
  loop.plan=typedIRReadableBuildRegionGraph(graph,post)
  if !typedIRReadableValidateRegionGraph(graph,post,loop.plan)&&!typedIRReadableTryLatchBody(fn,q,owner,loop){return nil}
 }
 if count==0{return nil}
 outer:=typedIRReadableContractLoops(fn,q,owner,loops)
 if outer==nil||!typedIRReadableVerifyLoopProjections(fn,q,owner,loops,outer){return nil}
 outerPost:=typedIRReadableAncestorTree(outer.graph.cfg,true)
 if outerPost==nil{return nil}
 result:=typedIRReadableBuildRegionGraph(outer.graph,outerPost)
 if !typedIRReadableValidateRegionGraph(outer.graph,outerPost,result){return nil}
 result.dominators=dom
 return result
}
