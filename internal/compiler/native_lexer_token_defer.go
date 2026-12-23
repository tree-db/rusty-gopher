package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Lex has a single early deferred store of its named Go result into the
// same lexer. Every returned token must first become that result; a
// panic while computing it leaves the Go zero, not a stale prior token.
type nativeLexerTokenDefer struct {
	parser   *nativeParserInterfaces
	method   *types.Func
	decl     *ast.FuncDecl
	cleanup  *ast.DeferStmt
	receiver *types.Var
	result   *types.Var
	field    *types.Var
}

// The original parser interface proof supplies this exact live lexer
// method. This does not accept nil, promoted, or arbitrary receivers.
func prepareNativeLexerTokenDefer(parser *nativeParserInterfaces, lex *types.Func) *nativeLexerTokenDefer {
	if parser == nil || parser.p == nil || lex == nil {
		return nil
	}
	p := parser.p
	if lex.Pkg() != p.Type {
		return nil
	}
	d := logicalDecl(p, lex)
	s := lex.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) < 2 || s.Recv() == nil ||
		!types.Identical(s.Recv().Type(), types.NewPointer(parser.lexer)) ||
		s.Results().Len() != 1 || s.Params().Len() != 1 {
		return nil
	}
	result := s.Results().At(0)
	if result.Name() == "" || result.Name() == "_" || !types.Identical(result.Type(), types.Typ[types.Int]) {
		return nil
	}
	first, _ := d.Body.List[0].(*ast.DeferStmt)
	if first == nil || first.Call == nil || first.Call.Ellipsis.IsValid() || len(first.Call.Args) != 0 {
		return nil
	}
	lit, _ := ast.Unparen(first.Call.Fun).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
		return nil
	}
	single := nativeVMF64Assignment(lit.Body.List[0], token.ASSIGN, 1, 1)
	if single == nil || !nativeVMWireStackRef(p, single.Rhs[0], result) {
		return nil
	}
	field := nativeVMEntryDirectField(p, single.Lhs[0], s.Recv())
	if field == nil || !types.Identical(field.Type(), result.Type()) ||
		!nativeCompilerHeaderStableReceiver(p, d.Body, s.Recv()) {
		return nil
	}
	kind, ok := ast.Unparen(single.Rhs[0]).(*ast.Ident)
	if !ok {
		return nil
	}
	roots := 0
	for _, binding := range parser.calls {
		if binding.method == lex {
			roots++
		}
	}
	if roots != 1 || !nativeLexerTokenReturns(p, d, first, result, kind) {
		return nil
	}

	// No second concrete caller/assertion can introduce a nil receiver
	// or a competing address binding outside the selected parser route.
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			if id, _ := n.(*ast.Ident); id != nil && p.Info.Uses[id] == lex {
				return nil
			}
		}
	}
	return &nativeLexerTokenDefer{parser, lex, d, first, s.Recv(), result, field}
}

func nativeLexerTokenReturns(p *Package, d *ast.FuncDecl, cleanup *ast.DeferStmt, result *types.Var, observe *ast.Ident) bool {
	seen, returns := false, 0
	valid := true
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.Ident:
			if p.Info.Uses[x] == result {
				if seen || x != observe {
					valid = false
					return false
				}
				seen = true
			}
		case *ast.DeferStmt:
			valid = x == cleanup
		case *ast.GoStmt:
			valid = false
		case *ast.BranchStmt:
			valid = x.Tok != token.GOTO
		case *ast.FuncLit:
			valid = x == ast.Unparen(cleanup.Call.Fun)
		case *ast.CallExpr:
			id, _ := ast.Unparen(x.Fun).(*ast.Ident)
			valid = id == nil || p.Info.Uses[id] != types.Universe.Lookup("recover")
		case *ast.ReturnStmt:
			if len(x.Results) != 1 {
				valid = false
				return false
			}
			t := p.Info.TypeOf(x.Results[0])
			valid = t != nil && types.AssignableTo(t, result.Type())
			returns++
		}
		return valid
	})
	return valid && seen && returns != 0
}

type nativeLexerTokenDeferReady struct {
	plan   *nativeLexerTokenDefer
	parser *nativeParserInterfaceEmission
}

// Same parser owner; only after actual native codegen is known not to
// retain a mutable lexer borrow across the body or Go unwind.
func (q *nativeLexerTokenDefer) finish(parser *nativeParserInterfaceEmission,
	safeCleanup func(*Package, *types.Func, *types.Var, *types.Var) bool) *nativeLexerTokenDeferReady {
	if q == nil || parser == nil || parser.source != q.parser || safeCleanup == nil ||
		!safeCleanup(q.parser.p, q.method, q.receiver, q.field) {
		return nil
	}
	return &nativeLexerTokenDeferReady{q, parser}
}

// Hook this before the normal static-defer named-result rejection. All
// actual Go return expressions and lexer effects remain inside the
// closure; the match preserves the original Go value / panic outcome.
func (q *nativeLexerTokenDeferReady) body(e Emitter, decl *ast.FuncDecl) (string, bool) {
	if q == nil || !q.parser.active(e) || decl != q.plan.decl ||
		e.slots[q.plan.receiver] || e.ptrElem(q.plan.receiver.Type()) == nil {
		return "", false
	}
	child := e
	child.staticDefers = false
	child.naked = ""
	suffix := decl.Body.List[1:]
	body := &ast.BlockStmt{Lbrace: decl.Body.Lbrace, List: suffix, Rbrace: decl.Body.Rbrace}
	tail := child.seq(suffix, q.plan.result.Type()) + terminalSwitchTail(body, true)
	recv := e.object(q.plan.receiver, q.plan.receiver.Name())
	field := name(q.plan.field.Name())
	e.c.usesPtr, e.c.usesStaticDefers, e.c.staticDeferProduction = true, true, true
	return "let _g_lex_owner = " + recv + ".clone();\n" +
		"let _g_lex_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| -> i64 {\n" +
		tail + "}));\n" +
		"match _g_lex_result {\n" +
		"    Ok(_g_token) => { _g_lex_owner.with_mut(|l| l." + field + " = _g_token); _g_token },\n" +
		"    Err(_g_panic) => { _g_lex_owner.with_mut(|l| l." + field + " = 0); std::panic::resume_unwind(_g_panic) },\n}\n", true
}
