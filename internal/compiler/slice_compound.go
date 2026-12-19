package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func scalarSliceCompound(p *Package, n *ast.AssignStmt) *ast.IndexExpr {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil
	}
	switch n.Tok {
	case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN,
		token.SHL_ASSIGN, token.SHR_ASSIGN, token.AND_ASSIGN, token.OR_ASSIGN, token.XOR_ASSIGN, token.AND_NOT_ASSIGN:
	default:
		return nil
	}
	x, ok := ast.Unparen(n.Lhs[0]).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	t := p.Info.TypeOf(x.X)
	if t == nil {
		return nil
	}
	s, ok := types.Unalias(t).Underlying().(*types.Slice)
	if !ok {
		return nil
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	if !ok {
		return nil
	}
	if b.Info()&types.IsInteger != 0 {
		return x
	}
	if b.Kind() == types.Float64 {
		switch n.Tok {
		case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
			return x
		}
	}
	return nil
}

func (c *Compiler) collectSliceCompoundOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.sliceCompoundOrder {
					return false
				}
				// The emitter also lowers syntactically dead statements.
				if as, ok := n.(*ast.AssignStmt); ok && scalarSliceCompound(p, as) != nil {
					c.sliceCompoundOrder = true
					return false
				}
				return true
			})
			if c.sliceCompoundOrder {
				return
			}
		}
	}
}

func (e Emitter) directlyCalledOperand(x ast.Expr) bool {
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		lexical, _ := e.orderCallKind(call)
		return lexical
	}
	return false
}

// The pinned Go compiler can load a slice header or index rebound through
// an alias *after* an RHS call. Only snapshot a plain non-address-taken
// binding, or a value already returned by a lexically earlier call.
func (e Emitter) stableCompoundSliceHost(x ast.Expr) bool {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		v, ok := e.p.Info.ObjectOf(id).(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() &&
			e.slotVar(id) == nil && e.globalVar(id) == nil
	}
	return e.directlyCalledOperand(x)
}

func (e Emitter) emitSliceCompound(x *ast.IndexExpr, n *ast.AssignStmt) string {
	if !e.c.sliceCompoundOrder || e.sliceType(e.p.Info.TypeOf(x.X), x) == nil {
		e.reject(n, "compound slice store requires an already lowered slice")
	}
	rhs := n.Rhs[0]
	h, i, r := e.goOperandOrder(x.X), e.goOperandOrder(x.Index), e.goOperandOrder(rhs)
	if h.unorderedEffect || i.unorderedEffect || r.unorderedEffect || (r.call && r.freeTrap != nil) {
		e.reject(n, "compound slice store cannot interleave calls with free traps or unordered effects")
	}
	if h.trap != nil && (i.trap != nil || r.trap != nil) {
		e.reject(n, "compound slice receiver and another operand may independently trap")
	}
	e.checkSliceTrapOrder(n)
	e.checkSiblingTrapOrder([]ast.Expr{x.X, x.Index, rhs},
		"compound slice operands mix calls with potentially trapping expressions")
	if (i.call || r.call) && !e.stableCompoundSliceHost(x.X) {
		e.reject(x.X, "compound slice store needs a stable header across later calls")
	}
	if r.call && !e.quietStoreScalar(x.Index) && !e.directlyCalledOperand(x.Index) {
		e.reject(x.Index, "compound slice store needs a stable index across the RHS call")
	}
	e.c.usesSliceCompound = true
	itemType := e.p.Info.TypeOf(x)
	rustType := e.basic(itemType, n)
	host := e.borrowStoreHeader(x, rhs)
	if host == "" {
		host = e.eval(x.X, nil)
	}
	var value, right string
	const left, operand = "_g_cmp_left", "_g_cmp_value"
	switch n.Tok {
	case token.SHL_ASSIGN, token.SHR_ASSIGN:
		right = e.shiftCountOperand(rhs)
		value = scalarShiftWithCount(n.Tok, rustType, left, operand)
	default:
		right = e.eval(rhs, itemType)
		if goFloat64(itemType) {
			value = left + " " + n.Tok.String()[:1] + " " + operand
		} else if m := map[token.Token]string{
			token.ADD_ASSIGN: "wrapping_add", token.SUB_ASSIGN: "wrapping_sub", token.MUL_ASSIGN: "wrapping_mul",
			token.QUO_ASSIGN: "wrapping_div", token.REM_ASSIGN: "wrapping_rem",
		}[n.Tok]; m != "" {
			value = left + "." + m + "(" + operand + ")"
		} else {
			op := map[token.Token]string{
				token.AND_ASSIGN: "&", token.OR_ASSIGN: "|", token.XOR_ASSIGN: "^", token.AND_NOT_ASSIGN: "& !",
			}[n.Tok]
			value = left + " " + op + " " + operand
		}
	}
	out := "{ let _g_cmp_slice = " + host + "; let _g_cmp_raw = " + e.eval(x.Index, nil) + "; "
	if r.call {
		// Required RHS call arguments and the lexical call run before
		// checking destination bounds or loading its current value.
		out += "let _g_cmp_rhs = " + right + "; "
		right = "_g_cmp_rhs"
	}
	// A call-free RHS is evaluated after the bounds check, without
	// holding a mutable backing borrow (it can read a sibling element).
	return out + "_g_cmp_slice.compound_at(usize::try_from(_g_cmp_raw).expect(\"slice index out of range\"), || " +
		right + ", |" + left + ", " + operand + "| " + value + "); }\n"
}

const sliceCompoundRuntime = `
impl<T: Copy + Default> Slice<T> {
    pub(crate) fn compound_at<R>(&self, i: usize, rhs: impl FnOnce() -> R, op: impl FnOnce(T, R) -> T) {
        assert!(i < self.len, "slice index out of range");
        let right = rhs();
        let mut store = self.store.as_ref().expect("nonempty Go slice").borrow_mut();
        let item = &mut store[self.off + i];
        *item = op(*item, right);
    }
}
`
