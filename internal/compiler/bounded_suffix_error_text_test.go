package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestBoundedSuffixErrorRequiresUnchangedTypedConsumer(t *testing.T) {
	const source = `package demo
type suffixLabel int
func (e suffixLabel) Error() string { return "label:" + "abc"[2-e:] }
func assign() (err error) { err = (suffixLabel(1)); return }
func direct() (int, error) { return 7, (suffixLabel(2)) }
func nested() func() error { return func() error { return suffixLabel(1) } }
func explicit() error { return error((suffixLabel(1))) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "ordinary_suffix_consumer.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	const path = "example.invalid/ordinary-suffix"
	pkg, err := (&types.Config{}).Check(path, fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	method := file.Decls[1].(*ast.FuncDecl)
	recv := info.Defs[method.Name].(*types.Func).Type().(*types.Signature).Recv()
	n := recv.Type().(*types.Named)
	text := method.Body.List[0].(*ast.ReturnStmt).Results[0]
	if !closedSuffixErrorText(p, method, n, recv, text) {
		t.Fatal("direct exact error assignments, returns and explicit conversions must retain their checked values")
	}

	// Model a changed consumer using already-checked operands. The new
	// expression adds zero, so both values are still ordinary and in
	// range. Admission must not assume the inner check covers a different
	// final expression. Only the typed plan is inspected; nothing runs.
	ret := file.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt)
	parenthesized := ret.Results[1]
	converted := ast.Unparen(parenthesized).(*ast.CallExpr)
	zero := &ast.BasicLit{Kind: token.INT, Value: "0"}
	combined := &ast.BinaryExpr{X: parenthesized, Op: token.ADD, Y: zero}
	info.Types[combined] = info.Types[converted]
	ret.Results[1] = combined
	if closedSuffixErrorText(p, method, n, recv, text) {
		t.Fatal("conversion proof cannot establish the final boxed named value past arithmetic")
	}
	ret.Results[1] = parenthesized

	// An outer builtin error conversion does not make an intervening
	// expression safe. This remains an in-memory typed-only observation.
	explicit := file.Decls[5].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt)
	box := explicit.Results[0].(*ast.CallExpr)
	boxedInput := box.Args[0]
	arith := &ast.BinaryExpr{X: boxedInput, Op: token.ADD, Y: &ast.BasicLit{Kind: token.INT, Value: "0"}}
	info.Types[arith] = info.Types[ast.Unparen(boxedInput)]
	box.Args[0] = arith
	if closedSuffixErrorText(p, method, n, recv, text) {
		t.Fatal("an explicit builtin error box must not admit arithmetic before boxing")
	}
}
