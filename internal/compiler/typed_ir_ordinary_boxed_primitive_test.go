package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIROrdinaryBoxedPrimitiveCarriers(t *testing.T){
 rows:=[]struct{name,kind,source string;refuse bool}{
  {"ordinary-boxed-named-channel-identity-and-typed-nil","channel",`package main
type Local chan int
func main(){
 c:=make(Local,1);alias:=c
 var a any=c;var b any=alias;var other any=make(Local,1);var plain any=chan int(c)
 var nc Local;var boxedNil any=nc
 x,ok:=a.(Local);_,plainOK:=a.(chan int)
 println(a==b,a==other,a==plain,boxedNil==nil,boxedNil==any(nc),ok,plainOK,x==c)
}
`,false},
  {"ordinary-boxed-directional-local-channel-non-send-elements","channel",`package main
type Inbox chan []int
func main(){
 c:=make(Inbox,1)
 var send chan<- []int=c;var receive <-chan []int=c
 var a any=send;var b any=receive;var named any=c
 s,ok:=a.(chan<- []int);_,bad:=a.(<-chan []int)
 println(a==b,a==named,a==any(send),ok,bad,s==send)
}
`,false},
  {"ordinary-boxed-complex-scalar-nominal-tags-and-assertions","complex",`package main
type Wide complex128
type Other complex128
func main(){
 var a any=Wide(3+4i);var b any=Wide(3+4i);var c any=Other(3+4i);var plain any=complex128(3+4i)
 x,ok:=a.(Wide);_,bad:=a.(Other)
 println(a==b,a==c,a==plain,ok,bad,int(real(complex128(x))),int(imag(complex128(x))))
}
`,false},
  {"ordinary-boxed-methodful-complex-ieee-and-membership","complex",`package main
type Marker interface{Mark()}
type Marked complex64
func(Marked)Mark(){}
func main(){
 z:=float32(0);nan:=z/z
 var m Marker=Marked(complex(nan,z));var erased any=m
 restored,ok:=erased.(Marker);a,yes:=erased.(Marked)
 var x any=Marked(complex(-z,z));var y any=Marked(complex(z,z))
 println(ok,yes,restored==m,restored!=m,a==a,x==y)
}
`,false},
  {"ordinary-boxed-complex-aggregate-stays-refused","complex",`package main
func main(){var a any=[1]complex64{2+3i};println(a!=nil)}
`,true},
  {"ordinary-boxed-complex-single-result-assertion-held","complex",`package main
func main(){var a any=complex64(2+3i);v:=a.(complex64);println(int(real(v)))}
`,true},
  {"boxed-complex-inside-direct-complex-worker-stays-refused","complex",`package main
func worker(c chan complex64){var a any=complex64(2+3i);v,ok:=a.(complex64);if ok{c<-v}}
func main(){c:=make(chan complex64,1);go worker(c);println(int(real(<-c)))}
`,true},
  {"boxed-channel-aggregate-comparison-stays-held","channel",`package main
type Bundle struct{ C chan int }
func main(){var a any=Bundle{C:make(chan int,1)};println(a!=nil)}
`,true},
  {"shared-empty-interface-complex-transport-stays-refused","complex",`package main
func worker(c chan any){c<-complex64(2+3i)}
func main(){c:=make(chan any,1);go worker(c);v,ok:=(<-c).(complex64);println(ok,int(real(v)))}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=diagnosticCheckedCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{
   if row.name=="shared-empty-interface-complex-transport-stays-refused"&&strings.Contains(err.Error(),"Send"){return}
   t.Fatal(err)
  }
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("membership is not dynamic invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  shared,err:=prepareTypedIRSharedPointers(p,q)
  if row.name=="shared-empty-interface-complex-transport-stays-refused"{
   if err==nil||shared!=nil{t.Fatal("ordinary scalar box granted shared complex transport")};return
  }
  if err!=nil||shared!=nil{t.Fatalf("unexpected shared carrier: %v",err)}
  qualified,err:=prepareTypedIRComplexScalarsWithInterfaces(p,nil,nil,q)
  if row.refuse&&row.kind=="complex"{
   if qualified||err==nil||!strings.Contains(err.Error(),"ordinary finite-storage"){t.Fatal("unexpected complex profile grant",err)}
   if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"ordinary finite-storage"){t.Fatal("complex refusal emitted unsupported effect",err)}
   return
  }
  if err!=nil||qualified!=(row.kind=="complex"){t.Fatalf("different checked scalar profile: %v/%t",err,qualified)}
  if row.refuse{
   if err=emitTypedIR(p,q);err==nil||!strings.Contains(err.Error(),"boxed channel aggregate comparison"){t.Fatal("direct boxed channel proof leaked through aggregate",err)}
   return
  }
  boxes,asserts:=0,0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   switch i.Op{
   case IRBox:
    if len(i.Inputs)!=1{continue}
    actual,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil||actual==nil{continue}
    if row.kind=="channel"{if _,ok:=types.Unalias(actual).Underlying().(*types.Chan);ok{boxes++}
    }else if typedIRComplexKind(actual)!=types.Invalid{
     if !typedIRComplexOrdinaryInterfaceSite(p,q,f,i){t.Fatal("exact ordinary complex box missing")};boxes++
    }
   case IRTypeAssert:
    if len(i.Results)!=2{continue}
    actual,e:=irInterfaceValueType(p,f,i.Results[0]);if e!=nil||actual==nil{continue}
    if row.kind=="channel"{if _,ok:=types.Unalias(actual).Underlying().(*types.Chan);ok{asserts++}
    }else if typedIRComplexKind(actual)!=types.Invalid{
     if !typedIRComplexOrdinaryInterfaceSite(p,q,f,i){t.Fatal("exact checked complex assertion missing")};asserts++
    }
   }
  }}}
  if boxes<2||asserts==0{t.Fatal("fixture did not exercise actual boxed primitive/checked assertion")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_interface::InterfaceValue",".go_equal(",".comparable("}{if !strings.Contains(rs,marker){t.Fatal("missing actual dynamic comparison "+marker)}}
  if row.kind=="channel"{
   if !strings.Contains(rs,"crate::go_channel::Chan<")||!strings.Contains(rs,".same("){t.Fatal("missing exact channel identity carrier")}
   if _,ok:=p.Compiler.files["src/go_channel.rs"];!ok{t.Fatal("missing linked actual channel runtime")}
  }else{
   if !strings.Contains(rs,"crate::go_complex_scalar::"){t.Fatal("missing exact complex scalar carrier")}
   if _,ok:=p.Compiler.files["src/go_complex_scalar.rs"];!ok{t.Fatal("missing actual complex runtime")}
  }
  if _,ok:=p.Compiler.files["src/go_shared_memory.rs"];ok{t.Fatal("ordinary comparison emitted shared runtime")}
 })}
}
