package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The new lexical block can change an old value before an existing Rust
// trapping operation. Follow only values known to depend on captured writes;
// do not turn unrelated enclosing code into a closed command profile.
func (e Emitter) checkImmediateScalarContinuation(stmt *ast.ExprStmt, lit *ast.FuncLit) {
	info := e.p.Info
	affected := map[*types.Var]bool{}
	rootVar := func(x ast.Expr) *types.Var {
		for {
			switch dst := ast.Unparen(x).(type) {
			case *ast.IndexExpr:
				x = dst.X
			case *ast.SelectorExpr:
				x = dst.X
			default:
				goto target
			}
		}
	target:
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	add := func(x ast.Expr, captured bool) bool {
		v := rootVar(x)
		if v == nil || affected[v] || captured && v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
			return false
		}
		affected[v] = true
		return true
	}
	seedSkip := map[ast.Node]bool{}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if seedSkip[n] {
			return false
		}
		e.markScopedRuntimeSkippedChildren(seedSkip, n, true)
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, dst := range x.Lhs {
				add(dst, true)
			}
		case *ast.IncDecStmt:
			add(x.X, true)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				add(x.Key, true)
				add(x.Value, true)
			}
		}
		return true
	})
	if len(affected) == 0 {
		return
	}
	var root *ast.BlockStmt
	var signature *ast.FuncType
	var ownerLiteral *ast.FuncLit
	var parents map[ast.Node]ast.Node
	inLoop := false
	for _, file := range e.p.Files {
		if stmt.Pos() < file.Pos() || stmt.End() > file.End() {
			continue
		}
		parents = parentNodes(file)
		for n := parents[stmt]; n != nil && root == nil; n = parents[n] {
			switch x := n.(type) {
			case *ast.FuncDecl:
				root, signature = x.Body, x.Type
			case *ast.FuncLit:
				root, signature, ownerLiteral = x.Body, x.Type, x
			case *ast.ForStmt, *ast.RangeStmt:
				inLoop = true // earlier statements can see a prior iteration's write
			}
		}
		break
	}
	if root == nil {
		e.reject(stmt, "immediate scalar closures require an audited lexical continuation")
	}
	// A pointer or slice may have been made before this continuation. A
	// checked index or known extent does not prove exclusive backing.
	shared := map[*types.Var]bool{}
	sharedSkip := map[ast.Node]bool{}
	markShared := func(x ast.Expr) {
		if v := rootVar(x); v != nil {
			shared[v] = true
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if sharedSkip[n] {
			return false
		}
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		e.markScopedRuntimeSkippedChildren(sharedSkip, n, true)
		switch x := n.(type) {
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				markShared(x.X)
			}
		case *ast.SliceExpr:
			if t := info.TypeOf(x.X); t != nil {
				if _, isArray := types.Unalias(t).Underlying().(*types.Array); isArray {
					markShared(x.X)
				}
			}
		}
		return true
	})
	const prefix = "immediate scalar closure continuation requires "
	const independentShared = "addressed or array-backed stores independent of the captured write"
	depends := func(x ast.Node) bool {
		if x == nil {
			return false
		}
		found := false
		ast.Inspect(x, func(n ast.Node) bool {
			if y, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(y) {
				return false
			}
			switch y := n.(type) {
			case *ast.Ident:
				v, _ := info.Uses[y].(*types.Var)
				found = found || affected[v]
			case *ast.FuncLit:
				return false
			}
			return !found
		})
		return found
	}
	// Follow straightforward value copies and assignments, including those
	// whose condition is affected. Fixed point is conservative across joins.
	walk := func(visit func(ast.Node) bool) {
		skip := map[ast.Node]bool{stmt: true}
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil || skip[n] {
				return false
			}
			if _, ok := n.(*ast.FuncLit); ok {
				// Audit the literal node itself without traversing unrelated
				// closures as though their bodies ran in this function.
				if inLoop || n.Pos() >= stmt.End() {
					visit(n)
				}
				return false
			}
			e.markScopedRuntimeSkippedChildren(skip, n, true)
			if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			return (!inLoop && n.Pos() < stmt.End()) || visit(n)
		})
	}
	affectedControl := func(n ast.Node) bool {
		for child := n; parents[child] != nil && parents[child] != root; child = parents[child] {
			switch x := parents[child].(type) {
			case *ast.BinaryExpr:
				if child == x.Y && (x.Op == token.LAND || x.Op == token.LOR) && depends(x.X) {
					return true
				}
			case *ast.IfStmt:
				if (child == x.Body || child == x.Else) && depends(x.Cond) {
					return true
				}
			case *ast.ForStmt:
				if (child == x.Body || child == x.Post) && depends(x.Cond) {
					return true
				}
			case *ast.RangeStmt:
				if child == x.Body && !e.unevaluatedIndexArrayRange(x) && depends(x.X) {
					return true
				}
			case *ast.SwitchStmt:
				if child == x.Body {
					if depends(x.Tag) {
						return true
					}
					// An earlier matching case can prevent any later case
					// (including default) from executing. Conservatively
					// treat a write in any alternative as control-dependent
					// on all of the selection expressions.
					for _, alt := range x.Body.List {
						if c, ok := alt.(*ast.CaseClause); ok {
							for _, label := range c.List {
								if depends(label) {
									return true
								}
							}
						}
					}
				}
			case *ast.CaseClause:
				for _, label := range x.List {
					if depends(label) {
						return true
					}
				}
			}
		}
		return false
	}
	for changed := true; changed; {
		changed = false
		walk(func(n ast.Node) bool {
			set := func(dst []ast.Expr, src []ast.Expr) {
				dynamic := affectedControl(n)
				for _, x := range src {
					dynamic = dynamic || depends(x)
				}
				if dynamic {
					for _, x := range dst {
						changed = add(x, false) || changed
					}
				}
			}
			switch x := n.(type) {
			case *ast.AssignStmt:
				set(x.Lhs, x.Rhs)
			case *ast.ValueSpec:
				for _, id := range x.Names {
					set([]ast.Expr{id}, x.Values)
				}
			case *ast.RangeStmt:
				if !e.unevaluatedIndexArrayRange(x) {
					set([]ast.Expr{x.Key, x.Value}, []ast.Expr{x.X})
				}
			case *ast.IncDecStmt:
				set([]ast.Expr{x.X}, nil)
			}
			return true
		})
	}
	p := scopedRuntimeProof{e: e, prefix: prefix, follow: true, noCopy: true, functions: make(map[*types.Func]bool)}
	facts := e.scopedSliceExtents(root)
	rejectAffectedAliasedStore := func(dst ast.Expr, affectedValue bool) {
		if dst != nil && shared[rootVar(dst)] && (affectedValue || depends(dst)) {
			e.reject(dst, prefix+independentShared)
		}
		for dst != nil {
			switch x := ast.Unparen(dst).(type) {
			case *ast.IndexExpr:
				if t := info.TypeOf(x.X); t != nil {
					if _, slice := types.Unalias(t).Underlying().(*types.Slice); slice && (affectedValue || depends(x)) {
						// Extent proofs say nothing about shared backing storage.
						e.reject(x, prefix+"slice stores independent of the captured write")
					}
				}
				dst = x.X
			case *ast.SelectorExpr:
				dst = x.X
			default:
				return
			}
		}
	}
	walk(func(n ast.Node) bool {
		controlled := affectedControl(n)
		switch x := n.(type) {
		case *ast.FuncLit:
			if e.stockInlineSearchPredicate(x, parents) != nil && depends(x.Body) {
				e.reject(x, prefix+"Search predicates independent of the captured write")
			}
		case *ast.BinaryExpr:
			if controlled || depends(x.Y) {
				e.checkScopedArithmeticOperand(n, prefix)
			}
		case *ast.AssignStmt:
			stored := controlled
			for _, rhs := range x.Rhs {
				stored = stored || depends(rhs)
			}
			for _, dst := range x.Lhs {
				rejectAffectedAliasedStore(dst, stored)
			}
			if controlled || len(x.Rhs) == 1 && depends(x.Rhs[0]) {
				e.checkScopedArithmeticOperand(n, prefix)
			}
		case *ast.IncDecStmt:
			rejectAffectedAliasedStore(x.X, controlled)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				stored := controlled || !e.unevaluatedIndexArrayRange(x) && depends(x.X)
				rejectAffectedAliasedStore(x.Key, stored)
				rejectAffectedAliasedStore(x.Value, stored)
			}
		case *ast.IndexExpr:
			if (controlled || depends(x.X) || depends(x.Index)) && !defaultIntPackageStaticIndex(info, x) {
				b, found := scopedExtentOf(info, x.X, facts)
				i, constant := scopedBound(info, x.Index)
				if !found || !constant || i >= b.length {
					e.reject(x, prefix+"a proved in-bounds index")
				}
			}
		case *ast.SliceExpr:
			if (controlled || depends(x.X) || depends(x.Low) || depends(x.High) || depends(x.Max)) && !scopedSliceInBounds(info, x, facts) {
				e.reject(x, prefix+"proved slice bounds")
			}
		case *ast.TypeAssertExpr:
			if controlled || depends(x.X) {
				e.reject(x, prefix+"no type assertions")
			}
		case *ast.StarExpr:
			if !info.Types[x].IsType() && (controlled || depends(x.X)) {
				e.reject(x, prefix+"no pointer dereference")
			}
		case *ast.SelectorExpr:
			if sel := info.Selections[x]; sel != nil && sel.Indirect() && (controlled || depends(x.X)) {
				e.reject(x, prefix+"no implicit pointer dereference")
			}
		case *ast.BranchStmt:
			if controlled {
				e.reject(x, prefix+"control flow independent of the captured write")
			}
		case *ast.ReturnStmt:
			relevant := controlled
			for _, result := range x.Results {
				relevant = relevant || depends(result)
			}
			if len(x.Results) == 0 && signature != nil && signature.Results != nil {
				for _, field := range signature.Results.List {
					for _, id := range field.Names {
						v, _ := info.Defs[id].(*types.Var)
						relevant = relevant || affected[v]
					}
				}
			}
			if relevant && !e.searchResultOnlyPrinted(ownerLiteral, parents) {
				e.reject(x, prefix+"results independent of the captured write")
			}
		case *ast.CallExpr:
			relevant := controlled || depends(x.Fun)
			for _, arg := range x.Args {
				relevant = relevant || depends(arg)
			}
			if relevant {
				p.call(x, true)
			}
		}
		return true
	})
}

// A stock inline Search predicate may return a bool computed from its own
// locals when the resulting integer is discarded or only displayed. Admit the
// identifier form only: any arithmetic, index, alias, escape or overwrite of
// that result requires a caller analysis this continuation pass does not have.
func (e Emitter) searchResultOnlyPrinted(lit *ast.FuncLit, parents map[ast.Node]ast.Node) bool {
	search := e.stockInlineSearchPredicate(lit, parents)
	if search == nil || search.Args[1] != lit {
		return false
	}
	if stmt, ok := parents[search].(*ast.ExprStmt); ok && stmt.X == search {
		return true
	}
	assign, _ := parents[search].(*ast.AssignStmt)
	if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || assign.Rhs[0] != search {
		return false
	}
	id, _ := assign.Lhs[0].(*ast.Ident)
	if id == nil || id.Name == "_" {
		return false
	}
	info := e.p.Info
	result, _ := info.Defs[id].(*types.Var)
	if result == nil {
		return false
	}
	for use, obj := range info.Uses {
		if obj != result {
			continue
		}
		call, _ := parents[use].(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() {
			return false
		}
		if stmt, ok := parents[call].(*ast.ExprStmt); !ok || stmt.X != call {
			return false
		}
		direct := false
		for _, arg := range call.Args {
			direct = direct || arg == use
		}
		if !direct {
			return false
		}
		if f := e.c.standardImportedFunc(e.p, call); f != nil && f.Pkg().Path() == "fmt" &&
			f.Pkg().Scope().Lookup("Println") == f {
			for _, arg := range call.Args {
				t := info.TypeOf(arg)
				if t == nil {
					return false
				}
				if _, ok := types.Unalias(t).(*types.Basic); !ok {
					return false
				}
			}
			continue
		}
		callee, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if builtin, ok := info.Uses[callee].(*types.Builtin); !ok || (builtin.Name() != "print" && builtin.Name() != "println") {
			return false
		}
	}
	return true
}

func (e Emitter) stockInlineSearchPredicate(lit *ast.FuncLit, parents map[ast.Node]ast.Node) *ast.CallExpr {
	if lit == nil {
		return nil
	}
	var child ast.Node = lit
	for {
		paren, ok := parents[child].(*ast.ParenExpr)
		if !ok {
			break
		}
		child = paren
	}
	search, _ := parents[child].(*ast.CallExpr)
	if search == nil || len(search.Args) != 2 || search.Args[1] != child {
		return nil
	}
	f := e.c.standardImportedFunc(e.p, search)
	if f == nil || f.Pkg().Path() != "sort" || f.Pkg().Scope().Lookup("Search") != f {
		return nil
	}
	return search
}
