package compiler

import ("go/token";"go/types";"runtime";"slices";"strings";"testing")

func TestTypedIRDirectionalParentInterfaceOrigins(t *testing.T){
 rows:=[]struct{name,source string;common []int;safe bool}{
  {"ordinary-disjoint-incomparable-dynamic-tags",`package main
type Left []int
type Right []int
func answer(n int)int{
 var a any=[]int{n}
 var b any=map[int]int{1:n}
 if a==b{return 0}
 var x any=Left{n};var y any=Right{n}
 if x==y{return 1};return n+3
}
func deliver(c chan any){c<-uint16(6)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(8),(<-c).(uint16))}
`,[]int{0,0},true},
  {"ordinary-direct-call-formal-and-return-origins",`package main
func echo(v any)any{return v}
func answer(n int)int{
 var a any=[]int{n,3}
 var b any=map[int]int{2:n}
 got:=echo(a)
 if got==b{return 0};return n+4
}
func deliver(c chan any){c<-uint8(7)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(12),(<-c).(uint8))}
`,[]int{0},true},
  {"ordinary-alias-top-compared-to-known-comparable-tag",`package main
func answer(n int)int{
 var a any=[]int{n};p:=&a;*p=int32(n)
 var b any=int32(n)
 if a==b{return n+5};return 0
}
func deliver(c chan any){c<-uint16(4)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(9),(<-c).(uint16))}
`,[]int{1},true},
  {"ordinary-parent-global-header-directional-origins",`package main
var first any=[]int{4,9}
var second any=map[int]int{1:6}
func answer(n int)int{if first==second{return 0};return n+1}
func deliver(c chan any){c<-uint16(8)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(16),(<-c).(uint16))}
`,[]int{0},true},
  {"ordinary-common-uncomparable-dynamic-tag-refused",`package main
func answer(n int)int{
 var a any=[]int{n};var b any=[]int{n+1}
 if n<0{if a==b{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(5)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(9),(<-c).(uint8))}
`,[]int{1},false},
  {"ordinary-unknown-alias-may-share-incomparable-tag",`package main
func answer(n int)int{
 var a any=[]int{n};p:=&a;*p=map[int]int{1:n}
 var b any=[]int{n+1}
 if n<0{if a==b{return 1}}
 return n
}
func deliver(c chan any){c<-uint8(3)}
func main(){c:=make(chan any,1);go deliver(c);println(answer(7),(<-c).(uint8))}
`,[]int{1},false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected demanded method",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  obj,ok:=p.SourcePackage(1).Type.Scope().Lookup("answer").(*types.Func);if !ok{t.Fatal("missing checked actual function")}
  var fn *IRFunction
  for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==obj{if fn!=nil{t.Fatal("duplicate actual body")};fn=f}}
  if fn==nil{t.Fatal("missing actual equality body")}
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing closed directional tag proof")}
  var observed []int;allComparable:=true
  for _,b:=range fn.Blocks[1:]{for _,i:=range b.Instrs{
   if i.Op!=IRBinary||i.Token!=token.EQL&&i.Token!=token.NEQ{continue}
   common,ok:=o.common(fn,i);if !ok{t.Fatal("actual header equality had no directional source proof")}
   observed=append(observed,len(common))
   for _,typ:=range common{allComparable=allComparable&&types.Comparable(typ)}
   if strings.Contains(row.name,"alias"){
    if len(i.Inputs)!=2{t.Fatal("different checked equality arity")}
    left,right:=o.rows[o.node(fn,i.Inputs[0])],o.rows[o.node(fn,i.Inputs[1])]
    if left==nil||right==nil||left.top==right.top{t.Fatal("actual address escape did not widen only its own header")}
   }
  }}
  if !slices.Equal(observed,row.common)||allComparable!=row.safe{t.Fatalf("actual common dynamic types %v comparable=%t, expected %v/%t",observed,allComparable,row.common,row.safe)}
  if typedIRParentEqualityProof(p,q,fn)!=row.safe{t.Fatal("ordinary equality proof differs from actual tag intersection")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.safe{if err==nil||plan!=nil{t.Fatal("same possible uncomparable dynamic type was granted")};return}
  if err!=nil||plan==nil||!plan.parentCalls.owns(fn){t.Fatalf("missing checked ordinary parent function: %v",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,".go_equal(")||!strings.Contains(rs,"std::thread::spawn(move ||"){t.Fatal("missing ordinary dynamic equality/actual worker rendering")}
 })}
}
