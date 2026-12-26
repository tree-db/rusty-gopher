package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRParentMapLiteralNilSends(t *testing.T){
 rows:=[]struct{name,source string;sends,nils,types int}{
  {"bare-nil-direct",`package main
var book=map[int]int{1:4}
func emit(out chan any){out<-nil}
func main(){ch:=make(chan any);go emit(ch);book[1]=6;x:=<-ch;println(x==nil,book[1])}
`,1,1,0},
  {"nil-only-select",`package main
var counts=map[int]int{2:8}
func choose(c chan any){var off chan any;select{case c<-nil:case off<-nil:}}
func main(){ch:=make(chan any);go choose(ch);x:=<-ch;println(x==nil,counts[2])}
`,2,2,0},
  {"scalar-and-converted-nil",`package main
var book=map[int]int{1:3}
func both(out chan any){out<-int16(23);out<-any(nil)}
func main(){c:=make(chan any);go both(c);n:=(<-c).(int16);isnil:=(<-c)==nil;println(n,isnil,book[1])}
`,2,1,1},
  {"opaque-loaded-nil",`package main
var m=map[int]int{2:8}
func emit(c chan any){var box any;c<-box}
func main(){c:=make(chan any);go emit(c);println((<-c)==nil,m[2])}
`,0,0,0},
  {"boxed-nil-pointer",`package main
var m=map[int]int{2:8}
func emit(c chan any){var p *int;c<-p}
func main(){c:=make(chan any);go emit(c);v:=<-c;println(v==nil,m[2])}
`,0,0,0},
  {"shadowed-nil-variable",`package main
var m=map[int]int{2:8}
func emit(c chan any){var nil any;c<-nil}
func main(){c:=make(chan any);go emit(c);println((<-c)==nil,m[2])}
`,0,0,0},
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
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if row.sends==0{
     // These source fixtures are actual zero-initialized shared local
     // headers (or a boxed typed nil pointer), not literal-nil proofs.
     // The independently confined package map now no longer requires the
     // old scalar/literal-only transport provider.
     w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
     if old:=prepareTypedIRParentMaps(p,q);old!=nil{t.Fatal("older literal-only transport proof widened")}
     if row.name=="boxed-nil-pointer"{
       w.send(w.fn("emit"),types.NewPointer(types.Typ[types.Int]),false,true,false,1)
       w.emit("crate::go_map::Map<","crate::go_shared_empty_interface::SharedInterface::boxed")
     }else{
       w.send(w.fn("emit"),nil,true,false,false,1)
       w.emit("crate::go_map::Map<")
     }
     return
   }
   if err!=nil||shared==nil||shared.parentMaps==nil{t.Fatalf("missing parent-local map and nil proof: %v",err)}
   m:=shared.parentMaps
   if m.sendCount!=row.sends||m.nilSends!=row.nils||len(m.cases)!=row.types{
      t.Fatalf("send family: got %d sites, %d nil, %d concrete; want %d/%d/%d",m.sendCount,m.nilSends,len(m.cases),row.sends,row.nils,row.types)
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface::nil()")||!strings.Contains(rs,"crate::go_memory::Place<crate::go_map::Map<")||strings.Contains(rs,"SharedPlace<crate::go_map::Map<"){t.Fatal("wrong nil or map representation")}
 })}
}
