package compiler

import (
 "go/token"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

func TestTypedIRSelectedReceiveEquality(t *testing.T){
 rows:=[]struct{name,source string;sites int;nominal,worker bool}{
  {"ordered-select-send-receive-payloads",`package main
type Word int32
type Other int32
func feed(c chan any,done chan bool){ c<-Word(7);done<-true }
func main(){
 c:=make(chan any,1);var dead chan any;done:=make(chan bool,1)
 go feed(c,done);<-done
 select{
 case dead<-Other(8):println(99)
 case <-dead:println(98)
 case v,ok:=<-c:println(ok,v==Word(7),v!=Other(7))
 }
}
`,2,false,false},
  {"nominal-channel-elements-separate-inventories",`package main
type First interface{}
type Second interface{}
type Red int32
type Blue int32
func feed(a chan First,b chan Second,ready chan int,ack chan bool){
 a<-Red(9);ready<-1;<-ack;b<-Blue(9);close(b);ready<-2
}
func main(){
 a:=make(chan First,1);b:=make(chan Second,1);ready:=make(chan int);ack:=make(chan bool)
 go feed(a,b,ready,ack);<-ready
 select{case x:=<-a:println(x==Red(9),x==Blue(9));case <-b:println(99)}
 ack<-true;<-ready
 select{case x,ok:=<-b:println(ok,x==Blue(9),x==Red(9));case <-a:println(98)}
 select{case x,ok:=<-b:println(ok,x==nil);default:println(97)}
}
`,4,true,false},
  {"select-assign-to-existing-header",`package main
type Pixel [2]uint16
func feed(c chan any,ready chan bool){ p:=Pixel{3,5};c<-p;p[0]=99;close(c);ready<-true }
func main(){
 c:=make(chan any,1);var never chan any;done:=make(chan bool,1);go feed(c,done)
 var kept any=uint16(21)
 select{case kept=<-never:default:}
 <-done
 select{case kept=<-c:default:println(99)}
 println(kept==Pixel{3,5},kept!=Pixel{99,5})
 var more bool
 select{case kept,more=<-c:println(kept==nil,more)}
}
`,2,false,false},
  {"worker-selected-receive-comparison",`package main
type Small int16
func inspect(c chan any,done chan int){
 c<-Small(-12)
 select{case v,ok:=<-c:if ok{if v==Small(-12){done<-17;return}};done<-99}
}
func main(){c:=make(chan any,1);done:=make(chan int,1);go inspect(c,done);println(<-done)}
`,1,false,true},
  {"selected-pointer-dynamic-refusal",`package main
func feed(c chan any){var p *int;c<-p}
func main(){c:=make(chan any,1);go feed(c);select{case x:=<-c:println(x==nil,x==x)}}
`,0,false,false},
  {"selected-and-opaque-parameter-refusal",`package main
func feed(c chan any){c<-int32(5)}
func check(c chan any,x any){select{case v:=<-c:println(v==x)}}
func main(){c:=make(chan any,1);go feed(c);check(c,int32(5))}
`,0,false,false},
  {"mixed-select-carrier-refusal",`package main
func feed(c chan any){c<-int32(5)}
func main(){
 c:=make(chan any,1);var other chan int;go feed(c)
 select{case v:=<-c:println(v==int32(5));case <-other:println(99)}
}
`,0,false,false},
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
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{
    if row.sites==0&&strings.Contains(err.Error(),"select"){return}
    t.Fatal(err)
   }
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if row.sites==0{
    if err==nil||shared!=nil{t.Fatal("uncertified selected comparison granted")}
    return
   }
   if err!=nil||shared==nil||shared.equal==nil{t.Fatalf("missing checked select equality: %v",err)}
   if len(shared.equal.sites)!=row.sites{t.Fatalf("checked comparison count %d, need %d",len(shared.equal.sites),row.sites)}
   goodTags,emptyTags:=0,0
   for k,site:=range shared.equal.sites{
    if (k.f!=p.Function(p.Entry))!=row.worker{t.Fatal("wrong comparison owner")}
    actual:=k.f.Blocks[k.b].Instrs[k.j]
    a,ok:=shared.equal.at(k.f,k.b,k.j,actual)
    if !ok||actual.Op!=IRBinary||(actual.Token!=token.EQL&&actual.Token!=token.NEQ)||!types.Comparable(p.Types[a.ins.Type].Go){t.Fatal("different checked equality")}
    if len(site.common)==0{emptyTags++}else{goodTags++}
   }
   if goodTags==0||row.nominal&&(goodTags!=2||emptyTags!=2){t.Fatal("wrong per-element nominal inventory")}
   receives:=0
   for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op!=IRSelectCommit{continue}
    if err:=shared.verifySelectSite(p,f,i);err!=nil{t.Fatal(err)}
    if _,ok:=typedIRSharedSelectedReceiveChannel(shared,f,i,i.Results[0]);ok{t.Fatal("choice is not a dynamic payload")}
    at:=1
    for _,sc:=range i.SelectCases{
     if sc.Send!=0{continue}
     receives++
     if channel,ok:=typedIRSharedSelectedReceiveChannel(shared,f,i,i.Results[at]);!ok||channel!=sc.Channel{t.Fatal("wrong selected receive source")}
     if _,ok:=typedIRSharedSelectedReceiveChannel(shared,f,i,i.Results[at+1]);ok{t.Fatal("status is not a dynamic payload")}
     bad:=i;bad.Results=append([]IRValueID(nil),i.Results...);bad.Results[at]=i.Results[0]
     if _,ok:=typedIRSharedSelectedReceiveChannel(shared,f,bad,bad.Results[at]);ok{t.Fatal("forged duplicate result admitted")}
     at+=2
    }
   }}}
   if receives==0{t.Fatal("no reached select receive")}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   for _,marker:=range []string{"std::thread::spawn(move ||",".equal_concrete::<",".tag()","crate::go_channel::select_ready_case("}{if !strings.Contains(rs,marker){t.Errorf("missing actual selected dynamic equality %s",marker)}}
 })}
}
