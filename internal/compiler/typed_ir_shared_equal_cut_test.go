package compiler

import (
 "go/token"
 "go/types"
 "runtime"
 "strings"
 "testing"
)
func TestTypedIRFiniteSharedEquality(t *testing.T) {
 rows:=[]struct{name,source string;count int}{
  {"nominal-tag-vs-same-rust-u32",`package main
type Red uint32
type Green uint32
type Same = Red
func deliver(c chan any){select{case c<-Red(17):};c<-Green(17);close(c)}
func main(){
 c:=make(chan any);go deliver(c)
 a:=<-c;b:=<-c;z:=<-c
 println(a==Same(17),a==Green(17),a==b,b==Green(17),z==nil,z!=a)
}
`,5},
  {"copied-array-value-and-tag",`package main
type Pixel [2]int16
type Other [2]int16
func publish(c chan any){a:=Pixel{6,-3};c<-a;a[0]=9;c<-a;c<-Other{6,-3}}
func main(){
 c:=make(chan any);go publish(c);a:=<-c;b:=<-c;d:=<-c
 println(a==Pixel{6,-3},b!=a,b==Pixel{9,-3},d==a,d==Other{6,-3})
}
`,5},
  {"ieee-header-self-and-signed-zero",`package main
func deliver(c chan any){z:=float64(0);c<-(z/z);c<-(-z)}
func main(){c:=make(chan any);go deliver(c);a:=<-c;b:=<-c;println(a==a,a!=a,b==float64(0),a==b)}
`,4},
  {"certified-nil-rebox-receive-equality",`package main
type Message interface{}
func deliver(c chan any){c<-Message(nil)}
func main(){c:=make(chan any);go deliver(c);v:=<-c;println(v==v,v!=v)}
`,2},
  {"certified-select-nil-rebox-and-scalar",`package main
type Header interface{}
func deliver(c chan any){select{case c<-Header(nil):};c<-uint16(9)}
func main(){c:=make(chan any);go deliver(c);a:=<-c;b:=<-c;println(a==a,b==uint16(9))}
`,2},
  {"opaque-loaded-header-not-certified-nil-rebox",`package main
type Message interface{}
func deliver(c chan any){var m Message;c<-m}
func main(){c:=make(chan any);go deliver(c);v:=<-c;println(v==v)}
`,0},
  {"typed-nil-pointers-not-empty-headers",`package main
func put(c chan any){var p *int;c<-p;c<-p}
func main(){c:=make(chan any);go put(c);a:=<-c;b:=<-c;println(a==nil,a==b)}
`,0},
  {"same-map-comparison-must-not-turn-false",`package main
type M map[int]int
func give(c chan any){c<-int32(7);c<-M{1:7}}
func main(){c:=make(chan any);go give(c);_ = <-c;v:=<-c;_,isInt:=v.(int);if isInt{println(v==v)};println(v!=nil)}
`,0},
  {"opaque-parameter-header-compared",`package main
func give(c chan any){c<-int32(7)}
func equal(c chan any,v any)bool{return (<-c)==v}
func main(){c:=make(chan any);go give(c);println(equal(c,int32(7)))}
`,0},
  {"captured-receiver-header",`package main
func feed(c chan any){c<-uint16(8)}
func main(){
 c:=make(chan any);go feed(c);first:=<-c;second:=make(chan any)
 go func(){second<-first}();again:=<-second;println(again==first)
}
`,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{if row.name=="captured-receiver-header"&&strings.Contains(err.Error(),"checked immutable Send"){return};t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}

  if strings.HasPrefix(row.name,"certified-"){
   cert:=typedIRParentDirectNilHeaders(p,p.SourcePackage(1));rebox:=false
   for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
    if i.Op!=IRBox||len(i.Inputs)!=1||len(i.Results)!=1||!cert[typedIRSharedInterfaceSite{f,i.Results[0]}]{continue}
    a,e:=irInterfaceValueType(p,f,i.Inputs[0]);z,e2:=irInterfaceValueType(p,f,i.Results[0])
    if e==nil&&e2==nil&&typedIRSharedEmptyInterface(a)&&typedIRSharedEmptyInterface(z)&&!types.Identical(a,z){rebox=true}
   }}}
   if !rebox{t.Fatal("not an actual checked nil rebox send")}
  }
  shared,err:=prepareTypedIRSharedPointers(p,q)
  if row.count==0{
   if err==nil||shared!=nil{t.Fatal("unsupported dynamic comparison granted")}
   return
  }
  if err!=nil||shared==nil||shared.equal==nil{t.Fatalf("missing checked shared equality: %v",err)}
  if len(shared.equal.sites)!=row.count{t.Fatalf("got %d checked physical comparison sites, want %d",len(shared.equal.sites),row.count)}
  var tags int
  for k,site:=range shared.equal.sites {
   if k.f!=p.Function(p.Entry){t.Fatal("unexpected non-entry comparison owner")}
   if k.b==0||int(k.b)>=len(k.f.Blocks)||k.j<0||k.j>=len(k.f.Blocks[k.b].Instrs){t.Fatal("no actual binary site")}
   actual:=k.f.Blocks[k.b].Instrs[k.j]
   r,ok:=shared.equal.at(k.f,k.b,k.j,actual)
   if !ok||actual.Op!=IRBinary||(actual.Token!=token.EQL&&actual.Token!=token.NEQ)||r.ins.Span!=site.ins.Span{t.Fatal("different binary site")}
   for i,id:=range site.common{if !types.Comparable(p.Types[id].Go)||i>0&&site.common[i-1]>=id{t.Fatal("noncomparable/duplicate or unordered tag")};tags++}
   // Reversing a comparison's token must not reuse this physical certificate.
   bad:=actual;if actual.Token==token.EQL{bad.Token=token.NEQ}else{bad.Token=token.EQL}
   if _,ok=shared.equal.at(k.f,k.b,k.j,bad);ok{t.Fatal("different equality token reused the certificate")}
  }
  nilOnly:=row.name=="certified-nil-rebox-receive-equality"
  if nilOnly{if tags!=0{t.Fatal("nil-only transport gained a concrete comparison tag")}}else if tags==0{t.Fatal("no actual same nominal equality route")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  markers:=[]string{"std::thread::spawn(move ||",".tag()"}
  if !nilOnly{markers=append(markers,".equal_concrete::<")}
  for _,marker:=range markers{if !strings.Contains(rs,marker){t.Errorf("missing actual equality %s",marker)}}
 })}
}
