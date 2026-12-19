package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const regularReadFeature = "closed native regular file reads"

type nativeRegularReadPlan struct {
	main, check              *ast.FuncDecl
	imports                  map[*ast.ImportSpec]bool
	body                     string
	write, temp, directories bool
	deferred                 map[*ast.FuncDecl]bool
}

type regularReadKind uint8

const (
	regularReadPath regularReadKind = iota + 1
	regularReadOwner
	regularReadReader
	regularReadBytes
	regularReadCount
	regularReadOffset
)

type regularReadValue struct {
	kind     regularReadKind
	code     string
	buffer   *types.Var // count is bounded for this exact buffer
	writable bool       // original fresh make slice, never an escaped or read-all/Peek slice
}

type regularReadLowerer struct {
	c              *Compiler
	p              *Package
	pkgs           map[string]*types.Package
	locals         map[*types.Var]regularReadValue
	check          *types.Func
	owner, reader  *types.Var
	peeked, closed bool
}

func regularReadErrorType() types.Type { return types.Universe.Lookup("error").Type() }

func (l *regularReadLowerer) object(x ast.Expr, def bool) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	if def {
		o, _ := l.p.Info.Defs[id].(*types.Var)
		return o
	}
	o, _ := l.p.Info.Uses[id].(*types.Var)
	return o
}

func (l *regularReadLowerer) builtin(x ast.Expr, name string) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && l.p.Info.Uses[id] == types.Universe.Lookup(name)
}

func (l *regularReadLowerer) stock(call *ast.CallExpr, path, name string) bool {
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	f := l.c.standardImportedFunc(l.p, call)
	pkg := l.pkgs[path]
	return f != nil && pkg != nil && pkg.Scope().Lookup(name) == f
}

func (l *regularReadLowerer) method(call *ast.CallExpr, path, recv, name string, on *types.Var) bool {
	if call == nil || call.Ellipsis.IsValid() || on == nil {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := l.p.Info.Selections[sel]
	pkg := l.pkgs[path]
	if m == nil || pkg == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || l.object(sel.X, false) != on {
		return false
	}
	t, _ := pkg.Scope().Lookup(recv).(*types.TypeName)
	f, _ := m.Obj().(*types.Func)
	if t == nil || t.IsAlias() || f == nil || f.Pkg() != pkg || f.Name() != name {
		return false
	}
	receiver := types.NewPointer(t.Type())
	s := f.Type().(*types.Signature)
	return s.Recv() != nil && !s.Variadic() && s.Params().Len() == len(call.Args) &&
		types.Identical(s.Recv().Type(), receiver) && types.Identical(m.Recv(), receiver)
}

func regularReadLiteral(p *Package, x ast.Expr) (string, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.String || !types.Identical(types.Default(p.Info.TypeOf(x)), types.Typ[types.String]) {
		return "", false
	}
	s := constant.StringVal(v)
	return s, len(s) <= 4096
}

func regularReadInteger(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func regularReadCall(n ast.Expr) *ast.CallExpr {
	c, _ := ast.Unparen(n).(*ast.CallExpr)
	if c != nil && !c.Ellipsis.IsValid() {
		return c
	}
	return nil
}

// Check the actual helper, not the spelling 'check'. Nothing else has
// permission to see the error value, defer, recover or escape the owner.
func (l *regularReadLowerer) checkHelper(d *ast.FuncDecl) *types.Func {
	o, _ := l.p.Info.Defs[d.Name].(*types.Func)
	if o == nil || d.Recv != nil || d.Body == nil || len(d.Body.List) != 1 {
		return nil
	}
	s := o.Type().(*types.Signature)
	if s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 0 ||
		!types.Identical(s.Params().At(0).Type(), regularReadErrorType()) {
		return nil
	}
	param := s.Params().At(0)
	i, _ := d.Body.List[0].(*ast.IfStmt)
	if i == nil || i.Init != nil || i.Else != nil || len(i.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(i.Cond).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.NEQ ||
		!(l.object(cmp.X, false) == param && l.builtin(cmp.Y, "nil") ||
			l.object(cmp.Y, false) == param && l.builtin(cmp.X, "nil")) {
		return nil
	}
	e, _ := i.Body.List[0].(*ast.ExprStmt)
	if e == nil {
		return nil
	}
	call := regularReadCall(e.X)
	if call == nil || !l.builtin(call.Fun, "panic") || len(call.Args) != 1 || l.object(call.Args[0], false) != param {
		return nil
	}
	return o
}

func (l *regularReadLowerer) confirms(stmt ast.Stmt, err *types.Var) bool {
	e, _ := stmt.(*ast.ExprStmt)
	if e == nil || err == nil || !types.Identical(err.Type(), regularReadErrorType()) {
		return false
	}
	c := regularReadCall(e.X)
	if c == nil || len(c.Args) != 1 || l.object(c.Args[0], false) != err {
		return false
	}
	id, _ := ast.Unparen(c.Fun).(*ast.Ident)
	return id != nil && l.p.Info.Uses[id] == l.check
}

func (l *regularReadLowerer) path(c *ast.CallExpr) (string, bool) {
	leaf, ok := l.tempLeaf(c)
	if !ok {
		return "", false
	}
	return "crate::go_regular_read::temp_leaf(" + rustByteLiteral(leaf) + ")", true
}

func (l *regularReadLowerer) tempLeaf(c *ast.CallExpr) (string, bool) {
	if !l.stock(c, "path/filepath", "Join") || len(c.Args) != 2 {
		return "", false
	}
	tmp := regularReadCall(c.Args[0])
	if !l.stock(tmp, "os", "TempDir") || len(tmp.Args) != 0 {
		return "", false
	}
	leaf, ok := regularReadLiteral(l.p, c.Args[1])
	if !ok || leaf == "" || leaf == "." || leaf == ".." || len(leaf) > 255 || strings.ContainsAny(leaf, "/\x00") {
		return "", false
	}
	return leaf, true
}

func (l *regularReadLowerer) first(c *ast.CallExpr) (regularReadValue, bool) {
	var no regularReadValue
	if c == nil {
		return no, false
	}
	if path, ok := l.path(c); ok {
		return regularReadValue{kind: regularReadPath, code: path}, true
	}
	if l.builtin(c.Fun, "make") && len(c.Args) == 2 &&
		types.Identical(l.p.Info.TypeOf(c.Args[0]), types.NewSlice(types.Typ[types.Byte])) {
		n, ok := regularReadInteger(l.p, c.Args[1])
		if ok && n >= 0 && n <= 4096 {
			return regularReadValue{kind: regularReadBytes, code: fmt.Sprintf("vec![0u8; %d]", n), writable: true}, true
		}
	}
	if l.stock(c, "bufio", "NewReader") && len(c.Args) == 1 && l.owner != nil &&
		!l.closed && l.reader == nil && l.object(c.Args[0], false) == l.owner {
		// The sole reader is materialized at its terminal Peek; no
		// executable Go statement may advance this owner in between.
		return regularReadValue{kind: regularReadReader}, true
	}
	return no, false
}

func (l *regularReadLowerer) pair(c *ast.CallExpr) (regularReadValue, bool) {
	var no regularReadValue
	if c == nil {
		return no, false
	}
	if (l.stock(c, "os", "ReadFile") || l.stock(c, "os", "Open")) && len(c.Args) == 1 {
		path := l.locals[l.object(c.Args[0], false)]
		if path.kind != regularReadPath {
			return no, false
		}
		if l.stock(c, "os", "ReadFile") {
			return regularReadValue{kind: regularReadBytes, code: "crate::go_regular_read::read_all(&" + path.code + ")"}, true
		}
		if l.owner == nil {
			return regularReadValue{kind: regularReadOwner, code: "crate::go_regular_read::open(&" + path.code + ")"}, true
		}
		return no, false
	}
	if l.owner == nil || l.closed {
		return no, false
	}
	file := l.locals[l.owner].code
	if l.reader != nil {
		if !l.peeked && l.method(c, "bufio", "Reader", "Peek", l.reader) && len(c.Args) == 1 {
			n, ok := regularReadInteger(l.p, c.Args[0])
			if ok && n >= 0 && n <= 4096 {
				l.peeked = true
				return regularReadValue{kind: regularReadBytes, code: fmt.Sprintf("%s.terminal_peek(%d)", file, n)}, true
			}
		}
		return no, false
	}
	if l.method(c, "os", "File", "Read", l.owner) && len(c.Args) == 1 {
		o := l.object(c.Args[0], false)
		b := l.locals[o]
		if b.kind == regularReadBytes && b.writable {
			return regularReadValue{kind: regularReadCount, code: file + ".checked_read(&mut " + b.code + ")", buffer: o}, true
		}
	}
	if l.stock(c, "io", "ReadAtLeast") && len(c.Args) == 3 && l.object(c.Args[0], false) == l.owner {
		o := l.object(c.Args[1], false)
		b := l.locals[o]
		n, ok := regularReadInteger(l.p, c.Args[2])
		if ok && n >= 0 && n <= 4096 && b.kind == regularReadBytes && b.writable {
			return regularReadValue{kind: regularReadCount, code: fmt.Sprintf("%s.checked_read_at_least(&mut %s, %d)", file, b.code, n), buffer: o}, true
		}
	}
	if l.method(c, "os", "File", "Seek", l.owner) && len(c.Args) == 2 {
		off, a := regularReadInteger(l.p, c.Args[0])
		whence, b := regularReadInteger(l.p, c.Args[1])
		if a && b && whence >= 0 && whence <= 2 {
			o := fmt.Sprintf("%di64", off)
			if off == -1<<63 {
				o = "i64::MIN"
			}
			return regularReadValue{kind: regularReadOffset, code: fmt.Sprintf("%s.checked_seek(%s, %du8)", file, o, whence)}, true
		}
	}
	return no, false
}

func (l *regularReadLowerer) bind(out *strings.Builder, o *types.Var, v regularReadValue) bool {
	if o == nil || o.Name() == "_" {
		return false
	}
	var t types.Type
	switch v.kind {
	case regularReadPath:
		t = types.Typ[types.String]
	case regularReadBytes:
		t = types.NewSlice(types.Typ[types.Byte])
	case regularReadCount:
		t = types.Typ[types.Int]
	case regularReadOffset:
		t = types.Typ[types.Int64]
	case regularReadOwner:
		if n, _ := l.pkgs["os"].Scope().Lookup("File").(*types.TypeName); n != nil && !n.IsAlias() {
			t = types.NewPointer(n.Type())
		}
	case regularReadReader:
		if n, _ := l.pkgs["bufio"].Scope().Lookup("Reader").(*types.TypeName); n != nil && !n.IsAlias() {
			t = types.NewPointer(n.Type())
		}
	}
	if t == nil || !types.Identical(t, o.Type()) {
		return false
	}
	name := fmt.Sprintf("_g_file_v%d", len(l.locals))
	if v.kind == regularReadOwner {
		l.owner = o
	}
	if v.kind == regularReadReader {
		l.reader = o
	}
	if v.kind != regularReadReader {
		mut := ""
		if v.kind == regularReadOwner || v.writable {
			mut = "mut "
		}
		fmt.Fprintf(out, "let %s%s = %s;\n", mut, name, v.code)
	}
	v.code = name
	l.locals[o] = v
	return true
}

func (l *regularReadLowerer) text(x ast.Expr) (string, bool) {
	if raw, ok := regularReadLiteral(l.p, x); ok {
		return rustByteLiteral(raw), true
	}
	c := regularReadCall(x)
	if c == nil || len(c.Args) != 1 || !l.builtin(c.Fun, "string") {
		return "", false
	}
	arg := ast.Unparen(c.Args[0])
	high := ""
	o := l.object(arg, false)
	if sub, ok := arg.(*ast.SliceExpr); ok {
		if sub.Slice3 || sub.Low != nil || sub.High == nil || sub.Max != nil {
			return "", false
		}
		o = l.object(sub.X, false)
		v := l.locals[l.object(sub.High, false)]
		if o == nil || v.kind != regularReadCount || v.buffer != o {
			return "", false
		}
		high = "..(" + v.code + " as usize)"
	}
	b := l.locals[o]
	if b.kind != regularReadBytes {
		return "", false
	}
	if high == "" {
		high = ".."
	}
	return "&" + b.code + "[" + high + "]", true
}

func (l *regularReadLowerer) output(out *strings.Builder, call *ast.CallExpr) bool {
	if l.stock(call, "fmt", "Print") && len(call.Args) == 1 {
		s, ok := l.text(call.Args[0])
		if !ok {
			return false
		}
		fmt.Fprintf(out, "crate::go_regular_read::write_stdout(%s);\n", s)
		return true
	}
	if !l.stock(call, "fmt", "Printf") || len(call.Args) < 1 || len(call.Args) > 12 {
		return false
	}
	pattern, ok := regularReadLiteral(l.p, call.Args[0])
	if !ok {
		return false
	}
	parts, _, ok := parseFixedOutputFormat(pattern)
	if !ok {
		return false
	}
	var body strings.Builder
	body.WriteString("{ let mut _g_file_stdout = Vec::<u8>::new();\n")
	next := 1
	for _, p := range parts {
		if p.verb == 0 {
			fmt.Fprintf(&body, "_g_file_stdout.extend_from_slice(%s);\n", rustByteLiteral(p.literal))
			continue
		}
		if next >= len(call.Args) || p.width != 0 || p.precision != -1 || p.left || p.fields || p.goLiteral {
			return false
		}
		arg := call.Args[next]
		next++
		if p.verb == 'd' {
			v := l.locals[l.object(arg, false)]
			if v.kind != regularReadCount && v.kind != regularReadOffset {
				return false
			}
			fmt.Fprintf(&body, "_g_file_stdout.extend_from_slice(%s.to_string().as_bytes());\n", v.code)
		} else if p.verb == 'v' || p.verb == 's' {
			s, ok := l.text(arg)
			if !ok {
				return false
			}
			fmt.Fprintf(&body, "_g_file_stdout.extend_from_slice(%s);\n", s)
		} else {
			return false
		}
	}
	if next != len(call.Args) {
		return false
	}
	body.WriteString("crate::go_regular_read::write_stdout(&_g_file_stdout); };\n")
	out.WriteString(body.String())
	return true
}

func (c *Compiler) collectNativeRegularRead() {
	if len(c.pkgs) != 1 || !c.stockProcessOS || !c.standardLexicalFilepath || !c.standardFmtErrors ||
		c.pkgs["os"] != nil || c.pkgs["bufio"] != nil || c.pkgs["io"] != nil || c.pkgs["path/filepath"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, g := range file.Comments {
			for _, x := range g.List {
				if strings.HasPrefix(x.Text, "//go:") {
					return
				}
			}
		}
		l := &regularReadLowerer{c: c, p: p, pkgs: map[string]*types.Package{}, locals: map[*types.Var]regularReadValue{}}
		plan := &nativeRegularReadPlan{imports: map[*ast.ImportSpec]bool{}}
		var helpers []*ast.FuncDecl
		for _, decl := range file.Decls {
			switch n := decl.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, item := range n.Specs {
					im := item.(*ast.ImportSpec)
					b := testImportObject(p, im)
					if b == nil || b.Name() == "_" || b.Name() == "." {
						return
					}
					path := b.Imported().Path()
					switch path {
					case "fmt", "os", "path/filepath":
					case "bufio":
						if !c.stockScannerBufio {
							return
						}
					case "io/fs":
						if !c.stockDirectoryFS || c.pkgs["io/fs"] != nil {
							return
						}
					case "io":
						if !c.stockRegularReadIO {
							return
						}
					default:
						return
					}
					l.pkgs[path] = b.Imported()
					plan.imports[im] = true
				}
			case *ast.FuncDecl:
				if n.Name.Name == "main" {
					if plan.main != nil || n.Recv != nil || n.Type.TypeParams != nil || n.Body == nil {
						return
					}
					plan.main = n
				} else {
					if len(helpers) == 3 {
						return
					}
					helpers = append(helpers, n)
				}
			default:
				return
			}
		}
		if plan.main == nil || len(plan.main.Body.List) > 128 {
			return
		}
		if l.pkgs["io/fs"] != nil {
			if body, check, visit, ok := l.directoriesBody(plan.main, helpers); ok {
				plan.directories, plan.check, plan.deferred = true, check, map[*ast.FuncDecl]bool{visit: true}
				c.finishNativeRegularFiles(plan, body)
			}
			return
		}
		if len(helpers) == 3 {
			if rendered, liveHelpers, ok := l.deferredFileBody(plan.main, helpers); ok {
				plan.write, plan.deferred = true, liveHelpers
				c.finishNativeRegularFiles(plan, rendered)
			}
			return
		}
		if len(helpers) != 1 {
			return
		}
		plan.check = helpers[0]
		l.check = l.checkHelper(plan.check)
		if l.check == nil {
			return
		}
		if rendered, ok := l.tempBody(plan.main.Body.List); ok {
			plan.temp = true
			c.finishNativeRegularFiles(plan, rendered)
			return
		}
		if rendered, ok := l.writeBody(plan.main.Body.List); ok {
			plan.write = true
			c.finishNativeRegularFiles(plan, rendered)
			return
		}
		statements := plan.main.Body.List
		var body strings.Builder
		for i := 0; i < len(statements); i++ {
			switch n := statements[i].(type) {
			case *ast.EmptyStmt:
			case *ast.AssignStmt:
				if len(n.Rhs) != 1 || (n.Tok != token.DEFINE && n.Tok != token.ASSIGN) {
					return
				}
				call := regularReadCall(n.Rhs[0])
				switch len(n.Lhs) {
				case 1:
					if n.Tok != token.DEFINE {
						return
					}
					v, ok := l.first(call)
					if !ok || !l.bind(&body, l.object(n.Lhs[0], true), v) {
						return
					}
				case 2:
					if i+1 >= len(statements) {
						return
					}
					err := l.object(n.Lhs[1], n.Tok == token.DEFINE)
					if err == nil {
						err = l.object(n.Lhs[1], false)
					}
					if !l.confirms(statements[i+1], err) {
						return
					}
					v, ok := l.pair(call)
					if !ok {
						return
					}
					id, _ := n.Lhs[0].(*ast.Ident)
					if id == nil {
						return
					}
					if id.Name == "_" {
						if v.kind == regularReadOwner {
							return
						}
						fmt.Fprintf(&body, "let _ = %s;\n", v.code)
					} else if n.Tok != token.DEFINE || !l.bind(&body, l.object(id, true), v) {
						return
					}
					i++
				default:
					return
				}
			case *ast.ExprStmt:
				call := regularReadCall(n.X)
				if l.method(call, "os", "File", "Close", l.owner) && len(call.Args) == 0 && !l.closed &&
					(l.reader == nil || l.peeked) {
					l.closed = true
					fmt.Fprintf(&body, "drop(%s);\n", l.locals[l.owner].code)
				} else if !l.output(&body, call) {
					return
				}
			default:
				return
			}
		}
		if l.owner == nil || !l.closed {
			return
		}
		c.finishNativeRegularFiles(plan, body.String())
	}
}

func (c *Compiler) finishNativeRegularFiles(plan *nativeRegularReadPlan, body string) {
	feature := regularReadFeature
	if plan.write {
		feature = regularWriteFeature
	} else if plan.temp {
		feature = regularTempFeature
	}
	if plan.directories {
		feature = regularDirectoryFeature
	} else if plan.deferred != nil {
		feature = deferredRegularFileFeature
	}
	if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
		c.bad(plan.main.Pos(), "unsupported", feature+" requires pinned Go1.26.3 Linux amd64-v1 without another profile or stdlib audit")
	}
	c.stampNativeRegularFiles(feature)
	plan.body = "pub fn g_main() {\n#[cfg(not(all(target_os=\"linux\",target_arch=\"x86_64\")))]\ncompile_error!(\"regular-file proof requires Linux x86_64\");\n" + body + "}\n"
	if plan.temp || plan.directories {
		plan.body = "#[cfg(" + regularTempTarget + ")]\npub fn g_main() {\n" + body +
			"}\n#[cfg(not(" + regularTempTarget + "))]\npub fn g_main() {}\n"
	}
	c.nativeRegularRead = plan
}

func (c *Compiler) stampNativeRegularFiles(feature string) {
	cmd := c.literalNumericDriver("env", "GOROOT")
	out, err := cmd.Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("regular-read-profile", "cannot locate stock Go sources")
	}
	pins := map[string]string{
		"os/file.go":                 "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",
		"os/file_unix.go":            "877dd004355c475e8805b5700061604558422da057037556e0cf6edeb36ab7ec",
		"os/file_posix.go":           "c593da88d12e3991ba6cf488da81f29e0907b34e2bc8a0501202578fb7405a26",
		"os/error.go":                "f073f7fb0bad2cd69df450956b4a267b5ecfb519a9089d44fe6b6e2d6f766e18",
		"os/path_unix.go":            "8a5d4913c2ffd085b54df516e983916ac56c660de9123c0877d57788267861c1",
		"io/io.go":                   "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
		"bufio/bufio.go":             "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b",
		"path/filepath/path.go":      "eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a",
		"path/filepath/path_unix.go": "d92b04d88e202d2916f803ceb3c8806475b510907a142571f4e9ba70b52c1c1d",
		"fmt/print.go":               "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
	}
	if feature == regularTempFeature {
		pins["os/tempfile.go"] = "a337c2a6dc2e4368b2dc0015ea7c0b935b68b14885a0771a6cbe27e588c2cd16"
		pins["os/path.go"] = "a901784cb6abfb4817a379bdc909f42090b9cc5e49a6b2dac5c06ee6e844966a"
		pins["os/removeall_at.go"] = "77d5ea8558ccf4d1018ac6baad111d67d6bc39ab120cf6efe18065700b6d14eb"
	}
	if feature == regularDirectoryFeature {
		for f, sha := range ownedDirectoryPins {
			pins[f] = sha
		}
	}
	if feature == deferredRegularFileFeature {
		pins["fmt/format.go"] = "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"
		pins["internal/poll/fd_unix.go"] = "689fb78bb32b8e810fa1dd2ded475a79574f24a8f40260af2d4a3273392bc2cc"
	}
	paths := make([]string, 0, len(pins))
	for f := range pins {
		paths = append(paths, f)
	}
	sort.Strings(paths)
	for _, f := range paths {
		b, err := os.ReadFile(filepath.Join(root, "src", f))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[f] {
			fail("regular-read-profile", "toolchain source differs: "+f)
		}
	}
	data, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Sources map[string]string `json:"go_source_sha256"`
	}{feature, pins}, "", "  ")
	path := "go2rust-regular-read-profile.json"
	if feature == regularWriteFeature {
		path = "go2rust-regular-write-profile.json"
	} else if feature == regularTempFeature {
		path = "go2rust-regular-temp-profile.json"
	}
	if feature == regularDirectoryFeature {
		path = "go2rust-owned-directories-profile.json"
	}
	if feature == deferredRegularFileFeature {
		path = "go2rust-deferred-regular-file-profile.json"
	}
	c.files[path] = append(data, '\n')
}

func (c *Compiler) emitNativeRegularRead(out *strings.Builder) {
	if c.nativeRegularRead != nil {
		if c.nativeRegularRead.temp || c.nativeRegularRead.directories {
			out.WriteString("#[cfg(" + regularTempTarget + ")]\nmod go_regular_read;\n")
			if c.nativeRegularRead.directories {
				out.WriteString("#[cfg(not(" + regularTempTarget + "))]\ncompile_error!(\"native owned directories require Linux x86_64 GNU LP64\");\n")
			} else {
				out.WriteString("#[cfg(not(" + regularTempTarget + "))]\ncompile_error!(\"native temporary files require Linux x86_64 GNU LP64\");\n")
			}
		} else {
			out.WriteString("mod go_regular_read;\n")
		}
		runtime := nativeRegularReadRuntime
		if c.nativeRegularRead.write || c.nativeRegularRead.temp || c.nativeRegularRead.directories {
			runtime += nativeRegularWriteRuntime
		}
		if c.nativeRegularRead.temp {
			runtime += nativeRegularTempRuntime
		}
		if c.nativeRegularRead.directories {
			runtime += nativeOwnedDirectoriesRuntime
		} else if c.nativeRegularRead.deferred != nil {
			runtime += nativeDeferredRegularFileRuntime
		}
		c.files["src/go_regular_read.rs"] = []byte(runtime)
	}
}
