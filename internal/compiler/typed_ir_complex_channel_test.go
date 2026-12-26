package compiler

import(
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRDirectComplexChannelWorkerProfile(t *testing.T){
 t.Setenv("GOCOMPILEDEBUG","")
 t.Setenv("GOEXPERIMENT","")
 for _,row:=range []struct{name,source,refusal string}{
  {"unbuffered-named",`package main
type Z complex64
type Link chan Z
func worker(out chan<- Z){
 x:=float32(3);zero:=float32(0)
 out<-Z(complex(x,-zero))
 y:=Z(complex(x,2))
 out<-y+Z(1+1i)
 close(out)
}
func main(){
 c:=make(Link);go worker(c)
 a:=<-c;b:=<-c;<-c;z,ok:=<-c
 println(a,b,z,ok)
 println(real(a),imag(a),real(b),imag(b))
}
`,""},
  {"buffered-close",`package main
func worker(c chan complex128,done chan bool){
 x:=float64(7);y:=float64(-2)
 c<-complex(x,y);c<-complex(-4,5);close(c);done<-true
}
func main(){
 c:=make(chan complex128,2);alias:=c;done:=make(chan bool,1)
 var n chan complex128
 go worker(c,done);<-done
 println(c==alias,c==n,len(c),cap(c))
 var r <-chan complex128=c
 a,ok:=<-r;println(a,ok)
 b,ok:=<-r;println(b,ok)
 z,ok:=<-r;println(z,ok)
}
`,""},
  {"aggregate-argument",`package main
func worker(c chan complex64,a [1]complex64){c<-a[0]}
func main(){c:=make(chan complex64);go worker(c,[1]complex64{2+3i});println(<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"nested-carrier",`package main
func worker(c chan [1]complex64){c<-[1]complex64{2+1i}}
func main(){c:=make(chan [1]complex64);go worker(c);a:=<-c;println(a[0])}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"bare-complex-argument",`package main
func worker(c chan complex64,z complex64){c<-z}
func main(){c:=make(chan complex64);go worker(c,2+1i);println(<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"global-read",`package main
var z complex128=2+3i
func worker(c chan complex128){c<-z}
func main(){c:=make(chan complex128);go worker(c);println(<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"ordinary-box",`package main
func worker(c chan complex64){
 var x any=3
 println(x.(int));c<-2+3i
}
func main(){c:=make(chan complex64);go worker(c);println(<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"closure-adjacent",`package main
func worker(c chan complex64){c<-2+3i}
func main(){c:=make(chan complex64);go worker(c);println(<-c)
 d:=make(chan bool,1);go func(){d<-true}();println(<-d)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"complex-select",`package main
func worker(c chan complex64){select{case c<-2+3i:default:};close(c)}
func main(){c:=make(chan complex64,1);go worker(c);println(<-c)}
`,"concurrent select requires Send-compatible checked channel elements"},
  {"defer-worker",`package main
func noop(){}
func worker(c chan complex64){defer noop();c<-2+3i}
func main(){c:=make(chan complex64);go worker(c);println(<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"no-transport-trigger",`package main
func worker(c chan bool){c<-true}
func main(){c:=make(chan bool);go worker(c);var z complex64=2+3i;println(z,<-c)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
  {"local-complex-channel-no-transport",`package main
func worker(done chan bool){done<-true}
func main(){c:=make(chan complex64,1);c<-2+3i;println(<-c);done:=make(chan bool);go worker(done);println(<-done)}
`,"typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{
    if row.name!="local-complex-channel-no-transport"&&row.refusal!=""&&strings.Contains(err.Error(),row.refusal){return}
    t.Fatal(err)
   }
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{
    if row.name!="local-complex-channel-no-transport"&&row.refusal!=""&&strings.Contains(err.Error(),row.refusal){return}
    t.Fatal(err)
   }
   if row.name=="local-complex-channel-no-transport"{
    local,goCalls:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
     if i.Op==IRChanSend||i.Op==IRChanRecv{
      if _,ok:=typedIRDirectComplexChannel(p.Types[i.Type].Go);ok{local++}
     }
     if i.Op==IRGo{
      goCalls++
      if err=verifyTypedIRGoInstruction(p,f,i);err!=nil{t.Fatal(err)}
      for _,v:=range i.Inputs{
       if _,ok:=typedIRDirectComplexChannel(p.Types[f.Values[v].Type].Go);ok{t.Fatal("negative fixture sampled a complex channel")}
      }
     }
    }}}
    if local!=2||goCalls!=1{t.Fatalf("different actual local unrelated transport fixture: %d/%d",local,goCalls)}
   }
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if err!=nil||shared!=nil{t.Fatalf("unexpected shared carrier: %v",err)}
   qualified,err:=prepareTypedIRComplexScalars(p,nil)
   if row.refusal!=""{
    if qualified||err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual complex refusal: %v",err)}
    if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual emission refusal: %v",err)}
    if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("refusal emitted command")}
    return
   }
   if err!=nil||!qualified{t.Fatalf("actual direct complex channel profile refused: %v",err)}
   spawns,sends,receives,commaOK:=0,0,0,0
   for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
    switch i.Op{
    case IRGo:
     spawns++
     if err=verifyTypedIRGoInstruction(p,f,i);err!=nil{t.Fatal(err)}
     if typedIRGoArgumentsSend(p,f,i)||!typedIRGoArgumentsSendWithProfiles(p,f,i,nil,true){t.Fatal("complex channel Send authority was not limited to prepared profile")}
     changed:=i;changed.Inputs=append([]IRValueID(nil),i.Inputs...);changed.Inputs[0]=0
     if typedIRGoArgumentsSendWithProfiles(p,f,changed,nil,true){t.Fatal("invalid sampled channel accepted")}
    case IRChanSend,IRChanRecv:
     typ:=p.Types[i.Type].Go
     if _,ok:=typedIRDirectComplexChannel(typ);!ok{continue}
     if typedIRThreadValue(typ,map[types.Type]bool{}){t.Fatal("generic recursive Send unexpectedly admitted direct complex channel")}
     if i.Op==IRChanSend{sends++}else{
      receives++
      if len(i.Results)==2{commaOK++}
     }
    }
   }}}
   if spawns!=1||sends!=2||receives<3||commaOK==0{t.Fatalf("different actual transport census: %d %d %d %d",spawns,sends,receives,commaOK)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   for _,marker:=range []string{"std::thread::spawn",".send(",".recv_with(","crate::go_complex_scalar::"}{
    if !strings.Contains(mapped,marker){t.Fatalf("actual direct channel renderer missing %s",marker)}
   }
   for _,path:=range []string{"src/go_complex_scalar.rs","src/go_channel.rs"}{
    if _,exists:=p.Compiler.files[path];!exists{t.Fatalf("missing actual scalar/channel asset %s",path)}
   }
   if _,exists:=p.Compiler.files["src/go_shared_memory.rs"];exists{t.Fatal("unexpected shared place ownership")}
  })
 }
 for _,kind:=range []types.BasicKind{types.Complex64,types.Complex128}{
  scalar:=types.Typ[kind];direct:=types.NewChan(types.SendRecv,scalar)
  if _,ok:=typedIRDirectComplexChannel(direct);!ok{t.Fatal("typed direct scalar channel missed")}
  for _,typ:=range []types.Type{scalar,types.NewArray(scalar,1),types.NewChan(types.SendRecv,types.NewArray(scalar,1)),types.NewChan(types.SendRecv,direct)}{
   if _,ok:=typedIRDirectComplexChannel(typ);ok||typedIRThreadValue(typ,map[types.Type]bool{}){t.Fatal("nested or bare complex Send carrier admitted")}
  }
 }
}
