package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeCLIExitStatusBindings struct {
	flag, slot, code          *types.Var
	concrete                  *types.Named
	noValue, falsy, succeeded *types.Const
	print                     *types.Func
}

type nativeCLIExitStatus struct {
	input      *nativeCLIInputOffer
	b          nativeCLIExitStatusBindings
	named      *types.Var
	enable     *ast.IfStmt
	register   *ast.DeferStmt
	hasStatus  *ast.TypeAssertExpr
	useStatus  *ast.AssignStmt
	initial    *ast.AssignStmt
	checkLive  *ast.BinaryExpr
	falsy, ok  *ast.AssignStmt
	laterClose *ast.DeferStmt
}

// Original opts.ExitStatus schedules a named-error update, not an
// immediate error selection or an os.Exit call. Its late value is the
// same live field updated by printValues. Close was registered after it;
// the overall frame must still preserve any other original defer.
func prepareNativeCLIExitStatus(input *nativeCLIInputOffer, b nativeCLIExitStatusBindings) *nativeCLIExitStatus {
	if input == nil || input.pkg == nil || input.owner == nil || input.close == nil ||
		b.flag == nil || b.slot == nil || b.code == nil || b.concrete == nil ||
		b.noValue == nil || b.falsy == nil || b.succeeded == nil || b.print == nil {
		return nil
	}
	p := input.pkg
	recv := nativeCallAddressReceiver(p, input.owner)
	s := input.bind.run.Type().(*types.Signature)
	if recv == nil || s.Results().Len() != 1 || b.concrete.Obj().Pkg() != p.Type || b.print.Pkg() != p.Type ||
		!nativeParserErrorInterface(s.Results().At(0).Type()) ||
		!nativeParserErrorInterface(b.slot.Type()) || !types.Identical(b.flag.Type(), types.Typ[types.Bool]) ||
		!nativeCompilerDepthField(b.concrete, b.code) || !nativeCallAddressInt(b.code.Type()) ||
		b.noValue.Pkg() != p.Type || b.falsy.Pkg() != p.Type || b.succeeded.Pkg() != p.Type {
		return nil
	}
	out := s.Results().At(0)
	if out.Name() == "" || out.Name() == "_" {
		return nil
	}
	q := &nativeCLIExitStatus{input: input, b: b, named: out, laterClose: input.close}
	if !q.checkRegistration(recv) || !q.checkOutputStores() || !q.exactStatusFieldUses() ||
		!q.virginStatusSlot(recv) {
		return nil
	}
	return q
}

func (q *nativeCLIExitStatus) checkRegistration(recv *types.Var) bool {
	p, b := q.input.pkg, q.b
	for _, st := range q.input.owner.Body.List {
		cond, _ := st.(*ast.IfStmt)
		if cond == nil || cond.Init != nil || cond.Else != nil ||
			!nativeCLIExitFlag(p, cond.Cond, b.flag) {
			continue
		}
		if q.enable != nil || len(cond.Body.List) != 2 {
			return false
		}
		first := q.statusStore(cond.Body.List[0], recv, b.noValue)
		reg, _ := cond.Body.List[1].(*ast.DeferStmt)
		if first == nil || reg == nil || reg.Call.Ellipsis.IsValid() || len(reg.Call.Args) != 0 ||
			reg.Pos() >= q.laterClose.Pos() {
			return false
		}
		closure, _ := ast.Unparen(reg.Call.Fun).(*ast.FuncLit)
		if closure == nil || len(closure.Body.List) != 1 ||
			!nativeLazyCodeCallbackSig(p.Info.TypeOf(closure), nil) {
			return false
		}
		ask, _ := closure.Body.List[0].(*ast.IfStmt)
		if ask == nil || ask.Else != nil || len(ask.Body.List) != 1 {
			return false
		}
		get, _ := ask.Init.(*ast.AssignStmt)
		if get == nil || get.Tok != token.DEFINE || len(get.Lhs) != 2 || len(get.Rhs) != 1 {
			return false
		}
		discard, _ := ast.Unparen(get.Lhs[0]).(*ast.Ident)
		ok := nativeCallAddressGetVar(p, get.Lhs[1], true)
		assert, _ := ast.Unparen(get.Rhs[0]).(*ast.TypeAssertExpr)
		negated, _ := ast.Unparen(ask.Cond).(*ast.UnaryExpr)
		if discard == nil || discard.Name != "_" || ok == nil || negated == nil || negated.Op != token.NOT ||
			!nativeCallAddressRef(p, negated.X, ok) || assert == nil || assert.Type == nil ||
			!nativeCallAddressRef(p, assert.X, q.named) || !nativeCLIExitOptionalMethod(p.Info.TypeOf(assert.Type)) {
			return false
		}
		use := nativeCallAddressSingleAssign(ask.Body.List[0], token.ASSIGN)
		if use == nil || !nativeCallAddressRef(p, use.Lhs[0], q.named) ||
			!nativeParserDirectField(p, use.Rhs[0], b.slot, recv) {
			return false
		}
		q.enable, q.register, q.hasStatus, q.useStatus, q.initial = cond, reg, assert, use, first
	}
	return q.enable != nil
}

func nativeCLIExitFlag(p *Package, x ast.Expr, field *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	return nativeCallAddressField(p, s, field) && nativeCallAddressGetVar(p, s.X, false) != nil
}

func nativeCLIExitOptionalMethod(t types.Type) bool {
	if t == nil {
		return false
	}
	i, _ := types.Unalias(t).(*types.Interface)
	if i == nil || i.NumEmbeddeds() != 0 || i.NumMethods() != 1 || !i.IsMethodSet() {
		return false
	}
	m := i.Method(0)
	s := m.Type().(*types.Signature)
	return m.Name() == "ExitCode" && nativeParserSignature(s, nil, []types.Type{types.Typ[types.Int]})
}

func (q *nativeCLIExitStatus) statusStore(stmt ast.Stmt, recv *types.Var, value *types.Const) *ast.AssignStmt {
	p, b := q.input.pkg, q.b
	a := nativeCallAddressSingleAssign(stmt, token.ASSIGN)
	if a == nil || !nativeParserDirectField(p, a.Lhs[0], b.slot, recv) {
		return nil
	}
	x, _ := ast.Unparen(a.Rhs[0]).(*ast.UnaryExpr)
	if x == nil || x.Op != token.AND || !types.Identical(p.Info.TypeOf(x), types.NewPointer(b.concrete)) {
		return nil
	}
	lit, _ := ast.Unparen(x.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 1 || !types.Identical(p.Info.TypeOf(lit), b.concrete) {
		return nil
	}
	code, found := ordinaryVMCallLiteralField(p.Info, lit, b.code)
	id, _ := ast.Unparen(code).(*ast.Ident)
	if !found || id == nil || p.Info.Uses[id] != value {
		return nil
	}
	return a
}

func (q *nativeCLIExitStatus) checkOutputStores() bool {
	p, b := q.input.pkg, q.b
	d := nativeCallAddressDecl(p, b.print)
	recv := nativeCallAddressReceiver(p, d)
	if recv == nil {
		return false
	}
	for n := range ast.Preorder(d.Body) {
		x, _ := n.(*ast.IfStmt)
		if x == nil || x.Init != nil || x.Else != nil {
			continue
		}
		cond, _ := ast.Unparen(x.Cond).(*ast.BinaryExpr)
		if cond == nil || cond.Op != token.NEQ || !nativeParserDirectField(p, cond.X, b.slot, recv) {
			continue
		}
		if q.checkLive != nil || !nativeBuiltinIterUniversal(p, cond.Y, "nil") || len(x.Body.List) != 1 {
			return false
		}
		choose, _ := x.Body.List[0].(*ast.IfStmt)
		if choose == nil || choose.Init != nil || len(choose.Body.List) != 1 {
			return false
		}
		other, _ := choose.Else.(*ast.BlockStmt)
		either, _ := ast.Unparen(choose.Cond).(*ast.BinaryExpr)
		if other == nil || len(other.List) != 1 || either == nil || either.Op != token.LOR {
			return false
		}
		n, _ := ast.Unparen(either.X).(*ast.BinaryExpr)
		f, _ := ast.Unparen(either.Y).(*ast.BinaryExpr)
		if n == nil || f == nil || n.Op != token.EQL || f.Op != token.EQL ||
			!nativeBuiltinIterUniversal(p, n.Y, "nil") || !nativeBuiltinIterUniversal(p, f.Y, "false") {
			return false
		}
		v := nativeCallAddressGetVar(p, n.X, false)
		if v == nil || !exactRecursiveEmptyInterface(v.Type()) || !nativeCallAddressRef(p, f.X, v) {
			return false
		}
		falsy := q.statusStore(choose.Body.List[0], recv, b.falsy)
		ok := q.statusStore(other.List[0], recv, b.succeeded)
		if falsy == nil || ok == nil {
			return false
		}
		q.checkLive, q.falsy, q.ok = cond, falsy, ok
	}
	return q.checkLive != nil
}

func (q *nativeCLIExitStatus) exactStatusFieldUses() bool {
	want := map[*ast.Ident]bool{}
	for _, x := range []ast.Expr{
		q.initial.Lhs[0], q.useStatus.Rhs[0], q.checkLive.X, q.falsy.Lhs[0], q.ok.Lhs[0],
	} {
		s, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if s == nil || q.input.pkg.Info.Uses[s.Sel] != q.b.slot || want[s.Sel] {
			return false
		}
		want[s.Sel] = true
	}
	for id, obj := range q.input.pkg.Info.Uses {
		if obj == q.b.slot && !want[id] {
			return false
		}
	}
	return true
}

// A positional receiver aggregate or whole-record write could otherwise
// initialize status without naming its field in go/types Uses.
func (q *nativeCLIExitStatus) virginStatusSlot(receiver *types.Var) bool {
	ptr, _ := types.Unalias(receiver.Type()).(*types.Pointer)
	if ptr == nil {
		return false
	}
	record := ptr.Elem()
	p := q.input.pkg
	for _, f := range p.Files {
		for n := range ast.Preorder(f) {
			switch x := n.(type) {
			case *ast.CompositeLit:
				if t := p.Info.TypeOf(x); t == nil || !types.Identical(t, record) {
					continue
				}
				for _, elt := range x.Elts {
					pair, _ := elt.(*ast.KeyValueExpr)
					if pair == nil {
						return false
					}
					key, _ := pair.Key.(*ast.Ident)
					if key == nil || p.Info.Uses[key] == q.b.slot {
						return false
					}
				}
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					if t := p.Info.TypeOf(lhs); t != nil && types.Identical(t, record) {
						return false
					}
				}
			}
		}
	}
	return true
}
