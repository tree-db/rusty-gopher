//go:build rg_original_shared_scalar_slice

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

func TestPinnedZyedidiaArray2DOriginalSharedValueBodies(t *testing.T) {
	path := os.Getenv("GO2RUST_PINNED_ZYEDIDIA_ARRAY2D_GO")
	src, err := os.ReadFile(path)
	if err != nil || len(src) != 5078 || fmt.Sprintf("%x", sha256.Sum256(src)) != "4687cac7b04f213d34543027e0f0f7594aece1618569611bab9979f75236a1af" {
		t.Fatal("the explicit typed probe needs the unchanged pinned array2d.go", err)
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	// This second, authored syntax-only file is not an upstream test or
	// runnable workload. It only checks which call sites can carry the
	// first small constructor size proof.
	probe, err := parser.ParseFile(fs, "constructor-sites.go", `package array2d
func proof(dynamic int) {
    _ = New[int](3, 3)
    _ = NewFilled(2, 4, byte(7))
    _ = New[int](dynamic, 2)
    _ = New[int](-1, 2)
    _ = OfJagged(9, 9, [][]byte{{7, 1}, {2}})
    _ = OfJagged(dynamic, 2, [][]int{{3}, {4}})
}
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	p, err := (&types.Config{Importer: importer.Default(), GoVersion: "go1.18"}).Check(
		"github.com/zyedidia/generic/array2d", fs, []*ast.File{file, probe}, info)
	if err != nil {
		t.Fatal(err)
	}
	pkg := &Package{GoPackage: GoPackage{ImportPath: p.Path(), Name: p.Name()}, Type: p, Info: info, Files: []*ast.File{file}}
	c := &Compiler{pkgs: map[string]*Package{p.Path(): pkg}, standardFmtErrors: true}
	e := Emitter{c: c, p: pkg}
	expected := map[string][]string{
		"String": {"StringBuilder::new()", ".write_byte(91u8)", "while g_y", "while g_x",
			"ProbePlane::g_getUnchecked", ".write_string(crate::go_string::display(_g_builder_scalar))", "return g_sb.string();"},
		"Width": {"return g_a.g_width;"},
		"Height": {"return g_a.g_height;"},
		"getUnchecked": {"fn g_getUnchecked", ".g_slice.clone().get(", "g_y.wrapping_mul(g_a.g_width)"},
		"setUnchecked": {"fn g_setUnchecked", "let _g_destination = g_a.g_slice.clone();", "let _g_index", "let _g_item = g_value;", ".set(_g_index as usize, _g_item)"},
		"Get": {"g_x < 0i64", "panic_builtin_str", "g_y < 0i64", "panic_builtin_str", "g_a.clone()", "ProbePlane::g_getUnchecked"},
		"Set": {"g_x < 0i64", "panic_builtin_str", "g_y < 0i64", "panic_builtin_str", "g_a.clone()", "ProbePlane::g_setUnchecked"},
		"Row": {"g_y < 0i64", "panic_builtin_str", ".g_slice.clone().view(", "None)"},
		"RowSpan": {"g_x1 < 0i64", "panic_builtin_str", "g_y < 0i64", "panic_builtin_str", "g_x2 < 0i64", "panic_builtin_str",
			"let _g_first = g_x2; let _g_second = g_x1;", "g_x1 = _g_first; g_x2 = _g_second;", ".g_slice.clone().view(", "None)"},
		"Fill": {"g_x1 < 0i64", "g_y1 < 0i64", "g_x2 < 0i64", "g_y2 < 0i64",
			"let g_firstRow =", ".view(", "__rg_shared_value_g_fill_ProbePlane", "while g_y", ".copy_from(_g_copy_source)"},
		"Copy": {"let g_slice =", "::make(", "g_a.g_slice.clone().len()", "None)", "let _g_copy_destination = g_slice.clone();",
			"let _g_copy_source = g_a.g_slice.clone();", ".copy_from(_g_copy_source);", "return { ", "ProbePlane {"},
	}
	for _, elem := range []types.BasicKind{types.Int, types.Uint8} {
		n, err := types.Instantiate(nil, p.Scope().Lookup("Array2D").Type(), []types.Type{types.Typ[elem]}, true)
		if err != nil {
			t.Fatal(err)
		}
		row := checkedConcreteSharedScalarSliceValue(n)
		if row == nil {
			t.Fatal("expected the original value-metadata and shared slice layout")
		}
		helper := e.prepareSharedValueSliceHelpers(row, "ProbePlane")
		fill := helper[p.Scope().Lookup("fill").(*types.Func)]
		if len(helper) != 1 || fill.symbol != "__rg_shared_value_g_fill_ProbePlane" ||
			!strings.Contains(fill.body.code, "g_i.wrapping_add(g_i)") ||
			!strings.Contains(fill.body.code, ".copy_from(_g_copy_source)") {
			t.Fatalf("%v: the exact private doubling-fill loop must retain its original bounded slice-copy sequence", elem)
		}
		ctors := e.prepareSharedValueSliceConstructors(row, "ProbePlane")
		new0, newFilled := ctors[p.Scope().Lookup("New").(*types.Func)], ctors[p.Scope().Lookup("NewFilled").(*types.Func)]
		if len(ctors) != 2 || new0.usesHelper || !newFilled.usesHelper ||
			!strings.Contains(new0.source, "g_width.wrapping_mul(g_height)") ||
			!strings.Contains(newFilled.source, "__rg_shared_value_g_fill_ProbePlane") {
			t.Fatalf("%v: only the true checked-size original simple constructors should prepare", elem)
		}
		decl := probe.Decls[0].(*ast.FuncDecl)
		for i, statement := range decl.Body.List {
			call := statement.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			accepted := new0.boundedUse(pkg, call) || newFilled.boundedUse(pkg, call)
			if accepted != (i == 0 && elem == types.Int || i == 1 && elem == types.Uint8) {
				t.Fatalf("%v: wrong result for exact original constructor at authored call %d", elem, i)
			}
		}
		actual := e.prepareSharedValueSliceBodies(row, "ProbePlane")
		var jagged *preparedSharedValueJagged
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == "OfJagged" {
				jagged = e.prepareSharedValueJagged(row, f, "ProbePlane", ctors, actual)
			}
		}
		if jagged == nil {
			t.Fatal("the exact original dependent range/copy constructor must bind")
		}
		code := jagged.source
		for _, s := range []string{new0.symbol, "jagged.len()", "jagged.get(_g_row as usize)",
			"ProbePlane::g_Row(_g_result.clone(), _g_row)", ".copy_from(_g_source_row)"} {
			i := strings.Index(code, s)
			if i < 0 {
				t.Fatalf("%v: lost actual ordered rank-two operations %q in %q", elem, s, jagged.source)
			}
			code = code[i+len(s):]
		}
		for i, statement := range decl.Body.List {
			call := statement.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			if jagged.boundedUse(pkg, call) != (i == 4 && elem == types.Uint8) {
				t.Fatalf("%v: wrong result for exact original jagged constructor call %d", elem, i)
			}
		}
		if len(actual) != len(expected) {
			var names []string
			for n := range actual {
				names = append(names, n.Name.Name)
			}
			t.Fatalf("wrong complete individual method scope for %v: %v", elem, names)
		}
		for n, prepared := range actual {
			name := n.Name.Name
			parts, ok := expected[name]
			if !ok {
				t.Fatalf("prematurely admitted %s", name)
			}
			code := prepared.code
			for _, tag := range parts {
				i := strings.Index(code, tag)
				if i < 0 {
					t.Fatalf("%s: missing actual typed Rust body marker %q in %q", name, tag, prepared.code)
				}
				code = code[i+len(tag):]
			}
			assertPanic := name == "Get" || name == "Set" || name == "Row" || name == "RowSpan" || name == "Fill"
			if assertPanic != prepared.panicsText {
				t.Fatalf("%s: missing or invented checked string panic edge", name)
			}
			if prepared.builderText != (name == "String") || prepared.builderByte != (name == "String") {
				t.Fatalf("%s: lost or invented private stock Builder operations", name)
			}
		}
	}
}
