package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// This tests only the new conservative typed derive gate, not the
// original parser or a qualified Rust workload.
func TestNativeParserRecordNoEqualityRequiresPositiveUseClosure(t *testing.T) {
	for _, tc := range []struct {
		name, effect, extra string
		want                bool
	}{
		{"closed copies", "", "", true},
		{"value equality", "_ = v == slots[0]", "", false},
		{"interface boxing", "var boxed any = v; _ = boxed", "", false},
		{"map key", "_ = make(map[symbol]bool)", "", false},
		{"generic comparison", "_ = equal(v, v)", "func equal[T comparable](x, y T) bool { return x == y }", false},
		{"unknown callback", "observe(v)", "func observe(x any) {}", false},
		{"public record leak", "", "func Exported() symbol { return symbol{} }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "package p\n" +
				"type symbol struct { value any; token string }\n" +
				"type owner struct { stack [16]symbol; lval symbol }\n" +
				"type carrier interface { Parse() int }\n" +
				"type lexer struct{}\n" +
				"func (*lexer) Lex(*symbol) int { return 0 }\n" +
				"type ordinary struct{ n int }\n" +
				"func makeParser() carrier { return &owner{} }\n" +
				"func (o *owner) Parse() int {\n" +
				"slots := o.stack[:]; fresh := make([]symbol, len(slots)); copy(fresh, slots); slots = fresh\n" +
				"var v symbol; slots[0] = v; v = slots[0]; o.lval = v; _ = v.token\n" +
				"var other ordinary; _ = other == ordinary{}\n" +
				tc.effect + "\nreturn len(slots)\n}\n" + tc.extra + "\n"
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "parser.go", source, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				Instances: map[*ast.Ident]types.Instance{}}
			checker := types.Config{}
			checked, err := checker.Check("example.test/p", fset, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Files: []*ast.File{file}, Info: info, Type: checked}
			named := func(name string) *types.Named {
				return checked.Scope().Lookup(name).Type().(*types.Named)
			}
			symbol, owner, carrier, lex := named("symbol"), named("owner"), named("carrier"), named("lexer")
			factory := checked.Scope().Lookup("makeParser").(*types.Func)
			decl := logicalDecl(p, factory)
			fixed := ast.Unparen(decl.Body.List[0].(*ast.ReturnStmt).Results[0]).(*ast.UnaryExpr)
			method := types.NewMethodSet(types.NewPointer(lex)).Lookup(nil, "Lex").Obj().(*types.Func)
			sourceParser := &nativeParserInterfaces{p: p, parser: owner, parserIface: carrier, lexer: lex}
			parserOwner := &nativeParserInterfaceEmission{source: sourceParser}
			symbolPlan := &nativeParserSymbols{parser: sourceParser, record: symbol}
			symbolOwner := &nativeParserSymbolEmission{q: symbolPlan, parser: parserOwner}
			stackSource := &nativeParserStack{parser: sourceParser, symbols: symbolPlan, make: factory,
				fixed: fixed, stack: owner.Underlying().(*types.Struct).Field(0)}
			stackOwner := &nativeParserStackReady{source: stackSource, parser: parserOwner, symbols: symbolOwner}
			lexerOwner := &nativeLexerTokenDeferReady{parser: parserOwner,
				plan: &nativeLexerTokenDefer{parser: sourceParser, method: method}}
			got := prepareNativeParserRecordNoEquality(parserOwner, symbolOwner, stackOwner, lexerOwner)
			if (got != nil) != tc.want {
				t.Fatalf("no-observer ticket = %v; wanted %v", got != nil, tc.want)
			}
			if got != nil && (!got.owns(p, symbol) || !got.owns(p, owner) || got.owns(p, carrier) ||
				got.owns(p, named("ordinary")) || got.owns(p, types.NewPointer(owner))) {
				t.Fatal("derive gate admitted a type outside its two exact owned records")
			}
		})
	}
}
