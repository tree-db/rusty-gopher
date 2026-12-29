package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// Local WaitGroup uses a private addressable entry cell. Only its
// independently proved Arc handle crosses an exact ordinary direct
// launch; no generic Go pointer, copy of a group value, or retained
// group handle gains a thread-storage grant.
func(q *typedIRWaitGroupProvider) localRecordType(p *IRProgram,id IRTypeID)bool{
 return q!=nil&&q.local&&q.transaction!=nil&&q.transaction.program==p&&id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,q.record)
}
func(q *typedIRWaitGroupProvider) localSpawnInput(p *IRProgram,f *IRFunction,block IRBlockID,index,arg int,i IRInstr)bool{
 if q==nil||!q.local||q.transaction==nil||q.transaction.program!=p||f!=q.entry||(!q.literal&&i.Op!=IRGo||q.literal&&i.Op!=IRGoClosure)||arg<0||arg>=len(i.Inputs){return false}
 site:=typedIRRecoverSite{owner:f,block:block,index:index}
 n,ok:=q.localSpawnArgs[site];expected,exists:=q.spawns[site]
 if !ok||!exists||arg!=n||!reflect.DeepEqual(expected,i)||!typedIRRecoverExactInstruction(p,site,i){return false}
 id:=i.Inputs[arg]
 for at,row:=range q.sites{
  if at.owner==f&&at.block==block&&at.index<index&&(!q.literal&&row.kind=="address"||q.literal&&row.kind=="capture")&&row.rootPlace.Symbol==q.root&&len(row.op.Results)==1&&row.op.Results[0]==id&&
      typedIRRecoverExactInstruction(p,at,row.op)&&row.rootPlace.ID!=0&&int(row.rootPlace.ID)<len(f.Places)&&
      reflect.DeepEqual(f.Places[row.rootPlace.ID],row.rootPlace){return true}
 }
 return false
}
func typedIRLocalWaitGroupSpawnSend(p *IRProgram,f *IRFunction,block IRBlockID,index int,i IRInstr,q *typedIRWaitGroupProvider)bool{
 if q==nil||!q.local||f!=q.entry{return false}
 for n,v:=range i.Inputs{
  if v==0||int(v)>=len(f.Values){return false}
  id:=f.Values[v].Type
  if id==0||int(id)>=len(p.Types){return false}
  if typedIRLiteralWaitGroupType(p.Types[id].Go)==nil&&typedIRThreadValue(p.Types[id].Go,map[types.Type]bool{}){continue}
  if !q.localSpawnInput(p,f,block,index,n,i){return false}
 }
 return true
}
func typedIRLocalWaitGroupSlot(p *IRProgram,f *IRFunction,slot IRSymbolID,placeID IRPlaceID,span IRSpan)bool{
 if f==nil||slot==0||int(slot)>=len(p.Symbols)||placeID==0||int(placeID)>=len(f.Places){return false}
 place,symbol:=f.Places[placeID],p.Symbols[slot]
 return place.ID==placeID&&place.Kind==IRPlaceSymbol&&place.Symbol==slot&&place.Type==symbol.Type&&
  place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==span
}
func prepareTypedIRLocalWaitGroup(s *preparedTypedIRStock,stock *types.Package,typeName *types.TypeName,record *types.Named)(*typedIRWaitGroupProvider,error){
 p,b:=s.program,s.bindings
 bad:=func()(*typedIRWaitGroupProvider,error){return nil,fmt.Errorf("sync.WaitGroup requires exact checked private local Add/direct pointer worker Done/Wait batch")}
 // Do not change unrelated stock selection when no source variable is
 // an actual checked canonical local WaitGroup.
 var root IRSymbolID
 for _,sym:=range p.Symbols[1:]{
  if sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Type==0||int(sym.Type)>=len(p.Types)||p.Types[sym.Type].Go==nil||!types.Identical(p.Types[sym.Type].Go,record){continue}
  if root!=0{return bad()};root=sym.ID
 }
 if root==0{return nil,nil}
 literalMode:=typedIRLiteralWaitGroupMode(p)
 shape,ok:=record.Underlying().(*types.Struct)
 if !ok||shape.NumFields()!=3||shape.Field(0).Name()!="noCopy"||shape.Field(1).Name()!="state"||shape.Field(2).Name()!="sema"||
  shape.Field(0).Pkg()!=stock||shape.Field(1).Pkg()!=stock||shape.Field(2).Pkg()!=stock||!types.Identical(shape.Field(2).Type(),types.Typ[types.Uint32]){return bad()}
 noCopy,ok:=shape.Field(0).Type().(*types.Named);state,atomic:=shape.Field(1).Type().(*types.Named)
 if !ok||noCopy.Obj()==nil||noCopy.Obj().Pkg()!=stock||noCopy.Obj().Name()!="noCopy"||!atomic||state.Obj()==nil||state.Obj().Pkg()==nil||
  state.Obj().Pkg().Path()!="sync/atomic"||state.Obj().Pkg().Scope().Lookup("Uint64")!=state.Obj(){return bad()}
 if !typedIRChannelOrdinaryOwnership(p)||p.archiveSource!=nil||p.Entry==0||len(p.Packages)!=2||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
  p.IntBits!=64||b==nil||b.Program!=p||b.Graph==nil||!stock.Complete()||stock.Path()!="sync"||stock.Name()!="sync"||
  typeName.Pkg()!=stock||typeName.Parent()!=stock.Scope()||record.Obj()!=typeName||record.TypeParams().Len()!=0||
  (!literalMode&&!typedIRWaitGroupFrame(p.Function(p.Entry))||literalMode&&!typedIRLiteralWaitGroupFrame(p.Function(p.Entry),true,root))||len(p.Packages[1].InitFuncs)!=0{return bad()}
 entry:=p.Function(p.Entry)
 if entry.Symbol!=p.Entry||int(p.Entry)>=len(p.Symbols)||entry.Instance==0||entry.Receiver!=0||len(entry.Results)!=0{return bad()}
 sym:=p.Symbols[root];source:=p.SourcePackage(sym.Package)
 obj,_:=sym.Object.(*types.Var)
 if obj==nil||source==nil||source.Info==nil||source.Type==nil||entry.Package!=sym.Package||obj.Pkg()!=source.Type{return bad()}
 if local,ok:=typedIRSharedDynamicLocal(p,b,entry,obj);!ok||local!=root{return bad()}
 if len(source.Type.Imports())!=1||source.Type.Imports()[0]!=stock{return bad()}
 entryObject,_:=p.Symbols[p.Entry].Object.(*types.Func)
 if entryObject==nil||entryObject.Name()!="main"||entryObject.Pkg()!=source.Type||entryObject.Parent()!=source.Type.Scope()||
  source.Type.Scope().Lookup("main")!=entryObject||source.Info.Defs[entry.Decl.Name]!=entryObject{return bad()}
 q:=&typedIRWaitGroupProvider{transaction:s,stock:stock,source:source.Type,root:root,record:record,pointer:types.NewPointer(record),entry:entry,
  local:true,literal:literalMode,localFormals:map[*IRFunction]IRSymbolID{},localSpawnArgs:map[typedIRRecoverSite]int{},localInit:map[typedIRRecoverSite]IRInstr{},
  workers:map[*IRFunction]bool{},sites:map[typedIRRecoverSite]typedIRWaitGroupSite{},spawns:map[typedIRRecoverSite]IRInstr{}}
 // All checked source uses are independently enumerated. A zero
 // declaration must be the actual sole entry local ValueSpec.
 var decl *ast.ValueSpec
 frames:=map[*IRFunction]*typedIRSharedDynamicFrame{}
 byDecl:=map[*ast.FuncDecl]*IRFunction{}
 byLiteral:=map[*ast.FuncLit]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil{return bad()}
  if f.Decl==nil{
   if literalMode&&f.Closure!=0{
    cl:=b.Graph.Closure(f.Closure)
    if cl==nil||cl.Literal==nil||cl.Package!=source||cl.Literal.Body!=f.Body||byLiteral[cl.Literal]!=nil||!typedIRLiteralWaitGroupFrame(f,false,root){return bad()}
    byLiteral[cl.Literal]=f;frames[f]=typedIRSharedDynamicFrameFor(f)
   }
   continue
  }
  if literalMode{
   if f!=entry||!typedIRLiteralWaitGroupFrame(f,true,root)||!typedIRWorkerLocalCells(b,f){return bad()}
  }else if !typedIRWaitGroupFrame(f){return bad()}
  if byDecl[f.Decl]!=nil{return bad()}
  byDecl[f.Decl]=f;frames[f]=typedIRSharedDynamicFrameFor(f)
 }
 for _,stmt:=range entry.Body.List{
  ds,ok:=stmt.(*ast.DeclStmt);if !ok{continue}
  gen,ok:=ds.Decl.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
  for _,row:=range gen.Specs{
   v,ok:=row.(*ast.ValueSpec);if !ok||len(v.Names)!=1||source.Info.Defs[v.Names[0]]!=obj{continue}
   if decl!=nil||v.Type==nil||len(v.Values)!=0{return bad()};decl=v
  }
 }
 if decl==nil{return bad()}
 allowed:=map[*ast.Ident]bool{}
 rootUses:=map[*ast.Ident]bool{}
 workerUses:=map[*ast.Ident]bool{}
 formalObjects:=map[types.Object]*IRFunction{}
 typeUse:=func(e ast.Expr,t types.Type)bool{
  if !types.Identical(source.Info.TypeOf(e),t){return false}
  if types.Identical(t,q.pointer){star,ok:=ast.Unparen(e).(*ast.StarExpr);if !ok{return false};e=star.X}
  sel,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=typeName{return false}
  id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return false}
  pn,_:=source.Info.Uses[id].(*types.PkgName);if pn==nil||pn.Imported()!=stock{return false}
  allowed[id]=true;allowed[sel.Sel]=true;return true
 }
 if !typeUse(decl.Type,record){return bad()}
 // Direct actual entry worker source. Exactly one formal pointer per
 // target and exactly one corresponding sampled &root per launch.
 expected:=map[IRSpan]*ast.GoStmt{}
 launchArg:=map[*ast.GoStmt]int{}
 launchTarget:=map[*ast.GoStmt]*IRFunction{}
 clean:=true
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  if n==nil||!clean{return false}
  switch x:=n.(type){
  case *ast.FuncLit:
   if literalMode&&byLiteral[x]!=nil&&q.workers[byLiteral[x]]{return true}
   clean=false;return false
  case *ast.GoStmt:
   if literalMode{
    target,narg,ok:=typedIRLiteralWaitGroupLaunch(b,p,entry,source,x,root,obj)
    lit,_:=ast.Unparen(x.Call.Fun).(*ast.FuncLit)
    if !ok||lit==nil||byLiteral[lit]!=target||q.workers[target]||expected[p.SpanNode(x.Call)]!=nil{clean=false;return false}
    q.workers[target]=true
    expected[p.SpanNode(x.Call)]=x;launchArg[x]=narg;launchTarget[x]=target
    return true
   }
   c:=x.Call;id,ok:=ast.Unparen(c.Fun).(*ast.Ident)
   if !ok||c.Ellipsis.IsValid(){clean=false;return false}
   fn,_:=source.Info.Uses[id].(*types.Func)
   ref,known:=b.Graph.Resolve(entry.Instance,c.Fun)
   if fn==nil||!known||ref.Kind!=typedIRDirectFunction||ref.Origin!=fn||ref.Instance==0{clean=false;return false}
   target:=p.Function(b.functions[ref.Instance])
   if target==nil||target==entry||!typedIRWaitGroupFrame(target)||target.Receiver!=0||len(target.Results)!=0||len(target.Params)!=len(c.Args)||
    target.Symbol==0||int(target.Symbol)>=len(p.Symbols)||p.Symbols[target.Symbol].Object!=fn{clean=false;return false}
   sig,_:=fn.Type().(*types.Signature)
   if sig==nil||sig.Variadic()||sig.Params().Len()!=len(c.Args)||sig.TypeParams().Len()!=0{clean=false;return false}
   narg:=-1
   for j,arg:=range c.Args{
    if !types.Identical(sig.Params().At(j).Type(),q.pointer){continue}
    if narg>=0{clean=false;return false}
    unary,ok:=ast.Unparen(arg).(*ast.UnaryExpr);if !ok||unary.Op!=token.AND||!types.Identical(source.Info.TypeOf(unary),q.pointer){clean=false;return false}
    rootID,ok:=ast.Unparen(unary.X).(*ast.Ident);if !ok||source.Info.Uses[rootID]!=obj{clean=false;return false}
    narg=j;rootUses[rootID]=true
   }
   if narg<0{clean=false;return false}
   formal:=sig.Params().At(narg)
   slot,ok:=typedIRSharedDynamicLocal(p,b,target,formal)
   if !ok||target.Params[narg]!=slot{clean=false;return false}
   if existing:=q.localFormals[target];existing!=0&&existing!=slot{clean=false;return false}
   q.localFormals[target]=slot;q.workers[target]=true;formalObjects[formal]=target;workerUses[id]=true
   found:=false
   for _,field:=range target.Decl.Type.Params.List{for _,arg:=range field.Names{
    if source.Info.Defs[arg]==formal{if found||!typeUse(field.Type,q.pointer){clean=false;return false};found=true}
   }}
   if !found||expected[p.SpanNode(c)]!=nil{clean=false;return false}
   expected[p.SpanNode(c)]=x;launchArg[x]=narg;launchTarget[x]=target
  }
  return true
 })
 if !clean||len(expected)==0||len(expected)>64||literalMode&&len(byLiteral)!=len(q.workers){return bad()}
 uses:=map[IRSpan]*typedIRWaitGroupUse{}
 deferredUses:=map[*ast.DeferStmt]*typedIRWaitGroupUse{}
 imports:=0
 workerObjects:=map[types.Object]bool{}
 for worker:=range q.workers{if !literalMode{workerObjects[p.Symbols[worker.Symbol].Object]=true}}
 // Every source occurrence of the root or its sole worker formal is
 // a direct immediate method or the already selected &root launch.
 for _,file:=range source.Files{
  parents:=parentNodes(file)
  for _,im:=range file.Imports{
   pn:=source.Info.PkgNameOf(im);if pn==nil||pn.Imported()!=stock||pn.Name()=="_"||pn.Name()=="."{return bad()};imports++
  }
  for id,bound:=range source.Info.Uses{
   if parents[id]==nil{continue}
   if bound==entryObject||bound==types.Universe.Lookup("recover")||workerObjects[bound]&&!workerUses[id]{return bad()}
   if bound!=obj&&formalObjects[bound]==nil{continue}
   if bound==obj&&rootUses[id]{continue}
   owner:=byDecl[typedIRFrozenArraySourceOwner(parents,id)]
   if literalMode{if lit,ok:=typedIRNearestOwner(parents,id).(*ast.FuncLit);ok{owner=byLiteral[lit]}}
   receiverType:=types.Type(record)
   if bound==obj{if owner!=entry&&(!literalMode||!q.workers[owner]){return bad()}}else{
    if owner!=formalObjects[bound]{return bad()};receiverType=q.pointer
   }
   sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.X!=id{return bad()}
   selection:=source.Info.Selections[sel]
   if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||!types.Identical(selection.Recv(),receiverType)||
    source.Info.Uses[sel.Sel]!=selection.Obj(){return bad()}
   method,_:=selection.Obj().(*types.Func);kind,_,ok:=q.method(method)
   if !ok||owner==entry&&kind=="Done"||owner!=entry&&kind!="Done"{return bad()}
   call,ok:=parents[sel].(*ast.CallExpr);if !ok||call.Fun!=sel||call.Ellipsis.IsValid(){return bad()}
   deferred,ok:=typedIRLiteralWaitGroupCallParent(parents,call)
   if !ok||uses[p.SpanNode(sel)]!=nil{return bad()}
   use:=&typedIRWaitGroupUse{source:call,deferred:deferred,selector:sel,receiver:id,method:method,owner:owner}
   if deferred!=nil{
    if !literalMode||!q.workers[owner]||kind!="Done"||deferredUses[deferred]!=nil{return bad()}
    deferredUses[deferred]=use
   }
   uses[p.SpanNode(sel)]=use;allowed[sel.Sel]=true
  }
  for _,g:=range file.Comments{for _,comment:=range g.List{
   if comment==nil||len(comment.Text)>=5&&comment.Text[:5]=="//go:"{return bad()}
  }}
 }
 if imports!=1||len(uses)!=2+len(q.workers){return bad()}
 q.deferredLiteral=len(deferredUses)!=0
 if q.deferredLiteral{
  if !literalMode||len(deferredUses)!=len(q.workers){return bad()}
  // Deferred Done is a normal-completion profile, not arbitrary
  // unwinding or an owner for unrelated deferred/unknown invocations.
  // Reject other actual worker call expressions and all source close,
  // panic or recover uses (including unreachable source). The sole
  // captured channel can block, but no selected path closes it.
  deferredCalls:=map[*ast.CallExpr]bool{}
  for stmt,use:=range deferredUses{if stmt.Call!=use.source||!q.workers[use.owner]||deferredCalls[use.source]{return bad()};deferredCalls[use.source]=true}
  for _,file:=range source.Files{
   parents:=parentNodes(file)
   clean:=true
   ast.Inspect(file,func(n ast.Node)bool{
    if n==nil||!clean{return false}
    switch x:=n.(type){
    case *ast.DeferStmt:if deferredUses[x]==nil{clean=false}
    case *ast.CallExpr:
     lit,ok:=typedIRNearestOwner(parents,x).(*ast.FuncLit)
     if ok&&q.workers[byLiteral[lit]]&&!deferredCalls[x]{clean=false}
    case *ast.Ident:
     obj:=source.Info.Uses[x]
     if obj==types.Universe.Lookup("close")||obj==types.Universe.Lookup("panic")||obj==types.Universe.Lookup("recover"){clean=false}
    }
    return clean
   })
   if !clean{return bad()}
  }
 }
 for id,bound:=range source.Info.Uses{
  pn,_:=bound.(*types.PkgName)
  if (pn!=nil&&pn.Imported()==stock||bound!=nil&&bound.Pkg()==stock)&&!allowed[id]{return bad()}
 }
 // Exact declaration/zero/store geometry. Ordinary lowerer also
 // creates one unused identifier Place while collecting var names.
 ep:=frames[entry];if ep==nil{return bad()}
 var initialize typedIRSharedDynamicPoint
 initPlace,unusedPlace:=IRPlaceID(0),IRPlaceID(0)
 var initValue IRValueID
 declSpan:=p.SpanNode(decl)
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRDeclare||op.Symbol!=root{continue}
  if initialize.block!=0||op.Span!=declSpan||op.Type!=sym.Type||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||j+2>=len(block.Instrs){return bad()}
  zero,store:=block.Instrs[j+1],block.Instrs[j+2]
  if zero.Op!=IRZero||zero.Type!=sym.Type||zero.Span!=declSpan||len(zero.Inputs)!=0||len(zero.Results)!=1||len(zero.Places)!=0||
    store.Op!=IRStore||store.Span!=declSpan||len(store.Inputs)!=1||store.Inputs[0]!=zero.Results[0]||len(store.Places)!=1||len(store.Results)!=0||
    !typedIRLocalWaitGroupSlot(p,entry,root,store.Places[0],declSpan)||!q.value(entry,zero.Results[0],record)||ep.uses[zero.Results[0]]!=1{return bad()}
  initPlace,initValue=store.Places[0],zero.Results[0]
  initialize=typedIRSharedDynamicPoint{block:block.ID,at:j+2}
  for at:=j;at<=j+2;at++{q.localInit[typedIRRecoverSite{owner:entry,block:block.ID,index:at}]=typedIRRecoverCopiedInstruction(block.Instrs[at])}
 }}
 if !typedIRWaitGroupOnce(ep,initialize){return bad()}
 var add,wait typedIRSharedDynamicPoint
 count,launches:=0,0
 done:=map[*IRFunction]bool{}
 seenUses:=map[*typedIRWaitGroupUse]bool{}
 var launchPoints []typedIRSharedDynamicPoint
 // Bind each physically sampled input at the actual exact direct
 // launch, then bind all exact stock method samples.
 for _,f:=range p.Functions{
  valueUses:=map[IRValueID]int{};placeUses:=map[IRPlaceID]int{}
  for _,block:=range f.Blocks[1:]{
   for _,v:=range block.Term.Inputs{valueUses[v]++}
   for _,op:=range block.Instrs{
    for _,v:=range op.Inputs{valueUses[v]++}
    if op.Callee!=0{valueUses[op.Callee]++}
    for _,pl:=range op.Places{placeUses[pl]++}
    for _,row:=range op.SelectCases{if row.Channel!=0{valueUses[row.Channel]++};if row.Send!=0{valueUses[row.Send]++}}
   }
  }
  for _,pl:=range f.Places[1:]{if pl.Parent!=0{placeUses[pl.Parent]++};if pl.Base!=0{valueUses[pl.Base]++};if pl.Index!=0{valueUses[pl.Index]++}}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Symbol==p.Entry||op.Instance==entry.Instance&&(!literalMode||op.Op!=IRGoClosure){return bad()}
   if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&(q.localRecordType(p,p.Symbols[op.Symbol].Type)||q.pointerType(p,p.Symbols[op.Symbol].Type)){
    if f!=entry||op.Symbol!=root||op.Op!=IRDeclare||!reflect.DeepEqual(q.localInit[typedIRRecoverSite{owner:f,block:block.ID,index:j}],op){return bad()}
   }
   if (!literalMode&&op.Op==IRGoClosure)||(literalMode&&op.Op==IRGo)||op.Op==IRGoIndirect||op.Op==IRGoMethod{return bad()}
   if op.Op==IRDefer{
    // The immediately preceding method proof must already have sealed
    // this exact original registration; no other defer is admitted.
    site:=typedIRRecoverSite{owner:f,block:block.ID,index:j}
    row,known:=q.sites[site]
    if !q.deferredLiteral||!q.workers[f]||!known||row.kind!="defer"||!reflect.DeepEqual(row.op,op){return bad()}
   }
   if literalMode&&op.Op==IRGoClosure{
    stmt:=expected[op.Span]
    if f!=entry||stmt==nil||launchTarget[stmt]!=p.Function(op.Symbol)||op.Instance!=entry.Instance{return bad()}
    n:=launchArg[stmt]
    site,row,ok:=q.literalSample(f,block.ID,j,n,op,stmt,ep,valueUses,placeUses)
    if !ok{return bad()};if _,dup:=q.sites[site];dup{return bad()};q.sites[site]=row
    point:=typedIRSharedDynamicPoint{block:block.ID,at:j}
    if !typedIRWaitGroupOnce(ep,point){return bad()}
    key:=typedIRRecoverSite{owner:f,block:block.ID,index:j}
    q.spawns[key]=typedIRRecoverCopiedInstruction(op);q.localSpawnArgs[key]=n
    if !typedIRLocalWaitGroupSpawnSend(p,f,block.ID,j,op,q){return bad()}
    launches++;launchPoints=append(launchPoints,point);delete(expected,op.Span)
   }
   if op.Op==IRGo{
    stmt:=expected[op.Span]
    if f!=entry||stmt==nil||launchTarget[stmt]!=p.Function(op.Symbol)||verifyTypedIRGoInstruction(p,f,op)!=nil{return bad()}
    target:=launchTarget[stmt]
    ref,known:=b.Graph.Resolve(f.Instance,stmt.Call.Fun)
    if !known||ref.Kind!=typedIRDirectFunction||ref.Instance!=op.Instance||target.Instance!=op.Instance||ref.Origin!=p.Symbols[op.Symbol].Object{return bad()}
    n:=launchArg[stmt];if n<0||n>=len(op.Inputs)||target.Params[n]!=q.localFormals[target]{return bad()}
    arg:=ast.Unparen(stmt.Call.Args[n]).(*ast.UnaryExpr);ident:=ast.Unparen(arg.X).(*ast.Ident)
    id:=op.Inputs[n];pt,ok:=ep.defs[id]
    physical:=pt.op
    if !ok||pt.block!=block.ID||pt.at>=j||physical.Op!=IRAddress||physical.Span!=p.SpanNode(arg)||physical.Symbol!=0||physical.Instance!=0||physical.Callee!=0||
      physical.Closure!=0||physical.Receiver!=IRReceiverNone||physical.DeclaringReceiver!=0||len(physical.FieldPath)!=0||physical.Spread||physical.Ellipsis||
      len(physical.Inputs)!=0||len(physical.Results)!=1||physical.Results[0]!=id||len(physical.Places)!=1||
      !q.pointerType(p,physical.Type)||!q.value(f,id,q.pointer)||f.Values[id].Type!=physical.Type||f.Values[id].Span!=physical.Span||
      valueUses[id]!=1||placeUses[physical.Places[0]]!=1||!typedIRLocalWaitGroupSlot(p,f,root,physical.Places[0],p.SpanNode(ident)){return bad()}
    site:=typedIRRecoverSite{owner:f,block:block.ID,index:pt.at}
    if _,dup:=q.sites[site];dup{return bad()}
    q.sites[site]=typedIRWaitGroupSite{kind:"address",op:typedIRRecoverCopiedInstruction(physical),rootPlace:f.Places[physical.Places[0]]}
    point:=typedIRSharedDynamicPoint{block:block.ID,at:j}
    if !typedIRWaitGroupOnce(ep,point){return bad()}
    key:=typedIRRecoverSite{owner:f,block:block.ID,index:j}
    q.spawns[key]=typedIRRecoverCopiedInstruction(op);q.localSpawnArgs[key]=n
    if !typedIRLocalWaitGroupSpawnSend(p,f,block.ID,j,op,q){return bad()}
    launches++;launchPoints=append(launchPoints,point);delete(expected,op.Span)
   }
   if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object!=nil&&p.Symbols[op.Symbol].Object.Pkg()==stock{
    use:=uses[op.Span]
    if use==nil||seenUses[use]||op.Op!=IRMethodRef{return bad()}
    call,n,ok:=q.checkedUse(f,use,block.ID,j,valueUses,placeUses)
    if !ok{return bad()};seenUses[use]=true
    switch use.method.Name(){
    case "Add":if f!=entry||add.block!=0{return bad()};add=typedIRSharedDynamicPoint{block:block.ID,at:call};count=n
    case "Wait":if f!=entry||wait.block!=0{return bad()};wait=typedIRSharedDynamicPoint{block:block.ID,at:j-1}
    case "Done":if !q.workers[f]||done[f]||!typedIRWaitGroupOnce(frames[f],typedIRSharedDynamicPoint{block:block.ID,at:call}){return bad()};done[f]=true
    }
   }
   if op.Symbol!=0&&q.workers[p.Function(op.Symbol)]&&op.Op!=IRGo&&(!literalMode||op.Op!=IRGoClosure){return bad()}
  }}
  // Complete related symbol, place and value census. The sole unused
  // identifier placeholder comes from the actual zero declaration.
  for _,pl:=range f.Places[1:]{
   if pl.Symbol!=root&&!q.localRecordType(p,pl.Type)&&!q.pointerType(p,pl.Type){continue}
   if f==entry&&pl.ID==initPlace{if placeUses[pl.ID]!=1{return bad()};continue}
   if f==entry&&placeUses[pl.ID]==0&&typedIRLocalWaitGroupSlot(p,f,root,pl.ID,p.SpanNode(decl.Names[0])){
    if unusedPlace!=0{return bad()};unusedPlace=pl.ID;continue
   }
   found:=false
   for site,row:=range q.sites{if site.owner==f&&(row.kind=="address"||row.kind=="receiverLoad"||literalMode&&row.kind=="capture")&&len(row.op.Places)==1&&row.op.Places[0]==pl.ID{found=true}}
   if !found{return bad()}
  }
  for _,v:=range f.Values[1:]{
   if !q.localRecordType(p,v.Type)&&!q.pointerType(p,v.Type){continue}
   if f==entry&&v.ID==initValue{continue}
   found:=false
   for site,row:=range q.sites{if site.owner==f&&(row.kind=="address"||row.kind=="receiverLoad"||literalMode&&row.kind=="capture")&&len(row.op.Results)==1&&row.op.Results[0]==v.ID{found=true}}
   if !found{return bad()}
  }
  for group,ids:=range [][]IRSymbolID{f.Params,f.Locals,f.Results,[]IRSymbolID{f.Receiver},f.Captures,f.CapturedCells}{for _,id:=range ids{
   if id==0{continue}
   if int(id)>=len(p.Symbols){return bad()}
   if !q.localRecordType(p,p.Symbols[id].Type)&&!q.pointerType(p,p.Symbols[id].Type){continue}
   if group==1&&f==entry&&id==root||group==0&&q.localFormals[f]==id||literalMode&&id==root&&(group==5&&f==entry||group==4&&q.workers[f]){continue};return bad()
  }}
 }
 if q.deferredLiteral{
  // Complete physical worker effect census. The independently checked
  // WG method production and registration are the sole opaque effects;
  // ordinary symbol-local scalar/branch/channel operations need no
  // new trap, indirect invocation, pointer or worker lifetime grant.
  for f:=range q.workers{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if q.ownsInstruction(f,block.ID,j,op){continue}
   switch op.Op{
   case IRConst,IRDeclare,IRZero,IRTuple,IRExtract,IRChanSend,IRChanRecv,IRIsNil:
   case IRLoad,IRStore:
    if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||f.Places[op.Places[0]].Kind!=IRPlaceSymbol{return bad()}
   case IRUnary:
    switch op.Token{case token.ADD,token.SUB,token.NOT,token.XOR:default:return bad()}
   case IRBinary:
    switch op.Token{
    case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:
    default:return bad()
    }
   default:return bad()
   }
  }}}
 }
 if launches==0||len(expected)!=0||unusedPlace==0||len(seenUses)!=len(uses)||len(done)!=len(q.workers)||count!=launches||
  !typedIRWaitGroupOnce(ep,add)||!typedIRWaitGroupOnce(ep,wait)||!ep.pointBefore(initialize,add)||!ep.pointBefore(add,wait){return bad()}
 for site,row:=range q.sites{if site.owner==entry&&(row.kind=="address"||literalMode&&row.kind=="capture")&&!ep.pointBefore(initialize,typedIRSharedDynamicPoint{block:site.block,at:site.index}){return bad()}}
 for _,point:=range launchPoints{if !ep.pointBefore(add,point)||!ep.pointBefore(point,wait){return bad()}}
 if err:=typedIRWaitGroupSourceProfile(s.profile,source.Type.Path());err!=nil{return nil,err}
 return q,nil
}
