package compiler

import (
    "runtime"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRBuiltinSliceCapacityProvenance(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Go compiler")}
    actual,err:=exec.Command(filepath.Join(runtime.GOROOT(),"bin","go"),"env","GOOS","GOARCH","GOAMD64").Output()
    if err!=nil{t.Fatalf("cannot verify actual effective Go target: %v",err)}
    if string(actual)!="linux\namd64\nv1\n"{t.Skip("requires actual linux/amd64/v1 compiler target")}
    for _,row:=range []struct{name,source,refusal string}{
        {"independent-literal-capacity",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){
    unproved:=[]byte(text(33))
    if len(unproved)!=33{return}
    safe:=make([]byte,2,5)
    view:=safe[1:]
    println("safe",safe)
    println("view",view)
}
`,""},
        {"string-converted-alias-capacity",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));a:=b;println("alias",a)}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"string-converted-call-view-capacity",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func bytes(s string)[]byte{return []byte(s)}
func main(){a:=bytes(text(33));v:=a[:];println("returned",v)}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"captured-header-reassignment",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){a:=[]byte{1};change:=func(){a=[]byte(text(33))};change();println(a)}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"addressed-header-reassignment",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func change(p *[]byte,s string){*p=[]byte(s)}
func main(){a:=[]byte{1};change(&a,text(33));println(a)}
`,"builtin slice print requires proved equivalent descriptor capacity"},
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
            if strings.Count(mapped,".diagnostic_header_bytes()")!=2||
                len(p.Compiler.files["src/go_shared_memory.rs"])!=0{t.Fatal("missing exact local make/view diagnostic support beside unrelated conversion")}
        })
    }
}
