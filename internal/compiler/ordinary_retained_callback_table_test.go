package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrdinaryRetainedCallbackKeepsPreviousMapValue(t *testing.T) {
	const source = `package local
type entry struct {
	mask int
	stream bool
	run func(any, []any) any
}
type owner struct{ entries map[string]entry }
func install(key string, mask int, stream bool, apply func(any, []any) any) func(*owner) {
	return func(o *owner) {
		if prior, exists := o.entries[key]; exists {
			if prior.stream != stream {
				return
			}
			o.entries[key] = entry{mask | prior.mask, stream, func(x any, xs []any) any {
				if mask & (1 << len(xs)) != 0 {
					return apply(x, xs)
				}
				return prior.run(x, xs)
			}}
		} else {
			o.entries[key] = entry{mask, stream, apply}
		}
	}
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "callbacks.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("local", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	fn := f.Decls[2].(*ast.FuncDecl)
	owner := pkg.Scope().Lookup("owner").Type().Underlying().(*types.Struct)
	entry := pkg.Scope().Lookup("entry").Type().Underlying().(*types.Struct)
	literal := fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.FuncLit)
	branch := literal.Body.List[0].(*ast.IfStmt)
	proof := planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2))
	if proof == nil {
		t.Fatal("exact owned callback and prior immutable record should keep separate captures")
	}
	if proof.merge.previous != info.Defs[branch.Init.(*ast.AssignStmt).Lhs[0].(*ast.Ident)] ||
		proof.merge.newBinding != info.Defs[fn.Type.Params.List[3].Names[0]] || len(proof.merge.dispatch.captures) != 3 || len(proof.setup.captures) != 4 {
		t.Fatal("callback merge must retain the old map value and one distinct newly supplied handle")
	}
	// Vary typed metadata only. No fabricated rejected callback is emitted or run.
	sel := proof.merge.oldCall.Fun.(*ast.SelectorExpr)
	prior := sel.X.(*ast.Ident)
	original := info.Uses[prior]
	info.Uses[prior] = proof.merge.newBinding
	if planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2)) != nil {
		t.Fatal("altered predecessor binding must not borrow the previous callback role")
	}
	info.Uses[prior] = original
	if planOrdinaryRetainedCallbackTable(p, fn, literal, branch, owner.Field(0), entry.Field(2)) == nil {
		t.Fatal("restored object identity should admit the original table branch")
	}
}

func TestOrdinaryRetainedLiteralCaptureFrames(t *testing.T) {
	const source = `package local
func plain(value int) func(any, []any) any {
	return func(any, []any) any { return value }
}
func named() (value int) {
	_ = func(any, []any) any { return value }
	return 6
}
func nested() {
	_ = func() (value int) {
		_ = func(any, []any) any { return value }
		return 6
	}
}
func wrapper(prior func(any, []any) any) func(any, []any) any {
	return func(x any, xs []any) any { return prior(x, xs) }
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "captures.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("example.invalid/capture-frames", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
	for _, decl := range file.Decls {
		outer := decl.(*ast.FuncDecl)
		var lit *ast.FuncLit
		ast.Inspect(outer.Body, func(n ast.Node) bool {
			if fn, _ := n.(*ast.FuncLit); fn != nil && ordinaryRetainedAnyCallback(info.TypeOf(fn)) {
				lit = fn
			}
			return true
		})
		if lit == nil {
			t.Fatalf("%s has no checked callback literal", outer.Name)
		}
		got := planOrdinaryRetainedLiteral(p, outer, lit, nil)
		if outer.Name.Name == "plain" {
			if got == nil || len(got.captures) != 1 ||
				got.captures[0].object != info.Defs[outer.Type.Params.List[0].Names[0]] {
				t.Fatal("an ordinary immutable parameter must keep its actual identity")
			}
		} else if got != nil {
			t.Fatalf("%s admitted a named-result or opaque callable snapshot", outer.Name)
		}
	}
}

type retainedTestImport struct {
	p *types.Package
}

func (i retainedTestImport) Import(path string) (*types.Package, error) {
	if path != i.p.Path() {
		return nil, fmt.Errorf("unexpected test import: %s", path)
	}
	return i.p, nil
}

func TestOrdinaryRetainedSelectorRequiresActualStoredField(t *testing.T) {
	fs := token.NewFileSet()
	dep, err := parser.ParseFile(fs, "dependency.go", "package dep; func Twice(x any, a []any) any {return x}", parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("example.invalid/dep", fs, []*ast.File{dep}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const source = `package local
import "example.invalid/dep"
type holder struct{ call func(any, []any) any }
func pick(h holder) {
	_ = dep.Twice
	_ = h.call
}
`
	file, err := parser.ParseFile(fs, "selectors.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	if _, err = (&types.Config{Importer: retainedTestImport{pkg}}).Check("example.invalid/selector", fs, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	body := file.Decls[len(file.Decls)-1].(*ast.FuncDecl).Body.List
	read := func(i int) *ast.SelectorExpr { return body[i].(*ast.AssignStmt).Rhs[0].(*ast.SelectorExpr) }
	foreign, stored := read(0), read(1)
	if !types.Identical(info.TypeOf(foreign), info.TypeOf(stored)) ||
		ordinaryRetainedStoredSelector(info, foreign) || !ordinaryRetainedStoredSelector(info, stored) {
		t.Fatal("an equal-signed imported item must not borrow the typed stored-field ABI")
	}
}

func TestOrdinaryRetainedLiteralDestinationForms(t *testing.T) {
	const source = `package local
type owner struct{}
type option func(*owner)
var held option = func(r *owner) {}
func bind(r *owner, fixed option, opts ...option) {}
func sample(r *owner) {
	var local option = func(r *owner) {}
	local = func(r *owner) {}
	list := []option{func(r *owner) {}}
	bind(r, func(r *owner) {}, func(r *owner) {})
	bind(r, func(r *owner) {}, list...)
	_ = local
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "destinations.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{},
	}
	pkg, err := new(types.Config).Check("example.invalid/retained-destinations", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	opt := pkg.Scope().Lookup("option").Type()
	parents := closedCallableParents(file)
	count := 0
	for n := range ast.Preorder(file) {
		lit, _ := n.(*ast.FuncLit)
		if lit == nil {
			continue
		}
		want := ordinaryRetainedLiteralDestination(info, parents, lit)
		if count == 0 {
			if want != nil {
				t.Fatal("package initialization must not borrow the local option role")
			}
		} else if !types.Identical(want, opt) {
			t.Fatalf("option literal %d lost its checked local/slice/argument destination", count)
		}
		count++
	}
	if count != 7 {
		t.Fatalf("got %d actual original syntax nodes, want seven", count)
	}
}
