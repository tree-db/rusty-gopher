package compiler

import(
 "encoding/json"
 "go/ast"
 "go/constant"
 "go/types"
 "os/exec"
 "testing"
)

// Source-only measure a real dynamic aggregate record containing the
// descriptor returned by a repeated workerless captured callback.
// This adds no compiler grant: explicit authenticated heap profile
// only, checked original source/Place/SSA and ordered nested ranges.
func TestTypedIRWorkerlessCapturedRecordHeaderAggregateSource(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Datum struct{tag uint32;offset uint64;size uint32}
type Entry struct{sub uint8;ptrs []Datum}
type Walker struct{rows []Datum}
func(r *Walker) Each(fn func(Datum)error)error{
 for _,v:=range r.rows{if err:=fn(v);err!=nil{return err}}
 return nil
}
func main(){
 batches:=[][]Datum{{{0,100,1},{2,200,3},{3,300,4}},{{0,500,2}},{{4,400,5},{8,800,7}}}
 var tags []uint32
 var entries []Entry
 var initial []Datum
 total:=0
 for i,values:=range batches{
  var local []Datum
  r:=&Walker{rows:values}
  if err:=r.Each(func(d Datum)error{
   if d.tag==0{return nil}
   local=append(local,d);tags=append(tags,d.tag);return nil
  });err!=nil{return}
  if len(local)==0{continue}
  entries=append(entries,Entry{sub:uint8(i),ptrs:local})
  total+=len(local)
  if i==0{initial=local}
 }
 // A copied record retains its slice header while replacing another
 // entry's whole header leaves the retained alias intact.
 first:=entries[0]
 entries[0].ptrs=append(entries[0].ptrs,Datum{9,900,6})
 entries[0].ptrs[0].size=99
 first.ptrs[1].size=77
 println(len(entries),total,len(tags),entries[0].sub,entries[1].sub,len(first.ptrs),len(entries[0].ptrs),
  initial[0].size,initial[1].size,entries[0].ptrs[0].size,entries[0].ptrs[1].size)
 for _,e:=range entries{for _,d:=range e.ptrs{println(e.sub,d.tag,d.offset,d.size)}}
}
`)
 entry:=p.Function(p.Entry)
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual original ordinary caller missing")}
 source:=ix.base.source
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var result IRSymbolID
  for _,id:=range f.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()==name{
   if result!=0{t.Fatal("duplicate actual source symbol",name)};result=id
  }}
  if result==0{t.Fatal("actual source symbol missing",name)};return result
 }
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 named:=func(name string)*types.Named{
  t.Helper();obj:=source.Type.Scope().Lookup(name)
  if obj==nil{t.Fatal("actual named source type missing",name)}
  n,ok:=types.Unalias(obj.Type()).(*types.Named)
  if !ok{t.Fatal("actual named source type differs",name)};return n
 }
 datum,record:=named("Datum"),named("Entry")
 dt,ok:=datum.Underlying().(*types.Struct);rt,yes:=record.Underlying().(*types.Struct)
 if !ok||!yes||dt.NumFields()!=3||rt.NumFields()!=2||dt.Field(2).Name()!="size"||
    rt.Field(0).Name()!="sub"||!types.Identical(rt.Field(0).Type(),types.Typ[types.Uint8])||
    rt.Field(1).Name()!="ptrs"||!types.Identical(rt.Field(1).Type(),types.NewSlice(datum)){
  t.Fatal("actual checked aggregate record/descriptor type differs")
 }
 tags,leaf,entries,initial,first:=local(entry,"tags"),local(entry,"local"),local(entry,"entries"),local(entry,"initial"),local(entry,"first")
 var method,ctor,call IRInstr
 var methodAt,ctorAt,invocation typedIRStaticCallablePosition
 methods,ctors,calls:=0,0,0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRGo||op.Op==IRGoMethod||op.Op==IRGoClosure||op.Op==IRGoIndirect{t.Fatal("actual workerless original source gained worker")}
  if f!=entry{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch{
  case op.Op==IRMethodRef:methods++;method=op;methodAt=at
  case op.Op==IRMakeClosure:ctors++;ctor=op;ctorAt=at
  case op.Op==IRCall&&op.Callee!=0:calls++;call=op;invocation=at
  }
 }}}
 if methods!=1||ctors!=1||calls!=1||len(method.Inputs)!=1||len(method.Results)!=1||len(ctor.Results)!=1||len(ctor.Places)!=2||
    len(call.Inputs)!=1||len(call.Results)!=1||call.Callee!=method.Results[0]||call.Inputs[0]!=ctor.Results[0]||
    methodAt.block!=ctorAt.block||methodAt.index+1!=ctorAt.index||!frame.dominates(ctorAt,invocation)||
    frame.once(ctorAt.block)||!frame.graph().reachable(ctorAt.block)||!frame.graph().cyclic[ctorAt.block]{
  t.Fatal("actual original workerless repeated capture formation/receiver/argument differs")
 }
 checked,owner,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||owner!=source{t.Fatal("actual checked callback call missing")}
 actualCall:=checked.(*ast.CallExpr);sel,ok:=ast.Unparen(actualCall.Fun).(*ast.SelectorExpr)
 lit,yes:=ast.Unparen(actualCall.Args[0]).(*ast.FuncLit)
 if !ok||!yes||sel.Sel.Name!="Each"||len(actualCall.Args)!=1{t.Fatal("actual callback source form differs")}
 ref,ok:=b.Graph.Resolve(entry.Instance,sel)
 helper,target:=p.Function(method.Symbol),p.Function(ctor.Symbol);closure:=b.Graph.Closure(ctor.Closure)
 if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Selection!=source.Info.Selections[sel]||
    helper==nil||helper.Receiver==0||helper.Instance!=ref.Instance||helper.Decl==nil||
    helper.Decl.Name.Name!="Each"||target==nil||target.Body!=lit.Body||closure==nil||closure.Literal!=lit||
    closure.Instance!=entry.Instance||len(target.Captures)!=2||len(closure.Captures)!=2||len(entry.CapturedCells)!=2{
  t.Fatal("actual original helper/checked captured literal target differs")
 }
 seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if slot!=leaf&&slot!=tags||seen[slot]||!whole(entry,ctor.Places[k],slot)||
     p.Symbols[slot].Object!=closure.Captures[k].Var||!closure.Captures[k].SharedCell||closure.Captures[k].Owner!=entry.Decl{
   t.Fatal("actual selected independent local/outer capture cell differs")
  };seen[slot]=true
 }
 // The real concrete helper retains its ordinary immutable source
 // callback formal, with one physical reentered checked terminal.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||len(helper.Params)!=1||len(helper.Results)!=1{t.Fatal("actual original private helper frame missing")}
 formal:=helper.Params[0];formalObj:=p.Symbols[formal].Object
 if len(hf.symbolEffects[formal])!=0||len(hf.roots[formal])!=1{t.Fatal("actual immutable helper formal storage differs")}
 rootFormal:=hf.roots[formal][0]
 if !whole(helper,rootFormal,formal)||hf.projected[rootFormal]||len(hf.placeUses[rootFormal])!=1{t.Fatal("actual helper formal whole load roster differs")}
 loadAt:=hf.placeUses[rootFormal][0];load,ok:=hf.instruction(loadAt)
 if !ok||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1{t.Fatal("actual helper formal SSA missing")}
 use:=hi.base.uses[load.Results[0]];terminalAt:=typedIRStaticCallablePosition{use.block,use.index};terminal,ok:=hf.instruction(terminalAt)
 if !ok||use.forbidden||use.calls!=1||len(hf.inputUses[load.Results[0]])!=0||!hf.nonInput[load.Results[0]]||
    terminal.Op!=IRCall||terminal.Callee!=load.Results[0]||len(terminal.Inputs)!=1||len(terminal.Results)!=1||
    !hf.dominates(loadAt,terminalAt)||hf.once(terminalAt.block)||!hf.graph().reachable(terminalAt.block)||
    !hf.graph().cyclic[terminalAt.block]||!types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Inputs[0]),datum)||
    !types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Results[0]),types.Universe.Lookup("error").Type()){
  t.Fatal("actual original repeated by-value helper terminal differs")
 }
 terminalExpr,terminalSource,_,ok:=hi.base.sourceLookup(terminal.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||terminalSource!=hi.base.source{t.Fatal("actual terminal checked source missing")}
 ce:=terminalExpr.(*ast.CallExpr);id,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
 if !ok||terminalSource.Info.Uses[id]!=formalObj||p.SpanNode(id)!=load.Span||
    len(census.checkedUses(terminalSource,formalObj))!=1{t.Fatal("actual complete original formal lexical terminal use differs")}
 // Actual callback independently appends its by-value record and selected
 // tag to the two exact whole captured headers; no extra capture cells.
 if len(target.Params)!=1||!types.Identical(typedIRMethodSiteType(p,p.Symbols[target.Params[0]].Type),datum){t.Fatal("actual captured callback record formal differs")}
 targetDefs:=map[IRValueID]IRInstr{};writes:=map[IRSymbolID]bool{}
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
  if _,dup:=targetDefs[v];dup{t.Fatal("actual duplicate callback producer")};targetDefs[v]=op
 }}}
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
  var slot IRSymbolID;for _,id:=range []IRSymbolID{leaf,tags}{if whole(target,op.Places[0],id){slot=id}}
  if slot==0{continue}
  prod:=targetDefs[op.Inputs[0]]
  if writes[slot]||prod.Op!=IRAppend||prod.Spread||len(prod.Inputs)!=2||len(prod.Results)!=1{t.Fatal("actual capture append/store differs")}
  base,elem:=targetDefs[prod.Inputs[0]],targetDefs[prod.Inputs[1]]
  if base.Op!=IRLoad||len(base.Places)!=1||!whole(target,base.Places[0],slot)||elem.Op!=IRLoad||len(elem.Places)!=1{t.Fatal("actual capture append operands differ")}
  if slot==leaf&&!whole(target,elem.Places[0],target.Params[0]){t.Fatal("actual capture record value differs")}
  if slot==tags{
   field:=target.Places[elem.Places[0]]
   if field.Kind!=IRPlaceField||len(field.Field)!=1||field.Field[0]!=0||!whole(target,field.Parent,target.Params[0]){t.Fatal("actual captured tag field root differs")}
  }
  writes[slot]=true
 }}
 if len(writes)!=2{t.Fatal("actual independent dual captured append stores missing")}
 // Exact whole-symbol loads and literal indices in the original
 // caller's physical aggregate Place ancestry.
 loadValue:=func(v IRValueID,slot IRSymbolID)bool{
  op,ok:=ix.producer(v)
  return ok&&op.Op==IRLoad&&len(op.Places)==1&&whole(entry,op.Places[0],slot)
 }
 number:=func(v IRValueID,want int64)bool{
  op,ok:=ix.producer(v)
  if !ok||op.Op!=IRConst||op.Constant==nil{return false}
  value,ok:=constant.Int64Val(op.Constant);return ok&&value==want
 }
 recordsIndex:=func(id IRPlaceID,k int64)bool{
  if id==0||int(id)>=len(entry.Places){return false}
  pl:=entry.Places[id]
  return pl.Kind==IRPlaceIndex&&pl.Parent==0&&loadValue(pl.Base,entries)&&number(pl.Index,k)
 }
 headerPlace:=func(id IRPlaceID,fromFirst bool)bool{
  if id==0||int(id)>=len(entry.Places){return false};pl:=entry.Places[id]
  if pl.Kind!=IRPlaceField||pl.Base!=0||len(pl.Field)!=1||pl.Field[0]!=1{return false}
  if fromFirst{return whole(entry,pl.Parent,first)}
  return recordsIndex(pl.Parent,0)
 }
 indexedDesc:=func(id IRPlaceID,oldFirst,oldInitial bool,k int64)bool{
  if id==0||int(id)>=len(entry.Places){return false}
  pl:=entry.Places[id];if pl.Kind!=IRPlaceIndex||pl.Parent!=0||!number(pl.Index,k){return false}
  base,ok:=ix.producer(pl.Base)
  if !ok||base.Op!=IRLoad||len(base.Places)!=1{return false}
  if oldInitial{return whole(entry,base.Places[0],initial)}
  return headerPlace(base.Places[0],oldFirst)
 }
 var recordAppend,initialStore,firstStore,rebind,newWrite,oldWrite typedIRStaticCallablePosition
 appendCount:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRAppend{appendCount++}
  if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
  pl:=entry.Places[op.Places[0]];prod,ok:=ix.producer(op.Inputs[0])
  if !ok{t.Fatal("actual original caller store producer missing")}
  if whole(entry,op.Places[0],initial)&&prod.Op!=IRZero{
   if initialStore.block!=0||!loadValue(op.Inputs[0],leaf)||!frame.dominates(invocation,at){t.Fatal("actual initial local header saved in original caller differs")}
   initialStore=at
  }
  if whole(entry,op.Places[0],first){
   if firstStore.block!=0||prod.Op!=IRLoad||len(prod.Places)!=1||!recordsIndex(prod.Places[0],0)||!frame.once(at.block){t.Fatal("actual copied entry record header sample differs")}
   firstStore=at
  }
  if whole(entry,op.Places[0],entries)&&prod.Op!=IRZero{
   if recordAppend.block!=0||prod.Op!=IRAppend||prod.Spread||len(prod.Inputs)!=2||len(prod.Results)!=1||!loadValue(prod.Inputs[0],entries)||!frame.dominates(invocation,at)||frame.once(at.block)||
      len(frame.inputUses[op.Inputs[0]])!=1||frame.inputUses[op.Inputs[0]][0]!=at||frame.nonInput[op.Inputs[0]]||!frame.dominates(ix.positions[op.Inputs[0]],at){t.Fatal("actual dynamic entries append header/store differs")}
   composite,ok:=ix.producer(prod.Inputs[1])
   if !ok||composite.Op!=IRComposite||len(composite.Inputs)!=2||len(composite.CompositeKeys)!=2||
      len(composite.CompositeKeys[0])!=1||composite.CompositeKeys[0][0]!=0||len(composite.CompositeKeys[1])!=1||composite.CompositeKeys[1][0]!=1||
      !types.Identical(typedIRMethodSiteValueType(p,entry,prod.Inputs[1]),record)||
      !loadValue(composite.Inputs[1],leaf){t.Fatal("actual appended aggregate retains exact checked local slice descriptor field")}
   sub,ok:=ix.producer(composite.Inputs[0])
   if !ok||sub.Op!=IRConvert||len(sub.Inputs)!=1||!loadValue(sub.Inputs[0],local(entry,"i"))||
      !types.Identical(typedIRMethodSiteValueType(p,entry,composite.Inputs[0]),types.Typ[types.Uint8]){t.Fatal("actual checked entry sub-index conversion differs")}
   checked,owner,_,ok:=ix.base.sourceLookup(prod.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||owner!=source{t.Fatal("actual entries append checked source missing")}
   appendCall:=checked.(*ast.CallExpr);builtin,ok:=ast.Unparen(appendCall.Fun).(*ast.Ident)
   if !ok||source.Info.Uses[builtin]!=types.Universe.Lookup("append")||len(appendCall.Args)!=2{t.Fatal("actual entries append builtin source differs")}
   baseID,ok:=ast.Unparen(appendCall.Args[0]).(*ast.Ident)
   literal,yes:=ast.Unparen(appendCall.Args[1]).(*ast.CompositeLit)
   if !ok||source.Info.Uses[baseID]!=p.Symbols[entries].Object||!yes||len(literal.Elts)!=2||p.SpanNode(literal)!=composite.Span{t.Fatal("actual original aggregate append source differs")}
   left,lok:=literal.Elts[0].(*ast.KeyValueExpr);right,rok:=literal.Elts[1].(*ast.KeyValueExpr)
   if !lok||!rok{t.Fatal("actual checked keyed descriptor record literal differs")}
   leftKey,lok:=left.Key.(*ast.Ident);rightKey,rok:=right.Key.(*ast.Ident)
   leafID,lid:=ast.Unparen(right.Value).(*ast.Ident)
   if !lok||!rok||!lid||source.Info.Uses[leftKey]!=rt.Field(0)||source.Info.Uses[rightKey]!=rt.Field(1)||
      source.Info.Uses[leafID]!=p.Symbols[leaf].Object{t.Fatal("actual original checked record field/descriptor source object differs")}
   recordAppend=at
  }
  if headerPlace(op.Places[0],false){
   if rebind.block!=0||prod.Op!=IRAppend||prod.Spread||len(prod.Inputs)!=2||len(prod.Results)!=1||
      len(frame.inputUses[op.Inputs[0]])!=1||frame.inputUses[op.Inputs[0]][0]!=at||frame.nonInput[op.Inputs[0]]||!frame.dominates(ix.positions[op.Inputs[0]],at)||!types.Identical(typedIRMethodSiteValueType(p,entry,prod.Inputs[1]),datum){t.Fatal("actual projected record slice growth/result store differs")}
   base,ok:=ix.producer(prod.Inputs[0])
   if !ok||base.Op!=IRLoad||len(base.Places)!=1||!headerPlace(base.Places[0],false)||!frame.dominates(firstStore,at){t.Fatal("actual projected record append uses sampled matching descriptor and copied prior header")}
   rebind=at
  }
  if pl.Kind==IRPlaceField&&len(pl.Field)==1&&pl.Field[0]==2&&pl.Parent!=0{
   if indexedDesc(pl.Parent,false,false,0){
    if newWrite.block!=0||!number(op.Inputs[0],99)||!frame.dominates(rebind,at){t.Fatal("actual new backing indexed record write differs")}
    newWrite=at
   }
   if indexedDesc(pl.Parent,true,false,1){
    if oldWrite.block!=0||!number(op.Inputs[0],77)||!frame.dominates(newWrite,at){t.Fatal("actual retained old backing indexed record write differs")}
    oldWrite=at
   }
  }
 }}
 if appendCount!=2||recordAppend.block==0||initialStore.block==0||firstStore.block==0||rebind.block==0||newWrite.block==0||oldWrite.block==0{
  t.Fatal("actual dynamic entry append, saved header, projected rebind and separate old/new index writes missing")
 }
 var oldValues,newValues [2]bool
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRLoad||len(op.Places)!=1||!frame.dominates(oldWrite,typedIRStaticCallablePosition{block.ID,j}){continue}
  pl:=entry.Places[op.Places[0]]
  if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=2||pl.Parent==0{continue}
  for k:=range oldValues{
   if indexedDesc(pl.Parent,false,true,int64(k)){oldValues[k]=true}
   if indexedDesc(pl.Parent,false,false,int64(k)){newValues[k]=true}
  }
 }}
 if oldValues!=([2]bool{true,true})||newValues!=([2]bool{true,true}){t.Fatal("actual independent later old/new backing observations missing")}
 // Actual nested checked range expressions over entry aggregate and
 // each copied record's retained descriptor, not just a source syntax count.
 var outer,inner *ast.RangeStmt
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  r,ok:=n.(*ast.RangeStmt);if !ok{return true}
  switch expr:=ast.Unparen(r.X).(type){
  case *ast.Ident:if source.Info.Uses[expr]==p.Symbols[entries].Object{outer=r}
  case *ast.SelectorExpr:if expr.Sel.Name=="ptrs"{inner=r}
  }
  return true
 })
 if outer==nil||inner==nil{t.Fatal("actual nested record ranges missing")}
 nested:=false;ast.Inspect(outer.Body,func(n ast.Node)bool{if n==inner{nested=true};return true})
 if !nested{t.Fatal("actual descriptor range not owned by outer record range")}
 iv,ok:=ast.Unparen(outer.Value).(*ast.Ident);if !ok||source.Info.Defs[iv]!=p.Symbols[local(entry,"e")].Object{t.Fatal("actual outer range copied record source differs")}
 var rangeOuter,rangeInner typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRRangeInit||len(op.Inputs)!=1{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch op.Span{
  case p.SpanNode(outer):
   if rangeOuter.block!=0||!loadValue(op.Inputs[0],entries)||!frame.dominates(oldWrite,at)||!frame.once(at.block){t.Fatal("actual outer aggregate range source and order differs")}
   rangeOuter=at
  case p.SpanNode(inner):
   load,ok:=ix.producer(op.Inputs[0]);if rangeInner.block!=0||!ok||load.Op!=IRLoad||len(load.Places)!=1||frame.once(at.block){t.Fatal("actual inner record descriptor range does not sample copied record")}
   pl:=entry.Places[load.Places[0]]
   if pl.Kind!=IRPlaceField||pl.Base!=0||len(pl.Field)!=1||pl.Field[0]!=1||!whole(entry,pl.Parent,local(entry,"e")){t.Fatal("actual original copied record range field differs")}
   rangeInner=at
  }
 }}
 if rangeOuter.block==0||rangeInner.block==0||!frame.dominates(rangeOuter,rangeInner){t.Fatal("actual nested aggregate/descriptor range custody differs")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan!=nil&&plan.region!=nil{t.Fatal("actual aggregate source borrowed parent/worker authority",err)}
 if p.Compiler==nil||p.Compiler.heapClasses!=""||p.Compiler.heapProfileName!=""{t.Fatal("unexpected initial heap profile")}
 driver:=exec.Command("go","env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOEXPERIMENT","GOFLAGS","GOROOT","CGO_ENABLED")
 driver.Dir=p.Compiler.root;raw,err:=driver.Output();if err!=nil{t.Fatal(err)}
 env:=map[string]string{};if err=json.Unmarshal(raw,&env);err!=nil{t.Fatal(err)}
 classes,receipt,flag,root,err:=verifiedHeapProfileFromEnvironment(heapMode,env)
 if err!=nil||classes==""||len(receipt)==0||flag!=heapBuildFlag||root!=p.StockProfile.GoRoot{t.Fatal("actual explicit heap-profile source proof unavailable",err)}
 p.Compiler.heapClasses=classes;p.Compiler.heapGoRoot=root;p.Compiler.heapProfileName=heapMode
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual explicit heap-profile workerless entry aggregate ordinary source emission refused",err)}
}
