package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "testing"
)

// Frozen source-only measurement: the helper is an independently
// checked concrete bound receiver method, not a receiverless direct
// function. Its actual visible first callback is a real separate
// no-environment literal constructor operand. Observe the old source
// and ordinary region boundary independently; no method transfer or
// capture/runtime authority is granted by this diagnostic.
func TestTypedIRReceiverLiteralFormalBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(r.rows,a)
 second:=op(r.rows,b)
 return first,second
}
func worker(out chan any){out<-uint16(21)}
func main(){
 rows:=[]int{6,9}
 r:=&Runner{rows:rows}
 out:=make(chan any,1);go worker(out)
 first,second:=r.apply(func(v []int,d int)[]int{v[0]+=d;return v},3,7)
 first[1]+=4
 println(rows[0],rows[1],first[0],second[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p);ix:=newTypedIRStaticCallableIndex(b,entry,files)
 frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual independent checked ordinary owner frame missing")}
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,s:=range f.Locals{if o,ok:=p.Symbols[s].Object.(*types.Var);ok&&o.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=s
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 var method,literal,call IRInstr
 var methodAt,literalAt,invoke typedIRStaticCallablePosition
 methods,literals,calls,workers:=0,0,0,0
 var worker *IRFunction
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMethodRef{methods++;method=i;methodAt=at}
  if i.Op==IRMakeClosure{literals++;literal=i;literalAt=at}
  if i.Op==IRCall&&i.Callee!=0{calls++;call=i;invoke=at}
  if i.Op==IRGo{
   workers++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker launch differs")}
   ch,ok:=ix.producer(i.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual independent worker channel differs")}
  }
 }}
 if methods!=1||literals!=1||calls!=1||workers!=1||len(method.Inputs)!=1||len(method.Results)!=1||
    len(literal.Inputs)+len(literal.Places)!=0||len(literal.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=2||
    call.Callee!=method.Results[0]||call.Inputs[0]!=literal.Results[0]||call.Symbol!=0||
    methodAt.block!=literalAt.block||literalAt.block!=invoke.block||!frame.once(invoke.block)||
    !frame.dominates(methodAt,literalAt)||!frame.dominates(literalAt,invoke){
  t.Fatal("actual distinct sampled receiver and visible callback constructor roles differ")
 }
 // Existing static callable proof authenticates the actual concrete
 // helper receiver formation and full original signature; the
 // callback remains a separate actual input, never its callee.
 methodEdge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||methodEdge==nil||methodEdge.target==nil||methodEdge.ref.Kind!=typedIRBoundMethod||
    methodEdge.constructorBlock!=methodAt.block||methodEdge.constructorIndex!=methodAt.index||
    methodEdge.callBlock!=invoke.block||methodEdge.callIndex!=invoke.index{
  t.Fatal("actual independently checked concrete helper method edge missing",err)
 }
 helper:=methodEdge.target
 sig:=methodEdge.ref.Signature
 if helper==worker||helper.Receiver==0||helper.Closure!=0||helper.Decl==nil||helper.Decl.Name.Name!="apply"||
    len(helper.Params)!=3||len(helper.Results)!=2||sig==nil||sig.Params().Len()!=3||sig.Results().Len()!=2{
  t.Fatal("actual method receiver and visible ABI formals differ")
 }
 receiver,ok:=ix.producer(method.Inputs[0])
 if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||!whole(entry,receiver.Places[0],local(entry,"r"))||
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt){
  t.Fatal("actual source receiver is not the independently sampled original pointer")
 }
 ce:=methodEdge.sourceCall;source:=ix.base.source
 selector,ok:=ast.Unparen(ce.Fun).(*ast.SelectorExpr)
 if !ok||source==nil||source.Info==nil{t.Fatal("actual concrete method source selector missing")}
 selection:=source.Info.Selections[selector]
 recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
 origin,yes:=source.Info.Uses[selector.Sel].(*types.Func)
 if selection==nil||selection.Kind()!=types.MethodVal||!ok||!yes||origin==nil||
    selection.Obj()!=origin||methodEdge.ref.Origin!=origin||source.Info.Defs[helper.Decl.Name]!=origin||
    source.Info.Uses[recv]!=p.Symbols[local(entry,"r")].Object{
  t.Fatal("actual checked method selection/source receiver identity differs")
 }
 sourceLiteral,ok:=ast.Unparen(ce.Args[0]).(*ast.FuncLit)
 if !ok||p.SpanNode(sourceLiteral)!=literal.Span||
    ix.positions[literal.Results[0]]!=literalAt||ix.definitions[literal.Results[0]]!=1||
    frame.nonInput[literal.Results[0]]||len(frame.inputUses[literal.Results[0]])!=1||
    frame.inputUses[literal.Results[0]][0]!=invoke||ix.base.uses[literal.Results[0]].calls!=0||
    !ix.base.uses[literal.Results[0]].forbidden{
  t.Fatal("actual visible callback is not the sole method input from the checked literal")
 }
 actual,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[sourceLiteral].Type)
 if err!=nil||actual==nil{t.Fatal("actual original callback type missing",err)}
 target,callbackSig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,literal,literalAt,sourceLiteral,actual)
 if !ok||target==nil||callbackSig==nil||target.Receiver!=0||target.Closure!=literal.Closure||
    target.Body!=sourceLiteral.Body||len(target.Captures)+len(target.CapturedCells)!=0||
    !types.Identical(sig.Params().At(0).Type(),callbackSig){
  t.Fatal("actual independent no-environment callback constructor/body and visible formal type differ")
 }
 // Exact ordered evaluated arguments after the already sampled
 // checked method receiver and callback formation, no general
 // signature-based method helper grant.
 previous:=literalAt
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(call.Inputs);k++{
  proof.after=previous;proof.operandBlock=invoke.block
  original,ok:=proof.assignedValue(ce.Args[k],call.Span,call.Inputs[k],sig.Params().At(k).Type(),invoke,0,true)
  if !ok||original!=call.Inputs[k]||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,ce.Args[k],original,previous,invoke){t.Fatal("actual original method scalar argument receipt differs",k)}
  op,ok:=ix.producer(original);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual method scalar producer differs")}
  n,ok:=constant.Int64Val(op.Constant);if !ok||n!=[]int64{3,7}[k-1]{t.Fatal("actual method scalar discriminator differs")}
  previous=ix.positions[original]
 }
 if !typedIRExplicitSameBlockArgumentTail(ix,previous,invoke,nil){t.Fatal("actual original receiver-method invocation tail differs")}
 // The concrete method has a separate real receiver symbol; its
 // first visible parameter is the checked callback formal, not a
 // guessed receiver/data offset or newly initialized local.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||helper.Decl.Type==nil||helper.Decl.Type.Params==nil||
    len(helper.Decl.Type.Params.List)==0||len(helper.Decl.Type.Params.List[0].Names)!=1{
  t.Fatal("actual concrete method formal source/physical frame missing")
 }
 def:=helper.Decl.Type.Params.List[0].Names[0]
 id:=helper.Params[0];sym:=p.Symbols[id];row:=census.rows[id]
 object,ok:=sym.Object.(*types.Var)
 if !ok||object==nil{t.Fatal("actual method first visible formal object missing")}
 actualFormal,err:=b.Graph.ActualType(helper.Instance,object.Type())
 if def.Name!="op"||hi.base.source.Info.Defs[def]!=object||
    b.locals[helper.Instance][object]!=id||helper.Receiver==id||sym.ID!=id||sym.Kind!=IRSymbolVar||
    sym.Global||sym.External||len(hf.symbolEffects[id])!=0||!row.prohibited||row.locals!=0||row.owner!=nil||
    row.physical!=helper||row.foreign||err!=nil||!types.Identical(actualFormal,callbackSig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sym.Type),callbackSig){
  t.Fatal("actual method first visible callback formal ABI/source object differs",err)
 }
 formal:=&typedIRRetainedSlotInitialization{slot:id,object:object,actual:actualFormal,formal:true}
 graph,ok:=hf.walkCallableStorage(formal,target,callbackSig,typedIRRetainedCapturefreeLiteralInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=2||
    graph.storage[0].slot!=id||!graph.storage[0].formal||graph.storage[1].slot!=local(helper,"alias")||
    graph.storage[1].from!=id||graph.storage[1].formal{
  t.Fatal("actual independent concrete method formal/copy/materialized terminal graph differs")
 }
 // Both real materialized terminal sites take the independently
 // checked method receiver field, not a guessed same-typed data alias.
 // A method receiver remains a separate ABI symbol.
 helperReceiver:=p.Symbols[helper.Receiver].Object
 if helperReceiver==nil{t.Fatal("actual checked concrete helper receiver object missing")}
 terminals:=map[IRSymbolID]typedIRStaticCallablePosition{}
 for _,at:=range graph.calls{
  i,ok:=hf.instruction(at)
  if !ok||i.Op!=IRCall||i.Callee==0||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual receiver helper terminal call differs")}
  expr,owner,_,ok:=hi.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual checked receiver helper terminal source missing")}
  ce:=expr.(*ast.CallExpr)
  sel,ok:=ast.Unparen(ce.Args[0]).(*ast.SelectorExpr)
  if !ok||sel.Sel.Name!="rows"{t.Fatal("actual terminal data expression is not the receiver field")}
  recv,ok:=ast.Unparen(sel.X).(*ast.Ident)
  field:=owner.Info.Selections[sel]
  value,yes:=hi.producer(i.Inputs[0])
  if !ok||owner.Info.Uses[recv]!=helperReceiver||field==nil||field.Kind()!=types.FieldVal||
     len(field.Index())!=1||field.Index()[0]!=0||!yes||value.Op!=IRLoad||len(value.Places)!=1{
   t.Fatal("actual terminal checked receiver field producer differs")
  }
  pl:=helper.Places[value.Places[0]]
  if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=0||pl.Parent==0||int(pl.Parent)>=len(helper.Places){
   t.Fatal("actual terminal physical pointer receiver projection differs")
  }
  parent:=helper.Places[pl.Parent];base,ok:=hi.producer(parent.Base)
  if parent.Kind!=IRPlaceDeref||!ok||base.Op!=IRLoad||len(base.Places)!=1||!whole(helper,base.Places[0],helper.Receiver){
   t.Fatal("actual terminal receiver field does not derive from original method receiver ABI")
  }
  delta,ok:=hi.producer(i.Inputs[1])
  if !ok||delta.Op!=IRLoad||len(delta.Places)!=1{t.Fatal("actual terminal scalar input differs")}
  param:=helper.Places[delta.Places[0]].Symbol
  if param!=helper.Params[1]&&param!=helper.Params[2]||!whole(helper,delta.Places[0],param)||terminals[param].block!=0{
   t.Fatal("actual independent terminal scalar formal differs")
  }
  terminals[param]=at
 }
 if len(terminals)!=2||!hi.dominates(terminals[helper.Params[1]],terminals[helper.Params[2]]){
  t.Fatal("actual receiver helper terminal order differs")
 }
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 site:=typedIRParentRegionSite{entry,methodAt.block,methodAt.index}
 if !tx.actualReference(helper,site)||len(tx.references[helper.Symbol])!=1||
    len(census.checkedUses(source,origin))!=1{
  t.Fatal("actual complete private receiver helper reference roster differs")
 }
 // Independently observe both prior source boundaries. The existing
 // method path refuses a callable-typed data argument and the direct
 // literal transfer path has no ordinary concrete receiver-helper
 // origin receipt. Avoid claiming either is the only downstream cause.
 if methods,targets,ok:=typedIRRegionImmediateMethods(b);ok||methods!=nil||targets!=nil{t.Fatal("current receiver helper source unexpectedly acquires callable argument authority")}
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("current literal source unexpectedly acquires receiver helper transfer authority")}
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("current receiver helper literal transfer unexpectedly acquires ordinary parent region")}
 if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("current receiver helper literal transfer unexpectedly acquires mixed ordinary region")}
 if e:=emitTypedIR(p,q);e==nil{t.Fatal("current receiver helper literal transfer unexpectedly emits")}
}
