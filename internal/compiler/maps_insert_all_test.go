package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestMapsInsertAllDirectPlans(t *testing.T) {
	const prefix = `package example
import standard "maps"
type Named map[string]int
func run(dst, src map[string]int, named Named) {
`
	for _, tc := range []struct {
		name, body string
		planned    int
		same       bool
	}{
		{"different_headers", "standard.Insert(dst, standard.All(src))", 1, false},
		{"same_header", "standard.Insert[map[string]int,string,int](dst, standard.All[map[string]int,string,int](dst))", 1, true},
		{"stored_sequence", "seq := standard.All(src); standard.Insert(dst, seq)", 0, false},
		{"named_map", "standard.Insert(dst, standard.All(named))", 0, false},
		{"local_wrapper", "forward := func() { standard.Insert(dst, standard.All(src)) }; forward()", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			f, err := parser.ParseFile(fs, tc.name+".go", prefix+tc.body+"\n}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Types:     map[ast.Expr]types.TypeAndValue{},
				Instances: map[*ast.Ident]types.Instance{},
			}
			pkg, err := cfg.Check("example.invalid/insert-all-admission", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
			c.collectMapsInsertAll()
			if len(c.mapsInsertAllCalls) != tc.planned || c.mapConsumerGraph() != (tc.planned != 0) {
				t.Fatalf("planned = %d, order graph = %v; want %d", len(c.mapsInsertAllCalls), c.mapConsumerGraph(), tc.planned)
			}
			for call, plan := range c.mapsInsertAllCalls {
				producer := ast.Unparen(call.Args[1]).(*ast.CallExpr)
				if plan.insert == nil || plan.all == nil || plan.source != producer.Args[0] ||
					(plan.src == plan.dst) != tc.same {
					t.Fatal("plan lost its exact typed call or header dependency")
				}
			}
		})
	}
}

func TestMapsInsertAllExampleCaptureType(t *testing.T) {
	const source = `package example
import ("fmt"; "maps")
type Label string
func (l Label) String() string { return "custom" }
func selected(dst, src map[string]int) {
	maps.Insert(dst, maps.All(src))
	fmt.Println("prefix", dst)
	fmt.Println(Label("prefix"), dst)
	fmt.Println("prefix", src)
}
`
	fs := token.NewFileSet()
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	f, err := parser.ParseFile(fs, "capture_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:      map[*ast.Ident]types.Object{},
		Uses:      map[*ast.Ident]types.Object{},
		Types:     map[ast.Expr]types.TypeAndValue{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	pkg, err := cfg.Check("example.invalid/insert-all-capture", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	selected := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	fn := info.Defs[selected.Name].(*types.Func)
	c := &Compiler{
		fs:                     fs,
		pkgs:                   map[string]*Package{pkg.Path(): p},
		stdoutExampleSelection: true,
		standardFmtErrors:      true,
		testExamples:           map[*types.Func]testExample{fn: {}},
	}
	c.collectMapsInsertAll()
	call := selected.Body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
	if len(c.mapsInsertAllCalls) != 1 || len(c.mapsInsertAllExamplePrints) != 1 || !c.mapsInsertAllExamplePrints[call] {
		t.Fatal("capture must belong only to the builtin string prefix and planned destination")
	}
}
