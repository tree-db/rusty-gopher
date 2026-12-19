package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivateByteAppendOwnerProof(t *testing.T) {
	const source = `package example
func accepted(s string) string {
	var b []byte
	b = append(b)
	b = append(b, s...)
	before := string(b)
	if b != nil { b = append(b, byte(len(b)), '!') }
	return before + string(b)
}
func makeOwner(s string) string {
	q := make([]byte, len(s), len(s)+2)
	q = append(q, s...)
	return string(q)
}
func independent(s string) string {
	var b []byte
	b = append(b, s...)
	{
		var b []byte
		b = append(b, s...)
		_ = b[:1]
	}
	return string(b)
}
func seenCap(s string) int {
	var b []byte
	b = append(b, s...)
	return cap(b)
}
func copiedHeader(s string) string {
	var b []byte
	q := b
	b = append(b, s...)
	return string(q) + string(b)
}
func addresses(s string) string {
	var b []byte
	b = append(b, s...)
	_ = &b
	return string(b)
}
func throughArgument(s string) string {
	var b []byte
	b = append(b, s...)
	return read(b)
}
func read(b []byte) string { return string(b) }
func notOwner(b []byte, s string) string {
	b = append(b, s...)
	return string(b)
}
func sliceTail(a []byte) string {
	b := make([]byte, 0)
	b = append(b, a...)
	return string(b)
}
func returnsBuffer(s string) []byte {
	var b []byte
	b = append(b, s...)
	return b
}
func changedHeader(s string) string {
	var b []byte
	b = append(b, s...)
	b = nil
	return string(b)
}
func captured(s string) string {
	var b []byte
	b = append(b, s...)
	f := func() string { return string(b) }
	return f()
}
func gotoBody(s string) string {
	var b []byte
	goto label
label:
	b = append(b, s...)
	return string(b)
}
func shadowedBuiltin(s string) string {
	var b []byte
	b = append(b, s...)
	len := func(b []byte) int { return 1 }
	_ = len(b)
	return string(b)
}
func generic[T ~int](s string, i T) string {
	var b []byte
	b = append(b, s...)
	return string(b)
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{}
	pkg, err := conf.Check("example", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectPrivateByteAppends()
	want := map[string]int{"accepted": 3, "makeOwner": 1, "independent": 1}
	check := func(t *testing.T, c *Compiler, want map[string]int) {
		t.Helper()
		count := 0
		for _, decl := range f.Decls {
			fn := decl.(*ast.FuncDecl)
			n := 0
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok && c.privateByteAppends[call] {
					n++
				}
				return true
			})
			if n != want[fn.Name.Name] {
				t.Errorf("%s: admitted %d; want %d", fn.Name.Name, n, want[fn.Name.Name])
			}
			count += n
		}
		if count != len(c.privateByteAppends) {
			t.Fatalf("counted %d calls out of %d", count, len(c.privateByteAppends))
		}
	}
	check(t, c, want)
	pinned := &Compiler{pkgs: c.pkgs, heapClasses: "unchanged"}
	pinned.collectPrivateByteAppends()
	check(t, pinned, nil)
}
