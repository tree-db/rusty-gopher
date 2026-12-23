package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A closed native component body must be lowered from its original typed
// statements. Layout and signatures are necessary, not permission to replace
// list methods with a host collection. Keep this probe separate from default
// emission until the constructor and caller/escape census are joined.
//
// Owner fields retain strong node pointers. Same-concrete-node fields are
// weak arena edges. The Rust names supplied here already belong to the
// component's source-file symbol inventory.
type recursiveScalarBodyFamily struct {
	node                   *concreteRecursiveScalarLayout
	owner                  *concreteRecursiveScalarOwnerLayout
	nodeSymbol, ownerSymbol string
	methods                map[*types.Func]*recursiveScalarMethodBinding
}

type recursiveScalarBody struct {
	q        *recursiveScalarBodyFamily
	p        *Package
	subst    map[*types.TypeParam]types.Type
	result   types.Type
	locals   map[*types.Var]string
	callback map[*types.Var]*types.Signature
	position ast.Node
}

func (q *recursiveScalarBodyFamily) concrete(t types.Type) string {
	if t == nil || q == nil || q.node == nil || q.owner == nil || q.nodeSymbol == "" || q.ownerSymbol == "" ||
		q.nodeSymbol == q.ownerSymbol {
		return ""
	}
	switch {
	case types.Identical(t, q.node.runtime.named):
		return q.nodeSymbol
	case types.Identical(t, q.owner.named):
		return q.ownerSymbol
	}
	return ""
}

func (q *recursiveScalarBodyFamily) receiver(t types.Type) (string, bool) {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return "", false
	}
	return q.concrete(ptr.Elem()), q != nil && q.node != nil && q.node.runtime != nil && types.Identical(ptr.Elem(), q.node.runtime.named)
}

func (b *recursiveScalarBody) refuse(at ast.Node) string {
	if b.position == nil {
		b.position = at
	}
	return ""
}

// Substitute only the receiver/function's one checked scalar argument and
// these two exact named instances. Do not silently erase nominal
// aliases, mismatched formals, unplanned instances, or deeper pointer types.
func (b *recursiveScalarBody) actual(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	switch n := t.(type) {
	case *types.TypeParam:
		return b.subst[n]
	case *types.Basic:
		if t == types.Typ[types.Int] {
			return t
		}
	case *types.Pointer:
		if el := b.actual(n.Elem()); b.q.concrete(el) != "" {
			return types.NewPointer(el)
		}
	case *types.Named:
		if n.TypeArgs().Len() != 1 {
			return nil
		}
		arg := b.actual(n.TypeArgs().At(0))
		if arg != nil {
			for _, v := range []*types.Named{b.q.node.runtime.named, b.q.owner.named} {
				if n.Origin() == v.Origin() && types.Identical(arg, v.TypeArgs().At(0)) {
					return v
				}
			}
		}
	}
	return nil
}

func (b *recursiveScalarBody) rust(t types.Type) string {
	if t == types.Typ[types.Int] {
		return "i64"
	}
	s, node := b.q.receiver(t)
	switch {
	case s == "":
		return ""
	case node:
		return "crate::go_recursive_record::RecursivePtr<" + s + ">"
	default:
		return "crate::go_ptr::Ptr<" + s + ">"
	}
}

func (b *recursiveScalarBody) field(pick *types.Selection) (string, *types.Var, bool) {
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return "", nil, false
	}
	rec, ok := b.actual(pick.Recv()).(*types.Pointer)
	if !ok {
		return "", nil, false
	}
	n, _ := rec.Elem().(*types.Named)
	sym := b.q.concrete(n)
	if sym == "" {
		return "", nil, false
	}
	row := n.Underlying().(*types.Struct)
	i := pick.Index()[0]
	v, ok := pick.Obj().(*types.Var)
	if !ok || i < 0 || i >= row.NumFields() {
		return "", nil, false
	}
	f := row.Field(i)
	if f.Origin() != v.Origin() || !types.Identical(f.Type(), b.actual(pick.Type())) || b.rust(f.Type()) == "" {
		return "", nil, false
	}
	return sym, f, n == b.q.node.runtime.named && b.q.node.runtime.edge[f]
}

func (b *recursiveScalarBody) varOf(n ast.Expr) *types.Var {
	id, _ := ast.Unparen(n).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	v, _ := b.p.Info.ObjectOf(id).(*types.Var)
	return v
}

func (b *recursiveScalarBody) newLocal(v *types.Var) string {
	key := fmt.Sprintf("_g_graph_v%d", len(b.locals))
	b.locals[v] = key
	return key
}

func (b *recursiveScalarBody) ptrLiteral(n *ast.UnaryExpr, t types.Type) string {
	lit, ok := ast.Unparen(n.X).(*ast.CompositeLit)
	rt, isNode := b.q.receiver(t)
	if !ok || rt == "" || !types.Identical(b.actual(b.p.Info.TypeOf(lit)), t.(*types.Pointer).Elem()) {
		return b.refuse(n)
	}
	rec := t.(*types.Pointer).Elem().Underlying().(*types.Struct)
	byField := map[*types.Var]bool{}
	var values []string
	for i, in := range lit.Elts {
		arg := in
		var f *types.Var
		if kv, ok := in.(*ast.KeyValueExpr); ok {
			key := b.varOf(kv.Key)
			if key == nil {
				return b.refuse(kv.Key)
			}
			for j := 0; j < rec.NumFields(); j++ {
				if rec.Field(j).Origin() == key.Origin() {
					f = rec.Field(j)
					break
				}
			}
			arg = kv.Value
		} else if i < rec.NumFields() {
			f = rec.Field(i)
		}
		if f == nil || byField[f] || b.rust(f.Type()) == "" {
			return b.refuse(in)
		}
		byField[f] = true
		value := b.value(arg, f.Type())
		if isNode && b.q.node.runtime.edge[f] {
			value = "(" + value + ").to_edge()"
		}
		values = append(values, name(f.Name())+": "+value)
	}
	if len(values) < rec.NumFields() {
		values = append(values, "..Default::default()")
	}
	row := rt + " { " + strings.Join(values, ", ") + " }"
	if isNode {
		return "<" + b.rust(t) + ">::new_with(|| " + row + ")"
	}
	return "<" + b.rust(t) + ">::new(" + row + ")"
}

func (b *recursiveScalarBody) value(x ast.Expr, want types.Type) string {
	if b.position != nil {
		return ""
	}
	if want == nil || b.rust(want) == "" {
		return b.refuse(x)
	}
	n := ast.Unparen(x)
	if id, ok := n.(*ast.Ident); ok && b.p.Info.Uses[id] == types.Universe.Lookup("nil") {
		if sym, _ := b.q.receiver(want); sym != "" {
			return "<" + b.rust(want) + ">::default()"
		}
		return b.refuse(x)
	}
	if !types.Identical(b.actual(b.p.Info.TypeOf(n)), want) {
		return b.refuse(x)
	}
	switch v := n.(type) {
	case *ast.Ident:
		if rust := b.locals[b.varOf(v)]; rust != "" {
			if want == types.Typ[types.Int] {
				return rust
			}
			return rust + ".clone()"
		}
	case *ast.SelectorExpr:
		_, f, edge := b.field(b.p.Info.Selections[v])
		if f != nil {
			host := b.value(v.X, b.actual(b.p.Info.TypeOf(v.X)))
			if edge {
				return "(" + host + ").load_edge(|v| &v." + name(f.Name()) + ")"
			}
			read := "v." + name(f.Name())
			if _, pointer := f.Type().(*types.Pointer); pointer {
				read += ".clone()"
			}
			return "(" + host + ").with(|v| " + read + ")"
		}
	case *ast.UnaryExpr:
		if v.Op == token.AND {
			return b.ptrLiteral(v, want)
		}
	}
	// In particular, there are no nested unproved calls, values of
	// functions/interfaces, pointee copies, globals, or taking local addresses.
	return b.refuse(x)
}

func (b *recursiveScalarBody) condition(n ast.Expr) string {
	x, ok := ast.Unparen(n).(*ast.BinaryExpr)
	if !ok || (x.Op != token.NEQ && x.Op != token.EQL) {
		return b.refuse(n)
	}
	a, c := x.X, x.Y
	isNil := func(x ast.Expr) bool {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return id != nil && b.p.Info.Uses[id] == types.Universe.Lookup("nil")
	}
	if isNil(a) {
		a, c = c, a
	}
	if !isNil(c) {
		return b.refuse(n)
	}
	t := b.actual(b.p.Info.TypeOf(a))
	if ptr, _ := b.q.receiver(t); ptr == "" {
		return b.refuse(n)
	}
	expr := "(" + b.value(a, t) + ").is_nil()"
	if x.Op == token.NEQ {
		return "!" + expr
	}
	return expr
}

func (b *recursiveScalarBody) assign(n *ast.AssignStmt) string {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 || (n.Tok != token.ASSIGN && n.Tok != token.DEFINE) {
		return b.refuse(n)
	}
	lhs, rhs := n.Lhs[0], n.Rhs[0]
	if v := b.varOf(lhs); v != nil {
		rv := b.value(rhs, b.actual(v.Type()))
		if n.Tok == token.DEFINE {
			id, _ := lhs.(*ast.Ident)
			if id == nil || b.p.Info.Defs[id] != v || b.locals[v] != "" {
				return b.refuse(lhs)
			}
			return "let mut " + b.newLocal(v) + " = " + rv + ";\n"
		}
		if l := b.locals[v]; l != "" {
			return l + " = " + rv + ";\n"
		}
	}
	if s, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && n.Tok == token.ASSIGN {
		_, f, edge := b.field(b.p.Info.Selections[s])
		if f != nil {
			// Evaluate the actual field host first, then the RHS. Checking
			// the final field address and changing the link are commit effects.
			host := b.value(s.X, b.actual(b.p.Info.TypeOf(s.X)))
			val := b.value(rhs, f.Type())
			prefix := "{ let _g_graph_host = " + host + "; let _g_graph_rhs = " + val + "; "
			field := "v." + name(f.Name())
			if edge {
				return prefix + "_g_graph_host.update_edge(|v| &mut " + field + ", _g_graph_rhs); }\n"
			}
			return prefix + "_g_graph_host.with_mut(|v| " + field + " = _g_graph_rhs); }\n"
		}
	}
	return b.refuse(lhs)
}

func (b *recursiveScalarBody) invoke(call *ast.CallExpr) string {
	if call.Ellipsis.IsValid() {
		return b.refuse(call)
	}
	if v := b.varOf(call.Fun); v != nil {
		if sig := b.callback[v]; sig != nil && len(call.Args) == 1 {
			// Materialize the argument before the nil function trap. Do not
			// hold a RefCell borrow while an ordinary Go callback runs.
			arg := b.value(call.Args[0], sig.Params().At(0).Type())
			return "{ let _g_graph_arg = " + arg + "; " + b.locals[v] +
				".as_deref_mut().expect(\"nil Go function\")(_g_graph_arg); }\n"
		}
	}
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return b.refuse(call)
	}
	pick := b.p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return b.refuse(call)
	}
	f, ok := pick.Obj().(*types.Func)
	if !ok {
		return b.refuse(call)
	}
	method := b.q.methods[f.Origin()]
	if method == nil {
		return b.refuse(call)
	}
	sig := method.resolved.Type().(*types.Signature)
	hostType := b.actual(pick.Recv())
	rust, _ := b.q.receiver(hostType)
	if rust == "" || !types.Identical(hostType, sig.Recv().Type()) ||
		sig.Params().Len() != len(call.Args) || sig.Results().Len() != 0 {
		return b.refuse(call)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "{ let _g_graph_call_host = %s; ", b.value(s.X, hostType))
	args := []string{"_g_graph_call_host"}
	for i, arg := range call.Args {
		key := fmt.Sprintf("_g_graph_arg%d", i)
		fmt.Fprintf(&out, "let %s = %s; ", key, b.value(arg, sig.Params().At(i).Type()))
		args = append(args, key)
	}
	fmt.Fprintf(&out, "%s::%s(%s); }\n", rust, name(f.Name()), strings.Join(args, ", "))
	return out.String()
}

func (b *recursiveScalarBody) block(n *ast.BlockStmt) string {
	var out strings.Builder
	for _, stmt := range n.List {
		if b.position != nil {
			break
		}
		switch s := stmt.(type) {
		case *ast.AssignStmt:
			out.WriteString(b.assign(s))
		case *ast.IfStmt:
			if s.Init != nil {
				b.refuse(s)
				break
			}
			cond := b.condition(s.Cond)
			fmt.Fprintf(&out, "if %s {\n%s}", cond, b.block(s.Body))
			if s.Else != nil {
				if body, ok := s.Else.(*ast.BlockStmt); ok {
					fmt.Fprintf(&out, " else {\n%s}", b.block(body))
				} else {
					b.refuse(s.Else)
				}
			}
			out.WriteByte('\n')
		case *ast.ForStmt:
			if s.Init != nil || s.Cond == nil || s.Post != nil {
				b.refuse(s)
				break
			}
			cond := b.condition(s.Cond)
			fmt.Fprintf(&out, "while %s {\n%s}\n", cond, b.block(s.Body))
		case *ast.ReturnStmt:
			if b.result != nil && len(s.Results) == 1 {
				fmt.Fprintf(&out, "return %s;\n", b.value(s.Results[0], b.result))
			} else if b.result == nil && len(s.Results) == 0 {
				out.WriteString("return;\n")
			} else {
				b.refuse(s)
			}
		case *ast.ExprStmt:
			if call, ok := ast.Unparen(s.X).(*ast.CallExpr); ok {
				out.WriteString(b.invoke(call))
			} else {
				b.refuse(s)
			}
		default:
			b.refuse(s)
		}
	}
	return out.String()
}

// The private renderer models only a single ordinary int specialization
// and exact associated package fields. Full selected-caller validation,
// runtime usage accounting, and any inspectable Go runtime panic type are
// intentionally separate from this body lowering.
func (q *recursiveScalarBodyFamily) checked(p *Package) bool {
	if q == nil || p == nil || p.Info == nil || p.Type == nil ||
		q.node == nil || q.node.runtime == nil || q.owner == nil ||
		q.node.runtime.named.Obj().Pkg() != p.Type || q.owner.named.Obj().Pkg() != p.Type ||
		q.concrete(q.node.runtime.named) == "" || q.concrete(q.owner.named) == "" ||
		q.node.runtime.named.TypeArgs().Len() != 1 || q.owner.named.TypeArgs().Len() != 1 ||
		q.node.runtime.named.TypeArgs().At(0) != types.Typ[types.Int] ||
		q.owner.named.TypeArgs().At(0) != types.Typ[types.Int] {
		return false
	}
	for i, n := range []*types.Named{q.node.runtime.named, q.owner.named} {
		fields := n.Underlying().(*types.Struct)
		for j := 0; j < fields.NumFields(); j++ {
			f := fields.Field(j)
			if f.Type() == types.Typ[types.Int] {
				continue
			}
			if !(i == 0 && q.node.runtime.edge[f] || i == 1 && q.owner.targets[f]) {
				return false
			}
		}
	}
	return true
}

func (q *recursiveScalarBodyFamily) lowerConstructor(p *Package, n *ast.FuncDecl, symbol string) (string, ast.Node) {
	if !q.checked(p) || n == nil || n.Body == nil || n.Recv != nil || symbol == "" {
		return "", n
	}
	f, _ := p.Info.Defs[n.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() {
		return "", n
	}
	sig := f.Type().(*types.Signature)
	if sig.TypeParams().Len() != 1 || !unconstrainedParam(sig.TypeParams().At(0)) ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" {
		return "", n
	}
	b := &recursiveScalarBody{
		q: q, p: p, locals: map[*types.Var]string{},
		subst: map[*types.TypeParam]types.Type{sig.TypeParams().At(0): types.Typ[types.Int]},
	}
	b.result = b.actual(sig.Results().At(0).Type())
	if b.rust(b.result) == "" || len(n.Body.List) != 1 {
		return "", n
	}
	ret, ok := n.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", n
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if !ok || lit.Op != token.AND {
		return "", ret
	}
	body := b.block(n.Body)
	if b.position != nil {
		return "", b.position
	}
	return "pub fn " + symbol + "() -> " + b.rust(b.result) + " {\n" + body + "}\n", nil
}

func (q *recursiveScalarBodyFamily) lowerMethod(p *Package, n *ast.FuncDecl) (string, ast.Node) {
	if !q.checked(p) || n == nil || n.Body == nil || n.Recv == nil {
		return "", n
	}
	f, _ := p.Info.Defs[n.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return "", n
	}
	m := q.methods[f.Origin()]
	if m == nil || m.original != f || m.resolved == nil {
		return "", n
	}
	from, to := f.Type().(*types.Signature), m.resolved.Type().(*types.Signature)
	b := &recursiveScalarBody{q: q, p: p, subst: m.actual, locals: map[*types.Var]string{},
		callback: map[*types.Var]*types.Signature{}}
	r, _ := q.receiver(to.Recv().Type())
	if r == "" || from.Recv() == nil || from.Recv().Name() == "" || from.Recv().Name() == "_" ||
		!types.Identical(b.actual(from.Recv().Type()), to.Recv().Type()) ||
		from.Params().Len() != to.Params().Len() || from.Results().Len() != to.Results().Len() ||
		to.Results().Len() > 1 {
		return "", n
	}
	args := []string{"mut " + b.newLocal(from.Recv()) + ": " + b.rust(to.Recv().Type())}
	for i := 0; i < to.Params().Len(); i++ {
		in, out := from.Params().At(i), to.Params().At(i)
		if in.Name() == "" || in.Name() == "_" {
			return "", n
		}
		typ := b.rust(out.Type())
		if sig, ok := out.Type().(*types.Signature); ok {
			before, ok := in.Type().(*types.Signature)
			if !ok || !recursiveScalarSynchronousCandidate(sig, []*types.Named{q.node.runtime.named, q.owner.named}) ||
				before.Params().Len() != 1 || !types.Identical(b.actual(before.Params().At(0).Type()), sig.Params().At(0).Type()) {
				return "", n
			}
			arg := b.rust(sig.Params().At(0).Type())
			if arg == "" {
				return "", n
			}
			b.callback[in] = sig
			typ = "Option<&mut dyn FnMut(" + arg + ")>"
		} else if !types.Identical(b.actual(in.Type()), out.Type()) {
			return "", n
		}
		if typ == "" {
			return "", n
		}
		args = append(args, "mut "+b.newLocal(in)+": "+typ)
	}
	ret := ""
	if to.Results().Len() == 1 {
		info := from.Results().At(0)
		b.result = to.Results().At(0).Type()
		if info.Name() != "" || b.rust(b.result) == "" || !types.Identical(b.actual(info.Type()), b.result) {
			return "", n
		}
		ret = " -> " + b.rust(b.result)
	}
	body := b.block(n.Body)
	if b.position != nil {
		return "", b.position
	}
	return "impl " + r + " {\n#[allow(unused_mut)]\npub fn " + name(f.Name()) +
		"(" + strings.Join(args, ", ") + ")" + ret + " {\n" + body + "}\n}\n", nil
}

// prepareRecursiveScalarBodies has no compiler/runtime side effects. Return
// one body per exact original declaration, or no partial component. The
// integrated caller must still account for all typed owner uses before
// registering this plan and writing it to each original file's destination.
func (q *recursiveScalarBodyFamily) prepareRecursiveScalarBodies(p *Package, ctor *ast.FuncDecl, ctorSymbol string) (map[*ast.FuncDecl]string, ast.Node) {
	if !q.checked(p) || ctor == nil {
		return nil, ctor
	}
	family := *q
	family.methods = map[*types.Func]*recursiveScalarMethodBinding{}
	component := []*types.Named{q.node.runtime.named, q.owner.named}
	var bodies []*ast.FuncDecl
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Recv == nil {
				continue
			}
			f, ok := p.Info.Defs[d.Name].(*types.Func)
			if !ok || f.Pkg() != p.Type {
				return nil, d
			}
			sig := f.Type().(*types.Signature)
			if sig.Recv() == nil {
				return nil, d
			}
			recv := sig.Recv().Type()
			if ptr, ok := recv.(*types.Pointer); ok {
				recv = ptr.Elem()
			}
			n, ok := recv.(*types.Named)
			if !ok {
				continue
			}
			for _, concrete := range component {
				if n.Origin() != concrete.Origin() {
					continue
				}
				bind := bindRecursiveScalarMethod(concrete, f, component)
				if bind == nil || d.Body == nil || family.methods[f.Origin()] != nil {
					return nil, d
				}
				family.methods[f.Origin()] = bind
				bodies = append(bodies, d)
			}
		}
	}
	if len(bodies) != component[0].NumMethods()+component[1].NumMethods() {
		return nil, ctor
	}
	out := map[*ast.FuncDecl]string{}
	var at ast.Node
	out[ctor], at = family.lowerConstructor(p, ctor, ctorSymbol)
	if at != nil || out[ctor] == "" {
		return nil, at
	}
	for _, d := range bodies {
		out[d], at = family.lowerMethod(p, d)
		if at != nil || out[d] == "" {
			return nil, at
		}
	}
	if offending := family.unboundedArenaAllocation(p, bodies); offending != nil {
		return nil, offending
	}
	return out, nil
}

// An arena leaves same-concrete-node storage retained until the last
// outside handle drops. Allocating inside an unbounded walk (including
// transitively through another prepared method) would retain scratch
// nodes that Go could collect while that walk is still running.
//
// This is not a general Go loop restriction. It only applies to this
// new arena representation. Our pointer-conditioned loop grammar has
// no general numeric proof, but an unconditional final return admits
// at most one iteration. Nonallocating traversals remain unrestricted
// by this guard. The consumer census separately permits only exact
// allocation-free external callbacks; method bodies may invoke their
// callable formal, but may not store or forward other callable values.
func (q *recursiveScalarBodyFamily) unboundedArenaAllocation(p *Package, bodies []*ast.FuncDecl) ast.Node {
	type effects struct {
		nodeAllocation bool
		calls          map[*types.Func]bool
	}
	nodes := map[*types.Func]*ast.FuncDecl{}
	for _, d := range bodies {
		if f, ok := p.Info.Defs[d.Name].(*types.Func); ok {
			nodes[f.Origin()] = d
		}
	}
	summarize := func(n ast.Node) effects {
		result := effects{calls: map[*types.Func]bool{}}
		if n == nil {
			return result
		}
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.UnaryExpr:
				if x.Op != token.AND {
					break
				}
				if _, lit := ast.Unparen(x.X).(*ast.CompositeLit); !lit {
					break
				}
				if ptr, ok := p.Info.TypeOf(x).(*types.Pointer); ok {
					if n, ok := ptr.Elem().(*types.Named); ok && n.Origin() == q.node.runtime.named.Origin() {
						result.nodeAllocation = true
					}
				}
			case *ast.CallExpr:
				sel, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
				if sel == nil {
					break
				}
				pick := p.Info.Selections[sel]
				if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
					break
				}
				if f, ok := pick.Obj().(*types.Func); ok && nodes[f.Origin()] != nil {
					result.calls[f.Origin()] = true
				}
			}
			return true
		})
		return result
	}

	graph := map[*types.Func]effects{}
	mayAllocate := map[*types.Func]bool{}
	for f, d := range nodes {
		effect := summarize(d.Body)
		graph[f] = effect
		mayAllocate[f] = effect.nodeAllocation
	}
	for changed := true; changed; {
		changed = false
		for fn, e := range graph {
			if mayAllocate[fn] {
				continue
			}
			for callee := range e.calls {
				if mayAllocate[callee] {
					mayAllocate[fn], changed = true, true
					break
				}
			}
		}
	}
	canRetain := func(e effects) bool {
		if e.nodeAllocation {
			return true
		}
		for callee := range e.calls {
			if mayAllocate[callee] {
				return true
			}
		}
		return false
	}
	// Recursive cycles are another unbounded repetition of allocating
	// bodies. Keep the rejection scoped to the new retained arena effect.
	var reaches func(*types.Func, *types.Func, map[*types.Func]bool) bool
	reaches = func(from, want *types.Func, seen map[*types.Func]bool) bool {
		if from == want {
			return true
		}
		if seen[from] {
			return false
		}
		seen[from] = true
		for next := range graph[from].calls {
			if reaches(next, want, seen) {
				return true
			}
		}
		return false
	}
	for _, d := range bodies {
		f := p.Info.Defs[d.Name].(*types.Func).Origin()
		if mayAllocate[f] {
			for next := range graph[f].calls {
				if reaches(next, f, map[*types.Func]bool{}) {
					return d
				}
			}
		}
		for n := range ast.Preorder(d.Body) {
			loop, ok := n.(*ast.ForStmt)
			if !ok {
				continue
			}
			if statements := loop.Body.List; len(statements) != 0 {
				if _, returns := statements[len(statements)-1].(*ast.ReturnStmt); returns {
					continue // a held-direct unconditional return allows at most one iteration
				}
			}
			if canRetain(summarize(loop.Cond)) || canRetain(summarize(loop.Body)) {
				return loop
			}
		}
	}
	return nil
}
