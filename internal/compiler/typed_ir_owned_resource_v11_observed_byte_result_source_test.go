package compiler

import(
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedV11ObservedByteResultSource(t *testing.T){
 const source=`package main
type owner struct{b []byte}
func(o *owner) Read()([]byte,error){return o.b,nil}
func observe(src []byte)string{
 dst:=make([]byte,len(src))
 for i,v:=range src{dst[i]=v}
 return string(dst)
}
func run()bool{
 o:=&owner{b:[]byte{1}}
 v,err:=o.Read()
 if err!=nil{return false}
 println(observe(v),v!=nil)
 _,other:=o.Read()
 return other==nil
}
func main(){_=run()}
`
 cases:=[]struct{name,old,new,want string}{
  {"exact-observer","","",""},
  {"capacity","println(observe(v),v!=nil)","println(observe(v),v!=nil,cap(v))","unknown or indirect byte observer"},
  {"alias","println(observe(v),v!=nil)","alias:=v;println(observe(alias),v!=nil)","alias, capacity"},
  {"mutation","println(observe(v),v!=nil)","v[0]=2;println(observe(v),v!=nil)","alias, capacity"},
  {"pointer","println(observe(v),v!=nil)","println(&v,observe(v),v!=nil)","alias, capacity"},
  {"method-value","_,other:=o.Read()","f:=o.Read;_,other:=f()","indirect, deferred"},
  {"consumer-mutation","for i,v:=range src{dst[i]=v}","for i,v:=range src{src[i]=v;dst[i]=v}","mutates non-independent output"},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  root:=t.TempDir()
  if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.invalid/observedbytes\n\ngo 1.26\n"),0600);e!=nil{t.Fatal(e)}
  body:=source
  if tc.old!=""{if strings.Count(body,tc.old)!=1{t.Fatal("fixture anchor")};body=strings.Replace(body,tc.old,tc.new,1)}
  if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(body),0600);e!=nil{t.Fatal(e)}
  p,e:=loadTypedIR(root,".","omit");if e!=nil{t.Fatal(e)}
  pkg:=p.Compiler.pkgs["example.invalid/observedbytes"]
  if pkg==nil||pkg.Type==nil{t.Fatal("actual checked fixture")}
  owner:=pkg.Type.Scope().Lookup("owner").Type().(*types.Named)
  read:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,"Read").Obj().(*types.Func)
  consumer:=pkg.Type.Scope().Lookup("observe").(*types.Func)
  run:=pkg.Type.Scope().Lookup("run").(*types.Func)
  _,_,decl,e:=typedIROwnedLifecycleSource(p,run);if e!=nil{t.Fatal(e)}
  actual,e:=typedIROwnedObservedByteResultSource(p,read,consumer,[]*ast.FuncDecl{decl})
  if tc.want!=""{if e==nil||!strings.Contains(e.Error(),tc.want){t.Fatalf("expected actual source refusal %q, got %v",tc.want,e)};return}
  if e!=nil||actual==nil||len(actual.Calls)!=2||actual.Calls[0].Discard||len(actual.Calls[0].Uses)!=2||!actual.Calls[1].Discard||len(actual.Calls[1].Uses)!=0{t.Fatalf("actual observer calls: %#v %v",actual,e)}
 })}
}
