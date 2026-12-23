package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryRetainedArityKeepsInnerNilAndOriginalArgumentOrder(t *testing.T) {
	const src = `package ordinary
type entry struct { mask int; iterate bool; cb func(any,[]any) any }
func one(f func(any) any) entry {
	return entry{1,false,func(v any,_ []any)any{return f(v)}}
}
func two(f func(any,any) any) entry {
	return entry{2,false,func(v any,a []any)any{return f(v,a[0])}}
}
func first(v any) any { return v }
func next(_,v any) any { return v }
func build() []entry { return []entry{one(nil),one(first),two(next)} }
`
	plan := func(src string) *ordinaryRetainedArity {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "factory.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Types:      map[ast.Expr]types.TypeAndValue{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		pkg, err := (&types.Config{}).Check("example.invalid/factory", fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
		n := pkg.Scope().Lookup("entry").Type().(*types.Named)
		return prepareOrdinaryRetainedArity(p, n, n.Underlying().(*types.Struct).Field(2), &ordinaryRetainedArityExtra{})
	}
	q := plan(src)
	if q == nil || q.raw[1] == nil || q.raw[2] == nil || len(q.outer) != 2 || len(q.invokes) != 2 || len(q.values) != 3 || len(q.leaves) != 0 {
		t.Fatalf("expected nonnil retained factories with three exact static or nil input sites: %#v", q)
	}
	nilSites := 0
	for x, n := range q.values {
		if id, _ := x.(*ast.Ident); id != nil && id.Name == "nil" {
			nilSites++
			if n != 1 {
				t.Fatal("nil input must have its original one-operand callable type")
			}
		}
	}
	if nilSites != 1 {
		t.Fatalf("want one original nil input, got %d", nilSites)
	}
	if len(q.statics) != 2 {
		t.Fatalf("want exactly two owned static leaves, got %d", len(q.statics))
	}
	for f, n := range q.statics {
		if f.Name() == "next" && (n != 2 || f.Type().(*types.Signature).Params().At(0).Name() != "_") {
			t.Fatal("the two-operand leaf still receives the discarded first input")
		}
	}
	for _, changed := range []string{
		strings.Replace(src, "return f(v,a[0])", "return f(a[0],v)", 1),
		strings.Replace(src, "entry{2,false", "entry{1,false", 1),
		strings.Replace(src, "two(next)", "two(func(_,v any)any{return v})", 1),
		src + "\nvar _ = two\n",
		strings.ReplaceAll(src, "two(", "External("),
	} {
		if plan(changed) != nil {
			t.Fatal("unrelated arity, swapped argument or unproved callback escaped the all-use check")
		}
	}
}
