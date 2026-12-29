package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "slices"
)

// The original checked nil expression can be assigned to the actual
// explicit pointer formal without evaluating an operand. A typed
// pointer variable (possibly nil) still follows its normal load/place.
func(x *typedIRExplicitReceiverStorage) contextualNil(expr ast.Expr,want types.Type)bool{
 if expr==nil||want==nil{return false}
 id,ok:=ast.Unparen(expr).(*ast.Ident)
 if !ok||x.source.Info.Uses[id]!=types.Universe.Lookup("nil")||
    !typedIRMethodSiteIdentical(x.actual(id),types.Typ[types.UntypedNil]){return false}
 _,pointer:=types.Unalias(want).Underlying().(*types.Pointer)
 return pointer&&types.AssignableTo(types.Typ[types.UntypedNil],want)
}

// Authenticate the checked field object and concrete ordinal used by
// lowering, including actual specialized struct field identity.
func(x *typedIRExplicitReceiverStorage) literalField(literal *ast.CompositeLit,key ast.Expr,record *types.Struct)(int,bool){
 id,ok:=ast.Unparen(key).(*ast.Ident)
 if !ok{return 0,false}
 object,ok:=x.source.Info.Uses[id].(*types.Var)
 if !ok||object==nil||!object.IsField(){return 0,false}
 found:=-1
 for j:=0;j<record.NumFields();j++{
  field:=record.Field(j)
  if field!=object&&field.Origin()!=object.Origin(){continue}
  if found!=-1{return 0,false};found=j
 }
 if found!=-1{return found,true}
 original:=x.source.Info.TypeOf(literal)
 if original==nil{return 0,false}
 // The checker's original nested literal may be pointer-elided,
 // exactly as the concrete lowering type. Recover its original
 // field layout before matching the checked key after substitution.
 if pointer,ok:=types.Unalias(original).Underlying().(*types.Pointer);ok{original=pointer.Elem()}
 if parameter,ok:=types.Unalias(original).(*types.TypeParam);ok{
  if x.b==nil||x.f==nil{return 0,false}
  return typedIRConstraintCompositeFieldIndex(x.b.Graph,x.f.Instance,parameter,id,object,record)
 }
 template,ok:=types.Unalias(original).Underlying().(*types.Struct)
 if !ok||template.NumFields()!=record.NumFields(){return 0,false}
 for j:=0;j<template.NumFields();j++{
  source:=template.Field(j)
  if source!=object&&source.Origin()!=object.Origin(){continue}
  target:=record.Field(j)
  concrete,e:=x.b.Graph.ActualType(x.f.Instance,source.Type())
  if found!=-1||e!=nil||types.Id(source.Pkg(),source.Name())!=types.Id(target.Pkg(),target.Name())||
     source.Embedded()!=target.Embedded()||template.Tag(j)!=record.Tag(j)||
     !typedIRMethodSiteIdentical(concrete,target.Type()){return 0,false}
  found=j
 }
 return found,found!=-1
}

// A fresh structural composite is not a load or an addressable place.
// Rejoin the whole checked literal and each exact input in source order
// to the lowerer's actual declared field/index roster. The existing
// receiver and region ownership gates still authorize its data, not
// this origin receipt. Map literals and unknown operand forms decline.
func(x *typedIRExplicitReceiverStorage) composite(literal *ast.CompositeLit,address bool,op IRInstr,want types.Type,at typedIRStaticCallablePosition,depth int)bool{
 if depth>64{return false}
 var previous typedIRStaticCallablePosition
 operand:=func(j,index int,source ast.Expr,want types.Type)bool{
  value:=op.Inputs[j];pos:=x.index.positions[value]
  originalAfter:=x.after;defer func(){x.after=originalAfter}()
  if j>0{
   if !x.index.dominates(previous,pos){return false}
   x.after=previous
  }
  if _,ok:=x.assignedValue(source,x.p.SpanNode(source),value,want,at,depth+1,false);!ok{return false}
  previous=pos;return true
 }
 return x.structuralCompositeOperands(literal,address,op,want,operand)
}

// The checked structural layout and actual ordered physical input
// ordinals are independent of how a caller authenticates each operand
// origin. Keep the existing receiver origin callback above; a separate
// checked contextual result consumer may own one exact invocation and
// its conversion as data, without granting it receiver or call use.
func(x *typedIRExplicitReceiverStorage) structuralCompositeOperands(literal *ast.CompositeLit,address bool,op IRInstr,want types.Type,prove func(int,int,ast.Expr,types.Type)bool)bool{
 if literal==nil||want==nil||prove==nil||op.Op!=IRComposite||op.Symbol!=0||len(op.Places)!=0||
    len(op.Inputs)!=len(literal.Elts)||len(op.CompositeKeys)!=len(literal.Elts){return false}
 plain:=op;plain.CompositeKeys=nil;plain.Index=0
 if !typedIRRetainedPlainLocalEffect(plain){return false}
 actual:=x.actual(literal);if actual==nil{return false}
 if address{
  pointer,ok:=types.Unalias(want).Underlying().(*types.Pointer)
  if !ok||!typedIRMethodSiteIdentical(pointer.Elem(),actual){return false}
 }else if !typedIRMethodSiteIdentical(want,actual){return false}
 if !typedIRRegionImmediateMethodData(want){return false}
 operand:=func(j,index int,source ast.Expr,want types.Type)bool{
  if index<0||len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=index{return false}
  return prove(j,index,source,want)
 }
 seen:=map[int]bool{}
 switch record:=types.Unalias(actual).Underlying().(type){
 case *types.Struct:
  if op.Index!=0{return false}
  for j,el:=range literal.Elts{
   index:=j;value:=el
   if kv,ok:=el.(*ast.KeyValueExpr);ok{
    var proved bool;index,proved=x.literalField(literal,kv.Key,record)
    if !proved{return false};value=kv.Value
   }
   if index<0||index>=record.NumFields()||seen[index]||
      !operand(j,index,value,record.Field(index).Type()){return false}
   seen[index]=true
  }
  return true
 case *types.Array:return x.sequenceComposite(literal,op,record.Elem(),record.Len(),operand)
 case *types.Slice:return x.sequenceComposite(literal,op,record.Elem(),-1,operand)
 }
 return false
}

func(x *typedIRExplicitReceiverStorage) sequenceComposite(literal *ast.CompositeLit,op IRInstr,elem types.Type,limit int64,operand func(int,int,ast.Expr,types.Type)bool)bool{
 next,extent:=int64(0),int64(0);seen:=map[int]bool{}
 for j,el:=range literal.Elts{
  index:=next;value:=el
  if kv,ok:=el.(*ast.KeyValueExpr);ok{
   c:=x.source.Info.Types[ast.Unparen(kv.Key)].Value
   if c==nil{return false}
   var exact bool;index,exact=constant.Int64Val(c)
   if !exact{return false};value=kv.Value
  }
  if index<0||index==int64(^uint64(0)>>1)||int64(int(index))!=index||seen[int(index)]||
     limit>=0&&index>=limit||!operand(j,int(index),value,elem){return false}
  seen[int(index)]=true;next=index+1
  if next>extent{extent=next}
 }
 return extent>=0&&int64(op.Index)==extent&&(limit<0||extent<=limit)
}

// Reuse the already complete program ownership and per-frame physical
// slot-use/callable CFG censuses. Derive only the exact predecessor rows
// needed to authenticate the source short-circuit diamond; cache within
// this same immutable checked index, never across plans or frames.
type typedIRExplicitOriginFlow struct{
 frame *typedIRRetainedMethodFrame
 pred map[IRBlockID][]IRBlockID
}
// The actual selected expression corridor is authenticated by the
// existing ordered original argument proof, not by proximity to the
// invocation or an opcode allowlist. Each successful source origin
// records physical producer rows; each fully proved short-circuit
// diamond additionally records its exact structural rows and edges.
type typedIRExplicitOriginCorridor struct{
 rows map[typedIRStaticCallablePosition]bool
 edges map[IRBlockID]IRTerminator
 structural map[typedIRStaticCallablePosition]bool // optional exact proved temporary rows
}
func typedIRExplicitOriginTermSame(a,b IRTerminator)bool{
 return a.Kind==b.Kind&&a.UseResultSlots==b.UseResultSlots&&a.Span==b.Span&&
  slices.Equal(a.Inputs,b.Inputs)&&slices.Equal(a.Targets,b.Targets)
}
func(c *typedIRExplicitOriginCorridor) recordEdge(f *IRFunction,id IRBlockID)bool{
 if c==nil||c.edges==nil||f==nil||id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return false}
 actual:=f.Blocks[id].Term
 if actual.Kind!=IRBranch&&actual.Kind!=IRJump{return false}
 if old,ok:=c.edges[id];ok{return typedIRExplicitOriginTermSame(old,actual)}
 actual.Inputs=slices.Clone(actual.Inputs);actual.Targets=slices.Clone(actual.Targets)
 c.edges[id]=actual;return true
}

// Walk every actual path from immediately after the constructor to
// the invocation, using only already source-proved expression edges.
// Every intermediate physical row is accounted for; no other branch,
// straight detour, side exit, invocation bypass or reentry is admitted.
// The original source diamond proofs own the branch orientation,
// private temporary and arm identities. This pass is only custody of
// those successful rows/edges in their complete execution corridor.
func(c *typedIRExplicitOriginCorridor) complete(index *typedIRStaticCallableIndex,frame *typedIRRetainedMethodFrame,constructor,invocation typedIRStaticCallablePosition)bool{
 return c.completeFromBoundary(index,frame,constructor,invocation,false)
}

// Only an independently discovered original first physical operand
// may have the virtual boundary immediately before actual row zero.
// Existing explicit constructor-based callers keep their real bound.
func(c *typedIRExplicitOriginCorridor) completeFromBoundary(index *typedIRStaticCallableIndex,frame *typedIRRetainedMethodFrame,constructor,invocation typedIRStaticCallablePosition,firstVirtual bool)bool{
 if c==nil||index==nil||index.f==nil||frame==nil||frame.index!=index||
    constructor.block==0||invocation.block==0||!frame.dominates(constructor,invocation)||
    constructor.index<0&&(!firstVirtual||constructor.index!=-1||!c.rows[typedIRStaticCallablePosition{constructor.block,0}]){return false}
 f:=index.f
 seen:=map[IRBlockID]bool{};usedRows:=map[typedIRStaticCallablePosition]bool{};usedEdges:=map[IRBlockID]bool{}
 todo:=[]IRBlockID{constructor.block};reached:=false
 for len(todo)!=0{
  id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||!frame.once(id){return false}
  if seen[id]{continue};seen[id]=true
  block:=f.Blocks[id];from,to:=0,len(block.Instrs)
  if id==constructor.block{from=constructor.index+1;if constructor.index>=len(block.Instrs){return false}}
  if id==invocation.block{to=invocation.index;if to<0||to>=len(block.Instrs){return false}}
  if from<0||to<from||to>len(block.Instrs){return false}
  for j:=from;j<to;j++{
   at:=typedIRStaticCallablePosition{id,j}
   if !c.rows[at]||usedRows[at]{return false}
   usedRows[at]=true
  }
  if id==invocation.block{reached=true;continue}
  expected,ok:=c.edges[id]
  if !ok||!typedIRExplicitOriginTermSame(expected,block.Term){return false}
  usedEdges[id]=true
  todo=append(todo,block.Term.Targets...)
 }
 return reached&&len(usedRows)==len(c.rows)&&len(usedEdges)==len(c.edges)
}

func(index *typedIRStaticCallableIndex) explicitOriginFlow(census *typedIRRetainedMethodCensus,reusable *typedIRRetainedMethodFrame)*typedIRExplicitOriginFlow{
 if index==nil{return nil}
 if index.explicitOriginsAttempted{return index.explicitOrigins}
 index.explicitOriginsAttempted=true
 if reusable==nil{
  if census==nil{census=newTypedIRRetainedMethodCensus(index.p)}
  reusable=newTypedIRRetainedMethodFrame(index,census)
 }
 if reusable==nil||reusable.index!=index||reusable.graph()==nil{return nil}
 flow:=&typedIRExplicitOriginFlow{frame:reusable,pred:map[IRBlockID][]IRBlockID{}}
 for _,block:=range index.f.Blocks[1:]{
  for _,to:=range block.Term.Targets{
   if to==0||int(to)>=len(index.f.Blocks)||index.f.Blocks[to].ID!=to{return nil}
   flow.pred[to]=append(flow.pred[to],block.ID)
  }
 }
 index.explicitOrigins=flow;return flow
}
func(x *typedIRExplicitOriginFlow) incoming(block IRBlockID,parents ...IRBlockID)bool{
 actual:=x.pred[block]
 if len(actual)!=len(parents){return false}
 for _,id:=range parents{
  count:=0;for _,p:=range actual{if p==id{count++}}
  if count!=1{return false}
 }
 return true
}

// Only the existing explicit concrete expression receipt uses this
// cross-block extension. An acyclic checked constructor/argument/call
// corridor has actual ordered source argument origins. Cyclic or
// unproved corridors remain outside this initial cross-block scope.
func typedIRRegionExplicitCrossBlockArguments(b *typedIRInstanceBindings,f *IRFunction,index *typedIRStaticCallableIndex,source *Package,ce *ast.CallExpr,call IRInstr,sig *types.Signature,constructor,invocation typedIRStaticCallablePosition)bool{
 flow:=index.explicitOriginFlow(nil,nil)
 if flow==nil||!flow.frame.once(constructor.block)||!flow.frame.once(invocation.block)||
    !flow.frame.dominates(constructor,invocation)||len(ce.Args)!=len(call.Inputs)||len(call.Inputs)!=sig.Params().Len(){return false}
 receipt:=&typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},edges:map[IRBlockID]IRTerminator{}}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:index,source:source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},
  authenticated:receipt.rows,corridor:receipt}
 previous:=constructor
 var converted []IRValueID
 for j,arg:=range ce.Args{
  value:=call.Inputs[j]
  proof.after=previous
  original,ok:=proof.assignedValue(arg,b.Program.SpanNode(ce),value,sig.Params().At(j).Type(),invocation,0,true)
  if !ok{return false}
  at:=index.positions[original]
  if !flow.frame.once(at.block)||!flow.frame.dominates(previous,at){return false}
  if previous.block==at.block&&!typedIRExplicitSameBlockArgumentEvents(index,arg,original,previous,invocation){return false}
  if original!=value{converted=append(converted,value)}
  previous=at
 }
 // The exact final original checked root and the outer invocation
 // share the actual final lowering block. No additional CFG path or
 // unrelated effect can be silently placed after that root.
 return typedIRExplicitSameBlockArgumentTail(index,previous,invocation,converted)&&receipt.complete(index,flow.frame,constructor,invocation)
}

// The common Go lowerer evaluates the left expression, declares and
// zeroes one private temporary, branches on the actual left value, and
// writes exactly one of left/right before the sole checked join load.
// Do not infer the origin of a short-circuit argument from its type or
// a same-span load. Authenticate these actual source, slot and CFG rows.
func(x *typedIRExplicitReceiverStorage) shortCircuit(expr *ast.BinaryExpr,load IRInstr,want types.Type,at typedIRStaticCallablePosition,depth int)bool{
 if expr==nil||depth>64||expr.Op!=token.LAND&&expr.Op!=token.LOR||load.Op!=IRLoad||
    !typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||len(load.Inputs)!=0||len(load.Places)!=1||at.index!=0{return false}
 basic,ok:=types.Unalias(want).Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsBoolean==0||basic.Info()&types.IsUntyped!=0{return false}
 flow:=x.index.explicitOriginFlow(nil,nil)
 if flow==nil||!flow.frame.once(at.block){return false}
 frame:=flow.frame;plID:=load.Places[0]
 if plID==0||int(plID)>=len(x.f.Places){return false}
 slot:=x.f.Places[plID].Symbol
 if !frame.census.owns(x.f,slot)||x.p.Symbols[slot].Object!=nil||!x.span(expr,x.p.Symbols[slot].Span)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,x.p.Symbols[slot].Type),want){return false}
 decls:=frame.symbolEffects[slot]
 if len(decls)!=1{return false}
 declAt:=decls[0];decl,ok:=frame.instruction(declAt)
 if !ok||decl.Op!=IRDeclare||decl.Symbol!=slot||!typedIRRetainedPlainLocalEffect(decl)||len(decl.Inputs)+len(decl.Results)+len(decl.Places)!=0||
    !x.span(expr,decl.Span)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,decl.Type),want)||
    !frame.once(declAt.block)||!frame.dominates(declAt,at){return false}
 stores:=map[IRBlockID]typedIRStaticCallablePosition{};loads:=0
 for _,id:=range frame.roots[slot]{
  if id==0||int(id)>=len(x.f.Places)||frame.projected[id]{return false}
  pl:=x.f.Places[id]
  if pl.ID!=id||pl.Symbol!=slot||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
     !x.span(expr,pl.Span)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,pl.Type),want){return false}
  for _,pos:=range frame.placeUses[id]{
   op,ok:=frame.instruction(pos)
   if !ok||len(op.Places)!=1||op.Places[0]!=id||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||!x.span(expr,op.Span){return false}
   switch op.Op{
   case IRLoad:
    if pos!=at||id!=plID||len(op.Inputs)!=0||len(op.Results)!=1{return false}
    loads++
   case IRStore:
    if len(op.Inputs)!=1||len(op.Results)!=0||stores[pos.block].block!=0||
       !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,op.Inputs[0]),want){return false}
    stores[pos.block]=pos
   default:return false
   }
  }
 }
 if loads!=1||len(stores)!=3{return false}
 branch:=x.f.Blocks[declAt.block];term:=branch.Term
 if term.Kind!=IRBranch||term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=2||!x.span(expr,term.Span){return false}
 rhsEntry,skip:=term.Targets[0],term.Targets[1]
 if expr.Op==token.LOR{rhsEntry,skip=skip,rhsEntry}
 // A genuine expression CFG is never authorized through the ordinary
 // single-block operand route. Its independently checked arm receipt
 // below may itself contain further source short-circuit diamonds.
 if x.operandBlock!=0{return false}
 if rhsEntry==skip||rhsEntry==at.block||skip==at.block||rhsEntry==declAt.block||skip==declAt.block||
    !frame.once(rhsEntry)||!frame.once(skip)||!flow.incoming(rhsEntry,declAt.block)||!flow.incoming(skip,declAt.block)||
    !frame.dominates(declAt,typedIRStaticCallablePosition{rhsEntry,0})||!frame.dominates(declAt,typedIRStaticCallablePosition{skip,0}){return false}
 left:=term.Inputs[0]
 initAt,skipAt:=stores[declAt.block],stores[skip]
 // The third store is the actual RHS *exit*. It may be the same
 // block as RHS entry, or the independently verified join of a
 // nested operand. Do not identify it by adjacency or a block ID.
 var rhsAt typedIRStaticCallablePosition
 for block,pos:=range stores{if block!=declAt.block&&block!=skip{if rhsAt.block!=0{return false};rhsAt=pos}}
 if initAt.block==0||skipAt.block==0||rhsAt.block==0||rhsAt.block==at.block||
    !frame.once(rhsAt.block)||!flow.incoming(at.block,rhsAt.block,skip)||
    !frame.dominates(typedIRStaticCallablePosition{rhsEntry,0},rhsAt)||
    !frame.dominates(declAt,initAt)||initAt.index!=len(branch.Instrs)-1||
    skipAt.index!=0||len(x.f.Blocks[skip].Instrs)!=1||rhsAt.index!=len(x.f.Blocks[rhsAt.block].Instrs)-1{return false}
 init,_:=frame.instruction(initAt);skipStore,_:=frame.instruction(skipAt);rhsStore,_:=frame.instruction(rhsAt)
 zero,ok:=x.index.producer(init.Inputs[0]);zeroAt:=x.index.positions[init.Inputs[0]]
 if !ok||zero.Op!=IRZero||zero.Symbol!=0||!typedIRRetainedPlainLocalEffect(zero)||len(zero.Inputs)+len(zero.Places)!=0||
    len(zero.Results)!=1||zero.Results[0]!=init.Inputs[0]||!x.span(expr,zero.Span)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,zero.Type),want)||!frame.dominates(declAt,zeroAt)||!frame.dominates(zeroAt,initAt)||
    zeroAt.block!=declAt.block||initAt.block!=declAt.block||
    zeroAt.index!=declAt.index+1||initAt.index!=zeroAt.index+1||skipStore.Inputs[0]!=left{return false}
 // The exact checked temporary is declared, zeroed and initialized
 // contiguously before the branch. Dominance alone would permit an
 // unrelated instruction in this setup on both source paths.
 // Both original checked operands own their own complete source/SSA
 // corridors. The RHS starts exactly at the selected original branch
 // entry; the LHS starts at its independently discovered first real
 // producer. Every recursive operand still follows the external
 // constructor/previous-argument bound on this proof.
 leftReceipt,ok:=x.shortCircuitOperand(expr.X,left,want,declAt,0,frame,depth+1)
 if !ok{return false}
 rightReceipt,ok:=x.shortCircuitOperand(expr.Y,rhsStore.Inputs[0],want,rhsAt,rhsEntry,frame,depth+1)
 if !ok{return false}
 // The final RHS store is independently matched to the exact source
 // value just proved at its actual exit. The other arm writes the
 // same original LHS sample, never a guessed constant or stale value.
 if rhsStore.Inputs[0]==0{return false}
 for _,id:=range []IRBlockID{skip,rhsAt.block}{
  jump:=x.f.Blocks[id].Term
  if jump.Kind!=IRJump||jump.UseResultSlots||len(jump.Inputs)!=0||len(jump.Targets)!=1||jump.Targets[0]!=at.block||!x.span(expr,jump.Span){return false}
 }
 if x.corridor!=nil{
  // Only actual disjoint original operand receipts and these exact
  // structural rows/edges join the enclosing proof. The complete
  // outer corridor and source event roster still run independently.
  if x.authenticated==nil||!typedIRMergeShortCircuitOperand(x.corridor,leftReceipt)||
     !typedIRMergeShortCircuitOperand(x.corridor,rightReceipt){return false}
  for _,child:=range []*typedIRExplicitOriginCorridor{leftReceipt,rightReceipt}{
   for pos:=range child.rows{if !x.authenticated[pos]{return false}}
  }
  for _,pos:=range []typedIRStaticCallablePosition{declAt,zeroAt,initAt,skipAt,rhsAt}{
   if x.authenticated[pos]{return false}
   x.authenticated[pos]=true
   if x.corridor.structural!=nil{x.corridor.structural[pos]=true}
  }
  for _,id:=range []IRBlockID{declAt.block,skip,rhsAt.block}{
   if _,exists:=x.corridor.edges[id];exists||!x.corridor.recordEdge(x.f,id){return false}
  }
 }
 return true
}

// Prove a recursively evaluated operand in its own exact physical
// transaction. Its source identity/value/Place/effects remain the
// ordinary checked proof. The only added authority is the separately
// complete nonreentered CFG whose end is the actual source consumer,
// not an assumed direct predecessor of that consumer.
func(x *typedIRExplicitReceiverStorage) shortCircuitOperand(expr ast.Expr,id IRValueID,want types.Type,before typedIRStaticCallablePosition,entry IRBlockID,frame *typedIRRetainedMethodFrame,depth int)(*typedIRExplicitOriginCorridor,bool){
 if x==nil||frame==nil||frame.index!=x.index||depth>64{return nil,false}
 child:=newTypedIRReceiverOriginCorridor()
 oldRows,oldCorridor,oldBlock,oldAfter:=x.authenticated,x.corridor,x.operandBlock,x.after
 x.authenticated,x.corridor,x.operandBlock=child.rows,child,0
 proved:=x.value(expr,id,want,before,depth+1,true)
 x.authenticated,x.corridor,x.operandBlock,x.after=oldRows,oldCorridor,oldBlock,oldAfter
 if !proved{return nil,false}
 first,ok:=typedIRRetainedFirstCrossBlockOperand(frame,child)
 if !ok||entry!=0&&(first.block!=entry||first.index!=0)||
    x.after.block!=0&&!frame.dominates(x.after,first){return nil,false}
 // Preserve the independently callable original *partial* same-block
 // LHS source/diamond proof when no enclosing corridor is requested.
 // It never grants an ordinary invocation: that caller separately
 // demands full corridor custody, which rejects any intervening row.
 // The selected RHS and all genuinely nested CFG receipts still need
 // complete local paths even on this standalone query.
 if oldCorridor==nil&&entry==0&&len(child.edges)==0&&first.block==before.block{
  for pos:=range child.rows{if pos.block!=before.block||!frame.dominates(pos,before){return nil,false}}
  return child,true
 }
 boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
 if !child.completeFromBoundary(x.index,frame,boundary,before,boundary.index==-1)||
    len(child.edges)!=0&&!child.checkedReceiverEvents(x.index,expr){return nil,false}
 return child,true
}
func typedIRMergeShortCircuitOperand(parent,child *typedIRExplicitOriginCorridor)bool{
 if parent==nil||child==nil||parent.rows==nil||parent.edges==nil{return false}
 for pos:=range child.rows{if parent.rows[pos]{return false};parent.rows[pos]=true}
 for id,term:=range child.edges{
  if _,exists:=parent.edges[id];exists{return false}
  parent.edges[id]=term
 }
 if parent.structural!=nil{for pos:=range child.structural{
  if !child.rows[pos]||parent.structural[pos]{return false};parent.structural[pos]=true
 }}
 return true
}

// The checked receiver uses the same authenticated origin/diamond
// ledger as existing explicit operands. Structural stores are only
// those exact private temporary rows already independently proved by
// shortCircuit, never an opcode allowlist.
func newTypedIRReceiverOriginCorridor()*typedIRExplicitOriginCorridor{
 return &typedIRExplicitOriginCorridor{rows:map[typedIRStaticCallablePosition]bool{},
  edges:map[IRBlockID]IRTerminator{},structural:map[typedIRStaticCallablePosition]bool{}}
}

func(c *typedIRExplicitOriginCorridor) checkedReceiverEvents(ix *typedIRStaticCallableIndex,expr ast.Expr)bool{
 if c==nil||ix==nil||len(c.edges)==0{return false}
 expected,ok:=typedIRExplicitCheckedArgumentEvents(ix,expr,true)
 if !ok{return false}
 occurrences:=ix.explicitArgumentEventOccurrences()
 owned:=map[typedIRStaticCallablePosition]bool{}
 positions:=make([]typedIRStaticCallablePosition,0,len(expected))
 for _,event:=range expected{
  rows:=occurrences[ix.p.SpanNode(event.expr)]
  if len(rows)!=1{return false}
  at:=rows[0]
  if !c.rows[at]||c.structural[at]||owned[at]||!event.matches(ix,ix.f.Blocks[at.block].Instrs[at.index]){return false}
  owned[at]=true;positions=append(positions,at)
 }
 for at:=range c.rows{
  op:=ix.f.Blocks[at.block].Instrs[at.index]
  if typedIRExplicitArgumentEventOperation(op.Op)&&!owned[at]&&!c.structural[at]{return false}
 }
 // Source evaluation order must hold along every actual acyclic
 // expression path; an unchosen short-circuit arm need not dominate
 // later source events. The complete corridor already authenticated
 // every traversed edge and exact branch orientation.
 reaches:=func(from,to IRBlockID)bool{
  seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{from}
  for len(todo)>0{
   id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
   if id==to{return true};if seen[id]{continue};seen[id]=true
   if term,ok:=c.edges[id];ok{todo=append(todo,term.Targets...)}
  }
  return false
 }
 for j,later:=range positions{for _,earlier:=range positions[:j]{
  if earlier.block==later.block{
   if earlier.index>=later.index{return false}
  }else if reaches(later.block,earlier.block){return false}
 }}
 return true
}
