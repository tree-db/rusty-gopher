package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Source-only pass over the exact unchanged external strings test package's
// typed initializer schedule. It neither grants imports nor edits declarations.
// Retained constructors must actually be initialized in this order before the
// selected root; unobserved rows must have no effect other than bounded private
// computation and allocation before they can be omitted.
type nativeOriginalStringsInit struct {
	original *nativeStockStringsOriginal
	values   *nativeReplacerCaseValues
	trim     *nativeStockTrimUnit
	split    *nativeStockSplitUnit
	order    []nativeOriginalStringsInitRow
	kept     map[*types.Var]*ast.ValueSpec
	usesRand bool
	cost     int64
}

type nativeOriginalStringsInitRow struct {
	value *types.Var
	spec  *ast.ValueSpec
	init  *types.Initializer
	keep  bool
}

type nativeOriginalStringsValue struct {
	bytes   int64        // upper bound on text or dense byte storage
	nested  int64        // maximum text field bound in a small pure record
	length  int64        // maximum elements when the value is a slice or array
	literal *ast.FuncLit // pure formation is separate from a proved invocation
}

type nativeOriginalStringsInitWalk struct {
	plan   *nativeOriginalStringsInit
	pkg    *Package
	stock  *types.Package
	random *types.Package
	funcs  map[*types.Func]*ast.FuncDecl
	sizes  types.Sizes
	ready  map[*types.Var]nativeOriginalStringsValue
}

func (c *Compiler) prepareNativeOriginalStringsInit(src *nativeStockStringsOriginal, values *nativeReplacerCaseValues) (*nativeOriginalStringsInit, error) {
	return c.prepareNativeOriginalStringsInitRole(src, values, nil, nil)
}

func (c *Compiler) prepareNativeOriginalStringsTrimInit(q *nativeStockTrimUnit) (*nativeOriginalStringsInit, error) {
	if q == nil {
		return nil, fmt.Errorf("requires the exact selected stock trim table")
	}
	return c.prepareNativeOriginalStringsInitRole(q.original, nil, q, nil)
}

func (c *Compiler) prepareNativeOriginalStringsSplitInit(q *nativeStockSplitUnit) (*nativeOriginalStringsInit, error) {
	if q == nil {
		return nil, fmt.Errorf("requires the exact selected stock split table")
	}
	return c.prepareNativeOriginalStringsInitRole(q.original, nil, nil, q)
}

func (c *Compiler) prepareNativeOriginalStringsInitRole(src *nativeStockStringsOriginal, values *nativeReplacerCaseValues, trim *nativeStockTrimUnit, split *nativeStockSplitUnit) (*nativeOriginalStringsInit, error) {
	if c == nil || src == nil || src.pkg == nil || src.pkg.Info == nil || src.pkg.Type == nil ||
		src.pkg.ForTest != "strings" || src.stock == nil || src.stock.Path() != "strings" ||
		src.root == nil || src.root.Body == nil || src.file == nil || len(src.frozen) == 0 ||
		(values == nil && trim == nil && split == nil) || (values != nil && (trim != nil || split != nil)) ||
		(trim != nil && split != nil) {
		return nil, fmt.Errorf("requires one authentic external strings initializer schedule")
	}
	if values != nil && (values.pkg != src.pkg || values.table == nil || values.binding == nil ||
		values.binding.Imported() != src.stock) {
		return nil, fmt.Errorf("requires the original typed Replacer initialization graph")
	}
	if trim != nil && (trim.original != src || trim.table == nil || trim.tableLit == nil ||
		trim.provider == nil || trim.provider.compiler != c || trim.provider.stock != src.stock) {
		return nil, fmt.Errorf("requires the original typed stock trim initialization graph")
	}
	if split != nil && (split.original != src || split.table == nil || split.tableLit == nil || split.source == nil ||
		split.provider == nil || split.provider.compiler != c || split.provider.stock != src.stock) {
		return nil, fmt.Errorf("requires the exact original split table and source owner")
	}
	p := src.pkg
	plan := &nativeOriginalStringsInit{original: src, values: values, trim: trim, split: split, kept: make(map[*types.Var]*ast.ValueSpec)}
	w := nativeOriginalStringsInitWalk{plan: plan, pkg: p, stock: src.stock,
		funcs: make(map[*types.Func]*ast.FuncDecl), sizes: types.SizesFor("gc", "amd64"),
		ready: make(map[*types.Var]nativeOriginalStringsValue)}
	for _, x := range p.Type.Imports() {
		if x.Path() == "math/rand" {
			if w.random != nil {
				return nil, fmt.Errorf("ambiguous original local seeded Rand provider")
			}
			w.random = x
		}
	}

	vars := make(map[*types.Var]*ast.ValueSpec)
	scheduled := make(map[*types.Var]*ast.ValueSpec)
	matchedRoot := false
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if d.Name.Name == "init" || f == nil || f.Pkg() != p.Type || d.Body == nil {
					return nil, externalMathError(d, "unproved external strings initializer or function object")
				}
				w.funcs[f] = d
				matchedRoot = matchedRoot || d == src.root && file == src.file
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					s, _ := raw.(*ast.ValueSpec)
					if s == nil || len(s.Names) != 1 || len(s.Values) > 1 {
						return nil, externalMathError(raw, "external strings package variable has an unproved grouped initializer")
					}
					v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
					if v == nil || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() ||
						v.Name() == "_" || vars[v] != nil {
						return nil, externalMathError(s, "unproved external strings package variable binding")
					}
					vars[v] = s
					if len(s.Values) == 0 {
						continue
					}
					scheduled[v] = s
				}
			}
		}
	}
	if !matchedRoot || len(scheduled) != len(p.Info.InitOrder) {
		return nil, fmt.Errorf("incomplete external strings package initializer schedule")
	}
	live := make(map[*types.Var]*nativeReplacerConstructedValue)
	wantLive := make(map[*types.Var]bool)
	if values != nil {
		for _, n := range values.constructs {
			if n == nil {
				return nil, fmt.Errorf("invalid stock strings constructor ledger")
			}
			if n.init == nil {
				continue
			}
			if n.first == nil || scheduled[n.first] == nil || live[n.first] != nil {
				return nil, fmt.Errorf("ambiguous retained external strings initializer")
			}
			live[n.first], wantLive[n.first] = n, true
		}
	} else if trim != nil {
		s := scheduled[trim.table]
		if s == nil || len(s.Values) != 1 || trim.tableLit != ast.Unparen(s.Values[0]) {
			return nil, fmt.Errorf("unproved true ordered initialization of the stock trim table")
		}
		wantLive[trim.table] = true
	} else {
		if scheduled[split.table] != split.source {
			return nil, externalMathError(split.source, "unproved checker-ordered split table slot")
		}
		for dep, spec := range split.text {
			if scheduled[dep] != spec {
				return nil, externalMathError(spec, "unproved same-source split string input initializer")
			}
			wantLive[dep] = true
		}
		wantLive[split.table] = true
	}
	var leak ast.Node
	ast.Inspect(src.root.Body, func(n ast.Node) bool {
		if leak != nil {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id != nil {
			switch v := p.Info.Uses[id].(type) {
			case *types.Var:
				if vars[v] != nil && !wantLive[v] {
					leak = id
				}
			case *types.Func:
				// A package helper can observe variables indirectly. The
				// exact selected root is self-contained apart from its
				// checked stock operations and local literal.
				if v.Pkg() == p.Type {
					leak = id
				}
			}
		}
		return leak == nil
	})
	if leak != nil {
		return nil, externalMathError(leak, "selected strings root reaches an unretained global or helper")
	}
	for _, i := range p.Info.InitOrder {
		if i == nil || len(i.Lhs) != 1 || i.Rhs == nil {
			return nil, fmt.Errorf("unproved external strings initialization step")
		}
		v := i.Lhs[0]
		s := scheduled[v]
		if s == nil || s.Values[0] != i.Rhs {
			return nil, externalMathError(i.Rhs, "initializer was not scheduled once for its exact variable")
		}
		delete(scheduled, v)
		n := live[v]
		result, ok := w.value(i.Rhs, 32)
		if !ok {
			return nil, externalMathError(i.Rhs, "external strings initializer has an unproved effect")
		}
		if n != nil {
			if n.init != i || n.call != ast.Unparen(i.Rhs) || n.spread != nil ||
				w.stockFunction(n.call.Fun) != n.fn || !nativeReplacerCtorSignature(n.fn, src.stock) {
				return nil, externalMathError(i.Rhs, "retained strings initializer lost its exact Replacer owner")
			}
			// The retained constructor cannot read a discarded variable.
			for _, arg := range n.call.Args {
				v := p.Info.Types[ast.Unparen(arg)].Value
				if v == nil || v.Kind() != constant.String {
					return nil, externalMathError(arg, "unretained dependency of live Replacer initialization")
				}
			}
		} else if trim != nil && v == trim.table && trim.tableLit != ast.Unparen(i.Rhs) {
			return nil, externalMathError(i.Rhs, "live stock trim table lost its exact typed literal")
		}
		if split != nil && v == split.table {
			if split.source != s || split.tableLit != ast.Unparen(i.Rhs) {
				return nil, externalMathError(i.Rhs, "live stock split table lost its exact typed literal")
			}
			for dep, spec := range split.text {
				if plan.kept[dep] != spec {
					return nil, externalMathError(i.Rhs, "split table input is not completed earlier in the checker order")
				}
			}
		}
		if wantLive[v] {
			plan.kept[v] = s
		}
		w.ready[v] = result
		plan.order = append(plan.order, nativeOriginalStringsInitRow{v, s, i, wantLive[v]})
	}
	if len(scheduled) != 0 || len(plan.kept) != len(wantLive) || len(plan.kept) == 0 {
		return nil, fmt.Errorf("incomplete retained external strings initializer order")
	}
	if plan.usesRand && !pinnedNativeStockMathLeaves(c.heapGoRoot, map[string]nativeStockMathSourcePin{
		"rand/rand.go": {17624, "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39"},
		"rand/rng.go":  {15112, "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab"},
	}) {
		return nil, fmt.Errorf("unstable stock source for the discarded private seeded Rand")
	}
	return plan, nil
}

func (w *nativeOriginalStringsInitWalk) spend(n int64) bool {
	const cap = 12 << 20
	if n < 0 || n > cap-w.plan.cost {
		return false
	}
	w.plan.cost += n
	return true
}

// Forming a function value is allowed here, but invoking one requires the
// separate exact call-body proof below. No call to an omitted callback or
// arbitrary stock method is inferred just from a typed result.
func (w *nativeOriginalStringsInitWalk) value(x ast.Expr, depth int) (nativeOriginalStringsValue, bool) {
	var z nativeOriginalStringsValue
	if x == nil || depth <= 0 {
		return z, false
	}
	p := w.pkg
	x = ast.Unparen(x)
	tv := p.Info.Types[x]
	if tv.Value != nil {
		if tv.Value.Kind() == constant.String {
			z.bytes = int64(len(constant.StringVal(tv.Value)))
		}
		return z, z.bytes <= 1<<20
	}
	if tv.Type == nil {
		return z, false
	}
	sub := func(e ast.Expr) (nativeOriginalStringsValue, bool) { return w.value(e, depth-1) }
	switch n := x.(type) {
	case *ast.Ident:
		v, _ := p.Info.Uses[n].(*types.Var)
		if v != nil {
			out, ok := w.ready[v]
			return out, ok
		}
		return z, p.Info.Uses[n] == types.Universe.Lookup("nil") || w.canonicalFunction(n) != nil
	case *ast.SelectorExpr:
		return z, w.canonicalFunction(n) != nil
	case *ast.SliceExpr:
		var ok bool
		z.bytes, ok = nativeOriginalStringsConstantWindow(p, n)
		return z, ok
	case *ast.FuncLit:
		_, ok := tv.Type.(*types.Signature)
		z.literal = n
		return z, ok && n.Body != nil && w.spend(64)
	case *ast.BinaryExpr:
		if n.Op != token.ADD && n.Op != token.SUB {
			return z, false
		}
		a, aok := sub(n.X)
		b, bok := sub(n.Y)
		t, _ := tv.Type.Underlying().(*types.Basic)
		if !aok || !bok || t == nil {
			return z, false
		}
		if t.Kind() == types.String && n.Op == token.ADD {
			z.bytes = a.bytes + b.bytes
			return z, z.bytes <= 4<<20 && w.spend(z.bytes)
		}
		return z, t.Info()&types.IsInteger != 0
	case *ast.CompositeLit:
		collection := false
		switch tv.Type.Underlying().(type) {
		case *types.Array, *types.Slice:
			collection = true
		case *types.Struct:
		default:
			return z, false
		}
		if len(n.Elts) > 4096 {
			return z, false
		}
		var next int64
		for _, cell := range n.Elts {
			if kv, ok := cell.(*ast.KeyValueExpr); ok {
				if collection {
					k, exact := nativeReplacerFixtureInteger(p, kv.Key)
					if !exact || k < 0 || k > 4096 {
						return z, false
					}
					next = k
				}
				cell = kv.Value
			}
			if collection {
				next++
				z.length = max(z.length, next)
			}
			v, ok := sub(cell)
			if !ok {
				return z, false
			}
			z.nested = max(z.nested, v.bytes, v.nested)
		}
		// The checker already binds record keys and constant array indexes;
		// arrays with omitted zero rows still have their actual declared width.
		if a, ok := tv.Type.Underlying().(*types.Array); ok {
			z.length = a.Len()
		}
		if z.length > 4096 {
			return z, false
		}
		if s, ok := tv.Type.Underlying().(*types.Slice); ok {
			if types.Identical(s.Elem(), types.Typ[types.Uint8]) {
				z.bytes = z.length
			}
			width := w.sizes.Sizeof(s.Elem())
			return z, width >= 0 && width <= 1<<20 && w.spend(width*z.length)
		}
		return z, w.spend(w.sizes.Sizeof(tv.Type))
	case *ast.CallExpr:
		return w.call(n, depth-1)
	}
	return z, false
}

// A Go string slice expression is not itself a Go constant, even when
// slicing a constant string with constant indices. A proved byte window can
// be discarded with the rest of an unobserved initializer: it performs no
// calls or writes and its bounds cannot panic. A size upper bound on a local
// string is not enough to prove the same thing for that string.
func nativeOriginalStringsConstantWindow(p *Package, n *ast.SliceExpr) (int64, bool) {
	if p == nil || p.Info == nil || n == nil || n.Slice3 || n.Max != nil ||
		!types.Identical(p.Info.TypeOf(n), types.Typ[types.String]) {
		return 0, false
	}
	source := p.Info.Types[ast.Unparen(n.X)].Value
	if source == nil || source.Kind() != constant.String {
		return 0, false
	}
	end := int64(len(constant.StringVal(source)))
	if end > 1<<20 {
		return 0, false
	}
	lo, hi := int64(0), end
	if n.Low != nil {
		bound, ok := nativeReplacerFixtureInteger(p, ast.Unparen(n.Low))
		if !ok {
			return 0, false
		}
		lo = bound
	}
	if n.High != nil {
		bound, ok := nativeReplacerFixtureInteger(p, ast.Unparen(n.High))
		if !ok {
			return 0, false
		}
		hi = bound
	}
	if lo < 0 || lo > hi || hi > end {
		return 0, false
	}
	return hi - lo, true
}

func (w *nativeOriginalStringsInitWalk) canonicalFunction(x ast.Expr) *types.Func {
	p := w.pkg
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		f, _ := p.Info.Uses[n].(*types.Func)
		if f != nil && f.Pkg() != nil && f.Origin() == f && f.Pkg().Scope().Lookup(f.Name()) == f {
			return f
		}
	case *ast.SelectorExpr:
		pkgID, _ := ast.Unparen(n.X).(*ast.Ident)
		if pkgID == nil || p.Info.Selections[n] != nil {
			return nil
		}
		b, _ := p.Info.Uses[pkgID].(*types.PkgName)
		f, _ := p.Info.Uses[n.Sel].(*types.Func)
		if b != nil && f != nil && f.Pkg() == b.Imported() && f.Origin() == f &&
			b.Imported().Scope().Lookup(f.Name()) == f {
			return f
		}
	}
	return nil
}

func (w *nativeOriginalStringsInitWalk) stockFunction(x ast.Expr) *types.Func {
	f := w.canonicalFunction(x)
	if f != nil && f.Pkg() == w.stock {
		return f
	}
	return nil
}

func (w *nativeOriginalStringsInitWalk) call(n *ast.CallExpr, depth int) (nativeOriginalStringsValue, bool) {
	var z nativeOriginalStringsValue
	if depth <= 0 || n.Ellipsis.IsValid() {
		return z, false
	}
	p := w.pkg
	byteSlice := types.NewSlice(types.Typ[types.Uint8])
	str := types.Typ[types.String]
	fun := ast.Unparen(n.Fun)
	sub := func(e ast.Expr) (nativeOriginalStringsValue, bool) { return w.value(e, depth-1) }
	if p.Info.Types[fun].IsType() && len(n.Args) == 1 {
		in, ok := sub(n.Args[0])
		t, arg := p.Info.TypeOf(n), p.Info.TypeOf(n.Args[0])
		textArg := types.Identical(arg, str) || types.Identical(arg, types.Typ[types.UntypedString])
		if !ok || !(types.Identical(t, str) && types.Identical(arg, byteSlice) ||
			types.Identical(t, byteSlice) && textArg) {
			return z, false
		}
		z.bytes, z.length = in.bytes, in.bytes
		return z, w.spend(z.bytes)
	}
	if id, ok := fun.(*ast.Ident); ok {
		switch p.Info.Uses[id] {
		case types.Universe.Lookup("make"):
			if len(n.Args) != 2 || !types.Identical(p.Info.TypeOf(n), byteSlice) {
				return z, false
			}
			k, known := nativeReplacerFixtureInteger(p, n.Args[1])
			z.bytes, z.length = k, k
			return z, known && k >= 0 && w.spend(k)
		case types.Universe.Lookup("len"):
			if len(n.Args) != 1 {
				return z, false
			}
			_, ok := sub(n.Args[0])
			if !ok {
				return z, false
			}
			switch t := p.Info.TypeOf(n.Args[0]).Underlying().(type) {
			case *types.Array, *types.Slice:
				return z, true
			case *types.Basic:
				return z, t.Kind() == types.String || t.Kind() == types.UntypedString
			}
			return z, false
		}
	}
	if f := w.stockFunction(fun); f != nil {
		switch f.Name() {
		case "Repeat":
			if len(n.Args) != 2 || !externalMathGoSignature(f, []types.BasicKind{types.String, types.Int}, types.String) {
				return z, false
			}
			in, ok := sub(n.Args[0])
			count, constantCount := nativeReplacerFixtureInteger(p, n.Args[1])
			if !ok || !constantCount || count < 0 || count != 0 && in.bytes > (4<<20)/count {
				return z, false
			}
			z.bytes = in.bytes * count
			return z, w.spend(z.bytes)
		case "NewReplacer":
			if len(n.Args)%2 != 0 || len(n.Args) > 256 || !nativeReplacerCtorSignature(f, w.stock) {
				return z, false
			}
			for _, a := range n.Args {
				v, ok := sub(a)
				if !ok || v.bytes > 4096 {
					return z, false
				}
			}
			return z, w.spend(64 + 16*int64(len(n.Args)))
		}
		return z, false
	}
	if f := w.canonicalFunction(fun); f != nil && w.funcs[f] != nil {
		if len(n.Args) == 0 {
			pure := nativeDiscardedSeededTokenFixture(p, w.funcs[f], w.random)
			if pure == nil {
				return z, false
			}
			z.bytes = pure.capacity
			w.plan.usesRand = true
			return z, w.spend(2*z.bytes + 8192)
		}
		if len(n.Args) != 1 {
			return z, false
		}
		arg, ok := sub(n.Args[0])
		if !ok {
			return z, false
		}
		prefix, pure := nativeOriginalStringsDeferredPredicate(p, f, w.funcs[f])
		if !pure {
			return z, false
		}
		z.nested = arg.nested + prefix
		return z, z.nested <= 4096 && w.spend(64+z.nested)
	}
	if len(n.Args) != 0 {
		return z, false
	}
	f, ok := sub(fun)
	if !ok || f.literal == nil || !types.Identical(p.Info.TypeOf(n), str) {
		return z, false
	}
	fill := nativeDiscardedByteFill(p, f.literal.Body, w.random)
	if fill == nil {
		return z, false
	}
	z.bytes = fill.length
	w.plan.usesRand = w.plan.usesRand || fill.random != nil
	return z, w.spend(2*z.bytes + 8192)
}

func nativeOriginalStringsDeferredPredicate(p *Package, f *types.Func, d *ast.FuncDecl) (int64, bool) {
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 || d == nil || d.Body == nil || len(d.Body.List) != 1 {
		return 0, false
	}
	arg := sig.Params().At(0)
	record, _ := arg.Type().Underlying().(*types.Struct)
	if record == nil || record.NumFields() != 2 || !types.Identical(arg.Type(), sig.Results().At(0).Type()) ||
		!types.Identical(record.Field(1).Type(), types.Typ[types.String]) {
		return 0, false
	}
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return 0, false
	}
	lit, _ := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 2 {
		return 0, false
	}
	callback, _ := ast.Unparen(lit.Elts[0]).(*ast.FuncLit)
	add, _ := ast.Unparen(lit.Elts[1]).(*ast.BinaryExpr)
	if callback == nil || callback.Body == nil || !types.Identical(p.Info.TypeOf(callback), record.Field(0).Type()) ||
		add == nil || add.Op != token.ADD {
		return 0, false
	}
	before := p.Info.Types[ast.Unparen(add.X)].Value
	sel, _ := ast.Unparen(add.Y).(*ast.SelectorExpr)
	if before == nil || before.Kind() != constant.String || sel == nil || !nativeReplacerFixtureReads(p, sel.X, arg) {
		return 0, false
	}
	selection := p.Info.Selections[sel]
	if selection == nil || selection.Kind() != types.FieldVal || selection.Obj() != record.Field(1) ||
		selection.Indirect() || len(selection.Index()) != 1 || selection.Index()[0] != 1 {
		return 0, false
	}
	return int64(len(constant.StringVal(before))), true
}
