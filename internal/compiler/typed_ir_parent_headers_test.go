package compiler

import ("go/token";"go/types";"runtime";"strings";"testing")

func TestTypedIRParentInterfaceComponents(t *testing.T){
 rows:=[]struct{name,source string;ok bool}{
  {"local-map-assert-and-startup-alias",`package main
type Score map[int]int
var book=Score{4:11}
var second=(book)
func echo(ch chan any){ch<-int16(7)}
func main(){
 var h any=second
 a,ok:=h.(Score)
 ch:=make(chan any)
 go echo(ch)
 a[4]=29
 n:=(<-ch).(int16)
 println(n,ok,book[4],h!=nil)
}
`,true},
  {"local-pointer-equality",`package main
var flags=map[int]int{1:4}
func signal(c chan any){c<-uint32(13)}
func main(){
 x:=9;y:=9
 var a any=&x;var b any=&x;var d any=&y
 same:=a==b;different:=a!=d
 c:=make(chan any);go signal(c)
 p,ok:=a.(*int);*p=18
 println((<-c).(uint32),same,different,ok,x,y,flags[1])
}
`,true},
  {"local-array-copies-and-channel",`package main
type Pair [2]int
var totals=map[int]int{2:10}
func send(c chan any){c<-uint16(5)}
func main(){
 a:=Pair{6,7};var h any=a
 a[0]=99
 var k any=Pair{6,7}
 same:=h==k
 got,ok:=h.(Pair)
 c:=make(chan any);go send(c)
 println((<-c).(uint16),same,ok,got[0],got[1],a[0],totals[2])
}
`,true},
  {"local-map-box-sent",`package main
var m=map[int]int{1:3}
func ack(c chan any){h:=<-c;if h!=nil{c<-int(4)}else{c<-int(0)}}
func main(){var box any=m;c:=make(chan any);go ack(c);c<-box;println((<-c).(int))}
`,false},
  {"local-array-select-send",`package main
var m=map[int]int{1:4}
func ack(c chan any){h:=<-c;if h!=nil{c<-int(8)}else{c<-int(0)}}
func main(){var box any=[2]int{8,2};c:=make(chan any);var off chan any;go ack(c);select{case c<-box:case off<-box:};println((<-c).(int),m[1])}
`,false},
  {"mixed-local-and-received-header",`package main
var m=map[int]int{1:8}
func give(c chan any){c<-int(3)}
func main(){c:=make(chan any);go give(c);var box any=m;println(box!=nil);box=<-c;v,ok:=box.(int);println(v,ok)}
`,false},
  {"map-header-dynamic-comparison",`package main
var m=map[int]int{1:9}
func give(c chan any){c<-int(4)}
func main(){var h any=m;var b any=int(1);c:=make(chan any);go give(c);println(h==b,(<-c).(int))}
`,false},
  {"opaque-package-initializer",`package main
var book=map[int]int{3:12}
func pass(m map[int]int)map[int]int{return m}
var alias=pass(book)
func give(c chan any){c<-int(6)}
func main(){c:=make(chan any);go give(c);println((<-c).(int),alias[3])}
`,false},
  {"function-return-escape",`package main
var book=map[int]int{1:22}
func passthrough(x any)any{return x}
func give(c chan any){c<-uint8(5)}
func main(){var local any=book;v:=passthrough(local);ch:=make(chan any);go give(ch);println(v!=nil,(<-ch).(uint8))}
`,false},
  {"parenthesized-nil-direct-and-select",`package main
var weight=map[int]int{2:17}
func signal(c chan any){c<-((nil));var off chan any;select{case c<-((nil)):case off<-(nil):}}
func main(){c:=make(chan any);go signal(c);first,second:=(<-c)==nil,(<-c)==nil;println(first,second,weight[2])}
`,true},
  {"named-interface-nil-rebox",`package main
type Message interface{}
var weight=map[int]int{3:19}
func signal(c chan Message){c<-(any(nil));var off chan Message;select{case c<-any(nil):case off<-any(nil):}}
func main(){c:=make(chan Message);go signal(c);first:=<-c;second:=<-c;println(first==nil,second==nil,weight[3])}
`,true},
  {"named-loaded-nil-refused",`package main
type Message interface{}
var weight=map[int]int{3:19}
func signal(c chan Message){var prev any;c<-(prev)}
func main(){c:=make(chan Message);go signal(c);println((<-c)==nil,weight[3])}
`,false},
  {"named-typed-nil-pointer-refused",`package main
type Message interface{}
var weight=map[int]int{3:19}
func signal(c chan Message){c<-(any((*int)(nil)))}
func main(){c:=make(chan Message);go signal(c);println((<-c)==nil,weight[3])}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   if row.name=="local-map-assert-and-startup-alias"{
     copyQ:=*q;copyQ.boxed=map[IRTypeID]bool{};for id,b:=range q.boxed{copyQ.boxed[id]=b}
     var mapID IRTypeID;for _,d:=range q.dynamic{if typedIRLocalNumericMap(p,d.ID){if mapID!=0{t.Fatal("unexpected second dynamic map")};mapID=d.ID}}
     if mapID==0||!copyQ.boxed[mapID]{t.Fatal("missing physically inventoried box")}
     delete(copyQ.boxed,mapID);nt,nd:=len(p.Types),len(copyQ.dynamic)
     cut:=prepareTypedIRParentHeaders(p,&copyQ,p.Function(p.Entry))
     if cut==nil||len(cut.values)!=0||copyQ.boxed[mapID]||len(p.Types)!=nt||len(copyQ.dynamic)!=nd{t.Fatal("header proof re-interned or authenticates a missing box")}
   }
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if !row.ok{
     if row.name=="local-map-box-sent"||row.name=="local-array-select-send"||row.name=="mixed-local-and-received-header"||row.name=="map-header-dynamic-comparison"{
       cut:=prepareTypedIRParentHeaders(p,q,p.Function(p.Entry));if cut==nil||len(cut.values)!=0||len(cut.slots)!=0||len(cut.sites)!=0{t.Fatal("bad producer/consumer or incomparable component not isolated at header frontier")}
     }
     switch row.name{
     case "local-array-select-send":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       w.send(p.Function(p.Entry),types.NewArray(types.Typ[types.Int],2),true,false,true,2)
       w.emit("crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface::boxed")
       return
     case "map-header-dynamic-comparison":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       entry:=p.Function(p.Entry)
       o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing actual directional origin proof")}
       count:=0
       for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRBinary||i.Token!=token.EQL||len(i.Inputs)!=2{continue};count++
        if !typedIRRegionRegressionOrigin(o,entry,i.Inputs[0],types.NewMap(types.Typ[types.Int],types.Typ[types.Int]))||
         !typedIRRegionRegressionOrigin(o,entry,i.Inputs[1],types.Typ[types.Int]){t.Fatal("expected finite distinct map/int tags")}
        common,ok:=o.common(entry,i);if !ok||len(common)!=0||!w.r.at(entry,block.ID,j,i){t.Fatal("actual different-tag equality not confined")}
       }}
       if count!=1{t.Fatal("missing actual map/header equality")}
       w.op(entry,IRBox,nil)
       w.emit("crate::go_map::Map<",".go_equal(")
       return
     case "opaque-package-initializer":
       // The actual pass helper is direct checked startup code, not an
       // opaque initializer. Both package roots stay in one local graph.
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"book","alias")
       w.call(w.r.census.init,w.fn("pass"),true)
       w.emit("crate::go_map::Map<")
       return
     case "function-return-escape":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"book")
       w.call(p.Function(p.Entry),w.fn("passthrough"),true)
       w.emit("crate::go_map::Map<","crate::go_interface::InterfaceValue")
       return
     case "named-loaded-nil-refused","named-typed-nil-pointer-refused":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"weight")
       if old:=prepareTypedIRParentMaps(p,q);old!=nil{t.Fatal("old source-literal nil gate widened")}
       if row.name=="named-loaded-nil-refused"{
         w.send(w.fn("signal"),nil,true,false,false,1)
         w.emit("crate::go_map::Map<")
       }else{
         w.send(w.fn("signal"),types.NewPointer(types.Typ[types.Int]),false,true,false,1)
         w.emit("crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface::boxed")
       }
       return
     }
     if err==nil||shared!=nil{t.Fatal("unsafe/unproved local header flow accepted")}
     return
   }
   if row.name=="parenthesized-nil-direct-and-select"||row.name=="named-interface-nil-rebox"{
     if err!=nil||shared==nil||shared.parentMaps==nil{t.Fatalf("missing nil send/rebox provenance: %v",err)}
     m:=shared.parentMaps;if m.sendCount!=3||m.nilSends!=3||len(m.cases)!=0{t.Fatalf("expected three source-checked nil send sites; got %d/%d/%d",m.sendCount,m.nilSends,len(m.cases))}
     if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
     return
   }
   if err!=nil||shared==nil||shared.parentMaps==nil||shared.headers()==nil{t.Fatalf("missing owner-local header proof: %v",err)}
   h:=shared.headers();f:=p.Function(p.Entry)
   if h.owner!=f||len(h.values)==0||len(h.slots)==0||len(h.sites)==0||shared.parentMaps.sendCount!=1||len(shared.parentMaps.cases)!=1{t.Fatalf("incomplete local/transport partition, local values/slots/sites=%d/%d/%d",len(h.values),len(h.slots),len(h.sites))}
   for _,w:=range p.Functions{if w!=f{for _,v:=range w.Values[1:]{if h.value(w,v.ID){t.Fatal("worker value classified local")}}}}
   for k:=range h.sites{if k.block==0||int(k.block)>=len(f.Blocks)||k.index<0||k.index>=len(f.Blocks[k.block].Instrs){t.Fatal("site has no original IR instruction")};i:=f.Blocks[k.block].Instrs[k.index];if i.Op==IRChanSend||i.Op==IRChanRecv||i.Op==IRSelectCommit{t.Fatal("channel instruction leaked into local header family")}}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   for _,mark:=range []string{"crate::go_interface::BoxBuilder::<","crate::go_memory::Place<crate::go_interface::InterfaceValue>","crate::go_shared_empty_interface::SharedInterface::boxed","std::thread::spawn(move ||"}{if !strings.Contains(rs,mark){t.Fatalf("missing distinct physical representation %q",mark)}}
   if strings.Contains(rs,"SharedPlace<crate::go_interface::InterfaceValue>"){t.Fatal("parent-local header placed in a shared root")}
 })}
}
