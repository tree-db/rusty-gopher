package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// Ordinary spread append has a different Go lowering than fixed-arity
// append. A local header initialized to nil and changed only by the
// canonical sampled spread never acquires speculative stack backing.
// This receipt authenticates that entire checked local header family,
// not just the requested operation. Existing backing aliases remain
// observable; capacity is the authenticated stock Go heap capacity.
type typedIRDefaultLocalSpreadSite struct {
 assignment *ast.AssignStmt
 call *ast.CallExpr
 lhs,base,tail *ast.Ident
 tailObject *types.Var
 tailView *ast.SliceExpr
}

func typedIRDefaultLocalSpreadSourceSite(p *IRProgram,src *Package,a *ast.AssignStmt,owner *types.Var)(typedIRDefaultLocalSpreadSite,bool){
 var out typedIRDefaultLocalSpreadSite
 if a==nil||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||src==nil||src.Info==nil{return out,false}
 lhs,lok:=a.Lhs[0].(*ast.Ident);call,cok:=a.Rhs[0].(*ast.CallExpr)
 if !lok||!cok||!call.Ellipsis.IsValid()||len(call.Args)!=2{return out,false}
 builtin,bok:=call.Fun.(*ast.Ident);base,aok:=call.Args[0].(*ast.Ident);tail,tok:=call.Args[1].(*ast.Ident)
 var view *ast.SliceExpr
 if !tok{
  view,tok=call.Args[1].(*ast.SliceExpr)
  if !tok||view.Slice3||view.Max!=nil{return out,false}
  tail,tok=view.X.(*ast.Ident)
  if !tok{return out,false}
  // First admit only direct slice headers and literal integer bounds.
  // No computed base, call, effectful bound, or general computed grant.
  for _,bound:=range []ast.Expr{view.Low,view.High}{
   if bound==nil{continue}
   literal,ok:=bound.(*ast.BasicLit)
   if !ok||literal.Kind!=token.INT{return out,false}
  }
 }
 if !bok||!aok||!tok||src.Info.Uses[builtin]!=types.Universe.Lookup("append"){return out,false}
 dst,dok:=src.Info.Uses[lhs].(*types.Var);other,ook:=src.Info.Uses[tail].(*types.Var)
 if !dok||!ook||dst==nil||other==nil||owner!=nil&&dst!=owner||src.Info.Uses[base]!=dst||
  dst.Pkg()!=src.Type||other.Pkg()!=src.Type||dst.Parent()==src.Type.Scope()||other.Parent()==src.Type.Scope()||
  p.SpanNode(call).File==0{return out,false}
 return typedIRDefaultLocalSpreadSite{a,call,lhs,base,tail,other,view},true
}

func typedIRDefaultLocalSpreadUniqueValue(f *IRFunction,v IRValueID,def,use typedIRStaticCallablePosition)bool{
 if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return false}
 definitions,uses:=0,0
 for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return false}}
 for bi,block:=range f.Blocks{
  if bi==0{continue};if block.ID!=IRBlockID(bi){return false}
  for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if op.Callee==v{return false}
   for _,c:=range op.SelectCases{if c.Channel==v||c.Send==v{return false}}
   for _,id:=range op.Results{if id==v{if at!=def{return false};definitions++}}
   for _,id:=range op.Inputs{if id==v{if at!=use{return false};uses++}}
  }
  for _,id:=range block.Term.Inputs{if id==v{return false}}
 }
 return definitions==1&&uses==1
}

func typedIRDefaultLocalSpreadSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,src *Package,obj *types.Var,want types.Type)(IRSymbolID,bool){
 if obj==nil||want==nil||b==nil||b.Program!=p||f==nil||src==nil{return 0,false}
 slot:=b.locals[f.Instance][obj]
 if slot==0||int(slot)>=len(p.Symbols){return 0,false}
 row:=p.Symbols[slot]
 if row.ID!=slot||row.Object!=obj||row.Global||row.External||row.Kind!=IRSymbolVar||row.Package!=f.Package||
  row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].ID!=row.Type||
  !typedIRMethodSiteIdentical(p.Types[row.Type].Go,want){return 0,false}
 return slot,true
}

// The source lexical owner is closed to reads and proved header writes.
// A same-name AST occurrence without its actual checker binding refuses;
// a copied missing Uses entry cannot shrink this census.
func typedIRDefaultLocalSpreadUses(p *IRProgram,f *IRFunction,src *Package,obj *types.Var,declName *ast.Ident,sites map[IRSpan]typedIRDefaultLocalSpreadSite)(map[IRSpan]*ast.Ident,bool){
 parents:=map[ast.Node]ast.Node{}
 stack:=[]ast.Node{}
 valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{stack=stack[:len(stack)-1];return true}
  if _,ok:=n.(*ast.FuncLit);ok{valid=false;return false}
  if _,ok:=n.(*ast.GoStmt);ok{valid=false;return false}
  if len(stack)>0{parents[n]=stack[len(stack)-1]}
  stack=append(stack,n);return true
 })
 if !valid{return nil,false}
 writes:=map[*ast.Ident]bool{}
 bases:=map[*ast.Ident]bool{}
 for _,site:=range sites{writes[site.lhs]=true;bases[site.base]=true;if site.tailObject==obj{bases[site.tail]=true}}
 read:=map[IRSpan]*ast.Ident{}
 sourceUses:=map[*ast.Ident]bool{}
 for node,parent:=range parents{
  id,ok:=node.(*ast.Ident);if !ok{continue}
  if id==declName{if src.Info.Defs[id]!=obj{return nil,false};continue}
  if id.Name!=obj.Name()&&src.Info.Uses[id]!=obj{continue}
  if src.Info.Uses[id]!=obj{return nil,false}
  sourceUses[id]=true
  if writes[id]{continue}
  allowed:=bases[id]
  switch q:=parent.(type){
  case *ast.CallExpr:
   if builtin,ok:=q.Fun.(*ast.Ident);ok&&len(q.Args)==1&&q.Args[0]==id&&!q.Ellipsis.IsValid(){
    actual:=src.Info.Uses[builtin];allowed=allowed||actual==types.Universe.Lookup("len")||actual==types.Universe.Lookup("cap")
   }
  case *ast.BinaryExpr:
   if q.Op==token.EQL||q.Op==token.NEQ{
    other:=q.X;if q.X==id{other=q.Y};if n,ok:=other.(*ast.Ident);ok&&src.Info.Uses[n]==types.Universe.Lookup("nil"){allowed=true}
   }
  case *ast.IndexExpr:
   allowed=allowed||q.X==id
  case *ast.SliceExpr:
   allowed=allowed||q.X==id
  case *ast.AssignStmt:
   // Another ordinary local header can copy this value. Never expose
   // the original header storage by address or as an unknown lvalue.
   if (q.Tok==token.DEFINE||q.Tok==token.ASSIGN)&&len(q.Lhs)==1&&len(q.Rhs)==1&&q.Rhs[0]==id{
    if lhs,ok:=q.Lhs[0].(*ast.Ident);ok{
     to,_:=src.Info.ObjectOf(lhs).(*types.Var)
     allowed=allowed||to!=nil&&to!=obj&&to.Pkg()==src.Type&&to.Parent()!=src.Type.Scope()&&types.Identical(to.Type(),obj.Type())
    }
   }
  }
  if !allowed{return nil,false}
  span:=p.SpanNode(id);if span.File==0||read[span]!=nil{return nil,false};read[span]=id
 }
 for id,actual:=range src.Info.Uses{if actual==obj&&!sourceUses[id]{return nil,false}}
 for id:=range writes{if !sourceUses[id]{return nil,false}}
 return read,true
}

// Authenticate the one actual sampled destination header followed by the
// source slice view's direct header and literal bounds, in source order.
// Nothing else may run in this interval. The append consumes the view once;
// the caller separately authenticates the immediate same-owner write.
func typedIRDefaultLocalSpreadViewOperands(storage *typedIRExplicitReceiverStorage,site typedIRDefaultLocalSpreadSite,op IRInstr,at typedIRStaticCallablePosition,actual types.Type)bool{
 if storage==nil||site.tailView==nil||site.tailView.X!=site.tail||site.tailView.Slice3||site.tailView.Max!=nil||len(op.Inputs)!=2{return false}
 p,f,ix:=storage.p,storage.f,storage.index
 view:=site.tailView
 receipt:=map[typedIRStaticCallablePosition]bool{}
 // This is an independent receipt, not a partial failed direct-tail
 // authentication. Only the verified symbol check below remains shared.
 s:=&typedIRExplicitReceiverStorage{b:storage.b,p:p,f:f,index:ix,source:storage.source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:receipt,operandBlock:at.block}
 header:=op.Inputs[0];headerOp,ok:=ix.producer(header);headerAt:=ix.positions[header]
 if !ok||headerOp.Op!=IRLoad||headerAt.block!=at.block||!typedIRMethodSiteIdentical(s.actual(site.base),actual)||
  !s.value(site.base,header,actual,at,0,false){return false}
 tail:=op.Inputs[1];tailOp,ok:=ix.producer(tail);viewAt:=ix.positions[tail]
 if !ok||tailOp.Op!=IRSliceView||viewAt.block!=at.block||viewAt.index+1!=at.index||
  !typedIRMethodSiteIdentical(s.actual(view),actual)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,tail),actual)||
  tailOp.Type!=op.Type||tailOp.Type==0||int(tailOp.Type)>=len(p.Types)||p.Types[tailOp.Type].ID!=tailOp.Type||
  !typedIRMethodSiteIdentical(p.Types[tailOp.Type].Go,actual){return false}
 var mask uint8
 nodes:=[]ast.Expr{view.X}
 for k,bound:=range []ast.Expr{view.Low,view.High}{
  if bound==nil{continue}
  literal,ok:=bound.(*ast.BasicLit);if !ok||literal.Kind!=token.INT{return false}
  mask|=1<<uint(k);nodes=append(nodes,bound)
 }
 if len(tailOp.Inputs)!=len(nodes)||!reflect.DeepEqual(tailOp,IRInstr{Op:IRSliceView,Inputs:tailOp.Inputs,Results:[]IRValueID{tail},Type:tailOp.Type,Span:p.SpanNode(view),BoundMask:mask}){return false}
 prior:=headerAt
 for k,node:=range nodes{
  id:=tailOp.Inputs[k];producer,ok:=ix.producer(id);pos:=ix.positions[id]
  want:=typedIRMethodSiteValueType(p,f,id)
  if !ok||want==nil||pos.block!=at.block||pos.index<=prior.index||pos.index>=viewAt.index{return false}
  if k==0{
   if !typedIRMethodSiteIdentical(want,actual)||producer.Op!=IRLoad{return false}
  }else{
   kind,ok:=types.Unalias(want).Underlying().(*types.Basic)
   if !ok||kind.Info()&types.IsInteger==0||producer.Op!=IRConst{return false}
  }
  s.after=prior
  if !s.value(node,id,want,viewAt,0,false)||!typedIRDefaultLocalSpreadUniqueValue(f,id,pos,viewAt){return false}
  prior=pos
 }
 receipt[viewAt]=true
 for pos:=range receipt{if pos.block!=at.block||pos.index<headerAt.index||pos.index>viewAt.index{return false}}
 for k:=headerAt.index;k<=viewAt.index;k++{if !receipt[typedIRStaticCallablePosition{at.block,k}]{return false}}
 return typedIRDefaultLocalSpreadUniqueValue(f,header,headerAt,at)&&typedIRDefaultLocalSpreadUniqueValue(f,tail,viewAt,at)
}

func(e irRustEmitter) defaultLocalSpreadAppendSite(i IRInstr)bool{
 p,f:=e.p,e.fn
 if !typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)||p.IntBits!=64||p.Entry==0||p.GoSizes==nil||p.Compiler.heapClasses!=""||
  len(p.Packages)!=2||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||
  p.manualUnsafeRegions!=nil||p.manualResourcePlan!=nil||p.selectedSubsetUse!=nil||p.externalValueEmission!=nil||
  p.externalManualProvider!=nil||p.dependencyCapsuleProgram!=nil||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||
  e.sharedPointers!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.defaultGlobalAppend==nil||
  f==nil||f.Package!=1||p.Function(f.Symbol)!=f||f.Decl==nil||f.Body!=f.Decl.Body||f.Body==nil||
  f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||f.localResource!=nil||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Instance==0||e.interfaces==nil||e.interfaces.program!=p||e.interfaces.inventoryPending{return false}
 b:=e.interfaces.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||b.functions[f.Instance]!=f.Symbol{return false}
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil||src.Info==nil||len(src.Type.Imports())!=0||p.packageIDs[src.Type]!=f.Package||f.Decl.Name==nil{return false}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Package!=src||inst.Decl!=f.Decl||inst.Origin==nil||src.Info.Defs[f.Decl.Name]!=inst.Origin||
  b.Graph.packages[src.Type]!=src||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=f.Package||
  p.Files[f.File].AST==nil{return false}
 declarations:=0
 for _,d:=range p.Files[f.File].AST.Decls{if d==f.Decl{declarations++}}
 if declarations!=1||e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<0||
  e.instructionIndex>=len(f.Blocks[e.block].Instrs)||!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex],i)||
  i.Op!=IRAppend||!i.Spread||i.Ellipsis{return false}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source!=src{return false}
 var current typedIRDefaultLocalSpreadSite
 currentCount:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  a,ok:=n.(*ast.AssignStmt);if !ok{return true}
  site,ok:=typedIRDefaultLocalSpreadSourceSite(p,src,a,nil)
  if ok&&p.SpanNode(site.call)==i.Span{current=site;currentCount++}
  return true
 })
 if currentCount!=1{return false}
 obj,_:=src.Info.Uses[current.lhs].(*types.Var)
 actual,err:=b.Graph.ActualType(f.Instance,obj.Type());if err!=nil||actual==nil{return false}
 slice,ok:=types.Unalias(actual).(*types.Slice);if !ok||!typedIRDefaultGlobalAppendPrimitive(slice.Elem()){return false}
 layout,ok:=concreteGoMemoryLayout(slice.Elem(),types.SizesFor("gc","amd64"))
 if !ok||layout.Scan||layout.Width<=0||p.GoSizes.Sizeof(slice.Elem())!=layout.Width{return false}
 slot,ok:=typedIRDefaultLocalSpreadSlot(p,b,f,src,obj,actual);if !ok{return false}
 row:=p.Symbols[slot];declaredLocal:=0
 for _,id:=range f.Locals{if id==slot{declaredLocal++}}
 if declaredLocal!=1{return false}
 for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range group{if id==slot{return false}}}
 for _,other:=range p.Functions{
  if other==nil{return false};if other==f{continue}
  if other.Receiver==slot{return false}
  for _,group:=range [][]IRSymbolID{other.Params,other.Locals,other.Results,other.Captures,other.CapturedCells}{for _,id:=range group{if id==slot{return false}}}
  for _,pl:=range other.Places{if pl.Symbol==slot{return false}}
  for _,block:=range other.Blocks[1:]{for _,op:=range block.Instrs{if op.Symbol==slot{return false}}}
 }
 // A real top-level zero declaration is the sole entry header origin.
 var decl *ast.ValueSpec;var name *ast.Ident
 for _,stmt:=range f.Body.List{
  d,ok:=stmt.(*ast.DeclStmt);if !ok{continue};g,ok:=d.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
  for _,spec:=range g.Specs{v,ok:=spec.(*ast.ValueSpec);if !ok{continue};for _,id:=range v.Names{
   if src.Info.Defs[id]!=obj{continue}
   if decl!=nil||len(v.Names)!=1||len(v.Values)!=0||v.Type==nil{return false};decl,name=v,id
  }}
 }
 if decl==nil||name==nil{return false}
 sites:=map[IRSpan]typedIRDefaultLocalSpreadSite{}
 valid:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{valid=false;return false}
  a,ok:=n.(*ast.AssignStmt);if !ok{return true}
  site,ok:=typedIRDefaultLocalSpreadSourceSite(p,src,a,obj);if !ok{return true}
  span:=p.SpanNode(site.call);if sites[span].call!=nil{valid=false;return false}
  sites[span]=site;return true
 })
 if !valid||len(sites)==0||sites[i.Span].call!=current.call{return false}
 reads,ok:=typedIRDefaultLocalSpreadUses(p,f,src,obj,name,sites);if !ok{return false}
 type point=typedIRStaticCallablePosition
 var declaration,zeroStore point
 var reserved IRPlaceID
 seenSites:=map[IRSpan]bool{}
 allowedStores:=map[point]bool{}
 seenReads:=map[IRSpan]bool{}
 for bi,block:=range f.Blocks{
  if bi==0{continue};if block.ID!=IRBlockID(bi){return false}
  for j,op:=range block.Instrs{
   at:=point{block.ID,j}
   if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==obj&&op.Symbol!=slot{return false}
   if op.Symbol==slot{
    if declaration.block!=0||op.Op!=IRDeclare||!typedIRReadableLocalDeclareShape(op)||op.Type!=row.Type||
     op.Span!=p.SpanNode(decl)||block.ID!=f.Entry{return false}
    declaration=at
    if j+2>=len(block.Instrs){return false}
    zero,store:=block.Instrs[j+1],block.Instrs[j+2]
    if !typedIRNoGrowthPlainOp(zero)||zero.Op!=IRZero||zero.Symbol!=0||zero.Type!=row.Type||
     zero.Span!=p.SpanNode(decl)||zero.Token!=token.ILLEGAL||zero.Constant!=nil||
     len(zero.Inputs)!=0||len(zero.Places)!=0||len(zero.Results)!=1||
     !typedIRMethodSiteIdentical(typedIRNoGrowthValueType(p,f,zero.Results[0]),actual)||
     !typedIRDefaultLocalSpreadUniqueValue(f,zero.Results[0],point{block.ID,j+1},point{block.ID,j+2})||
     !typedIRNoGrowthPlainOp(store)||store.Op!=IRStore||store.Symbol!=0||store.Token!=token.ILLEGAL||store.Constant!=nil||
     store.Type!=0||len(store.Inputs)!=1||store.Inputs[0]!=zero.Results[0]||len(store.Results)!=0||len(store.Places)!=1||store.Span!=p.SpanNode(decl){return false}
    pid:=store.Places[0]
    if pid<=1||int(pid)>=len(f.Places){return false}
    pl:=f.Places[pid]
    if !reflect.DeepEqual(pl,IRPlace{ID:pid,Kind:IRPlaceSymbol,Symbol:slot,Type:row.Type,Span:p.SpanNode(decl)}){return false}
    // declarations preallocates the identifier Place, then declare
    // allocates the immediately following ValueSpec Place for its zero
    // store. Only that exact preceding unused identifier is exempt.
    reserved=pid-1
    if !reflect.DeepEqual(f.Places[reserved],IRPlace{ID:reserved,Kind:IRPlaceSymbol,Symbol:slot,Type:row.Type,Span:p.SpanNode(name)}){return false}
    zeroStore=point{block.ID,j+2};allowedStores[zeroStore]=true
   }
   site,found:=sites[op.Span]
   if !found||op.Op!=IRAppend{continue}
   plain:=op;plain.Spread=false
   if seenSites[op.Span]||!op.Spread||op.Ellipsis||!typedIRDefaultGlobalAppendShape(plain)||
    !typedIRNoGrowthIRBuiltin(p,op,"append")||op.Type!=row.Type||len(op.Inputs)!=2||len(op.Results)!=1||len(op.Places)!=0||
    !typedIRMethodSiteIdentical(typedIRNoGrowthValueType(p,f,op.Results[0]),actual)||j<2||j+1>=len(block.Instrs){return false}
   seenSites[op.Span]=true
   store:=block.Instrs[j+1]
   storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:src,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
   if site.tailView==nil{
    for k,expr:=range []*ast.Ident{site.base,site.tail}{
     value:=op.Inputs[k];producer,ok:=ix.producer(value);want:=storage.actual(expr)
     expected:=point{block.ID,j-2+k}
     if !ok||producer.Op!=IRLoad||ix.positions[value]!=expected||!typedIRMethodSiteIdentical(want,actual)||
      !storage.value(expr,value,actual,at,0,false)||!typedIRDefaultLocalSpreadUniqueValue(f,value,expected,at){return false}
    }
   }else if !typedIRDefaultLocalSpreadViewOperands(storage,site,op,at,actual){return false}
   if !typedIRNoGrowthPlainOp(store)||store.Op!=IRStore||store.Symbol!=0||store.Token!=token.ILLEGAL||store.Constant!=nil||
    store.Type!=0||store.Span!=p.SpanNode(site.assignment)||len(store.Inputs)!=1||store.Inputs[0]!=op.Results[0]||len(store.Results)!=0||len(store.Places)!=1||
    !storage.symbol(site.lhs,store.Places[0],actual)||!typedIRDefaultLocalSpreadUniqueValue(f,op.Results[0],at,point{block.ID,j+1}){return false}
   allowedStores[point{block.ID,j+1}]=true
  }
 }
 if declaration.block==0||zeroStore.block==0||reserved==0||len(seenSites)!=len(sites){return false}
 // Every owner Place occurrence must be a checked header load or the
 // exact declared zero / spread-result store. No addresses, hidden
 // writes, or parent/field Place aliases of the header storage.
 seenStores:=map[point]bool{}
 usedPlaces:=map[IRPlaceID]bool{}
 for j,pl:=range f.Places[1:]{
  if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==obj&&pl.Symbol!=slot{return false}
  if pl.Symbol==slot&&pl.ID!=IRPlaceID(j+1){return false}
  if pl.Parent!=0&&int(pl.Parent)<len(f.Places)&&f.Places[pl.Parent].Symbol==slot{return false}
 }
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  at:=point{block.ID,j}
  for _,pid:=range op.Places{
   if pid==0||int(pid)>=len(f.Places){return false}
   if pid==reserved{return false}
   pl:=f.Places[pid];if pl.Symbol!=slot{continue}
   if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Type!=row.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
    len(op.Places)!=1||!typedIRNoGrowthPlainOp(op)||op.Symbol!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||usedPlaces[pid]{return false}
   usedPlaces[pid]=true
   if op.Op==IRStore{if !allowedStores[at]||seenStores[at]{return false};seenStores[at]=true;continue}
   id:=reads[op.Span]
   storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:src,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
   if op.Op!=IRLoad||op.Type!=row.Type||id==nil||seenReads[op.Span]||len(op.Inputs)!=0||len(op.Results)!=1||
    !typedIRMethodSiteIdentical(typedIRNoGrowthValueType(p,f,op.Results[0]),actual)||!storage.symbol(id,pid,actual)||
    !ix.dominates(zeroStore,at){return false}
   seenReads[op.Span]=true
  }
 }}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot&&pl.ID!=reserved&&!usedPlaces[pl.ID]{return false}}
 if len(seenStores)!=len(allowedStores)||len(seenReads)!=len(reads){return false}
 return e.defaultGlobalAppend.owns(p,src)
}

func(e irRustEmitter) defaultLocalSpreadAppendClasses(i IRInstr)string{
 if !e.defaultLocalSpreadAppendSite(i){return ""}
 return e.defaultGlobalAppend.getSpread(e.p)
}
