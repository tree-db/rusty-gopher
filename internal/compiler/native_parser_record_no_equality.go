package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The parser's private symbol and fixed-stack record are Go-comparable
// types but the grammar payload is a native closed sum, not an ordinary
// Go equality carrier. Omit only these two unused Rust derives after a
// positive, typed census of the entire same loaded package. In particular
// do not infer unused equality merely from the two type declarations.
type nativeParserRecordNoEquality struct {
	p              *Package
	symbol, owner  *types.Named
	carrier        *types.Named
	parser         *nativeParserInterfaces
	stack          *nativeParserStack
	lexerMethod    *types.Func
}

func prepareNativeParserRecordNoEquality(parser *nativeParserInterfaceEmission,
	symbols *nativeParserSymbolEmission, stack *nativeParserStackReady,
	lexer *nativeLexerTokenDeferReady) *nativeParserRecordNoEquality {
	if parser == nil || parser.source == nil || parser.source.p == nil ||
		symbols == nil || symbols.parser != parser || symbols.q == nil ||
		stack == nil || stack.parser != parser || stack.symbols != symbols || stack.source == nil ||
		stack.source.symbols != symbols.q || stack.source.parser != parser.source ||
		lexer == nil || lexer.parser != parser || lexer.plan == nil || lexer.plan.method == nil {
		return nil
	}
	p := parser.source.p
	q := &nativeParserRecordNoEquality{p: p, parser: parser.source, stack: stack.source,
		symbol: symbols.q.record, owner: parser.source.parser, carrier: parser.source.parserIface,
		lexerMethod: lexer.plan.method}
	if p.Info == nil || p.Type == nil || q.symbol == nil || q.owner == nil || q.carrier == nil ||
		q.symbol == q.owner || q.stack.stack == nil || q.stack.fixed == nil || q.stack.make == nil {
		return nil
	}
	for _, n := range []*types.Named{q.symbol, q.owner, q.carrier} {
		if n.Obj().Pkg() != p.Type || n.Obj().Exported() || n.Obj().Parent() != p.Type.Scope() ||
			n.TypeParams().Len() != 0 {
			return nil
		}
	}
	if !types.Comparable(q.symbol) || !types.Comparable(q.owner) ||
		!types.Identical(p.Info.TypeOf(q.stack.fixed), types.NewPointer(q.owner)) {
		return nil
	}

	// Only these exact private record names, their private interface,
	// and the original fixed header may appear in other type shapes.
	// No containing named record or alias gets a silently weakened Eq.
	memo := map[types.Type]bool{}
	touches := func(t types.Type) bool {
		if t == nil {
			return false
		}
		if b, ok := memo[t]; ok {
			return b
		}
		b := q.touches(t, map[types.Type]bool{})
		memo[t] = b
		return b
	}
	for _, name := range p.Type.Scope().Names() {
		obj := p.Type.Scope().Lookup(name)
		switch n := obj.(type) {
		case *types.TypeName:
			if n != q.symbol.Obj() && n != q.owner.Obj() && n != q.carrier.Obj() && touches(n.Type()) {
				return nil
			}
		case *types.Var:
			if n.Exported() && touches(n.Type()) {
				return nil
			}
		}
	}
	for _, entry := range p.Info.Instances {
		for i := 0; i < entry.TypeArgs.Len(); i++ {
			if touches(entry.TypeArgs.At(i)) {
				return nil // no unknown generic equality/representation observer
			}
		}
	}

	used, birth := 0, 0
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			if d, _ := n.(*ast.FuncDecl); d != nil {
				if f, _ := p.Info.Defs[d.Name].(*types.Func); f != nil && f.Exported() {
					sig := f.Type().(*types.Signature)
					// A selected public signature cannot leak the record.
					// The original Lex method is on the authenticated
					// private lexer, reached by its closed interface.
					if (touches(sig.Params()) || touches(sig.Results())) &&
						(f != q.lexerMethod || sig.Recv() == nil ||
							!types.Identical(sig.Recv().Type(), types.NewPointer(q.parser.lexer))) {
						return nil
					}
				}
			}
			if m, _ := n.(*ast.MapType); m != nil && touches(p.Info.TypeOf(m.Key)) {
				return nil
			}
			expr, _ := n.(ast.Expr)
			if expr == nil {
				continue
			}
			tv, ok := p.Info.Types[expr]
			if !ok || !tv.IsValue() || !touches(tv.Type) {
				continue
			}
			if id, _ := expr.(*ast.Ident); id != nil {
				// Declaration and selected-member identifiers are not
				// independent evaluated operands of their own.
				if sel, _ := parents[id].(*ast.SelectorExpr); sel != nil && sel.Sel == id {
					continue
				}
				if p.Info.Defs[id] != nil {
					continue
				}
			}
			if !q.allowedType(tv.Type) {
				return nil
			}
			if _, nested := parents[expr].(*ast.ParenExpr); nested {
				continue // the outer parenthesized value is checked below
			}
			if !q.allowedUse(expr, parents) {
				return nil
			}
			if ast.Unparen(expr) == q.stack.fixed {
				birth++
			}
			used++
		}
	}
	if used == 0 || birth != 1 {
		return nil
	}
	return q
}

// Data reachability, not a structural admission. Types that could carry
// either private record are found even through a containing record, array,
// slice, pointer or map. The later positive use check accepts only the
// original narrow receiver/header/record shapes.
func (q *nativeParserRecordNoEquality) touches(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if t == q.symbol || t == q.owner || t == q.carrier {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	switch a := t.(type) {
	case *types.Named:
		return q.touches(a.Underlying(), seen)
	case *types.Pointer:
		return q.touches(a.Elem(), seen)
	case *types.Array:
		return q.touches(a.Elem(), seen)
	case *types.Slice:
		return q.touches(a.Elem(), seen)
	case *types.Map:
		return q.touches(a.Key(), seen) || q.touches(a.Elem(), seen)
	case *types.Chan:
		return q.touches(a.Elem(), seen)
	case *types.Struct:
		for i := 0; i < a.NumFields(); i++ {
			if q.touches(a.Field(i).Type(), seen) {
				return true
			}
		}
	case *types.Tuple:
		for i := 0; i < a.Len(); i++ {
			if q.touches(a.At(i).Type(), seen) {
				return true
			}
		}
	}
	return false
}

func (q *nativeParserRecordNoEquality) allowedType(t types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	if t == q.symbol || t == q.owner || t == q.carrier || types.Identical(t, q.stack.stack.Type()) {
		return true
	}
	switch a := t.(type) {
	case *types.Pointer:
		return types.Identical(a.Elem(), q.symbol) || types.Identical(a.Elem(), q.owner)
	case *types.Slice:
		return types.Identical(a.Elem(), q.symbol)
	}
	return false
}

func (q *nativeParserRecordNoEquality) allowsCopy(expr ast.Expr, want types.Type) bool {
	if expr == nil || want == nil {
		return false
	}
	got := q.p.Info.TypeOf(expr)
	// The one actual private-interface boxing is handled at its separate
	// source birth. Copies of an already admitted interface are allowed.
	return q.allowedType(got) && q.allowedType(want) &&
		types.Identical(types.Unalias(got), types.Unalias(want))
}

func (q *nativeParserRecordNoEquality) allowedUse(outer ast.Expr, parents map[ast.Node]ast.Node) bool {
	p, expr := q.p, ast.Unparen(outer)
	switch use := parents[outer].(type) {
	case *ast.SelectorExpr:
		if ast.Unparen(use.X) != expr {
			return false
		}
		s := p.Info.Selections[use]
		if s == nil || len(s.Index()) != 1 {
			return false
		}
		if s.Kind() == types.FieldVal {
			return true
		}
		// A method value cannot escape. Only the existing authenticated
		// parser interface call can consume its concrete receiver.
		call, _ := closedCallableParent(parents, use).(*ast.CallExpr)
		return s.Kind() == types.MethodVal && call != nil && ast.Unparen(call.Fun) == use &&
			q.parser.calls[call].method != nil
	case *ast.StarExpr:
		return ast.Unparen(use.X) == expr
	case *ast.UnaryExpr:
		return use.Op == token.AND && ast.Unparen(use.X) == expr
	case *ast.IndexExpr:
		return ast.Unparen(use.X) == expr
	case *ast.SliceExpr:
		return ast.Unparen(use.X) == expr
	case *ast.AssignStmt:
		if use.Tok != token.ASSIGN && use.Tok != token.DEFINE {
			return false
		}
		for _, dst := range use.Lhs {
			if ast.Unparen(dst) == expr {
				return true
			}
		}
		if len(use.Lhs) != len(use.Rhs) {
			return false
		}
		for i, src := range use.Rhs {
			if ast.Unparen(src) == expr {
				dst := ast.Unparen(use.Lhs[i])
				if id, _ := dst.(*ast.Ident); id != nil && id.Name == "_" {
					return true
				}
				return q.allowsCopy(src, p.Info.TypeOf(dst))
			}
		}
	case *ast.ValueSpec:
		if len(use.Names) != len(use.Values) {
			return false
		}
		for i, val := range use.Values {
			if ast.Unparen(val) == expr {
				id := use.Names[i]
				if id.Name == "_" {
					return true
				}
				obj, _ := p.Info.Defs[id].(*types.Var)
				return obj != nil && q.allowsCopy(val, obj.Type())
			}
		}
	case *ast.CallExpr:
		return q.allowedCallArgument(expr, use)
	case *ast.ReturnStmt:
		// The real yyNewParser returns its private pointer through the
		// separately authenticated closed parser interface, never Any.
		d := ordinaryIteratorEnclosingDecl(parents, use)
		if expr != q.stack.fixed || len(use.Results) != 1 || d == nil ||
			p.Info.Defs[d.Name] != q.stack.make {
			return false
		}
		s := q.stack.make.Type().(*types.Signature)
		return s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), q.carrier)
	}
	// Includes binary/switch comparisons, composite payload boxing,
	// reflection/fmt, unknown function values and escapes. None is
	// inferred harmless merely because its Go type is comparable.
	return false
}

func (q *nativeParserRecordNoEquality) allowedCallArgument(expr ast.Expr, call *ast.CallExpr) bool {
	i := -1
	for j, arg := range call.Args {
		if ast.Unparen(arg) == expr {
			i = j
			break
		}
	}
	if i < 0 || call.Ellipsis.IsValid() {
		return false
	}
	p := q.p
	if id, _ := ast.Unparen(call.Fun).(*ast.Ident); id != nil {
		switch p.Info.Uses[id] {
		case types.Universe.Lookup("len"), types.Universe.Lookup("cap"):
			return len(call.Args) == 1
		case types.Universe.Lookup("copy"):
			if len(call.Args) != 2 {
				return false
			}
			left, right := p.Info.TypeOf(call.Args[0]), p.Info.TypeOf(call.Args[1])
			return q.allowedType(left) && q.allowedType(right) && types.Identical(left, right)
		}
		if p.Info.Uses[id] != q.parser.lex1 {
			return false
		}
	} else if q.parser.calls[call].method == nil {
		return false
	}
	t := p.Info.TypeOf(call.Fun)
	if t == nil {
		return false
	}
	s, _ := t.Underlying().(*types.Signature)
	return s != nil && !s.Variadic() && len(call.Args) == s.Params().Len() &&
		q.allowsCopy(call.Args[i], s.Params().At(i).Type())
}

func (q *nativeParserRecordNoEquality) owns(p *Package, t types.Type) bool {
	return q != nil && p == q.p && t != nil && (types.Unalias(t) == q.symbol || types.Unalias(t) == q.owner)
}
