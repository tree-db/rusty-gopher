package compiler
import(
 "go/ast"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)
func TestTypedIROwnedArchivedLocalEndianProbeSource(t *testing.T){
 raw:=[]byte(`package p
 import "unsafe"
 var good=func()bool{var x uint16=1;return *(*byte)(unsafe.Pointer(&x))==1}()
 var wrong=func()bool{var x uint16=2;return *(*byte)(unsafe.Pointer(&x))==1}()
 var offset=func()bool{var x uint16=1;return *(*byte)(unsafe.Add(unsafe.Pointer(&x),1))==1}()
 `)
 fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,"p.go",raw,0);if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
 sizes:=types.SizesFor("gc","amd64");conf:=types.Config{Importer:importer.Default(),Sizes:sizes}
 ty,err:=conf.Check("example.test/p",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 pkg:=&Package{Type:ty,Info:info}
 p:=&IRProgram{Compiler:&Compiler{fs:fs},GoSizes:sizes,StockProfile:&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"},
 Files:[]IRFile{{},{ID:1,Path:"p.go",AST:file,Source:raw}}}
 if len(info.InitOrder)!=3{t.Fatalf("actual source root census %d",len(info.InitOrder))}
 for j,row:=range info.InitOrder{
  sp:=p.SpanNode(row.Rhs)
  root:=typedIROwnedArchivedRetainedRoot{pkg:pkg,initializer:row,Request:typedIROwnedArchivedRetainedRootRequest{Package:ty.Path(),Kind:"variable_initializer",Ordinal:j,GoFile:"p.go",GoSHA256:typedIRManualDigest(raw),RootSHA256:typedIRManualDigest(raw[sp.Start:sp.End])}}
  fact,err:=typedIROwnedArchivedLocalEndianProbeSourceFor(p,root)
  if j==0{if err!=nil||fact==nil||!fact.ExpectedLittleEndian{t.Fatalf("actual fixed local byte probe rejected: %+v %v",fact,err)}
   p.StockProfile.GoArch="s390x";if _,e:=typedIROwnedArchivedLocalEndianProbeSourceFor(p,root);e==nil{t.Fatal("different target accepted")};p.StockProfile.GoArch="amd64"
  }else if err==nil||fact!=nil{t.Fatalf("arbitrary value or pointer offset accepted %d",j)}
 }
}
