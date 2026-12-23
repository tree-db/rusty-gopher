package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryAnyBinary32RetainsASeparateBuiltinPayload(t *testing.T) {
	const src = `package values

type alias = float32
type named float32

func collection(v any) int {
	switch v := v.(type) {
	case []any:
		return len(v)
	default:
		return 0
	}
}

func normalize(v any) any {
	switch v := v.(type) {
	case alias:
		return float64(v)
	case float64:
		return v
	default:
		return v
	}
}

func box(v alias) any { return v }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "value.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/ordinary-binary32"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	prepared := c.prepareOrdinaryAnyPayloads(p, nil, true)
	if prepared == nil || c.ordinaryAnyPayloadRoles(pkg).binary32 || c.hasOrdinaryAnyDataRole(p) {
		t.Fatal("preparing the data ABI must not change Compiler state")
	}
	if c.bindOrdinaryAnyBinary32(p) {
		t.Fatal("binary32 payload must not activate an unproved data ABI")
	}
	c.collectOrdinaryAnyPackages()
	normalize := f.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt)
	alias := pkg.Scope().Lookup("alias").Type()
	named := pkg.Scope().Lookup("named").Type()
	if planOrdinaryAnySwitchShape(info, normalize, true) != nil ||
		strings.Contains(string(c.ordinaryAnyRuntime()), "Float32(") {
		t.Fatal("existing data ABI should not change until explicitly combined")
	}
	if !c.bindOrdinaryAnyBinary32(p) {
		t.Fatal("proved ordinary data role did not accept the exact binary32 extension")
	}
	role := c.ordinaryAnyPayloadRoles(pkg)
	got := planOrdinaryAnySwitchPayloads(info, normalize, true, role)
	if got == nil || len(got.arms) != 3 || !got.arms[0].unbox ||
		got.arms[0].patterns[0] != ordinaryAnyRustType+"::Float32(_g_case_value)" ||
		got.arms[1].patterns[0] != ordinaryAnyRustType+"::Float64(_g_case_value)" ||
		role.tag(alias) != "Float32" || role.tag(named) != "" {
		t.Fatalf("binary32 and binary64 must retain separate exact Go identities: %#v", got)
	}
	e := Emitter{c: c, p: p}
	x := f.Decls[4].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0]
	if got := e.valueType(alias, x); got != "f32" {
		t.Fatalf("ordinary binary32 alias read must be native f32, got %s", got)
	}
	if code := e.ordinaryAnyBox(x, types.Universe.Lookup("any").Type()); !strings.HasPrefix(code, ordinaryAnyRustType+"::Float32(") {
		t.Fatalf("ordinary Float32 boxing must not pre-promote the value: %s", code)
	}
	runtime := string(c.ordinaryAnyRuntime())
	if !strings.Contains(runtime, "Float32(f32),") || !strings.Contains(runtime, "Float64(f64),") ||
		!c.usesFloat || !c.usesFloat32 || !c.floatProduction {
		t.Fatal("the generated ordinary runtime lost the existing production binary32 profile")
	}
}
