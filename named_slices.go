package main

import (
	"encoding/hex"
	"fmt"
	"go/ast"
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

func (e Emitter) flatReceiver(t types.Type) *types.Named {
	if p, ok := t.(*types.Pointer); ok {
		return e.nominalSlice(p.Elem())
	}
	if v := e.nominalScalar(t); v != nil {
		return v
	}
	return e.nominalSlice(t)
}

func flatMethodName(v *types.Named, s string) string {
	if _, ok := v.Underlying().(*types.Slice); ok {
		return "_g_slice_" + hex.EncodeToString([]byte(v.Obj().Name())) + "_" + hex.EncodeToString([]byte(s))
	}
	return scalarMethodName(v, s)
}

// Records copy their fields when loaded; the slice header still shares storage.
// Keep this limited to scalar fields: append's ABI classifier relies on that.
func (e Emitter) sliceRecord(t types.Type, n ast.Node) *types.Struct {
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
		e.basic(f.Type(), n)
	}
	return r
}

// Calls are lexically ordered in Go; non-call operand computations are
// not necessarily sequenced as eagerly as the corresponding Rust operand.
func (e Emitter) orderEffects(x ast.Expr) (hasCall bool, trap ast.Node) {
	ast.Inspect(x, func(node ast.Node) bool {
		switch v := node.(type) {
		case *ast.FuncLit:
			// Declaring a literal does not execute its body.
			return false
		case *ast.CallExpr:
			if !e.p.Info.Types[v.Fun].IsType() {
				// len and cap are reads, not side-effecting calls. Inspect
				// their arguments as usual: len(f()) still calls f.
				if id, ok := ast.Unparen(v.Fun).(*ast.Ident); ok {
					if b, ok := e.p.Info.Uses[id].(*types.Builtin); ok && (b.Name() == "len" || b.Name() == "cap") {
						return true
					}
				}
				hasCall = true
			}
		case *ast.BinaryExpr:
			switch v.Op {
			case token.QUO, token.REM, token.SHL, token.SHR:
				if trap == nil && e.p.Info.Types[v].Value == nil {
					trap = v
				}
			}
		case *ast.IndexExpr, *ast.SliceExpr, *ast.StarExpr, *ast.TypeAssertExpr:
			if trap == nil {
				trap = v
			}
		case *ast.SelectorExpr:
			if sel := e.p.Info.Selections[v]; trap == nil && sel != nil && sel.Indirect() {
				trap = v
			}
		}
		return true
	})
	return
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
		id, ok := ast.Unparen(ix.X).(*ast.Ident)
		if !ok {
			e.reject(ix, "parallel slice stores require one local slice base")
		}
		v, ok := info.ObjectOf(id).(*types.Var)
		if !ok || e.globalVar(id) != nil || e.sliceType(v.Type(), ix) == nil {
			e.reject(ix, "parallel slice stores require one local slice base")
		}
		if i == 0 {
			host = v
			fmt.Fprintf(&b, "let _g_pshost = %s;\n", e.eval(id, nil))
		} else if v != host {
			e.reject(ix, "parallel slice stores require the same local slice base")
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
		fmt.Fprintf(&b, "_g_pshost.set(usize::try_from(_g_psix%d).expect(\"slice index out of range\"),%s);\n", i, v)
	}
	b.WriteString("}\n")
	return b.String()
}
