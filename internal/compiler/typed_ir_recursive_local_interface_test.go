package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Same ordinary checked graph fixed-point shape as typed IR loader.
// No application execution in this recurring compiler test.
func typedIRRecursiveLocalInterfaceChecked(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
    t.Helper()
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    for attempts:=0;attempts<16;attempts++{
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
        inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
        roots,err:=inv.localRoots();if err!=nil{t.Fatal(err)}
        ni,nc:=len(b.Graph.Instances()),len(b.Graph.Closures())
        if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
        if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            continue
        }
        q,err:=inv.finish();if err!=nil{t.Fatal(err)}
        if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
        roots,err=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
        ni,nc=len(b.Graph.Instances()),len(b.Graph.Closures())
        if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
        if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
        if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{continue}
        if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
        if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
        return p,b,q
    }
    t.Fatal("checked interface graph did not reach fixed point")
    return nil,nil,nil
}

func TestTypedIRRecursiveLocalPromotedInterfaceScope(t *testing.T){
    for _,row:=range []struct{name,source string;want bool}{
        {"local-embedded-interface-value-pointer",`package main
type Chain []Chain
type Holder struct{*Chain; Mark int}
type View interface{Count(...int) int}
func(p *Chain) Count(extra ...int)int{if p==nil{return 80+len(extra)};return len(*p)+len(extra)}
func main(){
    a:=make(Chain,3);b:=make(Chain,6);h:=Holder{Chain:&a,Mark:7}
    var v View=h
    println(v.Count(1,2))
    v=&h
    h.Chain=&b
    println(v.Count(3))
    var wrapped struct{View}
    wrapped.View=&h
    println(wrapped.Count(4,5),h.Mark)
    var zero Holder
    v=nil;v=zero
    println(v.Count())
}
`,true},
        {"local-interface-definite-join-loop",`package main
type Node []Node
type Holder struct{*Node}
type Reader interface{Size() int}
func(p *Node) Size()int{return len(*p)}
func main(){
    a:=make(Node,2);b:=make(Node,4);left:=Holder{&a};right:=Holder{&b}
    var r Reader
    if len(a)==2{r=left}else{r=&right}
    println(r.Size())
    for j:=0;j<2;j++{if j==0{r=&right}else{r=left};println(r.Size())}
}
`,true},
        {"related-interface-maybe-uninitialized",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,2);h:=H{&a};var i I;if len(a)==2{i=h};println(i.Size())}
`,false},
        {"related-interface-zero-reset-join",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,2);h:=H{&a};var i I=h;i=nil;if len(a)==2{i=&h};println(i.Size())}
`,false},
        {"related-interface-ordinary-call-escape",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func call(i I){println(i.Size())}
func main(){a:=make(R,3);h:=H{&a};var i I=h;call(i)}
`,false},
        {"related-interface-global-storage",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
var g I
func main(){a:=make(R,4);h:=H{&a};g=h;println(g.Size())}
`,false},
        {"related-interface-unknown-pointer-root",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,5);h:=H{&a};p:=&h;var i I=p;println(i.Size())}
`,false},
        {"related-interface-equality",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,6);h:=H{&a};var i I=h;println(i==i,i.Size())}
`,false},
        {"related-interface-assertion",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,7);h:=H{&a};var i I=h;h2:=i.(H);println(h2.Size(),i.Size())}
`,false},
        {"related-interface-method-value-escape",`package main
type R []R
type H struct{*R}
type I interface{Size()int}
func(p *R) Size()int{return len(*p)}
func main(){a:=make(R,8);h:=H{&a};var i I=h;f:=i.Size;println(f())}
`,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p,b,q:=typedIRRecursiveLocalInterfaceChecked(t,row.source)
            plan,err:=prepareTypedIRRecursiveSlicesWithInterfaces(p,nil,q,b)
            if row.want{
                if err!=nil||plan==nil{t.Fatalf("actual checked local promoted interface profile: %v",err)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
                mapped:=string(p.Compiler.files["src/go/program.rs"])
                if !strings.Contains(mapped,"go_interface")||!strings.Contains(mapped,"RecursiveSlice_")||
                    len(p.Compiler.files["src/go_interface.rs"])==0{t.Fatal("missing physical generated recursive interface path")}
            }else{
                if err==nil||plan!=nil{t.Fatal("unproved related interface carrier was admitted")}
                if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile"){t.Fatalf("different actual emitted refusal: %v",err)}
                if len(p.Compiler.files["src/go/program.rs"])!=0{t.Fatal("generated source after refused carrier")}
            }
        })
    }
}

// A forward-valid first iteration does not prove later iterations.
// The backedge carries a definite zero reset into the header; the
// second dispatch would panic in Go. Do not execute this program.
func TestTypedIRRecursiveLocalInterfaceBackedgeRefusal(t *testing.T){
    p,b,q:=typedIRRecursiveLocalInterfaceChecked(t,`package main
type Trail []Trail
type Holder struct{*Trail}
type Counter interface{Size() int}
func(p *Trail) Size()int{return len(*p)}
func main(){
    a:=make(Trail,2);h:=Holder{&a};var i Counter=h
    for n:=0;n<2;n++{println(i.Size());i=nil}
}
`)
    plan,err:=prepareTypedIRRecursiveSlicesWithInterfaces(p,nil,q,b)
    if plan!=nil||err==nil||!strings.Contains(err.Error(),"recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile"){t.Fatalf("successive loop iterations admitted nil dispatch: %v",err)}
    if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile"){t.Fatalf("different actual emitter refusal: %v",err)}
    if len(p.Compiler.files["src/go/program.rs"])!=0{t.Fatal("generated source after loop backedge refusal")}
}
