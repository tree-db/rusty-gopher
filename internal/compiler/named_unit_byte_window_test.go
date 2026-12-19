package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestNamedUnitByteCapacityWindow(t *testing.T) {
	const prefix = `package sample
type W struct { n int }
func (w *W) bytes(p []byte) { for _, b := range p { w.n += int(b) } }
func (w *W) Write(p []byte) { n := 0; _ = n;
`
	const suffix = ` }
func probe(input string) { w := &W{}; w.Write([]byte(input)) }
`
	for _, q := range []struct {
		label, body string
		want        bool
	}{
		{"range upper bound", "for i := range p { w.bytes(p[n:i]) }; w.bytes(p[n:])", true},
		{"spare capacity", "w.n += cap(p)", false},
		{"different range", "for i := range [3]byte{} { w.bytes(p[n:i]) }", false},
		{"changed key", "for i := range p { i++; w.bytes(p[n:i]) }", false},
		{"changed header", "for i := range p { p = p[:0]; w.bytes(p[n:i]) }", false},
		{"addressed key", "for i := range p { _ = &i; w.bytes(p[n:i]) }", false},
		{"three indices", "for i := range p { w.bytes(p[n:i:cap(p)]) }", false},
		{"escaped alias", "q := p; w.n += cap(q)", false},
		{"mutated input", "for i := range p { p[i] = 0; w.bytes(p[n:i]) }", false},
	} {
		t.Run(q.label, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "original_test.go", prefix+q.body+suffix, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			cfg := types.Config{Sizes: types.SizesFor("gc", "amd64")}
			pkg, err := cfg.Check("command-line-arguments", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, namedStockTestMode: true}
			var parents []ast.Node
			var found bool
			ast.Inspect(f, func(x ast.Node) bool {
				if x == nil {
					parents = parents[:len(parents)-1]
					return true
				}
				if call, ok := x.(*ast.CallExpr); ok && dynamicStringBytes(info, call) {
					found = true
					if got := c.namedUnitHiddenByteCapacity(p, call, parents); got != q.want {
						t.Errorf("proved = %v; want %v", got, q.want)
					}
					c.namedStockTestMode = false
					if c.namedUnitHiddenByteCapacity(p, call, parents) {
						t.Error("admitted outside explicit mode")
					}
				}
				parents = append(parents, x)
				return true
			})
			if !found {
				t.Fatal("fixture did not reach the intended dynamic conversion")
			}
		})
	}
}

func TestNamedUnitActivatesStandaloneCapacityFence(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "acquire_test.go", "package probe; func Leak(s string) int { return cap([]byte(s)) }", 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Sizes: types.SizesFor("gc", "amd64")}
	p, err := cfg.Check("command-line-arguments", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.Path(): {Type: p, Info: info, Files: []*ast.File{f}}}, namedStockTestMode: true}
	defer func() {
		q, ok := recover().(Reject)
		if !ok || q.Code != "unsupported" || !strings.Contains(q.Detail, "unmodeled slice capacity in a graph using "+namedStockUnitFeature) {
			t.Fatalf("expected named-stock capacity refusal; got %#v", q)
		}
	}()
	c.checkDynamicByteCapacity()
}
