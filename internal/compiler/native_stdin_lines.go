package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const nativeStdinLinesFeature = "closed stock stdin ScanLines"

type nativeStdinLinesPlan struct {
	main    *ast.FuncDecl
	start   *ast.CallExpr
	imports map[*ast.ImportSpec]bool
	body    string
	upper   bool
}

type nativeStdinLineEmitter struct {
	c       *Compiler
	p       *Package
	scanner *types.Var
	locals  map[*types.Var]string
	b       strings.Builder
	upper   bool
}

func (e *nativeStdinLineEmitter) binding(v *types.Var, legacy string) string {
	if e.c.rustLayout != nil {
		return e.c.readableName(v, v.Name())
	}
	return legacy
}

func (e *nativeStdinLineEmitter) scannerBinding() string {
	return e.binding(e.scanner, "_g_scanner")
}

func scannerExprCall(x ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	return call
}

func scannerVar(p *Package, x ast.Expr, def bool) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	obj := p.Info.Uses[id]
	if def {
		obj = p.Info.Defs[id]
	}
	v, _ := obj.(*types.Var)
	return v
}

func (e *nativeStdinLineEmitter) method(call *ast.CallExpr, name string) bool {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || scannerVar(e.p, s.X, false) != e.scanner {
		return false
	}
	m := e.p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || m.Obj().Name() != name ||
		m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "bufio" {
		return false
	}
	ptr, _ := m.Recv().(*types.Pointer)
	if ptr == nil {
		return false
	}
	n, _ := ptr.Elem().(*types.Named)
	return n != nil && n.Obj() == m.Obj().Pkg().Scope().Lookup("Scanner")
}

func (e *nativeStdinLineEmitter) stringValue(x ast.Expr, inLoop bool, err *types.Var) string {
	x = ast.Unparen(x)
	t := e.p.Info.Types[x]
	if t.Value != nil && t.Value.Kind() == constant.String &&
		types.Identical(types.Default(t.Type), types.Typ[types.String]) {
		return "crate::go_string::Str::new(" + rustByteLiteral(constant.StringVal(t.Value)) + ")"
	}
	v := scannerVar(e.p, x, false)
	if err != nil && v == err {
		return e.binding(err, "_g_scan_err") + ".clone()"
	}
	if !inLoop {
		return ""
	}
	if text := e.locals[v]; text != "" {
		return text + ".clone()"
	}
	if call, ok := x.(*ast.CallExpr); ok {
		if e.method(call, "Text") {
			return e.scannerBinding() + ".text()"
		}
		if e.c.stringTransformCall(e.p, call) == stringUpper {
			src := e.stringValue(call.Args[0], true, nil)
			if src != "" {
				e.upper = true
				return "crate::go_std::strings_to_upper(" + src + ")"
			}
		}
	}
	return ""
}

func (e *nativeStdinLineEmitter) output(call *ast.CallExpr, err *types.Var) bool {
	if call == nil {
		return false
	}
	offset, write := 0, "line"
	if err == nil {
		if !terminalStockFunction(e.p, call, "fmt", "Println") {
			return false
		}
	} else {
		if !terminalStockFunction(e.p, call, "fmt", "Fprintln") || len(call.Args) == 0 {
			return false
		}
		obj, name := exactFlagQualified(e.p, call.Args[0], "os")
		if _, ok := obj.(*types.Var); !ok || name != "Stderr" {
			return false
		}
		offset, write = 1, "error_line"
	}
	var args []string
	for _, arg := range call.Args[offset:] {
		x := e.stringValue(arg, err == nil, err)
		if x == "" {
			return false
		}
		args = append(args, x)
	}
	fmt.Fprintf(&e.b, "crate::go_stdin_lines::%s(&[%s]);\n", write, strings.Join(args, ","))
	return true
}

func scannerDefine(p *Package, st ast.Stmt) (*types.Var, ast.Expr) {
	a, _ := st.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return scannerVar(p, a.Lhs[0], true), a.Rhs[0]
}

func (e *nativeStdinLineEmitter) scanLoop(n *ast.ForStmt) bool {
	if n == nil || n.Init != nil || n.Cond == nil || n.Post != nil ||
		len(n.Body.List) == 0 || len(n.Body.List) > 32 ||
		!e.method(scannerExprCall(n.Cond), "Scan") {
		return false
	}
	fmt.Fprintf(&e.b, "while %s.scan() {\n", e.scannerBinding())
	for _, st := range n.Body.List {
		switch x := st.(type) {
		case *ast.AssignStmt:
			v, rhs := scannerDefine(e.p, x)
			if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) {
				return false
			}
			render := e.stringValue(rhs, true, nil)
			if render == "" {
				return false
			}
			slot := e.binding(v, fmt.Sprintf("_g_line_%d", len(e.locals)))
			e.locals[v] = slot
			fmt.Fprintf(&e.b, "let %s = %s;\n", slot, render)
		case *ast.ExprStmt:
			if !e.output(scannerExprCall(x.X), nil) {
				return false
			}
		case *ast.EmptyStmt:
		default:
			return false
		}
	}
	e.b.WriteString("}\n")
	return true
}

func (e *nativeStdinLineEmitter) scanError(n *ast.IfStmt) bool {
	if n == nil || n.Init == nil || n.Else != nil || len(n.Body.List) != 2 {
		return false
	}
	v, x := scannerDefine(e.p, n.Init)
	if v == nil || !goError(v.Type()) || !e.method(scannerExprCall(x), "Err") {
		return false
	}
	test, _ := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.NEQ || scannerVar(e.p, test.X, false) != v {
		return false
	}
	id, _ := ast.Unparen(test.Y).(*ast.Ident)
	if id == nil || e.p.Info.Uses[id] != types.Universe.Lookup("nil") {
		return false
	}
	report, _ := n.Body.List[0].(*ast.ExprStmt)
	exit, _ := n.Body.List[1].(*ast.ExprStmt)
	if report == nil || exit == nil {
		return false
	}
	call := scannerExprCall(exit.X)
	if call == nil || !terminalStockFunction(e.p, call, "os", "Exit") || len(call.Args) != 1 {
		return false
	}
	status := e.p.Info.Types[ast.Unparen(call.Args[0])].Value
	if status == nil || status.Kind() != constant.Int {
		return false
	}
	code, ok := constant.Int64Val(status)
	if !ok || code < 0 || code > 255 {
		return false
	}
	fmt.Fprintf(&e.b, "if let Some(%s) = %s.error() {\n", e.binding(v, "_g_scan_err"), e.scannerBinding())
	if !e.output(scannerExprCall(report.X), v) {
		return false
	}
	fmt.Fprintf(&e.b, "std::process::exit(%d);\n}\n", code)
	return true
}

// planNativeStdinLines accounts for the entire command without changing
// compiler state. The readable gate can reuse exactly this typed proof;
// the actual collector still enforces the pinned native runtime profile.
func (c *Compiler) planNativeStdinLines() *nativeStdinLinesPlan {
	if !c.stockScannerBufio || !c.stockProcessOS || !c.standardFmtErrors || len(c.pkgs) != 1 ||
		c.pkgs["strings"] != nil || c.pkgs["bufio"] != nil || c.pkgs["os"] != nil || c.pkgs["fmt"] != nil {
		return nil
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			return nil
		}
		plan := &nativeStdinLinesPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, f := range p.Files {
			if phys := c.fs.File(f.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return nil
			}
			for _, comments := range f.Comments {
				for _, comment := range comments.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return nil
					}
				}
			}
			for _, im := range f.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." {
					return nil
				}
				switch binding.Imported().Path() {
				case "fmt", "os", "bufio", "strings":
					plan.imports[im] = true
				default:
					return nil
				}
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return nil
					}
				case *ast.FuncDecl:
					if n.Name.Name != "main" || n.Body == nil || n.Recv != nil || plan.main != nil {
						return nil
					}
					plan.main = n
				default:
					return nil
				}
			}
		}
		if plan.main == nil || len(plan.main.Body.List) < 2 || len(plan.main.Body.List) > 3 {
			return nil
		}
		st := plan.main.Body.List
		v, x := scannerDefine(p, st[0])
		if v == nil {
			return nil
		}
		start := scannerExprCall(x)
		if start == nil || !terminalStockFunction(p, start, "bufio", "NewScanner") || len(start.Args) != 1 {
			return nil
		}
		obj, name := exactFlagQualified(p, start.Args[0], "os")
		if _, ok := obj.(*types.Var); !ok || name != "Stdin" {
			return nil
		}
		e := nativeStdinLineEmitter{c: c, p: p, scanner: v, locals: map[*types.Var]string{}}
		fmt.Fprintf(&e.b, "pub fn %s() {\nlet mut %s = crate::go_stdin_lines::Scanner::new();\n",
			c.readableName(p.Info.Defs[plan.main.Name], plan.main.Name.Name), e.scannerBinding())
		loop, _ := st[1].(*ast.ForStmt)
		if !e.scanLoop(loop) {
			return nil
		}
		if len(st) == 3 {
			check, _ := st[2].(*ast.IfStmt)
			if !e.scanError(check) {
				return nil
			}
		}
		e.b.WriteString("}\n")
		plan.start, plan.body, plan.upper = start, e.b.String(), e.upper
		return plan
	}
	return nil
}

func (c *Compiler) collectNativeStdinLines() {
	plan := c.planNativeStdinLines()
	if plan == nil {
		return
	}
	if c.heapProfileName != "" || !c.literalNumericProfile() {
		c.bad(plan.start.Pos(), "unsupported", nativeStdinLinesFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
	}
	c.nativeStdinLines = plan
	if plan.upper {
		c.usesStd, c.usesSlice = true, true
		c.stringTransforms |= stringUpper
	}
}

func (c *Compiler) emitNativeStdinLines(top *strings.Builder) {
	if c.nativeStdinLines == nil {
		return
	}
	top.WriteString("mod go_stdin_lines;\n")
	c.files["src/go_stdin_lines.rs"] = []byte(nativeStdinLinesRuntime)
	c.emitGo1263Licenses()
}

const nativeStdinLinesRuntime = `
// Default ScanLines and size bound derived from Go 1.26.3 bufio/scan.go.
// See LICENSE-Go. The only input is the dedicated readable stdin stream.
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed stock stdin ScanLines requires Linux x86_64");
use crate::go_string::Str;
use std::io::{BufRead, ErrorKind, StdinLock, Write};
const MAX_TOKEN: usize = 64 << 10;

pub(crate) struct Scanner {
    input: StdinLock<'static>,
    token: Vec<u8>,
    done: bool,
    error: Option<Str>,
}
impl Scanner {
    pub(crate) fn new() -> Self {
        Self { input: std::io::stdin().lock(), token: Vec::with_capacity(4096), done: false, error: None }
    }
    pub(crate) fn text(&self) -> Str { Str::new(&self.token) }
    pub(crate) fn error(&self) -> Option<Str> { self.error.clone() }
    fn drop_cr(&mut self) {
        if self.token.last() == Some(&b'\r') { self.token.pop(); }
    }
    fn finish(&mut self) -> bool {
        self.done = true;
        if self.token.is_empty() { return false; }
        self.drop_cr();
        true
    }
    pub(crate) fn scan(&mut self) -> bool {
        if self.done { return false; }
        self.token.clear();
        loop {
            let data = match self.input.fill_buf() {
                Ok(d) => d,
                Err(ref e) if e.kind() == ErrorKind::Interrupted => continue,
                Err(e) => {
                    let msg = format!("read /dev/stdin: {}", e);
                    self.error = Some(Str::new(msg.as_bytes()));
                    return self.finish();
                }
            };
            if data.is_empty() { return self.finish(); }
            let span = &data[..data.len().min(MAX_TOKEN - self.token.len())];
            if let Some(n) = span.iter().position(|&b| b == b'\n') {
                self.token.extend_from_slice(&span[..n]);
                self.input.consume(n + 1);
                self.drop_cr();
                return true;
            }
            let used = span.len();
            self.token.extend_from_slice(span);
            self.input.consume(used);
            if self.token.len() == MAX_TOKEN {
                self.done = true;
                self.error = Some(Str::new(b"bufio.Scanner: token too long"));
                return false;
            }
        }
    }
}

pub(crate) fn line(parts: &[Str]) {
    crate::go_string::line(parts);
    let _ = std::io::stdout().flush();
}
pub(crate) fn error_line(parts: &[Str]) {
    let mut err = std::io::stderr().lock();
    for (i, part) in parts.iter().enumerate() {
        if i != 0 { let _ = err.write_all(b" "); }
        let _ = err.write_all(part.bytes());
    }
    let _ = err.write_all(b"\n");
    let _ = err.flush();
}
`
