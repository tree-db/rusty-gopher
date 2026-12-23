package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockExternalStringsDiscardExactConstantByteWindow(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		length       int64
		allowed      bool
	}{
		{"stock-style omitted lower bound", "\"xab\"[:2]", 2, true},
		{"raw byte width, not rune count", "\"é\\xff\"[1:3]", 2, true},
		{"omitted upper uses actual constant length", "(\"a\"+\"bcd\")[2:]", 2, true},
		{"empty boundary", "\"a\"[1:1]", 0, true},
		{"dynamic index can trap", "\"abc\"[:cursor]", 0, false},
		{"stored string is not exact at phase", "stored[:1]", 0, false},
		{"named string is not in this scope", "named(\"abc\")[:1]", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			src := "package fixture\nvar cursor int\nvar stored = \"abc\"\ntype named string\nvar observed = " + tc.source + "\n"
			file, err := parser.ParseFile(fs, "init_window.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: make(map[ast.Expr]types.TypeAndValue), Uses: make(map[*ast.Ident]types.Object)}
			cfg := types.Config{}
			pkg, err := cfg.Check("example.invalid/stock-init-window", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			init := file.Decls[3].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
			if info.Types[init].Value != nil {
				t.Fatal("string slicing must exercise nonconstant string initialization")
			}
			walk := nativeOriginalStringsInitWalk{pkg: &Package{Type: pkg, Info: info}}
			value, ok := walk.value(init, 8)
			if ok != tc.allowed || value.bytes != tc.length {
				t.Fatalf("window bytes/accepted = %d/%t; want %d/%t", value.bytes, ok, tc.length, tc.allowed)
			}
		})
	}
}
