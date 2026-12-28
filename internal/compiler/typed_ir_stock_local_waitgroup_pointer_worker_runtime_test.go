package compiler

import "testing"

// Distinct actual local WaitGroup ownership candidate: a fresh local
// zero value is sampled by explicit pointer into two direct worker
// invocations. The parent observes completion of both real tasks.
// Source-first; no local owner or escape authority is introduced.
func TestTypedIRLocalWaitGroupPointerWorkerFreshParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "sync"
func worker(group *sync.WaitGroup,out chan int,n int){
 out<-n
 group.Done()
}
func main(){
 var group sync.WaitGroup
 out:=make(chan int,2)
 group.Add(2)
 go worker(&group,out,3)
 go worker(&group,out,7)
 group.Wait()
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/local-waitgroup-pointer-worker",func(*testing.T)string{return source},"","10 21\n")
}
