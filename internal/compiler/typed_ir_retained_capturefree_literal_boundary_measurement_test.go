package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Isolated source-only measurement, not a protected expected-refusal
// regression. Separate the no-environment constructor and immutable
// local/actual indirect calls from the existing immediate-only source
// receipt and downstream ordinary shared-parent admission.
func TestTypedIRRetainedCapturefreeLiteralBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func worker(out chan any){out<-uint16(5)}
func main(){
 ledger:=map[int]int{2:3};out:=make(chan any,1);go worker(out)
 apply:=func(rows map[int]int,k,d int)int{rows[k]+=d;return rows[k]}
 first:=apply(ledger,2,4);second:=apply(ledger,2,6)
 println(first,second,ledger[2],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual checked owner missing")}
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual checked source/physical index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual complete local source/physical census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate actual local")};slots[obj.Name()]=id}}
 for _,name:=range []string{"ledger","out","apply","first","second"}{if slots[name]==0{t.Fatal("actual distinct local missing",name)}}
 slot:=slots["apply"];sy:=p.Symbols[slot];object,ok:=sy.Object.(*types.Var)
 if !ok||object==nil||!frame.census.owns(entry,slot)||b.locals[entry.Instance][object]!=slot{
  t.Fatal("actual uniquely owned whole local callable missing")
 }
 actual,err:=b.Graph.ActualType(entry.Instance,object.Type())
 sig,ok:=types.Unalias(object.Type()).Underlying().(*types.Signature)
 if err!=nil||!ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=3||sig.Results().Len()!=1||
    !types.Identical(actual,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sy.Type),sig)||
    !types.Identical(sig.Params().At(0).Type(),types.NewMap(types.Typ[types.Int],types.Typ[types.Int]))||
    !types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int])||
    !types.Identical(sig.Params().At(2).Type(),types.Typ[types.Int])||
    !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){t.Fatal("actual ordinary callable map/scalar ABI differs",err)}
 var ctor IRInstr;var form,spawn typedIRStaticCallablePosition;ctors,workers:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMakeClosure{ctors++;ctor=i;form=at}
  if i.Op==IRGo{
   workers++;spawn=at;target:=p.Function(i.Symbol)
   if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"||target.Closure!=0||
      len(i.Inputs)!=1||verifyTypedIRGoInstruction(p,entry,i)!=nil{t.Fatal("actual independent worker differs")}
   load,ok:=ix.producer(i.Inputs[0]);if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots["out"]{
    t.Fatal("actual worker did not sample its separate channel")
   }
  }
 }}
 if ctors!=1||workers!=1||!ix.dominates(spawn,form)||ctor.Symbol==0||ctor.Closure==0||ctor.Instance!=entry.Instance||
    len(ctor.Results)!=1||len(ctor.Inputs)+len(ctor.Places)!=0||ctor.Receiver!=IRReceiverNone||
    ix.positions[ctor.Results[0]]!=form||ix.definitions[ctor.Results[0]]!=1||!ix.instructionAt(form,ctor){
  t.Fatal("actual unique capture-free constructor/worker roster missing")
 }
 target:=p.Function(ctor.Symbol);closure:=b.Graph.Closure(ctor.Closure)
 decls:=frame.declarations[object];if len(decls)!=1{t.Fatal("actual unique checked short callable declaration missing")}
 decl:=decls[0];def,ok:=decl.Lhs[0].(*ast.Ident);lit,lok:=ast.Unparen(decl.Rhs[0]).(*ast.FuncLit)
 if !ok||!lok||ix.base.source.Info.Defs[def]!=object||p.SpanNode(lit)!=ctor.Span||
    target==nil||closure==nil||closure.Literal!=lit||closure.Range!=nil||closure.Parent!=0||closure.Instance!=entry.Instance||
    closure.Package!=ix.base.source||target.Body!=lit.Body||target.Closure!=ctor.Closure||target.Receiver!=0||
    b.closures[closure.ID]!=target.Symbol||len(target.Params)!=3||len(target.Results)!=1||
    len(closure.Captures)+len(target.Captures)+len(target.CapturedCells)!=0||
    !typedIRStaticCallableFamilyBody(b,target){t.Fatal("actual source/Graph no-environment constructor target differs")}
 ref,ok:=b.Graph.Resolve(entry.Instance,lit)
 if !ok||ref.Kind!=typedIRClosureValue||ref.Closure!=ctor.Closure||ref.DynamicInterface||
    ref.Signature==nil||!types.Identical(ref.Signature,sig)||!types.Identical(closure.Signature,sig)||
    !types.Identical(directFamilySignature(p,target.Signature),sig)||
    !types.Identical(directFamilySignature(p,ctor.Type),sig)||
    !types.Identical(typedIRMethodSiteValueType(p,entry,ctor.Results[0]),sig){
  t.Fatal("actual checked closure constructor signature/target differs")
 }
 uses:=frame.inputUses[ctor.Results[0]]
 origin:=ix.base.uses[ctor.Results[0]]
 if len(uses)!=1||frame.nonInput[ctor.Results[0]]||!origin.forbidden||origin.calls!=0{
  t.Fatal("actual constructor result is stored, not immediately called")
 }
 storeAt:=uses[0];store,ok:=frame.instruction(storeAt)
 if !ok||store.Op!=IRStore||!typedIRRetainedPlainLocalEffect(store)||len(store.Inputs)!=1||store.Inputs[0]!=ctor.Results[0]||
    len(store.Places)!=1||entry.Places[store.Places[0]].Symbol!=slot||p.SpanNode(decl)!=store.Span||
    form.block!=storeAt.block||!frame.once(storeAt.block)||!frame.dominates(form,storeAt){t.Fatal("actual unique immutable short-slot init differs")}
 effects:=frame.symbolEffects[slot]
 if len(effects)!=1{t.Fatal("actual callable declaration effect missing")}
 declare,ok:=frame.instruction(effects[0])
 if !ok||declare.Op!=IRDeclare||declare.Symbol!=slot||declare.Type!=sy.Type||declare.Span!=store.Span||
    !frame.dominates(effects[0],storeAt){t.Fatal("actual callable declaration chronologically differs")}
 sources:=map[*ast.Ident]bool{};results:=map[string]typedIRStaticCallablePosition{}
 stores,loads:=0,0
 for _,id:=range frame.roots[slot]{
  pl:=entry.Places[id]
  if frame.projected[id]||len(frame.placeUses[id])!=1||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||
     pl.Type!=sy.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{t.Fatal("actual complete whole local callable place differs")}
  at:=frame.placeUses[id][0];op,ok:=frame.instruction(at)
  if !ok||len(op.Places)!=1||op.Places[0]!=id||!typedIRRetainedPlainLocalEffect(op){t.Fatal("actual callable local effect differs")}
  if op.Op==IRStore{
   if id!=store.Places[0]||at!=storeAt||pl.Span!=p.SpanNode(def){t.Fatal("actual different source store")};stores++;continue
  }
  if op.Op!=IRLoad||op.Type!=sy.Type||len(op.Results)!=1||len(op.Inputs)!=0||!frame.dominates(storeAt,at){t.Fatal("actual callable root load is not uniquely initialized")}
  loads++;v:=op.Results[0];u:=ix.base.uses[v];call:=u.consumer;invoke:=typedIRStaticCallablePosition{u.block,u.index}
  if ix.definitions[v]!=1||ix.positions[v]!=at||u.forbidden||u.calls!=1||call.Op!=IRCall||call.Callee!=v||
     len(call.Inputs)!=3||len(call.Results)!=1||call.Ellipsis||!frame.dominates(at,invoke)||!ix.instructionAt(invoke,call){
   t.Fatal("actual uniquely loaded sole indirect call differs")
  }
  expr,src,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||src!=ix.base.source{t.Fatal("actual source invocation missing")}
  ident,ok:=ast.Unparen(expr.(*ast.CallExpr).Fun).(*ast.Ident)
  if !ok||sources[ident]||src.Info.Uses[ident]!=object||p.SpanNode(ident)!=op.Span||pl.Span!=op.Span{
   t.Fatal("actual call uses wrong local callable source object")
  }
  sources[ident]=true
  callSig,err:=typedIRWorkerLocalIndirectWithLookups(b,entry,call,ix.base.sourceLookup,ix.producer)
  if err!=nil||callSig==nil||!types.Identical(callSig,sig){t.Fatal("actual local indirect signature check differs",err)}
  mapArg,ok:=ix.producer(call.Inputs[0]);if !ok||mapArg.Op!=IRLoad||len(mapArg.Places)!=1||entry.Places[mapArg.Places[0]].Symbol!=slots["ledger"]{
   t.Fatal("actual repeated calls do not sample the same caller map")
  }
  key,kok:=ix.producer(call.Inputs[1]);delta,dok:=ix.producer(call.Inputs[2])
  if !kok||!dok||key.Op!=IRConst||delta.Op!=IRConst||key.Constant==nil||delta.Constant==nil{t.Fatal("actual key/distinct delta missing")}
  k,kok:=constant.Int64Val(key.Constant);d,dok:=constant.Int64Val(delta.Constant)
  if !kok||!dok||k!=2||d!=4&&d!=6{t.Fatal("actual same map key/distinct deltas differ")}
  name:="first";if d==6{name="second"}
  resultUses:=frame.inputUses[call.Results[0]]
  if len(resultUses)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual materialized result use missing")}
  save,ok:=frame.instruction(resultUses[0])
  if !ok||save.Op!=IRStore||len(save.Places)!=1||entry.Places[save.Places[0]].Symbol!=slots[name]||
     !ix.dominates(invoke,resultUses[0])||results[name].block!=0{t.Fatal("actual distinct local result store differs")}
  results[name]=resultUses[0]
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
  if edge!=nil||e==nil||!strings.Contains(e.Error(),"unproved actual static callable result edge"){
   t.Fatal("actual original immediate-only static edge boundary differs",e)
  }
 }
 checked:=frame.census.checkedUses(ix.base.source,object)
 if stores!=1||loads!=2||len(sources)!=2||len(checked)!=2||len(results)!=2||!ix.dominates(results["first"],results["second"]){
  t.Fatal("actual one-init/two invocation/checked source use roster differs")
 }
 for _,ident:=range checked{if !sources[ident]{t.Fatal("unaccounted actual checked callable use")}}
 // The body really mutates its ordinary map argument and returns the
 // selected element; no capture or equal-signature surrogate.
 defs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{defs[v]=i}}}
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,IRInstr){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual map place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual map index place missing")}
  base,ok:=produce(pl.Base);key,kok:=produce(pl.Index)
  if !ok||!kok||base.Op!=IRLoad||len(base.Places)!=1{t.Fatal("actual map base/index provenance missing")}
  return f.Places[base.Places[0]].Symbol,key
 }
 produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok};writes,returns:=0,0
 for _,block:=range target.Blocks[1:]{
  for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   root,key:=indexed(target,i.Places[0],produce);val,ok:=produce(i.Inputs[0])
   if root!=target.Params[0]||key.Op!=IRLoad||len(key.Places)!=1||target.Places[key.Places[0]].Symbol!=target.Params[1]||
      !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2{t.Fatal("actual target ordinary map mutation differs")}
   delta,ok:=produce(val.Inputs[1]);if !ok||delta.Op!=IRLoad||len(delta.Places)!=1||target.Places[delta.Places[0]].Symbol!=target.Params[2]{
    t.Fatal("actual map additive delta source differs")
   };writes++
  }}
  if block.Term.Kind==IRReturn{
   returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual target result return differs")}
   l,ok:=produce(block.Term.Inputs[0]);if !ok||len(l.Places)!=1||l.Op!=IRLoad&&l.Op!=IRMapLookup{t.Fatal("actual target map result missing")}
   root,key:=indexed(target,l.Places[0],produce)
   if root!=target.Params[0]||key.Op!=IRLoad||len(key.Places)!=1||target.Places[key.Places[0]].Symbol!=target.Params[1]{t.Fatal("actual target returned different map/key")}
  }
 }
 if writes!=1||returns!=1{t.Fatal("actual materialized map effect/result roster missing")}
 prints:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Symbol==0||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("println"){continue}
  prints++;at:=typedIRStaticCallablePosition{block.ID,j}
  if len(i.Inputs)!=4||!ix.dominates(results["second"],at){t.Fatal("actual caller post-call observations missing")}
  for k,name:=range []string{"first","second"}{load,ok:=ix.producer(i.Inputs[k]);if !ok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[name]{t.Fatal("actual caller local result differs")}}
  load,ok:=ix.producer(i.Inputs[2]);if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual caller post-call map read missing")}
  root,key:=indexed(entry,load.Places[0],ix.producer);if root!=slots["ledger"]||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual caller map alias/key differs")}
  k,ok:=constant.Int64Val(key.Constant);if !ok||k!=2||!ix.dominates(results["second"],ix.positions[i.Inputs[2]]){t.Fatal("actual caller same map observation chronology differs")}
 }}
 if prints!=1{t.Fatal("actual caller observations missing")}
 // This is a measured current boundary, not a protected refusal
 // registry. The source constructor is real but its current closure
 // certificate accepts only immediate constructor/call pairings.
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("current immediate-only closure receipt unexpectedly accepts retained local origin")}
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("current retained capture-free literal unexpectedly obtains ordinary parent region")}
 if plan,e:=prepareTypedIRSharedPointers(p,q);plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage"){
  t.Fatal("current downstream shared-parent admission boundary differs",e)
 }
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("current retained capture-free literal program unexpectedly emits")}
}
