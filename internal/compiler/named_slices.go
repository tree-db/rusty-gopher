package compiler

import (
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

func (e Emitter) nominalSlice(t types.Type) *types.Named {
	v, ok := t.(*types.Named)
	if !ok || v.TypeParams().Len() != 0 {
		return nil
	}
	o := v.Obj()
	if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || e.c.pkgs[o.Pkg().Path()] == nil {
		return nil
	}
	if _, ok := v.Underlying().(*types.Slice); ok {
		return v
	}
	return nil
}

// Named and unnamed slices with identical element types have the same
// backing storage and header in both languages. A conversion copies only
// the header; it must not allocate or renormalize nil, length, or capacity.
func (e Emitter) identicalSliceHeaderCast(src, dst types.Type, node ast.Node) bool {
	return e.sameNamedSliceHeader(src, dst) &&
		e.sliceType(src, node) != nil && e.sliceType(dst, node) != nil
}

func (e Emitter) sameNamedSliceHeader(src, dst types.Type) bool {
	src, dst = types.Unalias(src), types.Unalias(dst)
	if src == nil || dst == nil || e.nominalSlice(src) == nil && e.nominalSlice(dst) == nil {
		return false
	}
	s, ok := src.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	d, ok := dst.Underlying().(*types.Slice)
	return ok && types.Identical(s.Elem(), d.Elem())
}

func (e Emitter) namedByteSnapshot(src, dst types.Type) bool {
	ns := e.nominalSlice(types.Unalias(src))
	return ns != nil && goBytes(ns.Underlying()) && goStr(dst)
}

func (c *Compiler) collectNamedSliceCastOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.namedSliceCastOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 1 && p.Info.Types[call.Fun].IsType() {
					src, dst := p.Info.TypeOf(call.Args[0]), p.Info.TypeOf(call)
					c.namedSliceCastOrder = e.sameNamedSliceHeader(src, dst) || e.namedByteSnapshot(src, dst)
				}
				return !c.namedSliceCastOrder
			})
			if c.namedSliceCastOrder {
				return
			}
		}
	}
}

func (e Emitter) flatReceiver(t types.Type) *types.Named {
	if p, ok := t.(*types.Pointer); ok {
		return e.nominalSlice(p.Elem())
	}
	if v := e.nominalScalar(t); v != nil {
		return v
	}
	if n := e.nominalMap(t); n != nil {
		return n
	}
	return e.nominalSlice(t)
}

func flatMethodName(v *types.Named, s string) string {
	if _, ok := v.Underlying().(*types.Slice); ok {
		return "_g_slice_" + hex.EncodeToString([]byte(v.Obj().Name())) + "_" + hex.EncodeToString([]byte(s))
	}
	if _, ok := v.Underlying().(*types.Map); ok {
		return "_g_map_" + hex.EncodeToString([]byte(v.Obj().Name())) + "_" + hex.EncodeToString([]byte(s))
	}
	return scalarMethodName(v, s)
}

// Records copy their fields when loaded; the slice header still shares storage.
// Admitted fields are scalar values or unnamed scalar slices. Go size and
// scanned allocation class are taken from the Go type, never the Rust layout.
func (e Emitter) sliceRecord(t types.Type, n ast.Node) *types.Struct {
	if v := e.plainRecordAlias(t); v != nil {
		t = v
	}
	if r := e.concreteRecord(t, n); r != nil {
		return r.record
	}
	if r, ok := t.(*types.Struct); ok {
		e.anonRecord(r, n)
		return r
	}
	if _, local := e.localTestRecord(t); local != nil {
		return local
	}
	v, ok := t.(*types.Named)
	if !ok || v.TypeParams().Len() != 0 {
		return nil
	}
	o := v.Obj()
	if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || e.c.pkgs[o.Pkg().Path()] == nil {
		return nil
	}
	r, ok := v.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			e.reject(n, "unsupported slice record field")
		}
		if q, ok := f.Type().(*types.Slice); ok {
			e.basic(q.Elem(), n)
		} else if !(e.test && e.c.testErrorRows[r] && goError(f.Type())) {
			e.basic(f.Type(), n)
		}
	}
	return r
}

// A real invocation orders its prerequisite operands before later
// invocations, but other non-call computations need not be evaluated in
// the order emitted by Rust. A later operand's prerequisite may still
// compete with an earlier sibling call; it is not globally ordered.
type operandOrder struct {
	call, unorderedEffect bool
	trap, freeTrap        ast.Node
}

// Checked constants and the skipped arm of a constant short circuit do
// not evaluate their nested source expressions.
func (e Emitter) unevaluatedOrderExpr(x ast.Expr) bool {
	if tv := e.p.Info.Types[x]; tv.IsType() || tv.Value != nil {
		return true
	}
	if b, ok := x.(*ast.BinaryExpr); ok && (b.Op == token.LAND || b.Op == token.LOR) {
		v := e.p.Info.Types[b.X].Value
		return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) == (b.Op == token.LOR)
	}
	return false
}

// Conversions and len/cap are computations, not ordering barriers.
// Keep other built-ins conservative: they may have effects without an
// actual invocation guaranteeing the order of their prerequisites.
func (e Emitter) orderCallKind(c *ast.CallExpr) (lexical, effect bool) {
	if e.c.privateByteBufferOrderReads[c] {
		// Exact stock Bytes/Len in the certified same-owner sink.
		// The caller still records this call's potential nil trap.
		return true, false
	}
	if e.c.freshLiteralTestAppends[c] || e.p.Info.Types[c.Fun].IsType() || integerExtremumType(e.p, c) != nil ||
		floatExtremumType(e.p, c) != nil || e.stockFloat64BitCast(c) != "" || e.decimalItoaArg(c) != nil {
		return false, false
	}
	if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
		if b, ok := e.p.Info.Uses[id].(*types.Builtin); ok {
			return false, b.Name() != "len" && b.Name() != "cap"
		}
	}
	if e.totalScalarInputs(c) && e.readOnlyCallEffect(c) == provedTotalScalar {
		return false, false
	}
	if g := e.c.genericCalls[c]; g != nil && g.finiteRecordCopy {
		// The certified constructor body cannot mutate or trap. Preserve
		// lexical invocation order and inspect any effects of its argument.
		return true, false
	}
	if e.guardedEndianCalls[c] {
		return true, false
	}
	if e.totalBitsTrailingZeros8(c) || e.totalBitsRotate(c) {
		return true, false
	}
	return true, true
}

// The fixed bound of a by-value array is established by its checked type;
// an in-bounds constant index cannot trap of itself. The caller must still
// inspect the owner expression for any dereference, call, or other trap.
func (e Emitter) constantValueArrayIndex(x *ast.IndexExpr) bool {
	// Only the new counted/converted-rune modes use this relaxation.
	// Each also rechecks dynamic byte capacity; widening legacy graphs
	// with no such capacity guard could expose unrelated wrong results.
	if len(e.c.countedIntSliceReads) == 0 && len(e.c.localRuneSlices) == 0 {
		return false
	}
	t := e.actualType(e.p.Info.TypeOf(x.X))
	if t == nil {
		return false
	}
	a, ok := types.Unalias(t).Underlying().(*types.Array)
	if !ok {
		return false
	}
	_, ok = checkedArrayIndex(e.p, x.Index, a.Len())
	return ok
}

func (e Emitter) goOperandOrder(x ast.Expr) operandOrder {
	var out operandOrder
	record := func(trap ast.Node, required bool) {
		if out.trap == nil {
			out.trap = trap
		}
		if !required && out.freeTrap == nil {
			out.freeTrap = trap
		}
	}
	var inspect func(ast.Expr, bool)
	inspect = func(expr ast.Expr, required bool) {
		if expr == nil {
			return
		}
		ast.Inspect(expr, func(node ast.Node) bool {
			if x, ok := node.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			switch v := node.(type) {
			case *ast.FuncLit:
				// Declaring a literal does not execute its body.
				return false
			case *ast.CallExpr:
				if e.c.mixedTestByteAppends[v] {
					// Private fresh backing has no sibling-visible write;
					// allocation/length failure is still a possible trap.
					// Keep scanning this call's actual operands.
					record(v, required)
					return true
				}
				if e.c.pointerZeroTailMakes[v] {
					record(v, required)
					break
				}
				if e.c.privateByteBufferOrderReads[v] {
					record(v, required)
				}
				lexical, effect := e.orderCallKind(v)
				out.call = out.call || effect
				out.unorderedEffect = out.unorderedEffect || effect && !lexical
				if lexical && !required {
					// All value operands (including the actual receiver)
					// must finish before this Go invocation. This is not
					// true of conversions or of a built-in operation.
					inspect(v.Fun, true)
					for _, arg := range v.Args {
						inspect(arg, true)
					}
					return false
				}
			case *ast.BinaryExpr:
				switch v.Op {
				case token.QUO, token.REM:
					// Binary64 division on the pinned target yields IEEE
					// infinities/NaN at zero, not an integer divide trap.
					// Still visit both operands for their own traps.
					if v.Op == token.QUO && goFloat64(e.actualType(e.p.Info.TypeOf(v))) {
						break
					}
					if divisor := e.p.Info.Types[v.Y].Value; divisor == nil || constant.Sign(divisor) == 0 {
						record(v, required)
					}
				case token.SHL, token.SHR:
					// Only a negative runtime count can trap. Constant
					// counts were checked by Go, and unsigned ones
					// only produce the defined overshift value.
					if e.p.Info.Types[v.Y].Value == nil {
						count := e.actualType(e.p.Info.TypeOf(v.Y))
						var unsigned bool
						if count != nil {
							b, ok := count.Underlying().(*types.Basic)
							unsigned = ok && b.Info()&types.IsUnsigned != 0
						}
						if !unsigned {
							record(v, required)
						}
					}
				}
			case *ast.IndexExpr:
				// An explicit [T] on a resolved generic function is
				// a static type application, not a read with bounds.
				var id *ast.Ident
				switch x := ast.Unparen(v.X).(type) {
				case *ast.Ident:
					id = x
				case *ast.SelectorExpr:
					id = x.Sel
				}
				if _, generic := e.p.Info.Instances[id]; generic {
					if _, fn := e.p.Info.Uses[id].(*types.Func); fn {
						return false
					}
				}
				if slot := e.closedLiteralStringRead(v); slot != nil && literalByteStringMap(slot.Type()) {
					// The sealed byte map returns a string zero on a miss.
					// Still visit the receiver and key, retaining their effects.
					return true
				}
				if e.rectangularOrder != nil && e.rectangularOrder.safeRowRead(e, v) {
					// This one typed index is in a range over the same fixed
					// live outer header. Still inspect both operands.
					return true
				}
				if !e.constantValueArrayIndex(v) && !e.safeLocalUnsignedIndex(v) && !e.c.countedIntSliceReads[v] && !e.guardedEndianIndexes[v] {
					record(v, required)
				}
			case *ast.SliceExpr:
				if !e.guardedByteSuffixes[v] && !e.guardedEndianSlices[v] && !e.c.wholeStaticByteAppends[v] && !e.c.immutableTestByteViews[v] {
					record(v, required)
				}
			case *ast.StarExpr, *ast.TypeAssertExpr:
				record(v, required)
			case *ast.SelectorExpr:
				if e.rectangularOrder != nil && e.rectangularOrder.safeTestSelector(e, v) {
					// Keep visiting the receiver expression. The exact live
					// testing handle owns this one promoted method path.
					return true
				}
				if sel := e.p.Info.Selections[v]; sel != nil && sel.Indirect() {
					// Binding a direct pointer receiver of the same type
					// does not dereference it. A nil access in the method
					// body belongs to its ordered call, not this operand.
					// Value receiver adaptation and promoted paths can
					// perform an actual implicit receiver dereference.
					if sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
						declared := sel.Obj().Type().(*types.Signature).Recv()
						if _, ptr := types.Unalias(sel.Recv()).(*types.Pointer); ptr &&
							declared != nil && types.Identical(sel.Recv(), declared.Type()) {
							return true // inspect the actual receiver expression
						}
					}
					record(v, required)
				}
			}
			return true
		})
	}
	inspect(x, false)
	return out
}

// Legacy receiver and storage checks may need any trap, even one already
// required before a call in the same expression.
func (e Emitter) orderEffects(x ast.Expr) (hasCall bool, trap ast.Node) {
	f := e.goOperandOrder(x)
	return f.call, f.trap
}

// Immediate groups are enough for callers that already walk the expression
// tree. A caller may share summaries while its typed emitter context is fixed.
func (e Emitter) checkImmediateSiblingTrapOrder(group []ast.Expr, detail string, memo map[ast.Expr]operandOrder) {
	if at := e.immediateSiblingTrap(group, memo); at != nil {
		e.reject(at, detail)
	}
}

func (e Emitter) immediateSiblingTrap(group []ast.Expr, memo map[ast.Expr]operandOrder) ast.Node {
	if e.closedScalarStringerMapOperands(group) {
		return nil
	}
	var earlierCall bool
	var earlierTrap, earlierFreeTrap ast.Node
	for _, expr := range group {
		if expr == nil {
			continue
		}
		f, ok := memo[expr]
		if !ok {
			f = e.goOperandOrder(expr)
			memo[expr] = f
		}
		if f.call && earlierFreeTrap != nil {
			return earlierFreeTrap
		}
		if f.unorderedEffect && earlierTrap != nil {
			return earlierTrap
		}
		if earlierCall && f.trap != nil {
			return f.trap
		}
		earlierCall = earlierCall || f.call
		if earlierTrap == nil {
			earlierTrap = f.trap
		}
		if earlierFreeTrap == nil {
			earlierFreeTrap = f.freeTrap
		}
	}
	return nil
}

func (e Emitter) checkSiblingTrapOrder(operands []ast.Expr, detail string) {
	memo := map[ast.Expr]operandOrder{}
	check := func(group []ast.Expr) { e.checkImmediateSiblingTrapOrder(group, detail, memo) }
	check(operands)
	e.walkSiblingTrapGroups(operands, nil, check)
}

// visit can share a visited set when one proof checks groups throughout a
// function. It never changes the shape of an immediate sibling group.
func (e Emitter) walkSiblingTrapGroups(operands []ast.Expr, visit func(ast.Expr) bool, check func([]ast.Expr)) {
	host := func(x ast.Expr) ast.Expr {
		if s := e.arrayFieldSelector(x); s != nil {
			return e.pointerFieldBase(s)
		}
		return x
	}
	for _, expr := range operands {
		if expr == nil {
			continue
		}
		// Consider actual sibling evaluations, including ones nested
		// inside an RHS. A call is not a sibling of its own arguments:
		// f(s[i]) must obtain the argument before entering f.
		ast.Inspect(expr, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok && (e.unevaluatedOrderExpr(x) || visit != nil && !visit(x)) {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BinaryExpr:
				if x.Op != token.LAND && x.Op != token.LOR {
					check([]ast.Expr{x.X, x.Y})
				}
			case *ast.CallExpr:
				check(append([]ast.Expr{x.Fun}, x.Args...))
			case *ast.IndexExpr:
				check([]ast.Expr{host(x.X), x.Index})
			case *ast.SliceExpr:
				check([]ast.Expr{host(x.X), x.Low, x.High, x.Max})
			case *ast.CompositeLit:
				check(x.Elts)
			case *ast.KeyValueExpr:
				check([]ast.Expr{x.Key, x.Value})
			}
			return true
		})
	}
}

// Until exact order is lowered, do not move a potentially trapping
// computation across a call. The final indexed store's bounds check is
// deliberately omitted: it belongs to the commit phase.
func (e Emitter) checkSliceTrapOrder(n *ast.AssignStmt) {
	hasCall := false
	kind := "slice store"
	var trap ast.Node
	scan := func(x ast.Expr) {
		call, at := e.orderEffects(x)
		hasCall = hasCall || call
		if trap == nil {
			trap = at
		}
	}
	for _, x := range n.Lhs {
		if ix, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
			host := ix.X
			if s := e.arrayFieldSelector(host); s != nil {
				kind = "array field store"
				host = s.X
				// A direct field of a pointer is addressed during operand
				// staging, but its owner is dereferenced only at commit.
				if p, ok := ast.Unparen(host).(*ast.StarExpr); ok && e.ptrElem(e.p.Info.TypeOf(p.X)) != nil {
					host = p.X
				}
			}
			scan(host)
			scan(ix.Index)
		}
	}
	// A single plain target has no sibling index or RHS to reorder.
	// Do not reject q[i] = f(q[j]) just because the argument can trap.
	if len(n.Lhs) == 1 && trap == nil {
		return
	}
	for _, x := range n.Rhs {
		scan(x)
	}
	if hasCall && trap != nil {
		e.reject(trap, kind+" mixes calls with potentially trapping operands; evaluation order is not lowered")
	}
}

// Phase 1 stages every index and value. Phase 2 performs the writes in Go
// order; a failing later bounds check does not undo an earlier write.
func (e Emitter) parallelSliceStores(n *ast.AssignStmt) string {
	if n.Tok != token.ASSIGN {
		e.reject(n, "parallel slice stores require =")
	}
	e.checkSliceTrapOrder(n)
	nested := e.c.parallelIntSliceRows[n] && e.production() && e.genericName == "" && e.typedRecover == nil
	hostName := func(i int) string {
		if nested {
			return fmt.Sprintf("_g_pshost%d", i)
		}
		return "_g_pshost"
	}
	info := e.p.Info
	var b strings.Builder
	b.WriteString("{\n")
	var host *types.Var
	targets := make([]types.Type, len(n.Lhs))
	temps := make([]string, len(n.Lhs))
	for i, x := range n.Lhs {
		ix, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok {
			e.reject(x, "parallel slice stores require all indexed targets")
		}
		if nested {
			// Load each row header in phase 1. Use the ordinary slice
			// read and preserve its check, even if both rows are the same.
			fmt.Fprintf(&b, "let %s = %s;\n", hostName(i), e.eval(ix.X, nil))
		} else {
			id, ok := ast.Unparen(ix.X).(*ast.Ident)
			if !ok {
				e.reject(ix, "parallel slice stores require one local slice base")
			}
			v, ok := info.ObjectOf(id).(*types.Var)
			if !ok || e.globalVar(id) != nil {
				e.reject(ix, "parallel slice stores require one local slice base")
			}
			if fixedArrayPointer(v.Type()) != nil {
				// No index call can change which pointer value a later
				// destination names. Preserve all RHS/commit sequencing.
				if info.Types[ix.Index].Value == nil {
					e.reject(ix, "parallel array pointer stores require constant indices")
				}
			} else if e.sliceType(v.Type(), ix) == nil {
				e.reject(ix, "parallel slice stores require one local slice base")
			}
			if i == 0 {
				host = v
				fmt.Fprintf(&b, "let _g_pshost = %s;\n", e.eval(id, nil))
			} else if v != host {
				e.reject(ix, "parallel slice stores require the same local slice base")
			}
		}
		t := e.basic(info.TypeOf(ix.Index), ix.Index)
		if t[0] != 'i' && t[0] != 'u' {
			e.reject(ix.Index, "noninteger slice index")
		}
		fmt.Fprintf(&b, "let _g_psix%d = %s;\n", i, e.eval(ix.Index, nil))
		targets[i] = info.TypeOf(ix)
		temps[i] = fmt.Sprintf("_g_psv%d", i)
	}
	fmt.Fprintf(&b, "let (%s) = %s;\n", strings.Join(temps, ", "), e.tupleValues(n.Rhs, targets, n))
	for i, v := range temps {
		fmt.Fprintf(&b, "%s.set(usize::try_from(_g_psix%d).expect(\"slice index out of range\"),%s);\n", hostName(i), i, v)
	}
	b.WriteString("}\n")
	return b.String()
}
