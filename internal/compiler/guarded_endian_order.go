package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
)

// Recognize exactly the native, checked in-memory standard byte decodes.
// User methods, promoted methods, boxed interfaces and method values do
// not inherit these evaluation facts.
func (e Emitter) exactEndianReadWidth(n *ast.CallExpr) int64 {
	if !e.c.hasStandardAuditBinary || e.c.pkgs["encoding/binary"] != nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return 0
	}
	m, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return 0
	}
	q, ok := ast.Unparen(m.X).(*ast.SelectorExpr)
	if !ok || q.Sel.Name != "LittleEndian" && q.Sel.Name != "BigEndian" {
		return 0
	}
	v, ok := e.p.Info.Uses[q.Sel].(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg().Path() != "encoding/binary" || v.Pkg().Scope().Lookup(v.Name()) != v {
		return 0
	}
	selection := e.p.Info.Selections[m]
	if selection == nil || selection.Kind() != types.MethodVal || selection.Indirect() ||
		len(selection.Index()) != 1 || selection.Obj().Pkg() != v.Pkg() || !types.Identical(selection.Recv(), v.Type()) {
		return 0
	}
	s := selection.Obj().Type().(*types.Signature)
	if s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 || !goBytes(s.Params().At(0).Type()) {
		return 0
	}
	switch m.Sel.Name {
	case "Uint16":
		if types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint16]) {
			return 2
		}
	case "Uint32":
		if types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint32]) {
			return 4
		}
	case "Uint64":
		if types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint64]) {
			return 8
		}
	}
	return 0
}

// Certify fixed byte windows after observed bounds guards. Exact typed
// local slice headers may not be addressed or captured; passing their
// values and changing backing bytes do not change a header's length.
type endianPrefixProof struct {
	e       Emitter
	body    *ast.BlockStmt
	headers map[*types.Var]bool
	windows map[*ast.SliceExpr]bool
	calls   map[*ast.CallExpr]bool
}
type endianPrefixes map[*types.Var]int64

func (x endianPrefixes) fork() endianPrefixes {
	y := endianPrefixes{}
	for k, v := range x {
		y[k] = v
	}
	return y
}
func (p *endianPrefixProof) header(x ast.Expr) *types.Var {
	if x == nil {
		return nil
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := p.e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != p.e.p.Type || v.Parent() == nil || v.Parent() == p.e.p.Type.Scope() || !goBytes(v.Type()) {
		return nil
	}
	if _, seen := p.headers[v]; !seen {
		p.headers[v] = byteHeaderDoesNotEscape(p.e.p, p.body, v)
	}
	if !p.headers[v] {
		return nil
	}
	return v
}
func (p *endianPrefixProof) number(x ast.Expr) (int64, bool) {
	if x == nil {
		return 0, true
	}
	v := integerConstant(p.e.p, x)
	if v == nil {
		return 0, false
	}
	return constant.Int64Val(v)
}

// The absence of a fact is never a zero-length fact: an unrelated
// slice expression may slice a nil *[N]byte and therefore still trap,
// even if its resulting width would be zero.
func (p *endianPrefixProof) checkedPrefix(x ast.Expr, minima endianPrefixes) (int64, bool) {
	v := p.header(x)
	if v == nil {
		return 0, false
	}
	n, known := minima[v]
	return n, known && n > 0
}
func (p *endianPrefixProof) bounds(x ast.Expr, minima endianPrefixes) (int64, bool) {
	call, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok {
		return p.checkedPrefix(x, minima)
	}
	if call.Slice3 {
		return 0, false
	}
	available, checked := p.checkedPrefix(call.X, minima)
	if !checked {
		return 0, false
	}
	from, ok := p.number(call.Low)
	if !ok || from < 0 || from > available {
		return 0, false
	}
	to := available
	if call.High != nil {
		to, ok = p.number(call.High)
		if !ok || to < from || to > available {
			return 0, false
		}
	}
	p.windows[call] = true
	return to - from, true
}
func (p *endianPrefixProof) scan(x ast.Node, minima endianPrefixes) {
	if x == nil {
		return
	}
	ast.Inspect(x, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if expr, ok := n.(ast.Expr); ok && p.e.unevaluatedOrderExpr(expr) {
			return false
		}
		switch y := n.(type) {
		case *ast.CallExpr:
			if w := p.e.exactEndianReadWidth(y); w > 0 {
				if have, safe := p.bounds(y.Args[0], minima); safe && have >= w {
					p.calls[y] = true
				}
			}
		case *ast.SliceExpr:
			p.bounds(y, minima)
		}
		return true
	})
}
func (p *endianPrefixProof) guard(expr ast.Expr, truth bool, minima endianPrefixes) {
	cond, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok {
		return
	}
	if cond.Op == token.LAND && truth || cond.Op == token.LOR && !truth {
		p.guard(cond.X, truth, minima)
		p.guard(cond.Y, truth, minima)
		return
	}
	lenCall, ok := ast.Unparen(cond.X).(*ast.CallExpr)
	if !ok || len(lenCall.Args) != 1 || lenCall.Ellipsis.IsValid() {
		return
	}
	id, ok := ast.Unparen(lenCall.Fun).(*ast.Ident)
	if !ok || p.e.p.Info.Uses[id] != types.Universe.Lookup("len") {
		return
	}
	v := p.header(lenCall.Args[0])
	k, ok := p.number(cond.Y)
	if v == nil || !ok || k < 0 || k == math.MaxInt64 {
		return
	}
	switch {
	case cond.Op == token.GEQ && truth, cond.Op == token.LSS && !truth, cond.Op == token.EQL && truth, cond.Op == token.NEQ && !truth:
	case cond.Op == token.GTR && truth, cond.Op == token.LEQ && !truth:
		k++
	default:
		return
	}
	minima[v] = max(minima[v], k)
}
func (p *endianPrefixProof) eraseWrites(root ast.Node, minima endianPrefixes) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			for _, x := range s.Lhs {
				delete(minima, p.header(x))
			}
		case *ast.RangeStmt:
			delete(minima, p.header(s.Key))
			delete(minima, p.header(s.Value))
		}
		return true
	})
}

// Whether subsequent statements remain reachable along this path. Only
// simple sequential blocks are certified; loop/switch bodies invalidate
// rebindings without receiving any header-edge facts inside the body.
func (p *endianPrefixProof) stmt(raw ast.Stmt, minima endianPrefixes) (endianPrefixes, bool) {
	switch s := raw.(type) {
	case *ast.BlockStmt:
		for _, x := range s.List {
			out, normal := p.stmt(x, minima)
			minima = out
			if !normal {
				return minima, false
			}
		}
	case *ast.AssignStmt:
		p.scan(s, minima)
		p.eraseWrites(s, minima)
		if s.Tok == token.ASSIGN && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			id, ok := ast.Unparen(s.Lhs[0]).(*ast.Ident)
			idx, hasIndex := ast.Unparen(s.Rhs[0]).(*ast.IndexExpr)
			if ok && id.Name == "_" && hasIndex {
				v := p.header(idx.X)
				if k, literal := p.number(idx.Index); v != nil && literal && k >= 0 && k < math.MaxInt64 {
					minima[v] = max(minima[v], k+1)
				}
			}
		}
	case *ast.ReturnStmt:
		p.scan(s, minima)
		return minima, false
	case *ast.IfStmt:
		if s.Init != nil {
			minima, _ = p.stmt(s.Init, minima)
		}
		p.scan(s.Cond, minima)
		a, b := minima.fork(), minima.fork()
		p.guard(s.Cond, true, a)
		p.guard(s.Cond, false, b)
		a, normalA := p.stmt(s.Body, a)
		normalB := true
		if s.Else != nil {
			b, normalB = p.stmt(s.Else, b)
		}
		if !normalA {
			return b, normalB
		}
		if !normalB {
			return a, true
		}
		for k, v := range a {
			a[k] = min(v, b[k])
		}
		minima = a
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.LabeledStmt:
		p.eraseWrites(raw, minima)
	default:
		p.scan(raw, minima)
	}
	return minima, true
}
func (e *Emitter) planEndianPrefixProof(body *ast.BlockStmt) {
	if body == nil || !e.c.hasStandardAuditBinary || e.c.pkgs["encoding/binary"] != nil {
		return
	}
	direct, jump := false, false
	ast.Inspect(body, func(n ast.Node) bool {
		switch q := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			direct = direct || e.exactEndianReadWidth(q) > 0
		case *ast.BranchStmt:
			jump = jump || q.Tok == token.GOTO || q.Label != nil
		}
		return !jump
	})
	if !direct || jump {
		return
	}
	p := endianPrefixProof{*e, body, map[*types.Var]bool{}, map[*ast.SliceExpr]bool{}, map[*ast.CallExpr]bool{}}
	p.stmt(body, endianPrefixes{})
	if len(p.calls) != 0 {
		e.c.usesGuardedEndianOrder = true
		e.guardedEndianSlices = p.windows
		e.guardedEndianCalls = p.calls
	}
}
