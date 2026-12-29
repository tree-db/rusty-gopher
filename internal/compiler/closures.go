package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A type-switch binding is implicit for each case, rather than a Defs
// entry on the switch identifier. A direct call moved into generated
// code must not resolve its captured storage by that new Rust spelling.
func (e Emitter) implicitCaptureShadow(c *ast.CaseClause, captured, callee *types.Var) *ast.CallExpr {
	v, _ := e.p.Info.Implicits[c].(*types.Var)
	if v == nil || captured == nil || v == captured || v.Name() != captured.Name() {
		return nil
	}
	var shadowed *ast.CallExpr
	for _, s := range c.Body {
		ast.Inspect(s, func(n ast.Node) bool {
			if shadowed != nil {
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && e.p.Info.ObjectOf(id) == callee {
					shadowed = call
					return false
				}
			}
			return true
		})
		if shadowed != nil {
			return shadowed
		}
	}
	return nil
}

// An ordinary closure may still borrow a binding the recursive call needs
// exclusively. Prove the common disjoint straight-line case by statement
// order. A use in another local closure or the same statement
// (including a loop) as recursion is not a proof of disjoint lifetimes.
func (e Emitter) possibleRecursiveOverlap(f *ast.FuncDecl, found map[*types.Var]*ast.FuncLit, direct map[*ast.Ident]bool) map[*ast.FuncLit]bool {
	p := e.recursiveLocal
	overlap := map[*ast.FuncLit]bool{}
	if p == nil {
		return overlap
	}
	var recursiveCalls []token.Pos
	calls := map[*types.Var][]token.Pos{}
	for id := range direct {
		if v, ok := e.p.Info.Uses[id].(*types.Var); ok {
			if found[v] != nil {
				calls[v] = append(calls[v], id.Pos())
			}
			if v == p.v && (id.Pos() < p.body.Pos() || id.Pos() >= p.body.End()) {
				recursiveCalls = append(recursiveCalls, id.Pos())
			}
		}
	}
	top := func(pos token.Pos) int {
		for i, stmt := range f.Body.List {
			if stmt.Pos() <= pos && pos < stmt.End() {
				return i
			}
		}
		return -1
	}
	for v, fn := range found {
		for _, rec := range recursiveCalls {
			if rec < fn.Pos() {
				continue // Before the ordinary closure exists.
			}
			recStmt := top(rec)
			for _, use := range calls[v] {
				useStmt := top(use)
				if useStmt < 0 || recStmt < 0 || useStmt >= recStmt {
					overlap[fn] = true
					break
				}
				for _, nested := range found {
					if nested.Pos() <= use && use < nested.End() {
						overlap[fn] = true
						break
					}
				}
			}
		}
	}
	return overlap
}

func (e *Emitter) findClosures(f *ast.FuncDecl) map[*types.Var]*ast.FuncLit {
	e.liveStoredClosureInputs = nil
	// Specialized observers own their literals. The original body still
	// determines how ordinary closures are called and what they capture.
	discovery := f.Body
	if p := e.externalUnitPanic; p != nil {
		discovery = p.closureScan(f).Body
	}
	info := e.p.Info
	found := map[*types.Var]*ast.FuncLit{}
	owners := map[*ast.FuncLit]*types.Var{}
	direct := map[*ast.Ident]bool{}
	recordCall := func(call *ast.CallExpr) {
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			direct[id] = true
		}
	}
	var order []*ast.FuncLit
	ast.Inspect(discovery, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			recordCall(x)
		case *ast.AssignStmt:
			if e.stockASCIIRuneMapDeclaration(f, x) {
				return false
			}
			// This finite yield literal is consumed by the already checked
			// selected Example's Collect lowering, not by a Rust closure.
			if plan := e.c.exampleIntCollectBindings[x]; e.example && plan != nil && plan.producer == x {
				return false
			}
			if plan := e.c.exampleIntAppendSeqBindings[x]; e.example && plan != nil && plan.producer == x {
				return false
			}
			if e.c.privateIntSnapshotDecls[x] || e.scannerDelimiters != nil && e.scannerDelimiters.declarations[x] {
				return false
			}
			if x.Tok == token.DEFINE && len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				if id, ok := x.Lhs[0].(*ast.Ident); ok {
					if fn, ok := ast.Unparen(x.Rhs[0]).(*ast.FuncLit); ok {
						if e.c.jsonV1PullNodes[fn] != nil { return false }
						// A typed retained literal is stored as a nullable handle,
						// not an inline-only closure. Keep inspecting its body.
						if q := e.c.ordinaryRetainedOptions[e.p.Type]; e.genericName == "" && q != nil && q.literals[fn] != nil {
							return true
						}
						if v, ok := info.Defs[id].(*types.Var); ok {
							if _, reporter := e.formatReporters[v]; reporter {
								return false
							}
							found[v] = fn
							owners[fn] = v
							order = append(order, fn)
						}
					}
				}
			}
		}
		return true
	})
	if len(found) == 0 {
		return found
	}
	if discovery != f.Body {
		// The panic plan removes statements only from discovery. Its
		// emitter still lowers their original ordinary call sites.
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				recordCall(call)
			}
			return true
		})
	}
	var sortBorrowed map[*types.Var]bool
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && found[v] != nil {
				if e.stockOSExpandRef(id, v) {
					return true // a proved noncapturing mapper is borrowed for one call
				}
				if e.isLocalSortClosureRef(id) {
					if sortBorrowed == nil {
						sortBorrowed = make(map[*types.Var]bool)
					}
					sortBorrowed[v] = true
				} else if !direct[id] {
					e.reject(id, "local inline closure can only be called directly")
				}
			}
		}
		return true
	})
	captured := map[*types.Var]bool{}
	capturesByLiteral := map[*ast.FuncLit][]*types.Var{}
	exclusive := map[*types.Var]bool{}
	if p := e.recursiveLocal; p != nil {
		for _, v := range p.captures {
			exclusive[v] = !p.sharedCaptures[v]
		}
	}
	sortOverlapSites := direct
	if e.recursiveLocal != nil && len(e.c.sortClosureRefs) != 0 {
		sortOverlapSites = make(map[*ast.Ident]bool, len(direct))
		for id := range direct {
			sortOverlapSites[id] = true
		}
		for id := range e.c.sortClosureRefs {
			if id.Pos() >= f.Body.Pos() && id.Pos() < f.Body.End() && e.isLocalSortClosureRef(id) {
				sortOverlapSites[id] = true
			}
		}
	}
	recOverlap := e.possibleRecursiveOverlap(f, found, sortOverlapSites)
	var overlapCapture ast.Node
	for _, fn := range order {
		sig := info.TypeOf(fn).(*types.Signature)
		if sig.Variadic() || sig.Results().Len() > 1 || (sig.Results().Len() == 1 && sig.Results().At(0).Name() != "") {
			e.reject(fn, "local inline closure requires fixed parameters and at most one unnamed result")
		}
		for i := 0; i < sig.Params().Len(); i++ {
			p := sig.Params().At(i)
			if standardTestT(p.Type()) && len(e.testHandles) == 0 {
				e.reject(fn, "local test helper requires a current testing.T handle")
			}
			if p.Name() == "" || p.Name() == "_" || e.slots[p] {
				e.reject(fn, "local inline closure requires named non-addressed parameters")
			}
		}
		e.checkSearchCaptures(fn)
		seen := map[*types.Var]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				e.reject(n, "nested local inline closures not lowered")
			}
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok && v.Parent() != e.p.Type.Scope() && (v.Pos() < fn.Pos() || v.Pos() >= fn.End()) {
					if found[v] != nil {
						// A longer-lived Rust capture of this closure may
						// overlap SortFunc's short mutable borrow. Do not
						// infer a borrowing order from lexical names or
						// pretend a temporary copy is the same callback.
						if sortBorrowed[v] {
							e.reject(id, "slices.SortFunc comparator cannot be captured by another local closure")
						}
						if !direct[id] || v.Pos() >= fn.Pos() {
							e.reject(id, "closure may call only earlier directly bound closures")
						}
						return true
					}
					if e.slots[v] || e.arraySlots[v] {
						e.reject(id, "capture of an inline closure or address-taken binding is not lowered")
					}
					if overlapCapture == nil && recOverlap[fn] && exclusive[v] {
						overlapCapture = id
					}
					captured[v] = true
					if !seen[v] {
						seen[v] = true
						capturesByLiteral[fn] = append(capturesByLiteral[fn], v)
					}
				}
			}
			return true
		})
	}
	type writtenCapture struct {
		variable *types.Var
		operand ast.Expr
	}
	var writes []writtenCapture
	var write func(ast.Expr)
	write = func(x ast.Expr) {
		if x == nil {
			return
		}
		switch a := ast.Unparen(x).(type) {
		case *ast.Ident:
			if v, ok := info.Uses[a].(*types.Var); ok && captured[v] {
				writes = append(writes, writtenCapture{v, x})
			}
		case *ast.SelectorExpr:
			write(a.X)
		case *ast.IndexExpr:
			write(a.X)
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				write(l)
			}
		case *ast.IncDecStmt:
			write(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				write(x.Key)
				write(x.Value)
			}
		}
		return true
	})
	if len(writes) != 0 {
		reassigned := map[*types.Var]bool{}
		for _, w := range writes {
			reassigned[w.variable] = true
		}
		stillBorrowed := map[*types.Var]bool{}
		for _, lit := range order {
			v, reads := owners[lit], capturesByLiteral[lit]
			needsLive := false
			for _, x := range reads {
				needsLive = needsLive || reassigned[x]
			}
			if needsLive && !sortBorrowed[v] && e.admitLiveStoredScalarClosure(f, v, lit, reads) {
				if e.liveStoredClosureInputs == nil {
					e.liveStoredClosureInputs = make(map[*types.Var][]*types.Var)
				}
				e.liveStoredClosureInputs[v] = reads
				continue
			}
			for _, x := range reads {
				stillBorrowed[x] = true
			}
		}
		for _, w := range writes {
			if stillBorrowed[w.variable] {
				e.reject(w.operand, "local inline closure captures a reassigned binding")
			}
		}
	}
	if overlapCapture != nil {
		e.reject(overlapCapture, "ordinary closure may overlap an exclusive recursive capture borrow")
	}
	return found
}

func standardTestT(t types.Type) bool {
	if t == nil {
		return false
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	n, ok := types.Unalias(p.Elem()).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "testing" && n.Obj().Name() == "T"
}
func (e Emitter) testHandle(x ast.Expr) bool {
	if len(e.testHandles) == 0 {
		return false
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	return e.testHandles[v]
}
func (e Emitter) closureDecl(v *types.Var, fn *ast.FuncLit) string {
	sig := e.p.Info.TypeOf(fn).(*types.Signature)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	if len(e.testHandles) > 0 {
		child.testHandles = map[*types.Var]bool{}
		for t := range e.testHandles {
			child.testHandles[t] = true
		}
	}
	var params []string
	for i := 0; i < sig.Params().Len(); i++ {
		p := sig.Params().At(i)
		if standardTestT(p.Type()) {
			child.testHandles[p] = true
			continue
		}
		if code := e.unitCallableParameter(fn, p); code != "" {
			params = append(params, e.object(p, p.Name())+": "+code)
			continue
		}
		params = append(params, "mut "+name(p.Name())+": "+e.valueType(p.Type(), fn))
	}
	for _, input := range e.liveStoredClosureInputs[v] {
		params = append(params, e.object(input, input.Name())+": "+e.valueType(input.Type(), fn))
	}
	var rt types.Type
	out := ""
	if sig.Results().Len() == 1 {
		rt = sig.Results().At(0).Type()
		out = " -> " + e.valueType(rt, fn)
	}
	return "let mut " + name(v.Name()) + " = |" + strings.Join(params, ", ") + "|" + out + " {\n" + child.seq(fn.Body.List, rt) + terminalSwitchTail(fn.Body, rt != nil) + "};\n"
}
func (e Emitter) markTestFailure() string {
	if e.testContext != "" {
		return e.testContext + ".set(true);"
	}
	if e.readableTestRoot != nil {
		e.readableTestRoot.needsState = true
	}
	if e.useTestCell || len(e.closures) > 0 {
		return "_g_failed.set(true);"
	}
	return "_g_failed = true;"
}

// Go's type checker has already proved that a result-bearing body cannot
// fall out. Rust's synthetic switch breaks can nevertheless give its final
// labeled block unit type. Supply a diverging tail only in this proven case.
func terminalSwitchTail(body *ast.BlockStmt, hasResult bool) string {
	if hasResult && body != nil && finalContainsSwitch(body) {
		return "unreachable!(\"Go exhaustive result switch fell through\");\n"
	}
	return ""
}

func finalContainsSwitch(s ast.Stmt) bool {
	switch n := s.(type) {
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		return true
	case *ast.BlockStmt:
		for i := len(n.List) - 1; i >= 0; i-- {
			if _, empty := n.List[i].(*ast.EmptyStmt); !empty {
				return finalContainsSwitch(n.List[i])
			}
		}
	case *ast.IfStmt:
		return finalContainsSwitch(n.Body) || finalContainsSwitch(n.Else)
	}
	return false
}
