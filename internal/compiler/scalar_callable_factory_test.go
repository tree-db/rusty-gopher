package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestScalarCallableFactoryCheckedOrdinaryStages(t *testing.T) {
	fset := token.NewFileSet()
	const source = `package sample
func step() int { return 41 }
func nested[T any]() func() func() int {
 return func() func() int { return func() int { return step() } }
}
func text[T any]() func() string { return func() string { return "雨" } }
func deep[T any]() func() func() func() bool {
 return func() func() func() bool {
  return func() func() bool { return func() bool { return true } }
 }
}
func exercise() {
 _ = (nested[int]())()()
 _ = nested[string]()()()
 _ = text[bool]()()
 _ = deep[uint32]()()()()
}
`
	file, err := parser.ParseFile(fset, "ordinary.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
	}
	pkg, err := new(types.Config).Check("ordinary", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info}
	factories := map[*types.Func]*scalarCallableFactory{}
	wantSteps := map[string]int{"nested": 2, "text": 1, "deep": 3}
	var caller *ast.BlockStmt
	for _, raw := range file.Decls {
		decl := raw.(*ast.FuncDecl)
		if decl.Name.Name == "exercise" {
			caller = decl.Body
		}
		if want := wantSteps[decl.Name.Name]; want != 0 {
			fn := info.Defs[decl.Name].(*types.Func)
			got := scalarCallableFactoryDecl(p, decl, fn.Type().(*types.Signature))
			if got == nil || got.stages != want {
				t.Fatalf("%s has factory plan %+v, want %d complete stages", fn.Name(), got, want)
			}
			factories[fn] = got
		}
	}
	if caller == nil {
		t.Fatal("missing caller")
	}
	uses := &scalarCallableUses{next: map[*ast.CallExpr]*ast.CallExpr{}, scheduled: map[*ast.CallExpr]bool{}}
	calls := 0
	ast.Inspect(caller, func(n ast.Node) bool {
		uses.observe(n)
		if call, ok := n.(*ast.CallExpr); ok {
			id := genericCallee(call.Fun)
			fn, _ := info.Uses[id].(*types.Func)
			if factory := factories[fn]; factory != nil {
				if !uses.complete(info, call, factory) {
					t.Errorf("uncertified complete ordinary call of %s", fn.Name())
				}
				calls++
			}
		}
		return true
	})
	if len(factories) != 3 || calls != 4 {
		t.Fatalf("certified %d factories and %d calls, want 3 and 4", len(factories), calls)
	}
}

func TestScalarCallableOrderAdmittedGraph(t *testing.T) {
	const prefix = `package ordinary
func step() int { return 41 }
func factory[T any]() func() func() int {
	return func() func() int { return func() int { return step() } }
}
`
	cases := []struct {
		name   string
		tail   string
		active bool
	}{
		{"unused template", `func bridge() int { return step() + 1 }
func exercise() int { return bridge() + 2 }
`, false},
		{"admitted call through ordinary helper", `func bridge() int { return factory[int]()()() + 1 }
func exercise() int { return bridge() + 2 }
`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "ordinary.go", prefix+tc.tail, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
			}
			pkg, err := new(types.Config).Check("ordinary", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{
				GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
				Type: pkg, Info: info, Files: []*ast.File{f},
			}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
			c.collectGenericCalls()
			if c.scalarCallableFactoryOrder != tc.active {
				t.Fatalf("callable order guard active = %t, want %t", c.scalarCallableFactoryOrder, tc.active)
			}
			if (len(c.genericCalls) != 0) != tc.active {
				t.Fatalf("collected %d generic calls, active = %t", len(c.genericCalls), tc.active)
			}
			e := Emitter{c: c, p: p}
			checkCall := func(where string, call *ast.CallExpr) {
				t.Helper()
				lexical, effect := e.orderCallKind(call)
				if !lexical || !effect {
					t.Fatalf("%s isn't an ordered invocation with effects: %t, %t", where, lexical, effect)
				}
				got := e.goOperandOrder(call)
				if !got.call || got.unorderedEffect || got.trap != nil {
					t.Fatalf("%s isn't a normal call operand: %+v", where, got)
				}
			}
			for _, raw := range f.Decls {
				fn := raw.(*ast.FuncDecl)
				if fn.Name.Name == "factory" {
					if g := c.genericDecls[fn]; g == nil || g.callableFactory == nil {
						t.Fatal("missing typed template")
					} else {
						checkCall("factory's ordinary terminal function", g.callableFactory.leaf.(*ast.CallExpr))
					}
				}
				if fn.Name.Name == "bridge" || fn.Name.Name == "exercise" {
					expr := fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
					checkCall(fn.Name.Name, expr.X.(*ast.CallExpr))
					// A call plus an ordinary scalar is by itself safe;
					// the check must allow both the direct chain wrapper
					// and a caller that only sees an ordinary helper.
					e.checkMapOrder(fn.Body)
				}
			}
		})
	}
}
