package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Check row isolation, not a particular runtime's map order. Every row must
// keep mutable state within the current iteration and only report failures to
// testing.T. The renderer can then pick a traversal order without changing
// the native test verdict; failure diagnostic ordering is not replayed.
func (e Emitter) checkCallbackRowIsolation(n *ast.RangeStmt, r *callbackLiteralRange) {
	checked := map[*types.Func]bool{}
	var check func(*ast.BlockStmt, token.Pos, bool)
	check = func(block *ast.BlockStmt, lo token.Pos, row bool) {
		info := e.p.Info
		admitted := map[*ast.Ident]bool{}
		local := func(v *types.Var) bool { return lo <= v.Pos() && v.Pos() < block.End() }
		refuse := func(x ast.Node) { e.reject(x, "literal callback range cannot prove iteration order independence") }
		var target func(ast.Expr) bool
		target = func(x ast.Expr) bool {
			switch q := ast.Unparen(x).(type) {
			case *ast.Ident:
				v, ok := info.ObjectOf(q).(*types.Var)
				return q.Name == "_" || ok && local(v) && !e.testHandles[v] && v != r.fn
			case *ast.SelectorExpr:
				return info.Selections[q] != nil && target(q.X)
			case *ast.IndexExpr:
				return target(q.X)
			case *ast.StarExpr:
				return target(q.X)
			}
			return false
		}
		ast.Inspect(block, func(x ast.Node) bool {
			if ex, ok := x.(ast.Expr); ok {
				if tv := info.Types[ex]; tv.IsType() || tv.Value != nil {
					return false
				} else if callbackHasDynamicHooks(tv.Type) {
					refuse(ex)
				}
			}
			switch q := x.(type) {
			case *ast.BranchStmt, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt, *ast.FuncLit, *ast.ForStmt, *ast.TypeSwitchStmt, *ast.TypeAssertExpr:
				refuse(x)
			case *ast.ReturnStmt:
				if row {
					refuse(q)
				}
			case *ast.RangeStmt:
				switch info.TypeOf(q.X).Underlying().(type) {
				case *types.Map, *types.Chan, *types.Signature:
					refuse(q)
				}
				if q.Tok != token.DEFINE {
					refuse(q)
				}
			case *ast.AssignStmt:
				for _, lhs := range q.Lhs {
					if !target(lhs) {
						refuse(lhs)
					}
				}
			case *ast.IncDecStmt:
				if !target(q.X) {
					refuse(q)
				}
			case *ast.UnaryExpr:
				if q.Op == token.ARROW {
					refuse(q)
				}
				if q.Op == token.AND {
					if _, composite := ast.Unparen(q.X).(*ast.CompositeLit); !composite && !target(q.X) {
						refuse(q)
					}
				}
			case *ast.CallExpr:
				if info.Types[q.Fun].IsType() {
					return true
				}
				if q.Ellipsis.IsValid() {
					refuse(q)
				}
				switch callee := ast.Unparen(q.Fun).(type) {
				case *ast.Ident:
					o := info.ObjectOf(callee)
					if o == r.fn && row {
						admitted[callee] = true
						return true
					}
					if b, ok := o.(*types.Builtin); ok {
						switch b.Name() {
						case "len", "cap", "make", "new", "append", "copy", "min", "max":
							return true
						}
						refuse(q)
					}
				case *ast.SelectorExpr:
					if id, ok := ast.Unparen(callee.X).(*ast.Ident); ok {
						v, _ := info.ObjectOf(id).(*types.Var)
						if e.testHandles[v] && row && (callee.Sel.Name == "Error" || callee.Sel.Name == "Errorf") {
							admitted[id] = true
							e.checkCallbackDiagnosticArgs(q, refuse)
							return true
						}
					}
				}
				var f *types.Func
				switch fun := ast.Unparen(q.Fun).(type) {
				case *ast.Ident:
					f, _ = info.ObjectOf(fun).(*types.Func)
				case *ast.SelectorExpr:
					f, _ = info.ObjectOf(fun.Sel).(*types.Func)
					if s := info.Selections[fun]; s != nil && s.Kind() != types.MethodVal {
						refuse(q)
					}
					if id, ok := ast.Unparen(fun.X).(*ast.SelectorExpr); ok && e.callbackEndianCall(f, id) {
						admitted[id.Sel] = true
						return true
					}
				}
				if f == nil || f.Pkg() == nil {
					refuse(q)
				}
				if e.c.pkgs[f.Pkg().Path()] == nil {
					switch f.Pkg().Path() + "." + f.Name() {
					case "fmt.Errorf", "errors.Is", "errors.New":
						e.checkCallbackDiagnosticArgs(q, refuse)
						return true
					}
				}
				if f.Pkg() != e.p.Type {
					refuse(q)
				}
				d := e.localBody(f)
				if d == nil {
					refuse(q)
				}
				if !checked[f] {
					checked[f] = true
					check(d.Body, d.Pos(), false)
				}
			case *ast.Ident:
				if v, ok := info.Uses[q].(*types.Var); ok && !v.IsField() && !admitted[q] && (v == r.fn || !local(v)) {
					// The ordinary global emitter permits only immutable
					// nil/constant-message standard error constructors.
					if v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() || !goError(v.Type()) {
						refuse(q)
					}
				}
			}
			return true
		})
	}
	check(n.Body, n.Pos(), true)
	for _, item := range r.lit.Elts {
		// Shape and capture diagnostics are checked by the caller first.
		f := ast.Unparen(item.(*ast.KeyValueExpr).Value).(*ast.FuncLit)
		check(f.Body, f.Pos(), false)
	}
}

func (e Emitter) checkCallbackDiagnosticArgs(q *ast.CallExpr, refuse func(ast.Node)) {
	for _, arg := range q.Args {
		t := e.p.Info.TypeOf(arg)
		if _, basic := t.(*types.Basic); !basic && !goError(t) {
			refuse(arg)
		}
	}
}

func (e Emitter) callbackEndianCall(f *types.Func, recv *ast.SelectorExpr) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "encoding/binary" || e.c.pkgs[f.Pkg().Path()] != nil {
		return false
	}
	v, ok := e.p.Info.ObjectOf(recv.Sel).(*types.Var)
	if !ok || v.Pkg() != f.Pkg() || v.Parent() != f.Pkg().Scope() ||
		(v.Name() != "BigEndian" && v.Name() != "LittleEndian") {
		return false
	}
	switch f.Name() {
	case "Uint16", "Uint32", "Uint64":
		return true
	}
	return false
}

// The allowed formatting and error primitives must not dispatch to a custom
// method that would evade the direct Go-call walk. No foreign values enter
// a row except the particular testing handle and typed endian readers.
func callbackHasDynamicHooks(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	leaf := t
	if ptr, ok := leaf.(*types.Pointer); ok {
		leaf = types.Unalias(ptr.Elem())
	}
	n, named := leaf.(*types.Named)
	if !named || n.Obj().Pkg() == nil {
		return false
	}
	if n.Obj().Pkg().Path() == "testing" && n.Obj().Name() == "T" {
		return false
	}
	if n.Obj().Pkg().Path() == "encoding/binary" &&
		(n.Obj().Name() == "bigEndian" || n.Obj().Name() == "littleEndian") {
		return false
	}
	for _, m := range []string{"Error", "String", "GoString", "Format", "Is", "Unwrap", "As"} {
		o, _, _ := types.LookupFieldOrMethod(t, true, nil, m)
		if _, method := o.(*types.Func); method {
			return true
		}
	}
	return false
}
