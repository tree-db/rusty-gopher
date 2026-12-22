package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A string range assigns successive byte offsets / decoded runes. For an
// indexed destination, Go first evaluates the destinations using the OLD
// local bindings, then writes the iteration values left to right. In
// particular no key eval or map write occurs on an empty string.
func (e Emitter) stringMapRangeDestination(n *ast.RangeStmt, ret types.Type, binding *types.Label) string {
	if n.Tok != token.ASSIGN || !e.production() || e.genericName != "" || e.example ||
		e.staticDefers || e.typedRecover != nil {
		return ""
	}
	t := e.p.Info.TypeOf(n.X)
	if !types.Identical(t, types.Typ[types.String]) && !types.Identical(t, types.Typ[types.UntypedString]) {
		return ""
	}
	if e.mapAppendLocal(n.X) == nil && e.p.Info.Types[n.X].Value == nil {
		return ""
	}
	dst := [2]ast.Expr{n.Key, n.Value}
	want := [2]types.Type{types.Typ[types.Int], types.Typ[types.Rune]}
	var idx *ast.IndexExpr
	var m *types.Map
	slot := -1
	for i, x := range dst {
		if x == nil {
			continue
		}
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if id.Name != "_" && (e.mapAppendLocal(id) == nil || !types.Identical(e.p.Info.TypeOf(id), want[i])) {
				return ""
			}
			continue
		}
		k, ok := ast.Unparen(x).(*ast.IndexExpr)
		if !ok || idx != nil || e.mapAppendLocal(k.X) == nil {
			return ""
		}
		mt, ok := types.Unalias(e.p.Info.TypeOf(k.X)).(*types.Map)
		if !ok || !types.Identical(mt.Elem(), want[i]) || (!types.Identical(mt.Key(), types.Typ[types.Int]) &&
			!types.Identical(mt.Key(), types.Typ[types.String])) {
			return ""
		}
		// Only constants, plain non-addressed local reads and an owning
		// conversion of a plain local []byte can be staged in this domain.
		if e.p.Info.Types[k.Index].Value == nil && e.mapAppendLocal(k.Index) == nil {
			call, ok := ast.Unparen(k.Index).(*ast.CallExpr)
			if !ok {
				return ""
			}
			b := byteSnapshotInput(e.p, call)
			if b == nil || e.mapAppendLocal(b) == nil || !types.Identical(mt.Key(), types.Typ[types.String]) {
				return ""
			}
		}
		idx, m, slot = k, mt, i
	}
	if idx == nil {
		return ""
	}
	label := fmt.Sprintf("'go_loop_%d", n.Pos())
	var b strings.Builder
	fmt.Fprintf(&b, "{ let _grange = %s;\n%s: for (_gri, _grvalue) in _grange.char_indices() {\n", e.eval(n.X, types.Typ[types.String]), label)
	// Keep the map handle and key alive across both writes; e.eval on
	// string([]byte) is an owning Go string conversion, not a lookup-only borrow.
	fmt.Fprintf(&b, "let _gm_host = %s; let _gm_key = %s;\n", e.eval(idx.X, m), e.eval(idx.Index, m.Key()))
	for i, value := range []string{"_gri as i64", "_grvalue"} {
		if i == slot {
			fmt.Fprintf(&b, "_gm_host.put(_gm_key, %s);\n", value)
		} else if dst[i] != nil {
			id := ast.Unparen(dst[i]).(*ast.Ident)
			if id.Name != "_" {
				fmt.Fprintf(&b, "%s = %s;\n", e.lhs(id), value)
			}
		}
	}
	child := e.loopChild(binding, "break "+label, "continue "+label)
	child.stringRangeIndex = nil // not an index-only local binding
	b.WriteString(child.seq(n.Body.List, ret))
	b.WriteString("}\n}\n")
	return b.String()
}
