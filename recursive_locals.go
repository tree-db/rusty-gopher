package main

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
}

func (e Emitter) planRecursiveLocal(f *ast.FuncDecl) *recursiveLocal {
	info := e.p.Info
	var plan *recursiveLocal
	for i, d := range f.Body.List {
		decl, ok := d.(*ast.DeclStmt)
		if !ok || i+1 == len(f.Body.List) {
			continue
		}
		g, ok := decl.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
			continue
		}
		s := g.Specs[0].(*ast.ValueSpec)
		if len(s.Names) != 1 || s.Names[0].Name == "_" || len(s.Values) != 0 {
			continue
		}
		v, ok := info.Defs[s.Names[0]].(*types.Var)
		if !ok {
			continue
		}
		sig, ok := v.Type().(*types.Signature)
		if !ok {
			continue
		}
		a, ok := f.Body.List[i+1].(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, ok := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		if !ok || info.Uses[id] != v {
			continue
		}
		lit, ok := ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
		if !ok {
			continue
		}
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
		if plan != nil || e.test || e.genericName != "" || sig.Variadic() || sig.Results().Len() != 0 || !types.Identical(sig, info.TypeOf(lit)) {
			e.reject(lit, "recursive local requires one production nonvariadic void closure with exact signature")
		}
		plan = &recursiveLocal{v: v, signature: info.TypeOf(lit).(*types.Signature), declaration: d, init: a, body: lit, symbol: fmt.Sprintf("_g_recursive_local_%d", lit.Pos())}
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
	}
	return plan
}

func (e Emitter) recursiveLocalFn(plan *recursiveLocal) string {
	child := e
	child.recursiveBorrow = map[types.Object]string{}
	child.naked, child.loopExit, child.loopNext = "", "", ""
	var params []string
	for i := 0; i < plan.signature.Params().Len(); i++ {
		p := plan.signature.Params().At(i)
		if p.Name() == "" || p.Name() == "_" || e.slots[p] || e.arraySlots[p] {
			e.reject(plan.body, "recursive local requires named, unaddressed parameters")
		}
		params = append(params, "mut "+name(p.Name())+": "+e.valueType(p.Type(), plan.body))
	}
	for i, v := range plan.captures {
		local := fmt.Sprintf("_g_recursive_ref_%d", i)
		child.recursiveBorrow[v] = local
		params = append(params, local+": &mut "+e.valueType(v.Type(), plan.body))
	}
	return "fn " + plan.symbol + "(" + strings.Join(params, ", ") + ") {\n" + child.seq(plan.body.Body.List, nil) + "}\n"
}

func (e Emitter) recursiveLocalCall(call *ast.CallExpr, plan *recursiveLocal) string {
	if len(call.Args) != plan.signature.Params().Len() || call.Ellipsis.IsValid() {
		e.reject(call, "recursive local requires direct full-arity argument list")
	}
	b := strings.Builder{}
	b.WriteString("{ ")
	var args []string
	for i, a := range call.Args {
		t := fmt.Sprintf("_g_recursive_arg_%d", i)
		fmt.Fprintf(&b, "let %s = %s; ", t, e.eval(a, plan.signature.Params().At(i).Type()))
		args = append(args, t)
	}
	for _, v := range plan.captures {
		if local := e.recursiveBorrow[v]; local != "" {
			args = append(args, "&mut *"+local)
		} else {
			args = append(args, "&mut "+e.object(v, v.Name()))
		}
	}
	return b.String() + plan.symbol + "(" + strings.Join(args, ", ") + ") }"
}
