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
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type zeroFieldTestImporter func(string) (*types.Package, error)

func (i zeroFieldTestImporter) Import(path string) (*types.Package, error) { return i(path) }

func checkedZeroFieldTestPackage(t *testing.T, fset *token.FileSet, path string, raw []byte, imp types.Importer) (*Package, *ast.File) {
	t.Helper()
	f, err := parser.ParseFile(fset, path+".go", raw, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Importer: imp, Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check(path, fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{Info: info, Type: pkg}, f
}

func TestZeroFieldWordMethodStockIssue50121b(t *testing.T) {
	v, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(v)) != "go version go1.26.3 linux/amd64" {
		t.Skip("requires stock Go 1.26.3 linux/amd64")
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(strings.TrimSpace(string(root)), "test", "typeparam", "issue50121b.dir")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("requires unchanged official source tree")
	}
	pins := []struct{ stem, sha string }{
		{"a", "3935b6ae0c9dddd161b780e2eeb44ae7e75d1f66f01ebe19e97927d14b1ec888"},
		{"b", "a2a8e0bd08dbc2c713379a306366facf77c3d9ce7a885df06a989796536f1ded"},
		{"c", "f1eae332d6c97122996e3e53cb0fda165a0bab98362764d7de8347cbb4cf4657"},
		{"d", "fc3b28fbc6b5238e5c786310953652c19bd1c6c12b1ec04099314d583313471f"},
		{"main", "30488a7810417dc0b992507695501174565950a1ee8787b5817a56529b300669"},
	}
	fset := token.NewFileSet()
	pkgs := map[string]*types.Package{}
	std := importer.ForCompiler(fset, "source", nil)
	imp := zeroFieldTestImporter(func(path string) (*types.Package, error) {
		if path == "fmt" {
			return std.Import(path)
		}
		if p := pkgs[path]; p != nil {
			return p, nil
		}
		return nil, fmt.Errorf("unrecognized test import %s", path)
	})
	var plan *zeroFieldWordMethod
	edges := 0
	for _, x := range pins {
		raw, err := os.ReadFile(filepath.Join(dir, x.stem+".go"))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.sha {
			t.Fatalf("unexpected stock source %s: %v", x.stem, err)
		}
		p, f := checkedZeroFieldTestPackage(t, fset, "test/"+x.stem, raw, imp)
		pkgs["./"+x.stem] = p.Type
		if x.stem == "a" {
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok {
					plan = planZeroFieldWordMethod(p, fn)
				}
			}
			if plan == nil || plan.value.ExactString() != "42" {
				t.Fatal("did not prove the imported owner method")
			}
		}
		for _, sel := range p.Info.Selections {
			if concrete, ok := plan.bind(sel); ok {
				edges++
				if x.stem != "c" || !types.Identical(concrete, types.Typ[types.Int]) {
					t.Fatalf("unexpected bound receiver in %s: %v", x.stem, concrete)
				}
			}
		}
	}
	if edges != 1 {
		t.Fatalf("wanted exactly one closed method selection; got %d", edges)
	}
}

func TestZeroFieldWordMethodControls(t *testing.T) {
	for _, trial := range []struct {
		name, record, receiver, body, call string
		plan, bind                         bool
	}{
		{"accepted", "struct{}", "B[T]", "return T(42)", "B[int8]{}.M()", true, true},
		{"zero", "struct{}", "B[T]", "var zero T; return zero", "B[int8]{}.M()", true, true},
		{"different", "struct{}", "B[T]", "var zero T; return zero + 1", "B[int8]{}.M()", false, false},
		{"pointer", "struct{}", "*B[T]", "return T(42)", "(&B[int8]{}).M()", false, false},
		{"state", "struct{ x int }", "B[T]", "return T(42)", "B[int8]{}.M()", false, false},
		{"effect", "struct{}", "B[T]", "println(1); return T(42)", "B[int8]{}.M()", false, false},
		{"expression", "struct{}", "B[T]", "return T(len([1]int{}))", "B[int8]{}.M()", false, false},
		{"named", "struct{}", "B[T]", "return T(42)", "B[Named]{}.M()", true, false},
		{"methodExpression", "struct{}", "B[T]", "return T(42)", "B[int8].M(B[int8]{})", true, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			raw := "package proof; type Named int8; type B[T ~int8] " + trial.record +
				"; func (b " + trial.receiver + ") M() T { " + trial.body + " }; func run() { _ = " + trial.call + " }"
			p, f := checkedZeroFieldTestPackage(t, token.NewFileSet(), "proof", []byte(raw), nil)
			plan := planZeroFieldWordMethod(p, f.Decls[2].(*ast.FuncDecl))
			if (plan != nil) != trial.plan {
				t.Fatalf("planner acceptance = %v; want %v", plan != nil, trial.plan)
			}
			if plan != nil {
				bound := false
				for _, sel := range p.Info.Selections {
					_, ok := plan.bind(sel)
					bound = bound || ok
				}
				if bound != trial.bind {
					t.Fatalf("binder acceptance = %v; want %v", bound, trial.bind)
				}
			}
		})
	}
}

func TestZeroFieldWordMethodNativeEmission(t *testing.T) {
	fs := token.NewFileSet()
	raw := []byte("package proof; type B[T ~int8] struct{}; func (b B[T]) M() T { return T(39) }; var Shared = B[int8]{}; func run() int8 { return Shared.M() }")
	p, f := checkedZeroFieldTestPackage(t, fs, "proof", raw, nil)
	p.GoPackage.ImportPath = "proof"
	p.Files = []*ast.File{f}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{"proof": p}, officialRundir: true}
	c.collectZeroFieldWordMethods()
	c.collectRecords()
	c.collectZeroFieldWordGlobals()
	e := Emitter{c: c, p: p}
	method := f.Decls[1].(*ast.FuncDecl)
	fn := p.Info.Defs[method.Name].(*types.Func)
	plan := c.zeroFieldWordMethods[fn.Origin()]
	if plan == nil {
		t.Fatal("missing method plan for synthetic closed graph")
	}
	impl := e.emitZeroFieldWordMethod(method, plan)
	if !strings.Contains(impl, "impl crate::") || !strings.Contains(impl, "fn "+name("M")+"(self) -> i8") ||
		!strings.Contains(impl, "39i8") {
		t.Fatalf("missing real concrete Rust receiver or value: %s", impl)
	}
	global := f.Decls[2].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
	globalRust, _, _ := e.globalDecl(global, false)
	if !strings.Contains(globalRust, "std::thread_local!") || !strings.Contains(globalRust, "_g_rec_") {
		t.Fatalf("missing concrete global storage: %s", globalRust)
	}
	call := f.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	sel := call.Fun.(*ast.SelectorExpr)
	emitted := e.zeroFieldWordCall(call, sel, p.Info.Selections[sel])
	if !strings.Contains(emitted, ".with(") || !strings.HasSuffix(emitted, "."+name("M")+"()") {
		t.Fatalf("receiver construction or method call erased: %s", emitted)
	}
}
