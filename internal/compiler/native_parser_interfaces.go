package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type nativeParserCallSite struct {
	receiver ast.Expr
	method   *types.Func
	owner    *types.Named
}

type nativeParserInterfaces struct {
	p                           *Package
	lexerIface, parserIface     *types.Named
	lexer, parser               *types.Named
	lex1, dispatch, lexerEntry  *types.Func
	parseRoot                   *types.Func
	rootCall                    *ast.CallExpr
	rootOwner                   *types.Var
	calls                       map[*ast.CallExpr]nativeParserCallSite
	asserts                     map[*ast.TypeAssertExpr]bool
	symbolAddresses             []*ast.UnaryExpr
}

// Recognize two private, closed parser interfaces. There is exactly one
// real fresh lexer and parser owner for this selected generated program.
// The grammar, original data/error fields, labels, and semantic actions
// are not reconstructed or replaced.
func prepareNativeParserInterfaces(p *Package, parse, newLexer, parseEntry, newParser, parseMethod, lex1 *types.Func,
	lexerIface, parserIface *types.Named) *nativeParserInterfaces {
	if p == nil || p.Info == nil || p.Type == nil || lexerIface == nil || parserIface == nil ||
		lexerIface.Obj().Pkg() != p.Type || parserIface.Obj().Pkg() != p.Type ||
		lexerIface.Obj().Exported() || parserIface.Obj().Exported() || lexerIface == parserIface {
		return nil
	}
	for _, fn := range []*types.Func{parse, newLexer, parseEntry, newParser, parseMethod, lex1} {
		if fn == nil || fn.Pkg() != p.Type || logicalDecl(p, fn) == nil {
			return nil
		}
	}
	li, _ := lexerIface.Underlying().(*types.Interface)
	pi, _ := parserIface.Underlying().(*types.Interface)
	if li == nil || pi == nil || !li.IsMethodSet() || !pi.IsMethodSet() ||
		li.NumMethods() != 2 || pi.NumMethods() != 2 || li.NumEmbeddeds() != 0 || pi.NumEmbeddeds() != 0 {
		return nil
	}
	createLexer := logicalDecl(p, newLexer)
	createParser := logicalDecl(p, newParser)
	if createLexer.Body == nil || createParser.Body == nil || len(createLexer.Body.List) != 1 || len(createParser.Body.List) != 1 {
		return nil
	}
	lm := newLexer.Type().(*types.Signature)
	pm := newParser.Type().(*types.Signature)
	if lm.Recv() != nil || pm.Recv() != nil || lm.Variadic() || pm.Variadic() ||
		lm.Params().Len() != 1 || lm.Results().Len() != 1 || pm.Params().Len() != 0 || pm.Results().Len() != 1 ||
		!types.Identical(lm.Params().At(0).Type(), types.Typ[types.String]) || !types.Identical(pm.Results().At(0).Type(), parserIface) {
		return nil
	}
	lexer, la := nativeParserFreshPointer(p, createLexer.Body.List[0])
	parser, pa := nativeParserFreshPointer(p, createParser.Body.List[0])
	if lexer == nil || parser == nil || lexer == parser || !types.Identical(lm.Results().At(0).Type(), types.NewPointer(lexer)) ||
		!types.Implements(types.NewPointer(lexer), li) || !types.Implements(types.NewPointer(parser), pi) ||
		len(la.Elts) != 1 || len(pa.Elts) != 0 {
		return nil
	}
	kv, _ := la.Elts[0].(*ast.KeyValueExpr)
	if kv == nil || !nativeVMWireStackRef(p, kv.Value, lm.Params().At(0)) {
		return nil
	}
	q := &nativeParserInterfaces{
		p: p, lexerIface: lexerIface, parserIface: parserIface, lexer: lexer, parser: parser,
		lex1: lex1, dispatch: parseMethod, lexerEntry: parseEntry,
		calls: map[*ast.CallExpr]nativeParserCallSite{}, asserts: map[*ast.TypeAssertExpr]bool{},
	}
	root, result, first := q.root(parse, newLexer, parseEntry)
	in := q.entry(parseEntry, newParser)
	if root == nil || result == nil || first == nil || in == nil || !q.lexHelper(lex1) || !q.parseUse(parseMethod, lex1, result) {
		return nil
	}
	q.parseRoot, q.rootCall, q.rootOwner = parse, first, root
	// No input interface value can originate from another caller or
	// method value. newLexer itself has ordinary non-parser uses.
	fns := map[*types.Func]map[*ast.CallExpr]bool{
		parseEntry: {first: true}, newParser: {in: true}, lex1: {},
	}
	for _, addr := range q.symbolAddresses {
		if addr == nil {
			return nil
		}
	}
	d := logicalDecl(p, parseMethod)
	parents := parentNodes(d.Body)
	for _, addr := range q.symbolAddresses {
		call, _ := closedCallableParent(parents, addr).(*ast.CallExpr)
		if call == nil {
			return nil
		}
		fns[lex1][call] = true
	}
	usesLex, usesParser := 0, 0
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			id, _ := n.(*ast.Ident)
			if id == nil {
				continue
			}
			switch p.Info.Uses[id] {
			case lexerIface.Obj():
				usesLex++
			case parserIface.Obj():
				usesParser++
			default:
				if fn, _ := p.Info.Uses[id].(*types.Func); fns[fn] != nil {
					call, _ := closedCallableParent(parents, id).(*ast.CallExpr)
					if call == nil || !fns[fn][call] || ast.Unparen(call.Fun) != id {
						return nil
					}
				}
			}
		}
	}
	if usesLex != 4 || usesParser != 1 || len(q.symbolAddresses) != 2 || len(q.asserts) != 2 || len(q.calls) != 3 {
		return nil
	}
	return q
}

func nativeParserFreshPointer(p *Package, stmt ast.Stmt) (*types.Named, *ast.CompositeLit) {
	addr, _ := nativeVMWireStackReturn(stmt).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, nil
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil {
		return nil, nil
	}
	n, _ := p.Info.TypeOf(lit).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Exported() || n.TypeArgs().Len() != 0 ||
		!types.Identical(p.Info.TypeOf(addr), types.NewPointer(n)) {
		return nil, nil
	}
	return n, lit
}

func nativeParserDirectCall(p *Package, expr ast.Expr, exact *types.Func, argc int) *ast.CallExpr {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != argc {
		return nil
	}
	fn, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if fn == nil || p.Info.Uses[fn] != exact {
		return nil
	}
	return call
}

func (q *nativeParserInterfaces) root(parse, makeLexer, enter *types.Func) (*types.Var, *types.Var, *ast.CallExpr) {
	p := q.p
	d := logicalDecl(p, parse)
	sig := parse.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 3 || sig.Params().Len() != 1 ||
		sig.Results().Len() != 2 || !goError(sig.Results().At(1).Type()) {
		return nil, nil, nil
	}
	bind := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 1, 1)
	g, _ := d.Body.List[1].(*ast.IfStmt)
	r, _ := d.Body.List[2].(*ast.ReturnStmt)
	if bind == nil || g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 ||
		r == nil || len(r.Results) != 2 || !p.Info.Types[r.Results[1]].IsNil() {
		return nil, nil, nil
	}
	host := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	make := nativeParserDirectCall(p, bind.Rhs[0], makeLexer, 1)
	branch, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	reject, _ := g.Body.List[0].(*ast.ReturnStmt)
	if host == nil || !types.Identical(host.Type(), types.NewPointer(q.lexer)) || make == nil ||
		!nativeVMWireStackRef(p, make.Args[0], sig.Params().At(0)) || branch == nil ||
		branch.Op != token.GTR || !nativeVMEntryInt(p, branch.Y, 0) ||
		reject == nil || len(reject.Results) != 2 || !p.Info.Types[reject.Results[0]].IsNil() {
		return nil, nil, nil
	}
	c := nativeParserDirectCall(p, branch.X, enter, 1)
	result := nativeVMEntryDirectField(p, r.Results[0], host)
	err := nativeVMEntryDirectField(p, reject.Results[1], host)
	if c == nil || !nativeVMWireStackRef(p, c.Args[0], host) || result == nil || err == nil ||
		!types.Identical(result.Type(), sig.Results().At(0).Type()) || !goError(err.Type()) {
		return nil, nil, nil
	}
	rs, _ := ast.Unparen(r.Results[0]).(*ast.SelectorExpr)
	es, _ := ast.Unparen(reject.Results[1]).(*ast.SelectorExpr)
	if rs == nil || es == nil || !nativeParserFormalUses(p, d.Body, host, c.Args[0], rs.X, es.X) {
		return nil, nil, nil
	}
	return host, result, c
}

func nativeParserFormalUses(p *Package, body ast.Node, v *types.Var, sites ...ast.Expr) bool {
	approved := map[*ast.Ident]bool{}
	for _, use := range sites {
		id, _ := ast.Unparen(use).(*ast.Ident)
		if id == nil || approved[id] {
			return false
		}
		approved[id] = true
	}
	seen := 0
	for n := range ast.Preorder(body) {
		if id, _ := n.(*ast.Ident); id != nil && p.Info.Uses[id] == v {
			if !approved[id] {
				return false
			}
			seen++
		}
	}
	return seen == len(sites)
}

func (q *nativeParserInterfaces) entry(fn, makeParser *types.Func) *ast.CallExpr {
	p := q.p
	d := logicalDecl(p, fn)
	sig := fn.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 1 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), q.lexerIface) {
		return nil
	}
	c, _ := nativeVMWireStackReturn(d.Body.List[0]).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 || !nativeVMWireStackRef(p, c.Args[0], sig.Params().At(0)) {
		return nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || nativeParserMethodTarget(p, s, q.parserIface, q.parser) != q.dispatch ||
		!nativeParserFormalUses(p, d.Body, sig.Params().At(0), c.Args[0]) {
		return nil
	}
	made := nativeParserDirectCall(p, s.X, makeParser, 0)
	if made == nil {
		return nil
	}
	q.calls[c] = nativeParserCallSite{receiver: s.X, method: q.dispatch, owner: q.parser}
	return made
}

func nativeParserMethodTarget(p *Package, sel *ast.SelectorExpr, iface, owner *types.Named) *types.Func {
	s := p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || !types.Identical(s.Recv(), iface) {
		return nil
	}
	im, _ := s.Obj().(*types.Func)
	if im == nil {
		return nil
	}
	concrete := types.NewMethodSet(types.NewPointer(owner)).Lookup(im.Pkg(), im.Name())
	if concrete == nil || len(concrete.Index()) != 1 {
		return nil
	}
	f, _ := concrete.Obj().(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return nil
	}
	return f
}

func (q *nativeParserInterfaces) lexHelper(fn *types.Func) bool {
	p := q.p
	d := logicalDecl(p, fn)
	sig := fn.Type().(*types.Signature)
	if d == nil || d.Body == nil || sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), q.lexerIface) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return false
	}
	lex := sig.Params().At(0)
	parents := parentNodes(d.Body)
	seen := false
	for n := range ast.Preorder(d.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != lex {
			continue
		}
		sel, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
		if seen || sel == nil || ast.Unparen(sel.X) != id {
			return false
		}
		f := nativeParserMethodTarget(p, sel, q.lexerIface, q.lexer)
		call, _ := closedCallableParent(parents, sel).(*ast.CallExpr)
		if f == nil || call == nil || call.Ellipsis.IsValid() || ast.Unparen(call.Fun) != sel ||
			len(call.Args) != 1 || !nativeVMWireStackRef(p, call.Args[0], sig.Params().At(1)) {
			return false
		}
		prior, _ := closedCallableParent(parents, call).(ast.Stmt)
		set := nativeVMF64Assignment(prior, token.ASSIGN, 1, 1)
		if set == nil || ast.Unparen(set.Rhs[0]) != call ||
			!nativeVMWireStackRef(p, set.Lhs[0], sig.Results().At(0)) {
			return false
		}
		q.calls[call] = nativeParserCallSite{receiver: sel.X, method: f, owner: q.lexer}
		seen = true
	}
	return seen
}

func (q *nativeParserInterfaces) parseUse(fn, lex1 *types.Func, result *types.Var) bool {
	p := q.p
	d := logicalDecl(p, fn)
	sig := fn.Type().(*types.Signature)
	if d == nil || d.Body == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), types.NewPointer(q.parser)) ||
		sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), q.lexerIface) {
		return false
	}
	lval := lex1.Type().(*types.Signature).Params().At(1).Type()
	input := sig.Params().At(0)
	parents := parentNodes(d.Body)
	var symbol *types.Var
	var errorCall, writeResult, writeState bool
	for n := range ast.Preorder(d.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != input {
			continue
		}
		switch use := closedCallableParent(parents, id).(type) {
		case *ast.CallExpr:
			a, _ := ast.Unparen(use.Fun).(*ast.Ident)
			if a == nil || p.Info.Uses[a] != lex1 || use.Ellipsis.IsValid() ||
				len(use.Args) != 2 || ast.Unparen(use.Args[0]) != id {
				return false
			}
			ref, _ := ast.Unparen(use.Args[1]).(*ast.UnaryExpr)
			if ref == nil || ref.Op != token.AND || !types.Identical(p.Info.TypeOf(ref), lval) {
				return false
			}
			member := nativeVMEntryDirectField(p, ref.X, sig.Recv())
			if member == nil || symbol != nil && symbol != member {
				return false
			}
			symbol = member
			q.symbolAddresses = append(q.symbolAddresses, ref)
		case *ast.SelectorExpr:
			actual := nativeParserMethodTarget(p, use, q.lexerIface, q.lexer)
			call, _ := closedCallableParent(parents, use).(*ast.CallExpr)
			if errorCall || ast.Unparen(use.X) != id || actual == nil ||
				call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || ast.Unparen(call.Fun) != use {
				return false
			}
			a := actual.Type().(*types.Signature)
			if a.Params().Len() != 1 || !types.Identical(a.Params().At(0).Type(), types.Typ[types.String]) || a.Results().Len() != 0 {
				return false
			}
			errorCall = true
			q.calls[call] = nativeParserCallSite{receiver: use.X, method: actual, owner: q.lexer}
		case *ast.TypeAssertExpr:
			if ast.Unparen(use.X) != id || use.Type == nil ||
				!types.Identical(p.Info.TypeOf(use.Type), types.NewPointer(q.lexer)) {
				return false
			}
			field, _ := closedCallableParent(parents, use).(*ast.SelectorExpr)
			if field == nil || ast.Unparen(field.X) != use {
				return false
			}
			s := p.Info.Selections[field]
			stmt, _ := closedCallableParent(parents, field).(ast.Stmt)
			put := nativeVMF64Assignment(stmt, token.ASSIGN, 1, 1)
			if s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 || put == nil || ast.Unparen(put.Lhs[0]) != field {
				return false
			}
			f, _ := s.Obj().(*types.Var)
			if f == nil {
				return false
			}
			if f == result {
				if writeResult || !types.AssignableTo(p.Info.TypeOf(put.Rhs[0]), result.Type()) {
					return false
				}
				writeResult = true
			} else {
				v := p.Info.Types[put.Rhs[0]].Value
				if writeState || !types.Identical(f.Type(), types.Typ[types.Bool]) || v == nil ||
					v.Kind() != constant.Bool || !constant.BoolVal(v) {
					return false
				}
				writeState = true
			}
			q.asserts[use] = true
		default:
			return false
		}
	}
	return errorCall && writeResult && writeState && symbol != nil
}

type nativeParserInterfaceEmission struct {
	source *nativeParserInterfaces
	c      *Compiler
	init   *closedPackageInitPlan
}

// The dynamic parser semantic field is its own typed payload ABI. The
// live symbol address, parser state dispatch, and original lexer token
// effects must already be genuine before narrowing either interface.
func (q *nativeParserInterfaces) finish(c *Compiler, init *closedPackageInitPlan,
	ownsSymbols func(*Package, *types.Func, []*ast.UnaryExpr) bool,
	ownsParserControl func(*Package, *types.Func, *types.Func) bool) *nativeParserInterfaceEmission {
	if q == nil || c == nil || init == nil || ownsSymbols == nil || ownsParserControl == nil ||
		!ownsSymbols(q.p, q.lex1, q.symbolAddresses) || !ownsParserControl(q.p, q.lexerEntry, q.dispatch) {
		return nil
	}
	return &nativeParserInterfaceEmission{q, c, init}
}

func (q *nativeParserInterfaceEmission) active(e Emitter) bool {
	return q != nil && e.c == q.c && e.c.closedPackageInit == q.init && e.p == q.source.p &&
		!e.test && e.genericName == ""
}

func (q *nativeParserInterfaceEmission) valueType(e Emitter, t types.Type, site ast.Node) string {
	if !q.active(e) || t == nil {
		return ""
	}
	switch types.Unalias(t) {
	case q.source.lexerIface:
		return e.valueType(types.NewPointer(q.source.lexer), site)
	case q.source.parserIface:
		return e.valueType(types.NewPointer(q.source.parser), site)
	default:
		return ""
	}
}

func (q *nativeParserInterfaceEmission) typeDecl(e Emitter, s *ast.TypeSpec) string {
	if !q.active(e) || s == nil || s.Assign.IsValid() {
		return ""
	}
	t, _ := e.p.Info.Defs[s.Name].(*types.TypeName)
	if t == nil {
		return ""
	}
	ty := q.valueType(e, t.Type(), s)
	if ty == "" {
		return ""
	}
	return "#[allow(non_camel_case_types)]\npub type " + name(s.Name.Name) + " = " + ty + ";\n"
}

func (q *nativeParserInterfaceEmission) expr(e Emitter, x ast.Expr) string {
	if !q.active(e) {
		return ""
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.TypeAssertExpr:
		if q.source.asserts[n] {
			return e.eval(n.X, q.source.lexerIface)
		}
	case *ast.CallExpr:
		m := q.source.calls[n]
		if m.method == nil {
			return ""
		}
		sig := m.method.Type().(*types.Signature)
		args := make([]string, 0, len(n.Args)+1)
		args = append(args, e.eval(m.receiver, e.p.Info.TypeOf(m.receiver)))
		for i, a := range n.Args {
			args = append(args, e.eval(a, sig.Params().At(i).Type()))
		}
		e.c.usesPtr = true
		return e.receiverType(m.owner, n) + "::" + name(m.method.Name()) + "(" + strings.Join(args, ", ") + ")"
	}
	return ""
}
