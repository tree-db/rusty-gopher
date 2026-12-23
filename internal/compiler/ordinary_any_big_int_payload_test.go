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

func TestOrdinaryAnyBigIntPayloadNeedsTheJoinedProviderRole(t *testing.T) {
	const source = `package values

import stock "math/big"

type alias = stock.Int
type local stock.Int

func collection(v any) int {
	switch v := v.(type) {
	case []any:
		return len(v)
	default:
		return 0
	}
}

func kind(v any) int {
	switch v := v.(type) {
	case *alias:
		_ = v // retain and check the typed switch binding
		return 1
	case nil:
		return 2
	default:
		return 0
	}
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "value.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/ordinary-numeric-values"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	pointer := types.NewPointer(pkg.Scope().Lookup("alias").Type())
	distinct := types.NewPointer(pkg.Scope().Lookup("local").Type())
	var sw *ast.TypeSwitchStmt
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "kind" {
			sw, _ = fn.Body.List[0].(*ast.TypeSwitchStmt)
		}
	}
	if sw == nil {
		t.Fatal("checked source lost its type switch")
	}
	if c.bindOrdinaryAnyBigInt(p, pointer) {
		t.Fatal("provider must not opt in a package without the data role")
	}
	c.collectOrdinaryAnyPackages()
	if !c.ordinaryAnyCollectionPackages[pkg] ||
		planOrdinaryAnySwitchShape(info, sw, true) != nil ||
		c.bindOrdinaryAnyBigInt(p, distinct) ||
		strings.Contains(string(c.ordinaryAnyRuntime()), "go_big_int") {
		t.Fatal("closed collections alone must not expose a BigInt payload or provider")
	}
	if !c.bindOrdinaryAnyBigInt(p, pointer) {
		t.Fatal("exact imported math/big.Int pointer and closed package should join")
	}
	e := Emitter{c: c, p: p}
	got := planOrdinaryAnySwitchPayloads(info, sw, true, c.ordinaryAnyPayloadRoles(pkg))
	if got == nil || len(got.arms) != 3 ||
		!got.arms[0].unbox || got.arms[0].binding == nil ||
		!types.Identical(got.arms[0].binding.Type(), pointer) || len(got.arms[0].patterns) != 1 ||
		got.arms[0].patterns[0] != ordinaryAnyRustType+"::BigInt(_g_case_value)" ||
		len(got.arms[1].patterns) != 1 || got.arms[1].patterns[0] != ordinaryAnyRustType+"::Nil" {
		t.Fatalf("the pointer payload must be unboxed and distinct from nil interface: %#v", got)
	}
	if e.ordinaryAnyDataPayloadTag(pointer) != "BigInt" || e.ordinaryAnyDataPayloadTag(distinct) != "" ||
		!strings.Contains(string(c.ordinaryAnyRuntime()), "BigInt(crate::go_big_int::Handle),") {
		t.Fatal("runtime/provider tag must be shared only by the exact type")
	}
}
