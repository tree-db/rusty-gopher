package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPlainBinary64MapBoundary(t *testing.T) {
	fs := token.NewFileSet()
	const source = `package sample
type Named map[float64]int
type Key float64
type Value int
var plain map[float64]int
var text map[float64]string
var named Named
var key map[Key]int
var value map[float64]Value
var nested map[float64]map[string]int
var single map[float32]int
`
	f, err := parser.ParseFile(fs, "typed.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("example.invalid/sample", fs, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name string
		want bool
	}{
		{"plain", true}, {"text", true}, {"named", false}, {"key", false},
		{"value", false}, {"nested", false}, {"single", false},
	} {
		decl := pkg.Scope().Lookup(row.name)
		if decl == nil || (plainBinary64Map(decl.Type()) != nil) != row.want {
			t.Errorf("%s should have binary64 map storage: %t", row.name, row.want)
		}
	}
}
