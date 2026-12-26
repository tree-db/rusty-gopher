package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Source-only recurring proof. The fresh target independently owns
// native and generated Rust runtime observations; no old func5 or
// parameter-family fixture is executed here.
func TestTypedIRGoParentSampledGlobalCallable(t *testing.T){
    for _,row:=range []struct{name,source,refusal string;sites int}{
        {"global-parent-direct-and-helper",`package main
var choose func(int,chan int)
func fire(n int,out chan int){out<-n+1}
func fetch() func(int,chan int){return choose}
func sample(n int) int{println(n);return n}
func main(){choose=fire;out:=make(chan int);go choose(sample(7),out);println(<-out);go fetch()(sample(9),out);println(<-out)}
`,"",2},
        {"global-helper-only-dominated",`package main
var action func(int,int,chan int)
func combine(a,b int,out chan int){out<-a+b}
func get() func(int,int,chan int){return action}
func main(){action=combine;out:=make(chan int,1);for n:=0;n<2;n++{go get()(n,20,out);println(<-out)}}
`,"",1},
        {"global-two-entry-writes",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func main(){action=worker;action=worker;out:=make(chan int);go action(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
        {"global-conditional-entry-write",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func main(){if true{action=worker};out:=make(chan int);go action(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
        {"global-explicit-init-write",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func init(){action=worker}
func main(){out:=make(chan int);go action(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
        {"global-local-alias",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func main(){action=worker;copy:=action;out:=make(chan int);go copy(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
        {"global-effectful-helper",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func get()func(int,chan int){println(8);return action}
func main(){action=worker;out:=make(chan int);go get()(4,out);println(<-out)}
`,"go invocation requires a direct checked generated function",0},
        {"global-helper-ordinary-use",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func get()func(int,chan int){return action}
func main(){action=worker;out:=make(chan int,1);go get()(4,out);println(<-out);get()(7,out);println(<-out)}
`,"go invocation requires a direct checked generated function",0},
        {"global-worker-access",`package main
var action func(int,chan int)
func worker(n int,out chan int){if action!=nil{out<-n}}
func main(){action=worker;out:=make(chan int);go action(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
        {"global-entry-reentry-dormant",`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func dormant(){main()}
func main(){action=worker;out:=make(chan int);go action(4,out);println(<-out)}
`,"go indirect invocation requires an immutable checked function parameter",0},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            err=lowerTypedIRInstances(p,b)
            if row.refusal!=""{
                if err==nil||!strings.Contains(err.Error(),row.refusal)||len(p.Compiler.files)!=0{t.Fatalf("different actual checked source refusal: %v",err)}
                return
            }
            if err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different local dynamic owner: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different dynamic roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            seen:=0
            for _,f:=range p.Functions{
                for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                    if i.Op!=IRGoIndirect{continue}
                    call:=typedIRGoIndirectSource(p,f,i)
                    family,ok:=typedIRGoGlobalSource(p,f,call)
                    if !ok||f.Symbol!=p.Entry||family.target==nil{t.Fatal("missing actual parent sampled source family")}
                    targets,err:=typedIRGoIndirectFamily(b,nil,f,i)
                    if err!=nil||len(targets)!=1||targets[0]==nil||
                        p.Symbols[targets[0].Symbol].Object!=family.target{t.Fatalf("different actual direct generated worker: %v",err)}
                    if _,ok=typedIRGoGlobalSite(p,f,i,family);!ok{t.Fatal("different actual parent sampled producer")}
                    changed:=i;changed.Callee=0
                    if _,ok=typedIRGoGlobalSite(p,f,changed,family);ok{t.Fatal("detached callable producer admitted")}
                    seen++
                }}
            }
            if seen!=row.sites{t.Fatalf("different actual indirect GoStmt roster: %d",seen)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"])
            if mapped==""||strings.Count(mapped,"direct_target().expect")!=row.sites||
                strings.Count(mapped,"std::thread::spawn")!=row.sites{
                t.Fatal("actual parent bare target and worker launch routes differ")
            }
            if _,ok:=p.Compiler.files["src/go_shared_memory.rs"];ok{t.Fatal("unrelated shared pointer carrier grant")}
        })
    }
}


// A source-valid top-level assignment alone does not prove it executes
// before every spawn. This distinct recurring source-only fixture
// bypasses the store via a checked forward goto. Its early source/local
// IR proof must succeed, and only the final actual family dominance
// proof rejects the sample. Never execute this nil-callable source.
func TestTypedIRGoParentSampledGlobalCallableDominance(t *testing.T){
    p:=diagnosticCheckedCommand(t,`package main
var action func(int,chan int)
func worker(n int,out chan int){out<-n}
func main(){
 out:=make(chan int)
 if len(out)==0 {goto spawn}
 action=worker
spawn:
 go action(4,out)
 println(<-out)
}
`)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatalf("bypass did not reach actual local IR: %v",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
    roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different local dynamic owner: %v",err)}
    q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
    if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
    roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different dynamic roots: %v",err)}
    if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatalf("bypass did not reach verified actual IR: %v",err)}
    f:=p.Function(p.Entry)
    if f==nil{t.Fatal("missing actual entry")}
    var spawn IRInstr
    count:=0
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRGoIndirect{spawn=i;count++}}}
    if count!=1{t.Fatal("missing single actual sampled spawn")}
    call:=typedIRGoIndirectSource(p,f,spawn)
    family,ok:=typedIRGoGlobalSource(p,f,call)
    if !ok{t.Fatal("bypass failed source family instead of actual dominance")}
    sample,ok:=typedIRGoGlobalSite(p,f,spawn,family)
    if !ok{t.Fatal("bypass failed local sampled site instead of actual dominance")}
    var storePos typedIRStaticCallablePosition
    stores:=0
    for _,block:=range f.Blocks[1:]{for k,i:=range block.Instrs{
        if i.Op==IRStore&&len(i.Places)==1&&typedIRGoGlobalPlace(p,f,i.Places[0],family){
            storePos=typedIRStaticCallablePosition{block.ID,k};stores++
        }
    }}
    if stores!=1||typedIRStaticCallableDominates(f,storePos,sample.producer){
        t.Fatal("fixture did not preserve the actual bypass edge")
    }
    const detail="go indirect global invocation requires a complete parent-sampled direct generated function family"
    if targets,err:=typedIRGoIndirectFamily(b,nil,f,spawn);err==nil||len(targets)!=0||!strings.Contains(err.Error(),detail){
        t.Fatalf("final family admitted actual bypass edge: %v",err)
    }
    if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),detail)||len(p.Compiler.files)!=0{
        t.Fatalf("actual emitter did not refuse bypass atomically: %v",err)
    }
}
