package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// This is consuming dispatch, not a general bridge to io.Reader. The pinned
// read loop calls Read synchronously and does not store the receiver or any
// interface value. Only the Go pointer value is retained across calls; no Rust
// record/backing borrow is live over those calls.
func (e Emitter) directBufferedReadAll(n *ast.CallExpr, f *types.Func) (string, bool) {
	if !e.c.nativeBufioGraph || e.c.usesErrorValues() || f.Name() != "ReadAll" ||
		f.Pkg() == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup("ReadAll") != f ||
		len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return "", false
	}
	a := n.Args[0]
	t := e.p.Info.TypeOf(a)
	obj := e.ptrElem(t)
	// Keep all existing std/leaf/i-o interface lowering and output unchanged.
	// Limit this pass to a selected local concrete record with its own body.
	if obj == nil || obj.TypeArgs().Len() != 0 || obj.Obj().Pkg() != e.p.Type {
		return "", false
	}
	record, ok := obj.Underlying().(*types.Struct)
	if !ok {
		return "", false
	}
	hasBuffer := false
	for i := 0; i < record.NumFields(); i++ {
		field := record.Field(i)
		if !field.Embedded() && !field.Exported() && e.readerKind(field.Type()) == bufferedReader {
			hasBuffer = true
			break
		}
	}
	if !hasBuffer {
		return "", false
	}
	sel := types.NewMethodSet(t).Lookup(nil, "Read")
	if sel == nil || len(sel.Index()) != 1 {
		return "", false
	}
	method, ok := sel.Obj().(*types.Func)
	if !ok {
		return "", false
	}
	m := method.Type().(*types.Signature)
	std := f.Type().(*types.Signature)
	if m.Recv() == nil || !types.Identical(m.Recv().Type(), t) || m.Variadic() ||
		m.Params().Len() != 1 || !types.Identical(m.Params().At(0).Type(), types.NewSlice(types.Typ[types.Uint8])) ||
		m.Results().Len() != 2 || !types.Identical(m.Results().At(0).Type(), types.Typ[types.Int]) ||
		!goError(m.Results().At(1).Type()) || std.Recv() != nil || std.Params().Len() != 1 {
		return "", false
	}
	iface, ok := std.Params().At(0).Type().Underlying().(*types.Interface)
	if !ok || !types.Implements(t, iface) {
		return "", false
	}
	selectedBody := false
	for _, file := range e.p.Files {
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil && e.p.Info.Defs[fd.Name] == method {
				selectedBody = true
				break
			}
		}
		if selectedBody {
			break
		}
	}
	if !selectedBody {
		return "", false
	}
	e.checkSiblingTrapOrder(n.Args, "stream arguments mix calls with potentially trapping operands")
	receiver := e.eval(a, nil)
	e.c.usesReaderIO, e.c.usesDirectBufferedReadAll = true, true
	return "{ let _g_direct_readall_ptr = " + receiver + "; crate::go_io::read_all_with(|_g_direct_readall_buf| " +
		e.receiverType(obj, a) + "::" + name(method.Name()) + "(_g_direct_readall_ptr.clone(), _g_direct_readall_buf)) }", true
}

// Use the exact already qualified ReadAll loop. Do not alter any generated
// runtime bytes in packages without the new dispatch.
func directReadAllRuntime() string {
	const oldHead = "pub fn read_all(reader: Reader) -> (Slice<u8>, GError) {"
	const oldCall = "reader.read(current.view(Some(used), Some(cap), None))"
	const newHead = `pub fn read_all(reader: Reader) -> (Slice<u8>, GError) {
    read_all_with(|p| reader.read(p))
}
pub(crate) fn read_all_with(mut read: impl FnMut(Slice<u8>) -> ReadResult) -> (Slice<u8>, GError) {`
	if strings.Count(readAllRuntime, oldHead) != 1 || strings.Count(readAllRuntime, oldCall) != 1 {
		fail("stdlib-profile", "cannot identify pinned io.ReadAll dispatch")
	}
	return strings.Replace(strings.Replace(readAllRuntime, oldHead, newHead, 1),
		oldCall, "read(current.view(Some(used), Some(cap), None))", 1)
}
