package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Unrelated actual checked source with a single-result view, original
// generated forwarding/copy source and readonly range transformation.
// This exercises source consumer policy only, not IR or runtime epochs.
func TestTypedIROwnedSingleResultViewSource(t *testing.T){
 module:="module example.com/singleview\n\ngo 1.26\n"
 lib:=`package owner
type Cursor interface { Key() []byte; KeyCopy([]byte) []byte; Next() }
type Owner struct { data []byte }
type CursorState struct { parent *Owner }
func New() *Owner{return &Owner{data:[]byte{1,2}}}
func (o *Owner) Cursor()(Cursor,error){return &CursorState{parent:o},nil}
func (c *CursorState) Raw() []byte{return c.parent.data}
func (c *CursorState) Other() []byte{return nil}
func (c *CursorState) Key() []byte{return c.Raw()}
func (c *CursorState) KeyCopy(dst []byte) []byte{
 v:=c.Raw()
 if v==nil{return nil}
 return append(dst[:0],v...)
}
func (c *CursorState) Next(){}
`
 main:=`package main
import "example.com/singleview/owner"
var global []byte
func otherEncode(value []byte) string { return string(value) }
func encode(value []byte) string {
 out:=make([]byte,len(value))
 for i,b:=range value{out[i]=b^0x20}
 return string(out)
}
func scan(o *owner.Owner){
 c,e:=o.Cursor();if e!=nil{return}
 for i:=0;i<2;i++{
  println(encode(c.Key()),encode(c.KeyCopy(nil)))
  c.Next()
 }
}
func main(){scan(owner.New())}
`
 check:=func(t *testing.T,library,src,want string){
  t.Helper();root:=t.TempDir()
  for path,body:=range map[string]string{"go.mod":module,"owner/owner.go":library,"cmd/probe/main.go":src}{
   file:=filepath.Join(root,filepath.FromSlash(path));if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(file,[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual source control typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.com/singleview/owner"];mainPkg:=p.Compiler.pkgs["example.com/singleview/cmd/probe"]
  if pkg==nil||pkg.Type==nil||mainPkg==nil||mainPkg.Type==nil{t.Fatal("missing selected original checker types")}
  owner:=pkg.Type.Scope().Lookup("Owner").Type().(*types.Named);child:=pkg.Type.Scope().Lookup("CursorState").Type().(*types.Named)
  parentSel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,"Cursor")
  if parentSel==nil{t.Fatal("missing actual derive")}
  derive,err:=typedIROwnedLifecycleContractFor(p,owner,parentSel.Obj().(*types.Func),"derive_owned_interface",child);if err!=nil{t.Fatal(err)}
  method:=func(name string)*types.Func{
   m:=types.NewMethodSet(types.NewPointer(child)).Lookup(pkg.Type,name);if m==nil{t.Fatal("missing checked child method")};return m.Obj().(*types.Func)
  }
  consumer:=mainPkg.Type.Scope().Lookup("encode").(*types.Func)
  proof,err:=typedIROwnedSingleViewSourceFence(p,derive,method("Raw"),method("Key"),method("KeyCopy"),consumer)
  if want!=""{
   if err==nil||proof!=nil||!strings.Contains(err.Error(),want){t.Fatalf("different actual checked source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if proof==nil||len(proof.Calls)!=2||len(proof.ConsumerUses)!=2||!typedIRManualCanonicalDigest(proof.ABISHA256)||
   proof.Calls[0].Destination!="none"||proof.Calls[1].Destination!="literal_nil"||
   !typedIRManualCanonicalDigest(proof.ForwardCallSHA256)||!typedIRManualCanonicalDigest(proof.CopyAppendSHA256){
   t.Fatalf("different actual source view/copy/consumer receipt: %+v",proof)
  }
  uses:=map[string]int{};for _,u:=range proof.ConsumerUses{uses[u.Kind]++}
  if len(uses)!=2||uses["length"]!=1||uses["range_scalar_copy"]!=1{t.Fatalf("different actual readonly source uses: %v",uses)}
 }
 t.Run("actual-forward-copy-readonly-range",func(t *testing.T){check(t,lib,main,"")})
 line:="println(encode(c.Key()),encode(c.KeyCopy(nil)))"
 for _,tc:=range []struct{name,old,new,want string;library bool}{
  {"other-forward","func (c *CursorState) Key() []byte{return c.Raw()}","func (c *CursorState) Key() []byte{return c.Other()}","forward not exact selected",true},
  {"unused-internal-view","func (c *CursorState) Other() []byte{return nil}","func (c *CursorState) Other() []byte{return c.Raw()}","internal borrowed view exposed",true},
  {"copy-returns-view","return append(dst[:0],v...)","return v","spread append",true},
  {"copy-no-nil-guard"," if v==nil{return nil}\n","", "copy source shape",true},
  {"copy-wrong-destination-start","return append(dst[:0],v...)","return append(dst[:1],v...)","destination must be dst[:0]",true},
  {"copy-retains-alias","return append(dst[:0],v...)","shadow:=v;_=shadow;return append(dst[:0],v...)","copy source shape",true},
  {"consumer-mutation","out:=make([]byte,len(value))","value[0]=99;out:=make([]byte,len(value))","mutates non-independent output",false},
  {"consumer-alias","out:=make([]byte,len(value))","shadow:=value;_=shadow;out:=make([]byte,len(value))","output not independent make",false},
  {"consumer-unknown-call","out:=make([]byte,len(value))","_=otherEncode(value);out:=make([]byte,len(value))","unknown external or dynamic call",false},
  {"consumer-global","out:=make([]byte,len(value))","global=value;out:=make([]byte,len(value))","parameter/global rebind",false},
  {"consumer-returns-view-conversion","return string(out)","_=out;return string(value)","non-length callable",false},
  {"retained-view",line,"v:=c.Key();println(encode(v),encode(c.KeyCopy(nil)))","not consumed immediately",false},
  {"nonnull-copy-destination",line,"println(encode(c.Key()),encode(c.KeyCopy([]byte{})))","copy destination not exact",false},
  {"shadowed-nil",line,"nil:=[]byte{};println(encode(c.Key()),encode(c.KeyCopy(nil)))","copy destination not exact",false},
  {"wrong-consumer",line,"println(otherEncode(c.Key()),encode(c.KeyCopy(nil)))","different actual checked readonly local consumer",false},
  {"saved-method",line,"m:=c.Key;println(encode(m()),encode(c.KeyCopy(nil)))","method value or indirect",false},
  {"direct-internal-view",line,"println(encode(c.(*owner.CursorState).Raw()),encode(c.KeyCopy(nil)))","internal borrowed view exposed",false},
  {"async-borrowed-consumer",line,"go encode(c.Key());println(encode(c.KeyCopy(nil)))","asynchronous borrowed/copy consumer",false},
 }{t.Run(tc.name,func(t *testing.T){
  library,src:=lib,main
  if tc.library{
   if strings.Count(library,tc.old)!=1{t.Fatal("different source control anchor")}
   library=strings.Replace(library,tc.old,tc.new,1)
  }else{
   if strings.Count(src,tc.old)!=1{t.Fatal("different source control anchor")}
   src=strings.Replace(src,tc.old,tc.new,1)
  }
  check(t,library,src,tc.want)
 })}
}
