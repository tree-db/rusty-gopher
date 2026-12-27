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
func typedIRReadableCyclicDominators(q *typedIRReadableCFG,rpo []IRBlockID)*typedIRReadableAncestors{
 if len(rpo)!=len(q.successors)-1{return nil}
 n:=len(q.successors)
 index:=make([]int,n)
 for i,id:=range rpo{index[id]=i}
 parent:=make([]IRBlockID,n)
 root:=rpo[0]
 parent[root]=root
 intersect:=func(x,y IRBlockID)IRBlockID{
  if x==0||y==0||parent[x]==0||parent[y]==0{return 0}
  for x!=y{
   if index[x]>index[y]{x=parent[x]}else if index[y]>index[x]{y=parent[y]}else{return 0}
   if x==0||y==0{return 0}
  }
  return x
 }
 immediate:=func(id IRBlockID)IRBlockID{
  var result IRBlockID
  for _,pred:=range q.predecessors[id]{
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
}

// Single actual entry, dominating header and one external exit target.
// Disjoint SCCs can be composed in the outer DAG. A nested SCC whose
// inner cycle remains after cutting the header edges is not admitted.
func typedIRReadableDiscoverLoops(q *typedIRReadableCFG,dom *typedIRReadableAncestors,entry IRBlockID,owner []int,groups [][]IRBlockID)[]*typedIRReadableLoop{
 loops:=make([]*typedIRReadableLoop,len(groups))
 for component,members:=range groups[1:]{
  component++
  cyclic:=len(members)>1
  if len(members)==1{
   for _,to:=range q.successors[members[0]]{if to==members[0]{cyclic=true}}
  }
  if !cyclic{continue}
  loop:=&typedIRReadableLoop{component:component,members:members}
  if owner[entry]==component{loop.header=entry}
  for _,id:=range members{
   if id==q.exit{return nil}
   for _,pred:=range q.predecessors[id]{
    if owner[pred]!=component{
     if loop.header!=0&&loop.header!=id{return nil}
     loop.header=id
    }
   }
   for _,to:=range q.successors[id]{
    if owner[to]!=component{
     if loop.exit!=0&&loop.exit!=to{return nil}
     loop.exit=to
    }
   }
  }
  if loop.header==0||loop.exit==0||loop.exit==q.exit{return nil}
  for _,id:=range members{if dom.lca(loop.header,id)!=loop.header{return nil}}
  loops[component]=loop
 }
 return loops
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

func typedIRReadableContractLoops(fn *IRFunction,q *typedIRReadableCFG,owner []int,loops []*typedIRReadableLoop)*typedIRReadableLoopProjection{
 p:=newTypedIRReadableLoopProjection()
 for _,block:=range fn.Blocks[1:]{
  loop:=loops[owner[block.ID]]
  if loop==nil{
   p.physical[block.ID]=p.add(typedIRReadableActualRegionNode(block))
  }else if block.ID==loop.header{
   events:=[]typedIRReadableRegionEvent{{kind:typedIRReadableRegionLoop,block:loop.header}}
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
  outer.graph.entry!=outer.physical[fn.Entry]{return false}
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
   if node.loopHeader!=id||node.event!=(typedIRReadableRegionEvent{})||node.terminal||node.branch!=0||
    len(node.expanded)!=len(loop.plan.events)+2||
    node.expanded[0]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionLoop,block:id})||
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
  if !typedIRReadableProjectionEnvelope(p)||len(p.physical)!=len(loop.members)||p.graph.entry!=p.physical[loop.header]{return false}
  for _,id:=range loop.members{
   physical:=p.physical[id]
   if owner[id]!=loop.component||physical==0||int(physical)>=len(p.graph.nodes)||
    !mark(id)||!typedIRReadableSameActualNode(fn.Blocks[id],p.graph.nodes[physical]){return false}
   targets:=p.graph.cfg.successors[physical]
   if len(targets)!=len(q.successors[id]){return false}
   for ordinal,to:=range q.successors[id]{
    target:=targets[ordinal]
    var kind typedIRReadableRegionEventKind
    if owner[to]!=loop.component{
     if to!=loop.exit{return false}
     kind=typedIRReadableRegionBreak
    }else if to==loop.header{kind=typedIRReadableRegionContinue}
    if kind==0{
     if target!=p.physical[to]||target==0{return false}
     continue
    }
    if target==0||int(target)>=len(p.graph.nodes)||actions[target]{return false}
    actions[target]=true
    action:=p.graph.nodes[target]
    next:=p.graph.cfg.successors[target]
    if action.event!=(typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal})||
     !action.terminal||action.branch!=0||action.loopHeader!=0||len(action.expanded)!=0||
     len(next)!=1||next[0]!=p.graph.cfg.exit||len(p.graph.cfg.predecessors[target])!=1||
     p.graph.cfg.predecessors[target][0]!=physical{return false}
   }
  }
  if len(p.graph.nodes)!=len(loop.members)+len(actions)+2{return false}
 }
 wantEdges:=0
 for _,targets:=range q.successors{wantEdges+=len(targets)}
 return count==len(fn.Blocks)-1&&edges==wantEdges
}

func typedIRReadableLoopRegions(p *IRProgram,fn *IRFunction,q *typedIRReadableCFG,slots map[IRSymbolID]bool)*typedIRReadableRegionPlan{
 rpo:=typedIRReadableRPO(q,fn.Entry)
 if rpo==nil{return nil}
 dom:=typedIRReadableCyclicDominators(q,rpo)
 if dom==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots){return nil}
 owner,groups:=typedIRReadableSCCs(q,rpo)
 if owner==nil{return nil}
 loops:=typedIRReadableDiscoverLoops(q,dom,fn.Entry,owner,groups)
 if loops==nil{return nil}
 count:=0
 for _,loop:=range loops{
  if loop==nil{continue}
  count++
  loop.projection=typedIRReadableCutLoop(fn,q,owner,loop)
  if loop.projection==nil{return nil}
  graph:=loop.projection.graph
  post:=typedIRReadableAncestorTree(graph.cfg,true)
  if post==nil{return nil}
  loop.plan=typedIRReadableBuildRegionGraph(graph,post)
  if !typedIRReadableValidateRegionGraph(graph,post,loop.plan){return nil}
 }
 if count==0{return nil}
 outer:=typedIRReadableContractLoops(fn,q,owner,loops)
 if outer==nil||!typedIRReadableVerifyLoopProjections(fn,q,owner,loops,outer){return nil}
 post:=typedIRReadableAncestorTree(outer.graph.cfg,true)
 if post==nil{return nil}
 result:=typedIRReadableBuildRegionGraph(outer.graph,post)
 if !typedIRReadableValidateRegionGraph(outer.graph,post,result){return nil}
 return result
}
