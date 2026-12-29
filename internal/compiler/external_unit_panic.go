package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A selected external test can use a local, synchronous expectation helper.
// The proof owns one helper binding and every use, plus an optional immutable
// table whose current function value is read only through direct calls.
type externalUnitPanicPlan struct {
	binding   *types.Var
	bind      *ast.AssignStmt
	observer  *ast.FuncLit
	deferred  *ast.DeferStmt
	failure   *ast.BlockStmt
	table     *externalUnitPanicTable
	callbacks map[*ast.CallExpr]*ast.FuncLit
	ranged    map[*ast.CallExpr]bool
	panics    map[*ast.CallExpr]bool
}

type externalUnitPanicTable struct {
	bind    *ast.AssignStmt
	name    *types.Var
	loop    *ast.RangeStmt
	current *types.Var
	sig     *types.Signature
	rows    []*ast.FuncLit
}

func (p *externalUnitCallablePlan) addPanicRoot(info *types.Info, file *ast.File, root *ast.FuncDecl, stock *types.Package, targets map[*types.Func]bool) {
	plan := proveExternalUnitPanicRoot(info, file, root, stock, targets)
	if plan == nil {
		return
	}
	if p.panicRoots == nil {
		p.panicRoots = map[*ast.FuncDecl]*externalUnitPanicPlan{}
	}
	p.panicRoots[root] = plan
}

func proveExternalUnitPanicRoot(info *types.Info, file *ast.File, root *ast.FuncDecl, stock *types.Package, targets map[*types.Func]bool) *externalUnitPanicPlan {
	fn, _ := info.Defs[root.Name].(*types.Func)
	if fn == nil || root.Body == nil {
		return nil
	}
	params := fn.Type().(*types.Signature).Params()
	if params.Len() != 1 || !standardTestT(params.At(0).Type()) {
		return nil
	}
	e := Emitter{p: &Package{Info: info}}
	for i, stmt := range root.Body.List {
		if plan := e.proveExternalUnitPanicObserver(stmt, params.At(0)); plan != nil {
			return plan.close(info, file, root, root.Body, stock, targets)
		}
		loop, ok := stmt.(*ast.RangeStmt)
		if !ok || i == 0 {
			continue
		}
		table := proveExternalUnitPanicTable(info, root.Body.List[i-1], loop)
		if table == nil {
			continue
		}
		for _, item := range loop.Body.List {
			if plan := e.proveExternalUnitPanicObserver(item, params.At(0)); plan != nil {
				plan.table = table
				return plan.close(info, file, root, loop.Body, stock, targets)
			}
		}
	}
	return nil
}

func externalUnitPanicLiteralBinding(info *types.Info, stmt ast.Stmt) (*ast.AssignStmt, *types.Var, ast.Expr) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	v, _ := info.Defs[id].(*types.Var)
	if v == nil || id.Name == "_" {
		return nil, nil, nil
	}
	return a, v, ast.Unparen(a.Rhs[0])
}

func externalUnitPanicVoidSignature(typ types.Type, arity int) *types.Signature {
	sig, _ := typ.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != arity || sig.Results().Len() != 0 {
		return nil
	}
	return sig
}

func (e Emitter) proveExternalUnitPanicObserver(stmt ast.Stmt, handle *types.Var) *externalUnitPanicPlan {
	info := e.p.Info
	bind, helper, init := externalUnitPanicLiteralBinding(info, stmt)
	lit, _ := init.(*ast.FuncLit)
	if lit == nil || len(lit.Body.List) != 2 {
		return nil
	}
	sig := externalUnitPanicVoidSignature(info.TypeOf(lit), 1)
	if sig == nil || !types.Identical(helper.Type(), sig) {
		return nil
	}
	param := sig.Params().At(0)
	if externalUnitPanicVoidSignature(param.Type(), 0) == nil {
		return nil
	}
	use, _ := lit.Body.List[1].(*ast.ExprStmt)
	if use == nil {
		return nil
	}
	call, _ := ast.Unparen(use.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() || !e.recoverRef(call.Fun, param) {
		return nil
	}
	deferred, _ := lit.Body.List[0].(*ast.DeferStmt)
	if deferred == nil || len(deferred.Call.Args) != 0 || deferred.Call.Ellipsis.IsValid() {
		return nil
	}
	observer, _ := ast.Unparen(deferred.Call.Fun).(*ast.FuncLit)
	if observer == nil || externalUnitPanicVoidSignature(info.TypeOf(observer), 0) == nil || len(observer.Body.List) != 1 {
		return nil
	}
	guard, _ := observer.Body.List[0].(*ast.IfStmt)
	if guard == nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	initRecover, lhs := e.runtimeErrorShortDeclaration(guard.Init, 1)
	if initRecover == nil {
		return nil
	}
	recoverCall, _ := ast.Unparen(initRecover.Rhs[0]).(*ast.CallExpr)
	cond, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if !e.recoverBuiltin(recoverCall, "recover", 0) || cond == nil || cond.Op != token.EQL ||
		!e.recoverRef(cond.X, info.Defs[lhs[0]]) || !e.nilLiteral(cond.Y) {
		return nil
	}
	failure, _ := guard.Body.List[0].(*ast.ExprStmt)
	if failure == nil {
		return nil
	}
	report, _ := ast.Unparen(failure.X).(*ast.CallExpr)
	if report == nil || len(report.Args) == 0 || report.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := ast.Unparen(report.Fun).(*ast.SelectorExpr)
	if sel == nil || !e.recoverRef(sel.X, handle) {
		return nil
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal || selection.Obj().Name() != "Fatalf" ||
		selection.Obj().Pkg() == nil || selection.Obj().Pkg().Path() != "testing" {
		return nil
	}
	for _, arg := range report.Args {
		if info.Types[arg].Value == nil {
			return nil
		}
	}
	return &externalUnitPanicPlan{binding: helper, bind: bind, observer: lit, deferred: deferred, failure: guard.Body}
}

func proveExternalUnitPanicTable(info *types.Info, stmt ast.Stmt, loop *ast.RangeStmt) *externalUnitPanicTable {
	bind, table, init := externalUnitPanicLiteralBinding(info, stmt)
	lit, _ := init.(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) == 0 || loop.Tok != token.DEFINE {
		return nil
	}
	key, _ := loop.Key.(*ast.Ident)
	value, _ := loop.Value.(*ast.Ident)
	ref, _ := ast.Unparen(loop.X).(*ast.Ident)
	if key == nil || key.Name != "_" || value == nil || value.Name == "_" || info.Uses[ref] != table {
		return nil
	}
	current, _ := info.Defs[value].(*types.Var)
	slice, _ := table.Type().(*types.Slice)
	if current == nil || slice == nil || !types.Identical(current.Type(), slice.Elem()) {
		return nil
	}
	sig, _ := slice.Elem().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Results().Len() != 1 || sig.Params().Len() != 2 {
		return nil
	}
	word := sig.Results().At(0).Type()
	if word != types.Typ[types.Uint64] || sig.Results().At(0).Name() != "" {
		return nil
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if sig.Params().At(i).Type() != word {
			return nil
		}
	}
	out := &externalUnitPanicTable{bind: bind, name: table, loop: loop, current: current, sig: sig}
	for _, elt := range lit.Elts {
		row, _ := ast.Unparen(elt).(*ast.FuncLit)
		if row == nil || !types.Identical(sig, info.TypeOf(row)) {
			return nil
		}
		rowSig := info.TypeOf(row).(*types.Signature)
		for i := 0; i < rowSig.Params().Len(); i++ {
			if name := rowSig.Params().At(i).Name(); name == "" || name == "_" {
				return nil
			}
		}
		if rowSig.Results().At(0).Name() != "" {
			return nil
		}
		out.rows = append(out.rows, row)
	}
	return out
}

func (p *externalUnitPanicPlan) close(info *types.Info, file *ast.File, root *ast.FuncDecl, block *ast.BlockStmt, stock *types.Package, targets map[*types.Func]bool) *externalUnitPanicPlan {
	p.callbacks = map[*ast.CallExpr]*ast.FuncLit{}
	p.ranged = map[*ast.CallExpr]bool{}
	p.panics = map[*ast.CallExpr]bool{}
	uses := map[*ast.Ident]bool{}
	allowedLiterals := map[*ast.FuncLit]bool{p.observer: true}
	for _, stmt := range block.List {
		x, _ := stmt.(*ast.ExprStmt)
		if x == nil {
			continue
		}
		call, _ := ast.Unparen(x.X).(*ast.CallExpr)
		if call == nil {
			continue
		}
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if info.Uses[id] != p.binding {
			continue
		}
		if len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return nil
		}
		lit, _ := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if lit == nil || externalUnitPanicVoidSignature(info.TypeOf(lit), 0) == nil {
			return nil
		}
		uses[id], p.callbacks[call], allowedLiterals[lit] = true, lit, true
	}
	if len(p.callbacks) == 0 {
		return nil
	}
	// Callbacks can depend on local scalars and one current operation.
	// A row has no captured Go variables. Same-file scalar helper calls
	// are checked transitively without opening an opaque callable.
	check := externalUnitPanicBodies{
		p: p, info: info, file: file, stock: stock, targets: targets,
		verified: map[*types.Func]bool{},
	}
	for _, lit := range p.callbacks {
		if !check.body(lit.Body, nil, true) {
			return nil
		}
	}
	if table := p.table; table != nil {
		for _, row := range table.rows {
			if !check.body(row.Body, row, true) {
				return nil
			}
		}
	}
	valid := true
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.DeferStmt:
			valid = x == p.deferred
		case *ast.CallExpr:
			if p.table == nil {
				break
			}
			id, _ := ast.Unparen(x.Fun).(*ast.Ident)
			if info.Uses[id] == p.table.current && len(x.Args) == 2 && !x.Ellipsis.IsValid() {
				uses[id], p.ranged[x] = true, true
			}
		case *ast.Ident:
			switch v := info.Uses[x]; {
			case v == p.binding:
				valid = uses[x]
			case p.table != nil && v == p.table.name:
				valid = x == ast.Unparen(p.table.loop.X)
			case p.table != nil && v == p.table.current:
				valid = uses[x]
			}
		}
		return valid
	})
	if !valid {
		return nil
	}
	// The ordinary closure discovery sees the rest of the root. The
	// consumed range may only contain the exactly checked literals.
	if table := p.table; table != nil {
		ast.Inspect(table.loop.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				valid = valid && allowedLiterals[x]
				return false
			case *ast.BranchStmt, *ast.GoStmt, *ast.LabeledStmt:
				valid = false
			}
			return valid
		})
	}
	if !valid {
		return nil
	}
	return p
}

type externalUnitPanicBodies struct {
	p        *externalUnitPanicPlan
	info     *types.Info
	file     *ast.File
	stock    *types.Package
	targets  map[*types.Func]bool
	verified map[*types.Func]bool
}

func externalUnitPanicScalar(typ types.Type) bool {
	basic, _ := types.Unalias(typ).(*types.Basic)
	return basic != nil && basic.Info()&(types.IsInteger|types.IsBoolean|types.IsString) != 0
}

func (q externalUnitPanicBodies) body(body *ast.BlockStmt, local ast.Node, panics bool) bool {
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			valid = q.call(x, panics)
		case *ast.Ident:
			if v, ok := q.info.ObjectOf(x).(*types.Var); ok && x.Name != "_" {
				if q.p.table != nil && v == q.p.table.current && local == nil {
					break
				}
				valid = externalUnitPanicScalar(v.Type()) &&
					(local == nil || v.Pos() >= local.Pos() && v.Pos() < local.End())
			}
		case *ast.SelectorExpr:
			binding, _ := ast.Unparen(x.X).(*ast.Ident)
			pkg, _ := q.info.Uses[binding].(*types.PkgName)
			fn, _ := q.info.Uses[x.Sel].(*types.Func)
			valid = pkg != nil && fn != nil && pkg.Imported() == fn.Pkg() && q.info.Selections[x] == nil
		case *ast.AssignStmt:
			valid = x.Tok == token.DEFINE || x.Tok == token.ASSIGN
		case *ast.BinaryExpr:
			switch x.Op {
			case token.QUO, token.REM:
				rhs := q.info.Types[x.Y].Value
				valid = rhs != nil && constant.Sign(rhs) != 0
			case token.SHL, token.SHR:
				valid = false
			}
		case *ast.UnaryExpr:
			valid = x.Op == token.NOT || x.Op == token.XOR || x.Op == token.ADD || x.Op == token.SUB
		case *ast.BlockStmt, *ast.ExprStmt, *ast.ReturnStmt, *ast.IfStmt,
			*ast.BasicLit, *ast.ParenExpr, *ast.EmptyStmt, nil:
		default:
			valid = false
		}
		return valid
	})
	return valid
}

func (q externalUnitPanicBodies) call(call *ast.CallExpr, panics bool) bool {
	if call.Ellipsis.IsValid() {
		return false
	}
	if tv := q.info.Types[call.Fun]; tv.IsType() {
		return externalUnitPanicScalar(tv.Type)
	}
	var obj types.Object
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = q.info.Uses[fun]
	case *ast.SelectorExpr:
		obj = q.info.Uses[fun.Sel]
	}
	if obj == types.Universe.Lookup("panic") {
		if panics && len(call.Args) == 1 && types.Identical(types.Default(q.info.TypeOf(call.Args[0])), types.Typ[types.String]) {
			q.p.panics[call] = true
			return true
		}
		return false
	}
	if obj == types.Universe.Lookup("println") {
		return true
	}
	if v, ok := obj.(*types.Var); ok {
		return panics && q.p.table != nil && v == q.p.table.current && len(call.Args) == 2
	}
	fn, _ := obj.(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() {
		return false
	}
	if fn.Pkg() == q.stock {
		return panics && q.targets[fn]
	}
	if verified, seen := q.verified[fn]; seen {
		return verified
	}
	q.verified[fn] = false
	for _, decl := range q.file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if ok && q.info.Defs[f.Name] == fn && f.Body != nil {
			sig := fn.Type().(*types.Signature)
			if sig.Variadic() || sig.TypeParams().Len() != 0 {
				return false
			}
			for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
				for i := 0; i < tuple.Len(); i++ {
					if !externalUnitPanicScalar(tuple.At(i).Type()) {
						return false
					}
				}
			}
			q.verified[fn] = q.body(f.Body, f, false)
			return q.verified[fn]
		}
	}
	return false
}

func (e Emitter) externalUnitPanicCall(call *ast.CallExpr) string {
	p := e.externalUnitPanic
	if p == nil {
		return ""
	}
	if p.panics[call] {
		e.markTypedPanic()
		e.c.externalRuntimeStringPanic = true
		return "crate::go_typed_panic::panic_builtin_str(" + e.eval(call.Args[0], types.Typ[types.String]) + ")"
	}
	if p.ranged[call] {
		e.checkSiblingTrapOrder(call.Args, "test callback arguments mix calls with potentially trapping operands")
		v := p.table.current
		return e.object(v, v.Name()) + "(" + e.eval(call.Args[0], types.Typ[types.Uint64]) + ", " +
			e.eval(call.Args[1], types.Typ[types.Uint64]) + ")"
	}
	if literal := p.callbacks[call]; literal != nil {
		return e.object(p.binding, p.binding.Name()) + "(&mut || {\n" + e.seq(literal.Body.List, nil) + "})"
	}
	return ""
}

func (p *externalUnitPanicPlan) closureScan(f *ast.FuncDecl) *ast.FuncDecl {
	// The original checked body remains the source of emission. Omit only
	// fully consumed statements from the separate closure discovery pass.
	view, body := *f, *f.Body
	body.List = nil
	for _, stmt := range f.Body.List {
		if stmt == p.bind || p.table != nil && (stmt == p.table.bind || stmt == p.table.loop) {
			continue
		}
		if x, ok := stmt.(*ast.ExprStmt); ok {
			if call, ok := ast.Unparen(x.X).(*ast.CallExpr); ok && p.callbacks[call] != nil {
				continue
			}
		}
		body.List = append(body.List, stmt)
	}
	view.Body = &body
	return &view
}

func (e Emitter) externalUnitPanicStatement(stmt ast.Stmt, ret types.Type) string {
	p := e.externalUnitPanic
	if p == nil {
		return ""
	}
	if stmt == p.bind {
		return e.emitExternalUnitPanicObserver(p)
	}
	if table := p.table; table != nil {
		switch stmt {
		case table.bind:
			word := e.valueType(table.sig.Results().At(0).Type(), table.bind)
			var code strings.Builder
			fmt.Fprintf(&code, "let %s: [fn(%s, %s) -> %s; %d] = [\n",
				e.object(table.name, table.name.Name()), word, word, word, len(table.rows))
			for _, row := range table.rows {
				params := e.p.Info.TypeOf(row).(*types.Signature).Params()
				fmt.Fprintf(&code, "|mut %s, mut %s| {\n%s},\n",
					e.object(params.At(0), params.At(0).Name()), e.object(params.At(1), params.At(1).Name()),
					e.seq(row.Body.List, table.sig.Results().At(0).Type()))
			}
			code.WriteString("];\n")
			return code.String()
		case table.loop:
			return fmt.Sprintf("for %s in %s {\n%s}\n",
				e.object(table.current, table.current.Name()), e.object(table.name, table.name.Name()),
				e.seq(table.loop.Body.List, ret))
		}
	}
	return ""
}

func (e Emitter) emitExternalUnitPanicObserver(p *externalUnitPanicPlan) string {
	if len(p.panics) != 0 {
		e.markTypedPanic()
		e.c.externalRuntimeStringPanic = true
	}
	return "let " + e.object(p.binding, p.binding.Name()) + " = |_g_callback: &mut dyn FnMut()| {\n" +
		"match std::panic::catch_unwind(std::panic::AssertUnwindSafe(_g_callback)) {\n" +
		"Ok(()) => {\n" + e.seq(p.failure.List, nil) + "},\n" +
		externalUnitPanicUnwindArms(len(p.panics) != 0) + "}\n};\n"
}
