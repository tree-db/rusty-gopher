package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

const typedIRSharedDynamicNeutralSource=`package main
var slots [5]int
func drain(job chan int, results chan int){
 for {
  select {
  case token:=<-job:
   if slots[token]!=token+100{panic("different shared producer word")}
   slots[token]=slots[token]*2
   results<-slots[token]
  }
 }
}
func produce(job chan int){
 for i:=0;i<len(slots);i++{
  key:=i
  if slots[key]!=0{panic("reused producer word")}
  slots[key]=key+100
  job<-key
 }
}
func main(){
 work:=make(chan int,2)
 output:=make(chan int,5)
 for consumer:=0;consumer<2;consumer++{go drain(work,output)}
 produce(work)
 sum:=0
 for n:=0;n<len(slots);n++{sum+=<-output}
 println(sum)
}
`

func checkedSharedDynamicArrayFixture(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*typedIRSharedScalarArrayPlan,error){
 t.Helper()
 p:=frozenArrayCheckedPhysicalCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil{t.Fatal("actual checked dynamic-array source",err)}
 shared,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||shared!=nil{t.Fatalf("unexpected alternate dynamic-array ownership: %v %v",shared!=nil,err)}
 frozen:=prepareTypedIRFrozenArrays(p,q,shared)
 if frozen!=nil{t.Fatal("unexpected frozen-array alternative")}
 plan,err:=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,shared,frozen)
 return p,q,plan,err
}

func TestTypedIRSharedDynamicArrayTokenActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=typedIRSharedDynamicNeutralSource
 p,q,plan,err:=checkedSharedDynamicArrayFixture(t,source)
 if err!=nil||plan==nil||plan.dynamic==nil||len(plan.globals)!=1{t.Fatal("actual checked dynamic shared token receipt",err)}
 d:=plan.dynamic
 if len(d.spawns)!=1||len(d.accesses[d.producer])!=2||len(d.accesses[d.worker])!=4||len(d.accesses[d.entry])!=0{
  t.Fatalf("different actual dynamic array roster spawn=%d producer=%d worker=%d",len(d.spawns),len(d.accesses[d.producer]),len(d.accesses[d.worker]))
 }
 // The two selected consumers come from the real checked counted
 // launch, not two synthetic calls to a rewritten source fixture.
 var launch *IRInstr
 for key:=range d.spawns{launch=&d.entry.Blocks[key.block].Instrs[key.at]}
 if launch==nil||len(launch.Inputs)!=2||d.entry.Values[launch.Inputs[0]].Type!=d.entry.Values[launch.Inputs[1]].Type{
  t.Fatal("distinct same-typed actual channel samples required")
 }
 reject:=func(label,reason string,change,restore func()){
  t.Helper()
  change()
  if err:=verifyTypedIR(p);err!=nil{restore();t.Fatalf("%s did not preserve ordinary verifier-valid IR: %v",label,err)}
  bad,err:=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,nil,nil)
  restore()
  if err==nil||bad!=nil||!strings.Contains(err.Error(),reason){t.Fatalf("%s acquired dynamic array authority: %v",label,err)}
  if _,err=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,nil,nil);err!=nil||verifyTypedIR(p)!=nil{
   t.Fatalf("%s did not restore checked dynamic token source: %v",label,err)
  }
 }
 oldArg:=launch.Inputs[0]
 reject("copied same-type channel origin","consumer channel argument identity",func(){launch.Inputs[0]=launch.Inputs[1]},func(){launch.Inputs[0]=oldArg})
 var selectRow *IRInstr
 for _,block:=range d.worker.Blocks[1:]{for at:=range block.Instrs{
  row:=&block.Instrs[at];if row.Op==IRSelectCommit{
   if selectRow!=nil{t.Fatal("duplicate actual selected token receive")};selectRow=row
  }
 }}
 if selectRow==nil||len(selectRow.Results)!=3||d.worker.Values[selectRow.Results[0]].Type!=d.worker.Values[selectRow.Results[1]].Type{t.Fatal("different same-type ordinal/payload")}
 var tokenStore *IRInstr
 for _,block:=range d.worker.Blocks[1:]{for at:=range block.Instrs{
  row:=&block.Instrs[at];if row.Op==IRStore&&len(row.Inputs)==1&&row.Inputs[0]==selectRow.Results[1]{
   if tokenStore!=nil{t.Fatal("duplicate actual selected token assignment")};tokenStore=row
  }
 }}
 if tokenStore==nil{t.Fatal("missing actual receiver payload store")}
 oldPayload:=tokenStore.Inputs[0]
 reject("copied ordinal instead of receiver payload","receive ordinal or status",func(){tokenStore.Inputs[0]=selectRow.Results[0]},func(){tokenStore.Inputs[0]=oldPayload})
 var counter IRSymbolID
 info:=p.SourcePackage(d.producer.Package).Info
 var alias *types.Var
 ast.Inspect(d.producer.Body,func(n ast.Node)bool{
  if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok.String()==":="&&len(a.Lhs)==1&&len(a.Rhs)==1{
   rhs,yes:=a.Rhs[0].(*ast.Ident);lhs,other:=a.Lhs[0].(*ast.Ident)
   if yes&&other&&info.Uses[rhs]!=nil{alias,_=info.Defs[lhs].(*types.Var);obj,_:=info.Uses[rhs].(*types.Var);counter=q.familyBindings.locals[d.producer.Instance][obj]}
  }
  return true
 })
 if alias==nil||counter==0{t.Fatal("missing actual distinct counted alias and counter")}
 var access typedIRSharedDynamicAccess
 for _,a:=range d.accesses[d.producer]{access=a;break}
 if access.slot==0||access.slot==counter||p.Symbols[access.slot].Type!=p.Symbols[counter].Type||len(access.indexProducer.op.Places)!=1{t.Fatal("missing actual same-type token index control")}
 indexPlace:=&d.producer.Places[access.indexProducer.op.Places[0]];oldPlace:=*indexPlace
 reject("copied producer index token root","unproved unique counted token induction",func(){indexPlace.Symbol=counter},func(){*indexPlace=oldPlace})
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary dynamic scalar-array emitter",err)}
 mapped:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(mapped,"[std::sync::atomic::AtomicI64; 5]")!=1||strings.Count(mapped,"std::sync::atomic::Ordering::SeqCst")!=6||
  strings.Contains(mapped,"__rg_frozen_array_")||!strings.Contains(mapped,"std::thread::spawn(move ||"){
  t.Fatal("different actual dynamic shared element renderer",mapped)
 }
 // Independent arithmetic oracle: one token per original slot, each
 // actual shared Go word doubled by whichever worker received it.
 total:=0;for token:=0;token<5;token++{total+=2*(100+token)}
 if total!=1020{t.Fatal("different independent token sum")}
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/shared-dynamic-array-token",func(*testing.T)string{return source},"",fmt.Sprintf("%d\n",total))
}

func TestTypedIRSharedDynamicArrayAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=typedIRSharedDynamicNeutralSource
 for _,row:=range []struct{name,old,new,reason string}{
  {"duplicate-token","job<-key","job<-key;job<-key","unique direct token producer send"},
  {"post-send-write","job<-key","job<-key;slots[key]=0","producer element access after token send"},
  {"reused-token","key:=i","key:=0","send does not transfer"},
  {"wrong-receiver-index","slots[token]!=token+100","slots[0]!=token+100","array index is not the checked token"},
  {"receiver-reassign","case token:=<-job:","case token:=<-job: token=0","receive payload"},
  {"channel-alias","go drain(work,output)","alias:=work;go drain(alias,output)","consumer channel argument identity"},
  {"same-origin-formal-alias","go drain(work,output)","go drain(work,work)","consumer channel argument identity"},
  {"parent-after-transfer","produce(work)","produce(work);println(slots[0])","array use outside producer/consumer"},
  {"single-launch","consumer<2","consumer<1","multiple actual consumers"},
 }{t.Run(row.name,func(t *testing.T){
  if strings.Count(source,row.old)!=1{t.Fatal("different intended adjacent source control")}
  p,q,plan,err:=checkedSharedDynamicArrayFixture(t,strings.Replace(source,row.old,row.new,1))
  if plan!=nil||err==nil||!strings.Contains(err.Error(),row.reason){t.Fatalf("different exact dynamic proof refusal: %v",err)}
  if err=emitTypedIR(p,q);err==nil{t.Fatal("unproved dynamic array published ordinary source")}
 })}
 // Different source communication shape, with two direct launch
 // sites and a direct receive instead of the select descriptor.
 direct:=strings.Replace(source,"  select {\n  case token:=<-job:","  baseline:=17;_ = baseline\n  token:=<-job",1)
 direct=strings.Replace(direct,"   results<-slots[token]\n  }","   results<-slots[token]",1)
 direct=strings.Replace(direct,"for consumer:=0;consumer<2;consumer++{go drain(work,output)}","go drain(work,output);go drain(work,output)",1)
 p,q,plan,err:=checkedSharedDynamicArrayFixture(t,direct)
 if err!=nil||plan==nil||plan.dynamic==nil||len(plan.dynamic.spawns)!=2{t.Fatal("distinct checked direct-receive dynamic token source",err)}
 worker:=plan.dynamic.worker
 var receive,store *IRInstr
 var alternate IRValueID
 for _,block:=range worker.Blocks[1:]{
  for at:=range block.Instrs{
   row:=&block.Instrs[at]
   if row.Op==IRConst&&row.Constant!=nil&&row.Constant.Kind()==constant.Int&&len(row.Results)==1{
    n,exact:=constant.Int64Val(row.Constant);if exact&&n==17{alternate=row.Results[0]}
   }
   if row.Op==IRChanRecv{if receive!=nil{t.Fatal("duplicate direct receive")};receive=row}
  }
 }
 if receive==nil||len(receive.Results)!=1||alternate==0||worker.Values[alternate].Type!=worker.Values[receive.Results[0]].Type{t.Fatal("distinct earlier same-type direct receiver control")}
 for _,block:=range worker.Blocks[1:]{for at:=range block.Instrs{
  row:=&block.Instrs[at];if row.Op==IRStore&&len(row.Inputs)==1&&row.Inputs[0]==receive.Results[0]{if store!=nil{t.Fatal("duplicate direct receive binding")};store=row}
 }}
 if store==nil{t.Fatal("missing direct receive binding")}
 old:=store.Inputs[0];store.Inputs[0]=alternate
 ordinary:=verifyTypedIR(p)
 bad,refusal:=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,nil,nil)
 store.Inputs[0]=old
 if ordinary!=nil||bad!=nil||refusal==nil||!strings.Contains(refusal.Error(),"receive payload"){
  t.Fatalf("copied same-type direct receiver payload did not refuse at binding: ordinary=%v private=%v",ordinary,refusal)
 }
 if _,err=prepareTypedIRSharedDynamicScalarArraysChecked(p,q,nil,nil);err!=nil||verifyTypedIR(p)!=nil{t.Fatal("direct receiver restoration",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("distinct direct-receive ordinary source",err)}
}
