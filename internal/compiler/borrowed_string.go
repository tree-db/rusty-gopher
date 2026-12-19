package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// byteSnapshotInput recognizes the exact safe Go []byte-to-string
// conversion used by emission. The conversion reads the slice contents,
// even when its argument only produced a header (e.g. an array field view).
func byteSnapshotInput(p *Package, call *ast.CallExpr) ast.Expr {
	info := p.Info
	if len(call.Args) == 1 && !call.Ellipsis.IsValid() && info.Types[call.Fun].IsType() &&
		goStr(info.TypeOf(call)) && goBytes(info.TypeOf(call.Args[0])) {
		return call.Args[0]
	}
	return nil
}

// Use the exact same owned snapshot recognition in rendering and in the
// sibling storage-order check. A byte snapshot reads the live backing, even
// when a nominal conversion on its input merely copied a slice header.
func (e Emitter) ownedByteSnapshotInput(call *ast.CallExpr) ast.Expr {
	if x := byteSnapshotInput(e.p, call); x != nil {
		return x
	}
	info := e.p.Info
	if len(call.Args) == 1 && !call.Ellipsis.IsValid() && info.Types[call.Fun].IsType() &&
		e.namedByteSnapshot(info.TypeOf(call.Args[0]), info.TypeOf(call)) {
		return call.Args[0]
	}
	return nil
}

// Recognize precisely unsafe.String(&b[0], len(b)) where both b uses
// refer to the same local []byte binding. Go requires the bytes not to
// change while the result exists. Within that contract an owned copy
// has the same bytes (including invalid UTF-8), with no Rust unsafe.
func borrowedByteString(p *Package, call *ast.CallExpr) (buffer, unsafePkg *ast.Ident) {
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || p.Info.Uses[sel.Sel] != types.Unsafe.Scope().Lookup("String") {
		return nil, nil
	}
	imp, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	addr, ok := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return nil, nil
	}
	idx, ok := ast.Unparen(addr.X).(*ast.IndexExpr)
	if !ok {
		return nil, nil
	}
	z := p.Info.Types[idx.Index].Value
	if z == nil || z.Kind() != constant.Int || constant.Sign(z) != 0 {
		return nil, nil
	}
	b, ok := ast.Unparen(idx.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, ok := p.Info.Uses[b].(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
		!types.Identical(v.Type(), types.NewSlice(types.Typ[types.Byte])) {
		return nil, nil
	}
	l, ok := ast.Unparen(call.Args[1]).(*ast.CallExpr)
	if !ok || len(l.Args) != 1 || l.Ellipsis.IsValid() {
		return nil, nil
	}
	builtin, ok := ast.Unparen(l.Fun).(*ast.Ident)
	if !ok || p.Info.Uses[builtin] != types.Universe.Lookup("len") {
		return nil, nil
	}
	end, ok := ast.Unparen(l.Args[0]).(*ast.Ident)
	if !ok || p.Info.Uses[end] != v {
		return nil, nil
	}
	return b, imp
}

func (e Emitter) emitBorrowedByteString(b *ast.Ident) string {
	e.c.usesSlice = true
	e.c.files["go2rust-borrowed-string.json"] = []byte("{\n  \"adapter\": \"unsafe.String(&b[0], len(b))\",\n  \"rust_behavior\": \"owned byte snapshot\",\n  \"go_precondition\": \"backing bytes are immutable while the string exists\",\n  \"rust_unsafe\": false\n}\n")
	// Forming &b[0] fails for zero length even if len(b) is zero.
	return "{ let _g_bs = " + e.eval(b, nil) + "; assert!(_g_bs.len() != 0, \"slice index out of range\"); _g_bs.with_values(crate::go_string::Str::new) }"
}
