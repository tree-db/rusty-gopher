package compiler
import(
 "go/ast"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "testing"
)
func TestTypedIROwnedArchivedDeferredClosureFactorySource(t *testing.T){
 raw:=[]byte(`package p
 import "runtime"
 type Option func() int
 func bySize(n int) Option { return func()int{return n} }
 func concurrent(n int) Option {if n<=0 {n=runtime.GOMAXPROCS(0)};return func()int{return n} }
 func fallback(n int){}
 func callback(fn func(int)) Option {if fn==nil{fn=fallback};return func()int{fn(1);return 0}}
 func extra(n int) Option {println(n);return func()int{return n}}
 var a=bySize(3)
 var b=concurrent(1)
 var c=callback(nil)
 var bad=concurrent(0)
 var bad2=extra(1)
 `)
 fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,"p.go",raw,0);if err!=nil{t.Fatal(err)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
 conf:=types.Config{Importer:importer.Default()};ty,err:=conf.Check("example.test/p",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
 pkg:=&Package{Type:ty,Info:info};p:=&IRProgram{Compiler:&Compiler{fs:fs},StockPaths:map[string]bool{"runtime":true},Files:[]IRFile{{},{ID:1,Path:"p.go",AST:file,Source:raw}}}
 if len(info.InitOrder)!=5{t.Fatalf("actual root census %d",len(info.InitOrder))}
 for j,row:=range info.InitOrder{
  sp:=p.SpanNode(row.Rhs)
  root:=typedIROwnedArchivedRetainedRoot{pkg:pkg,initializer:row,Request:typedIROwnedArchivedRetainedRootRequest{Package:ty.Path(),Kind:"variable_initializer",Ordinal:j,GoFile:"p.go",GoSHA256:typedIRManualDigest(raw),RootSHA256:typedIRManualDigest(raw[sp.Start:sp.End])}}
  fact,err:=typedIROwnedArchivedDeferredClosureFactorySourceFor(p,root)
  if j<3{
   guards:=[]string{"","checked_false_dormant_runtime_cpu_count_branch_no_invocation","checked_true_exact_callable_value_substitution_no_invocation"}
   if err!=nil||fact==nil||!fact.DeferredBodyInvocationUnresolved||fact.GuardKind!=guards[j]||fact.CaptureReferences==0{t.Fatalf("actual deferred factory source %d: %+v %v",j,fact,err)}
  }else if err==nil||fact!=nil{t.Fatalf("active host call or arbitrary eager effect accepted %d",j)}
 }
}
