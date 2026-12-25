package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedFreshLocalConstructorSource(t *testing.T){
 const body=`package main
import "errors"
var Err=errors.New("closed")
type state struct{ callback func() int }
func (s *state) Set(f func()int){s.callback=f}
type Owner struct{ child *state }
func (r *Owner) Value() int{return 1}
var cached *Owner
func Open(enabled bool)(*Owner,error){
 cleanup:=func(cause error)(*Owner,error){return nil,cause}
 if !enabled{return cleanup(Err)}
 s:=&state{}
 item:=&Owner{child:s}
 return item,nil
}
func main(){_,_=Open(true)}
`
 for _,tc:=range []struct{name,old,new,want string;positive bool}{
 {"actual-fresh-local-cleanup","","","",true},
 {"owned-bound-callback-still-unresolved","return item,nil","s.Set(item.Value)\n return item,nil","bound_owner_method_value_argument",false},
 {"cached-return","s:=&state{}","if cached!=nil{return cached,nil}\n s:=&state{}","unproved_outer_return",false},
 {"local-alias-return","return item,nil","if enabled {other:=item;return other,nil}\n return item,nil","unproved_outer_return",false},
 {"replacement-allocation","return item,nil","item=&Owner{}\n return item,nil","unproved_local_owner_use",false},
 {"global-escape","return item,nil","cached=item\n return item,nil","unproved_local_owner_use",false},
 {"closure-capture","return item,nil","callback:=func(){_=item};_=callback\n return item,nil","owner_captured_by_closure",false},
 {"cleanup-nonnil-owner","return nil,cause","return &Owner{},cause","unproved_tuple_return",false},
 {"cleanup-rebound","if !enabled","cleanup=func(cause error)(*Owner,error){return &Owner{},cause}\n if !enabled","unproved_tuple_return",false},
 {"cleanup-function-alias","if !enabled","other:=cleanup;_=other\n if !enabled","unproved_tuple_return",false},
 {"nil-success","s:=&state{}","if enabled{return nil,nil}\n s:=&state{}","unproved_outer_return",false},
 {"owner-field-write","return item,nil","item.child=s\n return item,nil","unproved_local_owner_use",false},
 {"goto-reentry","s:=&state{}","again:\n s:=&state{}","goto_reenters_allocation_scope",false},
 }{t.Run(tc.name,func(t *testing.T){
  source:=body
  if tc.old!=""{
   if strings.Count(source,tc.old)!=1{t.Fatal("different original source control anchor")}
   source=strings.Replace(source,tc.old,tc.new,1)
  }
  if tc.name=="goto-reentry"{source=strings.Replace(source,"return item,nil","if !enabled{goto again}\n return item,nil",1)}
  root:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/freshlocal\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
  p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatalf("actual source fixture typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.test/freshlocal"]
  if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked fixture")}
  owner:=pkg.Type.Scope().Lookup("Owner").Type().(*types.Named);origin:=pkg.Type.Scope().Lookup("Open").(*types.Func)
  proof,err:=typedIROwnedFreshLocalConstructorSource(p,owner,origin);if err!=nil{t.Fatal(err)}
  if proof==nil||proof.Variable!="item"||proof.Owner!="example.test/freshlocal#Owner"||!typedIRManualCanonicalDigest(proof.Allocation.SHA256){t.Fatal("missing actual source allocation")}
  if proof.FreshOuterReturnOnly!=tc.positive{t.Fatalf("unexpected local fresh-return verdict: %+v",proof)}
  if tc.positive{
   if len(proof.Returns)!=2||proof.Returns[0].Kind!="checked_local_cleanup_nil_owner"||proof.Returns[0].Cleanup==nil||
   proof.Returns[1].Kind!="fresh_local_owner_success"||len(proof.Unresolved)!=0{t.Fatalf("different actual selected return evidence: %+v",proof)}
  }else{
   found:=false
   for _,r:=range proof.Unresolved{if r.Kind==tc.want{
    found=true
    if tc.name=="owned-bound-callback-still-unresolved"&&(r.Callback!="go.method/v1:example.test/freshlocal#Owner.Value"||
    r.Sink!="go.method/v1:example.test/freshlocal#state.Set"||r.CallbackSource==nil||r.SinkSource==nil||r.SinkCall==nil){t.Fatalf("different exact callback candidate: %+v",r)}
   }}
   if !found{t.Fatalf("missing actual unresolved source fact %s: %+v",tc.want,proof.Unresolved)}
  }
 })}
}
