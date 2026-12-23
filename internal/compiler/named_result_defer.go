package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A total frame defers checked zero-argument literals over its own scalar
// results. The common return epilogue replaces no unwind path: the checked
// statements, result producers and cleanups cannot panic or recover. The
// flat form remains direct; the ordinary form tracks reached registrations.
type namedResultDeferPlan struct {
	results  []*types.Var
	cleanup  []*ast.BlockStmt
	body     []ast.Stmt
	ret      *ast.ReturnStmt
	ordinary *ordinaryNamedDeferFrame
}

func namedResultDeferScalar(t types.Type) bool {
	b, _ := types.Unalias(t).(*types.Basic)
	return b != nil && b.Kind() != types.Uintptr && b.Info()&(types.IsInteger|types.IsBoolean) != 0
}

func namedResultDeferVar(p *Package, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v
}

func namedResultDeferValue(p *Package, x ast.Expr, locals map[*types.Var]bool) bool {
	if v := p.Info.Types[x].Value; v != nil {
		return v.Kind() == constant.Bool || v.Kind() == constant.Int
	}
	return locals[namedResultDeferVar(p, x)]
}

func namedResultDeferArgs(p *Package, args []ast.Expr, want *types.Tuple, locals map[*types.Var]bool) bool {
	if len(args) != want.Len() {
		return false
	}
	for i, x := range args {
		t := p.Info.TypeOf(x)
		if t == nil || !types.AssignableTo(t, want.At(i).Type()) || !namedResultDeferValue(p, x, locals) {
			return false
		}
	}
	return true
}

// A result-producing call must resolve to a same-package ordinary function
// whose whole body is one return of scalar constants or its scalar formals.
// Never infer that an unknown call, receiver, or mutable package read is total.
func namedResultDeferProducer(p *Package, call *ast.CallExpr, want *types.Tuple, locals map[*types.Var]bool) bool {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil || call.Ellipsis.IsValid() {
		return false
	}
	fn, _ := p.Info.ObjectOf(id).(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != want.Len() {
		return false
	}
	for i := 0; i < want.Len(); i++ {
		if !types.Identical(sig.Results().At(i).Type(), want.At(i).Type()) {
			return false
		}
	}
	formals := make(map[*types.Var]bool, sig.Params().Len())
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if v.Name() == "" || v.Name() == "_" || !namedResultDeferScalar(v.Type()) {
			return false
		}
		formals[v] = true
	}
	if !namedResultDeferArgs(p, call.Args, sig.Params(), locals) {
		return false
	}
	for _, file := range p.Files {
		for _, d := range file.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || p.Info.Defs[f.Name] != fn {
				continue
			}
			if f.Body == nil || len(f.Body.List) != 1 {
				return false
			}
			r, _ := f.Body.List[0].(*ast.ReturnStmt)
			return r != nil && namedResultDeferArgs(p, r.Results, sig.Results(), formals)
		}
	}
	return false
}

func namedResultDeferValues(p *Package, args []ast.Expr, target *types.Tuple, locals map[*types.Var]bool) bool {
	if len(args) == 1 {
		if call, ok := ast.Unparen(args[0]).(*ast.CallExpr); ok {
			return namedResultDeferProducer(p, call, target, locals)
		}
	}
	return namedResultDeferArgs(p, args, target, locals)
}

func namedResultDeferAssign(p *Package, a *ast.AssignStmt, slots, tracked map[*types.Var]bool, call bool) bool {
	if a.Tok != token.ASSIGN || len(a.Lhs) == 0 {
		return false
	}
	lhs := make([]*types.Var, len(a.Lhs))
	for i, x := range a.Lhs {
		v := namedResultDeferVar(p, x)
		if !slots[v] {
			return false
		}
		lhs[i] = v
	}
	target := types.NewTuple(lhs...)
	if call {
		return namedResultDeferValues(p, a.Rhs, target, tracked)
	}
	return namedResultDeferArgs(p, a.Rhs, target, tracked)
}

func namedResultDeferCondition(p *Package, cond ast.Expr, slots map[*types.Var]bool) bool {
	if v := p.Info.Types[cond].Value; v != nil {
		return v.Kind() == constant.Bool
	}
	if v := namedResultDeferVar(p, cond); slots[v] && types.Identical(v.Type(), types.Typ[types.Bool]) {
		return true
	}
	x, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	return x != nil && (x.Op == token.EQL || x.Op == token.NEQ) &&
		namedResultDeferValue(p, x.X, slots) && namedResultDeferValue(p, x.Y, slots)
}

func (e Emitter) namedResultDeferCleanup(body *ast.BlockStmt, slots map[*types.Var]bool, budget *int) bool {
	for _, s := range body.List {
		if *budget == 0 {
			return false
		}
		*budget = *budget - 1
		switch n := s.(type) {
		case *ast.IncDecStmt:
			if v := namedResultDeferVar(e.p, n.X); !slots[v] || types.Identical(v.Type(), types.Typ[types.Bool]) {
				return false
			}
		case *ast.AssignStmt:
			if !namedResultDeferAssign(e.p, n, slots, slots, false) {
				return false
			}
		case *ast.IfStmt:
			if n.Init != nil || !namedResultDeferCondition(e.p, n.Cond, slots) ||
				!e.namedResultDeferCleanup(n.Body, slots, budget) {
				return false
			}
			if n.Else != nil {
				other, _ := n.Else.(*ast.BlockStmt)
				if other == nil || !e.namedResultDeferCleanup(other, slots, budget) {
					return false
				}
			}
		case *ast.ExprStmt:
			call, _ := ast.Unparen(n.X).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() || !e.c.builtinPrintlnOrder {
				return false
			}
			id, _ := call.Fun.(*ast.Ident)
			if id == nil || e.p.Info.ObjectOf(id) != types.Universe.Lookup("println") {
				return false
			}
			for _, x := range call.Args {
				v := e.p.Info.Types[x].Value
				if (v == nil || v.Kind() != constant.String) && !namedResultDeferValue(e.p, x, slots) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func (e Emitter) planNamedResultDefer(f *ast.FuncDecl, sig *types.Signature) *namedResultDeferPlan {
	if p := e.planFlatNamedResultDefer(f, sig); p != nil {
		return p
	}
	return e.prepareOrdinaryNamedDefer(f, sig)
}

func (e Emitter) planFlatNamedResultDefer(f *ast.FuncDecl, sig *types.Signature) *namedResultDeferPlan {
	if !e.production() || e.genericName != "" || e.c.stdlibCallAudit != nil ||
		sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Results().Len() < 1 || sig.Results().Len() > 4 || f.Body == nil ||
		len(f.Body.List) < 2 || len(f.Body.List) > 16 {
		return nil
	}
	last := len(f.Body.List) - 1
	if _, ok := f.Body.List[0].(*ast.DeferStmt); !ok {
		return nil
	}
	ret, _ := f.Body.List[last].(*ast.ReturnStmt)
	if ret == nil {
		return nil
	}

	plan := &namedResultDeferPlan{ret: ret}
	slots, tracked := map[*types.Var]bool{}, map[*types.Var]bool{}
	for i := 0; i < sig.Results().Len(); i++ {
		v := sig.Results().At(i)
		if v.Name() == "" || v.Name() == "_" || e.slots[v] || !namedResultDeferScalar(v.Type()) {
			return nil
		}
		slots[v], tracked[v] = true, true
		plan.results = append(plan.results, v)
	}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if v.Name() == "" || v.Name() == "_" || e.slots[v] || !namedResultDeferScalar(v.Type()) {
			return nil
		}
		tracked[v] = true
	}
	budget := 32
	for _, stmt := range f.Body.List[:last] {
		if d, ok := stmt.(*ast.DeferStmt); ok {
			lit := directVoidFunctionLiteral(d.Call)
			if lit == nil || len(plan.body) != 0 || !e.namedResultDeferCleanup(lit.Body, slots, &budget) {
				return nil
			}
			plan.cleanup = append(plan.cleanup, lit.Body)
			continue
		}
		a, _ := stmt.(*ast.AssignStmt)
		if a == nil || !namedResultDeferAssign(e.p, a, slots, tracked, true) {
			return nil
		}
		plan.body = append(plan.body, a)
	}
	if len(ret.Results) != 0 && !namedResultDeferValues(e.p, ret.Results, sig.Results(), tracked) {
		return nil
	}
	return plan
}

func (e Emitter) writeNamedResultCommit(out *strings.Builder, ret *ast.ReturnStmt, results []*types.Var) {
	if len(ret.Results) != 0 {
		// Evaluate the entire result list once before mutating any named
		// slot; a deferred closure runs only after all slots have the values.
		targets, temps := make([]types.Type, len(results)), make([]string, len(results))
		for i, slot := range results {
			targets[i], temps[i] = slot.Type(), fmt.Sprintf("_g_named_result_%d", i)
		}
		out.WriteString("{\n")
		if len(temps) == 1 {
			fmt.Fprintf(out, "let %s = %s;\n", temps[0], e.eval(ret.Results[0], targets[0]))
		} else {
			fmt.Fprintf(out, "let (%s) = %s;\n", strings.Join(temps, ", "), e.tupleValues(ret.Results, targets, ret))
		}
		for i, slot := range results {
			fmt.Fprintf(out, "%s = %s;\n", e.object(slot, slot.Name()), temps[i])
		}
		out.WriteString("}\n")
	}
}

func (e Emitter) emitNamedResultDefer(p *namedResultDeferPlan) string {
	if p.ordinary != nil {
		return e.emitOrdinaryNamedDefer(p)
	}
	var out strings.Builder
	out.WriteString(e.seq(p.body, nil))
	e.writeNamedResultCommit(&out, p.ret, p.results)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.forLabelUses = nil, nil
	for i := len(p.cleanup) - 1; i >= 0; i-- {
		out.WriteString("{\n" + child.seq(p.cleanup[i].List, nil) + "}\n")
	}
	out.WriteString("return " + e.naked + ";\n")
	return out.String()
}
