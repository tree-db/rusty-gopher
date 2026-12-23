package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeCLIArgSeed struct {
	rangeSite *ast.RangeStmt
	values    *ast.CallExpr
	provider  *ast.CallExpr
	payload   ast.Expr
	nameFeed  *ast.CallExpr
}

type nativeCLIArgumentValues struct {
	p         *Package
	run       *types.Func
	process   *types.Func
	owner     *types.Var
	opts      *types.Var
	names     *types.Var
	values    *types.Var
	seeds     [4]nativeCLIArgSeed
	named     *types.Var
	pos       *types.Var
	posInput  *ast.SelectorExpr
	jsonInput *ast.SelectorExpr
	jsonNext  *ast.CallExpr
	jsonSet   *ast.AssignStmt
	jsonGrow  *ast.CallExpr
	aggregate *ast.CompositeLit
	argsPush  *ast.CallExpr
	withVars  *ast.CallExpr
	codeRun   *ast.CallExpr
	coreRun   *types.Func
}

// The live command always sends $ARGS, even for a query with no --arg
// options. Preserve the actual nil positional header, fresh named map,
// shallow value aliases, original ordered writes and the real variadic
// transfer. This ledger does not perform parsing or opening a file.
func prepareNativeCLIArgumentValues(p *Package, run, process, codeRun, withVars *types.Func,
	names, values *types.Var) *nativeCLIArgumentValues {
	if p == nil || p.Info == nil || p.Type == nil || run == nil || process == nil || codeRun == nil || withVars == nil ||
		run.Pkg() != p.Type || process.Pkg() != p.Type || codeRun.Pkg() == nil || codeRun.Pkg() != withVars.Pkg() ||
		names == nil || values == nil || names == values || ordinaryAnyCollectionTag(values.Type()) != "Array" {
		return nil
	}
	a, b := logicalDecl(p, run), logicalDecl(p, process)
	sa := run.Type().(*types.Signature)
	sb := process.Type().(*types.Signature)
	if a == nil || a.Body == nil || b == nil || b.Body == nil || sa.Recv() == nil ||
		sb.Recv() == nil || !types.Identical(sa.Recv().Type(), sb.Recv().Type()) {
		return nil
	}
	ns, _ := types.Unalias(names.Type()).(*types.Slice)
	if ns == nil || !types.Identical(ns.Elem(), types.Typ[types.String]) {
		return nil
	}
	q := &nativeCLIArgumentValues{p: p, run: run, process: process, owner: sa.Recv(), names: names, values: values, coreRun: codeRun}
	headers := make(map[*ast.SelectorExpr]bool)
	start := -1
	for i, node := range a.Body.List {
		loop, _ := node.(*ast.RangeStmt)
		if loop == nil || loop.Body == nil || len(loop.Body.List) != 2 {
			continue
		}
		seed, local := q.rangeSeed(loop, 0, nil)
		if local == nil || seed.values == nil {
			continue
		}
		if start >= 0 {
			return nil
		}
		start, q.opts = i, local
	}
	if start < 0 || len(a.Body.List) < start+10 {
		return nil
	}
	built := a.Body.List[start : start+10]
	phaseFields := map[*types.Var]bool{}
	for i := range q.seeds {
		loop, _ := built[i].(*ast.RangeStmt)
		seed, local := q.rangeSeed(loop, i, headers)
		if seed.values == nil || local != q.opts {
			return nil
		}
		field := nativeVMEntryDirectField(p, loop.X, q.opts)
		if field == nil || phaseFields[field] {
			return nil
		}
		phaseFields[field] = true
		q.seeds[i] = seed
	}
	if !q.aggregateRows(built[4:], headers) {
		return nil
	}

	for n := range ast.Preorder(a.Body) {
		call, _ := n.(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			continue
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if s == nil || p.Info.Selections[s] != nil || p.Info.Uses[s.Sel] != withVars {
			continue
		}
		qual, _ := ast.Unparen(s.X).(*ast.Ident)
		alias, _ := p.Info.Uses[qual].(*types.PkgName)
		feed := q.header(call.Args[0], q.owner, q.names)
		if alias == nil || alias.Imported() != codeRun.Pkg() || feed == nil || q.withVars != nil {
			return nil
		}
		q.withVars, headers[feed] = call, true
	}
	for n := range ast.Preorder(b.Body) {
		call, _ := n.(*ast.CallExpr)
		if call == nil || !call.Ellipsis.IsValid() || len(call.Args) != 2 {
			continue
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if s == nil {
			continue
		}
		selected := p.Info.Selections[s]
		if selected == nil || selected.Obj() != codeRun {
			continue
		}
		feed := q.header(call.Args[1], sb.Recv(), q.values)
		if selected.Kind() != types.MethodVal || len(selected.Index()) != 1 || feed == nil || q.codeRun != nil {
			return nil
		}
		q.codeRun, headers[feed] = call, true
	}
	if q.withVars == nil || q.codeRun == nil {
		return nil
	}
	// Fail on aliases, new whole-header mutations, nonzero initialization,
	// or another access that could change the paired names and values.
	seen := 0
	for _, f := range p.Files {
		parents := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != names && p.Info.Uses[id] != values {
				continue
			}
			s, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
			if s == nil || s.Sel != id || !headers[s] {
				return nil
			}
			seen++
		}
	}
	if seen != len(headers) {
		return nil
	}
	return q
}

func (q *nativeCLIArgumentValues) header(expr ast.Expr, owner, field *types.Var) *ast.SelectorExpr {
	if nativeVMEntryDirectField(q.p, expr, owner) != field {
		return nil
	}
	s, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	return s
}

func nativeCLIArgBuiltin(p *Package, expr ast.Expr, name string, arity int) *ast.CallExpr {
	c, _ := ast.Unparen(expr).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != arity {
		return nil
	}
	f, _ := ast.Unparen(c.Fun).(*ast.Ident)
	if f == nil || p.Info.Uses[f] != types.Universe.Lookup(name) {
		return nil
	}
	return c
}

func (q *nativeCLIArgumentValues) appendHeader(node ast.Stmt, field *types.Var,
	headers map[*ast.SelectorExpr]bool) *ast.CallExpr {
	a := nativeVMF64Assignment(node, token.ASSIGN, 1, 1)
	if a == nil {
		return nil
	}
	left := q.header(a.Lhs[0], q.owner, field)
	c := nativeCLIArgBuiltin(q.p, a.Rhs[0], "append", 2)
	if left == nil || c == nil {
		return nil
	}
	right := q.header(c.Args[0], q.owner, field)
	if right == nil {
		return nil
	}
	if headers != nil {
		headers[left], headers[right] = true, true
	}
	return c
}

func (q *nativeCLIArgumentValues) rangeSeed(loop *ast.RangeStmt, phase int,
	headers map[*ast.SelectorExpr]bool) (nativeCLIArgSeed, *types.Var) {
	fail := nativeCLIArgSeed{}
	p := q.p
	if loop == nil || loop.Tok != token.DEFINE || loop.Body == nil || len(loop.Body.List) < 2 {
		return fail, nil
	}
	s, _ := ast.Unparen(loop.X).(*ast.SelectorExpr)
	if s == nil {
		return fail, nil
	}
	opts := ordinaryIteratorVariable(p.Info, s.X)
	if opts == nil || nativeVMEntryDirectField(p, s, opts) == nil {
		return fail, nil
	}
	m, _ := types.Unalias(p.Info.TypeOf(s)).(*types.Map)
	key, datum := ordinaryKeysDefined(p.Info, loop.Key), ordinaryKeysDefined(p.Info, loop.Value)
	if key == nil || datum == nil || m == nil || !types.Identical(m.Key(), types.Typ[types.String]) ||
		!types.Identical(m.Elem(), types.Typ[types.String]) {
		return fail, nil
	}
	steps := loop.Body.List
	names := q.appendHeader(steps[len(steps)-2], q.names, headers)
	value := q.appendHeader(steps[len(steps)-1], q.values, headers)
	if names == nil || value == nil {
		return fail, nil
	}
	prefix, _ := ast.Unparen(names.Args[1]).(*ast.BinaryExpr)
	if prefix == nil || prefix.Op != token.ADD || !nativeVMBreakString(p, prefix.X, "$") ||
		!nativeVMWireStackRef(p, prefix.Y, key) {
		return fail, nil
	}
	out := nativeCLIArgSeed{rangeSite: loop, values: value, payload: value.Args[1], nameFeed: names}
	if phase == 0 {
		if len(steps) != 2 || !nativeVMWireStackRef(p, out.payload, datum) {
			return fail, nil
		}
		return out, opts
	}
	if len(steps) != 4 {
		return fail, nil
	}
	bind := nativeVMF64Assignment(steps[0], token.DEFINE, 2, 1)
	g, _ := steps[1].(*ast.IfStmt)
	if bind == nil || g == nil || g.Body == nil || len(g.Body.List) != 1 || g.Else != nil {
		return fail, nil
	}
	v := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	provider, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	if v == nil || provider == nil || provider.Ellipsis.IsValid() {
		return fail, nil
	}
	if phase == 3 {
		cast, _ := ast.Unparen(out.payload).(*ast.CallExpr)
		if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 || !p.Info.Types[cast.Fun].IsType() ||
			!types.Identical(p.Info.TypeOf(cast), types.Typ[types.String]) ||
			!nativeVMWireStackRef(p, cast.Args[0], v) {
			return fail, nil
		}
	} else if !nativeVMWireStackRef(p, out.payload, v) {
		return fail, nil
	}
	if phase == 1 {
		if !nativeCLIArgJSONStatus(p, bind, v, g) {
			return fail, nil
		}
	} else if !nativeCLIArgErrorStatus(p, bind, datum, provider, g) {
		return fail, nil
	}
	out.provider = provider
	return out, opts
}

func nativeCLIArgJSONStatus(p *Package, bind *ast.AssignStmt, val *types.Var, g *ast.IfStmt) bool {
	skip, _ := ast.Unparen(bind.Lhs[1]).(*ast.Ident)
	check := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	if skip == nil || skip.Name != "_" || check == nil {
		return false
	}
	cast, _ := ast.Unparen(check.Rhs[0]).(*ast.TypeAssertExpr)
	err, ok := ordinaryKeysDefined(p.Info, check.Lhs[0]), ordinaryKeysDefined(p.Info, check.Lhs[1])
	return cast != nil && cast.Type != nil && goError(p.Info.TypeOf(cast.Type)) &&
		nativeVMWireStackRef(p, cast.X, val) && err != nil && ok != nil &&
		nativeVMWireStackRef(p, g.Cond, ok) && nativeVMWireStackRef(p, nativeVMWireStackReturn(g.Body.List[0]), err)
}

func nativeCLIArgErrorStatus(p *Package, bind *ast.AssignStmt, path *types.Var, call *ast.CallExpr, g *ast.IfStmt) bool {
	if g.Init != nil || len(call.Args) != 1 || !nativeVMWireStackRef(p, call.Args[0], path) {
		return false
	}
	err := ordinaryKeysDefined(p.Info, bind.Lhs[1])
	ne, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	return err != nil && goError(err.Type()) && ne != nil && ne.Op == token.NEQ &&
		nativeVMWireStackRef(p, ne.X, err) && p.Info.Types[ne.Y].IsNil() &&
		nativeVMWireStackRef(p, nativeVMWireStackReturn(g.Body.List[0]), err)
}

func (q *nativeCLIArgumentValues) aggregateRows(b []ast.Stmt, headers map[*ast.SelectorExpr]bool) bool {
	p := q.p
	makeNamed := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	rangeNamed, _ := b[1].(*ast.RangeStmt)
	pos := nativeVMF64Assignment(b[2], token.DEFINE, 1, 1)
	js, _ := b[3].(*ast.RangeStmt)
	addName := q.appendHeader(b[4], q.names, headers)
	addValue := q.appendHeader(b[5], q.values, headers)
	if makeNamed == nil || rangeNamed == nil || pos == nil || js == nil || addName == nil || addValue == nil ||
		!nativeVMBreakString(p, addName.Args[1], "$ARGS") {
		return false
	}
	q.named, q.pos = ordinaryKeysDefined(p.Info, makeNamed.Lhs[0]), ordinaryKeysDefined(p.Info, pos.Lhs[0])
	mk := nativeCLIArgBuiltin(p, makeNamed.Rhs[0], "make", 2)
	if q.named == nil || ordinaryAnyCollectionTag(q.named.Type()) != "Object" ||
		q.pos == nil || ordinaryAnyCollectionTag(q.pos.Type()) != "Array" || mk == nil ||
		!types.Identical(p.Info.TypeOf(mk.Args[0]), q.named.Type()) {
		return false
	}
	length := nativeCLIArgBuiltin(p, mk.Args[1], "len", 1)
	if length == nil {
		return false
	}
	n0, n1 := q.header(length.Args[0], q.owner, q.names), q.header(rangeNamed.X, q.owner, q.names)
	if n0 == nil || n1 == nil || rangeNamed.Tok != token.DEFINE || rangeNamed.Body == nil || len(rangeNamed.Body.List) != 1 {
		return false
	}
	headers[n0], headers[n1] = true, true
	i, name := ordinaryKeysDefined(p.Info, rangeNamed.Key), ordinaryKeysDefined(p.Info, rangeNamed.Value)
	row := nativeVMF64Assignment(rangeNamed.Body.List[0], token.ASSIGN, 1, 1)
	if i == nil || name == nil || row == nil {
		return false
	}
	left, _ := ast.Unparen(row.Lhs[0]).(*ast.IndexExpr)
	right, _ := ast.Unparen(row.Rhs[0]).(*ast.IndexExpr)
	if left == nil || right == nil || !nativeVMWireStackRef(p, left.X, q.named) || !nativeVMWireStackRef(p, right.Index, i) {
		return false
	}
	key, _ := ast.Unparen(left.Index).(*ast.SliceExpr)
	from := q.header(right.X, q.owner, q.values)
	if key == nil || key.Low == nil || key.High != nil || key.Max != nil || key.Slice3 ||
		!nativeVMEntryInt(p, key.Low, 1) || !nativeVMWireStackRef(p, key.X, name) || from == nil {
		return false
	}
	headers[from] = true

	pull, _ := ast.Unparen(pos.Rhs[0]).(*ast.SelectorExpr)
	json, _ := ast.Unparen(js.X).(*ast.SelectorExpr)
	posField := nativeVMEntryDirectField(p, pos.Rhs[0], q.opts)
	jsonField := nativeVMEntryDirectField(p, js.X, q.opts)
	if posField == nil || jsonField == nil || posField == jsonField ||
		!types.Identical(posField.Type(), q.pos.Type()) || !types.Identical(jsonField.Type(), q.pos.Type()) ||
		!q.jsonRows(js) {
		return false
	}
	q.posInput, q.jsonInput = pull, json

	object, _ := ast.Unparen(addValue.Args[1]).(*ast.CompositeLit)
	if object == nil || len(object.Elts) != 2 || !types.Identical(p.Info.TypeOf(object), q.named.Type()) {
		return false
	}
	for i, label := range []string{"named", "positional"} {
		entry, _ := object.Elts[i].(*ast.KeyValueExpr)
		expected := []*types.Var{q.named, q.pos}[i]
		if entry == nil || !nativeVMBreakString(p, entry.Key, label) || !nativeVMWireStackRef(p, entry.Value, expected) {
			return false
		}
	}
	q.aggregate, q.argsPush = object, addValue
	return true
}

func (q *nativeCLIArgumentValues) jsonRows(loop *ast.RangeStmt) bool {
	p := q.p
	if loop.Tok != token.DEFINE || loop.Body == nil || len(loop.Body.List) != 1 {
		return false
	}
	place, raw := ordinaryKeysDefined(p.Info, loop.Key), ordinaryKeysDefined(p.Info, loop.Value)
	guard, _ := loop.Body.List[0].(*ast.IfStmt)
	if place == nil || raw == nil || guard == nil || guard.Init != nil || guard.Else != nil ||
		guard.Body == nil || len(guard.Body.List) != 3 {
		return false
	}
	ne, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	bind := nativeVMF64Assignment(guard.Body.List[0], token.DEFINE, 2, 1)
	check, _ := guard.Body.List[1].(*ast.IfStmt)
	put, _ := guard.Body.List[2].(*ast.IfStmt)
	if ne == nil || ne.Op != token.NEQ || !nativeVMWireStackRef(p, ne.X, raw) || !p.Info.Types[ne.Y].IsNil() ||
		bind == nil || check == nil || check.Else != nil || check.Body == nil || len(check.Body.List) != 1 ||
		put == nil || put.Init != nil || put.Body == nil || len(put.Body.List) != 1 {
		return false
	}
	src := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	next, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	less, _ := ast.Unparen(put.Cond).(*ast.BinaryExpr)
	set := nativeVMF64Assignment(put.Body.List[0], token.ASSIGN, 1, 1)
	alternate, _ := put.Else.(*ast.BlockStmt)
	if src == nil || next == nil || next.Ellipsis.IsValid() || !nativeCLIArgJSONStatus(p, bind, src, check) ||
		less == nil || less.Op != token.LSS || !nativeVMWireStackRef(p, less.X, place) ||
		set == nil || alternate == nil || len(alternate.List) != 1 {
		return false
	}
	length := nativeCLIArgBuiltin(p, less.Y, "len", 1)
	dst, _ := ast.Unparen(set.Lhs[0]).(*ast.IndexExpr)
	grow := nativeVMF64Assignment(alternate.List[0], token.ASSIGN, 1, 1)
	if length == nil || !nativeVMWireStackRef(p, length.Args[0], q.pos) ||
		dst == nil || !nativeVMWireStackRef(p, dst.X, q.pos) || !nativeVMWireStackRef(p, dst.Index, place) ||
		!nativeVMWireStackRef(p, set.Rhs[0], src) || grow == nil || !nativeVMWireStackRef(p, grow.Lhs[0], q.pos) {
		return false
	}
	plus := nativeCLIArgBuiltin(p, grow.Rhs[0], "append", 2)
	if plus == nil || !nativeVMWireStackRef(p, plus.Args[0], q.pos) || !nativeVMWireStackRef(p, plus.Args[1], src) {
		return false
	}
	q.jsonNext, q.jsonSet, q.jsonGrow = next, set, plus
	return true
}

type nativeCLIArgumentFamily struct {
	types []types.Type
	nilOK bool
}

type nativeCLIArgumentAuthorities struct {
	// The same owned local flag parser and nonmutating formatter.
	// This is provenance of the live headers, not a snapshot.
	headers func(*Package, *types.Var, *ast.SelectorExpr, *ast.SelectorExpr) (nativeCLIArgumentFamily, bool)

	// Exact same D source and nil/error branch for each JSON input.
	// The returned family includes every nested data tag.
	numbered func(*Package, *ast.CallExpr) (nativeCLIArgumentFamily, bool)

	// Same borrowed scope of the actual Files+Slurp owner.
	slurp func(*Package, *ast.CallExpr) (nativeCLIArgumentFamily, bool)

	// Same real F raw-file read, not equivalent contents from elsewhere.
	rawFile func(*Package, *ast.CallExpr) bool

	// Actual successful primary iterator Next -> _unchanged_ Run datum.
	primary func(*Package, *ast.CallExpr, ast.Expr) (nativeCLIArgumentFamily, bool)

	// The actual WithVariables option for these names must reach the
	// same Code receiver, before any Run with these values.
	variables func(*Package, *ast.CallExpr, *ast.CallExpr, *types.Var, *types.Var) bool
}

type nativeCLIArgumentIngress struct {
	cli       *nativeCLIArgumentValues
	core      *ordinaryNormalizedIngress
	root      nativeCLIArgumentFamily
	arguments nativeCLIArgumentFamily
}

func (q *nativeCLIArgumentValues) finish(core *ordinaryNormalizedIngress, contextPkg *types.Package,
	ready nativeCLIArgumentAuthorities) *nativeCLIArgumentIngress {
	if q == nil || core == nil || core.q == nil || q.codeRun == nil || len(q.codeRun.Args) != 2 ||
		core.preparesForwarder(q.coreRun, contextPkg) == nil || ready.headers == nil || ready.numbered == nil ||
		ready.slurp == nil || ready.rawFile == nil || ready.primary == nil || ready.variables == nil ||
		!ready.variables(q.p, q.withVars, q.codeRun, q.names, q.values) ||
		!ready.rawFile(q.p, q.seeds[3].provider) {
		return nil
	}
	primary, pOK := ready.primary(q.p, q.codeRun, q.codeRun.Args[0])
	pos, posOK := ready.headers(q.p, q.opts, q.posInput, q.jsonInput)
	arg, argOK := ready.numbered(q.p, q.seeds[1].provider)
	parsed, jsonOK := ready.numbered(q.p, q.jsonNext)
	slurp, fileOK := ready.slurp(q.p, q.seeds[2].provider)
	if !pOK || !posOK || !argOK || !jsonOK || !fileOK {
		return nil
	}

	// "$ARGS" is a true Object even for a plain .foo. Its positional
	// header is the live Flags Slice, not a freshly made empty array.
	// Whole ordinary collections include their contained tags here.
	args := nativeCLIArgumentFamily{types: []types.Type{types.Typ[types.String], q.named.Type(), q.pos.Type()}}
	for _, family := range []nativeCLIArgumentFamily{pos, arg, parsed, slurp} {
		args.types = append(args.types, family.types...)
		args.nilOK = args.nilOK || family.nilOK
	}
	a, aOK := core.q.possibleAfter(args.types)
	r, rOK := core.q.possibleAfter(primary.types)
	if !aOK || !rOK || len(r) == 0 && !primary.nilOK {
		return nil
	}
	primary.types, args.types = r, a
	return &nativeCLIArgumentIngress{q, core, primary, args}
}

func (q *nativeCLIArgumentIngress) ownsData(p *Package, enter, value *ast.CallExpr, normalizeArgs *ast.RangeStmt) bool {
	return q != nil && q.core != nil && q.core.p == p && q.core.start == enter && q.core.value == value &&
		q.core.args == normalizeArgs && len(q.arguments.types) != 0 && (len(q.root.types) != 0 || q.root.nilOK)
}
