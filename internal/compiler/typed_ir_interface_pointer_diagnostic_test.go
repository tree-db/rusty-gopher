package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRInterfacePointerDiagnosticOriginScope(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"whole-direct-pointer-roots-and-copies",`package main
type R struct{ A byte; B int64 }
func main(){a:=new(R);b:=new(R);var x any=a;var y any=a;var z any=b;println("whole-record",x,y,z);v:=new(int64);w:=&*v;var p any=v;var q any=w;println("deref-alias",p,q)}
`,false},
  {"single-global-zero-root-alias",`package main
type Z struct{}
var root Z
var pointer = &root
func main(){var x any=pointer;var y any=pointer;println("global-zero",x,y)}
`,false},
  {"unproved-physical-field-address-relations-held",`package main
type R struct{ A byte; B int64 }
func main(){r:=&R{};var all any=r;var first any=&r.A;var second any=&r.B;println("field-addresses",all,first,second)}
`,true},
  {"zero-capacity-slice-array-pointer-held",`package main
var one=[]byte{}
var two=[]int{}
func main(){var a any=(*[0]byte)(one);var b any=(*[0]int)(two);println("empty-view",a,b)}
`,true},
  {"independent-zero-heap-roots-held",`package main
type A struct{}
type B struct{}
var first=new(A)
var second=new(B)
func main(){var x any=first;var y any=second;println("independent-zero",x,y)}
`,true},
  {"repeated-zero-allocation-site-held",`package main
func main(){var retained [2]any;for i:=0;i<2;i++{retained[i]=new(struct{})};println("repeated-zero",retained[0],retained[1])}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if !typedIRInterfaceHeaderPrintScope(p,q){t.Fatal("different checked ordinary diagnostic scope")}
  checked,refused:=0,0
  for _,d:=range q.dynamic{if d==nil||!q.boxed[d.ID]{continue}
   if _,ok:=typedIRDiagnosticPointerType(d.Go);!ok{continue}
   checked++
   before:=len(p.Types)
   direct,admitted,e:=typedIRInterfaceDiagnosticDirect(p,q,d.Go,"actual",map[types.Type]bool{})
   if len(p.Types)!=before||!admitted{t.Fatal("actual checked pointer proof changed dynamic ownership or direct classification")}
   if e!=nil{
    if !strings.Contains(e.Error(),"proved stable direct Go location")||typedIRInterfaceDiagnosticPointerScope(p,q,d.Go){t.Fatal("different actual pointer origin refusal",e)}
    refused++
   }else if !typedIRInterfaceDiagnosticPointerScope(p,q,d.Go)||!strings.Contains(direct,"interface_diagnostic_data_address"){t.Fatal("proved direct location lost")}
  }
  if checked==0{t.Fatal("actual printed pointer tags missing")}
  err=emitTypedIR(p,q)
  if row.refuse{
   if refused==0||err==nil||!strings.Contains(err.Error(),"proved stable direct Go location"){t.Fatal("unproved pointer diagnostic not refused before emitted output",err)};return
  }
  if refused!=0||err!=nil{t.Fatal("proved direct pointer origin refused",err)}
  if !strings.Contains(string(p.Compiler.files["src/go/program.rs"]),"crate::go_interface::diagnostic_header_bytes"){t.Fatal("actual pointer interface diagnostic not emitted")}
 })}
}
