package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type closedRecordFieldTestImporter func(string) (*types.Package, error)

func (f closedRecordFieldTestImporter) Import(path string) (*types.Package, error) {
	return f(path)
}

func TestClosedRecordFieldReads(t *testing.T) {
	const declarations = `package policy
type Row struct { N int; Text string }
var Schedule = []Row{{3, "first"}, {7, "last"}}
var Other = []Row{{11, "other"}}
`
	const observations = `package policy
func last() int { return Schedule[len(Schedule)-1].N + 1 }
func first() string { return Schedule[0].Text }
func total() int {
	n := 0
	for _, row := range Schedule { n += row.N }
	return n
}
func shadow() int {
	Schedule := []Row{{1, "local"}}
	Schedule[0].N++
	return Schedule[0].N
}
`
	for _, tc := range []struct {
		name, extra string
		metadata    string
		want        bool
	}{
		{name: "closed read and copied rows", want: true},
		{name: "header escape", extra: "func header() []Row { return Schedule }"},
		{name: "row address", extra: "func row() *Row { return &Schedule[0] }"},
		{name: "foreign package's Go field use", metadata: "external"},
		{name: "call inside the index", extra: "func index() int { return 0 }; func at() int { return Schedule[index()].N }"},
		{name: "field write", extra: "func update() { Schedule[0].N = 5 }"},
		{name: "ordinary call consumes field", extra: "func id(n int) int { return n }; func another() int { return id(Schedule[0].N) }"},
		{name: "header replacement", extra: "func reset() { Schedule = Other }"},
		{name: "other binding in len", metadata: "other"},
		{name: "empty initializer", metadata: "empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			var files []*ast.File
			for i, source := range []string{declarations, observations + tc.extra + "\n"} {
				f, err := parser.ParseFile(fset, []string{"declaration.go", "usage.go"}[i], source, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, f)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			pkg, err := (&types.Config{}).Check("example.invalid/policy", fset, files, info)
			if err != nil {
				t.Fatal(err)
			}
			v := pkg.Scope().Lookup("Schedule").(*types.Var)
			switch tc.metadata {
			case "other":
				// Vary the proven use, not the original program's execution.
				ast.Inspect(files[1], func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 1 {
						if id, ok := call.Args[0].(*ast.Ident); ok && info.Uses[id] == v {
							info.Uses[id] = pkg.Scope().Lookup("Other")
						}
					}
					return true
				})
			case "empty":
				spec := files[0].Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
				spec.Values[0].(*ast.CompositeLit).Elts = nil
			}
			p := &Package{Type: pkg, Info: info, Files: files}
			c := &Compiler{fs: fset, pkgs: map[string]*Package{pkg.Path(): p}}
			if tc.metadata == "external" {
				f, err := parser.ParseFile(fset, "policy_test.go", `package policy_test
import "example.invalid/policy"
func testMessage() int { return policy.Schedule[0].N }
`, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				ext := &types.Info{
					Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
					Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				}
				config := &types.Config{Importer: closedRecordFieldTestImporter(func(path string) (*types.Package, error) {
					if path != pkg.Path() {
						t.Fatalf("unexpected Go import %q", path)
					}
					return pkg, nil
				})}
				extPkg, err := config.Check("example.invalid/policy_test", fset, []*ast.File{f}, ext)
				if err != nil {
					t.Fatal(err)
				}
				c.pkgs[extPkg.Path()] = &Package{Type: extPkg, Info: ext, Files: []*ast.File{f}}
			}
			c.collectLiveRecordTables()
			c.collectClosedRecordFieldReads()
			if got := c.closedRecordFieldTables[v]; got != tc.want {
				t.Fatalf("admission = %v, want %v", got, tc.want)
			}
			rows := map[string]int64{}
			for field, result := range c.closedRecordFieldReads {
				if result.table != v {
					t.Fatal("unrelated table admitted")
				}
				rows[field.Sel.Name] = result.index
			}
			if tc.want {
				if len(rows) != 2 || rows["N"] != 1 || rows["Text"] != 0 {
					t.Fatalf("unexpected admitted fields: %v", rows)
				}
			} else if len(rows) != 0 {
				t.Fatalf("partial table proof leaked: %v", rows)
			}
		})
	}
}
