package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestFixedStableUniqueRequiresExactTypedBody(t *testing.T) {
	const source = `package scan
func Keep[T comparable](input []T) []T {
	out := make([]T, 0, 8)
outer:
	for _, value := range input {
		for _, seen := range out {
			if value == seen {
				continue outer
			}
		}
		out = append(out, value)
	}
	return out
}
`
	for _, tc := range []struct {
		name, old, replacement string
	}{
		{name: "supported scan"},
		{name: "break exits the outer loop", old: "continue outer", replacement: "break outer"},
		{name: "inequality skips different values", old: "value == seen", replacement: "value != seen"},
		{name: "inner loop scans the input", old: "range out", replacement: "range input"},
		{name: "append changes the value", old: "append(out, value)", replacement: "append(out, input[0])"},
		{name: "return changes the output", old: "return out", replacement: "return input"},
		{name: "make starts with an element", old: "make([]T, 0, 8)", replacement: "make([]T, 1, 8)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := source
			if tc.old != "" {
				if strings.Count(source, tc.old) != 1 {
					t.Fatalf("expected one mutation target %q", tc.old)
				}
				input = strings.Replace(source, tc.old, tc.replacement, 1)
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "scan.go", input, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{},
				Defs:  map[*ast.Ident]types.Object{},
				Uses:  map[*ast.Ident]types.Object{},
			}
			pkg, err := (&types.Config{}).Check("scan", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatalf("control must be valid Go: %v", err)
			}
			plan := proveFixedStableUnique(&Package{Type: pkg, Info: info}, f.Decls[0].(*ast.FuncDecl))
			if tc.old == "" {
				if plan == nil || plan.capacity != 8 {
					t.Fatalf("expected a capacity-8 stable scan, got %#v", plan)
				}
			} else if plan != nil {
				t.Fatalf("accepted a semantically different declaration: %#v", plan)
			}
		})
	}
}
