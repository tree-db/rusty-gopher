package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"net"
	"strconv"
	"strings"
	"syscall"
)

type tcpLineFormat struct{ before, after string }
type tcpLinePlan struct {
	main, worker               *ast.FuncDecl
	imports                    map[*ast.ImportSpec]bool
	addr, listenErr, acceptErr string
	separator                  byte
	reply, readErr, writeErr   tcpLineFormat
	writeBytes                 *ast.CallExpr
}

//go:embed runtime/tcp_line.rs
var tcpLineRuntime string

func (p *tcpLinePlan) render() string {
	return fmt.Sprintf("pub fn g_main() {\n    crate::go_tcp_line::serve(%s, %s, %s, %du8, (%s, %s), (%s, %s), (%s, %s));\n}\n",
		quote(p.addr), rustLiteralByteString(p.listenErr), rustLiteralByteString(p.acceptErr), p.separator,
		rustLiteralByteString(p.reply.before), rustLiteralByteString(p.reply.after),
		rustLiteralByteString(p.readErr.before), rustLiteralByteString(p.readErr.after),
		rustLiteralByteString(p.writeErr.before), rustLiteralByteString(p.writeErr.after))
}

func (c *Compiler) emitTCPLine(top *strings.Builder) {
	if c.nativeTCPLine == nil {
		return
	}
	// The closed worker shares the same pinned calendar, Go Unicode
	// case map and UTF-8 decoder as the ordinary stock adapters.
	if c.nativeLogging == nil {
		top.WriteString("#[cfg(" + nativeLoggingTarget + ")]\nmod go_logging;\n")
		top.WriteString("#[cfg(not(" + nativeLoggingTarget + "))]\ncompile_error!(\"TCP line server requires Linux x86_64 GNU LP64\");\n")
		c.files["src/go_logging.rs"] = []byte(nativeLoggingRuntime)
	}
	top.WriteString("mod go_tcp_line;\n")
	var s strings.Builder
	s.WriteString(tcpLineRuntime)
	s.WriteString("\nfn errno_text(x: i32) -> Vec<u8> { match x {\n")
	for i := 1; i <= 133; i++ {
		fmt.Fprintf(&s, "%d => %s.to_vec(),\n", i, rustLiteralByteString(syscall.Errno(i).Error()))
	}
	s.WriteString("_ => format!(\"errno {}\", x).into_bytes(),\n} }\n")
	c.files["src/go_tcp_line.rs"] = []byte(s.String())
}

type tcpLineMatch struct {
	c *Compiler
	p *Package
}

func (l tcpLineMatch) method(n *ast.CallExpr, pkg, method string, arity int, receiver types.Object) bool {
	if n == nil || receiver == nil || n.Ellipsis.IsValid() || len(n.Args) != arity {
		return false
	}
	s, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || workerUse(l.p, s.X) != receiver {
		return false
	}
	sel := l.p.Info.Selections[s]
	return sel != nil && sel.Kind() == types.MethodVal && sel.Obj().Pkg() != nil && sel.Obj().Pkg().Path() == pkg && sel.Obj().Name() == method
}
func (l tcpLineMatch) close(s ast.Stmt, recv types.Object) bool {
	d, ok := s.(*ast.DeferStmt)
	return ok && l.method(d.Call, "net", "Close", 0, recv)
}
func (l tcpLineMatch) errorBranch(s ast.Stmt, err types.Object) []ast.Stmt {
	n, ok := s.(*ast.IfStmt)
	if !ok || err == nil || n.Init != nil || n.Else != nil {
		return nil
	}
	x, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if !ok || x.Op != token.NEQ {
		return nil
	}
	a, b := workerUse(l.p, x.X), workerUse(l.p, x.Y)
	nilObj := types.Universe.Lookup("nil")
	if !(a == err && b == nilObj || b == err && a == nilObj) {
		return nil
	}
	return n.Body.List
}
func (l tcpLineMatch) logText(s ast.Stmt, method string, err types.Object) (string, bool) {
	n := workerStmtCall(s)
	if !workerStockCall(l.c, l.p, n, "log", method) || len(n.Args) != 2 || workerUse(l.p, n.Args[1]) != err {
		return "", false
	}
	text, ok := workerConstString(l.p, n.Args[0])
	return text, ok && len(text) <= 1024
}
func tcpOneFormat(text, marker string) (tcpLineFormat, bool) {
	a, b, ok := strings.Cut(text, marker)
	return tcpLineFormat{a, b}, ok && !strings.Contains(a, "%") && !strings.Contains(b, "%") && len(text) <= 1024
}
func (l tcpLineMatch) main(plan *tcpLinePlan) bool {
	b := plan.main.Body.List
	if len(b) != 4 {
		return false
	}
	a := urlLexDefine(b[0], 2)
	if a == nil {
		return false
	}
	listen := urlLexCall(a.Rhs[0])
	if !workerStockCall(l.c, l.p, listen, "net", "Listen") || len(listen.Args) != 2 {
		return false
	}
	proto, ok := workerConstString(l.p, listen.Args[0])
	addr, valid := workerConstString(l.p, listen.Args[1])
	if !ok || proto != "tcp" || !valid {
		return false
	}
	host, portText, e := net.SplitHostPort(addr)
	if e != nil || (host != "" && host != "127.0.0.1" && host != "::1") || len(portText) == 0 {
		return false
	}
	port, e := strconv.ParseUint(portText, 10, 16)
	if e != nil || port == 0 || strconv.FormatUint(port, 10) != portText {
		return false
	}
	// SplitHostPort accepts bracketed IPv4 and empty hosts as well.
	// Emit their equivalent canonical spellings for Rust's address parser.
	plan.addr = net.JoinHostPort(host, portText)
	ln := workerDef(l.p, a.Lhs[0])
	err := workerDef(l.p, a.Lhs[1])
	branch := l.errorBranch(b[1], err)
	if ln == nil || len(branch) != 1 || !l.close(b[2], ln) {
		return false
	}
	plan.listenErr, ok = l.logText(branch[0], "Fatal", err)
	if !ok {
		return false
	}
	loop, ok := b[3].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 3 {
		return false
	}
	b = loop.Body.List
	a = urlLexDefine(b[0], 2)
	if a == nil || !l.method(urlLexCall(a.Rhs[0]), "net", "Accept", 0, ln) {
		return false
	}
	conn := workerDef(l.p, a.Lhs[0])
	err = workerDef(l.p, a.Lhs[1])
	branch = l.errorBranch(b[1], err)
	if conn == nil || len(branch) != 2 {
		return false
	}
	plan.acceptErr, ok = l.logText(branch[0], "Println", err)
	if !ok {
		return false
	}
	cont, ok := branch[1].(*ast.BranchStmt)
	if !ok || cont.Tok != token.CONTINUE || cont.Label != nil {
		return false
	}
	goStmt, ok := b[2].(*ast.GoStmt)
	if !ok || goStmt.Call.Ellipsis.IsValid() || len(goStmt.Call.Args) != 1 || workerUse(l.p, goStmt.Call.Args[0]) != conn {
		return false
	}
	return workerUse(l.p, goStmt.Call.Fun) == l.p.Info.Defs[plan.worker.Name]
}

func (l tcpLineMatch) worker(plan *tcpLinePlan) bool {
	b := plan.worker.Body.List
	sig := l.p.Info.Defs[plan.worker.Name].Type().(*types.Signature)
	if (len(b) != 7 && len(b) != 8) || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return false
	}
	conn := sig.Params().At(0)
	if !l.close(b[0], conn) {
		return false
	}
	a := urlLexDefine(b[1], 1)
	if a == nil {
		return false
	}
	r := urlLexCall(a.Rhs[0])
	reader := workerDef(l.p, a.Lhs[0])
	if reader == nil || !workerStockCall(l.c, l.p, r, "bufio", "NewReader") || len(r.Args) != 1 || workerUse(l.p, r.Args[0]) != conn {
		return false
	}
	a = urlLexDefine(b[2], 2)
	if a == nil {
		return false
	}
	read := urlLexCall(a.Rhs[0])
	if !l.method(read, "bufio", "ReadString", 1, reader) {
		return false
	}
	delim, ok := workerConstInt(l.p, read.Args[0])
	if !ok || delim < 0 || delim > 255 {
		return false
	}
	plan.separator = byte(delim)
	msg, err := workerDef(l.p, a.Lhs[0]), workerDef(l.p, a.Lhs[1])
	branch := l.errorBranch(b[3], err)
	if msg == nil || len(branch) != 2 {
		return false
	}
	ret, ok := branch[1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 0 {
		return false
	}
	text, ok := l.logText(branch[0], "Printf", err)
	if !ok {
		return false
	}
	if plan.readErr, ok = tcpOneFormat(text, "%v"); !ok {
		return false
	}
	i := 4
	var upper *ast.CallExpr
	var upperObj types.Object
	if len(b) == 8 {
		a = urlLexDefine(b[i], 1)
		if a == nil || workerDef(l.p, a.Lhs[0]) == nil {
			return false
		}
		upperObj = workerDef(l.p, a.Lhs[0])
		upper = urlLexCall(a.Rhs[0])
		i++
	}
	a = urlLexDefine(b[i], 1)
	if a == nil {
		return false
	}
	ack := workerDef(l.p, a.Lhs[0])
	f := urlLexCall(a.Rhs[0])
	if ack == nil || !workerStockCall(l.c, l.p, f, "fmt", "Sprintf") || len(f.Args) != 2 {
		return false
	}
	text, ok = workerConstString(l.p, f.Args[0])
	if !ok {
		return false
	}
	if plan.reply, ok = tcpOneFormat(text, "%s"); !ok {
		return false
	}
	if upperObj == nil {
		upper = urlLexCall(f.Args[1])
	} else if workerUse(l.p, f.Args[1]) != upperObj {
		return false
	}
	if !workerStockCall(l.c, l.p, upper, "strings", "ToUpper") || len(upper.Args) != 1 {
		return false
	}
	trim := urlLexCall(upper.Args[0])
	if !workerStockCall(l.c, l.p, trim, "strings", "TrimSpace") || len(trim.Args) != 1 || workerUse(l.p, trim.Args[0]) != msg {
		return false
	}
	write, ok := b[i+1].(*ast.AssignStmt)
	if !ok || write.Tok != token.ASSIGN || len(write.Lhs) != 2 || !urlLexBlank(write.Lhs[0]) || workerUse(l.p, write.Lhs[1]) != err || len(write.Rhs) != 1 {
		return false
	}
	w := urlLexCall(write.Rhs[0])
	if !l.method(w, "net", "Write", 1, conn) {
		return false
	}
	conv := urlLexCall(w.Args[0])
	if conv == nil || len(conv.Args) != 1 || !l.p.Info.Types[conv.Fun].IsType() || !goBytes(l.p.Info.TypeOf(conv)) || workerUse(l.p, conv.Args[0]) != ack {
		return false
	}
	plan.writeBytes = conv
	branch = l.errorBranch(b[i+2], err)
	if len(branch) != 1 {
		return false
	}
	text, ok = l.logText(branch[0], "Printf", err)
	if !ok {
		return false
	}
	plan.writeErr, ok = tcpOneFormat(text, "%v")
	return ok
}

func (c *Compiler) collectTCPLine() {
	if len(c.pkgs) != 1 || !c.stockURLNet || !c.stockClassicLog || !c.stockScannerBufio || !c.stockStringByte || !c.standardFmtErrors {
		return
	}
	for k, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		plan := &tcpLinePlan{imports: map[*ast.ImportSpec]bool{}}
		for _, group := range f.Comments {
			for _, co := range group.List {
				if strings.HasPrefix(co.Text, "//go:") {
					return
				}
			}
		}
		for _, im := range f.Imports {
			v := testImportObject(p, im)
			if v == nil || v.Name() == "_" || v.Name() == "." {
				return
			}
			path := v.Imported().Path()
			if c.pkgs[path] != nil || (path != "net" && path != "log" && path != "fmt" && path != "bufio" && path != "strings") {
				return
			}
			plan.imports[im] = true
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || d.Body == nil || d.Name.Name == "init" {
					return
				}
				if d.Name.Name == "main" {
					if plan.main != nil {
						return
					}
					plan.main = d
				} else {
					if plan.worker != nil {
						return
					}
					plan.worker = d
				}
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					return
				}
			default:
				return
			}
		}
		l := tcpLineMatch{c: c, p: p}
		if plan.main == nil || plan.worker == nil || !l.main(plan) || !l.worker(plan) {
			return
		}
		c.workerStockProfile(plan.main, "TCP line listener requires pinned stock Go 1.26.3 with no experiments")
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "TCP line listener requires pinned Linux amd64-v1; default append profile")
		}
		c.usesStd, c.usesSlice = true, true
		c.searchPrimitives |= stringTrimSpace
		c.stringTransforms |= stringUpper
		// The checked stock TCP Write only consumes the initialized
		// bytes of this exact, nonescaping conversion.
		c.noteByteContentsArgument(plan.writeBytes)
		c.nativeTCPLine = plan
	}
}
