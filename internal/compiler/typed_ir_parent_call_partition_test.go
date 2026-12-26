package compiler

import ("runtime";"strings";"testing";"go/types")

func TestTypedIRParentOnlyCallPartition(t *testing.T){
 rows:=[]struct{name,source string;helpers []string}{
  {"parent-histogram-and-range",`package main
func score(n int) int {
 counts:=make(map[int]int)
 values:=make([]int,0,6)
 for i:=0;i<n;i++{k:=i%3;counts[k]=counts[k]+1;values=append(values,k)}
 sum:=0;for _,v:=range values{sum+=counts[v]}
 return sum
}
func emit(c chan any){c<-int16(5)}
func main(){c:=make(chan any);go emit(c);n:=score(7);println(n,(<-c).(int16))}
`,[]string{"score"}},
  {"indexed-parent-histogram",`package main
func tally(n int) int {
 counts:=make(map[int]int)
 values:=make([]int,n)
 for i:=0;i<n;i++{v:=i%4;values[i]=v;counts[v]=counts[v]+1}
 sum:=0;for _,v:=range values{sum+=counts[v]}
 return sum
}
func worker(c chan any){c<-int32(-9)}
func main(){c:=make(chan any);go worker(c);println(tally(11),(<-c).(int32))}
`,[]string{"tally"}},
  {"parent-internal-pointer-slice-abi",`package main
func bump(x *int,items []int) int { *x=*x+items[1];items[0]=items[0]+*x;return items[0]+items[1] }
func calculate(input [2]int) int {
 xs:=[]int{input[0],input[1]};n:=4
 v:=bump(&n,xs);return v+n+xs[0]
}
func send(c chan any){c<-uint16(11)}
func main(){c:=make(chan any);go send(c);println(calculate([2]int{2,3}),(<-c).(uint16))}
`,[]string{"bump","calculate"}},
  {"parent-equality-comparable-headers",`package main
func answer(n int) int {
 var a any=int32(n)
 var b any=int32(n)
 var c any=int64(n)
 if a==b && a!=c && a!=nil{return n+3}
 return 0
}
func send(c chan any){c<-uint16(5)}
func main(){c:=make(chan any);go send(c);println(answer(9),(<-c).(uint16))}
`,[]string{"answer"}},
  {"parent-equality-comparable-array-fields",`package main
func answer(n int) int {
 a:=[2]any{n,"ok"};b:=[2]any{n,"ok"}
 if a==b{return n}
 return 0
}
func send(c chan any){c<-uint8(5)}
func main(){c:=make(chan any);go send(c);println(answer(9),(<-c).(uint8))}
`,[]string{"answer"}},
  {"parent-equality-incomparable-direct",`package main
func answer(n int) int{
 xs:=[]int{n,4};var a any=xs
 if a==a{return n}
 return 0
}
func send(c chan any){c<-uint8(5)}
func main(){c:=make(chan any);go send(c);println(answer(9),(<-c).(uint8))}
`,[]string{}},
  {"parent-equality-incomparable-array-fields",`package main
func answer(n int) int{
 xs:=[]int{n,4};a:=[2]any{n,xs};b:=[2]any{n,xs}
 if a!=b{return n}
 return 0
}
func send(c chan any){c<-uint8(5)}
func main(){c:=make(chan any);go send(c);println(answer(9),(<-c).(uint8))}
`,[]string{}},
  {"parent-boxes-with-worker-input-snapshot",`package main
var values=map[int]int{0:6}
var seed uint64=14
func read(c chan any){c<-seed}
func lookup(n int)int{
 m:=map[int]int{1:n};var v any=m
 a,ok:=v.(map[int]int);if ok{a[1]=a[1]+2}
 return m[1]
}
func main(){c:=make(chan any);go read(c);println(lookup(values[0]),(<-c).(uint64))}
`,[]string{"lookup"}},
  {"helper-reached-by-both",`package main
var m=map[int]int{1:2}
func local(n int)int{x:=[]int{n,3};return x[0]+x[1]}
func worker(c chan any){c<-local(3)}
func main(){c:=make(chan any);go worker(c);println(local(m[1]),(<-c).(int))}
`,[]string{}},
  {"parent-boundary-slice",`package main
var m=map[int]int{1:2}
func calc(xs []int)int{xs[0]++;return xs[0]}
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);x:=[]int{m[1]};println(calc(x),x[0],(<-c).(int))}
`,[]string{}},
  {"parent-return-alias",`package main
var m=map[int]int{1:2}
func old(n int)*int{p:=new(int);*p=n;return p}
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);println(*old(m[1]),(<-c).(int))}
`,[]string{}},
  {"transitive-global-side-effect",`package main
var m=map[int]int{1:2};var got int=1
func bump(n int)int{got+=n;return got}
func outer(n int)int{return bump(n)}
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);println(outer(m[1]),(<-c).(int))}
`,[]string{}},
  {"indirect-helper-target",`package main
var m=map[int]int{1:2}
func calc(n int)int{a:=map[int]int{1:n};return a[1]}
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);f:=calc;println(f(m[1]),(<-c).(int))}
`,[]string{}},
  {"indirect-returned-callable-target-stays-unowned",`package main
var m=map[int]int{1:2}
func calc(n int)int{a:=map[int]int{1:n};return a[1]}
func choose()func(int)int{return calc}
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);f:=choose();println(f(m[1]),(<-c).(int))}
`,[]string{}},
  {"explicit-init-reenters-main",`package main
func init(){main()}
func cost(n int)int{m:=map[int]int{1:n};return m[1]+2}
func deliver(c chan any){c<-int16(6)}
func main(){c:=make(chan any);go deliver(c);println(cost(9),(<-c).(int16))}
`,[]string{}},
  {"separate-explicit-init-not-reaching-helper",`package main
func init(){x:=8;_ = x}
func cost(n int)int{m:=map[int]int{1:n};return m[1]+2}
func deliver(c chan any){c<-int16(6)}
func main(){c:=make(chan any);go deliver(c);println(cost(9),(<-c).(int16))}
`,[]string{"cost"}},
  {"startup-helper-global-effect",`package main
var m=map[int]int{1:2}
func calc(n int)int{a:=map[int]int{1:n};return a[1]}
var initN=calc(3)
func worker(c chan any){c<-int(7)}
func main(){c:=make(chan any);go worker(c);println(calc(1),initN,m[1],(<-c).(int))}
`,[]string{}},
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
   if row.name=="explicit-init-reenters-main"||row.name=="separate-explicit-init-not-reaching-helper"{
     if len(p.Packages)!=2||len(p.Packages[1].InitFuncs)!=1{t.Fatal("expected the actual checked explicit package init")}
     owner:=p.Function(p.Packages[1].InitFuncs[0]);if owner==nil||owner.InitOwner{t.Fatal("explicit rather than synthetic initializer required")}
     var entryCalls int
     for _,b:=range owner.Blocks[1:]{for _,i:=range b.Instrs{if i.Op==IRCall&&i.Symbol==p.Entry{entryCalls++}}}
     if want:=row.name=="explicit-init-reenters-main";(entryCalls==1)!=want{t.Fatalf("wrong actual explicit-init -> entry edge count %d",entryCalls)}
   }
   if strings.HasPrefix(row.name,"parent-equality-"){
     obj,ok:=p.SourcePackage(1).Type.Scope().Lookup("answer").(*types.Func);if !ok{t.Fatal("expected actual checked helper")}
     var fn *IRFunction
     for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==obj{if fn!=nil{t.Fatal("duplicate checked helper")};fn=f}}
     if fn==nil||!typedIRParentBodyEffects(p,b,fn){t.Fatal("unrelated parent body gate refused before equality proof")}
     want:=strings.HasPrefix(row.name,"parent-equality-comparable-")
     if got:=typedIRParentEqualityProof(p,q,fn);got!=want{t.Fatalf("checked ordinary helper equality proof = %t, want %t",got,want)}
   }
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if len(row.helpers)==0{
     if h:=prepareTypedIRParentCalls(p,q);h!=nil{t.Fatalf("held call frontier claimed parent-owned helpers: %d",len(h.helper))}
     switch row.name{
     case "parent-boundary-slice":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       w.call(p.Function(p.Entry),w.fn("calc"),true)
       w.emit("crate::go_memory::Slice<","crate::go_map::Map<")
       return
     case "parent-return-alias":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       w.call(p.Function(p.Entry),w.fn("old"),true)
       w.emit("crate::go_memory::Ptr<","crate::go_map::Map<")
       return
     case "transitive-global-side-effect":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m","got")
       w.call(p.Function(p.Entry),w.fn("outer"),false)
       w.call(w.fn("outer"),w.fn("bump"),false)
       w.op(w.fn("bump"),IRStore,func(i IRInstr)bool{return len(i.Places)==1&&w.fn("bump").Places[i.Places[0]].Symbol==w.globals["got"]})
       w.emit("crate::go_map::Map<")
       return
     case "indirect-helper-target":
       // This original source retains one checked named function in a
       // wholly private immutable local. Legacy direct-call ownership
       // still refuses it; the new complete retained callable receipt
       // independently proves this exact ordinary helper/global case.
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m")
       entry,target:=p.Function(p.Entry),w.fn("calc")
       edges,targets,ok:=typedIRRegionImmediateMethods(b)
       if !ok||len(edges)!=2||len(targets)!=1||!targets[target]||target.Receiver!=0||
          !w.r.owns(target)||w.r.owns(w.fn("worker")){t.Fatal("actual retained named calc target/worker partition differs")}
       index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
       frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
       if index==nil||frame==nil{t.Fatal("actual checked retained source frame missing")}
       formations,calls:=0,0
       for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRFuncRef{continue}
        formations++;site:=typedIRParentRegionSite{entry,block.ID,j}
        actual,sites,yes:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j})
        if !yes||actual!=target||len(sites)!=2||edges[site]!=target||!w.r.at(entry,block.ID,j,i)||
           w.r.staticFunctionTarget(entry,block.ID,j,i)!=target||!w.r.value(entry,i.Results[0]){
         t.Fatal("actual named helper formation not independently ordinary")
        }
        uses:=frame.inputUses[i.Results[0]]
        if len(uses)!=1{t.Fatal("actual sole private named initializer missing")}
        store,yes:=frame.instruction(uses[0])
        if !yes||store.Op!=IRStore||len(store.Places)!=1{t.Fatal("actual named helper not stored to a whole local")}
        slot:=entry.Places[store.Places[0]].Symbol
        if slot==0||p.Symbols[slot].Object==nil||p.Symbols[slot].Object.Name()!="f"||!w.r.slot(entry,slot){t.Fatal("actual checked immutable named local not ordinary")}
        callSite:=sites[1];call:=entry.Blocks[callSite.b].Instrs[callSite.j]
        callee,yes:=index.producer(call.Callee)
        if !yes||call.Op!=IRCall||callee.Op!=IRLoad||len(callee.Places)!=1||entry.Places[callee.Places[0]].Symbol!=slot||
           edges[callSite]!=target||w.r.staticFunctionTarget(entry,callSite.b,callSite.j,call)!=target||
           w.r.immediateMethodTarget(entry,callSite.b,callSite.j,call)!=nil||!w.r.value(entry,call.Callee)||len(call.Inputs)!=1{
         t.Fatal("actual named helper invocation did not retain exact local origin")
        }
        arg,yes:=index.producer(call.Inputs[0])
        if !yes||arg.Op!=IRMapLookup||len(arg.Places)!=1||!w.r.place(entry,arg.Places[0]){t.Fatal("actual ordinary global map argument lookup missing")}
        place:=entry.Places[arg.Places[0]]
        base,yes:=index.producer(place.Base)
        if place.Kind!=IRPlaceIndex||!yes||base.Op!=IRLoad||len(base.Places)!=1||entry.Places[base.Places[0]].Symbol!=w.globals["m"]{
         t.Fatal("actual named helper argument did not read exact ordinary global m")
        }
        calls++
       }}
       if formations!=1||calls!=1{t.Fatal("actual one retained named helper formation/call missing")}
       w.op(target,IRMapLookup,nil)
       w.emit("crate::go_callable::Func<","crate::go_map::Map<")
       return
     case "indirect-returned-callable-target-stays-unowned":
       // A helper returning a named function has an unproved callable
       // result flow; it is not the exact direct sampled local store.
       if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{t.Fatal("unproved returned callable gained a closed local receipt")}
     case "startup-helper-global-effect":
       w:=requireTypedIRGlobalRegionRegression(t,p,q,shared,err,"m","initN")
       w.call(p.Function(p.Entry),w.fn("calc"),false)
       w.call(w.r.census.init,w.fn("calc"),false)
       w.emit("crate::go_map::Map<")
       return
     }
     if err==nil||shared!=nil{t.Fatal("unowned worker/alias/indirect frontier unexpectedly admitted")}
     return
   }
   if err!=nil||shared==nil||shared.parentCalls==nil{t.Fatalf("missing parent-only call graph: %v",err)}
   h:=shared.parentCalls
   if len(h.helper)!=len(row.helpers){t.Fatalf("want %d parent helpers; got %d",len(row.helpers),len(h.helper))}
   expected:=map[*IRFunction]bool{}
   pkg:=p.SourcePackage(1)
   for _,name:=range row.helpers{
     obj,ok:=pkg.Type.Scope().Lookup(name).(*types.Func);if !ok{t.Fatal("source helper not real")}
     found:=false
     for fn:=range h.helper{if p.Symbols[fn.Symbol].Object==obj{expected[fn]=true;found=true}}
     if !found{t.Fatalf("missing exact checked helper %s",name)}
   }
   if row.name=="parent-histogram-and-range"{
     // The ordinary renderer's Go heap-growth requirement is independent
     // of the call graph. Preserve this exact first refusal as a real case.
     err=emitTypedIR(p,q)
     if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile"){t.Fatalf("lost the existing default-profile append boundary: %v",err)}
     return
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(rs,"std::thread::spawn(move ||")||!strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface"){t.Fatal("lost actual worker")}
   for _,fn:=range p.Functions{
     e:=irRustEmitter{p:p,fn:fn};start:=strings.Index(rs,"pub fn "+e.unqualified(fn.Symbol)+"(")
     if start<0{t.Fatal("missing physical counterpart")};body:=rs[start:];if next:=strings.Index(body[1:],"pub fn ");next>=0{body=body[:next+1]}
     if expected[fn]&&(strings.Contains(body,"crate::go_shared_memory::SharedPlace")||strings.Contains(body,"crate::go_shared_memory::SharedPtr")||strings.Contains(body,"crate::go_shared_empty_interface::SharedInterface")){t.Fatal("ordinary helper emitted with worker carrier")}
   }
 })}
}
