package compiler

import "testing"

// Distinct real worker ownership without a WaitGroup: a checked
// SeqCst global signal and a private record field, synchronized by
// actual channel completion. Source-first admission decides whether
// native and Go-free Rust execution may begin.
func TestTypedIRAtomicInt32ChannelWorkerFreshParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "sync/atomic"
var ready int32
type Counter struct{N,M int32}
func worker(out chan int32){
 var c Counter
 for atomic.LoadInt32(&ready)==0{}
 atomic.StoreInt32(&c.N,17)
 atomic.StoreInt32(&c.M,-3)
 out<-atomic.LoadInt32(&c.N)+atomic.LoadInt32(&c.M)
}
func main(){
 out:=make(chan int32)
 go worker(out)
 atomic.StoreInt32(&ready,1)
 println(<-out)
}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/atomic-int32-channel-worker",func(*testing.T)string{return source},"","14\n")
}
