package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// Actual source-only positive for one instantiated concrete private
// MethodVal helper. Declaration-origin normalization cannot replace
// the actual specialized Graph receiver/signature/reference and
// separately checked literal/formal/terminal storage receipts.
func TestTypedIRInstantiatedReceiverLiteralFormalOriginSource(t *testing.T){
 const sourceText=`package main
type Runner[T any] struct{value T}
func(r *Runner[T]) apply(op func(T)T)T{return op(r.value)}
func(r *Runner[T]) other(op func(T)T)T{return op(r.value)}
func worker(out chan any){out<-uint16(21)}
func main(){
 r:=&Runner[int]{value:7}
 out:=make(chan any,1);go worker(out)
 n:=r.apply(func(v int)int{return v+2})
 println(n,(<-out).(uint16))
}
`
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,sourceText)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 census:=newTypedIRRetainedMethodCensus(p);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual original checked concrete receiver owner missing")}
 var form,ctor,call IRInstr
 var at,litAt,invoke typedIRStaticCallablePosition
 forms,ctors,calls,workers:=0,0,0,0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRMethodRef{forms++;form=op;at=pos}
  if op.Op==IRMakeClosure{ctors++;ctor=op;litAt=pos}
  if op.Op==IRCall&&op.Callee!=0{calls++;call=op;invoke=pos}
  if op.Op==IRGo{workers++}
 }}
 if forms!=1||ctors!=1||calls!=1||workers!=1||len(form.Inputs)!=1||len(form.Results)!=1||
    len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||call.Callee!=form.Results[0]||
    len(call.Inputs)!=1||call.Inputs[0]!=ctor.Results[0]||at.block!=litAt.block||at.index+1!=litAt.index||
    !ix.dominates(litAt,invoke)||!frame.once(invoke.block){
  t.Fatal("actual distinct instantiated method receiver, literal and invocation rows differ")
 }
 edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||edge==nil||edge.target==nil||edge.ref.Kind!=typedIRBoundMethod||edge.ref.DynamicInterface||
    edge.constructorBlock!=at.block||edge.constructorIndex!=at.index||edge.callBlock!=invoke.block||edge.callIndex!=invoke.index{
  t.Fatal("actual independently checked concrete instantiated helper edge not proved",err)
 }
 source:=ix.base.source;helper:=edge.target
 selector,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.SelectorExpr)
 if !ok||source==nil||source.Info==nil||helper.Receiver==0||helper.Decl==nil{
  t.Fatal("actual concrete method selector/target missing")
 }
 selection:=source.Info.Selections[selector]
 if selection==nil||selection.Kind()!=types.MethodVal||selection!=edge.ref.Selection||
    !typedIRBoundSampledReceiverSourceStorage(ix,edge.ref,form,at){
  t.Fatal("actual independently authenticated concrete receiver source storage missing")
 }
 selected,ok:=selection.Obj().(*types.Func)
 raw,yes:=source.Info.Uses[selector.Sel].(*types.Func)
 origin:=edge.ref.Origin
 instance:=b.Graph.Instance(helper.Instance)
 if !ok||!yes||selected==nil||raw==nil||origin==nil||origin.Origin()!=origin||
    selected.Origin()!=origin||raw.Origin()!=origin||source.Info.Defs[helper.Decl.Name]!=origin||
    helper.Instance!=form.Instance||instance==nil||instance.Origin!=origin||instance.Decl!=helper.Decl||
    instance.Signature==nil||instance.Signature.Recv()==nil||p.Symbols[helper.Symbol].Object!=origin||
    !types.Identical(instance.Signature.Recv().Type(),edge.ref.DeclaredReceiver){
  t.Fatal("actual checked instantiated method selection/use/declaration/concrete body identity differs")
 }
 concrete,ok:=types.Unalias(edge.ref.DeclaredReceiver).(*types.Pointer)
 if !ok{t.Fatal("actual selected concrete generic pointer receiver missing")}
 named,ok:=types.Unalias(concrete.Elem()).(*types.Named)
 if !ok||named.TypeArgs()==nil||named.TypeArgs().Len()!=1||!types.Identical(named.TypeArgs().At(0),types.Typ[types.Int]){
  t.Fatal("actual instantiated receiver concrete int type argument missing")
 }
 oldUses:=census.checkedUses(source,origin)
 normalized:=map[*ast.Ident]bool{}
 for id,obj:=range source.Info.Uses{
  if method,ok:=obj.(*types.Func);ok&&method.Origin()==origin{
   normalized[id]=true
  }
 }
 if len(normalized)!=1||!normalized[selector.Sel]{t.Fatal("actual complete original method declaration use census differs")}
 // The exact real old raw object gates are deliberately tested,
 // not merely an expected-refusal result from a wrapper. At least
 // one must fail while the concrete source origin and complete
 // normalized roster independently agree.
 oldRaw:=selected==origin&&raw==origin&&len(oldUses)==1&&oldUses[0]==selector.Sel
 if oldRaw{t.Fatal("actual instantiated source did not distinguish the old raw identity/census gates")}
 normalizedUses:=census.checkedMethodOriginUses(source,origin)
 if len(normalizedUses)!=1||normalizedUses[0]!=selector.Sel||
    !typedIRRetainedFormalSourceUseMatches(source,selector.Sel,origin,true){
  t.Fatal("actual independent normalized method-only source census differs")
 }
 if raw!=origin&&typedIRRetainedFormalSourceUseMatches(source,selector.Sel,origin,false){t.Fatal("receiverless source use borrowed method origin normalization")}

 tx:=&typedIRRetainedFormalTransferIndex{bindings:b,literal:true}
 site:=typedIRParentRegionSite{entry,at.block,at.index}
 if !tx.actualReference(helper,site)||len(tx.references[helper.Symbol])!=1{
  t.Fatal("actual exact concrete specialized helper physical reference census differs")
 }

 literal,ok:=ast.Unparen(edge.sourceCall.Args[0]).(*ast.FuncLit)
 if !ok{t.Fatal("actual original first visible literal source missing")}
 literalType,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[literal].Type)
 if err!=nil{t.Fatal(err)}
 target,sig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,ctor,litAt,literal,literalType)
 if !ok||target==nil||sig==nil||len(target.Captures)+len(target.CapturedCells)!=0||
    len(frame.inputUses[ctor.Results[0]])!=1||frame.inputUses[ctor.Results[0]][0]!=invoke||frame.nonInput[ctor.Results[0]]{
  t.Fatal("actual independently checked no-environment literal and sole input origin missing")
 }
 hf:=newTypedIRRetainedMethodFrame(newTypedIRStaticCallableIndex(b,helper,files),census)
 if hf==nil{t.Fatal("actual specialized checked helper frame missing")}
 formal,ok:=tx.formalRootWithReceiver(hf,sig,0,true)
 if !ok||formal==nil||formal.slot!=helper.Params[0]||formal.slot==helper.Receiver||!formal.formal{
  t.Fatal("actual specialized concrete helper visible callback ABI/source object missing")
 }
 graph,ok:=hf.walkCallableStorage(formal,target,sig,typedIRRetainedCapturefreeLiteralInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=1||len(graph.calls)!=1{
  t.Fatal("actual specialized helper immutable formal and materialized terminal graph missing")
 }
 pos:=graph.calls[0];terminal,ok:=hf.instruction(pos)
 if !ok||terminal.Op!=IRCall||terminal.Callee==0||len(terminal.Inputs)!=1||len(terminal.Results)!=1{
  t.Fatal("actual specialized materialized callback invocation missing")
 }
 hi:=hf.index
 expr,terminalOwner,_,ok:=hi.base.sourceLookup(terminal.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||terminalOwner!=hi.base.source{t.Fatal("actual specialized callback source missing")}
 terminalCall:=expr.(*ast.CallExpr)
 fieldSource,ok:=ast.Unparen(terminalCall.Args[0]).(*ast.SelectorExpr)
 if !ok||fieldSource.Sel.Name!="value"{t.Fatal("actual specialized receiver field source missing")}
 fieldRecv,ok:=ast.Unparen(fieldSource.X).(*ast.Ident)
 fieldSelection:=terminalOwner.Info.Selections[fieldSource]
 if !ok||fieldSelection==nil||fieldSelection.Kind()!=types.FieldVal||len(fieldSelection.Index())!=1||
    fieldSelection.Index()[0]!=0||terminalOwner.Info.Uses[fieldRecv]!=p.Symbols[helper.Receiver].Object{
  t.Fatal("actual specialized receiver field object differs")
 }
 value,ok:=hi.producer(terminal.Inputs[0])
 if !ok||value.Op!=IRLoad||len(value.Places)!=1{t.Fatal("actual receiver field sample missing")}
 place:=helper.Places[value.Places[0]]
 if place.Kind!=IRPlaceField||place.Parent==0||len(place.Field)!=1||place.Field[0]!=0{
  t.Fatal("actual specialized receiver field Place differs")
 }
 parent:=helper.Places[place.Parent];sample,ok:=hi.producer(parent.Base)
 if parent.Kind!=IRPlaceDeref||!ok||sample.Op!=IRLoad||len(sample.Places)!=1||
    helper.Places[sample.Places[0]].Symbol!=helper.Receiver||
    !types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Inputs[0]),types.Typ[types.Int]){
  t.Fatal("actual terminal datum did not derive from independently checked concrete receiver ABI")
 }
 inspect:=func(){
  t.Helper()
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||got==nil{t.Fatal("actual direct instantiated receiver-helper literal source receipt missing")}
  receipt:=got.directLiteralFormals[target]
  if receipt==nil||receipt.owner!=entry||receipt.target!=target||receipt.formation!=litAt||receipt.transfer==nil||
     !receipt.transfer.directLiteral||!receipt.transfer.helperMethod||receipt.transfer.helper!=helper||
     receipt.transfer.call!=invoke||receipt.transfer.reference!=at||receipt.transfer.formal!=helper.Params[0]||
     receipt.transfer.group==nil||receipt.transfer.group.origin!=origin||receipt.transfer.group.helper!=helper||
     len(receipt.transfer.group.incoming)!=1||len(receipt.transfer.group.lexical)!=1||
     !receipt.transfer.group.lexical[selector.Sel]||len(receipt.sites)!=2||
     got.invocations[typedIRParentRegionSite{helper,pos.block,pos.index}]!=target{
   t.Fatal("actual normalized source receipt changed concrete helper/literal/terminal ownership")
  }
  region:=prepareTypedIRParentRegion(p,q,true)
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if region==nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independent ordinary/shared region missing")}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
 // The alternate declaration is independently resolved on the same
 // concrete receiver and same visible callback/result signature,
 // but is not the original checked method selected at this site.
 alternate,indices,_:=types.LookupFieldOrMethod(edge.ref.DeclaredReceiver,true,source.Type,"other")
 other,ok:=alternate.(*types.Func)
 if !ok||other==nil{t.Fatal("actual other method object missing")}
 otherSig,yes:=other.Type().(*types.Signature)
 if !yes||other.Origin()==origin||len(indices)!=1||
    !types.Identical(typedIRSignatureWithoutReceiver(otherSig),edge.ref.Signature){
  t.Fatal("actual independent same-signature concrete other method declaration missing")
 }
 source.Info.Uses[selector.Sel]=other
 restore:=func(){source.Info.Uses[selector.Sel]=raw};defer restore()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual source-only wrong method object must preserve physical verifier",err)}
 if typedIRRetainedFormalSourceUseMatches(source,selector.Sel,origin,true){t.Fatal("different checked method declaration acquired normalized source use")}
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("different original method declaration acquired literal helper authority")}
 restore();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}

// Two distinct specialized method helpers with the same original
// declaration remain outside the first singleton concrete scope.
func TestTypedIRInstantiatedReceiverFormalMultipleConcreteInstancesHeld(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Runner[T any] struct{value T}
func(r *Runner[T]) apply(op func(T)T)T{return op(r.value)}
func worker(out chan any){out<-uint16(21)}
func main(){
 r:=&Runner[int]{value:7}
 s:=&Runner[int64]{value:11}
 out:=make(chan any,1);go worker(out)
 a:=r.apply(func(v int)int{return v+2})
 b:=s.apply(func(v int64)int64{return v+3})
 println(a,b,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if entry==nil||ix==nil{t.Fatal("actual two-concrete ordinary caller source missing")}
 targets:=map[*IRFunction]bool{};instances:=map[*typedIRInstance]bool{};ids:=map[*ast.Ident]bool{}
 var origin *types.Func
 for _,block:=range entry.Blocks[1:]{for _,call:=range block.Instrs{
  if call.Op!=IRCall||call.Callee==0{continue}
  edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
  if err!=nil||edge==nil||edge.target==nil||edge.ref.Kind!=typedIRBoundMethod||edge.ref.Origin==nil{t.Fatal("actual independently checked specialized method edge missing",err)}
  sel,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.SelectorExpr)
  inst:=b.Graph.Instance(edge.target.Instance)
  if !ok||inst==nil||inst.Origin!=edge.ref.Origin||targets[edge.target]||instances[inst]||ids[sel.Sel]{
   t.Fatal("actual separate checked concrete method source/target roster differs")
  }
  if origin==nil{origin=edge.ref.Origin}
  if origin!=edge.ref.Origin||!typedIRRetainedFormalSourceUseMatches(ix.base.source,sel.Sel,origin,true){t.Fatal("actual concrete instances do not share original method declaration")}
  targets[edge.target]=true;instances[inst]=true;ids[sel.Sel]=true
 }}
 uses:=newTypedIRRetainedMethodCensus(p).checkedMethodOriginUses(ix.base.source,origin)
 if len(targets)!=2||len(instances)!=2||len(ids)!=2||len(uses)!=2||!ids[uses[0]]||!ids[uses[1]]||uses[0]==uses[1]{
  t.Fatal("actual complete separate concrete and normalized source roster differs")
 }
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("multiple actual concrete method helpers borrowed first singleton declaration authority")}
 if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("multiple concrete method helpers unexpectedly acquired ordinary carrier")}
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("multiple concrete method helpers unexpectedly emitted")}
}
