package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestScalarPointerFallbackNeedsOneReadOnlyTestRow(t *testing.T) {
	const start = `package admission
func SelectValue[T any](input *T, fallback T) T {
	if input == nil { return fallback }
	return *input
}
func exercise() {
	table := []struct{ input *string; fallback string }{{nil, "first"}}
`
	const call = "_ = SelectValue(row.input, row.fallback)"
	const secondTable = `
	again := []struct{ input *string; fallback string }{{nil, "second"}}
	for _, row2 := range again { _ = SelectValue(row2.input, row2.fallback) }
`
	for _, tc := range []struct {
		name, before, body, after string
		accept, swap              bool
	}{
		{name: "both fields of one certified row", body: call, accept: true},
		{name: "captured row", body: "func() { " + call + " }()"},
		{name: "field mutation", body: "row.fallback = \"changed\"; " + call},
		{name: "extra table use", before: "_ = len(table)", body: call},
		{name: "different certified row bindings", body: call, after: secondTable, swap: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			source := start + tc.before + "\nfor _, row := range table { " + tc.body + " }\n" + tc.after + "\n}\n"
			f, err := parser.ParseFile(fs, "pointer_row_test.go", source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:       make(map[*ast.Ident]types.Object),
				Uses:       make(map[*ast.Ident]types.Object),
				Types:      make(map[ast.Expr]types.TypeAndValue),
				Instances:  make(map[*ast.Ident]types.Instance),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			}
			typ, err := new(types.Config).Check("sample", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()},
				Type: typ, Info: info, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{typ.Path(): p},
				genericCalls: make(map[*ast.CallExpr]*genericSpec)}
			helper, caller := f.Decls[0].(*ast.FuncDecl), f.Decls[1].(*ast.FuncDecl)
			fn := info.Defs[helper.Name].(*types.Func)
			sig := fn.Type().(*types.Signature)
			op := scalarPointerHelperDecl(p, helper, sig)
			if op != scalarPointerFallback {
				t.Fatal("fixture helper did not reach the production fallback binder")
			}
			decl := &genericDecl{node: helper, pkg: p, origin: sig, scalarPointer: op}
			c.collectScalarPointerTestRows()
			var calls []*ast.CallExpr
			ast.Inspect(caller.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && info.Uses[genericCallee(call.Fun)] == fn {
					calls = append(calls, call)
				}
				return true
			})
			wantCalls := 1
			if tc.swap {
				wantCalls = 2
			}
			if len(calls) != wantCalls {
				t.Fatalf("fixture calls = %d; want %d", len(calls), wantCalls)
			}
			probe := calls[0]
			if tc.swap {
				for _, call := range calls {
					if !c.stableScalarPointerTestFallback(p, call) {
						t.Fatal("both real calls must be individually certified before mixing")
					}
				}
				// Keep the real certified selector nodes and their exact Go types;
				// only assemble a different binding pair for the binder probe.
				first, second := calls[0].Args[0].(*ast.SelectorExpr), calls[1].Args[1].(*ast.SelectorExpr)
				a, b := c.scalarPointerTestRowFields[first], c.scalarPointerTestRowFields[second]
				if a == nil || b == nil || a == b || !types.Identical(a.Type(), b.Type()) {
					t.Fatal("expected distinct certified row objects of identical type")
				}
				mixed := *probe
				mixed.Args = []ast.Expr{first, second}
				probe = &mixed
			}
			if c.stableScalarPointerTestFallback(p, probe) != tc.accept {
				t.Fatalf("stable fallback admission should be %v", tc.accept)
			}
			id := genericCallee(probe.Fun)
			instance, ok := info.Instances[id]
			if !ok {
				t.Fatal("fixture call did not instantiate the generic helper")
			}
			failure := func() (r any) {
				defer func() { r = recover() }()
				c.bindScalarPointerHelper(p, probe, id, decl, instance)
				return nil
			}()
			spec := c.genericCalls[probe]
			if tc.accept {
				if failure != nil || spec == nil || !spec.scalarPointer || spec.openType != types.Typ[types.String] {
					t.Fatalf("expected the exact string pointer binding; got %+v (%v)", spec, failure)
				}
				return
			}
			if r, ok := failure.(Reject); spec != nil || !ok || r.Code != "unsupported" ||
				r.Detail != scalarPointerHelperFeature+" require a constant scalar fallback" {
				t.Fatalf("unexpected unproved fallback binding %+v (%v)", spec, failure)
			}
		})
	}
}
