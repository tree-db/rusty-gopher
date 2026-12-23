package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Same actual pointer receiver across the closed numbered iterator's
// Next, Name and Close. This is only the retained-iterator role, not a
// blanket lowering for inputIter, Iterable, or dynamic error.
type logicalDecoderIteratorRole struct {
	holder    *types.Named
	nameField *types.Var
	stopField *types.Var
	next      *types.Func
	name      *types.Func
	close     *types.Func
	end       *ast.IfStmt
	failed    *ast.IfStmt
}

func logicalEOF(info *types.Info, x ast.Expr) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || info.Selections[s] != nil {
		return false
	}
	binding, _ := logicalID(info, s.X, false).(*types.PkgName)
	v, _ := info.Uses[s.Sel].(*types.Var)
	return binding != nil && binding.Imported() != nil && binding.Imported().Path() == "io" &&
		v != nil && binding.Imported().Scope().Lookup("EOF") == v &&
		types.Identical(v.Type(), types.Universe.Lookup("error").Type())
}

func logicalNilStopReturn(info *types.Info, s ast.Stmt) bool {
	ret, _ := s.(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 || logicalID(info, ret.Results[0], false) != types.Universe.Lookup("nil") {
		return false
	}
	v, known := logicalBool(info, ret.Results[1])
	return known && !v
}

func logicalIteratorWrite(info *types.Info, s ast.Stmt, recv, field *types.Var) (*ast.SelectorExpr, ast.Expr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	dst, chosen := logicalSelector(info, a.Lhs[0], types.FieldVal, recv)
	if dst == nil || chosen.Obj() != field {
		return nil, nil
	}
	return dst, a.Rhs[0]
}

// The actual final Token error may leave a partially advanced reader/path.
// For the selected physical whole iterator a later Next cannot see that
// state after this method returns the original terminal error.
func planLogicalDecoderIteratorRole(p *Package, ticket *logicalDecoderFieldTicket) *logicalDecoderIteratorRole {
	if p == nil || p.Info == nil || p.Type == nil || ticket == nil || ticket.consumer == nil ||
		len(ticket.errorOutputs) != 1 || len(ticket.producers) != 2 {
		return nil
	}
	info := p.Info
	var owner *types.Named
	var nameField *types.Var
	nameUses := make(map[*ast.Ident]bool)
	for fn, ctor := range ticket.producers {
		if ctor == nil || ctor.record == nil || info.TypeOf(ctor.record) == nil {
			return nil
		}
		t, _ := types.Unalias(info.TypeOf(ctor.record)).(*types.Named)
		sig, _ := fn.Type().(*types.Signature)
		if t == nil || owner != nil && t != owner || sig == nil || sig.Params().Len() != 2 {
			return nil
		}
		var field *types.Var
		for _, e := range ctor.record.Elts {
			kv, _ := e.(*ast.KeyValueExpr)
			if kv != nil && logicalID(info, kv.Value, false) == sig.Params().At(1) {
				k, _ := logicalID(info, kv.Key, false).(*types.Var)
				if k == nil || !k.IsField() || !types.Identical(k.Type(), types.Typ[types.String]) || field != nil {
					return nil
				}
				field = k
				if id, ok := ast.Unparen(kv.Key).(*ast.Ident); ok {
					nameUses[id] = true
				}
			}
		}
		if field == nil || nameField != nil && nameField != field {
			return nil
		}
		owner, nameField = t, field
	}
	if owner == nil || nameField == nil || owner.Obj().Pkg() != p.Type {
		return nil
	}
	methods := types.NewMethodSet(types.NewPointer(owner))
	obj := func(label string) *types.Func {
		if x := methods.Lookup(nil, label); x != nil && x.Kind() == types.MethodVal && len(x.Index()) == 1 {
			if f, _ := x.Obj().(*types.Func); f != nil && f.Pkg() == p.Type {
				return f
			}
		}
		return nil
	}
	next, close, name := obj("Next"), obj("Close"), obj("Name")
	n, c, m := logicalDecl(p, next), logicalDecl(p, close), logicalDecl(p, name)
	if n == nil || c == nil || m == nil || n.Body == nil || c.Body == nil || m.Body == nil ||
		len(n.Body.List) < 4 || len(c.Body.List) != 2 || len(m.Body.List) != 1 {
		return nil
	}
	receiver := func(f *types.Func, results int) *types.Var {
		s, _ := f.Type().(*types.Signature)
		if s == nil || s.Recv() == nil || !logicalPtr(s.Recv().Type(), owner) ||
			s.Params().Len() != 0 || s.Results().Len() != results {
			return nil
		}
		return s.Recv()
	}
	nrecv, crecv, mrecv := receiver(next, 2), receiver(close, 1), receiver(name, 1)
	if nrecv == nil || crecv == nil || mrecv == nil {
		return nil
	}
	early, _ := n.Body.List[0].(*ast.IfStmt)
	pull, _ := n.Body.List[1].(*ast.AssignStmt)
	failed, _ := n.Body.List[2].(*ast.IfStmt)
	if early == nil || early.Init != nil || early.Else != nil || len(early.Body.List) != 1 ||
		!logicalNilStopReturn(info, early.Body.List[0]) ||
		pull == nil || pull.Tok != token.DEFINE || len(pull.Lhs) != 2 || len(pull.Rhs) != 1 ||
		logicalCall(pull.Rhs[0]) != ticket.consumer || failed == nil ||
		failed.Init != nil || failed.Else != nil || len(failed.Body.List) < 3 {
		return nil
	}
	guard, _ := ast.Unparen(early.Cond).(*ast.BinaryExpr)
	if guard == nil || guard.Op != token.NEQ || logicalID(info, guard.Y, false) != types.Universe.Lookup("nil") {
		return nil
	}
	stopRead, selected := logicalSelector(info, guard.X, types.FieldVal, nrecv)
	if stopRead == nil || !types.Identical(info.TypeOf(stopRead), types.Universe.Lookup("error").Type()) {
		return nil
	}
	stopField, _ := selected.Obj().(*types.Var)
	status, _ := logicalID(info, pull.Lhs[1], true).(*types.Var)
	if stopField == nil || stopField.Exported() || status == nil || !inputCursorNilCompare(info, failed.Cond, status, false) {
		return nil
	}
	eof, _ := failed.Body.List[0].(*ast.IfStmt)
	if eof == nil || eof.Init != nil || eof.Else != nil || len(eof.Body.List) != 2 ||
		!logicalNilStopReturn(info, eof.Body.List[1]) {
		return nil
	}
	test, _ := ast.Unparen(eof.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.EQL || logicalID(info, test.X, false) != status || !logicalEOF(info, test.Y) {
		return nil
	}
	storeEOF, eofValue := logicalIteratorWrite(info, eof.Body.List[0], nrecv, stopField)
	failure := ticket.errorOutputs[0]
	at := len(failed.Body.List) - 1
	if storeEOF == nil || logicalID(info, eofValue, false) != status ||
		failed.Body.List[at] != failure.ret || failed.Body.List[at-1] != failure.assign {
		return nil
	}
	storeErr, errValue := logicalIteratorWrite(info, failure.assign, nrecv, stopField)
	resultErr, sel := logicalSelector(info, failure.ret.Results[0], types.FieldVal, nrecv)
	if storeErr == nil || ast.Unparen(errValue) != failure.payload || resultErr == nil || sel.Obj() != stopField {
		return nil
	}
	closeStore, closeValue := logicalIteratorWrite(info, c.Body.List[0], crecv, stopField)
	closeRet, _ := c.Body.List[1].(*ast.ReturnStmt)
	if closeStore == nil || !logicalEOF(info, closeValue) || closeRet == nil || len(closeRet.Results) != 1 ||
		logicalID(info, closeRet.Results[0], false) != types.Universe.Lookup("nil") {
		return nil
	}
	nameRet, _ := m.Body.List[0].(*ast.ReturnStmt)
	if nameRet == nil || len(nameRet.Results) != 1 {
		return nil
	}
	nameRead, member := logicalSelector(info, nameRet.Results[0], types.FieldVal, mrecv)
	if nameRead == nil || member.Obj() != nameField {
		return nil
	}
	_, composed := logicalAddrRecord(failure.payload)
	if composed == nil || len(composed.Elts) != 4 {
		return nil
	}
	filename, named := logicalSelector(info, composed.Elts[0], types.FieldVal, nrecv)
	if filename == nil || named.Obj() != nameField {
		return nil
	}
	nameUses[nameRead.Sel], nameUses[filename.Sel] = true, true
	allowedStop := map[*ast.Ident]bool{
		stopRead.Sel: true, storeEOF.Sel: true, storeErr.Sel: true, resultErr.Sel: true, closeStore.Sel: true,
	}
	for id, used := range info.Uses {
		if (used == stopField && !allowedStop[id]) || (used == nameField && !nameUses[id]) {
			return nil
		}
	}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for node := range ast.Preorder(file) {
			switch x := node.(type) {
			case *ast.StarExpr:
				if !info.Types[x].IsType() && info.TypeOf(x) == owner {
					return nil // copies of a by-value iterator have different ownership
				}
			case *ast.Ident:
				switch info.Uses[x] {
				case nrecv, crecv, mrecv:
					host := fixtureOuter(x, parents)
					s, _ := parents[host].(*ast.SelectorExpr)
					if s == nil || s.X != host {
						return nil
					}
				case status:
					host := fixtureOuter(x, parents)
					switch use := parents[host].(type) {
					case *ast.UnaryExpr:
						if use.Op == token.AND {
							return nil
						}
					case *ast.AssignStmt:
						for _, operand := range use.Lhs {
							if operand == host {
								return nil
							}
						}
					}
					for n := parents[host]; n != nil; n = parents[n] {
						if _, capture := n.(*ast.FuncLit); capture {
							return nil
						}
					}
				}
			}
		}
	}
	return &logicalDecoderIteratorRole{holder: owner, nameField: nameField, stopField: stopField,
		next: next, name: name, close: close, end: eof, failed: failed}
}
