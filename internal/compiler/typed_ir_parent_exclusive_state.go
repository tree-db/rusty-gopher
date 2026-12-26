package compiler

import ("go/ast";"go/token";"go/types")

// Partition actual package state by checked lexical/IR ownership rather than
// requiring a whole uniformly represented package. The shared set remains
// solely plain by-value roots under the existing per-launch frozen proof;
// an ordinary helper cannot access it. Only the synthetic startup frame
// may initialize such roots or read them by value in an actual InitOrder
// dependency. Its emitted whole-root loads/stores have the same scalar or
// fixed-array value representation with either local Place carrier.
func typedIRExclusiveParentState(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,edges map[typedIRParentCallSite]*IRFunction,parent,worker,startup map[*IRFunction]bool)*typedIRParentCalls{return typedIRExclusiveParentStateMembership(p,b,entry,edges,parent,worker,startup,false)}
func typedIRExclusiveParentStateMembership(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,edges map[typedIRParentCallSite]*IRFunction,parent,worker,startup map[*IRFunction]bool,membership bool)*typedIRParentCalls{
 if p==nil||b==nil||b.Program!=p||entry==nil||entry.Package!=1||len(p.Packages)!=2||startup[entry]||worker[entry]{return nil}
 pkg:=&p.Packages[1];src:=p.SourcePackage(1)
 if src==nil||src!=pkg.Source||src.Type==nil||!src.Type.Complete()||src.Info==nil||len(src.Type.Imports())!=0||!typedIRSharedChannelStartupNoWorkers(p){return nil}
 scalar:=func(t types.Type)bool{_,arr,ok:=typedIRWorkerPlainGlobal(p,t);return ok&&!arr}
 // Blank declaration destinations are actual checked Go objects, but
 // they never own storage. Their initializer RHS is still traversed and
 // certified by the ordinary startup body/effect graph in source order.
 blankObjects:=map[*types.Var]bool{};blankIDs:=map[IRSymbolID]bool{}
 for _,fid:=range pkg.Files{
  if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST==nil{return nil}
  for _,decl:=range p.Files[fid].AST.Decls{
   gd,ok:=decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR{continue}
   for _,spec:=range gd.Specs{
    vs,ok:=spec.(*ast.ValueSpec);if !ok{return nil}
    for _,name:=range vs.Names{if name.Name=="_"{
     if v,ok:=src.Info.Defs[name].(*types.Var);ok{
      if v.Name()!="_"||v.Pkg()!=src.Type||blankObjects[v]{return nil};blankObjects[v]=true
     }
    }}
   }
  }
 }
 all:=map[IRSymbolID]bool{};objects:=map[*types.Var]IRSymbolID{}
 for _,id:=range pkg.Globals{
  if id==0||int(id)>=len(p.Symbols)||all[id]||blankIDs[id]{return nil}
  g:=p.Symbols[id];v,ok:=g.Object.(*types.Var)
  if !ok||g.ID!=id||g.Kind!=IRSymbolVar||g.External||g.Package!=1||g.Type==0||int(g.Type)>=len(p.Types)||v.Pkg()!=src.Type||!types.Identical(v.Type(),p.Types[g.Type].Go){return nil}
  if blankObjects[v]{if g.Name!="_"||v.Name()!="_"{return nil};blankIDs[id]=true;continue}
  if !g.Global||v.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(v.Name())!=v||objects[v]!=0{return nil}
  all[id]=true;objects[v]=id
 }
 for _,g:=range p.Symbols[1:]{if g.Kind==IRSymbolVar&&(g.Global||g.External)&&!all[g.ID]&&!blankIDs[g.ID]{return nil}}
 if len(pkg.InitOrder)!=len(src.Info.InitOrder){return nil}
 initExpr:=map[ast.Node]bool{}
 for i,row:=range pkg.InitOrder{
  if row==nil||row!=src.Info.InitOrder[i]||row.Rhs==nil||initExpr[row.Rhs]{return nil}
  for _,v:=range row.Lhs{if v==nil||v.Pkg()!=src.Type{return nil};if blankObjects[v]{continue};if objects[v]==0{return nil}};initExpr[row.Rhs]=true
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil}
 byBody:=map[*ast.BlockStmt]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=1{return nil}
  if f.Body!=nil{if byBody[f.Body]!=nil{return nil};byBody[f.Body]=f}
 }
 // Actual worker/entry-reachable roots retain the older carrier. Synthetic
 // initialization reads are not themselves an ordinary helper escape.
 shared:=map[IRSymbolID]bool{};ordinaryUses:=map[IRSymbolID]bool{}
 for node,obj:=range src.Info.Uses{
  v,ok:=obj.(*types.Var);if !ok||objects[v]==0{continue}
  id:=objects[v];found:=false
  for n:=ast.Node(node);n!=nil;n=parents[n]{
   if body,yes:=n.(*ast.BlockStmt);yes&&byBody[body]!=nil{
    f:=byBody[body];found=true
    if f==entry||worker[f]{shared[id]=true}else if parent[f]||startup[f]{ordinaryUses[id]=true}else{return nil}
    break
   }
   if initExpr[n]{found=true;break}
  }
  if !found{return nil}
 }
 group:=map[IRSymbolID]bool{}
 for id:=range all{
  t:=p.Types[p.Symbols[id].Type].Go
  if shared[id]{
   if ordinaryUses[id]{return nil}
   if _,_,ok:=typedIRWorkerPlainGlobal(p,t);!ok{return nil}
   continue
  }
  switch u:=t.Underlying().(type){
  case *types.Slice:if !scalar(u.Elem()){return nil}
  case *types.Map:if !scalar(u.Key())||!scalar(u.Elem()){return nil}
  case *types.Array:if _,a,ok:=typedIRWorkerPlainGlobal(p,t);!ok||!a{return nil}
  case *types.Interface:if !membership||!u.IsMethodSet(){return nil}
  default:if !scalar(t){return nil}
  }
  group[id]=true
 }
 if len(group)==0{return nil}
 h:=&typedIRParentCalls{p:p,helper:map[*IRFunction]bool{},locals:map[IRSymbolID]bool{},edges:edges,exclusive:group,mixedStartup:shared,blankGlobals:blankIDs}
 foundHelper:=false
 for _,f:=range p.Functions{
  if f==entry||worker[f]||!parent[f]&&!startup[f]{continue}
  globals:=group
  if f.InitOwner{
   if f.Symbol!=pkg.InitFunction{return nil}
   globals=all
   // Even in the ordinary initializer, a worker-root operation is an
   // actual unprojected whole-value load/store, never a persisted address.
   roots:=map[IRPlaceID]bool{}
   for _,pl:=range f.Places[1:]{
    if !shared[pl.Symbol]{continue}
    if pl.ID==0||pl.Kind!=IRPlaceSymbol||pl.Type!=p.Symbols[pl.Symbol].Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return nil}
    roots[pl.ID]=true
   }
   for _,pl:=range f.Places[1:]{if roots[pl.Parent]{return nil}}
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if shared[i.Symbol]{return nil}
    for _,pid:=range i.Places{
     if !roots[pid]{continue}
     if len(i.Places)!=1{return nil}
     switch {
      case i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Results)==1:
      case i.Op==IRStore&&len(i.Inputs)==1&&len(i.Results)==0:
      default:return nil
     }
    }
   }}
  }
  if !typedIRParentBodyEffectsMembership(p,b,f,globals,membership){return nil}
  if !f.InitOwner&&parent[f]{foundHelper=true}
  h.helper[f]=true
 }
 if !foundHelper{return nil}
 // Only parent entry -> proven by-value helper or wholly internal call
 // may cross the boundary. No pointer, slice, map or interface on the cut.
 for site,target:=range edges{
  if h.helper[site.f]&&!h.helper[target]{return nil}
  if !h.helper[site.f]&&h.helper[target]&&(site.f!=entry||!typedIRParentValueABI(p,target)){return nil}
 }
 // Complete physical package-root census, independent from checked lexical
 // use ownership. Ordinary frames may not use a worker root outside the
 // exact synthetic initializer, and other frames never use ordinary roots.
 for _,f:=range p.Functions{
  // No blank declaration can become an addressable IR root. Evaluated RHS
  // effects remain covered by the normal whole-frame proof above.
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if blankIDs[id]{return nil}}}
  for _,pl:=range f.Places[1:]{if blankIDs[pl.Symbol]{return nil}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if blankIDs[i.Symbol]{return nil}}}
  if h.helper[f]{
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{h.locals[id]=true}}
   if f.InitOwner{continue}
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if shared[id]{return nil}}}
   for _,pl:=range f.Places[1:]{if shared[pl.Symbol]{return nil}}
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if shared[i.Symbol]{return nil}}}
   continue
  }
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if group[id]{return nil}}}
  for _,pl:=range f.Places[1:]{if group[pl.Symbol]{return nil}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if group[i.Symbol]{return nil}}}
 }
 return h
}
