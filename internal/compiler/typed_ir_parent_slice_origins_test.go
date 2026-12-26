package compiler

import ("go/token";"go/types";"runtime";"strings";"testing")

func TestTypedIRParentFiniteSliceInterfaceOrigins(t *testing.T){
 rows:=[]struct{name,source string;positive,variadic bool}{
  {"ordinary-variadic-constant-index-disjoint-boxed-tags",`package main
func second(values ...any)any{return values[1]}
func answer(n int)int{
 got:=second("first",[]int{n},map[int]int{1:n})
 var other any=map[int]int{2:n}
 if got==other{return 0};return n+2
}
func deliver(c chan any){c<-uint16(4)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(9),(<-c).(uint16))}
`,true,true},
  {"ordinary-readonly-slice-header-alias-and-return",`package main
type Left []int
type Right []int
func pass(values []any)[]any{return values}
func read[T any](values []any)any{alias:=values;return alias[0]}
func answer(n int)int{
 data:=[]any{Left{n},Right{n+1}}
 alias:=pass(data);got:=read[uint16](alias)
 var other any=Right{n}
 if got==other{return 0};return n+3
}
func deliver(c chan any){c<-uint8(5)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(7),(<-c).(uint8))}
`,true,false},
  {"ordinary-finite-alternative-backings-fixed-index",`package main
func pick(values []any)any{return values[1]}
func answer(n int)int{
 var values []any
 if n%2==0{values=[]any{map[int]int{1:n},int32(n)}}else{values=[]any{[]int{n},uint32(n)}}
 got:=pick(values)
 var other any=map[int]int{2:n}
 if got==other{return 0};return n+4
}
func deliver(c chan any){c<-uint16(9)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(6),answer(9),(<-c).(uint16))}
`,true,false},
  {"ordinary-explicit-variadic-spread-constant-index",`package main
func choose(values ...any)any{return values[2]}
func answer(n int)int{
 pool:=[]any{map[int]int{1:n},[]int{n},&n}
 got:=choose(pool...)
 var other any=[]int{n}
 if got==other{return 0};return n+5
}
func deliver(c chan any){c<-uint8(3)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(8),(<-c).(uint8))}
`,true,true},
  {"ordinary-mutated-slice-alias-backing-widens-tags",`package main
func read(values []any)any{return values[0]}
func answer(n int)int{
 data:=[]any{[]int{n}};alias:=data;alias[0]=map[int]int{1:n}
 got:=read(data);var other any=map[int]int{2:n}
 if n<0{if got==other{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(5)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(9),(<-c).(uint8))}
`,false,false},
  {"ordinary-unknown-slice-index-keeps-conservative-tag-set",`package main
func read(values []any,i int)any{return values[i]}
func answer(n int)int{
 data:=[]any{[]int{n},map[int]int{1:n}}
 got:=read(data,n%2);var other any=map[int]int{2:n}
 if n<0{if got==other{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(6)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(8),(<-c).(uint8))}
`,false,false},
  {"ordinary-addressed-interface-element-widens-backing",`package main
func read(values []any)any{return values[0]}
func answer(n int)int{
 data:=[]any{[]int{n}};p:=&data[0];*p=map[int]int{1:n}
 got:=read(data);var other any=map[int]int{2:n}
 if n<0{if got==other{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(7)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(4),(<-c).(uint8))}
`,false,false},
  {"ordinary-transitive-slice-formal-write-widens-backing",`package main
func alter(values []any,n int){values[0]=map[int]int{1:n}}
func read(values []any)any{return values[0]}
func answer(n int)int{
 data:=[]any{[]int{n}};alter(data,n)
 got:=read(data);var other any=map[int]int{2:n}
 if n<0{if got==other{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(8)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(3),(<-c).(uint8))}
`,false,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable root",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected demanded method",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  obj,ok:=p.SourcePackage(1).Type.Scope().Lookup("answer").(*types.Func);if !ok{t.Fatal("actual answer declaration missing")}
  var fn *IRFunction;var indexed,variadic,generic bool
  for _,f:=range p.Functions{
   if p.Symbols[f.Symbol].Object==obj{if fn!=nil{t.Fatal("duplicate actual helper body")};fn=f}
   for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op==IRLoad&&len(i.Places)==1{if _,_,ok:=typedIRParentSliceElementPlace(p,f,i.Places[0]);ok{indexed=true}}
    if target,ok:=typedIRParentDirectTarget(b,f,i);ok{
     if sig:=directFamilySignature(p,target.Signature);sig!=nil&&sig.Variadic(){variadic=true}
     if inst:=b.Graph.Instance(target.Instance);inst!=nil&&len(inst.Args)!=0{generic=true}
    }
   }}
  }
  if fn==nil||!indexed||variadic!=row.variadic||generic!=(row.name=="ordinary-readonly-slice-header-alias-and-return"){t.Fatal("fixture did not exercise checked slice projection/direct normalized call")}
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing closed directional tag inventory")}
  comparisons:=0
  for _,block:=range fn.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRBinary||i.Token!=token.EQL&&i.Token!=token.NEQ||len(i.Inputs)!=2{continue}
   at,e:=irInterfaceValueType(p,fn,i.Inputs[0]);bt,e2:=irInterfaceValueType(p,fn,i.Inputs[1])
   _,ai:=typedIRRuntimeInterface(at);_,bi:=typedIRRuntimeInterface(bt)
   if e!=nil||e2!=nil||!ai||!bi{continue}
   common,ok:=o.common(fn,i);if !ok{t.Fatal("actual comparison not joined to checked source")}
   comparisons++
   left,right:=o.rows[o.node(fn,i.Inputs[0])],o.rows[o.node(fn,i.Inputs[1])]
   if left==nil||right==nil||right.top{t.Fatal("missing exact other boxed origin")}
   if row.positive{
    if left.top||len(common)!=0{t.Fatal("constant read-only backing lost exact disjoint element origins")}
   }else if !left.top||len(common)!=1||types.Comparable(common[0]){t.Fatal("unknown or mutated backing improperly certified")}
  }}
  if comparisons!=1||typedIRParentEqualityProof(p,q,fn)!=row.positive{t.Fatal("ordinary equality grant differs from actual element-origin proof")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{if err==nil||plan!=nil{t.Fatal("unsafe backing dynamic equality granted")};return}
  if err!=nil||plan==nil||!plan.parentCalls.owns(fn){t.Fatalf("missing actual ordinary parent graph: %v",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,s:=range []string{"crate::go_memory::Slice<","crate::go_interface::InterfaceValue",".go_equal(","std::thread::spawn(move ||"}{if !strings.Contains(rs,s){t.Fatal("missing actual generated representation "+s)}}
 })}
}
