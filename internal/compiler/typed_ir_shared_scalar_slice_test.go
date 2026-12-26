package compiler

import (
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRSharedScalarSliceTransport(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"direct-worker-scalar-slice-argument-shared-backing",`package main
func worker(s []int,done chan int){s[1]=23;done<-len(s)+cap(s)}
func main(){s:=make([]int,2,4);s[0]=7;done:=make(chan int,1);go worker(s,done);v:=<-done;println(s[0],s[1],len(s),cap(s),v)}
`,false},
  {"scalar-slice-channel-window-alias-and-close",`package main
func producer(c chan []int){s:=[]int{4,5,6};c<-s;close(c)}
func main(){c:=make(chan []int,1);go producer(c);s,ok:=<-c;t:=s[1:3:3];u:=s[1:2];t[0]=9;println(ok,len(t),cap(t),len(u),cap(u),s[1],&t[0]==&u[0]);empty,more:=<-c;println(more,empty==nil,len(empty),cap(empty))}
`,true},
  {"scalar-slice-channel-nil-nonnil-empty",`package main
func producer(c chan []uint16){var n []uint16;c<-n;c<-make([]uint16,0);c<-nil;close(c)}
func main(){c:=make(chan []uint16,3);go producer(c);a:=<-c;b:=<-c;d:=<-c;x:=a[:0];y:=b[:0:0];println(a==nil,b==nil,d==nil,x==nil,y==nil,len(x),cap(y))}
`,false},
  {"named-scalar-slice-directional-channel-header-alias",`package main
type Window []int32
func worker(in <-chan Window,out chan<- Window){s:=<-in;raw:=[]int32(s);view:=raw[1:2:3];view[0]=31;out<-Window(view)}
func main(){s:=make(Window,1,4);wide:=s[:3];wide[1]=7;in:=make(chan Window,1);out:=make(chan Window,1);go worker(in,out);in<-wide;y:=<-out;println(len(y),cap(y),wide[1],&wide[1]==&y[0],len(s),cap(s))}
`,true},
  {"bounds-static-direct-worker-and-known-view",`package main
type Window []int16
func worker(s Window,done chan int){v:=s[1:3:3];v[0]=17;done<-len(v)}
func main(){s:=make(Window,2,4);done:=make(chan int,1);go worker(s,done);println(<-done,s[1])}
`,false},
  {"bounds-unknown-received-header-zero-views",`package main
func worker(out chan []uint16){out<-[]uint16{4,9};close(out)}
func main(){out:=make(chan []uint16,1);go worker(out);s:=<-out;a:=s[:];b:=s[:0];c:=s[:0:0];println(len(a),len(b),cap(c))}
`,false},
  {"bounds-dynamic-slice-allocation-held",`package main
func worker(s []int,done chan int){done<-len(s)}
func n()int{return 2}
func main(){s:=make([]int,n());done:=make(chan int,1);go worker(s,done);println(<-done)}
`,true},
  {"bounds-dynamic-index-held",`package main
func worker(s []int,index int,done chan int){done<-s[index]}
func main(){s:=[]int{9};done:=make(chan int,1);go worker(s,0,done);println(<-done)}
`,true},
  {"bounds-dynamic-view-held",`package main
func worker(s []int,high int,done chan int){done<-len(s[:high])}
func main(){s:=[]int{7};done:=make(chan int,1);go worker(s,1,done);println(<-done)}
`,true},
  {"bounds-unknown-received-index-held",`package main
func worker(out chan []int){out<-[]int{5}}
func main(){out:=make(chan []int,1);go worker(out);s:=<-out;println(s[0])}
`,true},
  {"bounds-known-invalid-index-held",`package main
func worker(s []int,done chan int){done<-s[1]}
func main(){s:=make([]int,1);done:=make(chan int,1);go worker(s,done);println(<-done)}
`,true},
  {"shared-scalar-slice-append-held",`package main
func worker(s []int,done chan int){t:=append(s,9);done<-len(t)}
func main(){done:=make(chan int,1);s:=[]int{1,2};go worker(s,done);println(<-done)}
`,true},
  {"shared-scalar-slice-copy-held",`package main
func worker(s []int,done chan int){t:=[]int{4,5};done<-copy(s,t)}
func main(){done:=make(chan int,1);s:=[]int{1,2};go worker(s,done);println(<-done)}
`,true},
  {"shared-scalar-slice-array-view-held",`package main
func worker(s []int,done chan int){done<-s[0]}
func main(){a:=[2]int{2,3};s:=a[:];done:=make(chan int,1);go worker(s,done);println(<-done)}
`,true},
  {"shared-scalar-slice-string-conversion-held",`package main
func worker(s []byte,done chan int){done<-len(s)}
func main(){s:=[]byte("abc");done:=make(chan int,1);go worker(s,done);println(<-done)}
`,true},
  {"shared-slice-element-pointer-transport-held",`package main
func worker(s []int,out chan *int){out<-&s[0]}
func main(){s:=[]int{8};out:=make(chan *int,1);go worker(s,out);p:=<-out;println(*p)}
`,true},
  {"nested-slice-transport-held",`package main
func worker(s [][]int,done chan int){done<-s[0][0]}
func main(){s:=[][]int{{9}};done:=make(chan int,1);go worker(s,done);println(<-done)}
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
  if strings.HasPrefix(row.name,"bounds-")&&typedIRSharedScalarSliceBoundsSafe(p)==row.refuse{t.Fatal("different exact static bounds proof",row.name)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if err==nil&&plan!=nil&&plan.scalarSlices{t.Fatal("unsupported shared slice effect admitted",row.name)}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("unsupported actual shared slice source emitted",row.name)}
   return
  }
  if err!=nil||plan==nil||!plan.scalarSlices||plan.emptyInterface||plan.region!=nil||plan.parentMaps!=nil||plan.parentCalls!=nil||plan.workerGlobals!=nil{t.Fatal("different uniform shared scalar slice authority",err)}
  seenSlices,seenSpawns,seenAddresses:=0,0,0
  for _,f:=range p.Functions{
   e:=irRustEmitter{p:p,fn:f,interfaces:q,sharedPointers:plan}
   for _,v:=range f.Values[1:]{
    if _,ok:=typedIRSharedScalarSlice(p.Types[v.Type].Go,p.GoSizes);!ok{continue}
    if typedIRSharedCarrierValue(p.Types[v.Type].Go,p.GoSizes,map[types.Type]bool{},false,false){t.Fatal("old shared predicate now incorrectly grants slices")}
    if !plan.values[v.Type]||!plan.permits(p.Types[v.Type].Go,false){t.Fatal("actual shared scalar slice value not checked")}
    rt,e2:=e.rustType(v.Type);if e2!=nil||!strings.HasPrefix(rt,"crate::go_shared_memory::SharedSlice<"){t.Fatal("different actual shared slice carrier",e2)}
    seenSlices++
   }
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op==IRGo{
     if verifyTypedIRGoInstruction(p,f,i)!=nil||!typedIRGoArgumentsSendWithShared(p,f,i,plan){t.Fatal("actual direct scalar slice spawn lacks Send checked authority")}
     target:=p.Function(i.Symbol);if target==nil||typedIRGoWorkerGraphWithShared(p,target,false,false,b,plan)!=nil{t.Fatal("actual synchronized slice worker graph not checked")}
     seenSpawns++
    }
    if typedIRSharedScalarSliceAddress(p,f,i){seenAddresses++}
   }}
   if !typedIRSharedTransientProjectionSafeWithScalarSlices(p,f,nil,true){t.Fatal("actual scalar slice projection escapes transient fence")}
  }
  if seenSlices==0||seenSpawns==0{t.Fatal("actual checked shared slice value or spawn missing")}
  if (row.name=="scalar-slice-channel-window-alias-and-close"||row.name=="named-scalar-slice-directional-channel-header-alias")&&seenAddresses==0{t.Fatal("actual local backing identity observation missing")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,"crate::go_shared_memory::SharedSlice<")||!strings.Contains(rs,"std::thread::spawn(move ||")||strings.Contains(rs,"crate::go_memory::Slice<"){t.Fatal("actual shared slice emission split or lost ownership")}
 })}
}
