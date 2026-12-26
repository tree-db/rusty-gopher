package compiler

import (
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRBuiltinSliceDiagnosticScope(t *testing.T){
    for _,row:=range []struct{name,source,refusal string}{
        {"slice-header-int-alias-window",`package main
func main(){
 var nils []int
 empty:=make([]int,0)
 hidden:=make([]int,0,4)
 base:=[]int{10,20,30,40};alias:=base;view:=base[1:3];zero:=base[2:2]
 tight:=base[4:4:4];other:=[]int{90,91}
 arr:=[4]int{1,2,3,4};av:=arr[:];aw:=arr[1:3]
 pzero:=(*[0]int)(base);zview:=pzero[:]
 println("nil",nils)
 println("empty",empty)
 println("hidden",hidden)
 println("base",base)
 println("alias",alias)
 println("view",view)
 println("zero",zero)
 println("tight",tight)
 println("other",other)
 println("array",av)
 println("arrwindow",aw)
 println("zeroarray",zview)
 println("p0",&base[0])
 println("p1",&base[1])
 println("arrayptr",&arr[0])
 print("joined=",base,"\n")
}
`,""},
        {"slice-header-primitive-widths",`package main
type Small int16
type Named []Small
func main(){
 a:=Named{2,4,6};b:=a[1:];bytes:=[]byte{7,8,9};bv:=bytes[2:];f:=[]float32{1,2,3,4};fv:=f[1:3]
 println("named",a)
 println("namedview",b)
 println("namedptr",&a[1])
 println("bytes",bytes)
 println("byteview",bv)
 println("byteptr",&bytes[2])
 println("float",f)
 println("floatview",fv)
 println("floatptr",&f[1])
}
`,""},
        {"slice-print-nonprimitive-string",`package main
func main(){a:=[]string{"a","b"};println("string",a)}
`,"scalar print formatting not yet lowered for []string"},
        {"slice-print-zero-size-element",`package main
func main(){a:=make([]struct{},2);println("zero",a)}
`,"scalar print formatting not yet lowered for []struct{}"},
        {"slice-print-pointer-bearing-element",`package main
func main(){x:=8;a:=[]*int{&x};println("ptrs",a)}
`,"scalar print formatting not yet lowered for []*int"},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local method roots: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            err=emitTypedIR(p,q)
            if row.refusal!=""{
                if err==nil||!strings.Contains(err.Error(),row.refusal){t.Fatalf("different actual source refusal: %v",err)}
                if len(p.Compiler.files["src/go/program.rs"])!=0{t.Fatal("refused diagnostic published source")}
                return
            }
            if err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"])
            if !strings.Contains(mapped,".diagnostic_header_bytes()")||!strings.Contains(mapped,".diagnostic_address_bytes()")||
                len(p.Compiler.files["src/go_memory.rs"])==0||len(p.Compiler.files["src/go_shared_memory.rs"])!=0{t.Fatal("missing actual local slice diagnostic source")}
        })
    }
}
