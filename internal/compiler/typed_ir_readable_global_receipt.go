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
 places map[IRPlaceID]typedIRReadableGlobalPlaceProof
 operations map[typedIRReadableGlobalInstructionKey]typedIRReadableGlobalInstructionProof
}

func(r *typedIRReadableGlobalReceipt) valid(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)bool{
 return r!=nil&&r.program==p&&r.function==fn&&r.owner==owner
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
 if !r.valid(p,fn,owner){return false}
 proof,known:=r.operations[typedIRReadableGlobalInstructionKey{block,index}]
 if !global{return !known}
 if !known||(op.Op!=IRLoad&&op.Op!=IRStore)||proof.op!=op.Op||proof.span!=op.Span||
  proof.typ!=op.Type||proof.symbol!=op.Symbol||!slices.Equal(proof.places,op.Places)||
  !slices.Equal(proof.inputs,op.Inputs)||!slices.Equal(proof.results,op.Results){return false}
 for _,rhs:=range proof.rhs{if !typedIRReadableGlobalInputValid(p,fn,rhs){return false}}
 return true
}

func typedIRReadableGlobalInputValid(p *IRProgram,fn *IRFunction,proof typedIRReadableGlobalInputProof)bool{
 if proof.value==0||int(proof.value)>=len(fn.Values)||proof.producerBlock==0||int(proof.producerBlock)>=len(fn.Blocks)||
  proof.producerIndex<0||proof.producerIndex>=len(fn.Blocks[proof.producerBlock].Instrs){return false}
 value:=fn.Values[proof.value]
 producer:=fn.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 if value.ID!=proof.value||value.Type!=proof.typ||value.Span!=proof.span||producer.Op!=proof.producerKind||
  producer.Span!=proof.span||len(producer.Results)!=1||producer.Results[0]!=proof.value||
  producer.Op!=IRCall&&producer.Type!=proof.typ||!typedIRReadableScalarType(p,proof.typ){return false}
 if proof.constant!=nil{return producer.Op==IRConst&&producer.Constant!=nil&&producer.Constant.Kind()==proof.constant.Kind()&&constant.Compare(producer.Constant,token.EQL,proof.constant)}
 return producer.Op!=IRConst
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
   r=&typedIRReadableGlobalReceipt{program:p,function:fn,owner:owner,
    places:make(map[IRPlaceID]typedIRReadableGlobalPlaceProof),operations:make(map[typedIRReadableGlobalInstructionKey]typedIRReadableGlobalInstructionProof)}
  }
  r.places[id]=typedIRReadableGlobalPlaceProof{place.Symbol,file,place.Span,object}
  if !r.place(p,fn,id){return nil,false}
  if previous:=objects[object];previous!=0&&previous!=place.Symbol{return nil,false}
  objects[object]=place.Symbol
 }
 if r==nil{return nil,true}
 type operand struct{span,rhs IRSpan;symbol IRSymbolID;value constant.Value}
 reads:=make(map[IRSpan]IRSymbolID)
 stores:=make(map[IRSpan][]operand)
 writesOnly:=make(map[IRSpan]bool)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  if stmt,ok:=n.(*ast.AssignStmt);ok{
   for position,lhs:=range stmt.Lhs{
    ident,ok:=ast.Unparen(lhs).(*ast.Ident)
    if !ok{continue}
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
    stores[statement]=append(stores[statement],operand{span,rhsSpan,symbol,pkg.Info.Types[rhs].Value})
   }
  }
  if ident,ok:=n.(*ast.Ident);ok{
   symbol:=objects[pkg.Info.Uses[ident]]
   if symbol!=0{
    span:=p.Span(fn.File,ident)
    if reads[span]!=0{valid=false;return false}
    reads[span]=symbol
   }
  }
  return true
 })
 if !valid{return nil,false}
 for span:=range writesOnly{
  if reads[span]==0{return nil,false}
  delete(reads,span)
 }
 defs:=make(map[IRValueID]typedIRReadableGlobalDefinition)
 duplicate:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{for index,op:=range block.Instrs{for _,id:=range op.Results{
  if _,exists:=defs[id];exists{duplicate[id]=true}
  defs[id]=typedIRReadableGlobalDefinition{block.ID,index}
 }}}
 used:=make(map[IRPlaceID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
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
     if len(op.Places)!=1||op.Span!=proof.span||reads[op.Span]!=proof.symbol{return nil,false}
     delete(reads,op.Span)
    case IRStore:
     expected:=stores[op.Span]
     if len(expected)==0||expected[0].span!=proof.span||expected[0].symbol!=proof.symbol||position>=len(op.Inputs){return nil,false}
     value:=op.Inputs[position]
     definition,found:=defs[value]
     if !found||duplicate[value]||definition.block==0||int(definition.block)>=len(fn.Blocks)||definition.index<0||
      definition.index>=len(fn.Blocks[definition.block].Instrs){return nil,false}
     producer:=fn.Blocks[definition.block].Instrs[definition.index]
     rhs:=typedIRReadableGlobalInputProof{value,fn.Places[id].Type,expected[0].rhs,definition.block,definition.index,producer.Op,expected[0].value}
     if !typedIRReadableGlobalInputValid(p,fn,rhs){return nil,false}
     inputs=append(inputs,rhs)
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
