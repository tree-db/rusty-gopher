package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// Unlike the synthetic body-diagnostic fixture, this source proof
// rechecks physical parser bytes. Create and read the exact Go file
// before checking it, keeping the production snapshot gate mandatory.
func frozenArrayCheckedPhysicalCommand(t *testing.T,source string)*IRProgram{
 t.Helper()
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 path:=filepath.Join(root,"program.go")
 if err=os.WriteFile(path,[]byte(source),0600);err!=nil{t.Fatal(err)}
 raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
 if string(raw)!=source{t.Fatal("different physical Go source fixture")}
 fs:=token.NewFileSet()
 file,err:=parser.ParseFile(fs,path,raw,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
 info:=&types.Info{
  Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
  Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
  Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
  Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{},
 }
 sizes:=types.SizesFor("gc","amd64")
 conf:=types.Config{GoVersion:"go1.26",Sizes:sizes}
 pkg,err:=conf.Check("arbitrary/frozen-array",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 q:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:root},Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
 compiler:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkg.Path():q}}
 p,err:=newTypedIRProgram(compiler,map[*ast.File][]byte{file:raw});if err!=nil{t.Fatal(err)}
 p.GoSizes=sizes;p.StockPaths=map[string]bool{}
 if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
 return p
}

func TestTypedIRFrozenArrayWorkerScope(t *testing.T){
 rows:=[]struct{name,source string;qualified,complex bool}{
  {"parent-complex-storage",`package main
var table [4]complex128
var channel chan complex128
var summary struct{ value complex128 }
var cache map[complex128]complex128
func worker(out chan<- complex128){out<-table[2]}
func main(){
 for i:=0;i<len(table);i++{table[i]=complex(float64(i*3),float64(-i))}
 view:=make([]complex128,len(table));for i:=0;i<len(view);i++{view[i]=table[i]}
 channel=make(chan complex128);go worker(channel)
 got:=<-channel
 summary.value=got;cache=make(map[complex128]complex128)
 cache[-got]=summary.value
 local:=view[2];pointer:=&local
 if got!=6-2i{panic(got)}
 if cache[-got]!=*pointer{panic(cache[-got])}
 println(got,*pointer,cache[-got]==summary.value)
}
`,true,true},
  {"ordinary-int-frozen-array",`package main
type N int
var values [3]N
func worker(out chan<- N){out<-values[1]}
func main(){
 for i:=0;i<len(values);i++{values[i]=N(13+i*9)}
 out:=make(chan N);go worker(out);println(<-out,values[2])
}
`,true,false},
  {"parent-postspawn-store",`package main
var values [3]int
func worker(out chan int){out<-values[1]}
func main(){values[1]=4;out:=make(chan int);go worker(out);println(<-out);values[1]=9;println(values[1])}
`,false,false},
  {"parent-projection-address",`package main
var values [3]int
func worker(out chan int){out<-values[1]}
func main(){values[1]=4;p:=&values[1];out:=make(chan int);go worker(out);println(<-out,*p)}
`,false,false},
  {"worker-store",`package main
var values [3]int
func worker(out chan int){values[1]=7;out<-values[1]}
func main(){out:=make(chan int);go worker(out);println(<-out)}
`,false,false},
  {"alternate-worker-call",`package main
var values [3]int
func worker(out chan int){out<-values[1]}
func main(){values[1]=9;out:=make(chan int,2);worker(out);go worker(out);println(<-out,<-out)}
`,false,false},
  {"worker-dynamic-index",`package main
var values [3]int
func worker(out chan int,i int){out<-values[i]}
func main(){values[1]=7;out:=make(chan int);go worker(out,1);println(<-out)}
`,false,false},
  {"secondary-worker-global",`package main
var values [3]int
var other=9
func worker(out chan int){out<-values[1]+other}
func main(){values[1]=1;out:=make(chan int);go worker(out);println(<-out)}
`,false,false},
  {"parent-root-copy",`package main
var values [3]int
func worker(out chan int){out<-values[1]}
func main(){values[1]=3;copied:=values;out:=make(chan int);go worker(out);println(<-out,copied[1])}
`,false,false},
  {"entry-reentry-gated",`package main
var values [2]int
var phase int
func worker(out chan int,gate chan bool){<-gate;out<-values[1]}
func main(){
 if phase!=0{values[1]=17;return}
 values[1]=4
 out:=make(chan int);gate:=make(chan bool)
 go worker(out,gate)
 phase=1;main()
 gate<-true
 println(<-out)
}
`,false,false},
  {"entry-reentry-helper-gated",`package main
var values [2]int
var phase int
func worker(out chan int,gate chan bool){<-gate;out<-values[1]}
func reenter(){main()}
func main(){
 if phase!=0{values[1]=21;return}
 values[1]=8
 out:=make(chan int);gate:=make(chan bool)
 go worker(out,gate)
 phase=1;reenter()
 gate<-true
 println(<-out)
}
`,false,false},
  {"aggregate-capture-budget",`package main
var left [2048]int
var right [2048]int
func worker(out chan int){out<-left[0]+right[0]}
func main(){
 left[0]=3;right[0]=4
 out:=make(chan int);go worker(out);println(<-out)
}
`,false,false},
  {"worker-helper-global",`package main
var values [3]int
func read()int{return values[1]}
func worker(out chan int){out<-read()}
func main(){values[1]=3;out:=make(chan int);go worker(out);println(<-out)}
`,false,false},
 }
 for _,row:=range rows{
  t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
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
   shared,err:=prepareTypedIRSharedPointers(p,q);if err!=nil||shared!=nil{t.Fatalf("unexpected shared authority: %v",err)}
   audit:=&typedIRFrozenArrayAudit{}
   plan:=prepareTypedIRFrozenArraysAudited(p,q,shared,audit)
   if (plan!=nil)!=row.qualified{t.Fatalf("unexpected actual frozen-array plan: %t (%s)",plan!=nil,audit.reason)}
   if plan==nil&&audit.reason==""||plan!=nil&&audit.reason!=""{t.Fatal("frozen-array proof did not retain exact closed outcome")}
   if strings.HasPrefix(row.name,"entry-reentry-")&&audit.reason!="unknown callable route or alternate entry invocation"{
     t.Fatalf("reentry did not encounter the actual entry-call fence: %s",audit.reason)
   }
   if row.name=="aggregate-capture-budget"&&audit.reason!="worker frozen array capture budget"{t.Fatalf("aggregate capture did not encounter the actual budget: %s",audit.reason)}
   if row.qualified{
     for site,spawn:=range plan.spawns{
       if len(spawn.roots)!=1||!plan.root(p.Function(spawn.instruction.Symbol),spawn.roots[0]){t.Fatal("different actual frozen root")}
       e:=irRustEmitter{p:p,fn:site.owner,block:site.block,instructionIndex:site.at,frozenArrays:plan}
       if _,err:=plan.snapshot(e,spawn.instruction);err!=nil{t.Fatal(err)}
       wrong:=spawn.instruction;wrong.Symbol=0
       if _,err:=plan.snapshot(e,wrong);err==nil{t.Fatal("different actual spawn accepted")}
     }
     selected,err:=prepareTypedIRComplexScalarsWithFrozenArrays(p,shared,plan)
     if err!=nil||selected!=row.complex{t.Fatalf("different actual complex profile: %t %v",selected,err)}
     if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
     mapped:=string(p.Compiler.files["src/go/program.rs"])
     for _,mark:=range []string{"let __rg_frozen_array_0 = ",".with(|slot| slot.load())","std::thread::spawn(move ||", "slot.store(__rg_frozen_array_0)"}{
       if !strings.Contains(mapped,mark){t.Fatalf("missing actual frozen snapshot renderer %q",mark)}
     }
     if row.complex&&!strings.Contains(mapped,".print_bytes()"){t.Fatal("missing checked complex panic operand renderer")}
   }else{
     if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"go worker accesses shared source global storage"){t.Fatalf("unqualified source did not refuse actual worker global: %v",err)}
     if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("unqualified worker published crate")}
   }
  })
 }
}

func TestTypedIRPlainComplexPanicOperand(t *testing.T){
 rows:=[]struct{name,source string;qualified bool}{
  {"predeclared-complex64",`package main
func main(){x:=float32(3);z:=float32(0);panic(complex(x,-z))}
`,true},
  {"predeclared-complex128",`package main
func main(){x:=float64(5);panic(complex(x,-2))}
`,true},
  {"named-complex",`package main
type Z complex128
func main(){panic(Z(1+2i))}
`,false},
  {"active-defer",`package main
func note(){println(7)}
func main(){defer note();panic(complex(1.0,2.0))}
`,false},
 }
 for _,row:=range rows{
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
   err=emitTypedIR(p,q)
   if (err==nil)!=row.qualified{t.Fatalf("unexpected complex panic emitter result %v",err)}
   if row.qualified{
     mapped:=string(p.Compiler.files["src/go/program.rs"])
     for _,mark:=range []string{"go_panic_message.extend_from_slice(",".print_bytes()","std::process::exit(2)"}{
       if !strings.Contains(mapped,mark){t.Fatalf("missing actual complex panic renderer %s",mark)}
     }
   }else if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("unqualified panic published crate")}
  })
 }
}

func TestTypedIRFrozenArrayParentOnlyComplexScope(t *testing.T){
 rows:=[]struct{name,source string;want bool}{
  {"parent-complex-map-integer-worker",`package main
var table [3]int
func worker(out chan<- int){out<-table[1]}
func main(){
    table[1]=4
    out:=make(chan int);go worker(out);v:=<-out
    cache:=make(map[int]complex128)
    cache[v]=complex(float64(v),-2)
    println(v,cache[v])
}
`,true},
  {"parent-complex-channel-without-transport",`package main
var table [2]int
func worker(out chan<- int){out<-table[1]}
func main(){
    table[1]=5;out:=make(chan int);go worker(out);v:=<-out
    local:=make(chan complex128,1);local<-complex(float64(v),2)
    println(v,<-local)
}
`,false},
  {"worker-complex-without-transport",`package main
var table [2]int
func worker(out chan<- int){z:=complex(float64(table[1]),2);out<-int(real(z))}
func main(){table[1]=6;out:=make(chan int);go worker(out);println(<-out)}
`,false},
 }
 for _,row:=range rows{
  t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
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
   shared,err:=prepareTypedIRSharedPointers(p,q);if err!=nil||shared!=nil{t.Fatalf("unexpected shared authority: %v",err)}
   frozen:=prepareTypedIRFrozenArrays(p,q,shared)
   if frozen==nil{t.Fatal("control must pass actual frozen-array proof before complex admission")}
   selected,err:=prepareTypedIRComplexScalarsWithFrozenArrays(p,shared,frozen)
   if row.want{
     if err!=nil||!selected{t.Fatalf("parent-only complex finite storage refused: %v",err)}
     if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
     mapped:=string(p.Compiler.files["src/go/program.rs"])
     for _,mark:=range []string{"let __rg_frozen_array_0","std::thread::spawn(move ||",".print_bytes()"}{
       if !strings.Contains(mapped,mark){t.Fatalf("missing actual parent-complex/frozen snapshot renderer %s",mark)}
     }
   }else{
     if err==nil||selected||!strings.Contains(err.Error(),"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"){t.Fatalf("complex transport fence did not hold: %t %v",selected,err)}
     if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"){t.Fatalf("different actual emitter refusal: %v",err)}
     if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("refused complex transport published crate")}
   }
  })
 }
}
