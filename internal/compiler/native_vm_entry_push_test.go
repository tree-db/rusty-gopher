package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestNativeVMEntryPushRequiresTheOriginalReplayOrder(t *testing.T) {
	const original = `package sample
type code struct{ codes, info []int }
type env struct{ stack *int; codes, info []int }
type iter interface { Next() (any,bool) }
func (env *env) push(v any) {}
func (env *env) debugCodes() {}
func (env *env) Next() (any,bool) { return nil, false }
func (env *env) execute(bc *code, v any, vars ...any) iter {
	env.codes = bc.codes
	env.info = bc.info
	env.push(v)
	for i:=len(vars)-1; i>=0; i-- { env.push(vars[i]) }
	env.debugCodes()
	return env
}
`
	for _, tt := range []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{"same", "", "", true},
		{"constant argument address", "vars[i]", "vars[0]", false},
		{"forward update", "i--", "i++", false},
		{"first payload not seed", "env.push(v)", "env.push(nil)", false},
		{"argument before seed", "env.push(v)\n\tfor i:=len(vars)-1; i>=0; i-- { env.push(vars[i]) }",
			"for i:=len(vars)-1; i>=0; i-- { env.push(vars[i]) }\n\tenv.push(v)", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := original
			if tt.old != "" {
				if strings.Count(src, tt.old) != 1 {
					t.Fatal("lost exact test mutation")
				}
				src = strings.Replace(src, tt.old, tt.new, 1)
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "entry.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			tc := &types.Config{}
			pkg, err := tc.Check("sample", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			env := pkg.Scope().Lookup("env").Type().(*types.Named)
			stack := env.Underlying().(*types.Struct).Field(0)
			m := types.NewMethodSet(types.NewPointer(env))
			push := m.Lookup(pkg, "push").Obj().(*types.Func)
			debug := m.Lookup(pkg, "debugCodes").Obj().(*types.Func)
			start := m.Lookup(pkg, "execute").Obj().(*types.Func)
			got := prepareNativeVMEntryPushSource(&Package{Files: []*ast.File{f}, Info: info, Type: pkg}, start, push, debug, stack)
			if (got != nil) != tt.want {
				t.Fatalf("entry pushes admitted %t, want %t", got != nil, tt.want)
			}
			if got != nil && (got.first == got.arg || got.firstX == got.argX) {
				t.Fatal("lost separate physical seed and argument sites")
			}
		})
	}
}
