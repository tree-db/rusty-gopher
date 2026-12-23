package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// A single ordinary function owns every pending action, even when its
// source registration is reached inside a child block. This extension
// requires a total scalar body; a Rust unwind must not silently bypass
// the Go deferred effects. We keep the existing flat path unchanged.
type ordinaryNamedDeferFrame struct {
	body    *ast.BlockStmt
	actions []*ast.BlockStmt
	at      map[*ast.DeferStmt]int
}

func zeroArgOrdinaryClosure(p *Package, x ast.Expr, results int) *types.Signature {
	s, _ := p.Info.TypeOf(x).(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 0 || s.Results().Len() != results {
		return nil
	}
	return s
}

// A pure inline factory may return a closed, zero-argument deferred
// literal. Its evaluation has no original effect besides producing that
// unobserved callable; the cleanup's own checked lexical reads still
// refer to the live enclosing frame, never to a value copied now.
func ordinaryNamedDeferredLiteral(p *Package, call *ast.CallExpr) *ast.FuncLit {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	if lit := directVoidFunctionLiteral(call); lit != nil {
		if zeroArgOrdinaryClosure(p, lit, 0) != nil {
			return lit
		}
		return nil
	}
	created, _ := ast.Unparen(call.Fun).(*ast.CallExpr)
	if created == nil || created.Ellipsis.IsValid() || len(created.Args) != 0 {
		return nil
	}
	factory, _ := ast.Unparen(created.Fun).(*ast.FuncLit)
	if factory == nil || factory.Body == nil || len(factory.Body.List) != 1 {
		return nil
	}
	fsig := zeroArgOrdinaryClosure(p, factory, 1)
	if fsig == nil {
		return nil
	}
	r, _ := factory.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	lit, _ := ast.Unparen(r.Results[0]).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || zeroArgOrdinaryClosure(p, lit, 0) == nil ||
		!types.Identical(fsig.Results().At(0).Type(), p.Info.TypeOf(lit)) ||
		!types.Identical(p.Info.TypeOf(created), p.Info.TypeOf(lit)) {
		return nil
	}
	return lit
}

// Recursion here follows source-owned blocks, not called functions. Each
// accepted assignment/condition/return uses the existing total scalar
// proof. A non-returning loop, panic, arbitrary callback, new local slot
// or escaping capture is not part of this frame.
func (q *ordinaryNamedDeferFrame) check(e Emitter, body []ast.Stmt, sig *types.Signature,
	slots, live map[*types.Var]bool, budget *int,
) (bool, bool) {
	terminal := false
	for _, s := range body {
		if *budget == 0 || terminal {
			return false, false
		}
		*budget = *budget - 1
		switch x := s.(type) {
		case *ast.EmptyStmt:
		case *ast.DeferStmt:
			lit := ordinaryNamedDeferredLiteral(e.p, x.Call)
			if lit == nil || !e.namedResultDeferCleanup(lit.Body, slots, budget) || len(q.actions) >= 32 {
				return false, false
			}
			q.at[x] = len(q.actions)
			q.actions = append(q.actions, lit.Body)
		case *ast.AssignStmt:
			if !namedResultDeferAssign(e.p, x, slots, live, true) {
				return false, false
			}
		case *ast.ReturnStmt:
			if len(x.Results) != 0 && !namedResultDeferValues(e.p, x.Results, sig.Results(), live) {
				return false, false
			}
			terminal = true
		case *ast.BlockStmt:
			ok, exits := q.check(e, x.List, sig, slots, live, budget)
			if !ok {
				return false, false
			}
			terminal = exits
		case *ast.IfStmt:
			if x.Init != nil || !namedResultDeferCondition(e.p, x.Cond, live) {
				return false, false
			}
			ok, yes := q.check(e, x.Body.List, sig, slots, live, budget)
			if !ok {
				return false, false
			}
			no := false
			if x.Else != nil {
				ok, no = q.check(e, []ast.Stmt{x.Else}, sig, slots, live, budget)
				if !ok {
					return false, false
				}
			}
			terminal = yes && no
		default:
			return false, false
		}
	}
	return true, terminal
}

func (e Emitter) prepareOrdinaryNamedDefer(f *ast.FuncDecl, sig *types.Signature) *namedResultDeferPlan {
	if !e.production() || e.genericName != "" || e.c.stdlibCallAudit != nil ||
		sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Results().Len() < 1 || sig.Results().Len() > 4 || f.Body == nil {
		return nil
	}
	q := &ordinaryNamedDeferFrame{body: f.Body, at: make(map[*ast.DeferStmt]int)}
	p := &namedResultDeferPlan{ordinary: q}
	slots, live := make(map[*types.Var]bool), make(map[*types.Var]bool)
	for _, group := range []*types.Tuple{sig.Results(), sig.Params()} {
		for i := 0; i < group.Len(); i++ {
			v := group.At(i)
			if v.Name() == "" || v.Name() == "_" || e.slots[v] || !namedResultDeferScalar(v.Type()) {
				return nil
			}
			live[v] = true
			if group == sig.Results() {
				slots[v] = true
				p.results = append(p.results, v)
			}
		}
	}
	budget := 256
	ok, exits := q.check(e, f.Body.List, sig, slots, live, &budget)
	if !ok || !exits || len(q.actions) == 0 {
		return nil
	}
	return p
}

func (e Emitter) emitOrdinaryNamedBody(out *strings.Builder, p *namedResultDeferPlan, body []ast.Stmt) {
	for _, s := range body {
		switch x := s.(type) {
		case *ast.EmptyStmt:
		case *ast.DeferStmt:
			n, found := p.ordinary.at[x]
			if !found {
				e.reject(x, "unplanned ordinary deferred registration")
			}
			fmt.Fprintf(out, "_g_named_defer_actions.push(%d);\n", n)
		case *ast.AssignStmt:
			out.WriteString(e.stmt(x, nil))
		case *ast.ReturnStmt:
			e.writeNamedResultCommit(out, x, p.results)
			out.WriteString("break '_g_named_defer_return;\n")
		case *ast.BlockStmt:
			out.WriteString("{\n")
			e.emitOrdinaryNamedBody(out, p, x.List)
			out.WriteString("}\n")
		case *ast.IfStmt:
			fmt.Fprintf(out, "if %s {\n", e.eval(x.Cond, types.Typ[types.Bool]))
			e.emitOrdinaryNamedBody(out, p, x.Body.List)
			out.WriteString("}")
			if x.Else != nil {
				out.WriteString(" else {\n")
				e.emitOrdinaryNamedBody(out, p, []ast.Stmt{x.Else})
				out.WriteString("}")
			}
			out.WriteString("\n")
		default:
			e.reject(s, "unplanned ordinary named defer body")
		}
	}
}

func (e Emitter) emitOrdinaryNamedDefer(p *namedResultDeferPlan) string {
	var out strings.Builder
	out.WriteString("let mut _g_named_defer_actions = Vec::<usize>::new();\n'_g_named_defer_return: {\n")
	e.emitOrdinaryNamedBody(&out, p, p.ordinary.body.List)
	out.WriteString("}\nwhile let Some(_g_named_defer_action) = _g_named_defer_actions.pop() {\nmatch _g_named_defer_action {\n")
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	for i, cleanup := range p.ordinary.actions {
		fmt.Fprintf(&out, "%d => {\n", i)
		out.WriteString(child.seq(cleanup.List, nil))
		out.WriteString("},\n")
	}
	out.WriteString("_ => unreachable!(),\n}\n}\nreturn " + e.naked + ";\n")
	return out.String()
}
