package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Shared physical syntax and type checks used by the held CLI iterator,
// name, capture, and exit-status owners. These helpers do not prepare or
// install any of the older control or renderer plans.

func nativeCallAddressDecl(p *Package, f *types.Func) *ast.FuncDecl {
	var result *ast.FuncDecl
	for _, source := range p.Files {
		for _, decl := range source.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && p.Info.Defs[d.Name] == f {
				if result != nil || d.Body == nil {
					return nil
				}
				result = d
			}
		}
	}
	return result
}

func nativeCallAddressReceiver(p *Package, d *ast.FuncDecl) *types.Var {
	if d == nil || d.Recv == nil || len(d.Recv.List) != 1 || len(d.Recv.List[0].Names) != 1 {
		return nil
	}
	r, _ := p.Info.Defs[d.Recv.List[0].Names[0]].(*types.Var)
	return r
}

func nativeCallAddressField(p *Package, n *ast.SelectorExpr, field *types.Var) bool {
	if n == nil || field == nil || !field.IsField() {
		return false
	}
	s := p.Info.Selections[n]
	return s != nil && s.Kind() == types.FieldVal && len(s.Index()) == 1 && s.Obj() == field
}

func nativeCallAddressRef(p *Package, x ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return v != nil && id != nil && p.Info.Uses[id] == v
}

func nativeCallAddressGetVar(p *Package, x ast.Expr, fresh bool) *types.Var {
	i, _ := ast.Unparen(x).(*ast.Ident)
	if i == nil {
		return nil
	}
	if fresh {
		v, _ := p.Info.Defs[i].(*types.Var)
		return v
	}
	v, _ := p.Info.Uses[i].(*types.Var)
	return v
}

func nativeCallAddressCall(p *Package, x ast.Expr, f *types.Func, argc int) (*ast.CallExpr, *ast.SelectorExpr) {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != argc {
		return nil, nil
	}
	sel, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	s := p.Info.Selections[sel]
	if sel == nil || s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 ||
		s.Obj() != f || !types.Identical(s.Recv(), f.Type().(*types.Signature).Recv().Type()) {
		return nil, nil
	}
	return c, sel
}

func nativeCallAddressInt(s types.Type) bool { return types.Identical(s, types.Typ[types.Int]) }

func nativeCallAddressPlainSmall(x ast.Expr, want string) bool {
	n, _ := ast.Unparen(x).(*ast.BasicLit)
	return n != nil && n.Kind == token.INT && n.Value == want
}

func nativeCallAddressSingleAssign(statement ast.Stmt, tok token.Token) *ast.AssignStmt {
	n, _ := statement.(*ast.AssignStmt)
	if n == nil || n.Tok != tok || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil
	}
	return n
}

func nativeCallAddressBuiltin(p *Package, x ast.Expr, name string, argc int) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != argc {
		return nil
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != types.Universe.Lookup(name) {
		return nil
	}
	return n
}

func nativeBuiltinIterReturn(stmt ast.Stmt, arity int) *ast.ReturnStmt {
	r, _ := stmt.(*ast.ReturnStmt)
	if r == nil || len(r.Results) != arity {
		return nil
	}
	return r
}

func nativeBuiltinIterUniversal(p *Package, e ast.Expr, name string) bool {
	id, _ := ast.Unparen(e).(*ast.Ident)
	return id != nil && p.Info.Uses[id] == types.Universe.Lookup(name)
}

func nativeLazyCodeCallbackSig(t types.Type, out types.Type) bool {
	if t == nil {
		return false
	}
	s, _ := types.Unalias(t).(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 0 {
		return false
	}
	if out == nil {
		return s.Results().Len() == 0
	}
	return s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), out)
}

func nativeCompilerDepthField(n *types.Named, field *types.Var) bool {
	return nativeParserStackField(n, field)
}

func nativeParserErrorInterface(t types.Type) bool {
	return t != nil && types.Identical(t, types.Universe.Lookup("error").Type())
}

func nativeParserDirectField(p *Package, x ast.Expr, field, receiver *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	return nativeCallAddressField(p, s, field) && nativeCallAddressRef(p, s.X, receiver)
}

func nativeParserSignature(s *types.Signature, params, results []types.Type) bool {
	if s == nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != len(params) || s.Results().Len() != len(results) {
		return false
	}
	for i, t := range params {
		if !types.Identical(s.Params().At(i).Type(), t) {
			return false
		}
	}
	for i, t := range results {
		if !types.Identical(s.Results().At(i).Type(), t) {
			return false
		}
	}
	return true
}
