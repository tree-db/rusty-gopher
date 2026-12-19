package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivateRuneReadBorrowBoundary(t *testing.T) {
	const src = `package check
 var Global int
 func side(i int)int{return i}
 func direct(s string,i int)rune{x:=[]rune(s); return x[i]}
 func offset(s string,i int)rune{x:=[]rune(s); return x[i-1]}
 func captured(s string,i int)rune{x:=[]rune(s); f:=func()rune{return x[i]};return f()}
 func invoked(s string,i int)rune{x:=[]rune(s);return x[side(i)]}
 func global(s string)rune{x:=[]rune(s);return x[Global]}
 func dynamic(s string,i,j int)rune{x:=[]rune(s);return x[i-j]}
 func alias(s string,i int)rune{x:=[]rune(s);y:=x; return y[i]}
 func indexpanic(s string,i int)rune{x:=[]rune(s); return x[i-999]}
 func escapes(s string,i int)([]rune,rune){x:=[]rune(s);return x,x[i]}`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "input.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	var cfg types.Config
	p, err := cfg.Check("sample", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"direct": true, "offset": true, "alias": true, "indexpanic": true}
	for _, a := range f.Decls {
		fn, ok := a.(*ast.FuncDecl)
		if !ok || fn.Name.Name == "side" {
			continue
		}
		c := &Compiler{}
		c.collectLocalRuneBody(&Package{Info: info, Type: p}, fn.Body)
		if got := len(c.localRuneIndexReads); got > 1 || (got == 1) != want[fn.Name.Name] {
			t.Errorf("%s: %d eligible sites", fn.Name.Name, got)
		}
	}
}
