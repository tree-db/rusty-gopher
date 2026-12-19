package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestByteLoopMoveProof(t *testing.T) {
	samples := []struct {
		name, body string
		count      int
	}{
		{"escape", "for _, b := range src {if b==0 {dst=append(dst,0,255); continue};dst=append(dst,b)}", 2},
		{"alias", "old:=dst;for _, b:=range src{dst=append(dst,b)};if len(old)>0 {old[0]=3}", 1},
		{"shadow", "for _, b:=range src{if b>0{var dst []byte;dst=append(dst,b);_=dst};dst=append(dst,1)}", 1},
		{"readDst", "for _, b:=range src{dst=append(dst,dst[b])}", 0},
		{"effect", "for _,b:=range src{dst=append(dst,id(b))}", 0},
		{"addr", "p:=&dst;for _,b:=range src{dst=append(dst,b)};_=*p", 0},
		{"defer", "defer func(){_=dst}();for _,b:=range src{dst=append(dst,b)}", 0},
		{"capture", "view:=func()int{return len(dst)};for _,b:=range src{dst=append(dst,b)};_=view()", 0},
		{"wrongRange", "for _,b:=range dst{dst=append(dst,b)}", 0},
		{"otherSlot", "for _,b:=range src{dst=append(src,b)}", 0},
		{"many", "for _,b:=range src{dst=append(dst,b,1,2)}", 0},
		{"spread", "for range src{dst=append(dst,src...)}", 0},
		{"shadowValue", "for _,b:=range src{if b>0{var b byte;dst=append(dst,b)}}", 0},
		{"otherRef", "for _,b:=range src{if b>0 {dst=append(dst,byte(len(dst)))}}", 0},
		{"noLoop", "dst=append(dst,1)", 0},
		{"conditional", "for _, b:= range src { if b==1{dst=append(dst,b)} else {dst=append(dst,42)}}", 2},
	}
	var b strings.Builder
	b.WriteString("package p\nfunc id(b byte)byte{return b}\n")
	for _, s := range samples {
		fmt.Fprintf(&b, "func case_%s(dst,src []byte) []byte{%s;return dst}\n", s.name, s.body)
	}
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "cases.go", b.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	var cfg types.Config
	if _, err := cfg.Check("sample", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	for i, s := range samples {
		f := f.Decls[i+1].(*ast.FuncDecl)
		sig := info.Defs[f.Name].Type().(*types.Signature)
		e := Emitter{p: &Package{Info: info}}
		if got := len(e.planByteLoopMoves(f, sig)); got != s.count {
			t.Errorf("%s: got %d want %d", s.name, got, s.count)
		}
		e.slots = map[*types.Var]bool{sig.Params().At(0): true}
		if len(e.planByteLoopMoves(f, sig)) != 0 {
			t.Errorf("addressable slot in %s", s.name)
		}
	}
}
