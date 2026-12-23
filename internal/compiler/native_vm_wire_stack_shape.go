package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeVMWireStackShape struct {
	pkg                *Package
	stack, block       *types.Named
	data, index, limit *types.Var
	value, next        *types.Var
	alloc              *types.Func
	methods            map[*types.Func]string
}

// Verify method bodies as well as the typed layout before a native stack
// can omit the unobservable Go backing slice capacity. This is independent
// of proving which retained field and full payload the emitter may use.
func prepareNativeVMWireStackShape(p *Package, stack *types.Named, ctor *types.Func) *nativeVMWireStackShape {
	return prepareNativeVMWireStackShapeObserved(p, stack, ctor, nil)
}

func prepareNativeVMWireStackShapeObserved(p *Package, stack *types.Named, ctor *types.Func,
	observe func(*nativeVMWireStackShape) map[*ast.Ident]bool,
) *nativeVMWireStackShape {
	if p == nil || p.Info == nil || p.Type == nil || stack == nil || ctor == nil ||
		stack.Obj().Pkg() != p.Type || ctor.Pkg() != p.Type || stack.Obj().Exported() ||
		ctor.Exported() || stack.TypeArgs().Len() != 0 || p.Type.Scope().Lookup(ctor.Name()) != ctor {
		return nil
	}
	s, _ := stack.Underlying().(*types.Struct)
	cs, _ := ctor.Type().(*types.Signature)
	if s == nil || s.NumFields() != 3 || cs == nil || cs.Recv() != nil || cs.Variadic() ||
		cs.TypeParams().Len() != 0 || cs.Params().Len() != 0 || cs.Results().Len() != 1 ||
		!types.Identical(cs.Results().At(0).Type(), types.NewPointer(stack)) {
		return nil
	}
	dt, _ := types.Unalias(s.Field(0).Type()).(*types.Slice)
	if dt == nil || !types.Identical(s.Field(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Field(2).Type(), types.Typ[types.Int]) {
		return nil
	}
	block, _ := types.Unalias(dt.Elem()).(*types.Named)
	if block == nil || block.Obj().Pkg() != p.Type || block.Obj().Exported() || block.TypeArgs().Len() != 0 {
		return nil
	}
	bs, _ := block.Underlying().(*types.Struct)
	if bs == nil || bs.NumFields() != 2 || !types.Identical(bs.Field(1).Type(), types.Typ[types.Int]) {
		return nil
	}
	q := &nativeVMWireStackShape{
		pkg: p, stack: stack, block: block, data: s.Field(0), index: s.Field(1), limit: s.Field(2),
		value: bs.Field(0), next: bs.Field(1), alloc: ctor, methods: make(map[*types.Func]string),
	}

	decls := make(map[*types.Func]*ast.FuncDecl)
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && d.Body != nil {
				if f, ok := p.Info.Defs[d.Name].(*types.Func); ok {
					if decls[f] != nil {
						return nil
					}
					decls[f] = d
				}
			}
		}
	}
	if d := decls[ctor]; d == nil || !q.exactStackConstructor(d) {
		return nil
	}
	used := make(map[*ast.Ident]bool)
	rec := func(n ast.Node) {
		for node := range ast.Preorder(n) {
			if id, ok := node.(*ast.Ident); ok {
				used[id] = true
			}
		}
	}
	rec(decls[ctor].Body)
	mset := types.NewMethodSet(types.NewPointer(stack))
	want := map[string]bool{"push": false, "pop": false, "top": false, "save": false, "restore": false, "empty": false}
	for i := 0; i < mset.Len(); i++ {
		sel := mset.At(i)
		fn, _ := sel.Obj().(*types.Func)
		if fn == nil || fn.Pkg() != p.Type || len(sel.Index()) != 1 {
			return nil
		}
		d := decls[fn]
		seen, ok := want[fn.Name()]
		if !ok || seen || d == nil || !q.exactStackMethod(fn, d) {
			return nil
		}
		rec(d.Body)
		want[fn.Name()], q.methods[fn] = true, fn.Name()
	}
	for name, ok := range want {
		if !ok && name != "top" {
			return nil
		}
	}
	var observed map[*ast.Ident]bool
	if observe != nil {
		observed = observe(q)
		if observed == nil {
			return nil
		}
	}
	for id, obj := range p.Info.Uses {
		switch obj {
		case q.data, q.index, q.limit, q.value, q.next:
			if !used[id] && !observed[id] {
				return nil // no other actual backing length, capacity, or slot observer
			}
		}
	}
	return q
}

func (q *nativeVMWireStackShape) exactStackConstructor(d *ast.FuncDecl) bool {
	if len(d.Body.List) != 1 {
		return false
	}
	v := nativeVMWireStackReturn(d.Body.List[0])
	address, _ := v.(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND {
		return false
	}
	lit, _ := ast.Unparen(address.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 2 || !types.Identical(q.pkg.Info.TypeOf(lit), q.stack) {
		return false
	}
	var seenIndex, seenLimit bool
	for _, raw := range lit.Elts {
		kv, _ := raw.(*ast.KeyValueExpr)
		if kv == nil || !q.nativeStackInt(kv.Value, -1) {
			return false
		}
		id, _ := ast.Unparen(kv.Key).(*ast.Ident)
		switch q.pkg.Info.Uses[id] {
		case q.index:
			seenIndex = true
		case q.limit:
			seenLimit = true
		default:
			return false
		}
	}
	return seenIndex && seenLimit
}

func nativeVMWireStackReturn(s ast.Stmt) ast.Expr {
	r, _ := s.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	return ast.Unparen(r.Results[0])
}

func nativeVMWireStackAssignment(s ast.Stmt, op token.Token, n int) *ast.AssignStmt {
	a, _ := s.(*ast.AssignStmt)
	if a != nil && a.Tok == op && len(a.Lhs) == n && len(a.Rhs) == n {
		return a
	}
	return nil
}

func (q *nativeVMWireStackShape) nativeStackInt(e ast.Expr, value int64) bool {
	c := q.pkg.Info.Types[e].Value
	if c == nil || c.Kind() != constant.Int {
		return false
	}
	v, ok := constant.Int64Val(c)
	return ok && v == value
}

func (q *nativeVMWireStackShape) nativeStackField(e ast.Expr, root *types.Var, field *types.Var) bool {
	s, _ := ast.Unparen(e).(*ast.SelectorExpr)
	if s == nil || !nativeVMWireStackRef(q.pkg, s.X, root) {
		return false
	}
	sel := q.pkg.Info.Selections[s]
	return sel != nil && sel.Kind() == types.FieldVal && sel.Obj() == field && len(sel.Index()) == 1
}

func (q *nativeVMWireStackShape) nativeStackBuiltin(e ast.Expr, name string, arity int) *ast.CallExpr {
	c, _ := ast.Unparen(e).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != arity {
		return nil
	}
	id, _ := ast.Unparen(c.Fun).(*ast.Ident)
	if id == nil || q.pkg.Info.Uses[id] != types.Universe.Lookup(name) {
		return nil
	}
	return c
}

func (q *nativeVMWireStackShape) nativeStackIndex(e ast.Expr, recv *types.Var) bool {
	i, _ := ast.Unparen(e).(*ast.IndexExpr)
	return i != nil && q.nativeStackField(i.X, recv, q.data) && q.nativeStackField(i.Index, recv, q.index)
}

func (q *nativeVMWireStackShape) exactStackMethod(fn *types.Func, d *ast.FuncDecl) bool {
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		!types.Identical(sig.Recv().Type(), types.NewPointer(q.stack)) {
		return false
	}
	r, body := sig.Recv(), d.Body.List
	index := func(e ast.Expr) bool { return q.nativeStackField(e, r, q.index) }
	limit := func(e ast.Expr) bool { return q.nativeStackField(e, r, q.limit) }
	data := func(e ast.Expr) bool { return q.nativeStackField(e, r, q.data) }
	params, results := sig.Params(), sig.Results()
	binary := func(e ast.Expr, op token.Token) *ast.BinaryExpr {
		x, _ := ast.Unparen(e).(*ast.BinaryExpr)
		if x != nil && x.Op == op {
			return x
		}
		return nil
	}
	switch fn.Name() {
	case "push":
		if params.Len() != 1 || results.Len() != 0 || len(body) != 3 ||
			!types.Identical(params.At(0).Type(), q.value.Type()) {
			return false
		}
		makeBlock := nativeVMWireStackAssignment(body[0], token.DEFINE, 1)
		bump := nativeVMWireStackAssignment(body[1], token.ASSIGN, 1)
		br, _ := body[2].(*ast.IfStmt)
		if makeBlock == nil || bump == nil || !index(bump.Lhs[0]) ||
			br == nil || br.Init != nil || br.Body == nil || len(br.Body.List) != 1 {
			return false
		}
		blockID, _ := ast.Unparen(makeBlock.Lhs[0]).(*ast.Ident)
		v, _ := q.pkg.Info.Defs[blockID].(*types.Var)
		lit, _ := ast.Unparen(makeBlock.Rhs[0]).(*ast.CompositeLit)
		if v == nil || lit == nil || len(lit.Elts) != 2 || !types.Identical(q.pkg.Info.TypeOf(lit), q.block) ||
			!nativeVMWireStackRef(q.pkg, lit.Elts[0], params.At(0)) || !index(lit.Elts[1]) {
			return false
		}
		add := binary(bump.Rhs[0], token.ADD)
		if add == nil || !q.nativeStackInt(add.Y, 1) {
			return false
		}
		max := q.nativeStackBuiltin(add.X, "max", 2)
		cond := binary(br.Cond, token.LSS)
		other, _ := br.Else.(*ast.BlockStmt)
		if max == nil || !index(max.Args[0]) || !limit(max.Args[1]) ||
			cond == nil || !index(cond.X) || other == nil || len(other.List) != 1 {
			return false
		}
		length := q.nativeStackBuiltin(cond.Y, "len", 1)
		overwrite := nativeVMWireStackAssignment(br.Body.List[0], token.ASSIGN, 1)
		grow := nativeVMWireStackAssignment(other.List[0], token.ASSIGN, 1)
		if length == nil || !data(length.Args[0]) || overwrite == nil || grow == nil ||
			!q.nativeStackIndex(overwrite.Lhs[0], r) || !nativeVMWireStackRef(q.pkg, overwrite.Rhs[0], v) ||
			!data(grow.Lhs[0]) {
			return false
		}
		app := q.nativeStackBuiltin(grow.Rhs[0], "append", 2)
		return app != nil && data(app.Args[0]) && nativeVMWireStackRef(q.pkg, app.Args[1], v)
	case "pop":
		if params.Len() != 0 || results.Len() != 1 || len(body) != 3 ||
			!types.Identical(results.At(0).Type(), q.value.Type()) {
			return false
		}
		get := nativeVMWireStackAssignment(body[0], token.DEFINE, 1)
		update := nativeVMWireStackAssignment(body[1], token.ASSIGN, 1)
		if get == nil || update == nil || !q.nativeStackIndex(get.Rhs[0], r) || !index(update.Lhs[0]) {
			return false
		}
		id, _ := ast.Unparen(get.Lhs[0]).(*ast.Ident)
		tmp, _ := q.pkg.Info.Defs[id].(*types.Var)
		return tmp != nil && q.nativeStackField(update.Rhs[0], tmp, q.next) &&
			q.nativeStackField(nativeVMWireStackReturn(body[2]), tmp, q.value)
	case "top":
		if params.Len() != 0 || results.Len() != 1 || len(body) != 1 ||
			!types.Identical(results.At(0).Type(), q.value.Type()) {
			return false
		}
		field, _ := nativeVMWireStackReturn(body[0]).(*ast.SelectorExpr)
		if field == nil || !q.nativeStackIndex(field.X, r) {
			return false
		}
		s := q.pkg.Info.Selections[field]
		return s != nil && s.Obj() == q.value && s.Kind() == types.FieldVal && len(s.Index()) == 1
	case "empty":
		if params.Len() != 0 || results.Len() != 1 || len(body) != 1 ||
			!types.Identical(results.At(0).Type(), types.Typ[types.Bool]) {
			return false
		}
		b := binary(nativeVMWireStackReturn(body[0]), token.LSS)
		return b != nil && index(b.X) && q.nativeStackInt(b.Y, 0)
	case "save":
		if params.Len() != 0 || results.Len() != 2 || len(body) != 3 ||
			!types.Identical(results.At(0).Type(), types.Typ[types.Int]) ||
			!types.Identical(results.At(1).Type(), types.Typ[types.Int]) {
			return false
		}
		a := nativeVMWireStackAssignment(body[0], token.ASSIGN, 2)
		br, _ := body[1].(*ast.IfStmt)
		ret, _ := body[2].(*ast.ReturnStmt)
		if a == nil || !nativeVMWireStackRef(q.pkg, a.Lhs[0], results.At(0)) ||
			!nativeVMWireStackRef(q.pkg, a.Lhs[1], results.At(1)) || !index(a.Rhs[0]) || !limit(a.Rhs[1]) ||
			br == nil || br.Init != nil || br.Else != nil || br.Body == nil || len(br.Body.List) != 1 ||
			ret == nil || len(ret.Results) != 0 {
			return false
		}
		s := binary(br.Cond, token.GTR)
		update := nativeVMWireStackAssignment(br.Body.List[0], token.ASSIGN, 1)
		return s != nil && index(s.X) && limit(s.Y) && update != nil && limit(update.Lhs[0]) && index(update.Rhs[0])
	case "restore":
		if params.Len() != 2 || results.Len() != 0 || len(body) != 1 ||
			!types.Identical(params.At(0).Type(), types.Typ[types.Int]) ||
			!types.Identical(params.At(1).Type(), types.Typ[types.Int]) {
			return false
		}
		a := nativeVMWireStackAssignment(body[0], token.ASSIGN, 2)
		return a != nil && index(a.Lhs[0]) && limit(a.Lhs[1]) &&
			nativeVMWireStackRef(q.pkg, a.Rhs[0], params.At(0)) && nativeVMWireStackRef(q.pkg, a.Rhs[1], params.At(1))
	}
	return false
}

func nativeVMWireStackRef(p *Package, expr ast.Expr, v *types.Var) bool {
	return v != nil && ordinaryIteratorVariable(p.Info, expr) == v
}
