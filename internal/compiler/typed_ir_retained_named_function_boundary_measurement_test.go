package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

// Isolated frozen source measurement, never a proposed protected
// expected-refusal regression. Establish the actual selected named
// function target, local store/load and checked call operands first;
// then measure the specific existing static-edge refusal. The later
// carrier planner diagnostic is a downstream boundary observation,
// not independent proof of a unique later failure cause.
func TestTypedIRRetainedNamedFunctionBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func mutate(rows map[int]int, n int)int{rows[4]+=n;return rows[4]}
func worker(out chan any){out<-uint16(8)}
func main(){
 rows:=map[int]int{4:10}
 apply:=mutate
 out:=make(chan any,1);go worker(out)
 first:=apply(rows,2)
 second:=apply(rows,5)
 println(first,second,rows[4],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual ordinary entry missing")}
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if index==nil{t.Fatal("actual checked source/SSA index unavailable")}
 source:=index.base.source
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{slots[obj.Name()]=id}}
 slot,rows:=slots["apply"],slots["rows"]
 if slot==0||rows==0{t.Fatal("actual private callable/map slots missing")}
 object,ok:=p.Symbols[slot].Object.(*types.Var)
 if !ok||object==nil||b.locals[entry.Instance][object]!=slot{t.Fatal("actual checked local callable identity differs")}
 var formation IRInstr;var formationPos typedIRStaticCallablePosition;formations:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRFuncRef{formations++;formation=i;formationPos=typedIRStaticCallablePosition{block.ID,j}}}}
 if formations!=1||len(formation.Results)!=1||len(formation.Inputs)+len(formation.Places)!=0||formation.Receiver!=IRReceiverNone{
  t.Fatal("actual one ordinary named function constructor missing")
 }
 target,sig,err:=typedIRWorkerLocalFuncRef(b,entry,formation)
 if err!=nil||target==nil||sig==nil||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="mutate"||
    target.Receiver!=0||target.Closure!=0||!typedIRStaticCallableFamilyBody(b,target)||len(target.Captures)+len(target.CapturedCells)!=0||
    sig.Params().Len()!=2||sig.Results().Len()!=1||
    !types.Identical(sig,typedIRMethodSiteType(p,p.Symbols[slot].Type))||
    !types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){
  t.Fatal("actual source named static function and concrete signature not established",err)
 }
 mt,ok:=sig.Params().At(0).Type().Underlying().(*types.Map)
 if !ok||!types.Identical(mt.Key(),types.Typ[types.Int])||!types.Identical(mt.Elem(),types.Typ[types.Int]){
  t.Fatal("actual reference-bearing map formal missing")
 }
 expr,owner,_,ok:=index.base.sourceLookup(formation.Span,func(e ast.Expr)bool{
  id,ok:=e.(*ast.Ident);return ok&&source.Info.Uses[id]==p.Symbols[target.Symbol].Object
 })
 if !ok||owner!=source{t.Fatal("actual selected original named function expression missing")}
 ref,ok:=b.Graph.Resolve(entry.Instance,expr)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=target.Instance||ref.Origin!=p.Symbols[target.Symbol].Object||
    ref.Signature==nil||!types.Identical(ref.Signature,sig){t.Fatal("actual checked static target binding differs")}
 // Match the exact short declaration and physical store, not a local
 // slot of a merely signature-compatible type.
 var decl *ast.AssignStmt;decls:=0
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  a,ok:=n.(*ast.AssignStmt)
  if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
  id,ok:=a.Lhs[0].(*ast.Ident)
  if ok&&source.Info.Defs[id]==object{decl=a;decls++}
  return true
 })
 if decls!=1||decl.Rhs[0]!=expr{t.Fatal("actual checked callable short declaration differs")}
 rootOf:=func(id IRPlaceID)IRSymbolID{
  if id==0||int(id)>=len(entry.Places){return 0}
  pl:=entry.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0}
  return pl.Symbol
 }
 stores:=0;var storePos typedIRStaticCallablePosition;loads:=map[IRValueID]typedIRStaticCallablePosition{}
 var spawn typedIRStaticCallablePosition;spawns:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   spawns++;spawn=pos;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||len(i.Inputs)!=1||
      !typedIRContainsSharedInterface(typedIRMethodSiteValueType(p,entry,i.Inputs[0]),map[types.Type]bool{}){
    t.Fatal("actual independent shared worker launch differs")
   }
  }
  if len(i.Places)!=1||rootOf(i.Places[0])!=slot{continue}
  if entry.Places[i.Places[0]].Type!=p.Symbols[slot].Type{t.Fatal("actual local callable place type differs")}
  switch i.Op{
  case IRStore:
   if len(i.Inputs)!=1||i.Inputs[0]!=formation.Results[0]||i.Span!=p.SpanNode(decl){t.Fatal("actual slot does not store exact named function constructor")}
   stores++;storePos=pos
  case IRLoad:
   if len(i.Results)!=1||len(i.Inputs)!=0||i.Symbol!=0||i.Instance!=0{t.Fatal("actual local callable load differs")}
   if _,dup:=loads[i.Results[0]];dup{t.Fatal("duplicate local callee load")}
   loads[i.Results[0]]=pos
  default:t.Fatal("unrelated local callable effect")
  }
 }}
 if stores!=1||len(loads)!=2||spawns!=1||!index.dominates(formationPos,storePos)||!index.dominates(storePos,spawn){
  t.Fatal("actual one sampled constructor/store, worker, and two callee loads differ")
 }
 calls:=0;used:=map[IRValueID]bool{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee==0{continue}
  callPos:=typedIRStaticCallablePosition{block.ID,j};loadPos,ok:=loads[i.Callee]
  if !ok||used[i.Callee]||!index.dominates(spawn,loadPos)||!index.dominates(loadPos,callPos){
   t.Fatal("actual invocation does not use its dominating local function load")
  }
  used[i.Callee]=true;calls++
  producer,ok:=index.producer(i.Callee);use:=index.base.uses[i.Callee]
  if !ok||producer.Op!=IRLoad||use.calls!=1||use.forbidden||!reflect.DeepEqual(use.consumer,i)||
     i.Symbol!=0||i.Instance!=0||len(i.Inputs)!=2||len(i.Results)!=1{
   t.Fatal("actual ordinary indirect function invocation is not sole checked load use")
  }
  arg,ok:=index.producer(i.Inputs[0])
  if !ok||arg.Op!=IRLoad||len(arg.Places)!=1||rootOf(arg.Places[0])!=rows||
     !types.Identical(typedIRMethodSiteValueType(p,entry,i.Inputs[0]),sig.Params().At(0).Type()){
   t.Fatal("actual reference-bearing caller map argument missing")
  }
  call,src,_,ok:=index.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||src!=source{t.Fatal("actual original local callable source use absent")}
  id,ok:=call.(*ast.CallExpr).Fun.(*ast.Ident)
  if !ok||source.Info.Uses[id]!=object||producer.Span!=p.SpanNode(id){t.Fatal("actual invocation callee object differs")}
  actual,e:=typedIRWorkerLocalIndirectWithLookups(b,entry,i,index.base.sourceLookup,index.producer)
  if e!=nil||actual==nil||!types.Identical(actual,sig){t.Fatal("actual indirect checked signature differs",e)}
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,i,index)
  if edge!=nil||e==nil||e.Error()!="unproved actual static callable result edge"{t.Fatal("measured existing immediate-only static edge differs",e)}
 }}
 if calls!=2||len(used)!=2{t.Fatal("actual two local named function calls missing")}
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{t.Fatal("existing method-only region unexpectedly certifies named function slot")}
 if region:=prepareTypedIRParentRegion(p,q,true);region!=nil{t.Fatal("existing ordinary region unexpectedly admits named function slot")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage:"){
  t.Fatal("actual downstream shared carrier boundary differs",e)
 }
 t.Log("observed downstream shared carrier diagnostic (not independent causal proof):",e)
}
