package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeIEEEFloatBinding struct {
	expr ast.Expr
	tuple int
}

type nativeIEEESignProof struct {
	e Emitter
	parent map[ast.Node]ast.Node
	bindings map[*types.Var]nativeIEEEFloatBinding
	unstable map[*types.Var]bool
	hasGoto  map[*ast.FuncDecl]bool
}

func buildNativeIEEESignProof(e Emitter) *nativeIEEESignProof {
	if e.p == nil || e.p.Type == nil || e.p.Info == nil {
		return nil
	}
	q := &nativeIEEESignProof{e: e, parent: map[ast.Node]ast.Node{},
		bindings: map[*types.Var]nativeIEEEFloatBinding{}, unstable: map[*types.Var]bool{},
		hasGoto: map[*ast.FuncDecl]bool{}}
	for _, f := range e.p.Files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if len(stack) != 0 {
				q.parent[n] = stack[len(stack)-1]
			}
			if jump, ok := n.(*ast.BranchStmt); ok && jump.Tok == token.GOTO {
				// Preserve the prior whole-body check, which also
				// visited nested literals. Do not rescan this owner
				// separately for each potential sign observation.
				for _, ancestor := range stack {
					if owner, ok := ancestor.(*ast.FuncDecl); ok {
						q.hasGoto[owner] = true
						break
					}
				}
			}
			stack = append(stack, n)
			q.note(n)
			return true
		})
	}
	return q
}

func (q *nativeIEEESignProof) hasKnownSign(x ast.Expr, budget int) bool {
	if budget <= 0 {
		return false
	}
	x = ast.Unparen(x)
	p := q.e.p
	if v := p.Info.Types[x].Value; v != nil && (v.Kind() == constant.Float || v.Kind() == constant.Int) {
		return true
	}
	if id := q.variable(x, false); id != nil && !q.unstable[id] {
		if q.guarded(x, id) {
			return true
		}
		if d, ok := q.bindings[id]; ok && d.tuple < 0 {
			return q.hasKnownSign(d.expr, budget-1)
		}
	}
	if u, ok := x.(*ast.UnaryExpr); ok && (u.Op == token.ADD || u.Op == token.SUB) &&
		types.Identical(p.Info.TypeOf(u), types.Typ[types.Float64]) &&
		types.Identical(p.Info.TypeOf(u.X), types.Typ[types.Float64]) {
		// For the selected Go amd64 binary64 path, unary minus is a
		// sign-bit XOR. Rust's unary minus is also a bitwise operation.
		// This does not prove the result of a binary arithmetic operand.
		return q.hasKnownSign(u.X, budget-1)
	}
	call, _ := x.(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	if q.e.floatPredicate(call) == "NaN" {
		return true
	}
	f := q.e.c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "math" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return false
	}
	switch f.Name() {
	case "Inf":
		return len(call.Args) == 1 && nativeStockMathExistingDirect(f)
	case "Copysign":
		_, arity := ordinaryFloat64Callable(f.Type())
		// This exact native operation copies only the second sign, not
		// the first sign or any bits from a prior arithmetic expression.
		return arity == 2 && len(call.Args) == 2 && q.hasKnownSign(call.Args[1], budget-1)
	}
	return false
}

func (q *nativeIEEESignProof) variable(x ast.Expr, definition bool) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	var v *types.Var
	if definition {
		v, _ = q.e.p.Info.Defs[id].(*types.Var)
	} else {
		v, _ = q.e.p.Info.Uses[id].(*types.Var)
	}
	if v != nil && v.Parent() != nil && v.Parent() != q.e.p.Type.Scope() && !v.IsField() {
		return v
	}
	return nil
}

func (q *nativeIEEESignProof) note(n ast.Node) {
	switch a := n.(type) {
	case *ast.ValueSpec:
		if len(a.Names) == len(a.Values) {
			for i, id := range a.Names {
				if v := q.variable(id, true); v != nil {
					q.bindings[v] = nativeIEEEFloatBinding{a.Values[i], -1}
				}
			}
		}
	case *ast.AssignStmt:
		for i, x := range a.Lhs {
			if a.Tok == token.DEFINE {
				if v := q.variable(x, true); v != nil {
					switch {
					case len(a.Lhs) == len(a.Rhs):
						q.bindings[v] = nativeIEEEFloatBinding{a.Rhs[i], -1}
					case len(a.Rhs) == 1:
						q.bindings[v] = nativeIEEEFloatBinding{a.Rhs[0], i}
					}
					continue
				}
			}
			if v := q.variable(x, false); v != nil {
				q.unstable[v] = true
			}
		}
	case *ast.RangeStmt:
		if a.Tok == token.ASSIGN {
			for _, x := range []ast.Expr{a.Key, a.Value} {
				if v := q.variable(x, false); v != nil {
					q.unstable[v] = true
				}
			}
		}
	case *ast.IncDecStmt:
		if v := q.variable(a.X, false); v != nil {
			q.unstable[v] = true
		}
	case *ast.UnaryExpr:
		if a.Op == token.AND {
			if v := q.variable(a.X, false); v != nil {
				q.unstable[v] = true
			}
		}
	}
}

// A checked guard in a preceding sibling statement may prove that a stable
// scalar is non-NaN. Do not use an inner test that can be bypassed by a label
// or a goto (including a backward re-entry), nor a nested closure guard.
func (q *nativeIEEESignProof) guarded(x ast.Expr, v *types.Var) bool {
	var owner *ast.FuncDecl
	for n := q.parent[x]; n != nil; n = q.parent[n] {
		if _, lit := n.(*ast.FuncLit); lit {
			return false
		}
		if d, ok := n.(*ast.FuncDecl); ok {
			owner = d
			break
		}
	}
	if owner == nil || q.hasGoto[owner] {
		return false
	}
	var stmt ast.Node = x
	for par := q.parent[stmt]; par != nil && par != owner; stmt, par = par, q.parent[par] {
		block, _ := par.(*ast.BlockStmt)
		if block == nil {
			continue
		}
		for _, s := range block.List {
			if s == stmt {
				break
			}
			a, _ := s.(*ast.IfStmt)
			if a == nil || a.Init != nil || a.Else != nil || len(a.Body.List) != 1 {
				continue
			}
			if _, exits := a.Body.List[0].(*ast.ReturnStmt); exits && q.exitsOnNaN(a.Cond, v, 8) {
				return true
			}
		}
	}
	return false
}

func (q *nativeIEEESignProof) exitsOnNaN(x ast.Expr, v *types.Var, budget int) bool {
	if budget <= 0 {
		return false
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		return n.Op == token.LOR && (q.exitsOnNaN(n.X, v, budget-1) || q.exitsOnNaN(n.Y, v, budget-1))
	case *ast.CallExpr:
		return len(n.Args) == 1 && q.e.floatPredicate(n) == "IsNaN" && q.variable(n.Args[0], false) == v
	}
	return false
}

// A NaN sign copied to a finite magnitude becomes an ordinary observable
// value. The binary64 profile does not promise the sign of an arbitrary
// computed NaN. The separate Float64bits masked-exponent exception is not
// a proof for this operation.
func (provider *preparedNativeStockIEEE) copysignSecondOperand(p *Package, call *ast.CallExpr) bool {
	if provider.signProofs == nil {
		provider.signProofs = make(map[*Package]*nativeIEEESignProof)
	}
	q, indexed := provider.signProofs[p]
	e := Emitter{c: provider.compiler, p: p}
	if !indexed {
		// c.load has already selected and type-checked these files.
		// Both discovery and emission reuse this read-only lexical index.
		q = buildNativeIEEESignProof(e)
		provider.signProofs[p] = q
	}
	if q == nil || len(call.Args) != 2 || q.parent[call] == nil {
		return false
	}
	sign := call.Args[1]
	if q.hasKnownSign(sign, 12) {
		return true
	}
	v := q.variable(sign, false)
	if v == nil || q.unstable[v] {
		return false
	}
	// Remainder with a NaN argument returns NaN, so a true x == 0
	// branch after x := math.Remainder(sign, divisor) proves sign non-NaN.
	// A free-standing comparison elsewhere or a false/else path proves nothing.
	var zeroGuard bool
	var owner *ast.FuncDecl
	for n, parent := ast.Node(call), q.parent[call]; parent != nil; n, parent = parent, q.parent[parent] {
		switch d := parent.(type) {
		case *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			owner = d
		case *ast.IfStmt:
			if d.Body != n || d.Init != nil {
				continue
			}
			eq, _ := ast.Unparen(d.Cond).(*ast.BinaryExpr)
			if eq == nil || eq.Op != token.EQL {
				continue
			}
			zero := eq.Y
			result := q.variable(eq.X, false)
			if result == nil {
				result, zero = q.variable(eq.Y, false), eq.X
			}
			value := e.p.Info.Types[ast.Unparen(zero)].Value
			if result == nil || q.unstable[result] || value == nil || value.Kind() != constant.Int && value.Kind() != constant.Float || constant.Sign(value) != 0 {
				continue
			}
			init, ok := q.bindings[result]
			if !ok || init.tuple != -1 {
				continue
			}
			call, _ := ast.Unparen(init.expr).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
				continue
			}
			f := e.c.standardImportedFunc(e.p, call)
			if f != nil && f.Pkg().Path() == "math" && f.Name() == "Remainder" &&
				f.Pkg().Scope().Lookup("Remainder") == f && nativeStockMathExistingDirect(f) &&
				q.variable(call.Args[0], false) == v {
				zeroGuard = true
			}
		}
	}
	return owner != nil && zeroGuard && !q.hasGoto[owner]
}

