package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const deferredRegularFileFeature = "closed native regular file with a deferred checked close"

func (l *regularReadLowerer) fileDeferShort(stmt ast.Stmt, n int) (*ast.AssignStmt, *ast.CallExpr) {
	a, ok := stmt.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != n || len(a.Rhs) != 1 {
		return nil, nil
	}
	call := regularReadCall(a.Rhs[0])
	if call == nil {
		return nil, nil
	}
	for _, x := range a.Lhs {
		if v := l.object(x, true); v == nil || v.Name() == "_" {
			return nil, nil
		}
	}
	return a, call
}

func (l *regularReadLowerer) fileDeferPrintln(stmt ast.Stmt) (string, bool) {
	call := regularFileDeferExpr(stmt)
	if !l.stock(call, "fmt", "Println") || len(call.Args) != 1 {
		return "", false
	}
	s, ok := regularReadLiteral(l.p, call.Args[0])
	return s + "\n", ok
}

func regularFileDeferExpr(stmt ast.Stmt) *ast.CallExpr {
	s, _ := stmt.(*ast.ExprStmt)
	if s == nil {
		return nil
	}
	return regularReadCall(s.X)
}

func (l *regularReadLowerer) fileDeferFunc(c *ast.CallExpr, arg *types.Var, decls map[*types.Func]*ast.FuncDecl) *ast.FuncDecl {
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 || l.object(c.Args[0], false) != arg {
		return nil
	}
	id, _ := ast.Unparen(c.Fun).(*ast.Ident)
	if id == nil {
		return nil
	}
	fn, _ := l.p.Info.Uses[id].(*types.Func)
	return decls[fn]
}

func (l *regularReadLowerer) fileDeferSignature(f *ast.FuncDecl, param types.Type, results ...types.Type) *types.Var {
	d, _ := l.p.Info.Defs[f.Name].(*types.Func)
	if d == nil || f.Recv != nil || f.Type.TypeParams != nil {
		return nil
	}
	s := d.Type().(*types.Signature)
	if s.Variadic() || s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), param) || s.Results().Len() != len(results) {
		return nil
	}
	for i, r := range results {
		if v := s.Results().At(i); v.Name() != "" || !types.Identical(v.Type(), r) {
			return nil
		}
	}
	return s.Params().At(0)
}

func (l *regularReadLowerer) fileDeferCheck(stmt ast.Stmt, err *types.Var) bool {
	i, ok := stmt.(*ast.IfStmt)
	if !ok || i.Init != nil || i.Else != nil || len(i.Body.List) != 1 ||
		err == nil || !types.Identical(err.Type(), regularReadErrorType()) {
		return false
	}
	b, _ := ast.Unparen(i.Cond).(*ast.BinaryExpr)
	if b == nil || b.Op != token.NEQ ||
		!(l.object(b.X, false) == err && l.builtin(b.Y, "nil") ||
			l.object(b.Y, false) == err && l.builtin(b.X, "nil")) {
		return false
	}
	call := regularFileDeferExpr(i.Body.List[0])
	return call != nil && l.builtin(call.Fun, "panic") && len(call.Args) == 1 &&
		l.object(call.Args[0], false) == err
}

// Prove the closed command and every effect of its three helpers before
// replacing them. No general defer, user panic/unwind, file-handle escape, or
// ordinary preexisting os.Create target is admitted by this profile.
func (l *regularReadLowerer) deferredFileBody(main *ast.FuncDecl, helpers []*ast.FuncDecl) (string, map[*ast.FuncDecl]bool, bool) {
	body := main.Body.List
	if len(body) != 4 || len(helpers) != 3 || len(l.pkgs) != 3 ||
		l.pkgs["fmt"] == nil || l.pkgs["path/filepath"] == nil || l.pkgs["os"] == nil {
		return "", nil, false
	}
	file, _ := l.pkgs["os"].Scope().Lookup("File").(*types.TypeName)
	if file == nil || file.IsAlias() {
		return "", nil, false
	}
	fp := types.NewPointer(file.Type())
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, d := range helpers {
		f, _ := l.p.Info.Defs[d.Name].(*types.Func)
		if f == nil || f.Exported() || f.Parent() != l.p.Type.Scope() ||
			d.Recv != nil || d.Type.TypeParams != nil || d.Body == nil {
			return "", nil, false
		}
		decls[f] = d
	}
	pathSet, join := l.fileDeferShort(body[0], 1)
	ownerSet, open := l.fileDeferShort(body[1], 1)
	d, _ := body[2].(*ast.DeferStmt)
	attempt := regularFileDeferExpr(body[3])
	if pathSet == nil || ownerSet == nil || d == nil || attempt == nil {
		return "", nil, false
	}
	leaf, ok := l.tempLeaf(join)
	path := l.object(pathSet.Lhs[0], true)
	owner := l.object(ownerSet.Lhs[0], true)
	if !ok || !types.Identical(path.Type(), types.Typ[types.String]) || !types.Identical(owner.Type(), fp) {
		return "", nil, false
	}
	openDecl := l.fileDeferFunc(open, path, decls)
	closeDecl := l.fileDeferFunc(d.Call, owner, decls)
	writeDecl := l.fileDeferFunc(attempt, owner, decls)
	if openDecl == nil || closeDecl == nil || writeDecl == nil ||
		openDecl == closeDecl || openDecl == writeDecl || writeDecl == closeDecl {
		return "", nil, false
	}
	openParam := l.fileDeferSignature(openDecl, types.Typ[types.String], fp)
	closeParam := l.fileDeferSignature(closeDecl, fp)
	writeParam := l.fileDeferSignature(writeDecl, fp)
	o, w, k := openDecl.Body.List, writeDecl.Body.List, closeDecl.Body.List
	if openParam == nil || closeParam == nil || writeParam == nil || len(o) != 4 || len(w) != 2 || len(k) != 3 {
		return "", nil, false
	}
	createLine, openPrint := l.fileDeferPrintln(o[0])
	writeLine, writePrint := l.fileDeferPrintln(w[0])
	closeLine, closePrint := l.fileDeferPrintln(k[0])
	if !openPrint || !writePrint || !closePrint {
		return "", nil, false
	}
	created, createCall := l.fileDeferShort(o[1], 2)
	ret, _ := o[3].(*ast.ReturnStmt)
	if created == nil || !l.stock(createCall, "os", "Create") || len(createCall.Args) != 1 ||
		l.object(createCall.Args[0], false) != openParam ||
		!l.fileDeferCheck(o[2], l.object(created.Lhs[1], true)) ||
		ret == nil || len(ret.Results) != 1 || l.object(ret.Results[0], false) != l.object(created.Lhs[0], true) {
		return "", nil, false
	}
	out := regularFileDeferExpr(w[1])
	if !l.stock(out, "fmt", "Fprintln") || len(out.Args) != 2 || l.object(out.Args[0], false) != writeParam {
		return "", nil, false
	}
	text, ok := regularReadLiteral(l.p, out.Args[1])
	closed, closeCall := l.fileDeferShort(k[1], 1)
	if !ok || closed == nil || !l.method(closeCall, "os", "File", "Close", closeParam) ||
		len(closeCall.Args) != 0 || !l.fileDeferCheck(k[2], l.object(closed.Lhs[0], true)) {
		return "", nil, false
	}

	var code strings.Builder
	// Validate the synthetic output domain before any observable work.
	code.WriteString("let _g_write_root = crate::go_regular_read::PrivateOutput::fresh();\n")
	fmt.Fprintf(&code, "crate::go_regular_read::write_stdout(%s);\n", rustByteLiteral(createLine))
	fmt.Fprintf(&code, "let mut _g_write_owner = _g_write_root.create_deferred(%s);\n", rustByteLiteral(leaf))
	fmt.Fprintf(&code, "crate::go_regular_read::write_stdout(%s);\n", rustByteLiteral(writeLine))
	fmt.Fprintf(&code, "_g_write_owner.write_ignored(%s);\n", rustByteLiteral(text+"\n"))
	fmt.Fprintf(&code, "crate::go_regular_read::write_stdout(%s);\n", rustByteLiteral(closeLine))
	code.WriteString("_g_write_owner.close_checked();\n")
	return code.String(), map[*ast.FuncDecl]bool{openDecl: true, writeDecl: true, closeDecl: true}, true
}

const nativeDeferredRegularFileRuntime = `
impl DeferredFileWriter {
    pub(crate) fn write_ignored(&mut self, bytes: &[u8]) {
        // fmt.Fprintln already read every operand and ignores both results.
        // The real regular-file write may retain a short prefix on error.
        let _ = self.0.as_mut().expect("proved owner").fd.write_all(bytes);
    }

    pub(crate) fn close_checked(mut self) {
        let file = self.0.take().expect("proved deferred close");
        if let Err(e) = close_once(file.fd) {
            write_error(b"close", &file.path, &e);
        }
    }
}
`
