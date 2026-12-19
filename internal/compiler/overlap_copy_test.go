package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestByteFieldCopyDestination(t *testing.T) {
	const code = `package p
type Octet byte
type Alias = byte
type Named []byte
type S struct{ bytes []byte; al []Alias; fixed [8]byte; ints []int; oct []Octet; named Named }
func f(s *S, p []byte, i []int, o []Octet) {
    copy(s.bytes,p); copy((s.bytes)[1:],p); copy(s.bytes[1:2:3],p); copy(s.al,p)
    copy(s.fixed[:],p); copy(s.ints,i); copy(s.oct,o); copy(s.named,p); copy(p,s.bytes); copy(p[:],s.bytes)
}`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "p.go", code, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{}
	pkg, err := conf.Check("p", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	e := Emitter{p: &Package{Info: info, Type: pkg}}
	var seen int
	ast.Inspect(f, func(x ast.Node) bool {
		c, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		got := e.byteFieldCopyDestination(c.Args[0])
		if want := seen < 4; got != want {
			t.Errorf("case %d: got %v want %v", seen, got, want)
		}
		seen++
		return true
	})
	if seen != 10 {
		t.Fatalf("got %d copy sites", seen)
	}
}
