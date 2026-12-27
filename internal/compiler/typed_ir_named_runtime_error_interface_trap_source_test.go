package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// One distinct neutral command, checked only. Independently join each
// ordinary source trap to its real finite dynamic type, original local
// sample, actual physical operation and named owner registration. The
// existing ordinary planner is observed, not expanded. No Go or Rust
// application execution, no general dynamic value or recovery grant.
const typedIRRuntimeErrorTrapSource = `package main

type Packet struct{
 Code int
 Spare []int
}
var observations int

func observe(want string){
 v:=recover()
 if v==nil{panic("missing runtime panic")}
 got:=v.(error).Error()
 if got!=want{panic("want: "+want+"; have: "+got)}
 observations++
 println(got)
}
func badAssert(){
 defer observe("interface conversion: interface {} is int, not float32")
 var item int=17
 v:=any(item)
 println(v.(float32))
}
func badCompare(){
 defer observe("runtime error: comparing uncomparable type main.Packet")
 var item Packet
 v:=any(item)
 println(v!=v)
}
func badMap(){
 defer observe("runtime error: hash of unhashable type main.Packet")
 var item Packet
 v:=any(item)
 m:=make(map[any]int)
 m[v]=1
}
func safe(){
 var item int=17
 v:=any(item)
 println(v.(int),v==v)
 m:=make(map[any]int)
 m[v]=5
 println(m[v])
}
func main(){
 safe()
 badAssert()
 badCompare()
 badMap()
 println("continued",observations)
}
`

func TestTypedIRRuntimeErrorTrapSourceGeometry(t *testing.T){
 p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,typedIRRuntimeErrorTrapSource)
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Decl==nil||entry.Decl.Name.Name!="main"{t.Fatal("actual ordinary entry missing")}
 src:=p.SourcePackage(entry.Package)
 if src==nil||src.Info==nil||src.Type==nil||!src.Type.Complete(){t.Fatal("actual checked source package missing")}
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 anyType:=types.Universe.Lookup("any").Type()
 packet:=src.Type.Scope().Lookup("Packet")
 if packet==nil||packet.Type()==nil||types.Comparable(packet.Type()){t.Fatal("actual checked noncomparable named Packet missing")}
 named,ok:=packet.Type().(*types.Named)
 if !ok||named.Obj()!=packet||named.Obj().Pkg()!=src.Type{t.Fatal("different checked nominal source owner")}
 structure,ok:=named.Underlying().(*types.Struct)
 if !ok||structure.NumFields()!=2||structure.Field(1).Name()!="Spare"{t.Fatal("different checked noncomparable record")}
 if _,ok:=structure.Field(1).Type().Underlying().(*types.Slice);!ok{t.Fatal("actual noncomparable slice field missing")}
 valueType:=func(f *IRFunction,id IRValueID)types.Type{
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
  ty:=f.Values[id].Type
  if ty==0||int(ty)>=len(p.Types)||p.Types[ty].ID!=ty{return nil}
  return p.Types[ty].Go
 }
 typeAt:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 frames:=map[string]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil||f.Decl==nil{continue}
  if frames[f.Decl.Name.Name]!=nil{t.Fatal("duplicate actual source frame",f.Decl.Name.Name)}
  frames[f.Decl.Name.Name]=f
 }
 observer:=frames["observe"]
 if observer==nil||observer.Decl==nil||len(observer.Params)!=1||len(observer.Results)!=0{t.Fatal("actual named observer missing")}
 observerObject,ok:=src.Info.Defs[observer.Decl.Name].(*types.Func)
 if !ok||observerObject==nil||p.Symbols[observer.Symbol].Object!=observerObject{t.Fatal("different exact named observer object")}
 observerSig,ok:=observerObject.Type().(*types.Signature)
 if !ok||observerSig.Params().Len()!=1||!same(observerSig.Params().At(0).Type(),types.Typ[types.String]){t.Fatal("different actual observer signature")}
 cases:=[]struct{name string;dynamic types.Type;asc,eq,maps,lookups,uses int;deferred bool}{
  {"badAssert",types.Typ[types.Int],1,0,0,0,1,true},
  {"badCompare",packet.Type(),0,1,0,0,2,true},
  {"badMap",packet.Type(),0,0,1,0,1,true},
  {"safe",types.Typ[types.Int],1,1,1,1,5,false},
 }
 actualEntryCalls:=map[*IRFunction]int{}
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRCall||op.Symbol==0{continue}
  target:=p.Function(op.Symbol)
  if target!=nil{
   if typedIRRecoverDirect(p,q,entry,op)!=target{t.Fatal("different actual checked entry target")}
   actualEntryCalls[target]++
  }
 }}
 if len(actualEntryCalls)!=len(cases){t.Fatal("different actual entry direct-call roster")}
 for _,row:=range cases{
  if actualEntryCalls[frames[row.name]]!=1{t.Fatal("actual checked entry does not call exact test owner once",row.name)}
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  f:=frames[row.name]
  if f==nil||f.Body==nil||f.Decl==nil||p.Function(f.Symbol)!=f||f.Package!=entry.Package{t.Fatal("missing exact ordinary frame")}
  var bind,mapBind,mapWrite *ast.AssignStmt
  var boxCall,mapMake *ast.CallExpr
  var boxedID,itemID,mapID *ast.Ident
  var assertions []*ast.TypeAssertExpr
  var compares []*ast.BinaryExpr
  var mapIndexes []*ast.IndexExpr
  var sourceDefers []*ast.DeferStmt
  // First recover the actual original checked binding objects. Source
  // names here only identify this neutral test, never product policy.
  ast.Inspect(f.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.AssignStmt)
   if !ok||x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
   lhs,lok:=ast.Unparen(x.Lhs[0]).(*ast.Ident)
   call,cok:=ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
   if !lok||!cok{return true}
   fun,fok:=ast.Unparen(call.Fun).(*ast.Ident)
   if !fok{return true}
   if src.Info.Uses[fun]==types.Universe.Lookup("any"){
    if bind!=nil||len(call.Args)!=1{t.Fatal("different original single finite box conversion")}
    id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok||!src.Info.Types[call.Fun].IsType()||
       !same(src.Info.TypeOf(call),anyType)||!same(src.Info.TypeOf(id),row.dynamic){t.Fatal("different actual checked finite box source")}
    bind,boxCall,boxedID,itemID=x,call,lhs,id
   }else if src.Info.Uses[fun]==types.Universe.Lookup("make"){
    if mapBind!=nil||len(call.Args)!=1||!src.Info.Types[call.Args[0]].IsType(){t.Fatal("different actual fresh map source")}
    mapBind,mapMake,mapID=x,call,lhs
   }
   return true
  })
  if bind==nil||boxCall==nil||boxedID==nil||itemID==nil{t.Fatal("checked original finite interface assignment missing")}
  boxedObj,bok:=src.Info.Defs[boxedID].(*types.Var)
  itemObj,iok:=src.Info.Uses[itemID].(*types.Var)
  if !bok||!iok||boxedObj==nil||itemObj==nil||boxedObj==itemObj||!same(boxedObj.Type(),anyType)||!same(itemObj.Type(),row.dynamic){t.Fatal("different actual distinct checked source objects")}
  isBoxed:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&src.Info.Uses[id]==boxedObj}
  var mapObj *types.Var;var mapType types.Type
  if row.maps!=0{
   if mapBind==nil||mapMake==nil||mapID==nil{t.Fatal("actual map source missing")}
   mapObj,_=src.Info.Defs[mapID].(*types.Var);mapType=src.Info.TypeOf(mapMake)
   if mapObj==nil||!same(mapObj.Type(),mapType)||mapType==nil{t.Fatal("different map source object")}
   m,ok:=mapType.Underlying().(*types.Map)
   if !ok||!same(m.Key(),anyType)||!same(m.Elem(),types.Typ[types.Int]){t.Fatal("different checked map signature")}
  }else if mapBind!=nil{t.Fatal("unexpected actual fresh map source")}
  isMap:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return mapObj!=nil&&ok&&src.Info.Uses[id]==mapObj}
  uses:=0;mapUses:=0
  ast.Inspect(f.Body,func(n ast.Node)bool{
   switch x:=n.(type){
   case *ast.Ident:
    if src.Info.Uses[x]==boxedObj{uses++};if mapObj!=nil&&src.Info.Uses[x]==mapObj{mapUses++}
   case *ast.TypeAssertExpr:
    if isBoxed(x.X){if x.Type==nil||!src.Info.Types[x.Type].IsType(){t.Fatal("different actual single-result checked assertion")};assertions=append(assertions,x)}
   case *ast.BinaryExpr:
    if isBoxed(x.X)&&isBoxed(x.Y){
     if x.Op!=token.EQL&&x.Op!=token.NEQ{t.Fatal("different checked equality token")};compares=append(compares,x)
    }
   case *ast.IndexExpr:
    if isMap(x.X)&&isBoxed(x.Index){mapIndexes=append(mapIndexes,x)}
   case *ast.AssignStmt:
    if x.Tok==token.ASSIGN&&len(x.Lhs)==1&&len(x.Rhs)==1{
     if ix,ok:=ast.Unparen(x.Lhs[0]).(*ast.IndexExpr);ok&&isMap(ix.X)&&isBoxed(ix.Index){
      if mapWrite!=nil{t.Fatal("duplicate exact map store source")};mapWrite=x
     }
    }
   case *ast.DeferStmt:
    sourceDefers=append(sourceDefers,x)
   }
   return true
  })
  if uses!=row.uses||len(assertions)!=row.asc||len(compares)!=row.eq||len(mapIndexes)!=row.maps+row.lookups||
     row.maps!=0&&(mapWrite==nil||mapUses!=len(mapIndexes)){t.Fatal("actual complete checked source-use/trap roster differs",uses,mapUses,len(assertions),len(compares),len(mapIndexes))}
  objectSlot:=func(obj *types.Var)IRSymbolID{
   t.Helper();var id IRSymbolID
   for _,slot:=range f.Locals{if p.Symbols[slot].Object==obj{
    if id!=0{t.Fatal("duplicate actual checked local slot")};id=slot
   }}
   if id==0||q.familyBindings.locals[f.Instance][obj]!=id||!same(typeAt(p.Symbols[id].Type),obj.Type()){t.Fatal("missing exact original source-bound local slot")}
   return id
  }
  boxedSlot,itemSlot:=objectSlot(boxedObj),objectSlot(itemObj)
  var mapSlot IRSymbolID
  if mapObj!=nil{mapSlot=objectSlot(mapObj)}
  whole:=func(id IRPlaceID,slot IRSymbolID,want types.Type)bool{
   if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
   return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&same(typeAt(pl.Type),want)
  }
  defs:=map[IRValueID]typedIRRecoverSite{}
  var all []typedIRRecoverSite
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
   at:=typedIRRecoverSite{f,b.ID,j};all=append(all,at)
   for _,id:=range op.Results{if defs[id].owner!=nil{t.Fatal("multiple actual SSA producers")};defs[id]=at}
  }}
  atOp:=func(at typedIRRecoverSite)(IRInstr,bool){
   if at.owner!=f||at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return IRInstr{},false}
   return f.Blocks[at.block].Instrs[at.index],true
  }
  exact:=func(opcode IROp,node ast.Node)(typedIRRecoverSite,IRInstr){
   t.Helper();var at typedIRRecoverSite;var got IRInstr
   for _,site:=range all{i,_:=atOp(site);if i.Op==opcode&&i.Span==p.SpanNode(node){
    if at.owner!=nil{t.Fatal("multiple actual exact source operations",opcode,p.SpanNode(node))};at,got=site,i
   }}
   if at.owner==nil{t.Fatal("actual exact source operation missing",opcode,p.SpanNode(node))};return at,got
  }
  soleUse:=func(id IRValueID,target typedIRRecoverSite)bool{
   count:=0
   for _,site:=range all{i,_:=atOp(site);for _,v:=range i.Inputs{if v==id{if site!=target{return false};count++}}
    if i.Callee==id{return false}
   }
   for _,b:=range f.Blocks[1:]{for _,v:=range b.Term.Inputs{if v==id{return false}}}
   for _,pl:=range f.Places[1:]{if pl.Base==id||pl.Index==id{return false}}
   return count==1
  }
  onePlaceUse:=func(value IRValueID,place IRPlaceID,index bool)bool{
   n:=0
   for _,site:=range all{i,_:=atOp(site);for _,v:=range i.Inputs{if v==value{return false}};if i.Callee==value{return false}}
   for _,b:=range f.Blocks[1:]{for _,v:=range b.Term.Inputs{if v==value{return false}}}
   for _,pl:=range f.Places[1:]{
    if pl.Base==value{if index||pl.ID!=place{return false};n++}
    if pl.Index==value{if !index||pl.ID!=place{return false};n++}
   }
   return n==1
  }
  oneStore:=func(slot IRSymbolID,want types.Type,binding *ast.AssignStmt,producer typedIRRecoverSite,value IRValueID)(typedIRRecoverSite,map[IRValueID]typedIRRecoverSite){
   t.Helper();var decl,store typedIRRecoverSite;loads:=map[IRValueID]typedIRRecoverSite{}
   for _,pl:=range f.Places[1:]{if pl.Symbol==slot&&!whole(pl.ID,slot,want){t.Fatal("non-whole original local place")}}
   for _,site:=range all{i,_:=atOp(site)
    if i.Symbol==slot{
     if i.Op!=IRDeclare||decl.owner!=nil||i.Span!=p.SpanNode(binding)||!same(typeAt(i.Type),want){t.Fatal("different exact local declaration")};decl=site
    }
    for _,id:=range i.Places{if whole(id,slot,want){
     if len(i.Places)!=1{t.Fatal("multi-place original local occurrence")}
     switch i.Op{
     case IRStore:
      if store.owner!=nil||i.Span!=p.SpanNode(binding)||len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Results)!=0{t.Fatal("different unique whole local value store")};store=site
     case IRLoad:
      if len(i.Inputs)!=0||len(i.Results)!=1||!same(valueType(f,i.Results[0]),want)||loads[i.Results[0]].owner!=nil{t.Fatal("different whole local load")};loads[i.Results[0]]=site
     default:t.Fatal("unknown original local physical occurrence")
     }
    }}
   }
   if decl.owner!=f||store.owner!=f||!typedIRRecoverDominates(f,producer,decl)||!typedIRRecoverDominates(f,decl,store)||!soleUse(value,store){t.Fatal("actual original local constructor/declaration/store chronology differs")}
   for _,load:=range loads{if !typedIRRecoverDominates(f,store,load){t.Fatal("original immutable whole local load does not follow sole store")}}
   return store,loads
  }
  boxAt,box:=exact(IRBox,boxCall)
  if len(box.Inputs)!=1||len(box.Results)!=1||len(box.Places)!=0||!same(typeAt(box.Type),anyType)||!same(valueType(f,box.Results[0]),anyType)||!same(valueType(f,box.Inputs[0]),row.dynamic){t.Fatal("actual finite box input/result ABI differs")}
  sampleAt:=defs[box.Inputs[0]];sample,ok:=atOp(sampleAt)
  if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(sample.Places[0],itemSlot,row.dynamic)||
     sample.Span!=p.SpanNode(itemID)||!typedIRRecoverDominates(f,sampleAt,boxAt){t.Fatal("actual original checked concrete sample differs")}
  _,boxLoads:=oneStore(boxedSlot,anyType,bind,boxAt,box.Results[0])
  if len(boxLoads)!=row.uses{t.Fatal("actual whole finite interface load census differs",len(boxLoads),row.uses)}
  var dynamic *typedIRDynamicType
  for _,d:=range q.dynamic{if d!=nil&&same(d.Go,row.dynamic){
   if dynamic!=nil{t.Fatal("duplicate actual canonical dynamic type")};dynamic=d
  }}
  if dynamic==nil||!q.boxed[dynamic.ID]||!same(typeAt(dynamic.ID),row.dynamic)||dynamic.Comparable!=types.Comparable(row.dynamic)||
     dynamic.Name!=types.TypeString(row.dynamic,func(pkg *types.Package)string{return pkg.Name()}){t.Fatal("different actual checked dynamic type identity/comparability/display")}
  seenLoads:=map[IRValueID]bool{}
  checkBoxLoad:=func(v IRValueID,expr ast.Expr,at typedIRRecoverSite){
   t.Helper();loadAt:=boxLoads[v];op,ok:=atOp(loadAt)
   if !isBoxed(expr)||seenLoads[v]||!ok||op.Span!=p.SpanNode(expr)||!typedIRRecoverDominates(f,loadAt,at){t.Fatal("actual original checked finite local load/consumer differs",expr)}
   seenLoads[v]=true
  }
  for _,expr:=range assertions{
   at,op:=exact(IRTypeAssert,expr);target:=src.Info.TypeOf(expr.Type)
   if len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||!same(typeAt(op.Type),target)||!same(valueType(f,op.Results[0]),target)||!same(src.Info.TypeOf(expr),target){t.Fatal("different actual single-result asserted concrete type")}
   checkBoxLoad(op.Inputs[0],expr.X,at)
   if !soleUse(op.Inputs[0],at){t.Fatal("other actual assertion input use")}
   if row.deferred{
    if same(dynamic.Go,target)||!same(target,types.Typ[types.Float32]){t.Fatal("actual checked wrong concrete assertion not distinct")}
   }else if !same(dynamic.Go,target){t.Fatal("actual adjacent successful assertion types differ")}
  }
  for _,expr:=range compares{
   at,op:=exact(IRBinary,expr)
   if op.Token!=expr.Op||len(op.Inputs)!=2||op.Inputs[0]==op.Inputs[1]||len(op.Results)!=1||
      !same(typeAt(op.Type),src.Info.TypeOf(expr))||!same(valueType(f,op.Results[0]),src.Info.TypeOf(expr)){t.Fatal("actual checked interface equality row differs")}
   checkBoxLoad(op.Inputs[0],expr.X,at);checkBoxLoad(op.Inputs[1],expr.Y,at)
   if !soleUse(op.Inputs[0],at)||!soleUse(op.Inputs[1],at)||dynamic.Comparable==row.deferred{t.Fatal("actual same dynamic type equality/comparability control differs")}
  }
  if row.maps!=0{
   makeAt,makeOp:=exact(IRMake,mapMake)
   if makeOp.Symbol==0||p.Symbols[makeOp.Symbol].Object!=types.Universe.Lookup("make")||len(makeOp.Results)!=1||
      len(makeOp.Inputs)!=0||!same(typeAt(makeOp.Type),mapType)||!same(valueType(f,makeOp.Results[0]),mapType){t.Fatal("actual fresh checked map creation differs")}
   _,mapLoads:=oneStore(mapSlot,mapType,mapBind,makeAt,makeOp.Results[0])
   if len(mapLoads)!=len(mapIndexes){t.Fatal("actual whole immutable map header load census differs")}
   seenMap:=map[IRValueID]bool{}
   writeExpr:=ast.Unparen(mapWrite.Lhs[0]).(*ast.IndexExpr)
   for _,expr:=range mapIndexes{
    var site typedIRRecoverSite;var op IRInstr
    if expr==writeExpr{site,op=exact(IRStore,mapWrite);if len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different actual map store input")}}else{
     site,op=exact(IRMapLookup,expr);if len(op.Inputs)!=0||len(op.Results)!=1{t.Fatal("different actual map read result")}
    }
    if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){t.Fatal("actual unique map index place missing")}
    pl:=f.Places[op.Places[0]]
    if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(expr)||
       !same(typeAt(pl.Type),types.Typ[types.Int])||!same(valueType(f,pl.Base),mapType)||!same(valueType(f,pl.Index),anyType){t.Fatal("actual original map/key placed source ABI differs")}
    baseAt:=mapLoads[pl.Base];base,ok:=atOp(baseAt)
    if !ok||seenMap[pl.Base]||base.Span!=p.SpanNode(expr.X)||!typedIRRecoverDominates(f,baseAt,boxLoads[pl.Index])||!typedIRRecoverDominates(f,baseAt,site){t.Fatal("actual original fresh map sampled header differs")}
    seenMap[pl.Base]=true;checkBoxLoad(pl.Index,expr.Index,site)
    if !onePlaceUse(pl.Base,pl.ID,false)||!onePlaceUse(pl.Index,pl.ID,true)||dynamic.Comparable==row.deferred{t.Fatal("actual finite comparable/uncomparable fresh map key differs")}
   }
   if len(seenMap)!=len(mapLoads){t.Fatal("unaccounted actual map header load")}
  }
  if len(seenLoads)!=len(boxLoads){t.Fatal("unaccounted actual original finite local load")}
  physicalDefers:=0
  for _,site:=range all{i,_:=atOp(site);if i.Op==IRDefer{physicalDefers++}}
  if row.deferred{
   if len(sourceDefers)!=1||physicalDefers!=1{t.Fatal("actual sole source and physical named observer registration missing")}
   d:=sourceDefers[0]
   call:=d.Call;site,op:=exact(IRDefer,call);name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
   if !ok||src.Info.Uses[name]!=observerObject||len(call.Args)!=1||typedIRRecoverSourceCall(p,f,op,true)!=call||
      typedIRRecoverDirect(p,q,f,op)!=observer||!typedIRRecoverNamedArguments(p,f,site,op,call,observerSig){t.Fatal("different actual named observer registration")}
   expected:=""
   if row.asc!=0{expected="interface conversion: interface {} is "+dynamic.Name+", not float32"}
   if row.eq!=0{expected="runtime error: comparing uncomparable type "+dynamic.Name}
   if row.maps!=0{expected="runtime error: hash of unhashable type "+dynamic.Name}
   tv:=src.Info.Types[call.Args[0]]
   if expected==""||tv.Value==nil||tv.Value.Kind()!=constant.String||constant.StringVal(tv.Value)!=expected{t.Fatal("different independently checked observer expected marker")}
  }else if len(sourceDefers)!=0||physicalDefers!=0{t.Fatal("unexpected defer in adjacent ordinary controls")}
  t.Logf("actual finite checked source and physical trap/control geometry: %s %s comparable=%t",row.name,dynamic.Name,dynamic.Comparable)
 })}
 // Independent observation of the existing callback/whole recovery
 // source plan; no expected-refusal assertion suitable for promotion.
 callback,callbackOK:=typedIRRecoverErrorProjectionCandidate(p,q,observer)
 t.Logf("actual existing named callback candidate source gate=%t whole existing recovery plan=%t",callbackOK&&callback!=nil,prepareTypedIRRecover(p,q)!=nil)
 if verifyTypedIR(p)!=nil{t.Fatal("source-only geometry changed actual verified ordinary IR")}
}
