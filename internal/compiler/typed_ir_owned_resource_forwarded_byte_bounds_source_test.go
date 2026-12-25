package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedForwardedBoundsSource(t *testing.T){
 const source=`package main
type Cursor interface{ Done() bool }
type child struct{}
func (*child) Done()bool{return true}
type owner struct{}
func (o *owner) Forward(start,end []byte)(Cursor,error){return &child{},nil}
func (o *owner) Reverse(start,end []byte)(Cursor,error){return &child{},nil}
func scan(o *owner,rev bool,start,end []byte)bool{
 var it Cursor
 var err error
 if rev {it,err=o.Reverse(start,end)}else{it,err=o.Forward(start,end)}
 if err!=nil{return false}
 return it.Done()
}
func run()bool{
 o:=&owner{}
 return scan(o,false,nil,nil)&&scan(o,true,[]byte("lo"),[]byte("hi"))&&scan(o,false,[]byte{1},[]byte{})
}
func main(){_=run()}
`
 for _,tc:=range []struct{name,old,new,extra,want string}{
 {"exact-source-lineage","","","",""},
 {"extra-formal-observation","if rev {","_=len(start)\n if rev {","","additional byte bound"},
 {"formal-alias","if rev {","alias:=start;_=alias\n if rev {","","additional byte bound"},
 {"formal-mutation","if rev {","start[0]=1\n if rev {","","additional byte bound"},
 {"condition-rebind","if rev {","rev=false\n if rev {","","additional byte bound"},
 {"owner-rebind","if rev {","o=&owner{}\n if rev {","","additional byte bound"},
 {"owner-slot-address","if rev {","_=&o\n if rev {","","additional byte bound"},
 {"caller-retained-slice","return scan(o,false,nil,nil)","saved:=[]byte{1};return scan(o,false,saved,nil)","","not fresh or canonical nil"},
 {"caller-arbitrary-slice-return","[]byte(\"lo\")","unknown()","\nfunc unknown()[]byte{return []byte{1}}\n","not fresh or canonical nil"},
 {"swapped-factory-arguments","o.Reverse(start,end)","o.Reverse(end,start)","","mutually exclusive top-level"},
 {"duplicate-factory","o.Reverse(start,end)","o.Forward(start,end)","","mutually exclusive top-level"},
 {"extra-direct-factory","if err!=nil","_,_=o.Forward(nil,nil)\n if err!=nil","","additional byte bound"},
 {"saved-factory-method","if err!=nil","f:=o.Forward;_=f\n if err!=nil","","additional byte bound"},
 {"goto-reentry","var err error","var err error\n again: _=false","","additional byte bound"},
 {"helper-function-value","return scan(o,false,nil,nil)","f:=scan;return f(o,false,nil,nil)","","function value or non-direct"},
 {"closure-caller","return scan(o,false,nil,nil)","f:=func()bool{return scan(o,false,nil,nil)};return f()","","closure/concurrent/deferred"},
 {"condition-global","if rev {","if externalReverse {","\nvar externalReverse bool\n","mutually exclusive top-level"},
 }{t.Run(tc.name,func(t *testing.T){
  body:=source
  if tc.old!=""{
   if strings.Count(body,tc.old)!=1{t.Fatal("different actual source control anchor")}
   body=strings.Replace(body,tc.old,tc.new,1)
  }
  if tc.name=="goto-reentry"{body=strings.Replace(body,"return it.Done()","if false{goto again};return it.Done()",1)}
  body+=tc.extra
  root:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/forwardbounds\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(body),0600);err!=nil{t.Fatal(err)}
  p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatalf("actual original source fixture typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.test/forwardbounds"]
  if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked fixture")}
  owner:=pkg.Type.Scope().Lookup("owner").Type().(*types.Named)
  helper:=pkg.Type.Scope().Lookup("scan").(*types.Func)
  methods:=types.NewMethodSet(types.NewPointer(owner))
  factories:=[]*types.Func{methods.Lookup(pkg.Type,"Forward").Obj().(*types.Func),methods.Lookup(pkg.Type,"Reverse").Obj().(*types.Func)}
  proof,err:=typedIROwnedForwardedBoundsSourceFor(p,owner,helper,0,[]int{2,3},factories)
  if tc.want!=""{
   if err==nil||proof!=nil||!strings.Contains(err.Error(),tc.want){t.Fatalf("different actual checked source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if proof==nil||!proof.SourceFreshAndSoleForwardingOnly||proof.Helper.ID!="go.func/v1:example.test/forwardbounds#scan"||
  proof.OwnerParameter!=0||len(proof.Factories)!=2||len(proof.Callers)!=3||proof.Factories[0].Branch!="then"||proof.Factories[1].Branch!="else"||
  proof.Factories[0].Target.ID!="go.method/v1:example.test/forwardbounds#owner.Reverse"||
  proof.Factories[1].Target.ID!="go.method/v1:example.test/forwardbounds#owner.Forward"{t.Fatalf("different exact forwarded source roster: %+v",proof)}
  want:=[][]string{{"nil","nil"},{"fresh_string_conversion","fresh_string_conversion"},{"fresh_literal","fresh_literal"}}
  for j,caller:=range proof.Callers{
   if len(caller.Arguments)!=2||caller.Caller!="go.func/v1:example.test/forwardbounds#run"{t.Fatal("different actual caller")}
   for k,arg:=range caller.Arguments{if arg.Kind!=want[j][k]||arg.Parameter!=k+2||!typedIRManualCanonicalDigest(arg.SHA256){t.Fatalf("different actual fresh byte argument: %+v",arg)}}
  }
 })}
}
