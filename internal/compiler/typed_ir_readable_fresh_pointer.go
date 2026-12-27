package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "maps"
)

// Separate bounded authority for an original fresh local pointer to
// a direct scalar record. No pointer becomes a scalar type, lexical
// relocation candidate, parameter/result, general place, or escape.
type typedIRReadablePointerPlace struct{
 kind IRPlaceKind
 typ IRTypeID
 span IRSpan
 symbol IRSymbolID
 parent IRPlaceID
 base IRValueID
 field int
}
type typedIRReadablePointerValue struct{typ IRTypeID;span IRSpan}
type typedIRReadablePointerPosition struct{block IRBlockID;index int}
type typedIRReadablePointerReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 origin *typedIRReadableGlobalOrigin
 symbol IRSymbolID
 object *types.Var
 typ IRTypeID
 places map[IRPlaceID]typedIRReadablePointerPlace
 values map[IRValueID]typedIRReadablePointerValue
 ops map[typedIRReadableLogicalOpKey]typedIRReadableLogicalOp
 inputUses map[IRValueID]typedIRReadablePointerPosition
 loads map[IRValueID]typedIRReadablePointerPosition
 fields map[IRPlaceID]typedIRReadablePointerPosition
 initialize typedIRReadablePointerPosition
}

func typedIRReadablePointerRecordType(t types.Type)(*types.Pointer,*types.Struct,bool){
 ptr,ok:=t.(*types.Pointer)
 if !ok||ptr==nil{return nil,nil,false}
 record,ok:=ptr.Elem().Underlying().(*types.Struct)
 if !ok||record==nil||record.NumFields()==0||record.NumFields()>32{return nil,nil,false}
 for i:=0;i<record.NumFields();i++{
  field:=record.Field(i)
  basic,ok:=field.Type().Underlying().(*types.Basic)
  if field.Embedded()||field.Name()=="_"||!ok||basic.Info()&types.IsUntyped!=0||basic.Info()&(types.IsInteger|types.IsBoolean)==0{return nil,nil,false}
 }
 return ptr,record,true
}

// One actual checked local direct record pointer, not any other
// pointer role. A nil result with ok=true means no candidate.
func typedIRReadablePointerLocal(p *IRProgram,fn *IRFunction)(IRSymbolID,*types.Var,*types.Struct,bool){
 if p==nil||fn==nil{return 0,nil,nil,false}
 var found IRSymbolID
 var object *types.Var
 var record *types.Struct
 for _,id:=range fn.Locals{
  if id==0||int(id)>=len(p.Symbols){return 0,nil,nil,false}
  sym:=p.Symbols[id]
  t:=typedIRReadableCallType(p,sym.Type)
  if t==nil{return 0,nil,nil,false}
  if _,pointer:=t.Underlying().(*types.Pointer);!pointer{continue}
  actual,ok:=sym.Object.(*types.Var)
  _,fields,typed:=typedIRReadablePointerRecordType(t)
  if found!=0||!ok||actual==nil||!typed||sym.ID!=id||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
   sym.Package!=fn.Package||!types.Identical(actual.Type(),t){return 0,nil,nil,false}
  found,object,record=id,actual,fields
 }
 if found==0{return 0,nil,nil,true}
 for _,group:=range [][]IRSymbolID{fn.Params,fn.Results}{
  for _,id:=range group{
   if id==0||int(id)>=len(p.Symbols){return 0,nil,nil,false}
   t:=typedIRReadableCallType(p,p.Symbols[id].Type)
   if t==nil{return 0,nil,nil,false}
   if _,pointer:=t.Underlying().(*types.Pointer);pointer{return 0,nil,nil,false}
  }
 }
 return found,object,record,true
}

func(r *typedIRReadablePointerReceipt) identityValid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r!=nil&&r.program==p&&r.function==fn&&r.owner==owner&&r.origin!=nil&&r.origin.pointer&&fn.readableGlobalOrigin==r.origin
}
func(r *typedIRReadablePointerReceipt) slot(p *IRProgram,fn *IRFunction,id IRSymbolID)bool{
 if r==nil||r.program!=p||r.function!=fn||id!=r.symbol||id==0||int(id)>=len(p.Symbols){return false}
 sym:=p.Symbols[id]
 return sym.ID==id&&sym.Kind==IRSymbolVar&&!sym.Global&&!sym.External&&sym.Package==fn.Package&&
  sym.Object==r.object&&sym.Type==r.typ&&types.Identical(typedIRReadableCallType(p,sym.Type),r.object.Type())
}
func typedIRReadablePointerPlaceFor(place IRPlace)(typedIRReadablePointerPlace,bool){
 var no typedIRReadablePointerPlace
 if place.Index!=0||len(place.Field)>1{return no,false}
 field:=-1
 if len(place.Field)!=0{field=place.Field[0]}
 row:=typedIRReadablePointerPlace{kind:place.Kind,typ:place.Type,span:place.Span,symbol:place.Symbol,parent:place.Parent,base:place.Base,field:field}
 switch place.Kind{
 case IRPlaceSymbol:return row,place.Symbol!=0&&place.Parent==0&&place.Base==0&&field==-1
 case IRPlaceDeref:return row,place.Symbol==0&&place.Parent==0&&place.Base!=0&&field==-1
 case IRPlaceField:return row,place.Symbol==0&&place.Parent!=0&&place.Base==0&&field>=0
 }
 return no,false
}
func(r *typedIRReadablePointerReceipt) place(p *IRProgram,fn *IRFunction,id IRPlaceID)bool{
 if r==nil||r.program!=p||r.function!=fn||id==0||int(id)>=len(fn.Places)||fn.Places[id].ID!=id{return false}
 row,known:=r.places[id]
 actual,ok:=typedIRReadablePointerPlaceFor(fn.Places[id])
 return known&&ok&&row==actual
}
func(r *typedIRReadablePointerReceipt) value(p *IRProgram,fn *IRFunction,id IRValueID)bool{
 if r==nil||r.program!=p||r.function!=fn||id==0||int(id)>=len(fn.Values){return false}
 row,known:=r.values[id]
 v:=fn.Values[id]
 return known&&v.ID==id&&v.Type==row.typ&&v.Span==row.span&&v.Type==r.typ
}
func(r *typedIRReadablePointerReceipt) owns(block IRBlockID,index int)bool{
 if r==nil{return false}
 _,ok:=r.ops[typedIRReadableLogicalOpKey{block,index}]
 return ok
}
func typedIRReadablePointerOpFor(p *IRProgram,op IRInstr)(typedIRReadableLogicalOp,bool){
 if op.Op==IRNew{
  id:=op.Symbol
  if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Kind!=IRSymbolBuiltin||p.Symbols[id].Object!=types.Universe.Lookup("new"){
   return typedIRReadableLogicalOp{},false
  }
  op.Symbol=0
  row,ok:=typedIRReadableLogicalOpFor(op)
  row.symbol=id
  return row,ok
 }
 return typedIRReadableLogicalOpFor(op)
}
func(r *typedIRReadablePointerReceipt) instruction(p *IRProgram,fn *IRFunction,block IRBlockID,index int,op IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn{return false}
 expected,known:=r.ops[typedIRReadableLogicalOpKey{block,index}]
 actual,ok:=typedIRReadablePointerOpFor(p,op)
 return known&&ok&&actual==expected
}
func(r *typedIRReadablePointerReceipt) use(p *IRProgram,fn *IRFunction,id IRValueID,block IRBlockID,index int,branch bool)bool{
 return !branch&&r.value(p,fn,id)&&r.inputUses[id]==(typedIRReadablePointerPosition{block,index})
}

type typedIRReadablePointerSourceField struct{
 selector *ast.SelectorExpr
 receiver IRSpan
 field int
 typ types.Type
 store IRSpan
 rhs ast.Expr
}
type typedIRReadablePointerSourceWrite struct{store IRSpan;rhs ast.Expr}

// Exact original source/physical receipt. The ordinary renderer still
// owns all initialization, value, copy, drop and control behavior.
func typedIRReadablePointers(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)(*typedIRReadablePointerReceipt,bool){
 symbol,object,record,ok:=typedIRReadablePointerLocal(p,fn)
 if !ok{return nil,false}
 if symbol==0{return nil,true}
 if owner==nil||owner.program!=p||fn.Decl==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  owner.declarations[fn.Decl]!=fn.File||fn.Body.End()-fn.Body.Pos()<=0||fn.Body.End()-fn.Body.Pos()>65536||
  fn.InitOwner||fn.Closure!=0||fn.Receiver!=0||fn.ManualAdapter!=0||fn.localResource!=nil||fn.RangeDeferOwner!=0||
  len(fn.Captures)!=0||len(fn.CapturedCells)!=0||fn.readableGlobalOrigin==nil||!fn.readableGlobalOrigin.pointer||
  !fn.readableGlobalOrigin.valid(p,fn){return nil,false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||object.Pkg()!=pkg.Type{return nil,false}
 typ:=p.Symbols[symbol].Type
 ptr,_,typed:=typedIRReadablePointerRecordType(object.Type())
 if !typed{return nil,false}
 var declaration,declarationName,assignment,assignmentName IRSpan
 var allocation *ast.CallExpr
 allowedUses:=make(map[*ast.Ident]bool)
 fields:=make(map[IRSpan]typedIRReadablePointerSourceField)
 writes:=make(map[IRSpan]typedIRReadablePointerSourceWrite)
 valid:=true
 name:=func(e ast.Expr)*ast.Ident{
  id,ok:=ast.Unparen(e).(*ast.Ident)
  if !ok||pkg.Info.Uses[id]!=object||id.Name!=object.Name(){return nil}
  return id
 }
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if !valid{return false}
  switch e:=node.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SelectStmt:
   valid=false;return false
  case *ast.ValueSpec:
   for _,id:=range e.Names{
    if pkg.Info.Defs[id]!=object{continue}
    if declaration.File!=0||id.Name!=object.Name()||len(e.Names)!=1||len(e.Values)!=0||e.Type==nil||
     !types.Identical(pkg.Info.TypeOf(e.Type),object.Type()){valid=false;return false}
    declaration=p.Span(fn.File,e);declarationName=p.Span(fn.File,id)
   }
  case *ast.AssignStmt:
   for _,left:=range e.Lhs{
    if id:=name(left);id!=nil{
     if assignment.File!=0||e.Tok!=token.ASSIGN||len(e.Lhs)!=1||len(e.Rhs)!=1{valid=false;return false}
     call,ok:=ast.Unparen(e.Rhs[0]).(*ast.CallExpr)
     if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||typedIRReadableCallObject(pkg.Info,call.Fun)!=types.Universe.Lookup("new")||
      !types.Identical(pkg.Info.TypeOf(call),object.Type())||!pkg.Info.Types[ast.Unparen(call.Args[0])].IsType()||
      !types.Identical(pkg.Info.TypeOf(call.Args[0]),ptr.Elem()){valid=false;return false}
     builtin,ok:=ast.Unparen(call.Fun).(*ast.Ident)
     if !ok||builtin.Name!="new"{valid=false;return false}
     assignment=p.Span(fn.File,e);assignmentName=p.Span(fn.File,id);allocation=call;allowedUses[id]=true
     continue
    }
    sel,ok:=ast.Unparen(left).(*ast.SelectorExpr)
    if !ok||name(sel.X)==nil{continue}
    if e.Tok!=token.ASSIGN||len(e.Lhs)!=1||len(e.Rhs)!=1{valid=false;return false}
    span:=p.Span(fn.File,sel)
    if writes[span].rhs!=nil{valid=false;return false}
    writes[span]=typedIRReadablePointerSourceWrite{p.Span(fn.File,e),ast.Unparen(e.Rhs[0])}
   }
  case *ast.SelectorExpr:
   id:=name(e.X)
   if id==nil{return true}
   selection:=pkg.Info.Selections[e]
   if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||!types.Identical(pkg.Info.TypeOf(e.X),object.Type()){
    valid=false;return false
   }
   i:=selection.Index()[0]
   if i<0||i>=record.NumFields(){valid=false;return false}
   field:=record.Field(i)
   if selection.Obj()!=field||e.Sel.Name!=field.Name()||!types.Identical(selection.Type(),field.Type()){
    valid=false;return false
   }
   span:=p.Span(fn.File,e)
   if fields[span].selector!=nil{valid=false;return false}
   fields[span]=typedIRReadablePointerSourceField{selector:e,receiver:p.Span(fn.File,id),field:i,typ:field.Type()}
   allowedUses[id]=true
  }
  return true
 })
 if !valid||allocation==nil||declaration.File!=fn.File||declarationName.File!=fn.File||assignment.File!=fn.File||
  assignmentName.File!=fn.File||len(fields)==0||len(fields)+1!=len(allowedUses){return nil,false}
 for span,write:=range writes{
  field,ok:=fields[span]
  if !ok||write.rhs==nil||pkg.Info.TypeOf(write.rhs)==nil||!types.AssignableTo(pkg.Info.TypeOf(write.rhs),field.typ){return nil,false}
  field.store,field.rhs=write.store,write.rhs;fields[span]=field
 }
 uses:=0
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==object{
   if !allowedUses[id]||id.Name!=object.Name(){valid=false;return false}
   uses++
  }
  return true
 })
 if !valid||uses!=len(allowedUses){return nil,false}

 r:=&typedIRReadablePointerReceipt{program:p,function:fn,owner:owner,origin:fn.readableGlobalOrigin,
  symbol:symbol,object:object,typ:typ,places:make(map[IRPlaceID]typedIRReadablePointerPlace),values:make(map[IRValueID]typedIRReadablePointerValue),
  ops:make(map[typedIRReadableLogicalOpKey]typedIRReadableLogicalOp),inputUses:make(map[IRValueID]typedIRReadablePointerPosition),
  loads:make(map[IRValueID]typedIRReadablePointerPosition),fields:make(map[IRPlaceID]typedIRReadablePointerPosition)}
 if !r.slot(p,fn,symbol){return nil,false}
 rootSpans:=map[IRSpan]bool{declaration:true,declarationName:true,assignmentName:true}
 for _,field:=range fields{
  if rootSpans[field.receiver]{return nil,false}
  rootSpans[field.receiver]=true
 }
 if len(rootSpans)!=len(fields)+3{return nil,false}
 rootBySpan:=make(map[IRSpan]IRPlaceID)
 derefBySpan:=make(map[IRSpan]IRPlaceID)
 fieldBySpan:=make(map[IRSpan]IRPlaceID)
 addPlace:=func(place IRPlace)bool{
  if place.ID==0||int(place.ID)>=len(fn.Places){return false}
  if _,known:=r.places[place.ID];known{return false}
  row,ok:=typedIRReadablePointerPlaceFor(place)
  if !ok{return false}
  r.places[place.ID]=row;return true
 }
 for _,place:=range fn.Places[1:]{
  if place.Kind==IRPlaceSymbol&&place.Symbol==symbol{
   if place.Type!=typ||!rootSpans[place.Span]||rootBySpan[place.Span]!=0||!addPlace(place){return nil,false}
   rootBySpan[place.Span]=place.ID
  }
  field,known:=fields[place.Span]
  if !known{continue}
  switch place.Kind{
  case IRPlaceDeref:
   if derefBySpan[place.Span]!=0||!types.Identical(typedIRReadableCallType(p,place.Type),ptr.Elem())||!addPlace(place){return nil,false}
   derefBySpan[place.Span]=place.ID
  case IRPlaceField:
   if fieldBySpan[place.Span]!=0||len(place.Field)!=1||place.Field[0]!=field.field||
    !typedIRReadableScalarType(p,place.Type)||!types.Identical(typedIRReadableCallType(p,place.Type),field.typ)||!addPlace(place){return nil,false}
   fieldBySpan[place.Span]=place.ID
  }
 }
 if len(rootBySpan)!=len(rootSpans)||len(derefBySpan)!=len(fields)||len(fieldBySpan)!=len(fields){return nil,false}
 for span,id:=range fieldBySpan{if r.places[id].parent!=derefBySpan[span]{return nil,false}}
 for _,place:=range fn.Places[1:]{
  if _,owned:=r.places[place.Parent];owned{
   parent:=r.places[place.Parent]
   if parent.kind!=IRPlaceDeref||fieldBySpan[parent.span]!=place.ID{return nil,false}
  }
  if place.Symbol==symbol&&!r.place(p,fn,place.ID){return nil,false}
 }
 type occurrence struct{position typedIRReadablePointerPosition;op IRInstr}
 defs:=make(map[IRValueID]typedIRReadableGlobalDefinition)
 duplicates:=make(map[IRValueID]bool)
 byPlace:=make(map[IRPlaceID]occurrence)
 actualPlaceUses:=make(map[IRPlaceID]int)
 actualValueUses:=make(map[IRValueID]int)
 var declared occurrence
 addOp:=func(row occurrence)bool{
  key:=typedIRReadableLogicalOpKey{row.position.block,row.position.index}
  if _,known:=r.ops[key];known{return false}
  op,ok:=typedIRReadablePointerOpFor(p,row.op)
  if !ok{return false}
  r.ops[key]=op;return true
 }
 addValue:=func(id IRValueID,span IRSpan)bool{
  if id==0||int(id)>=len(fn.Values)||duplicates[id]{return false}
  if _,known:=r.values[id];known{return false}
  value:=fn.Values[id]
  if value.ID!=id||value.Type!=typ||value.Span!=span{return false}
  r.values[id]=typedIRReadablePointerValue{typ,span};return true
 }
 for _,place:=range fn.Places[1:]{
  if place.Base!=0{actualValueUses[place.Base]++}
  if place.Index!=0{actualValueUses[place.Index]++}
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   pos:=typedIRReadablePointerPosition{block.ID,index}
   row:=occurrence{pos,op}
   if len(op.SelectCases)!=0{return nil,false}
   for _,id:=range op.Results{
    if _,known:=defs[id];known{duplicates[id]=true}
    defs[id]=typedIRReadableGlobalDefinition{block.ID,index}
   }
   for _,id:=range op.Inputs{actualValueUses[id]++}
   if op.Callee!=0{actualValueUses[op.Callee]++}
   if op.Symbol==symbol{
    if declared.position.block!=0||!typedIRReadableLocalDeclareShape(op)||op.Type!=typ||op.Span!=declaration{return nil,false}
    declared=row
   }
   for _,id:=range op.Places{
    if !r.place(p,fn,id){continue}
    if r.places[id].kind==IRPlaceDeref||len(op.Places)!=1{return nil,false}
    actualPlaceUses[id]++
    byPlace[id]=row
   }
  }
  for _,id:=range block.Term.Inputs{actualValueUses[id]++}
 }
 if declared.position.block==0||!addOp(declared){return nil,false}
 for span,id:=range rootBySpan{
  count:=actualPlaceUses[id]
  if span==declarationName{if count!=0{return nil,false}}else if count!=1{return nil,false}
 }
 for _,id:=range fieldBySpan{if actualPlaceUses[id]!=1{return nil,false}}
 producer:=func(id IRValueID)(occurrence,bool){
  loc,known:=defs[id]
  if !known||duplicates[id]||loc.block==0||int(loc.block)>=len(fn.Blocks)||loc.index<0||loc.index>=len(fn.Blocks[loc.block].Instrs){return occurrence{},false}
  return occurrence{typedIRReadablePointerPosition{loc.block,loc.index},fn.Blocks[loc.block].Instrs[loc.index]},true
 }
 checkStore:=func(row occurrence,span IRSpan)(IRValueID,bool){
  if row.position.block==0||row.op.Op!=IRStore||row.op.Span!=span||len(row.op.Inputs)!=1||len(row.op.Results)!=0||
   len(row.op.Places)!=1||actualValueUses[row.op.Inputs[0]]!=1{return 0,false}
  return row.op.Inputs[0],true
 }
 zeroStore,newStore:=byPlace[rootBySpan[declaration]],byPlace[rootBySpan[assignmentName]]
 zeroID,ok:=checkStore(zeroStore,declaration)
 if !ok{return nil,false}
 zero,ok:=producer(zeroID)
 if !ok||zero.op.Op!=IRZero||zero.op.Span!=declaration||zero.op.Type!=typ||len(zero.op.Inputs)!=0||len(zero.op.Results)!=1||
  len(zero.op.Places)!=0||zero.position.block!=declared.position.block||zero.position.block!=zeroStore.position.block||
  declared.position.index+1!=zero.position.index||zero.position.index+1!=zeroStore.position.index||!addValue(zeroID,declaration)||
  !addOp(zero)||!addOp(zeroStore){return nil,false}
 newID,ok:=checkStore(newStore,assignment)
 if !ok{return nil,false}
 fresh,ok:=producer(newID)
 newSpan:=p.Span(fn.File,allocation)
 if !ok||fresh.op.Op!=IRNew||fresh.op.Span!=newSpan||fresh.op.Type!=typ||len(fresh.op.Inputs)!=0||
  len(fresh.op.Results)!=1||len(fresh.op.Places)!=0||fresh.position.block!=newStore.position.block||
  fresh.position.index+1!=newStore.position.index||!addValue(newID,newSpan)||!addOp(fresh)||!addOp(newStore){return nil,false}
 r.inputUses[zeroID]=zeroStore.position;r.inputUses[newID]=newStore.position;r.initialize=newStore.position
 fieldReads:=make(map[IRValueID]IRSpan)
 fieldStores:=make(map[IRSpan]occurrence)
 for span,field:=range fields{
  root:=byPlace[rootBySpan[field.receiver]]
  deref:=r.places[derefBySpan[span]]
  placeID:=fieldBySpan[span]
  row:=byPlace[placeID]
  if root.op.Op!=IRLoad||root.op.Span!=field.receiver||root.op.Type!=typ||len(root.op.Results)!=1||len(root.op.Inputs)!=0||
   len(root.op.Places)!=1||deref.base!=root.op.Results[0]||actualValueUses[deref.base]!=1||!addValue(deref.base,field.receiver)||
   !addOp(root)||row.position.block!=root.position.block||row.position.index<=root.position.index{return nil,false}
  r.loads[deref.base]=root.position
  r.fields[placeID]=row.position
  if field.rhs!=nil{
   if row.op.Op!=IRStore||row.op.Span!=field.store||len(row.op.Inputs)!=1||len(row.op.Results)!=0||len(row.op.Places)!=1||
    row.op.Inputs[0]==0||int(row.op.Inputs[0])>=len(fn.Values)||fn.Values[row.op.Inputs[0]].Type!=fn.Places[placeID].Type{return nil,false}
   fieldStores[span]=row
  }else{
   if row.op.Op!=IRLoad||row.op.Span!=span||row.op.Type!=fn.Places[placeID].Type||len(row.op.Inputs)!=0||
    len(row.op.Results)!=1||len(row.op.Places)!=1||row.op.Results[0]==0||int(row.op.Results[0])>=len(fn.Values)||
    fn.Values[row.op.Results[0]].Span!=span||fn.Values[row.op.Results[0]].Type!=row.op.Type{return nil,false}
   fieldReads[row.op.Results[0]]=span
  }
  if !addOp(row){return nil,false}
 }
 if len(r.values)!=len(fields)+2||len(r.loads)!=len(fields)||len(r.fields)!=len(fields){return nil,false}
 for _,v:=range fn.Values[1:]{
  if types.Identical(typedIRReadableCallType(p,v.Type),object.Type())!=r.value(p,fn,v.ID){return nil,false}
 }
 for id:=range r.values{if actualValueUses[id]!=1{return nil,false}}
 // Independent checked source operand proof for each actual field
 // store. Only an already owned field load is a new RHS leaf.
 for span,row:=range fieldStores{
  field:=fields[span]
  proofs,ok:=typedIRReadableScalarSourceRHSWithField(p,fn,pkg.Info,field.rhs,row.op.Inputs[0],defs,duplicates,make(map[IRValueID]bool),nil,
   func(sel *ast.SelectorExpr,proof typedIRReadableGlobalInputProof)bool{
    sourceSpan:=p.Span(fn.File,sel)
    known,exists:=fields[sourceSpan]
    return exists&&known.selector==sel&&known.rhs==nil&&fieldReads[proof.value]==sourceSpan&&
     r.owns(proof.producerBlock,proof.producerIndex)&&proof.producerKind==IRLoad
   })
  if !ok||len(proofs)==0{return nil,false}
  previous:=byPlace[rootBySpan[field.receiver]].position.index
  for _,proof:=range proofs{
   if proof.producerBlock!=row.position.block||proof.producerIndex<=previous||proof.producerIndex>=row.position.index{return nil,false}
   previous=proof.producerIndex
  }
 }
 return r,true
}

func(r *typedIRReadablePointerReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,dom *typedIRReadableAncestors)bool{
 if !r.identityValid(p,fn,owner)||dom==nil||!r.origin.valid(p,fn){return false}
 fresh,ok:=typedIRReadablePointers(p,fn,owner)
 if !ok||fresh==nil||fresh.symbol!=r.symbol||fresh.object!=r.object||fresh.typ!=r.typ||fresh.initialize!=r.initialize||
  !maps.Equal(r.places,fresh.places)||!maps.Equal(r.values,fresh.values)||!maps.Equal(r.ops,fresh.ops)||
  !maps.Equal(r.inputUses,fresh.inputUses)||!maps.Equal(r.loads,fresh.loads)||!maps.Equal(r.fields,fresh.fields){return false}
 dominates:=func(a,b typedIRReadablePointerPosition)bool{
  return a.block!=0&&b.block!=0&&(a.block==b.block&&a.index<b.index||a.block!=b.block&&dom.lca(a.block,b.block)==a.block)
 }
 for _,load:=range r.loads{if !dominates(r.initialize,load){return false}}
 for id,position:=range r.fields{
  place:=r.places[id];deref:=r.places[place.parent]
  load,known:=r.loads[deref.base]
  if !known||!dominates(load,position){return false}
 }
 // Exact zero store must precede the checked fresh allocation/store.
 for id,pos:=range r.inputUses{
  if pos==r.initialize{continue}
  if !r.value(p,fn,id)||!dominates(pos,r.initialize){return false}
 }
 return true
}
