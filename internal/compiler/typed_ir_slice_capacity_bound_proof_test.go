package compiler

import (
    "runtime"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRBuiltinSliceScalarBounds(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Go compiler")}
    actual,err:=exec.Command(filepath.Join(runtime.GOROOT(),"bin","go"),"env","GOOS","GOARCH","GOAMD64").Output()
    if err!=nil{t.Fatalf("cannot verify actual effective Go target: %v",err)}
    if string(actual)!="linux\namd64\nv1\n"{t.Skip("requires actual linux/amd64/v1 compiler target")}
    for _,row:=range []struct{name,source,refusal string}{
        {"proved-capacity-as-bound",`package main
func main(){a:=make([]byte,2,5);n:=cap(a)-1;b:=make([]byte,0,n);println(b);v:=a[:1:cap(a)-1];println(v)}
`,""},
        {"string-conversion-length-only-bound",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));n:=len(b);println(make([]byte,0,n))}
`,""},
        {"independent-proved-reslice",`package main
func main(){b:=make([]byte,33,48);v:=b[:34];v[33]=1;println(make([]byte,1));println(v[33])}
`,""},
        {"independent-string-view",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){s:=text(33);v:=s[:1];println(make([]byte,1));println(v)}
`,""},
        {"unknown-cap-implicit-reslice",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));v:=b[:34];v[33]=1;println(make([]byte,1));println(v[33])}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-cap-implicit-called-reslice",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func mutate(s string)byte{b:=[]byte(s);v:=b[:34:34];v[33]=1;return v[33]}
func main(){n:=mutate(text(33));println(make([]byte,1));println(n)}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-cap-direct-make",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));println(make([]byte,0,cap(b)))}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-cap-full-slice-bound",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));a:=make([]byte,0,64);println(a[:0:cap(b)])}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-cap-local-arithmetic",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));n:=cap(b)+1;println(make([]byte,0,n))}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-cap-branch-bound",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func main(){b:=[]byte(text(33));n:=1;if cap(b)>33{n=2};println(make([]byte,0,n))}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-interprocedural-cap-bound",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func capacity(s string)int{return cap([]byte(s))}
func main(){n:=capacity(text(33));println(make([]byte,0,n))}
`,"builtin slice print requires proved equivalent descriptor capacity"},
        {"unknown-returned-slice-length-bound",`package main
func text(n int)string{s:="";for i:=0;i<n;i++{s+="x"};return s}
func bytes(s string)[]byte{return []byte(s)}
func main(){n:=len(bytes(text(33)));println(make([]byte,0,n))}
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
            if !strings.Contains(mapped,".diagnostic_header_bytes()")||
                len(p.Compiler.files["src/go_shared_memory.rs"])!=0{t.Fatal("missing proved scalar-bound slice diagnostic path")}
        })
    }
}
