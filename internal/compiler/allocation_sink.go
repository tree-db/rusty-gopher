package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type allocationSinkUse struct {
	pkg  *Package
	root *ast.FuncDecl
	call *allocationTestCall
}

type allocationSinkPlan struct {
	variable *types.Var
	stores   map[*ast.AssignStmt]*types.Var
	refusal  string
}

// Only a real allocation already certified for this callback can create a
// package cell. The complete selected graph is checked before it can be used.
func (q allocationCallbackProof) sinkStore(stmt *ast.AssignStmt, id *ast.Ident) bool {
	v, _ := q.pkg.Info.Uses[id].(*types.Var)
	if stmt.Tok != token.ASSIGN || v == nil || v.Pkg() != q.pkg.Type ||
		v.Parent() != q.pkg.Type.Scope() || !allocationCell(v.Type()) {
		return false
	}
	call, ok := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
	if !ok || q.plan.sites[call] == nil {
		return false
	}
	if q.plan.stores == nil {
		q.plan.stores = make(map[*ast.AssignStmt]*types.Var)
	}
	q.plan.stores[stmt] = v
	return true
}

func (c *Compiler) planAllocationSink(uses []allocationSinkUse) *allocationSinkPlan {
	if len(uses) == 0 {
		return nil
	}
	plan := &allocationSinkPlan{stores: make(map[*ast.AssignStmt]*types.Var)}
	callbacks := make(map[*ast.FuncLit]bool)
	for _, use := range uses {
		callbacks[use.call.callback] = true
		for stmt, v := range use.call.stores {
			if plan.variable == nil || v.Pos() < plan.variable.Pos() {
				plan.variable = v
			}
			plan.stores[stmt] = v
		}
	}

	first := uses[0]
	root, _ := first.pkg.Info.Defs[first.root.Name].(*types.Func)
	plan.refusal = "package allocation sink requires one private zero-initialized *int64 in the selected ordinary package"
	if !c.privateAllocationSink(first.pkg, plan.variable) {
		return plan
	}
	plan.refusal = "package allocation sink requires all accesses to stay in one synchronous selected unit root without pointer escape"
	for _, use := range uses {
		if use.root != first.root {
			return plan
		}
	}
	for _, v := range plan.stores {
		if v != plan.variable {
			return plan
		}
	}
	graph := allocationSinkGraph{
		plan: plan, root: root, callbacks: callbacks,
		callers: make(map[*types.Func][]*types.Func),
		readers: make(map[*types.Func]bool),
	}
	if graph.check(c.pkgs) {
		plan.refusal = ""
	}
	return plan
}

func (c *Compiler) privateAllocationSink(p *Package, v *types.Var) bool {
	if v.Exported() || v.Pkg() != p.Type || p.externalOwner != nil ||
		p.Goroot || p.Module == nil || !p.Module.Main {
		return false
	}
	for _, file := range p.Files {
		src := c.fs.File(file.Pos())
		if src == nil || strings.HasSuffix(src.Name(), "_test.go") {
			continue
		}
		for _, d := range file.Decls {
			decl, ok := d.(*ast.GenDecl)
			if !ok || decl.Tok != token.VAR {
				continue
			}
			for _, raw := range decl.Specs {
				spec := raw.(*ast.ValueSpec)
				if len(spec.Names) == 1 && p.Info.Defs[spec.Names[0]] == v {
					return len(spec.Values) == 0 && spec.Type != nil
				}
			}
		}
	}
	return false
}

type allocationSinkGraph struct {
	plan      *allocationSinkPlan
	root      *types.Func
	callbacks map[*ast.FuncLit]bool
	callers   map[*types.Func][]*types.Func
	readers   map[*types.Func]bool
	stores    int
}

func (g *allocationSinkGraph) check(packages map[string]*Package) bool {
	if g.root == nil {
		return false
	}
	for _, p := range packages {
		if len(p.CgoFiles) != 0 || len(p.SFiles) != 0 || len(p.SysoFiles) != 0 {
			return false
		}
		for _, file := range p.Files {
			if !g.checkFile(p, file) {
				return false
			}
		}
	}
	if len(g.callers[g.root]) != 0 || g.stores != len(g.plan.stores) {
		return false
	}
	checked := map[*types.Func]bool{g.root: true}
	for fn := range g.readers {
		if !g.fromRoot(fn, checked) {
			return false
		}
	}
	return true
}

// Every caller of a private reader must lead back to the same harness root.
// A nil caller is an initializer, escaped function value or asynchronous path.
// Cycles and private readers with no callers cannot certify this boundary.
func (g *allocationSinkGraph) fromRoot(fn *types.Func, checked map[*types.Func]bool) bool {
	if ok, seen := checked[fn]; seen {
		return ok
	}
	if fn == nil || fn.Exported() || len(g.callers[fn]) == 0 {
		return false
	}
	checked[fn] = false
	for _, caller := range g.callers[fn] {
		if !g.fromRoot(caller, checked) {
			return false
		}
	}
	checked[fn] = true
	return true
}

func (g *allocationSinkGraph) checkFile(p *Package, file *ast.File) bool {
	for _, comments := range file.Comments {
		for _, comment := range comments.List {
			if strings.HasPrefix(comment.Text, "//go:linkname") {
				return false
			}
		}
	}
	var parents map[ast.Node]ast.Node
	aliases := make(map[*types.Var]*types.Func)
	for node := range ast.Preorder(file) {
		id, ok := node.(*ast.Ident)
		if !ok {
			continue
		}
		switch object := p.Info.Uses[id].(type) {
		case *types.Func:
			if object != g.root && !g.privateFunction(object) {
				continue
			}
			if parents == nil {
				parents = parentNodes(file)
			}
			g.callers[object] = append(g.callers[object], g.caller(p, id, parents))
		case *types.Var:
			if object != g.plan.variable {
				continue
			}
			if parents == nil {
				parents = parentNodes(file)
			}
			expr := outerRuneRowExpr(id, parents)
			stmt, _ := parents[expr].(*ast.AssignStmt)
			store := g.plan.stores[stmt] == object && stmt.Lhs[0] == expr
			owner := g.functionOwner(p, id, parents, store)
			if owner == nil {
				return false
			}
			g.readers[owner] = true
			if store {
				g.stores++
				continue
			}
			if allocationSinkRead(p, expr, parents) {
				continue
			}
			alias := allocationSinkAlias(p, expr, stmt)
			if alias == nil {
				return false
			}
			aliases[alias] = owner
		}
	}
	if len(aliases) == 0 {
		return true
	}
	for id, obj := range p.Info.Uses {
		v, _ := obj.(*types.Var)
		if owner := aliases[v]; owner != nil &&
			(g.functionOwner(p, id, parents, false) != owner ||
				!allocationSinkRead(p, outerRuneRowExpr(id, parents), parents)) {
			return false
		}
	}
	return true
}

func (g *allocationSinkGraph) privateFunction(fn *types.Func) bool {
	return fn.Pkg() == g.plan.variable.Pkg() && fn.Parent() == fn.Pkg().Scope() &&
		!fn.Exported() && fn.Signature().Recv() == nil &&
		(fn.Name() != "main" || fn.Pkg().Name() != "main")
}

func (g *allocationSinkGraph) caller(p *Package, id *ast.Ident, parents map[ast.Node]ast.Node) *types.Func {
	var expr ast.Expr = id
	if sel, ok := parents[id].(*ast.SelectorExpr); ok && sel.Sel == id {
		expr = sel
	}
	expr = outerRuneRowExpr(expr, parents)
	call, ok := parents[expr].(*ast.CallExpr)
	if !ok || call.Fun != expr {
		return nil
	}
	return g.functionOwner(p, call, parents, false)
}

func (g *allocationSinkGraph) functionOwner(p *Package, node ast.Node, parents map[ast.Node]ast.Node, store bool) *types.Func {
	for n := parents[node]; n != nil; n = parents[n] {
		switch current := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			return nil
		case *ast.FuncLit:
			if !store || !g.callbacks[current] {
				return nil
			}
			store = false
		case *ast.FuncDecl:
			fn, _ := p.Info.Defs[current.Name].(*types.Func)
			if !store && fn != nil && (fn == g.root || g.privateFunction(fn)) {
				return fn
			}
			return nil
		}
	}
	return nil
}

func allocationSinkAlias(p *Package, expr ast.Expr, stmt *ast.AssignStmt) *types.Var {
	if stmt == nil || stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 ||
		len(stmt.Rhs) != 1 || stmt.Rhs[0] != expr {
		return nil
	}
	id, ok := stmt.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	alias, _ := p.Info.Defs[id].(*types.Var)
	return alias
}

func allocationSinkRead(p *Package, expr ast.Expr, parents map[ast.Node]ast.Node) bool {
	switch n := parents[expr].(type) {
	case *ast.BinaryExpr:
		if n.Op != token.EQL && n.Op != token.NEQ {
			return false
		}
		other := n.X
		if other == expr {
			other = n.Y
		}
		id, ok := ast.Unparen(other).(*ast.Ident)
		return (ok && p.Info.Uses[id] == types.Universe.Lookup("nil")) || allocationCell(p.Info.TypeOf(other))
	case *ast.StarExpr:
		value := outerRuneRowExpr(n, parents)
		switch parent := parents[value].(type) {
		case *ast.UnaryExpr:
			return parent.Op != token.AND
		case *ast.IncDecStmt:
			return false
		case *ast.AssignStmt:
			for _, lhs := range parent.Lhs {
				if lhs == value {
					return false
				}
			}
		}
		return true
	}
	return false
}

func (c *Compiler) allocationSink(v *types.Var) *allocationSinkPlan {
	if tests := c.allocationTests; tests != nil && tests.sink != nil && tests.sink.variable == v {
		return tests.sink
	}
	return nil
}

func (e Emitter) allocationSinkAssignment(n *ast.AssignStmt) string {
	tests := e.c.allocationTests
	if tests == nil || tests.sink == nil || tests.sink.refusal != "" {
		return ""
	}
	v := tests.sink.stores[n]
	if v == nil {
		return ""
	}
	value := e.eval(n.Rhs[0], v.Type())
	slot := e.object(v, v.Name())
	return "{ let _rg_value = " + value + "; " + slot +
		".with(|slot| *slot.borrow_mut() = _rg_value); }\n"
}
