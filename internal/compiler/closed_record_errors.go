package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const closedRecordErrorFeature = "closed Errors.AsType record pointers"

func (e Emitter) exactRecordAsType(c *ast.CallExpr) *types.Named {
	if !e.c.standardErrorQueries || !e.production() || e.p.Name != "main" ||
		len(c.Args) != 1 || c.Ellipsis.IsValid() || e.c.pkgs["errors"] != nil {
		return nil
	}
	app, ok := ast.Unparen(c.Fun).(*ast.IndexExpr)
	if !ok {
		return nil
	}
	s, ok := ast.Unparen(app.X).(*ast.SelectorExpr)
	if !ok || s.Sel.Name != "AsType" {
		return nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	if !ok || pkg.Imported().Path() != "errors" {
		return nil
	}
	method, ok := e.p.Info.ObjectOf(s.Sel).(*types.Func)
	if !ok || method.Pkg() != pkg.Imported() || method != method.Pkg().Scope().Lookup("AsType") {
		return nil
	}
	instance, ok := e.p.Info.Instances[s.Sel]
	if !ok || instance.TypeArgs.Len() != 1 {
		return nil
	}
	pt, ok := types.Unalias(instance.TypeArgs.At(0)).(*types.Pointer)
	if !ok || !types.Identical(pt, e.p.Info.TypeOf(app.Index)) {
		return nil
	}
	t := e.closedValueRecord(pt.Elem())
	if t == nil || types.SizesFor("gc", "amd64").Sizeof(t) == 0 {
		return nil
	}
	sig, ok := instance.Type.(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() ||
		sig.Params().Len() != 1 || !goError(sig.Params().At(0).Type()) || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), pt) || !types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
		return nil
	}
	return t
}

// The only new dynamic record Error value has one direct pointer Error
// method. Prove its body only formats builtin scalar fields of this same
// receiver. A direct receiver field must actually be evaluated even when
// fmt does not consume the corresponding operand. Go's implicit pointer
// dereference then traps for typed nil, which fmt renders as <nil>.
// No As/Unwrap/Is/Format hooks, side effects or custom formatters.
func (e Emitter) directRecordErrorMethod(t *types.Named) *types.Func {
	pt := types.NewPointer(t)
	set := types.NewMethodSet(pt)
	if set.Len() != 1 {
		return nil
	}
	s := set.Lookup(nil, "Error")
	if s == nil || len(s.Index()) != 1 ||
		!types.Implements(pt, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	f, ok := s.Obj().(*types.Func)
	if !ok || !types.Identical(f.Type().(*types.Signature).Recv().Type(), pt) || !e.productionObject(f) {
		return nil
	}
	for _, in := range e.p.Files {
		for _, raw := range in.Decls {
			d, ok := raw.(*ast.FuncDecl)
			if !ok || e.p.Info.Defs[d.Name] != f || d.Body == nil || len(d.Body.List) != 1 {
				continue
			}
			r, ok := d.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(r.Results) != 1 {
				return nil
			}
			n, ok := ast.Unparen(r.Results[0]).(*ast.CallExpr)
			if !ok || n.Ellipsis.IsValid() || len(n.Args) == 0 {
				return nil
			}
			op := e.c.standardImportedFunc(e.p, n)
			if op == nil || op.Pkg().Path() != "fmt" || op != op.Pkg().Scope().Lookup("Sprintf") {
				return nil
			}
			v := e.p.Info.Types[n.Args[0]].Value
			if v == nil || v.Kind() != constant.String {
				return nil
			}
			readsReceiver := false
			for _, arg := range n.Args[1:] {
				if e.p.Info.Types[arg].Value != nil && closedValueScalar(e.p.Info.TypeOf(arg)) {
					continue
				}
				a, ok := ast.Unparen(arg).(*ast.SelectorExpr)
				if !ok || !closedValueScalar(e.p.Info.TypeOf(a)) {
					return nil
				}
				x, ok := ast.Unparen(a.X).(*ast.Ident)
				m := e.p.Info.Selections[a]
				if !ok || e.p.Info.ObjectOf(x) != f.Type().(*types.Signature).Recv() ||
					m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 || !m.Indirect() {
					return nil
				}
				readsReceiver = true
			}
			if !readsReceiver {
				return nil
			}
			return f
		}
	}
	return nil
}

func (c *Compiler) collectClosedRecordErrors() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			pos := c.fs.File(file.Pos())
			if pos == nil || strings.HasSuffix(pos.Name(), "_test.go") {
				continue
			}
			ast.Inspect(file, func(x ast.Node) bool {
				if _, lit := x.(*ast.FuncLit); lit {
					return false
				}
				n, ok := x.(*ast.CallExpr)
				if !ok {
					return true
				}
				t := e.exactRecordAsType(n)
				if t == nil {
					return true
				}
				if e.directRecordErrorMethod(t) == nil {
					e.reject(n, "errors.AsType requires a direct scalar-field Error method without custom hooks and with an evaluated receiver field")
				}
				if c.recordErrorCalls == nil {
					c.recordErrorCalls = make(map[*ast.CallExpr]*types.Named)
					c.recordErrorVariants = make(map[*types.Named]string)
				}
				c.recordErrorCalls[n] = t
				c.recordErrorVariants[t] = "RecordError_" + rnd(t.Obj().Pkg().Path()+"."+t.Obj().Name())
				return true
			})
		}
	}
	if len(c.recordErrorCalls) == 0 {
		return
	}
	for _, p := range c.taggedErrorPlans {
		for _, hook := range []string{"As", "Unwrap"} {
			if types.NewMethodSet(p.n).Lookup(nil, hook) != nil {
				c.bad(p.n.Obj().Pos(), "unsupported", closedRecordErrorFeature+" does not lower custom "+hook+" methods")
			}
		}
	}
}

// The cell identity helper models ordinary named record pointers only.
// Live table-row pointers store their address in another representation.
// Keep the combined graph atomic rather than comparing rows as nil cells.
func (c *Compiler) checkClosedRecordErrorGraph() {
	if !c.usesRecordTableAddress || len(c.recordErrorCalls) == 0 {
		return
	}
	first := token.NoPos
	for call := range c.recordErrorCalls {
		if at := call.Pos(); !first.IsValid() || at < first {
			first = at
		}
	}
	c.bad(first, "unsupported", "errors.AsType record-pointer graphs cannot compare live record-table pointer identities")
}

func (e Emitter) boxRecordError(x ast.Expr, want types.Type) string {
	if e.p != nil {
		if d := e.c.ordinaryVMCalls[e.p.Type]; d != nil && d.breakError != nil {
			if made := d.breakError.failureRust(e, x, want); made != "" {
				return made
			}
		}
	}
	if len(e.c.recordErrorCalls) == 0 || !goError(want) || !e.production() || e.genericName != "" {
		return ""
	}
	pt, ok := types.Unalias(e.p.Info.TypeOf(x)).(*types.Pointer)
	if !ok {
		return ""
	}
	n := e.closedValueRecord(pt.Elem())
	variant := e.c.recordErrorVariants[n]
	if variant == "" {
		return ""
	}
	return "Some(crate::go_error::Value::" + variant + "(" + e.eval(x, nil) + "))"
}

func (e Emitter) emitClosedRecordAsType(n *ast.CallExpr) string {
	t := e.c.recordErrorCalls[n]
	if t == nil {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(n, "errors.AsType record proof requires ordinary production code")
	}
	e.checkSiblingTrapOrder(n.Args, "errors.AsType argument mixes calls with potentially trapping operands")
	return "crate::go_error::as_" + e.c.recordErrorVariants[t] + "(&(" + e.eval(n.Args[0], types.Universe.Lookup("error").Type()) + "))"
}

func (c *Compiler) withClosedRecordErrors(runtime string) string {
	if len(c.recordErrorCalls) == 0 {
		return runtime
	}
	return c.withClosedRecordErrorVariants(runtime, c.recordErrorVariants)
}

func (c *Compiler) withClosedRecordErrorVariants(runtime string, records map[*types.Named]string) string {
	c.usesPtr, c.usesScalarPointerIdentity = true, true
	var variants, render, nilText, noInt, eq, functions strings.Builder
	for _, t := range closedValueNames(records) {
		name := records[t]
		e := Emitter{c: c, p: c.pkgs[t.Obj().Pkg().Path()]}
		ty := "crate::go_ptr::Ptr<" + e.object(t.Obj(), t.Obj().Name()) + ">"
		fmt.Fprintf(&variants, "\n    %s(%s),", name, ty)
		fmt.Fprintf(&render, "\n            Self::%s(p) => %s::g_Error(p.clone()),", name, e.object(t.Obj(), t.Obj().Name()))
		fmt.Fprintf(&nilText, "\n            Self::%s(p) if p.is_nil() => Str::new(b\"<nil>\"),", name)
		fmt.Fprintf(&noInt, " | Self::%s(_)", name)
		fmt.Fprintf(&eq, "\n            (Self::%s(l), Self::%s(r)) => l.same_scalar_slot(r),", name, name)
		fmt.Fprintf(&functions, "\npub(crate) fn as_%s(mut err: &GoError) -> (%s, bool) {\n", name, ty)
		functions.WriteString("    while let Some(v) = err {\n        match v {\n")
		fmt.Fprintf(&functions, "            Value::%s(p) => return (p.clone(), true),\n", name)
		if c.wrappedErrorOrder {
			functions.WriteString("            Value::Wrapped(w) => err = &w.cause,\n")
		}
		functions.WriteString("            _ => break,\n        }\n    }\n    (Default::default(), false)\n}\n")
	}
	return strings.NewReplacer(
		"Int { id: u32, value: i64 },", "Int { id: u32, value: i64 },"+variants.String(),
		"Self::Text(s) => s.as_ref().clone(),", "Self::Text(s) => s.as_ref().clone(),"+render.String(),
		"Self::Text(_)", "Self::Text(_)"+noInt.String(),
		"(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),", "(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),"+eq.String(),
		"    pub fn text(&self) -> Str {", "    pub fn fmt_text(&self) -> Str { match self {"+nilText.String()+"\n            _ => self.text(),\n        }\n    }\n    pub fn text(&self) -> Str {",
		"Some(v) => v.text(),", "Some(v) => v.fmt_text(),",
	).Replace(runtime) + functions.String()
}
