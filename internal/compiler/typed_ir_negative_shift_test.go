package compiler

import (
    "runtime"
    "strings"
    "testing"
)

// Actual checked source/IR and normal emitter only. The separate
// fresh qualification runs four new native/Rust commands; recurring
// package CI need not replay those processes.
func TestTypedIRNegativeShiftLanguageTrapScope(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("exact negative shift diagnostic SDK profile unavailable")
    }
    for _,row:=range []struct{name,source string;enable,refuse,legacy bool}{
        {"nested",`package main
func note(n int){println(n)}
func crash(n int){defer note(31);println(30);v:=int32(1);println(v<<n);println(32)}
func caller(n int){defer note(21);println(20);crash(n);println(22)}
func main(){defer note(11);println(10);caller(-1);println(12)}
`,true,false,false},
        {"registration",`package main
func note(n int){println(n)}
func main(){defer note(1);x:=4;n:=int8(-1);println(7);defer note(x<<n);println(8)}
`,true,false,false},
        {"namedRight",`package main
type Count int8
func note(n int){println(n)}
func crash(n Count){v:=int64(-8);println(v>>n)}
func main(){defer note(41);println(40);crash(-1);println(42)}
`,true,false,false},
        {"normal",`package main
func note(n int){println(n)}
func plain(n int){v:=2;println(v<<n)}
func normal(n int)(v int){defer note(3);base:=4;v=base<<n;return}
func main(){plain(1);println(normal(2));v:=uint32(1);n:=uint(33);println(v<<n)}
`,true,false,true},
        {"deferredShift",`package main
func note(n int){v:=1;println(v<<n)}
func main(){defer note(1);x:=4;n:=-1;println(x<<n)}
`,false,true,false},
        {"deferredDivision",`package main
func note(n int){println(12/n)}
func main(){defer note(1);x:=4;n:=-1;println(x<<n)}
`,false,true,false},
        {"dynamicDefer",`package main
func note(n int){println(n)}
func main(){f:=note;defer f(1);x:=4;n:=-1;println(x<<n)}
`,false,true,false},
        {"deferredRecursion",`package main
func note(n int){if n>0{note(n-1)}}
func main(){defer note(1);x:=4;n:=-1;println(x<<n)}
`,false,true,false},
        {"pointerStorage",`package main
func note(n int){println(n)}
func main(){defer note(1);x:=4;p:=&x;n:=-1;println(*p<<n)}
`,false,true,false},
        {"compound-0",`package main
var value uint64
func note(n int){println(n,value)}
func sample(n int) int{value=6;println(91,value);return n}
func run(n int){defer note(1);defer note(2);value<<=sample(n);println(92,value)}
func main(){value=3;run(2);println(93,value);value=7;run(-1);println(94,value)}
`,true,false,false},
        {"compound-1",`package main
type Count int8
var value int64
func note(n int){println(n,value)}
func sample(n Count) Count{value=-64;println(81,value);return n}
func run(n Count){defer note(3);defer note(4);value>>=sample(n);println(82,value)}
func main(){value=12;run(2);println(83,value);value=7;run(-1);println(84,value)}
`,true,false,false},
        {"compound-2",`package main
var value int
func note(n int){value<<=n;println(value)}
func main(){value=5;defer note(1);n:=-1;value>>=n;println(value)}
`,false,true,false},
        {"compound-3",`package main
func note(n int){println(n)}
func main(){x:=4;p:=&x;n:=-1;defer note(x);*p<<=n;println(x)}
`,false,true,false},
        {"knownNonnegative",`package main
func note(n int){println(n)}
func main(){defer note(1);x:=4;p:=&x;println(*p<<2)}
`,false,false,false},
        {"noDefer",`package main
func main(){x:=4;n:=1;println(x<<n)}
`,false,false,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=diagnosticCheckedCommand(t,row.source)
            p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
            inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
            roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different local dynamic owner: %v",err)}
            q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
            if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
            roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different dynamic method roots: %v",err)}
            if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
            if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
            if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
            if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
            tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b,planner:q}
            plan:=prepareTypedIRNegativeShift(p,q,tx)
            if row.enable{
                if plan==nil||!plan.enabled||len(plan.potential)!=1||len(plan.sites)!=1||!typedIRNegativeShiftSDK(p){
                    t.Fatal("missing exact active-frame negative shift marker plan")
                }
                for key,site:=range plan.sites{
                    marker,err:=plan.marker(p,key.fn,key.block,key.index,site.op,site.left,site.right)
                    if err!=nil||!marker{t.Fatalf("different checked site route: %v",err)}
                    if marker,err=plan.marker(p,key.fn,key.block,key.index,site.op,site.left,0);err==nil||marker{
                        t.Fatal("detached changed actual shift operand admitted")
                    }
                    if strings.HasPrefix(row.name,"compound-"){
                        actual:=key.fn.Blocks[key.block].Instrs[key.index]
                        count:=typedIRMethodSiteValueType(p,key.fn,site.right)
                        owner:=p.SourcePackage(key.fn.Package)
                        if !typedIRNegativeShiftCompoundSite(p,b,owner,key.fn,key.block,key.index,actual,count){
                            t.Fatal("missing actual compound slot transaction proof")
                        }
                        store:=&key.fn.Blocks[key.block].Instrs[key.index+1]
                        original:=*store
                        store.Places=[]IRPlaceID{0}
                        accepted:=typedIRNegativeShiftCompoundSite(p,b,owner,key.fn,key.block,key.index,actual,count)
                        *store=original
                        if accepted{t.Fatal("different actual compound destination admitted")}
                    }
                }
            }else if row.refuse{
                if plan==nil||plan.enabled||len(plan.potential)==0{t.Fatal("unproved active-frame runtime trap lost refusal disposition")}
            }else if plan!=nil{t.Fatal("no possible active language trap acquired marker/refusal")}
            err=emitTypedIR(p,q)
            if row.refuse{
                got,ok:=err.(*irRustError)
                if !ok||got.message!="negative signed shift may unwind a deferred source frame outside the checked language-trap profile"||
                    got.span.File==0||len(p.Compiler.files)!=0{t.Fatalf("actual unsupported active-frame renderer did not refuse atomically: %v",err)}
                return
            }
            if err!=nil{t.Fatal(err)}
            mapped:=string(p.Compiler.files["src/go/program.rs"]);main:=string(p.Compiler.files["src/main.rs"])
            if mapped==""||main==""{t.Fatal("missing actual emitted command")}
            if strings.Contains(mapped,"crate::typed_ir_goexit::negative_shift()")!=row.enable||
                strings.Contains(main,"crate::typed_ir_goexit::run_negative_shift_command")!=row.enable{
                t.Fatal("actual marker and command boundary differ from checked disposition")
            }
            if row.legacy&&!strings.Contains(mapped,`panic!("negative Go shift count")`){t.Fatal("ordinary non-active legacy shift route unexpectedly changed")}
        })
    }
}
