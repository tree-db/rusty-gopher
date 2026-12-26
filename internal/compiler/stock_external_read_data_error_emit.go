package compiler

import (
	"go/ast"
	"go/types"
)

func (e Emitter) stockReadDataEndpoint() *stockReadDataErrorOwner {
	if e.c == nil || !e.test || e.genericName != "" {
		return nil
	}
	if s := e.c.stockExternalUnit; s != nil && s.pkg == e.p {
		return s.readDataError
	}
	return nil
}

func (q *stockReadDataErrorOwner) rustType(e Emitter) string {
	return e.object(q.named.Obj(), q.named.Obj().Name())
}

func (e Emitter) stockReadDataType(t types.Type) string {
	if q := e.stockReadDataEndpoint(); q != nil && t != nil && types.Identical(t, q.pointer) {
		e.c.usesPtr = true
		return "crate::go_ptr::Ptr<" + q.rustType(e) + ">"
	}
	return ""
}

func (e Emitter) stockReadDataRecord(s *ast.TypeSpec) string {
	q := e.stockReadDataEndpoint()
	if q == nil || q.spec != s {
		return ""
	}
	e.markStreamIO(byteBuffer)
	e.c.usesPtr = true
	// Only this actual embedded value buffer may be represented by the
	// native handle. The outer Go record remains a distinct shared slot.
	return "#[derive(Clone)]\npub struct " + name(q.named.Obj().Name()) + " {\n" +
		"pub " + name(q.field.Name()) + ": " + e.errorType() + ",\n" +
		"pub " + name(q.buffer.Name()) + ": crate::go_io::BytesBuffer,\n}\n"
}

func (e Emitter) stockReadDataReceiver(f *ast.FuncDecl, v *types.Var) string {
	q := e.stockReadDataEndpoint()
	if q == nil || q.method != f || q.receiver != v {
		return ""
	}
	e.c.usesPtr = true
	return q.rustType(e)
}

func (e Emitter) stockReadDataExpr(x ast.Expr) string {
	q := e.stockReadDataEndpoint()
	if q == nil {
		return ""
	}
	x = ast.Unparen(x)
	if x == q.addr {
		return e.object(q.input, q.input.Name()) + ".clone()"
	}
	if x == q.readError || q.branch != nil && (x == q.branch.errReads[0] || x == q.branch.errReads[1]) {
		sel := x.(*ast.SelectorExpr)
		v, _ := stockReadWriterIdent(e.p, sel.X).(*types.Var)
		if v == nil {
			e.reject(x, "checked data/error Buffer lost its status owner")
		}
		return e.object(v, v.Name()) + ".with(|s| s." + name(q.field.Name()) + ".clone())"
	}
	if x == q.underRead {
		// Clone the logical embedded handle, release the enclosing borrow,
		// and then call the real stock Reader on the original supplied slice.
		receiver := q.bufferValue(e, q.receiver)
		bytes := e.eval(q.underRead.Args[0], e.p.Info.TypeOf(q.underRead.Args[0]))
		return receiver + ".read(" + bytes + ")"
	}
	if x == q.underLen {
		e.c.usesByteBufferLen = true
		return q.bufferValue(e, q.receiver) + ".len()"
	}
	return ""
}

func (q *stockReadDataErrorOwner) bufferValue(e Emitter, v *types.Var) string {
	e.markStreamIO(byteBuffer)
	return e.object(v, v.Name()) + ".with(|s| s." + name(q.buffer.Name()) + ".clone())"
}

func (e Emitter) stockReadDataStatement(s ast.Stmt) string {
	q := e.stockReadDataEndpoint()
	if q == nil {
		return ""
	}
	switch s {
	case q.zero:
		e.markStreamIO(byteBuffer)
		e.c.usesPtr = true
		return "let " + e.object(q.input, q.input.Name()) + " = crate::go_ptr::Ptr::new(" +
			q.rustType(e) + " { " + name(q.field.Name()) + ": None, " +
			name(q.buffer.Name()) + ": crate::go_io::BytesBuffer::new() });\n"
	case q.initError:
		// Evaluate the real Go error creation/EOF operation before borrowing
		// the retained record mutably. Its Rc is never re-created on Read.
		return "{ let _g_original_status = " + e.eval(q.initError.Rhs[0], q.field.Type()) + "; " +
			e.object(q.input, q.input.Name()) + ".with_mut(|s| s." + name(q.field.Name()) + " = _g_original_status); }\n"
	}
	if q.branch != nil && s == q.branch.bind {
		x := q.branch.bind
		owner, _ := stockReadWriterIdent(e.p, x.Lhs[0]).(*types.Var)
		ok, _ := stockReadWriterIdent(e.p, x.Lhs[1]).(*types.Var)
		if owner == nil || ok == nil {
			e.reject(x, "checked data/error Buffer lost its true same-owner type assertion")
		}
		rw := e.c.stockExternalUnit.formal
		return "let " + e.object(owner, owner.Name()) + " = " + e.object(rw, rw.Name()) + ".clone();\n" +
			"let " + e.object(ok, ok.Name()) + " = true;\n"
	}
	return ""
}

func (q *stockReadDataErrorOwner) nativeReader(e Emitter, v *types.Var) string {
	e.markStreamIO(byteBuffer)
	fn, _ := e.p.Info.Defs[q.method.Name].(*types.Func)
	if fn == nil {
		e.reject(q.method, "exact data/error Buffer lost its retained Read method")
	}
	return "{ let _g_read_owner = " + e.object(v, v.Name()) + ".clone(); crate::go_io::Reader::from_fn(move |p| " +
		q.rustType(e) + "::" + e.c.readableName(fn, fn.Name()) + "(_g_read_owner.clone(), p)) }"
}
