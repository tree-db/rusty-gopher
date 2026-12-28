package compiler

import "testing"

// A distinct fresh actual command. The new source graph establishes
// that outside is not entered from a defer-registering frame. Existing
// recovery emission must separately own the completed observer and
// fatal signal; this does not claim that plain process-exit code is used.
func TestTypedIRPlainPanicCompletedRecoverContextFreshFatalParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func observe(){println("completed observation",recover()==nil)}
func completed(){defer observe();println("completed helper")}
func outside(){panic("outside marker")}
func main(){completed();outside()}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary fresh fatal source preflight",err)}
 var owner *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="outside"{owner=f}}
 if owner==nil||!typedIRPlainPanicNoActiveDefer(p,q,owner,nil)||typedIRPlainStringPanicScopeWithTransaction(p,q,nil,owner)!=nil{
  t.Fatal("unproved separate fresh completed defer context")
 }
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil{t.Fatal("actual ordinary recovery owner must independently qualify fresh fatal source")}
 stderr:="completed helper\ncompleted observation true\npanic: outside marker\n"
 typedIRNumericProductionParityCheckedStreams(t,"example.invalid/ordinary-completed-recover-context-fatal",source,3,"",&stderr,
  typedIRNumericFatalObservation{recovery:true,markers:[]string{"crate::go_recover::observe_recovery(go_recovery)","crate::go_recover::recover_string_panic("}})
}
