package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRInterfaceIndirectDiagnosticBacking(t *testing.T){
 rows:=[]struct{name,source string;class typedIRDiagnosticBacking;marker string;refuse bool}{
  {"canonical-independent-byte-bool-and-zero-values",`package main
type Small uint8
type Wrapped struct{N uint8}
type Z struct{}
type ZA [0]int
func main(){var a any=true;var b any=true;var c any=uint8(1);var d any=Small(1);var e any=Wrapped{1};var z any=Z{};var zz any=ZA{};println("byte",a,b,c,d,e);println("zero",z,zz)}
`,typedIRDiagnosticBackingByte,"diagnostic_static_byte_address",false},
  {"independently-escaped-runtime-scalar-sends",`package main
func worker(in chan uint16,out chan any){x:=<-in;out<-x;out<-x}
func main(){in:=make(chan uint16,1);out:=make(chan any,2);in<-19;go worker(in,out);a:=<-out;b:=<-out;println("escaped-scalar",a,b)}
`,typedIRDiagnosticBackingEscapingInteger,"diagnostic_small_integer_address",false},
  {"independently-escaped-runtime-nil-slice-global-stores",`package main
var a,b any
func main(){c:=make(chan []int,1);c<-nil;s:=<-c;a=s;b=s;println("escaped-slice",a,b)}
`,typedIRDiagnosticBackingEscapingSlice,"diagnostic_slice_address",false},
  {"unknown-independent-indirect-constant-boxes-held",`package main
func main(){var a any=uint16(7);var b any=uint16(7);println("independent",a,b)}
`,typedIRDiagnosticBackingUnknown,"independent indirect storage relation",true},
  {"unknown-indirect-and-independent-direct-location-held",`package main
func main(){n:=3;var a any=uint16(41);var b any=&n;println("mixed-unproved",a,b)}
`,typedIRDiagnosticBackingUnknown,"independent indirect storage relation",true},
  {"same-sampled-header-copy",`package main
func main(){var a any=uint16(41);b:=a;println("copy",a,b)}
`,typedIRDiagnosticBackingUnknown,"diagnostic_payload_address",false},
  {"single-unknown-header-shape",`package main
func main(){var a any=uint16(41);println("shape",a)}
`,typedIRDiagnosticBackingUnknown,"diagnostic_payload_address",false},
  {"mixed-zero-direct-and-indirect-locations-held",`package main
type Z struct{}
func main(){p:=new(Z);var a any=p;var b any=Z{};println("zero-mixed",a,b)}
`,typedIRDiagnosticBackingZeroBase,"mixed zero-size indirect/direct storage",true},
  {"escaping-but-constant-independent-sends-held",`package main
func worker(out chan any){out<-uint16(19);out<-uint16(19)}
func main(){out:=make(chan any,2);go worker(out);a:=<-out;b:=<-out;println("constant-sends",a,b)}
`,typedIRDiagnosticBackingUnknown,"independent indirect storage relation",true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  var q *typedIRInterfacePlanner
  complete:=false
  // Match the actual loader's monotone local/dynamic body inventory
  // fixed point; a newly selected promoted method may itself box a
  // pointer, so checking a stale initial inventory is not evidence.
  for pass:=0;pass<32;pass++{
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   local,err:=inv.localRoots();if err!=nil{t.Fatal(err)}
   before,closures:=len(b.Graph.Instances()),len(b.Graph.Closures())
   if err=b.Graph.AddRoots(local);err!=nil{t.Fatal(err)}
   if len(b.Graph.Instances())!=before||len(b.Graph.Closures())!=closures{
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)};continue
   }
   q,err=inv.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err:=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
   before,closures=len(b.Graph.Instances()),len(b.Graph.Closures())
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if len(b.Graph.Instances())==before&&len(b.Graph.Closures())==closures{
    if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
    complete=true;break
   }
  }
  if !complete||q==nil{t.Fatal("actual interface demand graph did not converge")}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if !typedIRInterfaceHeaderPrintScope(p,q){t.Fatal("missing checked interface diagnostic scope")}
  classes:=map[typedIRDiagnosticBacking]int{}
  for _,d:=range q.dynamic{if d!=nil&&q.boxed[d.ID]{
   _,direct,e:=typedIRInterfaceDiagnosticDirect(p,q,d.Go,"value",map[types.Type]bool{});if e!=nil{t.Fatal(e)};if direct{continue}
   classes[typedIRDiagnosticBackingClass(p,q,d.Go)]++
  }}
  if classes[row.class]==0{t.Fatal("actual diagnostic backing class missing",row.class)}
  if row.name=="canonical-independent-byte-bool-and-zero-values"&&(classes[typedIRDiagnosticBackingByte]!=4||classes[typedIRDiagnosticBackingZeroBase]!=2){t.Fatal("wrong actual canonical byte/zero tag inventory",classes)}
  if row.class==typedIRDiagnosticBackingEscapingInteger||row.class==typedIRDiagnosticBackingEscapingSlice{
   witnessed:=false
   for _,d:=range q.dynamic{if d==nil||!q.boxed[d.ID]||typedIRDiagnosticBackingClass(p,q,d.Go)!=row.class{continue}
    boxes,ok:=typedIRDiagnosticActualBoxes(p,q,d.Go)
    if !ok||len(boxes)!=2{t.Fatal("missing two independent actual concrete boxes")}
    for _,site:=range boxes{if !typedIRDiagnosticEscapingBox(p,site,d.Go){t.Fatal("actual direct escaping runtime box not validated")}}
    witnessed=true
   }
   if !witnessed{t.Fatal("no actual escaped runtime value witness")}
  }
  err=emitTypedIR(p,q)
  if row.refuse{
   if err==nil||!strings.Contains(err.Error(),row.marker){t.Fatal("independent unproved diagnostic relation emitted or differently refused",err)};return
  }
  if err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,row.marker)||!strings.Contains(rs,"diagnostic_header_bytes"){t.Fatal("actual checked backing emitter omitted")}
  if row.name=="canonical-independent-byte-bool-and-zero-values"&&!strings.Contains(rs,"diagnostic_zero_base_address"){t.Fatal("actual zero-sized storage class omitted")}
 })}
}
