package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestPureByteCursorRecognizesOnlyReadOnlyLocalWork(t *testing.T) {
	const base = "package p; var glob byte; func touch(b []byte) { b[0]++ }; "
	const loop = "for ; len(b)>=2; b=b[2:] { SUM }; return h"
	rows := []struct {
		label, body string
		want        bool
	}{
		{"numeric", "h+=uint32(b[1])", true},
		{"backing-write", "b[0]=2; h+=uint32(b[1])", false},
		{"alias", "a:=b; h+=uint32(a[1])", false},
		{"callback", "touch(b); h+=uint32(b[1])", false},
		{"capacity", "h+=uint32(cap(b))+uint32(b[1])", false},
		{"nil", "if b==nil { return 1 }; h+=uint32(b[1])", false},
		{"global", "h+=uint32(glob)+uint32(b[1])", false},
		{"nonconstant index", "i:=1; h+=uint32(b[i])", false},
		{"closure", "f:=func()byte{return b[0]};h+=uint32(f())", false},
		{"pointer", "a:=&b[1]; h+=uint32(*a)", false},
		{"shadow", "{b:=1;h+=uint32(b)};h+=uint32(b[1])", false},
		{"other-window", "b=b[:1]; h+=uint32(b[0])", false},
		{"defer", "defer touch(b); h+=uint32(b[1])", false},
		{"outer incremental", "glob++;h+=uint32(b[1])", false},
	}
	for _, r := range rows {
		t.Run(r.label, func(t *testing.T) {
			fset := token.NewFileSet()
			tree, err := parser.ParseFile(fset, "f.go", base+"func Fold(b []byte)uint32{var h uint32;"+strings.Replace(loop, "SUM", r.body, 1)+"}", 0)
			if err != nil {
				t.Fatal(err)
			}
			i := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			conf := types.Config{}
			p, err := conf.Check("p", fset, []*ast.File{tree}, i)
			if err != nil {
				t.Fatal(err)
			}
			f := tree.Decls[len(tree.Decls)-1].(*ast.FuncDecl)
			e := Emitter{p: &Package{Type: p, Info: i}}
			result := e.planPureByteCursor(f, i.Defs[f.Name].Type().(*types.Signature))
			if (result != nil) != r.want {
				t.Fatalf("plan present=%t, want %t", result != nil, r.want)
			}
		})
	}
}
