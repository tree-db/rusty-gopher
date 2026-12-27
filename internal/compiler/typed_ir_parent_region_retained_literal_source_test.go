package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

// The actual distinct retained capture-free literal targets use the
// same ordinary visible slice ABI yet their exact original constructors
// and four real calls remain separately selected. Caller intermediate
// values and every returned slice alias are independently observed.
func TestTypedIRRetainedCapturefreeLiteralParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-retained-capturefree-literal-parity","main.go"))
 if err!=nil||len(raw)!=584||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="80d5d44fcebc5719faa3528972096d5365cde0db"{
  t.Fatal("different planned fresh retained literal source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil||!typedIRWorkerLocalCells(b,entry)||len(entry.CapturedCells)!=0{t.Fatal("actual capture-free owner missing")}
 proof,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||proof==nil||len(proof.retained)!=2||len(proof.targets)!=2||len(proof.edges)!=6||
    len(proof.invocations)!=4||len(proof.captureOwners)!=0{t.Fatal("actual retained no-environment source/physical roster missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independently ordinary retained literal/shared worker plan missing",err)}
 r:=plan.region;ix:=proof.indices[entry]
 if ix==nil{t.Fatal("actual source/physical entry index missing")}
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
 if frame==nil{t.Fatal("actual checked local census missing")}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate actual local")};slots[obj.Name()]=id}}
 for _,name:=range []string{"rows","out","add","multiply","a","b","c","d","first","second","third","fourth"}{
  if slots[name]==0{t.Fatal("actual distinct local missing",name)}
 }
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool))(IRSymbolID,int64){
  if id==0||int(id)>=len(f.Places){t.Fatal("actual indexed slice place missing")}
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex||pl.Base==0{t.Fatal("actual actual slice index missing")}
  base,ok:=produce(pl.Base);key,kok:=produce(pl.Index)
  if !ok||!kok||base.Op!=IRLoad||len(base.Places)!=1||key.Op!=IRConst||key.Constant==nil{
   t.Fatal("actual checked slice base/key missing")
  }
  n,ok:=constant.Int64Val(key.Constant);if !ok{t.Fatal("actual slice key differs")}
  return f.Places[base.Places[0]].Symbol,n
 }
 targets:=map[string]*IRFunction{}
 callStores:=map[string]typedIRStaticCallablePosition{}
 callInvocations:=map[string]typedIRStaticCallablePosition{}
 for target,receipt:=range proof.retained{
  if receipt==nil||receipt.owner!=entry||receipt.target!=target||len(receipt.loads)!=2||len(receipt.calls)!=2||
     len(receipt.sites)!=3||!r.slot(entry,receipt.slot)||!r.owns(target)||len(target.Captures)+len(target.CapturedCells)!=0{
   t.Fatal("actual complete independently ordinary retained slot/target receipt differs")
  }
  mode:="";wantedKey:=int64(0);wantedToken:=token.ADD
  if receipt.slot==slots["add"]{mode="add"}
  if receipt.slot==slots["multiply"]{mode="multiply";wantedKey=1;wantedToken=token.MUL}
  if mode==""||targets[mode]!=nil{t.Fatal("exact distinct retained callable source local differs")}
  targets[mode]=target
  ctor,ok:=frame.instruction(receipt.formation);store,sok:=frame.instruction(receipt.store);declare,dok:=frame.instruction(receipt.declaration)
  if !ok||!sok||!dok||ctor.Op!=IRMakeClosure||ctor.Symbol!=target.Symbol||len(ctor.Inputs)+len(ctor.Places)!=0||len(ctor.Results)!=1||
     store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=ctor.Results[0]||len(store.Places)!=1||
     entry.Places[store.Places[0]].Symbol!=receipt.slot||declare.Op!=IRDeclare||declare.Symbol!=receipt.slot||
     !r.at(entry,receipt.store.block,receipt.store.index,store)||!r.at(entry,receipt.declaration.block,receipt.declaration.index,declare)||
     r.immediateClosureTarget(entry,receipt.formation.block,receipt.formation.index,ctor)!=target||
     !r.value(entry,ctor.Results[0])||!r.place(entry,store.Places[0]){
   t.Fatal("actual final selected ordinary declaration/store/formation missing")
  }
  obj:=p.Symbols[receipt.slot].Object;decls:=frame.declarations[obj];g:=b.Graph.Closure(ctor.Closure)
  if len(decls)!=1||g==nil||len(g.Captures)!=0{t.Fatal("actual literal RHS/Graph receipt missing")}
  lit,ok:=ast.Unparen(decls[0].Rhs[0]).(*ast.FuncLit)
  if !ok||g.Literal!=lit||target.Body!=lit.Body||len(target.Params)!=2||len(target.Results)!=1{t.Fatal("actual unique checked literal target differs")}
  for k,at:=range receipt.loads{
   load,ok:=frame.instruction(at);invoke:=receipt.calls[k];call,cok:=frame.instruction(invoke)
   if !ok||!cok||load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=receipt.slot||len(load.Results)!=1||
      call.Op!=IRCall||call.Callee!=load.Results[0]||len(call.Inputs)!=2||len(call.Results)!=1||!ix.dominates(at,invoke)||
      !r.at(entry,at.block,at.index,load)||!r.place(entry,load.Places[0])||!r.value(entry,load.Results[0])||
      proof.invocations[typedIRParentRegionSite{entry,invoke.block,invoke.index}]!=target||
      r.immediateClosureTarget(entry,invoke.block,invoke.index,call)!=target{
    t.Fatal("actual pinned direct callee load and invocation target differs")
   }
   source,src,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
   if !ok||src!=ix.base.source{t.Fatal("actual invocation source missing")}
   ident,ok:=ast.Unparen(source.(*ast.CallExpr).Fun).(*ast.Ident)
   if !ok||src.Info.Uses[ident]!=obj{t.Fatal("actual invocation uses wrong checked callable")}
   arg,ok:=ix.producer(call.Inputs[0]);delta,dok:=ix.producer(call.Inputs[1])
   if !ok||!dok||arg.Op!=IRLoad||len(arg.Places)!=1||entry.Places[arg.Places[0]].Symbol!=slots["rows"]||
      delta.Op!=IRConst||delta.Constant==nil{t.Fatal("actual repeated call argument alias/scalar differs")}
   n,ok:=constant.Int64Val(delta.Constant);name:=""
   if mode=="add"{if n==3{name="a"}else if n==4{name="c"}}else{if n==2{name="b"}else if n==3{name="d"}}
   if !ok||name==""||callStores[name].block!=0||callInvocations[name].block!=0{
    t.Fatal("actual distinct target and delta roster differs",mode,n)
   }
   uses:=frame.inputUses[call.Results[0]];if len(uses)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual materialized alias result store missing")}
   save,ok:=frame.instruction(uses[0]);if !ok||save.Op!=IRStore||len(save.Places)!=1||
      entry.Places[save.Places[0]].Symbol!=slots[name]||!ix.dominates(invoke,uses[0]){
    t.Fatal("actual materialized result not stored in its distinct caller alias")
   };callStores[name]=uses[0];callInvocations[name]=invoke
  }
  defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
  for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
   if positions[v].block!=0{t.Fatal("duplicate actual target producer")}
   defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
  }}}
  produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
  writes,returns:=0,0
  for _,block:=range target.Blocks[1:]{
   for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
    at:=typedIRStaticCallablePosition{block.ID,j}
    root,key:=indexed(target,i.Places[0],produce);val,ok:=produce(i.Inputs[0])
    if root!=target.Params[0]||key!=wantedKey||!ok||val.Op!=IRBinary||val.Token!=wantedToken||len(val.Inputs)!=2{
     t.Fatal("actual distinct same-signature slice mutation differs",mode)
    }
    // Compound assignment must read its exact old indexed Place,
    // not a constant or another equal-typed key. Both actual operands
    // precede their arithmetic producer, which precedes this store.
    old,ok:=produce(val.Inputs[0])
    if !ok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||old.Span!=i.Span||val.Span!=i.Span||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[0]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[val.Inputs[1]],positions[i.Inputs[0]])||
       !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){
     t.Fatal("actual retained literal did not update its previous same slice element",mode)
    }
    d,ok:=produce(val.Inputs[1]);if !ok||d.Op!=IRLoad||len(d.Places)!=1||target.Places[d.Places[0]].Symbol!=target.Params[1]{
     t.Fatal("actual distinct arithmetic scalar source differs")
    };writes++
   }}
   if block.Term.Kind==IRReturn{
    returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized slice alias return differs")}
    v,ok:=produce(block.Term.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||target.Places[v.Places[0]].Symbol!=target.Params[0]{
     t.Fatal("actual returned slice is not the sampled input header")
    }
   }
  }
  if writes!=1||returns!=1{t.Fatal("actual target mutation/returned alias roster differs")}
 }
 if targets["add"]==nil||targets["multiply"]==nil||targets["add"]==targets["multiply"]||
    !types.Identical(directFamilySignature(p,targets["add"].Signature),directFamilySignature(p,targets["multiply"].Signature))||
    len(callStores)!=4||len(callInvocations)!=4{t.Fatal("actual two distinct equal-signature target identities missing")}
 chronology:=[]string{"a","b","c","d"}
 for k,name:=range chronology{
  if !ix.dominates(callInvocations[name],callStores[name])||
     k!=0&&!ix.dominates(callStores[chronology[k-1]],callInvocations[name]){
   t.Fatal("actual alias mutating calls/results not in checked order",name)
  }
 }
 snapshots:=map[string]typedIRStaticCallablePosition{};mutations:=map[string]typedIRStaticCallablePosition{};var printAt typedIRStaticCallablePosition
 workers,prints:=0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{workers++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||verifyTypedIRGoInstruction(p,entry,i)!=nil{t.Fatal("actual independent shared worker differs")}
  }
  if i.Op==IRStore&&len(i.Places)==1{
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceSymbol{
    for _,row:=range []struct{dest,src string;key int64}{{"first","a",0},{"second","b",1},{"third","c",0},{"fourth","d",1}}{
     if pl.Symbol!=slots[row.dest]{continue};load,ok:=ix.producer(i.Inputs[0])
     if !ok||load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("actual intermediate alias observation missing",row.dest)}
     id,key:=indexed(entry,load.Places[0],ix.producer)
     if id!=slots[row.src]||key!=row.key||!ix.dominates(callStores[row.src],ix.positions[i.Inputs[0]])||
        !ix.dominates(ix.positions[i.Inputs[0]],at)||snapshots[row.dest].block!=0{t.Fatal("actual intermediate alias sampling differs",row.dest)}
     snapshots[row.dest]=at
    }
   }else if pl.Kind==IRPlaceIndex{
    id,key:=indexed(entry,i.Places[0],ix.producer);name:=""
    if id==slots["a"]&&key==1{name="a"};if id==slots["b"]&&key==0{name="b"}
    if name!=""{
     val,ok:=ix.producer(i.Inputs[0])
     if !ok||val.Op!=IRBinary||val.Token!=token.ADD||len(val.Inputs)!=2||val.Span!=i.Span{t.Fatal("actual caller alias arithmetic missing",name)}
     old,ok:=ix.producer(val.Inputs[0]);delta,dok:=ix.producer(val.Inputs[1])
     if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||old.Span!=i.Span||
        delta.Op!=IRConst||delta.Constant==nil||!ix.dominates(ix.positions[val.Inputs[0]],ix.positions[i.Inputs[0]])||
        !ix.dominates(ix.positions[val.Inputs[1]],ix.positions[i.Inputs[0]])||!ix.dominates(ix.positions[i.Inputs[0]],at){
      t.Fatal("actual caller mutation did not read old same indexed alias",name)
     }
     d,ok:=constant.Int64Val(delta.Constant);want:=int64(1);if name=="b"{want=2}
     if !ok||d!=want||mutations[name].block!=0{t.Fatal("actual distinct caller alias mutation delta differs",name)}
     mutations[name]=at
    }
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at
   if len(i.Inputs)!=15{t.Fatal("actual entire caller alias/worker observation missing")}
   for k,name:=range []string{"first","second","third","fourth"}{
    v,ok:=ix.producer(i.Inputs[k]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||entry.Places[v.Places[0]].Symbol!=slots[name]{t.Fatal("actual sampled intermediate observation differs")}
   }
   for k,name:=range []string{"a","b","c","d","rows"}{for want:=int64(0);want<2;want++{
    v,ok:=ix.producer(i.Inputs[4+2*k+int(want)]);if !ok||v.Op!=IRLoad||len(v.Places)!=1{t.Fatal("actual final alias observation missing",name)}
    id,key:=indexed(entry,v.Places[0],ix.producer)
    if id!=slots[name]||key!=want||!ix.dominates(mutations["b"],ix.positions[i.Inputs[4+2*k+int(want)]]){t.Fatal("actual final alias root/index/order differs",name)}
   }}
   v,ok:=ix.producer(i.Inputs[14]);if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1||r.value(entry,v.Inputs[0]){t.Fatal("actual independent shared result missing")}
  }
 }}
 // Each new mutation occurs at its actual invocation, not when its
 // alias result is saved. The materialized intermediate snapshots must
 // precede the next invocation itself; a late result store is not a
 // proof of the earlier sample.
 if workers!=1||prints!=1||len(snapshots)!=4||len(mutations)!=2||!ix.dominates(snapshots["first"],callInvocations["b"])||
    !ix.dominates(snapshots["second"],callInvocations["c"])||!ix.dominates(snapshots["third"],callInvocations["d"])||
    !ix.dominates(snapshots["fourth"],mutations["a"])||!ix.dominates(mutations["a"],mutations["b"])||!ix.dominates(mutations["b"],printAt){
  t.Fatal("actual ordered independent alias sample/write/observation roster differs")
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual independently ordinary retained literal/shared output marker missing",marker)}
 }
}

// The prior bound-method constructor/source checks stay in their
// original wrapper; both paths consume the same immutable whole-slot
// census without granting either the other constructor's authority.
func TestTypedIRRetainedLiteralAndOriginalBoundMethodSlotCustody(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Counter struct{ Rows []int }
func(c Counter) Add(d int)[]int{c.Rows[0]+=d;return c.Rows}
func worker(out chan any){out<-uint16(5)}
func main(){
 c:=Counter{Rows:[]int{2}};bound:=c.Add
 literal:=func(v []int,d int)[]int{v[0]*=d;return v}
 out:=make(chan any,1);go worker(out)
 a:=bound(3);b:=literal(a,2);println(a[0],b[0],c.Rows[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual checked owner missing")}
 ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p));if frame==nil{t.Fatal("actual independent slot census missing")}
 methods:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRMethodRef{
  methods++;at:=typedIRStaticCallablePosition{block.ID,j}
  target,sites,ok:=frame.prove(i,at)
  common,good:=frame.proveLocalCallable(i,at,typedIRRetainedBoundMethodConstructor,nil)
  if !ok||!good||common==nil||target==nil||target!=common.target||!slices.Equal(sites,common.sites)||
     target.Decl==nil||target.Decl.Name.Name!="Add"||target.Receiver==0||target.Closure!=0{
   t.Fatal("original exact method-specific slot authority lost")
  }
 }}}
 if methods!=1{t.Fatal("actual retained bound method missing")}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b);if !ok||closures==nil||len(closures.retained)!=1{t.Fatal("actual independent retained literal missing")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(edges)!=2||len(targets)!=1{t.Fatal("original actual retained method effect roster changed")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil{t.Fatal("actual independent ordinary bound/literal slot composition missing",err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}

func TestTypedIRRetainedCapturefreeLiteralBoundaries(t *testing.T){
 rows:=[]struct{name,source string;sourceCertified bool}{
  {"copy",`package main
func worker(out chan any){out<-uint16(5)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};g:=f;out:=make(chan any,1);go worker(out);println(g(rows)[0],(<-out).(uint16))}
`,true},
  {"rebind",`package main
func worker(out chan any){out<-uint16(5)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{return v};f=func(v []int)[]int{v[0]++;return v};out:=make(chan any,1);go worker(out);println(f(rows)[0],(<-out).(uint16))}
`,false},
  {"escape-formal",`package main
func worker(out chan any){out<-uint16(5)}
func apply(f func([]int)[]int,v []int)[]int{return f(v)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};out:=make(chan any,1);go worker(out);println(apply(f,rows)[0],(<-out).(uint16))}
`,true},
  {"capturing-retained",`package main
func worker(out chan any){out<-uint16(5)}
func main(){rows:=[]int{2};f:=func()[]int{rows[0]++;return rows};out:=make(chan any,1);go worker(out);println(f()[0],(<-out).(uint16))}
`,false},
  {"retained-true-void",`package main
func worker(out chan any){out<-uint16(5)}
func main(){rows:=[]int{2};f:=func(v []int){v[0]++};out:=make(chan any,1);go worker(out);f(rows);println(rows[0],(<-out).(uint16))}
`,false},
  {"retained-discarded-result",`package main
func worker(out chan any){out<-uint16(5)}
func main(){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};out:=make(chan any,1);go worker(out);f(rows);println(rows[0],(<-out).(uint16))}
`,false},
  {"worker-retained-stays-separate",`package main
func worker(out chan any){rows:=[]int{2};f:=func(v []int)[]int{v[0]++;return v};out<-uint16(f(rows)[0])}
func main(){m:=map[int]int{1:4};out:=make(chan any,1);go worker(out);m[1]++;println(m[1],(<-out).(uint16))}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if ok!=row.sourceCertified||ok&&(got==nil||len(got.retained)!=1)||!ok&&got!=nil{
   t.Fatal("actual independent retained source boundary differs",ok)
  }
  if row.name=="escape-formal"{
   // Preserve this original legal source as a positive for the
   // newly checked singleton direct private literal formal.
   entry:=p.Function(p.Entry);region:=prepareTypedIRParentRegion(p,q,true)
   if got==nil||len(got.retained)!=1||entry==nil||region==nil{t.Fatal("actual formerly refused direct retained literal formal region missing")}
   for target,receipt:=range got.retained{
    if receipt==nil||receipt.method||receipt.owner!=entry||receipt.target!=target||
       len(receipt.storage)!=1||len(receipt.calls)!=0||receipt.transfer==nil||
       !region.slot(entry,receipt.slot)||!region.owns(target){t.Fatal("actual independently retained singleton literal custody differs")}
    edge:=receipt.transfer
    if edge.helper==nil||edge.argument!=0||len(edge.helper.Params)!=2||edge.formal!=edge.helper.Params[0]||
       edge.graph==nil||len(edge.graph.calls)!=1||!region.owns(edge.helper){t.Fatal("actual independent direct helper literal ABI/terminal differs")}
   }
   plan,e:=prepareTypedIRSharedPointers(p,q)
   if e!=nil||plan==nil||plan.region==nil{t.Fatal("actual direct retained literal formal ordinary/shared carrier differs",e)}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
   return
  }
  if row.name=="copy"{
   if got==nil||len(got.retained)!=1{t.Fatal("actual formerly refused copied literal graph missing")}
   region:=prepareTypedIRParentRegion(p,q,true);if region==nil{t.Fatal("actual copied literal lost ordinary ownership")}
   entry:=p.Function(p.Entry)
   for target,receipt:=range got.retained{
    if target==nil||receipt==nil||receipt.owner!=entry||receipt.target!=target||!region.owns(target)||
       len(receipt.storage)!=2||len(receipt.calls)!=1||len(receipt.loads)!=1||receipt.storage[0].from!=0||
       receipt.storage[1].from!=receipt.storage[0].slot||p.Symbols[receipt.storage[0].slot].Object.Name()!="f"||
       p.Symbols[receipt.storage[1].slot].Object.Name()!="g"||!region.slot(entry,receipt.storage[0].slot)||!region.slot(entry,receipt.storage[1].slot){
     t.Fatal("actual formerly refused copied literal origin or destination ordinary storage differs")
    }
    at:=receipt.loads[0];load:=entry.Blocks[at.block].Instrs[at.index]
    if load.Op!=IRLoad||len(load.Places)!=1||entry.Places[load.Places[0]].Symbol!=receipt.storage[1].slot{
     t.Fatal("actual formerly refused copied literal did not invoke its destination")
    }
   }
   plan,e:=prepareTypedIRSharedPointers(p,q)
   if e!=nil||plan==nil||plan.region==nil{t.Fatal("actual formerly refused copied literal mixed ordinary carrier differs",e)}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
   return
  }
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved or worker-retained callable gained ordinary parent region")}
  plan,_:=prepareTypedIRSharedPointers(p,q);if plan!=nil&&plan.region!=nil{t.Fatal("unproved or worker callable gained mixed ordinary carrier")}
 })}
}
