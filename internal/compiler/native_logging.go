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

const nativeLoggingFeature = "closed typed classic and JSON logging"
const nativeLoggingTarget = `all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")`

type nativeLoggingPlan struct {
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
}

type logSink struct {
	stderr bool
	buffer string
}

type logClassicState struct {
	sink   logSink
	flags  uint8
	prefix string
}

type logLowerer struct {
	c                    *Compiler
	p                    *Package
	stock                map[string]*types.Package
	buffers              map[*types.Var]string
	classic              map[*types.Var]logClassicState
	handlers, structured map[*types.Var]logSink
	standard             logClassicState
	hasEvent, terminated bool
}

func (l *logLowerer) local(x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	o, _ := l.p.Info.Uses[id].(*types.Var)
	return o
}

func (l *logLowerer) imported(call *ast.CallExpr, path, name string) bool {
	p := l.stock[path]
	if call == nil || call.Ellipsis.IsValid() || p == nil {
		return false
	}
	f := l.c.standardImportedFunc(l.p, call)
	return f != nil && p.Scope().Lookup(name) == f
}

func (l *logLowerer) namedPointer(path, name string) types.Type {
	if pkg := l.stock[path]; pkg != nil {
		if n, _ := pkg.Scope().Lookup(name).(*types.TypeName); n != nil && !n.IsAlias() {
			return types.NewPointer(n.Type())
		}
	}
	return nil
}

func (l *logLowerer) method(call *ast.CallExpr, path, recv string) (*types.Var, string) {
	if call == nil || call.Ellipsis.IsValid() {
		return nil, ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := l.p.Info.Selections[sel]
	target := l.namedPointer(path, recv)
	if m == nil || target == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil, ""
	}
	// A direct named Buffer local is addressable. go/types records
	// the value expression's receiver, but the real String method
	// has a pointer receiver and Go supplies its address.
	directBuffer := path == "bytes" && recv == "Buffer" && types.Identical(m.Recv(), target.(*types.Pointer).Elem())
	if !types.Identical(m.Recv(), target) && !directBuffer {
		return nil, ""
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != l.stock[path] {
		return nil, ""
	}
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), target) {
		return nil, ""
	}
	return l.local(sel.X), f.Name()
}

func loggingCall(x ast.Expr) *ast.CallExpr {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c != nil && !c.Ellipsis.IsValid() {
		return c
	}
	return nil
}

func (l *logLowerer) literal(x ast.Expr) (text string, str, ok bool) {
	v := l.p.Info.Types[x].Value
	if v == nil {
		return "", false, false
	}
	t := types.Default(l.p.Info.TypeOf(x))
	switch {
	case v.Kind() == constant.String && types.Identical(t, types.Typ[types.String]):
		s := constant.StringVal(v)
		return s, true, len(s) <= 4096
	case v.Kind() == constant.Bool && types.Identical(t, types.Typ[types.Bool]):
		return v.String(), false, true
	case v.Kind() == constant.Int && (types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.Int64]) || types.Identical(t, types.Typ[types.Uint64])):
		return v.ExactString(), false, true
	}
	return "", false, false
}

func (l *logLowerer) str(x ast.Expr) (string, bool) {
	s, isString, ok := l.literal(x)
	return s, ok && isString
}

func (l *logLowerer) flags(x ast.Expr) (uint8, bool) {
	v := l.p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int || !types.Identical(types.Default(l.p.Info.TypeOf(x)), types.Typ[types.Int]) {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	// Deliberately no absolute/long source path or unknown flag bits.
	return uint8(n), ok && n >= 0 && n & ^int64(1|2|4|16|32|64) == 0
}

func (l *logLowerer) stream(x ast.Expr) (logSink, bool) {
	o, n := exactFlagQualified(l.p, x, "os")
	v, _ := o.(*types.Var)
	target := l.namedPointer("os", "File")
	if v == nil || target == nil || v.Pkg() != l.stock["os"] || !types.Identical(v.Type(), target) {
		return logSink{}, false
	}
	switch n {
	case "Stdout":
		return logSink{}, true
	case "Stderr":
		return logSink{stderr: true}, true
	}
	return logSink{}, false
}

func (l *logLowerer) sink(x ast.Expr) (logSink, bool) {
	if sink, ok := l.stream(x); ok {
		return sink, true
	}
	if u, ok := ast.Unparen(x).(*ast.UnaryExpr); ok && u.Op == token.AND {
		if buf, ok := l.buffers[l.local(u.X)]; ok {
			return logSink{buffer: buf}, true
		}
	}
	return logSink{}, false
}

func (l *logLowerer) nil(x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && l.p.Info.Uses[id] == types.Universe.Lookup("nil")
}

func (l *logLowerer) declaration(n *ast.AssignStmt) bool {
	if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return false
	}
	id, _ := n.Lhs[0].(*ast.Ident)
	o, _ := l.p.Info.Defs[id].(*types.Var)
	call := loggingCall(n.Rhs[0])
	if o == nil || o.Name() == "_" || call == nil {
		return false
	}
	switch {
	case l.imported(call, "log", "New") && len(call.Args) == 3 && types.Identical(o.Type(), l.namedPointer("log", "Logger")):
		sink, a := l.sink(call.Args[0])
		prefix, b := l.str(call.Args[1])
		flags, d := l.flags(call.Args[2])
		if !a || !b || !d {
			return false
		}
		l.classic[o] = logClassicState{sink, flags, prefix}
		return true
	case l.imported(call, "log/slog", "NewJSONHandler") && len(call.Args) == 2 &&
		types.Identical(o.Type(), l.namedPointer("log/slog", "JSONHandler")) && l.nil(call.Args[1]):
		sink, ok := l.stream(call.Args[0])
		if !ok {
			return false
		}
		l.handlers[o] = sink
		return true
	case l.imported(call, "log/slog", "New") && len(call.Args) == 1 && types.Identical(o.Type(), l.namedPointer("log/slog", "Logger")):
		sink, ok := l.handlers[l.local(call.Args[0])]
		if !ok {
			return false
		}
		l.structured[o] = sink
		return true
	}
	return false
}

func (l *logLowerer) bufferDecl(n *ast.DeclStmt, out *strings.Builder) bool {
	d, _ := n.Decl.(*ast.GenDecl)
	if d == nil || d.Tok != token.VAR || len(d.Specs) != 1 {
		return false
	}
	s := d.Specs[0].(*ast.ValueSpec)
	if len(s.Names) != 1 || len(s.Values) != 0 || s.Type == nil {
		return false
	}
	pkg := l.stock["bytes"]
	if pkg == nil {
		return false
	}
	t, _ := pkg.Scope().Lookup("Buffer").(*types.TypeName)
	o, _ := l.p.Info.Defs[s.Names[0]].(*types.Var)
	if t == nil || t.IsAlias() || o == nil || o.Name() == "_" || !types.Identical(o.Type(), t.Type()) {
		return false
	}
	name := fmt.Sprintf("_g_log_buffer%d", len(l.buffers))
	l.buffers[o] = name
	fmt.Fprintf(out, "let mut %s = Vec::<u8>::new();\n", name)
	return true
}

func (sink logSink) write(out *strings.Builder, data string) {
	if sink.buffer != "" {
		fmt.Fprintf(out, "%s.extend_from_slice(&(%s));\n", sink.buffer, data)
	} else {
		fmt.Fprintf(out, "crate::go_logging::write_stream(%t, &(%s));\n", sink.stderr, data)
	}
}

func (l *logLowerer) message(args []ast.Expr, ln bool) (string, bool) {
	if len(args) > 32 {
		return "", false
	}
	var b strings.Builder
	prev := false
	for i, arg := range args {
		text, str, ok := l.literal(arg)
		if !ok {
			return "", false
		}
		if i > 0 && (ln || !prev && !str) {
			b.WriteByte(' ')
		}
		b.WriteString(text)
		prev = str
	}
	if ln {
		b.WriteByte('\n')
	}
	return b.String(), true
}

func (l *logLowerer) emitClassic(out *strings.Builder, c *ast.CallExpr, name string, state logClassicState) bool {
	ln := name == "Println" || name == "Fatalln"
	msg, ok := l.message(c.Args, ln)
	if !ok || name == "Panic" && (msg == "" || strings.ContainsAny(msg, "\n\r\x00") || !safeLogPanic(msg)) {
		return false
	}
	var file string
	var line int
	if state.flags&16 != 0 {
		place := l.c.fs.PositionFor(c.Pos(), false)
		end := l.c.fs.PositionFor(c.End(), false)
		if place.Filename == "" || place.Line <= 0 || place.Line != end.Line || place.Filename != end.Filename {
			return false
		}
		file, line = filepath.Base(place.Filename), place.Line
	}
	state.sink.write(out, fmt.Sprintf("crate::go_logging::classic(%d, %s, %s, %d, %s)",
		state.flags, rustByteLiteral(state.prefix), rustByteLiteral(file), line, rustByteLiteral(msg)))
	switch name {
	case "Fatal", "Fatalln":
		out.WriteString("crate::go_logging::terminate(1,None);\n")
		l.terminated = true
	case "Panic":
		fmt.Fprintf(out, "crate::go_logging::terminate(2,Some(%s));\n", rustByteLiteral(msg))
		l.terminated = true
	}
	l.hasEvent = true
	return true
}

// The Go runtime's final panic line is compared only for printable
// ASCII strings; arbitrary binary panic payload formatting is unproved.
func safeLogPanic(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 32 || s[i] > 126 {
			return false
		}
	}
	return true
}

func (l *logLowerer) fmtPrint(out *strings.Builder, call *ast.CallExpr) bool {
	if !l.imported(call, "fmt", "Print") || len(call.Args) > 32 {
		return false
	}
	var b strings.Builder
	b.WriteString("{ let mut _g_log_print = Vec::<u8>::new();\n")
	prev := false
	for i, x := range call.Args {
		str := true
		var code string
		if s, t, ok := l.literal(x); ok {
			code, str = rustByteLiteral(s), t
		} else {
			call := loggingCall(x)
			o, n := l.method(call, "bytes", "Buffer")
			if n != "String" || len(call.Args) != 0 || !types.Identical(l.p.Info.TypeOf(x), types.Typ[types.String]) {
				return false
			}
			buf, ok := l.buffers[o]
			if !ok {
				return false
			}
			code = "&" + buf
		}
		if i > 0 && !prev && !str {
			b.WriteString("_g_log_print.push(b' ');\n")
		}
		fmt.Fprintf(&b, "_g_log_print.extend_from_slice(%s);\n", code)
		prev = str
	}
	b.WriteString("crate::go_logging::write_stream(false,&_g_log_print); };\n")
	out.WriteString(b.String())
	return true
}

func (l *logLowerer) info(out *strings.Builder, c *ast.CallExpr, sink logSink) bool {
	if len(c.Args) == 0 || len(c.Args) > 33 || len(c.Args)%2 != 1 {
		return false
	}
	msg, ok := l.str(c.Args[0])
	if !ok {
		return false
	}
	var attrs strings.Builder
	for i := 1; i < len(c.Args); i += 2 {
		key, ok := l.str(c.Args[i])
		value, str, valued := l.literal(c.Args[i+1])
		if !ok || !valued {
			return false
		}
		fmt.Fprintf(&attrs, "(%s,%s,%t),", rustByteLiteral(key), rustByteLiteral(value), str)
	}
	sink.write(out, "crate::go_logging::info("+rustByteLiteral(msg)+", &["+attrs.String()+"])")
	l.hasEvent = true
	return true
}

func (l *logLowerer) statement(out *strings.Builder, c *ast.CallExpr) bool {
	if c == nil {
		return false
	}
	var state logClassicState
	var obj *types.Var
	var succeeded bool
	obj, name := l.method(c, "log", "Logger")
	if obj != nil {
		state, succeeded = l.classic[obj]
	} else {
		f := l.c.standardImportedFunc(l.p, c)
		if f != nil && f.Pkg() == l.stock["log"] && f.Pkg().Scope().Lookup(f.Name()) == f {
			name, state, succeeded = f.Name(), l.standard, true
		}
	}
	if succeeded {
		switch name {
		case "Print", "Println", "Fatal", "Fatalln", "Panic":
			return l.emitClassic(out, c, name, state)
		case "SetFlags":
			if len(c.Args) != 1 {
				return false
			}
			v, ok := l.flags(c.Args[0])
			if !ok {
				return false
			}
			state.flags = v
		case "SetPrefix":
			if len(c.Args) != 1 {
				return false
			}
			v, ok := l.str(c.Args[0])
			if !ok {
				return false
			}
			state.prefix = v
		default:
			return false
		}
		if obj == nil {
			l.standard = state
		} else {
			l.classic[obj] = state
		}
		return true
	}
	if o, n := l.method(c, "log/slog", "Logger"); n == "Info" {
		sink, ok := l.structured[o]
		return ok && l.info(out, c, sink)
	}
	return l.fmtPrint(out, c)
}

func (c *Compiler) collectNativeLogging() {
	if len(c.pkgs) != 1 || !c.stockClassicLog && !c.stockJSONLog {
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
				if strings.HasPrefix(x.Text, "//go:") || strings.HasPrefix(x.Text, "//line ") || strings.HasPrefix(x.Text, "/*line ") {
					return
				}
			}
		}
		l := &logLowerer{c: c, p: p, stock: map[string]*types.Package{}, buffers: map[*types.Var]string{},
			classic: map[*types.Var]logClassicState{}, handlers: map[*types.Var]logSink{}, structured: map[*types.Var]logSink{},
			standard: logClassicState{sink: logSink{stderr: true}, flags: 3}}
		plan := &nativeLoggingPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, d := range file.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, s := range n.Specs {
					im := s.(*ast.ImportSpec)
					b := testImportObject(p, im)
					if b == nil || b.Name() == "_" || b.Name() == "." {
						return
					}
					path := b.Imported().Path()
					if c.pkgs[path] != nil {
						return
					}
					switch path {
					case "log":
						if !c.stockClassicLog {
							return
						}
					case "log/slog":
						if !c.stockJSONLog {
							return
						}
					case "fmt":
						if !c.standardFmtErrors {
							return
						}
					case "os":
						if !c.stockProcessOS {
							return
						}
					case "bytes":
						if !c.stockFreshFormatBytes {
							return
						}
					default:
						return
					}
					l.stock[path] = b.Imported()
					plan.imports[im] = true
				}
			case *ast.FuncDecl:
				if plan.main != nil || n.Name.Name != "main" || n.Recv != nil || n.Body == nil || n.Type.TypeParams != nil {
					return
				}
				plan.main = n
			default:
				return
			}
		}
		if plan.main == nil || len(plan.main.Body.List) > 128 {
			return
		}
		var body strings.Builder
		for _, stmt := range plan.main.Body.List {
			if l.terminated {
				return
			} // only a terminal native Fatal or Panic
			switch n := stmt.(type) {
			case *ast.EmptyStmt:
			case *ast.DeclStmt:
				if !l.bufferDecl(n, &body) {
					return
				}
			case *ast.AssignStmt:
				if !l.declaration(n) {
					return
				}
			case *ast.ExprStmt:
				if !l.statement(&body, loggingCall(n.X)) {
					return
				}
			default:
				return
			}
		}
		if !l.hasEvent {
			return
		}
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeLoggingFeature+" requires pinned Go1.26.3 Linux amd64-v1 without another profile or stdlib audit")
		}
		c.stampNativeLogging()
		plan.body = "#[cfg(" + nativeLoggingTarget + ")]\npub fn g_main() {\n" + body.String() +
			"}\n#[cfg(not(" + nativeLoggingTarget + "))]\npub fn g_main() {}\n"
		c.nativeLogging = plan
	}
}

func (c *Compiler) stampNativeLogging() {
	cmd := c.literalNumericDriver("env", "GOROOT")
	out, err := cmd.Output()
	root := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(root) {
		fail("logging-profile", "cannot locate the stock Go root")
	}
	pins := map[string]string{
		"log/log.go":               "57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0",
		"log/slog/json_handler.go": "a10503560615180e018a44a0ebd5ab0c4d0a79f74ab7ee0248ca24277da259df",
		"log/slog/handler.go":      "c8d5520336772523a79b8044708274d787884ff33ff023dc199f08b9d2ebc6c8",
		"log/slog/logger.go":       "7789f4aa1da8c627dc84a25d7386213f1f6ac7f0c95ea8ee1f588500a52aeac6",
		"log/slog/attr.go":         "963ad129a6e075c6ffa9b1fa92ce22ab29bed6262f7d5d2f21d0be1aa0fcb3e0",
		"fmt/print.go":             "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"time/time.go":             "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a",
		"time/format_rfc3339.go":   "14b2a58fa295cca1a4f99467f5a5059418ed266a2298316124af97ffa014f271",
		"bytes/buffer.go":          "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
	}
	paths := make([]string, 0, len(pins))
	for p := range pins {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		b, err := os.ReadFile(filepath.Join(root, "src", p))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pins[p] {
			fail("logging-profile", "toolchain source differs: "+p)
		}
	}
	data, _ := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Target  string            `json:"native_clock_target_cfg"`
		Sources map[string]string `json:"go_source_sha256"`
	}{nativeLoggingFeature, nativeLoggingTarget, pins}, "", "  ")
	c.files["go2rust-logging-profile.json"] = append(data, '\n')
}

func (c *Compiler) emitNativeLogging(out *strings.Builder) {
	if c.nativeLogging != nil {
		out.WriteString("#[cfg(" + nativeLoggingTarget + ")]\nmod go_logging;\n")
		out.WriteString("#[cfg(not(" + nativeLoggingTarget + "))]\ncompile_error!(\"native logging requires Linux x86_64 GNU LP64 (glibc)\");\n")
		c.files["src/go_logging.rs"] = []byte(nativeLoggingRuntime)
	}
}
