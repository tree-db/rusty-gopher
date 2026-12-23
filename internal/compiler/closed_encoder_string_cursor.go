package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Prove a read-only byte string cursor with separately retained start.
// At loop entry 0 <= start <= cursor <= len(text); the condition gives
// cursor < len(text). The only increments are one or the exact width
// from DecodeRuneInString(text[cursor:]) under that same live cursor.
type encoderStringCursorProof struct {
	info                 *types.Info
	text, it, start      *types.Var
	sites                map[ast.Expr]bool
	valid                bool
}

type encoderCursorFlow struct {
	inLoop, strict, live bool
	width                *types.Var
}

func encoderStringLocal(info *types.Info, x ast.Expr, def bool) *types.Var {
	v, _ := previewID(info, x, def).(*types.Var)
	return v
}

func encoderZeroInt(info *types.Info, stmt ast.Stmt) *types.Var {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	v := encoderStringLocal(info, a.Lhs[0], true)
	k := info.Types[a.Rhs[0]].Value
	if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) ||
		k == nil || k.Kind() != constant.Int || constant.Sign(k) != 0 {
		return nil
	}
	return v
}

func encoderCursorGoString(info *types.Info, loop *ast.ForStmt, index *types.Var, f *types.Signature) *types.Var {
	if loop == nil || index == nil || loop.Post != nil || loop.Body == nil {
		return nil
	}
	test, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.LSS || encoderStringLocal(info, test.X, false) != index {
		return nil
	}
	limit := previewCall(test.Y)
	if !previewBuiltin(info, limit, "len", 1) {
		return nil
	}
	v := encoderStringLocal(info, limit.Args[0], false)
	if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) {
		return nil
	}
	for i := 0; i < f.Params().Len(); i++ {
		if f.Params().At(i) == v {
			return v
		}
	}
	return nil
}

func (p *encoderStringCursorProof) object(x ast.Expr) *types.Var {
	return encoderStringLocal(p.info, x, false)
}

func (p *encoderStringCursorProof) expression(x ast.Expr, flow encoderCursorFlow) {
	ast.Inspect(x, func(n ast.Node) bool {
		if !p.valid {
			return false
		}
		switch q := n.(type) {
		case *ast.FuncLit:
			p.valid = false
		case *ast.UnaryExpr:
			if q.Op == token.AND {
				v := p.object(q.X)
				if v == p.it || v == p.start || v == p.text || v != nil && v == flow.width {
					p.valid = false
				}
			}
		case *ast.IndexExpr:
			if p.object(q.X) == p.text && p.object(q.Index) == p.it && flow.inLoop && flow.strict {
				p.sites[q] = true
			}
		case *ast.SliceExpr:
			if p.object(q.X) != p.text || q.Slice3 || q.Max != nil {
				return p.valid
			}
			// Input is an immutable String. Bounds are checked against
			// the current frame's original objects, not their spelling.
			lo, hi := p.object(q.Low), p.object(q.High)
			if q.High == nil && (lo == p.start || lo == p.it && flow.inLoop) ||
				lo == p.start && hi == p.it && flow.inLoop {
				p.sites[q] = true
			}
		}
		return p.valid
	})
}

func (p *encoderStringCursorProof) defineWidth(a *ast.AssignStmt, flow encoderCursorFlow) *types.Var {
	if !flow.inLoop || !flow.strict || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil
	}
	n := previewCall(a.Rhs[0])
	if n == nil || len(n.Args) != 1 || exactEncoderForeignFunc(p.info, n, "unicode/utf8", "DecodeRuneInString") == nil {
		return nil
	}
	s, _ := ast.Unparen(n.Args[0]).(*ast.SliceExpr)
	if s == nil || s.Slice3 || s.High != nil || s.Max != nil || p.object(s.X) != p.text || p.object(s.Low) != p.it {
		return nil
	}
	width := encoderStringLocal(p.info, a.Lhs[1], true)
	if width == nil || !types.Identical(width.Type(), types.Typ[types.Int]) {
		return nil
	}
	return width
}

func joinEncoderCursor(a, b encoderCursorFlow) encoderCursorFlow {
	if !a.live {
		return b
	}
	if !b.live {
		return a
	}
	a.strict = a.strict && b.strict
	if a.width != b.width {
		a.width = nil
	}
	return a
}

func (p *encoderStringCursorProof) sequence(list []ast.Stmt, s encoderCursorFlow) encoderCursorFlow {
	for _, n := range list {
		if !s.live || !p.valid {
			break
		}
		s = p.statement(n, s)
	}
	return s
}

func (p *encoderStringCursorProof) statement(n ast.Stmt, s encoderCursorFlow) encoderCursorFlow {
	switch q := n.(type) {
	case *ast.EmptyStmt:
	case *ast.BlockStmt:
		return p.sequence(q.List, s)
	case *ast.ExprStmt:
		p.expression(q.X, s)
	case *ast.AssignStmt:
		for _, x := range q.Rhs {
			p.expression(x, s)
		}
		width := p.defineWidth(q, s)
		for _, x := range q.Lhs {
			p.expression(x, s)
			v := p.object(x)
			switch v {
			case p.text:
				p.valid = false
			case p.it:
				if !s.inLoop || !s.strict || s.width == nil || q.Tok != token.ADD_ASSIGN || len(q.Lhs) != 1 ||
					len(q.Rhs) != 1 || p.object(q.Rhs[0]) != s.width {
					p.valid = false
					break
				}
				s.strict, s.width = false, nil
			case p.start:
				if !s.inLoop || q.Tok != token.ASSIGN || len(q.Lhs) != 1 || len(q.Rhs) != 1 ||
					p.object(q.Rhs[0]) != p.it {
					p.valid = false
				}
			default:
				if v != nil && v == s.width {
					s.width = nil
				}
			}
		}
		if width != nil {
			s.width = width
		}
	case *ast.IncDecStmt:
		if v := p.object(q.X); v == p.it && q.Tok == token.INC && s.inLoop && s.strict {
			s.strict, s.width = false, nil
		} else {
			p.valid = false
		}
	case *ast.IfStmt:
		if q.Init != nil {
			s = p.statement(q.Init, s)
		}
		p.expression(q.Cond, s)
		yes, no := p.sequence(q.Body.List, s), s
		if q.Else != nil {
			no = p.statement(q.Else, s)
		}
		return joinEncoderCursor(yes, no)
	case *ast.SwitchStmt:
		if q.Init != nil || q.Body == nil {
			p.valid = false
			break
		}
		p.expression(q.Tag, s)
		haveDefault := false
		joined := encoderCursorFlow{inLoop: s.inLoop}
		for _, child := range q.Body.List {
			clause, _ := child.(*ast.CaseClause)
			if clause == nil {
				p.valid = false
				break
			}
			haveDefault = haveDefault || len(clause.List) == 0
			for _, x := range clause.List {
				p.expression(x, s)
			}
			joined = joinEncoderCursor(joined, p.sequence(clause.Body, s))
		}
		if !haveDefault {
			joined = joinEncoderCursor(joined, s)
		}
		return joined
	case *ast.BranchStmt:
		if q.Tok != token.CONTINUE || q.Label != nil || !s.inLoop {
			p.valid = false
		}
		s.live = false
	case *ast.ReturnStmt:
		for _, x := range q.Results {
			p.expression(x, s)
		}
		s.live = false
	case *ast.DeclStmt:
		// A lexical constant (e.g. a hex byte lookup table) cannot rebind
		// any role. Dynamic declarative initializers need other proof.
		if d, _ := q.Decl.(*ast.GenDecl); d == nil || d.Tok != token.CONST {
			p.valid = false
		}
	default:
		p.valid = false
	}
	return s
}

func encoderStringCursorWindows(p *Package, fn *types.Func, body *ast.BlockStmt) map[ast.Expr]bool {
	if p == nil || p.Info == nil || fn == nil || body == nil {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil {
		return nil
	}
	info := p.Info
	for n := range ast.Preorder(body) {
		switch q := n.(type) {
		case *ast.BranchStmt:
			if q.Tok == token.GOTO {
				return nil
			}
		case *ast.GoStmt, *ast.DeferStmt:
			return nil
		}
	}
	for i := 1; i < len(body.List); i++ {
		iter, _ := body.List[i].(*ast.ForStmt)
		if iter == nil {
			continue
		}
		start, cursor := encoderZeroInt(info, body.List[i-1]), encoderZeroInt(info, iter.Init)
		text := encoderCursorGoString(info, iter, cursor, sig)
		if start == nil || cursor == nil || text == nil || start == cursor {
			continue
		}
		c := &encoderStringCursorProof{info: info, text: text, it: cursor, start: start, sites: make(map[ast.Expr]bool), valid: true}
		// Source and cursors cannot have an alias introduced by preceding
		// code. The actual loop's start is fresh immediately before it.
		for _, prior := range body.List[:i-1] {
			ast.Inspect(prior, func(n ast.Node) bool {
				if x, _ := n.(*ast.UnaryExpr); x != nil && x.Op == token.AND && c.object(x.X) == text {
					c.valid = false
				}
				if lit, _ := n.(*ast.FuncLit); lit != nil {
					c.valid = false
				}
				return c.valid
			})
		}
		c.sequence(iter.Body.List, encoderCursorFlow{inLoop: true, strict: true, live: true})
		c.sequence(body.List[i+1:], encoderCursorFlow{live: true})
		if c.valid && len(c.sites) > 0 {
			return c.sites
		}
	}
	return nil
}
