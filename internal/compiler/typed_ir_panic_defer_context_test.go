package compiler

import (
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRPanicNoActiveDeferContexts(t *testing.T){
    for _,row:=range []struct{
        name,source string
        active,inactive []string
        ranges bool
        reject bool
    }{
        {"disjoint",`package main
func note(v int){println(v)}
func work(){defer note(2);println(1)}
func crash(){panic("after")}
func main(){work();crash()}
`,[]string{"work","note"},[]string{"main","crash"},false,false},
        {"transitive",`package main
func note(){println(1)}
func crash(){panic("inside")}
func mid(){crash()}
func work(){defer note();mid()}
func main(){work()}
`,[]string{"work","note","mid","crash"},nil,false,false},
        {"dynamic",`package main
func note(v int){println(v)}
func crash(){panic("inside")}
func invoke(f func()){f()}
func work(){defer note(1);invoke(crash)}
func main(){work()}
`,[]string{"work","note","invoke","crash"},nil,false,false},
        {"range-owner",`package main
func seq(yield func(int)bool){if yield(1){yield(2)}}
func note(v int){println(v)}
func own(){defer note(9);for v:=range seq{defer note(v)}}
func crash(){panic("after")}
func main(){own();crash()}
`,[]string{"own","seq","note"},[]string{"main","crash"},true,false},
        {"physical-worker",`package main
func note(){println(1)}
func done(){defer note()}
func dormant(){go done()}
func main(){done();panic("after")}
`,nil,nil,false,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            proof,ok:=prepareTypedIRPanicDeferContexts(p,b)
            tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b}
            if tx.attempted||tx.proof!=nil{t.Fatal("new emission memo already prepared")}
            cached:=tx.get(p,b)
            if !tx.attempted||tx.get(p,b)!=cached||tx.get(p,nil)!=nil{
                t.Fatal("actual transaction proof not reused or mismatched binding admitted")
            }
            other:=*b
            if tx.get(p,&other)!=nil{t.Fatal("foreign binding reused prepared proof")}
            if row.reject{
                if cached!=nil{t.Fatal("memo accepted rejected source graph")}
                if ok||proof!=nil{t.Fatal("unproved source worker entered sole-thread defer proof")}
                return
            }
            if !ok||proof==nil||proof.program!=p||cached==nil||cached.program!=p{t.Fatal("missing complete checked ordinary call-context proof")}
            independent:=&typedIRPanicDeferContextTransaction{program:p,bindings:b}
            if next:=independent.get(p,b);next==nil||next==cached{t.Fatal("proof leaked across separate emission transactions")}
            for _,f:=range p.Functions{if proof.active[f]!=cached.active[f]{t.Fatal("memoized proof changed actual taint")}}
            byName:=map[string]*IRFunction{}
            ranges:=0
            for _,f:=range p.Functions{
                if f.Decl!=nil&&f.Decl.Name!=nil{byName[f.Decl.Name.Name]=f}
                if f.Closure!=0&&f.RangeDeferOwner!=0&&f.RangeDeferOwner!=f.Symbol{
                    ranges++
                    if !proof.active[f]{t.Fatal("synthetic shared defer body lost active lexical context")}
                }
            }
            if row.ranges&&ranges==0{t.Fatal("missing actual synthetic range defer owner")}
            for _,name:=range row.active{
                f:=byName[name]
                if f==nil||!proof.active[f]{t.Fatalf("actual %s lost potential active ancestor",name)}
            }
            for _,name:=range row.inactive{
                f:=byName[name]
                if f==nil||proof.active[f]{t.Fatalf("actual separate %s acquired false active ancestor",name)}
            }
        })
    }
}

// Exercise the normal renderer boundary on fresh checked input, not
// only the graph's active-set classification. No Go or Rust workload
// executes in this recurring compiler test.
func TestTypedIRPanicNoActiveDeferEmissionBoundary(t *testing.T){
    for _,row:=range []struct{name,source string;admit bool}{
        {"disjoint",`package main
func note(n int){println(n)}
func finished(){defer note(5);println(4)}
func crash(first bool){if first{panic("one")};panic("two")}
func main(){finished();crash(true)}
`,true},
        {"active-ancestor",`package main
func note(n int){println(n)}
func boom(){panic("inside")}
func middle(){boom()}
func caller(){defer note(9);middle()}
func main(){caller()}
`,false},
        {"iterator-owned-defer",`package main
func note(n int){println(n)}
func seq(yield func(int)bool){defer note(91);yield(1)}
func main(){for v:=range seq{println(v);panic("inside")}}
`,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
                GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots()
            if err!=nil||len(roots)!=0{t.Fatalf("different ordinary source graph: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots()
            if err!=nil||len(roots)!=0{t.Fatalf("different ordinary dynamic graph: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            err=emitTypedIR(p,q)
            if row.admit{
                if err!=nil{t.Fatalf("safe disjoint actual renderer refused: %v",err)}
                mapped:=string(p.Compiler.files["src/go/program.rs"])
                if len(p.Compiler.files["src/main.rs"])==0||
                    strings.Count(mapped,"std::process::exit(2)")!=2||
                    !strings.Contains(mapped,"crate::typed_ir_goexit::with_defers"){
                    t.Fatal("actual normal emitted fatal and defer paths not both present")
                }
                return
            }
            got,ok:=err.(*irRustError)
            if !ok||got.message!="builtin panic with an actual deferred registration requires the unwind owner"||
                got.span.File==0||int(got.span.File)>=len(p.Files)||
                got.span.Start<0||got.span.End<got.span.Start||got.span.End>len(p.Files[got.span.File].Source)||
                string(p.Files[got.span.File].Source[got.span.Start:got.span.End])!=`panic("inside")`{
                t.Fatalf("actual renderer did not report checked active-ancestor panic refusal: %v",err)
            }
            if len(p.Compiler.files)!=0{t.Fatal("refused normal renderer published a crate")}
        })
    }
}
