package compiler

import ("go/ast";"go/token";"go/types")

// The package root census establishes physical storage identity before the
// representation graph is built. A lexical use belongs to its actual
// generated frame (including every reached generic instance) or an exact
// original initializer RHS. No unowned variable or opaque package effect
// is silently made local to a worker.
type typedIRRegionGlobalCensus struct{
 roots map[IRSymbolID]*types.Var
 blank map[IRSymbolID]bool
 init *IRFunction
 initRHS map[ast.Node]bool
 explicit map[*IRFunction]bool
 uses map[*IRFunction]map[IRSymbolID]bool
 startupRoot map[IRSymbolID]bool
}
type typedIRRegionRootUse struct{f *IRFunction;id IRSymbolID;span IRSpan}

func typedIRRegionGlobalRoots(p *IRProgram,src *Package,bindings ...*typedIRInstanceBindings)(*typedIRRegionGlobalCensus,bool){
 return typedIRRegionGlobalRootsWithStartup(p,src,nil,bindings...)
}
func typedIRRegionGlobalRootsWithStartup(p *IRProgram,src *Package,startup *typedIRRegionStartupReceipt,bindings ...*typedIRInstanceBindings)(*typedIRRegionGlobalCensus,bool){
 if len(bindings)>1{return nil,false}
 var checked *typedIRInstanceBindings
 if len(bindings)==1{checked=bindings[0];if checked==nil||checked.Program!=p||checked.Graph==nil{return nil,false}}
 if p==nil||src==nil||src.Info==nil||src.Type==nil||len(p.Packages)!=2||p.Packages[1].Source!=src{return nil,false}
 pkg:=&p.Packages[1]
 c:=&typedIRRegionGlobalCensus{roots:map[IRSymbolID]*types.Var{},blank:map[IRSymbolID]bool{},initRHS:map[ast.Node]bool{},explicit:map[*IRFunction]bool{},uses:map[*IRFunction]map[IRSymbolID]bool{},startupRoot:map[IRSymbolID]bool{}}
 if len(pkg.InitOrder)!=len(src.Info.InitOrder){return nil,false}
 if startup==nil{if !typedIRRegionStartupNoWorkers(p){return nil,false}}else if !startup.matches(p,checked){return nil,false}
 c.init=p.Function(pkg.InitFunction)
 if pkg.InitFunction!=0&&(c.init==nil||!c.init.InitOwner||c.init.Package!=pkg.ID||c.init.Symbol!=pkg.InitFunction||p.Function(c.init.Symbol)!=c.init){return nil,false}
 if len(pkg.InitOrder)!=0&&c.init==nil{return nil,false}
 // A package blank is storage-free even when its original RHS is
 // evaluated. That RHS is still in the exact synthetic startup graph.
 blankObjects:=map[*types.Var]bool{}
 for _,fid:=range pkg.Files{
  if fid==0||int(fid)>=len(p.Files){return nil,false}
  file:=p.Files[fid];if file.ID!=fid||file.AST==nil||file.Package!=pkg.ID||p.fileIDs[file.AST]!=fid{return nil,false}
  for _,decl:=range file.AST.Decls{
   gd,ok:=decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR{continue}
   for _,spec:=range gd.Specs{
    vs,ok:=spec.(*ast.ValueSpec);if !ok{return nil,false}
    for _,name:=range vs.Names{if name.Name=="_"{
     v,ok:=src.Info.Defs[name].(*types.Var);if !ok||v.Name()!="_"||v.Pkg()!=src.Type||blankObjects[v]{return nil,false}
     if vs.Type!=nil&&!types.Identical(src.Info.TypeOf(vs.Type),v.Type()){return nil,false}
     blankObjects[v]=true
    }}
   }
  }
 }
 byObject:=map[*types.Var]IRSymbolID{};seenBlank:=map[*types.Var]bool{}
 for _,id:=range pkg.Globals{
  if id==0||int(id)>=len(p.Symbols)||c.roots[id]!=nil||c.blank[id]{return nil,false}
  row:=p.Symbols[id];v,ok:=row.Object.(*types.Var)
  if !ok||row.ID!=id||row.Kind!=IRSymbolVar||row.External||row.Package!=pkg.ID||v.Pkg()!=src.Type||
   row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].ID!=row.Type||!types.Identical(v.Type(),p.Types[row.Type].Go){return nil,false}
  if blankObjects[v]{if row.Name!="_"||seenBlank[v]{return nil,false};seenBlank[v]=true;c.blank[id]=true;continue}
  if !row.Global||v.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(v.Name())!=v||byObject[v]!=0{return nil,false}
  c.roots[id]=v;byObject[v]=id
 }
 for _,row:=range p.Symbols[1:]{if row.Kind==IRSymbolVar&&(row.Global||row.External)&&c.roots[row.ID]==nil&&!c.blank[row.ID]{return nil,false}}
 stores:=map[typedIRRegionRootUse]bool{}
 for j,row:=range pkg.InitOrder{
  if row==nil||row!=src.Info.InitOrder[j]||row.Rhs==nil||c.initRHS[row.Rhs]||len(row.Lhs)==0{return nil,false}
  c.initRHS[row.Rhs]=true
  span:=p.SpanNode(row.Rhs);if span.File==0{return nil,false}
  for _,v:=range row.Lhs{
   if blankObjects[v]{continue}
   id:=byObject[v];if id==0{return nil,false}
   key:=typedIRRegionRootUse{c.init,id,span};if stores[key]{return nil,false};stores[key]=true;c.startupRoot[id]=true
  }
 }
 for _,id:=range pkg.InitFuncs{
  if id==0||int(id)>=len(p.Symbols){return nil,false}
  f:=p.Function(id);sym:=p.Symbols[id];fn,ok:=sym.Object.(*types.Func)
  if !ok||f==nil||c.explicit[f]||f.Symbol!=id||f.Package!=pkg.ID||f.Decl==nil||f.Decl.Name==nil||f.InitOwner||f.Receiver!=0||
   sym.ID!=id||sym.Kind!=IRSymbolFunc||sym.Package!=pkg.ID||fn.Pkg()!=src.Type||fn.Name()!="init"||src.Info.Defs[f.Decl.Name]!=fn{return nil,false}
  sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=0{return nil,false}
  c.explicit[f]=true
 }
 byBody:=map[*ast.BlockStmt][]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=pkg.ID||f.InitOwner&&f!=c.init{return nil,false}
  if f.Body!=nil{byBody[f.Body]=append(byBody[f.Body],f)}
  c.uses[f]=map[IRSymbolID]bool{}
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,pkg.ID,nil);if !ok{return nil,false}
 lexical:=map[typedIRRegionRootUse]bool{}
 for node,obj:=range src.Info.Uses{
  v,ok:=obj.(*types.Var);if !ok{continue};id:=byObject[v];if id==0{continue}
  if typedIRGlobalDeclarationOnlyUse(p,checked,src,id,node,parents){continue}
  var frames []*IRFunction
  var lexicalOwner ast.Node
  for n:=ast.Node(node);n!=nil;n=parents[n]{
   if b,ok:=n.(*ast.BlockStmt);ok&&len(byBody[b])!=0{frames=byBody[b];break}
   if c.initRHS[n]{frames=[]*IRFunction{c.init};break}
   switch n.(type){case *ast.FuncDecl,*ast.FuncLit:lexicalOwner=n;goto ownerFound}
  }
 ownerFound:
  if len(frames)==0{if typedIRGlobalUnemittedLexicalOwner(p,checked,src,parents,lexicalOwner){continue};return nil,false}
  span:=p.SpanNode(node);if span.File==0{return nil,false}
  for _,f:=range frames{
   if f==nil||c.uses[f]==nil{return nil,false}
   if typedIRFoldedGlobalUse(p,checked,src,f,id,node,parents){continue}
   k:=typedIRRegionRootUse{f,id,span};if lexical[k]{return nil,false};lexical[k]=true
   c.uses[f][id]=true;if f==c.init{c.startupRoot[id]=true}
  }
 }
 // Actual root places must rejoin the original lexical reference or
 // synthetic store identity. Ordinary aggregates can have projected
 // child places; those participate in the region's normal alias graph.
 // A synthetic initializer destination itself is only a whole-value store.
 matched:=map[typedIRRegionRootUse]int{};stored:=map[typedIRRegionRootUse]int{}
 for _,f:=range p.Functions{
  if c.blank[f.Receiver]||c.roots[f.Receiver]!=nil{return nil,false}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if c.blank[id]||c.roots[id]!=nil{return nil,false}}}
  initPlaces:=map[IRPlaceID]typedIRRegionRootUse{}
  for j,pl:=range f.Places[1:]{
   if pl.ID!=IRPlaceID(j+1){return nil,false}
   id:=pl.Symbol;if c.blank[id]{return nil,false};if c.roots[id]==nil{continue}
   if pl.ID==0||pl.Kind!=IRPlaceSymbol||pl.Type!=p.Symbols[id].Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return nil,false}
   k:=typedIRRegionRootUse{f,id,pl.Span}
   if lexical[k]{matched[k]++;continue}
   if stores[k]{initPlaces[pl.ID]=k;c.uses[f][id]=true;continue}
   return nil,false
  }
  for _,pl:=range f.Places[1:]{if _,bad:=initPlaces[pl.Parent];bad{return nil,false}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if c.blank[i.Symbol]||c.roots[i.Symbol]!=nil{return nil,false}
   for _,pid:=range i.Places{if k,found:=initPlaces[pid];found{
    if i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0{return nil,false};stored[k]++
   }}
  }}
 }
 for k:=range lexical{if matched[k]==0{return nil,false}}
 for k:=range stores{if stored[k]!=1{return nil,false}}
 return c,true
}
