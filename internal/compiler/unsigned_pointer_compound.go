package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const unsignedPointerCompoundFeature = "stable unsigned pointer-field compounds"

func unsignedFieldBits(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() >= types.Uint && b.Kind() <= types.Uint64
}

func lexicalUnsignedCompoundVar(p *Package, id *ast.Ident) *types.Var {
	v, ok := p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

// The only nonconstant RHS admitted here is one lexical scalar load, with
// at most one builtin unsigned conversion. No indexing, method/function calls,
// dereference, global/cross-operand reads, or writes can occur while staging it.
func simpleUnsignedCompoundRHS(p *Package, x ast.Expr, allowCast bool) bool {
	x = ast.Unparen(x)
	t := p.Info.Types[x]
	if t.Value != nil {
		return unsignedFieldBits(t.Type) || supportedUnsignedCompoundConstant(t.Type)
	}
	switch n := x.(type) {
	case *ast.Ident:
		return lexicalUnsignedCompoundVar(p, n) != nil && unsignedFieldBits(t.Type)
	case *ast.CallExpr:
		return allowCast && !n.Ellipsis.IsValid() && len(n.Args) == 1 &&
			p.Info.Types[n.Fun].IsType() && unsignedFieldBits(t.Type) &&
			simpleUnsignedCompoundRHS(p, n.Args[0], false)
	}
	return false
}

func supportedUnsignedCompoundConstant(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&types.IsInteger != 0 && b.Kind() != types.Uintptr
}

func unsignedPointerUpdate(p *Package, n *ast.AssignStmt) (*ast.SelectorExpr, *ast.Ident) {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil, nil
	}
	switch n.Tok {
	case token.SHL_ASSIGN, token.SHR_ASSIGN, token.OR_ASSIGN, token.AND_ASSIGN, token.XOR_ASSIGN, token.AND_NOT_ASSIGN:
	default:
		return nil, nil
	}
	field, ok := ast.Unparen(n.Lhs[0]).(*ast.SelectorExpr)
	if !ok || !unsignedFieldBits(p.Info.TypeOf(field)) {
		return nil, nil
	}
	s := p.Info.Selections[field]
	id, ok := ast.Unparen(field.X).(*ast.Ident)
	if !ok || s == nil || s.Kind() != types.FieldVal || !s.Indirect() || len(s.Index()) != 1 {
		return nil, nil
	}
	v := lexicalUnsignedCompoundVar(p, id)
	if v == nil {
		return nil, nil
	}
	ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
	if !ok {
		return nil, nil
	}
	rec, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || rec.Obj().Pkg() != p.Type || rec.Obj().Parent() != p.Type.Scope() ||
		rec.TypeParams().Len() != 0 || rec.TypeArgs().Len() != 0 {
		return nil, nil
	}
	if _, ok := rec.Underlying().(*types.Struct); !ok || !simpleUnsignedCompoundRHS(p, n.Rhs[0], true) {
		return nil, nil
	}
	return field, id
}

func (c *Compiler) collectUnsignedPointerCompounds() {
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.unsignedPointerCompoundOrder {
					return false
				}
				if a, ok := n.(*ast.AssignStmt); ok {
					field, _ := unsignedPointerUpdate(p, a)
					c.unsignedPointerCompoundOrder = field != nil
				}
				return !c.unsignedPointerCompoundOrder
			})
			if c.unsignedPointerCompoundOrder {
				return
			}
		}
	}
}

func (e Emitter) emitUnsignedPointerCompound(n *ast.AssignStmt, place, path string) string {
	if !e.c.unsignedPointerCompoundOrder || path == "" || e.typedRecover != nil {
		return ""
	}
	field, id := unsignedPointerUpdate(e.p, n)
	if field == nil || e.slotVar(id) != nil || e.ptrElem(e.p.Info.TypeOf(id)) == nil ||
		e.recursiveRecord(e.ptrElem(e.p.Info.TypeOf(id))) != nil {
		return ""
	}
	a := ast.Unparen(n.Rhs[0])
	if call, ok := a.(*ast.CallExpr); ok {
		a = ast.Unparen(call.Args[0])
	}
	if rhs, ok := a.(*ast.Ident); ok && e.slotVar(rhs) != nil {
		return ""
	}
	t := e.p.Info.TypeOf(field)
	dst := "_g_ptr_place" + path
	bound := "_g_ptr_rhs"
	var value, rhs string
	switch n.Tok {
	case token.SHL_ASSIGN, token.SHR_ASSIGN:
		rhs = e.shiftCountOperand(n.Rhs[0])
		value = scalarShiftWithCount(n.Tok, e.basic(t, n), dst, bound)
	default:
		rhs = e.eval(n.Rhs[0], t)
		op := n.Tok.String()[:1]
		if n.Tok == token.AND_NOT_ASSIGN {
			op = "& !"
		}
		value = dst + " " + op + " " + bound
	}
	// Stage the pointer and nontrapping RHS before any Rust borrow, and
	// operate on the original place only after Go's implicit nil check.
	return "{ let _g_ptr_target = " + place + "; let " + bound + " = " + rhs +
		"; _g_ptr_target.with_mut(|_g_ptr_place| { " + dst + " = " + value + "; }); }\n"
}
