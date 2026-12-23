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

func TestOrdinaryJSONFloat64SitesPrepareTheOriginalNormalizerShape(t *testing.T) {
	const src = `package values

import json "encoding/json"

func number(v json.Number) any {
	if f, err := v.Float64(); err == nil {
		return f
	}
	return nil
}

func ignore(v json.Number) float64 {
	f, _ := v.Float64()
	return f
}

func forward(v json.Number) (float64, error) {
	f, err := v.Float64()
	return f, err
}

type separate float64

func (v separate) Float64() (float64, error) { return float64(v), nil }

func unrelated(v separate) float64 {
	f, _ := v.Float64()
	return f
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "value.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/ordinary-number"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	c.collectOrdinaryJSONFloat64Calls()
	if len(c.ordinaryJSONFloat64Calls) != 0 {
		t.Fatal("ordinary Float64 census activated without an admitted data ABI")
	}
	prepared := c.prepareOrdinaryAnyPayloads(p, nil, false)
	sites := c.prepareOrdinaryJSONFloat64Sites(prepared)
	if len(sites) != 2 || len(c.ordinaryJSONFloat64Calls) != 0 || c.hasOrdinaryAnyDataRole(p) {
		t.Fatalf("numeric preparation admitted wrong sites or changed live state: %d", len(sites))
	}
	wanted := map[string]bool{"number": true, "ignore": true}
	for _, raw := range file.Decls {
		d, ok := raw.(*ast.FuncDecl)
		if !ok || d.Recv != nil {
			continue
		}
		seen := false
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && sites[call] {
				seen = true
			}
			return true
		})
		if seen != wanted[d.Name.Name] {
			t.Fatalf("wrong closed Float64 selection for %s", d.Name.Name)
		}
	}
	// Construct the already checked ordinary data role and exercise the real
	// collector. The pending whole-command/closed-init coordinator is separate.
	c.ordinaryAnyPackages = map[*types.Package]bool{pkg: true}
	c.ordinaryAnyCollectionPackages = map[*types.Package]bool{pkg: true}
	c.collectOrdinaryJSONFloat64Calls()
	if len(c.ordinaryJSONFloat64Calls) != len(sites) {
		t.Fatal("ordinary Float64 census did not preserve closed-site selection")
	}
	for call := range sites {
		receiver := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		e := Emitter{c: c, p: p}
		code := e.emitOrdinaryJSONFloat64(call, receiver)
		if strings.Count(code, ").float64_result()") != 1 || !strings.Contains(code, "Some(text)") {
			t.Fatalf("both result components must come from one actual receiver sample: %s", code)
		}
	}
	if !c.usesFloat || !strings.Contains(string(c.ordinaryAnyRuntime()), "parse_go_number_f64") {
		t.Fatal("checked sites lost the numeric profile or the exact binary64 entry")
	}
}
