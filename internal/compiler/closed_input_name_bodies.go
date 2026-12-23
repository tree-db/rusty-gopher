package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

type closedInputNameKind uint8

const (
	closedInputNameStored closedInputNameKind = iota + 1
	closedInputNameEmpty
	closedInputNameForward
	closedInputNameCurrentOrEmpty
)

type closedInputNameOwner struct {
	concrete *types.Named
	kind     closedInputNameKind
}

// A body receipt is not an inputIter carrier or initialization grant.
// In particular, forwarded Name must inspect the original live field at
// the actual call. A factory-time snapshot of filesInputIter.iter is wrong.
type closedInputNameBody struct {
	owner    *types.Named
	method   *types.Func
	decl     *ast.FuncDecl
	receiver *types.Var
	kind     closedInputNameKind
	field    *types.Var
	read     *ast.SelectorExpr
	forward  *ast.CallExpr
	guard    *ast.BinaryExpr
}

type closedInputNameBodies struct {
	p        *Package
	carrier  *types.Named
	method   *types.Func
	byOwner  map[*types.Named]*closedInputNameBody
}

func inputNameTerminal(s ast.Stmt) ast.Expr {
	r, _ := s.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	return ast.Unparen(r.Results[0])
}

func exactEmptyInputName(info *types.Info, x ast.Expr) bool {
	v := info.Types[x].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == ""
}

func inputNameCallShape(
	info *types.Info, e ast.Expr, receiver *types.Var, carrier *types.Named, name *types.Selection,
) (*ast.CallExpr, *ast.SelectorExpr, *types.Var) {
	call := logicalCall(e)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil, nil, nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil, nil
	}
	method := info.Selections[s]
	if method == nil || method.Kind() != types.MethodVal || method.Obj() != name.Obj() ||
		!types.Identical(method.Recv(), carrier) || !slices.Equal(method.Index(), name.Index()) {
		return nil, nil, nil
	}
	field, sel := logicalSelector(info, s.X, types.FieldVal, receiver)
	if field == nil {
		return nil, nil, nil
	}
	v, _ := sel.Obj().(*types.Var)
	if v == nil || v.Exported() || !types.Identical(v.Type(), carrier) {
		return nil, nil, nil
	}
	return call, field, v
}

func planClosedInputNameBody(
	p *Package, carrier *types.Named, requirement closedInputNameOwner, nominal *types.Selection,
) *closedInputNameBody {
	owner := requirement.concrete
	if owner == nil || owner.Obj().Pkg() != p.Type || owner.Obj().Parent() != p.Type.Scope() ||
		owner.TypeParams().Len() != 0 || owner == carrier {
		return nil
	}
	if _, record := owner.Underlying().(*types.Struct); !record {
		return nil
	}
	ptr := types.NewPointer(owner)
	iface, _ := carrier.Underlying().(*types.Interface)
	if !types.Implements(ptr, iface) {
		return nil
	}
	m := types.NewMethodSet(ptr).Lookup(nil, "Name")
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil
	}
	fn, _ := m.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	decl := logicalDecl(p, fn)
	sig, _ := fn.Type().(*types.Signature)
	if decl == nil || decl.Body == nil || sig == nil || sig.Recv() == nil ||
		!logicalPtr(sig.Recv().Type(), owner) || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	recv, info, body := sig.Recv(), p.Info, decl.Body.List
	q := &closedInputNameBody{owner: owner, method: fn, decl: decl, receiver: recv, kind: requirement.kind}
	if requirement.kind == closedInputNameCurrentOrEmpty {
		if len(body) != 2 || !exactEmptyInputName(info, inputNameTerminal(body[1])) {
			return nil
		}
		f, _ := body[0].(*ast.IfStmt)
		if f == nil || f.Init != nil || f.Else != nil || f.Body == nil || len(f.Body.List) != 1 {
			return nil
		}
		cond, _ := ast.Unparen(f.Cond).(*ast.BinaryExpr)
		if cond == nil || cond.Op != token.NEQ || logicalID(info, cond.Y, false) != types.Universe.Lookup("nil") {
			return nil
		}
		guard, m := logicalSelector(info, cond.X, types.FieldVal, recv)
		if guard == nil {
			return nil
		}
		q.forward, q.read, q.field = inputNameCallShape(info, inputNameTerminal(f.Body.List[0]), recv, carrier, nominal)
		if q.field == nil || m.Obj() != q.field || !types.Identical(info.TypeOf(guard), q.field.Type()) {
			return nil
		}
		q.guard = cond
		return q
	}
	if len(body) != 1 {
		return nil
	}
	expr := inputNameTerminal(body[0])
	switch requirement.kind {
	case closedInputNameEmpty:
		if !exactEmptyInputName(info, expr) {
			return nil
		}
	case closedInputNameStored:
		s, selection := logicalSelector(info, expr, types.FieldVal, recv)
		if s == nil {
			return nil
		}
		f, _ := selection.Obj().(*types.Var)
		if f == nil || f.Exported() || !types.Identical(f.Type(), types.Typ[types.String]) {
			return nil
		}
		q.field, q.read = f, s
	case closedInputNameForward:
		q.forward, q.read, q.field = inputNameCallShape(info, expr, recv, carrier, nominal)
		if q.field == nil {
			return nil
		}
	default:
		return nil
	}
	return q
}

// Only the caller's already-discovered concrete factory roster is consumed.
// For the original CLI the roster contains the four fname owners, Null, the
// live Files and both Slurp forwarders. This does not infer that a lineup is
// exhaustive from a type method set alone. A later transaction must bind the
// same complete role set to actual factory origins before any emitter effect.
func prepareClosedInputNameBodies(
	p *Package, carrier *types.Named, owners []closedInputNameOwner, decoder *logicalDecoderIteratorRole,
) *closedInputNameBodies {
	if p == nil || p.Info == nil || p.Type == nil || carrier == nil || len(owners) == 0 || len(owners) > 32 ||
		carrier.Obj().Pkg() != p.Type || carrier.Obj().Parent() != p.Type.Scope() ||
		carrier.TypeParams().Len() != 0 || decoder == nil {
		return nil
	}
	it, _ := carrier.Underlying().(*types.Interface)
	if it == nil {
		return nil
	}
	name := types.NewMethodSet(carrier).Lookup(nil, "Name")
	if name == nil || name.Kind() != types.MethodVal {
		return nil
	}
	canonical, _ := name.Obj().(*types.Func)
	if canonical == nil || canonical.Pkg() != p.Type {
		return nil
	}
	explicit := false
	for j := 0; j < it.NumExplicitMethods(); j++ {
		explicit = explicit || it.ExplicitMethod(j) == canonical
	}
	sig, _ := canonical.Type().(*types.Signature)
	if !explicit || sig == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	q := &closedInputNameBodies{p: p, carrier: carrier, method: canonical, byOwner: make(map[*types.Named]*closedInputNameBody, len(owners))}
	for _, requirement := range owners {
		body := planClosedInputNameBody(p, carrier, requirement, name)
		if body == nil || q.byOwner[body.owner] != nil {
			return nil
		}
		q.byOwner[body.owner] = body
	}
	decoded := q.byOwner[decoder.holder]
	if decoded == nil || decoded.method != decoder.name || decoded.field != decoder.nameField ||
		decoded.kind != closedInputNameStored {
		return nil
	}
	return q
}

func (q *closedInputNameBodies) namesOn(p *Package, carrier *types.Named, owner *types.Named, method *types.Func) *closedInputNameBody {
	if q == nil || p != q.p || carrier != q.carrier || owner == nil || method == nil {
		return nil
	}
	b := q.byOwner[owner]
	if b == nil || b.method != method {
		return nil
	}
	return b
}

type closedInputNameFactory struct {
	fn        *types.Func
	ret       *ast.ReturnStmt
	address   *ast.UnaryExpr
	record    *ast.CompositeLit
	owner     *types.Named
	name      *closedInputNameBody
	parameter *types.Var
}

type closedInputNameFactoryRoster struct {
	names     *closedInputNameBodies
	factories map[*types.Func]*closedInputNameFactory
}

// Inspect the genuinely retained factory's terminal original address
// literal. A nested JSON pull may have its own returns; those do not
// change which outer inputIter handle the factory returns.
func inputNameFactoryBody(p *Package, carrier *types.Named, fn *types.Func) *closedInputNameFactory {
	if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	d := logicalDecl(p, fn)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), carrier) ||
		d == nil || d.Body == nil || len(d.Body.List) == 0 {
		return nil
	}
	ret, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
	if ret == nil {
		return nil
	}
	total := 0
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if _, literal := n.(*ast.FuncLit); literal {
			return false
		}
		if _, r := n.(*ast.ReturnStmt); r {
			total++
		}
		return total <= 1
	})
	if total != 1 {
		return nil
	}
	addr, record := logicalAddrRecord(inputNameTerminal(ret))
	if addr == nil || record == nil {
		return nil
	}
	t := p.Info.TypeOf(record)
	if t == nil {
		return nil
	}
	owner, _ := types.Unalias(t).(*types.Named)
	if owner == nil || owner.Obj().Pkg() != p.Type || !logicalPtr(p.Info.TypeOf(addr), owner) {
		return nil
	}
	return &closedInputNameFactory{fn: fn, ret: ret, address: addr, record: record, owner: owner}
}

func inputNameFactoryField(p *Package, q *closedInputNameFactory) bool {
	var value ast.Expr
	for _, raw := range q.record.Elts {
		kv, _ := ast.Unparen(raw).(*ast.KeyValueExpr)
		if kv == nil {
			return false // positional or partial construction not qualified here
		}
		if q.name.field != nil && logicalID(p.Info, kv.Key, false) == q.name.field {
			if value != nil {
				return false
			}
			value = kv.Value
		}
	}
	switch q.name.kind {
	case closedInputNameCurrentOrEmpty:
		// The actual file iterator starts without a current child. That
		// child is subsequently mutable; this is not a Nil-only proof.
		return value == nil
	case closedInputNameEmpty:
		return len(q.record.Elts) == 0
	case closedInputNameStored, closedInputNameForward:
		if value == nil {
			return false
		}
		arg, _ := logicalID(p.Info, value, false).(*types.Var)
		if arg == nil || !types.Identical(q.name.field.Type(), arg.Type()) {
			return false
		}
		sig := q.fn.Type().(*types.Signature)
		for j := 0; j < sig.Params().Len(); j++ {
			if sig.Params().At(j) == arg {
				q.parameter = arg
				return true
			}
		}
	}
	return false
}

// This bridge consumes a discovered factory roster, with the configured
// per-owner Name role. It never claims that the supplied functions exhaust
// actual CLI options, authorize their contents/initialization, or lower
// their Next and Close methods. Those remain independent tickets.
func prepareClosedInputNameFactoryRoster(
	p *Package, carrier *types.Named, factoryFns []*types.Func, owners []closedInputNameOwner, decoder *logicalDecoderIteratorRole,
) *closedInputNameFactoryRoster {
	names := prepareClosedInputNameBodies(p, carrier, owners, decoder)
	if names == nil || len(factoryFns) < len(owners) || len(factoryFns) > 64 {
		return nil
	}
	covered := make(map[*types.Named]bool)
	result := &closedInputNameFactoryRoster{names: names, factories: make(map[*types.Func]*closedInputNameFactory, len(factoryFns))}
	for _, fn := range factoryFns {
		f := inputNameFactoryBody(p, carrier, fn)
		if f == nil || result.factories[fn] != nil {
			return nil
		}
		f.name = names.byOwner[f.owner]
		if f.name == nil || !inputNameFactoryField(p, f) {
			return nil
		}
		result.factories[fn], covered[f.owner] = f, true
	}
	if len(covered) != len(names.byOwner) {
		return nil
	}
	return result
}
