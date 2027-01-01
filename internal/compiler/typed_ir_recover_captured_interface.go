package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// A finite ordinary interface carrier follows the same actual capture
// cell and callable edge as scalar capture. Its descriptor, storage,
// physical samples and assertion leaf have independent typed custody;
// the deferred observer never acquires this normal interface carrier.
type typedIRRecoverCapturedInterfaceReceipt struct{
 binding ast.Node
 dynamic types.Type
 ownerData,targetData *typedIRRecoverInterfaceFrame
 transfer *typedIRRecoverTransparentTransfer
 leaf *typedIRRecoverTransparentLeaf
 nonempty *typedIRRecoverNonemptyIdentityReceipt
}

func typedIRRecoverCapturedInterfaceCarrier(p *IRProgram,q *typedIRInterfacePlanner,proof *typedIRRecoverCapturedFormalReceipt,mark func(typedIRRecoverSite)bool)bool{
 return typedIRRecoverCapturedInterfaceCarrierMode(p,q,proof,mark,false,false)
}
func typedIRRecoverCapturedInterfaceCarrierMode(p *IRProgram,q *typedIRInterfacePlanner,proof *typedIRRecoverCapturedFormalReceipt,mark func(typedIRRecoverSite)bool,multi,mixed bool)bool{
 if mixed&&!multi{return false}
 if p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||proof==nil||proof.carrier!=nil||
    proof.owner==nil||proof.target==nil||proof.object==nil||
    !typedIRRecoveryObservationType(proof.object.Type())&&proof.nonempty==nil{return false}
 owner,target:=proof.owner,proof.target
 if proof.nonempty!=nil{
  if multi{return false}
  fresh,ok:=typedIRRecoverNonemptyIdentity(p,q)
  if !ok||fresh==nil||*fresh!=*proof.nonempty||fresh.owner!=owner||fresh.target!=target||fresh.cell!=proof.slot||
     !typedIRRecoverTransparentSame(fresh.carrier,proof.object.Type()){return false}
 }
 pkg:=p.SourcePackage(owner.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||target.Package!=owner.Package{return false}
 c:=&typedIRRecoverCapturedInterfaceReceipt{nonempty:proof.nonempty}
 proof.carrier=c
 var data *typedIRRecoverInterfaceFrame
 var ok bool
 if multi{data,ok=typedIRRecoverMultiCapturedCellDataMode(p,q,proof,mixed)}else{data,ok=typedIRRecoverInterfaceDataFrameWithCarrier(p,q,owner,nil,proof)}
 if !ok||data==nil||data.owner!=owner||len(data.traps)!=0||c.binding==nil||!typedIRRecoverCapturedScalar(p,q,owner,c.dynamic,true)||!data.locals[proof.slot]{return false}
 c.ownerData=data
 for at,op:=range data.operations{
  if at.owner!=owner||!typedIRRecoverExactInstruction(p,at,op)||!mark(at){return false}
  for _,id:=range op.Places{
   if id==0||int(id)>=len(owner.Places){return false}
   pl:=owner.Places[id]
   if pl.Kind!=IRPlaceSymbol||pl.Symbol!=proof.slot{return false}
   proof.places[at]=pl
  }
 }
 // Exact direct ordinary assertion leaf, using the shared checked source
 // call and instantiated ABI proof rather than a separate renderer.
 var transferSite typedIRRecoverSite
 var transferCall *ast.CallExpr
 var ident *ast.Ident
 var leaf *typedIRRecoverTransparentLeaf
 var transferOp IRInstr
 count:=0
 for j,i:=range target.Blocks[1].Instrs{
  if i.Op!=IRCall{continue}
  var source *ast.CallExpr;var id *ast.Ident;var candidate *typedIRRecoverTransparentLeaf;var yes bool
  if mixed{
   if p.Function(i.Symbol)==nil{continue}
   candidate,source,id,yes=typedIRRecoverMixedPartitionExplicitLeaf(p,q,typedIRRecoverSite{target,1,j})
  }else{
   var callee *IRFunction
   source,id,callee,yes=typedIRRecoverTransparentSourceCallCarrierMode(p,q,target,i,!multi,c.nonempty)
   if !yes{continue}
   // The captured-only multi-cell branch must independently rejoin
   // explicit checked specialization too, just like the mixed branch.
   // Preserve the existing named empty-any requirement on the old single-cell path.
   nominalBox:=c.nonempty==nil&&!typedIRRecoverTransparentScalar(c.dynamic)
   if nominalBox||multi{
    inst:=q.familyBindings.Graph.Instance(callee.Instance)
    if !typedIRRecoverCapturedNamedTransfer(p,pkg,source,id,inst,callee,i){return false}
   }
   candidate,yes=typedIRRecoverTransparentLeafProofNominalMode(p,q,callee,!multi,c.nonempty,nominalBox)
  }
  if !yes||candidate==nil{return false}
  transferSite=typedIRRecoverSite{target,1,j};transferCall=source;ident=id;leaf=candidate;transferOp=i;count++
 }
 if count!=1||len(transferOp.Inputs)!=1||transferSite.index==0||ident==nil||mixed&&len(transferOp.Results)!=0{return false}
 if (!typedIRRecoverTransparentScalar(c.dynamic)||!typedIRRecoverTransparentScalar(leaf.result))&&len(transferOp.Results)!=0{return false}
 if c.nonempty!=nil&&(transferSite!=c.nonempty.transfer||leaf.owner!=c.nonempty.leaf||leaf.resultKey!=c.nonempty.result||
   !typedIRRecoverTransparentSame(c.dynamic,typedIRRecoverFormalType(p,c.nonempty.dynamic))){return false}
 id,ok:=ast.Unparen(transferCall.Args[0]).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,id,proof.object){return false}
 if mixed{argTV,known:=pkg.Info.Types[id];if id.Name!=proof.object.Name()||!known||!argTV.IsValue()||!typedIRRecoverTransparentSame(argTV.Type,proof.object.Type()){return false}}
 for source,obj:=range pkg.Info.Uses{if obj==proof.object&&source!=id{return false}}
 v:=transferOp.Inputs[0]
 loadSite,ok:=typedIRRecoverFormalUniqueDef(target,v)
 if !ok||loadSite.block!=1||loadSite.index!=transferSite.index-1||!typedIRRecoverFormalSoleUse(target,v,transferSite){return false}
 load:=typedIRRecoverFormalAt(target,loadSite)
 if load.Op!=IRLoad||load.Symbol!=0||len(load.Inputs)!=0||len(load.Results)!=1||load.Results[0]!=v||len(load.Places)!=1||
    load.Span!=p.SpanNode(id)||!typedIRRetainedPlainLocalEffect(load)||
    !typedIRRecoverTransparentSame(typedIRRecoverFormalValue(p,target,v),proof.object.Type())||target.Values[v].Span!=load.Span||
    mixed&&(target.Values[v].Type!=load.Type||load.Type!=p.Symbols[proof.slot].Type){return false}
 pid:=load.Places[0]
 if !typedIRRecoverCapturedInterfaceWhole(p,target,pid,proof.slot,proof.object.Type())||target.Places[pid].Span!=load.Span||
    !mark(loadSite)||!mark(transferSite){return false}
 proof.places[loadSite]=target.Places[pid]
 c.targetData=&typedIRRecoverInterfaceFrame{owner:target,locals:map[IRSymbolID]bool{proof.slot:true},values:map[IRValueID]bool{v:true},
    indexed:map[IRPlaceID]IRPlace{},operations:map[typedIRRecoverSite]IRInstr{loadSite:typedIRRecoverCopiedInstruction(load)},traps:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 c.leaf=leaf
 c.transfer=&typedIRRecoverTransparentTransfer{transferSite,typedIRRecoverCopiedInstruction(transferOp),transferCall,ident,leaf.owner,c.dynamic}
 // All actual uses/places of the captured immutable slot are exhausted.
 // Both owner source and target source are independently checked; other
 // ordinary operations must not silently borrow this carrier authority.
 for _,f:=range p.Functions{
  if f==nil{return false}
  for _,pl:=range f.Places[1:]{if pl.Symbol==proof.slot{
   if f!=owner&&f!=target{return false}
   occurrences:=0
   for at,want:=range proof.places{if at.owner==f&&reflect.DeepEqual(want,pl){occurrences++}}
   if occurrences!=1{return false}
  }}
 }
 ownerCall:=typedIRRecoverSourceCall(p,owner,typedIRRecoverFormalAt(owner,proof.transfer),false)
 if ownerCall==nil||(!multi&&!typedIRRecoverCapturedInterfaceFrameEffects(p,q,proof,owner,c.binding,ownerCall,nil,mark))||
    !typedIRRecoverCapturedInterfaceFrameEffects(p,q,proof,target,nil,transferCall,c.transfer,mark){return false}
 return true
}

func typedIRRecoverCapturedInterfaceWhole(p *IRProgram,f *IRFunction,id IRPlaceID,slot IRSymbolID,want types.Type)bool{
 if id==0||int(id)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols){return false}
 pl:=f.Places[id];row:=p.Symbols[slot]
 return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&
    typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,pl.Type),want)&&row.Type==pl.Type&&row.Kind==IRSymbolVar&&!row.External&&!row.Global
}

// Complete straight-line source/physical inverse for the two ordinary
// carrier frames. The original binding and direct transfer are proved
// independently. Scalar result storage is sampled by original prints
// only; no unbounded arbitrary result/alias/control-flow grant.
func typedIRRecoverCapturedInterfaceFrameEffects(p *IRProgram,q *typedIRInterfacePlanner,proof *typedIRRecoverCapturedFormalReceipt,f *IRFunction,binding ast.Node,call *ast.CallExpr,transfer *typedIRRecoverTransparentTransfer,mark func(typedIRRecoverSite)bool)bool{
 pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Info==nil||call==nil{return false}
 // Every actual physical instruction belongs to exactly one original
 // top-level source statement, and the checked source order is
 // monotonic. Independent prints must never cross a trapping assertion
 // merely because their scalar samples do not depend on it.
 previous:=-1
 for _,i:=range f.Blocks[1].Instrs{
  matched:=-1
  for j,stmt:=range f.Body.List{
   span:=p.SpanNode(stmt)
   if span.File!=0&&i.Span.File==span.File&&i.Span.Start>=span.Start&&i.Span.End<=span.End&&i.Span.End>i.Span.Start{
    if matched!=-1{return false};matched=j
   }
  }
  if matched<0||matched<previous{return false};previous=matched
 }
 var result *types.Var
 var resultIdent *ast.Ident
 var assignment *ast.AssignStmt
 prints:=map[IRSpan]*ast.CallExpr{}
 bindCount,callCount:=0,0
 for _,stmt:=range f.Body.List{
  if binding!=nil{
   if stmt==binding{bindCount++;continue}
   if decl,ok:=stmt.(*ast.DeclStmt);ok{
    gen,ok:=decl.Decl.(*ast.GenDecl)
    if ok&&gen.Tok==token.VAR&&len(gen.Specs)==1&&gen.Specs[0]==binding{bindCount++;continue}
   }
  }
  if x,ok:=stmt.(*ast.AssignStmt);ok&&transfer!=nil&&x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1&&ast.Unparen(x.Rhs[0])==call{
   id,ok:=ast.Unparen(x.Lhs[0]).(*ast.Ident);if !ok||id.Name=="_"{return false}
   obj,ok:=pkg.Info.Defs[id].(*types.Var);if !ok||!typedIRRecoverCurrentLexicalObjectDef(pkg,id,obj)||!typedIRRecoverTransparentScalar(obj.Type()){return false}
   result=obj;resultIdent=id;assignment=x;callCount++;continue
  }
  direct,ok:=stmt.(*ast.ExprStmt);if !ok{return false}
  c,ok:=ast.Unparen(direct.X).(*ast.CallExpr);if !ok{return false}
  if c==call{callCount++;continue}
  id,ok:=ast.Unparen(c.Fun).(*ast.Ident);if !ok{return false}
  builtin:=pkg.Info.Uses[id]
  if (builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"))||!typedIRRecoverCurrentLexicalObjectUse(pkg,id,builtin){return false}
  span:=p.SpanNode(c);if span.File==0||span.End<=span.Start||prints[span]!=nil||c.Ellipsis.IsValid(){return false}
  prints[span]=c
 }
 if callCount!=1||binding!=nil&&bindCount!=1||binding==nil&&bindCount!=0{return false}
 var resultSlot IRSymbolID
 if transfer!=nil&&len(transfer.call.Results)==1{
  if result==nil||resultIdent==nil||assignment==nil||!typedIRRecoverTransparentSame(result.Type(),proof.carrier.leaf.result){return false}
  resultSlot=q.familyBindings.locals[f.Instance][result]
  if resultSlot==0||int(resultSlot)>=len(p.Symbols)||p.Symbols[resultSlot].Object!=result{return false}
  value:=transfer.call.Results[0]
  if !typedIRRecoverTransparentSame(typedIRRecoverFormalValue(p,f,value),result.Type()){return false}
  at:=transfer.site;ops:=f.Blocks[1].Instrs
  if at.index+2>=len(ops){return false}
  declare,store:=ops[at.index+1],ops[at.index+2];span:=p.SpanNode(assignment)
  declSite,storeSite:=typedIRRecoverSite{f,1,at.index+1},typedIRRecoverSite{f,1,at.index+2}
  if declare.Op!=IRDeclare||declare.Symbol!=resultSlot||declare.Span!=span||len(declare.Inputs)+len(declare.Results)+len(declare.Places)!=0||
     !typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,declare.Type),result.Type())||
     store.Op!=IRStore||store.Symbol!=0||store.Span!=span||len(store.Inputs)!=1||store.Inputs[0]!=value||len(store.Results)!=0||len(store.Places)!=1||
     !typedIRRecoverCapturedInterfaceWhole(p,f,store.Places[0],resultSlot,result.Type())||
     !typedIRRecoverFormalSoleUse(f,value,storeSite)||!mark(declSite)||!mark(storeSite){return false}
  proof.places[storeSite]=f.Places[store.Places[0]]
 }else if result!=nil||assignment!=nil{return false}
 // Bind every original print and actual ordered scalar sample. The
 // result variable's lexical/physical use census is complete.
 seenPrint:=map[IRSpan]bool{}
 seenResult:=map[*ast.Ident]bool{}
 for j,i:=range f.Blocks[1].Instrs{
  if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
  builtin:=p.Symbols[i.Symbol].Object
  if builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"){continue}
  c:=prints[i.Span];at:=typedIRRecoverSite{f,1,j}
  if c==nil||seenPrint[i.Span]||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin||typedIRRecoverSourceCall(p,f,i,false)!=c||
     !typedIRRecoverBuiltinSource(p,f,i,builtin)||len(i.Results)+len(i.Places)!=0{return false}
  expected:=make([]types.Type,len(i.Inputs))
  if len(c.Args)!=len(i.Inputs){return false}
  for n,arg:=range c.Args{
   v:=i.Inputs[n];expected[n]=typedIRRecoverFormalValue(p,f,v)
   def,ok:=typedIRRecoverFormalUniqueDef(f,v)
   if !ok||def.block!=1||def.index!=j-len(i.Inputs)+n||!typedIRRecoverFormalSoleUse(f,v,at)||!mark(def){return false}
   op:=typedIRRecoverFormalAt(f,def)
   tv,known:=pkg.Info.Types[arg]
   if !known||!typedIRRecoverCapturedCurrentType(tv.Type){return false}
   if tv.Value!=nil{
    if !typedIRRecoverCurrentScalarConstant(p,pkg,arg)||op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(op.Constant,token.EQL,tv.Value){return false}
   }else{
    aid,ok:=ast.Unparen(arg).(*ast.Ident)
    if !ok||result==nil||!typedIRRecoverCurrentLexicalObjectUse(pkg,aid,result)||seenResult[aid]||op.Op!=IRLoad||len(op.Places)!=1||
       !typedIRRecoverCapturedInterfaceWhole(p,f,op.Places[0],resultSlot,result.Type()){return false}
    seenResult[aid]=true;proof.places[def]=f.Places[op.Places[0]]
   }
  }
  if !typedIRRecoverSampledScalarValues(p,f,at,i.Inputs,c.Args,expected)||!mark(at){return false}
  seenPrint[i.Span]=true
 }
 if len(seenPrint)!=len(prints){return false}
 if result!=nil{for id,obj:=range pkg.Info.Uses{if obj==result&&!seenResult[id]{return false}}}
 // No unowned physical instruction or local projected Place remains.
 for j:=range f.Blocks[1].Instrs{if _,yes:=proof.effects[typedIRRecoverSite{f,1,j}];!yes{return false}}
 for _,pl:=range f.Places[1:]{
  found:=0;for site,want:=range proof.places{if site.owner==f&&reflect.DeepEqual(want,pl){found++}}
  if found!=1{return false}
 }
 return true
}

// The ordinary carrier graph reuses the registered transparent
// assertion leaf and renderer. Every actual use and physical incoming
// target is consumed exactly once, not a name or package allowance.
func typedIRRecoverCapturedInterfaceTransparent(p *IRProgram,q *typedIRInterfacePlanner,formal *typedIRRecoverFormalPlan)*typedIRRecoverTransparentPlan{
 if formal!=nil&&formal.program==p&&len(formal.captured)>1{return typedIRRecoverMultiCapturedTransparent(p,q,formal)}
 if formal==nil||formal.program!=p||len(formal.captured)!=1{return nil}
 var c *typedIRRecoverCapturedInterfaceReceipt
 for _,proof:=range formal.captured{if proof==nil{return nil};c=proof.carrier}
 if c==nil||c.ownerData==nil||c.targetData==nil||c.leaf==nil||c.transfer==nil||c.transfer.target!=c.leaf.owner{return nil}
 count:=0
 for _,f:=range p.Functions{
  if f==nil{return nil}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if p.Function(i.Symbol)!=c.leaf.owner{continue}
   at:=typedIRRecoverSite{f,block.ID,j}
   if at!=c.transfer.site||!reflect.DeepEqual(i,c.transfer.call){return nil};count++
  }}
 }
 if count!=1{return nil}
 source:=p.SourcePackage(c.targetData.owner.Package)
 if source==nil||source.Info==nil{return nil}
 count=0
 for id,obj:=range source.Info.Uses{
  if obj!=c.leaf.origin{continue}
  if id!=c.transfer.ident{return nil};count++
 }
 if count!=1{return nil}
 return &typedIRRecoverTransparentPlan{
  program:p,planner:q,callers:map[*IRFunction]*typedIRRecoverInterfaceFrame{c.ownerData.owner:c.ownerData,c.targetData.owner:c.targetData},
  leaves:map[*IRFunction]*typedIRRecoverTransparentLeaf{c.leaf.owner:c.leaf},
  transfers:map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer{c.transfer.site:c.transfer},carrier:c,
 }
}
