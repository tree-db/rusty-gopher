package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "runtime"
 "strings"
 "testing"
)

const typedIRSharedScalarArrayNeutralSource = `package main
var ledger [6]int
var auxiliary [6]int
var permit = make(chan int,1)
var complete = make(chan int)
func process(){
 <-permit
 println(ledger[2])
 ledger[2]=ledger[2]+5
 auxiliary[1]=ledger[2]*2
 complete<-1
}
func main(){
 ledger[2]=7
 auxiliary[4]=-9
 go process()
 permit<-1
 ledger[3]=99
 auxiliary[4]=auxiliary[4]-1
 <-complete
 println(ledger[2],ledger[3],auxiliary[1],auxiliary[4])
}
`

func checkedSharedScalarArrayFixture(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*typedIRSharedScalarArrayPlan,error){
 t.Helper()
 p:=frozenArrayCheckedPhysicalCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil{t.Fatal("actual checked scalar array source",err)}
 shared,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||shared!=nil{t.Fatalf("unexpected alternate ownership: %v %v",shared!=nil,err)}
 frozen:=prepareTypedIRFrozenArrays(p,q,shared)
 if frozen!=nil{t.Fatal("unexpected unrelated frozen array ownership")}
 plan,err:=prepareTypedIRSharedScalarArraysChecked(p,q,shared,frozen)
 return p,q,plan,err
}

func TestTypedIRSharedScalarArrayHandoff(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=typedIRSharedScalarArrayNeutralSource
 p,q,plan,err:=checkedSharedScalarArrayFixture(t,source)
 if err!=nil||plan==nil||len(plan.globals)!=2{t.Fatal("actual checked mutable array handoff",err)}
 if len(plan.places[plan.worker])!=5||len(plan.places[plan.entry])!=9{
  t.Fatalf("different exact shared array occurrence roster worker=%d entry=%d",len(plan.places[plan.worker]),len(plan.places[plan.entry]))
 }
 reject:=func(label,reason string,change,restore func()){
  t.Helper()
  change()
  if err:=verifyTypedIR(p);err!=nil{restore();t.Fatalf("%s did not preserve ordinary verifier-valid IR: %v",label,err)}
  bad,err:=prepareTypedIRSharedScalarArraysChecked(p,q,nil,nil)
  restore()
  if err==nil||bad!=nil||!strings.Contains(err.Error(),reason){t.Fatalf("%s acquired shared array authority: %v",label,err)}
  if _,err=prepareTypedIRSharedScalarArraysChecked(p,q,nil,nil);err!=nil||verifyTypedIR(p)!=nil{t.Fatalf("%s did not restore source receipt: %v",label,err)}
 }
 var first typedIRSharedScalarArrayAccess
 var pid IRPlaceID
 for id,a:=range plan.places[plan.worker]{if a.index==2&&!a.write{pid=id;first=a;break}}
 if pid==0{t.Fatal("missing exact worker read")}
 f:=plan.worker
 root:=&f.Places[first.projected.Parent]
 old:=*root
 var other IRSymbolID
 for id:=range plan.globals{if id!=first.root&&p.Symbols[id].Type==old.Type{other=id}}
 if other==0{t.Fatal("missing same-type distinct global control")}
 reject("copied same-type array root","physical array root identity",func(){root.Symbol=other},func(){*root=old})
 var producer *IRInstr
 for j:=range f.Blocks[1].Instrs{row:=&f.Blocks[1].Instrs[j];if row.Op==IRConst&&len(row.Results)==1&&row.Results[0]==first.projected.Index{producer=row}}
 if producer==nil{t.Fatal("missing checked physical index producer")}
 oldConst:=producer.Constant
 reject("copied same-type index constant","actual checked index constant",func(){producer.Constant=constant.MakeInt64(1)},func(){producer.Constant=oldConst})
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary shared scalar array emitter",err)}
 mapped:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(mapped,"[std::sync::atomic::AtomicI64; 6]")!=2||strings.Count(mapped,"std::sync::atomic::Ordering::SeqCst")!=14||
  strings.Contains(mapped,"__rg_frozen_array_")||!strings.Contains(mapped,"std::thread::spawn(move ||"){
  t.Fatal("different actual shared per-element static renderer",mapped)
 }
 // Native plus Go-free debug/release only after actual checked plan
 // and generated ordinary source. The worker must observe the parent's
 // 7 and the parent must observe the worker's 12 and 24, impossible
 // with per-thread zero or a by-value snapshot for the latter reads.
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/shared-scalar-array-handoff",func(*testing.T)string{return source},"","7\n12 99 24 -10\n")
}

func TestTypedIRSharedScalarArrayDistinctHandoff(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 // A different source ordering and capacity: unbuffered inbound,
 // buffered outbound and one finite array, including its zero value.
 const source=`package main
var slots [2]int
var ready=make(chan int)
var result=make(chan int,1)
func update(){
 <-ready
 slots[0]=slots[0]-2
 result<-0
}
func main(){
 println(slots[0])
 slots[0]=-4
 go update()
 ready<-0
 slots[1]=11
 <-result
 println(slots[0],slots[1])
}
`
 p,q,plan,err:=checkedSharedScalarArrayFixture(t,source)
 if err!=nil||plan==nil||len(plan.globals)!=1{t.Fatal("distinct checked mutable array handoff",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("distinct actual shared array source",err)}
 mapped:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(mapped,"[std::sync::atomic::AtomicI64; 2]")!=1||
  strings.Contains(mapped,"__rg_frozen_array_"){t.Fatal("distinct actual shared array static")}
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/shared-array-reverse-capacity",func(*testing.T)string{return source},"","0\n-6 11\n")
}

func TestTypedIRSharedScalarArrayAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=typedIRSharedScalarArrayNeutralSource
 for _,row:=range []struct{name,old,new,reason string}{
  {"unsynchronized-overlap","ledger[3]=99","ledger[2]=99","overlapping unsynchronized"},
  {"whole-array-copy","ledger[3]=99","local:=ledger;println(local[0])","whole or escaped source array use"},
  {"address","ledger[3]=99","ptr:=&ledger[3];println(*ptr)","unproved operation in shared array phase"},
  {"dynamic-index","ledger[3]=99","idx:=3;ledger[idx]=99","nonconstant checked array index"},
  {"extra-transfer","permit<-1","permit<-1;permit<-2","exact handoff/ack transfer roster"},
  {"late-worker-write","complete<-1","complete<-1;ledger[2]=8","outside handoff phases"},
  {"channel-alias","permit<-1","alias:=permit;alias<-1","checked handoff source channel"},
  {"extra-worker","go process()","go process();go process()","unique direct entry worker"},
 }{t.Run(row.name,func(t *testing.T){
  if strings.Count(source,row.old)!=1{t.Fatal("different distinct neutral source control")}
  p,q,plan,err:=checkedSharedScalarArrayFixture(t,strings.Replace(source,row.old,row.new,1))
  if plan!=nil||err==nil||!strings.Contains(err.Error(),row.reason){t.Fatalf("unexpected adjacent source proof: %v",err)}
  if err=emitTypedIR(p,q);err==nil{t.Fatal("unproved shared array published actual ordinary output")}
 })}
}

func TestTypedIRSharedScalarArrayIndexedStatementCensus(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,n:=range []int{1,8,32,64}{t.Run(fmt.Sprint(n),func(t *testing.T){
  const anchor="ledger[3]=99"
  source:=strings.Replace(typedIRSharedScalarArrayNeutralSource,anchor,anchor+"\n"+strings.Repeat("ledger[3]=ledger[3]+1\n",n),1)
  source=strings.Replace(source,"complete<-1",strings.Repeat("ledger[2]=ledger[2]+1\n",n)+"complete<-1",1)
  p,_,plan,err:=checkedSharedScalarArrayFixture(t,source)
  if err!=nil||plan==nil||len(plan.globals)!=2||len(plan.places[plan.entry])!=9+2*n||len(plan.places[plan.worker])!=5+2*n{
   t.Fatal("different actual repeated shared array occurrence census",err)
  }
  parents,ok:=typedIRFrozenArraySourceParents(p,plan.entry.Package,nil)
  if !ok{t.Fatal("different actual checked source parent index")}
  // Independently compare the indexed membership to the original
  // linear algorithm for every real AST node in the two selected frames.
  // This checks identical semantics, not an elapsed-time improvement.
  for _,f:=range []*IRFunction{plan.entry,plan.worker}{
   rows:=typedIRSharedScalarArrayTopStatements(f.Body)
   if len(rows)!=len(f.Body.List){t.Fatal("different actual indexed top-level statement roster")}
   old:=func(node ast.Node)int{
    for node!=nil&&parents[node]!=f.Body{node=parents[node]}
    for j,st:=range f.Body.List{if node==st{return j}}
    return -1
   }
   ast.Inspect(f.Body,func(node ast.Node)bool{
    if node!=nil&&typedIRSharedScalarArrayStatementOrdinal(parents,f.Body,rows,node)!=old(node){
     t.Fatal("different exact indexed source statement membership",p.SpanNode(node))
    }
    return true
   })
   absent:=&ast.Ident{Name:"unrelated"}
   if typedIRSharedScalarArrayStatementOrdinal(parents,f.Body,rows,absent)!=-1||
    typedIRSharedScalarArrayStatementOrdinal(parents,f.Body,rows,nil)!=-1{
    t.Fatal("unrelated AST node gained source statement membership")
   }
  }
 })}
}

func TestTypedIRSharedScalarArrayEarlyDistinctBudgets(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 build:=func(lengths []int)string{
  var source strings.Builder
  source.WriteString("package main\nvar start=make(chan int)\nvar done=make(chan int)\n")
  for j,n:=range lengths{fmt.Fprintf(&source,"var cell%d [%d]int\n",j,n)}
  source.WriteString("func worker(){\n<-start\n")
  for j:=range lengths{fmt.Fprintf(&source,"cell%d[0]=%d\n",j,j)}
  source.WriteString("done<-1\n}\nfunc main(){go worker();start<-1;<-done}\n")
  return source.String()
 }
 for _,row:=range []struct{name string;lengths []int;reason string}{
  {"seventeenth-root",[]int{1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1},"bounded array roots and two handoff channels"},
  {"total-cell-budget",[]int{4096,1},"shared scalar array cell budget"},
 }{t.Run(row.name,func(t *testing.T){
  p,q,plan,err:=checkedSharedScalarArrayFixture(t,build(row.lengths))
  if plan!=nil||err==nil||!strings.Contains(err.Error(),row.reason){t.Fatalf("different intended distinct array budget refusal: %v",err)}
  if err=emitTypedIR(p,q);err==nil{t.Fatal("over-budget shared array acquired ordinary emitter authority")}
 })}
 for _,row:=range []struct{name string;lengths []int}{
  {"sixteen-roots",[]int{1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1}},
  {"exact-cell-budget",[]int{4095,1}},
 }{t.Run(row.name,func(t *testing.T){
  _,_,plan,err:=checkedSharedScalarArrayFixture(t,build(row.lengths))
  if plan==nil||err!=nil||len(plan.globals)!=len(row.lengths){t.Fatalf("intended exact budget source endpoint refused: %v",err)}
 })}
 // A repeated actual launch of the same worker remains out of this
 // one-shot profile; only the candidate discovery traversal changes.
 source:=strings.Replace(typedIRSharedScalarArrayNeutralSource,"go process()",strings.Repeat("go process()\n",32),1)
 _,_,plan,err:=checkedSharedScalarArrayFixture(t,source)
 if plan!=nil||err==nil||!strings.Contains(err.Error(),"unique direct entry worker"){t.Fatalf("repeated actual worker launch gained authority: %v",err)}
}
