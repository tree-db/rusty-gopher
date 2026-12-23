package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Supply the actual typed provider objects with their existing prepared
// bodies. Their names alone never authorize a captured receiver or read.
type rectangularSharedRoles struct {
	row, span, get, stringer, copy, set, fill *types.Func
}

type preparedRectangularSharedChecker struct {
	p         *Package
	seed      *preparedBoundedIntMatrixSeed
	row       *concreteSharedScalarSliceValue
	check     *ast.FuncLit
	checkBind *ast.AssignStmt
	helper    *types.Var
	formal    *types.Var
	owner     *types.Var
	handle    *types.Var
	jagged    *ast.CallExpr
	pairPrint *ast.CallExpr
	matrixPrint *ast.CallExpr
	equalities map[*ast.CallExpr]bool
	safeRows    map[*ast.IndexExpr]bool
	reads       map[*ast.CallExpr]*types.Func
	invocations map[*ast.CallExpr]bool
	diagnostics map[*ast.CallExpr]bool
	testSelectors map[*ast.SelectorExpr]bool
}

func rectangularPreparedRoles(p *Package, row *concreteSharedScalarSliceValue, roles rectangularSharedRoles,
	prepared map[*ast.FuncDecl]preparedSharedValueSliceBody) bool {
	available := map[*types.Func]bool{}
	for d, body := range prepared {
		obj, _ := p.Info.Defs[d.Name].(*types.Func)
		if obj != nil && body.code != "" {
			available[obj.Origin()] = true
		}
	}
	slice, item, integer := types.NewSlice(types.Typ[types.Int]), row.element, types.Typ[types.Int]
	tests := []struct {
		fn *types.Func
		in []types.Type
		out types.Type
	}{
		{roles.row, []types.Type{integer}, slice},
		{roles.span, []types.Type{integer, integer, integer}, slice},
		{roles.get, []types.Type{integer, integer}, item},
		{roles.stringer, nil, types.Typ[types.String]},
		{roles.copy, nil, row.named},
		{roles.set, []types.Type{integer, integer, item}, nil},
		{roles.fill, []types.Type{integer, integer, integer, integer, item}, nil},
	}
	seen := map[*types.Func]bool{}
	for _, t := range tests {
		if t.fn == nil || seen[t.fn.Origin()] || !available[t.fn.Origin()] {
			return false
		}
		var bound *types.Func
		for i := 0; i < row.named.NumMethods(); i++ {
			m := row.named.Method(i)
			if m.Origin() == t.fn.Origin() {
				bound = m
				break
			}
		}
		if bound == nil {
			return false
		}
		sig := bound.Type().(*types.Signature)
		if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), row.named) ||
			sig.Variadic() || sig.Params().Len() != len(t.in) {
			return false
		}
		for i, typ := range t.in {
			if !types.Identical(sig.Params().At(i).Type(), typ) {
				return false
			}
		}
		if t.out == nil {
			if sig.Results().Len() != 0 {
				return false
			}
		} else if sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), t.out) {
			return false
		}
		seen[t.fn.Origin()] = true
	}
	return true
}

func rectangularDirectMethod(p *Package, call *ast.CallExpr, recv *types.Var, want *types.Func) *ast.Ident {
	if call == nil || call.Ellipsis.IsValid() || recv == nil || want == nil {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != recv {
		return nil
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		!types.Identical(m.Recv(), recv.Type()) {
		return nil
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Origin() != want.Origin() {
		return nil
	}
	sig, _ := m.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != len(call.Args) {
		return nil
	}
	return closedPairIdent(sel.X)
}

func correlatedRectangularFactory(p *Package, domain *closedSubtestIntPairDomain,
	call *ast.CallExpr, q preparedSharedValueConstructor) bool {
	if q.fn == nil || q.row == nil || q.source == "" || call == nil || call.Ellipsis.IsValid() ||
		!domain.observes(p, call) || len(call.Args) != q.fn.Type().(*types.Signature).Params().Len() ||
		!types.Identical(p.Info.TypeOf(call), q.row.named) {
		return false
	}
	f, inst := sharedValueGenericFunction(p, call.Fun, 1)
	if f != q.fn || !types.Identical(inst.TypeArgs.At(0), q.row.element) {
		return false
	}
	if q.usesHelper {
		if len(call.Args) != 3 || p.Info.Types[ast.Unparen(call.Args[2])].Value == nil {
			return false
		}
	} else if len(call.Args) != 2 {
		return false
	}
	return true
}

func correlatedRectangularJagged(p *Package, seed *preparedBoundedIntMatrixSeed,
	call *ast.CallExpr, q *preparedSharedValueJagged) bool {
	if q == nil || q.fn == nil || q.row == nil || q.source == "" || call == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != 3 ||
		!seed.domain.observes(p, call) || listIdent(p.Info, call.Args[2]) != seed.owner ||
		!types.Identical(p.Info.TypeOf(call), q.row.named) {
		return false
	}
	f, inst := sharedValueGenericFunction(p, call.Fun, 3)
	return f == q.fn && types.Identical(inst.TypeArgs.At(q.outer), plainMatrixSeedSlice(2)) &&
		types.Identical(inst.TypeArgs.At(q.inner), plainMatrixSeedSlice(1)) &&
		types.Identical(inst.TypeArgs.At(q.element), q.row.element)
}

func rectangularExprCall(stmt ast.Stmt) *ast.CallExpr {
	x, _ := stmt.(*ast.ExprStmt)
	if x == nil {
		return nil
	}
	return sharedValueSliceConstructorCall(x.X)
}

// The initial range header remains fixed. A nested function, address or
// assignment must not change the particular row index used by a read.
func rectangularImmutableIndex(p *Package, r *ast.RangeStmt, v *types.Var) bool {
	ok := true
	mutable := func(x ast.Expr) bool {
		return p.Info.Uses[closedPairIdent(x)] == v
	}
	ast.Inspect(r.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		switch s := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			ok = false
		case *ast.AssignStmt:
			for _, lhs := range s.Lhs {
				ok = ok && !mutable(lhs)
			}
		case *ast.RangeStmt:
			ok = !mutable(s.Key) && !mutable(s.Value)
		case *ast.IncDecStmt:
			ok = !mutable(s.X)
		case *ast.UnaryExpr:
			ok = s.Op != token.AND || !mutable(s.X)
		}
		return ok
	})
	return ok
}

func rectangularGoSprint(c *Compiler, p *Package, call *ast.CallExpr, arg types.Type) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), arg) || !goStr(p.Info.TypeOf(call)) {
		return false
	}
	fn := c.standardImportedFunc(p, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "fmt" &&
		fn.Name() == "Sprint" && fn.Pkg().Scope().Lookup("Sprint") == fn
}

// Bind the first completed rectangular source shape. Its callback is a
// value-parameter local helper, not a retained function or general record
// interface. All non-seed matrix uses are closed below; no raw row alias,
// mutable capture, or caller replacement is inferred from the test name.
func (c *Compiler) prepareRectangularSharedChecker(seed *preparedBoundedIntMatrixSeed,
	plain, filled preparedSharedValueConstructor, jagged *preparedSharedValueJagged,
	roles rectangularSharedRoles, bodies map[*ast.FuncDecl]preparedSharedValueSliceBody) *preparedRectangularSharedChecker {
	if seed == nil || seed.p == nil || seed.domain == nil || plain.row == nil ||
		plain.row.element != types.Typ[types.Int] || plain.row != filled.row ||
		jagged == nil || jagged.row != plain.row || !rectangularPreparedRoles(seed.p, plain.row, roles, bodies) {
		return nil
	}
	p, domain, row := seed.p, seed.domain, plain.row
	child := domain.child.Body
	if len(child.List) < 10 || child.List[1] != seed.define || child.List[2] != seed.loop {
		return nil
	}
	q := &preparedRectangularSharedChecker{p: p, seed: seed, row: row,
		equalities: map[*ast.CallExpr]bool{}, safeRows: map[*ast.IndexExpr]bool{},
		reads: map[*ast.CallExpr]*types.Func{}, invocations: map[*ast.CallExpr]bool{}, diagnostics: map[*ast.CallExpr]bool{},
		testSelectors: map[*ast.SelectorExpr]bool{}}
	sig := (Emitter{p: p}).subtestCallbackSignature(domain.child)
	if sig == nil {
		return nil
	}
	q.handle = sig.Params().At(0)
	q.checkBind, _ = child.List[3].(*ast.AssignStmt)
	local, body := listAssign(child.List[3], token.DEFINE)
	helperID := closedPairIdent(local)
	q.helper, _ = p.Info.Defs[helperID].(*types.Var)
	q.check, _ = ast.Unparen(body).(*ast.FuncLit)
	if q.helper == nil || q.check == nil || q.check.Body == nil {
		return nil
	}
	checkSig, _ := p.Info.TypeOf(q.check).(*types.Signature)
	if checkSig == nil || checkSig.Variadic() || checkSig.Params().Len() != 1 ||
		checkSig.Results().Len() != 0 || !types.Identical(checkSig.Params().At(0).Type(), row.named) ||
		!types.Identical(q.helper.Type(), checkSig) {
		return nil
	}
	q.formal = checkSig.Params().At(0)
	created, rhs := listAssign(child.List[4], token.DEFINE)
	q.owner, _ = p.Info.Defs[closedPairIdent(created)].(*types.Var)
	if q.owner == nil || !types.Identical(q.owner.Type(), row.named) ||
		!correlatedRectangularFactory(p, domain, sharedValueSliceConstructorCall(rhs), plain) {
		return nil
	}
	helperUses, ownerUses := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
	for i := 0; i < 3; i++ {
		call := rectangularExprCall(child.List[6+i])
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
			listIdent(p.Info, call.Fun) != q.helper || !types.Identical(p.Info.TypeOf(call.Args[0]), row.named) {
			return nil
		}
		helperUses[closedPairIdent(call.Fun)], q.invocations[call] = true, true
		switch i {
		case 0:
			if listIdent(p.Info, call.Args[0]) != q.owner {
				return nil
			}
			ownerUses[closedPairIdent(call.Args[0])] = true
		case 1:
			copyCall := sharedValueSliceConstructorCall(call.Args[0])
			id := rectangularDirectMethod(p, copyCall, q.owner, roles.copy)
			if id == nil {
				return nil
			}
			ownerUses[id] = true
		case 2:
			q.jagged = sharedValueSliceConstructorCall(call.Args[0])
			if !correlatedRectangularJagged(p, seed, q.jagged, jagged) {
				return nil
			}
		}
	}
	changed, newOwner := matrixSeedStore(p, child.List[9])
	if listIdent(p.Info, changed) != q.owner ||
		!correlatedRectangularFactory(p, domain, sharedValueSliceConstructorCall(newOwner), filled) {
		return nil
	}
	ownerUses[closedPairIdent(changed)] = true

	// The callback runs synchronously after both scalar dimensions and
	// all rows have been installed. Record only exact direct test calls,
	// checked original value methods, and one canonical fmt/reflect use.
	helperCalls := map[*ast.CallExpr]bool{}
	formalUses, handleUses := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
	up := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(child, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			up[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	ok := true
	ast.Inspect(q.check.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			ok = false
		case *ast.UnaryExpr:
			ok = x.Op != token.AND
		case *ast.CallExpr:
			for _, method := range []*types.Func{roles.row, roles.span, roles.get, roles.stringer} {
				if id := rectangularDirectMethod(p, x, q.formal, method); id != nil {
					formalUses[id], q.reads[x], helperCalls[x] = true, method, true
					return true
				}
			}
			for _, method := range []string{"Helper", "Errorf"} {
				if marker := rectangularTestHandleCall(p, x, q.handle, method); marker != nil {
					handleUses[marker], helperCalls[x] = true, true
					return true
				}
			}
			if len(x.Args) == 2 && !x.Ellipsis.IsValid() && workerStockCall(c, p, x, "reflect", "DeepEqual") &&
				types.Identical(p.Info.TypeOf(x.Args[0]), plainMatrixSeedSlice(1)) &&
				types.Identical(p.Info.TypeOf(x.Args[1]), plainMatrixSeedSlice(1)) {
				helperCalls[x] = true // validated against the actual row below
				q.equalities[x] = false
				return true
			}
			if rectangularGoSprint(c, p, x, plainMatrixSeedSlice(2)) &&
				listIdent(p.Info, x.Args[0]) == seed.owner && q.matrixPrint == nil {
				q.matrixPrint, helperCalls[x] = x, true
				return true
			}
			ok = false
		case *ast.Ident:
			v, _ := p.Info.Uses[x].(*types.Var)
			if v == q.formal && !formalUses[x] || v == q.handle && !handleUses[x] {
				ok = false
			}
			if v != nil && v.Pos() < q.check.Pos() &&
				v != q.formal && v != q.handle && v != seed.owner && v != domain.width && v != domain.height {
				ok = false
			}
		}
		return ok
	})
	if !ok || len(q.equalities) != 2 || q.matrixPrint == nil {
		return nil
	}
	nameCall := sharedValueSliceConstructorCall(domain.run.Args[0])
	if !rectangularGoSprint(c, p, nameCall, types.NewArray(types.Typ[types.Int], 2)) ||
		listIdent(p.Info, nameCall.Args[0]) != domain.row {
		return nil
	}
	q.pairPrint = nameCall

	// After the independently certified seed, rows and its live headers
	// may only be ranged, compared, displayed or passed to the checked
	// original copy constructor. No post-seed alias can mutate them.
	ranges := map[*ast.RangeStmt]*types.Var{}
	ast.Inspect(child, func(n ast.Node) bool {
		if n == seed.define || n == seed.loop || !ok {
			return false
		}
		if r, yes := n.(*ast.RangeStmt); yes && listIdent(p.Info, r.X) == seed.owner {
			v := matrixSeedRangeIndex(p, r)
			if v == nil || !rectangularImmutableIndex(p, r, v) {
				ok = false
				return false
			}
			ranges[r] = v
		}
		return ok
	})
	boundedRow := func(ix *ast.IndexExpr) bool {
		for at := up[ix]; at != nil; at = up[at] {
			if r, yes := at.(*ast.RangeStmt); yes && ranges[r] != nil && matrixSeedIndex(p, ix, seed.owner, ranges[r]) {
				return true
			}
		}
		return false
	}
	ast.Inspect(child, func(n ast.Node) bool {
		if n == seed.define || n == seed.loop || !ok {
			return false
		}
		if call, yes := n.(*ast.CallExpr); yes {
			// An active subtest's real handle is supplied by the testing
			// framework. Record only its supported direct calls; a promoted
			// stock method's selector does not dereference an unknown owner.
			for _, method := range []string{"Helper", "Errorf"} {
				if rectangularTestHandleCall(p, call, q.handle, method) != nil {
					sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					q.testSelectors[sel] = true
				}
			}
			for _, method := range []*types.Func{roles.set, roles.get, roles.fill} {
				if id := rectangularDirectMethod(p, call, q.owner, method); id != nil {
					ownerUses[id] = true
				}
			}
		}
		id, yes := n.(*ast.Ident)
		if !yes {
			return true
		}
		switch p.Info.Uses[id] {
		case q.helper:
			ok = helperUses[id]
		case q.owner:
			ok = ownerUses[id]
		case seed.owner:
			switch host := up[id].(type) {
			case *ast.RangeStmt:
				ok = ranges[host] != nil && host.X == id
			case *ast.CallExpr:
				ok = host == q.matrixPrint && host.Args[0] == id ||
					host == q.jagged && host.Args[2] == id
			case *ast.IndexExpr:
				ok = host.X == id && boundedRow(host)
				if !ok {
					break
				}
				switch sink := up[host].(type) {
				case *ast.RangeStmt:
					ok = sink.X == host
				case *ast.CallExpr:
					if _, match := q.equalities[sink]; match && sink.Args[1] == host {
						read := sharedValueSliceConstructorCall(sink.Args[0])
						m := q.reads[read]
						ok = m == roles.row || m == roles.span
						if ok {
							q.equalities[sink] = true
						}
					} else {
						ok = helperCalls[sink] && rectangularTestHandleCall(p, sink, q.handle, "Errorf") != nil &&
							len(sink.Args) == 4 && sink.Args[3] == host && rectangularBareRowDiagnostic(p, sink)
						if ok {
							read := sharedValueSliceConstructorCall(sink.Args[2])
							m := q.reads[read]
							ok = m == roles.row || m == roles.span
							if ok {
								q.diagnostics[sink] = true
							}
						}
					}
				default:
					ok = false
				}
				if ok {
					q.safeRows[host] = true
				}
			default:
				ok = false
			}
		}
		return ok
	})
	for _, exact := range q.equalities {
		ok = ok && exact
	}
	if !ok || len(q.diagnostics) != 2 {
		return nil
	}
	return q
}

func rectangularTestHandleCall(p *Package, call *ast.CallExpr, handle *types.Var, method string) *ast.Ident {
	if call == nil || !exactMatrixTestMethod(p, call, method, handle) {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return closedPairIdent(sel.X)
}

func rectangularBareRowDiagnostic(p *Package, n *ast.CallExpr) bool {
	v := p.Info.Types[ast.Unparen(n.Args[0])].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	text := constant.StringVal(v)
	verbs := ""
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		i++
		if i >= len(text) {
			return false
		}
		if text[i] != '%' {
			verbs += string(text[i])
		}
	}
	return verbs == "dvv" && types.Identical(p.Info.TypeOf(n.Args[1]), types.Typ[types.Int]) &&
		types.Identical(p.Info.TypeOf(n.Args[2]), plainMatrixSeedSlice(1)) &&
		types.Identical(p.Info.TypeOf(n.Args[3]), plainMatrixSeedSlice(1))
}

// Dormant expression/rendering pieces. A future emitter must bind these
// exact sites and the same source-linked receiver, and select its existing
// integer-slice/ragged-int print runtime before using the generated code.
func (q *preparedRectangularSharedChecker) rowEquality(call *ast.CallExpr, left, right string) string {
	if q == nil || !q.equalities[call] || left == "" || right == "" {
		return ""
	}
	return "{ let _g_deq_a = " + left + "; let _g_deq_b = " + right +
		"; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
}

func (q *preparedRectangularSharedChecker) sprint(call *ast.CallExpr, operand string) string {
	if q == nil || call == nil || operand == "" {
		return ""
	}
	if call == q.matrixPrint {
		return "{ let _g_matrix = " + operand +
			"; let mut _g_text = Vec::<u8>::new(); crate::go_slice::append_print_ragged_ints(&mut _g_text, &_g_matrix); crate::go_string::Str::new(&_g_text) }"
	}
	if call == q.pairPrint {
		return "{ let _g_pair = " + operand +
			"; crate::go_string::Str::new(format!(\"[{} {}]\", _g_pair[0], _g_pair[1]).as_bytes()) }"
	}
	return ""
}

// A future normal test emitter can take this bounded read certificate into
// its existing sibling-order classifier without treating any arbitrary
// matrix index as total. Ownership is tied to one typed package and test.
func (q *preparedRectangularSharedChecker) safeRowRead(e Emitter, ix *ast.IndexExpr) bool {
	return q != nil && e.test && e.p == q.p && e.testHandles[q.handle] && q.safeRows[ix]
}

// Only the exact original direct testing calls on the currently live
// synchronous subtest handle are free of an unknown receiver dereference.
// The ordinary sibling-order classifier still checks all actual arguments.
func (q *preparedRectangularSharedChecker) safeTestSelector(e Emitter, sel *ast.SelectorExpr) bool {
	return q != nil && e.test && e.p == q.p && e.testHandles[q.handle] && q.testSelectors[sel]
}

// The actual local helper is borrowed synchronously for its three direct
// calls. The returned body must come from the original Go statements and
// ordinary active test context; no new standalone callback ABI is implied.
func (q *preparedRectangularSharedChecker) localCheckerBinding(e Emitter, assign *ast.AssignStmt,
	ownerRust, body string) string {
	if q == nil || !e.test || e.p != q.p || !e.testHandles[q.handle] || assign != q.checkBind ||
		ownerRust == "" || body == "" {
		return ""
	}
	return "let mut " + name(q.helper.Name()) + " = |" + name(q.formal.Name()) + ": " +
		ownerRust + "| {\n" + body + "};\n"
}

func (q *preparedRectangularSharedChecker) localCheckerInvoke(e Emitter, call *ast.CallExpr, arg string) string {
	if q == nil || !e.test || e.p != q.p || !e.testHandles[q.handle] || !q.invocations[call] || arg == "" {
		return ""
	}
	return "{ let _g_checked_owner = " + arg + "; " + name(q.helper.Name()) + "(_g_checked_owner); }\n"
}
