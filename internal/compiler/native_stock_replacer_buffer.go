package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// This is only the shape of the same zero local bytes.Buffer and synchronous
// Replacer method use. Activation also requires the completed table, input
// length, startup and terminal-error proofs for the same original unit.
type nativeReplacerBufferSite struct {
	call     *ast.CallExpr
	method   *types.Func
	address  *ast.UnaryExpr
	buffer   *types.Var
	written  *types.Var
	failure  *types.Var
	readback *ast.CallExpr
	receiver ast.Expr
	input    ast.Expr
}

func prepareNativeReplacerBufferSite(p *Package, row *ast.RangeStmt, call *ast.CallExpr, stock, bytes *types.Package) *nativeReplacerBufferSite {
	if p == nil || p.Info == nil || row == nil || row.Body == nil || call == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 || stock == nil || stock.Path() != "strings" ||
		bytes == nil || bytes.Path() != "bytes" || row.Tok != token.DEFINE {
		return nil
	}
	replacer, _ := stock.Scope().Lookup("Replacer").(*types.TypeName)
	buffer, _ := bytes.Scope().Lookup("Buffer").(*types.TypeName)
	if replacer == nil || buffer == nil || replacer.IsAlias() || buffer.IsAlias() {
		return nil
	}
	receiver, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	address, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if receiver == nil || address == nil || address.Op != token.AND ||
		!types.Identical(p.Info.TypeOf(call.Args[1]), types.Typ[types.String]) {
		return nil
	}
	method := nativeReplacerExactMethod(p, receiver, stock, types.NewPointer(replacer.Type()), "WriteString")
	if method == nil {
		return nil
	}
	sig := method.Type().(*types.Signature)
	if sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	writer, _ := types.Unalias(sig.Params().At(0).Type()).(*types.Named)
	if writer == nil || writer.Obj().Pkg() == nil || writer.Obj().Pkg().Path() != "io" ||
		writer.Obj().Pkg().Scope().Lookup("Writer") != writer.Obj() {
		return nil
	}
	iface, _ := writer.Underlying().(*types.Interface)
	if iface == nil || !types.Implements(types.NewPointer(buffer.Type()), iface) {
		return nil
	}
	id, _ := ast.Unparen(address.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
		!types.Identical(v.Type(), buffer.Type()) {
		return nil
	}
	decl := -1
	write := -1
	seen := map[*ast.Ident]bool{id: true}
	var read *ast.CallExpr
	var written, failure *types.Var
	for i, s := range row.Body.List {
		switch x := s.(type) {
		case *ast.DeclStmt:
			g, _ := x.Decl.(*ast.GenDecl)
			if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			s, _ := g.Specs[0].(*ast.ValueSpec)
			if s != nil && len(s.Names) == 1 && p.Info.Defs[s.Names[0]] == v {
				if decl >= 0 || len(s.Values) != 0 || s.Type == nil {
					return nil
				}
				decl = i
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE || len(x.Rhs) != 1 {
				continue
			}
			n, _ := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
			if n == call && len(x.Lhs) == 2 {
				count, _ := ast.Unparen(x.Lhs[0]).(*ast.Ident)
				failureID, _ := ast.Unparen(x.Lhs[1]).(*ast.Ident)
				if write >= 0 || count == nil || count.Name == "_" ||
					failureID == nil || failureID.Name == "_" {
					return nil
				}
				written, _ = p.Info.Defs[count].(*types.Var)
				failure, _ = p.Info.Defs[failureID].(*types.Var)
				if written == nil || failure == nil ||
					!types.Identical(written.Type(), types.Typ[types.Int]) ||
					!types.Identical(failure.Type(), types.Universe.Lookup("error").Type()) {
					return nil
				}
				write = i
				continue
			}
			if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 0 {
				continue
			}
			sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if sel == nil {
				continue
			}
			r, _ := ast.Unparen(sel.X).(*ast.Ident)
			if r == nil || p.Info.Uses[r] != v {
				continue
			}
			m := nativeReplacerExactMethod(p, sel, bytes, types.NewPointer(buffer.Type()), "String")
			if m == nil || read != nil || write < 0 || write >= i ||
				m.Type().(*types.Signature).Params().Len() != 0 ||
				!types.Identical(p.Info.TypeOf(n), types.Typ[types.String]) {
				return nil
			}
			seen[r], read = true, n
		}
	}
	if decl < 0 || write <= decl || read == nil {
		return nil
	}
	for use, obj := range p.Info.Uses {
		if obj == v && !seen[use] {
			return nil
		}
	}
	return &nativeReplacerBufferSite{call, method, address, v, written, failure, read, receiver.X, call.Args[1]}
}

func nativeReplacerExactMethod(p *Package, s *ast.SelectorExpr, stock *types.Package, receiver *types.Pointer, name string) *types.Func {
	selectMethod := p.Info.Selections[s]
	m := types.NewMethodSet(receiver).Lookup(stock, name)
	if selectMethod == nil || selectMethod.Kind() != types.MethodVal || m == nil ||
		len(m.Index()) != 1 || len(selectMethod.Index()) != 1 || selectMethod.Obj() != m.Obj() ||
		!types.Identical(selectMethod.Recv(), receiver) && !types.Identical(selectMethod.Recv(), receiver.Elem()) {
		return nil
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != stock || f.Origin() != f {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), receiver) ||
		sig.Variadic() || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
		return nil
	}
	return f
}
