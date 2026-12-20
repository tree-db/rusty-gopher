package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Resolve lexical defined integers only for an ordinary source function and
// retain their Go identities throughout type checking. The admitted uses
// cannot observe that identity at runtime; only the Rust integer value is
// lowered. Preserve existing gates for interfaces, aggregates and pointers.
func (e Emitter) planLexicalIntegerTypes(f *ast.FuncDecl) map[*types.Named]bool {
	if !e.production() || e.genericName != "" {
		return nil
	}
	info := e.p.Info
	candidates := map[*types.Named]bool{}
	parents := map[ast.Node]ast.Node{}
	stack := []ast.Node{}
	closure := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		if _, ok := n.(*ast.FuncLit); ok {
			closure = true
		}
		s, ok := n.(*ast.TypeSpec)
		if !ok || s.Assign.IsValid() || s.TypeParams != nil {
			return true
		}
		obj, ok := info.Defs[s.Name].(*types.TypeName)
		if !ok || obj.Pkg() != e.p.Type || obj.Parent() == e.p.Type.Scope() {
			return true
		}
		t, ok := obj.Type().(*types.Named)
		if ok && lexicalBuiltinInteger(info.TypeOf(s.Type)) != nil && lexicalBuiltinInteger(t.Underlying()) != nil {
			candidates[t] = true
		}
		return true
	})
	if closure || len(candidates) == 0 {
		return nil
	}
	localDestination := func(x ast.Expr, t types.Type) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		if id.Name == "_" {
			return true
		}
		o, ok := info.ObjectOf(id).(*types.Var)
		return ok && o.Pkg() == e.p.Type && o.Parent() != e.p.Type.Scope() && types.Identical(o.Type(), t)
	}
	for node, parent := range parents {
		x, ok := node.(ast.Expr)
		if !ok {
			continue
		}
		t, ok := info.TypeOf(x).(*types.Named)
		if id, yes := x.(*ast.Ident); yes && info.ObjectOf(id) != nil {
			if obj, yes := info.ObjectOf(id).(*types.TypeName); yes {
				t, ok = obj.Type().(*types.Named)
				if ok && candidates[t] {
					switch p := parent.(type) {
					case *ast.TypeSpec:
						if p.Name == id {
							continue
						}
					case *ast.ValueSpec:
						if p.Type == id {
							continue
						}
					case *ast.CallExpr:
						if p.Fun == id && len(p.Args) == 1 && integerValueType(info.TypeOf(p.Args[0])) {
							continue
						}
					}
					return nil
				}
			}
		}
		if !ok || !candidates[t] {
			continue
		}
		if info.Types[x].IsType() {
			return nil
		}
		switch p := parent.(type) {
		case *ast.ParenExpr, *ast.IncDecStmt:
			continue
		case *ast.BinaryExpr:
			// Interface equality can observe the defined operand type.
			if integerValueType(info.TypeOf(p.X)) && integerValueType(info.TypeOf(p.Y)) {
				continue
			}
		case *ast.UnaryExpr:
			if p.Op == token.ADD || p.Op == token.SUB || p.Op == token.XOR {
				continue
			}
		case *ast.RangeStmt:
			if p.Value == nil && (p.X == x || p.Key == x) {
				continue
			}
		case *ast.CallExpr:
			if len(p.Args) == 1 && p.Args[0] == x && info.Types[p.Fun].IsType() && integerValueType(info.TypeOf(p)) {
				continue
			}
			if id, ok := ast.Unparen(p.Fun).(*ast.Ident); ok {
				if o, ok := info.Uses[id].(*types.Builtin); ok && (o.Name() == "print" || o.Name() == "println") {
					continue
				}
			}
		case *ast.AssignStmt:
			// Only local scalar assignment and paired RHS; no stores through
			// an interface, pointer, field, container, or unrelated slice.
			if len(p.Lhs) == len(p.Rhs) {
				isLocal := false
				for i, lhs := range p.Lhs {
					if (lhs == x || p.Rhs[i] == x) && localDestination(lhs, t) {
						isLocal = true
					}
				}
				if isLocal {
					continue
				}
			}
		case *ast.ValueSpec:
			for _, id := range p.Names {
				if id == x && localDestination(id, t) {
					goto admitted
				}
			}
			for i, v := range p.Values {
				if len(p.Names) == len(p.Values) && v == x && localDestination(p.Names[i], t) {
					goto admitted
				}
			}
		}
		return nil
	admitted:
	}
	return candidates
}

func lexicalBuiltinInteger(t types.Type) *types.Basic {
	if t == nil {
		return nil
	}
	b, _ := types.Unalias(t).(*types.Basic)
	if b != nil && b.Kind() != types.Uintptr && b.Info()&types.IsInteger != 0 {
		return b
	}
	return nil
}

func integerValueType(t types.Type) bool {
	return t != nil && lexicalBuiltinInteger(t.Underlying()) != nil
}

// Go type-checks this assignment, but taking the address of a bare local
// builtin integer and immediately discarding it has no observable effect.
// The same proof must avoid requesting a runtime address slot.
func (e Emitter) discardedIntegerAddress(v *ast.ValueSpec) bool {
	if !e.production() || e.genericName != "" || len(v.Names) != 1 || v.Names[0].Name != "_" ||
		len(v.Values) != 1 || v.Type == nil {
		return false
	}
	info := e.p.Info
	p, ok := types.Unalias(info.TypeOf(v.Type)).(*types.Pointer)
	if !ok || lexicalBuiltinInteger(p.Elem()) == nil {
		return false
	}
	u, ok := ast.Unparen(v.Values[0]).(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return false
	}
	x, ok := ast.Unparen(u.X).(*ast.Ident)
	if !ok {
		return false
	}
	o, ok := info.Uses[x].(*types.Var)
	return ok && o.Pkg() == e.p.Type && o.Parent() != e.p.Type.Scope() && types.Identical(o.Type(), p.Elem())
}

func (e Emitter) lexicalIntegerTypeDecl(g *ast.GenDecl) bool {
	for _, raw := range g.Specs {
		s := raw.(*ast.TypeSpec)
		o := e.p.Info.Defs[s.Name]
		if o == nil {
			return false
		}
		t, ok := o.Type().(*types.Named)
		if !ok || !e.lexicalIntegerTypes[t] {
			return false
		}
	}
	return len(g.Specs) != 0
}

// Schedule the ordinary sibling trap fence before emitting any helper.
// Source-order effects in a sibling do not need to mention the newly
// representable values or the now-discardable address.
func (c *Compiler) collectLexicalIntegerTypes() {
	c.lexicalIntegerPlans = map[*ast.FuncDecl]map[*types.Named]bool{}
	for _, p := range c.pkgs {
		em := Emitter{c: c, p: p}
		if !em.production() {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Type.TypeParams != nil {
					continue
				}
				maybe := false
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.TypeSpec:
						maybe = maybe || (x.TypeParams == nil && !x.Assign.IsValid() && lexicalBuiltinInteger(p.Info.TypeOf(x.Type)) != nil)
					case *ast.ValueSpec:
						c.lexicalIntegerOrder = c.lexicalIntegerOrder || em.discardedIntegerAddress(x)
					}
					return true
				})
				if maybe {
					if plan := em.planLexicalIntegerTypes(f); len(plan) != 0 {
						c.lexicalIntegerOrder = true
						c.lexicalIntegerPlans[f] = plan
					}
				}
			}
		}
	}
}
