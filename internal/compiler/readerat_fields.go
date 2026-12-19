package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// An exact io.ReaderAt field uses the already-qualified opaque I/O handle.
// Like a WriteCloser, the field stays constructor-initialized: existing I/O
// ownership-store validation still forbids rebinding or publishing cycles.
func (c *Compiler) collectReaderAtFields() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, node := range f.Decls {
				d, ok := node.(*ast.GenDecl)
				if !ok || d.Tok != token.TYPE {
					continue
				}
				for _, raw := range d.Specs {
					a := raw.(*ast.TypeSpec)
					shape, ok := a.Type.(*ast.StructType)
					if !ok || a.Name.Name == "_" || a.Assign.IsValid() || a.TypeParams != nil {
						continue
					}
					obj := p.Info.Defs[a.Name]
					if obj == nil {
						continue
					}
					named, ok := obj.Type().(*types.Named)
					if !ok {
						continue
					}
					for _, field := range shape.Fields.List {
						if field.Tag != nil || e.readerKind(p.Info.TypeOf(field.Type)) != offsetReader {
							continue
						}
						for _, id := range field.Names {
							if id.Name == "_" {
								continue
							}
							if c.readerAtRecords == nil {
								c.readerAtRecords = map[*types.Named]bool{}
							}
							c.readerAtRecords[named] = true
						}
					}
				}
			}
		}
	}
}

// readerAtFieldOwner identifies one stable implicit pointer dereference,
// not an arbitrary selector chain. A plain field on this same owner has
// exactly the receiver's nil failure and no independent effect.
func (e Emitter) readerAtFieldOwner(x ast.Expr) *types.Var {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	m := e.p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || !m.Indirect() || len(m.Index()) != 1 {
		return nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok || e.slotVar(id) != nil || e.globalVar(id) != nil {
		return nil
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok {
		return nil
	}
	ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
	if !ok {
		return nil
	}
	named, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if !e.c.readerAtRecords[named] {
		return nil
	}
	return v
}

func exactGetterInteger(t types.Type) bool {
	b, _ := types.Unalias(t).(*types.Basic)
	return b != nil && (b.Kind() == types.Int || b.Kind() == types.Int64 || b.Kind() == types.UntypedInt)
}

func directGetterCall(p *Package, call *ast.CallExpr) (*types.Func, *ast.Ident) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, nil
	}
	recv, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil, nil
	}
	fn, ok := m.Obj().(*types.Func)
	if !ok || fn.Pkg() != p.Type {
		return nil, nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(m.Recv(), sig.Recv().Type()) || sig.Variadic() ||
		sig.TypeParams().Len() != 0 || sig.Params().Len() != len(call.Args) || sig.Results().Len() != 1 ||
		!exactGetterInteger(sig.Results().At(0).Type()) {
		return nil, nil
	}
	if _, ok := types.Unalias(m.Recv()).(*types.Pointer); !ok {
		return nil, nil
	}
	return fn, recv
}

// proveReaderAtGetter admits a single numeric return expression, with
// read-only direct fields and recursive direct getter calls on the very
// same receiver. A successful true result says receiver access is forced;
// each potentially trapping quotient must first access that receiver or
// use a checked constant nonzero divisor. Thus at nil no different trap
// can precede the nil access; at nonnil a sibling plain field cannot trap.
func proveReaderAtGetter(p *Package, fn *types.Func, seen map[*types.Func]uint8, depth int) (ok, touches bool) {
	if depth >= 24 {
		return false, false
	}
	if state := seen[fn]; state != 0 {
		return state >= 3, state == 4
	}
	seen[fn] = 1
	defer func() {
		if !ok {
			seen[fn] = 2
		} else if touches {
			seen[fn] = 4
		} else {
			seen[fn] = 3
		}
	}()
	for _, f := range p.Files {
		for _, node := range f.Decls {
			d, ok := node.(*ast.FuncDecl)
			if !ok || d.Body == nil || len(d.Body.List) != 1 || p.Info.Defs[d.Name] != fn {
				continue
			}
			ret, ok := d.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return false, false
			}
			sig := fn.Type().(*types.Signature)
			recv := sig.Recv()
			if recv == nil {
				return false, false
			}
			leaf := func(x ast.Expr) bool {
				if !exactGetterInteger(p.Info.TypeOf(x)) {
					return false
				}
				if p.Info.Types[x].Value != nil {
					return true
				}
				id, ok := ast.Unparen(x).(*ast.Ident)
				if !ok {
					return false
				}
				for i := 0; i < sig.Params().Len(); i++ {
					if p.Info.Uses[id] == sig.Params().At(i) {
						return true
					}
				}
				return false
			}
			return readerAtScalarExpression(p, ret.Results[0], recv, leaf, func(callee *types.Func) (bool, bool) {
				return proveReaderAtGetter(p, callee, seen, depth+1)
			})
		}
	}
	return false, false
}

// Every admitted expression is numerical, reads only the one receiver
// and immutable-in-expression scalar inputs, and has no effects. Before
// any nonconstant division it must obtain its divisor from the receiver;
// neither bound traps nor another independent nil are permitted. This
// lets the sibling proof distinguish a same-receiver nil trap from a
// mixed graph that might run a different ordered call before trapping.
func readerAtScalarExpression(p *Package, x ast.Expr, recv *types.Var, leaf func(ast.Expr) bool, callProof func(*types.Func) (bool, bool)) (bool, bool) {
	x = ast.Unparen(x)
	if leaf(x) {
		return true, false
	}
	if !exactGetterInteger(p.Info.TypeOf(x)) {
		return false, false
	}
	field := func(x *ast.SelectorExpr) bool {
		id, ok := ast.Unparen(x.X).(*ast.Ident)
		if !ok || p.Info.Uses[id] != recv {
			return false
		}
		m := p.Info.Selections[x]
		return m != nil && m.Kind() == types.FieldVal && m.Indirect() && len(m.Index()) == 1
	}
	check := func(x ast.Expr) (bool, bool) {
		return readerAtScalarExpression(p, x, recv, leaf, callProof)
	}
	switch x := x.(type) {
	case *ast.SelectorExpr:
		ok := field(x)
		return ok, ok
	case *ast.UnaryExpr:
		if x.Op == token.ADD || x.Op == token.SUB || x.Op == token.XOR {
			return check(x.X)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT:
		default:
			return false, false
		}
		a, ra := check(x.X)
		b, rb := check(x.Y)
		if !a || !b {
			return false, false
		}
		if (x.Op == token.QUO || x.Op == token.REM) && !rb {
			if y := p.Info.Types[x.Y].Value; y == nil || constant.Sign(y) == 0 {
				return false, false
			}
		}
		return true, ra || rb
	case *ast.CallExpr:
		if p.Info.Types[x.Fun].IsType() && len(x.Args) == 1 {
			return check(x.Args[0])
		}
		// The builtin emitter accepts a bare callee. Do not prove a
		// parenthesized builtin here as if it were a lowered getter.
		if id, ok := x.Fun.(*ast.Ident); ok && len(x.Args) == 1 &&
			(p.Info.Uses[id] == types.Universe.Lookup("len") || p.Info.Uses[id] == types.Universe.Lookup("cap")) {
			if s, ok := ast.Unparen(x.Args[0]).(*ast.SelectorExpr); ok && field(s) && goBytes(p.Info.TypeOf(s)) {
				return true, true
			}
			return false, false
		}
		g, id := directGetterCall(p, x)
		if g == nil || p.Info.Uses[id] != recv {
			return false, false
		}
		for _, a := range x.Args {
			if !leaf(ast.Unparen(a)) {
				return false, false
			}
		}
		return callProof(g)
	}
	return false, false
}

// Only two operand expressions containing a proved getter of the same
// direct receiver may bypass the existing "storage read beside call"
// guard. Neither non-readonly methods nor a sibling independent trap
// qualifies; the only trap outside ordered calls can be a read of
// this very receiver or a division whose divisor must already read it.
func (e Emitter) readerAtGetterFieldPair(group []ast.Expr) bool {
	if len(e.c.readerAtRecords) == 0 || len(group) != 2 || group[0] == nil || group[1] == nil {
		return false
	}
	var recv *types.Var
	for _, expr := range group {
		ast.Inspect(expr, func(node ast.Node) bool {
			if recv != nil {
				return false
			}
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, id := directGetterCall(e.p, call)
			if fn == nil {
				return true
			}
			v, ok := e.p.Info.Uses[id].(*types.Var)
			if !ok || e.slotVar(id) != nil || e.globalVar(id) != nil {
				return true
			}
			ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
			if !ok {
				return true
			}
			n, _ := types.Unalias(ptr.Elem()).(*types.Named)
			if e.c.readerAtRecords[n] {
				recv = v
			}
			return recv == nil
		})
	}
	if recv == nil {
		return false
	}
	leaf := func(a ast.Expr) bool {
		if !exactGetterInteger(e.p.Info.TypeOf(a)) {
			return false
		}
		if e.p.Info.Types[a].Value != nil {
			return true
		}
		id, ok := a.(*ast.Ident)
		return ok && e.globalVar(id) == nil && e.slotVar(id) == nil
	}
	seen := map[*types.Func]uint8{}
	getterRead := false
	proof := func(f *types.Func) (bool, bool) {
		ok, reads := proveReaderAtGetter(e.p, f, seen, 0)
		getterRead = getterRead || ok && reads
		return ok, reads
	}
	for _, a := range group {
		if ok, _ := readerAtScalarExpression(e.p, a, recv, leaf, proof); !ok {
			return false
		}
	}
	return getterRead
}

// readerAtSiblingOrder applies the existing exact sibling walk once per
// expression in a function. A same-owner proof exempts only its own
// group: the raw typed call/trap summaries still apply to every sibling
// at the enclosing call, expression, or statement.
type readerAtSiblingOrder struct {
	e        Emitter
	pairs    map[[2]ast.Expr]bool
	operands map[ast.Expr]operandOrder
	visited  map[ast.Expr]bool
}

func (p *readerAtSiblingOrder) provedPair(group []ast.Expr) bool {
	if p == nil || len(group) != 2 || group[0] == nil || group[1] == nil {
		return false
	}
	key := [2]ast.Expr{group[0], group[1]}
	ok, seen := p.pairs[key]
	if !seen {
		ok = p.e.readerAtGetterFieldPair(group)
		p.pairs[key] = ok
	}
	return ok
}

func (p *readerAtSiblingOrder) check(group []ast.Expr) {
	check := func(operands []ast.Expr) {
		if !p.provedPair(operands) {
			p.e.checkImmediateSiblingTrapOrder(operands, "ReaderAt field graph mixes calls with potentially trapping operands", p.operands)
		}
	}
	check(group)
	p.e.walkSiblingTrapGroups(group, func(x ast.Expr) bool {
		if p.visited[x] {
			return false
		}
		p.visited[x] = true
		return true
	}, check)
}
