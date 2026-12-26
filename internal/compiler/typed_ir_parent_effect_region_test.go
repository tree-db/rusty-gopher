package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRParentEffectRegionOwnership(t *testing.T){
 rows:=[]struct{name,source string;positive,sharedAlias bool}{
  {"parent-reference-helper-before-and-after-worker",`package main
func bump(xs []int,p *int,delta int)int{*p+=delta;xs[1]+=*p;return xs[0]+xs[1]}
func worker(c chan any,n int){c<-n*2}
func main(){data:=[]int{2,4};n:=3;before:=bump(data,&n,1);c:=make(chan any,1);go worker(c,before);after:=bump(data,&n,2);println(before,after,n,data[1],(<-c).(int))}
`,true,false},
  {"worker-result-drives-ordinary-map-slice-after-launch",`package main
func tally(xs []int,m map[int]int)int{score:=0;for _,v:=range xs{m[v]++;score+=m[v]};return score+m[xs[0]]}
func worker(c chan any){c<-int16(7)}
func main(){c:=make(chan any,1);go worker(c);v:=int((<-c).(int16));xs:=[]int{v,3,v};m:=map[int]int{};score:=tally(xs,m);println(v,score,m[v],m[3])}
`,true,false},
  {"ordinary-loop-reuses-local-slice-across-spawns",`package main
func add(a []int,n int)int{a[1]+=n;return a[0]+a[1]}
func worker(c chan any,n int){c<-n*2}
func main(){c:=make(chan any,1);total:=0;for i:=0;i<3;i++{a:=[]int{i+1,2};x:=add(a,i);go worker(c,x);y:=add(a,2);total+=y+(<-c).(int)};println(total)}
`,true,false},
  {"after-launch-ordinary-interface-pointer-separate-shared-alias",`package main
func worker(c chan any,p *int){*p+=4;c<-*p}
func local(values []int,delta int)int{var v any=&values[0];p,ok:=v.(*int);if !ok{return 0};*p+=delta;return *p}
func main(){shared:=10;data:=[]int{3,8};c:=make(chan any,1);go worker(c,&shared);localValue:=local(data,5);result:=(<-c).(int);println(localValue,data[0],result,shared)}
`,true,true},
  {"mixed-worker-and-parent-helper-reference-abi-refused",`package main
func score(xs []int)int{return xs[0]+xs[1]}
func worker(c chan any){data:=[]int{7,9};c<-score(data)}
func main(){c:=make(chan any,1);go worker(c);data:=[]int{2,4};println(score(data),(<-c).(int))}
`,false,false},
  {"local-slice-backing-pointer-actually-crosses-worker-refused",`package main
func worker(c chan int,p *int){*p+=2;c<-*p}
func main(){values:=[]int{4,9};c:=make(chan int,1);go worker(c,&values[0]);println(<-c,values[0])}
`,false,false},
  {"shared-reference-header-copy-enters-channel",`package main
func worker(c chan any,done chan bool){v:=<-c;_,ok:=v.(*int);done<-ok}
func main(){v:=5;var header any=&v;copyHeader:=header;c:=make(chan any,1);done:=make(chan bool,1);go worker(c,done);c<-copyHeader;println(<-done)}
`,false,false},
  {"captured-parent-slice-is-not-ordinary-local-refused",`package main
func main(){values:=[]int{4,9};c:=make(chan any,1);go func(){values[0]++;c<-values[0]}();println((<-c).(int),values[0])}
`,false,false},
  {"ordinary-map-header-copy-transport-refused",`package main
func worker(c chan any,done chan bool){value:=<-c;_,ok:=value.(map[int]int);done<-ok}
func main(){m:=map[int]int{1:5};var h any=m;copied:=h;c:=make(chan any,1);done:=make(chan bool,1);go worker(c,done);c<-copied;println(<-done)}
`,false,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{
   if !row.positive&&strings.Contains(err.Error(),"Send"){return};t.Fatal(err)
  }
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic call",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.name=="shared-reference-header-copy-enters-channel"{
   // Existing shared pointer interface transport, not an ordinary
   // reference-region grant. The source-only initial expectation of
   // refusal was false: test the actual shared alias/transport carrier.
   if err!=nil||plan==nil||!plan.emptyInterface{t.Fatalf("existing shared pointer interface path lost: %v",err)}
   entry:=p.Function(p.Entry);formed,sent:=false,false
   for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Op==IRAddress&&len(i.Results)==1&&len(i.Places)==1{
     formed=true
     if plan.region.value(entry,i.Results[0])||plan.region.place(entry,i.Places[0])||plan.region.at(entry,block.ID,j,i){t.Fatal("worker-carried pointer formation incorrectly made ordinary")}
    }
    if i.Op==IRChanSend&&len(i.Inputs)==2{
     sent=true
     if plan.region.value(entry,i.Inputs[1])||plan.region.at(entry,block.ID,j,i){t.Fatal("actual shared header send incorrectly made ordinary")}
    }
   }}
   if !formed||!sent{t.Fatal("missing actual pointer + header transport source")}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   for _,m:=range []string{"crate::go_shared_memory::SharedPtr<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,m){t.Fatal("missing existing shared carrier "+m)}}
   return
  }
  if !row.positive{
   if err==nil||plan!=nil{t.Fatal("actual mixed/transport/captured reference entered ordinary carrier")};return
  }
  if err!=nil||plan==nil||plan.region==nil||len(plan.region.functions)!=1{t.Fatalf("missing checked effect-local parent graph: %v",err)}
  r:=plan.region
  before,ok:=typedIRRegionBeforeLaunch(r.entry);if !ok{t.Fatal("actual launch CFG missing")}
  reachable,ok:=typedIRRegionReachable(r.entry);if !ok{t.Fatal("actual reachable CFG missing")}
  postCall:=false;preCall:=false
  for site,ins:=range r.sites{
   if !reachable[site]||!r.at(site.f,site.b,site.j,ins)||ins.Op==IRGo||ins.Op==IRGoClosure||ins.Op==IRChanSend||ins.Op==IRChanRecv||ins.Op==IRSelectCommit{t.Fatal("ordinary site included checked transport")}
   if ins.Op==IRCall&&r.owns(p.Function(ins.Symbol)){
    if before[site]{preCall=true}else{postCall=true}
   }
  }
  if !postCall{t.Fatal("fixture did not actually exercise a post-launch ordinary reference call")}
  if row.name=="parent-reference-helper-before-and-after-worker"&&!preCall{t.Fatal("no ordinary helper before launch")}
  if row.sharedAlias{
   found:=false
   for _,id:=range r.entry.Locals{
    if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="shared"{found=true;if r.slot(r.entry,id){t.Fatal("actual worker pointer root lost shared representation")}}
   }
   if !found{t.Fatal("actual shared local root missing")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,s:=range []string{"crate::go_memory::Slice<","crate::go_memory::Place<","std::thread::spawn(move ||"}{if !strings.Contains(rs,s){t.Fatal("missing combined generated carrier "+s)}}
  if row.sharedAlias&&!strings.Contains(rs,"crate::go_shared_memory::SharedPlace<"){t.Fatal("shared alias carrier missing")}
 })}
}
