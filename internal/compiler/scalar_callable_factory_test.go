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
