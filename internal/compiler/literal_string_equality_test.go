package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"testing"
)

func TestLiteralStringEqualityUsesOnlyTypedConstant(t *testing.T) {
	const src = `package test
type Named string
type Alias = string
const upper = "*" + ""
const malformed string = "\xff" + "\x00"
const typed Named = "*"
func side() string {return malformed}
func right(s string) bool {return s == upper}
func left(s string) bool {return (malformed) != s}
func empty(s string) bool {return s == ""}
func chain(s string) bool {return s[:] == "\x00"}
func effect() bool {return side() != ""}
func alias(s Alias) bool {return "x" == s}
func folded() bool {return "*" + "" == upper}
func dynamic(a,b string) bool {return a != b}
func ordered(a string) bool {return a < "*"}
func named(s Named) bool {return s == "*"}
func namedConstant(s Named) bool {return s == typed}
func boxed(s any) bool {return s == "*"}
func ints(i int) bool {return i == 1}
func pointer(s *string) bool {return *s == "p"}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "case.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	var c types.Config
	if _, err := c.Check("test", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	type expected struct {
		literal string
		left    bool
	}
	want := map[string]expected{
		"right": {"*", true}, "left": {"\xff\x00", false}, "empty": {"", true},
		"chain": {"\x00", true}, "effect": {"", true}, "alias": {"x", false}, "pointer": {"p", true},
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name == "side" {
			continue
		}
		n := fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
		operand, literal, got := literalStringEquality(info, n)
		ask, present := want[fn.Name.Name]
		if got != present {
			t.Errorf("%s: classification %v != %v", fn.Name.Name, got, present)
		}
		if got && (literal != ask.literal || ask.left != (operand == n.X) || operand == nil || info.Types[operand].Value != nil) {
			t.Errorf("%s: wrong runtime expression or bytes %s; expected %s", fn.Name.Name, strconv.Quote(literal), strconv.Quote(ask.literal))
		}
	}
}
