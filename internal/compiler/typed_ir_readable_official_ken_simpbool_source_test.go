package compiler

import(
 "bytes"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Untouched official bool source census: distinguish ordinary typed
// boolean storage/negation/short-circuit producers from pointer-field
// storage. Do not claim any sole blocker or execute the application.
func TestTypedIRUntouchedOfficialKenSimpboolReadableBoundary(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/simpbool.go","ab2ecc21aad7603ebb3c9c3f85a34bc54a6ca993")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual official manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different original source ownership")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source")}
 boolean:=types.Typ[types.Bool]
 sourceLogical:=make(map[IRSpan]*ast.BinaryExpr)
 sourceUnary:=make(map[IRSpan]*ast.UnaryExpr)
 sourceField:=make(map[IRSpan]int)
 sourcePanic:=make(map[IRSpan]*ast.CallExpr)
 sourceIf:=make(map[IRSpan]*ast.IfStmt)
 counts:=make(map[token.Token]int)
 direct:=make(map[token.Token]int)
 negated:=0
 var pointer *types.Var
 var sourceNew *ast.CallExpr
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  switch e:=node.(type){
  case *ast.Ident:
   if e.Name=="x"{
    if object,ok:=pkg.Info.Defs[e].(*types.Var);ok{
     if pointer!=nil{t.Fatal("multiple actual source pointer declarations")}
     pointer=object
    }
   }
  case *ast.IfStmt:
   span:=p.Span(fn.File,e)
   if sourceIf[span]!=nil||e.Else!=nil||len(e.Body.List)!=1{t.Fatal("different actual original conditional source")}
   sourceIf[span]=e
   expr:=ast.Unparen(e.Cond)
   if b,ok:=expr.(*ast.BinaryExpr);ok&&(b.Op==token.LAND||b.Op==token.LOR){direct[b.Op]++}
   if u,ok:=expr.(*ast.UnaryExpr);ok&&u.Op==token.NOT{
    if b,ok:=ast.Unparen(u.X).(*ast.BinaryExpr);ok&&(b.Op==token.LAND||b.Op==token.LOR){negated++}
   }
  case *ast.BinaryExpr:
   if e.Op!=token.LAND&&e.Op!=token.LOR{t.Fatal("different original binary operator",e.Op)}
   tv:=pkg.Info.Types[e]
   if tv.Value!=nil||!types.Identical(tv.Type,boolean){t.Fatal("different actual typed boolean expression")}
   span:=p.Span(fn.File,e)
   if sourceLogical[span]!=nil{t.Fatal("duplicate source logical span")}
   sourceLogical[span]=e;counts[e.Op]++
  case *ast.UnaryExpr:
   tv:=pkg.Info.Types[e]
   if e.Op!=token.NOT||tv.Value!=nil||!types.Identical(tv.Type,boolean){t.Fatal("different actual typed boolean negation")}
   span:=p.Span(fn.File,e)
   if sourceUnary[span]!=nil{t.Fatal("duplicate actual source negation span")}
   sourceUnary[span]=e
  case *ast.SelectorExpr:
   selection:=pkg.Info.Selections[e]
   if selection==nil||selection.Kind()!=types.FieldVal||!types.Identical(selection.Type(),boolean)||len(selection.Index())!=1{
    t.Fatal("different actual checked bool field selection")
   }
   root,ok:=ast.Unparen(e.X).(*ast.Ident)
   if !ok||pointer==nil||pkg.Info.Uses[root]!=pointer{t.Fatal("different actual pointer field owner")}
   index:=selection.Index()[0]
   if index!=0&&index!=1{t.Fatal("different actual bool field ordinal")}
   span:=p.Span(fn.File,e)
   if _,exists:=sourceField[span];exists{t.Fatal("duplicate actual source field")}
   sourceField[span]=index
  case *ast.CallExpr:
   object:=typedIRReadableCallObject(pkg.Info,e.Fun)
   if object==types.Universe.Lookup("new"){
    if sourceNew!=nil||len(e.Args)!=1||!types.Identical(pkg.Info.Types[e].Type,pointer.Type()){
     t.Fatal("different actual checked pointer allocation source")
    }
    sourceNew=e
    break
   }
   if object!=types.Universe.Lookup("panic"){break}
   if len(e.Args)!=1{t.Fatal("different original panic arity")}
   tv:=pkg.Info.Types[ast.Unparen(e.Args[0])]
   if tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,types.Typ[types.Int]){t.Fatal("different actual panic integer operand")}
   span:=p.Span(fn.File,e)
   if sourcePanic[span]!=nil{t.Fatal("duplicate original panic occurrence")}
   sourcePanic[span]=e
  }
  return true
 })
 if pointer==nil||sourceNew==nil||len(sourceIf)!=44||len(sourcePanic)!=44||counts[token.LAND]!=16||counts[token.LOR]!=16||
  direct[token.LAND]!=12||direct[token.LOR]!=4||negated!=16||len(sourceUnary)!=70||len(sourceField)!=10{
  t.Fatal("different actual official typed bool census",counts,direct,negated,len(sourceUnary),len(sourceField),len(sourcePanic))
 }
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("different actual official acyclic graph")}
 slots:=make(map[IRSymbolID]bool)
 pointerSlots:=0
 for _,id:=range fn.Locals{
  if id==0||int(id)>=len(p.Symbols){t.Fatal("missing actual local symbol")}
  symbol:=p.Symbols[id]
  if symbol.Object==pointer{
   if typedIRReadableScalarType(p,symbol.Type){t.Fatal("unexpected scalar pointer authority")};pointerSlots++
  }
  if symbol.Object==nil&&typedIRReadableScalarType(p,symbol.Type){slots[id]=true}
 }
 // Physical typed logical temporaries already have ordinary scalar
 // storage authority. The pointer-field storage is separately refused.
 logicalSlots:=make(map[IRSymbolID]bool)
 physicalLogical:=make(map[IRSpan]bool)
 var firstLogical IRBlockID
 physicalUnary:=make(map[IRSpan]bool)
 fieldPlaces:=make(map[IRSpan]bool)
 physicalIf:=make(map[IRSpan]bool)
 physicalPanic:=make(map[IRSpan]bool)
 physicalNew:=0
 sites,ok:=typedIRReadableCallSites(p,fn,owner)
 if !ok{t.Fatal("missing actual checked source call receipts")}
 for _,place:=range fn.Places[1:]{
  index,known:=sourceField[place.Span]
  if place.Kind!=IRPlaceField||!known{continue}
  if fieldPlaces[place.Span]||len(place.Field)!=1||place.Field[0]!=index||!types.Identical(typedIRReadableCallType(p,place.Type),boolean)||
   place.Parent==0||int(place.Parent)>=len(fn.Places)||fn.Places[place.Parent].Kind!=IRPlaceDeref{
   t.Fatal("different actual checked pointer field place")
  }
  fieldPlaces[place.Span]=true
 }
 for _,block:=range fn.Blocks[1:]{
  if block.Term.Kind==IRBranch{
   if expr:=sourceLogical[block.Term.Span];expr!=nil{
    if physicalLogical[block.Term.Span]||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2||
     !types.Identical(typedIRReadableCallType(p,fn.Values[block.Term.Inputs[0]].Type),boolean){t.Fatal("different actual typed logical split")}
    if !readableOfficialTypedLogicalEdges(p,fn,block,expr,boolean){t.Fatal("different actual checked typed short-circuit edge orientation",expr.Op,block.ID)}
    if firstLogical==0{firstLogical=block.ID}
    physicalLogical[block.Term.Span]=true
   }
   if sourceIf[block.Term.Span]!=nil{
    if physicalIf[block.Term.Span]||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2||
     !types.Identical(typedIRReadableCallType(p,fn.Values[block.Term.Inputs[0]].Type),boolean){
     t.Fatal("different actual original condition branch")
    }
    physicalIf[block.Term.Span]=true
   }
  }
  for _,op:=range block.Instrs{
   if op.Op==IRNew{
    if op.Span!=p.Span(fn.File,sourceNew)||len(op.Results)!=1||len(op.Inputs)!=0||
     !types.Identical(typedIRReadableCallType(p,fn.Values[op.Results[0]].Type),pointer.Type()){
     t.Fatal("different actual checked pointer allocation")
    }
    physicalNew++
   }
   if op.Op==IRDeclare&&sourceLogical[op.Span]!=nil{
    if !slots[op.Symbol]||logicalSlots[op.Symbol]||!types.Identical(typedIRReadableCallType(p,p.Symbols[op.Symbol].Type),boolean)||
     !types.Identical(typedIRReadableCallType(p,op.Type),boolean){t.Fatal("different actual exact typed logical temporary")}
    logicalSlots[op.Symbol]=true
   }
   if op.Op==IRUnary&&sourceUnary[op.Span]!=nil{
    if physicalUnary[op.Span]||op.Token!=token.NOT||len(op.Inputs)!=1||len(op.Results)!=1||
     !types.Identical(typedIRReadableCallType(p,op.Type),boolean)||
     !types.Identical(typedIRReadableCallType(p,fn.Values[op.Inputs[0]].Type),boolean)||
     !types.Identical(typedIRReadableCallType(p,fn.Values[op.Results[0]].Type),boolean){
     t.Fatal("different actual checked bool negation producer")
    }
    physicalUnary[op.Span]=true
   }
   if op.Op==IRCall&&sourcePanic[op.Span]!=nil{
    if physicalPanic[op.Span]||sites[op.Span].call!=sourcePanic[op.Span]||!sites[op.Span].discarded||
     !typedIRReadableCallInstructionReceipt(p,fn,owner,op,sites[op.Span],nil){
     t.Fatal("different existing checked integer panic presentation receipt")
    }
    physicalPanic[op.Span]=true
   }
  }
 }
 if pointerSlots!=1||physicalNew!=1||len(logicalSlots)!=32||len(physicalLogical)!=32||len(physicalUnary)!=70||
  len(fieldPlaces)!=10||len(physicalIf)!=44||len(physicalPanic)!=44{
  t.Fatal("different actual physical bool/pointer census",pointerSlots,len(logicalSlots),len(physicalLogical),len(physicalUnary),len(fieldPlaces),len(physicalIf),len(physicalPanic))
 }
 // Independent actual source and physical ownership measurement for
 // the one explicitly allocated local record pointer. This is a test
 // census, not an added production admission or renderer.
 var pointerID IRSymbolID
 var declaration,declarationName,assignment IRSpan
 sourceReceivers:=make(map[IRSpan]IRSpan)
 allowedUses:=make(map[*ast.Ident]bool)
 sourceWrites:=make(map[IRSpan]bool)
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  switch e:=node.(type){
  case *ast.ValueSpec:
   for _,id:=range e.Names{
    if pkg.Info.Defs[id]!=pointer{continue}
    if declaration.File!=0||len(e.Names)!=1||len(e.Values)!=0{t.Fatal("different explicit pointer declaration")}
    declaration=p.Span(fn.File,e);declarationName=p.Span(fn.File,id)
   }
  case *ast.AssignStmt:
   if e.Tok!=token.ASSIGN||len(e.Lhs)!=1||len(e.Rhs)!=1{return true}
   if id,ok:=ast.Unparen(e.Lhs[0]).(*ast.Ident);ok&&pkg.Info.Uses[id]==pointer{
    if assignment.File!=0||ast.Unparen(e.Rhs[0])!=sourceNew{t.Fatal("different actual pointer initialization assignment")}
    assignment=p.Span(fn.File,e);allowedUses[id]=true
   }
   if sel,ok:=ast.Unparen(e.Lhs[0]).(*ast.SelectorExpr);ok{
    if id,ok:=ast.Unparen(sel.X).(*ast.Ident);ok&&pkg.Info.Uses[id]==pointer{
     span:=p.Span(fn.File,sel)
     if sourceWrites[span]{t.Fatal("duplicate actual field store source")}
     sourceWrites[span]=true
    }
   }
  case *ast.SelectorExpr:
   if id,ok:=ast.Unparen(e.X).(*ast.Ident);ok&&pkg.Info.Uses[id]==pointer{
    allowedUses[id]=true;sourceReceivers[p.Span(fn.File,e)]=p.Span(fn.File,id)
   }
  }
  return true
 })
 sourceUses:=0
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if id,ok:=node.(*ast.Ident);ok&&pkg.Info.Uses[id]==pointer{
   if !allowedUses[id]{t.Fatal("unexpected actual pointer source escape or use")}
   sourceUses++
  }
  return true
 })
 if declaration.File!=fn.File||declarationName.File!=fn.File||assignment.File!=fn.File||len(sourceReceivers)!=10||len(allowedUses)!=11||sourceUses!=11||len(sourceWrites)!=3{
  t.Fatal("different actual pointer source use census",sourceUses,len(sourceWrites))
 }
 for _,id:=range fn.Locals{
  if p.Symbols[id].Object==pointer{
   if pointerID!=0{t.Fatal("multiple actual pointer slot IDs")};pointerID=id
  }
 }
 if pointerID==0{t.Fatal("missing actual pointer slot")}
 ptr,ok:=pointer.Type().Underlying().(*types.Pointer)
 if !ok{t.Fatal("different checked pointer type")}
 record,ok:=ptr.Elem().Underlying().(*types.Struct)
 if !ok||record.NumFields()!=2{t.Fatal("different actual scalar record")}
 for i:=0;i<record.NumFields();i++{
  if record.Field(i).Embedded()||!types.Identical(record.Field(i).Type(),boolean){t.Fatal("different actual direct scalar record field")}
 }

 type occurrence struct{block IRBlockID;index int;op IRInstr}
 defs:=make(map[IRValueID]occurrence)
 uses:=make(map[IRValueID]int)
 rootPlaces:=make(map[IRPlaceID]bool)
 rootUses:=make(map[IRPlaceID]int)
 fields:=make(map[IRPlaceID]bool)
 fieldUses:=make(map[IRPlaceID]int)
 derefs:=make(map[IRPlaceID]bool)
 var stores,loads []occurrence
 var declared occurrence
 for _,place:=range fn.Places[1:]{
  if place.Kind==IRPlaceSymbol&&place.Symbol==pointerID{
   if place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=p.Symbols[pointerID].Type{
    t.Fatal("different actual root pointer place")
   }
   rootPlaces[place.ID]=true
  }
  if place.Kind==IRPlaceField&&fieldPlaces[place.Span]{
   if !typedIRReadableScalarType(p,place.Type)||derefs[place.Parent]{t.Fatal("different actual unique deref/field place")}
   fields[place.ID]=true;derefs[place.Parent]=true
  }
  if place.Base!=0{uses[place.Base]++}
  if place.Index!=0{uses[place.Index]++}
 }
 for _,block:=range fn.Blocks[1:]{
  for i,op:=range block.Instrs{
   row:=occurrence{block.ID,i,op}
   if len(op.SelectCases)!=0{t.Fatal("unexpected actual pointer source select")}
   for _,v:=range op.Results{
    if _,exists:=defs[v];exists{t.Fatal("duplicate actual physical SSA producer")}
    defs[v]=row
   }
   for _,v:=range op.Inputs{uses[v]++}
   if op.Callee!=0{uses[op.Callee]++}
   if op.Symbol==pointerID{
    if declared.block!=0||op.Op!=IRDeclare||op.Span!=declaration{t.Fatal("different actual pointer declaration operation")}
    declared=row
   }
   for _,id:=range op.Places{
    if rootPlaces[id]{
     rootUses[id]++
     if len(op.Places)!=1{t.Fatal("different actual root place occurrence shape")}
     switch op.Op{
     case IRStore:stores=append(stores,row)
     case IRLoad:loads=append(loads,row)
     default:t.Fatal("unexpected actual pointer root operation",op.Op)
     }
    }
    if fields[id]{
     fieldUses[id]++
     span:=fn.Places[id].Span
     if len(op.Places)!=1||(op.Op==IRStore)!=sourceWrites[span]||op.Op!=IRStore&&op.Op!=IRLoad{
      t.Fatal("different actual original pointer field load/store occurrence")
     }
    }
    if derefs[id]{t.Fatal("unexpected direct aggregate dereference operation")}
   }
  }
  for _,v:=range block.Term.Inputs{uses[v]++}
 }
 if declared.block==0||len(stores)!=2||len(loads)!=10||len(rootPlaces)!=13||len(fields)!=10||len(derefs)!=10{
  t.Fatal("different actual pointer place/instruction census",len(stores),len(loads),len(rootPlaces),len(fields),len(derefs))
 }
 unusedDeclarationPlace:=0
 for id:=range rootPlaces{
  // Ordinary no-initializer declarations first form the checked
  // identifier place and then form a separate ValueSpec zero-store
  // place. The former must remain exactly unused, not generic spare.
  if fn.Places[id].Span==declarationName{
   if rootUses[id]!=0{t.Fatal("unexpected use of declaration identifier place")}
   unusedDeclarationPlace++
  }else if rootUses[id]!=1{t.Fatal("different actual root place use",id)}
 }
 if unusedDeclarationPlace!=1{t.Fatal("different exact unused declaration identifier place count")}
 for id:=range fields{if fieldUses[id]!=1{t.Fatal("different actual field place use",id)}}
 var zeroStore,newStore occurrence
 for _,store:=range stores{
  if len(store.op.Inputs)!=1||len(store.op.Results)!=0||uses[store.op.Inputs[0]]!=1{t.Fatal("different actual sampled pointer initializer")}
  producer:=defs[store.op.Inputs[0]]
  if producer.block!=store.block||producer.index>=store.index{t.Fatal("different actual pointer initializer order")}
  switch producer.op.Op{
  case IRZero:
   if zeroStore.block!=0||producer.op.Span!=declaration||store.op.Span!=declaration||
    declared.block!=store.block||declared.index+1!=producer.index||producer.index+1!=store.index{t.Fatal("different actual zero pointer declaration custody")}
   zeroStore=store
  case IRNew:
   if newStore.block!=0||producer.op.Span!=p.Span(fn.File,sourceNew)||store.op.Span!=assignment||producer.index+1!=store.index{
    t.Fatal("different actual allocation/store custody")
   }
   newStore=store
  default:t.Fatal("different actual pointer producer",producer.op.Op)
  }
 }
 dom:=typedIRReadableAncestorTree(graph,false)
 dominates:=func(a,b occurrence)bool{
  return a.block!=0&&b.block!=0&&(a.block==b.block&&a.index<b.index||a.block!=b.block&&dom.lca(a.block,b.block)==a.block)
 }
 if dom==nil||!dominates(zeroStore,newStore){t.Fatal("different actual declared pointer initialization dominance")}
 pointerValues:=map[IRValueID]bool{zeroStore.op.Inputs[0]:true,newStore.op.Inputs[0]:true}
 loaded:=make(map[IRValueID]occurrence)
 for _,load:=range loads{
  if !dominates(newStore,load)||len(load.op.Results)!=1||len(load.op.Inputs)!=0||uses[load.op.Results[0]]!=1{
   t.Fatal("allocation does not dominate actual sole-use pointer load")
  }
  loaded[load.op.Results[0]]=load;pointerValues[load.op.Results[0]]=true
 }
 for id:=range derefs{
  d:=fn.Places[id]
  load,found:=loaded[d.Base]
  if d.Kind!=IRPlaceDeref||!found||d.Parent!=0||d.Index!=0||len(d.Field)!=0||
   load.op.Span!=sourceReceivers[d.Span]||fn.Places[load.op.Places[0]].Span!=load.op.Span||rootUses[load.op.Places[0]]!=1||
   !types.Identical(typedIRReadableCallType(p,d.Type),ptr.Elem()){
   t.Fatal("different actual sole-use deref pointer place")
  }
  delete(loaded,d.Base)
 }
 if len(loaded)!=0||len(pointerValues)!=12{t.Fatal("unjoined actual pointer SSA reads")}
 for _,value:=range fn.Values[1:]{
  if types.Identical(typedIRReadableCallType(p,value.Type),pointer.Type())!=pointerValues[value.ID]{
   t.Fatal("different complete actual pointer SSA value census",value.ID)
  }
 }
 for _,place:=range fn.Places[1:]{
  if derefs[place.Parent]&&!fields[place.ID]||rootPlaces[place.Parent]{
   t.Fatal("unexpected actual pointer-derived place")
  }
 }
 if receipt,allowed:=typedIRReadableLogicalConditions(p,fn,owner,graph,nil);!allowed||receipt!=nil{
  t.Fatal("unexpected new untyped logical authority for actual typed bool")
 }
 instructions,operands:=0,0
 for _,place:=range fn.Places{operands+=len(place.Field)}
 for _,block:=range fn.Blocks{
  instructions+=len(block.Instrs);operands+=len(block.Term.Inputs)+len(block.Term.Targets)
  for _,op:=range block.Instrs{operands+=len(op.Inputs)+len(op.Results)+len(op.Places)}
 }
 // Exact actual graph extent, including sentinel rows. The independent
 // pointer-only capture cap must not enlarge the historical scalar one.
 if len(fn.Blocks)!=230||len(fn.Values)!=291||len(fn.Places)!=192||instructions!=491||operands!=1158{
  t.Fatal("different actual original pointer graph extent",len(fn.Blocks),len(fn.Values),len(fn.Places),instructions,operands)
 }
 if typedIRReadableGlobalOriginBounded(fn)||!typedIRReadablePointerOriginBounded(fn)||
  fn.readableGlobalOrigin==nil||!fn.readableGlobalOrigin.pointer||!fn.readableGlobalOrigin.valid(p,fn){
  t.Fatal("different separate bounded original pointer capture")
 }
 pointerReceipt,allowed:=typedIRReadablePointers(p,fn,owner)
 if !allowed||pointerReceipt==nil||!pointerReceipt.valid(p,fn,owner,dom)||pointerReceipt.symbol!=pointerID||
  len(pointerReceipt.places)!=33||len(pointerReceipt.values)!=12||len(pointerReceipt.ops)!=25||
  len(pointerReceipt.inputUses)!=2||len(pointerReceipt.loads)!=10||len(pointerReceipt.fields)!=10{
  t.Fatal("different exact original pointer presentation receipt")
 }
 if oldStorage,ok:=typedIRReadablePresentationStorage(p,fn,nil,nil,nil);ok||oldStorage!=nil{
  t.Fatal("unexpected old scalar-only pointer storage grant")
 }
 if storage,ok:=typedIRReadablePresentationStoragePointers(p,fn,nil,nil,nil,pointerReceipt);!ok||!storage[pointerID]{
  t.Fatal("missing exact new pointer storage grant")
 }
 plan:=typedIRReadableRegions(p,fn,owner)
 if plan==nil{t.Fatal("missing actual internal readable pointer-field region proof")}
 conditions:=0
 for _,event:=range plan.events{if event.kind==typedIRReadableRegionIf{conditions++}}
 if conditions!=76{t.Fatal("different actual whole original bool region census",conditions)}
 if plan.pointer==nil||!plan.pointer.identityValid(p,fn,owner){t.Fatal("missing exact checked original memory region identity")}
 for index,actual:=range programs{
  actualFn:=readableStraightActualFunction(t,actual,"main")
  body:=readableStraightFunctionText(t,actual,actualFn)
  if strings.Contains(body,"match pc {")!=(index!=3)||readableLocalRawControl(body){
   t.Fatal("different actual whole ordinary memory presentation",body)
  }
  if index!=3&&actualFn.readableGlobalOrigin!=nil{t.Fatal("unexpected default/single original pointer snapshot")}
  if index==3&&strings.Count(body,"if t_")!=76{t.Fatal("different actual whole original bool region markers",body)}
 }
 readablePointerMemoryExpected(t,programs[1],readableStraightActualFunction(t,programs[1],"main"),p,fn,owner,plan)
 // Independent verifier-valid swap of the same actual targets leaves
 // the physical graph's reachability unchanged. The checked source
 // edge oracle itself must still reject the wrong RHS direction.
 if firstLogical==0{t.Fatal("missing actual original logical edge control")}
 split:=&fn.Blocks[firstLogical]
 expr:=sourceLogical[split.Term.Span]
 split.Term.Targets[0],split.Term.Targets[1]=split.Term.Targets[1],split.Term.Targets[0]
 verification:=verifyTypedIR(p)
 refused:=!readableOfficialTypedLogicalEdges(p,fn,*split,expr,boolean)
 split.Term.Targets[0],split.Term.Targets[1]=split.Term.Targets[1],split.Term.Targets[0]
 if verification!=nil||!refused||!readableOfficialTypedLogicalEdges(p,fn,*split,expr,boolean){
  t.Fatal("typed source short-circuit orientation not independently distinguished",verification)
 }
}

// Original typed bool short-circuit source-only physical edge oracle;
// separate from the generic untyped logical receipt and no new grant.
func readableOfficialTypedLogicalEdges(p *IRProgram,fn *IRFunction,block IRBlock,expr *ast.BinaryExpr,boolean types.Type)bool{
 term:=block.Term
 if expr==nil||expr.Op!=token.LAND&&expr.Op!=token.LOR||term.Kind!=IRBranch||len(term.Inputs)!=1||len(term.Targets)!=2||
  term.Span!=p.Span(fn.File,expr)||term.Targets[0]==term.Targets[1]{return false}
 validBlock:=func(id IRBlockID)bool{return id!=0&&int(id)<len(fn.Blocks)&&fn.Blocks[id].ID==id}
 exactValue:=func(id IRValueID,source ast.Expr)bool{
  return id!=0&&int(id)<len(fn.Values)&&fn.Values[id].ID==id&&
   fn.Values[id].Span==p.Span(fn.File,ast.Unparen(source))&&types.Identical(typedIRReadableCallType(p,fn.Values[id].Type),boolean)
 }
 left:=term.Inputs[0]
 if !exactValue(left,expr.X){return false}
 skipID,rhsID:=term.Targets[0],term.Targets[1]
 if expr.Op==token.LAND{skipID,rhsID=rhsID,skipID}
 if !validBlock(skipID)||!validBlock(rhsID){return false}
 skip,rhs:=fn.Blocks[skipID],fn.Blocks[rhsID]
 if len(skip.Instrs)!=1||len(rhs.Instrs)<2||skip.Term.Kind!=IRJump||rhs.Term.Kind!=IRJump||
  skip.Term.Span!=term.Span||rhs.Term.Span!=term.Span||len(skip.Term.Targets)!=1||len(rhs.Term.Targets)!=1||
  skip.Term.Targets[0]!=rhs.Term.Targets[0]||!validBlock(skip.Term.Targets[0]){return false}
 skipStore,rhsStore:=skip.Instrs[0],rhs.Instrs[len(rhs.Instrs)-1]
 if skipStore.Op!=IRStore||rhsStore.Op!=IRStore||skipStore.Span!=term.Span||rhsStore.Span!=term.Span||
  len(skipStore.Inputs)!=1||len(rhsStore.Inputs)!=1||len(skipStore.Places)!=1||len(rhsStore.Places)!=1||
  skipStore.Inputs[0]!=left||skipStore.Places[0]!=rhsStore.Places[0]||skipStore.Inputs[0]==rhsStore.Inputs[0]||
  !exactValue(rhsStore.Inputs[0],expr.Y){return false}
 right:=rhsStore.Inputs[0]
 definitions:=0
 for _,op:=range rhs.Instrs[:len(rhs.Instrs)-1]{
  for _,id:=range op.Results{
   if id==right{
    if op.Span!=p.Span(fn.File,ast.Unparen(expr.Y))||
     !types.Identical(typedIRReadableCallType(p,op.Type),boolean){return false}
    definitions++
   }
  }
 }
 if definitions!=1{return false}
 joined:=fn.Blocks[skip.Term.Targets[0]]
 if len(joined.Instrs)==0{return false}
 load:=joined.Instrs[0]
 return load.Op==IRLoad&&load.Span==term.Span&&len(load.Places)==1&&load.Places[0]==skipStore.Places[0]&&
  len(load.Results)==1&&types.Identical(typedIRReadableCallType(p,load.Type),boolean)&&exactValue(load.Results[0],expr)
}
