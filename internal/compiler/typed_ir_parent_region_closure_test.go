package compiler

import ("go/types";"runtime";"testing")

// Regression controls for the two independent correctness obligations of
// the region certificate: ABI consistency in both call-graph directions,
// and finite Rust carrier expansion before a local-renderer grant.
func TestTypedIRParentRegionClosedABIAndFiniteType(t *testing.T){
 rows:=[]struct{name,source string;ordinary,shared []string;cycle bool}{
  {"shared-forwarding-chain-keeps-reference-abi",`package main
func addLast(p *int)int{*p+=3;return *p}
func forward(p *int)int{return addLast(p)}
func first(p *int)int{return forward(p)}
func worker(c chan int,p *int){*p+=4;c<-*p}
func main(){n:=5;before:=first(&n);local:=map[int]int{2:before};c:=make(chan int,1);go worker(c,&n);println(local[2],<-c,n)}
`,nil,[]string{"first","forward","addLast"},false},
  {"shared-forwarding-common-value-keeps-independent-callee-ordinary",`package main
func localScore(n int)int{a:=[]int{n,2};return a[0]+a[1]}
func first(p *int)int{return localScore(*p)}
func worker(c chan int,p *int){*p+=4;c<-*p}
func main(){n:=5;before:=first(&n);local:=map[int]int{2:before};c:=make(chan int,1);go worker(c,&n);println(local[2],<-c,n)}
`,[]string{"localScore"},[]string{"first"},false},
  {"recursive-map-has-no-nominal-rust-shell",`package main
type Loop map[int]Loop
func worker(c chan int,p *int){*p++;c<-*p}
func main(){m:=make(Loop);m[3]=m;n:=7;c:=make(chan int,1);go worker(c,&n);println(len(m),<-c)}
`,nil,nil,true},
  {"mutual-map-slice-recursion-has-no-nominal-rust-shell",`package main
type L map[int]R
type R []L
func worker(c chan int,p *int){*p++;c<-*p}
func main(){m:=make(L);m[3]=R{m};n:=9;c:=make(chan int,1);go worker(c,&n);println(len(m),<-c)}
`,nil,nil,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic call",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  r:=prepareTypedIRParentRegion(p,q,false)
  if row.cycle{
   checked:=false
   for _,s:=range p.Types{if s.Kind==IRTypeNamed&&s.Go!=nil{
    n,ok:=types.Unalias(s.Go).(*types.Named);if !ok{continue}
    if n.Obj().Name()=="Loop"||n.Obj().Name()=="L"||n.Obj().Name()=="R"{
     checked=true
     if typedIRRegionFiniteRustType(p,s.ID,map[IRTypeID]bool{},map[IRTypeID]bool{}){t.Fatal("recursive map/slice physically classified finite")}
    }
   }}
   if !checked||r!=nil{t.Fatal("unproved recursive ordinary carrier granted")}
   if plan,e:=prepareTypedIRSharedPointers(p,q);e==nil||plan!=nil{t.Fatal("recursive carrier not rejected")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("recursive carrier emitted")}
   return
  }
  if r==nil{t.Fatal("independent local map region lost")}
  actual:=map[string]*IRFunction{}
  for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{actual[f.Decl.Name.Name]=f}}
  for _,name:=range row.ordinary{if actual[name]==nil||!r.owns(actual[name]){t.Fatal("common-value incoming edge lost independent ordinary helper",name)}}
  for _,name:=range row.shared{if actual[name]==nil||r.owns(actual[name]){t.Fatal("shared forwarding helper acquired ordinary ABI",name)}}
  // Require actual reached direct edges in the source graph. The first
  // row exercises two successive demotions, in either map iteration order.
  for j,name:=range row.shared{
   if j+1>=len(row.shared){break}
   seen:=false
   for _,block:=range actual[name].Blocks[1:]{for _,i:=range block.Instrs{
    target,ok:=typedIRRegionDirectTarget(b,actual[name],i)
    if ok&&target==actual[row.shared[j+1]]{seen=true}
   }}
   if !seen{t.Fatal("missing actual forwarding call",name)}
  }
  plan,e:=prepareTypedIRSharedPointers(p,q);if e!=nil||plan==nil||plan.region==nil{t.Fatal("checked shared plus private map lost",e)}
  if e=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 })}
}
