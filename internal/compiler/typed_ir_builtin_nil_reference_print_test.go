package compiler

import (
    "runtime"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRBuiltinTypedNilReferenceDiagnosticScope(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Go compiler")}
    actual,err:=exec.Command(filepath.Join(runtime.GOROOT(),"bin","go"),"env","GOOS","GOARCH","GOAMD64").Output()
    if err!=nil{t.Fatalf("cannot verify actual effective Go target: %v",err)}
    if string(actual)!="linux\namd64\nv1\n"{t.Skip("requires actual linux/amd64/v1 compiler target")}
    for _,row:=range []struct{name,source,refusal string}{
        {"deferred-nil-reference-sampling",`package main
var count int
func next(x int)int{count+=x;println("eval",count);return count}
func main(){
    defer println("first",next(1),(chan int)(nil),(map[int]int)(nil),(func())(nil))
    defer print("tail=",next(2),"\n")
    println("body",count)
}
`,""},
        {"named-nil-reference-and-slice-capture",`package main
type C chan int
type M map[string]int
type F func(int)
func main(){
    println("direct",C(nil),M(nil),F(nil))
    x:=[]int(nil)
    defer println("held",x,C(nil),M(nil),F(nil),1.5)
    x=make([]int,2)
    println("length",len(x))
}
`,""},
        {"nonnil-channel-print-refused",`package main
func main(){c:=make(chan int);println(c)}
`,"scalar print formatting not yet lowered for chan int"},
        {"nonnil-map-deferred-print-refused",`package main
func main(){m:=make(map[int]int);defer println(m)}
`,"scalar print formatting not yet lowered for map[int]int"},
        {"nonnil-function-print-refused",`package main
func noop(){}
func main(){println(noop)}
`,"scalar print formatting not yet lowered for func()"},
        {"loaded-nil-reference-print-refused",`package main
func main(){var c chan int;defer println(c)}
`,"scalar print formatting not yet lowered for chan int"},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local method roots: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            err=emitTypedIR(p,q)
            if row.refusal!=""{
                if err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual source refusal: %v",err)}
                if len(p.Compiler.files["src/go/program.rs"])!=0{t.Fatal("refused diagnostic published source")}
                return
            }
            if err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"])
            if !strings.Contains(mapped,"go_deferred.push")||strings.Count(mapped,`b"0x0"`)<3||
                len(p.Compiler.files["src/go_shared_memory.rs"])!=0{t.Fatal("missing actual sampled typed nil diagnostic source")}
            if row.name=="named-nil-reference-and-slice-capture"&&!strings.Contains(mapped,".diagnostic_header_bytes()"){t.Fatal("missing actual local sampled slice header")}
        })
    }
}
