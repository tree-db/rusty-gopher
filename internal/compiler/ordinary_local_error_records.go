package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Same ordinary concrete Error record pointer lane as the earlier
// private func type/wrap ticket. Source preparation is separated from
// the final data/observer/native iterator readiness transaction.
type ordinaryLocalErrorRecords struct {
	pkg     *Package
	records map[*types.Named]*ordinaryLocalErrorRecord
	sites   map[*ast.UnaryExpr]*ordinaryLocalErrorSite
	ordered []*ordinaryLocalErrorSite
	newIter *types.Func
	iter    *types.Named
	missingFuncAssert *nativeCoreMissingFuncAssertion
}

type ordinaryLocalErrorObserverKind uint8

const (
	ordinaryErrorObserverPreview ordinaryLocalErrorObserverKind = iota + 1
	ordinaryErrorObserverCause
	ordinaryErrorObserverFuncArity
)

type ordinaryLocalErrorObserver struct {
	call *ast.CallExpr
	fn   *types.Func
	kind ordinaryLocalErrorObserverKind
}

type ordinaryLocalErrorRecord struct {
	named   *types.Named
	method  *types.Func
	decl    *ast.FuncDecl
	layout  *types.Struct
	variant string
	receiver *ast.Ident
	reads map[*ast.Ident]*types.Var
	observers []ordinaryLocalErrorObserver
	zero bool
}

type ordinaryLocalErrorSite struct {
	ptr    *ast.UnaryExpr
	value  *ast.CompositeLit
	owner  *ordinaryLocalErrorRecord
	target types.Type
	ret    *ast.ReturnStmt
	iterCall *ast.CallExpr
}

// The original callback API remains available for an individually
// closed subset (for example the D FromJSON return). The generalized
// whole-command source roster below is not itself an ingress approval.
func prepareOrdinaryLocalErrorRecords(p *Package, methods []*ast.FuncDecl,
	render func(*Package, *ast.FuncDecl, *ast.CallExpr) bool,
	ingress func(*Package, *ordinaryLocalErrorSite) bool,
) *ordinaryLocalErrorRecords {
	if ingress == nil {
		return nil
	}
	q := prepareOrdinaryLocalErrorSource(p, methods, nil, nil, nil, render)
	if q == nil {
		return nil
	}
	for _, site := range q.ordered {
		if !ingress(p, site) {
			return nil
		}
	}
	return q
}

func prepareOrdinaryLocalErrorSource(p *Package, methods []*ast.FuncDecl,
	special *ordinaryLocalErrorRecord, newIter *types.Func, iter *types.Named,
	render func(*Package, *ast.FuncDecl, *ast.CallExpr) bool) *ordinaryLocalErrorRecords {
	if p == nil || p.Type == nil || p.Info == nil || len(p.Files) == 0 ||
		len(methods) == 0 || render == nil || (newIter == nil) != (iter == nil) {
		return nil
	}
	if newIter != nil {
		s := newIter.Type().(*types.Signature)
		parameter := types.NewSlice(types.Universe.Lookup("any").Type())
		if newIter.Pkg() != p.Type || newIter.Parent() != p.Type.Scope() ||
			p.Type.Scope().Lookup(newIter.Name()) != newIter || s.Recv() != nil || !s.Variadic() ||
			s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), parameter) ||
			s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), iter) ||
			ordinaryOwnedPullMethod(iter) == nil || iter.Obj().Pkg() != p.Type {
			return nil
		}
	}
	q := &ordinaryLocalErrorRecords{pkg:p, records:map[*types.Named]*ordinaryLocalErrorRecord{},
		sites:map[*ast.UnaryExpr]*ordinaryLocalErrorSite{}, newIter:newIter, iter:iter}
	info := p.Info
	receivers := map[*ast.Ident]*ordinaryLocalErrorRecord{}
	found := map[*ast.FuncDecl]bool{}
	variants := map[string]bool{}
	fieldOwners := map[*types.Var]*ordinaryLocalErrorRecord{}
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if f, _ := raw.(*ast.FuncDecl); f != nil {
				found[f] = true
			}
		}
	}
	add := func(r *ordinaryLocalErrorRecord) bool {
		if r == nil || r.named == nil || r.layout == nil || r.receiver == nil || !found[r.decl] ||
			q.records[r.named] != nil || variants[r.variant] {
			return false
		}
		q.records[r.named], receivers[r.receiver], variants[r.variant] = r, r, true
		for i := 0; i < r.layout.NumFields(); i++ {
			f := r.layout.Field(i)
			if fieldOwners[f] != nil {
				return false
			}
			fieldOwners[f] = r
		}
		return true
	}
	for _, d := range methods {
		if !found[d] {
			return nil
		}
		r, recv := ordinaryLocalErrorMethod(p, d, render)
		if r == nil || r.receiver != recv || !add(r) {
			return nil
		}
	}
	if special != nil {
		if !add(special) {
			return nil
		}
		q.missingFuncAssert=prepareNativeCoreMissingFuncAssertion(p,special)
		if q.missingFuncAssert==nil {
			return nil
		}
	}
	seenAssert:=false
	seen := map[*types.Named]bool{}
	for _, file := range p.Files {
		parents := closedCallableParents(file)
		for node := range ast.Preorder(file) {
			id, _ := node.(*ast.Ident)
			if id == nil {
				continue
			}
			obj := info.Uses[id]
			if f, _ := obj.(*types.Var); fieldOwners[f] != nil && fieldOwners[f].reads[id] != f {
				return nil // no other field read, store, alias, or keyed birth
			}
			o, _ := obj.(*types.TypeName)
			if o == nil {
				continue
			}
			t, _ := o.Type().(*types.Named)
			r := q.records[t]
			if r == nil || receivers[id] == r {
				continue
			}
			if proof:=q.missingFuncAssert; proof!=nil && id==proof.typeUse {
				if seenAssert || proof.owner!=r || r!=special {
					return nil
				}
				seenAssert=true
				continue
			}
			lit, _ := closedCallableParent(parents, id).(*ast.CompositeLit)
			if lit == nil || ast.Unparen(lit.Type) != id || o != t.Obj() ||
				!types.Identical(info.TypeOf(lit), t) || len(lit.Elts) != r.layout.NumFields() {
				return nil
			}
			for i, expr := range lit.Elts {
				got := info.TypeOf(expr)
				if _, keyed := expr.(*ast.KeyValueExpr); keyed || got == nil ||
					!types.AssignableTo(got, r.layout.Field(i).Type()) {
					return nil // retain physical operand order and real field type
				}
			}
			ptr, _ := closedCallableParent(parents, lit).(*ast.UnaryExpr)
			if ptr == nil || ptr.Op != token.AND || ast.Unparen(ptr.X) != lit {
				return nil
			}
			u, _ := types.Unalias(info.TypeOf(ptr)).(*types.Pointer)
			if u == nil || !types.Identical(u.Elem(), t) || q.sites[ptr] != nil {
				return nil
			}
			dst, ret, call := q.destination(info, parents, ptr)
			site := &ordinaryLocalErrorSite{ptr:ptr,value:lit,owner:r,target:dst,ret:ret,iterCall:call}
			if dst == nil {
				return nil
			}
			q.sites[ptr], seen[t] = site, true
			q.ordered = append(q.ordered, site)
		}
	}
	if len(seen) != len(q.records) ||
		q.missingFuncAssert!=nil && (!seenAssert || !q.ownsMissingFuncAssertion(p,q.missingFuncAssert.assert,q.missingFuncAssert.owner.named)) {
		return nil
	}
	return q
}
func ordinaryLocalErrorMethod(p *Package, d *ast.FuncDecl,
	render func(*Package, *ast.FuncDecl, *ast.CallExpr) bool,
) (*ordinaryLocalErrorRecord, *ast.Ident) {
	info := p.Info
	f, _ := info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f.Name() != "Error" || d.Body == nil ||
		len(d.Body.List) != 1 || d.Recv == nil || len(d.Recv.List) != 1 {
		return nil, nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil, nil
	}
	ptr, _ := types.Unalias(sig.Recv().Type()).(*types.Pointer)
	star, _ := ast.Unparen(d.Recv.List[0].Type).(*ast.StarExpr)
	if ptr == nil || star == nil {
		return nil, nil
	}
	id, _ := ast.Unparen(star.X).(*ast.Ident)
	t, _ := ptr.Elem().(*types.Named)
	if id == nil || t == nil || info.Uses[id] != t.Obj() || t.Obj().Pkg() != p.Type ||
		t.Obj().Parent() != p.Type.Scope() || t.Obj().Exported() || t.TypeParams().Len() != 0 {
		return nil, nil
	}
	methods := types.NewMethodSet(ptr)
	if methods.Len() != 1 || methods.At(0).Obj() != f || len(methods.At(0).Index()) != 1 {
		return nil, nil
	}
	record, _ := t.Underlying().(*types.Struct)
	if record == nil || record.NumFields() > 5 {
		return nil, nil
	}
	for i := 0; i < record.NumFields(); i++ {
		v := record.Field(i)
		if v.Name() == "_" || v.Exported() || v.Embedded() || record.Tag(i) != "" ||
			!closedValueScalar(v.Type()) && !exactRecursiveEmptyInterface(v.Type()) && !goError(v.Type()) {
			return nil, nil
		}
	}
	stmt, _ := d.Body.List[0].(*ast.ReturnStmt)
	if stmt == nil || len(stmt.Results) != 1 {
		return nil, nil
	}
	r := &ordinaryLocalErrorRecord{named:t, method:f, decl:d, layout:record, variant:"OwnedError_" + rnd(p.Type.Path()+"."+t.Obj().Name()), receiver:id, reads:map[*ast.Ident]*types.Var{}, zero:record.NumFields()==0}
	field := func(expr ast.Expr) *types.Var {
		s, _ := ast.Unparen(expr).(*ast.SelectorExpr)
		if s == nil || !ordinaryRetainedBinding(info, s.X, sig.Recv()) {
			return nil
		}
		if sel := info.Selections[s]; sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 &&
			sel.Indirect() && types.Identical(sel.Recv(), ptr) {
			i := sel.Index()[0]
			if i >= 0 && i < record.NumFields() && record.Field(i) == sel.Obj() {
				r.reads[s.Sel] = record.Field(i)
				return record.Field(i)
			}
		}
		return nil
	}
	hasReceiverRead := false
	var validString func(ast.Expr) bool
	validString = func(expr ast.Expr) bool {
		if v := info.Types[expr].Value; v != nil && v.Kind() == constant.String {
			return true
		}
		switch x := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			f := field(x)
			if f == nil || !types.Identical(f.Type(), types.Typ[types.String]) {
				return false
			}
			hasReceiverRead = true
			return true
		case *ast.BinaryExpr:
			return x.Op == token.ADD && validString(x.X) && validString(x.Y)
		case *ast.CallExpr:
			if x.Ellipsis.IsValid() || !types.Identical(info.TypeOf(x), types.Typ[types.String]) {
				return false
			}
			if len(x.Args) == 0 {
				m, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
				if m == nil {
					return false
				}
				arg, sel := field(m.X), info.Selections[m]
				if arg == nil || !goError(arg.Type()) || sel == nil || sel.Kind() != types.MethodVal ||
					sel.Obj() != types.Universe.Lookup("error").Type().Underlying().(*types.Interface).Method(0) {
					return false
				}
				hasReceiverRead = true
				fn, _ := sel.Obj().(*types.Func)
				r.observers = append(r.observers, ordinaryLocalErrorObserver{x, fn, ordinaryErrorObserverCause})
				return true
			}
			if len(x.Args) != 1 || field(x.Args[0]) == nil || !render(p, d, x) {
				return false
			}
			callee, _ := ast.Unparen(x.Fun).(*ast.Ident)
			if callee == nil {
				return false
			}
			fn, _ := info.Uses[callee].(*types.Func)
			if fn == nil {
				return false
			}
			r.observers = append(r.observers, ordinaryLocalErrorObserver{x, fn, ordinaryErrorObserverPreview})
			hasReceiverRead = true
			return true
		}
		return false
	}
	if !validString(stmt.Results[0]) || !hasReceiverRead && !r.zero {
		return nil, nil
	}
	if r.zero {
		v := info.Types[stmt.Results[0]].Value
		if v == nil || v.Kind() != constant.String || len(r.observers) != 0 {
			return nil, nil
		}
	}
	return r, id
}

func (q *ordinaryLocalErrorRecords) destination(info *types.Info, parents map[ast.Node]ast.Node, expr ast.Expr) (types.Type, *ast.ReturnStmt, *ast.CallExpr) {
	switch node := closedCallableParent(parents, expr).(type) {
	case *ast.ReturnStmt:
		var sig *types.Signature
		for owner := parents[node]; owner != nil && sig == nil; owner = parents[owner] {
			switch cur := owner.(type) {
			case *ast.FuncDecl:
				if f, _ := info.Defs[cur.Name].(*types.Func); f != nil {
					sig, _ = f.Type().(*types.Signature)
				}
			case *ast.FuncLit:
				sig, _ = info.TypeOf(cur).(*types.Signature)
			}
		}
		if sig == nil || len(node.Results) != sig.Results().Len() {
			return nil, nil, nil
		}
		for i, rhs := range node.Results {
			if ast.Unparen(rhs) == expr {
				t := sig.Results().At(i).Type()
				if goError(t) || exactRecursiveEmptyInterface(t) {
					return t, node, nil
				}
			}
		}
	case *ast.AssignStmt:
		if node.Tok != token.ASSIGN && node.Tok != token.DEFINE || len(node.Lhs) != len(node.Rhs) {
			return nil, nil, nil
		}
		for i, rhs := range node.Rhs {
			if ast.Unparen(rhs) == expr {
				id, _ := ast.Unparen(node.Lhs[i]).(*ast.Ident)
				if id == nil {
					return nil, nil, nil
				}
				v, _ := info.ObjectOf(id).(*types.Var)
				if v != nil && !v.IsField() && v.Pkg() == q.pkg.Type &&
					v.Parent() != q.pkg.Type.Scope() && goError(v.Type()) {
					return v.Type(), nil, nil
				}
			}
		}
	case *ast.CallExpr:
		// The two actual Code.RunWithContext error values are passed
		// to the original one-element NewIter. This is source custody,
		// not an arbitrary variadic call or a ready iterator.
		id, _ := ast.Unparen(node.Fun).(*ast.Ident)
		if q.newIter == nil || id == nil || info.Uses[id] != q.newIter || node.Ellipsis.IsValid() ||
			len(node.Args) != 1 || ast.Unparen(node.Args[0]) != expr || !types.Identical(info.TypeOf(node), q.iter) {
			return nil, nil, nil
		}
		ret, _ := closedCallableParent(parents, node).(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 1 || ast.Unparen(ret.Results[0]) != node {
			return nil, nil, nil
		}
		return types.Universe.Lookup("any").Type(), ret, node
	case *ast.CompositeLit:
		n, _ := info.TypeOf(node).(*types.Named)
		r := q.records[n]
		p, _ := closedCallableParent(parents, node).(*ast.UnaryExpr)
		if r == nil || p == nil || p.Op != token.AND || ast.Unparen(p.X) != node ||
			len(node.Elts) != r.layout.NumFields() {
			return nil, nil, nil
		}
		for i, rhs := range node.Elts {
			if ast.Unparen(rhs) == expr && goError(r.layout.Field(i).Type()) {
				if t, ret, call := q.destination(info, parents, p); t != nil {
					return r.layout.Field(i).Type(), ret, call
				}
			}
		}
	}
	return nil, nil, nil
}

func (q *ordinaryLocalErrorRecords) ownsReturn(p *Package, ret *ast.ReturnStmt, addr *ast.UnaryExpr, method *types.Func, typ *types.Named) bool {
	if q == nil || p != q.pkg || ret == nil || addr == nil || method == nil || typ == nil {
		return false
	}
	s := q.sites[addr]
	if s == nil || s.ret != ret || s.owner.named != typ || s.owner.method != method {
		return false
	}
	for _, expr := range ret.Results {
		if ast.Unparen(expr) == addr {
			return true
		}
	}
	return false
}

// Child sites owned by another actual error record (for instance one
// of the six already checked index errors) must retain that same
// raw error as a field of the original enclosing wrap.
func (q *ordinaryLocalErrorRecords) ownsWrapCause(p *Package, outer *ast.CompositeLit, child *ast.UnaryExpr) bool {
	if q == nil || p != q.pkg || outer == nil || child == nil {
		return false
	}
	for _, site := range q.ordered {
		if site.value != outer || site.owner.layout.NumFields() != len(outer.Elts) {
			continue
		}
		for i, arg := range outer.Elts {
			if ast.Unparen(arg) == child && goError(site.owner.layout.Field(i).Type()) {
				return true
			}
		}
	}
	return false
}

func (q *ordinaryLocalErrorRecords) ownsIterArgument(p *Package, call *ast.CallExpr, child *ast.UnaryExpr) bool {
	return q != nil && p == q.pkg && call != nil && child != nil &&
		q.sites[child] != nil && q.sites[child].iterCall == call
}

func (q *ordinaryLocalErrorRecords) ownsField(p *Package, f *types.Var) *ordinaryLocalErrorRecord {
	if q == nil || p != q.pkg || f == nil || !f.IsField() {
		return nil
	}
	for _, record := range q.records {
		for i := 0; i < record.layout.NumFields(); i++ {
			if record.layout.Field(i) == f {
				return record
			}
		}
	}
	return nil
}
