package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const nativeFlagFeature = "closed stock flag command"

type nativeFlagPlan struct {
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
	files   map[*ast.File]bool
}

type nativeFlagSet struct {
	index   int
	names   map[string]bool
	binding *types.Var
}

type nativeFlagCell struct {
	set   *nativeFlagSet
	index int
	// For StringVar the flag owns its sole observable local value. A raw
	// string variable is not admitted except as that registered local.
	pointer bool
}

type nativeFlagLowerer struct {
	p                              *Package
	readable                       *Compiler
	b                              strings.Builder
	sets                           map[*types.Var]*nativeFlagSet
	global                         *nativeFlagSet
	cells                          map[*types.Var]nativeFlagCell
	stringVars                     map[*types.Var]bool
	safeDispatch, dispatch, parses bool
}

func (c *Compiler) collectNativeFlagCommand() {
	if c.nativeFlag != nil || !c.stockNativeFlag || len(c.pkgs) != 1 || c.pkgs["flag"] != nil ||
		c.pkgs["os"] != nil || c.pkgs["fmt"] != nil || !c.stockProcessOS || !c.standardFmtErrors {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			return
		}
		plan := &nativeFlagPlan{imports: map[*ast.ImportSpec]bool{}, files: map[*ast.File]bool{}}
		hasFlag := false
		for _, f := range p.Files {
			if phys := c.fs.File(f.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return
			}
			plan.files[f] = true
			for _, cs := range f.Comments {
				for _, x := range cs.List {
					if strings.HasPrefix(x.Text, "//go:") {
						return
					}
				}
			}
			for _, im := range f.Imports {
				b := testImportObject(p, im)
				if b == nil || b.Name() == "." || b.Name() == "_" {
					return
				}
				switch b.Imported().Path() {
				case "flag":
					hasFlag = true
				case "fmt", "os":
				default:
					return
				}
				plan.imports[im] = true
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.FuncDecl:
					if n.Name.Name != "main" || n.Recv != nil || n.Body == nil || plan.main != nil {
						return
					}
					plan.main = n
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
					}
				default:
					return
				}
			}
		}
		if !hasFlag || plan.main == nil {
			return
		}
		plan.body = lowerNativeFlagCommand(p, plan.main, nil)
		if plan.body == "" {
			return
		}
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeFlagFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		c.nativeFlag = plan
	}
}

// The ordinary checker and both emitters use the same exact typed tree.
// Readable mode changes only names, spellings and storage-slot visibility.
func lowerNativeFlagCommand(p *Package, main *ast.FuncDecl, readable *Compiler) string {
	l := nativeFlagLowerer{
		p: p, readable: readable, sets: map[*types.Var]*nativeFlagSet{},
		global: &nativeFlagSet{names: map[string]bool{}},
		cells: map[*types.Var]nativeFlagCell{}, stringVars: map[*types.Var]bool{},
	}
	name := "g_main"
	if readable != nil {
		name = readable.readableName(p.Info.Defs[main.Name], main.Name.Name)
	}
	fmt.Fprintf(&l.b, "pub fn %s() {\nuse crate::go_native_flag as %s;\nlet %s = %s::argv();\nlet mut %s = %s::Set::global(&%s);\n",
		name, l.runtimeName(), l.argvName(), l.runtimeName(), l.setName(l.global), l.runtimeName(), l.argvName())
	for _, s := range main.Body.List {
		if !l.statement(s, true) {
			return ""
		}
	}
	if !l.parses {
		return ""
	}
	for v := range l.stringVars {
		if _, ok := l.cells[v]; !ok {
			return ""
		}
	}
	l.b.WriteString("}\n")
	return l.b.String()
}

func (e Emitter) renderNativeFlagCommand(plan *nativeFlagPlan) string {
	if e.c.rustLayout == nil {
		return plan.body
	}
	body := lowerNativeFlagCommand(e.p, plan.main, e.c)
	if body == "" {
		e.reject(plan.main, "closed flag command changed after readable admission")
	}
	return body
}

func (l *nativeFlagLowerer) setName(s *nativeFlagSet) string {
	if l.readable == nil {
		return fmt.Sprintf("f%d", s.index)
	}
	if s.binding == nil {
		return "_rg_global_flags"
	}
	return l.readable.readableName(s.binding, s.binding.Name())
}

func (l *nativeFlagLowerer) argvName() string {
	if l.readable == nil {
		return "argv"
	}
	return "_rg_args"
}

func (l *nativeFlagLowerer) runtimeName() string {
	if l.readable == nil {
		return "flags"
	}
	// Reserved leading underscore; source-derived readable names cannot
	// start with one. This can't shadow a normal Go flag slot.
	return "_rg_flags"
}

func (l *nativeFlagLowerer) bytes(text string) string {
	if l.readable != nil {
		return l.readable.sourceByteLiteral(text)
	}
	return rustByteLiteral(text)
}

func (l *nativeFlagLowerer) value(o *types.Var, cell nativeFlagCell) string {
	if l.readable == nil {
		return fmt.Sprintf("%s.value(%d)", l.setName(cell.set), cell.index)
	}
	return fmt.Sprintf("%s.value(%s)", l.setName(cell.set), l.readable.readableName(o, o.Name()))
}

func exactFlagQualified(p *Package, expr ast.Expr, pkgPath string) (types.Object, string) {
	sel, _ := ast.Unparen(expr).(*ast.SelectorExpr)
	if sel == nil {
		return nil, ""
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil {
		return nil, ""
	}
	pkg, _ := p.Info.Uses[id].(*types.PkgName)
	if pkg == nil || pkg.Imported().Path() != pkgPath {
		return nil, ""
	}
	obj := p.Info.Uses[sel.Sel]
	if obj == nil || obj != pkg.Imported().Scope().Lookup(sel.Sel.Name) {
		return nil, ""
	}
	return obj, obj.Name()
}

func (l *nativeFlagLowerer) local(x ast.Expr, def bool) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	obj := l.p.Info.Uses[id]
	if def {
		obj = l.p.Info.Defs[id]
	}
	v, _ := obj.(*types.Var)
	if v == nil || v.Name() == "_" || v.IsField() {
		return nil
	}
	return v
}

func (l *nativeFlagLowerer) flagCall(c *ast.CallExpr) (*nativeFlagSet, string) {
	if c.Ellipsis.IsValid() {
		return nil, ""
	}
	if obj, name := exactFlagQualified(l.p, c.Fun, "flag"); obj != nil {
		if _, ok := obj.(*types.Func); ok {
			return l.global, name
		}
		return nil, ""
	}
	sel, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil, ""
	}
	s := l.sets[l.local(sel.X, false)]
	m := l.p.Info.Selections[sel]
	if s == nil || m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "flag" {
		return nil, ""
	}
	ptr, _ := m.Recv().(*types.Pointer)
	if ptr == nil {
		return nil, ""
	}
	named, _ := ptr.Elem().(*types.Named)
	if named == nil || named.Obj().Pkg() != m.Obj().Pkg() ||
		named.Obj() != m.Obj().Pkg().Scope().Lookup("FlagSet") {
		return nil, ""
	}
	return s, m.Obj().Name()
}

func (l *nativeFlagLowerer) constant(x ast.Expr) constant.Value {
	return l.p.Info.Types[ast.Unparen(x)].Value
}
func (l *nativeFlagLowerer) str(x ast.Expr) (string, bool) {
	v := l.constant(x)
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}
func (l *nativeFlagLowerer) integer(x ast.Expr) (int64, bool) {
	v := l.constant(x)
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}
func (l *nativeFlagLowerer) isInt(x ast.Expr, want int64) bool {
	i, ok := l.integer(x)
	return ok && i == want
}
func (l *nativeFlagLowerer) args(x ast.Expr) bool {
	obj, name := exactFlagQualified(l.p, x, "os")
	v, _ := obj.(*types.Var)
	return name == "Args" && v != nil && processStringSliceType(v.Type())
}

func (l *nativeFlagLowerer) register(s *nativeFlagSet, v *types.Var, kind string, args []ast.Expr, pointer bool) bool {
	if s == nil || v == nil || len(args) != 3 || len(s.names) >= 64 {
		return false
	}
	if _, exists := l.cells[v]; exists {
		return false
	}
	name, ok := l.str(args[0])
	if !ok || len(name) == 0 || strings.HasPrefix(name, "-") || strings.Contains(name, "=") || s.names[name] {
		return false
	}
	help, ok := l.str(args[2])
	if !ok {
		return false
	}
	defaultValue := ""
	switch kind {
	case "String":
		x, ok := l.str(args[1])
		if !ok {
			return false
		}
		defaultValue = l.runtimeName() + "::Value::String((" + l.bytes(x) + ").to_vec())"
	case "Int":
		x, ok := l.integer(args[1])
		if !ok {
			return false
		}
		defaultValue = fmt.Sprintf("%s::Value::Int(%di64)", l.runtimeName(), x)
	case "Bool":
		x := l.constant(args[1])
		if x == nil || x.Kind() != constant.Bool {
			return false
		}
		defaultValue = fmt.Sprintf("%s::Value::Bool(%t)", l.runtimeName(), constant.BoolVal(x))
	default:
		return false
	}
	if pointer {
		typ, ok := types.Unalias(v.Type()).(*types.Pointer)
		target := map[string]types.BasicKind{"String": types.String, "Int": types.Int, "Bool": types.Bool}[kind]
		if !ok || !types.Identical(typ.Elem(), types.Typ[target]) {
			return false
		}
	} else if !types.Identical(v.Type(), types.Typ[types.String]) || kind != "String" {
		return false
	}
	slot := len(s.names)
	s.names[name] = true
	l.cells[v] = nativeFlagCell{set: s, index: slot, pointer: pointer}
	if l.readable == nil {
		fmt.Fprintf(&l.b, "%s.add(%s, %s, %s);\n", l.setName(s), l.bytes(name), l.bytes(help), defaultValue)
	} else {
		fmt.Fprintf(&l.b, "let %s = %s.bind(%s, %s, %s);\n",
			l.readable.readableName(v, v.Name()), l.setName(s), l.bytes(name), l.bytes(help), defaultValue)
	}
	return true
}

func (l *nativeFlagLowerer) declare(n *ast.AssignStmt) bool {
	if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return false
	}
	v := l.local(n.Lhs[0], true)
	c, _ := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
	if v == nil || c == nil {
		return false
	}
	s, kind := l.flagCall(c)
	if kind == "NewFlagSet" {
		if s != l.global || len(c.Args) != 2 || len(l.sets) >= 16 {
			return false
		}
		label, ok := l.str(c.Args[0])
		if !ok {
			return false
		}
		obj, control := exactFlagQualified(l.p, c.Args[1], "flag")
		if _, exact := obj.(*types.Const); !exact || control != "ExitOnError" {
			return false
		}
		set := &nativeFlagSet{index: len(l.sets) + 1, names: map[string]bool{}, binding: v}
		l.sets[v] = set
		fmt.Fprintf(&l.b, "let mut %s = %s::Set::local(%s);\n", l.setName(set), l.runtimeName(), l.bytes(label))
		return true
	}
	return l.register(s, v, kind, c.Args, true)
}

func (l *nativeFlagLowerer) output(x ast.Expr) string {
	if s, ok := l.str(x); ok {
		return "(" + l.bytes(s) + ").to_vec()"
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		o := l.local(n, false)
		if cell, ok := l.cells[o]; ok && !cell.pointer {
			return l.value(o, cell)
		}
	case *ast.StarExpr:
		o := l.local(n.X, false)
		if cell, ok := l.cells[o]; ok && cell.pointer {
			return l.value(o, cell)
		}
	case *ast.CallExpr:
		if s, method := l.flagCall(n); s != nil && method == "Args" && len(n.Args) == 0 {
			return fmt.Sprintf("%s.render_tail()", l.setName(s))
		}
	}
	return ""
}

func (l *nativeFlagLowerer) isExit(c *ast.CallExpr) (int64, bool) {
	obj, name := exactFlagQualified(l.p, c.Fun, "os")
	if _, ok := obj.(*types.Func); !ok || name != "Exit" || len(c.Args) != 1 || c.Ellipsis.IsValid() {
		return 0, false
	}
	status, ok := l.integer(c.Args[0])
	return status, ok && 0 <= status && status <= 255
}

func (l *nativeFlagLowerer) call(c *ast.CallExpr, outer bool) bool {
	if c.Ellipsis.IsValid() {
		return false
	}
	if status, ok := l.isExit(c); ok {
		fmt.Fprintf(&l.b, "%s::exit(%d);\n", l.runtimeName(), status)
		return true
	}
	if obj, name := exactFlagQualified(l.p, c.Fun, "fmt"); name == "Println" {
		if _, ok := obj.(*types.Func); !ok {
			return false
		}
		var args []string
		for _, x := range c.Args {
			a := l.output(x)
			if a == "" {
				return false
			}
			args = append(args, a)
		}
		fmt.Fprintf(&l.b, "%s::line(&[%s]);\n", l.runtimeName(), strings.Join(args, ","))
		return true
	}
	s, method := l.flagCall(c)
	if s == nil {
		return false
	}
	switch method {
	case "StringVar":
		if !outer || len(c.Args) != 4 {
			return false
		}
		addr, _ := ast.Unparen(c.Args[0]).(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND {
			return false
		}
		local := l.local(addr.X, false)
		return l.stringVars[local] && l.register(s, local, "String", c.Args[1:], false)
	case "Parse":
		offset := 1
		if s == l.global {
			if len(c.Args) != 0 {
				return false
			}
		} else {
			if !l.safeDispatch || len(c.Args) != 1 {
				return false
			}
			sub, _ := ast.Unparen(c.Args[0]).(*ast.SliceExpr)
			if sub == nil || sub.Slice3 || sub.Low == nil || sub.High != nil || !l.isInt(sub.Low, 2) || !l.args(sub.X) {
				return false
			}
			offset = 2
		}
		fmt.Fprintf(&l.b, "%s.parse(&%s[%d..]);\n", l.setName(s), l.argvName(), offset)
		l.parses = true
		return true
	}
	return false
}

func (l *nativeFlagLowerer) dispatchCond(expr ast.Expr) bool {
	n, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if n == nil || n.Op != token.LSS || !l.isInt(n.Y, 2) {
		return false
	}
	c, _ := ast.Unparen(n.X).(*ast.CallExpr)
	if c == nil || len(c.Args) != 1 || c.Ellipsis.IsValid() || !l.args(c.Args[0]) {
		return false
	}
	id, _ := ast.Unparen(c.Fun).(*ast.Ident)
	return id != nil && l.p.Info.Uses[id] == types.Universe.Lookup("len")
}

func (l *nativeFlagLowerer) statement(s ast.Stmt, outer bool) bool {
	switch n := s.(type) {
	case *ast.EmptyStmt:
		return true
	case *ast.DeclStmt:
		if !outer {
			return false
		}
		d, _ := n.Decl.(*ast.GenDecl)
		if d == nil || d.Tok != token.VAR || len(d.Specs) != 1 {
			return false
		}
		v, _ := d.Specs[0].(*ast.ValueSpec)
		if v == nil || len(v.Names) != 1 || len(v.Values) != 0 {
			return false
		}
		o := l.local(v.Names[0], true)
		if o == nil || !types.Identical(o.Type(), types.Typ[types.String]) {
			return false
		}
		l.stringVars[o] = true
		return true
	case *ast.AssignStmt:
		return outer && l.declare(n)
	case *ast.ExprStmt:
		c, _ := ast.Unparen(n.X).(*ast.CallExpr)
		return c != nil && l.call(c, outer)
	case *ast.IfStmt:
		if !outer || l.safeDispatch || n.Init != nil || n.Else != nil || !l.dispatchCond(n.Cond) || len(n.Body.List) == 0 {
			return false
		}
		last, _ := n.Body.List[len(n.Body.List)-1].(*ast.ExprStmt)
		if last == nil {
			return false
		}
		exit, _ := ast.Unparen(last.X).(*ast.CallExpr)
		if exit == nil {
			return false
		}
		if _, ok := l.isExit(exit); !ok {
			return false
		}
		fmt.Fprintf(&l.b, "if %s.len() < 2 {\n", l.argvName())
		for _, x := range n.Body.List {
			if !l.statement(x, false) {
				return false
			}
		}
		l.b.WriteString("}\n")
		l.safeDispatch = true
		return true
	case *ast.SwitchStmt:
		if !outer || !l.safeDispatch || l.dispatch || n.Init != nil || n.Tag == nil {
			return false
		}
		i, _ := ast.Unparen(n.Tag).(*ast.IndexExpr)
		if i == nil || !l.args(i.X) || !l.isInt(i.Index, 1) {
			return false
		}
		l.dispatch = true
		// Match byte slices against constants; Go string matching is
		// byte-exact and there are no fallthrough/break body statements.
		fmt.Fprintf(&l.b, "match %s[1].as_slice() {\n", l.argvName())
		defaulted := false
		var defBody []ast.Stmt
		for _, x := range n.Body.List {
			cc, _ := x.(*ast.CaseClause)
			if cc == nil {
				return false
			}
			if len(cc.List) == 0 {
				if defaulted {
					return false
				}
				defaulted = true
				defBody = cc.Body
				continue
			}
			for j, raw := range cc.List {
				value, ok := l.str(raw)
				if !ok {
					return false
				}
				if j > 0 {
					l.b.WriteString(" | ")
				}
				l.b.WriteString(l.bytes(value))
			}
			l.b.WriteString(" => {\n")
			for _, st := range cc.Body {
				if !l.statement(st, false) {
					return false
				}
			}
			l.b.WriteString("},\n")
		}
		l.b.WriteString("_ => {\n")
		for _, st := range defBody {
			if !l.statement(st, false) {
				return false
			}
		}
		l.b.WriteString("},\n};\n")
		return true
	}
	return false
}

//go:embed runtime/native_flag.rs
var nativeFlagRuntime string

func (c *Compiler) emitNativeFlagCommand(top *strings.Builder) {
	if c.nativeFlag == nil {
		return
	}
	top.WriteString("mod go_native_flag;\n")
	runtime := nativeFlagRuntime
	if c.rustLayout != nil {
		runtime += readableFlagSlots
	}
	c.files["src/go_native_flag.rs"] = []byte(runtime)
}

const readableFlagSlots = `
impl Set {
    pub(crate) fn bind(&mut self, name: &'static [u8], help: &'static [u8], value: Value) -> usize {
        let slot = self.definitions.len();
        self.add(name, help, value);
        slot
    }
}
`
