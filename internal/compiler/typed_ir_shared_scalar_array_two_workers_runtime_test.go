package compiler

import (
 "strings"
 "testing"
)

// A different actual direct consumer shape: each of the two goroutines
// receives exactly one token and returns. The receiver identities and
// tokens are independently observed, regardless of scheduling order.
// A compiler that launches only one worker cannot produce both rows.
const typedIRSharedDynamicEachConsumerSource=`package main
var book [2]int
func once(in chan int,out chan int,identity int){
 token:=<-in
 if book[token]!=token+21{panic("different shared word")}
 book[token]=book[token]+10
 out<-identity*1000+book[token]*10+token
}
func feed(in chan int){
 for slot:=0;slot<len(book);slot++{
  book[slot]=slot+21
  in<-slot
 }
}
func main(){
 work:=make(chan int,1)
 result:=make(chan int,2)
 go once(work,result,3)
 go once(work,result,7)
 feed(work)
 a:=<-result
 b:=<-result
 idA,idB:=a/1000,b/1000
 tokenA,tokenB:=a%10,b%10
 valueA,valueB:=(a%1000)/10,(b%1000)/10
 if idA+idB!=10||idA*idB!=21{panic("different consumers")}
 if tokenA+tokenB!=1||tokenA*tokenB!=0{panic("different tokens")}
 if valueA!=31+tokenA||valueB!=31+tokenB{panic("different shared results")}
 println(idA+idB,tokenA+tokenB,valueA+valueB)
}
`

func TestTypedIRSharedDynamicArrayEachConsumerActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=typedIRSharedDynamicEachConsumerSource
 p,q,plan,err:=checkedSharedDynamicArrayFixture(t,source)
 if err!=nil||plan==nil||plan.dynamic==nil||len(plan.globals)!=1{
  t.Fatal("actual checked two independent consumer source",err)
 }
 d:=plan.dynamic
 if len(d.spawns)!=2||len(d.accesses[d.producer])!=1||len(d.accesses[d.worker])!=4||len(d.accesses[d.entry])!=0{
  t.Fatalf("different actual one-token consumer roster: launch=%d producer=%d worker=%d",
   len(d.spawns),len(d.accesses[d.producer]),len(d.accesses[d.worker]))
 }
 receives,returns:=0,0
 for _,block:=range d.worker.Blocks[1:]{
  if block.Term.Kind==IRReturn{returns++}
  for _,op:=range block.Instrs{
   if op.Op==IRChanRecv{receives++}
   if op.Op==IRSelectCommit{t.Fatal("different actual direct single receiver")}
  }
 }
 if receives!=1||returns==0{t.Fatal("different actual single-receive/return worker")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary each-consumer source",err)}
 mapped:=string(p.Compiler.files["src/go/program.rs"])
 if strings.Count(mapped,"[std::sync::atomic::AtomicI64; 2]")!=1||
    strings.Count(mapped,"std::sync::atomic::Ordering::SeqCst")!=5||
    strings.Count(mapped,"std::thread::spawn(move ||")!=2||
    strings.Contains(mapped,"__rg_frozen_array_"){t.Fatal("different actual two-launch shared renderer",mapped)}
 // Separate fixed output oracle: worker IDs {3,7}, tokens {0,1},
 // independently modified actual shared words {31,32}.
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/shared-dynamic-each-consumer",
  func(*testing.T)string{return source},"","10 1 63\n")
}
