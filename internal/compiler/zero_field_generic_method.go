package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// zeroFieldWordMethod is a typed proof, not an emitted replacement. A future
// binder must still evaluate its value receiver and retain package globals.
type zeroFieldWordMethod struct {
	owner  *types.Named
	method *types.Func
	value  constant.Value
	forward *types.Func
}

func planZeroFieldWordMethod(p *Package, f *ast.FuncDecl) *zeroFieldWordMethod {
	if f == nil || f.Recv == nil || f.Body == nil || len(f.Body.List) < 1 || len(f.Body.List) > 2 {
		return nil
	}
	m, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok {
		return nil
	}
	sig := m.Type().(*types.Signature)
	if sig.Recv() == nil || sig.RecvTypeParams().Len() != 1 || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	r, ok := sig.Recv().Type().(*types.Named)
	if !ok || r.Origin().TypeParams().Len() != 1 || r.TypeArgs().Len() != 1 {
		return nil
	}
	owner := r.Origin()
	row, ok := owner.Underlying().(*types.Struct)
	if !ok || row.NumFields() != 0 {
		return nil
	}
	t := sig.RecvTypeParams().At(0)
	if !types.Identical(r.TypeArgs().At(0), t) || !types.Identical(sig.Results().At(0).Type(), t) {
		return nil
	}
	if len(f.Body.List) == 2 {
		d, ok := f.Body.List[0].(*ast.DeclStmt)
		if !ok { return nil }
		g, ok := d.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR || len(g.Specs) != 1 { return nil }
		v, ok := g.Specs[0].(*ast.ValueSpec)
		if !ok || len(v.Names) != 1 || len(v.Values) != 0 || v.Type == nil ||
			!types.Identical(p.Info.TypeOf(v.Type), t) { return nil }
		obj, _ := p.Info.Defs[v.Names[0]].(*types.Var)
		if obj == nil || !pointerHelperObject(p, pointerHelperReturn(f.Body.List[1]), obj) { return nil }
		return &zeroFieldWordMethod{owner: owner, method: m.Origin(), value: constant.MakeInt64(0)}
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil
	}
	if len(call.Args) == 0 {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !pointerHelperObject(p, sel.X, sig.Recv()) {
			return nil
		}
		pick := p.Info.Selections[sel]
		if pick == nil || pick.Kind() != types.MethodVal || pick.Indirect() || len(pick.Index()) != 1 ||
			!types.Identical(pick.Recv(), r) || !types.Identical(p.Info.TypeOf(call), t) {
			return nil
		}
		target, ok := pick.Obj().(*types.Func)
		if !ok || target.Origin() == m.Origin() {
			return nil
		}
		return &zeroFieldWordMethod{owner: owner, method: m.Origin(), forward: target.Origin()}
	}
	if len(call.Args) != 1 || !p.Info.Types[call.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(call.Fun), t) || !types.Identical(p.Info.TypeOf(call), t) {
		return nil
	}
	operand, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
	if !ok {
		return nil
	}
	v := p.Info.Types[operand].Value
	if v == nil || v.Kind() != constant.Int {
		return nil
	}
	return &zeroFieldWordMethod{owner: owner, method: m.Origin(), value: v}
}

// bind checks the exact compiler-selected method and scalar representation.
// It does not authorize dropping evaluation of the receiver expression.
func (p *zeroFieldWordMethod) bind(sel *types.Selection) (types.Type, bool) {
	if sel == nil || sel.Kind() != types.MethodVal || sel.Indirect() || len(sel.Index()) != 1 {
		return nil, false
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok || fn.Origin() != p.method {
		return nil, false
	}
	r, ok := sel.Recv().(*types.Named)
	if !ok || r.Origin() != p.owner || r.TypeArgs().Len() != 1 {
		return nil, false
	}
	arg := r.TypeArgs().At(0)
	b, ok := arg.(*types.Basic)
	if !ok || !genericScalar(b) || b.Info()&types.IsInteger == 0 {
		return nil, false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), arg) {
		return nil, false
	}
	return arg, p.supportsWord(arg)
}

func (p *zeroFieldWordMethod) supportsWord(arg types.Type) bool {
	b, ok := arg.(*types.Basic)
	if !ok || !genericScalar(b) || b.Info()&types.IsInteger == 0 {
		return false
	}
	width := uint(8 * types.SizesFor("gc", "amd64").Sizeof(arg))
	if b.Info()&types.IsUnsigned != 0 {
		u, ok := constant.Uint64Val(p.value)
		return ok && (width == 64 || u < uint64(1)<<width)
	}
	i, ok := constant.Int64Val(p.value)
	if !ok || width == 64 {
		return ok
	}
	limit := int64(1) << (width - 1)
	return -limit <= i && i < limit
}

// collectZeroFieldWordMethods runs only in the closed official graph. It
// consumes concrete methods by Go object identity, not by source spelling.
func (c *Compiler) collectZeroFieldWordMethods() {
	if !c.officialRundir {
		return
	}
	c.zeroFieldWordMethods = map[*types.Func]*zeroFieldWordMethod{}
	for _, p := range c.pkgs {
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if plan := planZeroFieldWordMethod(p, f); plan != nil {
					c.zeroFieldWordMethods[plan.method] = plan
				}
			}
		}
	}
	// A forwarder may dispatch only to a proved non-forwarding method on the
	// same owner. The leaf witnesses representability; Rust still calls it.
	for fn, plan := range c.zeroFieldWordMethods {
		if plan.forward == nil {
			continue
		}
		target := c.zeroFieldWordMethods[plan.forward]
		if target == nil || target.owner != plan.owner || target.forward != nil {
			delete(c.zeroFieldWordMethods, fn)
			continue
		}
		plan.value = target.value
	}
	// The Go owner is represented only if its entire method set qualifies.
	for method, plan := range c.zeroFieldWordMethods {
		if c.zeroFieldWordOwner(plan.owner) == nil {
			delete(c.zeroFieldWordMethods, method)
		}
	}
}

func (c *Compiler) zeroFieldWordOwner(n *types.Named) *zeroFieldWordMethod {
	if n == nil || n.NumMethods() == 0 {
		return nil
	}
	for i := 0; i < n.NumMethods(); i++ {
		if c.zeroFieldWordMethods[n.Method(i).Origin()] == nil { return nil }
	}
	return c.zeroFieldWordMethods[n.Method(0).Origin()]
}

func (c *Compiler) zeroFieldWordOwnerType(n *types.Named, arg types.Type) bool {
	if c.zeroFieldWordOwner(n) == nil { return false }
	for i := 0; i < n.NumMethods(); i++ {
		if !c.zeroFieldWordMethods[n.Method(i).Origin()].supportsWord(arg) { return false }
	}
	return true
}

func (c *Compiler) zeroFieldWordConstraint(obj types.Object) bool {
	if obj == nil {
		return false
	}
	tn, ok := obj.(*types.TypeName)
	if !ok || tn.IsAlias() {
		return false
	}
	for _, plan := range c.zeroFieldWordMethods {
		if plan.owner.TypeParams().At(0).Constraint() == tn.Type() {
			return true
		}
	}
	return false
}

func (e Emitter) emitZeroFieldWordMethod(f *ast.FuncDecl, plan *zeroFieldWordMethod) string {
	var b strings.Builder
	template := e.c.recordByOrigin[plan.owner]
	if template == nil {
		e.reject(f, "zero-field generic method lost its concrete owner")
	}
	for _, spec := range sortedRecordSpecs(template) {
		if len(spec.TypeArgs) != 1 {
			e.reject(f, "zero-field generic method requires one builtin integer argument")
		}
		obj, ok := types.Universe.Lookup(spec.TypeArgs[0]).(*types.TypeName)
		if !ok || !plan.supportsWord(obj.Type()) {
			e.reject(f, "zero-field generic method requires an exact representable builtin integer")
		}
		t := obj.Type()
		if spec.TestOnly && !e.test {
			b.WriteString("#[cfg(test)]\n")
		}
		body := ""
		if plan.forward != nil {
			body = "self." + name(plan.forward.Name()) + "()"
		} else {
			body = e.constant(types.TypeAndValue{Type: t, Value: plan.value}, f, t)
		}
		fmt.Fprintf(&b, "impl crate::%s::%s { pub(crate) fn %s(self) -> %s { %s } }\n",
			packageName(spec.Package), spec.Symbol, name(f.Name.Name), e.basic(t, f), body)
	}
	return b.String()
}

func (e Emitter) zeroFieldWordCall(n *ast.CallExpr, sel *ast.SelectorExpr, m *types.Selection) string {
	if m == nil || m.Kind() == types.FieldVal {
		return ""
	}
	fn, _ := m.Obj().(*types.Func)
	if fn == nil {
		return ""
	}
	plan := e.c.zeroFieldWordMethods[fn.Origin()]
	if plan == nil {
		return ""
	}
	if _, ok := plan.bind(m); !ok || n.Ellipsis.IsValid() || len(n.Args) != 0 {
		e.reject(n, "zero-field generic method requires direct concrete value-receiver dispatch")
	}
	// Preserve Go receiver evaluation; do not replace this call with a
	// host constant even though the checked callee has no receiver reads.
	return "(" + e.eval(sel.X, m.Recv()) + ")." + name(fn.Name()) + "()"
}

// Every retained read must be the immediate receiver of a proved value
// method. Therefore the empty, effect-free package initializer can use the
// existing thread-local global storage without moving any observable work.
func (c *Compiler) collectZeroFieldWordGlobals() {
	if len(c.zeroFieldWordMethods) == 0 {
		return
	}
	c.zeroFieldWordGlobals = map[*types.Var]*ast.CompositeLit{}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if len(vs.Names) != 1 || len(vs.Values) != 1 || vs.Names[0].Name == "_" {
						continue
					}
					v, ok := p.Info.Defs[vs.Names[0]].(*types.Var)
					if !ok {
						continue
					}
					n, ok := v.Type().(*types.Named)
					if !ok || n.TypeArgs().Len() != 1 {
						continue
					}
					plan := c.zeroFieldWordOwner(n.Origin())
					lit, ok := ast.Unparen(vs.Values[0]).(*ast.CompositeLit)
					if plan != nil && ok && len(lit.Elts) == 0 &&
						types.Identical(p.Info.TypeOf(lit), v.Type()) && c.zeroFieldWordOwnerType(n.Origin(), n.TypeArgs().At(0)) {
						c.zeroFieldWordGlobals[v] = lit
					}
				}
			}
		}
	}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			parents := mixedFixtureParents(f)
			ast.Inspect(f, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				v, ok := p.Info.Uses[id].(*types.Var)
				if !ok || c.zeroFieldWordGlobals[v] == nil {
					return true
				}
				var value ast.Expr = id
				if sel, ok := parents[value].(*ast.SelectorExpr); ok && sel.Sel == id && p.Info.Selections[sel] == nil {
					value = sel // package-qualified global, not a field
				}
				sel, ok := parents[value].(*ast.SelectorExpr)
				if !ok || sel.X != value {
					delete(c.zeroFieldWordGlobals, v)
					return true
				}
				call, ok := parents[sel].(*ast.CallExpr)
				if !ok || call.Fun != sel || len(call.Args) != 0 || call.Ellipsis.IsValid() {
					delete(c.zeroFieldWordGlobals, v)
					return true
				}
				owner := v.Type().(*types.Named).Origin()
				if _, ok := c.zeroFieldWordOwner(owner).bind(p.Info.Selections[sel]); !ok {
					delete(c.zeroFieldWordGlobals, v)
				}
				return true
			})
		}
	}
}
