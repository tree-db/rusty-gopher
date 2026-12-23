package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestNativeVMRootScopeSlotRequiresRealNilReservationAndSameIndex(t *testing.T) {
	const proof = "package slots\n" +
		"type code struct{}\n" +
		"type compiler struct { codes, other []*code }\n" +
		"func (c *compiler) lazy(f func() *code) func() {\n" +
		"\ti := len(c.codes)\n" +
		"\tc.codes = append(c.codes, nil)\n" +
		"\treturn func() { c.codes[i] = f() }\n" +
		"}\n"

	for _, x := range []struct {
		name, before, after string
		good                bool
	}{
		{name: "reserve then fill", good: true},
		{name: "not actual nil", before: "append(c.codes, nil)", after: "append(c.codes, &code{})"},
		{name: "later different index", before: "c.codes[i] = f()", after: "c.codes[i+1] = f()"},
		{name: "different observed header", before: "len(c.codes)", after: "len(c.other)"},
		{name: "fill different header", before: "c.codes[i] = f()", after: "c.other[i] = f()"},
		{name: "eager evaluation", before: "return func() { c.codes[i] = f() }", after: "v := f(); return func() { c.codes[i] = v }"},
	} {
		t.Run(x.name, func(t *testing.T) {
			content := proof
			if x.before != "" {
				content = strings.Replace(content, x.before, x.after, 1)
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "slots.go", content, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:       make(map[*ast.Ident]types.Object),
				Uses:       make(map[*ast.Ident]types.Object),
				Types:      make(map[ast.Expr]types.TypeAndValue),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			}
			pkg, err := new(types.Config).Check("example/slots", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := pkg.Scope().Lookup("compiler").Type().(*types.Named)
			word := pkg.Scope().Lookup("code").Type().(*types.Named)
			method := owner.Method(0)
			p := &Package{Type: pkg, Files: []*ast.File{f}, Info: info}
			got := nativeVMRootScopeLazyVector(p, method, types.NewPointer(owner), types.NewPointer(word))
			if (got != nil) != x.good {
				t.Fatalf("slot receipt = %v, want accepted = %t", got, x.good)
			}
			if got != nil && got != owner.Underlying().(*types.Struct).Field(0) {
				t.Fatal("the receipt did not keep the actual code vector field identity")
			}
		})
	}
}
