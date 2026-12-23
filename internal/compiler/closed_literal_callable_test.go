package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedLiteralCallable(t *testing.T, input string) Emitter {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", input, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}}
	path := "example.invalid/closed-literal-callable"
	pkg, err := (&types.Config{}).Check(path, fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fset, pkgs: map[string]*Package{path: p}}
	c.collectClosedLiteralCallables()
	return Emitter{c: c, p: p}
}

func TestClosedLiteralCallableDirectTypedUse(t *testing.T) {
	e := typedLiteralCallable(t, `package main
var f = func() int {
	type Lexical int
	return 42
}
var g = func() bool { return true }
func main() {
	_ = f()
	_ = f()
	_ = g()
}
`)
	plan := e.c.closedLiteralCallables
	if plan == nil || len(plan.decls) != 2 || len(plan.calls) != 3 {
		t.Fatal("expected two closed literal providers with three exact direct call sites")
	}
	for _, q := range plan.decls {
		code, symbol := e.closedLiteralCallableDecl(q)
		if symbol != name(q.binding.Name()) || !strings.HasPrefix(code, "pub(crate) fn "+symbol+"() -> ") ||
			strings.Contains(code, "Lexical") || strings.Contains(code, "static") {
			t.Fatalf("expected one ordinary materialized Rust leaf: %s", code)
		}
	}
	for call, q := range plan.calls {
		rust := e.eval(call, q.result)
		if want := "crate::" + packageName(e.p.ImportPath) + "::" + name(q.binding.Name()) + "()"; rust != want {
			t.Fatalf("call did not dispatch to the exact same physical symbol: %s (want %s)", rust, want)
		}
	}
}

func TestClosedLiteralCallableKeepsOtherRoutesUnregistered(t *testing.T) {
	const head = "package main\nvar f = func() int { return 1 }\n"
	cases := map[string]string{
		"rebind": "func main(){ _=f(); f=func() int {return 2} }",
		"value": "func main(){ _=f(); _=f }",
		"defer": "func main(){ _=f(); defer f() }",
		"initializer": "var observed=f(); func main(){ _=f(); _=observed }",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			e := typedLiteralCallable(t, head+body)
			if e.c.closedLiteralCallables != nil {
				t.Fatal("non-direct, mutable or initialization routes must stay unregistered")
			}
		})
	}
}
