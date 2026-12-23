package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const privateMarshalRustType = "crate::go_private_marshal::Marshal"

type privateMarshalBox struct {
	owner *types.Named
	fn    *types.Func
}

// A private single-method interface over the existing dynamic-data,
// Writer and error ABI. The only implicit boxes are real local pointer
// receivers at proved factory returns or immutable field initializers.
type privateMarshalPlan struct {
	pkg       *Package
	decl      *ast.TypeSpec
	iface     *types.Named
	method    *types.Func
	factories map[*types.Func]*ast.FuncDecl
	fields    map[*types.Var]*types.Named
	boxes     map[ast.Expr]privateMarshalBox
	calls     map[*ast.CallExpr]*ast.SelectorExpr
	receivers map[*types.Named]*types.Func
}

func privateMarshalWriter(t types.Type) bool {
	if t == nil {
		return false
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "io" ||
		n.Obj().Pkg().Scope().Lookup("Writer") != n.Obj() {
		return false
	}
	i, _ := n.Underlying().(*types.Interface)
	return i != nil && i.NumMethods() == 1
}

func privateMarshalSignature(sig *types.Signature) bool {
	return sig != nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 2 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Universe.Lookup("any").Type()) &&
		privateMarshalWriter(sig.Params().At(1).Type()) && goError(sig.Results().At(0).Type())
}

func privateMarshalDirectPtr(t types.Type, p *types.Package) *types.Named {
	if t == nil {
		return nil
	}
	v, _ := types.Unalias(t).(*types.Pointer)
	if v == nil {
		return nil
	}
	n, _ := types.Unalias(v.Elem()).(*types.Named)
	if n == nil || n.TypeParams().Len() != 0 || n.Obj().Pkg() != p ||
		n.Obj().Parent() != p.Scope() {
		return nil
	}
	if _, ok := n.Underlying().(*types.Struct); !ok {
		return nil
	}
	return n
}

func (m *privateMarshalPlan) typeIs(t types.Type) bool {
	return m != nil && t != nil && types.Identical(t, m.iface)
}

func (m *privateMarshalPlan) box(x ast.Expr) (privateMarshalBox, bool) {
	x = ast.Unparen(x)
	t := m.pkg.Info.TypeOf(x)
	owner := privateMarshalDirectPtr(t, m.pkg.Type)
	if owner == nil || !types.Implements(t, m.iface.Underlying().(*types.Interface)) {
		return privateMarshalBox{}, false
	}
	method := types.NewMethodSet(t).Lookup(m.pkg.Type, m.method.Name())
	if method == nil || len(method.Index()) != 1 {
		return privateMarshalBox{}, false
	}
	fn, _ := method.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != m.pkg.Type {
		return privateMarshalBox{}, false
	}
	sig, _ := fn.Type().(*types.Signature)
	if !privateMarshalSignature(sig) || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), t) {
		return privateMarshalBox{}, false
	}
	return privateMarshalBox{owner, fn}, true
}

func (m *privateMarshalPlan) addBox(x ast.Expr, leaf bool, methods map[*types.Func]*ast.FuncDecl) bool {
	x = ast.Unparen(x)
	b, ok := m.box(x)
	if !ok || methods[b.fn] == nil || methods[b.fn].Body == nil {
		return false
	}
	if leaf {
		for _, owner := range m.fields {
			if owner == b.owner {
				// An immutable wrapper may own a concrete leaf. No
				// wrapper-on-wrapper carrier or self-capture is proved.
				return false
			}
		}
	}
	if old, ok := m.boxes[x]; ok && old != b {
		return false
	}
	m.boxes[x], m.receivers[b.owner] = b, b.fn
	return true
}

func privateMarshalPassive(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	if info.Types[x].Value != nil {
		return true
	}
	switch v := x.(type) {
	case *ast.Ident:
		p, _ := info.Uses[v].(*types.Var)
		return p != nil
	case *ast.SelectorExpr:
		s := info.Selections[v]
		id, _ := ast.Unparen(v.X).(*ast.Ident)
		return s != nil && s.Kind() == types.FieldVal && len(s.Index()) == 1 &&
			id != nil && privateMarshalPassive(info, id)
	}
	return false
}

func (m *privateMarshalPlan) fieldReceiver(s *ast.SelectorExpr, up map[ast.Node]ast.Node) *types.Var {
	info := m.pkg.Info
	if s == nil {
		return nil
	}
	pick := info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return nil
	}
	v, _ := pick.Obj().(*types.Var)
	owner := m.fields[v]
	base, _ := ast.Unparen(s.X).(*ast.Ident)
	if owner == nil || base == nil || !types.Identical(pick.Recv(), types.NewPointer(owner)) {
		return nil
	}
	for n := up[s]; n != nil; n = up[n] {
		switch f := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			return nil
		case *ast.FuncDecl:
			method, _ := info.Defs[f.Name].(*types.Func)
			if method != nil && m.pkg.Type == method.Pkg() &&
				info.Uses[base] == method.Type().(*types.Signature).Recv() {
				return v
			}
			return nil
		}
	}
	return nil
}

func (m *privateMarshalPlan) factoryOrigin(call *ast.CallExpr) *ast.FuncDecl {
	info := m.pkg.Info
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	switch fn := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		f, _ := info.Uses[fn].(*types.Func)
		if f != nil && f.Type().(*types.Signature).Recv() == nil {
			return m.factories[f]
		}
	case *ast.SelectorExpr:
		s := info.Selections[fn]
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
			return nil
		}
		f, _ := s.Obj().(*types.Func)
		if f != nil && f.Type().(*types.Signature).Recv() != nil &&
			types.Identical(s.Recv(), f.Type().(*types.Signature).Recv().Type()) {
			return m.factories[f]
		}
	}
	return nil
}

func (m *privateMarshalPlan) addFieldLiteral(lit *ast.CompositeLit, owner *types.Named,
	methods map[*types.Func]*ast.FuncDecl, up map[ast.Node]ast.Node, keys map[*ast.Ident]bool) bool {
	addr, _ := up[fixtureOuter(lit, up)].(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return false
	}
	layout := owner.Underlying().(*types.Struct)
	seen := map[*types.Var]bool{}
	for i, item := range lit.Elts {
		val := item
		var field *types.Var
		var key *ast.Ident
		if kv, ok := item.(*ast.KeyValueExpr); ok {
			key, _ = kv.Key.(*ast.Ident)
			if key != nil {
				field, _ = m.pkg.Info.Uses[key].(*types.Var)
			}
			val = kv.Value
		} else if i < layout.NumFields() {
			field = layout.Field(i)
		}
		if field == nil || m.fields[field] != owner {
			continue
		}
		if seen[field] || !m.addBox(val, true, methods) {
			return false
		}
		seen[field] = true
		if key != nil {
			keys[key] = true
		}
	}
	for field, want := range m.fields {
		if want == owner && !seen[field] {
			return false
		}
	}
	return true
}

// Pure checked-graph stage. In particular, this does not certify the
// body of an imported encoder, ordinary Any, io.Writer, or GoError.
// Final installation must require those separately for the same loader.
func preparePrivateMarshal(p *Package) *privateMarshalPlan {
	if p == nil || p.Type == nil || p.Info == nil {
		return nil
	}
	info := p.Info
	parent := map[ast.Node]ast.Node{}
	methods := map[*types.Func]*ast.FuncDecl{}
	var target *types.Named
	var spec *ast.TypeSpec
	var method *types.Func
	for _, file := range p.Files {
		for n, up := range parentNodes(file) {
			parent[n] = up
		}
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				if fn, _ := info.Defs[f.Name].(*types.Func); fn != nil {
					methods[fn] = f
				}
				continue
			}
			g, _ := d.(*ast.GenDecl)
			if g == nil || g.Tok != token.TYPE {
				continue
			}
			for _, z := range g.Specs {
				t := z.(*ast.TypeSpec)
				if t.Name.IsExported() || t.Assign.IsValid() || t.TypeParams != nil {
					continue
				}
				if _, ok := t.Type.(*ast.InterfaceType); !ok {
					continue
				}
				obj, _ := info.Defs[t.Name].(*types.TypeName)
				if obj == nil || obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() {
					continue
				}
				n, _ := obj.Type().(*types.Named)
				if n == nil {
					continue
				}
				s, _ := n.Underlying().(*types.Interface)
				if s == nil || s.NumEmbeddeds() != 0 || s.NumExplicitMethods() != 1 ||
					!s.IsMethodSet() {
					continue
				}
				f := s.ExplicitMethod(0)
				sig, _ := f.Type().(*types.Signature)
				if f.Exported() || f.Pkg() != p.Type || !privateMarshalSignature(sig) {
					continue
				}
				if target != nil {
					return nil
				}
				target, spec, method = n, t, f
			}
		}
	}
	if target == nil {
		return nil
	}
	m := &privateMarshalPlan{pkg: p, decl: spec, iface: target, method: method,
		factories: map[*types.Func]*ast.FuncDecl{}, fields: map[*types.Var]*types.Named{},
		boxes: map[ast.Expr]privateMarshalBox{}, calls: map[*ast.CallExpr]*ast.SelectorExpr{},
		receivers: map[*types.Named]*types.Func{}}
	typeUses := map[*ast.Ident]bool{}
	recordOwners := map[*types.Named]bool{}
	nameType := func(x ast.Expr) bool {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil || info.Uses[id] != target.Obj() {
			return false
		}
		typeUses[id] = true
		return true
	}
	for fn, d := range methods {
		sig := fn.Type().(*types.Signature)
		if sig.Results().Len() != 1 || !m.typeIs(sig.Results().At(0).Type()) {
			continue
		}
		if fn.Exported() || d.Body == nil || sig.TypeParams().Len() != 0 ||
			sig.Recv() != nil && privateMarshalDirectPtr(sig.Recv().Type(), p.Type) == nil ||
			d.Type.Results == nil || len(d.Type.Results.List) != 1 ||
			len(d.Type.Results.List[0].Names) != 0 || !nameType(d.Type.Results.List[0].Type) {
			return nil
		}
		m.factories[fn] = d
		have, good := false, true
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if !good {
				return false
			}
			switch r := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				good = len(r.Results) == 1 && m.addBox(r.Results[0], false, methods)
				have = true
			}
			return good
		})
		if !have || !good {
			return nil
		}
	}
	if len(m.factories) == 0 {
		return nil
	}
	for _, f := range p.Files {
		for _, d := range f.Decls {
			g, _ := d.(*ast.GenDecl)
			if g == nil || g.Tok != token.TYPE {
				continue
			}
			for _, z := range g.Specs {
				t := z.(*ast.TypeSpec)
				st, _ := t.Type.(*ast.StructType)
				if st == nil {
					continue
				}
				obj, _ := info.Defs[t.Name].(*types.TypeName)
				for _, field := range st.Fields.List {
					if !m.typeIs(info.TypeOf(field.Type)) {
						continue
					}
					if obj == nil || obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() ||
						t.Name.IsExported() || t.Assign.IsValid() || t.TypeParams != nil ||
						len(field.Names) != 1 || field.Tag != nil || !nameType(field.Type) {
						return nil
					}
					n, _ := obj.Type().(*types.Named)
					v, _ := info.Defs[field.Names[0]].(*types.Var)
					if n == nil || v == nil || v.Exported() || v.Embedded() {
						return nil
					}
					m.fields[v], recordOwners[n] = n, true
				}
			}
		}
	}

	locals := map[*types.Var]*ast.CallExpr{}
	allowed := map[*ast.Ident]bool{}
	fieldKeys := map[*ast.Ident]bool{}
	consume := map[ast.Expr]bool{}
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.CompositeLit:
				v, _ := types.Unalias(info.TypeOf(x)).(*types.Named)
				if recordOwners[v] && !m.addFieldLiteral(x, v, methods, parent, fieldKeys) {
					return nil
				}
			case *ast.CallExpr:
				if d := m.factoryOrigin(x); d != nil {
					s, _ := parent[fixtureOuter(x, parent)].(*ast.AssignStmt)
					if s == nil || s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
						return nil
					}
					id, _ := s.Lhs[0].(*ast.Ident)
					v, _ := info.Defs[id].(*types.Var)
					if id == nil || v == nil || !m.typeIs(v.Type()) || locals[v] != nil {
						return nil
					}
					locals[v], consume[x] = x, true
				}
			}
		}
	}
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			call, _ := n.(*ast.CallExpr)
			if call == nil {
				continue
			}
			sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			choice := info.Selections[sel]
			if choice == nil || !m.typeIs(choice.Recv()) {
				continue
			}
			if choice.Kind() != types.MethodVal || len(choice.Index()) != 1 || choice.Obj() != method ||
				call.Ellipsis.IsValid() || len(call.Args) != 2 ||
				!privateMarshalPassive(info, call.Args[0]) || !privateMarshalPassive(info, call.Args[1]) ||
				!types.Identical(info.TypeOf(call.Args[0]), types.Universe.Lookup("any").Type()) ||
				!privateMarshalWriter(info.TypeOf(call.Args[1])) {
				return nil
			}
			r := ast.Unparen(sel.X)
			switch v := r.(type) {
			case *ast.Ident:
				obj, _ := info.Uses[v].(*types.Var)
				if locals[obj] == nil || !privateMarshalWithinOrdinaryOwnerCall(call, parent) {
					return nil
				}
				allowed[v] = true
			case *ast.SelectorExpr:
				if m.fieldReceiver(v, parent) == nil {
					return nil
				}
				allowed[v.Sel] = true
			default:
				return nil
			}
			m.calls[call], consume[r] = sel, true
		}
	}
	if len(m.calls) == 0 {
		return nil
	}

	// No method values, ordinary dynamic conversions, copies, stores,
	// comparisons, reflective use or obscure producer can enter the ABI.
	for id, obj := range info.Uses {
		if obj == target.Obj() && !typeUses[id] {
			return nil
		}
		if obj == method {
			s, _ := parent[id].(*ast.SelectorExpr)
			if s == nil {
				return nil
			}
			call, _ := parent[fixtureOuter(s, parent)].(*ast.CallExpr)
			if m.calls[call] != s {
				return nil
			}
		}
		if v, ok := obj.(*types.Var); ok && m.typeIs(v.Type()) && !allowed[id] && !fieldKeys[id] {
			return nil
		}
	}
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			x, expr := n.(ast.Expr)
			if !expr || !m.typeIs(info.TypeOf(x)) || info.Types[x].IsType() ||
				consume[ast.Unparen(x)] {
				continue
			}
			if id, _ := ast.Unparen(x).(*ast.Ident); id != nil && (id == spec.Name || typeUses[id] || allowed[id] ||
				fieldKeys[id] || locals[privateMarshalDef(info, id)] != nil ||
				m.fields[privateMarshalDef(info, id)] != nil) {
				continue
			}
			return nil
		}
	}
	return m
}

func privateMarshalDef(info *types.Info, id *ast.Ident) *types.Var {
	v, _ := info.Defs[id].(*types.Var)
	return v
}

func privateMarshalWithinOrdinaryOwnerCall(call ast.Node, up map[ast.Node]ast.Node) bool {
	for n := up[call]; n != nil; n = up[n] {
		switch n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			return true
		}
	}
	return false
}

// Final composition checks the current compiler's exact checked package
// and calls the source-provider ticket for every real concrete leaf. An
// ABI callback can consult a staged data/Writer/error proof, not switch
// on this feature before the application transaction has committed.
func (m *privateMarshalPlan) readyForEmission(c *Compiler,
	carriers func(*Package, *types.Named, *types.Func) bool,
	bodyReady func(*Package, *types.Named, *types.Func) bool) bool {
	if m == nil || c == nil || c.pkgs[m.pkg.ImportPath] != m.pkg ||
		c.pkgs["io"] != nil || c.stdlibCallAudit != nil ||
		carriers == nil || bodyReady == nil || !carriers(m.pkg, m.iface, m.method) {
		return false
	}
	for owner, fn := range m.receivers {
		if !bodyReady(m.pkg, owner, fn) {
			return false
		}
	}
	return true
}

func (m *privateMarshalPlan) declaration(t *ast.TypeSpec) string {
	if m == nil || m.decl != t {
		return ""
	}
	return "#[allow(non_camel_case_types)]\npub(crate) type " + name(t.Name.Name) + " = " + privateMarshalRustType + ";\n"
}

func (m *privateMarshalPlan) emitValue(e Emitter, x ast.Expr, want types.Type) string {
	if m == nil || m.pkg != e.p || !m.typeIs(want) || m.typeIs(e.p.Info.TypeOf(x)) {
		return ""
	}
	b, yes := m.boxes[ast.Unparen(x)]
	if !yes {
		e.reject(x, "private marshaler requires a checked concrete pointer producer")
	}
	receiver := b.fn.Type().(*types.Signature).Recv().Type()
	if e.ptrElem(receiver) != b.owner {
		e.reject(x, "private marshaler receiver is not the installed concrete record")
	}
	callee := e.receiverType(b.owner, x) + "::" + name(b.fn.Name())
	if v := e.flatReceiver(receiver); v != nil {
		callee = "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, b.fn.Name())
	}
	e.markStreamIO(streamWriter)
	return "{ let _g_marshal_ptr = " + e.eval(x, nil) + "; " + privateMarshalRustType +
		"::from_fn(move |_g_marshal_value, _g_marshal_writer| " + callee +
		"(_g_marshal_ptr.clone(), _g_marshal_value, _g_marshal_writer)) }"
}

func (m *privateMarshalPlan) emitCall(e Emitter, n *ast.CallExpr) string {
	if m == nil || m.pkg != e.p {
		return ""
	}
	sel := m.calls[n]
	if sel == nil {
		return ""
	}
	sig := m.method.Type().(*types.Signature)
	e.checkSiblingTrapOrder(append([]ast.Expr{sel.X}, n.Args...), "private marshaler operands mix a call with a trap")
	e.markStreamIO(streamWriter)
	var out strings.Builder
	out.WriteString("{ let _g_marshal = " + e.eval(sel.X, nil) + "; ")
	for i, x := range n.Args {
		out.WriteString("let _g_marshal_arg" + strconv.Itoa(i) + " = " + e.eval(x, sig.Params().At(i).Type()) + "; ")
	}
	return out.String() + "_g_marshal.call(_g_marshal_arg0, _g_marshal_arg1) }"
}

// The caller emitting this module already installed the matching ordinary
// ScalarAny and Writer ABI. The concrete method still translates, runs
// and returns its own actual tagged status.
const privateMarshalRuntime = `
use crate::go_closed_any::ScalarAny;
use crate::go_io::{GError, Writer};
use std::rc::Rc;

#[derive(Clone, Default)]
pub struct Marshal(Option<Rc<dyn Fn(ScalarAny, Writer) -> GError>>);

impl Marshal {
    pub(crate) fn from_fn(f: impl Fn(ScalarAny, Writer) -> GError + 'static) -> Self {
        Self(Some(Rc::new(f)))
    }

    pub(crate) fn call(&self, value: ScalarAny, out: Writer) -> GError {
        self.0.as_ref().expect("nil Go marshaler interface")(value, out)
    }
}
`
