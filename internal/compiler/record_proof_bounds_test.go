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

func plainProofFixture(depth int) (Emitter, *types.Named, *types.Named) {
	p := types.NewPackage("example.org/shape", "shape")
	var child *types.Named
	for i := 0; i <= depth; i++ {
		var fields []*types.Var
		if child != nil {
			fields = []*types.Var{types.NewField(token.NoPos, p, "A", child, false), types.NewField(token.NoPos, p, "B", child, false)}
		}
		o := types.NewTypeName(token.NoPos, p, fmt.Sprintf("D%d", i), nil)
		child = types.NewNamed(o, types.NewStruct(fields, nil), nil)
		p.Scope().Insert(o)
	}
	bad := types.NewTypeName(token.NoPos, p, "Bad", nil)
	// Reject an unsafe leaf even after a large valid subgraph is warmed.
	badNamed := types.NewNamed(bad, types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, p, "Before", child, false),
		types.NewField(token.NoPos, p, "Pointer", types.NewPointer(types.Typ[types.Int]), false),
	}, nil), nil)
	p.Scope().Insert(bad)
	q := &Package{GoPackage: GoPackage{ImportPath: p.Path()}, Type: p}
	return Emitter{c: &Compiler{pkgs: map[string]*Package{p.Path(): q}}, p: q}, child, badNamed
}

func TestRecordProofSharedTypeGraph(t *testing.T) {
	// 80 unique typed nodes, not a tree with 2^79 copies of its leaf.
	e, clean, pointer := plainProofFixture(79)
	if !e.plainNamedValueRecord(clean) || e.plainNamedValueRecord(pointer) || !e.plainNamedValueRecord(clean) {
		t.Fatal("shared value-only records or the pointer refusal changed")
	}
}

type proofFmtImporter struct{}

func (proofFmtImporter) Import(path string) (*types.Package, error) {
	if path != "fmt" {
		return nil, fmt.Errorf("unexpected proof-fixture import %q", path)
	}
	// Only Sprintf's type is needed for unit-testing the static proof.
	// The independent CLI replay uses the actual Go standard library.
	p := types.NewPackage(path, "fmt")
	args := types.NewTuple(types.NewParam(token.NoPos, p, "format", types.Typ[types.String]),
		types.NewParam(token.NoPos, p, "args", types.NewSlice(types.NewInterfaceType(nil, nil).Complete())))
	ret := types.NewTuple(types.NewParam(token.NoPos, p, "", types.Typ[types.String]))
	p.Scope().Insert(types.NewFunc(token.NoPos, p, "Sprintf", types.NewSignatureType(nil, nil, nil, args, ret, true)))
	p.MarkComplete()
	return p, nil
}

func stringerProofFixture(tb testing.TB, depth int) Emitter {
	tb.Helper()
	fs := token.NewFileSet()
	var src strings.Builder
	src.WriteString(`package p
import "fmt"
type R0 struct{ V int }
func(r R0) String() string {return fmt.Sprintf("%d",r.V)}
`)
	for i := 1; i <= depth; i++ {
		fmt.Fprintf(&src, "type R%d struct{V int}\nfunc(r R%d) leaf() R%d {return R%d{r.V}}\nfunc(r R%d) String() string{return fmt.Sprintf(\"%%s%%s\",r.leaf(),r.leaf())}\n", i, i, i-1, i-1, i)
	}
	src.WriteString(`
type C1 struct{ V int }
type C2 struct{ V int }
func(r C1) leaf() C2 {return C2{r.V}}
func(r C2) leaf() C1 {return C1{r.V}}
func(r C1) String() string{return fmt.Sprintf("%s",r.leaf())}
func(r C2) String() string{return fmt.Sprintf("%s",r.leaf())}
type Private struct{ V int }
type Mixed struct{ V int }
func(r Mixed) leaf() Private {return Private{r.V}}
func(r Mixed) String() string{return fmt.Sprintf("%s",r.leaf())}
`)
	prod, err := parser.ParseFile(fs, "proof.go", src.String(), parser.ParseComments)
	if err != nil {
		tb.Fatal(err)
	}
	test, err := parser.ParseFile(fs, "proof_test.go", `package p
import "fmt"
//line proof.go:5
func(r Private) String() string{return fmt.Sprintf("%d",r.V)}`, parser.ParseComments)
	if err != nil {
		tb.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	files := []*ast.File{prod, test}
	conf := types.Config{Importer: proofFmtImporter{}}
	p, err := conf.Check("example.org/stringer", fs, files, info)
	if err != nil {
		tb.Fatal(err)
	}
	q := &Package{GoPackage: GoPackage{ImportPath: p.Path()}, Type: p, Files: files, Info: info}
	return Emitter{c: &Compiler{fs: fs, pkgs: map[string]*Package{p.Path(): q}}, p: q}
}

func TestRecordProofStringerMemoKeepsScopeDepthAndCycles(t *testing.T) {
	e := stringerProofFixture(t, 32)
	typ := func(n string) types.Type { return e.p.Type.Scope().Lookup(n).Type() }
	if e.staticTestStringer(typ("R32")) != nil || e.staticTestStringer(typ("R31")) == nil || e.staticTestStringer(typ("R32")) != nil {
		t.Fatal("a deep refusal poisoned a shorter proof, or a warmed proof bypassed the depth limit")
	}
	te := e
	te.test = true
	if te.staticTestStringer(typ("Private")) == nil || e.staticTestStringer(typ("Private")) != nil || te.staticTestStringer(typ("Mixed")) != nil {
		t.Fatal("warmed test-only Stringer leaked into production, directly or through a production body")
	}
	other := e
	other.p = &Package{GoPackage: GoPackage{ImportPath: "example.org/external"}, Type: types.NewPackage("example.org/external", "external")}
	if other.staticTestStringer(typ("R31")) != nil || e.staticTestStringer(typ("C1")) != nil || e.staticTestStringer(typ("C2")) != nil {
		t.Fatal("memo allowed a different package or a cyclic Stringer graph")
	}
}

func BenchmarkRecordProofDAGs(b *testing.B) {
	b.Run("value-shape-22", func(b *testing.B) {
		e, t, _ := plainProofFixture(22)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cold := e
			cold.c = &Compiler{pkgs: e.c.pkgs}
			if !cold.plainNamedValueRecord(t) {
				b.Fatal("valid shared shape rejected")
			}
		}
	})
	b.Run("stringer-14", func(b *testing.B) {
		e := stringerProofFixture(b, 14)
		t := e.p.Type.Scope().Lookup("R14").Type()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cold := e
			cold.c = &Compiler{pkgs: e.c.pkgs, fs: e.c.fs}
			if cold.staticTestStringer(t) == nil {
				b.Fatal("valid shared Stringer proof rejected")
			}
		}
	})
}
