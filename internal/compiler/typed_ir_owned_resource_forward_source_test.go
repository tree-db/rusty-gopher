package compiler

import (
 "go/types"
 "strings"
 "testing"
)

const typedIROwnedForwardSourceNeutral=`package main
type sourceError string
func(e sourceError) Error()string{return string(e)}
var ErrClosed error=sourceError("closed")
type Holder struct{closed bool;value int}
func New()(*Holder,error){return &Holder{value:7},nil}
func(h *Holder) Read(index int)(int,error){if h==nil||h.closed{return 0,ErrClosed};return h.value+index,nil}
func(h *Holder) Close()error{if h==nil||h.closed{return nil};h.closed=true;return nil}
func Forward(h *Holder,index int)(int,error){alias:=h;return alias.Read(index)}
func Relay(h *Holder,index int)(int,error){return Forward(h,index)}
func main(){ h,err:=New();_ = err; _,_=Relay(h,1);_,_=Forward(nil,2);_ = h.Close() }
`

func TestTypedIROwnedOrdinaryForwarderSourceFence(t *testing.T){
 prepare:=func(source string)(*typedIROwnedForwarderSourcePlan,error){
  t.Helper()
  p:=diagnosticCheckedCommand(t,source)
  scope:=p.SourcePackage(1).Type.Scope()
  owner:=scope.Lookup("Holder").Type().(*types.Named)
  methods:=types.NewMethodSet(types.NewPointer(owner))
  var all []*typedIROwnedLifecycleContract
  for _,r:=range []struct{name,mode string}{{"New","construct_owned"},{"Read","read_owned"},{"Close","retire_idempotent"}}{
   var fn *types.Func
   if r.name=="New"{fn=scope.Lookup(r.name).(*types.Func)}else{fn=methods.Lookup(owner.Obj().Pkg(),r.name).Obj().(*types.Func)}
   c,err:=typedIROwnedLifecycleContractFor(p,owner,fn,r.mode,nil);if err!=nil{return nil,err}
   all=append(all,c)
  }
  if source==typedIROwnedForwardSourceNeutral&&typedIROwnedLifecycleDirectHandleFence(p,owner,all)==nil{
   t.Fatal("old direct-only source profile silently admitted forwarding")
  }
  return prepareTypedIROwnedForwarderSourcePlan(p,owner,all)
 }
 got,err:=prepare(typedIROwnedForwardSourceNeutral)
 if err!=nil||got==nil||len(got.byOrigin)!=2||len(got.calls)!=3{t.Fatalf("actual checked source forwarding roster: %v",err)}
 for _,x:=range got.calls{
  if x.caller==nil||x.target==nil||len(x.target.params)!=1||x.target.params[0]==nil||
   !typedIRManualCanonicalDigest(x.callSHA)||x.end<=x.start{t.Fatalf("different actual source forwarder call: %+v",x)}
 }
 for _,row:=range []struct{before,after string}{
  {"func Relay(h *Holder,index int)(int,error){return Forward(h,index)}",
   "func Relay(h *Holder,index int)(*Holder,error){return h,nil}"},
  {"func Forward(h *Holder,index int)(int,error){alias:=h;return alias.Read(index)}",
   "var escaped *Holder\nfunc Forward(h *Holder,index int)(int,error){escaped=h;return h.Read(index)}"},
  {"alias:=h;return alias.Read(index)","fn:=func()(int,error){return h.Read(index)};return fn()"},
  {"_,_=Relay(h,1)","fn:=Relay;_,_=fn(h,1)"},
  {"alias:=h;return alias.Read(index)","_ = any(h);return h.Read(index)"},
  {"func Forward(h *Holder,index int)(int,error){alias:=h;return alias.Read(index)}",
   "func consume(v any){}\nfunc Forward(h *Holder,index int)(int,error){consume(h);return h.Read(index)}"},
  {"alias:=h;return alias.Read(index)","values:=[]*Holder{h};_ = values;return h.Read(index)"},
  {"func main(){","var startup,_=Forward(nil,2)\nfunc main(){"},
  {"func main(){","type Probe struct{}\nfunc(Probe) Run(){h,e:=New();_ = e;_,_=Forward(h,1)}\nfunc main(){"},
 }{
  src:=strings.Replace(typedIROwnedForwardSourceNeutral,row.before,row.after,1)
  if src==typedIROwnedForwardSourceNeutral{t.Fatal("missing exact adverse fixture source")}
  if _,err:=prepare(src);err==nil{t.Fatalf("accepted owner forwarding outside checked source boundary: %s",row.after)}
 }
}
