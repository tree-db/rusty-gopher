package compiler

import ("go/token";"go/types";"runtime";"strings";"testing")

func TestTypedIRParentRegionOwnership(t *testing.T){
 rows:=[]struct{name,source string;refuse,empty,alias,record bool;helpers int}{
  {"ordinary-slice-map-variadic-before-launch",`package main
func fold(xs ...int)int{sum:=0;for _,v:=range xs{sum+=v};return sum}
func worker(c chan any,n int){c<-n*2}
func main(){
 data:=[]int{4,5,6};lookup:=map[int]int{1:3};p:=&data[1];*p+=lookup[1]
 var marked any=*p
 value,ok:=marked.(int);if !ok{return}
 total:=fold(data...)+value
 if total<0{return}
 c:=make(chan any,1);go worker(c,total);println((<-c).(int))
}
`,false,true,false,false,1},
  {"ordinary-methodful-variadic-preamble",`package main
type Marker interface{Mark()}
type Number int
func(Number)Mark(){}
func second(args ...any)any{return args[1]}
func worker(c chan any,n int){c<-n+1}
func main(){
 count:=Number(8)
 var mark Marker=count
 if mark!=Number(8){return}
 erased:=second("local",&count,[]int{3,5})
 p,ok:=erased.(*Number);if !ok{return};*p+=3
 total:=int(count)+11
 c:=make(chan any,1);go worker(c,total);println((<-c).(int))
}
`,false,true,false,false,1},
  {"ordinary-preamble-shared-pointer-alias-stays-shared",`package main
func sum(a []int)int{v:=0;for _,x:=range a{v+=x};return v}
func worker(c chan int,p *int){*p+=2;c<-*p}
func main(){ data:=[]int{2,5,9};n:=sum(data);c:=make(chan int,1);go worker(c,&n);got:=<-c;println(got,n) }
`,false,false,true,false,1},
  {"ordinary-reference-record-only-before-launch",`package main
type State struct{ Values []int; Label any }
func prepare(s *State)int{
 v,ok:=s.Label.(int);if !ok{return 0};s.Values[1]+=v;return s.Values[0]+s.Values[1]
}
func worker(c chan any,n int){c<-n}
func main(){
 rec:=State{Values:[]int{3,8},Label:int(7)}
 value:=prepare(&rec)
 c:=make(chan any,1);go worker(c,value);println((<-c).(int))
}
`,false,true,false,true,1},
  {"ordinary-slice-crossing-actual-launch-refused",`package main
func worker(c chan any,values []int){c<-values[1]}
func main(){a:=[]int{2,7};c:=make(chan any,1);go worker(c,a);println((<-c).(int))}
`,true,false,false,false,0},
  // Previously a conservative pre-launch-only refusal. Retain the
  // exact source as a structural regression; its old native receipt is
  // not replayed by the new effect-region qualification.
  {"ordinary-reference-helper-reached-after-launch",`package main
func sum(a []int)int{n:=0;for _,x:=range a{n+=x};return n}
func worker(c chan any){c<-uint16(2)}
func main(){a:=[]int{1,4};before:=sum(a);c:=make(chan any,1);go worker(c);after:=sum(a);println(before,after,(<-c).(uint16))}
`,false,true,false,false,1},
  {"ordinary-map-header-crossing-later-send-refused",`package main
func worker(c chan any,done chan bool){<-c;done<-true}
func main(){m:=map[int]int{2:7};c:=make(chan any,1);done:=make(chan bool,1);go worker(c,done);c<-m;println(<-done)}
`,true,false,false,false,0},
  {"ordinary-region-loop-revisited-after-launch",`package main
func local(xs []int)int{return xs[0]}
func worker(c chan any,n int){c<-n}
func main(){c:=make(chan any,1);for i:=0;i<2;i++{values:=[]int{i+4};go worker(c,local(values));println((<-c).(int))}}
`,false,true,false,false,1},
  {"ordinary-region-unproved-dynamic-equality",`package main
func cost(xs []int)int{var x any=xs;if len(xs)<0{if x==x{return 9}};return len(xs)}
func worker(c chan any,n int){c<-n}
func main(){a:=[]int{4,7};n:=cost(a);c:=make(chan any,1);go worker(c,n);println((<-c).(int))}
`,true,false,false,false,0},
  {"ordinary-region-retains-shared-projection-fence",`package main
type Holder struct{ Value int; Link *int }
func sum(values []int)int{return values[0]+values[1]}
func worker(c chan int,p *int){*p+=2;c<-*p}
func main(){values:=[]int{4,7};n:=sum(values);root:=Holder{Value:n};c:=make(chan int,1);go worker(c,&root.Value);println(<-c)}
`,true,false,false,false,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{
   if row.refuse&&strings.Contains(err.Error(),"Send"){return}
   t.Fatal(err)
  }
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic method demand",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.name=="ordinary-region-retains-shared-projection-fence"{
   r:=prepareTypedIRParentRegion(p,q,false)
   if r==nil||len(r.functions)!=1{t.Fatal("ordinary region must be present before shared retained-root check")}
   if typedIRSharedTransientProjectionSafeWithRegion(p,r.entry,r){t.Fatal("shared projected retaining root escaped through ordinary region")}
  }
  if row.refuse{if err==nil||plan!=nil{t.Fatal("ordinary reference crossing incorrectly admitted")};return}
  if err!=nil||plan==nil||plan.region==nil||plan.emptyInterface!=row.empty{t.Fatalf("missing checked ordinary pre-launch region: %v",err)}
  r:=plan.region
  if row.name=="ordinary-slice-map-variadic-before-launch"{
   if typedIRSharedTransientProjectionSafe(p,r.entry)||!typedIRSharedTransientProjectionSafeWithRegion(p,r.entry,r){t.Fatal("ordinary slice projection did not receive its separate exact retained-root disposition")}
  }
  if len(r.functions)!=row.helpers||len(r.slots)==0||len(r.values)==0{t.Fatal("fixture did not exercise full ordinary frame/ref ABI")}
  if (len(r.ordinaryRecords)>0)!=row.record{t.Fatal("different actual ordinary record representation ownership")}
  before,ok:=typedIRRegionBeforeLaunch(r.entry);if !ok{t.Fatal("missing actual worker CFG")}
  reachable,ok:=typedIRRegionReachable(r.entry);if !ok{t.Fatal("missing actual reachable CFG")}
  post:=false
  for site,ins:=range r.sites{
   if !reachable[site]||!r.at(site.f,site.b,site.j,ins)||ins.Op==IRGo||ins.Op==IRGoClosure||ins.Op==IRChanSend||ins.Op==IRChanRecv||ins.Op==IRSelectCommit{t.Fatal("ordinary emitter crossed actual worker or channel effect")}
   if !before[site]&&ins.Op==IRCall&&r.owns(p.Function(ins.Symbol)){post=true}
   changed:=ins
   if changed.Token==token.ADD{changed.Token=token.SUB}else{changed.Token=token.ADD}
   if r.at(site.f,site.b,site.j,changed){t.Fatal("changed instruction reused ordinary region certificate")}
  }
  if (row.name=="ordinary-reference-helper-reached-after-launch"||row.name=="ordinary-region-loop-revisited-after-launch")&&!post{
   t.Fatal("former temporal refusal did not exercise an actual ordinary direct call after a launch")
  }
  if row.alias{
   found:=false
   for _,id:=range r.entry.Locals{if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="n"{
    found=true;if r.slot(r.entry,id){t.Fatal("worker alias root lost shared place")}
   }}
   if !found{t.Fatal("actual shared alias source missing")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if !strings.Contains(rs,"std::thread::spawn(move ||")||!strings.Contains(rs,"crate::go_memory::Slice<")||!strings.Contains(rs,"crate::go_memory::Place<"){t.Fatal("missing combined actual ordinary preamble/shared worker rendering")}
  if row.alias&&!strings.Contains(rs,"crate::go_shared_memory::SharedPlace<"){t.Fatal("shared alias physical carrier missing")}
 })}
}
