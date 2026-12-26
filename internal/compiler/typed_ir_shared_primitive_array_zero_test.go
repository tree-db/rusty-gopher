package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Recurring checked-source emitter shape coverage, not a replay of
// the isolated native/Rust qualification. Use the actual shared profile
// trigger and compare it to an ordinary local program with new source.
func TestTypedIRSharedPrimitiveArrayZeroEmitter(t *testing.T){
    declarations:=`
type Octet uint8
type Named [3]Octet
`
    body:=`
    var named Named
    var flags [0]bool
    var signed [2]int16
    var floats [2]float32
    var doubles [1]float64
    var text [1]string
    var nested [2][2]uint8
    println(named[0],len(flags),signed[0],floats[0],doubles[0],len(text[0]),nested[0][1])
`
    for _,shared:=range []bool{false,true}{
        name:="local";if shared{name="shared"}
        t.Run(name,func(t *testing.T){
            source:="package main\n"+declarations
            if shared{source+=`func worker(p *int,c chan int){c<-*p}
func main(){anchor:=11;c:=make(chan int);go worker(&anchor,c);println(<-c)
`}else{source+="func main(){\n"}
            source+=body+"}\n"
            p:=diagnosticCheckedCommand(t,source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",
                GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different ordinary source graph: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different ordinary dynamic graph: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            plan,err:=prepareTypedIRSharedPointers(p,q)
            if err!=nil||(plan!=nil)!=shared{t.Fatalf("different actual shared carrier activation: %v",err)}
            e:=irRustEmitter{p:p,fn:p.Function(p.Entry),interfaces:q,sharedPointers:plan}
            if e.fn==nil{t.Fatal("missing actual main")}
            checks:=map[string]struct{typ,repeat string}{
                "named":{"crate::go_memory::Array<u8, 3>","crate::go_memory::Array::<u8, 3>([0; 3])"},
                "flags":{"crate::go_memory::Array<bool, 0>","crate::go_memory::Array::<bool, 0>([false; 0])"},
                "signed":{"crate::go_memory::Array<i16, 2>","crate::go_memory::Array::<i16, 2>([0; 2])"},
                "floats":{"crate::go_memory::Array<f32, 2>","crate::go_memory::Array::<f32, 2>([0.0; 2])"},
                "doubles":{"crate::go_memory::Array<f64, 1>","crate::go_memory::Array::<f64, 1>([0.0; 1])"},
                "text":{"crate::go_memory::Array<Vec<u8>, 1>",""},
                "nested":{"crate::go_memory::Array<crate::go_memory::Array<u8, 2>, 2>",""},
            }
            found:=map[string]bool{}
            for _,id:=range e.fn.Locals{
                row:=p.Symbols[id];check,ok:=checks[row.Name];if !ok{continue}
                found[row.Name]=true
                ty,err:=e.rustType(row.Type)
                if err!=nil||ty!=check.typ{t.Fatalf("actual %s array carrier %q: %v",row.Name,ty,err)}
                want:="<"+check.typ+">::default()"
                if shared&&check.repeat!=""{want=check.repeat}
                zero,handled,err:=e.memoryZero(row.Type)
                if err!=nil||!handled||zero!=want{t.Fatalf("actual %s zero %q want %q: %v",row.Name,zero,want,err)}
                slot,handled,err:=e.memorySlotInit(id,"")
                if err!=nil||!handled||slot!=e.placeCarrier()+"::new("+want+")"{t.Fatalf("actual %s fresh slot zero %q: %v",row.Name,slot,err)}
                if _,ok:=e.sharedPrimitiveArrayZero(row.Type,"different physical array");ok{t.Fatal("mismatched physical array admitted")}
            }
            if len(found)!=len(checks){t.Fatalf("different actual local declaration census: %v",found)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"])
            if mapped==""{t.Fatal("missing actual mapped emitter source")}
            _,hasShared:=p.Compiler.files["src/go_shared_memory.rs"]
            if hasShared!=shared{t.Fatal("different actual shared runtime emission")}
            for name,check:=range checks{
                want:="<"+check.typ+">::default()"
                if shared&&check.repeat!=""{want=check.repeat}
                if !strings.Contains(mapped,want){t.Fatalf("actual emitter lost %s zero path %q",name,want)}
                if !shared&&check.repeat!=""&&strings.Contains(mapped,check.repeat){t.Fatalf("ordinary %s unexpectedly used shared repeat",name)}
            }
        })
    }
}
