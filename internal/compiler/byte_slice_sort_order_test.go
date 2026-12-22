package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestByteSliceSortOnlyEnablesOrderFence(t *testing.T) {
	const prefix = `package proof
import (raw "bytes"; "slices")

var bank = [2]byte{1, 2}
type NamedKeys [][]byte
func local(a, b []byte) int { return len(a) - len(b) }

func run(keys [][]byte, named NamedKeys) {
	_ = append([]byte(nil), bank[:]...)
	_ = raw.MinRead
	_ = slices.Max([]int{1})
	`
	for _, tt := range []struct {
		name, code  string
		sort, bytes bool
	}{
		{"byte sort only", "slices.SortFunc[[][]byte](keys, raw.Compare)", true, false},
		{"direct compare", "_ = raw.Compare(nil, nil)", false, true},
		{"both", "slices.SortFunc(keys, raw.Compare); _ = raw.Compare(nil, nil)", true, true},
		{"wrong actual type", "slices.SortFunc[[][]byte](named, raw.Compare)", false, false},
		{"wrong comparator", "slices.SortFunc(keys, local)", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "byte-sort.go", prefix+tt.code+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
			}
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := cfg.Check("example.invalid/byte-sort-order", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Files: []*ast.File{f}, Info: info}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, heapClasses: "pinned"}
			c.collectByteCompareOrder()
			c.collectWholeStaticByteAppends()
			if c.byteSliceSortOrder != tt.sort || c.bytesLexCompareOrder != tt.bytes ||
				(len(c.wholeStaticByteAppends) != 0) != tt.bytes {
				t.Fatalf("sort fence = %v; direct bytes fence = %v; static byte appends = %d",
					c.byteSliceSortOrder, c.bytesLexCompareOrder, len(c.wholeStaticByteAppends))
			}
		})
	}
}

func TestByteSliceSortReachability(t *testing.T) {
	const src = `package proof
import ("bytes"; "cmp"; "slices")

func radix(keys [][]byte) { slices.SortFunc[[][]byte](keys, bytes.Compare) }
func transit(keys [][]byte) { radix(keys) }
func recursive(keys [][]byte, n int) {
	if n > 0 { recursive(keys, n-1) } else { transit(keys) }
}
func pureOrder() int { return cmp.Compare[int](2, 3) }
func pureRecursive(n int) int {
	if n == 0 { return pureOrder() }; return pureRecursive(n-1)
}
func opaque(f func()) { f() }
func iface(x interface{ Run() }) { x.Run() }
func comparatorArg(keys [][]byte) int { return cmp.Compare(len(keys), mixed(keys)) }
func mixed(keys [][]byte) int { radix(keys); return 0 }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "byte-sort-reach.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("example.invalid/byte-sort-reach", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Files: []*ast.File{f}, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectByteCompareOrder()
	c.collectByteSliceSortCallees()
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"radix", true}, {"transit", true}, {"recursive", true},
		{"pureOrder", false}, {"pureRecursive", false},
		{"opaque", true}, {"iface", true}, {"comparatorArg", true},
	} {
		fn := pkg.Scope().Lookup(tc.name).(*types.Func)
		got, found := c.byteSliceSortCallees[fn]
		if !found || got != tc.want {
			t.Errorf("reachability of %s = %v (found %v), want %v", tc.name, got, found, tc.want)
		}
	}
}
