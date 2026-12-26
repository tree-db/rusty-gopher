package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Recurring checked compiler proof/asset coverage; no native or Rust
// execution. The targeted fresh neutral job separately owns runtime
// observations, not arbitrary scheduler or GC parity.
func TestTypedIRSharedCarrierReviewScopes(t *testing.T){
    for _,row:=range []struct{
        name,source string
        shared,empty,channel bool
        refusal string
    }{
        {"identity",`package main
type R struct{V any;N int}
type Pair struct{P *R;C chan any}
func worker(c chan any){c<-5}
func main(){
 c:=make(chan any,1);alias:=c;other:=make(chan any,1)
 go worker(c)
 println(c==alias,c==other,(<-c).(int))
 r:=R{N:3};s:=R{N:3};p:=&r;q:=&r;z:=&s
 own:=13;r.V=&own
 println(p==q,p==z,*r.V.(*int))
 safe:=struct{A [2]int}{[2]int{4,6}};r.V=&safe.A[1]
 *r.V.(*int)=14;println(safe.A[0],safe.A[1])
 a:=[2]*R{p,z};b:=a;d:=[2]*R{q,q}
 x:=Pair{p,c};y:=Pair{q,alias};w:=Pair{z,other}
 println(a==b,a==d,x==y,x==w)
}
`,true,true,true,""},
        {"channelFree",`package main
func worker(p *int){if *p==42{return}}
func main(){v:=42;println(v);go worker(&v)}
`,true,false,false,""},
        {"local",`package main
func main(){a:=3;p:=&a;q:=p;println(p==q,*q)}
`,false,false,false,""},
        {"directCycle",`package main
type R struct{V any;N int}
func worker(c chan any){c<-5}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int));r:=R{N:9};r.V=&r.N;println(*r.V.(*int))}
`,true,true,true,"unproved address projection from interface-bearing shared storage"},
        {"aliasCycle",`package main
type R struct{V any;N int}
func worker(c chan any){c<-5}
func project(p *R)*int{return &p.N}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int));r:=R{N:9};q:=project(&r);r.V=q;println(*r.V.(*int))}
`,true,true,true,"unproved address projection from interface-bearing shared storage"},
        {"nestedCycle",`package main
type R struct{V any;N [2]int}
func worker(c chan any){c<-5}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int));r:=R{N:[2]int{8,9}};q:=&r.N[1];r.V=q;println(*r.V.(*int))}
`,true,true,true,"unproved address projection from interface-bearing shared storage"},
        {"directEqual",`package main
func worker(c chan any){c<-5}
func main(){c:=make(chan any,1);go worker(c);a:=<-c;var b any=5;println(a==b)}
`,true,true,true,""},
        {"structEqual",`package main
type R struct{V any;N int}
func worker(c chan any){c<-5}
func main(){c:=make(chan any,1);go worker(c);a:=R{V:<-c,N:3};b:=R{V:5,N:3};println(a==b)}
`,true,true,true,"unproved dynamic interface comparison"},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            plan,err:=prepareTypedIRSharedPointers(p,q)
            if row.refusal!=""{
                if plan!=nil||err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual checked refusal: %v",err)}
                if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual emitter refusal: %v",err)}
                return
            }
            if err!=nil||(plan!=nil)!=row.shared||row.shared&&plan.emptyInterface!=row.empty{t.Fatalf("different checked shared owner: %v",err)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"]);main:=string(p.Compiler.files["src/main.rs"])
            if mapped==""||main==""{t.Fatal("missing actual emitted command")}
            for path,want:=range map[string]bool{
                "src/go_shared_memory.rs":row.shared,
                "src/go_shared_memory_compat.rs":row.shared,
                "src/go_shared_empty_interface.rs":row.empty,
                "src/go_channel.rs":row.channel,
                "src/go_shared_memory_channel_compat.rs":row.shared&&row.channel,
            }{
                if _,exists:=p.Compiler.files[path];exists!=want{t.Fatalf("different checked asset %s: %t want %t",path,exists,want)}
            }
            if row.name=="directEqual"{
                if plan.equal==nil||len(plan.equal.sites)!=1||!strings.Contains(mapped,".equal_concrete::<")||!strings.Contains(mapped,".tag()"){t.Fatal("missing checked direct dynamic equality")}
                for k,site:=range plan.equal.sites{if k.f!=p.Function(p.Entry)||len(site.common)!=1{t.Fatal("comparison is not the sole entry int-tag site")}}
            }
            if row.name=="identity"&&(strings.Count(mapped,".same(")<4||strings.Contains(mapped,".go_equal(")){t.Fatal("actual shared identity comparisons did not use checked identity leaves")}
            if row.name=="channelFree"&&(!strings.Contains(main,"mod go_shared_memory;")||strings.Contains(main,"mod go_channel;")||strings.Contains(main,"mod go_shared_memory_channel_compat;")){t.Fatal("channel-free shared module ownership differs")}
        })
    }
}
