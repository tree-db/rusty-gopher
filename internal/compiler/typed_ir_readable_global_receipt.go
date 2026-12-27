package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "slices"
)

func typedIRReadableGlobalSymbol(p *IRProgram,id IRSymbolID)bool{
 return p!=nil&&id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Kind==IRSymbolVar&&p.Symbols[id].Global
}

// Retain only module-roster-validated scalar globals whose original
// physical program has no worker or escaped storage. This is a
// presentation admission, not a new global storage/initialization path.
func pruneTypedIRReadableGlobalPresentation(p *IRProgram,eligible map[IRSymbolID]IRFileID){
 if len(eligible)==0{return}
 for _,fn:=range p.Functions{
  if fn==nil{continue}
  roots:=make([]IRSymbolID,len(fn.Places))
  for index:=1;index<len(fn.Places);index++{
   place:=fn.Places[index]
   if place.ID!=IRPlaceID(index){clear(eligible);return}
   if typedIRReadableGlobalSymbol(p,place.Symbol){
    roots[index]=place.Symbol
    if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{delete(eligible,place.Symbol)}
   }
   if place.Parent!=0{
    if int(place.Parent)>=index{clear(eligible);return}
    if root:=roots[place.Parent];root!=0{roots[index]=root;delete(eligible,root)}
   }
  }
  for _,block:=range fn.Blocks{
   for _,op:=range block.Instrs{
    switch op.Op{
    case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:clear(eligible);return
    }
    initializing:=fn.InitOwner&&(op.Op==IRDeclare||op.Op==IRZero)
    if typedIRReadableGlobalSymbol(p,op.Symbol)&&!initializing{delete(eligible,op.Symbol)}
    for _,id:=range op.Places{
     if id==0||int(id)>=len(roots){clear(eligible);return}
     if root:=roots[id];root!=0&&op.Op!=IRLoad&&op.Op!=IRStore&&!initializing{delete(eligible,root)}
    }
   }
  }
 }
}

type typedIRReadableGlobalPlaceProof struct{
 symbol IRSymbolID
 file IRFileID
 span IRSpan
 object *types.Var
}
type typedIRReadableGlobalInstructionKey struct{
 block IRBlockID
 index int
}
type typedIRReadableGlobalInstructionProof struct{
 op IROp
 span IRSpan
 places []IRPlaceID
 inputs,results []IRValueID
 typ IRTypeID
 symbol IRSymbolID
 rhs []typedIRReadableGlobalInputProof
}
type typedIRReadableGlobalInputProof struct{
 value IRValueID
 typ IRTypeID
 span IRSpan
 producerBlock IRBlockID
 producerIndex int
 producerKind IROp
 token token.Token
 inputs []IRValueID
 places []IRPlaceID
 loadSymbol IRSymbolID
 loadObject types.Object
 constant constant.Value
}
type typedIRReadableGlobalDefinition struct{
 block IRBlockID
 index int
}
type typedIRReadableGlobalReceipt struct{
 program *IRProgram
 function *IRFunction
 owner *typedIRReadableModulePlan
 origin *typedIRReadableGlobalOrigin
 places map[IRPlaceID]typedIRReadableGlobalPlaceProof
 operations map[typedIRReadableGlobalInstructionKey]typedIRReadableGlobalInstructionProof
 barriers map[typedIRReadableGlobalInstructionKey]IRSpan
}

func(r *typedIRReadableGlobalReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r.identityValid(p,fn,owner)&&r.origin.valid(p,fn)
}
func(r *typedIRReadableGlobalReceipt) identityValid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r!=nil&&fn!=nil&&r.program==p&&r.function==fn&&r.owner==owner&&r.origin!=nil&&fn.readableGlobalOrigin==r.origin
}
func(r *typedIRReadableGlobalReceipt) place(p *IRProgram,fn *IRFunction,id IRPlaceID)bool{
 if r==nil||r.program!=p||r.function!=fn||r.owner==nil||r.owner.program!=p||
  id==0||int(id)>=len(fn.Places){return false}
 proof,ok:=r.places[id]
 if !ok||proof.symbol==0||int(proof.symbol)>=len(p.Symbols)||proof.file==0||
  int(proof.file)>=len(p.Files)||r.owner.globalPresentation[proof.symbol]!=proof.file{return false}
 place:=fn.Places[id]
 sym:=p.Symbols[proof.symbol]
 return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==proof.symbol&&place.Span==proof.span&&
  place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Type==sym.Type&&
  sym.ID==proof.symbol&&sym.Global&&!sym.External&&sym.Kind==IRSymbolVar&&sym.Package==fn.Package&&
  sym.Span.File==proof.file&&p.Files[proof.file].Package==fn.Package&&sym.Object==proof.object&&typedIRReadableScalarType(p,sym.Type)
}
func typedIRReadableGlobalPlace(p *IRProgram,fn *IRFunction,id IRPlaceID)bool{
 if id==0||int(id)>=len(fn.Places){return false}
 symbol:=fn.Places[id].Symbol
 return typedIRReadableGlobalSymbol(p,symbol)
}

// Revalidate each actual original operation at the existing CFG use
// proof. A forged/stale span alone cannot grant a different place.
func typedIRReadableGlobalInstruction(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,r *typedIRReadableGlobalReceipt,block IRBlockID,index int,op IRInstr)bool{
 global:=false
 if typedIRReadableGlobalSymbol(p,op.Symbol){return false}
 for _,id:=range op.Places{
  if !typedIRReadableGlobalPlace(p,fn,id){continue}
  if !r.place(p,fn,id){return false}
  global=true
 }
 if r==nil{return !global}
 if !r.identityValid(p,fn,owner){return false}
 key:=typedIRReadableGlobalInstructionKey{block,index}
 barrier,atBarrier:=r.barriers[key]
 if (op.Op==IRCall)!=atBarrier||atBarrier&&op.Span!=barrier{return false}
 proof,known:=r.operations[key]
 if !global{return !known}
 if !known||(op.Op!=IRLoad&&op.Op!=IRStore)||proof.op!=op.Op||proof.span!=op.Span||
  proof.typ!=op.Type||proof.symbol!=op.Symbol||!slices.Equal(proof.places,op.Places)||
  !slices.Equal(proof.inputs,op.Inputs)||!slices.Equal(proof.results,op.Results){return false}
 for _,rhs:=range proof.rhs{if !typedIRReadableGlobalInputValid(p,fn,rhs){return false}}
 return true
}

func typedIRReadableGlobalInputValid(p *IRProgram,fn *IRFunction,proof typedIRReadableGlobalInputProof)bool{
 return typedIRReadableScalarSourceInputValid(p,fn,proof,nil)
}

// The ordinary global receipt retains the nil divisor policy. A
// separately checked logical operand may reuse an already-authenticated
// exact local/constant divisor operation in its source producer tree.
func typedIRReadableScalarSourceInputValid(p *IRProgram,fn *IRFunction,proof typedIRReadableGlobalInputProof,divisor func(IRInstr)bool)bool{
 if proof.value==0||int(proof.value)>=len(fn.Values)||proof.producerBlock==0||int(proof.producerBlock)>=len(fn.Blocks)||
  proof.producerIndex<0||proof.producerIndex>=len(fn.Blocks[proof.producerBlock].Instrs){return false}
 value:=fn.Values[proof.value]
 producer:=fn.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 if value.ID!=proof.value||value.Type!=proof.typ||value.Span!=proof.span||producer.Op!=proof.producerKind||
  producer.Span!=proof.span||len(producer.Results)!=1||producer.Results[0]!=proof.value||producer.Type!=proof.typ||
  producer.Token!=proof.token||!slices.Equal(producer.Inputs,proof.inputs)||!slices.Equal(producer.Places,proof.places)||
  !typedIRReadableScalarInstructionReceipt(p,fn,proof.producerBlock,producer,nil,nil,divisor!=nil&&divisor(producer)){return false}
 if proof.constant!=nil{return producer.Op==IRConst&&producer.Constant!=nil&&producer.Constant.Kind()==proof.constant.Kind()&&constant.Compare(producer.Constant,token.EQL,proof.constant)}
 if proof.loadObject!=nil{
  if producer.Op!=IRLoad||len(producer.Places)!=1||proof.loadSymbol==0||int(proof.loadSymbol)>=len(p.Symbols){return false}
  id:=producer.Places[0]
  if id==0||int(id)>=len(fn.Places){return false}
  place:=fn.Places[id];sym:=p.Symbols[proof.loadSymbol]
  return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==proof.loadSymbol&&place.Type==proof.typ&&
   place.Span==proof.span&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&
   sym.ID==proof.loadSymbol&&sym.Kind==IRSymbolVar&&sym.Object==proof.loadObject&&sym.Type==proof.typ
 }
 return producer.Op==IRUnary||producer.Op==IRBinary
}


// Authenticate the checked RHS producer tree using the existing scalar
// instruction shape, not a new renderer or alternate lowering. One
// actual value/source expression per node; calls, casts and tuples
// retain dispatcher until separately proved.
func typedIRReadableGlobalRHS(p *IRProgram,fn *IRFunction,info *types.Info,expr ast.Expr,id IRValueID,
 defs map[IRValueID]typedIRReadableGlobalDefinition,duplicate,seen map[IRValueID]bool)([]typedIRReadableGlobalInputProof,bool){
 return typedIRReadableScalarSourceRHS(p,fn,info,expr,id,defs,duplicate,seen,nil)
}

func typedIRReadableScalarSourceRHS(p *IRProgram,fn *IRFunction,info *types.Info,expr ast.Expr,id IRValueID,
 defs map[IRValueID]typedIRReadableGlobalDefinition,duplicate,seen map[IRValueID]bool,divisor func(IRInstr)bool)([]typedIRReadableGlobalInputProof,bool){
 return typedIRReadableScalarSourceRHSWithField(p,fn,info,expr,id,defs,duplicate,seen,divisor,nil)
}

// Only a separately authenticated exact physical field load can
// bypass the old direct-symbol load leaf. All older source callers
// supply nil, and scalar operands/operators remain unchanged.
func typedIRReadableScalarSourceRHSWithField(p *IRProgram,fn *IRFunction,info *types.Info,expr ast.Expr,id IRValueID,
 defs map[IRValueID]typedIRReadableGlobalDefinition,duplicate,seen map[IRValueID]bool,divisor func(IRInstr)bool,
 field func(*ast.SelectorExpr,typedIRReadableGlobalInputProof)bool)([]typedIRReadableGlobalInputProof,bool){
 var proofs []typedIRReadableGlobalInputProof
 var visit func(ast.Expr,IRValueID,int)bool
 visit=func(expr ast.Expr,id IRValueID,depth int)bool{
  // Optional readable presentation must not require unbounded source
  // expression recursion; the ordinary renderer remains available.
  if depth>64||expr==nil||id==0||int(id)>=len(fn.Values)||duplicate[id]||seen[id]{return false}
  seen[id]=true
  expr=ast.Unparen(expr)
  value:=fn.Values[id]
  sourceType:=info.TypeOf(expr)
  if value.ID!=id||!typedIRReadableScalarType(p,value.Type)||value.Span!=p.Span(fn.File,expr)||sourceType==nil{return false}
  checked:=info.Types[expr].Value
  if checked!=nil{
   if !types.AssignableTo(sourceType,p.Types[value.Type].Go){return false}
  }else if !types.Identical(sourceType,p.Types[value.Type].Go){return false}
  definition,found:=defs[id]
  if !found||definition.block==0||int(definition.block)>=len(fn.Blocks)||definition.index<0||
   definition.index>=len(fn.Blocks[definition.block].Instrs){return false}
  producer:=fn.Blocks[definition.block].Instrs[definition.index]
  proof:=typedIRReadableGlobalInputProof{value:id,typ:value.Type,span:value.Span,
   producerBlock:definition.block,producerIndex:definition.index,producerKind:producer.Op,token:producer.Token,
   inputs:append([]IRValueID(nil),producer.Inputs...),places:append([]IRPlaceID(nil),producer.Places...),constant:checked}
  if checked==nil{
   switch source:=expr.(type){
   case *ast.Ident:
    object,ok:=info.Uses[source].(*types.Var)
    if !ok||object==nil||producer.Op!=IRLoad||len(producer.Places)!=1{return false}
    placeID:=producer.Places[0]
    if placeID==0||int(placeID)>=len(fn.Places){return false}
    proof.loadSymbol,proof.loadObject=fn.Places[placeID].Symbol,object
   case *ast.SelectorExpr:
    if field==nil||producer.Op!=IRLoad||producer.Type!=value.Type||producer.Span!=value.Span||
     len(producer.Results)!=1||producer.Results[0]!=id||len(producer.Inputs)!=0||len(producer.Places)!=1||!field(source,proof){return false}
    proofs=append(proofs,proof);return true
   case *ast.UnaryExpr:
    if producer.Op!=IRUnary||producer.Token!=source.Op||len(producer.Inputs)!=1||
     !visit(source.X,producer.Inputs[0],depth+1){return false}
   case *ast.BinaryExpr:
    if producer.Op!=IRBinary||producer.Token!=source.Op||len(producer.Inputs)!=2||
     !visit(source.X,producer.Inputs[0],depth+1)||!visit(source.Y,producer.Inputs[1],depth+1){return false}
   default:return false
   }
  }
  if !typedIRReadableScalarSourceInputValid(p,fn,proof,divisor){return false}
  proofs=append(proofs,proof)
  return true
 }
 if !visit(expr,id,0){return nil,false}
 return proofs,true
}

// Reuse the standard checked AST traversal, visiting effects on exit
// (call after arguments, assignment after RHS). Go for post runs after
// the body rather than the AST field order. Unknown control forms keep
// fallback. This ordinal is only compared inside a physical block.
func typedIRReadableGlobalSourcePostorder(root ast.Node,after func(ast.Node)bool)bool{
 if root==nil{return true}
 valid:=true
 var stack []ast.Node
 ast.Inspect(root,func(n ast.Node)bool{
  if !valid{return false}
  if n==nil{
   if len(stack)==0{valid=false;return false}
   last:=stack[len(stack)-1];stack=stack[:len(stack)-1]
   valid=after(last)
   return valid
  }
  switch node:=n.(type){
  case *ast.FuncLit:return false
  case *ast.ForStmt:
   valid=typedIRReadableGlobalSourcePostorder(node.Init,after)&&typedIRReadableGlobalSourcePostorder(node.Cond,after)&&
    typedIRReadableGlobalSourcePostorder(node.Body,after)&&typedIRReadableGlobalSourcePostorder(node.Post,after)&&after(node)
   return false
  case *ast.RangeStmt,*ast.SwitchStmt,*ast.TypeSwitchStmt,*ast.SelectStmt,*ast.GoStmt,*ast.DeferStmt:
   valid=false;return false
  case *ast.BranchStmt:
   if node.Tok==token.GOTO||node.Tok==token.FALLTHROUGH{valid=false;return false}
  }
  stack=append(stack,n)
  return true
 })
 return valid&&len(stack)==0
}

// Same-package checked identifiers only. Source reads and simple
// assignment operands are consumed by their actual physical operations;
// no address, compound assignment, imported selector or global
// declaration/zero acquires authority here.
func typedIRReadableGlobals(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)(*typedIRReadableGlobalReceipt,bool){
 if p==nil||fn==nil||owner==nil||owner.program!=p||fn.Decl==nil||fn.Body==nil||
  owner.declarations[fn.Decl]!=fn.File||fn.Decl.Body!=fn.Body||len(fn.Places)==0||len(fn.Blocks)<2{return nil,false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{return nil,false}
 var r *typedIRReadableGlobalReceipt
 var objects map[types.Object]IRSymbolID
 for index:=1;index<len(fn.Places);index++{
  id:=IRPlaceID(index)
  if !typedIRReadableGlobalPlace(p,fn,id){continue}
  place:=fn.Places[id]
  sym:=p.Symbols[place.Symbol]
  file:=owner.globalPresentation[place.Symbol]
  object,ok:=sym.Object.(*types.Var)
  if !ok||object==nil||file==0||object.Pkg()!=pkg.Type||object.Parent()!=pkg.Type.Scope()||
   p.symbolIDs[object]!=place.Symbol||place.Span.File!=fn.File||place.Span.Start>=place.Span.End{return nil,false}
  if r==nil{
   objects=make(map[types.Object]IRSymbolID)
   if !fn.readableGlobalOrigin.valid(p,fn){return nil,false}
   r=&typedIRReadableGlobalReceipt{program:p,function:fn,owner:owner,origin:fn.readableGlobalOrigin,
    places:make(map[IRPlaceID]typedIRReadableGlobalPlaceProof),operations:make(map[typedIRReadableGlobalInstructionKey]typedIRReadableGlobalInstructionProof),
    barriers:make(map[typedIRReadableGlobalInstructionKey]IRSpan)}
  }
  r.places[id]=typedIRReadableGlobalPlaceProof{place.Symbol,file,place.Span,object}
  if !r.place(p,fn,id){return nil,false}
  if previous:=objects[object];previous!=0&&previous!=place.Symbol{return nil,false}
  objects[object]=place.Symbol
 }
 if r==nil{return nil,true}
 type operand struct{span,rhs IRSpan;symbol IRSymbolID;expression ast.Expr;ordinal int}
 type readOperand struct{symbol IRSymbolID;ordinal int}
 reads:=make(map[IRSpan]readOperand)
 stores:=make(map[IRSpan][]operand)
 writesOnly:=make(map[IRSpan]bool)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  if stmt,ok:=n.(*ast.AssignStmt);ok{
   for position,lhs:=range stmt.Lhs{
    ident,ok:=ast.Unparen(lhs).(*ast.Ident)
    if !ok{valid=false;return false}
    symbol:=objects[pkg.Info.Uses[ident]]
    if symbol==0{continue}
    if stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=len(stmt.Rhs){valid=false;return false}
    rhs:=ast.Unparen(stmt.Rhs[position])
    sourceType:=pkg.Info.TypeOf(rhs)
    if sourceType==nil||!types.AssignableTo(sourceType,p.Symbols[symbol].Object.Type()){valid=false;return false}
    rhsSpan:=p.Span(fn.File,rhs)
    if rhsSpan.File!=fn.File||rhsSpan.Start>=rhsSpan.End{valid=false;return false}
    span:=p.Span(fn.File,ident)
    statement:=p.Span(fn.File,stmt)
    if writesOnly[span]{valid=false;return false}
    writesOnly[span]=true
    stores[statement]=append(stores[statement],operand{span:span,rhs:rhsSpan,symbol:symbol,expression:rhs})
   }
  }
  if ident,ok:=n.(*ast.Ident);ok{
   symbol:=objects[pkg.Info.Uses[ident]]
   if symbol!=0{
    span:=p.Span(fn.File,ident)
    if reads[span].symbol!=0{valid=false;return false}
    reads[span]=readOperand{symbol:symbol}
   }
  }
  return true
 })
 if !valid{return nil,false}
 for span:=range writesOnly{
  if reads[span].symbol==0{return nil,false}
  delete(reads,span)
 }
 sites,ok:=typedIRReadableCallSites(p,fn,owner)
 if !ok{return nil,false}
 callOrder:=make(map[IRSpan]int)
 ordinal:=0
 if !typedIRReadableGlobalSourcePostorder(fn.Body,func(node ast.Node)bool{
  switch n:=node.(type){
  case *ast.Ident:
   span:=p.Span(fn.File,n)
   if read,ok:=reads[span];ok{
    if read.ordinal!=0{return false}
    ordinal++;read.ordinal=ordinal;reads[span]=read
   }
  case *ast.AssignStmt:
   span:=p.Span(fn.File,n)
   if rows,ok:=stores[span];ok{
    for i:=range rows{if rows[i].ordinal!=0{return false};ordinal++;rows[i].ordinal=ordinal}
    stores[span]=rows
   }
  case *ast.CallExpr:
   span:=p.Span(fn.File,n)
   if site,ok:=sites[span];ok{
    if site.call!=n||callOrder[span]!=0{return false}
    ordinal++;callOrder[span]=ordinal
   }
  }
  return true
 })||len(callOrder)!=len(sites){return nil,false}
 for _,read:=range reads{if read.ordinal==0{return nil,false}}
 for _,rows:=range stores{for _,row:=range rows{if row.ordinal==0{return nil,false}}}
 defs:=make(map[IRValueID]typedIRReadableGlobalDefinition)
 duplicate:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{for index,op:=range block.Instrs{for _,id:=range op.Results{
  if _,exists:=defs[id];exists{duplicate[id]=true}
  defs[id]=typedIRReadableGlobalDefinition{block.ID,index}
 }}}
 used:=make(map[IRPlaceID]bool)
 seenRHS:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{
  last:=0
  for index,op:=range block.Instrs{
   if op.Op==IRCall{
    order:=callOrder[op.Span]
    if order<=last{return nil,false}
    last=order
    r.barriers[typedIRReadableGlobalInstructionKey{block.ID,index}]=op.Span
   }
   global:=false
   var inputs []typedIRReadableGlobalInputProof
   for position,id:=range op.Places{
    proof,known:=r.places[id]
    if !known{continue}
    if !r.place(p,fn,id){return nil,false}
    used[id]=true
    global=true
    switch op.Op{
    case IRLoad:
     read:=reads[op.Span]
     if len(op.Places)!=1||op.Span!=proof.span||read.symbol!=proof.symbol||read.ordinal<=last{return nil,false}
     last=read.ordinal
     delete(reads,op.Span)
    case IRStore:
     expected:=stores[op.Span]
     if len(expected)==0||expected[0].span!=proof.span||expected[0].symbol!=proof.symbol||position>=len(op.Inputs)||expected[0].ordinal<=last{return nil,false}
     last=expected[0].ordinal
     value:=op.Inputs[position]
     if value==0||int(value)>=len(fn.Values)||fn.Values[value].Type!=fn.Places[id].Type||fn.Values[value].Span!=expected[0].rhs{return nil,false}
     rhs,ok:=typedIRReadableGlobalRHS(p,fn,pkg.Info,expected[0].expression,value,defs,duplicate,seenRHS)
     if !ok{return nil,false}
     inputs=append(inputs,rhs...)
     if len(expected)==1{delete(stores,op.Span)}else{stores[op.Span]=expected[1:]}
    default:return nil,false
    }
   }
   if global{
    key:=typedIRReadableGlobalInstructionKey{block.ID,index}
    r.operations[key]=typedIRReadableGlobalInstructionProof{op.Op,op.Span,
     append([]IRPlaceID(nil),op.Places...),append([]IRValueID(nil),op.Inputs...),append([]IRValueID(nil),op.Results...),op.Type,op.Symbol,inputs}
   }
   if !typedIRReadableGlobalInstruction(p,fn,owner,r,block.ID,index,op){return nil,false}
  }
 }
 if len(used)!=len(r.places)||len(reads)!=0||len(stores)!=0{return nil,false}
 return r,true
}
