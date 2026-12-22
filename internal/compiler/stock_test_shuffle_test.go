package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestStockTestShuffleTypedExchange(t *testing.T) {
	const source = `package proof

import (
	shuffle "math/rand"
	"testing"
)

type labels []string

func TestOrdinary(t *testing.T) {
	a := []string{"first", "middle", "last"}
	b := a
	shuffle.Shuffle(len(a), func(first, second int) {
		a[first], a[second] = a[second], a[first]
	})
	if len(b) != len(a) {
		t.Fatal("header length changed")
	}
}
`
	for _, tc := range []struct {
		name, old, new string
		want           bool
	}{
		{name: "live-string-header", want: true},
		{name: "same-typed-int", old: `[]string{"first", "middle", "last"}`, new: `[]int{1, 2, 3}`, want: true},
		{name: "distinct-length-binding", old: "Shuffle(len(a),", new: "Shuffle(len(b),"},
		{name: "non-exchange", old: "= a[second], a[first]", new: "= a[first], a[second]"},
		{name: "named-slice", old: `[]string{"first", "middle", "last"}`, new: `labels{"first", "middle", "last"}`},
		{name: "other-global-draw", old: "if len(b)", new: "_ = shuffle.Intn(2)\nif len(b)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := source
			if tc.old != "" {
				if strings.Count(src, tc.old) != 1 {
					t.Fatal("ambiguous fixture edit")
				}
				src = strings.Replace(src, tc.old, tc.new, 1)
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "proof_test.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
			}
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := cfg.Check("example.invalid/shuffle-admission", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{fs: fs}
			plan := c.checkedStockTestShuffle(p)
			if (plan != nil) != tc.want {
				t.Fatalf("typed exchange admitted=%v, want %v", plan != nil, tc.want)
			}
			if plan == nil {
				return
			}
			if len(plan.imports) != 1 || len(plan.sites) != 1 || !plan.imports[file.Imports[0]] {
				t.Fatalf("wrong plan scope: %#v", plan)
			}
			for _, site := range plan.sites {
				if site.owner.Name != "a" || info.Uses[site.qualifier] != info.Defs[file.Imports[0].Name] {
					t.Fatal("did not retain the same typed owner and exact import binding")
				}
			}
		})
	}
}

func TestStockTestShuffleAutoSeededDefaults(t *testing.T) {
	// No process settings are changed or additional input programs run here.
	for _, defaults := range []string{"", "randseednop=0", "randautoseed=1", "randseednop=0,randautoseed=1"} {
		if !autoSeededStockShuffle(defaults) {
			t.Fatalf("auto-seeded profile refused: %q", defaults)
		}
	}
	if autoSeededStockShuffle("randseednop=0,randautoseed=0") {
		t.Fatal("repeatable global Shuffle is a different, unimplemented contract")
	}
}

func TestStockTestShuffleSyntheticMainMetadata(t *testing.T) {
	p := &Package{GoPackage: GoPackage{ImportPath: "example.invalid/proof", Dir: "/source/proof"}}
	main := GoPackage{ImportPath: p.ImportPath + ".test", Name: "main", Dir: p.Dir,
		GoFiles: []string{"/gocache/ab/abcdef-d"}, DefaultGODEBUG: "randseednop=0"}
	if !stockShuffleTestMain(p, main) {
		t.Fatal("cmd/go list exposes its synthetic _testmain.go via the absolute cached source")
	}
	original := main
	main.DefaultGODEBUG = "randautoseed=0"
	if stockShuffleTestMain(p, main) {
		t.Fatal("deterministic global test executable cannot use automatic entropy")
	}
	main = original
	main.ForTest = p.ImportPath
	if stockShuffleTestMain(p, main) {
		t.Fatal("the augmented library row is not the synthetic test executable")
	}
}

func TestStockTestShuffleProductionDelegatesToObservedExchange(t *testing.T) {
	// The original unit sorts after shuffling and cannot see a missing shuffle.
	// Keep the generated production wrapper an unconditional delegation into the
	// exact body reached by the separate deterministic observation.
	const production = `pub(crate) fn shuffle<T: Clone + Default>(s: &crate::go_slice::Slice<T>) {
    shuffle_with(s, global_intn);
}
`
	if !strings.HasSuffix(stockTestShuffleRuntime, production) {
		t.Fatal("stock Shuffle must call the shared exchange with the real entropy sampler")
	}
}
