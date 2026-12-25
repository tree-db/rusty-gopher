package compiler

import (
 "go/types"
 "strings"
 "testing"
)

// No imported package or external resource is needed to prove the
// owner-only branch of the checked lifecycle theorem used by normal v7.
const typedIROwnedStableOwnerSource=`package main
type sourceError string
func(e sourceError) Error()string{return string(e)}
var ErrClosed error=sourceError("closed")
type Holder struct{closed bool;data int}
func New()(*Holder,error){return &Holder{},nil}
func(h *Holder) Read()(int,error){
 if h==nil||h.closed{return 0,ErrClosed}
 h.data++
 return h.data,nil
}
func(h *Holder) Close()error{if h==nil||h.closed{return nil};h.closed=true;return nil}
func main(){ h,err:=New();_ = err;_,_=h.Read();_ = h.Close() }
`
func TestTypedIROwnedStableDirectOwnerOnly(t *testing.T){
 prove:=func(source string)error{
  t.Helper()
  p:=diagnosticCheckedCommand(t,source)
  scope:=p.SourcePackage(1).Type.Scope()
  owner:=scope.Lookup("Holder").Type().(*types.Named)
  methods:=types.NewMethodSet(types.NewPointer(owner))
  var all []*typedIROwnedLifecycleContract
  var retire *typedIROwnedLifecycleGuard
  for _,r:=range []struct{name,mode string}{{"New","construct_owned"},{"Read","read_owned"},{"Close","retire_idempotent"}}{
   var fn *types.Func
   if r.name=="New"{fn=scope.Lookup(r.name).(*types.Func)}else{fn=methods.Lookup(owner.Obj().Pkg(),r.name).Obj().(*types.Func)}
   c,err:=typedIROwnedLifecycleContractFor(p,owner,fn,r.mode,nil);if err!=nil{return err}
   all=append(all,c)
   if r.mode=="retire_idempotent"{
    retire,err=typedIROwnedLifecycleGuardFor(p,c,nil,nil);if err!=nil{return err}
    if err=typedIROwnedLifecycleDirectBoolRetire(p,retire);err!=nil{return err}
   }
  }
  if err:=typedIROwnedLifecycleDirectHandleFence(p,owner,all);err!=nil{return err}
  return typedIROwnedLifecycleStableFields(p,owner,nil,all,nil,retire,nil)
 }
 if err:=prove(typedIROwnedStableOwnerSource);err!=nil{t.Fatalf("ordinary private data mutation should remain hand-owned: %v",err)}
 for _,row:=range []struct{before,after string}{
  {"h.data++","h.closed=true;h.data++"},
  {"h.data++","alias:=h;alias.closed=true;h.data++"},
  {"h.data++","*h=Holder{closed:true};h.data++"},
  {"return &Holder{},nil","return &Holder{closed:true},nil"},
 }{
  src:=strings.Replace(typedIROwnedStableOwnerSource,row.before,row.after,1)
  if src==typedIROwnedStableOwnerSource{t.Fatal("missing actual adverse fixture source")}
  if err:=prove(src);err==nil||!strings.Contains(err.Error(),"stable bridge-owned resource lifecycle fields"){t.Fatalf("accepted or misclassified owner lifecycle change %q: %v",row.after,err)}
 }
}
