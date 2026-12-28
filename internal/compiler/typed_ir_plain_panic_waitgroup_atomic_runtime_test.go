package compiler

import(
 "go/types"
 "strings"
 "testing"
)

// The conditional fatal branch belongs to a real by-value worker.
// The parent cannot finish Wait if that worker vanishes without the
// language-level process exit; the normal variant separately observes
// the copied worker value after the actual atomic signal.
const typedIRPlainPanicWaitGroupAtomicSource=`package main
import("sync";"sync/atomic")
var group sync.WaitGroup
var ready int32
type Sample struct{N,Other int32}
func(s Sample) worker(out chan int32){
 for atomic.LoadInt32(&ready)==0{}
 n:=atomic.LoadInt32(&s.N)
 if n<0{panic(n)}
 out<-n+atomic.LoadInt32(&s.Other)
 group.Done()
}
func dispatch(out chan int32,n int32){
 s:=Sample{n,4}
 go s.worker(out)
 atomic.StoreInt32(&s.N,99)
 atomic.StoreInt32(&ready,1)
}
func main(){
 out:=make(chan int32,1)
 group.Add(1)
 dispatch(out,-17)
 group.Wait()
 println(<-out)
}
`
func TestTypedIRPlainPanicWaitGroupAtomicWorkerProduction(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source,want string;fatal bool}{
  {"fatal",typedIRPlainPanicWaitGroupAtomicSource,"panic: -17\n",true},
  {"normal",strings.Replace(typedIRPlainPanicWaitGroupAtomicSource,"dispatch(out,-17)","dispatch(out,3)",1),"7\n",false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked atomic/WaitGroup worker source",e)}
  worker:=readableStraightActualFunction(t,p,"worker")
  dispatch:=readableStraightActualFunction(t,p,"dispatch")
  owner:=p.SourcePackage(worker.Package)
  if owner==nil||owner.Type==nil{t.Fatal("different checked compound source owner")}
  group,atomics:=stock.waitGroup,stock.atomics
  if group==nil||atomics==nil||atomics.int32Plan==nil||!group.workers[worker]{t.Fatal("missing actual compound worker receipt")}
  check:=func()bool{
   a,b,ok:=typedIRPlainPanicWaitGroupAtomicLeaves(p,q,owner.Type)
   return ok&&a==group.stock&&b==atomics.stock
  }
  if !check()||typedIRPlainStringPanicScope(p,q,worker)!=nil{t.Fatal("actual callback-free compound no-unwind proof")}
  // A same-path newly forged source package cannot own a receipt.
  if _,_,ok:=typedIRPlainPanicWaitGroupAtomicLeaves(p,q,types.NewPackage(owner.Type.Path(),owner.Type.Name()));ok{
   t.Fatal("forged source package acquired actual compound receipts")
  }
  oldRoot:=group.root;group.root=0
  stale:=check();group.root=oldRoot
  if stale||!check(){t.Fatal("stale checked WaitGroup root acquired no-unwind proof")}
  oldPlan:=atomics.int32Plan;atomics.int32Plan=nil
  stale=check();atomics.int32Plan=oldPlan
  if stale||!check(){t.Fatal("missing checked int32 receipt acquired no-unwind proof")}
  var globalLoad,globalStore typedIRRecoverSite
  for site,physical:=range oldPlan.calls{
   if !physical.global{continue}
   fn:=p.Symbols[physical.op.Symbol].Object
   if fn.Name()=="LoadInt32"{globalLoad=site}else if fn.Name()=="StoreInt32"{globalStore=site}
  }
  if globalLoad.owner!=worker||globalStore.owner!=dispatch{t.Fatal("different exact atomic worker/parent source census")}
  load:=&worker.Blocks[globalLoad.block].Instrs[globalLoad.index]
  previous:=load.Span
  load.Span=dispatch.Blocks[globalStore.block].Instrs[globalStore.index].Span
  ordinary:=verifyTypedIR(p);stale=check()
  load.Span=previous
  if ordinary!=nil||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied atomic source stamp not refused/restored",ordinary)}
  launches,panics:=0,0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRGoMethod{if f!=dispatch||op.Symbol!=worker.Symbol{t.Fatal("different actual value receiver worker launch")};launches++}
   if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("panic"){
    if f!=worker||op.Op!=IRCall||len(op.Inputs)!=1||!types.Identical(p.Types[f.Values[op.Inputs[0]].Type].Go,types.Typ[types.Int32]){
     t.Fatal("different actual direct int32 panic operand")
    }
    panics++
   }
  }}}
  if launches!=1||panics!=1{t.Fatal("different actual fatal worker roster",launches,panics)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual compound panic source emission",e)}
  body,launch:=readableStraightFunctionText(t,p,worker),readableStraightFunctionText(t,p,dispatch)
  if strings.Count(body,"std::process::exit(2)")!=1||strings.Count(body,"std::sync::atomic::Ordering::SeqCst")!=1||
      strings.Count(launch,"std::thread::spawn(move ||")!=1||strings.Count(launch,"std::sync::atomic::Ordering::SeqCst")!=1{
   t.Fatal("different actual direct worker fatal/atomic/generated spawn markers")
  }
  if row.fatal{
   want:=row.want
   typedIRNumericProductionParityCheckedSourceMode(t,"example.test/atomic-waitgroup-worker-fatal",row.source,nil,1,"",&want,true,
    typedIRNumericFatalObservation{markers:[]string{"std::sync::atomic::Ordering::SeqCst","crate::typed_ir_runtime::write_bytes(&go_panic_message)"},workerLaunches:1})
  }else{
   typedIRNumericProductionParityExactSourceFirst(t,"example.test/atomic-waitgroup-worker-normal",func(*testing.T)string{return row.source},"",row.want)
  }
 })}
 // Real source with active defer/recover cannot borrow the callback-
 // free stock leaves. The existing ordinary atomic source proof may
 // refuse before the panic scope itself; neither path grants unwind.
 for _,row:=range []struct{name,prefix string}{
  {"active-defer","defer noop()"},
  {"recover","_ = recover()"},
 }{t.Run(row.name,func(t *testing.T){
  source:=strings.Replace(typedIRPlainPanicWaitGroupAtomicSource,"func(s Sample) worker(out chan int32){","func noop(){}\nfunc(s Sample) worker(out chan int32){\n"+row.prefix,1)
  p:=readableStraightActualSource(t,source)
  q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e==nil&&q!=nil{e=emitTypedIR(p,q)}
  if e==nil{t.Fatal("compound native receipts obtained unmodeled unwind permission")}
 })}
}
