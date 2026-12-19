package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	stockurl "net/url"
	"strings"
)

type nativeURLPlan struct {
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
}

func urlLexCall(x ast.Expr) *ast.CallExpr {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	return call
}

func urlLexBlank(x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && id.Name == "_"
}

func urlLexDefine(s ast.Stmt, n int) *ast.AssignStmt {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != n || len(a.Rhs) != 1 {
		return nil
	}
	return a
}

// The identity proof is by actual types.Object, not textual variable names.
type urlLexLower struct {
	c          *Compiler
	p          *Package
	url        *types.Var
	parsed     *stockurl.URL
	locals     map[*types.Var]string
	query      map[*types.Var]string
	queryCount map[string]int
	next       int
	out        strings.Builder
}

func (l *urlLexLower) field(x ast.Expr) string {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || workerUse(l.p, sel.X) != l.url {
		return ""
	}
	meta := l.p.Info.Selections[sel]
	if meta == nil || meta.Kind() != types.FieldVal || len(meta.Index()) != 1 || !types.Identical(meta.Recv(), l.url.Type()) {
		return ""
	}
	field, ok := meta.Obj().(*types.Var)
	if !ok || field.Pkg() == nil || field.Pkg().Path() != "net/url" {
		return ""
	}
	return field.Name()
}
func (l *urlLexLower) userMethod(x ast.Expr, name string) bool {
	call := urlLexCall(x)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || l.field(sel.X) != "User" {
		return false
	}
	meta := l.p.Info.Selections[sel]
	if meta == nil || meta.Kind() != types.MethodVal || len(meta.Index()) != 1 {
		return false
	}
	f, ok := meta.Obj().(*types.Func)
	if !ok || f.Name() != name || f.Pkg() == nil || f.Pkg().Path() != "net/url" {
		return false
	}
	ptr, ok := types.Unalias(meta.Recv()).(*types.Pointer)
	if !ok {
		return false
	}
	t, ok := types.Unalias(ptr.Elem()).(*types.Named)
	return ok && t.Obj().Pkg() == f.Pkg() && t.Obj().Name() == "Userinfo" &&
		f.Pkg().Scope().Lookup("Userinfo") == t.Obj()
}

func (l *urlLexLower) printOne(x ast.Expr) bool {
	if v, ok := workerUse(l.p, x).(*types.Var); ok {
		if n := l.locals[v]; n != "" {
			fmt.Fprintf(&l.out, "lex::write_line(%s);\n", n)
			return true
		}
		if n := l.query[v]; n != "" {
			fmt.Fprintf(&l.out, "lex::write_values(&%s);\n", n)
			return true
		}
	}
	if key, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
		nested, ok := ast.Unparen(key.X).(*ast.IndexExpr)
		if !ok {
			return false
		}
		v, ok := workerUse(l.p, nested.X).(*types.Var)
		if !ok || l.query[v] == "" {
			return false
		}
		s, sok := workerConstString(l.p, nested.Index)
		i, iok := workerConstInt(l.p, key.Index)
		if !sok || !iok || i < 0 || i >= int64(l.queryCount[s]) {
			return false
		}
		fmt.Fprintf(&l.out, "lex::write_line(lex::value_at(&%s, %s, %dusize));\n", l.query[v], rustByteLiteral(s), i)
		return true
	}
	var s string
	switch l.field(x) {
	case "Scheme":
		s = l.parsed.Scheme
	case "User":
		s = l.parsed.User.String()
	case "Host":
		s = l.parsed.Host
	case "Path":
		s = l.parsed.Path
	case "Fragment":
		s = l.parsed.Fragment
	case "RawQuery":
		s = l.parsed.RawQuery
	default:
		if l.userMethod(x, "Username") {
			s = l.parsed.User.Username()
		} else {
			var ok bool
			if s, ok = workerConstString(l.p, x); !ok || len(s) > 2048 {
				return false
			}
		}
	}
	fmt.Fprintf(&l.out, "lex::write_line(%s);\n", rustByteLiteral(s))
	return true
}

func (l *urlLexLower) bind(x ast.Expr) (*types.Var, string) {
	v := workerDef(l.p, x)
	if v == nil {
		return nil, ""
	}
	l.next++
	return v, fmt.Sprintf("_g_url_lex_%d", l.next)
}
func (l *urlLexLower) step(s ast.Stmt) bool {
	if call := workerStmtCall(s); workerStockCall(l.c, l.p, call, "fmt", "Println") {
		return len(call.Args) == 1 && l.printOne(call.Args[0])
	}
	if a := urlLexDefine(s, 3); a != nil {
		call := urlLexCall(a.Rhs[0])
		if !workerStockCall(l.c, l.p, call, "net", "SplitHostPort") || len(call.Args) != 1 || l.field(call.Args[0]) != "Host" || !urlLexBlank(a.Lhs[2]) {
			return false
		}
		x, xn := l.bind(a.Lhs[0])
		y, yn := l.bind(a.Lhs[1])
		if x == nil || y == nil {
			return false
		}
		fmt.Fprintf(&l.out, "let (%s,%s)=lex::split_host_port(%s);\n", xn, yn, rustByteLiteral(l.parsed.Host))
		l.locals[x] = xn
		l.locals[y] = yn
		return true
	}
	if a := urlLexDefine(s, 2); a != nil && urlLexBlank(a.Lhs[1]) {
		x, n := l.bind(a.Lhs[0])
		if x == nil {
			return false
		}
		call := urlLexCall(a.Rhs[0])
		if workerStockCall(l.c, l.p, call, "net/url", "ParseQuery") && len(call.Args) == 1 && l.field(call.Args[0]) == "RawQuery" {
			fmt.Fprintf(&l.out, "let %s=lex::parse_query(%s);\n", n, rustByteLiteral(l.parsed.RawQuery))
			l.query[x] = n
			return true
		}
		if l.userMethod(a.Rhs[0], "Password") {
			s, _ := l.parsed.User.Password()
			fmt.Fprintf(&l.out, "let %s=%s;\n", n, rustByteLiteral(s))
			l.locals[x] = n
			return true
		}
	}
	return false
}

func urlLexErrorGuard(p *Package, s ast.Stmt, err *types.Var) bool {
	n, ok := s.(*ast.IfStmt)
	if !ok || n.Init != nil || n.Else != nil || len(n.Body.List) != 1 {
		return false
	}
	cmp, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.NEQ ||
		workerUse(p, cmp.X) != err || workerUse(p, cmp.Y) != types.Universe.Lookup("nil") {
		return false
	}
	panicCall := workerStmtCall(n.Body.List[0])
	return panicCall != nil && workerUse(p, panicCall.Fun) == types.Universe.Lookup("panic") &&
		len(panicCall.Args) == 1 && workerUse(p, panicCall.Args[0]) == err
}

// Count only actual decodable keys, not an advisory histogram. Never use
// ParseQuery at compile-time: it consults urlmaxqueryparams.
func urlLexQueryCounts(raw string) map[string]int {
	m := map[string]int{}
	for _, segment := range strings.Split(raw, "&") {
		if segment == "" || strings.Contains(segment, ";") {
			continue
		}
		key, val, _ := strings.Cut(segment, "=")
		k, e1 := stockurl.QueryUnescape(key)
		_, e2 := stockurl.QueryUnescape(val)
		if e1 == nil && e2 == nil {
			m[k]++
		}
	}
	return m
}

func (c *Compiler) lowerURLLex(p *Package, fn *ast.FuncDecl) string {
	st := fn.Body.List
	if len(st) < 3 || len(st) > 40 {
		return ""
	}
	var raw string
	var known bool
	off := 0
	var varSource *types.Var
	if d := urlLexDefine(st[0], 1); d != nil {
		varSource = workerDef(p, d.Lhs[0])
		raw, known = workerConstString(p, d.Rhs[0])
		off++
		if varSource == nil || !known {
			return ""
		}
	}
	d := urlLexDefine(st[off], 2)
	if d == nil {
		return ""
	}
	call := urlLexCall(d.Rhs[0])
	u := workerDef(p, d.Lhs[0])
	err := workerDef(p, d.Lhs[1])
	if !workerStockCall(c, p, call, "net/url", "Parse") || len(call.Args) != 1 ||
		u == nil || err == nil || !goError(err.Type()) || !urlLexErrorGuard(p, st[off+1], err) {
		return ""
	}
	if varSource != nil {
		if workerUse(p, call.Args[0]) != varSource {
			return ""
		}
	} else if raw, known = workerConstString(p, call.Args[0]); !known {
		return ""
	}
	if len(raw) > 2048 {
		return ""
	}
	parsed, errParse := stockurl.Parse(raw)
	if errParse != nil || parsed.Opaque != "" || len(parsed.RawQuery) > 1024 ||
		strings.Count(parsed.RawQuery, "&") > 32 {
		return ""
	}
	// Go's configurable HTTP strict-colon rule cannot affect these
	// known hosts. Do not admit ambiguous unbracketed HTTP hosts.
	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		if !strings.HasPrefix(parsed.Host, "[") && strings.Count(parsed.Host, ":") > 1 {
			return ""
		}
	}
	l := urlLexLower{c: c, p: p, url: u, parsed: parsed, locals: map[*types.Var]string{}, query: map[*types.Var]string{}, queryCount: urlLexQueryCounts(parsed.RawQuery)}
	l.out.WriteString("pub fn g_main() {\nuse crate::go_pure_url as lex;\nlex::require_default_query_profile();\n")
	for _, s := range st[off+2:] {
		if !l.step(s) {
			return ""
		}
	}
	l.out.WriteString("}\n")
	return l.out.String()
}

func (c *Compiler) collectNativeURL() {
	if !c.stockURL || !c.stockURLNet || !c.standardFmtErrors || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		file := c.fs.File(f.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		plan := &nativeURLPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, decl := range f.Decls {
			switch n := decl.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, spec := range n.Specs {
					im := spec.(*ast.ImportSpec)
					bind := testImportObject(p, im)
					if bind == nil || bind.Name() == "_" || bind.Name() == "." {
						return
					}
					path := bind.Imported().Path()
					if path != "net" && path != "net/url" && path != "fmt" {
						return
					}
					plan.imports[im] = true
				}
			case *ast.FuncDecl:
				if n.Name.Name != "main" || n.Recv != nil || n.Body == nil || plan.main != nil {
					return
				}
				plan.main = n
			default:
				return
			}
		}
		if plan.main == nil {
			return
		}
		plan.body = c.lowerURLLex(p, plan.main)
		if plan.body == "" {
			return
		}
		// Explicit module overrides are excluded. Replays use the documented
		// stock runtime environment, not user/host GODEBUG values.
		if c.heapProfileName != "" || p.Module == nil || version.Compare("go"+p.Module.GoVersion, "go1.26") < 0 ||
			strings.Contains(p.DefaultGODEBUG, "urlmaxqueryparams=") || strings.Contains(p.DefaultGODEBUG, "urlstrictcolons=") ||
			!c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "pure literal URL parsing requires pinned default Go1.26.3 Linux amd64-v1 URL settings")
		}
		c.nativeURL = plan
	}
}
func (c *Compiler) emitNativeURL(top *strings.Builder) {
	if c.nativeURL != nil {
		top.WriteString("mod go_pure_url;\n")
		c.files["src/go_pure_url.rs"] = []byte(nativeURLRuntime)
	}
}
