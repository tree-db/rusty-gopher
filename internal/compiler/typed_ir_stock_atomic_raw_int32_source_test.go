package compiler

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh source-only checked primitive Int32 direct addresses. Native
// runtime qualification, if separately authorized, uses independent
// authored commands, never the previous official bug512 workload.
func TestTypedIRSequentialRawInt32PrimitiveAndFieldSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    const refusal="sequential raw Int32 requires a checked direct local address in a closed single-thread command"
    rows:=[]struct{name,source string;count int;reason string}{
        {"local-signed-operations",`package main
import "sync/atomic"
func main(){
 var x int32
 atomic.StoreInt32(&x,2147483647)
 println(atomic.AddInt32(&x,1),x)
 println(atomic.LoadInt32(&x))
 println(atomic.SwapInt32(&x,-7),x)
 println(atomic.CompareAndSwapInt32(&x,-7,12),x)
 println(atomic.CompareAndSwapInt32(&x,-7,33),x)
 atomic.AddInt32(&x,-2)
 println(x)
}
`,7,""},
        {"direct-local-value-field-copy",`package main
import "sync/atomic"
type Record struct{n int32;other int32}
func main(){
 a:=Record{6,9};b:=a
 atomic.AddInt32(&b.n,-2)
 println(a.n,b.n,b.other)
 atomic.StoreInt32(&a.n,3)
 println(atomic.SwapInt32(&a.n,8),a.n)
 println(atomic.CompareAndSwapInt32(&a.n,8,-5),b.n,a.n)
}
`,4,""},
        {"global-raw-address-refused",`package main
import "sync/atomic"
var n int32
func main(){atomic.StoreInt32(&n,1);println(n)}
`,0,refusal},
        {"loaded-pointer-refused",`package main
import "sync/atomic"
func main(){var n int32;p:=&n;println(atomic.LoadInt32(p))}
`,0,refusal},
        {"pointer-formal-refused",`package main
import "sync/atomic"
func load(p *int32)int32{return atomic.LoadInt32(p)}
func main(){var n int32;println(load(&n))}
`,0,refusal},
        {"actual-worker-even-local-refused",`package main
import "sync/atomic"
func worker(d chan bool){var n int32;atomic.StoreInt32(&n,4);println(n);d<-true}
func main(){d:=make(chan bool);go worker(d);<-d}
`,0,refusal},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        root:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/rawint32\n\ngo 1.26.0\n","main.go":row.source}{
            if e:=os.WriteFile(filepath.Join(root,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
        }
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{t.Fatal("actual ordinary raw Int32 source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil{t.Fatal("actual ordinary raw Int32 graph",e)}
        if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
        inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
        roots,e:=inventory.localRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary local roots",e)}
        q,e:=inventory.finish();if e!=nil{t.Fatal(e)}
        stock,e:=prepareTypedIRStock(q,b)
        if row.reason!=""{
            if e==nil||!strings.Contains(e.Error(),row.reason)||len(p.Compiler.files["src/go/main.rs"])!=0{
                t.Fatalf("different actual raw Int32 source refusal: %v",e)
            }
            return
        }
        if e!=nil||stock==nil||stock.atomics==nil||stock.atomics.source==nil{t.Fatal("actual canonical raw Int32 stock binding",e)}
        roots,e=q.dynamicMethodRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary dynamic roots",e)}
        if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
        if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
        if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
        if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary raw Int32 verified IR",e)}
        count:=0
        for _,f:=range p.Functions{
            if f==nil{continue}
            for _,block:=range f.Blocks[1:]{for idx,i:=range block.Instrs{
                obj:=stock.atomics.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=stock.atomics.stock||i.Op!=IRCall{continue}
                plan,e:=stock.atomics.checkCall(f,i)
                if e!=nil||plan==nil||plan.rawRustScalar!="i32"||!stock.atomics.rawInt32DirectLocalPlace(f,i.Inputs[0]){t.Fatal("actual checked primitive Int32 call",e)}
                count++
                emitter:=irRustEmitter{p:p,fn:f,interfaces:q,block:block.ID,instructionIndex:idx}
                code,handled,e:=stock.atomics.instruction(emitter,i)
                if !handled||e!=nil||!strings.Contains(code,".deref_place()"){t.Fatal("actual raw Int32 place renderer",e)}
                if plan.op==atomicUint64Add&&!strings.Contains(code,".wrapping_add("){t.Fatal("missing signed wrapping primitive addition")}
                if plan.op==atomicUint64CAS&&!strings.Contains(code,"if matched"){t.Fatal("missing conditional primitive CAS store")}
                changed:=i;changed.Callee=i.Inputs[0]
                if _,e=stock.atomics.checkCall(f,changed);e==nil{t.Fatal("noncanonical indirect atomic accepted")}
            }}
        }
        if count!=row.count{t.Fatalf("actual canonical raw Int32 site count %d, want %d",count,row.count)}
        if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary raw Int32 source emission",e)}
        mapped:=string(p.Compiler.files["src/go/main.rs"])
        if !strings.Contains(mapped,".deref_place()")||!strings.Contains(mapped,".wrapping_add(")||len(p.Compiler.files["src/go_shared_memory.rs"])!=0{
            t.Fatal("missing ordinary local raw Int32 place path")
        }
    })}
}
