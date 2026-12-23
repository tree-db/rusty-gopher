package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeCLICompileError struct {
	p       *Package
	module  *nativeCLIModuleJSONReroute
	run     *types.Func
	named   *types.Named
	field   *types.Var
	errorFn *types.Func
	exitFn  *types.Func
	code    *types.Const
	raw     *types.Var
	plain   *ast.UnaryExpr
	json    *ast.UnaryExpr
	fall    *ast.ReturnStmt
}

// The CLI compileError is an outer value distinct from module wrappers,
// queryParseError and the CLI numbered-input record. Its two original
// births retain the inner GoError as the same live dynamic object.
func prepareNativeCLICompileError(module *nativeCLIModuleJSONReroute, run *types.Func,
	named *types.Named, display, exit *types.Func, code *types.Const,
) *nativeCLICompileError {
	if module == nil || module.query == nil || module.query.source == nil || run == nil ||
		named == nil || display == nil || exit == nil || code == nil {
		return nil
	}
	p := module.query.source.p
	if p == nil || p.Info == nil || run.Pkg() != p.Type || named.Obj().Pkg() != p.Type ||
		display.Pkg() != p.Type || exit.Pkg() != p.Type || code.Pkg() != p.Type || named.Obj().Exported() {
		return nil
	}
	ptr := types.NewPointer(named)
	record, _ := named.Underlying().(*types.Struct)
	ms := types.NewMethodSet(ptr)
	d, x := ms.Lookup(nil, "Error"), ms.Lookup(nil, "ExitCode")
	if record == nil || record.NumFields() != 1 || named.TypeArgs().Len() != 0 ||
		ms.Len() != 2 || d == nil || x == nil || d.Obj() != display || x.Obj() != exit ||
		len(d.Index()) != 1 || len(x.Index()) != 1 {
		return nil
	}
	field := record.Field(0)
	if field.Embedded() || field.Exported() || !goError(field.Type()) || !types.AssignableTo(code.Type(), types.Typ[types.Int]) {
		return nil
	}
	q := &nativeCLICompileError{p: p, module: module, run: run, named: named,
		field: field, errorFn: display, exitFn: exit, code: code}
	if !q.methodBodies() || !q.originalBirths() || !q.nominalReferences() {
		return nil
	}
	return q
}

func (q *nativeCLICompileError) methodBodies() bool {
	p := q.p
	errorMethod := logicalDecl(p, q.errorFn)
	exitMethod := logicalDecl(p, q.exitFn)
	sig, _ := q.errorFn.Type().(*types.Signature)
	if errorMethod == nil || errorMethod.Body == nil || len(errorMethod.Body.List) != 1 ||
		exitMethod == nil || exitMethod.Body == nil || len(exitMethod.Body.List) != 1 ||
		sig == nil || sig.Recv() == nil {
		return false
	}
	v, _ := nativeVMWireStackReturn(exitMethod.Body.List[0]).(*ast.Ident)
	text, _ := nativeVMWireStackReturn(errorMethod.Body.List[0]).(*ast.BinaryExpr)
	if v == nil || p.Info.Uses[v] != q.code || text == nil || text.Op != token.ADD ||
		!nativeModuleSearchString(p, text.X, "compile error: ") {
		return false
	}
	call, _ := ast.Unparen(text.Y).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || nativeVMEntryDirectField(p, s.X, sig.Recv()) != q.field {
		return false
	}
	i := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	b := p.Info.Selections[s]
	return b != nil && b.Kind() == types.MethodVal && b.Obj() == i.Method(0)
}

func (q *nativeCLICompileError) originalBirths() bool {
	p := q.p
	d := logicalDecl(p, q.run)
	if d == nil || d.Body == nil || q.module.ret == nil {
		return false
	}
	par := parentNodes(d.Body)
	body, _ := closedCallableParent(par, q.module.guard).(*ast.BlockStmt)
	if body == nil || len(body.List) != 3 || body.List[1] != q.module.guard {
		return false
	}
	q.fall, _ = body.List[2].(*ast.ReturnStmt)
	if q.fall == nil {
		return false
	}
	plain, _ := nativeVMWireStackReturn(q.fall).(*ast.UnaryExpr)
	json, _ := nativeVMWireStackReturn(q.module.ret).(*ast.UnaryExpr)
	raw := ordinaryIteratorVariable(p.Info, q.module.assert.X)
	if plain == nil || json == nil || raw == nil || !goError(raw.Type()) ||
		plain.Op != token.AND || json.Op != token.AND ||
		!types.Identical(p.Info.TypeOf(plain), types.NewPointer(q.named)) ||
		!types.Identical(p.Info.TypeOf(json), types.NewPointer(q.named)) {
		return false
	}
	a, _ := ast.Unparen(plain.X).(*ast.CompositeLit)
	b, _ := ast.Unparen(json.X).(*ast.CompositeLit)
	if a == nil || b == nil || len(a.Elts) != 1 || len(b.Elts) != 1 ||
		!nativeVMWireStackRef(p, a.Elts[0], raw) || ast.Unparen(b.Elts[0]) != q.module.json.source.wrap {
		return false
	}
	q.raw, q.plain, q.json = raw, plain, json
	return true
}

func (q *nativeCLICompileError) nominalReferences() bool {
	p := q.p
	known := map[*ast.Ident]bool{}
	for _, x := range []*ast.UnaryExpr{q.plain, q.json} {
		r := ast.Unparen(x.X).(*ast.CompositeLit)
		id, _ := ast.Unparen(r.Type).(*ast.Ident)
		if id == nil || known[id] || p.Info.Uses[id] != q.named.Obj() {
			return false
		}
		known[id] = true
	}
	for _, fn := range []*types.Func{q.errorFn, q.exitFn} {
		d := logicalDecl(p, fn)
		if d == nil || d.Recv == nil || len(d.Recv.List) != 1 {
			return false
		}
		id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, q.named)
		if id == nil || known[id] {
			return false
		}
		known[id] = true
	}
	uses := 0
	for id, what := range p.Info.Uses {
		if what == q.named.Obj() && !known[id] {
			return false
		}
		if what == q.field {
			uses++
		}
	}
	return uses == 1
}

type nativeCLICompileErrorReady struct {
	source *nativeCLICompileError
	c      *Compiler
	init   *closedPackageInitPlan
}

// The non-module fallback follows the actual original remaining
// compiler error family, not a wildcard Error()/any privilege.
func (q *nativeCLICompileError) finish(c *Compiler, init *closedPackageInitPlan,
	ownsRemaining func(*Package, *types.Func, *types.Var, *ast.ReturnStmt, *types.Const) bool,
) *nativeCLICompileErrorReady {
	if q == nil || c == nil || init == nil || q.module.query.c != c || q.module.query.init != init ||
		ownsRemaining == nil || !ownsRemaining(q.p, q.run, q.raw, q.fall, q.code) {
		return nil
	}
	return &nativeCLICompileErrorReady{q, c, init}
}

const nativeCLICompileErrorConstructor = "crate::go_error::new_cli_compile_record"
const nativeCLICompileErrorVariant = "CliCompileRecord"

func (q *nativeCLICompileErrorReady) active(c *Compiler) bool {
	return q != nil && c == q.c && c.closedPackageInit == q.init &&
		q.source.module.query.active(c) && q.source.module.json.active(c) && q.source.module.input.active(c)
}

func (q *nativeCLICompileErrorReady) expr(e Emitter, x ast.Expr, want types.Type) string {
	if !q.active(e.c) || e.p != q.source.p || e.test || e.genericName != "" || !goError(want) {
		return ""
	}
	var cause ast.Expr
	switch n := ast.Unparen(x); n {
	case q.source.plain, q.source.json:
		a := n.(*ast.UnaryExpr)
		cause = ast.Unparen(a.X).(*ast.CompositeLit).Elts[0]
	default:
		return ""
	}
	// The ordinary expression router invokes the exact nested tagged
	// JSON factory when it is the actual original operand.
	return nativeCLICompileErrorConstructor + "(" + e.eval(cause, q.source.field.Type()) + ")"
}

func (q *nativeCLICompileErrorReady) rustConstructor(c *Compiler) string {
	s := q.source
	e := Emitter{c: c, p: s.p}
	goType := e.object(s.named.Obj(), s.named.Obj().Name())
	return "\npub(crate) fn new_cli_compile_record(cause: GoError) -> GoError {\n" +
		"    Some(Value::" + nativeCLICompileErrorVariant + "(crate::go_ptr::Ptr::new(" + goType +
		" { " + name(s.field.Name()) + ": cause })))\n}\n"
}
