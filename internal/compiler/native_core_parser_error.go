package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Core ParseError is not the CLI jsonParseError wrapper. Preserve its
// exported pointer identity and raw token/offset after the actual
// lexer token defer, and keep its original Error method lazy.
type nativeCoreParserError struct {
	parser   *nativeParserInterfaces
	named    *types.Named
	method   *types.Func
	field    [3]*types.Var
	ownerErr *types.Var
	fail     *ast.ReturnStmt
	recv     *types.Var
	birth    *ast.UnaryExpr
	assign   *ast.AssignStmt
}

func prepareNativeCoreParserError(parser *nativeParserInterfaces, named *types.Named,
	setError, method *types.Func, ownerErr *types.Var) *nativeCoreParserError {
	if parser == nil || parser.p == nil || parser.p.Info == nil || parser.parseRoot == nil ||
		parser.rootCall == nil || parser.rootOwner == nil || named == nil || setError == nil || method == nil || ownerErr == nil {
		return nil
	}
	p := parser.p
	if named.Obj().Pkg() != p.Type || named.Obj().Parent() != p.Type.Scope() ||
		setError.Pkg() != p.Type || method.Pkg() != p.Type || !goError(ownerErr.Type()) {
		return nil
	}
	st, _ := named.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 3 || named.TypeArgs().Len() != 0 {
		return nil
	}
	q := &nativeCoreParserError{parser: parser, named: named, method: method, ownerErr: ownerErr}
	for i, t := range []types.Type{types.Typ[types.Int], types.Typ[types.String], types.Typ[types.Int]} {
		field := st.Field(i)
		if field.Embedded() || !types.Identical(field.Type(), t) || field.Exported() != (i < 2) {
			return nil
		}
		q.field[i] = field
	}
	ptr := types.NewPointer(named)
	ms := types.NewMethodSet(ptr)
	pick := ms.Lookup(nil, "Error")
	d := logicalDecl(p, method)
	if ms.Len() != 1 || pick == nil || len(pick.Index()) != 1 || pick.Obj() != method ||
		d == nil || d.Recv == nil || len(d.Recv.List) != 1 || d.Body == nil ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	typeID := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, named)
	f := logicalDecl(p, setError)
	if typeID == nil || f == nil || f.Body == nil || len(f.Body.List) != 3 {
		return nil
	}
	hooked := false
	for _, call := range parser.calls {
		if call.method == setError && call.owner == parser.lexer {
			hooked = true
		}
	}
	recv := setError.Type().(*types.Signature).Recv()
	if !hooked || recv == nil || !types.Identical(recv.Type(), types.NewPointer(parser.lexer)) {
		return nil
	}
	init := nativeVMF64Assignment(f.Body.List[0], token.DEFINE, 2, 2)
	g, _ := f.Body.List[1].(*ast.IfStmt)
	set := nativeVMF64Assignment(f.Body.List[2], token.ASSIGN, 1, 1)
	if init == nil || g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 ||
		set == nil || nativeVMEntryDirectField(p, set.Lhs[0], recv) != ownerErr {
		return nil
	}
	a, _ := ast.Unparen(set.Rhs[0]).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND || !types.Identical(p.Info.TypeOf(a), ptr) {
		return nil
	}
	lit, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 3 || lit.Type == nil {
		return nil
	}
	id, _ := ast.Unparen(lit.Type).(*ast.Ident)
	offset := ordinaryKeysDefined(p.Info, init.Lhs[0])
	tokenValue := ordinaryKeysDefined(p.Info, init.Lhs[1])
	if id == nil || p.Info.Uses[id] != named.Obj() || offset == nil || tokenValue == nil ||
		!nativeVMWireStackRef(p, lit.Elts[0], offset) || !nativeVMWireStackRef(p, lit.Elts[1], tokenValue) ||
		nativeVMEntryDirectField(p, lit.Elts[2], recv) == nil {
		return nil
	}
	start := logicalDecl(p, parser.parseRoot)
	if start == nil || start.Body == nil || len(start.Body.List) != 3 {
		return nil
	}
	check, _ := start.Body.List[1].(*ast.IfStmt)
	if check == nil || check.Body == nil || len(check.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	fail, _ := check.Body.List[0].(*ast.ReturnStmt)
	if cmp == nil || ast.Unparen(cmp.X) != parser.rootCall ||
		fail == nil || len(fail.Results) != 2 || !p.Info.Types[fail.Results[0]].IsNil() ||
		nativeVMEntryDirectField(p, fail.Results[1], parser.rootOwner) != ownerErr {
		return nil
	}
	bornField := ast.Unparen(set.Lhs[0]).(*ast.SelectorExpr).Sel
	returnedField := ast.Unparen(fail.Results[1]).(*ast.SelectorExpr).Sel
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			use, _ := n.(*ast.Ident)
			if use == nil {
				continue
			}
			if p.Info.Uses[use] == named.Obj() && use != typeID && use != id ||
				p.Info.Uses[use] == ownerErr && use != bornField && use != returnedField {
				return nil
			}
		}
	}
	q.birth, q.assign, q.recv, q.fail = a, set, recv, fail
	return q
}

type nativeCoreParserErrorReady struct {
	source *nativeCoreParserError
	parser *nativeParserInterfaceEmission
	token  *nativeLexerTokenDeferReady
}

func (q *nativeCoreParserError) finish(parser *nativeParserInterfaceEmission, token *nativeLexerTokenDeferReady,
	ownsDisplay func(*Package, *types.Func, *types.Named, *ast.UnaryExpr) bool,
) *nativeCoreParserErrorReady {
	if q == nil || parser == nil || parser.source != q.parser || token == nil || token.parser != parser ||
		token.plan == nil || ownsDisplay == nil || !ownsDisplay(q.parser.p, q.method, q.named, q.birth) {
		return nil
	}
	lit, _ := ast.Unparen(q.birth.X).(*ast.CompositeLit)
	if lit == nil || nativeVMEntryDirectField(q.parser.p, lit.Elts[2], q.recv) != token.plan.field {
		return nil
	}
	return &nativeCoreParserErrorReady{q, parser, token}
}

const nativeCoreParserErrorConstructor = "crate::go_error::new_core_query_parse"
const nativeCoreParserErrorVariant = "CoreQueryParseRecord"

// An original module/file or CLI query diagnostic may retain this error,
// not reformat it or substitute JSON SyntaxError. The wrapper still owns
// its own actual related filename/contents and formatting/fallthrough.
func (q *nativeCoreParserErrorReady) ownsParseFailure(p *Package, call *ast.CallExpr, f *types.Func) bool {
	if q == nil || q.source == nil || q.source.fail == nil || p == nil || p.Info == nil ||
		f == nil || f != q.source.parser.parseRoot || call == nil || len(call.Args) != 1 ||
		call.Ellipsis.IsValid() || !types.Identical(p.Info.TypeOf(call.Args[0]), types.Typ[types.String]) {
		return false
	}
	switch x := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return p == q.source.parser.p && p.Info.Uses[x] == f
	case *ast.SelectorExpr:
		return nativeCLIArgumentImportedCall(p, call, f)
	}
	return false
}

func (q *nativeCoreParserErrorReady) active(c *Compiler) bool {
	return q != nil && c != nil && c == q.parser.c && c.closedPackageInit == q.parser.init &&
		c.usesErrorValues() && c.hasOrdinaryAnyDataRole(q.source.parser.p)
}

func (q *nativeCoreParserErrorReady) birthRust(e Emitter, expr ast.Expr, want types.Type) string {
	if q == nil || !q.active(e.c) || !q.parser.active(e) || ast.Unparen(expr) != q.source.birth || !goError(want) {
		return ""
	}
	lit, _ := ast.Unparen(q.source.birth.X).(*ast.CompositeLit)
	var args []string
	for i, x := range lit.Elts {
		args = append(args, e.eval(x, q.source.field[i].Type()))
	}
	return nativeCoreParserErrorConstructor + "(" + strings.Join(args, ", ") + ")"
}

func (q *nativeCoreParserErrorReady) rustConstructor(c *Compiler) string {
	e := Emitter{c: c, p: q.source.parser.p}
	goType := e.object(q.source.named.Obj(), q.source.named.Obj().Name())
	var b strings.Builder
	b.WriteString("\npub(crate) fn new_core_query_parse(offset: i64, token: Str, kind: i64) -> GoError {\n")
	b.WriteString("    Some(Value::" + nativeCoreParserErrorVariant + "(crate::go_ptr::Ptr::new(" + goType + " {")
	for i, v := range []string{"offset", "token", "kind"} {
		b.WriteString(" " + name(q.source.field[i].Name()) + ": " + v + ",")
	}
	b.WriteString(" })))\n}\n")
	return b.String()
}
