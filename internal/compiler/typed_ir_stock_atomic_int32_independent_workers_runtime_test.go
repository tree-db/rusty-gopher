package compiler

import(
    "bytes"
    "strings"
    "testing"
)

// Independent receiverless workers. Each owns a different private
// record; the only shared scalar is the canonical atomic global.
// Channel completion, not WaitGroup or scheduling order, determines
// the parent observation.
const typedIRAtomicInt32IndependentWorkerSource=`package main
import "sync/atomic"
var ready int32
type Record struct{N,M int32}
func worker(out chan int32,n int32){
 c:=Record{N:n}
 for atomic.LoadInt32(&ready)==0{}
 atomic.StoreInt32(&c.M,n)
 out<-atomic.LoadInt32(&c.N)+atomic.LoadInt32(&c.M)
}
func main(){
 out:=make(chan int32,2)
 go worker(out,3)
 go worker(out,7)
 atomic.StoreInt32(&ready,1)
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`
func TestTypedIRAtomicInt32IndependentWorkersFreshParity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/atomic-int32-independent-workers",func(*testing.T)string{return typedIRAtomicInt32IndependentWorkerSource},"","20 84\n")
}
func TestTypedIRAtomicInt32IndependentWorkersPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRAtomicInt32IndependentWorkerSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual independent int32 worker source",err)}
    if stock.waitGroup!=nil||stock.atomics==nil||stock.atomics.int32Plan==nil||stock.atomics.revalidateInt32Plan()!=nil{t.Fatal("different actual standalone atomic owner")}
    plan:=stock.atomics.int32Plan
    worker:=readableStraightActualFunction(t,p,"worker")
    if len(plan.globals)!=1||len(plan.calls)!=5||len(plan.addresses)!=5{t.Fatal("different actual independent worker int32 site roster")}
    check:=func(owner *preparedTypedIRStock)error{
        return typedIRGoWorkerGraphWithAtomicInt32(p,worker,false,false,stock.bindings,nil,false,nil,nil,nil,owner)
    }
    if check(stock)!=nil{t.Fatal("actual matched standalone atomic worker refused")}
    if check(nil)==nil{t.Fatal("standalone worker escaped checked atomic ownership")}
    copiedStock:=*stock
    if check(&copiedStock)==nil{t.Fatal("different unbound stock transaction acquired worker ownership")}
    var global,field *typedIRAtomicInt32Site
    var fieldKey typedIRRecoverSite
    for site,row:=range plan.calls{
        if site.owner!=worker{continue}
        if row.global{saved:=row;global=&saved}else if field==nil{saved:=row;field=&saved;fieldKey=site}
    }
    if global==nil||field==nil||len(worker.Params)!=2||p.Symbols[worker.Params[1]].Type!=global.root.Type{t.Fatal("missing distinct same-type root/field controls")}
    pid:=global.root.ID;prior:=worker.Places[pid];copied:=prior;copied.Symbol=worker.Params[1]
    worker.Places[pid]=copied
    ordinary:=verifyTypedIR(p);unsafe:=check(stock)
    worker.Places[pid]=prior
    if ordinary!=nil||unsafe==nil||verifyTypedIR(p)!=nil||check(stock)!=nil{t.Fatal("copied same-type alternate atomic root not refused/restored",ordinary,unsafe)}
    pid=field.field.ID;prior=worker.Places[pid];copied=prior;copied.Field=[]int{1-prior.Field[0]}
    worker.Places[pid]=copied
    ordinary=verifyTypedIR(p);unsafe=check(stock);worker.Places[pid]=prior
    if ordinary!=nil||unsafe==nil||verifyTypedIR(p)!=nil||check(stock)!=nil{t.Fatal("copied same-type private atomic field not refused/restored",ordinary,unsafe)}
    op:=&worker.Blocks[fieldKey.block].Instrs[fieldKey.index]
    span:=op.Span;op.Span=global.op.Span
    ordinary=verifyTypedIR(p);unsafe=check(stock);op.Span=span
    if ordinary!=nil||unsafe==nil||verifyTypedIR(p)!=nil||check(stock)!=nil{t.Fatal("copied atomic site stamp not refused/restored",ordinary,unsafe)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual independent atomic worker source emission",err)}
    static,seqcst,launch:=0,0,0
    for path,raw:=range p.Compiler.files{
        if !strings.HasSuffix(path,".rs"){continue}
        static+=bytes.Count(raw,[]byte("std::sync::atomic::AtomicI32::new(0)"))
        seqcst+=bytes.Count(raw,[]byte("std::sync::atomic::Ordering::SeqCst"))
        launch+=bytes.Count(raw,[]byte("std::thread::spawn(move ||"))
    }
    if static!=1||seqcst!=2||launch!=2{t.Fatal("different actual independent worker carrier/launch roster",static,seqcst,launch)}
    for _,row:=range []struct{name,old,replacement string}{
        {"plain-global","atomic.StoreInt32(&ready,1)","ready=1"},
        {"global-escape","atomic.StoreInt32(&ready,1)","ptr:=&ready;atomic.StoreInt32(ptr,1)"},
        {"plain-worker-global","atomic.LoadInt32(&ready)==0","ready==0"},
        {"local-root-escape","atomic.StoreInt32(&c.M,n)","ptr:=&c;atomic.StoreInt32(&ptr.M,n)"},
    }{t.Run(row.name,func(t *testing.T){
        fresh:=strings.Replace(typedIRAtomicInt32IndependentWorkerSource,row.old,row.replacement,1)
        if fresh==typedIRAtomicInt32IndependentWorkerSource{t.Fatal("missing independent adjacent edit")}
        p:=readableStraightActualSource(t,fresh);q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil&&q!=nil{err=emitTypedIR(p,q)}
        if err==nil{t.Fatal("adjacent unproved atomic storage acquired worker ownership")}
    })}
}
