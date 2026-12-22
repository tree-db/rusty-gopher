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

func TestFiniteValueAnonymousRows(t *testing.T) {
	const test = `package testpkg
import "testing"
func TestCopy(t *testing.T) {
	t.Run("ordinary values", func(t *testing.T) {
		first, empty := Filled("original"), Empty[string]()
		rows := []struct {
			item Ticket[string]
			want string
		}{{first, "original"}, {empty, ""}}
		for _, row := range rows {
			if row.item.Data() != row.want {
				t.Error("wrong copied value")
			}
			row.item = empty
		}
		REMAINDER
	})
}
`
	const path = "example.com/finite_rows"
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "source", nil)
	for _, tc := range []struct {
		label, rest string
		want        bool
	}{
		{"local-row-copies", "", true},
		{"another-slice-use", "another := rows; _ = another", false},
	}{
		t.Run(tc.label, func(t *testing.T) {
			parse := func(name, src string) *ast.File {
				f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				return f
			}
			files := []*ast.File{
				parse("carrier.go", finiteValueRecordExample),
				parse("carrier_test.go", strings.Replace(test, "REMAINDER", tc.rest, 1)),
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			config := types.Config{Importer: imp, Sizes: types.SizesFor("gc", "amd64")}
			pkg, err := config.Check(path, fset, files, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: path, Name: "testpkg"}, Type: pkg, Files: files, Info: info}
			c := Compiler{fs: fset, pkgs: map[string]*Package{path: p}, genericContext: types.NewContext()}
			c.collectMutableRecords()
			c.collectFiniteValueTestRows()
			want := 0
			if tc.want {
				want = 1
			}
			if got := len(c.finiteValueTestRows); got != want {
				t.Fatalf("certified row count=%d; want %d", got, want)
			}
			if !tc.want {
				return
			}
			e := Emitter{c: &c, p: p, test: true}
			for row := range c.finiteValueTestRows {
				if code := e.anonRecord(row, files[1]); !strings.HasPrefix(code, "crate::go_records::Anon_") {
					t.Fatalf("row did not use ordinary owned anonymous record storage: %s", code)
				}
			}
			code := c.emitAnonRecords()
			for _, fragment := range []string{"#[cfg(test)]", "Clone, Debug, Default, PartialEq, Eq", "g_item: crate::", "__rg_record_g_Ticket_string"} {
				if !strings.Contains(code, fragment) {
					t.Fatalf("missing %q in frozen row ABI: %s", fragment, code)
				}
			}
		})
	}
}
