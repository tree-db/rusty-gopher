package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// This is the authentic lexical object-key read inside the ordinary VM
// index helper. It keeps the ordinary recursive value as the exact loaded
// map cell. It proves neither other numeric/array index arms nor permission
// to execute the command without the other owners.
type nativeWordStringIndex struct {
	pkg     *Package
	owner   *types.Func
	key     *types.Var
	object  *types.Var
	access  *ast.IndexExpr
	ret     *ast.ReturnStmt
	outer   *ast.TypeSwitchStmt
	inner   *ast.TypeSwitchStmt
}

func prepareNativeWordStringIndex(p *Package, f *types.Func) *nativeWordStringIndex {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || f.Pkg() != p.Type ||
		p.Type.Scope().Lookup(f.Name()) != f {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 3 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	for j := 0; j < sig.Params().Len(); j++ {
		if !exactRecursiveEmptyInterface(sig.Params().At(j).Type()) {
			return nil
		}
	}
	index, datum := sig.Params().At(2), sig.Params().At(1)
	var fn *ast.FuncDecl
	for _, filed := range p.Files {
		for _, raw := range filed.Decls {
			if decl, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[decl.Name] == f {
				if fn != nil {
					return nil
				}
				fn = decl
			}
		}
	}
	if fn == nil || fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	first, _ := fn.Body.List[0].(*ast.TypeSwitchStmt)
	if first == nil || first.Init != nil || first.Body == nil ||
		!nativeVMWireStackRef(p, nativeVMWordIndexSwitchInput(first), index) {
		return nil
	}
	outer := nativeWordUniqueIndexArm(p, first, types.Typ[types.String])
	if outer == nil || len(outer.Body) != 1 {
		return nil
	}
	key, _ := p.Info.Implicits[outer].(*types.Var)
	inner, _ := outer.Body[0].(*ast.TypeSwitchStmt)
	if key == nil || !types.Identical(key.Type(), types.Typ[types.String]) ||
		inner == nil || inner.Init != nil || inner.Body == nil ||
		!nativeVMWireStackRef(p, nativeVMWordIndexSwitchInput(inner), datum) {
		return nil
	}
	m := types.NewMap(types.Typ[types.String], types.NewInterfaceType(nil, nil).Complete())
	arm := nativeWordUniqueIndexArm(p, inner, m)
	if arm == nil || len(arm.Body) != 1 {
		return nil
	}
	ret, _ := arm.Body[0].(*ast.ReturnStmt)
	obj, _ := p.Info.Implicits[arm].(*types.Var)
	if obj == nil || !types.Identical(obj.Type(), m) || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	get, _ := ast.Unparen(ret.Results[0]).(*ast.IndexExpr)
	if get == nil || !nativeVMWireStackRef(p, get.X, obj) || !nativeVMWireStackRef(p, get.Index, key) ||
		!exactRecursiveEmptyInterface(p.Info.TypeOf(get)) {
		return nil
	}
	return &nativeWordStringIndex{
		pkg: p, owner: f, key: key, object: obj, access: get, ret: ret, outer: first, inner: inner,
	}
}

func nativeWordUniqueIndexArm(p *Package, s *ast.TypeSwitchStmt, wanted types.Type) *ast.CaseClause {
	var nominated *ast.CaseClause
	for _, stmt := range s.Body.List {
		arm, _ := stmt.(*ast.CaseClause)
		if arm == nil {
			return nil
		}
		for _, sign := range arm.List {
			if no, ok := ast.Unparen(sign).(*ast.Ident); ok && p.Info.Uses[no] == types.Universe.Lookup("nil") {
				continue
			}
			t := p.Info.Types[sign]
			if !t.IsType() || t.Type == nil {
				return nil
			}
			if face, ok := t.Type.Underlying().(*types.Interface); ok && types.Implements(wanted, face) {
				return nil // a competing dynamic case changes the actual dispatch
			}
			if types.Identical(t.Type, wanted) {
				if len(arm.List) != 1 || nominated != nil {
					return nil
				}
				nominated = arm
			}
		}
	}
	return nominated
}

// Binds the very same physical VM's direct call and normal assignment, not
// an argument count or reflection name alone. The actual caller still owns
// the opcode, its key payload, the stack and unchanged error guard.
func (q *nativeWordStringIndex) matchesVMCall(p *Package, call *ast.CallExpr, dst *ast.AssignStmt,
	value, key *types.Var) bool {
	if q == nil || q.pkg != p || call == nil || dst == nil || value == nil || key == nil ||
		dst.Tok != token.DEFINE || len(dst.Rhs) != 1 || ast.Unparen(dst.Rhs[0]) != call ||
		call.Ellipsis.IsValid() || len(call.Args) != 3 ||
		!nativeVMWireStackRef(p, call.Args[1], value) || !nativeVMWireStackRef(p, call.Args[2], key) {
		return false
	}
	blank, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return blank != nil && p.Info.Uses[blank] == types.Universe.Lookup("nil") &&
		id != nil && p.Info.Uses[id] == q.owner
}

func nativeVMWordIndexSwitchInput(s *ast.TypeSwitchStmt) ast.Expr {
	if s == nil {
		return nil
	}
	a := nativeVMF64Assignment(s.Assign, token.DEFINE, 1, 1)
	if a == nil {
		return nil
	}
	cast, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if cast == nil || cast.Type != nil {
		return nil
	}
	return cast.X
}

// This closed positive connects the original scalar Name optimization and
// its actual map arm. Declining it never removes the original other
// funcIndex2 cases or permits a map-only VM stub.
type nativeVMNamedIndexProjection struct {
	index  *nativeVMIndexResult
	key    *nativeWordIndexNameProducer
	object *nativeWordStringIndex
}

func prepareNativeVMNamedIndexProjection(index *nativeVMIndexResult, key *nativeWordIndexNameProducer,
	object *nativeWordStringIndex) *nativeVMNamedIndexProjection {
	if index == nil || index.words == nil || index.index == nil || index.arm == nil || len(index.arm.Body) != 7 ||
		key == nil || object == nil || key.pkg != index.words.pkg || object.pkg != key.pkg ||
		key.record == nil || key.nameRet == nil || key.emit == nil || len(index.arm.List) != 2 {
		return nil
	}
	p := key.pkg
	decl, _ := ast.Unparen(index.arm.List[0]).(*ast.Ident)
	if decl == nil || p.Info.Uses[decl] != key.operation {
		return nil
	}
	a := nativeVMF64Assignment(index.arm.Body[1], token.DEFINE, 2, 2)
	load := nativeVMF64Assignment(index.arm.Body[3], token.DEFINE, 1, 1)
	if a == nil || load == nil || ast.Unparen(a.Rhs[0]) != index.payload || ast.Unparen(a.Rhs[1]) != index.pop ||
		!object.matchesVMCall(p, index.index, load, ordinaryKeysDefined(p.Info, a.Lhs[1]), ordinaryKeysDefined(p.Info, a.Lhs[0])) {
		return nil
	}
	return &nativeVMNamedIndexProjection{index, key, object}
}

func (q *nativeVMNamedIndexProjection) owns(p *Package, producer *ast.ReturnStmt, record *ast.CompositeLit,
	index *ast.CallExpr, mapRead *ast.IndexExpr) bool {
	return q != nil && q.key.pkg == p && q.index.index == index && q.key.nameRet == producer &&
		q.key.record == record && q.object.access == mapRead
}
