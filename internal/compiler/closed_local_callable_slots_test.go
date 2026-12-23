package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedClosedCallableSlots(t *testing.T, source string) (Emitter, *ast.FuncDecl) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Scopes: map[ast.Node]*types.Scope{},
	}
	const path = "example.invalid/closed-local-callable"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: "main", ImportPath: path}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	e := Emitter{c: c, p: p}
	fn := f.Decls[0].(*ast.FuncDecl)
	e.closedLocalCallableSlots = e.planClosedLocalCallableSlots(fn)
	return e, fn
}

func TestClosedCallableSlotsLiveRangesAndParallelCommit(t *testing.T) {
	e, f := typedClosedCallableSlots(t, `package main
func main() {
	var g func() int
	var i int
	for i = range [2]int{} {
		if i == 0 { g = func() int { return i } }
	}
	if g() != 1 {}
	var h func() int
	q := 0
	q, h = 5, func() int { return q }
	if q < 0 { h = func() int { return 7 } }
	if h() != 5 {}
}
`)
	p := e.closedLocalCallableSlots
	if p == nil || len(p.decls) != 2 || len(p.stores) != 3 || len(p.calls) != 2 {
		t.Fatal("exact bound local slots or direct invocations not found")
	}
	code := e.seq(f.Body.List, nil)
	for _, x := range []string{
		"let mut g_g = 255u8;", "match g_g { 0u8 => g_i,",
		"let mut g_h = 255u8;", "match g_h { 0u8 => g_q,",
		"let _rg_callable_rhs = ", "g_q = _rg_callable_rhs;\ng_h = 0u8;",
	} {
		if !strings.Contains(code, x) {
			t.Fatalf("missing call-time/ordering witness %q in:\n%s", x, code)
		}
	}
	if strings.Contains(code, "move ||") {
		t.Fatalf("a selected callable must not retain a Rust borrow across input writes:\n%s", code)
	}
}

func TestClosedCallableSlotKeepsRangeDefineCellsOut(t *testing.T) {
	// The slot is already initialized when it enters this loop and the
	// resulting Go program is benign. An assignment in one iteration
	// would retain that iteration's i, not the current one at invocation.
	e, _ := typedClosedCallableSlots(t, `package main
func main() {
	var g func() int
	q := 0
	g = func() int { return q }
	for i := range [2]int{} {
		if i == 0 { g = func() int { return i } }
		if g() != 0 {}
	}
}
`)
	if e.closedLocalCallableSlots != nil {
		t.Fatal("a range-define variable describes distinct iteration cells, not a stable capture")
	}
}

func TestClosedCallableSlotsKeepUnsupportedTypedCasesUnplanned(t *testing.T) {
	const start = "package main\nfunc main(){ var g func() int; q:=1; "
	for _, body := range []string{
		"g=func() int{return q}; {q:=2; _=q; if g()!=1 {} } }",
		"for range [0]int{} {g=func() int{return q}}; if false {if g()!=1 {}} }",
		"g=func() int{return q}; h:=g; if h()!=1 {} }",
	} {
		e, _ := typedClosedCallableSlots(t, start+body)
		if e.closedLocalCallableSlots != nil {
			t.Fatal("a shadow, no-first-iteration or first-class use must not enter this exact nullable-slot subset")
		}
	}
}
