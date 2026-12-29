package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Trace builtin cap from checked byte-slice expressions through ordinary
// header expressions and typed declarations. This is separate from the
// broader capacity guards that come with specific frontend features.
type explicitByteCapacity struct {
	from           map[any][]byteCapEdge // expression or checked variable receiving a header
	caps           []ast.Expr
	closures       map[*types.Var]*types.Signature
	callFrames     map[*ast.CallExpr]*types.Signature
	variadicBodies map[*types.Signature]bool
	captureRefs    map[any]*types.Signature
	opaque         map[any]bool
	storageReads   map[any]types.Type
	storageWrites  []types.Type
}

type byteCapEdge struct {
	source any
	call   *ast.CallExpr
	enter  bool // walking backwards from a call result into its callee
}

type byteCapResult struct {
	call  *ast.CallExpr
	index int
}

func byteHeaderType(t types.Type) bool {
	if t == nil {
		return false
	}
	s, ok := t.Underlying().(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.Byte])
}

func headerCarrier(t types.Type, depth int) bool {
	if t == nil || depth == 0 {
		return false
	}
	if byteHeaderType(t) {
		return true
	}
	switch t := t.Underlying().(type) {
	case *types.Slice:
		return headerCarrier(t.Elem(), depth-1)
	case *types.Array:
		return headerCarrier(t.Elem(), depth-1)
	case *types.Map:
		return headerCarrier(t.Elem(), depth-1)
	}
	return false
}

// Use the stored header's type rather than the containing type: a
// slice made from an array can write the same storage as the array.
func storedByteHeaderType(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	var elem types.Type
	switch t := t.Underlying().(type) {
	case *types.Slice:
		elem = t.Elem()
	case *types.Array:
		elem = t.Elem()
	case *types.Map:
		elem = t.Elem()
	}
	if headerCarrier(elem, 8) {
		return elem
	}
	return nil
}

func (g *explicitByteCapacity) storageWrite(t types.Type) {
	if elem := storedByteHeaderType(t); elem != nil {
		for _, prior := range g.storageWrites {
			if types.Identical(prior, elem) {
				return
			}
		}
		g.storageWrites = append(g.storageWrites, elem)
	}
}

func byteCapOperand(info *types.Info, call *ast.CallExpr) ast.Expr {
	if len(call.Args) != 1 || !capBuiltin(info, call) || !byteHeaderType(info.TypeOf(call.Args[0])) {
		return nil
	}
	return ast.Unparen(call.Args[0])
}

func capBuiltin(info *types.Info, call *ast.CallExpr) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	return ok && info.ObjectOf(id) == types.Universe.Lookup("cap")
}

func (g *explicitByteCapacity) edge(dst, src any) {
	if dst != nil && src != nil {
		g.from[dst] = append(g.from[dst], byteCapEdge{source: src})
	}
}

func (g *explicitByteCapacity) linkCall(dst, src any, call *ast.CallExpr, enter bool) {
	g.from[dst] = append(g.from[dst], byteCapEdge{source: src, call: call, enter: enter})
}

func headerVar(info *types.Info, x ast.Expr) *types.Var {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	if sel, ok := ast.Unparen(x).(*ast.SelectorExpr); ok {
		v, _ := info.ObjectOf(sel.Sel).(*types.Var)
		return v
	}
	return nil
}

func byteCapFunc(info *types.Info, call *ast.CallExpr) *types.Signature {
	var fn *types.Func
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = info.ObjectOf(f).(*types.Func)
	case *ast.SelectorExpr:
		fn, _ = info.ObjectOf(f.Sel).(*types.Func)
	case *ast.FuncLit:
		s, _ := info.TypeOf(f).(*types.Signature)
		return s
	}
	if fn == nil {
		return nil
	}
	s := fn.Type().(*types.Signature)
	if s.TypeParams().Len() != 0 {
		return nil
	}
	return s
}

func (g *explicitByteCapacity) callee(info *types.Info, call *ast.CallExpr) *types.Signature {
	if sig := byteCapFunc(info, call); sig != nil {
		// Do not replace opaque provenance for a native adapter
		// or other variadic declaration whose body we did not load.
		if !sig.Variadic() || g.variadicBodies[sig] {
			return sig
		}
		return nil
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		v, _ := info.ObjectOf(id).(*types.Var)
		return g.closures[v]
	}
	return nil
}

func (g *explicitByteCapacity) bindClosures(info *types.Info, file *ast.File) {
	add := func(lhs ast.Expr, rhs ast.Expr) {
		id, ok := ast.Unparen(lhs).(*ast.Ident)
		lit, literal := ast.Unparen(rhs).(*ast.FuncLit)
		if !ok || !literal {
			return
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		if v != nil && v.Parent() != v.Pkg().Scope() {
			s, _ := info.TypeOf(lit).(*types.Signature)
			if old := g.closures[v]; old != nil && old != s {
				g.opaque[v] = true
			}
			g.closures[v] = s
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if f, ok := info.ObjectOf(n.Name).(*types.Func); ok && n.Body != nil {
				if sig, ok := f.Type().(*types.Signature); ok && sig.Variadic() {
					g.variadicBodies[sig] = true
				}
			}
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i, lhs := range n.Lhs {
					add(lhs, n.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				for i, lhs := range n.Names {
					add(lhs, n.Values[i])
				}
			}
		}
		return true
	})
}

func (g *explicitByteCapacity) values(info *types.Info, values []ast.Expr, arity int) []any {
	if len(values) == 1 && arity > 1 {
		if call, ok := ast.Unparen(values[0]).(*ast.CallExpr); ok {
			if sig := g.callee(info, call); sig != nil && sig.Results().Len() == arity {
				out := make([]any, arity)
				for j := range out {
					slot := byteCapResult{call: call, index: j}
					out[j] = slot
					g.linkCall(slot, sig.Results().At(j), call, true)
				}
				return out
			}
		}
	}
	out := make([]any, len(values))
	for j := range out {
		out[j] = ast.Unparen(values[j])
	}
	return out
}

// Observe fixed formals of checked variadic functions as ordinary call
// slots. The packed tail may hold either a spread header or byte headers
// stored as separate operands; use the checked formal's type for both.
func (g *explicitByteCapacity) callInputs(info *types.Info, call *ast.CallExpr, sig *types.Signature) {
	arity := len(call.Args)
	if arity == 1 {
		if tuple, ok := info.TypeOf(call.Args[0]).(*types.Tuple); ok {
			arity = tuple.Len()
		}
	}
	inputs := g.values(info, call.Args, arity)
	if f, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sig.Recv() != nil {
		if sel := info.Selections[f]; sel != nil {
			switch sel.Kind() {
			case types.MethodVal:
				if headerCarrier(sig.Recv().Type(), 8) {
					g.linkCall(sig.Recv(), ast.Unparen(f.X), call, false)
				}
			case types.MethodExpr:
				if len(inputs) == 0 {
					return
				}
				if headerCarrier(sig.Recv().Type(), 8) {
					g.linkCall(sig.Recv(), inputs[0], call, false)
				}
				inputs = inputs[1:]
			}
		}
	}
	fixed := sig.Params().Len()
	if sig.Variadic() {
		fixed--
	}
	if len(inputs) < fixed || (!sig.Variadic() && len(inputs) != fixed) {
		return
	}
	for i, input := range inputs {
		j := i
		if i >= fixed {
			j = fixed
		}
		if param := sig.Params().At(j); headerCarrier(param.Type(), 8) {
			g.linkCall(param, input, call, false)
		}
	}
}

// A captured variable belongs to the callable that lexically declares it,
// not to the closure invoking another closure. Its owner is the innermost
// enclosing declaration or literal that actually contains its Go position.
func (g *explicitByteCapacity) captureRef(info *types.Info, x ast.Expr, v *types.Var, ancestors []ast.Node) {
	if _, id := x.(*ast.Ident); !id || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() {
		return
	}
	captured := false
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch f := ancestors[i].(type) {
		case *ast.FuncDecl:
			if captured {
				var owner *types.Signature
				if f.Pos() <= v.Pos() && v.Pos() < f.End() {
					if fn, ok := info.ObjectOf(f.Name).(*types.Func); ok {
						owner, _ = fn.Type().(*types.Signature)
					}
				}
				g.captureRefs[x] = owner
			}
			return
		case *ast.FuncLit:
			if v.Pos() < f.Pos() || v.Pos() >= f.End() {
				captured = true
				continue
			}
			if captured {
				owner, _ := info.TypeOf(f).(*types.Signature)
				g.captureRefs[x] = owner
			}
			return
		}
	}
	if captured {
		g.captureRefs[x] = nil
	}
}

func (g *explicitByteCapacity) inspect(info *types.Info, file *ast.File) {
	var stack []ast.Node
	ast.Inspect(file, func(raw ast.Node) bool {
		if raw == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch n := raw.(type) {
		case *ast.CallExpr:
			if x := byteCapOperand(info, n); x != nil {
				g.caps = append(g.caps, x)
			}
			if len(n.Args) != 0 {
				if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
					switch info.ObjectOf(id) {
					case types.Universe.Lookup("append"):
						if headerCarrier(info.TypeOf(n), 8) {
							g.edge(n, ast.Unparen(n.Args[0]))
							if storedByteHeaderType(info.TypeOf(n)) != nil {
								for _, arg := range n.Args[1:] {
									g.edge(n, ast.Unparen(arg))
								}
								if len(n.Args) > 1 {
									g.storageWrite(info.TypeOf(n.Args[0]))
								}
							}
						}
					case types.Universe.Lookup("copy"):
						if len(n.Args) == 2 {
							g.storageWrite(info.TypeOf(n.Args[0]))
						}
					}
				}
				if info.Types[n.Fun].IsType() && byteHeaderType(info.TypeOf(n)) && byteHeaderType(info.TypeOf(n.Args[0])) {
					g.edge(n, ast.Unparen(n.Args[0]))
				}
			}
			if s := g.callee(info, n); s != nil {
				g.callFrames[n] = s
				g.callInputs(info, n, s)
				if s.Results().Len() == 1 && headerCarrier(s.Results().At(0).Type(), 8) {
					g.linkCall(n, s.Results().At(0), n, true)
					if fn := headerVar(info, n.Fun); fn != nil && g.opaque[fn] {
						g.opaque[n] = true
					}
				}
			} else if headerCarrier(info.TypeOf(n), 8) && !info.Types[n.Fun].IsType() {
				id, _ := ast.Unparen(n.Fun).(*ast.Ident)
				if info.ObjectOf(id) != types.Universe.Lookup("append") &&
					info.ObjectOf(id) != types.Universe.Lookup("make") {
					g.opaque[n] = true
				}
			}
		case *ast.Ident, *ast.SelectorExpr:
			x := raw.(ast.Expr)
			if v := headerVar(info, x); v != nil && headerCarrier(v.Type(), 8) {
				g.edge(x, v)
				g.captureRef(info, x, v, stack)
			}
		case *ast.SliceExpr:
			if headerCarrier(info.TypeOf(n.X), 8) && headerCarrier(info.TypeOf(n), 8) {
				g.edge(n, ast.Unparen(n.X))
			}
		case *ast.IndexExpr:
			if elem := storedByteHeaderType(info.TypeOf(n.X)); elem != nil && headerCarrier(info.TypeOf(n), 8) {
				g.edge(n, ast.Unparen(n.X))
				g.storageReads[n] = elem
			}
		case *ast.RangeStmt:
			if elem := storedByteHeaderType(info.TypeOf(n.X)); elem != nil {
				if v := headerVar(info, n.Value); v != nil && headerCarrier(v.Type(), 8) {
					g.edge(v, ast.Unparen(n.X))
					g.storageReads[v] = elem
				}
			}
		case *ast.StarExpr, *ast.TypeAssertExpr:
			if x := n.(ast.Expr); headerCarrier(info.TypeOf(x), 8) {
				g.opaque[x] = true
			}
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				values := g.values(info, n.Rhs, len(n.Lhs))
				for i, dst := range n.Lhs {
					if i >= len(values) {
						break
					}
					if v := headerVar(info, dst); v != nil && headerCarrier(v.Type(), 8) {
						g.edge(v, values[i])
					} else if ix, ok := ast.Unparen(dst).(*ast.IndexExpr); ok && headerCarrier(info.TypeOf(ix), 8) {
						g.storageWrite(info.TypeOf(ix.X))
						if owner := headerVar(info, ix.X); owner != nil {
							g.edge(owner, values[i])
						} else {
							g.opaque[ast.Unparen(ix.X)] = true
						}
					}
				}
			}
		case *ast.ValueSpec:
			values := g.values(info, n.Values, len(n.Names))
			for i, dst := range n.Names {
				if v := headerVar(info, dst); i < len(values) && v != nil && headerCarrier(v.Type(), 8) {
					g.edge(v, values[i])
				}
			}
		case *ast.ReturnStmt:
			var sig *types.Signature
			for i := len(stack) - 1; i >= 0 && sig == nil; i-- {
				switch f := stack[i].(type) {
				case *ast.FuncDecl:
					fn, _ := info.Defs[f.Name].(*types.Func)
					if fn != nil {
						sig, _ = fn.Type().(*types.Signature)
					}
				case *ast.FuncLit:
					sig, _ = info.TypeOf(f).(*types.Signature)
				}
			}
			if sig != nil {
				values := g.values(info, n.Results, sig.Results().Len())
				for i, src := range values {
					if i >= sig.Results().Len() {
						break
					}
					if v := sig.Results().At(i); headerCarrier(v.Type(), 8) {
						g.edge(v, src)
					}
				}
			}
		case *ast.CompositeLit:
			t := info.TypeOf(n)
			var record *types.Struct
			if t != nil {
				record, _ = t.Underlying().(*types.Struct)
			}
			if record == nil && headerCarrier(t, 8) {
				for _, src := range n.Elts {
					if pair, ok := src.(*ast.KeyValueExpr); ok {
						src = pair.Value
					}
					g.edge(n, ast.Unparen(src))
				}
			}
			if record != nil {
				for i, src := range n.Elts {
					if pair, ok := src.(*ast.KeyValueExpr); ok {
						if v := headerVar(info, pair.Key); v != nil && headerCarrier(v.Type(), 8) {
							g.edge(v, ast.Unparen(pair.Value))
						}
					} else if i < record.NumFields() {
						if v := record.Field(i); headerCarrier(v.Type(), 8) {
							g.edge(v, ast.Unparen(src))
						}
					}
				}
			}
		}
		stack = append(stack, raw)
		return true
	})
}

// The legacy graph may use none of the feature-specific checks. A direct
// observation of spare capacity still cannot be generated from a Go
// conversion whose allocation profile the compiler does not model.
// Exact typed cap sources and relevant opaque storage are checked; a proved
// unrelated cap and a contents-only conversion leave output unchanged.
func (c *Compiler) explicitByteCapacityReachability() (map[any]bool, bool) {
	hasCap, hasConversion := false, false
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					hasCap = hasCap || byteCapOperand(p.Info, call) != nil
					hasConversion = hasConversion || c.unmodeledStringByteCapacity(p, call)
				}
				return !hasCap || !hasConversion
			})
		}
	}
	if !hasCap || !hasConversion {
		return nil, false
	}
	graph := explicitByteCapacity{
		from: map[any][]byteCapEdge{}, closures: map[*types.Var]*types.Signature{}, opaque: map[any]bool{},
		storageReads: map[any]types.Type{},
		callFrames:   map[*ast.CallExpr]*types.Signature{}, captureRefs: map[any]*types.Signature{},
		variadicBodies: map[*types.Signature]bool{},
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			graph.bindClosures(p.Info, f)
		}
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			graph.inspect(p.Info, f)
		}
	}
	return graph.reachable()
}

func (c *Compiler) checkExplicitByteCapacity() {
	found, unknown := c.explicitByteCapacityReachability()
	if len(found) == 0 && !unknown {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			var decoderViews byteDecoderViewPass
			var parents []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					parents = parents[:len(parents)-1]
					return true
				}
				if call, ok := n.(*ast.CallExpr); ok && (found[call] || unknown) &&
					c.unmodeledStringByteCapacity(p, call) && !c.byteCapacityHidden(p, call, parents, &decoderViews) {
					if found[call] {
						c.bad(call.Pos(), "unsupported", "dynamic string-to-byte conversion reaches explicit cap with unmodeled slice capacity; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
					}
					c.bad(call.Pos(), "unsupported", "cannot rule out a dynamic string-to-byte conversion reaching explicit cap with unmodeled slice capacity; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
				}
				parents = append(parents, n)
				return true
			})
		}
	}
}

// Keep an ordinary call's returned header connected to that invocation's
// arguments, not to every other use of the same helper. A cap inside a
// function starts with no known caller and correctly explores all calls.
// Recursive/deep chains fall back to the conservative context-free walk.
func (g *explicitByteCapacity) reachable() (map[any]bool, bool) {
	type context struct {
		parent *context
		call   *ast.CallExpr
	}
	type state struct {
		node  any
		stack *context
	}
	interned := map[context]*context{}
	opaque := &context{}
	seen := map[state]bool{}
	found := map[any]bool{}
	unknown := false
	todo := make([]state, 0, len(g.caps))
	for _, x := range g.caps {
		todo = append(todo, state{node: x})
	}
	wide := false
	for len(todo) != 0 {
		// Bound compiler work on branching call graphs, not just
		// recursion depth. Falling back can only add source edges.
		if !wide && len(seen) > 8*len(g.from)+1024 {
			wide = true
			seen = map[state]bool{}
			interned = nil
			todo = todo[:0]
			for _, x := range g.caps {
				todo = append(todo, state{node: x, stack: opaque})
			}
		}
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[p] {
			continue
		}
		seen[p] = true
		found[p.node] = true
		unknown = unknown || g.opaque[p.node]
		if read := g.storageReads[p.node]; !unknown && read != nil {
			// Writes may change an alias's backing storage
			// without rebinding the alias's own header.
			// Without an alias proof, treat such provenance as opaque.
			for _, written := range g.storageWrites {
				if types.Identical(read, written) {
					unknown = true
					break
				}
			}
		}
		for _, edge := range g.from[p.node] {
			stack := p.stack
			if owner, captured := g.captureRefs[p.node]; captured && stack != nil && stack != opaque {
				// Backward along a returned closure call there may be more
				// than one sibling closure frame before reaching the actual
				// owner's invocation. Untyped/untracked owners fall back to
				// considering every argument path, never dropping one.
				stack = opaque
				for at := p.stack; at != nil && at != opaque && owner != nil; at = at.parent {
					if g.callFrames[at.call] == owner {
						stack = at
						break
					}
				}
			}
			// A field represents shared storage rather than one
			// call frame. Do not match a field's writer to its reader.
			if v, ok := edge.source.(*types.Var); ok && v.IsField() {
				stack = opaque
			}
			if edge.call != nil && stack != opaque {
				if edge.enter {
					depth := 0
					for at := stack; at != nil; at = at.parent {
						depth++
						if at.call == edge.call || depth >= 24 {
							stack = opaque
							break
						}
					}
					if stack != opaque {
						key := context{parent: stack, call: edge.call}
						entry := interned[key]
						if entry == nil {
							entry = &key
							interned[key] = entry
						}
						stack = entry
					}
				} else if stack != nil {
					if stack.call != edge.call {
						continue
					}
					stack = stack.parent
				}
			}
			todo = append(todo, state{node: edge.source, stack: stack})
		}
	}
	return found, unknown
}
