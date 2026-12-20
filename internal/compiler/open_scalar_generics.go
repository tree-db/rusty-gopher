package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Export a live Rust generic API rather than specializing it to call sites in
// this crate. Matching is on constraints, type identities and a small AST
// grammar, never on a Go package or function spelling.
type openScalarGeneric struct {
	p         *Package
	f         *ast.FuncDecl
	sig       *types.Signature
	parameter *types.TypeParam
	ordered   bool
}

var openOrderKind = map[types.BasicKind]bool{
	types.Int: true, types.Int8: true, types.Int16: true, types.Int32: true, types.Int64: true,
	types.Uint: true, types.Uint8: true, types.Uint16: true, types.Uint32: true, types.Uint64: true,
	types.Uintptr: true, types.Float32: true, types.Float64: true, types.String: true,
}

func openOrdered(t types.Type) bool {
	iface, ok := types.Unalias(t).Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return false
	}
	u, ok := iface.EmbeddedType(0).(*types.Union)
	if !ok || u.Len() != len(openOrderKind) {
		return false
	}
	seen := map[types.BasicKind]bool{}
	for i := 0; i < u.Len(); i++ {
		term := u.Term(i)
		b, ok := types.Unalias(term.Type()).(*types.Basic)
		if !ok || !term.Tilde() || !openOrderKind[b.Kind()] || seen[b.Kind()] {
			return false
		}
		seen[b.Kind()] = true
	}
	return true
}

func openGenericHeader(p *Package, f *ast.FuncDecl, s *types.Signature) *openScalarGeneric {
	if f.Body == nil || s.Recv() != nil || s.TypeParams().Len() != 1 || s.Results().Len() != 1 || s.Results().At(0).Name() != "" || s.Params().Len() == 0 {
		return nil
	}
	tp := s.TypeParams().At(0)
	ordered := openOrdered(tp.Constraint())
	if !ordered && !types.Identical(tp.Constraint(), types.Universe.Lookup("comparable").Type()) {
		return nil
	}
	g := &openScalarGeneric{p: p, f: f, sig: s, parameter: tp, ordered: ordered}
	if g.rustType(s.Results().At(0).Type()) == "" {
		return nil
	}
	for i := 0; i < s.Params().Len(); i++ {
		v := s.Params().At(i)
		if v.Name() == "" || v.Name() == "_" {
			return nil
		}
		if s.Variadic() && i == s.Params().Len()-1 {
			x, ok := v.Type().(*types.Slice)
			if !ok || x.Elem() != tp || s.Params().Len() != 1 {
				return nil
			}
		} else if v.Type() != tp {
			return nil
		}
	}
	return g
}

func (g *openScalarGeneric) rustType(t types.Type) string {
	if t == g.parameter {
		return "T"
	}
	switch {
	case types.Identical(t, types.Typ[types.Bool]):
		return "bool"
	case types.Identical(t, types.Typ[types.Int]):
		return "i64"
	}
	return ""
}

// Bind each referenced object rather than matching spelling. Small enough
// to fail closed on other statements, conversions and closure effects.
type openScalarEmitter struct {
	g     *openScalarGeneric
	bound map[types.Object]string
	next  int
	calls map[*types.Func]*openScalarGeneric
}

func (e *openScalarEmitter) bind(o types.Object) string {
	if o == nil {
		return ""
	}
	x := fmt.Sprintf("_go_generic_%d", e.next)
	e.next++
	e.bound[o] = x
	return x
}
func (e *openScalarEmitter) expr(x ast.Expr) string {
	i := e.g.p.Info
	x = ast.Unparen(x)
	switch v := i.Types[x].Value; {
	case v != nil && v.Kind() == constant.Bool:
		return v.ExactString()
	case v != nil && v.Kind() == constant.Int:
		n, ok := constant.Int64Val(v)
		if !ok {
			return ""
		}
		return fmt.Sprintf("(%di64)", n)
	}
	switch a := x.(type) {
	case *ast.Ident:
		b := e.bound[i.Uses[a]]
		if b != "" {
			return b + ".clone()"
		}
	case *ast.UnaryExpr:
		if a.Op != token.NOT {
			return ""
		}
		if s := e.expr(a.X); s != "" {
			return "(!(" + s + "))"
		}
	case *ast.BinaryExpr:
		l, r := e.expr(a.X), e.expr(a.Y)
		if l == "" || r == "" {
			return ""
		}
		if i.TypeOf(a.X) == e.g.parameter && i.TypeOf(a.Y) == e.g.parameter {
			const pref = "crate::go_public_generic::"
			switch a.Op {
			case token.EQL:
				return pref + "Comparable::go_eq(&" + l + ", &" + r + ")"
			case token.NEQ:
				return "!" + pref + "Comparable::go_eq(&" + l + ", &" + r + ")"
			case token.LSS:
				if e.g.ordered {
					return pref + "Ordered::go_lt(&" + l + ", &" + r + ")"
				}
			case token.GTR:
				if e.g.ordered {
					return pref + "Ordered::go_gt(&" + l + ", &" + r + ")"
				}
			}
			return ""
		}
		if a.Op != token.LAND && a.Op != token.LOR && a.Op != token.EQL && a.Op != token.NEQ && a.Op != token.LSS && a.Op != token.LEQ && a.Op != token.GTR && a.Op != token.GEQ {
			return ""
		}
		return "(" + l + " " + a.Op.String() + " " + r + ")"
	case *ast.CallExpr:
		id := genericCallee(a.Fun)
		if id == nil || a.Ellipsis.IsValid() {
			return ""
		}
		fn, _ := i.Uses[id].(*types.Func)
		callee := e.calls[fn]
		ins, ok := i.Instances[id]
		if callee == nil || !ok || callee.p != e.g.p || callee.sig.Variadic() || len(a.Args) != callee.sig.Params().Len() ||
			callee.ordered && !e.g.ordered || ins.TypeArgs.Len() != 1 || ins.TypeArgs.At(0) != e.g.parameter {
			return ""
		}
		args := make([]string, len(a.Args))
		for j, arg := range a.Args {
			args[j] = e.expr(arg)
			if args[j] == "" {
				return ""
			}
		}
		return "crate::" + packageName(callee.p.ImportPath) + "::" + name(fn.Name()) + "::<T>(" + strings.Join(args, ", ") + ")"
	}
	return ""
}

func (e *openScalarEmitter) block(b *ast.BlockStmt) (string, bool) {
	i := e.g.p.Info
	var out strings.Builder
	for _, stmt := range b.List {
		switch a := stmt.(type) {
		case *ast.ReturnStmt:
			if len(a.Results) != 1 {
				return "", false
			}
			v := e.expr(a.Results[0])
			if v == "" {
				return "", false
			}
			fmt.Fprintf(&out, "return %s;\n", v)
		case *ast.AssignStmt:
			if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return "", false
			}
			id, ok := a.Lhs[0].(*ast.Ident)
			if !ok || id.Name == "_" || i.Defs[id] == nil {
				return "", false
			}
			v := e.expr(a.Rhs[0])
			if v == "" {
				return "", false
			}
			t := e.g.rustType(i.Defs[id].Type())
			if t == "" {
				return "", false
			}
			fmt.Fprintf(&out, "let %s: %s = %s;\n", e.bind(i.Defs[id]), t, v)
		case *ast.DeclStmt:
			d, ok := a.Decl.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR || len(d.Specs) != 1 {
				return "", false
			}
			s, ok := d.Specs[0].(*ast.ValueSpec)
			if !ok || len(s.Names) != 1 || len(s.Values) != 0 || s.Names[0].Name == "_" {
				return "", false
			}
			o := i.Defs[s.Names[0]]
			if o == nil || o.Type() != e.g.parameter {
				return "", false
			}
			fmt.Fprintf(&out, "let %s: T = T::go_zero();\n", e.bind(o))
		case *ast.IfStmt:
			if a.Init != nil || a.Else != nil {
				return "", false
			}
			v := e.expr(a.Cond)
			if v == "" {
				return "", false
			}
			z, ok := e.block(a.Body)
			if !ok {
				return "", false
			}
			fmt.Fprintf(&out, "if %s {\n%s}\n", v, z)
		case *ast.RangeStmt:
			id, ok := ast.Unparen(a.X).(*ast.Ident)
			if !ok || !e.g.sig.Variadic() || i.Uses[id] != e.g.sig.Params().At(0) || a.Tok != token.DEFINE {
				return "", false
			}
			k, ok := a.Key.(*ast.Ident)
			if !ok || k.Name != "_" {
				return "", false
			}
			v, ok := a.Value.(*ast.Ident)
			if !ok || v.Name == "_" || i.Defs[v] == nil {
				return "", false
			}
			n := e.bind(i.Defs[v])
			z, ok := e.block(a.Body)
			if !ok {
				return "", false
			}
			fmt.Fprintf(&out, "for %s in %s.iter().cloned() {\n%s}\n", n, e.bound[i.Uses[id]], z)
		default:
			return "", false
		}
	}
	return out.String(), true
}

func (g *openScalarGeneric) render(candidates map[*types.Func]*openScalarGeneric) (string, bool) {
	e := &openScalarEmitter{g: g, bound: map[types.Object]string{}, calls: candidates}
	args := make([]string, g.sig.Params().Len())
	for j := range args {
		t := "T"
		if g.sig.Variadic() {
			t = "&[T]"
		}
		args[j] = e.bind(g.sig.Params().At(j)) + ": " + t
	}
	body, ok := e.block(g.f.Body)
	if !ok {
		return "", false
	}
	bound := "Comparable"
	if g.ordered {
		bound = "Ordered"
	}
	vis := "pub(crate)"
	if ast.IsExported(g.f.Name.Name) {
		vis = "pub"
	}
	return fmt.Sprintf("%s fn %s<T: crate::go_public_generic::%s>(%s) -> %s {\n%s}\n", vis, name(g.f.Name.Name), bound, strings.Join(args, ", "), g.rustType(g.sig.Results().At(0).Type()), body), true
}

func (c *Compiler) openOrderedDeclaration(o types.Object) bool {
	if o == nil {
		return false
	}
	for _, g := range c.openScalarAPI {
		if g.ordered && g.parameter.Constraint() == o.Type() {
			return true
		}
	}
	return false
}

func (c *Compiler) collectOpenScalarCandidates() {
	c.openScalarAPI = map[*types.Func]*openScalarGeneric{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, n := range f.Decls {
				d, ok := n.(*ast.FuncDecl)
				if !ok || d.Type.TypeParams == nil {
					continue
				}
				fn, ok := p.Info.Defs[d.Name].(*types.Func)
				if !ok || c.testHelpers[fn] != nil {
					continue
				}
				sig := fn.Type().(*types.Signature)
				// The authenticated closed graph specializes pointer identity;
				// the ordinary open scalar API does not accept pointers.
				if c.officialRundir && closedScalarPointerIdentity(p, d, sig) {
					continue
				}
				if q := openGenericHeader(p, d, sig); q != nil {
					c.openScalarAPI[fn] = q
				}
			}
		}
	}
	// Eliminate callers whose referenced forms or body grammar did not survive.
	// This fixpoint drops candidates only. Iteration order cannot affect the
	// final graph; rendering does not use map order or emit diagnostics.
	for {
		var reject []*types.Func
		for f, g := range c.openScalarAPI {
			if _, ok := g.render(c.openScalarAPI); !ok {
				reject = append(reject, f)
			}
		}
		if len(reject) == 0 {
			break
		}
		for _, f := range reject {
			delete(c.openScalarAPI, f)
		}
	}
	// Avoid replacing previously admitted private scalar specializations when
	// there is no open API in the package.
	live := map[*Package]bool{}
	for f, g := range c.openScalarAPI {
		if f.Exported() {
			live[g.p] = true
		}
	}
	for f, g := range c.openScalarAPI {
		if !live[g.p] {
			delete(c.openScalarAPI, f)
		}
	}
}

// A snapshot of an ordinary caller expression must not cross a sibling
// mutation unless every free read is independent of it. Closures and address
// taking taint the exact typed local, not its spelling.
func (c *Compiler) collectOpenScalarUnstable() {
	c.openScalarUnstable = map[*types.Var]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		mark := func(id *ast.Ident) {
			if v, ok := p.Info.ObjectOf(id).(*types.Var); ok {
				c.openScalarUnstable[v] = true
			}
		}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch q := n.(type) {
				case *ast.UnaryExpr:
					if q.Op == token.AND {
						if id, ok := ast.Unparen(q.X).(*ast.Ident); ok {
							mark(id)
						}
					}
				case *ast.FuncLit:
					ast.Inspect(q.Body, func(at ast.Node) bool {
						if id, ok := at.(*ast.Ident); ok {
							mark(id)
						}
						return true
					})
					return false
				}
				return true
			})
		}
	}
}

func (e Emitter) checkOpenScalarSnapshots(group []ast.Expr) {
	e.checkStableScalarSnapshots(group, "open scalar generic sibling effect needs stable unaddressed lexical scalars or constants")
}

func (e Emitter) checkStableScalarSnapshots(group []ast.Expr, diagnostic string) {
	if len(group) < 2 {
		return
	}
	effect := false
	for _, input := range group {
		if input == nil {
			continue
		}
		ast.Inspect(input, func(n ast.Node) bool {
			if n == nil || effect {
				return false
			}
			if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			if f, ok := n.(*ast.CallExpr); ok {
				_, effect = e.orderCallKind(f)
			}
			return !effect
		})
		if effect {
			break
		}
	}
	if !effect {
		return
	}
	for _, input := range group {
		if input == nil {
			continue
		}
		ast.Inspect(input, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			if x, ok := n.(ast.Expr); ok && (e.unevaluatedOrderExpr(x) || e.p.Info.Types[x].Value != nil) {
				return false
			}
			switch z := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				// Conversions, len/cap and other nonlexical forms are
				// computations; their free reads are not sequenced.
				lexical, _ := e.orderCallKind(z)
				return !lexical
			case *ast.SelectorExpr:
				if _, ok := e.p.Info.ObjectOf(z.Sel).(*types.Var); ok {
					e.reject(z, diagnostic)
				}
				return false
			case *ast.IndexExpr, *ast.StarExpr:
				e.reject(n, diagnostic)
			case *ast.Ident:
				v, ok := e.p.Info.ObjectOf(z).(*types.Var)
				if !ok || v.IsField() {
					// A bare identifier bound to a field is the label in a
					// keyed struct literal, not an evaluated read. A field
					// selection is handled above, before its label is visited;
					// identifiers used as map keys bind to ordinary values.
					return true
				}
				b, isscalar := types.Unalias(v.Type()).Underlying().(*types.Basic)
				if !isscalar || (!openOrderKind[b.Kind()] && b.Kind() != types.Bool) || v.Pkg() != e.p.Type ||
					v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.openScalarUnstableVar(v) {
					e.reject(z, diagnostic)
				}
			}
			return true
		})
	}
}

func (e Emitter) openScalarUnstableVar(v *types.Var) bool {
	return e.slots[v] || e.c.openScalarUnstable[v] || e.recursiveBorrow[v] != ""
}

func (c *Compiler) bindOpenScalar(p *Package, n *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	s, ok := ins.Type.(*types.Signature)
	if !ok || ins.TypeArgs.Len() != 1 {
		c.bad(id.Pos(), "unsupported", "invalid direct open scalar generic call")
	}
	if (!s.Variadic() && (n.Ellipsis.IsValid() || len(n.Args) != s.Params().Len())) ||
		(s.Variadic() && n.Ellipsis.IsValid() && len(n.Args) != 1) {
		c.bad(id.Pos(), "unsupported", "open scalar generic call requires direct arguments or one expanded variadic slice")
	}
	for _, x := range n.Args {
		if _, tuple := p.Info.TypeOf(x).(*types.Tuple); tuple {
			c.bad(x.Pos(), "unsupported", "open scalar generic calls do not lower tuple forwarding")
		}
	}
	b, ok := types.Unalias(ins.TypeArgs.At(0)).Underlying().(*types.Basic)
	if !ok || (!openOrderKind[b.Kind()] && (d.open.ordered || b.Kind() != types.Bool)) {
		c.bad(id.Pos(), "unsupported", "open scalar generic callers require ordered builtin scalars or comparable bool")
	}
	if b.Kind() == types.Uintptr {
		// Operands are evaluated in source order with no unsequenced address conversion;
		// the existing uintptr profile still governs this distinct ABI.
		if !c.numericUintptrOrder {
			c.bad(id.Pos(), "unsupported", "open scalar generic uintptr requires prechecked numeric uintptr profile")
		}
	}
	c.genericCalls[n] = &genericSpec{Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name), signature: s, open: d.open, openType: ins.TypeArgs.At(0)}
}

func (e Emitter) emitOpenScalarCall(n *ast.CallExpr, s *genericSpec) string {
	e.checkSiblingTrapOrder(n.Args, "open scalar generic call mixes calls with potentially trapping operands")
	e.checkOpenScalarSnapshots(n.Args)
	if !s.signature.Variadic() {
		args := make([]string, len(n.Args))
		for j, x := range n.Args {
			args[j] = e.eval(x, s.signature.Params().At(j).Type())
		}
		return "crate::" + packageName(s.Package) + "::" + s.Symbol + "::<" + e.valueType(s.openType, n) + ">(" + strings.Join(args, ", ") + ")"
	}
	t := s.signature.Params().At(0).Type().(*types.Slice)
	if n.Ellipsis.IsValid() {
		return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(&(" + e.eval(n.Args[0], t) + ").to_vec())"
	}
	args := make([]string, len(n.Args))
	for j, x := range n.Args {
		args[j] = e.eval(x, t.Elem())
	}
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "::<" + e.valueType(t.Elem(), n) + ">(&[" + strings.Join(args, ", ") + "])"
}

const goOpenScalarGenericRuntime = `
mod sealed { pub trait Seal {} }
pub trait Comparable: Clone + sealed::Seal {
    fn go_zero() -> Self;
    fn go_eq(&self, other: &Self) -> bool;
}
pub trait Ordered: Comparable {
    fn go_lt(&self, other: &Self) -> bool;
    fn go_gt(&self, other: &Self) -> bool { other.go_lt(self) }
}
macro_rules! ordered {
    ($($t:ty),*) => { $(impl sealed::Seal for $t {}
    impl Comparable for $t {
        fn go_zero() -> Self { Self::default() }
        fn go_eq(&self, other: &Self) -> bool { self == other }
    }
    impl Ordered for $t { fn go_lt(&self, other: &Self) -> bool { self < other } })* }
}
ordered!(i8,i16,i32,i64,u8,u16,u32,u64,f32,f64);
impl sealed::Seal for bool {}
impl Comparable for bool {
    fn go_zero() -> Self { false }
    fn go_eq(&self, other: &Self) -> bool { self == other }
}
impl sealed::Seal for crate::go_string::Str {}
impl Comparable for crate::go_string::Str {
    fn go_zero() -> Self { Self::default() }
    fn go_eq(&self, other: &Self) -> bool { self.bytes() == other.bytes() }
}
impl Ordered for crate::go_string::Str {
    fn go_lt(&self, other: &Self) -> bool { self.bytes() < other.bytes() }
}
// A named Go scalar remains distinguishable without opening the operator
// implementation to arbitrary downstream code. Tag never participates.
pub struct Named<Tag, T>(T, std::marker::PhantomData<fn() -> Tag>);
impl<Tag, T> Named<Tag, T> {
    pub fn new(value: T) -> Self { Self(value, std::marker::PhantomData) }
    pub fn into_raw(self) -> T { self.0 }
}
impl<Tag, T: Comparable> Clone for Named<Tag, T> {
    fn clone(&self) -> Self { Self::new(self.0.clone()) }
}
impl<Tag, T: Comparable> sealed::Seal for Named<Tag, T> {}
impl<Tag, T: Comparable> Comparable for Named<Tag, T> {
    fn go_zero() -> Self { Self::new(T::go_zero()) }
    fn go_eq(&self, other: &Self) -> bool { self.0.go_eq(&other.0) }
}
impl<Tag, T: Ordered> Ordered for Named<Tag, T> {
    fn go_lt(&self, other: &Self) -> bool { self.0.go_lt(&other.0) }
}
`
