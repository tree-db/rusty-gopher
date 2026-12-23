package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNativeAppendFloatTypedSites(t *testing.T) {
	src := `package local
import "strconv"
type storage struct{ raw [64]byte }
func exactLocal(b []byte, f float64) []byte {
	b = strconv.AppendFloat(b, f, 'E', -1, 32)
	return b
}
func exactWindow(e *storage, f float64) []byte {
	m := byte('f')
	if x := f; x != 0 && x < 0.000001 || x >= 1000000000000000000000 {
		m = 'e'
	}
	out := strconv.AppendFloat(e.raw[:0], f, m, -1, 64)
	return out
}
func exactFixed(e *storage, f float64) []byte {
	out := strconv.AppendFloat(e.raw[:0], f, 'f', -1, 64)
	return out
}
func width32Fixed(b []byte, f float64) []byte {
	b = strconv.AppendFloat(b, f, 'f', -1, 32)
	return b
}
func differentDst(a, b []byte, f float64) []byte {
	a = strconv.AppendFloat(b, f, 'e', -1, 64)
	return a
}
func choose(m *byte) bool { *m = 'g'; return false }
func uncertainMode(e *storage, f float64) []byte {
	m := byte('f')
	if choose(&m) { m = 'e' }
	out := strconv.AppendFloat(e.raw[:0], f, m, -1, 64)
	return out
}
func lateModeChange(e *storage, f float64) []byte {
	m := byte('f')
	if f != 0 { m = 'e' }
	m = 'g'
	out := strconv.AppendFloat(e.raw[:0], f, m, -1, 64)
	return out
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "append.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	check := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := check.Check("example.invalid/append-float-plan", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	accept := map[string]struct {
		bits int64
		view bool
	}{"exactLocal": {32, false}, "exactWindow": {64, true}, "exactFixed": {64, true}}
	for _, d := range f.Decls {
		fn, _ := d.(*ast.FuncDecl)
		if fn == nil {
			continue
		}
		want, active := accept[fn.Name.Name]
		plans := nativeAppendFloatSites(p, fn.Body)
		if !active {
			if len(plans) != 0 {
				t.Errorf("unproved Go %s should be left unadmitted", fn.Name.Name)
			}
			continue
		}
		if len(plans) != 1 {
			t.Fatalf("%s did not propose exactly one direct AppendFloat: %d", fn.Name.Name, len(plans))
		}
		delete(accept, fn.Name.Name)
		for x, hit := range plans {
			if hit.p != p || hit.bits != want.bits || (hit.window != nil) != want.view ||
				exactAppendFloatCall(p, x) != pkg.Imports()[0].Scope().Lookup("AppendFloat") {
				t.Fatalf("%s lost the exact stock object, mode or live window", fn.Name.Name)
			}
		}
	}
	if len(accept) != 0 {
		t.Fatal("not all direct ordinary typed profiles were checked")
	}
}
