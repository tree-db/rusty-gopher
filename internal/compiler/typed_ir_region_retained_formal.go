package compiler

import (
 "go/ast"
 "go/types"
)

// The new edge transfers an already sampled local callable value into
// one actual private direct helper's immutable formal. It is not a
// call to the sampled target. Keep the real helper frame, exact direct
// transfer position and separate source-proved formal/local graph;
// only actual terminal calls supply the original target effect edges.
type typedIRRetainedFormalTransfer struct{
 caller,helper *IRFunction
 load,call typedIRStaticCallablePosition
 formal IRSymbolID
 graph *typedIRRetainedCallableStorageGraph
}
type typedIRRetainedFormalTransferIndex struct{
 bindings *typedIRInstanceBindings
 frame func(*IRFunction)*typedIRRetainedMethodFrame
 references map[IRSymbolID][]typedIRParentRegionSite
 attempted,valid bool
}

// The complete physical reference census is independent of the
// graph's traversal order and cached once in its immutable region
// transaction. A selected private helper has exactly one real direct
// site, never another reference or worker launch.
func(x *typedIRRetainedFormalTransferIndex) soleReference(target *IRFunction,site typedIRParentRegionSite)bool{
 if x==nil||x.bindings==nil||x.bindings.Program==nil||target==nil{return false}
 p:=x.bindings.Program
 if !x.attempted{
  x.attempted=true
  rows:=map[IRSymbolID][]typedIRParentRegionSite{}
  for _,f:=range p.Functions{
   if f==nil||p.Function(f.Symbol)!=f{return false}
   for k,block:=range f.Blocks[1:]{
    if block.ID!=IRBlockID(k+1){return false}
    for j,i:=range block.Instrs{
     if i.Symbol==0{continue}
     if int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].ID!=i.Symbol{return false}
     if p.Symbols[i.Symbol].Kind==IRSymbolFunc{
      rows[i.Symbol]=append(rows[i.Symbol],typedIRParentRegionSite{f,block.ID,j})
     }
    }
   }
  }
  x.references=rows;x.valid=true
 }
 if !x.valid||p.Function(target.Symbol)!=target{return false}
 refs:=x.references[target.Symbol]
 return len(refs)==1&&refs[0]==site
}

// For an unchanged direct source callable with a real ABI parameter,
// this is an independently owned formal, not a newly declared local.
// Actual parameter identity, original lexical source and whole
// frame census must agree before the storage graph may read it.
func(x *typedIRRetainedFormalTransferIndex) formalRoot(frame *typedIRRetainedMethodFrame,sig *types.Signature)(*typedIRRetainedSlotInitialization,bool){
 if x==nil||frame==nil||frame.index==nil||frame.census==nil||sig==nil{return nil,false}
 ix:=frame.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b!=x.bindings||f==nil||len(f.Params)==0||f.Receiver!=0||f.InitOwner||f.Closure!=0||f.Decl==nil||
    f.Decl.Type==nil||f.Decl.Type.Params==nil||len(f.Decl.Type.Params.List)==0||len(f.Decl.Type.Params.List[0].Names)==0||
    len(f.Captures)+len(f.CapturedCells)!=0{return nil,false}
 id:=f.Params[0]
 if id==0||int(id)>=len(p.Symbols)||len(frame.symbolEffects[id])!=0{return nil,false}
 sy:=p.Symbols[id];row:=frame.census.rows[id]
 object,ok:=sy.Object.(*types.Var)
 source:=ix.base.source;def:=f.Decl.Type.Params.List[0].Names[0]
 if !ok||object==nil||source==nil||source.Info==nil||source.Info.Defs[def]!=object||b.locals[f.Instance][object]!=id||
    sy.ID!=id||sy.Kind!=IRSymbolVar||sy.Global||sy.External||!row.prohibited||row.locals!=0||row.owner!=nil||row.physical!=f||row.foreign{
  return nil,false
 }
 actual,err:=b.Graph.ActualType(f.Instance,object.Type())
 if err!=nil||!types.Identical(actual,sig)||!typedIRMethodSiteIdentical(actual,typedIRMethodSiteType(p,sy.Type)){return nil,false}
 return &typedIRRetainedSlotInitialization{slot:id,object:object,actual:actual,formal:true},true
}

// Initially a non-reentered direct helper site transfers the immutable
// callable as its first actual operand/formal. The already proved
// local load is the real evaluation
// lower bound for all remaining ordinary data arguments in the same
// block. Earlier argument positions and cross-block transfer require
// their own complete call corridor proof, not a guessed start span.
func(x *typedIRRetainedFormalTransferIndex) prove(caller *typedIRRetainedMethodFrame,object types.Object,target *IRFunction,sig *types.Signature,load IRInstr,position typedIRStaticCallablePosition)(*typedIRRetainedFormalTransfer,*ast.Ident,bool){
 fail:=func()(*typedIRRetainedFormalTransfer,*ast.Ident,bool){return nil,nil,false}
 if x==nil||x.frame==nil||caller==nil||caller.index==nil||caller.census==nil||object==nil||target==nil||sig==nil||
    sig.Results().Len()==0||load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1{return fail()}
 ix:=caller.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b!=x.bindings||f==nil||p.Function(target.Symbol)!=target||target.Receiver==0||target.Closure!=0||f.Closure!=0||f.InitOwner||
    f.Decl==nil||f.Decl.Name==nil||f.Receiver==0&&f.Decl.Name.Name=="init"||f.Package==0||int(f.Package)>=len(p.Packages){return fail()}
 for _,startup:=range p.Packages[f.Package].InitFuncs{if p.Function(startup)==f{return fail()}}
 v:=load.Results[0];uses:=caller.inputUses[v]
 if len(uses)!=1||caller.nonInput[v]||ix.base.uses[v].calls!=0||!ix.base.uses[v].forbidden||
    ix.definitions[v]!=1||ix.positions[v]!=position||!ix.instructionAt(position,load){return fail()}
 invocation:=uses[0];call,ok:=caller.instruction(invocation)
 if !ok||invocation.block!=position.block||!caller.once(invocation.block)||!ix.dominates(position,invocation)||call.Op!=IRCall||call.Callee!=0||call.Ellipsis||
    len(call.Inputs)==0||call.Inputs[0]!=v||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig){return fail()}
 helper,ok:=typedIRRegionDirectTarget(b,f,call)
 if !ok||helper==nil||helper==f||helper==target||helper.Receiver!=0||helper.Closure!=0||helper.InitOwner||helper.Package!=f.Package||
    helper.Decl==nil||helper.Decl.Name==nil||helper.Decl.Name.Name=="init"||len(helper.Captures)+len(helper.CapturedCells)!=0{return fail()}
 helperSig:=directFamilySignature(p,helper.Signature)
 if helperSig==nil||helperSig.Recv()!=nil||helperSig.Variadic()||helperSig.Params().Len()==0||helperSig.Results().Len()==0||
    len(helper.Params)!=helperSig.Params().Len()||len(helper.Results)!=helperSig.Results().Len()||
    len(call.Inputs)!=helperSig.Params().Len()||len(call.Results)!=helperSig.Results().Len()||
    !types.Identical(helperSig.Params().At(0).Type(),sig){return fail()}
 for k:=1;k<helperSig.Params().Len();k++{if !typedIRRegionImmediateMethodData(helperSig.Params().At(k).Type()){return fail()}}
 for k:=0;k<helperSig.Results().Len();k++{if !typedIRRegionImmediateMethodData(helperSig.Results().At(k).Type()){return fail()}}
 for _,res:=range call.Results{if ix.definitions[res]!=1||ix.positions[res]!=invocation{return fail()}}
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source||source==nil||source.Info==nil{return fail()}
 actualCall:=expr.(*ast.CallExpr)
 if actualCall.Ellipsis.IsValid()||len(actualCall.Args)!=len(call.Inputs){return fail()}
 fun:=ast.Unparen(actualCall.Fun)
 switch e:=fun.(type){case *ast.IndexExpr:fun=ast.Unparen(e.X);case *ast.IndexListExpr:fun=ast.Unparen(e.X)}
 helperID,ok:=fun.(*ast.Ident)
 if !ok{return fail()}
 origin,ok:=source.Info.Uses[helperID].(*types.Func)
 if !ok||origin==nil||origin.Exported()||origin.Pkg()!=source.Type||origin.Parent()!=source.Type.Scope()||
    source.Info.Defs[helper.Decl.Name]!=origin{return fail()}
 lexical:=caller.census.checkedUses(source,origin)
 site:=typedIRParentRegionSite{f,invocation.block,invocation.index}
 if len(lexical)!=1||lexical[0]!=helperID||!x.soleReference(helper,site){return fail()}
 ident,ok:=ast.Unparen(actualCall.Args[0]).(*ast.Ident)
 if !ok||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=load.Span{return fail()}
 // All later data expressions and their physical evaluation rows
 // belong to this exact direct call, not merely the same signature.
 previous:=position
 var converted []IRValueID
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(actualCall.Args);k++{
  proof.after=previous;proof.operandBlock=position.block
  original,ok:=proof.assignedValue(actualCall.Args[k],p.SpanNode(actualCall),call.Inputs[k],helperSig.Params().At(k).Type(),invocation,0,true)
  if !ok||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,actualCall.Args[k],original,previous,invocation){return fail()}
  if original!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
  previous=ix.positions[original]
 }
 // Only the independently checked direct helper above can reach
 // this common physical tail. The indirect receipt remains distinct.
 if !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invocation,converted,call){return fail()}
 frame:=x.frame(helper)
 if frame==nil||frame.census!=caller.census{return fail()}
 formal,ok:=x.formalRoot(frame,sig)
 if !ok||formal==nil{return fail()}
 graph,ok:=frame.walkCallableStorage(formal,target,sig,typedIRRetainedMaterializedInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)==0||len(graph.calls)==0{return fail()}
 return &typedIRRetainedFormalTransfer{caller:f,helper:helper,load:position,call:invocation,formal:formal.slot,graph:graph},ident,true
}
