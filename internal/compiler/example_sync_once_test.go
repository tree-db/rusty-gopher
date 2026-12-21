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

// These are ordinary positive Go statements, parsed and typechecked for the
// planner-only tests below. Neither this package nor a mutated plan is emitted.
const exampleOnceGuardStatements = `package once_example_test

var onceGuardCount int

func onceGuardStatements() {
	onceGuardCount++
	_ = 0
}
`

func checkedExampleOnceScopeControl(t *testing.T, withGuardStatements bool) (*Compiler, *Package, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "example_test.go", exampleOnceScopeControl, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	files := []*ast.File{f}
	if withGuardStatements {
		donor, err := parser.ParseFile(fs, "guard_statements.go", exampleOnceGuardStatements, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, donor)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default(), GoVersion: "go1.26"}
	pkg, err := cfg.Check("example.invalid/once-control_test", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{
		GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name(), ForTest: "example.invalid/once-control"},
		Files:     files,
		Type:      pkg,
		Info:      info,
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stdoutExampleSelection: true,
		stockSync: true, standardFmtErrors: true}
	return c, p, f
}

func TestExampleOnceScopeControlPlan(t *testing.T) {
	c, p, f := checkedExampleOnceScopeControl(t, false)
	c.collectTestExamples()
	obj, _ := p.Type.Scope().Lookup("Example_onceScopes").(*types.Func)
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

// Exercise the real typed planner and its admission registry, with no
// translation, Rust emission, or execution. The unchanged positive control
// still owns the only worker source in these tests; vary one typed fact or
// in-memory AST node after its successfully checked plan is established.
func TestExampleOnceScopePlanBoundaries(t *testing.T) {
	for _, name := range []string{
		"launch and drain counts disagree",
		"Once cell copied rather than zero-created",
		"initializer has a non-print effect",
		"one extra worker statement",
	} {
		t.Run(name, func(t *testing.T) {
			c, p, f := checkedExampleOnceScopeControl(t, true)
			c.collectTestExamples()
			obj, _ := p.Type.Scope().Lookup("Example_onceScopes").(*types.Func)
			good := c.exampleOncePlans[obj]
			if good == nil || len(good.groups) != 3 || !c.exampleOnceFiles[f] {
				t.Fatal("the typed, fully paired control must be admitted before a boundary is varied")
			}
			var example *ast.FuncDecl
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && p.Info.Defs[fn.Name] == obj {
					example = fn
					break
				}
			}
			if example == nil {
				t.Fatal("typed example declaration not found")
			}
			launch := good.groups[0].launch
			worker := launch.Call.Fun.(*ast.FuncLit).Body
			donor := p.Files[1].Decls[1].(*ast.FuncDecl).Body.List
			body := example.Body.List
			switch name {
			case "launch and drain counts disagree":
				drain := body[7].(*ast.ForStmt)
				limit := drain.Cond.(*ast.BinaryExpr).Y
				otherLimit := body[10].(*ast.RangeStmt).X
				before, beforeBody := exampleOnceLoop(p, drain)
				// Use the other checked constant's metadata; the original
				// syntax, typed channel and receive body are unchanged.
				p.Info.Types[limit] = p.Info.Types[otherLimit]
				after, afterBody := exampleOnceLoop(p, drain)
				if before != good.groups[0].count || after != 2 || after == before ||
					beforeBody == nil || beforeBody != afterBody {
					t.Fatal("boundary must vary only the finite drain count")
				}
			case "Once cell copied rather than zero-created":
				copyDecl := body[1].(*ast.DeclStmt).Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
				from := atomCall(worker.List[0]).Fun.(*ast.SelectorExpr).X
				left, _ := workerUse(p, from).(*types.Var)
				right, _ := exampleOnceCell(p, body[1])
				if left == nil || right == nil || left == right || !types.Identical(left.Type(), right.Type()) {
					t.Fatal("copy variation needs two distinct checked stock Once cells")
				}
				copyDecl.Values = []ast.Expr{from}
				if v, _ := exampleOnceCell(p, body[1]); v != nil {
					t.Fatal("a copy cannot establish a new independently owned Once cell")
				}
			case "initializer has a non-print effect":
				cb := body[2].(*ast.AssignStmt).Rhs[0].(*ast.FuncLit)
				effect := donor[0].(*ast.IncDecStmt)
				if v, ok := workerUse(p, effect.X).(*types.Var); !ok || v.Parent() != p.Type.Scope() {
					t.Fatal("expected a checked ordinary package-variable increment")
				}
				cb.Body.List = append(cb.Body.List, effect)
				if _, ok := c.exampleOncePrint(p, cb); ok {
					t.Fatal("stdout capture cannot replace a callback with another effect")
				}
			case "one extra worker statement":
				// The typed blank assignment has no effect and preserves
				// the existing Once.Do and matched Boolean completion.
				worker.List = append(worker.List, donor[1].(*ast.AssignStmt))
			}

			if got := c.proveExampleOnce(p, example.Body); got != nil {
				t.Fatal("an incomplete or non-equivalent body must not produce a sealed Once plan")
			}
			c.exampleOncePlans, c.exampleOnceFiles = nil, nil
			c.collectExampleOncePlans()
			e := Emitter{c: c, p: p, test: true}
			if c.exampleOncePlans[obj].containsLaunch(launch) || len(c.exampleOncePlans) != 0 ||
				len(c.exampleOnceFiles) != 0 || e.exampleOnceSyncImport(f, f.Imports[1]) {
				t.Fatal("failed proof must not register a worker or grant its sync import")
			}
		})
	}
}
