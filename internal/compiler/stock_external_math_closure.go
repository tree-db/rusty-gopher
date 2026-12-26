package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type externalMathTable struct {
	variable *types.Var
	spec     *ast.ValueSpec
	literal  *ast.CompositeLit
	elem     types.Type
	record   *ast.TypeSpec
}

type stockExternalMathPlan struct {
	pkg       *Package
	stock     *types.Package
	root      *ast.FuncDecl
	functions map[*ast.FuncDecl]bool
	tables    map[*types.Var]*externalMathTable
	order     []*externalMathTable
	indexes   map[*ast.IndexExpr]*externalMathTable
	lengths   map[*ast.CallExpr]*externalMathTable
	ranges map[*ast.RangeStmt]*externalMathTable
	mathCalls map[*ast.CallExpr]*types.Func
	signbits  map[*ast.CallExpr]bool
	powers    map[*ast.CallExpr]string
	erfs      map[*ast.CallExpr]string
	erfInverses map[*ast.CallExpr]*types.Func
	erfInverseOperation string
	erfinv *stockExternalMathErfinv
	inputs    map[string][]byte
	initOrdinals map[ast.Expr]int // held only during the full eager-effect census
	gamma *stockExternalMathGamma
	besselOp string
	besselCalls map[*ast.CallExpr]*types.Func
	bessel *preparedNativeStockBessel
	logVariant string
	scalarRecords map[*types.Named]*ast.TypeSpec
	keptRowTypes map[*ast.TypeSpec]bool
	lgammaCalls map[*ast.CallExpr]*types.Func
	lgamma *stockExternalMathLgamma
	scaleOperation string
	scaleCalls map[*ast.CallExpr]*types.Func
	logCalls map[*ast.CallExpr]*types.Func
	logPeers map[*ast.CallExpr]*types.Func
	fma *stockExternalOriginalFMAInputs
}

type externalMathScopeError struct {
	pos token.Pos
	reason string
}

func (d externalMathScopeError) Error() string { return d.reason }

func externalMathError(n ast.Node, reason string) error {
	return externalMathScopeError{pos: n.Pos(), reason: reason}
}

// Prove the retained typed graph before pruning the compiled stock test AST.
// A skipped test root does not imply its package initialization was inert.
func (c *Compiler) planStockExternalMath(p *Package, stock *types.Package, root *ast.FuncDecl) (*stockExternalMathPlan, error) {
	if p == nil || p.Info == nil || p.Type == nil || p.ForTest != "math" || stock == nil || stock.Path() != "math" || root == nil {
		return nil, fmt.Errorf("requires one authentic external math test unit")
	}
	out := &stockExternalMathPlan{
		pkg: p, stock: stock, root: root,
		functions: map[*ast.FuncDecl]bool{}, tables: map[*types.Var]*externalMathTable{},
		indexes: map[*ast.IndexExpr]*externalMathTable{}, lengths: map[*ast.CallExpr]*externalMathTable{},
		mathCalls: map[*ast.CallExpr]*types.Func{}, signbits: map[*ast.CallExpr]bool{}, powers: map[*ast.CallExpr]string{},
		ranges: map[*ast.RangeStmt]*externalMathTable{}, erfs: map[*ast.CallExpr]string{}, erfInverses: map[*ast.CallExpr]*types.Func{},
		besselCalls: map[*ast.CallExpr]*types.Func{},
		scalarRecords: map[*types.Named]*ast.TypeSpec{}, keptRowTypes: map[*ast.TypeSpec]bool{},
		lgammaCalls: map[*ast.CallExpr]*types.Func{},
		scaleCalls: map[*ast.CallExpr]*types.Func{},
		logCalls: map[*ast.CallExpr]*types.Func{}, logPeers: map[*ast.CallExpr]*types.Func{},
	}
	vars := map[*types.Var]*ast.ValueSpec{}
	decls := map[*types.Func]*ast.FuncDecl{}
	var initializers []*ast.ValueSpec
	for _, file := range p.Files {
		for _, im := range file.Imports {
			b := checkedInitImport(p, im)
			if b == nil || b.Imported() == nil || im.Name != nil && im.Name.Name == "_" {
				return nil, externalMathError(im, "blank or unbound original import")
			}
			switch b.Imported().Path() {
			case "math":
				if b.Imported() == stock {
					continue
				}
			case "fmt", "testing":
				if im.Name == nil || im.Name.Name != "." {
					continue
				}
			case "unsafe":
				if b.Imported() == types.Unsafe && (im.Name == nil || im.Name.Name != ".") {
					continue
				}
			}
			return nil, externalMathError(im, "unsupported original import identity")
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				fn, _ := p.Info.Defs[d.Name].(*types.Func)
				if d.Name.Name == "init" || d.Body == nil || fn == nil {
					return nil, externalMathError(d, "unproved package initializer, body or binding")
				}
				decls[fn] = d
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					for _, spec := range d.Specs {
						if row, ok := spec.(*ast.TypeSpec); ok {
							if n := externalMathScalarRecord(p, row); n != nil {
								out.scalarRecords[n] = row
							}
						}
					}
				}
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					s, ok := spec.(*ast.ValueSpec)
					if !ok {
						return nil, externalMathError(spec, "unproved package state declaration")
					}
					initializers = append(initializers, s)
					for _, id := range s.Names {
						if v, ok := p.Info.Defs[id].(*types.Var); ok {
							vars[v] = s
						}
					}
				}
			}
		}
	}
	out.initOrdinals = make(map[ast.Expr]int, len(p.Info.InitOrder))
	for i, init := range p.Info.InitOrder {
		out.initOrdinals[init.Rhs] = i + 1
	}
	for _, s := range initializers {
		for _, x := range s.Values {
			if !out.inertInitializer(x, vars, true, 32, out.initOrdinals[x]) {
				return nil, externalMathError(x, "unproved eager initializer even outside the selected root")
			}
		}
	}
	out.initOrdinals = nil
	if c != nil && c.heapProfileName == heapMode && c.standardMathPredicates {
		if q := prepareStockExternalOriginalFMAInputs(out, vars); q != nil &&
			externalFMAAlike(p, stock, q.compare, decls[q.compare]) {
			out.fma = q
			out.tables[q.table.variable] = q.table
			for call, f := range q.tableCalls {
				out.mathCalls[call] = f
			}
		}
	}

	// This AST is immutable up to the single post-proof pruning transaction.
	// The same lexical index proves ownership, stable scalar reads and guards.
	sp := buildNativeIEEESignProof(Emitter{c: c, p: p, test: true})
	if sp == nil {
		return nil, externalMathError(root, "cannot build typed lexical index")
	}
	f, _ := p.Info.Defs[root.Name].(*types.Func)
	if f == nil || decls[f] != root {
		return nil, externalMathError(root, "selected root not the original package's declaration")
	}
	sig := f.Type().(*types.Signature)
	if sig.Params().Len() != 1 {
		return nil, externalMathError(root, "retained root must own one stock testing handle")
	}
	handle := sig.Params().At(0)
	if sp.unstable[handle] {
		return nil, externalMathError(root, "retained testing handle was rebound or addressed")
	}
	ordered := []*ast.FuncDecl{root}
	out.functions[root] = true
	var erfOperation string
	for i := 0; i < len(ordered); i++ {
		fn := ordered[i]
		if fn.Recv != nil || sp.hasGoto[fn] || externalMathFunctionDirective(fn) {
			return nil, externalMathError(fn, "unsupported receiver, jump or directive in retained scalar closure")
		}
		if fn != root {
			f, _ := p.Info.Defs[fn.Name].(*types.Func)
			if f == nil || !externalMathHelperSignature(f.Type().(*types.Signature)) {
				return nil, externalMathError(fn, "retained helper needs an ordinary scalar signature")
			}
		}
		var problem error
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if problem != nil {
				return false
			}
			switch x := node.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt, *ast.FuncLit, *ast.TypeSwitchStmt:
				problem = externalMathError(node, "scalar external test does not model asynchronous or escaped effects")
			case *ast.CallExpr:
				if f := externalCanonicalMathCall(p, stock, x); f != nil {
					// The selected external unit pins Exp/Pow, not the
					// additional transcendental Example providers.
					if operation := nativeExpExternalOp(stock, f, x); operation == "exp" || operation == "pow" {
						if fn != root {
							problem = externalMathError(x, "only the startup-owned test root may call Exp/Pow")
							return false
						}
						out.powers[x] = operation
					} else if operation := nativeStockErfOperation(stock, f); operation != "" {
						if fn != root || x.Ellipsis.IsValid() || len(x.Args) != 1 ||
							(erfOperation == "" && !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockErfPins)) {
							problem = externalMathError(x, "Erf or Erfc requires its exact selected root and pinned portable source")
							return false
						}
						if erfOperation != "" && erfOperation != operation {
							problem = externalMathError(x, "selected root mixes distinct stock Erf and Erfc operations")
							return false
						}
						erfOperation = operation
						out.erfs[x] = operation
					} else if fn == root && out.noteStockExternalErfinv(c,x,f) {
						// Complete original forward/inverse round-trip pairs.
					} else if f.Name() == "Gamma" && fn == root && out.noteGamma(c, x, f) {
						// Only the exact tested root consumes native Gamma's early Exp/Pow mode.
					} else if fn == root && out.noteExternalMathLgamma(c, x, f) {
						// True selected rooted tuple leaf; next stage binds immutable dependencies.
					} else if fn == root && out.noteExternalMathBessel(c, x, f) {
						// The same checked paired Sincos/Log must be installed before emission.
					} else if fn == root && out.besselOp != "" && f.Name() == "Inf" &&
						externalMathGoSignature(f, []types.BasicKind{types.Int}, types.Float64) {
						// Stock scalar comparison peer of an already checked family.
					} else if fn == root && out.noteStockExternalScaleCall(c, x, f) {
						// Retain the actual typed binary64 scaling call. The
						// complete census distinguishes Ldexp-only from a Log2 peer.
					} else if fn == root && out.fma != nil && x == out.fma.direct && f == out.fma.callee {
						// Selected stock direct FMA and lexical argument rows are checked separately.
					} else if fn == root && out.noteStockExternalLogCall(c, x, f) {
						// Checked stateless logarithms and their exact scalar peers.
					} else if f.Name() == "Signbit" && externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Bool) &&
						externalMathStableSignbit(sp, x) {
						out.signbits[x] = true
					} else if out.gamma != nil && f.Name() == "IsInf" &&
						externalMathGoSignature(f, []types.BasicKind{types.Float64, types.Int}, types.Bool) {
						// Only the proved Gamma closure needs infinity classification here.
					} else if f.Name() != "IsNaN" || !externalMathGoSignature(f, []types.BasicKind{types.Float64}, types.Bool) {
						problem = externalMathError(x, "unproved selected stock math operation")
						return false
					}
					out.mathCalls[x] = f
				} else if fn == root && out.fma != nil && x == out.fma.portable {
					// The already-checked immutable package function value is retained.
				} else if !externalMathLocalCall(p, x, decls, handle) {
					problem = externalMathError(x, "selected closure has an unproved testing, helper or builtin call")
				}
			case *ast.Ident:
				obj := p.Info.Uses[x]
				switch o := obj.(type) {
				case *types.Func:
					if o.Pkg() == p.Type && decls[o] != nil {
						call, _ := sp.parent[x].(*ast.CallExpr)
						if call == nil || call.Fun != x || call.Ellipsis.IsValid() {
							problem = externalMathError(x, "retained helper needs a checked direct call")
							return false
						}
						d := decls[o]
						if !out.functions[d] {
							out.functions[d] = true
							ordered = append(ordered, d)
						}
					}
					if o.Pkg() == stock {
						call, _ := sp.parent[x].(*ast.CallExpr)
						if call == nil || call.Fun != x || out.mathCalls[call] != o {
							problem = externalMathError(x, "uncertified stock function value or call")
						}
					}
				case *types.Var:
					if out.fma != nil && o == out.fma.alias {
						// No alias/formal-use of this exact typed slot besides its selected call.
						if fn != root || ast.Unparen(out.fma.portable.Fun) != x {
							problem = externalMathError(x, "portable FMA escaped its checked call")
						}
						break
					}
					if s := vars[o]; s != nil {
						t := out.tables[o]
						if t == nil {
							t = out.scalarTable(o, s, vars)
						}
						if t == nil || !out.noteTableRead(sp, x, t) {
							problem = externalMathError(x, "selected package state is not a closed read-only scalar table")
							return false
						}
						if t.record != nil {
							out.keptRowTypes[t.record] = true
						}
						out.tables[o] = t
					}
				case *types.TypeName:
					if o.Pkg() == p.Type && o.Parent() == p.Type.Scope() {
						problem = externalMathError(x, "retained closure needs a package-defined type outside the scalar profile")
					}
				}
			}
			return problem == nil
		})
		if problem != nil {
			return nil, problem
		}
	}
	noninline := map[*ast.Comment]bool{}
	for _, f := range decls {
		if !out.functions[f] && f.Doc != nil {
			for _, comment := range f.Doc.List {
				if comment.Text == "//go:noinline" {
					noninline[comment] = true
				}
			}
		}
	}
	for _, file := range p.Files {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") && !noninline[comment] {
					return nil, externalMathError(comment, "unproved original stock test directive")
				}
			}
		}
	}
	// Use the actual checker order, not the source traversal order. The Rust
	// selected-root prelude forces each real slot before entering the root.
	for _, init := range p.Info.InitOrder {
		for _, v := range init.Lhs {
			if t := out.tables[v]; t != nil {
				if init.Rhs != t.literal || len(init.Lhs) != 1 {
					return nil, externalMathError(init.Rhs, "retained table initialization was not independently scheduled")
				}
				out.order = append(out.order, t)
			}
		}
	}
	if len(out.order) != len(out.tables) || !out.classifyStockExternalScale() || !out.completeStockExternalMathFamily() {
		return nil, externalMathError(root, "incomplete initialized binary64 operation and table graph")
	}
	return out, nil
}

func externalMathHelperSignature(s *types.Signature) bool {
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Results().Len() != 1 {
		return false
	}
	for _, tuple := range []*types.Tuple{s.Params(), s.Results()} {
		for i := 0; i < tuple.Len(); i++ {
			v := tuple.At(i).Type()
			if !types.Identical(v, types.Typ[types.Float64]) && !types.Identical(v, types.Typ[types.Bool]) &&
				!types.Identical(v, types.Typ[types.Int]) {
				return false
			}
		}
	}
	return true
}

func externalMathLocalCall(p *Package, call *ast.CallExpr, decls map[*types.Func]*ast.FuncDecl, handle *types.Var) bool {
	if call.Ellipsis.IsValid() {
		return false
	}
	if p.Info.Types[call.Fun].IsType() {
		t := p.Info.TypeOf(call)
		b, _ := t.(*types.Basic)
		return len(call.Args) == 1 && b != nil && b.Info()&(types.IsInteger|types.IsFloat|types.IsBoolean) != 0
	}
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if p.Info.Uses[f] == types.Universe.Lookup("len") {
			return len(call.Args) == 1
		}
		fn, _ := p.Info.Uses[f].(*types.Func)
		return fn != nil && fn.Pkg() == p.Type && decls[fn] != nil
	case *ast.SelectorExpr:
		recv, _ := ast.Unparen(f.X).(*ast.Ident)
		sel := p.Info.Selections[f]
		if recv == nil || p.Info.Uses[recv] != handle || sel == nil || sel.Kind() != types.MethodVal {
			return false
		}
		fn, _ := sel.Obj().(*types.Func)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "testing" ||
			(fn.Name() != "Errorf" && fn.Name() != "Fatalf" && fn.Name() != "Logf") {
			return false
		}
		ptr, _ := handle.Type().(*types.Pointer)
		if ptr == nil {
			return false
		}
		n, _ := ptr.Elem().(*types.Named)
		if n == nil || n.Obj() != fn.Pkg().Scope().Lookup("T") {
			return false
		}
		method := types.NewMethodSet(handle.Type()).Lookup(nil, fn.Name())
		return method != nil && method.Obj() == fn
	}
	return false
}

func externalMathFunctionDirective(d *ast.FuncDecl) bool {
	if d.Doc == nil {
		return false
	}
	for _, l := range d.Doc.List {
		if strings.HasPrefix(l.Text, "//go:") {
			return true
		}
	}
	return false
}

func externalMathScalarRecord(p *Package, row *ast.TypeSpec) *types.Named {
	if row.Assign.IsValid() || row.TypeParams != nil {
		return nil
	}
	if _, ok := row.Type.(*ast.StructType); !ok {
		return nil
	}
	o, _ := p.Info.Defs[row.Name].(*types.TypeName)
	if o == nil || o.Pkg() != p.Type || o.Parent() != p.Type.Scope() || o.Exported() {
		return nil
	}
	n, _ := o.Type().(*types.Named)
	if n == nil || n.Obj() != o || n.NumMethods() != 0 {
		return nil
	}
	rec, _ := n.Underlying().(*types.Struct)
	if rec == nil || rec.NumFields() < 1 || rec.NumFields() > 4 {
		return nil
	}
	for i := 0; i < rec.NumFields(); i++ {
		f := rec.Field(i)
		if f.Embedded() || f.Name() == "_" || rec.Tag(i) != "" ||
			!types.Identical(f.Type(), types.Typ[types.Float64]) && !types.Identical(f.Type(), types.Typ[types.Int]) {
			return nil
		}
	}
	return n
}

func externalMathGoSignature(fn *types.Func, params []types.BasicKind, result types.BasicKind) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return false
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != len(params) || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[result]) {
		return false
	}
	for i, t := range params {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[t]) {
			return false
		}
	}
	return true
}

func externalCanonicalMathCall(p *Package, stock *types.Package, call *ast.CallExpr) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil {
		return nil
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != stock || stock.Scope().Lookup(fn.Name()) != fn ||
		len(call.Args) != fn.Type().(*types.Signature).Params().Len() {
		return nil
	}
	return fn
}

func externalMathStableSignbit(sp *nativeIEEESignProof, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	arg := sp.variable(call.Args[0], false)
	if arg == nil || sp.unstable[arg] {
		return false
	}
	for node := sp.parent[call]; node != nil; node = sp.parent[node] {
		switch a := node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		case *ast.CaseClause:
			block, _ := sp.parent[a].(*ast.BlockStmt)
			s, _ := sp.parent[block].(*ast.SwitchStmt)
			if s == nil || s.Init != nil || s.Tag != nil || len(a.List) != 1 {
				return false
			}
			guard, _ := ast.Unparen(a.List[0]).(*ast.BinaryExpr)
			if guard == nil || guard.Op != token.EQL {
				return false
			}
			x, y := sp.variable(guard.X, false), sp.variable(guard.Y, false)
			if x == nil || y == nil || sp.unstable[x] || sp.unstable[y] || (arg != x && arg != y) ||
				!types.Identical(x.Type(), types.Typ[types.Float64]) || !types.Identical(y.Type(), types.Typ[types.Float64]) {
				return false
			}
			for _, earlier := range block.List {
				if earlier == a {
					return true
				}
				clause, _ := earlier.(*ast.CaseClause)
				if clause == nil {
					return false
				}
				for _, st := range clause.Body {
					if br, ok := st.(*ast.BranchStmt); ok && br.Tok == token.FALLTHROUGH {
						return false
					}
				}
			}
			return false
		}
	}
	return false
}

func (q *stockExternalMathPlan) inertInitializer(x ast.Expr, vars map[*types.Var]*ast.ValueSpec, discard bool, budget, readerOrdinal int) bool {
	if x == nil || budget <= 0 {
		return false
	}
	p := q.pkg
	x = ast.Unparen(x)
	if p.Info.Types[x].Value != nil {
		return true
	}
	sub := func(y ast.Expr) bool { return q.inertInitializer(y, vars, discard, budget-1, readerOrdinal) }
	switch n := x.(type) {
	case *ast.Ident:
		o := p.Info.Uses[n]
		_, isFunc := o.(*types.Func)
		// Forming an opaque function value never invokes it.
		if !discard {
			return false
		}
		if v, ok := o.(*types.Var); ok {
			return q.inertOmittedFloatBitsRead(v, vars, readerOrdinal)
		}
		return o == types.Universe.Lookup("nil") ||
			isFunc && o.Pkg() == q.stock && q.stock.Scope().Lookup(o.Name()) == o
	case *ast.UnaryExpr:
		switch n.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return sub(n.X)
		}
	case *ast.BinaryExpr:
		switch n.Op {
		case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT,
			token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return sub(n.X) && sub(n.Y)
		case token.QUO:
			return goFloat64(p.Info.TypeOf(n)) && sub(n.X) && sub(n.Y)
		}
	case *ast.CompositeLit:
		for _, child := range n.Elts {
			value := child
			if kv, ok := child.(*ast.KeyValueExpr); ok {
				// The checker guarantees record field names and constant
				// in-bounds array keys. Map-key construction is not implied.
				switch p.Info.TypeOf(n).Underlying().(type) {
				case *types.Struct, *types.Array, *types.Slice:
					value = kv.Value
				default:
					return false
				}
			}
			if !sub(value) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			return false
		}
		if p.Info.Types[n.Fun].IsType() && len(n.Args) == 1 {
			t, _ := p.Info.TypeOf(n).Underlying().(*types.Basic)
			return t != nil && t.Info()&(types.IsInteger|types.IsFloat) != 0 && sub(n.Args[0])
		}
		if f := externalCanonicalMathCall(p, q.stock, n); f != nil {
			var ok bool
			switch f.Name() {
			case "Inf":
				ok = externalMathGoSignature(f, []types.BasicKind{types.Int}, types.Float64)
			case "NaN":
				ok = externalMathGoSignature(f, nil, types.Float64)
			case "Copysign", "Nextafter":
				ok = externalMathGoSignature(f, []types.BasicKind{types.Float64, types.Float64}, types.Float64)
				// The retained initializer exposes signs and bits through
				// later exact comparisons; these original operands are constants.
				ok = ok && (discard || p.Info.Types[n.Args[0]].Value != nil && p.Info.Types[n.Args[1]].Value != nil)
			case "Float64frombits":
				ok = discard && externalMathGoSignature(f, []types.BasicKind{types.Uint64}, types.Float64)
			}
			if !ok {
				return false
			}
			for _, y := range n.Args {
				if !sub(y) {
					return false
				}
			}
			if !discard {
				q.mathCalls[n] = f
			}
			return true
		}
		// A discarded append may still mutate retained backing. A matching
		// fresh dense slice literal has len==cap, so adding any row must
		// allocate rather than write its source, even if other globals read it.
		id, _ := ast.Unparen(n.Fun).(*ast.Ident)
		if !discard || id == nil || p.Info.Uses[id] != types.Universe.Lookup("append") || len(n.Args) < 2 {
			return false
		}
		base, _ := ast.Unparen(n.Args[0]).(*ast.Ident)
		if base == nil {
			return false
		}
		v, _ := p.Info.Uses[base].(*types.Var)
		s := vars[v]
		if s == nil || len(s.Names) != 1 || len(s.Values) != 1 {
			return false
		}
		lit, _ := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
		if lit == nil {
			return false
		}
		if _, ok := p.Info.TypeOf(lit).Underlying().(*types.Slice); !ok || !sub(lit) {
			return false
		}
		for _, arg := range n.Args[1:] {
			if !sub(arg) {
				return false
			}
		}
		return true
	}
	return false
}

// Reading a previously initialized private binary64 scalar contributes no
// effect to an omitted initializer when the scalar's exact canonical bitcast
// is itself inert. No storage, alias or bit-observation support follows for
// a live table or selected test function.
func (q *stockExternalMathPlan) inertOmittedFloatBitsRead(v *types.Var, vars map[*types.Var]*ast.ValueSpec, readerOrdinal int) bool {
	s := vars[v]
	if s == nil || v.Pkg() != q.pkg.Type || v.Parent() != q.pkg.Type.Scope() || v.Exported() ||
		!types.Identical(v.Type(), types.Typ[types.Float64]) ||
		len(s.Names) != 1 || len(s.Values) != 1 || q.pkg.Info.Defs[s.Names[0]] != v {
		return false
	}
	before := q.initOrdinals[s.Values[0]]
	if before == 0 || before >= readerOrdinal {
		return false
	}
	n, _ := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if n == nil || len(n.Args) != 1 {
		return false
	}
	f := externalCanonicalMathCall(q.pkg, q.stock, n)
	return f != nil && f.Name() == "Float64frombits" &&
		externalMathGoSignature(f, []types.BasicKind{types.Uint64}, types.Float64) &&
		q.pkg.Info.Types[n.Args[0]].Value != nil
}

func (q *stockExternalMathPlan) scalarTable(v *types.Var, s *ast.ValueSpec, vars map[*types.Var]*ast.ValueSpec) *externalMathTable {
	if len(s.Names) != 1 || len(s.Values) != 1 {
		return nil
	}
	sl, _ := v.Type().(*types.Slice)
	lit, _ := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if sl == nil || lit == nil || len(lit.Elts) == 0 || len(lit.Elts) > 4096 || !types.Identical(v.Type(), q.pkg.Info.TypeOf(lit)) {
		return nil
	}
	elem := sl.Elem()
	var record *ast.TypeSpec
	if n, ok := elem.(*types.Named); ok {
		record = q.scalarRecords[n]
		if record == nil {
			return nil
		}
		f := n.Underlying().(*types.Struct).NumFields()
		if len(lit.Elts)*f > 8192 {
			return nil
		}
		for _, x := range lit.Elts {
			row, _ := ast.Unparen(x).(*ast.CompositeLit)
			if row == nil || !types.Identical(q.pkg.Info.TypeOf(row), n) || len(row.Elts) != f {
				return nil
			}
			for _, value := range row.Elts {
				if _, keyed := value.(*ast.KeyValueExpr); keyed {
					return nil
				}
			}
		}
	} else if a, ok := elem.(*types.Array); ok {
		if a.Len() < 1 || a.Len() > 8 || a.Len()*int64(len(lit.Elts)) > 8192 || !types.Identical(a.Elem(), types.Typ[types.Float64]) {
			return nil
		}
		for _, row := range lit.Elts {
			items, _ := ast.Unparen(row).(*ast.CompositeLit)
			if items == nil || int64(len(items.Elts)) != a.Len() {
				return nil
			}
			for _, x := range items.Elts {
				if _, keyed := x.(*ast.KeyValueExpr); keyed {
					return nil
				}
			}
		}
	} else if !types.Identical(elem, types.Typ[types.Float64]) {
		return nil
	}
	for _, x := range lit.Elts {
		if _, keyed := x.(*ast.KeyValueExpr); keyed || !q.inertInitializer(x, vars, false, 32, 0) {
			return nil
		}
	}
	return &externalMathTable{variable: v, spec: s, literal: lit, elem: elem, record: record}
}

// The new record projection is a same-owner field read, never a row
// handle. In particular, allowing scalar row ranges does not admit record
// ranges, addresses, row slices, or assignment targets.
func (q *stockExternalMathPlan) noteTableRead(sp *nativeIEEESignProof, id *ast.Ident, table *externalMathTable) bool {
	unparenParent := func(start ast.Node) (ast.Node, ast.Node) {
		parent := sp.parent[start]
		for {
			if _, ok := parent.(*ast.ParenExpr); !ok {
				return start, parent
			}
			start, parent = parent, sp.parent[parent]
		}
	}
	child, parent := unparenParent(id)
	if call, ok := parent.(*ast.CallExpr); ok {
		f, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if f != nil && q.pkg.Info.Uses[f] == types.Universe.Lookup("len") && len(call.Args) == 1 && call.Args[0] == child {
			q.lengths[call] = table
			return true
		}
	}
	if r, ok := parent.(*ast.RangeStmt); ok && r.X == child && table.record == nil && q.noteTableRange(r, table) {
		return true
	}
	index, _ := parent.(*ast.IndexExpr)
	if index == nil || index.X != child {
		return false
	}
	leaf, user := unparenParent(index)
	if table.record != nil {
		s, _ := user.(*ast.SelectorExpr)
		if s == nil || s.X != leaf {
			return false
		}
		sel := q.pkg.Info.Selections[s]
		if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 ||
			!types.Identical(sel.Recv(), table.elem) {
			return false
		}
		leaf, user = unparenParent(s)
	} else if n, ok := user.(*ast.IndexExpr); ok && n.X == leaf {
		leaf, user = unparenParent(n)
	}
	switch n := user.(type) {
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == leaf {
				return false
			}
		}
	case *ast.IncDecStmt, *ast.SliceExpr:
		return false
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return false
		}
	case *ast.RangeStmt:
		if n.Key == leaf || n.Value == leaf {
			return false
		}
	}
	q.indexes[index] = table
	return true
}

// Only local per-iteration identifiers acquire scalar or fixed-array copies.
// The retained call closure proves that no alias can mutate the source table
// or its header. Sampling one copied row per iteration preserves the original
// Go reads, with no Rust borrow spanning the body.
func (q *stockExternalMathPlan) noteTableRange(st *ast.RangeStmt, table *externalMathTable) bool {
	if st.Tok != token.DEFINE || st.Key == nil || st.Value == nil {
		return false
	}
	id, keyOK := st.Key.(*ast.Ident)
	value, valueOK := st.Value.(*ast.Ident)
	if !keyOK || !valueOK || value.Name == "_" {
		return false
	}
	if id.Name != "_" {
		v, _ := q.pkg.Info.Defs[id].(*types.Var)
		if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) {
			return false
		}
	}
	v, _ := q.pkg.Info.Defs[value].(*types.Var)
	if v == nil || !types.Identical(v.Type(), table.elem) {
		return false
	}
	q.ranges[st] = table
	return true
}
