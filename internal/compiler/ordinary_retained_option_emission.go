package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const ordinaryRetainedCallbackRustType = "crate::go_retained_callback::Callback"

type ordinaryRetainedOptionGraph struct {
	pkg        *Package
	option     *types.Named
	owner      *types.Named
	record     *types.Named
	callback   *types.Var
	table      *ordinaryRetainedCallbackTable
	literals   map[*ast.FuncLit]*ordinaryRetainedLiteral
}

func (c *Compiler) collectOrdinaryRetainedOptions() {
	if c.rustLayout != nil || c.stdlibCallAudit != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" || c.testOnly[key] ||
			c.recursiveScalarAny || c.sealedNominal != nil ||
			!c.ordinaryAnyPackages[p.Type] || !c.ordinaryAnyCollectionPackages[p.Type] {
			continue
		}
		if q := prepareOrdinaryRetainedOptions(p); q != nil {
			if c.ordinaryRetainedOptions == nil {
				c.ordinaryRetainedOptions = make(map[*types.Package]*ordinaryRetainedOptionGraph)
			}
			c.ordinaryRetainedOptions[p.Type] = q
		}
	}
}

func prepareOrdinaryRetainedOptions(p *Package) *ordinaryRetainedOptionGraph {
	info := p.Info
	var result *ordinaryRetainedOptionGraph
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) == 0 {
				continue
			}
			fn, _ := info.Defs[d.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig := fn.Type().(*types.Signature)
			if sig.Results().Len() != 1 {
				continue
			}
			opt, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Named)
			owner := ordinaryRetainedOptionOwner(p, opt)
			ret, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
			if owner == nil || ret == nil || len(ret.Results) != 1 {
				continue
			}
			setup, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
			if setup == nil {
				continue
			}
			st := owner.Underlying().(*types.Struct)
			for _, s := range setup.Body.List {
				branch, _ := s.(*ast.IfStmt)
				if branch == nil || branch.Init == nil {
					continue
				}
				for i := 0; i < st.NumFields(); i++ {
					field := st.Field(i)
					m, _ := types.Unalias(field.Type()).(*types.Map)
					if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) {
						continue
					}
					rec, _ := types.Unalias(m.Elem()).(*types.Named)
					if rec == nil || rec.Obj().Pkg() != p.Type || rec.Obj().Exported() {
						continue
					}
					members, _ := rec.Underlying().(*types.Struct)
					if members == nil {
						continue
					}
					for j := 0; j < members.NumFields(); j++ {
						cb := members.Field(j)
						if q := planOrdinaryRetainedCallbackTable(p, d, setup, branch, field, cb); q != nil {
							if result != nil {
								return nil // do not choose between competing owners
							}
							result = &ordinaryRetainedOptionGraph{
								pkg: p, option: opt, owner: owner, record: rec, callback: cb, table: q,
								literals: map[*ast.FuncLit]*ordinaryRetainedLiteral{
									q.setup.lit: q.setup, q.merge.dispatch.lit: q.merge.dispatch,
								},
							}
						}
					}
				}
			}
		}
	}
	if result == nil || !result.collectLiteralUses() {
		return nil
	}
	return result
}

func ordinaryRetainedOptionOwner(p *Package, option *types.Named) *types.Named {
	if option == nil || option.Obj().Pkg() != p.Type || option.Obj().Parent() != p.Type.Scope() ||
		option.TypeParams().Len() != 0 || option.NumMethods() != 0 {
		return nil
	}
	s, _ := option.Underlying().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 0 {
		return nil
	}
	ptr, _ := types.Unalias(s.Params().At(0).Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Exported() || n.TypeParams().Len() != 0 {
		return nil
	}
	if _, ok := n.Underlying().(*types.Struct); ok {
		return n
	}
	return nil
}

func (g *ordinaryRetainedOptionGraph) collectLiteralUses() bool {
	p := g.pkg
	info := p.Info
	allowed := map[*types.Var]ordinaryRetainedCaptureKind{}
	for _, obj := range info.Defs {
		if v, _ := obj.(*types.Var); v != nil && (ordinaryRetainedAnyCallback(v.Type()) || types.Identical(v.Type(), g.option)) {
			allowed[v] = ordinaryRetainedCallable
		}
	}
	good := true
	for _, f := range p.Files {
		for _, d := range f.Decls {
			outer, _ := d.(*ast.FuncDecl)
			if outer == nil || outer.Body == nil {
				continue
			}
			parents := closedCallableParents(f)
			ast.Inspect(outer.Body, func(n ast.Node) bool {
				if !good {
					return false
				}
				lit, _ := n.(*ast.FuncLit)
				if lit == nil || g.literals[lit] != nil {
					return true
				}
				want := ordinaryRetainedLiteralDestination(info, parents, lit)
				if !ordinaryRetainedAnyCallback(want) && !types.Identical(want, g.option) {
					return true // never infer ownership from the literal signature alone
				}
				q := planOrdinaryRetainedLiteral(p, outer, lit, allowed)
				if q == nil || !types.Identical(q.sig, want.Underlying()) {
					good = false
					return false
				}
				g.literals[lit] = q
				return true
			})
		}
	}
	return good
}

func ordinaryRetainedLiteralDestination(info *types.Info, parents map[ast.Node]ast.Node, lit *ast.FuncLit) types.Type {
	switch x := closedCallableParent(parents, lit).(type) {
	case *ast.ReturnStmt:
		if len(x.Results) != 1 || ast.Unparen(x.Results[0]) != lit {
			return nil
		}
		for n := parents[x]; n != nil; n = parents[n] {
			var s *types.Signature
			switch f := n.(type) {
			case *ast.FuncDecl:
				if v, _ := info.Defs[f.Name].(*types.Func); v != nil {
					s, _ = v.Type().(*types.Signature)
				}
			case *ast.FuncLit:
				s, _ = info.TypeOf(f).(*types.Signature)
			default:
				continue
			}
			if s != nil && s.Results().Len() == 1 {
				return s.Results().At(0).Type()
			}
			return nil
		}
	case *ast.CallExpr:
		if x.Ellipsis.IsValid() || info.TypeOf(x.Fun) == nil {
			return nil
		}
		s, _ := info.TypeOf(x.Fun).Underlying().(*types.Signature)
		if s == nil || s.Variadic() || len(x.Args) != s.Params().Len() {
			return nil
		}
		for i, a := range x.Args {
			if ast.Unparen(a) == lit {
				return s.Params().At(i).Type()
			}
		}
	case *ast.CompositeLit:
		if info.TypeOf(x) == nil {
			return nil
		}
		s, _ := info.TypeOf(x).Underlying().(*types.Struct)
		if s == nil || s.NumFields() != len(x.Elts) {
			return nil
		}
		for i, a := range x.Elts {
			if ast.Unparen(a) == lit {
				return s.Field(i).Type()
			}
		}
	case *ast.KeyValueExpr:
		id, _ := x.Key.(*ast.Ident)
		if v, _ := info.Uses[id].(*types.Var); v != nil && v.IsField() && ast.Unparen(x.Value) == lit {
			return v.Type()
		}
	}
	return nil
}

func (e Emitter) retainedOption(t types.Type) *ordinaryRetainedOptionGraph {
	if t == nil || e.c == nil || e.genericName != "" {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n != nil && n.Obj().Pkg() != nil {
		if q := e.c.ordinaryRetainedOptions[n.Obj().Pkg()]; q != nil && types.Identical(n, q.option) {
			return q
		}
	}
	return nil
}

func (e Emitter) retainedCallback(t types.Type) bool {
	return e.c != nil && e.genericName == "" && e.c.ordinaryRetainedOptions[e.p.Type] != nil &&
		ordinaryRetainedAnyCallback(t)
}

func (e Emitter) retainedCallbackMap(m *types.Map) bool {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	return q != nil && m != nil && e.genericName == "" && types.Identical(m.Key(), types.Typ[types.String]) &&
		types.Identical(m.Elem(), q.record)
}

func (e Emitter) retainedCallbackRecord(t types.Type) bool {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	return q != nil && t != nil && e.genericName == "" && types.Identical(t, q.record)
}

func (e Emitter) retainedOptionTypeDecl(t types.Type, n *ast.TypeSpec) string {
	q := e.retainedOption(t)
	if q == nil {
		return ""
	}
	arg := e.valueType(q.option.Underlying().(*types.Signature).Params().At(0).Type(), n)
	return "#[allow(non_camel_case_types)]\npub type " + name(n.Name.Name) +
		" = Option<std::rc::Rc<dyn Fn(" + arg + ")>>;\n"
}

func (e Emitter) emitRetainedCallbackValue(x ast.Expr, want types.Type) string {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	isOption := e.retainedOption(want) != nil
	isCallback := e.retainedCallback(want)
	if !isOption && !isCallback || q == nil {
		return ""
	}
	if e.nilLiteral(x) {
		return "None"
	}
	rust := ordinaryRetainedCallbackRustType
	if isOption {
		rust = e.valueType(want, x)
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.FuncLit:
		plan := q.literals[v]
		if plan == nil {
			e.reject(v, "retained option/callback capture has no checked ownership plan")
		}
		return e.emitOrdinaryRetainedLiteral(plan, rust)
	case *ast.Ident:
		if f, _ := e.p.Info.Uses[v].(*types.Func); f != nil {
			if f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] == nil || f.Parent() != f.Pkg().Scope() ||
				!types.Identical(f.Type(), want.Underlying()) {
				e.reject(v, "retained callback requires the exact checked compiled function item")
			}
			return "{ let _g_fn: " + rust + " = Some(std::rc::Rc::new(" +
				e.object(f, f.Name()) + ")); _g_fn }"
		}
	}
	return "" // ordinary typed value copies use existing Clone paths
}

func (e Emitter) invokeRetainedCallback(n *ast.CallExpr) string {
	t := e.p.Info.TypeOf(n.Fun)
	opt := e.retainedOption(t)
	raw := e.retainedCallback(t)
	if opt == nil && !raw || e.p.Info.Types[n.Fun].IsType() {
		return ""
	}
	// A direct function call of the same shape is not a stored function
	// value. Keep its established direct/specialized function path.
	switch x := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		if v, _ := e.p.Info.Uses[x].(*types.Var); v == nil || e.closures[v] != nil {
			return ""
		}
	case *ast.SelectorExpr:
		if m := e.p.Info.Selections[x]; m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 {
			return ""
		}
	}
	s := t.Underlying().(*types.Signature)
	if n.Ellipsis.IsValid() || len(n.Args) != s.Params().Len() {
		e.reject(n, "retained option/callback argument shape is not lowered")
	}
	ops := append([]ast.Expr{n.Fun}, n.Args...)
	e.checkSiblingTrapOrder(ops, "retained callback mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(ops, "retained callback mixes calls with potentially trapping operands")
	var b strings.Builder
	b.WriteString("{ let _g_retained_fn = " + e.eval(n.Fun, nil) + "; ")
	var args []string
	for i, x := range n.Args {
		name := "_g_retained_arg_" + strconv.Itoa(i)
		b.WriteString("let " + name + " = " + e.eval(x, s.Params().At(i).Type()) + "; ")
		args = append(args, name)
	}
	b.WriteString("_g_retained_fn.as_ref().expect(\"call of nil Go function\")(" + strings.Join(args, ", ") + ") }")
	return b.String()
}

func (e Emitter) retainedCallbackNilTest(n *ast.BinaryExpr) string {
	left, right := n.X, n.Y
	if e.nilLiteral(left) {
		left, right = right, left
	}
	typ := e.p.Info.TypeOf(left)
	if !e.nilLiteral(right) || !e.retainedCallback(typ) && e.retainedOption(typ) == nil ||
		n.Op != token.EQL && n.Op != token.NEQ {
		return ""
	}
	method := "is_none"
	if n.Op == token.NEQ {
		method = "is_some"
	}
	return "(" + e.eval(left, nil) + ")." + method + "()"
}

func (e Emitter) retainedCallbackRecordDebug(spec *ast.TypeSpec) string {
	t := e.p.Info.Defs[spec.Name].Type()
	if !e.retainedCallbackRecord(t) {
		return ""
	}
	return fmt.Sprintf("impl std::fmt::Debug for %s { fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result { f.debug_struct(%s).finish_non_exhaustive() } }\n", name(spec.Name.Name), quote(spec.Name.Name))
}

func (c *Compiler) emitRetainedCallbackModule(top *strings.Builder) {
	if len(c.ordinaryRetainedOptions) == 0 {
		return
	}
	top.WriteString("pub mod go_retained_callback;\n")
	c.files["src/go_retained_callback.rs"] = []byte("pub type Callback = Option<std::rc::Rc<dyn Fn(crate::go_closed_any::ScalarAny, crate::go_slice::Slice<crate::go_closed_any::ScalarAny>) -> crate::go_closed_any::ScalarAny>>;\n")
}
