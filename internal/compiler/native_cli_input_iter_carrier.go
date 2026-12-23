package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
)

const nativeCLIInputIterRustType = "crate::go_cli_input_iter::InputIter"

//go:embed runtime/cli_input_iter.rs
var nativeCLIInputIterRuntime []byte

type nativeCLIInputPorts struct {
	owner             *types.Named
	next, close, name *types.Func
	nextBody          *ast.FuncDecl
	closeBody         *ast.FuncDecl
	nameBody          *closedInputNameBody
}

// Source/receiver transport, not a supplier readiness ticket. A final
// coordinator must still prove/emits these exact Next/Close methods, their
// factories, and the full cli phase. Matching a type or a constructor name
// is not enough to install the common representation.
type nativeCLIInputIterSource struct {
	cli       *Package
	offer     *nativeCLIInputOffer
	roster    *closedInputNameFactoryRoster
	carrier   *types.Named
	next      *types.Func
	close     *types.Func
	name      *types.Func
	ports     map[*types.Named]nativeCLIInputPorts
	box       map[*ast.UnaryExpr]*closedInputNameFactory
}

func prepareNativeCLIInputIterSource(offer *nativeCLIInputOffer, roster *closedInputNameFactoryRoster) *nativeCLIInputIterSource {
	if offer == nil || offer.pkg == nil || offer.core == nil || roster == nil || roster.names == nil ||
		offer.pkg != roster.names.p || offer.bind.protocol != roster.names.carrier {
		return nil
	}
	p, carrier := offer.pkg, offer.bind.protocol
	core, _ := offer.core.bind.protocol.Underlying().(*types.Interface)
	i, _ := carrier.Underlying().(*types.Interface)
	if core == nil || i == nil || i.NumMethods() != 3 || !i.IsMethodSet() || !types.Implements(carrier, core) {
		return nil
	}
	next := ordinaryOwnedPullMethod(offer.core.bind.protocol)
	if next == nil || next == offer.bind.closer || next == offer.bind.filename ||
		offer.bind.filename != roster.names.method {
		return nil
	}
	for _, f := range []*types.Func{next, offer.bind.closer, offer.bind.filename} {
		found := false
		for j := 0; j < i.NumMethods(); j++ {
			found = found || i.Method(j) == f
		}
		if !found {
			return nil
		}
	}
	closeSig := offer.bind.closer.Type().(*types.Signature)
	if closeSig.Params().Len() != 0 || closeSig.Results().Len() != 1 ||
		!nativeParserErrorInterface(closeSig.Results().At(0).Type()) {
		return nil
	}
	q := &nativeCLIInputIterSource{cli: p, offer: offer, roster: roster, carrier: carrier,
		next: next, close: offer.bind.closer, name: offer.bind.filename,
		ports: map[*types.Named]nativeCLIInputPorts{}, box: map[*ast.UnaryExpr]*closedInputNameFactory{}}
	for owner, role := range roster.names.byOwner {
		if role == nil || role.owner != owner || role.method == nil || role.decl == nil ||
			owner == nil || owner.Obj().Pkg() != p.Type || owner.Obj().Exported() || owner.TypeArgs().Len() != 0 {
			return nil
		}
		ptr := types.NewPointer(owner)
		m := types.NewMethodSet(ptr)
		a, b, c := m.Lookup(next.Pkg(), next.Name()), m.Lookup(q.close.Pkg(), q.close.Name()),
			m.Lookup(q.name.Pkg(), q.name.Name())
		if !types.Implements(ptr, i) || types.Implements(owner, i) || a == nil || b == nil || c == nil ||
			len(a.Index()) != 1 || len(b.Index()) != 1 || len(c.Index()) != 1 || c.Obj() != role.method {
			return nil
		}
		n, _ := a.Obj().(*types.Func)
		f, _ := b.Obj().(*types.Func)
		if n == nil || f == nil {
			return nil
		}
		an, af := nativeCallAddressDecl(p, n), nativeCallAddressDecl(p, f)
		rn, rf := nativeCallAddressReceiver(p, an), nativeCallAddressReceiver(p, af)
		if rn == nil || rf == nil || !types.Identical(rn.Type(), ptr) || !types.Identical(rf.Type(), ptr) {
			return nil
		}
		q.ports[owner] = nativeCLIInputPorts{owner, n, f, role.method, an, af, role}
	}
	covered := map[*types.Named]bool{}
	for f, site := range roster.factories {
		if site == nil || site.fn != f || site.address == nil || site.name == nil ||
			q.ports[site.owner].nameBody != site.name || q.box[site.address] != nil {
			return nil
		}
		q.box[site.address], covered[site.owner] = site, true
	}
	if len(q.ports) == 0 || len(covered) != len(q.ports) || !q.checkOwnedConcreteOrigins(i) {
		return nil
	}
	return q
}

// This verifies the supplied private pointer constructors, not the
// separate whole inputIter value-flow graph or any provider body.
func (q *nativeCLIInputIterSource) checkOwnedConcreteOrigins(i *types.Interface) bool {
	p := q.cli
	for _, name := range p.Type.Scope().Names() {
		decl, _ := p.Type.Scope().Lookup(name).(*types.TypeName)
		if decl == nil {
			continue
		}
		t, _ := types.Unalias(decl.Type()).(*types.Named)
		if t == nil || t == q.carrier {
			continue
		}
		_, isInterface := t.Underlying().(*types.Interface)
		if !isInterface && (types.Implements(t, i) || types.Implements(types.NewPointer(t), i)) &&
			(q.ports[t].owner != t || types.Implements(t, i)) {
			return false
		}
	}
	records := map[*ast.CompositeLit]bool{}
	for _, s := range q.box {
		records[s.record] = true
	}
	for _, file := range p.Files {
		ps := parentNodes(file)
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.CompositeLit:
				row := p.Info.TypeOf(x)
				if row == nil {
					continue
				}
				t, _ := types.Unalias(row).(*types.Named)
				if t != nil && q.ports[t].owner == t && !records[x] {
					return false
				}
			case *ast.Ident:
				tn, _ := p.Info.Uses[x].(*types.TypeName)
				if tn == nil {
					continue
				}
				t, _ := types.Unalias(tn.Type()).(*types.Named)
				if t != nil && q.ports[t].owner == t && !nativeCLIInputOwnerTypeUse(ps, x, records) {
					return false
				}
			}
		}
	}
	return true
}

func nativeCLIInputOwnerTypeUse(parents map[ast.Node]ast.Node, id *ast.Ident,
	records map[*ast.CompositeLit]bool,
) bool {
	if lit, _ := parents[id].(*ast.CompositeLit); lit != nil {
		return records[lit] && ast.Unparen(lit.Type) == id
	}
	ptr, _ := parents[id].(*ast.StarExpr)
	if ptr == nil || ast.Unparen(ptr.X) != id {
		return false
	}
	fd, _ := parents[ptr].(*ast.Field)
	if fd == nil || ast.Unparen(fd.Type) != ptr {
		return false
	}
	fl, _ := parents[fd].(*ast.FieldList)
	d, _ := parents[fl].(*ast.FuncDecl)
	return fl != nil && d != nil && d.Recv == fl
}

// Keep this read-only conversion identity with the exact old handle.
// A separate same-owner provider must grant the real Close/Name bodies
// before any carrier is emitted, and Pull keeps its own selected plan.
func (q *nativeCLIInputIterSource) originalCoreUpcast(p *Package, expr ast.Expr,
	pull *ordinaryOwnedPullProtocol,
) bool {
	return q != nil && p == q.cli && expr != nil && ast.Unparen(expr) == ast.Unparen(q.offer.input.Args[0]) &&
		pull != nil && pull.iface == q.offer.core.bind.protocol && pull.pkgs[p] &&
		nativeCallAddressRef(p, expr, q.offer.iterator)
}
