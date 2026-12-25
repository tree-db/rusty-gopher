package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)
func TestTypedIROwnedArchivedBlankInterfaceAssertionSource(t *testing.T){
 raw:=[]byte(`package p
 type API interface{ Read() }
 type Node struct{x int}
 func (*Node) Read(){}
 func effect() *Node { return &Node{} }
 var _ API = (*Node)(nil)
 var _ API = API(&Node{})
 var _ API = &Node{}
 var _ API = effect()
 var _ API = &Node{x:1}
 var actual API = (*Node)(nil)
 `)
 fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,"p.go",raw,0);if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
 sizes:=types.SizesFor("gc","amd64");conf:=types.Config{Sizes:sizes}
 ty,err:=conf.Check("example.test/p",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 pkg:=&Package{Type:ty,Info:info}
 p:=&IRProgram{Compiler:&Compiler{fs:fs},GoSizes:sizes,Files:[]IRFile{{},{ID:1,Path:"p.go",Source:raw,AST:file}}}
 if len(info.InitOrder)!=6{t.Fatalf("actual checked original root census %d",len(info.InitOrder))}
 for j,row:=range info.InitOrder{
  span:=p.SpanNode(row.Rhs)
  root:=typedIROwnedArchivedRetainedRoot{pkg:pkg,initializer:row,Request:typedIROwnedArchivedRetainedRootRequest{Package:ty.Path(),Kind:"variable_initializer",Ordinal:j,GoFile:"p.go",GoSHA256:typedIRManualDigest(raw),RootSHA256:typedIRManualDigest(raw[span.Start:span.End])}}
  fact,err:=typedIROwnedArchivedBlankInterfaceAssertionSourceFor(p,root)
  switch j{
  case 0:
   if err!=nil||fact==nil||fact.Kind!="typed_nil_pointer"||fact.BoundedValueBytes!=0{t.Fatalf("actual typed nil pointer assertion: %+v %v",fact,err)}
  case 1,2:
   if err!=nil||fact==nil||fact.Kind!="fresh_zero_record_pointer"||fact.BoundedValueBytes!=8{t.Fatalf("actual fresh zero record assertion: %+v %v",fact,err)}
  default:
   if err==nil||fact!=nil{t.Fatalf("arbitrary call/nonzero field/nonblank destination accepted at %d",j)}
  }
  changed:=root;changed.Request.RootSHA256=typedIRManualDigest([]byte("different original RHS"))
  if _,e:=typedIROwnedArchivedBlankInterfaceAssertionSourceFor(p,changed);e==nil{t.Fatal("different exact original RHS accepted")}
 }
}
