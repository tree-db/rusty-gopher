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
