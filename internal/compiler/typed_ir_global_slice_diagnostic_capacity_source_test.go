package compiler

import (
 "go/constant"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

// The proof is source-only: the failing view's bounds need not be valid
// to prove equal descriptor capacity. No recovery or panic claim.
func TestTypedIRGlobalSliceDiagnosticCapacitySource(t *testing.T){
 for _,tc:=range []struct{name,source string; proved bool}{
 {"checked-global-make",`package main
var raw=make([]byte,5,9)
func sample(){raw[0]=7;lo,hi:=1,4;println(raw[1:3]);println(raw[lo:hi]);println(raw[3:11]);println(len(raw),cap(raw))}
func main(){sample()}
`,true},
 {"reassigned-global",`package main
var raw=make([]byte,5,9)
func main(){raw=make([]byte,5,10);println(raw[1:3])}
`,false},
 {"aliased-header",`package main
var raw=make([]byte,5,9)
func main(){p:=&raw;*p=make([]byte,5,10);println(raw[1:3])}
`,false},
 {"unproved-initializer",`package main
func width()int{return 5}
var raw=make([]byte,width(),9)
func main(){println(raw[1:3])}
`,false},
 {"unentered-header-use",`package main
var raw=make([]byte,5,9)
func unused(){raw=make([]byte,5,10)}
func main(){println(raw[1:3])}
`,false},
 }{
 t.Run(tc.name,func(t *testing.T){
    p:=diagnosticCheckedCommand(t,tc.source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
    roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local roots: %v",err)}
    q,err:=inv.finish();if err!=nil{t.Fatal(err)}
    if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
    roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
    if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    var viewed []struct{f *IRFunction; id IRValueID}
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op==IRSliceView&&len(op.Results)==1{viewed=append(viewed,struct{f *IRFunction;id IRValueID}{f,op.Results[0]})}
    }}}
    want:=1;if tc.proved{want=3}
    if len(viewed)!=want{t.Fatalf("different actual view roster %d",len(viewed))}
    for _,v:=range viewed{
        e:=irRustEmitter{p:p,fn:v.f}
        if e.sliceDiagnosticCapacity(v.id)!=tc.proved{t.Fatalf("different actual checked global descriptor proof for %v",v.id)}
    }
    if !tc.proved{return}
    src:=p.SourcePackage(1)
    obj:=src.Type.Scope().Lookup("raw").(*types.Var)
    initfn:=p.Function(p.Packages[1].InitFunction)
    if initfn==nil||p.symbolIDs[obj]==0{t.Fatal("no actual checked initializer")}
    var initConst *IRInstr
    for j:=range initfn.Blocks[1:]{block:=&initfn.Blocks[j+1];for k:=range block.Instrs{
        op:=&block.Instrs[k]
        if op.Op==IRConst&&op.Constant!=nil&&op.Constant.ExactString()=="9"{if initConst!=nil{t.Fatal("ambiguous constant")};initConst=op}
    }}
    if initConst==nil{t.Fatal("missing actual checked capacity constant")}
    saved:=initConst.Constant;initConst.Constant=constant.MakeInt64(10)
    if err=verifyTypedIR(p);err!=nil{t.Fatal("same-type changed constant should remain physically valid",err)}
    v:=viewed[0];e:=irRustEmitter{p:p,fn:v.f}
    if e.sliceDiagnosticCapacity(v.id){t.Fatal("changed physical capacity accepted against original checked initializer")}
    initConst.Constant=saved
    if !e.sliceDiagnosticCapacity(v.id){t.Fatal("restored initializer did not recover capacity proof")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    mapped:=string(p.Compiler.files["src/go/program.rs"])
    if strings.Count(mapped,".diagnostic_header_bytes()")!=3||len(p.Compiler.files["src/go_memory.rs"])==0||
       len(p.Compiler.files["src/go_shared_memory.rs"])!=0{t.Fatal("missing actual ordinary global slice diagnostic source")}
 })
 }
}
