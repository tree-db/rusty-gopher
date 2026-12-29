package compiler

import "testing"

// Independent receiverless callable formal through a deferred direct
// recover observer. No captured callable, interface data, equality
// trap, or new recovery ownership is introduced by this source probe.
func TestTypedIRRecoverCallableFormalFreshSourceFirst(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func catch(f func()){
 defer func(){
  if recover()==nil{panic("missing panic")}
  println("caught")
 }()
 f()
}
func first(){panic("first")}
func second(){panic("second")}
func main(){catch(first);catch(second);println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-callable-formal-fresh",func(*testing.T)string{return source},"","caught\ncaught\ndone\n")
}
