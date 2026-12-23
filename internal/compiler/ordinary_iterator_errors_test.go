package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestPreparedOrdinaryIteratorErrorRetainsOnlyCheckedSites(t *testing.T) {
	const src = `package binding

func provider() (int, error) { return 7, nil }

type reader struct{}
func (*reader) read() (any, bool) {
	_, err := provider()
	if err != nil {
		return err, true
	}
	return "ready", true
}

type input interface { read() (any, bool) }

func consume(i input) error {
	for {
		v, ok := i.read()
		if !ok { break }
		if err, ok := v.(error); ok {
			return err
		}
	}
	return nil
}

func consumeOnce(i input) error {
	v, _ := i.read()
	if err, ok := v.(error); ok {
		return err
	}
	return nil
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "source.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/iterator-carrier"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	var origin ordinaryIteratorErrorOrigin
	var sites []ordinaryIteratorErrorReceive
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		switch fn.Name.Name {
		case "read":
			origin.binding = fn.Body.List[0].(*ast.AssignStmt)
			origin.slot = info.Defs[origin.binding.Lhs[1].(*ast.Ident)].(*types.Var)
			origin.failure = fn.Body.List[1].(*ast.IfStmt).Body.List[0].(*ast.ReturnStmt)
		case "consume", "consumeOnce":
			block := fn.Body
			guardIndex := 1
			if fn.Name.Name == "consume" {
				block = block.List[0].(*ast.ForStmt).Body
				guardIndex = 2
			}
			sites = append(sites, ordinaryIteratorErrorReceive{
				pull: block.List[0].(*ast.AssignStmt),
				assertion: block.List[guardIndex].(*ast.IfStmt).Init.(*ast.AssignStmt).Rhs[0].(*ast.TypeAssertExpr),
			})
		}
	}
	if len(sites) != 2 {
		t.Fatalf("expected both positive consumer sites, got %d", len(sites))
	}
	cross := ordinaryIteratorErrorReceive{pull: sites[1].pull, assertion: sites[0].assertion}
	if c.prepareOrdinaryIteratorErrors(p, []ordinaryIteratorErrorOrigin{origin}, []ordinaryIteratorErrorReceive{cross}) != nil {
		t.Fatal("a type-identical pull from another binding was associated with the assertion")
	}
	plan := c.prepareOrdinaryIteratorErrors(p, []ordinaryIteratorErrorOrigin{origin}, sites)
	if plan == nil || len(plan.boxes) != 1 || len(plan.unboxes) != 2 {
		t.Fatal("checked result origin and both exact typed consumer sites were not retained")
	}
	e := Emitter{c: c, p: p}
	c.commitOrdinaryIteratorErrors(plan)
	c.ordinaryAnyPackages = map[*types.Package]bool{p.Type: true}
	c.ordinaryAnyCollectionPackages = map[*types.Package]bool{p.Type: true}
	if out := e.ordinaryIteratorErrorBox(origin.failure.Results[0], origin.slot.Type()); out != "" ||
		strings.Contains(string(c.ordinaryAnyRuntime()), "Error(crate::go_error::Value)") {
		t.Fatal("the ledger alone enabled a GoError payload before tagged GoError was available")
	}
	c.wrappedErrorOrder = true // the shared tagged ABI is now selected
	box := e.ordinaryAnyBox(origin.failure.Results[0], types.Universe.Lookup("any").Type())
	if !strings.Contains(box, "Some(_g_iterator_error) => crate::go_closed_any::ScalarAny::Error(_g_iterator_error)") ||
		!strings.Contains(box, "None => crate::go_closed_any::ScalarAny::Nil") {
		t.Fatalf("boxing did not preserve tagged identity and true nil: %s", box)
	}
	for _, s := range sites {
		out := e.ordinaryCollectionAssertion(s.assertion)
		if !strings.Contains(out, "::Error(_g_iterator_error) => (Some(_g_iterator_error), true)") ||
			!strings.Contains(out, "_ => (None, false)") {
			t.Fatalf("comma-ok did not recover the same tagged err and nil/false on mismatch: %s", out)
		}
	}
	if !strings.Contains(string(c.ordinaryAnyRuntime()), "Error(crate::go_error::Value),") {
		t.Fatal("the carrier must hold the nonnil payload, not nested optional errors")
	}
}
