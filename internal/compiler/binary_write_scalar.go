package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A direct new(bytes.Buffer) assigned to a never-rebound local always yields
// a concrete nonnil sink. Aliases of its pointee are fine: writing goes through
// the existing live buffer, not through a copied Vec or fresh empty target.
func (e Emitter) fixedBinaryWriteBuffer(x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || e.readerKind(v.Type()) != byteBuffer {
		return false
	}
	isVar := func(x ast.Expr) bool {
		if x == nil {
			return false
		}
		id, _ := ast.Unparen(x).(*ast.Ident)
		return id != nil && e.p.Info.Uses[id] == v
	}
	for _, f := range e.p.Files {
		if id.Pos() < f.Pos() || id.End() > f.End() {
			continue
		}
		found := false
		for n := range ast.Preorder(f) {
			switch s := n.(type) {
			case *ast.AssignStmt:
				if e.freshBufferVar(s) == v {
					found = true
				}
				for _, lhs := range s.Lhs {
					if isVar(lhs) {
						return false
					}
				}
			case *ast.RangeStmt:
				if isVar(s.Key) || isVar(s.Value) {
					return false
				}
			case *ast.UnaryExpr:
				if s.Op == token.AND && isVar(s.X) {
					return false
				}
			}
		}
		return found
	}
	return false
}

func (e Emitter) fixedScalarBinaryWrite(n *ast.CallExpr, sel *ast.SelectorExpr, pkg *types.Package) string {
	fn, ok := e.p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() != pkg || pkg.Scope().Lookup("Write") != fn || len(n.Args) != 3 || n.Ellipsis.IsValid() {
		e.reject(n, "binary.Write requires an exact typed direct call")
	}
	if !e.fixedBinaryWriteBuffer(n.Args[0]) {
		e.reject(n, "binary.Write requires an unrebound local new(bytes.Buffer)")
	}
	order, name := exactFlagQualified(e.p, n.Args[1], "encoding/binary")
	ord, ok := order.(*types.Var)
	if !ok || ord.Pkg() != pkg || pkg.Scope().Lookup(name) != ord || (name != "LittleEndian" && name != "BigEndian") {
		e.reject(n.Args[1], "binary.Write requires a direct stock little- or big-endian order")
	}
	t, _ := types.Unalias(e.p.Info.TypeOf(n.Args[2])).(*types.Basic)
	if t == nil {
		e.reject(n.Args[2], "binary.Write requires a builtin fixed-width numeric value")
	}
	switch t.Kind() {
	case types.Int8, types.Int16, types.Int32, types.Int64, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Float32, types.Float64:
	default:
		e.reject(n.Args[2], "binary.Write requires a builtin fixed-width numeric value")
	}
	orderMethod := "to_be_bytes"
	if name == "LittleEndian" {
		orderMethod = "to_le_bytes"
	}
	e.markStreamIO(byteBuffer)
	e.noteBufferWrite(n)
	e.c.usesSlice = true
	return "{ let _g_binary_dst = " + e.eval(n.Args[0], nil) + "; let _g_binary_value = " + e.eval(n.Args[2], t) +
		"; _g_binary_dst.write(crate::go_slice::Slice::literal(_g_binary_value." + orderMethod + "().to_vec())).1 }"
}
