package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"text/template/parse"
)

const nativeTemplatesFeature = "closed native stock text/template"
const templatePkg = "text/template"

type nativeTemplatePlan struct {
	main    *ast.FuncDecl
	imports map[*ast.ImportSpec]bool
	body    string
}

type templateOperation struct {
	kind    byte
	text    string
	yes, no []templateOperation
}

func templatePipe(n *parse.PipeNode) (string, bool) {
	if n == nil || n.IsAssign || len(n.Decl) != 0 || len(n.Cmds) != 1 || len(n.Cmds[0].Args) != 1 {
		return "", false
	}
	switch x := n.Cmds[0].Args[0].(type) {
	case *parse.DotNode:
		return "", true
	case *parse.FieldNode:
		if len(x.Ident) == 1 && x.Ident[0] != "" {
			return x.Ident[0], true
		}
	}
	return "", false
}

// The stock compiler-side parser establishes actual delimiter/whitespace
// semantics. Only these bounded, effect-free parsed instructions are lowered.
func templateOperations(root *parse.ListNode, depth int, budget *int) ([]templateOperation, bool) {
	if root == nil {
		return nil, true
	}
	if depth >= 16 {
		return nil, false
	}
	var ops []templateOperation
	for _, n := range root.Nodes {
		*budget--
		if *budget < 0 {
			return nil, false
		}
		var op templateOperation
		switch x := n.(type) {
		case *parse.TextNode:
			op = templateOperation{kind: 't', text: string(x.Text)}
		case *parse.ActionNode:
			field, ok := templatePipe(x.Pipe)
			if !ok {
				return nil, false
			}
			op = templateOperation{kind: '.', text: field}
		case *parse.IfNode:
			field, ok := templatePipe(x.Pipe)
			if !ok || field != "" {
				return nil, false
			}
			yes, yesOK := templateOperations(x.List, depth+1, budget)
			no, noOK := templateOperations(x.ElseList, depth+1, budget)
			if !yesOK || !noOK {
				return nil, false
			}
			op = templateOperation{kind: 'i', yes: yes, no: no}
		case *parse.RangeNode:
			field, ok := templatePipe(x.Pipe)
			if !ok || field != "" {
				return nil, false
			}
			yes, yesOK := templateOperations(x.List, depth+1, budget)
			no, noOK := templateOperations(x.ElseList, depth+1, budget)
			if !yesOK || !noOK {
				return nil, false
			}
			op = templateOperation{kind: 'r', yes: yes, no: no}
		default:
			return nil, false
		}
		ops = append(ops, op)
	}
	return ops, true
}

type templateDataKind byte

const (
	templateString templateDataKind = 's'
	templateInt    templateDataKind = 'i'
	templateBool   templateDataKind = 'b'
	templateSlice  templateDataKind = 'l'
	templateRecord templateDataKind = 'r'
	templateMap    templateDataKind = 'm'
)

type templateShape struct {
	kind   templateDataKind
	fields *types.Struct
}

func validTemplateUse(ops []templateOperation, shape templateShape) bool {
	for _, op := range ops {
		switch op.kind {
		case '.':
			if op.text == "" {
				if shape.kind == templateRecord || shape.kind == templateMap {
					return false // do not guess default host record/map formatting
				}
			} else if shape.kind == templateRecord {
				ok := false
				for i := 0; i < shape.fields.NumFields(); i++ {
					if field := shape.fields.Field(i); field.Exported() && field.Name() == op.text {
						ok = true
					}
				}
				if !ok {
					return false
				}
			} else if shape.kind != templateMap {
				return false
			}
		case 'i':
			if !validTemplateUse(op.yes, shape) || !validTemplateUse(op.no, shape) {
				return false
			}
		case 'r':
			if shape.kind != templateSlice ||
				!validTemplateUse(op.yes, templateShape{kind: templateString}) ||
				!validTemplateUse(op.no, shape) {
				return false
			}
		}
	}
	return true
}

func templateRustOps(ops []templateOperation) string {
	var b strings.Builder
	b.WriteString("&[")
	for _, op := range ops {
		switch op.kind {
		case 't':
			fmt.Fprintf(&b, "tpl::Op::Text(%s),", rustByteLiteral(op.text))
		case '.':
			if op.text == "" {
				b.WriteString("tpl::Op::Dot,")
			} else {
				fmt.Fprintf(&b, "tpl::Op::Field(%s),", rustByteLiteral(op.text))
			}
		case 'i', 'r':
			tag := "If"
			if op.kind == 'r' {
				tag = "Range"
			}
			fmt.Fprintf(&b, "tpl::Op::%s(%s,%s),", tag, templateRustOps(op.yes), templateRustOps(op.no))
		}
	}
	b.WriteString("]")
	return b.String()
}

type templateHandle struct {
	label string
	id    int
	ops   []templateOperation
}

type templateData struct {
	shape templateShape
	src   string
}

type nativeTemplateLowerer struct {
	p       *Package
	handles map[*types.Var]*templateHandle
	factory map[*types.Var]bool
	locals  map[*types.Var]templateData
	nplans  int
	renders int
	b       strings.Builder
}

func templateCall(x ast.Expr) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	return n
}

func templateLocal(p *Package, x ast.Expr, def bool) *types.Var {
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

func templateType(t types.Type) bool {
	pt, _ := types.Unalias(t).(*types.Pointer)
	if pt == nil {
		return false
	}
	n, _ := types.Unalias(pt.Elem()).(*types.Named)
	return n != nil && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == templatePkg &&
		n.Obj() == n.Obj().Pkg().Scope().Lookup("Template")
}

func templateMethod(p *Package, call *ast.CallExpr, name string, arity int) (ast.Expr, bool) {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != arity {
		return nil, false
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, false
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || m.Obj().Name() != name || m.Obj().Pkg() == nil ||
		m.Obj().Pkg().Path() != templatePkg || !templateType(m.Recv()) {
		return nil, false
	}
	return s.X, true
}

func templateStringConstant(p *Package, x ast.Expr) (string, bool) {
	t := p.Info.Types[ast.Unparen(x)]
	if t.Value == nil || t.Value.Kind() != constant.String ||
		!types.Identical(types.Default(types.Unalias(t.Type)), types.Typ[types.String]) {
		return "", false
	}
	s := constant.StringVal(t.Value)
	return s, len(s) <= 4096
}

func (l *nativeTemplateLowerer) data(x ast.Expr) (templateData, bool) {
	x = ast.Unparen(x)
	if local, ok := l.locals[templateLocal(l.p, x, false)]; ok {
		local.src += ".clone()"
		return local, true
	}
	t := l.p.Info.Types[x]
	if t.Value != nil {
		if s, ok := templateStringConstant(l.p, x); ok {
			return templateData{templateShape{kind: templateString}, "tpl::Value::String((" + rustByteLiteral(s) + ").to_vec())"}, true
		}
		switch b := types.Default(types.Unalias(t.Type)).(type) {
		case *types.Basic:
			switch {
			case b.Kind() == types.Bool && t.Value.Kind() == constant.Bool:
				return templateData{templateShape{kind: templateBool}, fmt.Sprintf("tpl::Value::Bool(%t)", constant.BoolVal(t.Value))}, true
			case b.Info()&types.IsInteger != 0 && b.Info()&types.IsUnsigned == 0 && t.Value.Kind() == constant.Int:
				i, ok := constant.Int64Val(t.Value)
				return templateData{templateShape{kind: templateInt}, fmt.Sprintf("tpl::Value::Int(%di64)", i)}, ok
			}
		}
	}
	if add, ok := x.(*ast.BinaryExpr); ok && add.Op == token.ADD &&
		types.Identical(types.Default(types.Unalias(t.Type)), types.Typ[types.String]) {
		a, aOK := l.data(add.X)
		b, bOK := l.data(add.Y)
		if aOK && bOK && a.shape.kind == templateString && b.shape.kind == templateString {
			return templateData{templateShape{kind: templateString}, "tpl::concat(" + a.src + "," + b.src + ")"}, true
		}
	}
	list, _ := x.(*ast.CompositeLit)
	if list == nil || len(list.Elts) > 64 {
		return templateData{}, false
	}
	stringType := types.Typ[types.String]
	var parts []string
	switch typ := types.Unalias(t.Type).(type) {
	case *types.Slice:
		if !types.Identical(typ.Elem(), stringType) {
			return templateData{}, false
		}
		for _, element := range list.Elts {
			s, ok := templateStringConstant(l.p, element)
			if !ok {
				return templateData{}, false // keyed sparse slices intentionally outside
			}
			parts = append(parts, "("+rustByteLiteral(s)+").to_vec()")
		}
		return templateData{templateShape{kind: templateSlice}, "tpl::Value::List(vec![" + strings.Join(parts, ",") + "])"}, true
	case *types.Map:
		if !types.Identical(typ.Key(), stringType) || !types.Identical(typ.Elem(), stringType) {
			return templateData{}, false
		}
		for _, element := range list.Elts {
			kv, _ := element.(*ast.KeyValueExpr)
			if kv == nil {
				return templateData{}, false
			}
			k, a := templateStringConstant(l.p, kv.Key)
			s, b := templateStringConstant(l.p, kv.Value)
			if !a || !b {
				return templateData{}, false
			}
			parts = append(parts, "("+rustByteLiteral(k)+",("+rustByteLiteral(s)+").to_vec())")
		}
		return templateData{templateShape{kind: templateMap}, "tpl::Value::Fields(false,vec![" + strings.Join(parts, ",") + "])"}, true
	case *types.Struct:
		if typ.NumFields() > 64 {
			return templateData{}, false
		}
		values := map[*types.Var]string{}
		for i, element := range list.Elts {
			var field *types.Var
			if kv, keyed := element.(*ast.KeyValueExpr); keyed {
				field = templateLocal(l.p, kv.Key, false)
				element = kv.Value
			} else if i < typ.NumFields() {
				field = typ.Field(i)
			}
			s, ok := templateStringConstant(l.p, element)
			if field == nil || !ok {
				return templateData{}, false
			}
			values[field] = s
		}
		for i := 0; i < typ.NumFields(); i++ {
			f := typ.Field(i)
			if f.Embedded() || !f.Exported() || !types.Identical(f.Type(), stringType) {
				return templateData{}, false
			}
			parts = append(parts, "("+rustByteLiteral(f.Name())+",("+rustByteLiteral(values[f])+").to_vec())")
		}
		return templateData{templateShape{kind: templateRecord, fields: typ}, "tpl::Value::Fields(true,vec![" + strings.Join(parts, ",") + "])"}, true
	}
	return templateData{}, false
}

func (l *nativeTemplateLowerer) parsed(h *templateHandle, source string) bool {
	if h == nil || l.nplans >= 64 {
		return false
	}
	top := parse.New(h.label)
	all := map[string]*parse.Tree{}
	_, err := top.Parse(source, "", "", all)
	if err != nil || len(all) != 1 || all[h.label] != top || parse.IsEmptyTree(top.Root) {
		return false // parse error, a replacement root, or the whitespace/no-redefinition rule
	}
	budget := 128
	ops, ok := templateOperations(top.Root, 0, &budget)
	if !ok {
		return false
	}
	h.ops, h.id = ops, l.nplans
	l.nplans++
	fmt.Fprintf(&l.b, "const _G_TEMPLATE_%d: &[tpl::Op] = %s;\n", h.id, templateRustOps(ops))
	return true
}

func (l *nativeTemplateLowerer) newUnparsed(call *ast.CallExpr) *templateHandle {
	if call == nil || len(call.Args) != 1 || !terminalStockFunction(l.p, call, templatePkg, "New") {
		return nil
	}
	label, ok := templateStringConstant(l.p, call.Args[0])
	if !ok || len(label) == 0 || len(label) > 128 {
		return nil
	}
	return &templateHandle{label: label, id: -1}
}

func (l *nativeTemplateLowerer) parseCall(call *ast.CallExpr) (*templateHandle, string, bool) {
	x, ok := templateMethod(l.p, call, "Parse", 1)
	if !ok {
		return nil, "", false
	}
	h := l.handles[templateLocal(l.p, x, false)]
	if h == nil {
		h = l.newUnparsed(templateCall(x))
	}
	s, ok := templateStringConstant(l.p, call.Args[0])
	return h, s, h != nil && ok
}

func (l *nativeTemplateLowerer) parsedMust(call *ast.CallExpr) (*templateHandle, bool) {
	if call == nil || len(call.Args) != 1 || !terminalStockFunction(l.p, call, templatePkg, "Must") {
		return nil, false
	}
	h, s, ok := l.parseCall(templateCall(call.Args[0]))
	return h, ok && l.parsed(h, s)
}

func (l *nativeTemplateLowerer) checkParseError(st ast.Stmt, v *types.Var) bool {
	guard, _ := st.(*ast.IfStmt)
	if v == nil || !goError(v.Type()) || guard == nil || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return false
	}
	test, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.NEQ || templateLocal(l.p, test.X, false) != v {
		return false
	}
	id, _ := ast.Unparen(test.Y).(*ast.Ident)
	if id == nil || l.p.Info.Uses[id] != types.Universe.Lookup("nil") {
		return false
	}
	s, _ := guard.Body.List[0].(*ast.ExprStmt)
	if s == nil {
		return false
	}
	call := templateCall(s.X)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || templateLocal(l.p, call.Args[0], false) != v {
		return false
	}
	p, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return p != nil && l.p.Info.Uses[p] == types.Universe.Lookup("panic")
}

// A factory must be exactly an uncaptured local two-string forwarding
// constructor; its actual object is selected, never a particular source name.
func (l *nativeTemplateLowerer) closedFactory(x ast.Expr) bool {
	fn, _ := ast.Unparen(x).(*ast.FuncLit)
	if fn == nil || len(fn.Body.List) != 1 || fn.Type.Params.NumFields() != 2 {
		return false
	}
	var params []*types.Var
	for _, group := range fn.Type.Params.List {
		for _, id := range group.Names {
			v := templateLocal(l.p, id, true)
			if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) {
				return false
			}
			params = append(params, v)
		}
	}
	ret, _ := fn.Body.List[0].(*ast.ReturnStmt)
	if len(params) != 2 || ret == nil || len(ret.Results) != 1 {
		return false
	}
	must := templateCall(ret.Results[0])
	if must == nil || len(must.Args) != 1 || !terminalStockFunction(l.p, must, templatePkg, "Must") {
		return false
	}
	parseCall := templateCall(must.Args[0])
	receiver, ok := templateMethod(l.p, parseCall, "Parse", 1)
	if !ok || templateLocal(l.p, parseCall.Args[0], false) != params[1] {
		return false
	}
	newCall := templateCall(receiver)
	return newCall != nil && len(newCall.Args) == 1 && terminalStockFunction(l.p, newCall, templatePkg, "New") &&
		templateLocal(l.p, newCall.Args[0], false) == params[0]
}

func (l *nativeTemplateLowerer) construct(call *ast.CallExpr) *templateHandle {
	if call == nil {
		return nil
	}
	if h := l.newUnparsed(call); h != nil {
		return h
	}
	if h, ok := l.parsedMust(call); ok {
		return h
	}
	if !l.factory[templateLocal(l.p, call.Fun, false)] || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	label, a := templateStringConstant(l.p, call.Args[0])
	source, b := templateStringConstant(l.p, call.Args[1])
	if !a || !b || len(label) == 0 || len(label) > 128 {
		return nil
	}
	h := &templateHandle{label: label, id: -1}
	if !l.parsed(h, source) {
		return nil
	}
	return h
}

func (l *nativeTemplateLowerer) lower(st []ast.Stmt) bool {
	if len(st) == 0 || len(st) > 128 {
		return false
	}
	for i := 0; i < len(st); i++ {
		switch x := st[i].(type) {
		case *ast.EmptyStmt:
		case *ast.AssignStmt:
			if len(x.Rhs) != 1 {
				return false
			}
			if x.Tok == token.DEFINE && len(x.Lhs) == 2 {
				call := templateCall(x.Rhs[0])
				h, text, ok := l.parseCall(call)
				if !ok || templateLocal(l.p, x.Lhs[0], false) == nil ||
					l.handles[templateLocal(l.p, x.Lhs[0], false)] != h || !l.parsed(h, text) {
					return false
				}
				id, _ := x.Lhs[1].(*ast.Ident)
				if id == nil {
					return false
				}
				if id.Name != "_" {
					if i+1 == len(st) || !l.checkParseError(st[i+1], templateLocal(l.p, id, true)) {
						return false
					}
					i++
				}
				continue
			}
			if len(x.Lhs) != 1 || x.Tok != token.DEFINE && x.Tok != token.ASSIGN {
				return false
			}
			v := templateLocal(l.p, x.Lhs[0], x.Tok == token.DEFINE)
			if v == nil {
				return false
			}
			if x.Tok == token.DEFINE {
				if l.closedFactory(x.Rhs[0]) {
					l.factory[v] = true
				} else if templateType(v.Type()) {
					h := l.construct(templateCall(x.Rhs[0]))
					if h == nil {
						return false
					}
					l.handles[v] = h
				} else {
					data, ok := l.data(x.Rhs[0])
					if !ok {
						return false
					}
					slot := fmt.Sprintf("_g_data_%d", len(l.locals))
					fmt.Fprintf(&l.b, "let mut %s = %s;\n", slot, data.src)
					l.locals[v] = templateData{data.shape, slot}
				}
			} else if h := l.handles[v]; h != nil {
				next, ok := l.parsedMust(templateCall(x.Rhs[0]))
				if !ok || next != h {
					return false
				}
			} else if local, ok := l.locals[v]; ok {
				data, ok := l.data(x.Rhs[0])
				if !ok || data.shape.kind != local.shape.kind ||
					data.shape.kind == templateRecord && !types.Identical(data.shape.fields, local.shape.fields) {
					return false
				}
				fmt.Fprintf(&l.b, "%s = %s;\n", local.src, data.src)
			} else {
				return false
			}
		case *ast.ExprStmt:
			call := templateCall(x.X)
			recv, ok := templateMethod(l.p, call, "Execute", 2)
			if !ok {
				return false
			}
			h := l.handles[templateLocal(l.p, recv, false)]
			obj, name := exactFlagQualified(l.p, call.Args[0], "os")
			io, _ := obj.(*types.Var)
			if h == nil || h.id < 0 || io == nil || name != "Stdout" {
				return false
			}
			data, ok := l.data(call.Args[1])
			if !ok || !validTemplateUse(h.ops, data.shape) {
				return false
			}
			fmt.Fprintf(&l.b, "tpl::execute(_G_TEMPLATE_%d, &(%s));\n", h.id, data.src)
			l.renders++
		default:
			return false
		}
	}
	return l.renders > 0
}

func (c *Compiler) collectNativeTextTemplates() {
	if !c.stockTextTemplate || !c.stockProcessOS || len(c.pkgs) != 1 || c.pkgs[templatePkg] != nil || c.pkgs["os"] != nil {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			return
		}
		plan := &nativeTemplatePlan{imports: map[*ast.ImportSpec]bool{}}
		for _, f := range p.Files {
			if phys := c.fs.File(f.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return
			}
			for _, comments := range f.Comments {
				for _, comment := range comments.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return
					}
				}
			}
			for _, im := range f.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." {
					return
				}
				switch binding.Imported().Path() {
				case templatePkg, "os":
					plan.imports[im] = true
				default:
					return
				}
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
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
		}
		if plan.main == nil {
			return
		}
		l := nativeTemplateLowerer{p: p, handles: map[*types.Var]*templateHandle{}, factory: map[*types.Var]bool{}, locals: map[*types.Var]templateData{}}
		l.b.WriteString("pub fn g_main() {\nuse crate::go_text_templates as tpl;\n")
		if !l.lower(plan.main.Body.List) {
			return
		}
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeTemplatesFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		l.b.WriteString("}\n")
		plan.body = l.b.String()
		c.nativeTextTemplates = plan
	}
}

func (c *Compiler) emitNativeTextTemplates(top *strings.Builder) {
	if c.nativeTextTemplates != nil {
		top.WriteString("mod go_text_templates;\n")
		c.files["src/go_text_templates.rs"] = []byte(nativeTextTemplatesRuntime)
	}
}

const nativeTextTemplatesRuntime = `
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed native stock text/template requires Linux x86_64");
use std::io::{self, Write};

#[derive(Clone)]
pub(crate) enum Value {
    String(Vec<u8>),
    Int(i64),
    Bool(bool),
    List(Vec<Vec<u8>>),
    Fields(bool, Vec<(&'static [u8], Vec<u8>)>),
}
pub(crate) enum Op {
    Text(&'static [u8]),
    Dot,
    Field(&'static [u8]),
    If(&'static [Op], &'static [Op]),
    Range(&'static [Op], &'static [Op]),
}
pub(crate) fn concat(left: Value, right: Value) -> Value {
    let (Value::String(mut a), Value::String(b)) = (left, right) else {
        unreachable!("proved Go string concatenation");
    };
    a.extend_from_slice(&b);
    Value::String(a)
}
enum Context<'a> { Root(&'a Value), String(&'a [u8]) }
impl<'a> Context<'a> {
    fn truth(&self) -> bool {
        match self {
            Self::String(s) => !s.is_empty(),
            Self::Root(Value::String(s)) => !s.is_empty(),
            Self::Root(Value::Int(i)) => *i != 0,
            Self::Root(Value::Bool(b)) => *b,
            Self::Root(Value::List(v)) => !v.is_empty(),
            Self::Root(Value::Fields(record, fs)) => *record || !fs.is_empty(),
        }
    }
    fn dot(&self, out: &mut impl Write) -> io::Result<()> {
        match self {
            Self::String(s) => out.write_all(s),
            Self::Root(Value::String(s)) => out.write_all(s),
            Self::Root(Value::Int(i)) => write!(out,"{}",i),
            Self::Root(Value::Bool(b)) => write!(out,"{}",b),
            Self::Root(Value::List(items)) => {
                out.write_all(b"[")?;
                for (i, x) in items.iter().enumerate() {
                    if i != 0 { out.write_all(b" ")?; }
                    out.write_all(x)?;
                }
                out.write_all(b"]")
            }
            _ => unreachable!("proved dot format"),
        }
    }
}
fn render(ops: &[Op], value: &Context<'_>, out: &mut impl Write) -> io::Result<()> {
    for op in ops {
        match op {
            Op::Text(text) => out.write_all(text)?,
            Op::Dot => value.dot(out)?,
            Op::Field(name) => {
                let Context::Root(Value::Fields(_, entries)) = value else {
                    unreachable!("proved field lookup")
                };
                let bytes = entries.iter().find(|(k,_)| k==name).map(|(_,b)| b.as_slice()).unwrap_or(b"<no value>");
                out.write_all(bytes)?;
            }
            Op::If(yes, no) => render(if value.truth() { yes } else { no }, value, out)?,
            Op::Range(yes, no) => {
                let Context::Root(Value::List(items)) = value else {
                    unreachable!("proved string slice range")
                };
                if items.is_empty() {
                    render(no, value, out)?;
                } else {
                    for item in items {
                        render(yes, &Context::String(item.as_slice()), out)?;
                    }
                }
            }
        }
    }
    Ok(())
}
pub(crate) fn execute(ops: &[Op], data: &Value) {
    let mut out = io::stdout().lock();
    let _ = render(ops, &Context::Root(data), &mut out);
    let _ = out.flush();
}
`
