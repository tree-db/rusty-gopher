package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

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
   if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Global{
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
    if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Global&&!initializing{delete(eligible,op.Symbol)}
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
 return symbol!=0&&int(symbol)<len(p.Symbols)&&p.Symbols[symbol].Global
}

// Revalidate each actual original operation at the existing CFG use
// proof. A forged/stale span alone cannot grant a different place.
func typedIRReadableGlobalInstruction(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,r *typedIRReadableGlobalReceipt,block IRBlockID,index int,op IRInstr)bool{
 global:=false
 if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Global{return false}
 for _,id:=range op.Places{
  if !typedIRReadableGlobalPlace(p,fn,id){continue}
  if !r.place(p,fn,id){return false}
  global=true
 }
 if r==nil{return !global}
 if !r.valid(p,fn,owner){return false}
 proof,known:=r.operations[typedIRReadableGlobalInstructionKey{block,index}]
 if !global{return !known}
 return known&&(op.Op==IRLoad||op.Op==IRStore)&&proof.op==op.Op&&proof.span==op.Span&&
  proof.typ==op.Type&&proof.symbol==op.Symbol&&slices.Equal(proof.places,op.Places)&&
  slices.Equal(proof.inputs,op.Inputs)&&slices.Equal(proof.results,op.Results)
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
 type operand struct{span IRSpan;symbol IRSymbolID}
 reads:=make(map[IRSpan]IRSymbolID)
 stores:=make(map[IRSpan][]operand)
 writesOnly:=make(map[IRSpan]bool)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if !valid{return false}
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  if stmt,ok:=n.(*ast.AssignStmt);ok{
   for _,lhs:=range stmt.Lhs{
    ident,ok:=ast.Unparen(lhs).(*ast.Ident)
    if !ok{continue}
    symbol:=objects[pkg.Info.Uses[ident]]
    if symbol==0{continue}
    if stmt.Tok!=token.ASSIGN{valid=false;return false}
    span:=p.Span(fn.File,ident)
    statement:=p.Span(fn.File,stmt)
    if writesOnly[span]{valid=false;return false}
    writesOnly[span]=true
    stores[statement]=append(stores[statement],operand{span,symbol})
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
 used:=make(map[IRPlaceID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   global:=false
   for _,id:=range op.Places{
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
     if len(expected)==0||expected[0].span!=proof.span||expected[0].symbol!=proof.symbol{return nil,false}
     if len(expected)==1{delete(stores,op.Span)}else{stores[op.Span]=expected[1:]}
    default:return nil,false
    }
   }
   if global{
    key:=typedIRReadableGlobalInstructionKey{block.ID,index}
    r.operations[key]=typedIRReadableGlobalInstructionProof{op.Op,op.Span,
     append([]IRPlaceID(nil),op.Places...),append([]IRValueID(nil),op.Inputs...),append([]IRValueID(nil),op.Results...),op.Type,op.Symbol}
   }
   if !typedIRReadableGlobalInstruction(p,fn,owner,r,block.ID,index,op){return nil,false}
  }
 }
 if len(used)!=len(r.places)||len(reads)!=0||len(stores)!=0{return nil,false}
 return r,true
}
