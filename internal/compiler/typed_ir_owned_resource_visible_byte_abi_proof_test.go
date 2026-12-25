package compiler

import (
 "go/types"
 "strings"
 "testing"
)

const typedIROwnedVisibleByteNeutral = `package main
type Vault struct{ closed bool }
func Open()(*Vault,error){return &Vault{},nil}
func(v *Vault) Has(key []byte)(bool,error){
 if key==nil{return false,nil}
 return len(key)>0&&key[0]!=0,nil
}
func(v *Vault) Close()error{if v==nil||v.closed{return nil};v.closed=true;return nil}
func main(){
 v,err:=Open();_ = err
 _,_ = v.Has(nil); _,_ = v.Has([]byte{0xff,0}); _,_ = v.Has([]byte("x")); _,_ = v.Has([]byte(nil))
 _ = v.Close()
}
`

func TestTypedIROwnedVisibleByteSourceProof(t *testing.T){
 prove:=func(source string)(*typedIROwnedVisibleByteProof,error){
  t.Helper()
  p:=diagnosticCheckedCommand(t,source)
  scope:=p.SourcePackage(1).Type.Scope()
  owner:=scope.Lookup("Vault").Type().(*types.Named)
  methods:=types.NewMethodSet(types.NewPointer(owner))
  var all []*typedIROwnedLifecycleContract
  var read *typedIROwnedLifecycleContract
  for _,r:=range []struct{name,mode string}{{"Open","construct_owned"},{"Has","read_owned"},{"Close","retire_idempotent"}}{
   var fn *types.Func
   if r.name=="Open"{fn=scope.Lookup(r.name).(*types.Func)}else{fn=methods.Lookup(owner.Obj().Pkg(),r.name).Obj().(*types.Func)}
   c,err:=typedIROwnedLifecycleContractFor(p,owner,fn,r.mode,nil);if err!=nil{return nil,err}
   all=append(all,c);if r.name=="Has"{read=c}
  }
  return typedIROwnedLifecycleVisibleByteProofFor(p,read,all,typedIROwnedVisibleByteMode{Parameter:0,Maximum:64})
 }
 got,err:=prove(typedIROwnedVisibleByteNeutral)
 if err!=nil||got==nil||len(got.sites)!=4{t.Fatalf("actual source byte proof: %v",err)}
 want:=[]string{"nil","fresh_literal","fresh_string_conversion","nil_conversion"}
 for j,r:=range got.sites{if r.Kind!=want[j]||r.End<=r.Start||!typedIRManualCanonicalDigest(r.ArgumentSHA256)||!typedIRManualCanonicalDigest(r.CallSHA256){t.Fatalf("different checked caller byte site %d: %+v",j,r)}}
 for _,bad:=range []struct{before,after string}{
  {`_,_ = v.Has([]byte("x"))`,`key:=[]byte("x"); _,_ = v.Has(key)`},
  {`_,_ = v.Has([]byte("x"))`,`value:=v.Has; _,_ = value([]byte("x"))`},
  {`return len(key)>0&&key[0]!=0,nil`,`if len(key)>0{key[0]=1}; return len(key)>0,nil`},
  {`return len(key)>0&&key[0]!=0,nil`,`return cap(key)>0,nil`},
  {`return len(key)>0&&key[0]!=0,nil`,`if len(key)>0{p:=&key[0];_ = p};return len(key)>0,nil`},
  {`return len(key)>0&&key[0]!=0,nil`,`return func()bool{return len(key)>0}(),nil`},
 }{
  source:=strings.Replace(typedIROwnedVisibleByteNeutral,bad.before,bad.after,1)
  if source==typedIROwnedVisibleByteNeutral{t.Fatal("missing exact negative fixture anchor")}
  if _,err:=prove(source);err==nil{t.Fatalf("accepted unproved byte boundary: %s",bad.after)}
 }
}

func TestTypedIROwnedVisibleByteABIModeIsExplicit(t *testing.T){
 source:=strings.Repeat("a",64)
 first:=typedIROwnedVisibleByteABISHA(source,typedIROwnedVisibleByteMode{Parameter:0,Maximum:64})
 again:=typedIROwnedVisibleByteABISHA(source,typedIROwnedVisibleByteMode{Parameter:0,Maximum:64})
 changed:=typedIROwnedVisibleByteABISHA(source,typedIROwnedVisibleByteMode{Parameter:0,Maximum:65})
 parameter:=typedIROwnedVisibleByteABISHA(source,typedIROwnedVisibleByteMode{Parameter:1,Maximum:64})
 if !typedIRManualCanonicalDigest(first)||first!=again||first==source||first==changed||first==parameter||
  typedIROwnedVisibleByteABISHA(source,typedIROwnedVisibleByteMode{Parameter:0,Maximum:0})!=""{
  t.Fatal("visible byte mode did not independently pin actual hand ABI")
 }
}
