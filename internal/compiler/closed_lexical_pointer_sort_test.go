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

const closedLexicalPointerSortControl = `package p
import ("sort"; "strconv")
type factory struct {}
func (*factory) names(want bool) []string {
	type row struct{ name string; arity int }
	var xs []*row
	if want {
		xs = append(xs, &row{"b", 2})
	}
	xs = append(xs, &row{"a", 1})
	sort.Slice(xs, func(i, j int) bool {
		return xs[i].name < xs[j].name || xs[i].name == xs[j].name && xs[i].arity < xs[j].arity
	})
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = x.name + "/" + strconv.Itoa(x.arity)
	}
	return out
}
`

func TestClosedLexicalPointerSortNoEscapes(t *testing.T) {
	for _, tc := range []struct {
		name, old, new string
		qualifies      bool
	}{
		{"exact", "", "", true},
		{"callback-offset", "return xs[i].name", "return xs[i+0].name", false},
		{"another-pointer-storage-alias", "out := make", "copyOfHeader := xs; _ = copyOfHeader; out := make", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := closedLexicalPointerSortControl
			if tc.old != "" {
				src = strings.Replace(src, tc.old, tc.new, 1)
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "lexical.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := cfg.Check("example.invalid/lexical-pointer-sort", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{f}}
			c := &Compiler{pkgs: map[string]*Package{p.ImportPath: p}}
			fn := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			plan := planClosedLexicalPointerSort(c, p, fn)
			if !tc.qualifies {
				if plan != nil {
					t.Fatal("unsupported pointer/less shape received a plan")
				}
				return
			}
			if plan == nil || plan.ptrType == nil || plan.sortSite == nil || plan.sortCall == nil {
				t.Fatal("closed pointer sort scope not retained")
			}
			e := Emitter{c: c, p: p}
			pointer := types.NewPointer(plan.ptrType)
			if e.ptrElem(pointer) != nil {
				t.Fatal("lexical pointer not admitted outside its own frame")
			}
			e.ownedLexicalRecords = plan
			if e.ptrElem(pointer) != plan.ptrType {
				t.Fatal("typed pointer must keep its actual lexical record")
			}
			c.closedPackageInit = &closedPackageInitPlan{scalarInitTasks: &checkedScalarInitTasks{}}
			for n := range ast.Preorder(fn.Body) {
				if call, ok := n.(*ast.CallExpr); ok {
					if f := c.standardImportedFunc(p, call); f != nil && f.Name() == "Itoa" {
						if e.decimalItoaArg(call) != call.Args[0] || e.goOperandOrder(call).freeTrap == nil {
							t.Fatal("original arity access or order was lost")
						}
						return
					}
				}
			}
			t.Fatal("Itoa root missing")
		})
	}
}
