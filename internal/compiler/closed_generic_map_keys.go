package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const closedGenericMapKeysFeature = "closed generic map key collection"

type closedGenericMapKeysDecl struct {
	appendKey *ast.CallExpr
	collect   *ast.CallExpr
	child     *types.Func
	sort      *ast.CallExpr
}

// M must be the parameter constrained by ~map[K]V, not an arbitrary
// representation or a concrete alias with additional methods.
func closedGenericMapKeysHeader(sig *types.Signature) (*types.TypeParamList, *types.Var) {
	args := sig.TypeParams()
	if sig.Recv() != nil || sig.Variadic() || args.Len() != 3 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return nil, nil
	}
	m := sig.Params().At(0)
	result, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Slice)
	bound, _ := args.At(0).Constraint().Underlying().(*types.Interface)
	if !types.Identical(m.Type(), args.At(0)) || result == nil || !types.Identical(result.Elem(), args.At(1)) ||
		bound == nil || bound.NumMethods() != 0 || bound.NumEmbeddeds() != 1 {
		return nil, nil
	}
	u, _ := bound.EmbeddedType(0).(*types.Union)
	if u == nil || u.Len() != 1 || !u.Term(0).Tilde() {
		return nil, nil
	}
	a, _ := types.Unalias(u.Term(0).Type()).(*types.Map)
	if a == nil || !types.Identical(a.Key(), args.At(1)) || !types.Identical(a.Elem(), args.At(2)) {
		return nil, nil
	}
	return args, m
}

func closedMapKeysRef(p *Package, x ast.Expr, want types.Object) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && want != nil && p.Info.ObjectOf(id) == want
}

func closedMapKeysBuiltin(p *Package, x ast.Expr, name string, arity int) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || len(call.Args) != arity || call.Ellipsis.IsValid() ||
		!closedMapKeysRef(p, call.Fun, types.Universe.Lookup(name)) {
		return nil
	}
	return call
}

func closedMapKeysStart(p *Package, f *ast.FuncDecl, result types.Type) (*types.Var, ast.Expr) {
	if f.Body == nil || len(f.Body.List) != 3 {
		return nil, nil
	}
	init, _ := f.Body.List[0].(*ast.AssignStmt)
	last, _ := f.Body.List[2].(*ast.ReturnStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
		last == nil || len(last.Results) != 1 {
		return nil, nil
	}
	id, _ := init.Lhs[0].(*ast.Ident)
	v, _ := p.Info.Defs[id].(*types.Var)
	if v == nil || v.Name() == "_" || !types.Identical(v.Type(), result) ||
		!closedMapKeysRef(p, last.Results[0], v) {
		return nil, nil
	}
	return v, init.Rhs[0]
}

func proveClosedMapKeyCollector(p *Package, f *ast.FuncDecl, input *types.Var, result types.Type) *closedGenericMapKeysDecl {
	out, x := closedMapKeysStart(p, f, result)
	if out == nil {
		return nil
	}
	makeSlice := closedMapKeysBuiltin(p, x, "make", 3)
	if makeSlice == nil || !p.Info.Types[makeSlice.Args[0]].IsType() ||
		!types.Identical(p.Info.TypeOf(makeSlice.Args[0]), result) {
		return nil
	}
	zero := p.Info.Types[makeSlice.Args[1]].Value
	count := closedMapKeysBuiltin(p, makeSlice.Args[2], "len", 1)
	if zero == nil || zero.Kind() != constant.Int || constant.Sign(zero) != 0 ||
		count == nil || !closedMapKeysRef(p, count.Args[0], input) {
		return nil
	}
	loop, _ := f.Body.List[1].(*ast.RangeStmt)
	if loop == nil || loop.Tok != token.DEFINE || loop.Value != nil ||
		!closedMapKeysRef(p, loop.X, input) || len(loop.Body.List) != 1 {
		return nil
	}
	id, _ := loop.Key.(*ast.Ident)
	key, _ := p.Info.Defs[id].(*types.Var)
	write, _ := loop.Body.List[0].(*ast.AssignStmt)
	if key == nil || key.Name() == "_" || write == nil || write.Tok != token.ASSIGN ||
		len(write.Lhs) != 1 || len(write.Rhs) != 1 || !closedMapKeysRef(p, write.Lhs[0], out) {
		return nil
	}
	push := closedMapKeysBuiltin(p, write.Rhs[0], "append", 2)
	if push == nil || !closedMapKeysRef(p, push.Args[0], out) || !closedMapKeysRef(p, push.Args[1], key) {
		return nil
	}
	return &closedGenericMapKeysDecl{appendKey: push}
}

func (c *Compiler) proveClosedMapKeySort(p *Package, f *ast.FuncDecl, args *types.TypeParamList, input *types.Var, result types.Type, collectors map[*types.Func]*closedGenericMapKeysDecl) *closedGenericMapKeysDecl {
	out, x := closedMapKeysStart(p, f, result)
	if out == nil {
		return nil
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() || !closedMapKeysRef(p, call.Args[0], input) {
		return nil
	}
	id := genericCallee(call.Fun)
	fn, _ := p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	base := collectors[fn.Origin()]
	if base == nil || base.appendKey == nil {
		return nil
	}
	nested, ok := p.Info.Instances[id]
	if !ok || nested.TypeArgs.Len() != args.Len() {
		return nil
	}
	for i := 0; i < args.Len(); i++ {
		if !types.Identical(nested.TypeArgs.At(i), args.At(i)) {
			return nil
		}
	}
	sortStmt, _ := f.Body.List[1].(*ast.ExprStmt)
	if sortStmt == nil || c.exactImportedGenericArity(p, sortStmt.X, "slices", "Sort", 1) == nil {
		return nil
	}
	sortCall := ast.Unparen(sortStmt.X).(*ast.CallExpr)
	if !closedMapKeysRef(p, sortCall.Args[0], out) {
		return nil
	}
	return &closedGenericMapKeysDecl{collect: call, child: fn.Origin(), sort: sortCall}
}

func (c *Compiler) collectClosedGenericMapKeys() {
	// The current internal specialization symbols use the legacy module ABI.
	if c.rustLayout != nil {
		return
	}
	type candidate struct {
		p    *Package
		f    *ast.FuncDecl
		fn   *types.Func
		args *types.TypeParamList
		m    *types.Var
		out  types.Type
	}
	var wrappers []candidate
	collectors := map[*types.Func]*closedGenericMapKeysDecl{}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if c.testOnly[path] {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, _ := raw.(*ast.FuncDecl)
				if f == nil || f.Body == nil || f.Type.TypeParams == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if fn == nil {
					continue
				}
				sig := fn.Type().(*types.Signature)
				args, m := closedGenericMapKeysHeader(sig)
				if m == nil {
					continue
				}
				out := sig.Results().At(0).Type()
				if plan := proveClosedMapKeyCollector(p, f, m, out); plan != nil {
					collectors[fn.Origin()] = plan
				} else {
					wrappers = append(wrappers, candidate{p, f, fn.Origin(), args, m, out})
				}
			}
		}
	}
	c.closedGenericMapKeys = collectors
	for _, v := range wrappers {
		if plan := c.proveClosedMapKeySort(v.p, v.f, v.args, v.m, v.out, collectors); plan != nil {
			c.closedGenericMapKeys[v.fn] = plan
		}
	}
}

// A declaration can be reusable Go source without granting a generic Rust
// ABI. This pair specializes only when directly called with one concrete map.
func (c *Compiler) bindClosedGenericMapKeys(p *Package, call *ast.CallExpr, d *genericDecl, all map[*types.Func]*genericDecl, ins types.Instance, testOnly bool) {
	word, str := types.Typ[types.Int], types.Typ[types.String]
	actual := []types.Type{types.NewMap(str, word), str, word}
	out := types.NewSlice(str)
	if len(call.Args) != 1 || call.Ellipsis.IsValid() || ins.TypeArgs.Len() != len(actual) {
		c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" requires one concrete map argument")
	}
	argType := p.Info.TypeOf(call.Args[0])
	if argType == nil || (!types.Identical(types.Unalias(argType), actual[0]) && !types.Identical(argType, types.Typ[types.UntypedNil])) {
		c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" requires an exact map[string]int argument")
	}
	for i, t := range actual {
		if !types.Identical(types.Unalias(ins.TypeArgs.At(i)), t) {
			c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" requires exact string keys and int values")
		}
	}
	sig, _ := ins.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), actual[0]) || !types.Identical(sig.Results().At(0).Type(), out) {
		c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" lost its concrete signature")
	}
	bind := func(decl *genericDecl, sig *types.Signature) *genericSpec {
		names := []string{"map[string]int", "string", "int"}
		encoded, _ := json.Marshal([]any{decl.pkg.ImportPath, decl.node.Name.Name, names})
		key := string(encoded)
		spec := decl.specs[key]
		if spec == nil {
			sub := map[*types.TypeParam]types.Type{}
			for i, t := range actual {
				sub[decl.origin.TypeParams().At(i)] = t
			}
			spec = &genericSpec{Package: decl.pkg.ImportPath, Function: decl.node.Name.Name, TypeArgs: names,
				Symbol: fmt.Sprintf("_g_spec_%x", sha256.Sum256(encoded)), TestOnly: testOnly, actual: sub, signature: sig}
			decl.specs[key] = spec
		}
		spec.TestOnly = spec.TestOnly && testOnly
		return spec
	}
	spec := bind(d, sig)
	if plan := d.mapKeys; plan.child != nil {
		child := all[plan.child]
		if child == nil || child.mapKeys == nil || child.mapKeys.appendKey == nil {
			c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" lost its proved collector")
		}
		chosen, err := types.Instantiate(c.genericContext, child.origin, actual, true)
		if err != nil {
			c.bad(call.Pos(), "unsupported", closedGenericMapKeysFeature+" could not specialize the collector")
		}
		spec.mapKeysChild = bind(child, chosen.(*types.Signature))
	}
	c.genericCalls[call] = spec
	c.closedGenericMapKeysOrder = true
}

// Normal function emission consumes the original typed loop, make and
// return. Only this exact non-growing append needs a default-profile leaf.
// It has one key and the collector's fresh, pre-reserved header cannot
// escape or run an intervening mutation in the admitted Go body.
func (e Emitter) emitClosedGenericMapKeysCall(n *ast.CallExpr) (string, bool) {
	if plan := e.mapKeysDecl; plan != nil {
		switch n {
		case plan.collect:
			if e.mapKeysChild == nil {
				e.reject(n, closedGenericMapKeysFeature+" lost its concrete collector call")
			}
			return e.emitGenericCall(n, e.mapKeysChild), true
		case plan.sort:
			t := e.p.Info.TypeOf(n.Args[0])
			if !privateExactStringSlice(t) {
				e.reject(n, closedGenericMapKeysFeature+" requires its exact fresh string slice")
			}
			return e.emitExactOrderedSliceSort(n, t, types.Typ[types.String]), true
		case plan.appendKey:
			t := e.p.Info.TypeOf(n)
			if !privateExactStringSlice(t) || e.sliceType(t, n) == nil {
				e.reject(n, closedGenericMapKeysFeature+" requires its exact reserved string slice")
			}
			e.checkSiblingTrapOrder(n.Args, closedGenericMapKeysFeature+" operands mix calls with potentially trapping operands")
			e.c.usesClosedGenericMapKeys = true
			return "{ let _g_map_key_slice = " + e.eval(n.Args[0], t) +
				"; let _g_map_key = " + e.eval(n.Args[1], types.Typ[types.String]) +
				"; let _g_map_key_pos = _g_map_key_slice.len() as usize;" +
				" let _g_map_key_next = _g_map_key_slice.view(None, Some(_g_map_key_pos + 1), None);" +
				" _g_map_key_next.set(_g_map_key_pos, _g_map_key); _g_map_key_next }", true
		}
	}
	return "", false
}
