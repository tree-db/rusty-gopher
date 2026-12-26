package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

type taggedErrorPlan struct {
	stringValue bool
	byteValue   bool
	n           *types.Named
	id          uint32
	name        string
	render      string
	testOnly    bool
}

func (p *taggedErrorPlan) constructor() string {
	if p.stringValue {
		return "new_str"
	}
	if p.byteValue {
		return "new_byte"
	}
	return "new_int"
}
func (p *taggedErrorPlan) extraction() string {
	if p.stringValue {
		return "as_str"
	}
	if p.byteValue {
		return "as_byte"
	}
	return "as_int"
}
func directStringErrorText(p *Package, x ast.Expr, recv *types.Var) bool {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 || c.Ellipsis.IsValid() || !p.Info.Types[c.Fun].IsType() || !types.Identical(p.Info.TypeOf(c), types.Typ[types.String]) {
		return false
	}
	id, ok := ast.Unparen(c.Args[0]).(*ast.Ident)
	return ok && p.Info.ObjectOf(id) == recv
}

func (c *Compiler) hasTaggedErrors() bool { return len(c.taggedErrors) != 0 }
func (c *Compiler) usesErrorValues() bool {
	return c.hasTaggedErrors() || c.wrappedErrorOrder || c.base64Error != nil || len(c.recordErrorCalls) != 0 || len(c.jsonV1StdinImports) != 0 || c.borrowedProcessIO != nil
}

func intErrorReceiver(p *Package, x ast.Expr, recv *types.Var) bool {
	x = ast.Unparen(x)
	if b := p.Info.Types[x]; b.Value != nil {
		return types.Identical(b.Type, types.Typ[types.Int64])
	}
	if id, ok := x.(*ast.Ident); ok {
		return p.Info.ObjectOf(id) == recv
	}
	if v, ok := x.(*ast.CallExpr); ok &&
		p.Info.Types[v.Fun].IsType() && len(v.Args) == 1 &&
		types.Identical(p.Info.TypeOf(v), types.Typ[types.Int64]) {
		return intErrorReceiver(p, v.Args[0], recv)
	}
	return false
}

func totalErrorText(c *Compiler, p *Package, x ast.Expr, recv *types.Var) bool {
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		return true
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		return n.Op == token.ADD && totalErrorText(c, p, n.X, recv) && totalErrorText(c, p, n.Y, recv)
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() || len(n.Args) != 2 {
			return false
		}
		sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok {
			return false
		}
		pkg, ok := p.Info.Uses[id].(*types.PkgName)
		if !ok || pkg.Imported().Path() != "strconv" || c.pkgs["strconv"] != nil {
			return false
		}
		f, ok := p.Info.Uses[sel.Sel].(*types.Func)
		base := p.Info.Types[n.Args[1]].Value
		return ok && f.Pkg() == pkg.Imported() && f.Name() == "FormatInt" &&
			base != nil && base.ExactString() == "10" && intErrorReceiver(p, n.Args[0], recv)
	}
	return false
}

// Only named scalar value types whose direct Error method is total string
// formatting over the receiver. This covers codecs' offset and byte errors, without
// inventing panic-recovery behavior for arbitrary Stringer/error methods.
// Select the ABI before emitting any file, including files used by tests.
func (c *Compiler) collectTaggedErrors() {
	var plans []*taggedErrorPlan
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, dec := range f.Decls {
				d, ok := dec.(*ast.FuncDecl)
				if !ok || d.Recv == nil || d.Name.Name != "Error" || d.Body == nil || len(d.Body.List) != 1 {
					continue
				}
				fn := p.Info.Defs[d.Name].(*types.Func)
				sig := fn.Type().(*types.Signature)
				recv := sig.Recv()
				n := e.nominalScalar(recv.Type())
				if n == nil {
					continue
				}
				boundedSuffix := c.wallCalendarUTCProfile && types.Identical(n.Underlying(), types.Typ[types.Int])
				if !boundedSuffix && !types.Identical(n.Underlying(), types.Typ[types.Int64]) &&
					!types.Identical(n.Underlying(), types.Typ[types.String]) && !types.Identical(n.Underlying(), types.Typ[types.Byte]) {
					continue
				}
				iface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
				if !types.Implements(n, iface) {
					continue
				}
				ret, ok := d.Body.List[0].(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					continue
				}
				isString := types.Identical(n.Underlying(), types.Typ[types.String])
				isByte := types.Identical(n.Underlying(), types.Typ[types.Byte])
				if isString && !directStringErrorText(p, ret.Results[0], recv) ||
					isByte && (n.NumMethods() != 1 || !totalByteErrorText(c, p, ret.Results[0], recv)) ||
					boundedSuffix && !closedSuffixErrorText(p, d, n, recv, ret.Results[0]) ||
					!boundedSuffix && !isString && !isByte && !totalErrorText(c, p, ret.Results[0], recv) {
					continue
				}
				file := c.fs.File(f.Pos()).Name()
				plans = append(plans, &taggedErrorPlan{
					stringValue: isString, byteValue: isByte, n: n, name: n.Obj().Pkg().Path() + "." + n.Obj().Name(),
					render:   "crate::" + packageName(path) + "::" + flatMethodName(n, "Error"),
					testOnly: c.testOnly[path] || strings.HasSuffix(file, "_test.go"),
				})
			}
		}
	}
	if hex := c.hexDecodeString; hex != nil {
		plans = append(plans, &taggedErrorPlan{
			byteValue: true, n: hex.invalid, name: "encoding/hex.InvalidByteError",
			render: "crate::go_hex_decode::invalid_byte_text",
		})
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].name < plans[j].name })
	c.taggedErrorPlans = plans
	c.taggedErrors = make(map[*types.Named]*taggedErrorPlan)
	for i, p := range plans {
		p.id = uint32(i)
		c.taggedErrors[p.n] = p
		c.taggedByteErrorOrder = c.taggedByteErrorOrder || p.byteValue
	}
}

func (e Emitter) taggedErrorPlan(t types.Type) *taggedErrorPlan {
	n, _ := types.Unalias(t).(*types.Named)
	return e.c.taggedErrors[n]
}

// A range assignment consumes an already-staged iteration value. Keep its
// source representation until the original ordered assignment to each target.
func (e Emitter) rangeAssignmentRHS(dest ast.Expr, from types.Type, rhs string) string {
	from = e.actualType(from)
	want := e.actualType(e.p.Info.TypeOf(dest))
	if e.ordinaryAnyType(want) {
		id, ok := dest.(*ast.Ident)
		if !ok {
			e.reject(dest, "ordinary closed any range assignment requires a predeclared local identifier")
			return ""
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() || e.slotVar(id) != nil {
			e.reject(dest, "ordinary closed any range assignment requires a predeclared local identifier")
			return ""
		}
		if e.ordinaryAnyType(from) {
			return rhs
		}
		if from != nil {
			if tag := recursiveAnyScalarTag(types.Default(from)); tag != "" {
				return ordinaryAnyRustType + "::" + tag + "(" + rhs + ")"
			}
		}
		e.reject(dest, "ordinary closed any range assignment requires an exact supported builtin scalar")
		return ""
	}
	if !goError(want) || goError(from) {
		return rhs
	}
	if plan := e.taggedErrorPlan(from); plan != nil {
		return fmt.Sprintf("crate::go_error::%s(%d, %s)", plan.constructor(), plan.id, rhs)
	}
	e.reject(dest, "range assignment from unsupported concrete value to Go error")
	return ""
}

func (e Emitter) taggedBoxPlan(value ast.Expr, want types.Type) *taggedErrorPlan {
	if !goError(e.actualType(want)) {
		return nil
	}
	return e.taggedErrorPlan(e.p.Info.TypeOf(value))
}

func (e Emitter) taggedAssertionPlan(assertion *ast.TypeAssertExpr) *taggedErrorPlan {
	if assertion.Type == nil || !goError(e.p.Info.TypeOf(assertion.X)) {
		return nil
	}
	return e.taggedErrorPlan(e.p.Info.TypeOf(assertion.Type))
}

// In a tuple the order-sensitive operation may be inside another
// expression. Follow evaluated syntax and the same typed conversions as
// emission, without treating an unrelated error or a folded expression as
// a newly introduced operation.
func (e Emitter) taggedTupleOperand(x ast.Expr, want types.Type) bool {
	if e.taggedBoxPlan(x, want) != nil {
		return true
	}
	info := e.p.Info
	found := false
	ast.Inspect(x, func(node ast.Node) bool {
		if found {
			return false
		}
		if expr, ok := node.(ast.Expr); ok && info.Types[expr].Value != nil {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			if n.Op == token.LAND || n.Op == token.LOR {
				if v := info.Types[n.X].Value; v != nil && v.Kind() == constant.Bool &&
					constant.BoolVal(v) == (n.Op == token.LOR) {
					return false // the other operand will not execute
				}
			}
		case *ast.TypeAssertExpr:
			found = e.taggedAssertionPlan(n) != nil
		case *ast.CallExpr:
			if info.Types[n.Fun].IsType() {
				if len(n.Args) == 1 {
					found = e.taggedBoxPlan(n.Args[0], info.TypeOf(n)) != nil
				}
			} else if t := info.TypeOf(n.Fun); t != nil {
				if sig, ok := t.Underlying().(*types.Signature); ok && !sig.Variadic() &&
					len(n.Args) == sig.Params().Len() {
					for i, a := range n.Args {
						if e.taggedBoxPlan(a, sig.Params().At(i).Type()) != nil {
							found = true
							break
						}
					}
				}
			}
		}
		return !found
	})
	return found
}

func (e Emitter) errorType() string {
	if e.c.usesErrorValues() {
		return "crate::go_error::GoError"
	}
	return rustError
}

func (e Emitter) newTextError(value string) string {
	if e.c.usesErrorValues() {
		return "crate::go_error::new_text(" + value + ")"
	}
	return "Some(std::rc::Rc::new(" + value + "))"
}

func (e Emitter) errorByteView(value string) string {
	if len(e.c.recordErrorCalls) != 0 {
		return value + ".fmt_text().bytes()"
	}
	if e.c.usesErrorValues() {
		return value + ".text().bytes()"
	}
	return value + ".bytes()"
}

func (e Emitter) errorAssertion(n *ast.TypeAssertExpr) string {
	p := e.taggedAssertionPlan(n)
	if p == nil {
		e.reject(n, "type assertions require an error and a supported named scalar error target")
	}
	e.checkSiblingTrapOrder([]ast.Expr{n.X}, "tagged error assertion mixes calls with potentially trapping operands")
	x := fmt.Sprintf("crate::go_error::%s(&(%s), %d)", p.extraction(), e.eval(n.X, nil), p.id)
	if t, ok := e.p.Info.TypeOf(n).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[n].HasOk() {
		zero := "0i64"
		if p.stringValue {
			zero = "crate::go_string::Str::default()"
		} else if p.byteValue {
			zero = "0u8"
		}
		return "match " + x + " { Some(v) => (v, true), None => (" + zero + ", false) }"
	}
	return x + ".expect(\"Go scalar error type assertion failed\")"
}

func (e Emitter) errorTypeSwitch(n *ast.TypeSwitchStmt, ret types.Type) string {
	// The prepared Break pattern is only one member of the original
	// mixed Break/Halt arm. Do not substitute it for the whole arm (or
	// infer the bound try-end and ValueError cases from it).
	if q := e.c.nativeOriginalAppCore; q != nil {
		for _, raw := range n.Body.List {
			if item, ok := raw.(*ast.CaseClause); ok && q.casePattern(e, item) != "" {
				e.reject(item, "original mixed VM error dispatch still requires the same Halt, try-end and ValueError owners")
			}
		}
	}
	var assertion *ast.TypeAssertExpr
	var bind bool
	switch x := n.Assign.(type) {
	case *ast.AssignStmt:
		if x.Tok != token.DEFINE || len(x.Rhs) != 1 || len(x.Lhs) != 1 {
			e.reject(n, "expected a direct error type switch")
		}
		assertion, _ = ast.Unparen(x.Rhs[0]).(*ast.TypeAssertExpr)
		bind = true
	case *ast.ExprStmt:
		assertion, _ = ast.Unparen(x.X).(*ast.TypeAssertExpr)
	}
	if !e.c.hasTaggedErrors() || assertion == nil || assertion.Type != nil || !goError(e.p.Info.TypeOf(assertion.X)) {
		e.reject(n, "type switches require the supported Go scalar error subset")
	}
	label := fmt.Sprintf("'go_error_switch_%d", n.Pos())
	child := e
	child.loopExit = "break " + label
	var b strings.Builder
	b.WriteString(label + ": {\n")
	if n.Init != nil {
		b.WriteString(e.stmt(n.Init, ret))
	}
	e.checkSiblingTrapOrder([]ast.Expr{assertion.X}, "tagged error type switch mixes calls with potentially trapping operands")
	b.WriteString("let _g_switch_err = " + e.eval(assertion.X, nil) + ";\n")
	emitBody := func(c *ast.CaseClause, value string) {
		if bind {
			v, ok := e.p.Info.Implicits[c].(*types.Var)
			if !ok {
				e.reject(c, "missing type-switch binding")
			}
			fmt.Fprintf(&b, "let mut %s = %s;\n", e.object(v, v.Name()), value)
		}
		b.WriteString(child.seq(c.Body, ret))
		b.WriteString("break " + label + ";\n}\n")
	}
	var fallback *ast.CaseClause
	for _, raw := range n.Body.List {
		item := raw.(*ast.CaseClause)
		if len(item.List) == 0 {
			fallback = item
			continue
		}
		if len(item.List) != 1 {
			e.reject(item, "scalar error switch supports one exact type per case")
		}
		t := item.List[0]
		if e.nilLiteral(t) {
			b.WriteString("if _g_switch_err.is_none() {\n")
			emitBody(item, "_g_switch_err.clone()")
		} else if plan := e.taggedErrorPlan(e.p.Info.TypeOf(t)); plan != nil {
			fmt.Fprintf(&b, "if let Some(_g_error_int) = crate::go_error::%s(&_g_switch_err, %d) {\n", plan.extraction(), plan.id)
			emitBody(item, "_g_error_int")
		} else {
			e.reject(t, "scalar error switch requires a supported named scalar error type")
		}
	}
	if fallback != nil {
		b.WriteString("{\n")
		emitBody(fallback, "_g_switch_err.clone()")
	}
	b.WriteString("}\n")
	return b.String()
}

func (c *Compiler) emitTaggedErrorRuntime(top *strings.Builder) {
	if !c.usesErrorValues() {
		return
	}
	top.WriteString("pub mod go_error;\n")
	var method, tags strings.Builder
	method.WriteString("fn render(id: u32, value: i64) -> Str {\nmatch id {\n")
	tags.WriteString("fn type_tag(id: u32) -> &'static str {\nmatch id {\n")
	hasString, hasByte := false, false
	for _, p := range c.taggedErrorPlans {
		hasString = hasString || p.stringValue
		hasByte = hasByte || p.byteValue
		if p.testOnly {
			tags.WriteString("#[cfg(test)] ")
		}
		if !p.stringValue {
			if p.testOnly {
				method.WriteString("#[cfg(test)] ")
			}
			arg := "value"
			if p.byteValue {
				arg = "value as u8"
			}
			fmt.Fprintf(&method, "%d => %s(%s),\n", p.id, p.render, arg)
		}
		fmt.Fprintf(&tags, "%d => %s,\n", p.id, quote(p.name))
	}
	const tail = "_ => unreachable!(\"unknown Go error tag\"),\n}\n}\n"
	method.WriteString(tail)
	tags.WriteString(tail)
	rt := taggedErrorRuntime
	if hasString {
		rt = strings.NewReplacer(
			"Int { id: u32, value: i64 },", "Int { id: u32, value: i64 },\n    NamedStr { id: u32, value: Str },",
			"Self::Text(s) => s.as_ref().clone(),", "Self::Text(s) => s.as_ref().clone(),\n            Self::NamedStr {value,..} => value.clone(),",
			"Self::Text(_) => None,", "Self::Text(_) | Self::NamedStr {..} => None,",
			"(Self::Int {id:l, value:x}, Self::Int {id:r, value:y}) => l == r && x == y,",
			"(Self::Int {id:l, value:x}, Self::Int {id:r, value:y}) => l == r && x == y,\n            (Self::NamedStr {id:l, value:x}, Self::NamedStr {id:r, value:y}) => l == r && x == y,",
		).Replace(rt) + taggedStringErrorRuntime
	}
	if hasByte {
		rt += taggedByteErrorRuntime
	}
	if c.wrappedErrorOrder {
		rt = withWrappedErrorRuntime(rt)
	}
	if q := c.nativeOriginalAppCore; q != nil {
		if !q.installed(c) {
			fail("unsupported", "missing original app tagged error owner")
		}
		rt = q.errorRuntime(c, rt)
	} else {
		rt = c.withClosedRecordErrors(rt)
	}
	rt = c.jsonV1LiveErrorRuntime(rt)
	if c.usesNativeObservedAtoi {
		rt = nativeAtoiTaggedRuntime(rt)
	}
	var vmBreak *nativeVMLabeledBreakRuntime
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Type == nil {
			continue
		}
		packet := c.ordinaryVMCalls[p.Type]
		if packet == nil || packet.breakError == nil || !packet.breakError.active(c) {
			continue
		}
		if vmBreak != nil {
			c.bad(packet.breakError.source.factoryAt.Pos(), "unsupported", "multiple retained VM Break error owners")
			return
		}
		vmBreak = packet.breakError
	}
	if vmBreak != nil {
		var ok bool
		rt, ok = vmBreak.taggedRuntime(rt)
		if !ok {
			c.bad(vmBreak.source.factoryAt.Pos(), "unsupported", "retained VM Break error runtime no longer matches the tagged error layout")
			return
		}
	}
	if q:=c.nativeOriginalAppCore; q!=nil && q.tryErrors!=nil {
		r:=q.tryErrors
		if vmBreak!=r.cells.br {
			c.bad(r.source.switchAt.Pos(),"unsupported","original mixed error runtime requires its same retained Break owner")
			return
		}
		var ok bool
		rt,ok=r.runtimeText(c,rt)
		if !ok {
			c.bad(r.source.switchAt.Pos(),"unsupported","original mixed error runtime no longer matches its canonical tagged pointers")
			return
		}
	}
	c.files["src/go_error.rs"] = []byte(rt + method.String() + tags.String())
}

func (c *Compiler) taggedIORuntime(base []byte) []byte {
	if !c.usesErrorValues() {
		return base
	}
	f := strings.NewReplacer(
		"pub type GError = Option<Rc<Str>>;", "pub type GError = crate::go_error::GoError;",
		"Some(e.clone())", "Some(crate::go_error::Value::Text(e.clone()))",
		"err.as_ref().is_some_and(|err| EOF.with(|e| Rc::ptr_eq(e, err)))",
		"matches!(err, Some(crate::go_error::Value::Text(text)) if EOF.with(|e| Rc::ptr_eq(e, text)))",
	)
	rt := f.Replace(string(base))
	for _, name := range [...]string{
		"bytes.Reader.ReadAt: negative offset",
		"strings.Reader.ReadAt: negative offset",
		"bytes.Reader.Seek: invalid whence",
		"bytes.Reader.Seek: negative position",
		"strings.Reader.Seek: invalid whence",
		"strings.Reader.Seek: negative position",
	} {
		s := "Str::new(b" + quote(name) + ")"
		rt = strings.ReplaceAll(rt, "Some(Rc::new("+s+"))", "crate::go_error::new_text("+s+")")
	}
	return []byte(rt)
}

const taggedErrorRuntime = `use crate::go_string::Str;
use std::rc::Rc;

// Text errors keep allocation identity. A named int64 error keeps the
// original dynamic type and payload inline, with no heap allocation or
// evaluation of Error() during construction, copying, or comparison.
#[derive(Clone, Debug)]
pub enum Value {
    Text(Rc<Str>),
    Int { id: u32, value: i64 },
}
pub type GoError = Option<Value>;

impl Value {
    pub fn text(&self) -> Str {
        match self {
            Self::Text(s) => s.as_ref().clone(),
            Self::Int {id, value} => render(*id, *value),
        }
    }

    pub fn int_payload(&self) -> Option<(&'static str, i64)> {
        match self {
            Self::Int {id, value} => Some((type_tag(*id), *value)),
            Self::Text(_) => None,
        }
    }

    pub fn same(&self, other: &Self) -> bool {
        match (self, other) {
            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),
            (Self::Int {id:l, value:x}, Self::Int {id:r, value:y}) => l == r && x == y,
            _ => false,
        }
    }
}

pub fn new_text(value: Str) -> GoError {
    Some(Value::Text(Rc::new(value)))
}

pub(crate) fn new_int(id: u32, value: i64) -> GoError {
    Some(Value::Int {id, value})
}

pub fn error_text(err: &GoError) -> Str {
    match err {
        Some(v) => v.text(),
        None => Str::new(b"<nil>"),
    }
}

pub fn error_eq(left: &GoError, right: &GoError) -> bool {
    match (left, right) {
        (None, None) => true,
        (Some(l), Some(r)) => l.same(r),
        _ => false,
    }
}

pub(crate) fn as_int(err: &GoError, tag: u32) -> Option<i64> {
    match err {
        Some(Value::Int {id, value}) if *id == tag => Some(*value),
        _ => None,
    }
}
`

const taggedStringErrorRuntime = `
pub(crate) fn new_str(id:u32, value:Str)->GoError {
    Some(Value::NamedStr{id,value})
}
pub(crate) fn as_str(err:&GoError, tag:u32)->Option<Str>{
    match err{
        Some(Value::NamedStr{id,value}) if *id==tag => Some(value.clone()),
        _=>None,
    }
}
`
