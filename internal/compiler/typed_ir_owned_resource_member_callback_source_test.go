package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedMemberCallbackSource(t *testing.T){
 const body=`package main
import "errors"
var Err=errors.New("closed")
type member struct{ callback func(int)(int,error); other func(int)(int,error) }
func newMember()*member{return &member{}}
func (m *member) set(fn func(int)(int,error)){m.callback=fn}
func (m *member) invoke(i int)(int,error){
 if m.callback==nil{return 0,Err}
 return m.callback(i)
}
type Owner struct{ member *member }
func (r *Owner) value(i int)(int,error){return i,nil}
func Open(enabled bool)(*Owner,error){
 c:=newMember()
 cleanup:=func(err error)(*Owner,error){_,_=c.invoke(0);return nil,err}
 if !enabled{return cleanup(Err)}
 r:=&Owner{member:c}
 c.set(r.value)
 return r,nil
}
func main(){_,_=Open(true)}
`
 for _,tc:=range []struct{name,old,new,append,want string}{
 {"exact-private-member-callback","","","",""},
 {"whole-member-replacement-unresolved","","","\nfunc replaceWhole(m *member){*m=member{}}\n",""},
 {"wrong-member","r:=&Owner{member:c}","different:=newMember()\n r:=&Owner{member:different}","","same local member"},
 {"member-rebound","c.set(r.value)","c=newMember()\n c.set(r.value)","","member local pointer rebound"},
 {"member-slot-address","c.set(r.value)","_= &c\n c.set(r.value)","","member local pointer slot address"},
 {"other-setter-call","","","\nfunc alternate(m *member){m.set(nil)}\n","alternate setter reference"},
 {"setter-extra-effect","m.callback=fn","m.callback=fn;m.other=fn","","actual exact private setter source"},
 {"wrong-setter-field","m.callback=fn","m.other=fn","","complete actual setter and direct callback field-use census"},
 {"field-write-elsewhere","","","\nfunc alternate(m *member){m.callback=nil}\n","unproved callback field"},
 {"field-value-escape","return m.callback(i)","f:=m.callback;return f(i)","","unproved callback field"},
 {"field-address-escape","return m.callback(i)","_= &m.callback;return m.callback(i)","","unproved callback field"},
 {"field-closure-escape","return m.callback(i)","f:=func()(int,error){return m.callback(i)};return f()","","escaping callback field use"},
 {"alternate-field-initializer","","","\nfunc alternate()*member{return &member{callback:nil}}\n","alternate callback field initializer"},
 {"factory-nonzero-callback","return &member{}","return &member{callback:func(i int)(int,error){return i,nil}}","","initially nil"},
 {"cached-member-factory","return &member{}","return &cachedMember","\nvar cachedMember member\n","fresh member literal"},
 }{t.Run(tc.name,func(t *testing.T){
  source:=body
  if tc.old!=""{
   if strings.Count(source,tc.old)!=1{t.Fatal("different exact source control anchor")}
   source=strings.Replace(source,tc.old,tc.new,1)
  }
  source+=tc.append
  root:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/membercallback\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
  p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatalf("actual checked fixture typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.test/membercallback"]
  if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked fixture")}
  owner:=pkg.Type.Scope().Lookup("Owner").Type().(*types.Named);origin:=pkg.Type.Scope().Lookup("Open").(*types.Func)
  proof,err:=typedIROwnedMemberCallbackSource(p,owner,origin)
  if tc.want!=""{
   if err==nil||proof!=nil||!strings.Contains(err.Error(),tc.want){t.Fatalf("different actual source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if proof==nil||proof.Owner!="example.test/membercallback#Owner"||proof.Member!="example.test/membercallback#member"||
  proof.MemberVariable!="c"||proof.MemberField!="member"||proof.MemberFieldIndex!=0||proof.CallbackField!="callback"||proof.CallbackFieldIndex!=0||
  proof.Factory.ID!="go.func/v1:example.test/membercallback#newMember"||
  proof.Callback.ID!="go.method/v1:example.test/membercallback#Owner.value"||proof.Setter.ID!="go.method/v1:example.test/membercallback#member.set"||
  len(proof.FieldUses)!=3||len(proof.OtherMemberUses)!=1||proof.OtherMemberUses[0].Kind!="unresolved_member_cleanup_or_closure_capture"{
   t.Fatalf("different actual owned-member callback source observation: %+v",proof)
  }
  if tc.name=="whole-member-replacement-unresolved"{
   found:=false;for _,use:=range proof.WholeMemberUses{if use.Kind=="unresolved_whole_member_replacement"{found=true}}
   if !found{t.Fatal("whole-member callback replacement not recorded unresolved")}
  }else if len(proof.WholeMemberUses)!=0{t.Fatal("unexpected whole-member value observation")}
  // Even the accepted source witness leaves unresolved cleanup and
  // the constructor's owner bound callback; never admit the fresh
  // owner theorem as an independently complete ownership proof.
  fresh,err:=typedIROwnedFreshLocalConstructorSource(p,owner,origin)
  if err!=nil||fresh.FreshOuterReturnOnly||len(fresh.Unresolved)!=1{t.Fatalf("incorrectly granted callback ownership: %+v %v",fresh,err)}
 })}
}
