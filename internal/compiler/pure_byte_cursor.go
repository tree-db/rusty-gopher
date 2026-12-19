package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A private byte cursor borrows its original window once. The only admitted
// header change drops a literal prefix; len and constant-offset byte reads
// inspect that suffix. All remaining values are scalar local integers/bools.
// No callback, writable alias, mutable global, capacity observation, or
// deferred action may run while the backing is borrowed.
type pureByteCursor struct {
	v    *types.Var
	expr map[ast.Expr]string
}

func (e Emitter) planPureByteCursor(f *ast.FuncDecl, s *types.Signature) *pureByteCursor {
	if e.test || e.genericName != "" || s.Recv() != nil || s.Params().Len() != 1 || s.Results().Len() != 1 || s.Results().At(0).Name() != "" || s.Variadic() {
		return nil
	}
	info := e.p.Info
	intBool := func(t types.Type) bool {
		b, ok := t.(*types.Basic)
		return ok && b.Info()&(types.IsInteger|types.IsBoolean) != 0
	}
	v := s.Params().At(0)
	if !types.Identical(v.Type(), types.NewSlice(types.Typ[types.Byte])) || e.slots[v] || !intBool(s.Results().At(0).Type()) {
		return nil
	}
	root := func(x ast.Expr) (*ast.Ident, bool) {
		id, ok := ast.Unparen(x).(*ast.Ident)
		return id, ok && info.Uses[id] == v
	}
	fixed := func(x ast.Expr) (string, bool) {
		if x == nil {
			return "", false
		}
		c := info.Types[x].Value
		if c == nil || c.Kind() != constant.Int {
			return "", false
		}
		n, ok := constant.Int64Val(c)
		return c.ExactString(), ok && n >= 0
	}
	isSuffix := func(x ast.Expr) bool {
		sv, ok := ast.Unparen(x).(*ast.SliceExpr)
		if !ok || sv.High != nil || sv.Max != nil || sv.Slice3 {
			return false
		}
		_, host := root(sv.X)
		n, valid := fixed(sv.Low)
		return host && valid && n != "0"
	}
	rebind := func(st ast.Stmt) bool {
		a, ok := st.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		_, ok = root(a.Lhs[0])
		return ok && isSuffix(a.Rhs[0])
	}
	allowed := map[*ast.Ident]bool{}
	plan := &pureByteCursor{v: v, expr: map[ast.Expr]string{}}
	loop, read, ok := false, false, true
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if !ok {
			return false
		}
		switch a := node.(type) {
		case nil:
			return true
		case *ast.BlockStmt, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.BasicLit, *ast.ParenExpr, *ast.BinaryExpr, *ast.IfStmt, *ast.SwitchStmt, *ast.CaseClause, *ast.BranchStmt, *ast.ReturnStmt, *ast.EmptyStmt:
		case *ast.ForStmt:
			loop = loop || rebind(a.Post)
		case *ast.AssignStmt:
			for _, x := range a.Lhs {
				id, ident := ast.Unparen(x).(*ast.Ident)
				if !ident {
					ok = false
					break
				}
				if _, host := root(x); host {
					if !rebind(a) {
						ok = false
						break
					}
					allowed[id] = true
				}
			}
		case *ast.IncDecStmt:
			_, ident := ast.Unparen(a.X).(*ast.Ident)
			_, host := root(a.X)
			ok = ident && !host
		case *ast.UnaryExpr:
			ok = a.Op != token.AND && a.Op != token.ARROW
		case *ast.CallExpr:
			if len(a.Args) != 1 || a.Ellipsis.IsValid() {
				ok = false
				break
			}
			fn, ident := ast.Unparen(a.Fun).(*ast.Ident)
			if !ident {
				ok = false
				break
			}
			if info.Uses[fn] == types.Universe.Lookup("len") {
				id, host := root(a.Args[0])
				if !host {
					ok = false
					break
				}
				allowed[id] = true
				plan.expr[a] = "(_g_byte_cursor.len() as i64)"
			} else if !info.Types[a.Fun].IsType() || !intBool(info.TypeOf(a)) {
				ok = false
			}
		case *ast.IndexExpr:
			id, host := root(a.X)
			idx, valid := fixed(a.Index)
			if !host || !valid {
				ok = false
				break
			}
			allowed[id] = true
			read = true
			plan.expr[a] = "(*_g_byte_cursor.get(" + idx + "usize).unwrap_or_else(|| panic!(\"slice index out of range\")))"
		case *ast.SliceExpr:
			id, host := root(a.X)
			if !host || !isSuffix(a) {
				ok = false
				break
			}
			allowed[id] = true
			n, _ := fixed(a.Low)
			plan.expr[a] = "_g_byte_cursor.get(" + n + "usize..).unwrap_or_else(|| panic!(\"slice bounds out of range\"))"
		case *ast.Ident:
			o := info.ObjectOf(a)
			switch varOrConst := o.(type) {
			case *types.Var:
				if varOrConst == v {
					if !allowed[a] {
						ok = false
					}
				} else if varOrConst.Name() == v.Name() || varOrConst.Pkg() == nil || varOrConst.Parent() == varOrConst.Pkg().Scope() || !intBool(varOrConst.Type()) {
					ok = false
				}
			case *types.Const:
				ok = intBool(varOrConst.Type())
			case *types.Builtin:
				ok = varOrConst == types.Universe.Lookup("len")
			case *types.TypeName:
				ok = intBool(varOrConst.Type())
			default:
				ok = false
			}
		default:
			ok = false
		}
		return ok
	})
	if !ok || !loop || !read {
		return nil
	}
	return plan
}
