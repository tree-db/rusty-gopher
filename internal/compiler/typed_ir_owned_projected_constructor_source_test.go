package compiler

import (
 "encoding/json"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Unrelated checked source record with both a real raw string and an
// unsupported zero-only slice element including stock interface types.
// No original/native program run, no Rust carrier or provider admission.
func TestTypedIROwnedConstructorProjectionSource(t *testing.T){
 module:="module example.com/projectedconstructor\n\ngo 1.26\n"
 library:=`package owner
import "io"
type Remote struct { Reader io.ReaderAt; Closer io.Closer }
type Options struct { Dir string; Remote []Remote; Verify bool; Latest bool }
type Owner struct { dir string }
func Open(o Options) (*Owner,error) { return &Owner{dir:o.Dir},nil }
`
 main:=`package main
import "example.com/projectedconstructor/owner"
func main(){
 dir:=string([]byte{0xff,'x'})
 flag:=true
 a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir})
 b,f:=owner.Open(owner.Options{Dir:"\xffx",Remote:nil,Verify:false,Latest:false})
 println(a!=nil,e==nil,b!=nil,f==nil)
}
`
 specs:=[]typedIROwnedProjectionFieldSpec{{"Dir","raw_string_bytes"},{"Remote","zero_nil_slice"},{"Verify","value_scalar"},{"Latest","zero_false"}}
 check:=func(t *testing.T,lib,src string,fields []typedIROwnedProjectionFieldSpec,want string){
  t.Helper();root:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":module,"owner/owner.go":lib,"cmd/probe/main.go":src}{
   path:=filepath.Join(root,filepath.FromSlash(name))
   if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual source control typecheck failed: %v",err)}
  pkg:=p.Compiler.pkgs["example.com/projectedconstructor/owner"]
  if pkg==nil||pkg.Type==nil{t.Fatal("actual source owner missing")}
  scope:=pkg.Type.Scope()
  owner:=scope.Lookup("Owner").Type().(*types.Named)
  fn:=scope.Lookup("Open").(*types.Func)
  result,err:=typedIROwnedProjectionSourceFence(p,owner,fn,fields)
  if want!=""{
   if err==nil||result!=nil||!strings.Contains(err.Error(),want){t.Fatalf("different actual source refusal: %v",err)}
   return
  }
  if err!=nil{t.Fatal(err)}
  if result==nil||!typedIRManualCanonicalDigest(result.ABISHA256)||len(result.Fields)!=4||len(result.Calls)!=2||
   result.Record.ID!="example.com/projectedconstructor/owner#Options"||!typedIRManualCanonicalDigest(result.Record.TypeSHA256){
   t.Fatalf("different actual source projection receipt: %+v",result)
  }
  a,b:=result.Calls[0],result.Calls[1]
  if len(a.EvalOrder)!=2||a.EvalOrder[0]!=2||a.EvalOrder[1]!=0||a.Fields[0].Kind!="sample_checked"||
   a.Fields[1].Kind!="omitted_nil"||a.Fields[2].Kind!="sample_checked"||a.Fields[3].Kind!="omitted_false"||
   len(b.EvalOrder)!=4||b.Fields[0].Kind!="sample_checked"||b.Fields[1].Kind!="explicit_nil"||b.Fields[2].Kind!="sample_checked"||b.Fields[3].Kind!="explicit_false"{
   t.Fatalf("different actual keyed evaluation order or exact zero field evidence: %+v %+v",a,b)
  }
  if b.Fields[0].expression==nil||p.SpanNode(b.Fields[0].expression)!=*b.Fields[0].Span{t.Fatal("missing actual raw-string source expression")}
  // Same path string is not the actual stock checker package object.
  fake:=types.NewPackage("io","io");obj:=types.NewTypeName(token.NoPos,fake,"ReaderAt",nil)
  n:=types.NewNamed(obj,types.NewInterfaceType(nil,nil).Complete(),nil);fake.Scope().Insert(obj)
  if _,err:=typedIROwnedProjectionTypeShape(p,n);err==nil{t.Fatal("accepted a same-path impostor stock export nominal")}
 }
 t.Run("ordered-keyed-and-exact-zeros",func(t *testing.T){check(t,library,main,specs,"")})
 ctor:="func Open(o Options) (*Owner,error) { return &Owner{dir:o.Dir},nil }"
 if strings.Count(library,ctor)!=1{t.Fatal("different exact constructor fixture")}
 for _,tc:=range []struct{name,body,want string}{
  {"constructor-self-call","func Open(o Options) (*Owner,error) { return Open(o) }","constructor self-reference"},
  {"constructor-self-value","func Open(o Options) (*Owner,error) { f:=Open; return f(o) }","constructor self-reference"},
  {"constructor-same-spelling-local","func Open(o Options) (*Owner,error) { Open:=o.Dir; return &Owner{dir:Open},nil }",""},
 }{t.Run(tc.name,func(t *testing.T){check(t,strings.Replace(library,ctor,tc.body,1),main,specs,tc.want)})}
 first:="a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir})"
 second:="b,f:=owner.Open(owner.Options{Dir:\"\\xffx\",Remote:nil,Verify:false,Latest:false})"
 printLine:="println(a!=nil,e==nil,b!=nil,f==nil)"
 for _,tc:=range []struct{name,old,new,want string}{
  {"nonempty-remote",first,"a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir,Remote:[]owner.Remote{{}}})","zero-only slice field"},
  {"nonnil-empty-remote",first,"a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir,Remote:[]owner.Remote{}})","zero-only slice field"},
  {"typed-nil-conversion",first,"a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir,Remote:[]owner.Remote(nil)})","zero-only slice field"},
  {"nonzero-latest",first,"a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir,Latest:true})","zero-only bool field"},
  {"runtime-false",first,"latest:=false\n a,e:=owner.Open(owner.Options{Verify:flag,Dir:dir,Latest:latest})","zero-only bool field"},
  {"active-effect",first,"a,e:=owner.Open(owner.Options{Verify:flag,Dir:string([]byte{0xff,'x'})})\n _=dir","active field"},
  {"record-variable",first,"opts:=owner.Options{Verify:flag,Dir:dir}\n a,e:=owner.Open(opts)","fresh direct record literal"},
  {"record-positional",first,"a,e:=owner.Open(owner.Options{dir,nil,flag,false})","keyed fields"},
  {"record-alias",first,"type alias=owner.Options\n a,e:=owner.Open(alias{Verify:flag,Dir:dir})","literal must name exact original record package"},
  {"unrelated-record",first,"var another owner.Options\n _=another\n "+first,"projected record"},
  {"constructor-value",first,"fn:=owner.Open\n a,e:=fn(owner.Options{Verify:flag,Dir:dir})","constructor value"},
  {"second-site-unsupported",second,"b,f:=owner.Open(owner.Options{Dir:\"\\xffx\",Remote:nil,Verify:false,Latest:true})","zero-only bool field"},
  {"shadowed-nil",printLine,printLine+"\n { nil:=[]owner.Remote{}; _,_=owner.Open(owner.Options{Dir:dir,Verify:flag,Remote:nil}) }","zero-only slice field"},
  {"shadowed-false",printLine,printLine+"\n { false:=true; _,_=owner.Open(owner.Options{Dir:dir,Verify:flag,Latest:false}) }","zero-only bool field"},
 }{t.Run(tc.name,func(t *testing.T){
  if strings.Count(main,tc.old)!=1{t.Fatal("different exact source control anchor")}
  check(t,library,strings.Replace(main,tc.old,tc.new,1),specs,tc.want)
 })}
 t.Run("wrong-ordered-spec",func(t *testing.T){
  bad:=append([]typedIROwnedProjectionFieldSpec(nil),specs...);bad[0],bad[1]=bad[1],bad[0]
  check(t,library,main,bad,"ordered original record field")
 })
 t.Run("omitted-active-spec",func(t *testing.T){
  check(t,library,strings.Replace(main,first,"a,e:=owner.Open(owner.Options{Dir:dir})\n _=flag",1),specs,"active field must be explicitly supplied")
 })
}

func TestTypedIROwnedProjectionRawStructTagShape(t *testing.T){
 // Go struct tags are byte strings, not valid UTF-8 by definition.
 // Distinct invalid tag bytes must not normalize to one ABI shape.
 field:=types.NewVar(token.NoPos,nil,"Value",types.Typ[types.Int])
 p:=&IRProgram{}
 a,err:=typedIROwnedProjectionTypeShape(p,types.NewStruct([]*types.Var{field},[]string{string([]byte{0xff})}));if err!=nil{t.Fatal(err)}
 b,err:=typedIROwnedProjectionTypeShape(p,types.NewStruct([]*types.Var{field},[]string{string([]byte{0xfe})}));if err!=nil{t.Fatal(err)}
 x,e:=json.Marshal(a);y,f:=json.Marshal(b);if e!=nil||f!=nil||string(x)==string(y){t.Fatal("distinct raw struct tags collapsed")}
}
