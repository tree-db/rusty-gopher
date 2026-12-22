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

func TestClosedExampleBufferedStdoutPlan(t *testing.T) {
	const body = `package probe_test
import ( "bufio"; "fmt"; "os" )
func Example_buffered() {
	w := bufio.NewWriter(os.Stdout)
	msg := "é猫"
	n, err := fmt.Fprint(w, msg)
	pending := w.Buffered()
	fmt.Println("before", n, err == nil, pending)
	flushErr := w.Flush()
	fmt.Println("|", flushErr == nil)
}
`
	for _, tc := range []struct {
		name, old, replacement string
		want                   bool
	}{
		{"ordinary owned local", "", "", true},
		{"another ordinary literal", "msg)", "\"hello\")", true},
		{"different endpoint", "os.Stdout", "os.Stderr", false},
		{"live writer alias", "flushErr := w.Flush()", "alias := w; flushErr := alias.Flush()", false},
		{"no flush", "flushErr := w.Flush()", "var flushErr error", false},
		{"another value shape", "Fprint(w, msg)", "Fprint(w, len(msg))", false},
		{"writer method value", "flushErr := w.Flush()", "flush := w.Flush; flushErr := flush()", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := body
			if tc.old != "" {
				source = strings.Replace(source, tc.old, tc.replacement, 1)
			}
			if tc.name == "another ordinary literal" {
				source = strings.Replace(source, "msg := \"é猫\"\n", "", 1)
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "example_test.go", source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.test/buffered-example", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Info: info, Type: pkg, Files: []*ast.File{f}}
			e := Emitter{c: &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}, p: p}
			decl := f.Decls[1].(*ast.FuncDecl)
			sink, prints := e.planExampleBufferedStdout(decl.Body)
			if (sink != nil) != tc.want {
				t.Fatalf("planned=%v, wanted %v", sink != nil, tc.want)
			}
			if tc.want && len(prints) != 1 {
				t.Fatalf("expected one exact stock fmt.Fprint site: %d", len(prints))
			}
		})
	}
}
