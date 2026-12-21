package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

// Require the actual bytes.NewReader object, not an arbitrary io.Reader.
// Other operations on this handle and its aliases retain the normal cursor.
func (e Emitter) fixedBinaryReader(x ast.Expr) bool {
	ctor := func(x ast.Expr) bool {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || e.readerKind(e.p.Info.TypeOf(call)) != bytesReader {
			return false
		}
		f := e.c.standardImportedFunc(e.p, call)
		return f != nil && f.Pkg().Path() == "bytes" && f.Pkg().Scope().Lookup("NewReader") == f
	}
	if ctor(x) {
		return true
	}
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if v == nil || e.readerKind(v.Type()) != bytesReader {
		return false
	}
	isVar := func(x ast.Expr) bool {
		if x == nil {
			return false
		}
		i, _ := ast.Unparen(x).(*ast.Ident)
		return i != nil && e.p.Info.Uses[i] == v
	}
	for _, f := range e.p.Files {
		if id.Pos() < f.Pos() || id.End() > f.End() {
			continue
		}
		found := false
		for n := range ast.Preorder(f) {
			switch s := n.(type) {
			case *ast.AssignStmt:
				if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
					i, _ := s.Lhs[0].(*ast.Ident)
					if i != nil && e.p.Info.Defs[i] == v && ctor(s.Rhs[0]) {
						found = true
					}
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

func (e Emitter) fixedScalarBinaryRead(n *ast.CallExpr, sel *ast.SelectorExpr, pkg *types.Package) string {
	fn, _ := e.p.Info.Uses[sel.Sel].(*types.Func)
	if fn == nil || fn.Pkg() != pkg || pkg.Scope().Lookup("Read") != fn || len(n.Args) != 3 || n.Ellipsis.IsValid() {
		e.reject(n, "binary.Read requires an exact typed direct call")
	}
	if !e.fixedBinaryReader(n.Args[0]) {
		e.reject(n, "binary.Read requires a stable stock bytes.NewReader")
	}
	order, name := exactFlagQualified(e.p, n.Args[1], "encoding/binary")
	ord, _ := order.(*types.Var)
	if ord == nil || ord.Pkg() != pkg || pkg.Scope().Lookup(name) != ord || (name != "LittleEndian" && name != "BigEndian") {
		e.reject(n.Args[1], "binary.Read requires a direct stock little- or big-endian order")
	}
	addr, _ := ast.Unparen(n.Args[2]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND || e.slotVar(addr.X) == nil {
		e.reject(n.Args[2], "binary.Read requires the address of a supported local numeric slot")
	}
	dst := e.slotVar(addr.X)
	b, _ := types.Unalias(dst.Type()).(*types.Basic)
	if b == nil {
		e.reject(addr, "binary.Read requires a builtin fixed-width numeric slot")
	}
	var width int
	switch b.Kind() {
	case types.Int8, types.Uint8:
		width = 1
	case types.Int16, types.Uint16:
		width = 2
	case types.Int32, types.Uint32:
		width = 4
	case types.Int64, types.Uint64, types.Float64:
		width = 8
	default:
		e.reject(addr, "binary.Read requires a builtin fixed-width numeric slot")
	}
	// Go's binary.Read decodes only after ReadFull succeeds. It still consumes
	// a short input, returning io.EOF or io.ErrUnexpectedEOF with no store.
	endian := "from_be_bytes"
	if name == "LittleEndian" {
		endian = "from_le_bytes"
	}
	e.markStreamIO(bytesReader)
	e.c.usesSlice = true
	w := strconv.Itoa(width)
	return "{ let _g_binary_reader = (" + e.eval(n.Args[0], nil) + ").as_reader(); let _g_target = " + e.eval(n.Args[2], nil) + "; let _g_wire = crate::go_slice::Slice::<u8>::make(" + w + ",None); let (_, _g_err) = crate::go_io::read_full(_g_binary_reader,_g_wire.clone()); if _g_err.is_none() { let _g_value = _g_wire.with_values(|b| " + e.basic(b, addr) + "::" + endian + "(b.try_into().unwrap())); _g_target.with_mut(|dst| *dst = _g_value); } _g_err }"
}
