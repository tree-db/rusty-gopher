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

func TestJSONV2DynamicCertificate(t *testing.T) {
	values, ok := certifyJSONV2Dynamic(`{"b":-0,"z":null,"a":[null,true,"café"],"e":[],"n":"6.1300"}`)
	if !ok || len(values) != 5 || values["b"].kind != jsonV2DynNumber || values["z"].kind != jsonV2DynNil ||
		values["a"].kind != jsonV2DynArray || len(values["a"].items) != 3 ||
		values["a"].items[0] != jsonV2DynNil || values["a"].items[1] != jsonV2DynBool || values["a"].items[2] != jsonV2DynText ||
		values["e"].kind != jsonV2DynArray || len(values["e"].items) != 0 || values["n"].kind != jsonV2DynText {
		t.Fatalf("incorrect dynamic structural facts: %v", values)
	}
	// These assertions exercise abstract proof facts only, not failing Go or
	// Rust programs. Missing and present-nil are distinct facts, neither a string.
	missing, found := values["missing"]
	empty, present := values["z"]
	if found || !present || jsonV2DynamicAssertable(missing, found, jsonV2DynText) ||
		jsonV2DynamicAssertable(empty, present, jsonV2DynText) ||
		jsonV2DynamicAssertable(values["b"], true, jsonV2DynText) ||
		!jsonV2DynamicAssertable(values["b"], true, jsonV2DynNumber) {
		t.Fatal("missing/nil or exact typed assertion facts drifted")
	}
	for _, outside := range []string{
		`{"b":2e1}`, `{"b":0.123456789012345678901}`, `{"a":1,"a":2}`,
		`{"t":"\u0000"}`, `{"container":[["nested"]]}`, `{} {}`,
	} {
		if _, ok := certifyJSONV2Dynamic(outside); ok {
			t.Fatalf("out-of-profile data was certified: %q", outside)
		}
	}
}

type jsonV2DynTestImporter map[string]*types.Package

func (i jsonV2DynTestImporter) Import(path string) (*types.Package, error) {
	if p := i[path]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("unexpected type-check import: %s", path)
}

func jsonV2DynTestPackage(path, name, funcName string, params []types.Type, results []types.Type) *types.Package {
	pkg := types.NewPackage(path, name)
	tuple := func(ts []types.Type) *types.Tuple {
		v := make([]*types.Var, len(ts))
		for j, t := range ts {
			v[j] = types.NewVar(token.NoPos, pkg, "", t)
		}
		return types.NewTuple(v...)
	}
	sig := types.NewSignatureType(nil, nil, nil, tuple(params), tuple(results), true)
	pkg.Scope().Insert(types.NewFunc(token.NoPos, pkg, funcName, sig))
	pkg.MarkComplete()
	return pkg
}

func TestJSONV2DynamicClosedOwner(t *testing.T) {
	any := types.Universe.Lookup("any").Type()
	err := types.Universe.Lookup("error").Type()
	imports := jsonV2DynTestImporter{
		jsonV2BufferPath: jsonV2DynTestPackage(jsonV2BufferPath, "json", "Unmarshal",
			[]types.Type{types.NewSlice(types.Typ[types.Byte]), any, types.NewSlice(any)}, []types.Type{err}),
		"fmt": jsonV2DynTestPackage("fmt", "fmt", "Println",
			[]types.Type{types.NewSlice(any)}, []types.Type{types.Typ[types.Int], err}),
	}
	source := "package main\n" + `
import (j "encoding/json/v2"; "fmt")
func main() {
	in := []byte(PAYLOAD)
	var obj map[string]any
	if err := j.Unmarshal(in, &obj); err != nil { panic(err) }
	fmt.Println(obj)
	n := obj["b"].(float64)
	fmt.Println(n)
	a := obj["a"].([]any)
	s := a[1].(string)
	fmt.Println(s)
}
`
	source = strings.Replace(source, "PAYLOAD", "\x60"+`{"b":6.1300,"a":[true,"actual",null]}`+"\x60", 1)
	for _, tc := range []struct {
		name, before, after string
		ok                  bool
	}{
		{"owner", "", "", true},
		{"same identity through parentheses", `obj["b"]`, `obj[("b")]`, true},
		{"unplanned map escape", "fmt.Println(obj)", "alias := obj; fmt.Println(alias)", false},
		{"unplanned dynamic key", `n := obj["b"].(float64)`, `key := "b"; n := obj[key].(float64)`, false},
		{"unplanned float expression", "fmt.Println(n)", "fmt.Println(n + 1)", false},
		{"unplanned slice header", "s := a[1].(string)", "copyHeader := a; s := copyHeader[1].(string)", false},
		{"unplanned check body", "panic(err)", "fmt.Println(err); panic(err)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := source
			if tc.before != "" {
				src = strings.Replace(src, tc.before, tc.after, 1)
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "scope.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
			}
			pkg, err := (&types.Config{Importer: imports}).Check("example.invalid/closed-json-shape", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info}
			c := &Compiler{}
			parent := parentNodes(f)
			var q *jsonV2DynamicPlan
			ast.Inspect(f, func(n ast.Node) bool {
				call, _ := n.(*ast.CallExpr)
				if call != nil && c.standardImportedFunc(p, call) == imports[jsonV2BufferPath].Scope().Lookup("Unmarshal") {
					_, site, ok := c.jsonV2DynamicMapSite(p, call, parent)
					if ok {
						q = site.dynamic
					}
				}
				return true
			})
			if (q != nil) != tc.ok {
				t.Fatalf("closed JSON admission = %v, want %v", q != nil, tc.ok)
			}
			if q != nil && (len(q.reads) != 3 || len(q.binds) != 2 || len(q.prints) != 2) {
				t.Fatal("typed call-site inventory drifted")
			}
		})
	}
}
