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

type vmKeySortMetadataImporter struct{ p *types.Package }

func (i vmKeySortMetadataImporter) Import(path string) (*types.Package, error) {
	if path != i.p.Path() {
		return nil, fmt.Errorf("unexpected metadata import %q", path)
	}
	return i.p, nil
}

func TestNativeVMMapKeySortOnlyOwnsTheOriginalFreshMapRows(t *testing.T) {
	const source = `package ordinary
import stock "sort"
type item struct { path, value any }
type worker struct{}
func (w *worker) each(input any) {
	var dst []item
	switch v := input.(type) {
	case []any:
		dst = make([]item, len(v))
		for i, x := range v { dst[i] = item{path:i,value:x} }
	case map[string]any:
		dst = make([]item, len(v))
		var i int
		for k, x := range v {
			dst[i] = item{path:k,value:x}
			i++
		}
		stock.Slice(dst, func(i,j int) bool {
			return dst[i].path.(string) < dst[j].path.(string)
		})
	}
}
`
	sortPkg := types.NewPackage("sort", "sort")
	v := func(t types.Type) *types.Var { return types.NewVar(token.NoPos, sortPkg, "", t) }
	less := types.NewSignatureType(nil, nil, nil, types.NewTuple(v(types.Typ[types.Int]), v(types.Typ[types.Int])),
		types.NewTuple(v(types.Typ[types.Bool])), false)
	fn := types.NewFunc(token.NoPos, sortPkg, "Slice", types.NewSignatureType(nil, nil, nil,
		types.NewTuple(v(types.Universe.Lookup("any").Type()), v(less)), nil, false))
	sortPkg.Scope().Insert(fn)
	sortPkg.MarkComplete()
	selectProof := func(src string, siblings ...string) *nativeVMSortProspect {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "worker.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files := []*ast.File{file}
		for i, x := range siblings {
			f, err := parser.ParseFile(fset, fmt.Sprintf("related-%d.go", i), x, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		const path = "example.invalid/livesort"
		pkg, err := (&types.Config{Importer: vmKeySortMetadataImporter{sortPkg}}).Check(path, fset, files, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{GoPackage: GoPackage{ImportPath: path}, Type: pkg, Info: info, Files: files}
		c := &Compiler{pkgs: map[string]*Package{path:p}}
		return c.selectNativeVMSortProspect(p, func(int, *ast.File) bool { return true })
	}
	const other = `package ordinary
import stock "sort"
func elsewhere(xs []int) { stock.Slice(xs, func(i,j int)bool { return xs[i] < xs[j] }) }
`
	if q := selectProof(source, other); q == nil || q.file != q.pkg.Files[0] || q.site == nil ||
		q.site.row.Obj().Name() != "item" || q.site.key.Name() != "path" || q.site.m == nil ||
		q.owns(nil, q.pkg, q.file, q.spec) {
		t.Fatalf("expected original typed map fill and live comparator, not native activation: %#v", q)
	}
	for _, changed := range []string{
		source + "\nvar _ = stock.Slice\n",
		strings.Replace(source, "dst[j].path.", "dst[j].value.", 1),
		strings.Replace(source, "return dst[i]", "return dst[j]", 1),
		strings.Replace(source, "i++", "i += 2", 1),
		strings.Replace(source, "path:k,value:x", "path:x,value:k", 1),
	} {
		if selectProof(changed) != nil {
			t.Fatal("a different comparator, map fill or use of the stock package was admitted")
		}
	}
}
