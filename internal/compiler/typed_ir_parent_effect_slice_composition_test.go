package compiler

import ("go/token";"go/types";"runtime";"strings";"testing")

func TestTypedIRParentEffectAndDirectionalSliceComposition(t *testing.T){
 rows:=[]struct{name,source string;positive bool}{
  {"post-launch-ordinary-variadic-distinct-dynamic-tags",`package main
type Left []int
type Right []int
func pick(values ...any)any{return values[1]}
func worker(c chan any,p *int){*p+=2;c<-*p}
func main(){
 shared:=4;c:=make(chan any,1);go worker(c,&shared)
 values:=[]any{map[int]int{1:9},Left{3}}
 got:=pick(values...);var other any=Right{7}
 if got==other{println(0);return}
 v:=(<-c).(int);println(v,shared)
}
`,true},
  {"post-launch-ordinary-variadic-mutated-backing-refused",`package main
type Left []int
type Right []int
func pick(values ...any)any{return values[1]}
func worker(c chan any,p *int){*p+=2;c<-*p}
func main(){
 shared:=4;c:=make(chan any,1);go worker(c,&shared)
 values:=[]any{map[int]int{1:9},Left{3}};alias:=values;alias[1]=Right{7}
 got:=pick(values...);var other any=Right{8}
 n:=1;if n<0{if got==other{println(0)}}
 v:=(<-c).(int);println(v,shared)
}
`,false},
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
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic methods",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  entry:=p.Function(p.Entry)
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing actual closed tag proof")}
  eq:=0
  for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRBinary||i.Token!=token.EQL||len(i.Inputs)!=2{continue}
   common,ok:=o.common(entry,i);if !ok{t.Fatal("actual comparison not joined to checked source")};eq++
   left,right:=o.rows[o.node(entry,i.Inputs[0])],o.rows[o.node(entry,i.Inputs[1])]
   if left==nil||right==nil||right.top{t.Fatal("unproved exact comparison operand")}
   if row.positive{if left.top||len(common)!=0{t.Fatal("read-only indexed variadic origin did not compose")}
   }else if !left.top||len(common)!=1||types.Comparable(common[0]){t.Fatal("actual mutated backing not widened")}
  }}
  if eq!=1||typedIRParentEqualityProof(p,q,entry)!=row.positive{t.Fatal("different actual directional equality result")}
  region:=prepareTypedIRParentRegion(p,q,true)
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if region!=nil||err==nil||plan!=nil{t.Fatal("mutated backing entered ordinary region")};return
  }
  if region==nil||err!=nil||plan==nil||plan.region==nil{t.Fatalf("missing combined actual ordinary region: %v",err)}
  before,ok:=typedIRRegionBeforeLaunch(entry);if !ok{t.Fatal("actual launch control flow missing")}
  postVariadic,sharedRoot:=false,false
  for site,ins:=range region.sites{
   if before[site]||ins.Op!=IRCall||!ins.Ellipsis{continue}
   if target,ok:=typedIRRegionDirectTarget(b,entry,ins);ok&&region.owns(target){postVariadic=true}
  }
  for _,id:=range entry.Locals{
   if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="shared"{
    sharedRoot=true;if region.slot(entry,id)||plan.region.slot(entry,id){t.Fatal("actual worker pointer root made ordinary")}
   }
  }
  if !postVariadic||!sharedRoot{t.Fatal("fixture lacks actual post-launch variadic reference / shared root")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,m:=range []string{"crate::go_memory::Slice<","crate::go_interface::InterfaceValue",".go_equal(","crate::go_shared_memory::SharedPtr<","std::thread::spawn(move ||"}{if !strings.Contains(rs,m){t.Fatal("missing actual combined emitted carrier "+m)}}
 })}
}
