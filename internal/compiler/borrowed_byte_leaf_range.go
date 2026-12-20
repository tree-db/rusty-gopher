package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type borrowedByteLeafRange struct {
	loop   *ast.RangeStmt
	source *types.Var
}

// Borrow an existing slice window only for an effect-free scalar leaf.
// Every other use of the slice, callback, mutable global or nonlocal branch
// retains the ordinary range lowering.
func (e Emitter) planBorrowedByteLeafRange(f *ast.FuncDecl, sig *types.Signature) *borrowedByteLeafRange {
	if !e.production() || e.genericName != "" || f.Body == nil || sig.Recv() != nil ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() == 0 {
		return nil
	}
	src := sig.Params().At(0)
	if e.slots[src] || !types.Identical(src.Type(), types.NewSlice(types.Typ[types.Byte])) {
		return nil
	}
	info := e.p.Info
	scalar := func(t types.Type) bool {
		if t == nil {
			return false
		}
		b, ok := types.Unalias(t).(*types.Basic)
		return ok && b.Info()&(types.IsInteger|types.IsBoolean) != 0
	}
	for i := 0; i < sig.Results().Len(); i++ {
		v := sig.Results().At(i)
		if v.Name() != "" || (!scalar(v.Type()) && !goError(v.Type())) {
			return nil
		}
	}
	var loop *ast.RangeStmt
	for _, stmt := range f.Body.List {
		if r, ok := stmt.(*ast.RangeStmt); ok {
			if loop != nil || r.Tok != token.DEFINE || r.Value == nil {
				return nil
			}
			loop = r
		}
	}
	if loop == nil {
		return nil
	}
	id, ok := ast.Unparen(loop.X).(*ast.Ident)
	if !ok || info.Uses[id] != src {
		return nil
	}
	localScalar := func(v *types.Var) bool {
		return v.Pkg() == e.p.Type && v.Parent() != nil && v.Parent() != e.p.Type.Scope() && !e.slots[v] && scalar(v.Type())
	}
	// The only package variables admitted are error sentinels initialized by
	// standard errors.New(constant); reading the error identity passes no slice
	// or user code to a callback.
	sentinel := func(v *types.Var) bool {
		if !goError(v.Type()) || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() {
			return false
		}
		for _, init := range info.InitOrder {
			if len(init.Lhs) != 1 || init.Lhs[0] != v {
				continue
			}
			call, ok := ast.Unparen(init.Rhs).(*ast.CallExpr)
			if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
				return false
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return false
			}
			fn, ok := info.Uses[sel.Sel].(*types.Func)
			k := info.Types[call.Args[0]].Value
			return ok && fn.Pkg() != nil && fn.Pkg().Path() == "errors" && fn.Name() == "New" && k != nil && k.Kind() == constant.String
		}
		return false
	}
	active := true
	reject := func() bool { active = false; return false }
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !active {
			return false
		}
		switch x := n.(type) {
		case nil, *ast.CommentGroup, *ast.Comment, *ast.BlockStmt, *ast.DeclStmt, *ast.ValueSpec, *ast.BasicLit, *ast.ParenExpr, *ast.BinaryExpr, *ast.IfStmt, *ast.ReturnStmt, *ast.EmptyStmt:
		case *ast.GenDecl:
			if x.Tok != token.VAR {
				return reject()
			}
		case *ast.RangeStmt:
			if x != loop {
				return reject()
			}
		case *ast.BranchStmt:
			if x.Label != nil || (x.Tok != token.BREAK && x.Tok != token.CONTINUE) {
				return reject()
			}
		case *ast.AssignStmt:
			for _, dst := range x.Lhs {
				target, ok := ast.Unparen(dst).(*ast.Ident)
				if !ok {
					return reject()
				}
				if target.Name == "_" {
					continue
				}
				v, ok := info.ObjectOf(target).(*types.Var)
				if !ok || !localScalar(v) {
					return reject()
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND || x.Op == token.ARROW {
				return reject()
			}
		case *ast.CallExpr:
			if len(x.Args) != 1 || x.Ellipsis.IsValid() || !info.Types[x.Fun].IsType() || !scalar(info.TypeOf(x)) {
				return reject()
			}
		case *ast.Ident:
			if x.Name == "_" || x == id || info.Uses[x] == types.Universe.Lookup("nil") {
				break
			}
			switch o := info.ObjectOf(x).(type) {
			case *types.Var:
				if !localScalar(o) && !sentinel(o) {
					return reject()
				}
			case *types.TypeName:
				if !scalar(o.Type()) {
					return reject()
				}
			case *types.Const:
				if !scalar(o.Type()) {
					return reject()
				}
			default:
				return reject()
			}
		default:
			return reject()
		}
		return true
	})
	if !active {
		return nil
	}
	return &borrowedByteLeafRange{loop, src}
}
