package compiler

// A retained callable planning transaction needs the same exact CFG
// questions at many distinct physical call/initializer sites. Reuse a
// checked reachable graph for this frame only; ordinary direct callable
// edges continue using their existing independent index and query.
type typedIRRetainedCFG struct{
 f *IRFunction
 cyclic []bool
 in,out []int
}

type typedIRRetainedCFGWalk struct{block IRBlockID;next int}

func newTypedIRRetainedCFG(index *typedIRStaticCallableIndex)*typedIRRetainedCFG{
 if index==nil||index.f==nil||!index.matches(index.bindings,index.f){return nil}
 f:=index.f;n:=len(f.Blocks)
 if f.Entry==0||int(f.Entry)>=n||!index.reachable[f.Entry]{return nil}
 // Rejoin the actual reachable terminators and each physical target
 // before computing either relation. The index's earlier reachability
 // census must be exactly the graph walked here, not a partial mask.
 succ:=make([][]IRBlockID,n);pred:=make([][]IRBlockID,n)
 for id,reachable:=range index.reachable{
  if !reachable||id==0||int(id)>=n||f.Blocks[id].ID!=id{return nil}
  term:=f.Blocks[id].Term
  switch term.Kind{
  case IRJump:if len(term.Targets)!=1{return nil}
  case IRBranch:if len(term.Targets)!=2{return nil}
  case IRReturn,IRUnreachable:if len(term.Targets)!=0{return nil}
  default:return nil
  }
  for _,to:=range term.Targets{
   if to==0||int(to)>=n||!index.reachable[to]||f.Blocks[to].ID!=to{return nil}
   succ[id]=append(succ[id],to);pred[to]=append(pred[to],id)
  }
 }
 // Iterative finish order and checked reverse postorder: no recursive
 // graph stack and no per-initializer/call traversal.
 seen:=make([]bool,n);seen[f.Entry]=true
 stack:=[]typedIRRetainedCFGWalk{{block:f.Entry}}
 post:=make([]IRBlockID,0,len(index.reachable))
 for len(stack)!=0{
  at:=&stack[len(stack)-1]
  if at.next<len(succ[at.block]){
   to:=succ[at.block][at.next];at.next++
   if !seen[to]{seen[to]=true;stack=append(stack,typedIRRetainedCFGWalk{block:to})}
   continue
  }
  post=append(post,at.block);stack=stack[:len(stack)-1]
 }
 if len(post)!=len(index.reachable){return nil}
 rpo:=make([]IRBlockID,len(post));rank:=make([]int,n)
 for j,id:=range post{rpo[len(post)-1-j]=id;rank[id]=len(post)-1-j}
 if len(rpo)==0||rpo[0]!=f.Entry{return nil}
 // In reverse finish order, walk the transpose to obtain each complete
 // strongly connected component. A block reenters iff it belongs to a
 // multi-block component or a singleton with an actual self edge.
 cyclic:=make([]bool,n);assigned:=make([]bool,n)
 for _,id:=range rpo{
  if assigned[id]{continue}
  members:=[]IRBlockID{};todo:=[]IRBlockID{id};assigned[id]=true
  for len(todo)!=0{
   at:=todo[len(todo)-1];todo=todo[:len(todo)-1];members=append(members,at)
   for _,before:=range pred[at]{if !assigned[before]{assigned[before]=true;todo=append(todo,before)}}
  }
  if len(members)>1{for _,at:=range members{cyclic[at]=true}
  }else{for _,to:=range succ[id]{if to==id{cyclic[id]=true}}}
 }
 // Immediate dominators from checked RPO predecessor intersections.
 // This is a fixed point with linear graph/idom storage; no assumption
 // of reducibility, source order, or worst-case linear convergence.
 // Intersect only already-known chains; every actual nonentry update
 // moves from a more specific ancestor towards the entry.
 idom:=make([]IRBlockID,n);idom[f.Entry]=f.Entry
 intersect:=func(a,b IRBlockID)(IRBlockID,bool){
  for a!=b{
   if a==0||b==0||idom[a]==0||idom[b]==0{return 0,false}
   if rank[a]>rank[b]{
    next:=idom[a];if rank[next]>=rank[a]{return 0,false};a=next
   }else if rank[b]>rank[a]{
    next:=idom[b];if rank[next]>=rank[b]{return 0,false};b=next
   }else{return 0,false}
  }
  return a,a!=0
 }
 for changed:=true;changed;{
  changed=false
  for _,id:=range rpo[1:]{
   var next IRBlockID
   for _,before:=range pred[id]{
    if idom[before]==0{continue}
    if next==0{next=before;continue}
    var ok bool;next,ok=intersect(next,before);if !ok{return nil}
   }
   if next==0||next==id||rank[next]>=rank[id]{return nil}
   if idom[id]!=next{
    if idom[id]!=0&&rank[next]>=rank[idom[id]]{return nil}
    idom[id]=next;changed=true
   }
  }
 }
 children:=make([][]IRBlockID,n)
 for _,id:=range rpo[1:]{
  parent:=idom[id]
  if parent==0||rank[parent]>=rank[id]{return nil}
  children[parent]=append(children[parent],id)
 }
 // Actual dominator-tree ancestry intervals answer every strict
 // cross-block query; same-block instruction order is unchanged.
 in,out:=make([]int,n),make([]int,n);clock:=1
 in[f.Entry]=clock;stack=[]typedIRRetainedCFGWalk{{block:f.Entry}}
 visited:=1
 for len(stack)!=0{
  at:=&stack[len(stack)-1]
  if at.next<len(children[at.block]){
   child:=children[at.block][at.next];at.next++
   if in[child]!=0{return nil}
   clock++;in[child]=clock;visited++;stack=append(stack,typedIRRetainedCFGWalk{block:child})
   continue
  }
  clock++;out[at.block]=clock;stack=stack[:len(stack)-1]
 }
 if visited!=len(rpo){return nil}
 return &typedIRRetainedCFG{f:f,cyclic:cyclic,in:in,out:out}
}
func(g *typedIRRetainedCFG) reachable(id IRBlockID)bool{
 return g!=nil&&g.f!=nil&&id!=0&&int(id)<len(g.in)&&g.in[id]!=0&&g.out[id]>g.in[id]
}
func(g *typedIRRetainedCFG) once(id IRBlockID)bool{return g.reachable(id)&&!g.cyclic[id]}
func(g *typedIRRetainedCFG) dominates(def,use typedIRStaticCallablePosition)bool{
 if !g.reachable(def.block)||!g.reachable(use.block){return false}
 if def.block==use.block{return def.index<use.index}
 return g.in[def.block]<g.in[use.block]&&g.out[use.block]<g.out[def.block]
}
