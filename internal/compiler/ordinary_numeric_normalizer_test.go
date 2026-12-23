package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type ordinaryNormalizeMetadataImporter struct{ json *types.Package }

func (i ordinaryNormalizeMetadataImporter) Import(path string) (*types.Package, error) {
	if path != i.json.Path() {
		return nil, &ordinaryNormalizeImportError{path: path}
	}
	return i.json, nil
}

type ordinaryNormalizeImportError struct{ path string }

func (e *ordinaryNormalizeImportError) Error() string { return "unexpected test import " + e.path }

func TestOrdinaryNumberNormalizationKeepsLiveCollectionMembers(t *testing.T) {
	const source = `package program
import "encoding/json"
func dec(x json.Number) any {
	if i, err := x.Int64(); err == nil { return int(i) }
	return float64(0)
}
func norm(v any) any {
	switch v := v.(type) {
	case json.Number:
		return dec(v)
	case []any:
		for i, x := range v { v[i] = norm(x) }
		return v
	case map[string]any:
		for k, x := range v { v[k] = norm(x) }
		return v
	default:
		return v
	}
}
type program struct { arguments []string }
type engine struct{}
type context struct{}
func newEngine(context) *engine { return &engine{} }
func (m *engine) execute(p *program, v any, args ...any) any { return v }
func (p *program) run(ctx context, v any, args ...any) any {
	if len(args) > len(p.arguments) { return nil
	} else if len(args) < len(p.arguments) { return nil }
	for i, x := range args { args[i] = norm(x) }
	return newEngine(ctx).execute(p, norm(v), args...)
}
func idx(_, host, key any) any {
	switch key := key.(type) {
	case string:
		switch host := host.(type) {
		case nil:
			return nil
		case map[string]any:
			return host[key]
		default:
			return nil
		}
	default:
		return nil
	}
}
`
	json := types.NewPackage("encoding/json", "json")
	n := types.NewTypeName(token.NoPos, json, "Number", nil)
	number := types.NewNamed(n, types.Typ[types.String], nil)
	recv := types.NewVar(token.NoPos, json, "", number)
	i64 := types.NewVar(token.NoPos, json, "", types.Typ[types.Int64])
	err := types.NewVar(token.NoPos, json, "", types.Universe.Lookup("error").Type())
	method := types.NewFunc(token.NoPos, json, "Int64", types.NewSignatureType(recv, nil, nil, nil, types.NewTuple(i64, err), false))
	number.AddMethod(method)
	json.Scope().Insert(n)
	json.MarkComplete()
	load := func(src string) (*Package, *types.Func) {
		t.Helper()
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "norm.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		pkg, err := (&types.Config{Importer: ordinaryNormalizeMetadataImporter{json: json}}).Check("example.invalid/normalized", fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{Type: pkg, Info: info, Files: []*ast.File{f}}, pkg.Scope().Lookup("norm").(*types.Func)
	}
	p, fn := load(source)
	allowed := func(_ *ast.CallExpr, object *types.Func) bool { return object == method }
	q := prepareOrdinaryNumericNormalizer(p, fn, ordinaryAnyPayloadRoles{}, allowed)
	if q == nil || q.number != p.Type.Scope().Lookup("dec") || !q.keepsHeader {
		t.Fatalf("expected verified numeric and mutation flow, got %#v", q)
	}
	all := []types.Type{number, types.Typ[types.String], types.NewSlice(fn.Type().(*types.Signature).Params().At(0).Type())}
	got, ok := q.possibleAfter(all)
	if !ok || len(got) != 4 || !types.Identical(got[0], types.Typ[types.Int]) ||
		!types.Identical(got[1], types.Typ[types.Float64]) || !types.Identical(got[2], types.Typ[types.String]) ||
		!types.Identical(got[3], all[2]) {
		t.Fatalf("incorrect exact dynamic tags and handle transfer: %v, %v", got, ok)
	}
	if _, ok := q.possibleAfter([]types.Type{types.NewPointer(types.Typ[types.Int])}); ok {
		t.Fatal("default type arm does not certify a foreign pointer payload")
	}

	run := p.Type.Scope().Lookup("program").Type().(*types.Named).Method(0)
	execute := p.Type.Scope().Lookup("engine").Type().(*types.Named).Method(0)
	makeEngine := p.Type.Scope().Lookup("newEngine").(*types.Func)
	if x := prepareOrdinaryNormalizedIngress(p, q, run, makeEngine, execute); x == nil ||
		x.method != run || x.start == nil || x.args == nil || x.value == nil {
		t.Fatalf("actual original-call-shaped seed/header links missing: %#v", x)
	}
	if prepareOrdinaryNormalizedIngress(p, q, run, fn, execute) != nil {
		t.Fatal("different factory binding must not be admitted")
	}
	index := p.Type.Scope().Lookup("idx").(*types.Func)
	parm := index.Type().(*types.Signature).Params()
	if x := prepareOrdinaryObjectProjection(p, index, parm.At(1), parm.At(2)); x == nil || x.read == nil {
		t.Fatalf("expected typed object child lookup: %#v", x)
	}
	if prepareOrdinaryObjectProjection(p, index, parm.At(2), parm.At(1)) != nil {
		t.Fatal("different key and receiver identities must not be admitted")
	}
	if prepareOrdinaryNumericNormalizer(p, fn, ordinaryAnyPayloadRoles{}, func(*ast.CallExpr, *types.Func) bool { return false }) != nil {
		t.Fatal("checked method identity cannot substitute for a prepared native arithmetic call")
	}
	for _, src := range []string{
		strings.Replace(source, "v[k] = norm(x)", "v[k+\"\"] = norm(x)", 1),
		strings.Replace(source, "v[k] = norm(x)", "delete(v, k); _ = norm(x)", 1),
		strings.Replace(source, "v[k] = norm(x)", "v[k] = x", 1),
		strings.Replace(source, "return v\n\tdefault:", "return map[string]any{}\n\tdefault:", 1),
	} {
		other, f := load(src)
		if prepareOrdinaryNumericNormalizer(other, f, ordinaryAnyPayloadRoles{}, allowed) != nil {
			t.Fatal("receiving a cloned or rewired map cannot authorize the original in-place recurrence")
		}
	}
}
