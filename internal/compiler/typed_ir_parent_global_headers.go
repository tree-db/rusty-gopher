package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// A separate checked header flow over the parent entry and its actual
// synthetic package initializer. Global slots are graph nodes, not a
// blanket package-global exception. Only a component seeded by one exact
// parent-only package header can retain the ordinary Rc interface carrier.
// The ordinary concrete payloads in this first cut are nil or by-value
// scalar/fixed-array: they have one physical value representation on both
// sides of the shared worker boundary.
type typedIRParentGlobalHeaders struct{
 p *IRProgram
 entry,init *IRFunction
 values map[*IRFunction]map[IRValueID]bool
 slots map[IRSymbolID]bool
 globals map[IRSymbolID]bool
 blankGlobals map[IRSymbolID]bool
 sites map[typedIRGlobalHeaderSite]IROp
 initRHS map[ast.Node]bool
}
type typedIRGlobalHeaderSite struct{f *IRFunction;b IRBlockID;j int}
type typedIRGlobalHeaderValue struct{f *IRFunction;v IRValueID}
type typedIRGlobalHeaderRootUse struct{f *IRFunction;span IRSpan}

// A checked package type-only blank declaration has no backing storage
// and no initializer operation. It can remain in the common IR global
// inventory without becoming a carrier root. Initialized blanks are
// deliberately excluded here: their RHS effects require a startup proof.
func typedIRTypeOnlyPackageBlanks(p *IRProgram,pkg *IRPackage,src *Package)(map[IRSymbolID]bool,bool){
 if p==nil||pkg==nil||src==nil||src!=pkg.Source||src.Info==nil||src.Type==nil{return nil,false}
 candidates:=map[*types.Var]bool{}
 for _,fid:=range pkg.Files{
  if fid==0||int(fid)>=len(p.Files){return nil,false}
  file:=p.Files[fid]
  if file.ID!=fid||file.AST==nil||file.Package!=pkg.ID||p.fileIDs[file.AST]!=fid{return nil,false}
  for _,decl:=range p.Files[fid].AST.Decls{
   gd,ok:=decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR{continue}
   for _,spec:=range gd.Specs{
    vs,ok:=spec.(*ast.ValueSpec);if !ok{return nil,false}
    if len(vs.Values)!=0{continue}
    if vs.Type==nil{return nil,false}
    for _,name:=range vs.Names{if name.Name=="_"{
     v,ok:=src.Info.Defs[name].(*types.Var)
     if !ok||v.Name()!="_"||v.Pkg()!=src.Type||candidates[v]||!types.Identical(src.Info.TypeOf(vs.Type),v.Type()){return nil,false}
     candidates[v]=true
    }}
   }
  }
 }
 for _,row:=range pkg.InitOrder{
  if row==nil{return nil,false}
  for _,v:=range row.Lhs{if candidates[v]{return nil,false}}
 }
 result:=map[IRSymbolID]bool{};seen:=map[*types.Var]bool{}
 for _,id:=range pkg.Globals{
  if id==0||int(id)>=len(p.Symbols){return nil,false}
  sy:=p.Symbols[id];v,ok:=sy.Object.(*types.Var);if !ok||!candidates[v]{continue}
  if result[id]||seen[v]||sy.ID!=id||sy.Kind!=IRSymbolVar||sy.Name!="_"||sy.External||sy.Package!=pkg.ID||
   sy.Type==0||int(sy.Type)>=len(p.Types)||p.Types[sy.Type].ID!=sy.Type||!types.Identical(v.Type(),p.Types[sy.Type].Go){return nil,false}
  result[id]=true;seen[v]=true
 }
 if len(result)==0{return result,true}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||result[f.Receiver]{return nil,false}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if result[id]{return nil,false}}}
  for _,pl:=range f.Places[1:]{if result[pl.Symbol]{return nil,false}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if result[i.Symbol]{return nil,false}}}
 }
 return result,true
}

func prepareTypedIRParentGlobalHeaders(p *IRProgram,q *typedIRInterfacePlanner,entry *IRFunction)*typedIRParentGlobalHeaders{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
   len(p.Packages)!=2||entry==nil||p.Function(p.Entry)!=entry||entry.Package!=1||entry.InitOwner||
   entry.Body==nil||p.checkSourceSnapshot()!=nil||!typedIRSharedChannelStartupNoWorkers(p){return nil}
 for _,demand:=range q.demanded{if demand{return nil}}
 pkg:=&p.Packages[1];src:=p.SourcePackage(1)
 if src==nil||src!=pkg.Source||src.Type==nil||!src.Type.Complete()||src.Info==nil||len(src.Type.Imports())!=0||
   len(pkg.InitOrder)!=len(src.Info.InitOrder){return nil}
 init:=p.Function(pkg.InitFunction)
 if pkg.InitFunction!=0&&(init==nil||!init.InitOwner||init.Package!=1||init.Symbol!=pkg.InitFunction||p.Function(init.Symbol)!=init){return nil}
 if len(pkg.InitOrder)!=0&&init==nil{return nil}
 parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil}
 typeT:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 iface:=func(t types.Type)bool{_,ok:=typedIRRuntimeInterface(t);return ok}
 actual:=func(f *IRFunction,v IRValueID)types.Type{
  if f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil};return typeT(f.Values[v].Type)
 }
 blank,ok:=typedIRTypeOnlyPackageBlanks(p,pkg,src);if !ok{return nil}
 globals:=map[IRSymbolID]*types.Var{}
 objectIDs:=map[*types.Var]IRSymbolID{}
 for _,id:=range pkg.Globals{
  if id==0||int(id)>=len(p.Symbols){return nil}
  if blank[id]{continue}
  sy:=p.Symbols[id];o,ok:=sy.Object.(*types.Var)
  if !ok||sy.ID!=id||sy.Kind!=IRSymbolVar||!sy.Global||sy.External||sy.Package!=1||o.Pkg()!=src.Type||
   o.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(o.Name())!=o||objectIDs[o]!=0||!types.Identical(o.Type(),typeT(sy.Type)){return nil}
  objectIDs[o]=id
  if iface(o.Type()){globals[id]=o}
 }
 if len(globals)==0{return nil}
 for _,s:=range p.Symbols[1:]{if s.Kind==IRSymbolVar&&(s.Global||s.External){
  if blank[s.ID]{continue}
  o,_:=s.Object.(*types.Var);if o==nil||objectIDs[o]!=s.ID{return nil}
 }}
 initRows:=map[ast.Node][]IRSymbolID{}
 for j,row:=range pkg.InitOrder{
  if row==nil||row!=src.Info.InitOrder[j]||row.Rhs==nil||initRows[row.Rhs]!=nil{return nil}
  var ids []IRSymbolID
  for _,o:=range row.Lhs{if objectIDs[o]==0{return nil};ids=append(ids,objectIDs[o])}
  if len(ids)==0{return nil};initRows[row.Rhs]=ids
 }
 // Checked source uses for each candidate root, including its original
 // startup RHS dependencies. An escaping frame, address, projection, or
 // dynamic call is never hidden behind a storage-only IR count.
 permitted:=map[IRSymbolID]bool{}
 uses:=map[IRSymbolID]map[typedIRGlobalHeaderRootUse]bool{}
 initStores:=map[IRSymbolID]map[IRSpan]bool{}
 for id:=range globals{permitted[id]=true;uses[id]=map[typedIRGlobalHeaderRootUse]bool{};initStores[id]=map[IRSpan]bool{}}
 for node,ids:=range initRows{for _,id:=range ids{if globals[id]!=nil{span:=p.SpanNode(node);if span.File==0||initStores[id][span]{return nil};initStores[id][span]=true}}}
 for node,ob:=range src.Info.Uses{
  o,yes:=ob.(*types.Var);if !yes{continue};id:=objectIDs[o];if globals[id]==nil{continue}
  var f *IRFunction
  for n:=ast.Node(node);n!=nil;n=parents[n]{
   if _,nested:=n.(*ast.FuncLit);nested{break}
   if n==entry.Body{f=entry;break}
   if initRows[n]!=nil{f=init;break}
   if _,boundary:=n.(*ast.FuncDecl);boundary{break}
  }
  if f==nil{permitted[id]=false;continue}
  var n ast.Node=node
  for{par,yes:=parents[n].(*ast.ParenExpr);if !yes||par.X!=n{break};n=par}
  write:=false
  switch x:=parents[n].(type){
  case *ast.AssignStmt:for _,lhs:=range x.Lhs{if lhs==n{if x.Tok!=token.ASSIGN{permitted[id]=false};write=true}}
  case *ast.UnaryExpr:if x.Op==token.AND{permitted[id]=false}
  case *ast.SelectorExpr:if x.X==n{permitted[id]=false}
  case *ast.IndexExpr,*ast.SliceExpr,*ast.IncDecStmt:permitted[id]=false
  }
  k:=typedIRGlobalHeaderRootUse{f,p.SpanNode(node)}
  if k.span.File==0{permitted[id]=false}
  if _,dup:=uses[id][k];dup{return nil};uses[id][k]=write
 }
 // Every actual physical root place and access must rejoin the lexical use
 // or the known synthetic store for that exact original InitOrder RHS.
 for id:=range globals{
  if !permitted[id]{continue}
  seen:=map[typedIRGlobalHeaderRootUse]int{};seenInit:=map[IRSpan]int{}
  for _,f:=range p.Functions{
   if f==nil||p.Function(f.Symbol)!=f{return nil}
   roots:=map[IRPlaceID]typedIRGlobalHeaderRootUse{};forming:=map[IRPlaceID]IRSpan{}
   for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,x:=range group{if x==id{permitted[id]=false}}}
   for _,pl:=range f.Places[1:]{
    if pl.Symbol!=id{continue}
    if (f!=entry&&f!=init)||pl.Kind!=IRPlaceSymbol||pl.ID==0||pl.Type!=p.Symbols[id].Type||
      pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{permitted[id]=false;continue}
    k:=typedIRGlobalHeaderRootUse{f,pl.Span}
    if _,found:=uses[id][k];found{roots[pl.ID]=k;continue}
    if f==init&&initStores[id][pl.Span]{forming[pl.ID]=pl.Span;continue}
    permitted[id]=false
   }
   for _,pl:=range f.Places[1:]{if _,bad:=roots[pl.Parent];bad||forming[pl.Parent].File!=0{permitted[id]=false}}
   for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
    if i.Symbol==id{permitted[id]=false}
    for _,pl:=range i.Places{
     if k,found:=roots[pl];found{
      write:=uses[id][k]
      if len(i.Places)!=1||write&&(i.Op!=IRStore||len(i.Inputs)!=1||len(i.Results)!=0)||
        !write&&(i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1){permitted[id]=false}
      seen[k]++
     }
     if span:=forming[pl];span.File!=0{
      if i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||i.Span!=span{permitted[id]=false}
      seenInit[span]++
     }
    }
   }}
  }
  for k:=range uses[id]{if seen[k]!=1{permitted[id]=false}}
  for span:=range initStores[id]{if seenInit[span]!=1{permitted[id]=false}}
 }
 // Do not ask the final interface planner to mint new canonical dynamic
 // types or method keys while classifying representation flow.
 typeCount,dynamicCount,methodCount:=len(p.Types),len(q.dynamic),len(q.methods)
 known:=func(t types.Type,boxed bool)*typedIRDynamicType{
  var id IRTypeID
  for j:=1;j<typeCount;j++{r:=p.Types[j];if r.Go==nil||!types.Identical(r.Go,t){continue};if id!=0||r.ID!=IRTypeID(j){return nil};id=r.ID}
  if id==0||boxed&&!q.boxed[id]{return nil}
  var found *typedIRDynamicType
  for _,d:=range q.dynamic{if d==nil{return nil};if d.ID!=id&&!types.Identical(d.Go,t){continue};if found!=nil||d.ID!=id||!types.Identical(d.Go,t){return nil};found=d}
  return found
 }
 knownKeys:=func(t types.Type)bool{
  i,ok:=typedIRRuntimeInterface(t);if !ok{return false};set:=types.NewMethodSet(t);if set.Len()!=i.NumMethods(){return false}
  for j:=0;j<set.Len();j++{
   sel:=set.At(j);fn,ok:=sel.Obj().(*types.Func);if !ok{return false}
   sig:=typedIRSignatureWithoutReceiver(sel.Type());idname:=types.Id(fn.Pkg(),fn.Name());count:=0
   for _,m:=range q.methods{
    if m.IDName==idname&&types.Identical(m.Signature,sig)&&m.SignatureID!=0&&int(m.SignatureID)<typeCount&&types.Identical(typeT(m.SignatureID),sig){count++}
   }
   if count!=1{return false}
  }
  return true
 }
 valueNode:=map[typedIRGlobalHeaderValue]int{};slotNode:=map[IRSymbolID]int{}
 node:=0
 var frames []*IRFunction;frames=append(frames,entry);if init!=nil{frames=append(frames,init)}
 for _,f:=range frames{
  for _,v:=range f.Values[1:]{if iface(typeT(v.Type)){node++;valueNode[typedIRGlobalHeaderValue{f,v.ID}]=node}}
  for _,id:=range f.Locals{
   if id==0||int(id)>=len(p.Symbols){return nil}
   s:=p.Symbols[id];if s.Kind==IRSymbolVar&&!s.Global&&!s.External&&iface(typeT(s.Type)){
    if slotNode[id]!=0{return nil};node++;slotNode[id]=node
   }
  }
 }
 for id:=range globals{if permitted[id]{node++;slotNode[id]=node}}
 par:=make([]int,node+1);rank:=make([]int,node+1);for j:=range par{par[j]=j}
 find:=func(x int)int{for par[x]!=x{par[x]=par[par[x]];x=par[x]};return x}
 join:=func(a,b int){if a==0||b==0{return};a=find(a);b=find(b);if a==b{return};if rank[a]<rank[b]{a,b=b,a};par[b]=a;if rank[a]==rank[b]{rank[a]++}}
 bad,seeds:=map[int]bool{},map[int]bool{}
 bySite:=map[typedIRGlobalHeaderSite][]int{};producers:=map[int]int{}
 mark:=func(xs ...int){for _,x:=range xs{if x!=0{bad[x]=true}}}
 for id:=range globals{if x:=slotNode[id];x!=0{seeds[x]=true}}
 for _,f:=range p.Functions{for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range ids{mark(slotNode[id])}}}
 for _,f:=range frames{
  v:=func(id IRValueID)int{return valueNode[typedIRGlobalHeaderValue{f,id}]}
  slot:=func(id IRPlaceID)int{
   if id==0||int(id)>=len(f.Places){return 0};pl:=f.Places[id]
   if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Type!=p.Symbols[pl.Symbol].Type{return 0}
   return slotNode[pl.Symbol]
  }
  for _,pl:=range f.Places[1:]{mark(v(pl.Base),v(pl.Index));if pl.Parent!=0{mark(slot(pl.Parent))};if pl.Symbol!=0&&slot(pl.ID)==0{mark(slotNode[pl.Symbol])}}
  for _,b:=range f.Blocks[1:]{
   for _,id:=range b.Term.Inputs{mark(v(id))}
   for j,i:=range b.Instrs{
    var ns []int;add:=func(x int){if x!=0{ns=append(ns,x)}}
    for _,id:=range i.Inputs{add(v(id))}
    for _,id:=range i.Results{if x:=v(id);x!=0{add(x);producers[x]++}}
    for _,id:=range i.Places{add(slot(id))}
    add(slotNode[i.Symbol]);add(v(i.Callee));for _,sc:=range i.SelectCases{add(v(sc.Channel));add(v(sc.Send))}
    if len(ns)==0{continue}
    loc:=typedIRGlobalHeaderSite{f,b.ID,j};bySite[loc]=ns
    switch i.Op{
    case IRBox:
     if len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||v(i.Results[0])==0{mark(ns...);continue}
     from,to:=actual(f,i.Inputs[0]),actual(f,i.Results[0])
     if from==nil||to==nil||!types.AssignableTo(from,to)||!knownKeys(to){mark(ns...);continue}
     if x:=v(i.Inputs[0]);x!=0{
      box,err:=q.Box(from,to)
      if err!=nil||box==nil||box.Nil||!box.ReuseDynamic||box.Dynamic!=nil{mark(ns...);continue}
      join(x,v(i.Results[0]));continue
     }
     nilBox:=types.Identical(from,types.Typ[types.UntypedNil]);var d *typedIRDynamicType
     if !nilBox{
      t:=types.Default(from);if _,_,ok:=typedIRWorkerPlainGlobal(p,t);!ok{mark(ns...);continue}
      if d=known(t,true);d==nil{mark(ns...);continue}
     }
     box,err:=q.Box(from,to)
     if err!=nil||box==nil||box.Nil!=nilBox||box.ReuseDynamic||box.Dynamic!=d{mark(ns...)}
    case IRZero:
     if len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||v(i.Results[0])==0{mark(ns...)}
    case IRDeclare:
     if len(i.Inputs)!=0||len(i.Results)!=0||slotNode[i.Symbol]==0||globals[i.Symbol]!=nil{mark(ns...)}
    case IRLoad,IRStore:
     if len(i.Places)!=1||slot(i.Places[0])==0{mark(ns...);continue}
     x:=0;if i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Results)==1{x=v(i.Results[0])}
     if i.Op==IRStore&&len(i.Inputs)==1&&len(i.Results)==0{x=v(i.Inputs[0])}
     if x==0{mark(ns...);continue};join(x,slot(i.Places[0]))
    case IRTypeAssert:
     if len(i.Inputs)!=1||len(i.Results)!=2||v(i.Inputs[0])==0||v(i.Results[1])!=0||len(i.Places)!=0{mark(ns...);continue}
     from,to:=actual(f,i.Inputs[0]),actual(f,i.Results[0]);if from==nil||to==nil{mark(ns...);continue}
     if x:=v(i.Results[0]);x!=0{
      if !knownKeys(to){mark(ns...);continue};a,err:=q.Assert(from,to)
      if err!=nil||a==nil||!a.InterfaceTarget||a.Concrete!=nil{mark(ns...);continue}
      join(v(i.Inputs[0]),x);continue
     }
     if _,_,ok:=typedIRWorkerPlainGlobal(p,to);!ok{mark(ns...);continue}
     d:=known(to,false);if d==nil{mark(ns...);continue}
     a,err:=q.Assert(from,to);if err!=nil||a==nil||a.InterfaceTarget||a.Concrete!=d{mark(ns...)}
    case IRIsNil:
     if len(i.Inputs)!=1||len(i.Results)!=1||v(i.Inputs[0])==0||v(i.Results[0])!=0||(i.Token!=token.EQL&&i.Token!=token.NEQ){mark(ns...)}
    case IRBinary:
     if len(i.Inputs)!=2||len(i.Results)!=1||v(i.Inputs[0])==0||v(i.Inputs[1])==0||v(i.Results[0])!=0||(i.Token!=token.EQL&&i.Token!=token.NEQ){mark(ns...);continue}
     join(v(i.Inputs[0]),v(i.Inputs[1]))
    default:mark(ns...)
    }
   }
  }
 }
 for _,x:=range valueNode{if producers[x]!=1{bad[x]=true}}
 badRoots,seedRoots:=map[int]bool{},map[int]bool{};for x:=range bad{badRoots[find(x)]=true};for x:=range seeds{seedRoots[find(x)]=true}
 chosen:=func(x int)bool{return x!=0&&seedRoots[find(x)]&&!badRoots[find(x)]}
 result:=&typedIRParentGlobalHeaders{p:p,entry:entry,init:init,values:map[*IRFunction]map[IRValueID]bool{},slots:map[IRSymbolID]bool{},globals:map[IRSymbolID]bool{},blankGlobals:blank,sites:map[typedIRGlobalHeaderSite]IROp{},initRHS:map[ast.Node]bool{}}
 for x,n:=range valueNode{if chosen(n){if result.values[x.f]==nil{result.values[x.f]=map[IRValueID]bool{}};result.values[x.f][x.v]=true}}
 for id,n:=range slotNode{if chosen(n){result.slots[id]=true;if globals[id]!=nil{result.globals[id]=true}}}
 for site,ns:=range bySite{if !chosen(ns[0]){continue};for _,x:=range ns{if !chosen(x){return nil}};result.sites[site]=site.f.Blocks[site.b].Instrs[site.j].Op}
 for n,ids:=range initRows{all:=true;for _,id:=range ids{if !result.globals[id]{all=false;break}};if all{result.initRHS[n]=true}}
 if len(result.globals)==0||len(p.Types)!=typeCount||len(q.dynamic)!=dynamicCount||len(q.methods)!=methodCount{return nil}
 return result
}
