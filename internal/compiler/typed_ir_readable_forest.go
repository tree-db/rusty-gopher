package compiler

import (
 "go/ast"
 "sort"
)

// Natural-loop cores are derived solely from actual dominance backedges.
// Child contraction is an analysis node, never a new physical IR block.
type typedIRReadableForestLoop struct{
 header,parent,exit IRBlockID
 core map[IRBlockID]bool
 members []IRBlockID // directly owned actual physical blocks
 children []IRBlockID
 projection *typedIRReadableLoopProjection
 plan *typedIRReadableRegionPlan
 latch IRBlockID // actual direct-owned unique backedge block, optional
 bodyPlan *typedIRReadableRegionPlan
}

type typedIRReadableForest struct{
 loops map[IRBlockID]*typedIRReadableForestLoop
 order []IRBlockID // smallest actual core first
 owner []IRBlockID // nearest physical owner, zero outside loops
 outside []IRBlockID
 roots []IRBlockID
}

// Reuse the whole-physical-CFG work bound. An unusually complex forest
// may retain the dispatcher, never reject an otherwise valid program.
func typedIRReadableForestSpend(work *uint64)bool{
 if *work==0{return false}
 *work=*work-1
 return true
}

func typedIRReadableNaturalForest(fn *IRFunction,q *typedIRReadableCFG,dom,post *typedIRReadableAncestors,
 groups [][]IRBlockID,outer []*typedIRReadableLoop,outerOwner []int,work *uint64)*typedIRReadableForest{
 if fn==nil||q==nil||dom==nil||post==nil||work==nil{return nil}
 // Initial nested scope excludes named transfers; the original flat
 // solver remains available for previously supported named controls.
 labeled:=false
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if branch,ok:=n.(*ast.BranchStmt);ok&&branch.Label!=nil{labeled=true}
  return !labeled
 })
 if labeled{return nil}
 f:=&typedIRReadableForest{loops:make(map[IRBlockID]*typedIRReadableForestLoop),owner:make([]IRBlockID,len(q.successors))}
 cut:=&typedIRReadableCFG{exit:q.exit,successors:make([][]IRBlockID,len(q.successors)),predecessors:make([][]IRBlockID,len(q.successors))}
 back:=make(map[IRBlockID][]IRBlockID)
 for from:=IRBlockID(1);int(from)<len(q.successors);from++{
  for _,to:=range q.successors[from]{
   if !typedIRReadableForestSpend(work){return nil}
   target:=to
   if dom.lca(from,to)==to{
    back[to]=append(back[to],from)
    // Replace only the analysis edge with the common sink so that
    // full DAG census includes physical backedge source blocks.
    target=q.exit
   }
   cut.successors[from]=append(cut.successors[from],target)
   cut.predecessors[target]=append(cut.predecessors[target],from)
  }
 }
 if !typedIRReadableTopological(cut,fn.Entry){return nil}
 for h:=IRBlockID(1);h<q.exit;h++{
  sources:=back[h]
  if len(sources)==0{continue}
  loop:=&typedIRReadableForestLoop{header:h,core:map[IRBlockID]bool{h:true}}
  queue:=append([]IRBlockID(nil),sources...)
  for i:=0;i<len(queue);i++{
   if !typedIRReadableForestSpend(work){return nil}
   id:=queue[i]
   if loop.core[id]{continue}
   if id==0||id==q.exit||dom.lca(h,id)!=h{return nil}
   loop.core[id]=true
   queue=append(queue,q.predecessors[id]...)
  }
  f.loops[h]=loop
  f.order=append(f.order,h)
 }
 // A deterministic membership chain proves strict containment, without
 // comparing every unrelated pair of loop sets.
 sort.Slice(f.order,func(i,j int)bool{
  a,b:=f.loops[f.order[i]],f.loops[f.order[j]]
  if len(a.core)!=len(b.core){return len(a.core)<len(b.core)}
  return a.header<b.header
 })
 chains:=make([][]IRBlockID,len(q.successors))
 for _,h:=range f.order{
  for id:=range f.loops[h].core{
   if !typedIRReadableForestSpend(work){return nil}
   chains[id]=append(chains[id],h)
  }
 }
 nested:=false
 for _,h:=range f.order{
  loop:=f.loops[h]
  chain:=chains[h]
  if len(chain)==0||chain[0]!=h{return nil}
  if len(chain)>1{
   loop.parent=chain[1]
   parent:=f.loops[loop.parent]
   if len(parent.core)<=len(loop.core){return nil}
   parent.children=append(parent.children,h)
   nested=true
  }else{f.roots=append(f.roots,h)}
 }
 if !nested{return nil}
 for id,chain:=range chains{
  if len(chain)==0{continue}
  f.owner[id]=chain[0]
  for i,h:=range chain{
   if !typedIRReadableForestSpend(work){return nil}
   var want IRBlockID
   if i+1<len(chain){want=chain[i+1]}
   if f.loops[h].parent!=want{return nil}
  }
 }
 // The top-level natural core must be exactly its previously verified
 // actual SCC; only its established exclusive exit corridors are added.
 roots:=make(map[IRBlockID]bool)
 for component,loop:=range outer{
  if loop==nil{continue}
  root:=f.loops[loop.header]
  if root==nil||root.parent!=0||len(root.core)!=len(groups[component]){return nil}
  for _,id:=range groups[component]{if !typedIRReadableForestSpend(work)||!root.core[id]{return nil}}
  root.exit=loop.exit
  roots[root.header]=true
  for _,id:=range loop.members{
   if !typedIRReadableForestSpend(work)||outerOwner[id]!=component{return nil}
   if !root.core[id]{
    if f.owner[id]!=0{return nil}
    f.owner[id]=root.header
   }
  }
 }
 if len(roots)!=len(f.roots){return nil}
 for _,h:=range f.roots{if !roots[h]{return nil}}
 // Child exits are real, parent-local common continuations. A dedicated
 // source break block can be an exclusive dominated corridor, not a
 // second independent exit. Never absorb a sibling or ancestor region.
 for _,h:=range f.order{
  loop:=f.loops[h]
  if loop.parent==0{continue}
  var outgoing []IRBlockID
  for id:=range loop.core{
   for _,to:=range q.successors[id]{
    if !typedIRReadableForestSpend(work){return nil}
    if !loop.core[to]{outgoing=append(outgoing,to)}
   }
  }
  if len(outgoing)==0{return nil}
  join:=outgoing[0]
  for _,to:=range outgoing[1:]{join=post.lca(join,to);if join==0{return nil}}
  parent:=f.loops[loop.parent]
  // A child may not exit directly to a parent header, physical
  // backedge block, another child, or outside the parent's natural core.
  if join==0||join==q.exit||join==parent.header||!parent.core[join]||f.owner[join]!=parent.header{return nil}
  for _,to:=range q.successors[join]{if to==parent.header{return nil}}
  loop.exit=join
  queue:=append([]IRBlockID(nil),outgoing...)
  for i:=0;i<len(queue);i++{
   if !typedIRReadableForestSpend(work){return nil}
   id:=queue[i]
   if id==join{continue}
   if id==0||id==q.exit||!parent.core[id]||dom.lca(h,id)!=h||post.lca(join,id)!=join{return nil}
   if f.owner[id]==h{continue}
   if f.owner[id]!=parent.header||id==parent.header{return nil}
   for _,to:=range q.successors[id]{if to==parent.header{return nil}}
   f.owner[id]=h
   queue=append(queue,q.successors[id]...)
  }
 }
 // Every loop has a concrete continuation outside its own nearest
 // ownership and a direct header. No later corridor may consume it.
 for _,h:=range f.order{
  loop:=f.loops[h]
  if f.owner[h]!=h||loop.exit==0||!typedIRReadableForestContinuation(f,loop){return nil}
 }
 for id:=IRBlockID(1);id<q.exit;id++{
  if !typedIRReadableForestSpend(work){return nil}
  h:=f.owner[id]
  if h==0{f.outside=append(f.outside,id)}else{f.loops[h].members=append(f.loops[h].members,id)}
 }
 return f
}

func typedIRReadableForestContinuation(f *typedIRReadableForest,loop *typedIRReadableForestLoop)bool{
 if f.owner[loop.exit]==loop.parent{return true}
 // Existing top-level disjoint SCCs may have the next root header as a
 // continuation. Nested children still require direct parent ownership.
 next:=f.loops[loop.exit]
 return loop.parent==0&&next!=nil&&next.parent==0&&f.owner[loop.exit]==loop.exit
}

func typedIRReadableForestLatch(fn *IRFunction,q *typedIRReadableCFG,f *typedIRReadableForest,loop *typedIRReadableForestLoop,work *uint64)IRBlockID{
 var latch IRBlockID
 for _,pred:=range q.predecessors[loop.header]{
  if !typedIRReadableForestSpend(work){return 0}
  if f.owner[pred]!=loop.header{continue}
  if latch!=0{return 0}
  latch=pred
 }
 if latch==0||latch==loop.header||int(latch)>=len(fn.Blocks)||fn.Blocks[latch].Term.Kind!=IRJump||
  len(q.successors[latch])!=1||q.successors[latch][0]!=loop.header{return 0}
 // A child's normal continuation remains a direct physical parent
 // block, never an invented edge action to an extracted latch.
 for _,child:=range loop.children{
  if !typedIRReadableForestSpend(work)||f.loops[child].exit==latch{return 0}
 }
 return latch
}

func typedIRReadableForestExpansion(loop *typedIRReadableForestLoop)[]typedIRReadableRegionEvent{
 open:=typedIRReadableRegionEvent{kind:typedIRReadableRegionLoop,block:loop.header}
 if loop.latch!=0{open.label=loop.header}
 events:=[]typedIRReadableRegionEvent{open}
 events=append(events,loop.plan.events...)
 return append(events,typedIRReadableRegionEvent{kind:typedIRReadableRegionLoopEnd,block:loop.header})
}

func typedIRReadableProjectForest(fn *IRFunction,q *typedIRReadableCFG,f *typedIRReadableForest,h IRBlockID,work *uint64)*typedIRReadableLoopProjection{
 p:=newTypedIRReadableLoopProjection()
 members,children,entry:=f.outside,f.roots,fn.Entry
 var exit,latch IRBlockID
 if h!=0{
  loop:=f.loops[h]
  members,children,entry,exit=loop.members,loop.children,h,loop.exit
  latch=loop.latch
  p.graph.cutBody=true
  p.graph.latchBody=latch!=0
 }
 for _,id:=range members{if id!=latch{p.physical[id]=p.add(typedIRReadableActualRegionNode(fn.Blocks[id]))}}
 for _,child:=range children{
  loop:=f.loops[child]
  if loop==nil||loop.plan==nil||uint64(len(loop.plan.events))>*work{return nil}
  *work-=uint64(len(loop.plan.events))
  p.physical[child]=p.add(typedIRReadableRegionNode{expanded:typedIRReadableForestExpansion(loop),loopHeader:child})
 }
 p.graph.entry=p.physical[entry]
 var actions []IRBlockID
 for _,id:=range members{
  if id==latch{continue}
  for ordinal,to:=range q.successors[id]{
   if !typedIRReadableForestSpend(work){return nil}
   var target IRBlockID
   var kind typedIRReadableRegionEventKind
   var label IRBlockID
   switch{
   case latch!=0&&to==latch:kind=typedIRReadableRegionBodyExit;label=h
   case h!=0&&to==h:
    if latch!=0{return nil}
    kind=typedIRReadableRegionContinue
   case h!=0&&to==exit:
    kind=typedIRReadableRegionBreak
    if latch!=0{label=h}
   case h==0&&to==q.exit:
    // Outer return edges target the sole analysis exit, created below.
    continue
   default:target=p.physical[to]
   }
   if kind!=0{
    target=p.add(typedIRReadableRegionNode{event:typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal,label:label},terminal:true})
    actions=append(actions,target)
   }
   if !p.edge(p.physical[id],target){return nil}
  }
 }
 for _,child:=range children{
  if !p.edge(p.physical[child],p.physical[f.loops[child].exit]){return nil}
 }
 p.graph.cfg.exit=p.add(typedIRReadableRegionNode{})
 for _,id:=range actions{if !p.edge(id,p.graph.cfg.exit){return nil}}
 if h==0{
  for _,id:=range members{
   if fn.Blocks[id].Term.Kind==IRReturn&&!p.edge(p.physical[id],p.graph.cfg.exit){return nil}
  }
 }else if len(actions)==0{return nil}
 if !typedIRReadableTopological(p.graph.cfg,p.graph.entry){return nil}
 return p
}

// Independent physical custody checks projected roles, exact original
// successor ordinals, action terminals and recursive child expansions.
// Synthetic child continuation edges never contribute original edges.
func typedIRReadableVerifyForest(fn *IRFunction,q *typedIRReadableCFG,f *typedIRReadableForest,
 outer *typedIRReadableLoopProjection,outerPlan *typedIRReadableRegionPlan,work *uint64)bool{
 if !typedIRReadableActualEdges(fn,q){return false}
 seen:=make([]bool,len(fn.Blocks))
 edges:=0
 for _,h:=range append(append([]IRBlockID(nil),f.order...),0){
  p,plan:=outer,outerPlan
  members,children,entry:=f.outside,f.roots,fn.Entry
  exit:=q.exit
  var latch IRBlockID
  memberCount:=len(members)
  if h!=0{
   loop:=f.loops[h]
   p,plan,members,children,entry,exit=loop.projection,loop.plan,loop.members,loop.children,h,loop.exit
   latch=loop.latch
   memberCount=len(members)
   if latch!=0{
    if !typedIRReadableForestSpend(work)||typedIRReadableForestLatch(fn,q,f,loop,work)!=latch||seen[latch]||loop.bodyPlan==nil||plan==nil{return false}
    seen[latch]=true
    edges+=len(q.successors[latch])
    memberCount--
    events:=plan.events
    n:=len(events)
    if n!=len(loop.bodyPlan.events)+4||
     events[0]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBody,block:h})||
     events[n-3]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBodyEnd,block:h})||
     events[n-2]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:latch})||
     events[n-1]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionContinue,block:latch,target:h}){return false}
    for i,event:=range loop.bodyPlan.events{
     if !typedIRReadableForestSpend(work)||events[i+1]!=event{return false}
    }
    plan=loop.bodyPlan
   }else if loop.bodyPlan!=nil{return false}
  }
  if !typedIRReadableProjectionEnvelope(p)||p.graph.cutBody!=(h!=0)||p.graph.latchBody!=(latch!=0)||
   p.graph.entry!=p.physical[entry]||len(p.physical)!=memberCount+len(children){return false}
  used:=make([]bool,len(p.graph.nodes))
  used[0],used[p.graph.cfg.exit]=true,true
  take:=func(id IRBlockID)bool{
   if id==0||int(id)>=len(used)||used[id]{return false}
   used[id]=true;return true
  }
  for _,id:=range members{
   if id==latch{if p.physical[id]!=0{return false};continue}
   if !typedIRReadableForestSpend(work)||id==0||int(id)>=len(seen)||seen[id]||f.owner[id]!=h{return false}
   seen[id]=true
   physical:=p.physical[id]
   if !take(physical)||!typedIRReadableSameActualNode(fn.Blocks[id],p.graph.nodes[physical]){return false}
   targets:=p.graph.cfg.successors[physical]
   if len(targets)!=len(q.successors[id]){return false}
   edges+=len(targets)
   for ordinal,to:=range q.successors[id]{
    if !typedIRReadableForestSpend(work){return false}
    actual:=targets[ordinal]
    var kind typedIRReadableRegionEventKind
    var label IRBlockID
    switch{
    case latch!=0&&to==latch:kind=typedIRReadableRegionBodyExit;label=h
    case h!=0&&to==h:
     if latch!=0{return false}
     kind=typedIRReadableRegionContinue
    case h!=0&&to==exit:
     kind=typedIRReadableRegionBreak
     if latch!=0{label=h}
    default:
     expected:=p.physical[to]
     if h==0&&to==q.exit{expected=p.graph.cfg.exit}
     if expected==0||actual!=expected{return false}
     continue
    }
    if !take(actual){return false}
    action:=p.graph.nodes[actual]
    if action.event!=(typedIRReadableRegionEvent{kind:kind,block:id,target:to,edge:ordinal,label:label})||
     !action.terminal||action.branch!=0||action.loopHeader!=0||len(action.expanded)!=0||
     len(p.graph.cfg.predecessors[actual])!=1||p.graph.cfg.predecessors[actual][0]!=physical||
     len(p.graph.cfg.successors[actual])!=1||p.graph.cfg.successors[actual][0]!=p.graph.cfg.exit{return false}
   }
  }
  for _,child:=range children{
   if !typedIRReadableForestSpend(work){return false}
   loop:=f.loops[child]
   physical:=p.physical[child]
   if loop==nil||loop.parent!=h||!take(physical)||loop.plan==nil{return false}
   node:=p.graph.nodes[physical]
   events:=node.expanded
   open:=typedIRReadableRegionEvent{kind:typedIRReadableRegionLoop,block:child}
   if loop.latch!=0{open.label=child}
   if node.event!=(typedIRReadableRegionEvent{})||node.loopHeader!=child||node.branch!=0||node.terminal||
    len(events)!=len(loop.plan.events)+2||
    events[0]!=open||
    events[len(events)-1]!=(typedIRReadableRegionEvent{kind:typedIRReadableRegionLoopEnd,block:child}){return false}
   for i,event:=range loop.plan.events{
    if !typedIRReadableForestSpend(work)||events[i+1]!=event{return false}
   }
   targets:=p.graph.cfg.successors[physical]
   if len(targets)!=1||targets[0]!=p.physical[loop.exit]||targets[0]==0||!typedIRReadableForestContinuation(f,loop){return false}
  }
  for _,ok:=range used{if !ok{return false}}
  post:=typedIRReadableAncestorTree(p.graph.cfg,true)
  if post==nil||!typedIRReadableValidateRegionGraph(p.graph,post,plan){return false}
 }
 want:=0
 for id:=1;id<len(seen);id++{
  if !seen[id]{return false}
  want+=len(q.successors[id])
 }
 return edges==want
}

func typedIRReadablePlanForestLoop(fn *IRFunction,q *typedIRReadableCFG,forest *typedIRReadableForest,h IRBlockID,budget *uint64)bool{
 loop:=forest.loops[h]
 loop.projection=typedIRReadableProjectForest(fn,q,forest,h,budget)
 if loop.projection==nil{return false}
 graph:=loop.projection.graph
 post:=typedIRReadableAncestorTree(graph.cfg,true)
 if post==nil{return false}
 loop.plan=typedIRReadableBuildRegionGraph(graph,post)
 if !typedIRReadableValidateRegionGraph(graph,post,loop.plan){
  latch:=typedIRReadableForestLatch(fn,q,forest,loop,budget)
  if latch==0{return false}
  loop.latch=latch
  loop.projection=typedIRReadableProjectForest(fn,q,forest,h,budget)
  if loop.projection==nil{return false}
  graph=loop.projection.graph
  post=typedIRReadableAncestorTree(graph.cfg,true)
  if post==nil{return false}
  body:=typedIRReadableBuildRegionGraph(graph,post)
  if !typedIRReadableValidateRegionGraph(graph,post,body)||uint64(len(body.events))>*budget{return false}
  *budget-=uint64(len(body.events))
  loop.bodyPlan=body
  events:=[]typedIRReadableRegionEvent{{kind:typedIRReadableRegionBody,block:h}}
  events=append(events,body.events...)
  events=append(events,
   typedIRReadableRegionEvent{kind:typedIRReadableRegionBodyEnd,block:h},
   typedIRReadableRegionEvent{kind:typedIRReadableRegionBlock,block:latch},
   typedIRReadableRegionEvent{kind:typedIRReadableRegionContinue,block:latch,target:h})
  loop.plan=&typedIRReadableRegionPlan{events:events}
 }
 return true
}

func typedIRReadableNestedRegions(fn *IRFunction,q *typedIRReadableCFG,dom,post *typedIRReadableAncestors,
 groups [][]IRBlockID,outer []*typedIRReadableLoop,outerOwner []int)*typedIRReadableRegionPlan{
 budget,ok:=typedIRReadableGraphWorkBudget(q)
 if !ok{return nil}
 forest:=typedIRReadableNaturalForest(fn,q,dom,post,groups,outer,outerOwner,&budget)
 if forest==nil{return nil}
 // Explicit bottom-up order; no recursive host stack or synthetic
 // physical instructions. Prefer direct cut-body proof; factor only
 // a unique actual direct-owned latch when the checked solver needs it.
 for _,h:=range forest.order{if !typedIRReadablePlanForestLoop(fn,q,forest,h,&budget){return nil}}
 projection:=typedIRReadableProjectForest(fn,q,forest,0,&budget)
 if projection==nil{return nil}
 graph:=projection.graph
 outerPost:=typedIRReadableAncestorTree(graph.cfg,true)
 if outerPost==nil{return nil}
 plan:=typedIRReadableBuildRegionGraph(graph,outerPost)
 if !typedIRReadableVerifyForest(fn,q,forest,projection,plan,&budget){return nil}
 plan.dominators=dom
 return plan
}
