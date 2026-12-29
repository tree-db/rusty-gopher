package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// closedMethodProjection describes the exact implicit operations in a Go
// method expression targeting an ordinary value receiver. Dereferences are
// observable (nil panics); they are not erased by a promotion shortcut.
type closedMethodProjection struct {
	target      *types.Func
	fields      []*types.Var
	derefBefore []bool // one slot for each field, then one for receiver copy
}

func resolveClosedMethodProjection(selection *types.Selection, actual types.Type) (*closedMethodProjection, bool) {
	if selection == nil || selection.Kind() != types.MethodExpr || actual == nil {
		return nil, false
	}
	declared, ok := selection.Obj().(*types.Func)
	if !ok || declared.Pkg() == nil || types.IsInterface(actual) {
		return nil, false
	}
	if iface, ok := selection.Recv().Underlying().(*types.Interface); ok {
		if !types.Implements(actual, iface) {
			return nil, false
		}
	} else if !types.Identical(actual, selection.Recv()) {
		return nil, false
	}
	obj, path, _ := types.LookupFieldOrMethod(actual, false, declared.Pkg(), declared.Name())
	target, ok := obj.(*types.Func)
	if !ok || target.Pkg() != declared.Pkg() || len(path) == 0 ||
		!types.Identical(target.Type(), declared.Type()) {
		return nil, false
	}
	sig := target.Type().(*types.Signature)
	if sig.Recv() == nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.RecvTypeParams().Len() != 0 {
		return nil, false
	}
	if _, ok := types.Unalias(sig.Recv().Type()).(*types.Pointer); ok {
		return nil, false
	}
	plan := &closedMethodProjection{target: target}
	t := actual
	for i := 0; i < len(path); i++ {
		ptr, deref := types.Unalias(t).(*types.Pointer)
		if deref {
			t = ptr.Elem()
		}
		plan.derefBefore = append(plan.derefBefore, deref)
		if i == len(path)-1 {
			if !types.Identical(t, sig.Recv().Type()) {
				return nil, false
			}
			break
		}
		rec, ok := t.Underlying().(*types.Struct)
		if !ok || path[i] < 0 || path[i] >= rec.NumFields() {
			return nil, false
		}
		field := rec.Field(path[i])
		if !field.Embedded() {
			return nil, false
		}
		plan.fields = append(plan.fields, field)
		t = field.Type()
	}
	return plan, true
}

// caller passes the evaluated expression for receiver and each explicit argument.
// Separating argument temporaries from the implicit projected receiver load is
// essential for promoted nil value receivers.
func (p closedMethodProjection) rustCall(receiver string, args []string, method string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "{ let _rg_receiver = %s;", receiver)
	vars := []string{}
	for i, arg := range args {
		key := fmt.Sprintf("_rg_arg%d", i)
		fmt.Fprintf(&b, "let %s = %s;", key, arg)
		vars = append(vars, key)
	}
	place := "_rg_receiver"
	for i, deref := range p.derefBefore {
		if deref {
			place += ".with(|v| v.clone())"
		}
		if i < len(p.fields) {
			place += "." + name(p.fields[i].Name())
		}
	}
	fmt.Fprintf(&b, "%s(%s) }", method, strings.Join(append([]string{place}, vars...), ","))
	return b.String()
}

// Layout admission is deliberately limited to a direct, SINGLE embedded
// *local named plain value record with known positive Go size. Only this
// containing record, never Ptr<T> in general, receives identity equality.
type closedMethodLayout struct {
	outer, inner *types.Named
	field        *types.Var
}
type closedMethodSite struct {
	projection    *closedMethodProjection
	anonymousZero bool
}
type closedMethodSites struct {
	calls    map[*ast.CallExpr]closedMethodSite
	bindings map[*ast.AssignStmt]bool
	layouts  map[*types.Named]closedMethodLayout
}

func (c *Compiler) planClosedProjectedMethods() {
	if len(c.pkgs) != 1 {
		return
	}
	for _, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || len(p.Files) != 1 || len(p.Files[0].Imports) != 0 || len(p.Info.InitOrder) != 0 {
			return
		}
		// Most commands have no unbound method expression. Do not invoke the
		// host/toolchain check or walk their functions.
		hasExpr := false
		for _, sel := range p.Info.Selections {
			if sel.Kind() == types.MethodExpr {
				hasExpr = true
				break
			}
		}
		if !hasExpr {
			return
		}
		e := Emitter{c: c, p: p}
		pl := &closedMethodSites{map[*ast.CallExpr]closedMethodSite{}, map[*ast.AssignStmt]bool{}, map[*types.Named]closedMethodLayout{}}
		slots := map[types.Object]*types.Selection{}
		decls := map[types.Object]*ast.AssignStmt{}
		used := map[*ast.Ident]bool{}
		f := p.Files[0]
		for _, g := range f.Comments {
			for _, x := range g.List {
				if strings.HasPrefix(x.Text, "//go:") || strings.HasPrefix(x.Text, "//line ") || strings.HasPrefix(x.Text, "/*line ") {
					return
				}
			}
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && (fn.Body == nil || fn.Type.TypeParams != nil || (fn.Recv == nil && fn.Name.Name == "init")) {
				return
			}
		}
		ast.Inspect(f, func(node ast.Node) bool {
			a, ok := node.(*ast.AssignStmt)
			if !ok || a.Tok != token.DEFINE || len(a.Rhs) != 1 || len(a.Lhs) != 1 {
				return true
			}
			id, ok := a.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(a.Rhs[0]).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			s := p.Info.Selections[sel]
			if s == nil || s.Kind() != types.MethodExpr {
				return true
			}
			obj, _ := p.Info.Defs[id].(*types.Var)
			if obj != nil && obj.Name() != "_" {
				slots[obj] = s
				decls[obj] = a
			}
			return true
		})
		valid := true
		ast.Inspect(f, func(node ast.Node) bool {
			if !valid {
				return false
			}
			switch node.(type) {
			case *ast.GoStmt, *ast.SelectStmt, *ast.DeferStmt, *ast.FuncLit, *ast.MapType, *ast.ArrayType, *ast.ChanType:
				valid = false
				return false
			}
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			var s *types.Selection
			switch x := ast.Unparen(call.Fun).(type) {
			case *ast.Ident:
				s = slots[p.Info.Uses[x]]
				if s != nil {
					used[x] = true
					pl.bindings[decls[p.Info.Uses[x]]] = true
				}
			case *ast.SelectorExpr:
				s = p.Info.Selections[x]
			}
			if s == nil || s.Kind() != types.MethodExpr {
				return true
			}
			actual := p.Info.TypeOf(call.Args[0])
			pr, ok := resolveClosedMethodProjection(s, actual)
			if !ok || pr.target.Pkg() != p.Type {
				valid = false
				return false
			}
			sig := pr.target.Type().(*types.Signature)
			r, _ := types.Unalias(sig.Recv().Type()).(*types.Named)
			if r == nil || r.Obj().Parent() != p.Type.Scope() || len(call.Args) != sig.Params().Len()+1 || sig.Results().Len() > 1 {
				valid = false
				return false
			}
			for _, tu := range []*types.Tuple{sig.Params(), sig.Results()} {
				for i := 0; i < tu.Len(); i++ {
					if !genericScalar(tu.At(i).Type()) {
						valid = false
						return false
					}
				}
			}
			site := closedMethodSite{projection: pr}
			switch {
			case len(pr.fields) == 0:
				if _, ok := r.Underlying().(*types.Struct); !ok || !types.Identical(actual, r) {
					valid = false
					return false
				}
			case len(pr.fields) == 1:
				fi := pr.fields[0]
				t, ok := types.Unalias(actual).(*types.Pointer)
				if ok {
					outer, _ := types.Unalias(t.Elem()).(*types.Named)
					inner, ok := types.Unalias(fi.Type()).(*types.Pointer)
					if outer == nil || outer.Obj().Pkg() != p.Type || outer.Obj().Parent() != p.Type.Scope() || outer.TypeParams().Len() != 0 || outer.TypeArgs().Len() != 0 || !ok ||
						!types.Identical(inner.Elem(), r) || !e.nonzeroPlainRecordPointer(inner) || !pr.derefBefore[0] || !pr.derefBefore[1] {
						valid = false
						return false
					}
					st, ok := outer.Underlying().(*types.Struct)
					if !ok || st.NumFields() != 1 || st.Field(0) != fi || st.Tag(0) != "" {
						valid = false
						return false
					}
					pl.layouts[outer] = closedMethodLayout{outer, r, fi}
				} else {
					st, ok := actual.(*types.Struct)
					lit, islit := ast.Unparen(call.Args[0]).(*ast.CompositeLit)
					if !ok || !islit || len(lit.Elts) != 0 || st.NumFields() != 1 || st.Field(0) != fi || !types.Identical(fi.Type(), r) || e.nominalScalar(r) == nil || pr.derefBefore[0] || pr.derefBefore[1] {
						valid = false
						return false
					}
					site.anonymousZero = true
				}
			default:
				valid = false
				return false
			}
			pl.calls[call] = site
			return true
		})
		if !valid || len(pl.calls) == 0 {
			return
		}
		// Local function bindings are compile-time aliases only when every
		// use is one of the certified direct calls. Any escape, comparison,
		// mutation, compound assignment, address, or shadowed use is excluded.
		for id, obj := range p.Info.Uses {
			if slots[obj] != nil && !used[id] {
				return
			}
		}
		// The broader direct-value call paths are only composed in the new
		// closed promoted-record profile; leave unrelated commands untouched.
		if len(pl.bindings) != len(slots) || len(pl.layouts) == 0 || !c.literalNumericProfile() {
			return
		}
		c.closedProjectedMethods = pl
	}
}

func (e Emitter) closedMethodRecordDecl(a *ast.TypeSpec) string {
	if p := e.c.closedProjectedMethods; p != nil && e.production() && e.genericName == "" {
		n, _ := e.p.Info.Defs[a.Name].Type().(*types.Named)
		l, ok := p.layouts[n]
		if !ok {
			return ""
		}
		e.c.usesPtr = true
		e.c.usesScalarPointerIdentity = true
		nm := name(n.Obj().Name())
		field := name(l.field.Name())
		pt := e.valueType(l.field.Type(), a)
		vis := "pub"
		if e.c.privateRecordType(n) {
			vis = "pub(crate)"
		}
		return fmt.Sprintf("#[derive(Clone, Debug, Default)]\n%s struct %s { %s %s: %s }\nimpl PartialEq for %s { fn eq(&self, other:&Self)->bool { self.%s.same_scalar_slot(&other.%s) } }\nimpl Eq for %s {}\n", vis, nm, e.c.libraryMemberVisibility(l.field.Name()), field, pt, nm, field, field, nm)
	}
	return ""
}

func (e Emitter) closedProjectedMethodCall(call *ast.CallExpr) string {
	if e.c.closedProjectedMethods == nil || !e.production() || e.genericName != "" {
		return ""
	}
	s, ok := e.c.closedProjectedMethods.calls[call]
	if !ok {
		return ""
	}
	p := s.projection
	sig := p.target.Type().(*types.Signature)
	t := sig.Recv().Type()
	// Go specifies the order of actual calls, not all ordinary variable
	// reads beside calls. Only take snapshots across effects when each
	// other operand has a stable value or is a direct ordered call itself.
	if len(call.Args) > 1 {
		effect := false
		for _, x := range call.Args {
			o := e.goOperandOrder(x)
			effect = effect || o.call || o.unorderedEffect || o.trap != nil
		}
		if effect {
			for _, x := range call.Args {
				if !e.closedMethodOrderOperand(x) {
					e.reject(x, "unproved method expression operand snapshot beside an effect")
				}
			}
		}
	}
	e.checkSiblingTrapOrder(call.Args, "method expression receiver/arguments mix calls with potentially trapping operands")
	args := []string{}
	for i, x := range call.Args[1:] {
		args = append(args, e.eval(x, sig.Params().At(i).Type()))
	}
	recv := ""
	if s.anonymousZero {
		// Exact empty fresh literal with the single named embedded scalar:
		// construction has zero effects and the projected value is its zero.
		tmp := *p
		tmp.fields = nil
		tmp.derefBefore = []bool{false}
		p = &tmp
		recv = e.zero(t, call)
	} else {
		recv = e.eval(call.Args[0], e.p.Info.TypeOf(call.Args[0]))
	}
	method := e.receiverType(t, call) + "::" + name(p.target.Name())
	if n := e.flatReceiver(t); n != nil {
		method = "crate::" + packageName(n.Obj().Pkg().Path()) + "::" + flatMethodName(n, p.target.Name())
	}
	return p.rustCall(recv, args, method)
}

// Addressing a bare local yields its stable allocation, not the value
// stored there. No selectors/indices (which could evaluate or panic).
func (e Emitter) closedMethodOrderAtom(x ast.Expr) bool {
	x = ast.Unparen(x)
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	if id, ok := x.(*ast.Ident); ok {
		return e.p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
	}
	u, ok := x.(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return false
	}
	id, ok := ast.Unparen(u.X).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
}

func (e Emitter) closedMethodOrderOperand(x ast.Expr) bool {
	if e.closedMethodOrderAtom(x) {
		return true
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.p.Info.ObjectOf(id).(*types.Func)
	if !ok || fn.Pkg() != e.p.Type || fn.Parent() != e.p.Type.Scope() {
		return false
	}
	for _, a := range call.Args {
		if !e.closedMethodOrderAtom(a) {
			return false
		}
	}
	return true
}
