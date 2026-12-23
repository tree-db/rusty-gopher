package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type nativeParserStack struct {
	parser  *nativeParserInterfaces
	symbols *nativeParserSymbols
	make    *types.Func
	stack   *types.Var
	state   *types.Var
	fixed   *ast.UnaryExpr
	cap     int64
	recv    *types.Var
	header  *types.Var
	view    *ast.SliceExpr
	grow    map[*ast.IfStmt]ast.Expr
	put     *ast.AssignStmt
	set     *ast.AssignStmt
	peek    map[*ast.SelectorExpr]*ast.IndexExpr
}

// The actual private [N]yySymType backing is exposed to the parser
// only by its one full slice view. The real factory initializes that
// backing once, and a later growth copies values then installs a new
// header. No copy of the receiver's fixed stack on entry.
func prepareNativeParserStack(parser *nativeParserInterfaces, symbols *nativeParserSymbols, makeParser *types.Func,
	field, state *types.Var) *nativeParserStack {
	if parser == nil || parser.p == nil || parser.p.Info == nil || symbols == nil || symbols.parser != parser ||
		symbols.record == nil || makeParser == nil || field == nil || state == nil ||
		!types.Identical(state.Type(), types.Typ[types.Int]) ||
		!nativeParserStackField(parser.parser, field) || !nativeParserStackField(symbols.record, state) {
		return nil
	}
	p := parser.p
	z, _ := types.Unalias(field.Type()).(*types.Array)
	if z == nil || z.Len() <= 0 || !types.Identical(z.Elem(), symbols.record) ||
		makeParser.Pkg() != p.Type || makeParser.Exported() {
		return nil
	}
	md, dd := logicalDecl(p, makeParser), logicalDecl(p, parser.dispatch)
	sig, _ := parser.dispatch.Type().(*types.Signature)
	if md == nil || md.Body == nil || len(md.Body.List) != 1 || dd == nil || dd.Body == nil ||
		sig == nil || sig.Recv() == nil {
		return nil
	}
	ptr, _ := nativeVMWireStackReturn(md.Body.List[0]).(*ast.UnaryExpr)
	rec, lit := nativeParserFreshPointer(p, md.Body.List[0])
	if ptr == nil || lit == nil || rec != parser.parser || len(lit.Elts) != 0 ||
		!nativeParserStackOnlyFactory(p, parser.parser, lit) {
		return nil
	}
	q := &nativeParserStack{parser: parser, symbols: symbols, make: makeParser, stack: field,
		state: state, fixed: ptr, cap: z.Len(), recv: sig.Recv(), grow: map[*ast.IfStmt]ast.Expr{},
		peek: map[*ast.SelectorExpr]*ast.IndexExpr{}}
	for _, n := range dd.Body.List {
		a := nativeVMF64Assignment(n, token.DEFINE, 1, 1)
		if a == nil {
			continue
		}
		s, _ := ast.Unparen(a.Rhs[0]).(*ast.SliceExpr)
		if s == nil || nativeVMEntryDirectField(p, s.X, q.recv) != q.stack {
			continue
		}
		if q.view != nil || s.Slice3 || s.Low != nil || s.High != nil || s.Max != nil {
			return nil
		}
		q.view, q.header = s, ordinaryKeysDefined(p.Info, a.Lhs[0])
	}
	if q.view == nil || q.header == nil || !types.Identical(q.header.Type(), types.NewSlice(symbols.record)) {
		return nil
	}
	physical, _ := ast.Unparen(q.view.X).(*ast.SelectorExpr)
	if physical == nil {
		return nil
	}
	for _, f := range p.Files {
		par := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil {
				continue
			}
			switch p.Info.Uses[id] {
			case q.stack:
				if id != physical.Sel {
					return nil
				}
			case q.state:
				s, _ := closedCallableParent(par, id).(*ast.SelectorExpr)
				if s == nil || s.Sel != id || ordinaryIteratorEnclosingDecl(par, s) != dd {
					return nil
				}
				index, _ := ast.Unparen(s.X).(*ast.IndexExpr)
				if index == nil || !nativeVMWireStackRef(p, index.X, q.header) ||
					!types.Identical(p.Info.TypeOf(index.Index), types.Typ[types.Int]) {
					return nil
				}
				a, _ := closedCallableParent(par, s).(*ast.AssignStmt)
				if a != nil && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 &&
					ast.Unparen(a.Lhs[0]) == s {
					if q.set != nil || ordinaryIteratorVariable(p.Info, a.Rhs[0]) == nil {
						return nil
					}
					q.set = a
				} else {
					q.peek[s] = index
				}
			}
		}
	}
	if q.set == nil || len(q.peek) == 0 || !q.checkStackHeader(dd) {
		return nil
	}
	return q
}

func nativeParserStackField(n *types.Named, v *types.Var) bool {
	if n == nil || v == nil || !v.IsField() || v.Embedded() {
		return false
	}
	st, _ := n.Underlying().(*types.Struct)
	if st == nil {
		return false
	}
	for i := 0; i < st.NumFields(); i++ {
		if st.Field(i) == v {
			return true
		}
	}
	return false
}

func nativeParserStackOnlyFactory(p *Package, n *types.Named, lit *ast.CompositeLit) bool {
	name, _ := ast.Unparen(lit.Type).(*ast.Ident)
	if name == nil || p.Info.Uses[name] != n.Obj() {
		return false
	}
	for _, f := range p.Files {
		par := parentNodes(f)
		for x := range ast.Preorder(f) {
			id, _ := x.(*ast.Ident)
			if id == nil || id == name || p.Info.Uses[id] != n.Obj() {
				continue
			}
			ptr, _ := closedCallableParent(par, id).(*ast.StarExpr)
			if ptr == nil {
				return false
			}
			field, _ := closedCallableParent(par, ptr).(*ast.Field)
			if field == nil {
				return false
			}
			list, _ := closedCallableParent(par, field).(*ast.FieldList)
			if list == nil {
				return false
			}
			decl, _ := closedCallableParent(par, list).(*ast.FuncDecl)
			if decl == nil || decl.Recv != list || len(list.List) != 1 || list.List[0] != field {
				return false
			}
		}
	}
	return true
}

func (q *nativeParserStack) checkStackHeader(d *ast.FuncDecl) bool {
	p := q.parser.p
	par := parentNodes(d.Body)
	for n := range ast.Preorder(d.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != q.header {
			continue
		}
		switch use := closedCallableParent(par, id).(type) {
		case *ast.SliceExpr:
			// Original grammar's yyDollar windows retain the same
			// backing and Go bounds instead of copying symbols.
			if ast.Unparen(use.X) != id || use.Slice3 {
				return false
			}
		case *ast.IndexExpr:
			if ast.Unparen(use.X) != id {
				return false
			}
			a, _ := closedCallableParent(par, use).(*ast.AssignStmt)
			if a != nil && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 &&
				ast.Unparen(a.Lhs[0]) == use {
				if q.put != nil || ordinaryIteratorVariable(p.Info, a.Rhs[0]) == nil {
					return false
				}
				q.put = a
			}
		case *ast.CallExpr:
			if nativeCLIArgBuiltin(p, use, "len", 1) != nil && ast.Unparen(use.Args[0]) == id ||
				nativeCLIArgBuiltin(p, use, "copy", 2) != nil && ast.Unparen(use.Args[1]) == id {
				continue
			}
			return false
		case *ast.AssignStmt:
			if use.Tok != token.ASSIGN || len(use.Lhs) != 1 || len(use.Rhs) != 1 ||
				ast.Unparen(use.Lhs[0]) != id {
				return false
			}
			block, _ := closedCallableParent(par, use).(*ast.BlockStmt)
			if block == nil || len(block.List) != 3 || block.List[2] != use {
				return false
			}
			guard, _ := closedCallableParent(par, block).(*ast.IfStmt)
			if guard == nil || guard.Init != nil || guard.Else != nil || guard.Body != block ||
				!q.checkGrow(guard, use) {
				return false
			}
		default:
			return false
		}
	}
	if len(q.grow) != 2 || q.put == nil {
		return false
	}
	// The yys store follows the original yyVAL copy, at the same
	// lexical stack position without a call or header change.
	block, _ := closedCallableParent(par, q.put).(*ast.BlockStmt)
	if block == nil || block != closedCallableParent(par, q.set) {
		return false
	}
	adjacent := false
	for j, n := range block.List {
		if n == q.put && j+1 < len(block.List) && block.List[j+1] == q.set {
			adjacent = true
		}
	}
	if !adjacent {
		return false
	}
	m, _ := ast.Unparen(q.put.Lhs[0]).(*ast.IndexExpr)
	s := ast.Unparen(q.set.Lhs[0]).(*ast.SelectorExpr)
	n := ast.Unparen(s.X).(*ast.IndexExpr)
	i, j := ordinaryIteratorVariable(p.Info, m.Index), ordinaryIteratorVariable(p.Info, n.Index)
	return i != nil && i == j
}

func (q *nativeParserStack) checkGrow(g *ast.IfStmt, put *ast.AssignStmt) bool {
	p := q.parser.p
	d := nativeVMF64Assignment(g.Body.List[0], token.DEFINE, 1, 1)
	copyStmt, _ := g.Body.List[1].(*ast.ExprStmt)
	if d == nil || copyStmt == nil {
		return false
	}
	v := ordinaryKeysDefined(p.Info, d.Lhs[0])
	make := nativeCLIArgBuiltin(p, d.Rhs[0], "make", 2)
	copy := nativeCLIArgBuiltin(p, copyStmt.X, "copy", 2)
	cond, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if v == nil || make == nil || copy == nil || cond == nil || cond.Op != token.GEQ ||
		!types.Identical(v.Type(), q.header.Type()) || !types.Identical(p.Info.TypeOf(make.Args[0]), v.Type()) ||
		!nativeVMWireStackRef(p, copy.Args[0], v) || !nativeVMWireStackRef(p, copy.Args[1], q.header) ||
		!nativeVMWireStackRef(p, put.Rhs[0], v) {
		return false
	}
	lenCmp := nativeCLIArgBuiltin(p, cond.Y, "len", 1)
	next, _ := ast.Unparen(make.Args[1]).(*ast.BinaryExpr)
	if lenCmp == nil || !nativeVMWireStackRef(p, lenCmp.Args[0], q.header) ||
		next == nil || next.Op != token.MUL || !nativeVMEntryInt(p, next.Y, 2) {
		return false
	}
	old := nativeCLIArgBuiltin(p, next.X, "len", 1)
	if old == nil || !nativeVMWireStackRef(p, old.Args[0], q.header) {
		return false
	}
	q.grow[g] = make.Args[1]
	return true
}

type nativeParserStackReady struct {
	source  *nativeParserStack
	parser  *nativeParserInterfaceEmission
	symbols *nativeParserSymbolEmission
	cfg     *nativeParserCFGReady
}

// Use the *same* selected parser instance. In particular a different
// package/factory may not change a Go fixed array into a shared header.
// The original graph's single owner/no-reentry is required here.
func (q *nativeParserStack) finish(parser *nativeParserInterfaceEmission, sym *nativeParserSymbolEmission,
	cfg *nativeParserCFGReady, ownsAllocation func(*Package, *types.Func, *ast.UnaryExpr, *types.Var) bool,
) *nativeParserStackReady {
	if q == nil || parser == nil || parser.source != q.parser || sym == nil || sym.parser != parser ||
		sym.q != q.symbols || cfg == nil || cfg.parser != parser || ownsAllocation == nil ||
		!ownsAllocation(q.parser.p, q.make, q.fixed, q.stack) {
		return nil
	}
	return &nativeParserStackReady{q, parser, sym, cfg}
}

func (q *nativeParserStackReady) field(e Emitter, d *ast.Field) string {
	if q == nil || !q.parser.active(e) || d == nil || len(d.Names) != 1 ||
		e.p.Info.Defs[d.Names[0]] != q.source.stack {
		return ""
	}
	e.c.usesSlice = true
	return "crate::go_slice::Slice<" + e.valueType(q.source.symbols.record, d) + ">"
}

func (q *nativeParserStackReady) expr(e Emitter, x ast.Expr) string {
	if q == nil || !q.parser.active(e) {
		return ""
	}
	s := q.source
	switch n := ast.Unparen(x); n {
	case s.fixed:
		e.c.usesSlice, e.c.usesPtr = true, true
		host := e.valueType(s.parser.parser, n)
		return "crate::go_ptr::Ptr::new(" + host + " { " + name(s.stack.Name()) +
			": crate::go_slice::Slice::make(" + fmt.Sprint(s.cap) + "_usize, None), ..Default::default() })"
	case s.view:
		if e.slots[s.recv] {
			return ""
		}
		e.c.usesSlice, e.c.usesPtr = true, true
		return e.object(s.recv, s.recv.Name()) + ".with(|p| p." + name(s.stack.Name()) + ".clone())"
	}
	if sel, _ := ast.Unparen(x).(*ast.SelectorExpr); sel != nil {
		if index := s.peek[sel]; index != nil {
			at := e.eval(index.Index, types.Typ[types.Int])
			return e.object(s.header, s.header.Name()) + ".get(usize::try_from(" + at +
				").expect(\"slice index out of range\"))." + name(s.state.Name())
		}
	}
	return ""
}

func (q *nativeParserStackReady) stmt(e Emitter, n ast.Stmt) string {
	if q == nil || !q.parser.active(e) || e.slots[q.source.header] {
		return ""
	}
	s := q.source
	h := e.object(s.header, s.header.Name())
	switch a := n.(type) {
	case *ast.IfStmt:
		if sz := s.grow[a]; sz != nil {
			return "if " + e.eval(a.Cond, types.Typ[types.Bool]) +
				" { let _g_stack_next = crate::go_slice::Slice::make(usize::try_from(" +
				e.eval(sz, types.Typ[types.Int]) + ").expect(\"slice length out of range\"), None); " +
				"let _ = _g_stack_next.copy_from(" + h + ".clone()); " + h + " = _g_stack_next; }\n"
		}
	case *ast.AssignStmt:
		switch a {
		case s.put:
			i := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
			at := e.eval(i.Index, types.Typ[types.Int])
			value := e.eval(a.Rhs[0], s.symbols.record)
			return "{ let _g_at = " + at + "; let _g_symbol = " + value +
				"; " + h + ".set(usize::try_from(_g_at).expect(\"slice index out of range\"), _g_symbol); }\n"
		case s.set:
			f := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
			i := ast.Unparen(f.X).(*ast.IndexExpr)
			at := e.eval(i.Index, types.Typ[types.Int])
			state := e.eval(a.Rhs[0], types.Typ[types.Int])
			return "{ let _g_when = " + at + "; let _g_state = " + state +
				"; let _g_at = usize::try_from(_g_when).expect(\"slice index out of range\"); " +
				"let mut _g_symbol = " + h + ".get(_g_at); _g_symbol." + name(s.state.Name()) +
				" = _g_state; " + h + ".set(_g_at, _g_symbol); }\n"
		}
	}
	return ""
}
