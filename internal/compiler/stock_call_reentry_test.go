package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockCallNonReentryThroughTypedLowerings(t *testing.T) {
	const source = `package fixture
import (
	"bytes"
	"cmp"
	"io"
	b "math/bits"
	"slices"
	s "strings"
)
type named []int
type namedInt int
type embedded struct { *s.Reader }

func constructor() { _ = s.NewReader("x") }
func read(r *s.Reader, buf []byte) { _, _ = r.Read(buf) }
func readAt(r *s.Reader, buf []byte) { _, _ = r.ReadAt(buf, 0) }
func seek(r *s.Reader) { _, _ = r.Seek(0, 0) }
func literalLen64() { _ = b.Len64(1) }
func compareBytes(a, b []byte) { _ = bytes.Compare(a,b) }
func compareInt(a, b int) { _ = cmp.Compare(a,b) }
func compareStr(a, b string) { _ = cmp.Compare[string](a,b) }
func noFloat(a, b float64) { _ = cmp.Compare(a,b) }
func equalInt(a, b []int) { _ = slices.Equal(a,b) }
func equalString(a, b []string) { _ = slices.Equal[[]string,string](a,b) }
func noNamed(a, b named) { _ = slices.Equal[[]int](a,b) }
func noNamedElem(a, b []namedInt) { _ = slices.Equal(a,b) }
func noDynamic(a, b []any) { _ = slices.Equal(a,b) }
func noCallback(a, b []int, eq func(int,int) bool) { _ = slices.EqualFunc(a,b,eq) }
func noOpaque(r io.ReaderAt, buf []byte) { _, _ = r.ReadAt(buf,0) }
func noMethodValue(r *s.Reader, buf []byte) { fn:=r.ReadAt; _, _ = fn(buf,0) }
func noMethodExpr(r *s.Reader, buf []byte) { _, _ = (*s.Reader).ReadAt(r,buf,0) }
func noEmbedded(r embedded, buf []byte) { _, _ = r.ReadAt(buf,0) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	cfg := types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check("example.invalid/stock-non-reentry", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Files: []*ast.File{file}, Info: info}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}, stockStringByte: true, stockRegularReadIO: true}
	e := Emitter{c: c, p: p}
	for _, decl := range file.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		e.walkCheckedOrderCalls(d.Body, func(call *ast.CallExpr, f *types.Func) bool {
			want := len(d.Name.Name) < 2 || d.Name.Name[:2] != "no"
			if got := e.stockCallCannotReenterGo(call, f); got != want {
				t.Errorf("%s: non-reentry = %v, want %v", d.Name.Name, got, want)
			}
			if d.Name.Name == "seek" && !unknownMayReachStringReaderSeek(e, call, f) {
				t.Error("shared classifier must not mask the active feature seed")
			}
			return false
		})
	}
}
