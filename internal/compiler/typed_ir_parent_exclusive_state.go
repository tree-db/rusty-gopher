package compiler

import ("go/ast";"go/types")

// Detect a closed parent-only state compartment without making Go globals
// shared or replacing any generated worker snapshot. Start with a whole
// compartment: if even one package global reaches a worker, fall back to
// the existing per-spawn worker/global proof. In particular this cannot
// treat a mixed synthetic init function wholesale as an ordinary function.
func typedIRExclusiveParentState(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,edges map[typedIRParentCallSite]*IRFunction,parent,worker,startup map[*IRFunction]bool)*typedIRParentCalls{return typedIRExclusiveParentStateMembership(p,b,entry,edges,parent,worker,startup,false)}
func typedIRExclusiveParentStateMembership(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction,edges map[typedIRParentCallSite]*IRFunction,parent,worker,startup map[*IRFunction]bool,membership bool)*typedIRParentCalls{
 if p==nil||b==nil||b.Program!=p||entry==nil||entry.Package!=1||len(p.Packages)!=2||startup[entry]||worker[entry]{return nil}
 pkg:=&p.Packages[1];src:=p.SourcePackage(1)
 if src==nil||src!=pkg.Source||src.Type==nil||!src.Type.Complete()||src.Info==nil||len(src.Type.Imports())!=0||!typedIRSharedChannelStartupNoWorkers(p){return nil}
 // In the first version, declarations themselves contain only numeric
 // configuration values, numeric slices/fixed arrays or numeric-key maps.
 // A pointer/unsafe/channel global introduces a separate alias or
 // transport analysis. A runtime interface is eligible only when no
 // callable dynamic method body is demanded by the actual graph.
 scalar:=func(t types.Type)bool{_,arr,ok:=typedIRWorkerPlainGlobal(p,t);return ok&&!arr}
 isCollection:=false
 group:=map[IRSymbolID]bool{};objects:=map[*types.Var]IRSymbolID{}
 for _,id:=range pkg.Globals{
  if id==0||int(id)>=len(p.Symbols)||group[id]{return nil}
  g:=p.Symbols[id];v,ok:=g.Object.(*types.Var)
  if !ok||g.ID!=id||g.Kind!=IRSymbolVar||!g.Global||g.External||g.Package!=1||g.Type==0||int(g.Type)>=len(p.Types)||
     v.Pkg()!=src.Type||v.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(v.Name())!=v||!types.Identical(v.Type(),p.Types[g.Type].Go)||objects[v]!=0{return nil}
  switch t:=v.Type().Underlying().(type){
  case *types.Slice:if !scalar(t.Elem()){return nil};isCollection=true
  case *types.Map:if !scalar(t.Key())||!scalar(t.Elem()){return nil};isCollection=true
  case *types.Array:if _,a,ok:=typedIRWorkerPlainGlobal(p,v.Type());!ok||!a{return nil}
  case *types.Interface:if !membership||!t.IsMethodSet(){return nil};isCollection=true
  default:if !scalar(v.Type()){return nil}
  }
  group[id]=true;objects[v]=id
 }
 if !isCollection{return nil}
 for _,g:=range p.Symbols[1:]{if g.Kind==IRSymbolVar&&(g.Global||g.External)&&!group[g.ID]{return nil}}
 if len(pkg.InitOrder)!=len(src.Info.InitOrder){return nil}
 initExpr:=map[ast.Node]bool{}
 for i,row:=range pkg.InitOrder{
  if row==nil||row!=src.Info.InitOrder[i]||row.Rhs==nil||initExpr[row.Rhs]{return nil}
  for _,v:=range row.Lhs{if objects[v]==0{return nil}};initExpr[row.Rhs]=true
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil}
 byBody:=map[*ast.BlockStmt]*IRFunction{}
 h:=&typedIRParentCalls{p:p,helper:map[*IRFunction]bool{},locals:map[IRSymbolID]bool{},edges:edges,exclusive:group}
 foundHelper:=false
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=1{return nil}
  if f.Body!=nil{if byBody[f.Body]!=nil{return nil};byBody[f.Body]=f}
  if f==entry||worker[f]||!parent[f]&&!startup[f]{continue}
  if !typedIRParentBodyEffectsMembership(p,b,f,group,membership){return nil}
  if !f.InitOwner&&parent[f]{foundHelper=true}
  h.helper[f]=true
 }
 if !foundHelper{return nil}
 // Only parent entry -> proven by-value helper or a wholly internal call
 // may cross the boundary. No pointer, slice, map or interface on the cut.
 for site,target:=range edges{
  if h.helper[site.f]&&!h.helper[target]{return nil}
  if !h.helper[site.f]&&h.helper[target]&&(site.f!=entry||!typedIRParentValueABI(p,target)){return nil}
 }
 // Confirm every checked package reference is either an exact Go checked
 // initializer RHS or is lexically owned by an ordinary certified frame.
 for node,obj:=range src.Info.Uses{
  v,ok:=obj.(*types.Var);if !ok||objects[v]==0{continue}
  valid:=false
  for n:=ast.Node(node);n!=nil;n=parents[n]{
   if body,yes:=n.(*ast.BlockStmt);yes&&byBody[body]!=nil{valid=h.helper[byBody[body]];break}
   if initExpr[n]{valid=true;break}
  }
  if !valid{return nil}
 }
 // Independently reject any remaining physical storage use in the worker,
 // main, external/manual frames or unevaluated lexical captures. An
 // ordinary map/slice slot must never be lowered as a shared carrier.
 for _,f:=range p.Functions{
  if h.helper[f]{for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{h.locals[id]=true}};continue}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if group[id]{return nil}}}
  for _,pl:=range f.Places[1:]{if group[pl.Symbol]{return nil}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if group[i.Symbol]{return nil}}}
 }
 return h
}
