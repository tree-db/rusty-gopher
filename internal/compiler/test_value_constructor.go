package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Go init runs eagerly. A Rust test-only immutable record uses a thread-local
// lazy initializer only after proving that the selected Go computation is
// total, has no side effects, and cannot observe mutable state. The proof
// follows typed declarations and exact variadic lengths at the call sites;
// this is not a general package-initialization interpreter.
type testValueProof struct {
	active map[types.Object]bool
	budget int
}

type testValueEnv struct {
	local  map[types.Object]bool
	length map[types.Object]int64 // fresh, unaliased read-only variadic slice
}

func copyTestValueLocals(in map[types.Object]bool) map[types.Object]bool {
	out := make(map[types.Object]bool, len(in))
	for o := range in {
		out[o] = true
	}
	return out
}

func (p *testValueProof) spend(n int) bool {
	if n > p.budget {
		return false
	}
	p.budget -= n
	return true
}

func (p *testValueProof) enter(obj types.Object) bool {
	if len(p.active) == 32 || p.active[obj] || !p.spend(1) {
		return false
	}
	p.active[obj] = true
	return true
}

func (e Emitter) testRecordInitializer(v *types.Var, s *ast.ValueSpec) bool {
	if !e.test || ast.IsExported(v.Name()) || !e.plainNamedValueRecord(v.Type()) || len(s.Values) != 1 {
		return false
	}
	p := &testValueProof{active: map[types.Object]bool{}, budget: 4096}
	return p.global(e, v, s)
}

func (p *testValueProof) global(e Emitter, v *types.Var, s *ast.ValueSpec) bool {
	if v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() || ast.IsExported(v.Name()) ||
		!e.plainNamedValueRecord(v.Type()) || len(s.Names) != 1 || len(s.Values) != 1 ||
		!strings.HasSuffix(e.c.fs.File(s.Pos()).Name(), "_test.go") || !p.enter(v) {
		return false
	}
	defer delete(p.active, v)
	return p.expr(e, testValueEnv{}, s.Values[0])
}

func testConstructorScalar(t types.Type) bool {
	return t != nil && genericScalar(types.Default(types.Unalias(t)))
}

func (p *testValueProof) value(e Emitter, t types.Type) bool {
	return testConstructorScalar(t) || e.plainNamedValueRecord(t)
}

func testConstructorCallee(e Emitter, x ast.Expr) (types.Object, ast.Expr) {
	switch f := ast.Unparen(x).(type) {
	case *ast.Ident:
		return e.p.Info.ObjectOf(f), nil
	case *ast.SelectorExpr:
		if s := e.p.Info.Selections[f]; s != nil {
			if s.Kind() == types.MethodVal && !s.Indirect() && len(s.Index()) == 1 {
				return s.Obj(), f.X
			}
			return nil, nil
		}
		if id, ok := ast.Unparen(f.X).(*ast.Ident); ok {
			if pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName); ok {
				if o := e.p.Info.ObjectOf(f.Sel); o != nil && o.Pkg() == pkg.Imported() {
					return o, nil
				}
			}
		}
	}
	return nil, nil
}

func testConstructorInt(e Emitter, r testValueEnv, x ast.Expr) (int64, bool) {
	if v := e.p.Info.Types[x].Value; v != nil && v.Kind() == constant.Int {
		return constant.Int64Val(v)
	}
	if c, ok := ast.Unparen(x).(*ast.CallExpr); ok && len(c.Args) == 1 {
		if o, _ := testConstructorCallee(e, c.Fun); o == types.Universe.Lookup("len") {
			return testConstructorLength(e, r, c.Args[0])
		}
	}
	return 0, false
}

func testConstructorLength(e Emitter, r testValueEnv, x ast.Expr) (int64, bool) {
	switch z := ast.Unparen(x).(type) {
	case *ast.Ident:
		n, ok := r.length[e.p.Info.ObjectOf(z)]
		return n, ok
	case *ast.SliceExpr:
		n, ok := testConstructorLength(e, r, z.X)
		if !ok || z.Slice3 {
			return 0, false
		}
		lo, hi := int64(0), n
		if z.Low != nil {
			if lo, ok = testConstructorInt(e, r, z.Low); !ok {
				return 0, false
			}
		}
		if z.High != nil {
			if hi, ok = testConstructorInt(e, r, z.High); !ok {
				return 0, false
			}
		}
		return hi - lo, 0 <= lo && lo <= hi && hi <= n
	}
	return 0, false
}

func testConstructorBool(e Emitter, r testValueEnv, x ast.Expr) (bool, bool) {
	if v := e.p.Info.Types[x].Value; v != nil && v.Kind() == constant.Bool {
		return constant.BoolVal(v), true
	}
	if b, ok := ast.Unparen(x).(*ast.BinaryExpr); ok && (b.Op == token.EQL || b.Op == token.NEQ) {
		x, a := testConstructorInt(e, r, b.X)
		y, z := testConstructorInt(e, r, b.Y)
		return (x == y) == (b.Op == token.EQL), a && z
	}
	return false, false
}

func (p *testValueProof) expr(e Emitter, r testValueEnv, x ast.Expr) bool {
	t := e.p.Info.TypeOf(x)
	if !p.spend(1) || !p.value(e, t) {
		return false
	}
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	switch z := ast.Unparen(x).(type) {
	case *ast.Ident:
		o := e.p.Info.ObjectOf(z)
		if r.local[o] {
			return true
		}
		v, ok := o.(*types.Var)
		if !ok || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() {
			return false
		}
		for _, f := range e.p.Files {
			for _, node := range f.Decls {
				g, ok := node.(*ast.GenDecl)
				if !ok || g.Tok != token.VAR {
					continue
				}
				for _, spec := range g.Specs {
					s := spec.(*ast.ValueSpec)
					if len(s.Names) == 1 && e.p.Info.Defs[s.Names[0]] == v {
						return p.global(e, v, s)
					}
				}
			}
		}
	case *ast.CompositeLit:
		for _, a := range z.Elts {
			if pair, ok := a.(*ast.KeyValueExpr); ok {
				a = pair.Value
			}
			if !p.expr(e, r, a) {
				return false
			}
		}
		return true
	case *ast.SelectorExpr:
		s := e.p.Info.Selections[z]
		return s != nil && s.Kind() == types.FieldVal && !s.Indirect() && len(s.Index()) == 1 &&
			p.expr(e, r, z.X)
	case *ast.IndexExpr:
		n, ok := testConstructorLength(e, r, z.X)
		i, known := testConstructorInt(e, r, z.Index)
		return ok && known && 0 <= i && i < n
	case *ast.UnaryExpr:
		switch z.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return p.expr(e, r, z.X)
		}
	case *ast.BinaryExpr:
		switch z.Op {
		case token.ADD:
			return !goStr(t) && p.expr(e, r, z.X) && p.expr(e, r, z.Y)
		case token.SUB, token.MUL, token.EQL, token.NEQ, token.LSS, token.LEQ,
			token.GTR, token.GEQ, token.LAND, token.LOR, token.AND, token.OR, token.XOR, token.AND_NOT:
			return p.expr(e, r, z.X) && p.expr(e, r, z.Y)
		case token.QUO:
			return goFloat64(t) && p.expr(e, r, z.X) && p.expr(e, r, z.Y)
		}
	case *ast.CallExpr:
		if _, ok := testConstructorInt(e, r, z); ok {
			return true
		}
		return p.call(e, r, z)
	}
	return false
}

func (p *testValueProof) call(e Emitter, outer testValueEnv, c *ast.CallExpr) bool {
	o, receiver := testConstructorCallee(e, c.Fun)
	f, ok := o.(*types.Func)
	if !ok || f.Pkg() == nil || c.Ellipsis.IsValid() {
		return false
	}
	sig := f.Type().(*types.Signature)
	q := e.c.pkgs[f.Pkg().Path()]
	if q == nil || q.Type != f.Pkg() || sig.TypeParams().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return false
	}
	local := Emitter{p: q, c: e.c}
	d := local.localBody(f)
	if d == nil || !p.value(local, sig.Results().At(0).Type()) {
		return false
	}
	r := testValueEnv{local: map[types.Object]bool{}, length: map[types.Object]int64{}}
	if recv := sig.Recv(); recv != nil {
		if receiver == nil || !types.Identical(e.p.Info.TypeOf(receiver), recv.Type()) ||
			!local.plainNamedValueRecord(recv.Type()) || !p.expr(e, outer, receiver) {
			return false
		}
		r.local[recv] = true
	}
	for _, arg := range c.Args {
		if !p.expr(e, outer, arg) {
			return false
		}
	}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if sig.Variadic() && i+1 == sig.Params().Len() {
			s := v.Type().(*types.Slice)
			if !p.value(local, s.Elem()) {
				return false
			}
			r.length[v] = int64(len(c.Args) - i)
		} else {
			if !p.value(local, v.Type()) {
				return false
			}
			r.local[v] = true
		}
	}
	if !p.enter(f) {
		return false
	}
	defer delete(p.active, f)
	ok, returns := p.block(local, r, d.Body.List)
	return ok && returns
}

// Result is (valid proof, definitely returned). The range body is checked
// in an isolated environment and cannot mutate the sliced parameter.
// A chain of non-promoted fields in a local value record owns its
// storage. Assignment cannot reach a global, pointer, or aliased field.
func (p *testValueProof) localValueField(e Emitter, r testValueEnv, lhs ast.Expr) bool {
	sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	for {
		m := e.p.Info.Selections[sel]
		if m == nil || m.Kind() != types.FieldVal || m.Indirect() || len(m.Index()) != 1 ||
			!e.plainNamedValueRecord(e.p.Info.TypeOf(sel.X)) || !p.value(e, e.p.Info.TypeOf(sel)) {
			return false
		}
		switch v := ast.Unparen(sel.X).(type) {
		case *ast.Ident:
			return r.local[e.p.Info.ObjectOf(v)]
		case *ast.SelectorExpr:
			sel = v
		default:
			return false
		}
	}
}

func (p *testValueProof) block(e Emitter, env testValueEnv, stmts []ast.Stmt) (bool, bool) {
	r := testValueEnv{local: copyTestValueLocals(env.local), length: env.length}
	for _, stmt := range stmts {
		if !p.spend(1) {
			return false, false
		}
		switch x := stmt.(type) {
		case *ast.ReturnStmt:
			return len(x.Results) == 1 && p.expr(e, r, x.Results[0]), true
		case *ast.AssignStmt:
			if len(x.Lhs) != 1 || len(x.Rhs) != 1 || (x.Tok != token.DEFINE && x.Tok != token.ASSIGN) ||
				!p.expr(e, r, x.Rhs[0]) {
				return false, false
			}
			if x.Tok == token.ASSIGN && p.localValueField(e, r, x.Lhs[0]) {
				continue
			}
			id, ok := ast.Unparen(x.Lhs[0]).(*ast.Ident)
			if !ok {
				return false, false
			}
			o, ok := e.p.Info.ObjectOf(id).(*types.Var)
			if !ok || !p.value(e, o.Type()) || !r.local[o] && (x.Tok != token.DEFINE || e.p.Info.Defs[id] != o) {
				return false, false
			}
			r.local[o] = true
		case *ast.IfStmt:
			if x.Init != nil || !p.expr(e, r, x.Cond) {
				return false, false
			}
			if yes, known := testConstructorBool(e, r, x.Cond); known && !yes && x.Else == nil {
				continue
			}
			ok, returns := p.block(e, r, x.Body.List)
			if !ok {
				return false, false
			}
			if x.Else == nil {
				if yes, known := testConstructorBool(e, r, x.Cond); known && yes && returns {
					return true, true
				}
				continue
			}
			ok, other := p.block(e, r, []ast.Stmt{x.Else})
			if !ok || returns && other {
				return ok, returns && other
			}
		case *ast.BlockStmt:
			ok, returns := p.block(e, r, x.List)
			if !ok || returns {
				return ok, returns
			}
		case *ast.RangeStmt:
			n, ok := testConstructorLength(e, r, x.X)
			if !ok || n > 4096 || x.Tok != token.DEFINE {
				return false, false
			}
			iter := testValueEnv{local: copyTestValueLocals(r.local), length: r.length}
			for _, target := range []ast.Expr{x.Key, x.Value} {
				if target == nil {
					continue
				}
				id, ok := target.(*ast.Ident)
				if !ok {
					return false, false
				}
				if id.Name == "_" {
					continue
				}
				o, ok := e.p.Info.Defs[id].(*types.Var)
				if !ok || !p.value(e, o.Type()) {
					return false, false
				}
				iter.local[o] = true
			}
			before := p.budget
			if ok, _ := p.block(e, iter, x.Body.List); !ok {
				return false, false
			}
			// Recursively charge a conservative iteration bound instead
			// of allowing nested finite loops to multiply without limit.
			if n > 1 && !p.spend(int(n-1)*max(1, before-p.budget)) {
				return false, false
			}
		default:
			return false, false
		}
	}
	return true, false
}
