package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Admit a closed byte pipeline, not a function name. It can keep/view an
// incoming slice or allocate a new one, but never mutates caller storage.
// In particular local rebinding is not a write to a slice's backing bytes.
func (e Emitter) readOnlyBytePipeline(p *Package, decl *ast.FuncDecl, fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 1 ||
		!goBytes(sig.Results().At(0).Type()) || len(decl.Body.List) == 0 || e.c.pkgs["bytes"] != nil {
		return false
	}
	info := p.Info
	locals := map[*types.Var]bool{}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if !goBytes(v.Type()) {
			return false
		}
		locals[v] = true
	}

	var expr func(ast.Expr) bool
	expr = func(x ast.Expr) bool {
		switch n := ast.Unparen(x).(type) {
		case *ast.Ident:
			o := info.ObjectOf(n)
			if o == types.Universe.Lookup("nil") {
				return true
			}
			v, ok := o.(*types.Var)
			return ok && locals[v]
		case *ast.CompositeLit:
			if !goBytes(info.TypeOf(n)) {
				return false
			}
			for _, a := range n.Elts {
				v := info.Types[a].Value
				if v == nil || v.Kind() != constant.Int {
					return false
				}
			}
			return true
		case *ast.CallExpr:
			if n.Ellipsis.IsValid() {
				return false
			}
			if info.Types[n.Fun].IsType() {
				if !goBytes(info.TypeOf(n)) || len(n.Args) != 1 {
					return false
				}
				v := info.Types[n.Args[0]].Value
				return v != nil && v.Kind() == constant.String
			}
			s, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if !ok {
				return false
			}
			pkgID, ok := ast.Unparen(s.X).(*ast.Ident)
			if !ok {
				return false
			}
			pkg, ok := info.ObjectOf(pkgID).(*types.PkgName)
			callee, fnOK := info.ObjectOf(s.Sel).(*types.Func)
			if !ok || !fnOK || pkg.Imported() != callee.Pkg() || pkg.Imported().Path() != "bytes" {
				return false
			}
			switch callee.Name() {
			case "ReplaceAll", "TrimSuffix":
			default:
				return false
			}
			for _, a := range n.Args {
				if !expr(a) {
					return false
				}
			}
			return true
		}
		return false
	}
	for i, stmt := range decl.Body.List {
		switch n := stmt.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE && n.Tok != token.ASSIGN || len(n.Lhs) != 1 || len(n.Rhs) != 1 || !expr(n.Rhs[0]) {
				return false
			}
			id, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
			if !ok {
				return false // field, index, and pointer writes are never local header rebindings
			}
			if n.Tok == token.DEFINE {
				v, ok := info.Defs[id].(*types.Var)
				if !ok || !goBytes(v.Type()) {
					return false
				}
				locals[v] = true
			} else {
				v, ok := info.Uses[id].(*types.Var)
				if !ok || !locals[v] {
					return false
				}
			}
		case *ast.ReturnStmt:
			return i == len(decl.Body.List)-1 && len(n.Results) == 1 && expr(n.Results[0])
		default:
			return false
		}
	}
	return false
}
