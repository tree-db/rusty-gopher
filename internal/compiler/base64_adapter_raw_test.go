package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func typedRawBase64Sample(t *testing.T, src string) (*token.FileSet, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "sample.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	const path = "example.test/sample"
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return fs, &Package{
		GoPackage: GoPackage{ImportPath: path, Name: f.Name.Name},
		Type:      pkg,
		Info:      info,
		Files:     []*ast.File{f},
	}
}

func TestStockRawBase64AndTypedPadding(t *testing.T) {
	fs, p := typedRawBase64Sample(t, `package sample
import data "encoding/base64"
const pad = data.StdPadding
func parse(s string, b []byte) {
	_ = data.StdEncoding.EncodeToString(b)
	_, _ = data.URLEncoding.DecodeString(s)
	_, _ = data.RawStdEncoding.DecodeString(s)
}
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}, stockBase64: true}
	c.collectBase64Calls()
	if len(c.base64Calls) != 3 || !c.usesBase64RawStandard() || !c.base64StdPadding ||
		!c.base64Graph() || c.base64Error == nil || c.base64Error.name != "encoding/base64.CorruptInputError" {
		t.Fatalf("ordinary typed stock graph not recognized: calls=%d pad=%v error=%v",
			len(c.base64Calls), c.base64StdPadding, c.base64Error)
	}
	want := map[base64Site]bool{{}: true, {decode: true, url: true}: true, {decode: true, rawStandard: true}: true}
	for _, site := range c.base64Calls {
		if !want[site] {
			t.Fatalf("unexpected Base64 call kind: %+v", site)
		}
		delete(want, site)
	}
	if len(want) != 0 {
		t.Fatalf("missing Base64 call kinds: %v", want)
	}

	// The immutable constant alone needs no runtime decoder or error type.
	fs, p = typedRawBase64Sample(t, `package sample
import "encoding/base64"
const pad = base64.StdPadding
`)
	c = &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}, stockBase64: true}
	c.collectBase64Calls()
	if !c.base64Graph() || !c.base64StdPadding || len(c.base64Calls) != 0 || c.base64Error != nil {
		t.Fatal("immutable StdPadding did not register separately from method calls")
	}
}

func TestStockRawBase64KeepsTypedAdmissionBoundary(t *testing.T) {
	_, p := typedRawBase64Sample(t, `package sample
import data "encoding/base64"
const noPad = data.NoPadding
func unselected(s string, b []byte) rune {
	_, _ = data.RawURLEncoding.DecodeString(s)
	_ = data.RawStdEncoding.EncodeToString(b)
	alias := data.RawStdEncoding
	_, _ = alias.DecodeString(s)
	data := struct{ StdPadding rune }{'!'}
	return data.StdPadding
}
`)
	checks, fields := 0, 0
	ast.Inspect(p.Files[0], func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if x.Sel.Name == "StdPadding" || x.Sel.Name == "NoPadding" {
				fields++
				if base64StdPaddingQualifier(p, x) != nil {
					t.Error("unselected member was mistaken for the stock StdPadding constant")
				}
			}
		case *ast.CallExpr:
			checks++
			if recv, _ := fixedBase64Site(p, x); recv != nil {
				t.Error("unselected raw/alias method unexpectedly admitted")
			}
		}
		return true
	})
	if checks != 3 || fields != 2 {
		t.Fatalf("missing typed boundary controls: %d calls and %d members", checks, fields)
	}
}


func TestStockASCIIIndexRuneTypedConstants(t *testing.T) {
	_, p := typedRawBase64Sample(t, `package sample
import (
	data "encoding/base64"
	search "strings"
)
func inspect(text string, variable rune) {
	_ = search.IndexRune(text, data.StdPadding)
	_ = search.IndexRune("\xff\x00", rune(0))
	_ = search.IndexRune(text, '\u007f')
	_ = search.IndexRune(text, 'Ω')
	_ = search.IndexRune(text, -1)
	_ = search.IndexRune(text, variable)
}
`)
	want := []int{61, 0, 127, -1, -1, -1}
	pos := 0
	ast.Inspect(p.Files[0], func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "IndexRune" {
			return true
		}
		id := sel.X.(*ast.Ident)
		pkg := p.Info.Uses[id].(*types.PkgName).Imported()
		got, admitted := stockASCIIIndexRune(p, call, sel, pkg)
		if pos >= len(want) || admitted != (want[pos] >= 0) || admitted && int(got) != want[pos] {
			t.Fatalf("IndexRune call %d: value %d, admitted %v", pos, got, admitted)
		}
		pos++
		return true
	})
	if pos != len(want) {
		t.Fatalf("unexpected IndexRune call inventory: %d", pos)
	}
}

func TestStockByteGraphGuardsPinnedParenthesizedBuiltinTypes(t *testing.T) {
	tests := []struct {
		name, feature, declaration string
		base64, ascii               bool
	}{
		{"padding only", base64Feature, `import "encoding/base64"
const padding = base64.StdPadding
`, true, false},
		{"ASCII only", asciiIndexRuneFeature, `import scan "strings"
func search(s string) int { return scan.IndexRune(s, 'x') }
`, false, true},
		{"dynamic rune", "", `import "strings"
func search(s string, r rune) int { return strings.IndexRune(s, r) }
`, false, true},
		{"ordinary graph", "", "", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Type inspection only: do not translate or execute guard controls.
			fs, p := typedRawBase64Sample(t, "package sample\n"+tc.declaration+`
func width(s string) int { return (len)(s) }
func shadow(s string) int {
	len := func(string) int { return 7 }
	return (len)(s)
}
`)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p},
				stockBase64: tc.base64, stockStringByte: tc.ascii}
			c.collectBase64Calls()
			c.collectASCIIIndexRuneGraph()
			if c.searchPrimitives != 0 || len(c.base64Calls) != 0 || c.stockByteBuiltinGraph() != tc.feature {
				t.Fatalf("wrong guard before emission: %q", c.stockByteBuiltinGraph())
			}
			var builtin, shadow int
			ast.Inspect(p.Files[0], func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if _, ok := call.Fun.(*ast.ParenExpr); !ok {
					return true
				}
				id, ok := ast.Unparen(call.Fun).(*ast.Ident)
				if !ok || id.Name != "len" {
					return true
				}
				if _, ok := p.Info.TypeOf(call.Fun).(*types.Signature); !ok {
					t.Fatalf("missing pinned Go signature for parenthesized %s", id)
				}
				switch p.Info.Uses[id].(type) {
				case *types.Builtin:
					builtin++
				case *types.Var:
					shadow++
				}
				return true
			})
			if builtin != 1 || shadow != 1 {
				t.Fatalf("expected distinct typed builtin and local callable: %d/%d", builtin, shadow)
			}
		})
	}
}
