package main

import (
	"go/ast"
	"go/types"
)

// Only require the additional enclosing-operand guard for the newly
// admitted standard operations. Other unrelated programs keep their
// existing acceptance scope. This runs on checked Go selections, before
// emitting the runtime choice, including local implicit address taking.
func (e Emitter) needsBufferOrder(call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	// Fast skip for unrelated calls; the selected go/types object still
	// decides every actual classification below.
	switch sel.Sel.Name {
	case "IsSpace":
		id, _ := ast.Unparen(sel.X).(*ast.Ident)
		pkg, _ := e.p.Info.Uses[id].(*types.PkgName)
		fn, _ := e.p.Info.Uses[sel.Sel].(*types.Func)
		return pkg != nil && pkg.Imported().Path() == "unicode" && e.c.pkgs["unicode"] == nil &&
			fn != nil && fn.Pkg() == pkg.Imported()
	case "NewBuffer":
		return e.checkedBufferConstructor(call) != nil &&
			(e.c.ownedBufferConsumes[call] != nil || e.emptyBufferCapacity(call.Args[0]) != nil)
	case "WriteTo", "WriteRune", "Len", "Reset":
		s := e.p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return false
		}
		f, _ := s.Obj().(*types.Func)
		if f == nil || f.Pkg() == nil || f.Pkg().Path() != "bytes" || e.c.pkgs["bytes"] != nil {
			return false
		}
		recv := f.Type().(*types.Signature).Recv()
		return recv != nil && e.readerKind(recv.Type()) == byteBuffer
	}
	return false
}
