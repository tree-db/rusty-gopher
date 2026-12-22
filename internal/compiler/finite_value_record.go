package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A closed value record uses the same two concrete ABI types as the
// mutable-record path, but has ordinary Go value receivers. Register
// only after every declared method and every supported factory is known.
type finiteValueRecord struct {
	payload int
	flag    int
	bodies  map[*types.Func]finiteValueBody
}

type finiteValueOp uint8

const (
	fvrSet finiteValueOp = iota + 1
	fvrZero
	fvrCheck
	fvrFromPtr
	fvrPayload
	fvrFlag
	fvrPair
	fvrFallback
	fvrPtr
	fvrText
)

type finiteValueBody struct {
	op     finiteValueOp
	factor *types.Func
	text   string
}

func valueRecordReturn(s ast.Stmt, count int) []ast.Expr {
	if r, ok := s.(*ast.ReturnStmt); ok && len(r.Results) == count {
		return r.Results
	}
	return nil
}

func valueRecordBranch(fd *ast.FuncDecl) (ast.Expr, ast.Expr, ast.Expr) {
	if len(fd.Body.List) != 2 {
		return nil, nil, nil
	}
	branch, ok := fd.Body.List[0].(*ast.IfStmt)
	if !ok || branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 {
		return nil, nil, nil
	}
	a, b := valueRecordReturn(branch.Body.List[0], 1), valueRecordReturn(fd.Body.List[1], 1)
	if a == nil || b == nil {
		return nil, nil, nil
	}
	return branch.Cond, a[0], b[0]
}

func valueRecordVar(p *Package, x ast.Expr, v *types.Var) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && p.Info.Uses[id] == v
}

func valueRecordNil(p *Package, x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = p.Info.Uses[id].(*types.Nil)
	return ok
}

func valueRecordCompareNil(p *Package, x ast.Expr, op token.Token, v *types.Var) bool {
	b, ok := ast.Unparen(x).(*ast.BinaryExpr)
	return ok && b.Op == op && valueRecordVar(p, b.X, v) && valueRecordNil(p, b.Y)
}

func valueRecordScalarPointer(t types.Type, formal *types.TypeParam) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	return ok && types.Identical(p.Elem(), formal)
}

func discoverFiniteValueRecord(p *Package, d *ast.TypeSpec) *mutableRecordPlan {
	if d.Assign.IsValid() || !ast.IsExported(d.Name.Name) {
		return nil
	}
	o, ok := p.Info.Defs[d.Name].(*types.TypeName)
	if !ok || o.Pkg() != p.Type || o.Parent() != o.Pkg().Scope() || o.IsAlias() {
		return nil
	}
	n, ok := o.Type().(*types.Named)
	if !ok || n.TypeParams().Len() != 1 || n.NumMethods() == 0 || !unconstrainedParam(n.TypeParams().At(0)) {
		return nil
	}
	r, ok := n.Underlying().(*types.Struct)
	if !ok || r.NumFields() != 2 {
		return nil
	}
	v := &finiteValueRecord{payload: -1, flag: -1, bodies: map[*types.Func]finiteValueBody{}}
	for i := range r.NumFields() {
		f := r.Field(i)
		if r.Tag(i) != "" || f.Embedded() || f.Exported() || f.Name() == "_" {
			return nil
		}
		switch {
		case types.Identical(f.Type(), n.TypeParams().At(0)):
			v.payload = i
		case types.Identical(f.Type(), types.Typ[types.Bool]):
			v.flag = i
		default:
			return nil
		}
	}
	if v.payload < 0 || v.flag < 0 {
		return nil
	}
	return &mutableRecordPlan{origin: n, node: d, value: v, methods: map[*types.Func]*ast.FuncDecl{},
		ctors: map[*types.Func]*ast.FuncDecl{}}
}

func (m *mutableRecordPlan) valueRecordFactoryFormal(f *types.Func) *types.TypeParam {
	s := f.Type().(*types.Signature)
	if !f.Exported() || s.Recv() != nil || s.TypeParams().Len() != 1 || s.Variadic() ||
		s.Results().Len() != 1 || s.Results().At(0).Name() != "" {
		return nil
	}
	t := s.TypeParams().At(0)
	if k, ptr := m.isInstance(s.Results().At(0).Type(), t); k && !ptr && unconstrainedParam(t) {
		return t
	}
	return nil
}

func (m *mutableRecordPlan) valueRecordLiteral(p *Package, x ast.Expr, t *types.TypeParam) *ast.CompositeLit {
	c, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	if k, ptr := m.isInstance(p.Info.TypeOf(c), t); !k || ptr {
		return nil
	}
	return c
}

func (m *mutableRecordPlan) valueRecordZero(p *Package, x ast.Expr, t *types.TypeParam) bool {
	c := m.valueRecordLiteral(p, x, t)
	return c != nil && len(c.Elts) == 0
}

func (m *mutableRecordPlan) valueRecordSet(p *Package, x ast.Expr, t *types.TypeParam, v *types.Var) bool {
	c := m.valueRecordLiteral(p, x, t)
	if c == nil || len(c.Elts) != 2 {
		return false
	}
	r := p.Info.TypeOf(c).Underlying().(*types.Struct)
	var payload, flag bool
	for _, x := range c.Elts {
		k, ok := x.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		id, ok := k.Key.(*ast.Ident)
		if !ok {
			return false
		}
		// Keyed field Uses is the field of the typed instantiated record,
		// not an identifier matched by a textual name.
		switch p.Info.Uses[id] {
		case r.Field(m.value.payload):
			if payload || !valueRecordVar(p, k.Value, v) {
				return false
			}
			payload = true
		case r.Field(m.value.flag):
			val := p.Info.Types[k.Value].Value
			if flag || val == nil || val.Kind() != constant.Bool || !constant.BoolVal(val) {
				return false
			}
			flag = true
		default:
			return false
		}
	}
	return payload && flag
}

func (m *mutableRecordPlan) valueRecordSetCall(p *Package, x ast.Expr, t *types.TypeParam, isArg func(ast.Expr) bool) *types.Func {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || c.Ellipsis.IsValid() || len(c.Args) != 1 || !isArg(c.Args[0]) {
		return nil
	}
	id := genericCallee(c.Fun)
	if id == nil {
		return nil
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	if f == nil || m.value.bodies[f.Origin()].op != fvrSet {
		return nil
	}
	ins, ok := p.Info.Instances[id]
	if !ok || ins.TypeArgs.Len() != 1 || !types.Identical(ins.TypeArgs.At(0), t) {
		return nil
	}
	return f.Origin()
}

func (m *mutableRecordPlan) valueRecordField(p *Package, x ast.Expr, recv *types.Var, index int) bool {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || !valueRecordVar(p, s.X, recv) {
		return false
	}
	b := p.Info.Selections[s]
	return b != nil && b.Kind() == types.FieldVal && !b.Indirect() && len(b.Index()) == 1 &&
		b.Index()[0] == index && types.Identical(b.Recv(), recv.Type())
}

func valueRecordStockFmt(p *Package, x ast.Expr, name string, args int) *ast.CallExpr {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || c.Ellipsis.IsValid() || len(c.Args) != args {
		return nil
	}
	s, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || p.Info.Selections[s] != nil {
		return nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	q, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || q.Imported().Path() != "fmt" {
		return nil
	}
	if fn, ok := p.Info.Uses[s.Sel].(*types.Func); ok && q.Imported().Scope().Lookup(name) == fn {
		return c
	}
	return nil
}

func (m *mutableRecordPlan) planValueRecordMethod(p *Package, f *types.Func, fd *ast.FuncDecl) finiteValueBody {
	s := f.Type().(*types.Signature)
	recv, rp := s.Recv(), s.RecvTypeParams()
	if recv == nil || rp.Len() != 1 || s.Variadic() || s.TypeParams().Len() != 0 {
		return finiteValueBody{}
	}
	t := rp.At(0)
	if same, ptr := m.isInstance(recv.Type(), t); !same || ptr || !unconstrainedParam(t) {
		return finiteValueBody{}
	}
	out := s.Results()
	for i := range out.Len() {
		if out.At(i).Name() != "" {
			return finiteValueBody{}
		}
	}
	is := func(x ast.Expr, field int) bool { return m.valueRecordField(p, x, recv, field) }
	if len(fd.Body.List) == 1 && s.Params().Len() == 0 {
		// An identical return expression can implicitly box a Go value
		// into an interface. Specialize only the declared concrete ABI.
		boolean := types.Typ[types.Bool]
		switch ret := valueRecordReturn(fd.Body.List[0], out.Len()); {
		case len(ret) == 2 && types.Identical(out.At(0).Type(), t) &&
			types.Identical(out.At(1).Type(), boolean) && is(ret[0], m.value.payload) && is(ret[1], m.value.flag):
			return finiteValueBody{op: fvrPair}
		case len(ret) == 1 && types.Identical(out.At(0).Type(), t) && is(ret[0], m.value.payload):
			return finiteValueBody{op: fvrPayload}
		case len(ret) == 1 && types.Identical(out.At(0).Type(), boolean) && is(ret[0], m.value.flag):
			return finiteValueBody{op: fvrFlag}
		}
	}
	cond, yes, no := valueRecordBranch(fd)
	if cond == nil || out.Len() != 1 || !is(cond, m.value.flag) {
		return finiteValueBody{}
	}
	switch s.Params().Len() {
	case 1:
		v := s.Params().At(0)
		if types.Identical(out.At(0).Type(), recv.Type()) && types.Identical(v.Type(), t) && valueRecordVar(p, yes, recv) {
			if factory := m.valueRecordSetCall(p, no, t, func(x ast.Expr) bool { return valueRecordVar(p, x, v) }); factory != nil {
				return finiteValueBody{op: fvrFallback, factor: factory}
			}
		}
	case 0:
		if adr, ok := ast.Unparen(yes).(*ast.UnaryExpr); ok && adr.Op == token.AND &&
			valueRecordScalarPointer(out.At(0).Type(), t) && is(adr.X, m.value.payload) && valueRecordNil(p, no) {
			return finiteValueBody{op: fvrPtr}
		}
		if !types.Identical(out.At(0).Type(), types.Typ[types.String]) {
			break
		}
		present := valueRecordStockFmt(p, yes, "Sprint", 1)
		missing := valueRecordStockFmt(p, no, "Sprintf", 2)
		if present == nil || missing == nil || !is(present.Args[0], m.value.payload) || !is(missing.Args[1], m.value.payload) {
			break
		}
		val := p.Info.Types[missing.Args[0]].Value
		if val == nil || val.Kind() != constant.String {
			break
		}
		s := constant.StringVal(val)
		if strings.Count(s, "%") == 1 && strings.Contains(s, "%T") {
			return finiteValueBody{op: fvrText, text: s}
		}
	}
	return finiteValueBody{}
}

// Each accepted method is a complete finite typed operation; no user code
// or unsupported method can be dropped just because the selected test
// happens not to call it. Other generic declarations go through old checks.
func closeFiniteValueRecord(p *Package, m *mutableRecordPlan, decls []*ast.FuncDecl) bool {
	wait := map[*types.Func]*ast.FuncDecl{}
	for _, fd := range decls {
		f, ok := p.Info.Defs[fd.Name].(*types.Func)
		if !ok || fd.Body == nil {
			continue
		}
		s := f.Type().(*types.Signature)
		if r := s.Recv(); r != nil {
			if n, _ := mutableNamedRecord(r.Type()); n != nil && n.Origin() == m.origin {
				m.methods[f.Origin()] = fd
			}
			continue
		}
		t := m.valueRecordFactoryFormal(f)
		if t == nil {
			continue
		}
		if len(fd.Body.List) != 1 {
			wait[f.Origin()] = fd
			continue
		}
		ret := valueRecordReturn(fd.Body.List[0], 1)
		if ret == nil {
			return false
		}
		op := finiteValueOp(0)
		if s.Params().Len() == 0 && m.valueRecordZero(p, ret[0], t) {
			op = fvrZero
		} else if s.Params().Len() == 1 && types.Identical(s.Params().At(0).Type(), t) &&
			m.valueRecordSet(p, ret[0], t, s.Params().At(0)) {
			op = fvrSet
		}
		if op == 0 {
			return false
		}
		m.ctors[f.Origin()], m.value.bodies[f.Origin()] = fd, finiteValueBody{op: op}
	}
	if len(m.ctors) == 0 || len(m.methods) != m.origin.NumMethods() {
		return false
	}
	for f, fd := range wait {
		s, t := f.Type().(*types.Signature), m.valueRecordFactoryFormal(f)
		cond, yes, no := valueRecordBranch(fd)
		if cond == nil {
			return false
		}
		var result finiteValueBody
		if s.Params().Len() == 2 && types.Identical(s.Params().At(0).Type(), t) && goError(s.Params().At(1).Type()) &&
			valueRecordCompareNil(p, cond, token.EQL, s.Params().At(1)) && m.valueRecordZero(p, no, t) {
			v := s.Params().At(0)
			result = finiteValueBody{op: fvrCheck,
				factor: m.valueRecordSetCall(p, yes, t, func(x ast.Expr) bool { return valueRecordVar(p, x, v) })}
		} else if s.Params().Len() == 1 && valueRecordScalarPointer(s.Params().At(0).Type(), t) &&
			valueRecordCompareNil(p, cond, token.EQL, s.Params().At(0)) && m.valueRecordZero(p, yes, t) {
			v := s.Params().At(0)
			result = finiteValueBody{op: fvrFromPtr, factor: m.valueRecordSetCall(p, no, t, func(x ast.Expr) bool {
				s, ok := ast.Unparen(x).(*ast.StarExpr)
				return ok && valueRecordVar(p, s.X, v)
			})}
		}
		if result.factor == nil {
			return false
		}
		m.ctors[f], m.value.bodies[f] = fd, result
	}
	for i := range m.origin.NumMethods() {
		f := m.origin.Method(i).Origin()
		fd := m.methods[f]
		if fd == nil {
			return false
		}
		body := m.planValueRecordMethod(p, f, fd)
		if body.op == 0 {
			return false
		}
		m.value.bodies[f] = body
	}
	return true
}

// Specialize only the checked closed shape. These operations are translations
// of the already resolved original bodies. In particular, taking a receiver
// field's address allocates an independent scalar slot; it never borrows a
// field in the caller's record.
func (e Emitter) finiteValueFunctionRust(f *ast.FuncDecl, m *mutableRecordPlan, arg *types.Basic) (string, string) {
	fn := e.p.Info.Defs[f.Name].(*types.Func)
	q := m.value.bodies[fn.Origin()]
	instance, err := types.Instantiate(e.c.genericContext, m.origin, []types.Type{arg}, true)
	if err != nil {
		e.reject(f, "finite value-record instance: "+err.Error())
	}
	host, scalar := e.valueType(instance, f), e.valueType(arg, f)
	r := m.origin.Underlying().(*types.Struct)
	payload, flag := name(r.Field(m.value.payload).Name()), name(r.Field(m.value.flag).Name())
	ctor := func(value string) string {
		c := q.factor
		return "crate::" + packageName(c.Pkg().Path()) + "::" + mutableCtorSymbol(name(c.Name()), arg) + "(" + value + ")"
	}
	ptr := func() string { return e.valueType(types.NewPointer(arg), f) }
	symbol := name(f.Name.Name)
	factory := fn.Type().(*types.Signature).Recv() == nil
	export, args, result, body := "", "_g_value: Self", "", ""
	if factory {
		symbol = mutableCtorSymbol(symbol, arg)
		export = symbol
		result = host
		args = ""
	}
	switch q.op {
	case fvrZero:
		body = "Default::default()"
	case fvrSet:
		args = "_g_payload: " + scalar
		body = host + " { " + payload + ": _g_payload, " + flag + ": true }"
	case fvrCheck:
		args = "_g_payload: " + scalar + ", _g_error: " + e.valueType(types.Universe.Lookup("error").Type(), f)
		body = "if _g_error.is_none() { " + ctor("_g_payload") + " } else { Default::default() }"
	case fvrFromPtr:
		args = "_g_input: " + ptr()
		body = "if _g_input.is_nil() { Default::default() } else { " +
			ctor("_g_input.with(|_g_ref| (*_g_ref).clone())") + " }"
	case fvrPayload:
		result, body = scalar, "_g_value."+payload
	case fvrFlag:
		result, body = "bool", "_g_value."+flag
	case fvrPair:
		result, body = "("+scalar+", bool)", "(_g_value."+payload+", _g_value."+flag+")"
	case fvrFallback:
		args += ", _g_payload: " + scalar
		result, body = "Self", "if _g_value."+flag+" { _g_value } else { "+ctor("_g_payload")+" }"
	case fvrPtr:
		result = ptr()
		body = "if _g_value." + flag + " { <" + result + ">::new(_g_value." + payload + ") } else { Default::default() }"
	case fvrText:
		result = e.valueType(types.Typ[types.String], f)
		text := "_g_value." + payload
		if arg.Kind() == types.Int {
			// Builtin Go int is i64 here. Its ordinary Display is the same
			// signed decimal as fmt.Sprint, without requesting a strconv adapter.
			text = "crate::go_string::display(" + text + ")"
		}
		missing := strings.Replace(q.text, "%T", arg.Name(), 1)
		body = "if _g_value." + flag + " { " + text + " } else { crate::go_string::Str::new(" + rustByteLiteral(missing) + ") }"
	default:
		e.reject(f, "missing checked finite value-record body")
	}
	prefix := "pub "
	if !f.Name.IsExported() {
		prefix = "pub(crate) "
	}
	code := fmt.Sprintf("%sfn %s(%s) -> %s { %s }\n", prefix, symbol, args, result, body)
	if !factory {
		code = "impl " + host + " {\n" + code + "}\n"
	}
	return code, export
}

func (c *Compiler) collectFiniteValueRecords() {
	// Preserve the legacy finite ABI scope independently of the
	// mutable-slice profile. No instance is certified by test declarations.
	if c.rustLayout != nil || c.officialRundir {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if c.testOnly[k] {
			continue
		}
		var plans []*mutableRecordPlan
		var production []*ast.File
		for _, file := range p.Files {
			if physical := c.fs.File(file.Pos()); physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			production = append(production, file)
			for _, d := range file.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.TYPE {
					continue
				}
				for _, raw := range g.Specs {
					node := raw.(*ast.TypeSpec)
					if node.TypeParams != nil {
						if m := discoverFiniteValueRecord(p, node); m != nil {
							plans = append(plans, m)
						}
					}
				}
			}
		}
		if len(plans) == 0 {
			continue
		}
		var funcs []*ast.FuncDecl
		for _, file := range production {
			for _, d := range file.Decls {
				if f, ok := d.(*ast.FuncDecl); ok {
					funcs = append(funcs, f)
				}
			}
		}
		for _, m := range plans {
			if !closeFiniteValueRecord(p, m, funcs) {
				continue
			}
			if c.pkgs["fmt"] != nil {
				substituted := false
				for _, q := range m.value.bodies {
					substituted = substituted || q.op == fvrText
				}
				if substituted {
					continue
				}
			}
			c.mutableRecordNodes[m.node] = m
			c.mutableRecordNames[m.origin] = m
			for _, fd := range m.methods {
				c.mutableRecordMethods[fd] = m
			}
			for fn := range m.ctors {
				c.mutableRecordCtors[fn] = m
			}
			c.mutableRecordOrder = true
		}
	}
}
