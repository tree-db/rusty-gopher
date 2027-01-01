package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

// These are source-only compiler tests. The valid Go program is checked
// but never run. Both unsupported bodies deliberately exercise existing
// generic source refusals, not a new concurrent runtime.
func diagnosticCheckedCommand(t *testing.T,source string)*IRProgram{
	t.Helper()
	root:=t.TempDir()
	fs:=token.NewFileSet()
	// Match the production parser source receipt, including original comments.
 file,err:=parser.ParseFile(fs,filepath.Join(root,"program.go"),source,parser.ParseComments|parser.SkipObjectResolution)
	if err!=nil{t.Fatal(err)}
	info:=&types.Info{
		Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
		Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
		Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{},
	}
	sizes:=types.SizesFor("gc","amd64")
	conf:=types.Config{GoVersion:"go1.26",Sizes:sizes}
	pkg,err:=conf.Check("arbitrary/diagnostics",fs,[]*ast.File{file},info)
	if err!=nil{t.Fatal(err)}
	q:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:root},
		Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
	c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkg.Path():q}}
	p,err:=newTypedIRProgram(c,map[*ast.File][]byte{file:[]byte(source)})
	if err!=nil{t.Fatal(err)}
	p.GoSizes=sizes
	p.StockPaths=map[string]bool{}
	return p
}

const diagnosticBodyFixture = `package main
func discard(v int) {}
func first(v int) int { go println(v); return v }
func second(v int) int { go println(); return v+1 }
func nested(v int) int {
	f := func() int { go println(); return v }
	return f()
}
func plain(v int) int { return v+2 }
func caller(v int) int { return first(v)+second(v)+plain(v) }
func dormant(v int) int { return v-1 }
func main(){ println(caller(2),nested(4)) }
`

func diagnosticOrigin(t *testing.T,p *IRProgram,name string)*types.Func{
	t.Helper()
	fn,_:=p.SourcePackage(1).Type.Scope().Lookup(name).(*types.Func)
	if fn==nil{t.Fatalf("missing actual checked original %s",name)}
	return fn
}

func TestTypedIRIndependentBodyDiagnosticsDoNotReuseFailedIR(t *testing.T){
	p:=diagnosticCheckedCommand(t,diagnosticBodyFixture)
	first:=diagnosticOrigin(t,p,"first")
	second:=diagnosticOrigin(t,p,"second")
	nested:=diagnosticOrigin(t,p,"nested")
	plain:=diagnosticOrigin(t,p,"plain")
	caller:=diagnosticOrigin(t,p,"caller")
	dormant:=diagnosticOrigin(t,p,"dormant")
	// The unchanged default path still rejects the actual whole graph
	// at its first unsupported body.
	normal,err:=typedIRNewBodyDiagnosticScratch(p,nil)
	if err!=nil{t.Fatal(err)}
	failedProgram:=normal.p
	err=lowerTypedIRInstances(normal.p,normal.b)
	if failure,ok:=err.(irLowerFailure);!ok||failure.reason!="go invocation requires a direct checked generated function"{
		t.Fatalf("default source lowering did not stop at its first actual typed failure: %v",err)
	}
	// Even from this partially lowered ordinary program, never copy a
	// failed graph or shell into another diagnostic transaction.
	for _,row:=range []struct{origin *types.Func;reason,source string;nested bool}{
		{first,"go invocation requires a direct checked generated function","go println(v)",false},
		{second,"go invocation requires a direct checked generated function","go println()",false},
		{nested,"go invocation requires a direct checked generated function","go println()",true},
	}{
		scratch,err:=typedIRNewBodyDiagnosticScratch(failedProgram,nil)
		if err!=nil{t.Fatal(err)}
		got,err:=scratch.probe(row.origin)
		if err!=nil{t.Fatal(err)}
		failure,ok:=got.failure.(irLowerFailure)
		if got.stage!="lower"||!ok||failure.reason!=row.reason||got.span.File==0||
			int(got.span.File)>=len(p.Files)||got.span.Start<0||got.span.End<got.span.Start||got.span.End>len(p.Files[got.span.File].Source)||
			string(p.Files[got.span.File].Source[got.span.Start:got.span.End])!=row.source||
			got.frameSpan.File!=got.span.File||got.frameSpan.Start>got.span.Start||
			got.frameSpan.End<got.span.End{
			t.Fatalf("missing independent actual source failure: %+v",got)
		}
		if row.nested&&!strings.HasPrefix(string(p.Files[got.frameSpan.File].Source[got.frameSpan.Start:got.frameSpan.End]),"func()"){
			t.Fatal("nested failure lost its actual lexical frame")
		}
		if got.function!=nil||len(got.frames)!=0||got.bindings!=nil||scratch.p!=nil||scratch.b!=nil||!scratch.used{
			t.Fatal("failed body exposed or retained its partial IR")
		}
		if _,err=scratch.probe(plain);err==nil{t.Fatal("failed scratch was reusable")}
	}
	// Local body checking can legitimately succeed for a caller whose
	// callee later fails. Its actual physical IR dependency remains an
	// input for the diagnostic report, never a whole-program pass.
	for _,origin:=range []*types.Func{plain,caller}{
		scratch,err:=typedIRNewBodyDiagnosticScratch(failedProgram,nil)
		if err!=nil{t.Fatal(err)}
		got,err:=scratch.probe(origin)
		if err!=nil||got.stage!="local_ir_checked"||got.failure!=nil||got.function==nil||
			len(got.frames)!=1||got.frames[0]!=got.function||got.bindings==nil||
			got.bindings.Program==failedProgram||got.bindings.Program==p||
			got.bindings.Program.Function(got.function.Symbol)!=got.function{
			t.Fatalf("lost independent locally verified source body: %v %+v",err,got)
		}
		if scratch.p!=nil||scratch.b!=nil{t.Fatal("used scratch kept a second mutable graph reference")}
		checkOrdinaryIRGraph(t,got.function)
		if origin==caller{
			found:=map[*types.Func]bool{}
			for _,block:=range got.function.Blocks[1:]{for _,ins:=range block.Instrs{
				if ins.Op!=IRCall||ins.Symbol==0{continue}
				obj,_:=got.bindings.Program.Symbols[ins.Symbol].Object.(*types.Func)
				if obj!=nil{found[obj]=true}
			}}
			if !found[first]||!found[second]||!found[plain]{t.Fatal("caller lost real checked direct dependencies")}
		}
	}
	// A checked but normally unreached declaration is not silently
	// called reachable. It is probeable only as an explicit extra root.
	scratch,err:=typedIRNewBodyDiagnosticScratch(p,nil)
	if err!=nil{t.Fatal(err)}
	if _,err=scratch.probe(dormant);err==nil{t.Fatal("normally unreached declaration was silently probed")}
	scratch,err=typedIRNewBodyDiagnosticScratch(p,[]typedIRRoot{{Func:dormant}})
	if err!=nil{t.Fatal(err)}
	got,err:=scratch.probe(dormant)
	if err!=nil||got.stage!="local_ir_checked"{t.Fatalf("explicit independent checked root not probed: %v %+v",err,got)}
	for _,f:=range p.Functions{if !typedIRDiagnosticPristine(f){t.Fatal("original checked declaration was mutated by a scratch")}}
}

func TestTypedIRDefaultBodyLoweringStillVerifies(t *testing.T){
	p:=diagnosticCheckedCommand(t,`package main
func plain(v int) int { return v+2 }
func main(){ println(plain(3)) }
`)
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	for _,f:=range p.Functions{checkOrdinaryIRGraph(t,f)}
	// Existing dynamic graph growth pass revisits already-completed
	// shells without lowering them twice.
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
}
