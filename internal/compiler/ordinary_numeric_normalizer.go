package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Describes success values and the mutation footprint of one actual
// recursive normalizer. Keys are canonical Go types, not names in the
// original source. Root/element provenance is provided by a separate
// producer ticket; a package containing this function alone proves neither.
type ordinaryNumericNormalizer struct {
	p       *Package
	fn      *types.Func
	number  *types.Func
	input   *types.Var
	flow    []ordinaryNumericNormalizeArm
	keepsHeader bool
}

type ordinaryNumericNormalizeArm struct {
	from    types.Type
	outputs []types.Type
}

// Called on the complete checked production package, using exact already
// prepared stock call sites. In particular, a manifest with math/big on
// disk, or a switch containing *big.Int, is not a native provider ticket.
func prepareOrdinaryNumericNormalizer(p *Package, fn *types.Func, roles ordinaryAnyPayloadRoles,
	ready func(*ast.CallExpr, *types.Func) bool) *ordinaryNumericNormalizer {
	if p == nil || p.Info == nil || p.Type == nil || fn == nil || ready == nil || fn.Pkg() != p.Type ||
		fn.Parent() != p.Type.Scope() || fn.Exported() {
		return nil
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	root := ordinaryNormalizeFunction(p, fn)
	if root == nil || len(root.Body.List) != 1 {
		return nil
	}
	sw, _ := root.Body.List[0].(*ast.TypeSwitchStmt)
	if sw == nil || sw.Init != nil || !ordinaryNormalizeSwitchOn(p, sw, sig.Params().At(0)) {
		return nil
	}
	if planOrdinaryAnySwitchPayloads(p.Info, sw, true, roles) == nil {
		return nil
	}
	q := &ordinaryNumericNormalizer{p: p, fn: fn, input: sig.Params().At(0)}
	arrays, maps, fallback := 0, 0, 0
	for _, raw := range sw.Body.List {
		arm := raw.(*ast.CaseClause)
		curr, _ := p.Info.Implicits[arm].(*types.Var)
		if curr == nil || len(arm.List) > 1 {
			return nil
		}
		if len(arm.List) == 0 {
			if !exactRecursiveEmptyInterface(curr.Type()) || !ordinaryNormalizeReturns(p, arm.Body, curr) {
				return nil
			}
			fallback++
			continue
		}
		typ := p.Info.TypeOf(arm.List[0])
		if typ == nil || !p.Info.Types[arm.List[0]].IsType() || !types.Identical(typ, curr.Type()) {
			return nil
		}
		switch ordinaryAnyCollectionTag(typ) {
		case "Array", "Object":
			if !ordinaryNormalizeCollection(p, q, curr, arm.Body) {
				return nil
			}
			if ordinaryAnyCollectionTag(typ) == "Array" {
				arrays++
			} else {
				maps++
			}
			q.flow = append(q.flow, ordinaryNumericNormalizeArm{from: typ, outputs: []types.Type{typ}})
			continue
		}
		tag := ordinaryAnyDataTag(typ)
		var outputs []types.Type
		if tag == "JsonNumber" {
			if q.number != nil {
				return nil
			}
			q.number = ordinaryNormalizeNumberHelper(p, arm.Body, curr)
			d := ordinaryNormalizeFunction(p, q.number)
			if d == nil || !ordinaryNormalizeScalars(p, roles, d.Body.List, ready, &outputs) {
				return nil
			}
		} else if !ordinaryNormalizeScalars(p, roles, arm.Body, ready, &outputs) {
			return nil
		}
		if len(outputs) == 0 {
			return nil
		}
		q.flow = append(q.flow, ordinaryNumericNormalizeArm{from: typ, outputs: outputs})
	}
	if arrays != 1 || maps != 1 || fallback != 1 || q.number == nil {
		return nil
	}
	q.keepsHeader = true
	return q
}

func ordinaryNormalizeFunction(p *Package, obj *types.Func) *ast.FuncDecl {
	if obj == nil {
		return nil
	}
	for _, f := range p.Files {
		for _, node := range f.Decls {
			if d, _ := node.(*ast.FuncDecl); d != nil && d.Recv == nil && d.Body != nil && p.Info.Defs[d.Name] == obj {
				return d
			}
		}
	}
	return nil
}

func ordinaryNormalizeSwitchOn(p *Package, sw *ast.TypeSwitchStmt, input *types.Var) bool {
	a, _ := sw.Assign.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	x, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	return x != nil && x.Type == nil && ordinaryNormalizeRef(p, x.X, input)
}

func ordinaryNormalizeReturns(p *Package, body []ast.Stmt, v *types.Var) bool {
	if len(body) != 1 {
		return false
	}
	r, _ := body[0].(*ast.ReturnStmt)
	return r != nil && len(r.Results) == 1 && ordinaryNormalizeRef(p, r.Results[0], v)
}

func ordinaryNormalizeCollection(p *Package, q *ordinaryNumericNormalizer, v *types.Var, body []ast.Stmt) bool {
	if len(body) != 2 || !ordinaryNormalizeReturns(p, body[1:], v) {
		return false
	}
	r, _ := body[0].(*ast.RangeStmt)
	return ordinaryNormalizeRange(p, q.fn, v, r)
}

func ordinaryNormalizeRef(p *Package, expr ast.Expr, obj types.Object) bool {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	return id != nil && obj != nil && p.Info.ObjectOf(id) == obj
}

func ordinaryNormalizeRange(p *Package, fn *types.Func, v *types.Var, r *ast.RangeStmt) bool {
	if r == nil || r.Tok != token.DEFINE || r.Key == nil || r.Value == nil ||
		r.Body == nil || len(r.Body.List) != 1 || !ordinaryNormalizeRef(p, r.X, v) {
		return false
	}
	keyID, _ := ast.Unparen(r.Key).(*ast.Ident)
	valueID, _ := ast.Unparen(r.Value).(*ast.Ident)
	key, _ := p.Info.Defs[keyID].(*types.Var)
	value, _ := p.Info.Defs[valueID].(*types.Var)
	a, _ := r.Body.List[0].(*ast.AssignStmt)
	if key == nil || value == nil || !exactRecursiveEmptyInterface(value.Type()) ||
		a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	at, _ := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	return at != nil && ordinaryNormalizeRef(p, at.X, v) && ordinaryNormalizeRef(p, at.Index, key) &&
		call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 &&
		ordinaryNormalizeRef(p, call.Fun, fn) && ordinaryNormalizeRef(p, call.Args[0], value)
}

func ordinaryNormalizeNumberHelper(p *Package, body []ast.Stmt, input *types.Var) *types.Func {
	if len(body) != 1 {
		return nil
	}
	r, _ := body[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	call, _ := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !ordinaryNormalizeRef(p, call.Args[0], input) {
		return nil
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() || fn.Exported() {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), input.Type()) || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	return fn
}

func ordinaryNormalizeScalars(p *Package, roles ordinaryAnyPayloadRoles, body []ast.Stmt,
	ready func(*ast.CallExpr, *types.Func) bool, out *[]types.Type) bool {
	for _, statement := range body {
		switch a := statement.(type) {
		case *ast.ReturnStmt:
			if len(a.Results) != 1 || !ordinaryNormalizeScalarExpr(p, roles, a.Results[0], ready) {
				return false
			}
			t := p.Info.TypeOf(a.Results[0])
			if t == nil {
				return false
			}
			t = types.Default(t)
			if recursiveAnyScalarTag(t) == "" && roles.tag(t) == "" {
				return false
			}
			*out = append(*out, t)
		case *ast.IfStmt:
			// Only fresh local status/result bindings; no header writes,
			// dispatch to an arbitrary callback, or address-taking.
			if a.Init != nil {
				b, _ := a.Init.(*ast.AssignStmt)
				if b == nil || b.Tok != token.DEFINE || len(b.Rhs) != 1 ||
					!ordinaryNormalizeScalarExpr(p, roles, b.Rhs[0], ready) {
					return false
				}
				for _, lhs := range b.Lhs {
					id, _ := ast.Unparen(lhs).(*ast.Ident)
					if id == nil || id.Name != "_" && p.Info.Defs[id] == nil {
						return false
					}
				}
			}
			if a.Else != nil || !ordinaryNormalizeScalarExpr(p, roles, a.Cond, ready) ||
				!ordinaryNormalizeScalars(p, roles, a.Body.List, ready, out) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func ordinaryNormalizeScalarExpr(p *Package, roles ordinaryAnyPayloadRoles, expr ast.Expr,
	ready func(*ast.CallExpr, *types.Func) bool) bool {
	allowedSelector := map[*ast.SelectorExpr]bool{}
	allowedNew := map[*ast.CallExpr]bool{}
	sound := true
	ast.Inspect(expr, func(raw ast.Node) bool {
		if !sound {
			return false
		}
		switch x := raw.(type) {
		case nil, *ast.Ident, *ast.BasicLit, *ast.ParenExpr, *ast.BinaryExpr:
			return true
		case *ast.UnaryExpr:
			sound = x.Op == token.ADD || x.Op == token.SUB || x.Op == token.NOT
		case *ast.SelectorExpr:
			sound = allowedSelector[x] || p.Info.Types[x].Value != nil
		case *ast.CallExpr:
			if x.Ellipsis.IsValid() {
				sound = false
				break
			}
			if allowedNew[x] {
				return false // exact fresh construction verified by its owning method
			}
			if p.Info.Types[x.Fun].IsType() {
				if len(x.Args) != 1 {
					sound = false
					break
				}
				dst, _ := p.Info.TypeOf(x).(*types.Basic)
				src, _ := p.Info.TypeOf(x.Args[0]).(*types.Basic)
				numeric := types.IsInteger | types.IsFloat
				sound = dst != nil && src != nil && dst.Info()&numeric != 0 && src.Info()&numeric != 0
				break
			}
			sel, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			if sel == nil {
				sound = false
				break
			}
			fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
			if fn == nil || fn.Pkg() == nil || !ordinaryNormalizeStockCall(p, roles, x, sel, fn, allowedNew) {
				sound = false
				break
			}
			sound = ready(x, fn)
			allowedSelector[sel] = sound
		default:
			sound = false
		}
		return sound
	})
	return sound
}

func ordinaryNormalizeStockCall(p *Package, roles ordinaryAnyPayloadRoles, c *ast.CallExpr,
	sel *ast.SelectorExpr, fn *types.Func, allowedNew map[*ast.CallExpr]bool) bool {
	if binding := p.Info.Selections[sel]; binding != nil {
		if binding.Kind() != types.MethodVal || binding.Obj() != fn || len(binding.Index()) != 1 {
			return false
		}
		if fn.Pkg().Path() == "encoding/json" && ordinaryAnyDataTag(binding.Recv()) == "JsonNumber" && len(c.Args) == 0 {
			return fn.Name() == "Int64" || fn.Name() == "Float64" || fn.Name() == "String"
		}
		if roles.bigInt == nil || !types.Identical(binding.Recv(), roles.bigInt) || fn.Pkg().Path() != "math/big" {
			return false
		}
		if len(c.Args) == 0 {
			return fn.Name() == "Int64" || fn.Name() == "IsInt64"
		}
		fresh, _ := ast.Unparen(sel.X).(*ast.CallExpr)
		if fresh == nil || fresh.Ellipsis.IsValid() || len(fresh.Args) != 1 || !types.Identical(p.Info.TypeOf(fresh), roles.bigInt) {
			return false
		}
		b, _ := ast.Unparen(fresh.Fun).(*ast.Ident)
		if b == nil || p.Info.Uses[b] != types.Universe.Lookup("new") {
			return false
		}
		if fn.Name() != "SetUint64" || len(c.Args) != 1 {
			if fn.Name() != "SetString" || len(c.Args) != 2 {
				return false
			}
			v := p.Info.Types[c.Args[1]].Value
			if v == nil || v.Kind() != constant.Int || constant.Compare(v, token.NEQ, constant.MakeInt64(10)) {
				return false
			}
		}
		allowedNew[fresh] = true
		return true
	}
	qual, _ := ast.Unparen(sel.X).(*ast.Ident)
	name, _ := p.Info.Uses[qual].(*types.PkgName)
	if name == nil || name.Imported() != fn.Pkg() || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return false
	}
	switch fn.Pkg().Path() {
	case "math/big":
		return fn.Name() == "NewInt" && len(c.Args) == 1 && roles.bigInt != nil &&
			types.Identical(p.Info.TypeOf(c), roles.bigInt)
	case "strings":
		return len(c.Args) == 2 && (fn.Name() == "ContainsAny" || fn.Name() == "HasPrefix")
	case "math":
		return len(c.Args) == 1 && fn.Name() == "Inf"
	default:
		return false
	}
}

// Projects concrete tags from proven roots/children. Each collection arm
// kept its precise input handle and recurses only over its existing members;
// input nilness is independent of typed nil collection values. A successful
// transfer for one root does not authorize any other encoder call.
func (q *ordinaryNumericNormalizer) possibleAfter(seed []types.Type) ([]types.Type, bool) {
	if q == nil || !q.keepsHeader {
		return nil, false
	}
	var out []types.Type
	add := func(t types.Type) {
		for _, u := range out {
			if types.Identical(t, u) {
				return
			}
		}
		out = append(out, t)
	}
	for _, t := range seed {
		if t == nil {
			return nil, false
		}
		found := false
		for _, a := range q.flow {
			if types.Identical(t, a.from) {
				for _, result := range a.outputs {
					add(result)
				}
				found = true
				break
			}
		}
		if !found {
			// The checked default returns the very same value. Do
			// not infer that an unknown/nominal tag is supported.
			if recursiveAnyScalarTag(t) == "" {
				return nil, false
			}
			add(t)
		}
	}
	return out, true
}
