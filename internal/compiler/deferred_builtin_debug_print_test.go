package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestDeferredBuiltinDebugPrintPhases(t *testing.T) {
	const consumedOnly = `package main
func observe(n int) int { return n + 1 }
func main() {
	n := 4
	defer println(observe(n), n)
	defer println(42, true, 1.5, "hello", ((chan int)(nil)), []int(nil), (map[string]int)(nil), (func())(nil), byte(255))
	defer print("before: ")
	n = 9
	print(n, "direct")
}
`
	const realChannel = `package main
func realChannel() {
	ch := make(chan int, 1)
	ch <- 1
}
`
	const detached = `package main
func differentChannel() {
	var ch chan int
	_ = ch
}
`
	fs := token.NewFileSet()
	files := make([]*ast.File, 0, 3)
	for _, src := range []struct{ name, text string }{
		{"main.go", consumedOnly}, {"ordinary.go", realChannel}, {"detached.go", detached},
	} {
		f, err := parser.ParseFile(fs, src.name, src.text, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/deferred-builtin-debug-print"
	pkg, err := (&types.Config{}).Check(path, fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: files}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	e := Emitter{c: c, p: p}
	if syntax, other := e.boundedChannelDiscovery(files[0]); !syntax || other {
		t.Fatal("the exact pure nil argument must not select channel execution")
	}
	for _, f := range files[1:] {
		if syntax, other := e.boundedChannelDiscovery(f); !syntax || !other {
			t.Fatal("a real channel type or operation did not retain existing discovery")
		}
	}
	main := files[0].Decls[1].(*ast.FuncDecl)
	stmt := main.Body.List
	c.collectStaticDeferOrder()
	if !e.planStaticDefers(main, pkg.Scope().Lookup("main").Type().(*types.Signature)) {
		t.Fatal("direct defers did not enter the existing LIFO frame")
	}
	code := e.emitStaticDefer(stmt[1].(*ast.DeferStmt))
	register := strings.Index(code, "_g_defers.push(move ||")
	observe := strings.Index(code, "::g_observe(")
	write := strings.Index(code, "std::io::stderr().lock()")
	if register < 0 || observe < 0 || observe >= register || strings.Count(code, "::g_observe(") != 1 || write <= register ||
		!strings.Contains(code[:register], "let _g_print_1 = g_n;") {
		t.Fatalf("operands must be captured before registering a deferred write: %s", code)
	}
	mixed := e.emitStaticDefer(stmt[2].(*ast.DeferStmt))
	plain := e.emitStaticDefer(stmt[3].(*ast.DeferStmt))
	if !strings.Contains(mixed, rustByteLiteral("[0/0]0x0")) || strings.Count(mixed, rustByteLiteral("0x0")) != 3 ||
		!strings.Contains(mixed, "append_go_shortest_f64") || !strings.Contains(mixed, "write_all(b\"\\n\")") ||
		strings.Contains(plain, "write_all(b\"\\n\")") {
		t.Fatalf("wrong nil, newline, or binary64 formatting phases: %s / %s", mixed, plain)
	}
	direct := e.builtinDebugPrint(stmt[5].(*ast.ExprStmt).X.(*ast.CallExpr), false)
	if strings.Contains(direct, "_g_defers") || strings.Contains(direct, "write_all(b\"\\n\")") ||
		!strings.Contains(direct, "std::io::stderr().lock()") {
		t.Fatalf("direct print must remain immediate: %s", direct)
	}
}
