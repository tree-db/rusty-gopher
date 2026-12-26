package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

// Isolated frozen source-only boundary measurement, never a proposed
// permanent expected-refusal regression. Establish the actual checked
// immutable callable-copy chain before any new origin DAG authority.
func TestTypedIRRetainedCallableCopyOriginBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Meter struct{ Rows map[int]int }
func(m Meter) Step(n int)int{m.Rows[1]+=n;return m.Rows[1]}
func worker(out chan any){out<-uint16(3)}
func main(){
 m:=Meter{Rows:map[int]int{1:5}}
 one:=m.Step
 two:=one
 three:=two
 out:=make(chan any,1);go worker(out)
 a:=one(1)
 b:=two(2)
 c:=three(3)
 println(a,b,c,m.Rows[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry frame missing")}
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 census:=newTypedIRRetainedMethodCensus(p);frame:=newTypedIRRetainedMethodFrame(index,census)
 if entry==nil||index==nil||frame==nil{t.Fatal("actual retained source/physical frame missing")}
 source:=index.base.source
 slots:=map[string]IRSymbolID{};objects:=map[IRSymbolID]*types.Var{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{
  switch obj.Name(){case "one","two","three":
   if slots[obj.Name()]!=0{t.Fatal("duplicate actual callable source object")}
   slots[obj.Name()]=id;objects[id]=obj
  }
 }}
 if len(slots)!=3{t.Fatal("actual three checked local callable slots missing")}
 var formation IRInstr;var formationPos typedIRStaticCallablePosition;formations:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRMethodRef{formation=i;formationPos=typedIRStaticCallablePosition{block.ID,j};formations++}
 }}
 if formations!=1||len(formation.Results)!=1||len(formation.Inputs)!=1{t.Fatal("actual one concrete sampled method constructor missing")}
 target,sig,err:=typedIRWorkerLocalMethodWithLookups(b,entry,formation,index.base.sourceLookup,index.base.resultLookup)
 if err!=nil||target==nil||sig==nil||target.Decl==nil||target.Decl.Name.Name!="Step"||target.Receiver==0||
    !typedIRStaticCallableFamilyBody(b,target)||sig.Params().Len()!=1||sig.Results().Len()!=1{
  t.Fatal("actual checked original concrete method target/signature missing",err)
 }
 type slotProof struct{
  decl *ast.AssignStmt
  store IRInstr
  storePos typedIRStaticCallablePosition
  loads map[IRValueID]typedIRStaticCallablePosition
 }
 proofs:=map[IRSymbolID]slotProof{};loadSlots:=map[IRValueID]IRSymbolID{}
 rootOf:=func(id IRPlaceID)IRSymbolID{
  if id==0||int(id)>=len(entry.Places){return 0}
  pl:=entry.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0}
  return pl.Symbol
 }
 for _,name:=range []string{"one","two","three"}{
  slot:=slots[name];obj:=objects[slot]
  if !census.owns(entry,slot)||b.locals[entry.Instance][obj]!=slot||
     !types.Identical(typedIRMethodSiteType(p,p.Symbols[slot].Type),sig){
   t.Fatal("actual private immutable local callable slot identity/type differs",name)
  }
  decls:=frame.declarations[obj]
  if len(decls)!=1{t.Fatal("actual checked short callable declaration missing",name)}
  decl:=decls[0]
  id,ok:=decl.Lhs[0].(*ast.Ident)
  if !ok||source.Info.Defs[id]!=obj{t.Fatal("actual callable declaration object differs",name)}
  witness:=slotProof{decl:decl,loads:map[IRValueID]typedIRStaticCallablePosition{}}
  stores:=0
  for _,place:=range frame.roots[slot]{
   if rootOf(place)!=slot||frame.projected[place]||len(frame.placeUses[place])!=1||
      entry.Places[place].Type!=p.Symbols[slot].Type{t.Fatal("actual whole private callable place not established",name)}
   pos:=frame.placeUses[place][0];op,ok:=frame.instruction(pos)
   if !ok||!typedIRRetainedPlainLocalEffect(op)||len(op.Places)!=1||op.Places[0]!=place||op.Symbol!=0{
    t.Fatal("actual local callable root effect differs",name)
   }
   switch op.Op{
   case IRStore:
    if len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=p.SpanNode(decl)||entry.Places[place].Span!=p.SpanNode(id){
     t.Fatal("actual one checked initializing whole slot store differs",name)
    }
    stores++;witness.store=op;witness.storePos=pos
   case IRLoad:
    if len(op.Results)!=1||len(op.Inputs)!=0||!types.Identical(typedIRMethodSiteValueType(p,entry,op.Results[0]),sig){
     t.Fatal("actual checked local callable load differs",name)
    }
    v:=op.Results[0]
    if loadSlots[v]!=0||index.definitions[v]!=1||index.positions[v]!=pos{t.Fatal("actual local load producer is not unique",name)}
    witness.loads[v]=pos;loadSlots[v]=slot
   default:t.Fatal("actual local callable storage has unproved effect",name)
   }
  }
  if stores!=1||!frame.once(witness.storePos.block){t.Fatal("actual local callable needs one nonreentered store",name)}
  effects:=frame.symbolEffects[slot]
  if len(effects)!=1{t.Fatal("actual checked local declaration effect missing",name)}
  dec,ok:=frame.instruction(effects[0])
  if !ok||dec.Op!=IRDeclare||dec.Symbol!=slot||dec.Span!=witness.store.Span||!frame.dominates(effects[0],witness.storePos){
   t.Fatal("actual whole local declaration does not dominate store",name)
  }
  for _,pos:=range witness.loads{if !frame.dominates(witness.storePos,pos){t.Fatal("actual immutable local initialization does not dominate load",name)}}
  wantLoads:=2;if name=="three"{wantLoads=1}
  if len(witness.loads)!=wantLoads{t.Fatal("actual chain slot load roster differs",name,len(witness.loads))}
  proofs[slot]=witness
 }
 first:=proofs[slots["one"]]
 if first.store.Inputs[0]!=formation.Results[0]||!frame.dominates(formationPos,first.storePos)||
    p.SpanNode(ast.Unparen(first.decl.Rhs[0]))!=formation.Span||len(frame.inputUses[formation.Results[0]])!=1||
    frame.inputUses[formation.Results[0]][0]!=first.storePos||frame.nonInput[formation.Results[0]]{
  t.Fatal("actual first local must own the one sampled concrete method")
 }
 expr,owner,parent,ok:=index.base.sourceLookup(formation.Span,func(e ast.Expr)bool{return e==ast.Unparen(first.decl.Rhs[0])})
 if !ok||owner!=source||parent==nil{t.Fatal("actual source selected method missing")}
 sel,ok:=expr.(*ast.SelectorExpr)
 if !ok{t.Fatal("actual bound concrete method selector missing")}
 ref,ok:=b.Graph.Resolve(entry.Instance,sel)
 if !ok||!typedIRStaticCallableMethodFormation(b,entry,target,source,parent,sel,ref,formation,formationPos,index.definitions,frame.dominates,index){
  t.Fatal("actual exact original method sample proof differs")
 }
 checkedUses:=map[*ast.Ident]bool{}
 aliases:=map[IRValueID]bool{}
 // Measure two genuine directed alias-copy origin edges. Each load
 // is consumed only as the next independently initialized whole
 // slot store, not as a direct invocation or a source-name guess.
 for _,pair:=range [][2]string{{"one","two"},{"two","three"}}{
  from,to:=slots[pair[0]],slots[pair[1]]
  dst:=proofs[to];rhs,ok:=ast.Unparen(dst.decl.Rhs[0]).(*ast.Ident)
  if !ok||source.Info.Uses[rhs]!=objects[from]||checkedUses[rhs]{t.Fatal("actual checked source copy origin differs",pair)}
  checkedUses[rhs]=true
  value:=dst.store.Inputs[0];loadPos,ok:=proofs[from].loads[value];producer,yes:=index.producer(value)
  if !ok||!yes||producer.Op!=IRLoad||len(producer.Places)!=1||rootOf(producer.Places[0])!=from||
     producer.Span!=p.SpanNode(rhs)||aliases[value]||frame.nonInput[value]||
     len(frame.inputUses[value])!=1||frame.inputUses[value][0]!=dst.storePos||
     !frame.dominates(proofs[from].storePos,loadPos)||!frame.dominates(loadPos,dst.storePos){
   t.Fatal("actual directed whole-slot callable copy edge differs",pair)
  }
  use:=index.base.uses[value]
  if !use.forbidden||use.calls!=0{t.Fatal("actual copy load must be an old non-call use",pair)}
  aliases[value]=true
 }
 var spawn typedIRStaticCallablePosition;spawns:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRGo{
  spawns++;spawn=typedIRStaticCallablePosition{block.ID,j}
  worker:=p.Function(i.Symbol)
  if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||len(i.Inputs)!=1||
     !typedIRContainsSharedInterface(typedIRMethodSiteValueType(p,entry,i.Inputs[0]),map[types.Type]bool{}){
    t.Fatal("actual independent shared worker differs")
  }
 }}}
 if len(aliases)!=2||spawns!=1||!frame.dominates(proofs[slots["three"]].storePos,spawn){t.Fatal("actual complete initialized chain before independent worker differs")}
 invoked:=map[IRSymbolID]bool{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee==0{continue}
  slot:=loadSlots[i.Callee];loadPos:=proofs[slot].loads[i.Callee]
  callPos:=typedIRStaticCallablePosition{block.ID,j}
  producer,ok:=index.producer(i.Callee);use:=index.base.uses[i.Callee]
  if slot==0||invoked[slot]||aliases[i.Callee]||!ok||producer.Op!=IRLoad||len(producer.Places)!=1||rootOf(producer.Places[0])!=slot||
     use.forbidden||use.calls!=1||!reflect.DeepEqual(use.consumer,i)||!frame.dominates(spawn,loadPos)||!frame.dominates(loadPos,callPos){
   t.Fatal("actual one direct call per checked chain slot missing")
  }
  invoked[slot]=true
  call,src,_,ok:=index.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||src!=source{t.Fatal("actual source direct local invocation missing")}
  id,ok:=ast.Unparen(call.(*ast.CallExpr).Fun).(*ast.Ident)
  if !ok||source.Info.Uses[id]!=objects[slot]||checkedUses[id]||p.SpanNode(id)!=producer.Span{t.Fatal("actual direct source local callable identity differs")}
  checkedUses[id]=true
  actual,e:=typedIRWorkerLocalIndirectWithLookups(b,entry,i,index.base.sourceLookup,index.producer)
  if e!=nil||actual==nil||!types.Identical(actual,sig){t.Fatal("actual direct invocation checked signature differs",e)}
 }}
 if len(invoked)!=3||len(checkedUses)!=5||len(loadSlots)!=5{t.Fatal("actual complete copy and call-use census differs")}
 for name,slot:=range slots{
  uses:=census.checkedUses(source,objects[slot])
  want:=2;if name=="three"{want=1}
  if len(uses)!=want{t.Fatal("actual checked lexical use census cardinality differs",name,len(uses))}
  for _,id:=range uses{if !checkedUses[id]{t.Fatal("unaccounted actual checked callable lexical use",name)}}
 }
 // Existing product independently accepts single-slot direct calls,
 // not a local load used to initialize another callable slot. This
 // frozen receipt fails the measured old non-call use condition; the
 // downstream planner result records the separate current boundary.
 if got,sites,pass:=frame.prove(formation,formationPos);pass||got!=nil||sites!=nil{t.Fatal("existing one-slot retained receipt unexpectedly accepts actual alias origin chain")}
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{t.Fatal("existing region unexpectedly proves copied callable origin flow")}
 if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("copied callable unexpectedly gained ordinary effect authority")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage:"){
  t.Fatal("actual downstream shared carrier boundary differs",e)
 }
 t.Log("observed downstream shared carrier diagnostic (not independent causal proof):",e)
}
