package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type testHelper struct {
	decl       *ast.FuncDecl
	inlineBool *types.Var
	fn         *types.Func
	handle     *types.Var
	callbacks  map[*types.Var]int
	rangeOnly  map[int]bool
	packet     *testPacket
}

// A private test-only helper may receive the exact standard testing.TB
// interface, but emitTestHelperArgs can supply only the active *testing.T.
func standardTestTB(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "testing" && n.Obj().Name() == "TB"
}

func (c *Compiler) collectTestHelpers() {
	c.testHelpers = map[*types.Func]*testHelper{}
	c.testRoots = map[*types.Func]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			if !strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			c.collectSubtests(p, f)
			for _, d := range f.Decls {
				n, ok := d.(*ast.FuncDecl)
				if !ok || n.Recv != nil || n.Body == nil {
					continue
				}
				fn, ok := p.Info.Defs[n.Name].(*types.Func)
				if !ok {
					continue
				}
				if looksLikeGoTest(n.Name.Name, "Test") {
					c.testRoots[fn] = true
					continue
				}
				sig := fn.Type().(*types.Signature)
				var t *types.Var
				for i := 0; i < sig.Params().Len(); i++ {
					if v := sig.Params().At(i); standardTestT(v.Type()) || standardTestTB(v.Type()) {
						if t != nil {
							c.bad(n.Pos(), "unsupported", "test helper requires only one current testing.T formal")
						}
						t = v
					}
				}
				if t == nil {
					continue
				}
				if ast.IsExported(n.Name.Name) {
					c.bad(n.Pos(), "unsupported", "test helper must be private")
				}
				if standardTestTB(t.Type()) {
					if c.pkgs["testing"] != nil || sig.Variadic() || sig.TypeParams().Len() != 0 {
						c.bad(n.Pos(), "unsupported", "testing.TB forwarding requires a private nongeneric nonvariadic native test helper")
					}
					c.closedTestTBOrder = true
				}
				if !sig.Variadic() && (sig.Results().Len() > 1 || sig.Results().Len() == 1 && sig.TypeParams().Len() != 0) {
					c.bad(n.Pos(), "unsupported", "ordinary test helper supports one result only when nongeneric")
				}
				// A result uses the normal Go value lowering. In particular,
				// returning a pointer must keep its shared slot, not clone
				// the pointed-to record or replace a nil with a zero value.
				h := &testHelper{decl: n, fn: fn, handle: t, callbacks: map[*types.Var]int{}, rangeOnly: rangeOnlyFormals(p, n, sig)}
				if sig.Variadic() {
					h.packet = c.planTestPacket(p, n, sig, t)
					c.usesTestPackets, c.usesSlice = true, true
				}
				for i := 0; i < sig.Params().Len(); i++ {
					v := sig.Params().At(i)
					if cb, ok := v.Type().(*types.Signature); ok {
						if cb.Variadic() || cb.Results().Len() != 1 {
							c.bad(n.Pos(), "unsupported", "test callbacks must be nonvariadic and return one value")
						}
						h.callbacks[v] = i
					}
				}
				direct := map[*ast.Ident]bool{}
				proved := c.scopedTestHelperRecursiveLiterals(p, h)
				ast.Inspect(n.Body, func(node ast.Node) bool {
					if lit, ok := node.(*ast.FuncLit); ok && !proved[lit] {
						c.bad(node.Pos(), "unsupported", "callbacks and test handles cannot be captured in helper closures")
					}
					if call, ok := node.(*ast.CallExpr); ok {
						if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
							if v, ok := p.Info.Uses[id].(*types.Var); ok {
								if _, ok := h.callbacks[v]; ok {
									direct[id] = true
								}
							}
						}
					}
					if id, ok := node.(*ast.Ident); ok {
						if v, ok := p.Info.Uses[id].(*types.Var); ok {
							if _, ok := h.callbacks[v]; ok && !direct[id] {
								c.bad(id.Pos(), "unsupported", "test callback formal is only usable in a direct call")
							}
						}
					}
					return true
				})
				c.testHelpers[fn] = h
			}
		}
	}
}
func (e Emitter) callbackRust(sig *types.Signature, n ast.Node) string {
	var args []string
	for i := 0; i < sig.Params().Len(); i++ {
		t := e.actualType(sig.Params().At(i).Type())
		if !e.c.checkPlainRecord(t, false) && !(e.c.runeCtorCallbackSigs[sig] && testRuneSlice(t)) {
			e.reject(n, "test callback requires scalar or flat record arguments")
		}
		args = append(args, e.valueType(t, n))
	}
	t := e.actualType(sig.Results().At(0).Type())
	if !e.c.checkPlainRecord(t, false) {
		e.reject(n, "test callback requires scalar or flat record results")
	}
	return "fn(" + strings.Join(args, ", ") + ") -> " + e.valueType(t, n)
}
func (e Emitter) rootUsesHelper(f *ast.FuncDecl) bool {
	uses := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id := genericCallee(call.Fun); id != nil {
				fn, _ := e.p.Info.Uses[id].(*types.Func)
				uses = uses || e.c.testHelpers[fn] != nil
			}
		}
		return !uses
	})
	return uses
}
func (e Emitter) emitTestHelperArgs(n *ast.CallExpr, sig *types.Signature, h *testHelper) []string {
	if h.packet != nil {
		return e.emitTestPacketArgs(n)
	}
	if len(e.testHandles) == 0 || n.Ellipsis.IsValid() || len(n.Args) != sig.Params().Len() {
		e.reject(n, "test helpers require direct active test arguments")
	}
	out := make([]string, len(n.Args))
	original := h.fn.Type().(*types.Signature)
	for i, x := range n.Args {
		param := original.Params().At(i)
		t := sig.Params().At(i).Type()
		if plan := e.c.stockExternalUnit; plan != nil && plan.pkg == e.p && plan.call == n && plan.formal == param {
			t = plan.concrete
		}
		if param == h.handle {
			if !e.testHandle(x) {
				e.reject(x, "test helper can only receive the active testing.T handle")
			}
			if e.testContext != "" {
				out[i] = e.testContext
			} else {
				out[i] = "&_g_failed"
			}
			continue
		}
		if _, ok := h.callbacks[param]; ok {
			if body := e.c.inlineTestBoolCalls[n]; body != nil && h.inlineBool == param {
				out[i] = e.emitInlineTestBool(body)
				continue
			}
			id, ok := ast.Unparen(x).(*ast.Ident)
			if !ok {
				e.reject(x, "test callback must be a direct same-package function")
			}
			fn, ok := e.p.Info.Uses[id].(*types.Func)
			if !ok || fn.Pkg() == nil || fn.Pkg().Path() != e.p.ImportPath || !types.Identical(fn.Type(), t) || e.c.testHelpers[fn] != nil {
				e.reject(x, "test callback must be a direct same-package function with the exact signature")
			}
			s := fn.Type().(*types.Signature)
			if s.TypeParams().Len() != 0 || s.Variadic() || s.Recv() != nil {
				e.reject(x, "test callback must be ordinary and nonvariadic")
			}
			if fn.Name() == "init" || fn.Name() == "main" || looksLikeGoTest(fn.Name(), "Test") {
				e.reject(x, "test callback must name an ordinary function")
			}
			e.callbackRust(s, x)
			out[i] = e.object(fn, fn.Name())
			continue
		}
		if v := e.globalVar(x); v != nil && e.recordTable(v.Type(), x) {
			if !h.rangeOnly[i] || !types.Identical(v.Type(), t) {
				e.reject(x, "test table requires a certified range-only formal")
			}
			out[i] = e.evalTableRead(x)
			continue
		}
		out[i] = e.eval(x, t)
	}
	return out
}

// Reflection on the original concrete []byte test value needs neither
// dynamic interfaces nor a materialized copy of its live backing.
func exactByteDeepEqualSlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.Uint8])
}

// Only an exact unnamed builtin rune slice, read through a typed local
// binding in the current test. Named values may have formatting methods;
// fields and calls would need stronger operand-order proofs.
func (e Emitter) localTestRuneSliceRead(x ast.Expr) bool {
	if !e.test || e.example || e.genericName != "" || len(e.testHandles) == 0 || e.c.pkgs["testing"] != nil {
		return false
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	t, isSlice := e.p.Info.TypeOf(x).(*types.Slice)
	if !ok || !isSlice || v.IsField() || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() ||
		!types.Identical(v.Type(), t) {
		return false
	}
	word, ok := t.Elem().(*types.Basic)
	return ok && word.Kind() == types.Int32
}

func (e Emitter) equalTestValues(n *ast.CallExpr) string {
	if len(e.testHandles) == 0 || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "DeepEqual is supported only for active tests")
	}
	t, u := e.p.Info.TypeOf(n.Args[0]), e.p.Info.TypeOf(n.Args[1])
	if exactByteDeepEqualSlice(t) && types.Identical(t, u) {
		e.checkSiblingTrapOrder(n.Args, "byte slice DeepEqual arguments mix calls with potentially trapping operands")
		e.c.usesByteSliceDeepEqual = true
		e.c.noteByteContentsArgument(n.Args[0])
		e.c.noteByteContentsArgument(n.Args[1])
		a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
		return "{let _g_deq_a = " + a + "; let _g_deq_b = " + b + "; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
	}
	if exactIntSlice(t) && types.Identical(t, u) {
		e.requireConcreteIntSliceTest(n)
		e.checkSiblingTrapOrder(n.Args, "integer slice DeepEqual arguments mix calls with potentially trapping operands")
		e.c.usesIntSliceTestEqual = true
		a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
		return "{let _g_deq_a = " + a + "; let _g_deq_b = " + b + "; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
	}
	if types.Identical(t, u) && workerStockCall(e.c, e.p, n, "reflect", "DeepEqual") &&
		e.localTestRuneSliceRead(n.Args[0]) && e.localTestRuneSliceRead(n.Args[1]) {
		e.c.usesSlice, e.c.usesConcreteIntDeepEqual = true, true
		a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
		return "{let _g_deq_a = " + a + "; let _g_deq_b = " + b + "; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
	}
	if e.testFlatRecordSlice(t) != nil && types.Identical(t, u) {
		e.checkSiblingTrapOrder(n.Args, "flat record slice DeepEqual arguments mix calls with potentially trapping operands")
		e.c.usesFlatRecordSliceDeepEqual = true
		a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
		return "{let _g_equal_a = " + a + "; let _g_equal_b = " + b + "; _g_equal_a.go_deep_equal_flat(&_g_equal_b) }"
	}
	if testStringSlice(t) && types.Identical(t, u) {
		a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
		return "{ let _g_equal_a = " + a + "; let _g_equal_b = " + b + "; _g_equal_a.is_nil() == _g_equal_b.is_nil() && _g_equal_a.to_vec() == _g_equal_b.to_vec() }"
	}
	if a, ok := types.Unalias(t).(*types.Array); ok && types.Identical(t, u) && e.plainNamedValueRecord(a.Elem()) {
		e.checkSiblingTrapOrder(n.Args, "record array DeepEqual arguments mix calls with potentially trapping operands")
		e.c.usesValueRecordPaths = true
	} else if !types.Identical(t, u) || !e.c.checkPlainRecord(t, false) {
		e.reject(n, "test DeepEqual requires identical scalar, flat value record, or plain record array operands")
	}
	a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
	return "{let _g_equal_a = " + a + "; let _g_equal_b = " + b + "; _g_equal_a == _g_equal_b }"
}

// The Go test loader checks this source shape in addition to typed identity.
func goTestSyntax(f *ast.FuncDecl, arg string) bool {
	if (f.Type.Results != nil && len(f.Type.Results.List) > 0) || f.Type.Params == nil || len(f.Type.Params.List) != 1 || len(f.Type.Params.List[0].Names) > 1 {
		return false
	}
	ptr, ok := f.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := ptr.X.(type) {
	case *ast.Ident:
		return x.Name == arg
	case *ast.SelectorExpr:
		return x.Sel.Name == arg
	}
	return false
}
