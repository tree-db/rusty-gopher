package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const exampleOnceScopeControl = `package once_example_test

import (
	printing "fmt"
	oncepkg "sync"
)

func Example_onceScopes() {
	var left oncepkg.Once
	var right oncepkg.Once
	first := func() { printing.Println("first", "é") }
	skip := func() { printing.Println("this callback is not selected") }
	second := func() {
		printing.Println("second")
		printing.Println("終")
	}

	done := make(chan bool)
	for i := 0; i < 3; i++ {
		go func() {
			left.Do(first)
			done <- true
		}()
	}
	for i := 0; i < 3; i++ {
		<-done
	}

	next := make(chan bool)
	for range 2 {
		go func() {
			left.Do(skip)
			next <- true
		}()
	}
	for range 2 {
		<-next
	}

	other := make(chan bool)
	for j := 0; j < 2; j++ {
		go func() {
			right.Do(second)
			other <- true
		}()
	}
	for range 2 {
		<-other
	}

	// Output:
	// first é
	// second
	// 終
}
`

func TestExampleOnceScopeControlPlan(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "example_test.go", exampleOnceScopeControl, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default(), GoVersion: "go1.26"}
	pkg, err := cfg.Check("example.invalid/once-control_test", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{
		GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name(), ForTest: "example.invalid/once-control"},
		Files:     []*ast.File{f},
		Type:      pkg,
		Info:      info,
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stdoutExampleSelection: true,
		stockSync: true, standardFmtErrors: true}
	c.collectTestExamples()
	obj, _ := pkg.Scope().Lookup("Example_onceScopes").(*types.Func)
	q := c.exampleOncePlans[obj]
	if q == nil || q.cells != 2 || len(q.groups) != 3 {
		t.Fatalf("expected three matched finite groups over two distinct cells: %#v", q)
	}

	wantCell := []int{0, 0, 1}
	wantCount := []int{3, 2, 2}
	wantPrint := []string{"first é\n", "this callback is not selected\n", "second\n終\n"}
	for i, group := range q.groups {
		if group.cell != wantCell[i] || group.count != wantCount[i] ||
			group.print != wantPrint[i] || group.launch == nil || !q.containsLaunch(group.launch) {
			t.Fatalf("group %d lost cell, completion count, typed launch, or callback identity", i)
		}
	}
	e := Emitter{c: c, p: p, test: true}
	if !e.exampleOnceSyncImport(f, f.Imports[1]) || e.exampleOnceSyncImport(f, f.Imports[0]) {
		t.Fatal("only the exact stock sync import consumed by admitted plans can use this gate")
	}
	rust := q.rust()
	for _, stage := range []string{
		"std::thread::scope(",
		"sync_channel::<bool>(0)",
		"_g_once_cell.call_once(",
		"_g_done_tx.send(true)",
		"_g_done_rx.recv()",
	} {
		if strings.Count(rust, stage) != 3 {
			t.Fatalf("expected all three scoped worker stages to retain %q", stage)
		}
	}
	if strings.Count(rust, "std::sync::Once::new()") != 2 ||
		strings.Count(rust, "crate::go_example::append(") != 1 ||
		strings.Index(rust, "crate::go_example::append(") < strings.LastIndex(rust, "_g_done_rx.recv()") {
		t.Fatal("capture must transfer once, after the last structured group")
	}
}
