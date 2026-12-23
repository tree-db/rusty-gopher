package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func startupStrconvTestPackage(t *testing.T, sources ...string) *Package {
	t.Helper()
	fs := token.NewFileSet()
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	names := []string{"first.go", "second.go"}
	var files []*ast.File
	for i, source := range sources {
		file, err := parser.ParseFile(fs, names[i], source, parser.AllErrors)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}
	p, err := cfg.Check("immutable.test/ordinary", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{Type: p, Info: info, Files: files}
}

func TestNativeStartupStrconvUsesArePhysical(t *testing.T) {
	p := startupStrconvTestPackage(t,
		`package ordinary
import conv "strconv"
func render(x int) string { return (conv.Itoa)(x) }
`,
		`package ordinary
import conv "strconv"
func decimal(x string) int { y, _ := conv.Atoi(x); return y }
`)
	var rows []*nativeStartupStrconvImport
	for i, want := range []string{"Itoa", "Atoi"} {
		f := p.Files[i]
		row, hold := nativeStartupStrconvSites(p, f, f.Imports[0])
		if hold != nil || row == nil || len(row.calls) != 1 || row.calls[0].fn.Name() != want ||
			row.file != f || row.binding != checkedInitImport(p, f.Imports[0]) {
			t.Fatalf("file %d lost its one ordinary call: %#v, %#v", i, row, hold)
		}
		rows = append(rows, row)
	}
	if rows[0].binding == rows[1].binding || rows[0].binding.Imported() != rows[1].binding.Imported() {
		t.Fatal("separate physical aliases must refer to the same stock package through distinct bindings")
	}
	c := &Compiler{pkgs: map[string]*Package{p.Type.Path(): p}}
	if x := c.nativeStartupStrconvCall(p, rows[0].calls[0], nil, nil); x != "" {
		t.Fatalf("ordinary local Itoa should retain the existing adapter: %s", x)
	}
	if x := c.nativeStartupStrconvCall(p, rows[1].calls[0], nil, nil); x != "strconv.Atoi requires a separately checked error-carrying route" {
		t.Fatalf("typed Atoi must not imply a closed error transport: %s", x)
	}
	if row, hold := nativeStartupStrconvSites(p, p.Files[0], p.Files[1].Imports[0]); row != nil || hold == nil {
		t.Fatal("the other file's binding is not reusable")
	}
}

func TestNativeStartupStrconvUseRefusalsAreNotDeadCodeAssumptions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"retained function", `package ordinary
import conv "strconv"
var render = conv.Itoa
func direct(x int) string { return conv.Itoa(x) }
`},
		{"initializer", `package ordinary
import conv "strconv"
var globallyFormatted = conv.Itoa(5)
`},
		{"closure", `package ordinary
import conv "strconv"
func render() func() string { return func() string { return conv.Itoa(5) } }
`},
		{"package variable", `package ordinary
import conv "strconv"
func observation() error { return conv.ErrSyntax }
`},
		{"dot", `package ordinary
import . "strconv"
func render(x int) string { return Itoa(x) }
`},
		{"blank", `package ordinary
import _ "strconv"
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startupStrconvTestPackage(t, tc.source)
			f := p.Files[0]
			if row, hold := nativeStartupStrconvSites(p, f, f.Imports[0]); row != nil || hold == nil || !hold.pos.IsValid() {
				t.Fatalf("unproved binding must be held at its physical position: %#v, %#v", row, hold)
			}
		})
	}
}

// An independently proved file may be diagnosed past its binding. The
// very same valid Itoa must not let an unsupported peer use of that
// physical import through, and does not certify another file's alias.
func TestNativeStartupStrconvBindingDoesNotHideLivePeer(t *testing.T) {
	p := startupStrconvTestPackage(t,
		`package ordinary
import cvs "strconv"
func number(x int) string { return cvs.Itoa(x) }
`,
		`package ordinary
import cvs "strconv"
func render(x int) string { return cvs.Itoa(x) }
func other(text string) error { _, err := cvs.Atoi(text); return err }
`)
	c := &Compiler{pkgs: map[string]*Package{p.Type.Path(): p}}
	first, second := p.Files[0], p.Files[1]
	row, hold := c.checkNativeStartupStrconvBinding(p, first, first.Imports[0], nil, nil, nil)
	if row == nil || hold != nil || row.file != first || len(row.calls) != 1 {
		t.Fatalf("the independent closed binding lost its native Itoa: %#v, %#v", row, hold)
	}
	row, hold = c.checkNativeStartupStrconvBinding(p, second, second.Imports[0], nil, nil, nil)
	if row != nil || hold == nil || !hold.pos.IsValid() ||
		hold.detail != "strconv.Atoi requires a separately checked error-carrying route" {
		t.Fatalf("a supported call hid the live peer on the same binding: %#v, %#v", row, hold)
	}
}
