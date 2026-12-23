package compiler

import (
	"go/ast"
	"go/types"
)

// This records the two locally ordered forms of an existing, live decimal
// append into a direct pointer-record array slot. It is not a Writer ABI or
// a whole-program admission. In particular the Writer role still has to
// account for each possible concrete receiver and its real return/cleanup.
type nativeBigIntScratchConsumer struct {
	appendSite    *nativeBigIntSite // non-nil only for a checked math/big Append
	value         *ast.CallExpr     // original inner decimal Append
	call          *ast.CallExpr     // actual outer invocation
	selector      *ast.SelectorExpr
	method        *types.Func
	owner         *types.Var
	scratch       *types.Var
	writerField   *types.Var // nil for a direct method of the scratch owner
	trailingBytes *types.Var // nil for a single-argument Writer call
}

func planNativeBigIntScratchConsumer(p *Package, site *nativeBigIntSite, parents map[ast.Node]ast.Node) *nativeBigIntScratchConsumer {
	if site == nil || site.op != nativeBigIntDecimalAppend {
		return nil
	}
	plan := planNativeDecimalScratchConsumer(p, site.call, site.window, parents)
	if plan != nil {
		plan.appendSite = site
	}
	return plan
}

func planNativeDecimalScratchConsumer(p *Package, appendCall *ast.CallExpr, window *ast.SliceExpr,
	parents map[ast.Node]ast.Node) *nativeBigIntScratchConsumer {
	if p == nil || p.Info == nil || appendCall == nil || window == nil {
		return nil
	}
	field, _ := ast.Unparen(window.X).(*ast.SelectorExpr)
	if field == nil {
		return nil
	}
	pick := p.Info.Selections[field]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return nil
	}
	scratch, _ := pick.Obj().(*types.Var)
	owner := nativeBigIntLocal(p, field.X, pick.Recv())
	if scratch == nil || owner == nil {
		return nil
	}
	value := fixtureOuter(appendCall, parents)
	call, _ := parents[value].(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) == 0 || call.Args[0] != value {
		return nil
	}
	outer := fixtureOuter(call, parents)
	stmt, _ := parents[outer].(*ast.ExprStmt)
	if stmt == nil || stmt.X != outer {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal {
		return nil
	}
	method, _ := m.Obj().(*types.Func)
	sig, _ := m.Type().(*types.Signature)
	if method == nil || method.Origin() != method || sig == nil {
		return nil
	}
	bytes := types.NewSlice(types.Typ[types.Uint8])
	plan := &nativeBigIntScratchConsumer{
		value: appendCall, call: call, selector: sel, method: method,
		owner: owner, scratch: scratch,
	}
	if nativeBigIntLocal(p, sel.X, owner.Type()) == owner {
		// Ordinary direct pointer method. The remaining byte header is
		// read in its original argument position, not before the append's
		// backing write, and not copied at the element level.
		decl, _ := method.Type().(*types.Signature)
		if len(call.Args) != 2 || len(m.Index()) != 1 || method.Pkg() != p.Type ||
			decl == nil || decl.Recv() == nil || !types.Identical(decl.Recv().Type(), owner.Type()) ||
			!exactCallSignatureTypes(sig, []types.Type{bytes, bytes}, nil) {
			return nil
		}
		tail, _ := ast.Unparen(call.Args[1]).(*ast.Ident)
		if tail == nil {
			return nil
		}
		v, _ := p.Info.Uses[tail].(*types.Var)
		if v == nil || v.Pkg() != p.Type || !types.Identical(v.Type(), bytes) {
			return nil
		}
		plan.trailingBytes = v
		return plan
	}
	writerExpr, _ := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if writerExpr == nil {
		return nil
	}
	w := p.Info.Selections[writerExpr]
	if w == nil || w.Kind() != types.FieldVal || len(w.Index()) != 1 ||
		nativeBigIntLocal(p, writerExpr.X, owner.Type()) != owner ||
		!types.Identical(w.Recv(), owner.Type()) {
		return nil
	}
	writer, _ := w.Obj().(*types.Var)
	if writer == nil || writer == scratch || len(call.Args) != 1 || !types.Identical(m.Recv(), writer.Type()) {
		return nil
	}
	iface, _ := types.Unalias(writer.Type()).Underlying().(*types.Interface)
	if iface == nil || !iface.IsMethodSet() {
		return nil
	}
	found := types.NewMethodSet(iface).Lookup(method.Pkg(), "Write")
	if found == nil || found.Obj() != method ||
		!exactCallSignatureTypes(sig, []types.Type{bytes}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return nil
	}
	plan.writerField = writer
	return plan
}

// The active lowerer must supply the already checked receiver as an owned
// Handle or Writer header. If it reads a receiver field, its pointer borrow
// ends within that expression. scratchRust similarly clones the actual array
// field's slice header and releases the record borrow before its single append.
// Never evaluate the receiver inside the append or dispatch. Possible aliases
// in the backing bytes are preserved, not used as a reason to copy the array.
func renderNativeBigIntScratchConsumption(plan *nativeBigIntScratchConsumer,
	receiverRust, scratchRust, trailingRust string, invoke func(string, string, string) string) string {
	if plan == nil || receiverRust == "" || scratchRust == "" || invoke == nil ||
		(plan.trailingBytes == nil) != (trailingRust == "") {
		return ""
	}
	const recv, data, trailing = "_g_bigint_sink", "_g_bigint_bytes", "_g_bigint_tail"
	code := "{ let " + recv + " = " + receiverRust + "; let " + data + " = " + scratchRust + "; "
	if plan.trailingBytes != nil {
		code += "let " + trailing + " = " + trailingRust + "; "
	}
	tail := ""
	if plan.trailingBytes != nil {
		tail = trailing
	}
	call := invoke(recv, data, tail)
	if call == "" {
		return ""
	}
	return code + call + " }"
}
