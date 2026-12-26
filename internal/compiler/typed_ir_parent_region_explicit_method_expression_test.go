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
 "strings"
 "testing"
)

// One fresh maintained positive fixture is deliberately authored and
// authenticated at the source gate. Future first app parity of this
// exact new fixture is separately qualified; no historical example is
// used here. Both concrete value and pointer expressions are present.
func TestTypedIRDirectExplicitMethodExpressionParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-direct-method-expression-parity","main.go"))
 if e!=nil||len(raw)!=934||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="1184d58bdeb6aa3666ae09394c931e8988b3b5dd"{
  t.Fatal("different planned fresh explicit method-expression source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry frame absent")}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=10||len(targets)!=2{t.Fatal("actual five explicit direct method expression effects and two targets missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary explicit receiver/shared worker plan missing",e)}
 r:=plan.region
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 indices:=map[*IRFunction]*typedIRStaticCallableIndex{};frames:=map[*IRFunction]*typedIRRetainedMethodFrame{}
 for _,f:=range p.Functions{ix:=newTypedIRStaticCallableIndex(b,f,files);indices[f]=ix;frames[f]=newTypedIRRetainedMethodFrame(ix,census)}
 index,frame:=indices[entry],frames[entry]
 if index==nil||frame==nil{t.Fatal("actual entry checked source/physical census missing")}
 source:=index.base.source
 slotByName:=func(f *IRFunction,name string)IRSymbolID{
  var slot IRSymbolID
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{
   if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()==name{
    if slot!=0{t.Fatal("ambiguous actual source slot",name)};slot=id
   }
  }}
  if slot==0{t.Fatal("actual source slot missing",name)}
  return slot
 }
 var rootOfPlace func(*IRFunction,IRPlaceID,map[IRPlaceID]bool)IRSymbolID
 rootOfPlace=func(f *IRFunction,id IRPlaceID,seen map[IRPlaceID]bool)IRSymbolID{
  if id==0||int(id)>=len(f.Places)||seen[id]{return 0};seen[id]=true
  pl:=f.Places[id];if pl.ID!=id{return 0}
  if pl.Kind==IRPlaceSymbol{
   if pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0};return pl.Symbol
  }
  if pl.Kind!=IRPlaceIndex&&pl.Kind!=IRPlaceField&&pl.Kind!=IRPlaceDeref{return 0}
  var root IRSymbolID
  if pl.Parent!=0{root=rootOfPlace(f,pl.Parent,seen);if root==0{return 0}}
  if pl.Base!=0{
   ix:=indices[f];if ix==nil{return 0}
   producer,ok:=ix.producer(pl.Base)
   if !ok||producer.Op!=IRLoad&&producer.Op!=IRAddress||len(producer.Places)!=1{return 0}
   base:=rootOfPlace(f,producer.Places[0],seen)
   if base==0||root!=0&&root!=base{return 0};root=base
  }
  return root
 }
 root:=func(f *IRFunction,id IRPlaceID)IRSymbolID{return rootOfPlace(f,id,map[IRPlaceID]bool{})}
 resultStore:=func(call IRInstr,pos typedIRStaticCallablePosition,slot IRSymbolID)typedIRStaticCallablePosition{
  if len(call.Results)!=1{t.Fatal("actual explicit call result missing")}
  v:=call.Results[0];uses:=frame.inputUses[v];decls:=frame.declarations[p.Symbols[slot].Object]
  if len(decls)!=1||len(uses)!=1||frame.nonInput[v]||index.positions[v]!=pos{t.Fatal("actual explicit call result slot use differs")}
  store,ok:=frame.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||len(store.Inputs)!=1||store.Inputs[0]!=v||root(entry,store.Places[0])!=slot||
     store.Span!=p.SpanNode(decls[0])||!frame.dominates(pos,uses[0]){t.Fatal("actual explicit call result did not initialize its checked local")}
  return uses[0]
 }
 calls:=map[string]typedIRStaticCallablePosition{}
 resultSlots:=map[string]typedIRStaticCallablePosition{}
 receiverPositions:=map[string]typedIRStaticCallablePosition{}
 methodTargets:=map[string]*IRFunction{}
 explicit,discarded,computed,pointers,values,spawns:=0,0,0,0,0,0
 ledger,buffer:=slotByName(entry,"ledger"),slotByName(entry,"buf")
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRGo{
   spawns++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i){
    t.Fatal("actual independent shared worker split lost")
   }
  }
  if i.Op!=IRCall||i.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,i,index)
  if !ok||edge==nil||edge.target==nil||edge.target.Decl==nil||edge.invocation!=pos{t.Fatal("actual explicit-direct checked receipt missing")}
  ctor,ok:=frame.instruction(edge.constructor)
  formation:=typedIRParentRegionSite{entry,edge.constructor.block,edge.constructor.index}
  invocation:=typedIRParentRegionSite{entry,block.ID,j}
  target:=edge.target
  if !ok||ctor.Op!=IRMethodRef||ctor.Receiver!=IRReceiverExplicit||len(ctor.Inputs)!=0||
     len(ctor.Results)!=1||ctor.Results[0]!=i.Callee||edges[formation]!=target||edges[invocation]!=target||!targets[target]||
     !r.owns(target)||!r.at(entry,formation.b,formation.j,ctor)||!r.at(entry,invocation.b,invocation.j,i)||
     !r.value(entry,i.Callee)||!r.value(entry,i.Inputs[0]){
   t.Fatal("actual receiver-less constructor, explicit first argument and independently ordinary effects differ")
  }
  explicit++
  name:=target.Decl.Name.Name
  if old:=methodTargets[name];old!=nil&&old!=target{t.Fatal("actual same concrete expression target changed")}
  methodTargets[name]=target
  // The actual explicit argument is evaluated after forming the
  // receiver-less callable, whether loaded, addressed or computed.
  receiver:=i.Inputs[0];producer,ok:=index.producer(receiver)
  argPos:=index.positions[receiver]
  if !ok||!frame.dominates(edge.constructor,argPos)||!frame.dominates(argPos,pos){t.Fatal("actual explicit receiver evaluation order changed")}
  arg:=ast.Unparen(edge.source.Args[0])
  var key string
  switch name{
  case "Adjust":
   switch x:=arg.(type){
   case *ast.Ident:
    if source.Info.Uses[x]!=p.Symbols[ledger].Object||producer.Op!=IRLoad||len(producer.Places)!=1||root(entry,producer.Places[0])!=ledger{
     t.Fatal("actual explicit value receiver load no longer samples original source local")
    }
    values++
    if len(i.Results)==0{discarded++;key="discard"
    }else{key="first"}
   case *ast.CallExpr:
    if producer.Op!=IRCall||len(producer.Results)!=1{t.Fatal("actual explicitly computed receiver source missing")}
    helper,ok:=typedIRRegionDirectTarget(b,entry,producer)
    if !ok||helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="prepared"||
       !r.owns(helper)||!r.at(entry,argPos.block,argPos.index,producer){t.Fatal("actual computed receiver helper not independently ordinary")}
    computed++;key="computed"
   default:t.Fatal("unexpected checked explicit value receiver")
   }
  case "Shift":
   addr,ok:=arg.(*ast.UnaryExpr)
   if !ok||addr.Op!=token.AND||producer.Op!=IRAddress||len(producer.Places)!=1||root(entry,producer.Places[0])!=buffer{
    t.Fatal("actual explicit pointer receiver address source differs")
   }
   id,ok:=ast.Unparen(addr.X).(*ast.Ident)
   if !ok||source.Info.Uses[id]!=p.Symbols[buffer].Object||!r.place(entry,producer.Places[0]){
    t.Fatal("actual explicit pointer receiver not same original checked buffer")
   }
   pointers++
   if len(i.Results)!=1{t.Fatal("actual reference-return from explicit pointer call missing")}
   for _,n:=range []string{"left","right"}{
    slot:=slotByName(entry,n)
    uses:=frame.inputUses[i.Results[0]]
    if len(uses)==1{store,_:=frame.instruction(uses[0]);if len(store.Places)==1&&root(entry,store.Places[0])==slot{key=n}}
   }
  default:t.Fatal("unexpected actual explicit expression target",name)
  }
  if key==""||calls[key].block!=0{t.Fatal("actual distinct explicit call/source result identity differs")}
  calls[key]=pos;receiverPositions[key]=argPos
  if key!="discard"{resultSlots[key]=resultStore(i,pos,slotByName(entry,key))}
 }}
 if explicit!=5||values!=2||discarded!=1||computed!=1||pointers!=2||spawns!=1||len(methodTargets)!=2||len(resultSlots)!=4{
  t.Fatal("actual complete mixed explicit value/pointer/computed/discarded call roster differs")
 }
 // Source and physical Bias replacement occurs after first value call
 // and before the next explicit receiver argument is evaluated.
 var bias,mutateLeft,mutateRight,printed typedIRStaticCallablePosition
 var print IRInstr;biasStores,leftStores,rightStores,prints:=0,0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1{
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceField&&root(entry,pl.ID)==ledger&&len(pl.Field)==1&&pl.Field[0]==1{biasStores++;bias=pos}
   if pl.Kind==IRPlaceIndex&&root(entry,pl.ID)==slotByName(entry,"left"){leftStores++;mutateLeft=pos}
   if pl.Kind==IRPlaceIndex&&root(entry,pl.ID)==slotByName(entry,"right"){rightStores++;mutateRight=pos}
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){prints++;print=i;printed=pos}
 }}
 if biasStores!=1||leftStores!=1||rightStores!=1||prints!=1||len(print.Inputs)!=11||
    !frame.dominates(resultSlots["first"],bias)||!frame.dominates(bias,receiverPositions["discard"])||
    !frame.dominates(calls["discard"],receiverPositions["computed"])||
    !frame.dominates(resultSlots["left"],mutateLeft)||!frame.dominates(mutateLeft,receiverPositions["right"])||
    !frame.dominates(resultSlots["right"],mutateRight)||!frame.dominates(mutateRight,printed){
  t.Fatal("actual explicit receiver evaluation/alias mutation observation order differs")
 }
 // The exact original Shift target reads index zero as part of the
 // value written into index one; the second call therefore depends on
 // the returned first slice's mutation, not merely its final alias.
 shift:=methodTargets["Shift"];sx,sf:=indices[shift],frames[shift]
 if sx==nil||sf==nil{t.Fatal("actual reference-return target frame missing")}
 var update *ast.AssignStmt;updates:=0
 ast.Inspect(shift.Body,func(n ast.Node)bool{a,ok:=n.(*ast.AssignStmt);if ok&&a.Tok==token.ADD_ASSIGN{updates++;update=a};return true})
 if updates!=1||update==nil||len(update.Lhs)!=1||len(update.Rhs)!=1{t.Fatal("actual Shift dependent compound update missing")}
 rhs,ok:=ast.Unparen(update.Rhs[0]).(*ast.BinaryExpr)
 if !ok||rhs.Op!=token.ADD{t.Fatal("actual explicit pointer target RHS arithmetic missing")}
 var updateIR IRInstr;var at typedIRStaticCallablePosition;stores:=0
 for _,block:=range shift.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore&&i.Span==p.SpanNode(update)&&len(i.Places)==1&&len(i.Inputs)==1{stores++;updateIR=i;at=typedIRStaticCallablePosition{block.ID,j}}
 }}
 checkIndex:=func(f *IRFunction,id IRPlaceID,want int64){
  pl:=f.Places[id];if pl.Kind!=IRPlaceIndex{t.Fatal("actual physical index place differs")}
  op,ok:=indices[f].producer(pl.Index);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual physical constant index producer missing")}
  n,ok:=constant.Int64Val(op.Constant);if !ok||n!=want{t.Fatal("actual physical index constant differs")}
 }
 if stores!=1||root(shift,updateIR.Places[0])!=shift.Receiver{t.Fatal("actual Shift update root missing")}
 checkIndex(shift,updateIR.Places[0],1)
 total,ok:=sx.producer(updateIR.Inputs[0])
 if !ok||total.Op!=IRBinary||total.Token!=token.ADD||len(total.Inputs)!=2||!sf.dominates(sx.positions[updateIR.Inputs[0]],at){t.Fatal("actual Shift compound addition/store missing")}
 old,ok:=sx.producer(total.Inputs[0])
 if !ok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=updateIR.Places[0]{t.Fatal("actual Shift original index-one load missing")}
 inner,ok:=sx.producer(total.Inputs[1])
 if !ok||inner.Op!=IRBinary||inner.Token!=token.ADD||len(inner.Inputs)!=2||inner.Span!=p.SpanNode(rhs)||
    !sf.dominates(sx.positions[total.Inputs[1]],sx.positions[updateIR.Inputs[0]]){t.Fatal("actual Shift RHS sum does not feed store")}
 zero,ok:=sx.producer(inner.Inputs[1])
 if !ok||zero.Op!=IRLoad||len(zero.Places)!=1||zero.Span!=p.SpanNode(rhs.Y)||root(shift,zero.Places[0])!=shift.Receiver||
    !sf.dominates(sx.positions[inner.Inputs[1]],sx.positions[total.Inputs[1]]){t.Fatal("actual Shift receiver index-zero load not used by second invocation")}
 checkIndex(shift,zero.Places[0],0)
 // Exact caller observations of original backing and both returned
 // aliases; the runtime fixture itself is not executed in this gate.
 observations:=[]struct{name string;kind IROp;place IRPlaceKind;index int}{
  {"first",IRLoad,IRPlaceSymbol,-1},{"computed",IRLoad,IRPlaceSymbol,-1},
  {"rows",IRMapLookup,IRPlaceIndex,1},{"ledger",IRLoad,IRPlaceField,-1},
  {"data",IRLoad,IRPlaceIndex,0},{"data",IRLoad,IRPlaceIndex,1},
  {"left",IRLoad,IRPlaceIndex,0},{"left",IRLoad,IRPlaceIndex,1},
  {"right",IRLoad,IRPlaceIndex,0},{"right",IRLoad,IRPlaceIndex,1},
 }
 expr,owner,_,ok:=index.base.sourceLookup(print.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||owner!=source||len(expr.(*ast.CallExpr).Args)!=11{t.Fatal("actual printed source roster missing")}
 args:=expr.(*ast.CallExpr).Args
 for j,row:=range observations{
  op,ok:=index.producer(print.Inputs[j])
  if !ok||op.Op!=row.kind||len(op.Places)!=1||op.Span!=p.SpanNode(args[j])||
     entry.Places[op.Places[0]].Kind!=row.place||root(entry,op.Places[0])!=slotByName(entry,row.name)||!r.place(entry,op.Places[0]){
   t.Fatal("actual checked caller storage print observation differs",j,row.name)
  }
  if row.index>=0{checkIndex(entry,op.Places[0],int64(row.index))}
  if row.name=="ledger"{pl:=entry.Places[op.Places[0]];if len(pl.Field)!=1||pl.Field[0]!=1{t.Fatal("actual printed Bias field differs")}}
 }
 assertion,ok:=index.producer(print.Inputs[10])
 if !ok||assertion.Op!=IRTypeAssert||len(assertion.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,entry,print.Inputs[10]),types.Typ[types.Uint16]){
  t.Fatal("actual shared receive observation missing")
 }
 recv,ok:=index.producer(assertion.Inputs[0])
 if !ok||recv.Op!=IRChanRecv||r.value(entry,assertion.Inputs[0]){t.Fatal("actual independent receive carrier escaped shared proof")}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_shared_empty_interface::SharedInterface","crate::go_memory::Slice<","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual explicit ordinary/shared emission marker missing "+marker)}
 }
}

// Adjacent valid Go sources must not borrow the new explicit-direct
// receipt for promotion, receiver adaptation, stored/forwarded callable,
// or actual worker invocation.
func TestTypedIRDirectExplicitMethodExpressionBoundaries(t *testing.T){
 rows:=[]struct{name,source string;expressions int;worker bool}{
  {"promoted-explicit-method-expression-held",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
type Outer struct{ Ledger }
func worker(out chan any){out<-uint16(8)}
func main(){o:=Outer{Ledger{Rows:map[int]int{1:2}}};out:=make(chan any,1);go worker(out);println(Outer.Add(o,2),(<-out).(uint16))}
`,1,false},
  {"explicit-implicit-pointer-to-value-adaptation-held",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func worker(out chan any){out<-uint16(8)}
func main(){l:=Ledger{Rows:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println((*Ledger).Add(&l,2),(<-out).(uint16))}
`,1,false},
  {"stored-method-expression-held",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func worker(out chan any){out<-uint16(8)}
func main(){l:=Ledger{Rows:map[int]int{1:2}};apply:=Ledger.Add;out:=make(chan any,1);go worker(out);println(apply(l,2),(<-out).(uint16))}
`,1,false},
  {"forwarded-expression-argument-held",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func apply(action func(Ledger,int)int,l Ledger)int{return action(l,2)}
func worker(out chan any){out<-uint16(8)}
func main(){l:=Ledger{Rows:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(Ledger.Add,l),(<-out).(uint16))}
`,1,false},
  {"same-method-expression-target-actually-in-worker-held",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
func worker(out chan any){l:=Ledger{Rows:map[int]int{1:3}};out<-uint16(Ledger.Add(l,2))}
func main(){l:=Ledger{Rows:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(Ledger.Add(l,2),(<-out).(uint16))}
`,2,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  files:=newTypedIRRecursiveMethodFileIndex(p)
  constructors,proved:=0,0
  var target *IRFunction
  for _,f:=range p.Functions{
   index:=newTypedIRStaticCallableIndex(b,f,files)
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op==IRMethodRef&&i.Receiver==IRReceiverExplicit{constructors++}
    if i.Op==IRCall&&i.Callee!=0{
     edge,ok:=typedIRRegionImmediateExplicitMethod(b,f,i,index)
     if ok{
      proved++
      if edge==nil||edge.target==nil||!row.worker||target!=nil&&target!=edge.target{t.Fatal("unexpected explicit direct method authority")}
      target=edge.target
     }else if edge!=nil{t.Fatal("unproved explicit direct receipt returned partial authority")}
    }
   }}
  }
  if constructors!=row.expressions||row.worker&&proved!=2||!row.worker&&proved!=0{t.Fatal("actual adjacent expression proof/physical roster differs")}
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if row.worker{
   if !ok||len(edges)!=4||len(targets)!=1||!targets[target]{t.Fatal("actual worker-visible method target receipt missing before ownership cut")}
  }else if ok||edges!=nil||targets!=nil{t.Fatal("unproved expression gained ordinary effect authority")}
  if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("unproved or worker-visible explicit expression gained partial ordinary region")}
  plan,_:=prepareTypedIRSharedPointers(p,q)
  if plan!=nil&&plan.region!=nil{t.Fatal("actual unsupported explicit form gained a mixed ordinary carrier")}
 })}
}
