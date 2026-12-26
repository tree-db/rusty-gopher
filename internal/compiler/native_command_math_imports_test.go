package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
)

func TestNativeCommandMathImportRequiresEveryPhysicalUse(t *testing.T) {
	for _, row := range []struct {
		name, source string
		ok           bool
	}{
		{"owned direct and constant", `func use(v float64) float64 { return (m.Cos)(v) + m.MaxFloat64 }`, true},
		{"unowned direct", `func use(v float64) float64 { return m.Cos(v) + m.Sin(v) }`, false},
		{"unowned retained", `var held = m.Cos`, false},
		{"unowned constant", `func use() float64 { return m.Pi }`, false},
		{"dot and blank are separate policies", `func use() float64 { return 0 }`, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			fs := token.NewFileSet()
			importer := importer.Default()
			raw := "package probe\nimport m \"math\"\n" + row.source
			if strings.HasPrefix(row.name, "dot") {
				raw = strings.Replace(raw, "import m", "import _", 1)
			}
			file, err := parser.ParseFile(fs, "check.go", raw, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
			}
			const path = "example.invalid/same-math-binding"
			pkg, err := (&types.Config{Importer: importer}).Check(path, fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Files: []*ast.File{file}, Type: pkg, Info: info}
			spec := file.Imports[0]
			alias := checkedInitImport(owner, spec)
			known := func(p *Package, c *ast.CallExpr, f *types.Func) bool {
				return p == owner && alias != nil && f == alias.Imported().Scope().Lookup("Cos") &&
					!c.Ellipsis.IsValid() && len(c.Args) == 1
			}
			if inspectNativeCommandMathImport(owner, file, spec, alias, nil, known) != row.ok {
				t.Fatalf("unexpected physical binding admission: %s", row.name)
			}
			counterfeit := &ast.ImportSpec{Name: spec.Name, Path: spec.Path}
			if inspectNativeCommandMathImport(owner, file, counterfeit, alias, nil, known) ||
				inspectNativeCommandMathImport(owner, file, spec, alias, nil, nil) {
				t.Fatal("a peer binding or missing direct provider gained startup authorization")
			}
		})
	}
}

func TestNativeCommandMathStartupSelectionStaysExact(t *testing.T) {
	pin := nativeCommandMathEagerRows[0]
	const dir = "/go/sdk/src/math"
	valid := GoPackage{ImportPath: "math", Name: "math", Dir: dir, Standard: true, Goroot: true, DepOnly: true,
		GoFiles: strings.Fields(pin.goFiles), SFiles: strings.Fields(pin.assembly), Imports: strings.Fields(pin.imports)}
	if !nativeCommandMathStockSelection(pin, valid, dir) {
		t.Fatal("verified physical inventory unavailable")
	}
	bad := []func(*GoPackage){
		func(r *GoPackage) { r.Dir = "/other/math" },
		func(r *GoPackage) { r.GoFiles = r.GoFiles[1:] },
		func(r *GoPackage) { r.SFiles = append(slices.Clone(r.SFiles), "extra.s") },
		func(r *GoPackage) { r.ImportMap = map[string]string{"internal/cpu": "other"} },
		func(r *GoPackage) { r.CgoFiles = []string{"native.go"} },
		func(r *GoPackage) { r.ForTest = "math" },
	}
	for i, change := range bad {
		r := valid
		change(&r)
		if nativeCommandMathStockSelection(pin, r, dir) {
			t.Errorf("changed dependency inventory %d accepted", i)
		}
	}
}
