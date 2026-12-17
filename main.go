// go2rust translates an explicitly supported, type-checked Go subset to Rust.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

type GoPackage struct {
	ImportPath, Name, Dir, Export                                        string
	DepOnly                                                              bool
	GoFiles, TestGoFiles, XTestGoFiles, IgnoredGoFiles, CgoFiles, SFiles []string
}
type Package struct {
	GoPackage
	Type  *types.Package
	Info  *types.Info
	Files []*ast.File
	State int
}
type Compiler struct {
	root     string
	fs       *token.FileSet
	pkgs     map[string]*Package
	ext      types.Importer
	files    map[string][]byte
	manifest []Entry
}
type Entry struct {
	Go      string `json:"go"`
	Rust    string `json:"rust"`
	Package string `json:"package"`
	Role    string `json:"role"`
	SHA256  string `json:"sha256"`
}
type Reject struct {
	Code   string `json:"code"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Detail string `json:"detail"`
}

func main() { os.Exit(run()) }
func run() (exit int) {
	defer func() {
		if r := recover(); r != nil {
			switch e := r.(type) {
			case Reject:
				json.NewEncoder(os.Stderr).Encode(e)
				exit = 2
			default:
				fmt.Fprintln(os.Stderr, "internal compiler error:", r)
				exit = 3
			}
		}
	}()
	if len(os.Args) < 2 || os.Args[1] != "translate" {
		fmt.Fprintln(os.Stderr, "usage: go2rust translate --source GO_MODULE --out NEW_DIRECTORY")
		return 2
	}
	f := flag.NewFlagSet("translate", flag.ContinueOnError)
	src := f.String("source", ".", "Go module root")
	out := f.String("out", "", "new output directory")
	if f.Parse(os.Args[2:]) != nil || *out == "" || f.NArg() != 0 {
		return 2
	}
	c := load(*src)
	c.emit()
	if e := c.publish(*out); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return 2
	}
	fmt.Printf("generated %d Rust counterparts\n", len(c.manifest))
	return 0
}
func (c *Compiler) bad(pos token.Pos, code, detail string) {
	p := c.fs.Position(pos)
	name := p.Filename
	if x, e := filepath.Rel(c.root, name); e == nil {
		name = filepath.ToSlash(x)
	}
	panic(Reject{code, name, p.Line, p.Column, detail})
}
func fail(code, details string) { panic(Reject{code, "", 0, 0, details}) }
func in(root, p string) bool {
	r, e := filepath.Rel(root, p)
	return e == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}
func load(src string) *Compiler {
	root, e := filepath.Abs(src)
	if e != nil {
		fail("source", e.Error())
	}
	if _, e = os.Stat(filepath.Join(root, "go.mod")); e != nil {
		fail("module", "expected go.mod at source root")
	}
	c := &Compiler{root: root, fs: token.NewFileSet(), pkgs: map[string]*Package{}, files: map[string][]byte{}}
	// One explicit supported semantics: Go machine ints are 64-bit.
	arch := exec.Command("go", "env", "GOARCH")
	arch.Dir = root
	aa, e := arch.Output()
	if e != nil || strings.TrimSpace(string(aa)) != "amd64" {
		fail("platform", "initial target requires Go amd64")
	}
	cmd := exec.Command("go", "list", "-buildvcs=false", "-deps", "-export", "-json", "./...", "fmt", "testing")
	cmd.Dir = root
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	data, e := cmd.Output()
	if e != nil {
		fail("go-build", strings.TrimSpace(errBuf.String()))
	}
	exports := map[string]string{}
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var p GoPackage
		e := dec.Decode(&p)
		if e == io.EOF {
			break
		}
		if e != nil {
			fail("go-list", e.Error())
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if p.Dir != "" && in(root, p.Dir) {
			if len(p.CgoFiles)+len(p.SFiles)+len(p.XTestGoFiles) > 0 {
				fail("package-surface", p.ImportPath+": cgo, assembly and external tests are outside this slice")
			}
			q := &Package{GoPackage: p}
			for _, name := range append(append([]string{}, p.GoFiles...), p.TestGoFiles...) {
				a, e := parser.ParseFile(c.fs, filepath.Join(p.Dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
				if e != nil {
					fail("go-source", e.Error())
				}
				q.Files = append(q.Files, a)
			}
			c.pkgs[p.ImportPath] = q
		}
	}
	if len(c.pkgs) == 0 {
		fail("module", "no Go packages selected")
	}
	c.ext = importer.ForCompiler(c.fs, "gc", func(path string) (io.ReadCloser, error) {
		if f := exports[path]; f != "" {
			return os.Open(f)
		}
		return nil, fmt.Errorf("missing compiler export for %s", path)
	})
	for _, k := range c.keys() {
		if _, e := c.Import(k); e != nil {
			fail("go-types", e.Error())
		}
	}
	return c
}
func (c *Compiler) Import(path string) (*types.Package, error) {
	p := c.pkgs[path]
	if p == nil {
		return c.ext.Import(path)
	}
	if p.State == 2 {
		return p.Type, nil
	}
	if p.State != 0 {
		return nil, fmt.Errorf("import cycle: %s", path)
	}
	p.State = 1
	p.Info = &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	cfg := types.Config{Importer: c, Sizes: types.SizesFor("gc", "amd64")}
	t, e := cfg.Check(path, c.fs, p.Files, p.Info)
	if e != nil {
		return nil, e
	}
	p.Type = t
	p.State = 2
	return t, nil
}
func (c *Compiler) keys() []string {
	ks := make([]string, 0, len(c.pkgs))
	for k := range c.pkgs {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func rnd(s string) string         { d := sha256.Sum256([]byte(s)); return hex.EncodeToString(d[:8]) }
func packageName(s string) string { return "p_" + rnd(s) }
func name(s string) string {
	ascii := true
	for _, b := range []byte(s) {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_') {
			ascii = false
			break
		}
	}
	if ascii {
		return "g_" + s
	}
	return "u_" + hex.EncodeToString([]byte(s))
}
func quote(s string) string {
	if !utf8.ValidString(s) {
		panic("unexpected invalid UTF-8")
	}
	var b strings.Builder
	b.WriteString("\"")
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case '\\':
			b.WriteString("\\\\")
		case '"':
			b.WriteString("\\\"")
		default:
			if r < 32 || r == 127 {
				fmt.Fprintf(&b, "\\u{%x}", r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteString("\"")
	return b.String()
}

type Emitter struct {
	c        *Compiler
	p        *Package
	test     bool
	tname    string
	loopPost *string
}

func (e Emitter) reject(n ast.Node, detail string) { e.c.bad(n.Pos(), "unsupported", detail) }
func (e Emitter) basic(t types.Type, n ast.Node) string {
	b, ok := t.(*types.Basic)
	if !ok {
		e.reject(n, "non-scalar or named type: "+types.TypeString(t, nil))
	}
	switch b.Kind() {
	case types.Int, types.Int64, types.UntypedInt:
		return "i64"
	case types.Int32, types.UntypedRune:
		return "i32"
	case types.Int16:
		return "i16"
	case types.Int8:
		return "i8"
	case types.Uint, types.Uint64:
		return "u64"
	case types.Uint32:
		return "u32"
	case types.Uint16:
		return "u16"
	case types.Uint8:
		return "u8"
	case types.Bool, types.UntypedBool:
		return "bool"
	case types.String, types.UntypedString:
		return "String"
	}
	e.reject(n, "unsupported scalar type: "+b.Name())
	return ""
}
func (e Emitter) object(o types.Object, s string) string {
	if o != nil && o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
		if _, ok := e.c.pkgs[o.Pkg().Path()]; !ok {
			panic("unexpected external object")
		}
		return "crate::" + packageName(o.Pkg().Path()) + "::" + name(s)
	}
	return name(s)
}
func (e Emitter) constant(tv types.TypeAndValue, n ast.Node, want types.Type) string {
	t := tv.Type
	if want != nil {
		t = want
	}
	s := e.basic(t, n)
	switch tv.Value.Kind() {
	case constant.Bool:
		return tv.Value.String()
	case constant.String:
		v := constant.StringVal(tv.Value)
		if !utf8.ValidString(v) {
			e.reject(n, "non-UTF8 Go string")
		}
		return "String::from(" + quote(v) + ")"
	case constant.Int:
		return "(" + tv.Value.ExactString() + s + ")"
	}
	e.reject(n, "non-integer constant")
	return ""
}
func (e Emitter) eval(x ast.Expr, want types.Type) string {
	info := e.p.Info
	if v := info.Types[x]; v.Value != nil {
		return e.constant(v, x, want)
	}
	switch n := x.(type) {
	case *ast.Ident:
		o := info.ObjectOf(n)
		if o == nil {
			e.reject(n, "unresolved identifier")
		}
		s := e.object(o, n.Name)
		if _, ok := o.(*types.Var); ok && e.basic(o.Type(), n) == "String" {
			return s + ".clone()"
		}
		return s
	case *ast.ParenExpr:
		return "(" + e.eval(n.X, want) + ")"
	case *ast.SelectorExpr:
		if id, ok := n.X.(*ast.Ident); ok {
			if p, ok := info.Uses[id].(*types.PkgName); ok {
				if e.c.pkgs[p.Imported().Path()] != nil {
					return e.object(info.Uses[n.Sel], n.Sel.Name)
				}
			}
		}
		e.reject(n, "nonlocal selector or field/method")
	case *ast.UnaryExpr:
		t := info.TypeOf(n)
		a := e.eval(n.X, t)
		switch n.Op {
		case token.NOT:
			return "(!" + a + ")"
		case token.ADD:
			e.basic(t, n)
			return a
		case token.SUB:
			if e.basic(t, n)[0] == 'i' {
				return "(" + a + ").wrapping_neg()"
			}
			e.reject(n, "unsigned unary minus")
		case token.XOR:
			e.basic(t, n)
			return "(!" + a + ")"
		}
		e.reject(n, "unsupported unary "+n.Op.String())
	case *ast.BinaryExpr:
		lt, rt := info.TypeOf(n.X), info.TypeOf(n.Y)
		if b, ok := lt.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
			lt = rt
		}
		if b, ok := rt.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
			rt = lt
		}
		a, b := e.eval(n.X, lt), e.eval(n.Y, rt)
		typ := e.basic(info.TypeOf(n), n)
		if typ == "String" && n.Op == token.ADD {
			return "(" + a + " + &(" + b + "))"
		}
		if m, ok := map[token.Token]string{token.ADD: "wrapping_add", token.SUB: "wrapping_sub", token.MUL: "wrapping_mul", token.QUO: "wrapping_div", token.REM: "wrapping_rem"}[n.Op]; ok && (typ[0] == 'i' || typ[0] == 'u') {
			return "(" + a + ")." + m + "(" + b + ")"
		}
		if n.Op == token.QUO || n.Op == token.REM {
			e.reject(n, "runtime division/remainder require Go edge-case semantics")
		}
		if n.Op == token.AND_NOT {
			return "(" + a + " & !" + b + ")"
		}
		switch n.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR, token.AND, token.OR, token.XOR:
			return "(" + a + " " + n.Op.String() + " " + b + ")"
		}
		e.reject(n, "unsupported binary "+n.Op.String())
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			e.reject(n, "variadic calls")
		}
		if info.Types[n.Fun].IsType() {
			to := e.basic(info.TypeOf(n), n)
			from := e.basic(info.TypeOf(n.Args[0]), n)
			if (to[0] == 'i' || to[0] == 'u') && (from[0] == 'i' || from[0] == 'u') {
				return "(" + e.eval(n.Args[0], nil) + " as " + to + ")"
			}
			e.reject(n, "unsupported conversion")
		}
		if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				if obj, ok := info.Uses[id].(*types.PkgName); ok && obj.Imported().Path() == "fmt" && sel.Sel.Name == "Println" {
					var args []string
					for _, arg := range n.Args {
						e.basic(info.TypeOf(arg), arg)
						args = append(args, e.eval(arg, nil))
					}
					return "println!(" + quote(strings.TrimSpace(strings.Repeat("{} ", len(args)))) + joinArgs(args) + ")"
				} else if e.test && id.Name == e.tname && (sel.Sel.Name == "Fatal" || sel.Sel.Name == "Error") {
					if sel.Sel.Name == "Error" {
						e.reject(n, "testing.Error accumulation")
					}
					var args []string
					for _, arg := range n.Args {
						e.basic(info.TypeOf(arg), arg)
						args = append(args, e.eval(arg, nil))
					}
					return "panic!(" + quote(strings.TrimSpace(strings.Repeat("{} ", len(args)))) + joinArgs(args) + ")"
				}
			}
		}
		if id, ok := n.Fun.(*ast.Ident); ok {
			if b, ok := info.Uses[id].(*types.Builtin); ok {
				if b.Name() == "len" && len(n.Args) == 1 && e.basic(info.TypeOf(n.Args[0]), n) == "String" {
					return "(" + e.eval(n.Args[0], nil) + ").len() as i64"
				}
				e.reject(n, "unsupported builtin "+b.Name())
			}
		}
		sig, ok := info.TypeOf(n.Fun).(*types.Signature)
		if !ok || sig.Variadic() || sig.Params().Len() != len(n.Args) || sig.TypeParams().Len() > 0 {
			e.reject(n, "unsupported call signature")
		}
		var args []string
		for i, a := range n.Args {
			args = append(args, e.eval(a, sig.Params().At(i).Type()))
		}
		return e.eval(n.Fun, nil) + "(" + strings.Join(args, ", ") + ")"
	}
	e.reject(x, fmt.Sprintf("expression %T", x))
	return ""
}
func joinArgs(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return ", " + strings.Join(s, ", ")
}
func (e Emitter) lhs(a ast.Expr) string {
	n, ok := a.(*ast.Ident)
	if !ok || n.Name == "_" {
		e.reject(a, "only named scalar assignment")
	}
	return e.object(e.p.Info.ObjectOf(n), n.Name)
}
func (e Emitter) stmt(s ast.Stmt, ret types.Type) string {
	switch n := s.(type) {
	case *ast.BlockStmt:
		return "{\n" + e.seq(n.List, ret) + "}\n"
	case *ast.ReturnStmt:
		if len(n.Results) == 0 {
			return "return;\n"
		}
		if len(n.Results) != 1 {
			e.reject(n, "multiple results")
		}
		return "return " + e.eval(n.Results[0], ret) + ";\n"
	case *ast.ExprStmt:
		return e.eval(n.X, nil) + ";\n"
	case *ast.AssignStmt:
		if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
			e.reject(n, "multiple assignment not lowered; needs evaluation staging")
		}
		a := e.lhs(n.Lhs[0])
		t := e.p.Info.TypeOf(n.Lhs[0])
		b := e.eval(n.Rhs[0], t)
		switch n.Tok {
		case token.DEFINE:
			return "let mut " + a + ": " + e.basic(t, n) + " = " + b + ";\n"
		case token.ASSIGN:
			return a + " = " + b + ";\n"
		}
		if m, ok := map[token.Token]string{token.ADD_ASSIGN: "wrapping_add", token.SUB_ASSIGN: "wrapping_sub", token.MUL_ASSIGN: "wrapping_mul"}[n.Tok]; ok {
			typ := e.basic(t, n)
			if typ[0] == 'i' || typ[0] == 'u' {
				return a + " = " + a + "." + m + "(" + b + ");\n"
			}
		}
		e.reject(n, "unsupported assignment "+n.Tok.String())
	case *ast.DeclStmt:
		g, ok := n.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			e.reject(n, "only local var declarations")
		}
		var b strings.Builder
		for _, raw := range g.Specs {
			v := raw.(*ast.ValueSpec)
			if len(v.Names) != 1 || len(v.Values) > 1 || v.Names[0].Name == "_" {
				e.reject(v, "single named scalar var only")
			}
			o := e.p.Info.Defs[v.Names[0]]
			t := o.Type()
			init := "Default::default()"
			if len(v.Values) == 1 {
				init = e.eval(v.Values[0], t)
			}
			fmt.Fprintf(&b, "let mut %s: %s = %s;\n", name(o.Name()), e.basic(t, v), init)
		}
		return b.String()
	case *ast.IfStmt:
		a := ""
		if n.Init != nil {
			a = e.stmt(n.Init, ret)
		}
		s := "{\n" + a + "if " + e.eval(n.Cond, nil) + " " + e.stmt(n.Body, ret)
		if n.Else != nil {
			s += "else {\n" + e.stmt(n.Else, ret) + "}\n"
		}
		return s + "}\n"
	case *ast.ForStmt:
		a, b, c := "", "", "true"
		if n.Init != nil {
			a = e.stmt(n.Init, ret)
		}
		if n.Post != nil {
			b = e.stmt(n.Post, ret)
		}
		if n.Cond != nil {
			c = e.eval(n.Cond, nil)
		}
		child := e
		child.loopPost = &b
		return "{\n" + a + "while " + c + " {\n" + child.seq(n.Body.List, ret) + b + "}\n}\n"
	case *ast.IncDecStmt:
		a := e.lhs(n.X)
		t := e.basic(e.p.Info.TypeOf(n.X), n)
		m := "wrapping_add"
		if n.Tok == token.DEC {
			m = "wrapping_sub"
		}
		return a + " = " + a + "." + m + "(1" + t + ");\n"
	case *ast.BranchStmt:
		if n.Tok == token.BREAK && n.Label == nil {
			return "break;\n"
		}
		if n.Tok == token.CONTINUE && n.Label == nil && e.loopPost != nil {
			return *e.loopPost + "continue;\n"
		}
		e.reject(n, "unsupported branch "+n.Tok.String())
	case *ast.EmptyStmt:
		return ""
	}
	e.reject(s, fmt.Sprintf("statement %T", s))
	return ""
}
func (e Emitter) seq(stmts []ast.Stmt, ret types.Type) string {
	var b strings.Builder
	for _, s := range stmts {
		b.WriteString(e.stmt(s, ret))
	}
	return b.String()
}
func (e Emitter) fun(f *ast.FuncDecl) (string, bool) {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
		e.reject(f, "methods, generic functions, external bodies and init not emitted")
	}
	sig := e.p.Info.Defs[f.Name].Type().(*types.Signature)
	isTest := e.test && strings.HasPrefix(f.Name.Name, "Test")
	var args []string
	result := ""
	var rt types.Type
	if isTest {
		if sig.Params().Len() != 1 || types.TypeString(sig.Params().At(0).Type(), nil) != "*testing.T" || sig.Results().Len() != 0 {
			e.reject(f, "only standard TestX(*testing.T) supported")
		}
		e.tname = sig.Params().At(0).Name()
	} else {
		if sig.Variadic() {
			e.reject(f, "variadic function")
		}
		for i := 0; i < sig.Params().Len(); i++ {
			v := sig.Params().At(i)
			if v.Name() == "" || v.Name() == "_" {
				e.reject(f, "named scalar parameters required")
			}
			args = append(args, "mut "+name(v.Name())+": "+e.basic(v.Type(), f))
		}
		if sig.Results().Len() > 1 {
			e.reject(f, "multiple results")
		}
		if sig.Results().Len() == 1 {
			v := sig.Results().At(0)
			if v.Name() != "" {
				e.reject(f, "named result")
			}
			rt = v.Type()
			result = " -> " + e.basic(rt, f)
		}
	}
	prefix := "pub fn "
	if isTest {
		prefix = "#[test]\nfn "
	}
	return prefix + name(f.Name.Name) + "(" + strings.Join(args, ", ") + ")" + result + " {\n" + e.seq(f.Body.List, rt) + "}\n", !isTest
}
func (c *Compiler) emit() {
	var mainName string
	var top strings.Builder
	top.WriteString("#![allow(dead_code, unused_mut, unused_parens, non_snake_case, non_upper_case_globals, unreachable_code)]\n")
	for _, k := range c.keys() {
		p := c.pkgs[k]
		pn := packageName(k)
		if p.Name == "main" {
			if mainName != "" {
				fail("commands", "multiple command packages need multiple Cargo targets")
			}
			if p.Type.Scope().Lookup("main") == nil {
				fail("commands", "main not found")
			}
			mainName = pn
		}
		fmt.Fprintf(&top, "#[path=%s] pub mod %s;\n", quote("groups/"+pn+"/mod.rs"), pn)
		var group strings.Builder
		for _, f := range p.Files {
			abs := c.fs.Position(f.Pos()).Filename
			rel, err := filepath.Rel(c.root, abs)
			if err != nil || !in(c.root, abs) {
				c.bad(f.Pos(), "path", "source outside module")
			}
			rel = filepath.ToSlash(rel)
			dst := "src/ported/" + strings.TrimSuffix(rel, ".go") + ".rs"
			test := strings.HasSuffix(rel, "_test.go")
			e := Emitter{c: c, p: p, test: test}
			var body strings.Builder
			body.WriteString("// Generated by go2rust. Do not edit.\n")
			var names []string
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					s, export := e.fun(d)
					body.WriteString(s)
					if export {
						names = append(names, name(d.Name.Name))
					}
				case *ast.GenDecl:
					if d.Tok == token.IMPORT {
						for _, a := range d.Specs {
							im := a.(*ast.ImportSpec)
							v := strings.Trim(im.Path.Value, "\"")
							if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
								e.reject(im, "dot and side-effect imports")
							}
							if c.pkgs[v] == nil && v != "fmt" && v != "testing" {
								e.reject(im, "unsupported import "+v)
							}
						}
						continue
					}
					if d.Tok != token.CONST {
						e.reject(d, "package variables and type declarations not lowered")
					}
					for _, a := range d.Specs {
						consts := a.(*ast.ValueSpec)
						for _, id := range consts.Names {
							if id.Name == "_" {
								e.reject(id, "blank constant")
							}
							o := p.Info.Defs[id].(*types.Const)
							t := e.basic(o.Type(), id)
							if t == "String" {
								e.reject(id, "package string constant")
							}
							fmt.Fprintf(&body, "pub const %s: %s = %s;\n", name(id.Name), t, e.constant(types.TypeAndValue{Type: o.Type(), Value: o.Val()}, id, nil))
							names = append(names, name(id.Name))
						}
					}
				default:
					e.reject(d, "unsupported declaration")
				}
			}
			leaf := "f_" + rnd(rel)
			attr := ""
			role := "production"
			if test {
				attr = "#[cfg(test)] "
				role = "test"
			}
			fmt.Fprintf(&group, "%s#[path=%s] mod %s;\n", attr, quote("../../"+strings.TrimPrefix(dst, "src/")), leaf)
			if len(names) > 0 {
				fmt.Fprintf(&group, "%spub use %s::{%s};\n", attr, leaf, strings.Join(names, ","))
			}
			c.files[dst] = []byte(body.String())
			raw, err := os.ReadFile(abs)
			if err != nil {
				fail("source", err.Error())
			}
			sum := sha256.Sum256(raw)
			c.manifest = append(c.manifest, Entry{rel, dst, k, role, hex.EncodeToString(sum[:])})
		}
		c.files["src/groups/"+pn+"/mod.rs"] = []byte(group.String())
	}
	file := "src/lib.rs"
	if mainName != "" {
		file = "src/main.rs"
		fmt.Fprintf(&top, "fn main() { crate::%s::g_main(); }\n", mainName)
	}
	c.files[file] = []byte(top.String())
	c.files["Cargo.toml"] = []byte("[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n")
	c.files["Cargo.lock"] = []byte("# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\n")
	sort.Slice(c.manifest, func(i, j int) bool { return c.manifest[i].Go < c.manifest[j].Go })
	var ignored []string
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, x := range p.IgnoredGoFiles {
			r, _ := filepath.Rel(c.root, filepath.Join(p.Dir, x))
			ignored = append(ignored, filepath.ToSlash(r))
		}
	}
	sort.Strings(ignored)
	data, err := json.MarshalIndent(struct {
		Schema      string   `json:"schema"`
		Files       []Entry  `json:"files"`
		NotSelected []string `json:"not_selected"`
	}{"go2rust-manifest/v1", c.manifest, ignored}, "", "  ")
	if err != nil {
		fail("manifest", err.Error())
	}
	c.files["go2rust-manifest.json"] = append(data, '\n')
}
func (c *Compiler) publish(out string) error {
	dst, e := filepath.Abs(out)
	if e != nil {
		return e
	}
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		return fmt.Errorf("output must not already exist")
	}
	tmp, e := os.MkdirTemp(filepath.Dir(dst), ".go2rust-stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	for path, b := range c.files {
		f := filepath.Join(tmp, path)
		if e = os.MkdirAll(filepath.Dir(f), 0755); e != nil {
			return e
		}
		if e = os.WriteFile(f, b, 0644); e != nil {
			return e
		}
	}
	return os.Rename(tmp, dst)
}
