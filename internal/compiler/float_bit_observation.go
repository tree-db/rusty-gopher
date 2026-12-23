package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type floatBitClass uint8

const (
	floatBitsUnknown floatBitClass = iota
	floatBitsNonNaN
	floatBitsExactQuiet
)

type floatBitBinding struct {
	expr  ast.Expr
	tuple int // -1 is an ordinary single value, not a result slot
}

// This proof governs observable float bits, including using a sign as data.
// An ordinary float can still
// be used without promising its NaN sign or payload. In particular, do not
// infer bit identity from its Go type, or from arbitrary arithmetic.
type floatBitProof struct {
	e         Emitter
	parent    map[ast.Node]ast.Node
	decls     map[*types.Func]*ast.FuncDecl
	bindings  map[*types.Var]floatBitBinding
	unstable  map[*types.Var]bool
	active    map[*types.Func]bool
	remaining int
}

func (e Emitter) buildFloatBitProof() *floatBitProof {
	if e.p == nil || e.p.Type == nil || e.p.Info == nil {
		return nil
	}
	q := &floatBitProof{e: e, parent: map[ast.Node]ast.Node{}, decls: map[*types.Func]*ast.FuncDecl{},
		bindings: map[*types.Var]floatBitBinding{}, unstable: map[*types.Var]bool{},
		active: map[*types.Func]bool{}, remaining: 2048}
	for _, file := range e.p.Files {
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if len(stack) > 0 {
				q.parent[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
			q.note(n)
			return true
		})
	}
	return q
}

func (e Emitter) proveFloat64BitObservation(call *ast.CallExpr) bool {
	q := e.buildFloatBitProof()
	if q == nil || q.parent[call] == nil {
		return false
	}
	// A literal mask can erase all bits on which two NaNs can differ.
	// Only the immediate typed consumer is certified; a raw result saved
	// first, or a mask that keeps the sign/mantissa, cannot use this route.
	x := q.outer(call)
	if a, ok := q.parent[x].(*ast.BinaryExpr); ok && !e.c.allowHostTrig && a.Op == token.AND &&
		types.Identical(e.p.Info.TypeOf(a), types.Typ[types.Uint64]) {
		other := a.X
		if a.X == x {
			other = a.Y
		}
		if v := e.p.Info.Types[other].Value; v != nil {
			const exponent = uint64(0x7ff0_0000_0000_0000)
			if mask, ok := constant.Uint64Val(v); ok && mask&^exponent == 0 {
				return true
			}
		}
	}
	return q.class(call.Args[0], nil, 20) != floatBitsUnknown
}

func (q *floatBitProof) variable(x ast.Expr, definition bool) *types.Var {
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

func (q *floatBitProof) note(n ast.Node) {
	switch a := n.(type) {
	case *ast.FuncDecl:
		if a.Recv == nil && a.Body != nil && a.Type.TypeParams == nil {
			if f, ok := q.e.p.Info.Defs[a.Name].(*types.Func); ok {
				q.decls[f] = a
			}
		}
	case *ast.ValueSpec:
		if len(a.Names) == len(a.Values) {
			for i, id := range a.Names {
				if v := q.variable(id, true); v != nil {
					q.bindings[v] = floatBitBinding{a.Values[i], -1}
				}
			}
		}
	case *ast.AssignStmt:
		for i, x := range a.Lhs {
			if a.Tok == token.DEFINE {
				if v := q.variable(x, true); v != nil {
					switch {
					case len(a.Lhs) == len(a.Rhs):
						q.bindings[v] = floatBitBinding{a.Rhs[i], -1}
					case len(a.Rhs) == 1:
						q.bindings[v] = floatBitBinding{a.Rhs[0], i}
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

func (q *floatBitProof) outer(n ast.Node) ast.Node {
	for {
		p, ok := q.parent[n].(*ast.ParenExpr)
		if !ok {
			return n
		}
		n = p
	}
}

func (q *floatBitProof) runtimeType(x ast.Expr) *types.Basic {
	t := q.e.p.Info.TypeOf(x)
	if t == nil {
		return nil
	}
	b, _ := types.Unalias(t).(*types.Basic)
	return b
}

func (q *floatBitProof) class(x ast.Expr, args map[*types.Var]floatBitClass, budget int) floatBitClass {
	if budget <= 0 || q.remaining <= 0 {
		return floatBitsUnknown
	}
	q.remaining--
	p, e := q.e.p, q.e
	x = ast.Unparen(x)
	if v := p.Info.Types[x].Value; v != nil && (v.Kind() == constant.Float || v.Kind() == constant.Int) {
		// Go rejects overflowed constant conversions and has no NaN constant.
		return floatBitsNonNaN
	}
	if v := q.variable(x, false); v != nil {
		if q.unstable[v] {
			return floatBitsUnknown
		}
		if k, found := args[v]; found && k != floatBitsUnknown {
			return k
		}
		if q.guarded(x, v) {
			return floatBitsNonNaN
		}
		if init, found := q.bindings[v]; found {
			if init.tuple < 0 {
				return q.class(init.expr, args, budget-1)
			}
			// Only the checked opaque-error Number adapter is owned here.
			// Its pinned parser returns exactly Go's canonical NaN for the
			// complete raw ASCII NaN token; no other input returns NaN.
			if n, ok := ast.Unparen(init.expr).(*ast.CallExpr); ok && init.tuple == 0 &&
				e.c.ordinaryJSONFloat64Calls[n] && stockOrdinaryJSONFloat64Call(p, n) {
				src := ast.Unparen(n.Fun).(*ast.SelectorExpr).X
				if s, known := q.stringValue(src, budget-1); known && !strings.EqualFold(s, "nan") {
					return floatBitsNonNaN
				}
				return floatBitsExactQuiet
			}
		}
		return floatBitsUnknown
	}
	if u, ok := x.(*ast.UnaryExpr); ok && (u.Op == token.ADD || u.Op == token.SUB) {
		if q.class(u.X, args, budget-1) == floatBitsNonNaN {
			return floatBitsNonNaN
		}
		return floatBitsUnknown
	}
	n, ok := x.(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() {
		return floatBitsUnknown
	}
	if p.Info.Types[n.Fun].IsType() && len(n.Args) == 1 {
		t, src := q.runtimeType(n), q.runtimeType(n.Args[0])
		if t == nil || src == nil || t.Kind() != types.Float64 && t.Kind() != types.Float32 ||
			src.Kind() != types.Float64 && src.Kind() != types.Float32 {
			return floatBitsUnknown
		}
		a := q.class(n.Args[0], args, budget-1)
		if t.Kind() == src.Kind() || a == floatBitsNonNaN {
			return a
		}
		return floatBitsUnknown
	}
	if floatExtremumType(p, n) != nil {
		for _, a := range n.Args {
			if q.class(a, args, budget-1) != floatBitsNonNaN {
				return floatBitsUnknown
			}
		}
		return floatBitsNonNaN
	}
	if f := e.c.standardImportedFunc(p, n); f != nil && f.Pkg().Path() == "math" &&
		f.Pkg().Scope().Lookup(f.Name()) == f {
		switch f.Name() {
		case "NaN":
			if e.floatPredicate(n) == "NaN" {
				return floatBitsExactQuiet
			}
		case "Inf":
			if len(n.Args) == 1 && e.exactMathOrderCall(n) {
				return floatBitsNonNaN
			}
		case "Float64frombits":
			if e.stockFloat64BitCast(n) == "Float64frombits" {
				return floatBitsNonNaN
			}
		case "Nextafter":
			if len(n.Args) == 2 && e.exactMathOrderCall(n) {
				a, b := q.class(n.Args[0], args, budget-1), q.class(n.Args[1], args, budget-1)
				if a == floatBitsNonNaN && b == floatBitsNonNaN {
					return floatBitsNonNaN
				}
				if a != floatBitsUnknown && b != floatBitsUnknown {
					return floatBitsExactQuiet
				}
			}
		}
	}
	return q.localReturn(n, args, budget-1)
}

func (q *floatBitProof) stringValue(x ast.Expr, budget int) (string, bool) {
	if budget <= 0 {
		return "", false
	}
	x = ast.Unparen(x)
	if v := q.e.p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		return constant.StringVal(v), true
	}
	if v := q.variable(x, false); v != nil && !q.unstable[v] {
		if init, found := q.bindings[v]; found && init.tuple < 0 {
			return q.stringValue(init.expr, budget-1)
		}
	}
	return "", false
}

func (q *floatBitProof) localReturn(n *ast.CallExpr, args map[*types.Var]floatBitClass, budget int) floatBitClass {
	if budget <= 0 {
		return floatBitsUnknown
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil {
		return floatBitsUnknown
	}
	f, _ := q.e.p.Info.Uses[id].(*types.Func)
	d := q.decls[f]
	if d == nil || q.active[f] {
		return floatBitsUnknown
	}
	sig := f.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != len(n.Args) || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" {
		return floatBitsUnknown
	}
	b := q.runtimeType(n)
	if b == nil || b.Kind() != types.Float32 && b.Kind() != types.Float64 {
		return floatBitsUnknown
	}
	actual := map[*types.Var]floatBitClass{}
	for i, x := range n.Args {
		v := sig.Params().At(i)
		p, _ := types.Unalias(v.Type()).(*types.Basic)
		if p == nil || p.Kind() != types.Float32 && p.Kind() != types.Float64 {
			continue
		}
		actual[v] = q.class(x, args, budget-1)
	}
	q.active[f] = true
	defer delete(q.active, f)
	kind, seen := floatBitsNonNaN, false
	ast.Inspect(d.Body, func(node ast.Node) bool {
		if _, literal := node.(*ast.FuncLit); literal {
			return false
		}
		if r, ok := node.(*ast.ReturnStmt); ok {
			seen = true
			if len(r.Results) != 1 {
				kind = floatBitsUnknown
			} else if k := q.class(r.Results[0], actual, budget-1); k == floatBitsUnknown ||
				k == floatBitsExactQuiet && kind == floatBitsNonNaN {
				kind = k
			}
		}
		return kind != floatBitsUnknown
	})
	if !seen {
		return floatBitsUnknown
	}
	return kind
}

// A checked guard in a preceding sibling statement may prove that a stable
// scalar is non-NaN. Do not use an inner test that can be bypassed by a label
// or a goto (including a backward re-entry), nor a nested closure guard.
func (q *floatBitProof) guarded(x ast.Expr, v *types.Var) bool {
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
	if owner == nil {
		return false
	}
	noGoto := true
	ast.Inspect(owner.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.BranchStmt); ok && a.Tok == token.GOTO {
			noGoto = false
		}
		return noGoto
	})
	if !noGoto {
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

func (q *floatBitProof) exitsOnNaN(x ast.Expr, v *types.Var, budget int) bool {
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
