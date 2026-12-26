package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRParentStartupStoredAndBlankRoots(t *testing.T){
 rows:=[]struct{name,source string;refuse,blank,explicit bool;ordinary,mixed int}{
  {"parent-scalar-state-with-effectful-blank",`package main
var base=4
var count=base+3
var _=configure()
func configure()int{count*=2;return count}
func init(){count+=3}
func next()int{count++;return count}
func deliver(c chan any){c<-int16(9)}
func main(){c:=make(chan any,1);go deliver(c);println(next(),next(),(<-c).(int16))}
`,false,true,true,2,0},
  {"blank-type-only-record-no-layout-root",`package main
var count=3
var _ struct{M map[int]int}
func next()int{count+=2;return count}
func deliver(c chan any){c<-uint16(6)}
func main(){c:=make(chan any,1);go deliver(c);println(next(),(<-c).(uint16))}
`,false,false,false,1,0},
  {"parent-fixed-array-only-state",`package main
type Pair [2]int
var state=Pair{1,2}
func next(n int)int{state[1]+=n;return state[0]+state[1]}
func deliver(c chan any){c<-uint16(6)}
func main(){c:=make(chan any,1);go deliver(c);println(next(3),next(2),(<-c).(uint16))}
`,false,false,false,1,0},
  {"dependent-slice-init-and-explicit-order",`package main
var first=[]int{3,8}
var second=first
var _=len(second)
func init(){second[1]+=7}
func read(i int)int{first[i]++;return second[i]}
func deliver(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go deliver(c);println(read(1),read(1),(<-c).(uint16))}
`,false,true,true,2,0},
  {"mixed-state-blank-initializer-keeps-effect",`package main
var seed int16=5
var memo=map[int]int16{0:seed}
var _=warm()
func warm()int16{memo[0]+=3;return memo[0]}
func score(i int)int16{memo[i]++;return memo[i]}
func deliver(c chan any){c<-seed}
func main(){c:=make(chan any,1);go deliver(c);println(score(0),(<-c).(int16))}
`,false,true,false,1,1},
  {"blank-rhs-does-not-hide-shared-helper-root",`package main
var seed int16=5
var memo=map[int]int16{}
var _=warm()
func warm()int16{seed++;memo[0]+=3;return memo[0]}
func score(i int)int16{memo[i]++;return memo[i]}
func deliver(c chan any){c<-seed}
func main(){c:=make(chan any,1);go deliver(c);println(score(0),(<-c).(int16))}
`,true,false,false,0,0},
  {"blank-rhs-does-not-hide-indirect-effect",`package main
var values=[]int{2,7}
var _=warm()
func warm()int{f:=func()int{values[0]++;return values[0]};return f()}
func score(i int)int{return values[i]}
func deliver(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go deliver(c);println(score(0),(<-c).(uint16))}
`,true,false,false,0,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  shared,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{if err==nil||shared!=nil{t.Fatal("ignored blank RHS effect admitted")};return}
  if err!=nil||shared==nil||shared.parentCalls==nil{t.Fatalf("missing ordinary stored/startup ownership: %v",err)}
  h:=shared.parentCalls
  if len(h.exclusive)!=row.ordinary||len(h.mixedStartup)!=row.mixed||!h.owns(p.Function(p.Packages[1].InitFunction)){t.Fatal("different actual stored-root partition")}
  blanks:=0
  for _,r:=range p.Packages[1].InitOrder{for _,v:=range r.Lhs{if v.Name()=="_"{blanks++}}}
  if (blanks>0)!=row.blank{t.Fatal("wrong checked blank RHS census")}
  if (len(p.Packages[1].InitFuncs)>0)!=row.explicit{t.Fatal("wrong original explicit initializer census")}
  for _,id:=range p.Packages[1].InitFuncs{if !h.owns(p.Function(id)){t.Fatal("actual explicit init must execute in its certified ordinary frame")}}
  for _,id:=range p.Packages[1].Globals{
   v,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("different Go root object")}
   if v.Name()=="_"{
    if !h.blankGlobal(id)||h.ordinaryGlobal(id)||h.startupShared(id)||shared.workerGlobals.allows(id){t.Fatal("blank declaration acquired physical storage")}
   }else if h.ordinaryGlobal(id)==shared.workerGlobals.allows(id){t.Fatal("stored root must have one exact owner")}
  }
  var blankRecord IRTypeID
  if row.name=="blank-type-only-record-no-layout-root"{
   if len(h.blankGlobals)!=1||blanks!=0{t.Fatal("expected actual type-only blank storage-free declaration")}
   for id:=range h.blankGlobals{blankRecord=p.Symbols[id].Type}
   e:=irRustEmitter{p:p}
   shape,ok:=e.memoryShape(blankRecord)
   if !ok||shape.Kind!=IRTypeStruct||shared.permits(p.Types[blankRecord].Go,true){t.Fatal("fixture did not exercise unproved shared record layout root")}
   for _,f:=range p.Functions{
    for _,v:=range f.Values[1:]{if v.Type==blankRecord{t.Fatal("type-only blank acquired a value layout root")}}
    for _,pl:=range f.Places[1:]{if pl.Type==blankRecord{t.Fatal("type-only blank acquired a place layout root")}}
   }
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  if blankRecord!=0{
   e:=irRustEmitter{p:p};layouts:=string(p.Compiler.files["src/go_memory_types.rs"])
   if strings.Contains(layouts,"pub struct "+e.memoryRecordName(blankRecord)+" {"){t.Fatal("storage-free blank emitted a record layout")}
  }
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for id:=range h.blankGlobals{e:=irRustEmitter{p:p};if strings.Contains(rs,"pub static "+e.unqualified(id)+":"){t.Fatal("blank storage emitted")}}
  if !strings.Contains(rs,"std::thread::spawn(move ||"){t.Fatal("shared worker was not retained")}
 })}
}
