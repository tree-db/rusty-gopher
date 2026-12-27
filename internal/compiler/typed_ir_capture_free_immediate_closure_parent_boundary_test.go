package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "testing"
)

// Isolated source-boundary measurement, not a proposed permanent
// unsupported regression. The generic checked static callable
// verifier can authenticate a capture-free immediate function
// literal and its actual target; the current mixed parent-region
// planner separately declines that callable origin. No app is run.
func TestTypedIRMeasuredCaptureFreeImmediateClosureParentBoundary(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func worker(out chan any){out<-uint16(6)}
func main(){
 rows:=map[int]int{1:2}
 values:=[]int{3,4}
 out:=make(chan any,1);go worker(out)
 alias:=func(m map[int]int,s []int)[]int{
  m[1]+=s[0]
  s[1]+=m[1]
  return s
 }(rows,values)
 alias[0]+=7
 println(rows[1],values[0],values[1],alias[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil||len(entry.Captures)+len(entry.CapturedCells)!=0{t.Fatal("actual capture-free parent frame missing")}
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual original source/physical index missing")}
 source:=ix.base.source;frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual complete caller ownership census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate source slot")};slots[obj.Name()]=id}}
 var call,constructor IRInstr;var callAt,ctorAt typedIRStaticCallablePosition
 indirect,closures,spawns:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRMakeClosure{closures++;constructor=op;ctorAt=pos}
  if op.Op==IRCall&&op.Callee!=0{indirect++;call=op;callAt=pos}
  if op.Op==IRGo{
   spawns++;target:=p.Function(op.Symbol)
   if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"||target.Closure!=0||
      len(target.Captures)+len(target.CapturedCells)!=0||len(op.Inputs)!=1{
    t.Fatal("actual independent worker target missing")
   }
   input,ok:=ix.producer(op.Inputs[0])
   if !ok||input.Op!=IRLoad||len(input.Places)!=1||entry.Places[input.Places[0]].Symbol!=slots["out"]{
    t.Fatal("actual worker received a different ordinary storage root")
   }
  }
 }}
 if indirect!=1||closures!=1||spawns!=1||constructor.Closure==0||len(constructor.Results)!=1||constructor.Results[0]!=call.Callee||
    len(constructor.Inputs)+len(constructor.Places)+len(constructor.FieldPath)!=0||constructor.Receiver!=IRReceiverNone||
    !ix.dominates(ctorAt,callAt)||len(call.Inputs)!=2||len(call.Results)!=1{
  t.Fatal("actual capture-free sole immediate closure construction and invocation differ")
 }
 use:=ix.base.uses[call.Callee]
 if use.forbidden||use.calls!=1||use.block!=callAt.block||use.index!=callAt.index{t.Fatal("actual closure callable has a different physical use")}
 receipt,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||receipt==nil||receipt.target==nil||receipt.caller!=entry||receipt.bindings!=b||
    receipt.constructorBlock!=ctorAt.block||receipt.constructorIndex!=ctorAt.index||receipt.callBlock!=callAt.block||receipt.callIndex!=callAt.index{
  t.Fatal("expected existing generic exact static closure evidence",err)
 }
 target:=receipt.target
 literal,ok:=ast.Unparen(receipt.sourceCall.Fun).(*ast.FuncLit)
 closure:=b.Graph.Closure(constructor.Closure)
 if !ok||closure==nil||closure.Literal!=literal||closure.Parent!=entry.Closure||closure.Instance!=entry.Instance||
    closure.Package!=source||closure.Range!=nil||len(closure.Captures)!=0||target.Closure!=constructor.Closure||
    target.Receiver!=0||target.Decl!=nil||target.Body!=literal.Body||target.Symbol!=constructor.Symbol||
    len(target.Captures)+len(target.CapturedCells)!=0||b.closures[constructor.Closure]!=target.Symbol||
    !typedIRStaticCallableFamilyBody(b,target)||len(target.Params)!=2||len(target.Results)!=1||receipt.ref.Kind!=typedIRClosureValue{
  t.Fatal("actual original capture-free function literal/target identity differs")
 }
 sig:=directFamilySignature(p,target.Signature)
 if sig==nil||!types.Identical(sig,receipt.ref.Signature)||sig.Params().Len()!=2||sig.Results().Len()!=1{
  t.Fatal("actual checked closure signature missing")
 }
 a,ok:=types.Unalias(sig.Params().At(0).Type()).Underlying().(*types.Map)
 z,yes:=types.Unalias(sig.Params().At(1).Type()).Underlying().(*types.Slice)
 if !ok||!yes||!types.Identical(a.Key(),types.Typ[types.Int])||!types.Identical(a.Elem(),types.Typ[types.Int])||
    !types.Identical(z.Elem(),types.Typ[types.Int])||!types.Identical(sig.Params().At(1).Type(),sig.Results().At(0).Type()){
  t.Fatal("actual reference-bearing map and slice signature differs")
 }
 prior:=ctorAt
 for j,name:=range []string{"rows","values"}{
  arg,ok:=ast.Unparen(receipt.sourceCall.Args[j]).(*ast.Ident)
  input,yes:=ix.producer(call.Inputs[j]);pos:=ix.positions[call.Inputs[j]]
  if !ok||!yes||slots[name]==0||source.Info.Uses[arg]!=p.Symbols[slots[name]].Object||input.Op!=IRLoad||
     len(input.Places)!=1||entry.Places[input.Places[0]].Symbol!=slots[name]||
     !types.Identical(typedIRMethodSiteValueType(p,entry,call.Inputs[j]),sig.Params().At(j).Type())||
     !ix.dominates(prior,pos)||!ix.dominates(pos,callAt){
   t.Fatal("actual original ordinary caller argument storage/order differs",name)
  }
  prior=pos
 }
 resultUses:=frame.inputUses[call.Results[0]]
 if len(resultUses)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual returned alias caller slot use differs")}
 aliasStore,ok:=frame.instruction(resultUses[0])
 if !ok||aliasStore.Op!=IRStore||len(aliasStore.Places)!=1||entry.Places[aliasStore.Places[0]].Symbol!=slots["alias"]||
    !frame.dominates(callAt,resultUses[0]){t.Fatal("actual closure return alias source slot missing")}
 targetDefs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
  if targetDefs[v].Op!=IRInvalid{t.Fatal("duplicate actual literal body value")};targetDefs[v]=op
 }}}
 targetProducer:=func(v IRValueID)(IRInstr,bool){i,ok:=targetDefs[v];return i,ok}
 checkedIndex:=func(f *IRFunction,place IRPlaceID,producer func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if place==0||int(place)>=len(f.Places){t.Fatal("invalid actual indexed effect place")}
  pl:=f.Places[place];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual indexed data carrier missing")}
  base,ok:=producer(pl.Base);key,yes:=producer(pl.Index)
  if !ok||!yes||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual indexed source base/key missing")}
  v,ok:=constant.Int64Val(key.Constant)
  if !ok{t.Fatal("actual constant key did not retain identity")}
  return f.Places[base.Places[0]].Symbol,v
 }
 mapWrites,sliceWrites,returns:=0,0,0
 for _,block:=range target.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op!=IRStore||len(op.Places)!=1||target.Places[op.Places[0]].Kind!=IRPlaceIndex{continue}
   slot,key:=checkedIndex(target,op.Places[0],targetProducer)
   if key!=1{t.Fatal("actual literal mutated wrong element")}
   if slot==target.Params[0]{mapWrites++}else if slot==target.Params[1]{sliceWrites++}else{t.Fatal("actual mutation escaped original explicit data formal")}
  }
  if block.Term.Kind==IRReturn{
   returns++
   if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual original slice return value missing")}
   value,ok:=targetProducer(block.Term.Inputs[0])
   if !ok||value.Op!=IRLoad||len(value.Places)!=1||target.Places[value.Places[0]].Symbol!=target.Params[1]{
    t.Fatal("actual returned alias did not sample original slice formal")
   }
  }
 }
 if mapWrites!=1||sliceWrites!=1||returns!=1{t.Fatal("actual closure map/slice body/return roster differs")}
 aliasWrites,prints:=0,0
 var aliasWrite,printed typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&entry.Places[op.Places[0]].Kind==IRPlaceIndex{
   slot,key:=checkedIndex(entry,op.Places[0],ix.producer)
   if slot==slots["alias"]&&key==0{aliasWrites++;aliasWrite=pos}
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printed=pos
   expected:=[]struct{name string;index int64}{{"rows",1},{"values",0},{"values",1},{"alias",0}}
   if len(op.Inputs)!=5{t.Fatal("actual distinct caller and worker observations missing")}
   for k,row:=range expected{
    value,ok:=ix.producer(op.Inputs[k])
    if !ok||len(value.Places)!=1||value.Op!=IRLoad&&value.Op!=IRMapLookup{t.Fatal("actual caller observation carrier differs",k)}
    slot,key:=checkedIndex(entry,value.Places[0],ix.producer)
    if slot!=slots[row.name]||key!=row.index{t.Fatal("actual original caller/alias observation differs",row.name)}
   }
  }
 }}
 if aliasWrites!=1||prints!=1||!frame.dominates(resultUses[0],aliasWrite)||!frame.dominates(aliasWrite,printed){
  t.Fatal("actual post-return alias mutation/caller observation order missing")
 }

 // The common static verifier has completed a real receipt. The
 // current *region* method-only census separately returns no grant
 // for this different callable origin, and ordinary emission likewise
 // refuses the mixed program. These are observations, not a claim
 // that an emitted diagnostic uniquely identifies the downstream cause.
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if ok||edges!=nil||targets!=nil{t.Fatal("current method-only ordinary receipt unexpectedly covered closure")}
 if region:=prepareTypedIRParentRegion(p,q,true);region!=nil{t.Fatal("current parent region unexpectedly admitted capture-free closure")}
 plan,_:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil&&plan.region!=nil{t.Fatal("current compiler unexpectedly produced ordinary mixed closure carrier")}
 if err:=emitTypedIR(p,q);err==nil{t.Fatal("current mixed ordinary closure unexpectedly emitted before product support")}
}
