package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

//go:embed runtime/cli_null_input.rs
var nativeCLINullInputRuntime []byte

const nativeCLINullInputRustFactory = "crate::go_cli_null_input::new_input"

// This is one concrete owner in the same-live CLI iterator, not a way
// to close or install the entire interface. Both EOF stores remain the
// actual imported singleton. In particular the first result is a live
// (nil, true), not the zero pair returned after Close or exhaustion.
type nativeCLINullInput struct {
	source   *nativeCLIInputIterSource
	factory  *closedInputNameFactory
	port     nativeCLIInputPorts
	eof      *types.Var
	stores   [2]*ast.SelectorExpr
}

func prepareNativeCLINullInput(src *nativeCLIInputIterSource, factory *types.Func) *nativeCLINullInput {
	if src == nil || src.cli == nil || src.roster == nil || src.roster.names == nil ||
		src.roster.names.p != src.cli || factory == nil {
		return nil
	}
	p := src.cli
	f := src.roster.factories[factory]
	decl := nativeCallAddressDecl(p, factory)
	if f == nil || f.fn != factory || f.address == nil || src.box[f.address] != f ||
		f.owner == nil || f.record == nil || len(f.record.Elts) != 0 || decl == nil || decl.Body == nil ||
		len(decl.Body.List) != 1 || decl.Body.List[0] != f.ret {
		return nil
	}
	sig, _ := factory.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), src.carrier) {
		return nil
	}
	port := src.ports[f.owner]
	if port.owner == nil || port.owner != f.owner || port.nameBody == nil || port.nameBody != f.name ||
		port.nameBody.kind != closedInputNameEmpty || port.nextBody == nil || port.nextBody.Body == nil ||
		port.closeBody == nil || port.closeBody.Body == nil {
		return nil
	}
	record, _ := port.owner.Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 1 {
		return nil
	}
	field := record.Field(0)
	if field.Exported() || field.Embedded() || !types.Identical(field.Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}

	q := &nativeCLINullInput{source: src, factory: f, port: port}
	next, close := port.nextBody.Body.List, port.closeBody.Body.List
	nr, cr := nativeCallAddressReceiver(p, port.nextBody), nativeCallAddressReceiver(p, port.closeBody)
	if len(next) != 3 || len(close) != 2 || nr == nil || cr == nil ||
		!logicalPtr(nr.Type(), port.owner) || !logicalPtr(cr.Type(), port.owner) {
		return nil
	}
	guard, _ := next[0].(*ast.IfStmt)
	if guard == nil || guard.Init != nil || guard.Else != nil || guard.Body == nil || len(guard.Body.List) != 1 ||
		!nativeCLINullPair(p.Info, guard.Body.List[0], false) || !nativeCLINullPair(p.Info, next[2], true) ||
		!nativeCLINullIsNil(p.Info, inputNameTerminal(close[1])) {
		return nil
	}
	cond, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.NEQ || !nativeCLINullIsNil(p.Info, cond.Y) {
		return nil
	}
	read, r := logicalSelector(p.Info, cond.X, types.FieldVal, nr)
	if read == nil || r == nil || len(r.Index()) != 1 || r.Obj() != field {
		return nil
	}
	first, term := nativeCLINullEOFStore(p.Info, next[1], nr, field)
	last, end := nativeCLINullEOFStore(p.Info, close[0], cr, field)
	if term == nil || end == nil || p.Info.Uses[term.Sel] != p.Info.Uses[end.Sel] {
		return nil
	}

	// The private field may not be exposed by another source observer,
	// address expression, or constructor. The shared roster owns all
	// concrete owner allocations; this additionally owns every field use.
	used := map[*ast.Ident]bool{read.Sel: true, first.Sel: true, last.Sel: true}
	count := 0
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			if id, _ := n.(*ast.Ident); id != nil && p.Info.Uses[id] == field {
				if !used[id] {
					return nil
				}
				count++
			}
		}
	}
	if count != len(used) {
		return nil
	}
	q.eof, _ = p.Info.Uses[term.Sel].(*types.Var)
	q.stores = [2]*ast.SelectorExpr{term, end}
	return q
}

func nativeCLINullIsNil(info *types.Info, x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && info.ObjectOf(id) == types.Universe.Lookup("nil")
}

func nativeCLINullPair(info *types.Info, stmt ast.Stmt, want bool) bool {
	r, _ := stmt.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 2 || !nativeCLINullIsNil(info, r.Results[0]) {
		return false
	}
	v := info.Types[ast.Unparen(r.Results[1])].Value
	return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) == want
}

func nativeCLINullEOFStore(info *types.Info, stmt ast.Stmt, recv, field *types.Var) (*ast.SelectorExpr, *ast.SelectorExpr) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	lhs, sel := logicalSelector(info, a.Lhs[0], types.FieldVal, recv)
	rhs, _ := ast.Unparen(a.Rhs[0]).(*ast.SelectorExpr)
	if lhs == nil || sel == nil || len(sel.Index()) != 1 || sel.Obj() != field || !nativeStringJSONEOF(info, rhs) {
		return nil, nil
	}
	return lhs, rhs
}

// This checks the same physical selected expressions and their provider
// identity. It has no emitter side effect; the final transaction still
// supplies the completed interface/IO/GoError installation and owns
// the normal emission at the actual factory and declarations.
func (q *nativeCLINullInput) ready(src *nativeCLIInputIterSource, factory *types.Func, eof *types.Var,
	owns func(*Package, *ast.SelectorExpr, *types.Var) bool,
) bool {
	if q == nil || src == nil || src != q.source || q.factory == nil || q.factory.fn != factory || eof == nil || eof != q.eof || owns == nil {
		return false
	}
	return owns(src.cli, q.stores[0], eof) && owns(src.cli, q.stores[1], eof)
}
