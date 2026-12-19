package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

func TestIndexedSortSliceCallbackProof(t *testing.T) {
	const src = `package shape
import (order "sort"; octets "bytes")
type Row struct { k int; ts uint64 }
type SliceWithName []int
type ByteRow struct { key []byte }
var g []int
func helper(a []int, i,j int) bool { return a[i] < a[j] }
func scalar(a []int) { order.Slice(a, func(i,j int) bool { return a[i] < a[j] }) }
func logical(a []Row) {
	order.Slice(a, func(i,j int) bool {
		if c:=a[i].k; c!=a[j].k { return c<a[j].k }
		return a[i].ts>a[j].ts
	})
}
func unprovedFields(a []ByteRow) {
	order.Slice(a, func(i,j int) bool { return octets.Compare(a[i].key,a[j].key)<0 })
}
func namedSlice(a SliceWithName) { order.Slice(a, func(i,j int) bool { return a[i]<a[j] }) }
func otherClosure(a []int) { x:=func(){ a=nil }; order.Slice(a,func(i,j int)bool{return a[i]<a[j]});x() }
func addressed(a []int) { p:=&a; order.Slice(a,func(i,j int)bool{return a[i]<a[j]});*p=nil }
func repeat(a []int) {
	order.Slice(a,func(i,j int)bool{return a[i]<a[j]})
	order.Slice(a,func(i,j int)bool{return a[i]>a[j]})
}
func offset(a []int) { order.Slice(a, func(i,j int) bool { return a[i+1] < a[j] }) }
func write(a []int) { order.Slice(a, func(i,j int) bool { a[i] = 7; return a[i] < a[j] }) }
func other(a,b []int) { order.Slice(a, func(i,j int) bool { return a[i] < b[j] }) }
func global() { order.Slice(g, func(i,j int) bool { return g[i] < g[j] }) }
func invoke(a []int) { order.Slice(a, func(i,j int) bool { return helper(a,i,j) }) }
func stored(a []int) { less:=func(i,j int) bool { return a[i]<a[j] }; order.Slice(a, less) }
func window(a []int) { order.Slice(a[1:], func(i,j int) bool { return a[i] < a[j] }) }
func boxed(a any) { order.Slice(a, func(i,j int) bool { return i < j }) }
func indirect(a []*Row) { order.Slice(a, func(i,j int) bool { return a[i].ts < a[j].ts }) }
func namedResult(a []int) { order.Slice(a, func(i,j int) (less bool) { return a[i] < a[j] }) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "shape.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("example.invalid/indexed-sort", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectIndexedSortSlices()
	wanted := map[string]bool{"scalar": true, "logical": true, "repeat": true}
	if len(c.indexedSortSlices) != 4 {
		t.Errorf("admitted %d sites; want 4", len(c.indexedSortSlices))
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		admitted := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, _ := n.(*ast.CallExpr)
			if c.indexedSortSlices[call] != nil {
				admitted = true
			}
			return true
		})
		if admitted != wanted[fn.Name.Name] {
			t.Errorf("%s: admitted=%t want %t", fn.Name.Name, admitted, wanted[fn.Name.Name])
		}
	}
}

func TestIndexedSortSliceOriginalTreeDBCallbacks(t *testing.T) {
	c, p := lexicalTestOriginalMVCCProbe(t)
	c.collectLexicalTestByteRecords()
	c.collectIndexedSortSlices()
	if len(c.indexedSortSlices) != 2 {
		t.Fatalf("admitted %d sites, want both unchanged TreeDB sort calls", len(c.indexedSortSlices))
	}
	lines := make(map[int]bool)
	for call, site := range c.indexedSortSlices {
		pos := c.fs.Position(call.Pos())
		if filepath.Base(pos.Filename) != "codec_test.go" || !strings.HasPrefix(site.data.Name(), "by") || site.less == nil ||
			c.pkgs[p.Type.Path()] != p {
			t.Errorf("unexpected original admitted sort: %s / %s", pos, site.data)
		}
		lines[pos.Line] = true
	}
	if !lines[86] || !lines[93] {
		t.Fatalf("admitted source lines %v; expected 86 and 93", lines)
	}
}
