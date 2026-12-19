package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"testing"
)

func TestFreshConstantStringByteAppendProof(t *testing.T) {
	code := `package p
type Bytes []byte
const small = "a\x00\xff"
const tooBig = ` + strconv.Quote(strings.Repeat("m", 257)) + `
func cases(s []byte, live byte, effect func() byte) {
	_ = append([]byte(small), 0, byte(128), 255)
	_ = append([]byte(""), 1)
	_ = append(s, 0)
	_ = append([]byte("k"), live)
	_ = append([]byte("k"), effect())
	_ = append([]byte("k"), []byte{1}...)
	_ = append([]byte(nil), s...)
	_ = append(Bytes("k"), 0)
	_ = append([]byte(tooBig), 0)
	_ = append([]byte(""), ` + strings.Repeat("0,", 17) + `)
	f := func(append func([]byte, byte) []byte) { _ = append([]byte(""), 0) }
	_ = f
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "p_test.go", code, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{}
	if _, err := conf.Check("p", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: info}
	var got []bool
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if fn, ok := c.Fun.(*ast.Ident); ok && fn.Name == "append" {
				got = append(got, freshConstantStringByteAppend(p, c))
			}
		}
		return true
	})
	want := []bool{true, true, false, false, false, false, false, false, false, false, false}
	if len(got) != len(want) {
		t.Fatalf("checked %d cases, expected %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("case %d got %t want %t", i, got[i], want[i])
		}
	}
}
