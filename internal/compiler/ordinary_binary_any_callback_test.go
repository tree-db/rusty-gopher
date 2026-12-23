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

func TestOrdinaryBinaryAnyKeepsTypedTailSlotsAndOriginalTag(t *testing.T) {
	const source = `package providers

import "math/big"

func pair(l, r any, ints func(int, int) any, wide func(*big.Int, *big.Int) any, fallback func(any, any) any) any {
	switch l := l.(type) {
	case int:
		switch r := r.(type) {
		case int:
			return ints(l, r)
		case *big.Int:
			return wide(big.NewInt(int64(l)), r)
		default:
			return fallback(l, r)
		}
	case *big.Int:
		switch r := r.(type) {
		case int:
			return wide(l, big.NewInt(int64(r)))
		case *big.Int:
			return wide(l, r)
		default:
			return fallback(l, r)
		}
	default:
		return fallback(l, r)
	}
}

func order(l, r int) any {
	if l < r {
		return -1
	}
	return 0
}

func rank(v any) int {
	switch v := v.(type) {
	case int, float64, *big.Int:
		return 1
	case bool:
		if v { return 1 }
		return 0
	default:
		return 0
	}
}

func compare(l, r any) int {
	return pair(l, r, order,
		func(l, r *big.Int) any { return l.Cmp(r) },
		func(l, r any) any { return order(rank(l), rank(r)) },
	).(int)
}

func scalar(l, r any, ints func(int, int) any, fallback func(any, any) any) any {
	switch l := l.(type) {
	case int:
		switch r := r.(type) {
		case int:
			return ints(l, r)
		}
	}
	return fallback(l, r)
}

func compareScalar(l, r any) int {
	return scalar(l, r, order, func(l, r any) any { return 0 }).(int)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "dispatch.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits: map[ast.Node]types.Object{},
	}
	const path = "example.invalid/dispatch"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Files: []*ast.File{file}, Type: pkg, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	declarations := map[string]*ast.FuncDecl{}
	for _, item := range file.Decls {
		if f, ok := item.(*ast.FuncDecl); ok {
			declarations[f.Name.Name] = f
		}
	}
	var ptr types.Type
	for _, dep := range pkg.Imports() {
		if dep.Path() == "math/big" {
			ptr = types.NewPointer(dep.Scope().Lookup("Int").Type())
		}
	}
	payloads := c.prepareOrdinaryAnyPayloads(p, ptr, false)
	if payloads == nil || payloads.roles.bigInt == nil {
		t.Fatal("the mixed callback must use the canonical, separately checked BigInt pointer")
	}
	if c.prepareOrdinaryBinaryAny(p, declarations["pair"], ordinaryAnyPayloadRoles{}) != nil {
		t.Fatal("a matching name/signature cannot authorize the missing BigInt representation")
	}
	mixed := c.prepareOrdinaryBinaryAny(p, declarations["pair"], payloads.roles)
	if mixed == nil || len(mixed.slots) != 3 || len(mixed.tails) != 7 ||
		len(mixed.calls) != 1 || len(mixed.result) != 1 {
		t.Fatalf("closed original-style binary dispatch shape was not preserved: %#v", mixed)
	}
	sw := declarations["rank"].Body.List[0].(*ast.TypeSwitchStmt)
	group := planOrdinaryAnySwitchPayloads(info, sw, true, payloads.roles)
	if group == nil || group.arms[0].unbox || len(group.arms[0].patterns) != 3 ||
		group.arms[0].patterns[2] != ordinaryAnyRustType+"::BigInt(_)" {
		t.Fatal("mixed numeric type-switch case must preserve its original Any binding and tags")
	}

	// Inspect real compiler emission only for the independent scalar case.
	// The native BigInt provider's activation and compiled/runtime original
	// comparison inputs are separate qualification, not established here.
	plain := c.prepareOrdinaryBinaryAny(p, declarations["scalar"], ordinaryAnyPayloadRoles{})
	if plain == nil || len(plain.tails) != 2 || len(plain.result) != 1 {
		t.Fatal("both closed scalar tail slots must reach their exact caller")
	}
	e := Emitter{c: c, p: p}
	c.commitOrdinaryBinaryAny(plain)
	c.ordinaryAnyPackages = map[*types.Package]bool{p.Type: true}
	c.ordinaryAnyCollectionPackages = map[*types.Package]bool{p.Type: true}
	for n, tag := range plain.result {
		emitted := e.ordinaryBinaryAnyAssert(n)
		if tag != "Int" || !strings.Contains(emitted, "as fn(i64, i64) -> "+ordinaryAnyRustType) ||
			!strings.Contains(emitted, "::Int(_g_binary_value)") {
			t.Fatalf("provider/reference and result tag did not remain physically linked: %s", emitted)
		}
	}
	for n, slot := range plain.tails {
		emitted := e.ordinaryBinaryAnyCall(n)
		if !strings.Contains(emitted, "let _g_callback_l = ") || !strings.Contains(emitted, "let _g_callback_r = ") ||
			!strings.Contains(emitted, "(_g_callback_l, _g_callback_r)") ||
			e.ordinaryBinaryAnyParam(slot, n) == "" {
			t.Fatalf("both arguments must run once before the real typed callable: %s", emitted)
		}
	}
}
