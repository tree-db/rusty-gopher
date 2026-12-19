package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// An admitted reporter's body is precisely
//
//	func(format string, arg ...any) { dst = append(dst, fmt.Sprintf(format, arg...)) }
//
// and it is used synchronously and directly with builtin scalar arguments.
// We can specialize each call without admitting a reusable []any or a live
// Rust borrow of dst across the caller's argument evaluation.
type formatReporter struct {
	sink *types.Var
}

func (e Emitter) formatReporterSink(fn *ast.FuncLit) *types.Var {
	info := e.p.Info
	sig := info.TypeOf(fn).(*types.Signature)
	if !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 0 {
		return nil
	}
	format, args := sig.Params().At(0), sig.Params().At(1)
	if !types.Identical(types.Unalias(format.Type()), types.Typ[types.String]) ||
		!types.Identical(args.Type().(*types.Slice).Elem(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	if len(fn.Body.List) != 1 {
		return nil
	}

	stmt, ok := fn.Body.List[0].(*ast.AssignStmt)
	if !ok || stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
		return nil
	}
	varOf := func(expr ast.Expr) *types.Var {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	sink := varOf(stmt.Lhs[0])
	if sink == nil || sink.Pkg() != e.p.Type || sink.Parent() == e.p.Type.Scope() ||
		sink.Pos() >= fn.Pos() || e.slots[sink] || e.arraySlots[sink] {
		return nil
	}
	sl, ok := types.Unalias(sink.Type()).(*types.Slice)
	if !ok || !types.Identical(sl.Elem(), types.Typ[types.String]) {
		return nil
	}

	app, ok := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
	if !ok || app.Ellipsis.IsValid() || len(app.Args) != 2 || varOf(app.Args[0]) != sink {
		return nil
	}
	appendIdent, ok := ast.Unparen(app.Fun).(*ast.Ident)
	if !ok || info.ObjectOf(appendIdent) != types.Universe.Lookup("append") {
		return nil
	}
	render, ok := ast.Unparen(app.Args[1]).(*ast.CallExpr)
	if !ok || !render.Ellipsis.IsValid() || len(render.Args) != 2 ||
		varOf(render.Args[0]) != format || varOf(render.Args[1]) != args {
		return nil
	}
	sel, ok := ast.Unparen(render.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	f, ok := info.ObjectOf(sel.Sel).(*types.Func)
	pkgIdent, packageCall := ast.Unparen(sel.X).(*ast.Ident)
	if !ok || !packageCall || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Sprintf" || e.c.pkgs["fmt"] != nil {
		return nil
	}
	p, ok := info.ObjectOf(pkgIdent).(*types.PkgName)
	if !ok || p.Imported() != f.Pkg() {
		return nil
	}
	return sink
}

func (e Emitter) findFormatReporters(f *ast.FuncDecl) map[*types.Var]formatReporter {
	var found map[*types.Var]formatReporter
	for _, n := range f.Body.List {
		d, ok := n.(*ast.AssignStmt)
		if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
			continue
		}
		id, idOK := d.Lhs[0].(*ast.Ident)
		fn, fnOK := ast.Unparen(d.Rhs[0]).(*ast.FuncLit)
		if !idOK || !fnOK {
			continue
		}
		v, varOK := e.p.Info.Defs[id].(*types.Var)
		if !varOK {
			continue
		}
		sink := e.formatReporterSink(fn)
		if sink == nil {
			continue
		}
		if e.c.heapClasses == "" {
			e.reject(fn, "local formatted reporter requires the pinned append profile")
		}
		if found == nil {
			found = map[*types.Var]formatReporter{}
		}
		found[v] = formatReporter{sink: sink}
	}
	if len(found) == 0 {
		return nil
	}

	// No calls from child closures, escapes, assignments, or deferred calls.
	direct := map[*ast.Ident]bool{}
	ast.Inspect(f.Body, func(x ast.Node) bool {
		if _, nested := x.(*ast.FuncLit); nested {
			return false
		}
		if s, ok := x.(*ast.ExprStmt); ok {
			if c, ok := ast.Unparen(s.X).(*ast.CallExpr); ok {
				if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
					direct[id] = true
				}
			}
		}
		return true
	})
	ast.Inspect(f.Body, func(x ast.Node) bool {
		switch id := x.(type) {
		case *ast.Ident:
			if v, ok := e.p.Info.Uses[id].(*types.Var); ok {
				if _, reporter := found[v]; reporter && !direct[id] {
					e.reject(id, "local formatted reporter must be called directly in its function")
				}
			}
			if v, ok := e.p.Info.Defs[id].(*types.Var); ok {
				for _, p := range found {
					if v != p.sink && name(v.Name()) == name(p.sink.Name()) {
						e.reject(id, "local formatted reporter destination is shadowed")
					}
				}
			}
		case *ast.CaseClause:
			for v, p := range found {
				if call := e.implicitCaptureShadow(id, p.sink, v); call != nil {
					e.reject(call, "local formatted reporter destination is shadowed by a type-switch case")
				}
			}
		}
		return true
	})
	return found
}

func (e Emitter) emitFormatReporter(n *ast.CallExpr, p formatReporter) string {
	// formatBytes checks exact types, original operand order, and exact arity.
	// Do not silently accept more fmt behavior than this local reporter tested.
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		e.reject(n, "local formatted reporter requires direct arguments and a constant format")
	}
	tv := e.p.Info.Types[n.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		e.reject(n.Args[0], "local formatted reporter requires a constant format")
	}
	format := constant.StringVal(tv.Value)
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) || (format[i] != '%' && format[i] != 's' && format[i] != 'd') {
			e.reject(n, "local formatted reporter only lowers %s, %d, and %%")
		}
	}
	e.c.usesSlice = true
	dst := e.object(p.sink, p.sink.Name())
	// Compute all caller arguments and the formatted result before reading or
	// replacing the captured slice header. Ordinary emitted names are g_…
	// and cannot collide with the compiler's _g_report_line.
	return "{ let _g_report_line = crate::go_string::Str::new(&" + e.formatBytes(n, false) +
		"); " + dst + " = " + dst + ".clone().append_values(vec![_g_report_line], 16, true); }"
}
