package compiler

import (
 "go/types"
 "runtime"
 "testing"
)

func TestTypedIRSharedCompilerBooleanTemps(t *testing.T){
 rows:=[]struct{name,source string;refuse,empty bool}{
  {"worker-short-circuit-observed-evaluation",`package main
type Marker int16
type Other int16
func probe(n int)int{println(n);return n}
func inspect(c chan any,done chan bool){
 c<-Marker(5);x:=<-c
 if x==Marker(5)&&x!=Other(5){println(10)}
 if x==Other(5)&&probe(20)==20{println(99)}
 if x==Marker(5)||probe(30)==30{println(11)}
 if x==Other(5)||probe(40)==40{println(12)}
 done<-true
}
func main(){c:=make(chan any,1);done:=make(chan bool,1);go inspect(c,done);<-done}
`,false,true},
  {"shared-pointer-entry-short-circuit",`package main
func set(p *int,done chan bool){*p=3;done<-true}
func record(n int)int{println(n);return n}
func main(){
 x:=0;done:=make(chan bool,1);go set(&x,done);<-done
 if x==3&&x<5{println(13)}
 if x==0||record(20)==20{println(14)}
 if x==3||record(99)==99{println(15)}
}
`,false,false},
  {"nested-worker-boolean-joins",`package main
type Value uint16
type Different uint16
func inspect(c chan any,done chan bool){
 c<-Value(6);x:=<-c
 if (x==Value(6)&&x!=Different(6))||(x==Different(6)&&x==Value(7)){println(61)}
 if (x==Value(8)||x==Different(6))&&(x==Value(6)||x!=Value(6)){println(99)}else{println(62)}
 done<-true
}
func main(){c:=make(chan any,1);done:=make(chan bool,1);go inspect(c,done);<-done}
`,false,true},
  {"synthetic-bool-does-not-grant-dynamic-pointer-equality",`package main
func feed(c chan any){var p *int;c<-p}
func main(){c:=make(chan any,1);go feed(c);x:=<-c;if x==nil||x==x{println(8)}}
`,true,true},
  {"synthetic-bool-does-not-grant-worker-global",`package main
var value=9
func worker(p *int,ready chan bool){if value==9&&*p==0{*p=3};ready<-true}
func main(){x:=0;done:=make(chan bool,1);go worker(&x,done);<-done;println(x)}
`,true,false},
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
   temps:=prepareTypedIRSharedBoolTemps(p,q)
   count:=0
   for f,slots:=range temps.slots{for id:=range slots{
    count++;sym:=p.Symbols[id]
    if sym.Object!=nil||!types.Identical(p.Types[sym.Type].Go,types.Typ[types.UntypedBool])||typedIRSharedCarrierValue(p.Types[sym.Type].Go,p.GoSizes,map[types.Type]bool{},true,row.empty){t.Fatal("ordinary untyped variable storage widened")}
    var object types.Object
    for _,id:=range f.Params{if p.Symbols[id].Object!=nil{object=p.Symbols[id].Object;break}}
    if object==nil{for _,id:=range f.Locals{if p.Symbols[id].Object!=nil{object=p.Symbols[id].Object;break}}}
    if object==nil{t.Fatal("need actual checked object for negative temp identity control")}
    p.Symbols[id].Object=object
    fake:=prepareTypedIRSharedBoolTemps(p,q)
    p.Symbols[id]=sym
    if fake.slots[f][id]{t.Fatal("source variable mistaken for compiler-only temp")}
    tested:=false
    for bi:=range f.Blocks[1:]{block:=&f.Blocks[bi+1];for j:=range block.Instrs{
     ins:=&block.Instrs[j]
     if ins.Op!=IRLoad||len(ins.Places)!=1||f.Places[ins.Places[0]].Symbol!=id{continue}
     old:=ins.Op;ins.Op=IRAddress
     forged:=prepareTypedIRSharedBoolTemps(p,q)
     ins.Op=old
     if forged.slots[f][id]{t.Fatal("temporary address escape granted")}
     tested=true
    }}
    if !tested{t.Fatal("missing exact bool join root load")}
   }}
   if count==0{t.Fatal("no actual untyped boolean compiler temporary; test does not exercise this carrier")}
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if row.refuse{if err==nil||shared!=nil{t.Fatal("unsupported worker capability granted")};return}
   if err!=nil||shared==nil||shared.emptyInterface!=row.empty{t.Fatalf("missing checked shared worker bool storage: %v",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 })}
}
