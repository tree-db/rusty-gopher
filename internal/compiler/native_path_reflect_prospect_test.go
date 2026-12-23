package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type nativeReflectMetadataImporter struct{ p *types.Package }

func (i nativeReflectMetadataImporter) Import(path string) (*types.Package, error) {
	if path != i.p.Path() {
		return nil, fmt.Errorf("unexpected metadata import %q", path)
	}
	return i.p, nil
}

func TestNativeReflectPairIsOnlyTheOriginalCollectionAddressObservation(t *testing.T) {
	const original = `package ordinary
import stock "reflect"
func intact(v,w any) bool {
	switch v := v.(type) {
	case []any, map[string]any:
		switch w.(type) {
		case []any, map[string]any:
			l,r := stock.ValueOf(v),stock.ValueOf(w)
			return l.Pointer()==r.Pointer() && l.Len()==r.Len()
		}
	}
	return v == w
}
`
	std := types.NewPackage("reflect", "reflect")
	obj := types.NewTypeName(token.NoPos, std, "Value", nil)
	value := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
	std.Scope().Insert(obj)
	variable := func(t types.Type) *types.Var { return types.NewVar(token.NoPos, std, "", t) }
	input := variable(types.Universe.Lookup("any").Type())
	factorySig := types.NewSignatureType(nil, nil, nil, types.NewTuple(input), types.NewTuple(variable(value)), false)
	std.Scope().Insert(types.NewFunc(token.NoPos, std, "ValueOf", factorySig))
	for _, m := range []struct {
		name string
		kind types.BasicKind
	}{{"Pointer", types.Uintptr}, {"Len", types.Int}} {
		sig := types.NewSignatureType(variable(value), nil, nil, nil, types.NewTuple(variable(types.Typ[m.kind])), false)
		value.AddMethod(types.NewFunc(token.NoPos, std, m.name, sig))
	}
	std.MarkComplete()
	collect := func(src string, siblings ...string) *nativePathReflectProspect {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "observe.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		files := []*ast.File{file}
		for i, source := range siblings {
			f, err := parser.ParseFile(fset, fmt.Sprintf("other-%d.go", i), source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		pkg, err := (&types.Config{Importer: nativeReflectMetadataImporter{p: std}}).Check("example.invalid/observe", fset, files, info)
		if err != nil {
			t.Fatal(err)
		}
		return selectNativePathReflectProspect(&Package{Type: pkg, Info: info, Files: files}, func(int, *ast.File) bool { return true })
	}
	if q := collect(original); q == nil || q.ret == nil || q.bind == nil || q.owns(nil, q.pkg, q.file, q.spec) {
		t.Fatalf("expected one physical prospect, not unpinned activation: %#v", q)
	}
	const sibling = `package ordinary
import stock "reflect"
func different(a any) uintptr { return stock.ValueOf(a).Pointer() }
`
	if q := collect(original, sibling); q == nil || len(q.pkg.Files) != 2 || q.file != q.pkg.Files[0] ||
		nativePathReflectUses(q.pkg, q.pkg.Files[1], q.pkg.Files[1].Imports[0]) != nil {
		t.Fatalf("an unrelated sibling's reflection must remain a distinct unclaimed binding: %#v", q)
	}
	for _, changed := range []string{
		original + "\nvar _ = stock.ValueOf(nil)\n",
		strings.Replace(original, "stock.ValueOf(w)", "stock.ValueOf(v)", 1),
		strings.Replace(original, "l.Len()==r.Len()", "l.Len()==l.Len()", 1),
		strings.Replace(original, "case []any, map[string]any:", "case []any:", 1),
	} {
		if collect(changed) != nil {
			t.Fatal("unrelated physical use or different reflection observation was accepted")
		}
	}
}
