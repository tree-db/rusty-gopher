package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Recurring checked source proof only, with separate fresh runtime
// validation. The prior shared-carrier fixture must not be replayed.
func TestTypedIRSharedRetainedRootProjection(t *testing.T){
    for _,row:=range []struct{
        name,source string
        refusal bool
        channel bool
    }{
        {"retaining-root-transient-local-alias",`package main
type R struct{N [2]int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){n:=7;r:=R{[2]int{2,4},&n};q:=&r.N[1];var alias *int;alias=q;*alias=11;println(q==alias,q!=nil,r.N[1],*r.P);_=alias;link:=&r.P;copied:=*link;*copied=17;println(n,*r.P);z:=1;go quiet(&z)}
`,false,false},
        {"pointer-free-owner-escapes-safely",`package main
type Pure struct{N int}
type R struct{P *int;N int}
func quiet(p *int){if *p==1{return}}
func main(){a:=Pure{4};r:=R{&a.N,7};*r.P=8;println(a.N,r.N,r.P==&a.N);z:=1;go quiet(&z)}
`,false,false},
        {"direct-self-root",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){r:=R{N:9};r.P=&r.N;println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"local-alias-escapes",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){r:=R{N:9};q:=&r.N;alias:=q;r.P=alias;println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"cross-root-retention",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){a:=R{N:8};b:=R{N:9};a.P=&b.N;b.P=&a.N;println(*a.P,*b.P);z:=1;go quiet(&z)}
`,true,false},
        {"returned-projection",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func project(r *R)*int{return &r.N}
func main(){r:=R{N:9};r.P=project(&r);println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"passed-projection",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func retain(p *int,r *R){r.P=p}
func main(){r:=R{N:9};retain(&r.N,&r);println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"worker-retains-projection",`package main
type R struct{N int;P *int}
func retain(p *int,r *R,done chan bool){r.P=p;done<-true}
func main(){r:=R{N:9};done:=make(chan bool,1);go retain(&r.N,&r,done);<-done;println(*r.P)}
`,true,true},
        {"address-of-local-alias-slot",`package main
type R struct{N int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){r:=R{N:9};q:=&r.N;qq:=&q;r.P=*qq;println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"nested-root-escape",`package main
type R struct{N [2]int;P *int}
func quiet(p *int){if *p==1{return}}
func main(){r:=R{N:[2]int{8,9}};q:=&r.N[1];r.P=q;println(*r.P);z:=1;go quiet(&z)}
`,true,false},
        {"ordinary-local-carrier-unchanged",`package main
type R struct{N int;P *int}
func main(){r:=R{N:9};r.P=&r.N;println(*r.P)}
`,false,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            plan,err:=prepareTypedIRSharedPointers(p,q)
            if row.refusal{
                const detail="unproved retained-root projection escape in shared storage"
                if plan!=nil||err==nil||!strings.Contains(err.Error(),detail){t.Fatalf("different actual root refusal: %v",err)}
                if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),detail){t.Fatalf("different actual emitter refusal: %v",err)}
                if len(p.Compiler.files)!=0{t.Fatal("refusal emitted files")}
                return
            }
            shared:=row.name!="ordinary-local-carrier-unchanged"
            if err!=nil||(plan!=nil)!=shared||shared&&plan.emptyInterface{t.Fatalf("different shared owner: %v",err)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"])
            if mapped==""{t.Fatal("missing actual emitted Go-mapped body")}
            for path,want:=range map[string]bool{
                "src/go_shared_memory.rs":shared,
                "src/go_shared_memory_compat.rs":shared,
                "src/go_shared_empty_interface.rs":false,
                "src/go_channel.rs":row.channel,
                "src/go_shared_memory_channel_compat.rs":shared&&row.channel,
            }{
                if _,exists:=p.Compiler.files[path];exists!=want{t.Fatalf("different checked asset %s: %t want %t",path,exists,want)}
            }
        })
    }
}
