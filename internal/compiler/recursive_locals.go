package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

// recursiveLocal describes one statically nonescaping function variable
// initialized once before any use. Lower the closed function to a Rust fn
// with explicit borrows of its Go capture bindings, not copies of them.
type recursiveLocal struct {
	v                 *types.Var
	signature         *types.Signature
	declaration, init ast.Stmt
	body              *ast.FuncLit
	symbol            string
	captures          []*types.Var
	sharedCaptures    map[*types.Var]bool
	rangeWalk         *recursiveRangeWalk
	intResult         *recursiveIntRecurrence
}

// typed adjacent var + assignment, shared by preflight and body lowering
func recursiveLocalBinding(info *types.Info, d, next ast.Stmt) (*types.Var, *ast.Ident, *ast.FuncLit) {
	decl, ok := d.(*ast.DeclStmt)
	if !ok {
		return nil, nil, nil
	}
	g, ok := decl.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil, nil, nil
	}
	s := g.Specs[0].(*ast.ValueSpec)
	if len(s.Names) != 1 || s.Names[0].Name == "_" || len(s.Values) != 0 {
		return nil, nil, nil
	}
	v, ok := info.Defs[s.Names[0]].(*types.Var)
	if !ok {
		return nil, nil, nil
	}
	if _, ok := v.Type().(*types.Signature); !ok {
		return nil, nil, nil
	}
	a, ok := next.(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil, nil
	}
	id, ok := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	if !ok || info.Uses[id] != v {
		return nil, nil, nil
	}
	lit, _ := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
	return v, id, lit
}

func (e Emitter) planRecursiveLocal(f *ast.FuncDecl) *recursiveLocal {
	info := e.p.Info
	var plan *recursiveLocal
	for i, d := range f.Body.List {
		if i+1 == len(f.Body.List) {
			break
		}
		a := f.Body.List[i+1]
		v, id, lit := recursiveLocalBinding(info, d, a)
		if lit == nil {
			continue
		}
		sig := v.Type().(*types.Signature)
		self := false
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if fn, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && info.Uses[fn] == v {
					self = true
				}
			}
			return true
		})
		if !self {
			continue
		}
		intResult := e.c.recursiveIntRecurrences[lit]
		if plan != nil || e.test || e.example && intResult != nil || e.genericName != "" || sig.Variadic() || sig.Results().Len() != 0 && intResult == nil || !types.Identical(sig, info.TypeOf(lit)) {
			e.reject(lit, "recursive local requires one production nonvariadic void closure with exact signature")
		}
		symbol := fmt.Sprintf("_g_recursive_local_%d", lit.Pos())
		if intResult != nil && e.c.rustLayout != nil {
			if name := e.c.rustLayout.objects[v]; name != "" {
				symbol = name
			}
		}
		plan = &recursiveLocal{v: v, signature: info.TypeOf(lit).(*types.Signature), declaration: d, init: a, body: lit, intResult: intResult, symbol: symbol}
		calls := map[*ast.Ident]bool{}
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if k, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
					calls[k] = true
				}
			}
			return true
		})
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if k, ok := n.(*ast.Ident); ok && info.Uses[k] == v && k != id {
				if !calls[k] || k.Pos() < a.Pos() {
					e.reject(k, "recursive local may only be directly called after binding")
				}
			}
			return true
		})
		if intResult != nil {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				if n == lit {
					return false
				}
				switch n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					ast.Inspect(n, func(inner ast.Node) bool {
						if use, ok := inner.(*ast.Ident); ok && info.Uses[use] == v {
							e.reject(use, "scalar recursive local cannot be captured, deferred, or launched")
						}
						return true
					})
					return false
				}
				return true
			})
			// The result-bearing grammar already proves zero captures.
			continue
		}
		seen := map[*types.Var]bool{}
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			switch k := n.(type) {
			case *ast.FuncLit:
				e.reject(k, "recursive local cannot contain another closure")
			case *ast.Ident:
				vv, ok := info.Uses[k].(*types.Var)
				if !ok || vv.IsField() || vv == v || (vv.Pkg() != nil && vv.Parent() == vv.Pkg().Scope()) || (vv.Pos() >= lit.Pos() && vv.Pos() < lit.End()) {
					break
				}
				if e.slots[vv] || e.arraySlots[vv] || standardTestT(vv.Type()) {
					e.reject(k, "recursive local cannot capture addressed or test bindings")
				}
				if !seen[vv] {
					seen[vv] = true
					plan.captures = append(plan.captures, vv)
				}
			}
			return true
		})
		sort.Slice(plan.captures, func(i, j int) bool { return plan.captures[i].Pos() < plan.captures[j].Pos() })
		names := map[string]*types.Var{}
		for _, capture := range plan.captures {
			names[capture.Name()] = capture
		}
		// Our original Rust names use Go spelling, so a caller inside a shadowing
		// block would otherwise hand the function the wrong capture binding.
		ast.Inspect(f, func(n ast.Node) bool {
			switch k := n.(type) {
			case *ast.Ident:
				if h := names[k.Name]; h != nil {
					if other, ok := info.Defs[k].(*types.Var); ok && other != h && !other.IsField() {
						e.reject(k, "recursive local captured bindings cannot be shadowed")
					}
				}
			case *ast.CaseClause:
				// Calls inside the hoisted body use the already-bound
				// synthetic borrow parameter, not the caller's spelling.
				if k.Pos() < lit.Pos() || k.Pos() >= lit.End() {
					if v, ok := info.Implicits[k].(*types.Var); ok {
						if call := e.implicitCaptureShadow(k, names[v.Name()], plan.v); call != nil {
							e.reject(call, "recursive local captured bindings cannot be shadowed by a type-switch case")
						}
					}
				}
			}
			return true
		})
		plan.sharedCaptures = e.sharedRecursiveBindings(f, plan)
		plan.rangeWalk = e.planRecursiveRangeWalk(plan)
	}
	return plan
}

// A scalar or slice header passed by value cannot be rebound by a callee
// unless its storage was exposed. Slice elements live in a separately shared
// backing store and can still be mutated through a shared header. Keep
// exclusive borrows for other aggregates and for mutable/exposed bindings.
func (e Emitter) sharedRecursiveBindings(f *ast.FuncDecl, p *recursiveLocal) map[*types.Var]bool {
	shared := map[*types.Var]bool{}
	for _, v := range p.captures {
		switch t := v.Type().Underlying().(type) {
		case *types.Basic:
			if t.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0 {
				shared[v] = true
			}
		case *types.Slice:
			shared[v] = true
		}
	}
	if len(shared) == 0 {
		return shared
	}
	deny := func(place ast.Expr) {
		if id, ok := ast.Unparen(place).(*ast.Ident); ok {
			v, _ := e.p.Info.Uses[id].(*types.Var)
			delete(shared, v)
		}
	}
	// Exposure outside the closure could let another call mutate a
	// captured binding. Passing a scalar or slice header by value is safe.
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				deny(x.X)
			}
		case *ast.SelectorExpr:
			if sel := e.p.Info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal {
				if recv := sel.Obj().Type().(*types.Signature).Recv(); recv != nil {
					if _, pointer := types.Unalias(recv.Type()).(*types.Pointer); pointer {
						deny(x.X)
					}
				}
			}
		}
		return true
	})
	ast.Inspect(p.body.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, dst := range x.Lhs {
				deny(dst)
			}
		case *ast.IncDecStmt:
			deny(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				deny(x.Key)
				deny(x.Value)
			}
		}
		return true
	})
	return shared
}

func (p *recursiveLocal) captureBorrow(v *types.Var) string {
	if p.sharedCaptures[v] {
		return "&"
	}
	return "&mut "
}

func (e Emitter) recursiveLocalFn(plan *recursiveLocal) string {
	if plan.intResult != nil {
		return plan.intResult.emit(plan.symbol)
	}
	child := e
	child.recursiveBorrow = map[types.Object]string{}
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	var params, paramTypes, paramNames []string
	for i := 0; i < plan.signature.Params().Len(); i++ {
		p := plan.signature.Params().At(i)
		if p.Name() == "" || p.Name() == "_" || e.slots[p] || e.arraySlots[p] {
			e.reject(plan.body, "recursive local requires named, unaddressed parameters")
		}
		local, typ := name(p.Name()), e.valueType(p.Type(), plan.body)
		paramNames, paramTypes = append(paramNames, local), append(paramTypes, typ)
		params = append(params, "mut "+local+": "+typ)
	}
	for i, v := range plan.captures {
		local := fmt.Sprintf("_g_recursive_ref_%d", i)
		child.recursiveBorrow[v] = local
		params = append(params, local+": "+plan.captureBorrow(v)+e.valueType(v.Type(), plan.body))
	}
	body := ""
	if plan.rangeWalk != nil {
		body = child.recursiveRangeBody(plan, paramNames, paramTypes)
	} else {
		body = child.seq(plan.body.Body.List, nil)
	}
	return "fn " + plan.symbol + "(" + strings.Join(params, ", ") + ") {\n" + body + "}\n"
}

// Materialize each Go argument before moving the parent frame or borrowing
// its captures. Calls inside arguments run in their original lexical order.
func (e Emitter) recursiveArgs(b *strings.Builder, call *ast.CallExpr, plan *recursiveLocal) []string {
	if len(call.Args) != plan.signature.Params().Len() || call.Ellipsis.IsValid() {
		e.reject(call, "recursive local requires direct full-arity argument list")
	}
	e.checkSiblingTrapOrder(call.Args, "recursive call mixes calls with potentially trapping operands; evaluation order is not lowered")
	var args []string
	for i, a := range call.Args {
		t := fmt.Sprintf("_g_recursive_arg_%d", i)
		fmt.Fprintf(b, "let %s = %s; ", t, e.eval(a, plan.signature.Params().At(i).Type()))
		args = append(args, t)
	}
	return args
}

func (e Emitter) recursiveLocalCall(call *ast.CallExpr, plan *recursiveLocal) string {
	b := strings.Builder{}
	b.WriteString("{ ")
	args := e.recursiveArgs(&b, call, plan)
	for _, v := range plan.captures {
		if local := e.recursiveBorrow[v]; local != "" {
			args = append(args, plan.captureBorrow(v)+"*"+local)
		} else {
			args = append(args, plan.captureBorrow(v)+e.object(v, v.Name()))
		}
	}
	return b.String() + plan.symbol + "(" + strings.Join(args, ", ") + ") }"
}
