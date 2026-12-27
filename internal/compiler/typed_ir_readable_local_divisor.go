package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "maps"
)

// Restricted source receipt for a nonzero checked local initializer.
// This is not an arbitrary dynamic-divisor or exceptional-behavior grant:
// the existing renderer sees the same original scalar operation.
type typedIRReadableLocalDivisorInit struct{
 object *types.Var
 typ IRTypeID
 declSpan,nameSpan,valueSpan IRSpan
 value string
 declareBlock,storeBlock IRBlockID
 declareIndex,storeIndex int
 valueID IRValueID
}

type typedIRReadableLocalDivisorLoad struct{
 symbol IRSymbolID
 typ IRTypeID
 id IRValueID
 block IRBlockID
 index int
}

type typedIRReadableLocalDivisorOp struct{
 operator token.Token
 typ IRTypeID
 left,right,result IRValueID
 loadSpan IRSpan
}

type typedIRReadableLocalDivisorReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 inits map[IRSymbolID]typedIRReadableLocalDivisorInit
 reads map[IRSpan]typedIRReadableLocalDivisorLoad
 ops map[IRSpan]typedIRReadableLocalDivisorOp
}

// Establish a single checked local Var and exact original direct load
// for every not-already-constant denominator, then one actual source
// and physical declaration/read/write roster for those slots.
func typedIRReadableLocalDivisors(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,info *types.Info,expressions map[IRSpan]ast.Expr,defs map[IRValueID]typedIRReadableExtraDefinition,duplicates map[IRValueID]bool,ops []IRInstr)(*typedIRReadableLocalDivisorReceipt,bool){
 if len(ops)==0{return nil,true}
 if p==nil||fn==nil||owner==nil||owner.program!=p||owner.bindings==nil||owner.bindings.Program!=p||
  fn.Body==nil||fn.Decl==nil||fn.Body!=fn.Decl.Body||info==nil||len(fn.Captures)!=0||len(fn.CapturedCells)!=0||
  fn.InitOwner||fn.Closure!=0||fn.Receiver!=0||fn.RangeDeferOwner!=0||fn.ManualAdapter!=0||fn.localResource!=nil{return nil,false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Type==nil||pkg.Info!=info{return nil,false}
 r:=&typedIRReadableLocalDivisorReceipt{program:p,function:fn,owner:owner,
  inits:make(map[IRSymbolID]typedIRReadableLocalDivisorInit),reads:make(map[IRSpan]typedIRReadableLocalDivisorLoad),ops:make(map[IRSpan]typedIRReadableLocalDivisorOp)}
 locals:=make(map[IRSymbolID]int)
 for _,id:=range fn.Locals{locals[id]++}
 objects:=make(map[*types.Var]IRSymbolID)
 for _,op:=range ops{
  if !typedIRReadableConstantDivisorOperation(op)||!typedIRReadableExactInteger(p,op.Type)||len(op.Inputs)!=2||len(op.Results)!=1{return nil,false}
  if _,exists:=r.ops[op.Span];exists{return nil,false}
  e,ok:=expressions[op.Span].(*ast.BinaryExpr)
  if !ok||e.Op!=op.Token||!typedIRReadableCallSameType(info.TypeOf(e),p.Types[op.Type].Go){return nil,false}
  result:=op.Results[0]
  if result==0||int(result)>=len(fn.Values)||fn.Values[result].ID!=result||fn.Values[result].Type!=op.Type||fn.Values[result].Span!=op.Span{return nil,false}
  for j,source:=range []ast.Expr{e.X,e.Y}{
   id:=op.Inputs[j]
   if id==0||int(id)>=len(fn.Values)||fn.Values[id].ID!=id||fn.Values[id].Type!=op.Type||
    fn.Values[id].Span!=p.Span(fn.File,ast.Unparen(source)){return nil,false}
  }
  right:=op.Inputs[1]
  ident,ok:=ast.Unparen(e.Y).(*ast.Ident)
  if !ok||info.Types[ident].Value!=nil||duplicates[right]{return nil,false}
  object,ok:=info.Uses[ident].(*types.Var)
  if !ok||object==nil||object.Pkg()!=pkg.Type||object.Parent()==pkg.Type.Scope()||object.IsField(){return nil,false}
  definition,known:=defs[right];load:=definition.instruction
  if !known||definition.block==0||load.Op!=IRLoad||len(load.Inputs)!=0||len(load.Results)!=1||load.Results[0]!=right||
   len(load.Places)!=1||load.Span!=fn.Values[right].Span||load.Type!=op.Type{return nil,false}
  placeID:=load.Places[0]
  if placeID==0||int(placeID)>=len(fn.Places){return nil,false}
  place:=fn.Places[placeID]
  id:=place.Symbol
  if id==0||int(id)>=len(p.Symbols)||locals[id]!=1||owner.bindings.locals[fn.Instance][object]!=id||
   place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Type!=op.Type||place.Span!=load.Span||
   place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return nil,false}
  sym:=p.Symbols[id]
  if sym.ID!=id||sym.Object!=object||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=fn.Package||sym.Type!=op.Type||
   !typedIRReadableCallSameType(object.Type(),p.Types[op.Type].Go){return nil,false}
  if old:=objects[object];old!=0&&old!=id{return nil,false}
  objects[object]=id
  r.inits[id]=typedIRReadableLocalDivisorInit{object:object,typ:op.Type}
  r.ops[op.Span]=typedIRReadableLocalDivisorOp{operator:op.Token,typ:op.Type,left:op.Inputs[0],right:right,result:result,loadSpan:load.Span}
 }

 // Check the actual original source variable definition, nonzero
 // constant and complete Uses occurrences before examining physical
 // memory effects. No closure/capture, write, or address source grant.
 uses:=make(map[IRSpan]IRSymbolID)
 variable:=func(e ast.Expr)IRSymbolID{
  if ident,ok:=ast.Unparen(e).(*ast.Ident);ok{
   if object,ok:=info.Uses[ident].(*types.Var);ok{return objects[object]}
  }
  return 0
 }
 valid:=true
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if !valid{return false}
  switch n:=node.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:
   valid=false;return false
  case *ast.AssignStmt:
   for _,left:=range n.Lhs{if variable(left)!=0{valid=false;return false}}
  case *ast.IncDecStmt:
   if variable(n.X)!=0{valid=false;return false}
  case *ast.RangeStmt:
   if n.Tok==token.ASSIGN&&(n.Key!=nil&&variable(n.Key)!=0||n.Value!=nil&&variable(n.Value)!=0){valid=false;return false}
  case *ast.UnaryExpr:
   if n.Op==token.AND&&variable(n.X)!=0{valid=false;return false}
  case *ast.ValueSpec:
   for _,ident:=range n.Names{
    object,ok:=info.Defs[ident].(*types.Var)
    if !ok{continue}
    id:=objects[object]
    if id==0{continue}
    row:=r.inits[id]
    if row.declSpan.File!=0||len(n.Names)!=1||len(n.Values)!=1||ident.Pos()!=object.Pos()||
     p.Symbols[id].Name!=ident.Name||p.Symbols[id].Span!=p.Span(fn.File,ident){valid=false;return false}
    value:=ast.Unparen(n.Values[0])
    checked,known:=info.Types[value]
    if !known||checked.Type==nil||checked.Value==nil||checked.Value.Kind()!=constant.Int||constant.Sign(checked.Value)==0||
     !types.AssignableTo(checked.Type,object.Type()){valid=false;return false}
    row.declSpan,row.nameSpan,row.valueSpan=p.Span(fn.File,n),p.Span(fn.File,ident),p.Span(fn.File,value)
    if row.declSpan.File!=fn.File||row.nameSpan.File!=fn.File||row.valueSpan.File!=fn.File||
     row.declSpan.Start>=row.declSpan.End||row.nameSpan.Start>=row.nameSpan.End||row.valueSpan.Start>=row.valueSpan.End{valid=false;return false}
    row.value=checked.Value.ExactString()
    r.inits[id]=row
   }
  case *ast.Ident:
   object,ok:=info.Uses[n].(*types.Var)
   if !ok{return true}
   id:=objects[object]
   if id==0{return true}
   span:=p.Span(fn.File,n)
   if span.File!=fn.File||span.Start>=span.End||uses[span]!=0{valid=false;return false}
   uses[span]=id
  }
  return true
 })
 if !valid{return nil,false}
 for _,row:=range r.inits{if row.declSpan.File==0{return nil,false}}

 // Each checked local has exactly one actual explicit declaration and
 // initializer store. All of its actual places are direct same-typed
 // loads/stores with their exact source occurrence, no alias or escape.
 places:=make(map[IRPlaceID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if row,found:=r.inits[op.Symbol];found{
    if !typedIRReadableLocalDeclareShape(op)||row.declareBlock!=0||op.Span!=row.declSpan||op.Type!=row.typ{return nil,false}
    row.declareBlock,row.declareIndex=block.ID,index
    r.inits[op.Symbol]=row
   }
   for _,placeID:=range op.Places{
    if placeID==0||int(placeID)>=len(fn.Places){return nil,false}
    place:=fn.Places[placeID]
    id:=place.Symbol
    row,found:=r.inits[id]
    if !found{continue}
    if places[placeID]||place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Type!=row.typ||
     place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
     !typedIRReadableInstructionMetadata(op)||len(op.Places)!=1{return nil,false}
    places[placeID]=true
    switch op.Op{
    case IRStore:
     if len(op.Inputs)!=1||len(op.Results)!=0||row.storeBlock!=0||row.declareBlock!=block.ID||
      row.declareIndex>=index||op.Span!=row.declSpan||place.Span!=row.nameSpan{return nil,false}
     value:=op.Inputs[0]
     if value==0||int(value)>=len(fn.Values)||duplicates[value]||fn.Values[value].ID!=value||
      fn.Values[value].Type!=row.typ||fn.Values[value].Span!=row.valueSpan{return nil,false}
     definition,known:=defs[value];producer:=definition.instruction
     if !known||definition.block!=block.ID||definition.index>=row.declareIndex||producer.Op!=IRConst||
      !typedIRReadableInstructionMetadata(producer)||len(producer.Results)!=1||producer.Results[0]!=value||
      len(producer.Inputs)!=0||len(producer.Places)!=0||producer.Type!=row.typ||producer.Span!=row.valueSpan||
      producer.Constant==nil||producer.Constant.Kind()!=constant.Int||constant.Sign(producer.Constant)==0||
      producer.Constant.ExactString()!=row.value{return nil,false}
     row.storeBlock,row.storeIndex,row.valueID=block.ID,index,value
     r.inits[id]=row
    case IRLoad:
     if len(op.Inputs)!=0||len(op.Results)!=1||op.Type!=row.typ||place.Span!=op.Span||uses[op.Span]!=id{return nil,false}
     if _,duplicate:=r.reads[op.Span];duplicate{return nil,false}
     result:=op.Results[0]
     if result==0||int(result)>=len(fn.Values)||duplicates[result]||fn.Values[result].ID!=result||
      fn.Values[result].Type!=row.typ||fn.Values[result].Span!=op.Span{return nil,false}
     r.reads[op.Span]=typedIRReadableLocalDivisorLoad{symbol:id,typ:row.typ,id:result,block:block.ID,index:index}
    default:return nil,false
    }
   }
  }
 }
 for index,place:=range fn.Places{
  if _,found:=r.inits[place.Symbol];found&&!places[IRPlaceID(index)]{return nil,false}
  if place.Parent!=0{
   if int(place.Parent)>=len(fn.Places){return nil,false}
   if _,found:=r.inits[fn.Places[place.Parent].Symbol];found{return nil,false}
  }
 }
 if len(r.reads)!=len(uses){return nil,false}
 for _,row:=range r.inits{if row.declareBlock==0||row.storeBlock==0||row.valueID==0{return nil,false}}
 for _,row:=range r.ops{
  load,ok:=r.reads[row.loadSpan]
  if !ok||load.id!=row.right||load.typ!=row.typ{return nil,false}
 }
 return r,true
}

// Rejoin checked source and actual physical memory facts once at
// region admission; then the actual CFG dominates every checked read.
// A same-block initializer must execute before its load. No inferred
// nonzero range facts, arbitrary parameter, or exceptional grant.
func(r *typedIRReadableLocalDivisorReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,dom *typedIRReadableAncestors)bool{
 if r==nil||r.program!=p||r.function!=fn||r.owner!=owner||dom==nil{return false}
 current,ok:=typedIRReadableExtras(p,fn,owner)
 if !ok||current==nil||current.localDivisors==nil{return false}
 fresh:=current.localDivisors
 if !maps.Equal(r.inits,fresh.inits)||!maps.Equal(r.reads,fresh.reads)||!maps.Equal(r.ops,fresh.ops){return false}
 for _,load:=range r.reads{
  init,ok:=r.inits[load.symbol]
  if !ok||init.storeBlock==0||load.block==0{return false}
  if init.storeBlock==load.block{
   if init.storeIndex>=load.index{return false}
  }else if dom.lca(init.storeBlock,load.block)!=init.storeBlock{return false}
 }
 return true
}

func(r *typedIRReadableLocalDivisorReceipt) allows(p *IRProgram,fn *IRFunction,op IRInstr)bool{
 if r==nil||r.program!=p||r.function!=fn||!typedIRReadableConstantDivisorOperation(op)||len(op.Inputs)!=2||len(op.Results)!=1{return false}
 row,ok:=r.ops[op.Span]
 return ok&&row.operator==op.Token&&row.typ==op.Type&&row.left==op.Inputs[0]&&row.right==op.Inputs[1]&&row.result==op.Results[0]
}
