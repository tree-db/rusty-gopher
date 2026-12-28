package compiler

import(
 "go/types"
 "strings"
 "testing"
)

// A real worker, not main, takes the fatal string panic. The parent
// has no alternative path past its receive if that worker disappears.
// The normal variant independently observes the sampled worker value.
func TestTypedIRPlainPanicCanonicalSchedulerProduction(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "runtime"
func worker(c chan int,n int){
 runtime.Gosched()
 if n<0{panic("worker stopped")}
 c<-n+1
}
func main(){
 c:=make(chan int)
 go worker(c,-3)
 runtime.Gosched()
 println(<-c)
}
`
 for _,row:=range []struct{name,source,want string;fatal bool}{
  {"fatal",source,"panic: worker stopped\n",true},
  {"normal",strings.Replace(source,"worker(c,-3)","worker(c,3)",1),"4\n",false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual canonical scheduler source",e)}
  worker:=readableStraightActualFunction(t,p,"worker")
  entry:=readableStraightActualFunction(t,p,"main")
  owner:=p.SourcePackage(worker.Package)
  if owner==nil||owner.Type==nil||len(owner.Type.Imports())!=1{t.Fatal("different actual scheduler source owner")}
  imported:=owner.Type.Imports()[0]
  if !typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,imported)||
      typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,types.NewPackage("runtime","runtime")){
   t.Fatal("different actual scheduler leaf")
  }
  if e=typedIRPlainStringPanicScope(p,q,worker);e!=nil{t.Fatal("actual ordinary scheduler no-unwind scope",e)}
  provider:=stock.runtimeTarget
  var workerScheduler,entryScheduler *IRInstr
  launches,panics:=0,0
  for _,f:=range []*IRFunction{worker,entry}{for _,b:=range f.Blocks[1:]{for index:=range b.Instrs{
   op:=&b.Instrs[index]
   if provider.schedulerSymbol(op.Symbol){
    if provider.checkSchedulerCall(f,*op)!=nil{t.Fatal("unproved actual direct scheduler call")}
    if f==worker{if workerScheduler!=nil{t.Fatal("duplicate worker scheduler")};workerScheduler=op}else{
     if entryScheduler!=nil{t.Fatal("duplicate entry scheduler")};entryScheduler=op}
   }
   if op.Op==IRGo{if f!=entry||op.Symbol!=worker.Symbol{t.Fatal("different actual direct worker")};launches++}
   if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("panic"){
    if f!=worker||op.Op!=IRCall{t.Fatal("different actual fatal worker owner")};panics++
   }
  }}}
  if workerScheduler==nil||entryScheduler==nil||launches!=1||panics!=1{t.Fatal("different actual scheduler/worker/panic roster",launches,panics)}
  oldSpan:=workerScheduler.Span
  workerScheduler.Span=entryScheduler.Span
  ordinary:=verifyTypedIR(p);unsafe:=typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,imported)
  workerScheduler.Span=oldSpan
  if ordinary!=nil||unsafe||verifyTypedIR(p)!=nil||!typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,imported){
   t.Fatal("different actual copied scheduler source stamp rejection/restoration",ordinary,unsafe)
  }
  receipt:=provider.owners[owner.Type]
  stale:=receipt;stale.gosched++
  provider.owners[owner.Type]=stale
  unsafe=typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,imported)
  provider.owners[owner.Type]=receipt
  if unsafe||!typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,imported){t.Fatal("different actual stale scheduler owner rejection/restoration")}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual scheduler panic source emission",e)}
  body,mainBody:=readableStraightFunctionText(t,p,worker),readableStraightFunctionText(t,p,entry)
  if strings.Count(body,"std::thread::yield_now();")!=1||strings.Count(body,"std::process::exit(2)")!=1||
      strings.Count(mainBody,"std::thread::yield_now();")!=1||strings.Count(mainBody,"std::thread::spawn(move ||")!=1{
   t.Fatal("different actual worker fatal/scheduler source markers")
  }
  if row.fatal{
   want:=row.want
   typedIRNumericProductionParityCheckedSourceMode(t,"example.test/scheduler-worker-fatal",row.source,nil,1,"",&want,true,
    typedIRNumericFatalObservation{markers:[]string{"std::thread::yield_now();","crate::typed_ir_runtime::write_bytes(&go_panic_message)"},workerLaunches:1})
  }else{
   typedIRNumericProductionParityExactSourceFirst(t,"example.test/scheduler-worker-normal",func(t *testing.T)string{return row.source},"",row.want)
  }
 })}
 // An actual current/ancestor defer may need to observe panic. No
 // scheduler receipt substitutes for that separate unwind proof.
 active:=strings.Replace(strings.Replace(source,"func worker(c chan int,n int){","func done(){}\nfunc worker(c chan int,n int){\n defer done()",1),"worker(c,-3)","worker(c,-4)",1)
 p:=readableStraightActualSource(t,active)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent active-defer source",e)}
 worker:=readableStraightActualFunction(t,p,"worker")
 owner:=p.SourcePackage(worker.Package)
 if owner==nil||len(owner.Type.Imports())!=1||!typedIRPlainPanicSchedulerLeaf(p,q,owner.Type,owner.Type.Imports()[0]){
  t.Fatal("actual scheduler leaf absent from active-defer control")
 }
 if e=typedIRPlainStringPanicScope(p,q,worker);e==nil||!strings.Contains(e.Error(),"deferred registration requires the unwind owner"){
  t.Fatal("scheduler obtained active unwind permission",e)
 }
}
