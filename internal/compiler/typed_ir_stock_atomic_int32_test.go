package compiler

import(
    "bytes"
    "strings"
    "testing"
)

// A generic real handoff: the worker owns a by-value copy of the
// source record, parent mutates its independent copy, and the shared
// global is a true cross-thread sequentially consistent signal.
// The WaitGroup counts a launch in a direct receiverless helper,
// and Done follows the worker's actual loop.
const typedIRAtomicInt32WaitGroupSource=`package main
import("sync";"sync/atomic")
var group sync.WaitGroup
var signal int32
var otherSignal int32
type Record struct{N,Other int32}
func (s Record) worker(out chan int32){
 for atomic.LoadInt32(&signal)==0{}
 old:=atomic.LoadInt32(&s.N)
 atomic.StoreInt32(&s.Other,8)
 out<-old+atomic.LoadInt32(&s.Other)
 group.Done()
}
func launch(out chan int32){
 s:=Record{3,5}
 other:=Record{17,19}
 go s.worker(out)
 atomic.StoreInt32(&s.N,99)
 atomic.StoreInt32(&otherSignal,2)
 atomic.StoreInt32(&signal,1)
 println(atomic.LoadInt32(&s.N),atomic.LoadInt32(&s.Other),other.N,atomic.LoadInt32(&otherSignal))
}
func main(){
 out:=make(chan int32,1)
 group.Add(1)
 launch(out)
 group.Wait()
 println(<-out)
}
`
func TestTypedIRAtomicInt32WaitGroupFreshParity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/atomic-int32-waitgroup",func(*testing.T)string{return typedIRAtomicInt32WaitGroupSource},"","99 5 17 2\n11\n")
}
func TestTypedIRAtomicInt32WaitGroupSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRAtomicInt32WaitGroupSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual direct int32 atomic and helper WaitGroup source",err)}
    a,group:=stock.atomics.int32Plan,stock.waitGroup
    if a==nil||group==nil||len(a.globals)!=2||len(a.calls)!=10||len(a.addresses)!=10||len(group.workers)!=1||len(group.spawns)!=1||
        stock.atomics.revalidateInt32Plan()!=nil||group.revalidate(stock)!=nil{t.Fatal("different actual int32 atomic/WaitGroup roster")}
    global,field:=0,0
    for _,site:=range a.calls{if site.global{global++}else{field++}}
    if global!=4||field!=6{t.Fatal("different checked shared/private int32 roster",global,field)}
    var testedGlobal,testedField bool
    for k,row:=range a.calls{
        f:=k.owner
        if row.global&&!testedGlobal{
            var other IRSymbolID
            for root:=range a.globals{if root!=row.root.Symbol{other=root}}
            if other==0||p.Symbols[other].Type!=row.root.Type{t.Fatal("no independent same-type global")}
            pid:=row.root.ID;old:=f.Places[pid];copied:=old;copied.Symbol=other;f.Places[pid]=copied
            ordinary:=verifyTypedIR(p);refusal:=stock.atomics.revalidateInt32Plan();f.Places[pid]=old
            if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||stock.atomics.revalidateInt32Plan()!=nil{t.Fatal("copied global atomic receiver retarget not refused/restored",ordinary,refusal)}
            testedGlobal=true
        }else if !row.global&&!testedField{
            pid:=row.field.ID;old:=f.Places[pid];copied:=old;copied.Field=[]int{1-old.Field[0]};f.Places[pid]=copied
            ordinary:=verifyTypedIR(p);refusal:=stock.atomics.revalidateInt32Plan();f.Places[pid]=old
            if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||stock.atomics.revalidateInt32Plan()!=nil{t.Fatal("copied private atomic field retarget not refused/restored",ordinary,refusal)}
            testedField=true
        }
    }
    if !testedGlobal||!testedField{t.Fatal("missing copied source/physical controls")}
    var testedReceiver bool
    for k,spawn:=range group.spawns{
        f:=k.owner;frame:=typedIRSharedDynamicFrameFor(f)
        if spawn.Op!=IRGoMethod||f==group.entry||len(spawn.Inputs)==0||frame==nil{t.Fatal("actual direct helper value-receiver launch missing")}
        sample:=frame.defs[spawn.Inputs[0]]
        if sample.op.Op!=IRLoad||len(sample.op.Places)!=1{t.Fatal("missing sampled actual Go value receiver")}
        pid:=sample.op.Places[0];old:=f.Places[pid];copied:=old
        for _,id:=range f.Locals{if id!=old.Symbol&&p.Symbols[id].Type==old.Type{copied.Symbol=id;break}}
        if copied.Symbol==old.Symbol{t.Fatal("missing independent same-type local receiver")}
        f.Places[pid]=copied
        ordinary:=verifyTypedIR(p);refusal:=group.revalidate(stock);f.Places[pid]=old
        if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||group.revalidate(stock)!=nil{t.Fatal("copied same-type Go value receiver retarget not refused/restored",ordinary,refusal)}
        testedReceiver=true
    }
    if !testedReceiver{t.Fatal("missing actual copied method launch receiver control")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual compound int32 atomic source emission",err)}
    static,seqcst,launch,wait:=0,0,0,0
    for path,raw:=range p.Compiler.files{
        if !strings.HasSuffix(path,".rs"){continue}
        static+=bytes.Count(raw,[]byte("std::sync::atomic::AtomicI32::new(0)"))
        seqcst+=bytes.Count(raw,[]byte("std::sync::atomic::Ordering::SeqCst"))
        launch+=bytes.Count(raw,[]byte("std::thread::spawn(move ||"))
        wait+=bytes.Count(raw,[]byte("receiver.1.wait(count)"))
    }
    if static!=2||seqcst!=4||launch!=1||wait!=1{t.Fatal("different actual compound Rust carrier roster",static,seqcst,launch,wait)}
    for _,row:=range []struct{name,old,replacement string}{
        {"plain-global","atomic.StoreInt32(&signal,1)","signal=1"},
        {"plain-read","atomic.StoreInt32(&signal,1)","println(signal);atomic.StoreInt32(&signal,1)"},
        {"global-escape","atomic.StoreInt32(&signal,1)","ptr:=&signal;atomic.StoreInt32(ptr,1)"},
        {"local-escape","atomic.StoreInt32(&s.N,99)","ptr:=&s;atomic.StoreInt32(&ptr.N,99)"},
        {"multiple-helper","launch(out)\n group.Wait()","launch(out)\n launch(out)\n group.Wait()"},
        {"done-bypass","group.Done()","if old==3{return};group.Done()"},
        {"done-revisit","group.Done()","for old>0{group.Done();old--}"},
        {"launch-bypass","go s.worker(out)","if s.N==3{return};go s.worker(out)"},
        {"launch-revisit","go s.worker(out)","for s.N>0{go s.worker(out);s.N--}"},
    }{
        t.Run(row.name,func(t *testing.T){
            source:=strings.Replace(typedIRAtomicInt32WaitGroupSource,row.old,row.replacement,1)
            if source==typedIRAtomicInt32WaitGroupSource{t.Fatal("missing actual adjacent source edit")}
            p:=readableStraightActualSource(t,source);q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent unsupported int32 atomic or WaitGroup ownership admitted")}
        })
    }
}
