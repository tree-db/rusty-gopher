package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// These two distinct bare nonvoid calls have zero physical results but
// the complete declared checked target/result ABIs and ordinary effects.
// The separate materialized call retains the previous receipt.
func TestTypedIRCaptureFreeDiscardedClosureParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-capture-free-discarded-result-parity","main.go"))
 if err!=nil||len(raw)!=564||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="8687e03c4cd8747184ebd7a2d086d08fbf92e46c"{
  t.Fatal("different planned discarded immediate closure source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual checked entry missing")}
 evidence,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||evidence==nil||len(evidence.edges)!=6||len(evidence.invocations)!=3||len(evidence.targets)!=3{
  t.Fatal("actual full three-literal receipt missing")
 }
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary literal/shared worker split missing",err)}
 r:=plan.region
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual entry index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual caller physical source census missing")}
 source:=ix.base.source;slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate local",obj.Name())};slots[obj.Name()]=id}}
 var audit,workerSeed IRSymbolID
 for _,sy:=range p.Symbols[1:]{if obj,ok:=sy.Object.(*types.Var);ok&&sy.Global{
  switch obj.Name(){
  case "audit":if audit!=0{t.Fatal("duplicate audit")};audit=sy.ID
  case "workerSeed":if workerSeed!=0{t.Fatal("duplicate workerSeed")};workerSeed=sy.ID
  }
 }}
 if audit==0||workerSeed==0||!r.globalSlot(audit)||r.globalSlot(workerSeed)||r.census==nil||
    plan.workerGlobals==nil||!plan.workerGlobals.allows(workerSeed)||plan.workerGlobals.allows(audit){
  t.Fatal("actual separate parent and frozen worker global custody missing")
 }
 type resultShape struct{declared,materialized,params int;discard bool}
 expected:=[]resultShape{{1,0,1,true},{2,0,2,true},{1,1,2,false}}
 seen:=map[*IRFunction]bool{};var prior,keptStore typedIRStaticCallablePosition;calls,workers:=0,0
 indexedRoot:=func(f *IRFunction,id IRPlaceID,producer func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("invalid actual indexed carrier")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0||pl.Index==0{t.Fatal("actual indexed carrier missing")}
  base,ok:=producer(pl.Base);key,ky:=producer(pl.Index)
  if !ok||!ky||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{t.Fatal("actual indexed root/key missing")}
  val,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual constant index not integer")}
  return f.Places[base.Places[0]].Symbol,val
 }
 var printAt typedIRStaticCallablePosition;prints:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRGo{
   workers++;worker:=p.Function(op.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,op){t.Fatal("worker gained ordinary authority")}
  }
  if op.Op==IRCall&&op.Callee!=0{
   if calls>=len(expected){t.Fatal("extra actual literal call")}
   want:=expected[calls]
   ctor,ok:=ix.producer(op.Callee);form:=ix.positions[op.Callee]
   if !ok||ctor.Op!=IRMakeClosure||ctor.Closure==0||len(ctor.Inputs)+len(ctor.Places)!=0||
      len(op.Results)!=want.materialized||len(op.Inputs)!=want.params||!ix.dominates(form,at)||
      calls!=0&&!ix.dominates(prior,form){t.Fatal("actual physical ctor/ordered call/result roster differs",calls)}
   edge,err:=typedIRCheckedStaticCallableEdgeWithResultMode(b,entry,op,ix,true)
   if err!=nil||edge==nil||edge.target==nil||edge.ref.Kind!=typedIRClosureValue||edge.discardedResults!=want.discard||
      edge.ref.Signature==nil||edge.ref.Signature.Results().Len()!=want.declared||
      edge.ref.Signature.Params().Len()!=want.params||len(edge.target.Results)!=want.declared||
      len(edge.sourceCall.Args)!=want.params||!ix.base.frame[edge.sourceCall]||
      (ix.base.discardedCalls[edge.sourceCall]==1)!=want.discard{
    t.Fatal("actual checked source statement/declared result receipt differs",calls,err)
   }
   strict,strictErr:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,op,ix)
   if want.discard{
    if strictErr==nil||strict!=nil{t.Fatal("old strict result API gained discard authority",calls)}
   }else if strictErr!=nil||strict==nil||strict.target!=edge.target||strict.discardedResults{
    t.Fatal("materialized static result path changed",strictErr)
   }
   target:=edge.target;literal,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.FuncLit);g:=b.Graph.Closure(ctor.Closure)
   if !ok||g==nil||g.Literal!=literal||len(g.Captures)!=0||target.Body!=literal.Body||
      seen[target]||len(target.Captures)+len(target.CapturedCells)!=0||!r.owns(target)||!evidence.targets[target]||
      r.immediateClosureTarget(entry,form.block,form.index,ctor)!=target||
      r.immediateClosureTarget(entry,at.block,at.index,op)!=target||!r.value(entry,op.Callee){
    t.Fatal("actual independently ordinary checked literal graph differs",calls)
   }
   priorArg:=form
   for k,name:=range []string{"rows","vals"}[:want.params]{
    expr,ok:=ast.Unparen(edge.sourceCall.Args[k]).(*ast.Ident)
    load,yes:=ix.producer(op.Inputs[k]);pos:=ix.positions[op.Inputs[k]]
    if !ok||!yes||slots[name]==0||source.Info.Uses[expr]!=p.Symbols[slots[name]].Object||
       load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=slots[name]||
       !ix.dominates(priorArg,pos)||!ix.dominates(pos,at){t.Fatal("actual ordered reference argument differs",calls,name)}
    priorArg=pos
   }
   // Independently observe actual formal/global writes in each retained
   // target body, even when none of its declared results is sampled.
   defs:=map[IRValueID]IRInstr{}
   for _,body:=range target.Blocks[1:]{for _,i:=range body.Instrs{for _,v:=range i.Results{defs[v]=i}}}
   producer:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
   maps,slices,audits,returns:=0,0,0,0
   for _,body:=range target.Blocks[1:]{
    for _,i:=range body.Instrs{
     if i.Op!=IRStore||len(i.Places)!=1||target.Places[i.Places[0]].Kind!=IRPlaceIndex{continue}
     slot,key:=indexedRoot(target,i.Places[0],producer)
     switch{
     case slot==target.Params[0]&&key==1:maps++
     case len(target.Params)>1&&slot==target.Params[1]&&key==0:slices++
     case slot==audit&&key==1:audits++
     default:t.Fatal("actual literal wrote wrong source carrier",calls)
     }
    }
    if body.Term.Kind==IRReturn{
     returns++
     if body.Term.UseResultSlots||len(body.Term.Inputs)!=want.declared{t.Fatal("actual full target return roster differs",calls)}
     for k,v:=range body.Term.Inputs{
      if !types.Identical(typedIRMethodSiteValueType(p,target,v),edge.ref.Signature.Results().At(k).Type()){t.Fatal("actual declared return type differs",calls,k)}
     }
    }
   }
   wantSlice,wantAudit:=0,0
   if calls==0{wantAudit=1};if calls==1{wantSlice=1}
   if maps!=1||slices!=wantSlice||audits!=wantAudit||returns!=1||(r.census.uses[target][audit])!=(wantAudit!=0){
    t.Fatal("actual literal mutation and return roster differs",calls,maps,slices,audits,returns)
   }
   if !want.discard{
    uses:=frame.inputUses[op.Results[0]]
    if len(uses)!=1||frame.nonInput[op.Results[0]]{t.Fatal("actual materialized result uses missing")}
    store,ok:=frame.instruction(uses[0])
    if !ok||store.Op!=IRStore||len(store.Places)!=1||entry.Places[store.Places[0]].Symbol!=slots["kept"]||!ix.dominates(at,uses[0]){
     t.Fatal("actual retained result store missing")
    }
    keptStore=uses[0]
   }
   seen[target]=true;prior=at;calls++
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(op.Inputs)!=5{t.Fatal("actual caller-observation roster missing")}
   for k,row:=range []struct{slot IRSymbolID;key int64}{{slots["rows"],1},{slots["vals"],0},{audit,1}}{
    load,ok:=ix.producer(op.Inputs[k])
    if !ok||len(load.Places)!=1||load.Op!=IRLoad&&load.Op!=IRMapLookup{t.Fatal("actual caller read missing",k)}
    slot,key:=indexedRoot(entry,load.Places[0],ix.producer)
    if slot!=row.slot||key!=row.key||!ix.dominates(prior,ix.positions[op.Inputs[k]]){t.Fatal("actual caller reads wrong carrier or before literal",k)}
   }
   kept,ok:=ix.producer(op.Inputs[3]);if !ok||kept.Op!=IRLoad||len(kept.Places)!=1||entry.Places[kept.Places[0]].Symbol!=slots["kept"]{t.Fatal("actual retained result not observed")}
   received,ok:=ix.producer(op.Inputs[4]);if !ok||received.Op!=IRTypeAssert||len(received.Inputs)!=1||r.value(entry,received.Inputs[0]){
    t.Fatal("actual separate shared receive missing")
   }
  }
 }}
 if workers!=1||calls!=3||len(seen)!=3||prints!=1||!ix.dominates(keptStore,printAt){t.Fatal("actual closure/worker/caller observation order missing")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 generated:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_map::Map<","crate::go_memory::Slice<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(generated,marker){t.Fatal("actual ordinary/shared output marker missing",marker)}
 }
}

// A zero-result physical call is not a source-statement grant. Blank
// assignment still materializes its unused result. Delete only that
// final value/definition from otherwise valid physical IR, and rebuild
// the exact immutable index; the actual checked source remains assignment.
func TestTypedIRCaptureFreeDiscardedClosureNeedsActualStatement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
func worker(out chan any){out<-uint16(8)}
func main(){
 rows:=map[int]int{1:3}
 out:=make(chan any,1)
 go worker(out)
 println(rows[1],(<-out).(uint16))
 _ = func(m map[int]int)int{return m[1]}(rows)
}
`)
 entry:=p.Function(p.Entry)
 fresh:=func()*typedIRStaticCallableIndex{return newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))}
 ix:=fresh();if ix==nil{t.Fatal("actual entry index missing")}
 var original IRInstr;var at typedIRStaticCallablePosition;calls:=0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRCall&&op.Callee!=0{calls++;at=typedIRStaticCallablePosition{block.ID,j};original=op}
 }}
 if calls!=1||len(original.Results)!=1||at.block==0||int(original.Results[0])!=len(entry.Values)-1{
  t.Fatal("actual unused final materialized blank-assignment result missing")
 }
 edge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,original,ix)
 if err!=nil||edge==nil||edge.sourceCall==nil||edge.discardedResults||ix.base.discardedCalls[edge.sourceCall]!=0||
    edge.ref.Signature.Results().Len()!=1||ix.base.uses[original.Results[0]].forbidden||ix.base.uses[original.Results[0]].calls!=0{
  t.Fatal("actual checked blank assignment/source result differs",err)
 }
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("original verified IR",err)}
 if r:=prepareTypedIRParentRegion(p,q,true);r==nil{t.Fatal("original materialized closure receipt missing")}
 beforeValues:=entry.Values;changed:=original;changed.Results=nil
 restore:=func(){entry.Values=beforeValues;entry.Blocks[at.block].Instrs[at.index]=original}
 defer restore()
 entry.Values=entry.Values[:len(entry.Values)-1];entry.Blocks[at.block].Instrs[at.index]=changed
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("changed resultless call must remain verifier-valid",err)}
 mutated:=fresh()
 if mutated==nil||!mutated.instructionAt(at,changed)||mutated.base.discardedCalls[edge.sourceCall]!=0||!mutated.base.frame[edge.sourceCall]{
  t.Fatal("changed physical resultless call/source assignment custody differs")
 }
 if got,err:=typedIRCheckedStaticCallableEdgeWithResultMode(b,entry,changed,mutated,true);err==nil||got!=nil{
  t.Fatal("actual non-statement source gained discard authority")
 }
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("unproved resultless assignment gained ordinary receipt")}
 restore()
 restored:=fresh()
 if got,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,original,restored);err!=nil||got==nil||got.target!=edge.target||
    prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("original exact materialized receipt did not restore",err)}
}

func TestTypedIRCaptureFreeDiscardedClosureRegionBoundaries(t *testing.T){
 rows:=[]struct{name,source string;certified bool;targets int}{
  {"captured-bare-call-remains-held",`package main
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};out:=make(chan any,1);go worker(out);func()int{rows[1]++;return rows[1]}();println(rows[1],(<-out).(uint16))}
`,false,0},
  {"worker-bare-call-cannot-use-ordinary-authority",`package main
func worker(out chan any){func(v uint16)uint16{return v+1}(2);out<-uint16(8)}
func main(){rows:=map[int]int{1:3};out:=make(chan any,1);go worker(out);func(m map[int]int)int{m[1]++;return m[1]}(rows);println(rows[1],(<-out).(uint16))}
`,true,2},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.certified{t.Fatal("actual discarded closure certificate scope differs",ok)}
  if ok&&(got==nil||len(got.targets)!=row.targets||len(got.edges)!=2*row.targets)||!ok&&got!=nil{
   t.Fatal("actual complete or refused receipt differs")
  }
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("captured or worker closure gained ordinary region")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("captured or worker closure gained mixed ordinary carrier")}
 })}
}
