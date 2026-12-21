package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// These are legal ordinary Go bodies used only for compiler planning. The
// fixtures are never built as commands, translated to Rust, or executed.
func TestBuilderFanoutAdmissionBoundaries(t *testing.T) {
	const head = "" +
		"package fanout\n" +
		"import (stream \"io\"; text \"strings\")\n" +
		"func observe(b *text.Builder) { _ = b.String() }\n" +
		"func example() {\n" +
		"    var first, second text.Builder\n" +
		"    r := text.NewReader(\"ordinary bytes\")\n" +
		"    w := stream.MultiWriter(&first, &second, &first)\n"
	const tail = "" +
		"    _, _ = r.Read(make([]byte, 1))\n" +
		"    _, _ = stream.Copy(w, r)\n" +
		"    _, _ = w.Write([]byte(\"suffix\"))\n" +
		"    _ = first.String()\n" +
		"    _ = second.String()\n" +
		"}\n"

	stock := importer.Default()
	for _, tc := range []struct {
		name, extra string
		want        bool
	}{
		{"ordinary direct calls", "", true},
		{"unrelated shadowed names", "{ w, r := \"shadow\", \"names\"; _, _ = w, r }\n", true},
		{"reader rebind", "r = text.NewReader(\"another ordinary reader\")\n", false},
		{"writer rebind", "var other text.Builder; var replacement stream.Writer = &other; w = replacement\n", false},
		{"builder address outside constructor", "observe(&first)\n", false},
		{"bound writer method value", "write := w.Write; _ = write\n", false},
		{"bound reader method value", "read := r.Read; _ = read\n", false},
		{"bound builder method value", "read := first.String; _ = read\n", false},
		{"deferred copy", "defer stream.Copy(w, r)\n", false},
		{"copy in nested function", "func() { _, _ = stream.Copy(w, r) }()\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "fanout.go", head+tc.extra+tail, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal("admission fixture must parse as Go")
			}
			info := &types.Info{
				Types:      make(map[ast.Expr]types.TypeAndValue),
				Defs:       make(map[*ast.Ident]types.Object),
				Uses:       make(map[*ast.Ident]types.Object),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			}
			files := []*ast.File{file}
			cfg := types.Config{Importer: stock}
			typ, err := cfg.Check("example.invalid/fanout", fs, files, info)
			if err != nil {
				t.Fatal("admission fixture must type check with stock io and strings")
			}
			p := &Package{GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()}, Type: typ, Info: info, Files: files}
			c := &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{typ.Path(): p}}
			e := Emitter{c: c, p: p}
			var copies []*ast.CallExpr
			ast.Inspect(file, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok && e.fanoutStockCall(call, "io", "Copy") {
					copies = append(copies, call)
				}
				return true
			})
			if len(copies) == 0 {
				t.Fatal("fixture has no exact stock Copy call to classify")
			}

			c.collectBuilderFanouts()
			if !tc.want {
				if len(c.builderFanoutDecls) != 0 || len(c.builderFanoutCopies) != 0 {
					t.Fatal("out-of-profile graph acquired a concrete fan-out plan")
				}
				for _, call := range copies {
					if e.emitBuilderFanoutCopy(call) != "" {
						t.Fatal("unplanned copy shadowed the existing dispatch fallback")
					}
				}
				return
			}
			if len(c.builderFanoutDecls) != 1 || len(c.builderFanoutCopies) != 1 || len(copies) != 1 {
				t.Fatalf("want one direct plan; got %d declaration plans, %d copy plans, %d stock copies",
					len(c.builderFanoutDecls), len(c.builderFanoutCopies), len(copies))
			}
			plan := c.builderFanoutCopies[copies[0]]
			if plan == nil || len(plan.builders) != 3 || plan.builders[0] != plan.builders[2] ||
				plan.builders[0] == plan.builders[1] {
				t.Fatal("direct plan did not retain the ordered duplicate sink's typed binding")
			}
			for _, declaration := range c.builderFanoutDecls {
				if declaration != plan {
					t.Fatal("declaration and Copy did not share the same complete plan")
				}
			}
		})
	}
}
