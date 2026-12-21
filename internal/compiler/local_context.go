package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type localContextOp uint8

const (
	localContextBackground localContextOp = iota + 1
	localContextWithCancel
	localContextErr
	localContextCancel
)

type localContextPlan struct {
	context    types.Type
	cancel     types.Type
	imports    map[*ast.ImportSpec]bool
	calls      map[*ast.CallExpr]localContextOp
	bindings   map[*types.Var]bool
	cancelVars map[*types.Var]bool
	fields     map[*types.Var]bool
	holders    map[*types.TypeName]*localContextHolder
	receivers  map[*types.Var]*localContextHolder
}

type localContextHolder struct {
	context  *types.Var
	delegate *types.Var
	read     *types.Func
}

func (q *localContextPlan) kind(t types.Type) string {
	if q == nil || t == nil {
		return ""
	}
	if types.Identical(t, q.context) {
		return "Context"
	}
	if types.Identical(t, q.cancel) {
		return "Cancel"
	}
	return ""
}

func localContextParent(n ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	for n != nil {
		v, ok := parents[n].(*ast.ParenExpr)
		if !ok {
			return n
		}
		n = v
	}
	return nil
}

func localContextPosition(x ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	return parents[localContextParent(x, parents)]
}

func (c *Compiler) collectLocalContext() {
	if !c.stockSignalContext || c.pkgs["context"] != nil || len(c.pkgs) != 1 {
		return
	}
	q := &localContextPlan{
		imports: map[*ast.ImportSpec]bool{}, calls: map[*ast.CallExpr]localContextOp{},
		bindings: map[*types.Var]bool{}, cancelVars: map[*types.Var]bool{}, fields: map[*types.Var]bool{},
		holders: map[*types.TypeName]*localContextHolder{}, receivers: map[*types.Var]*localContextHolder{},
	}
	aliases := map[*types.PkgName]bool{}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, im := range f.Imports {
				if im.Path.Value != "\"context\"" && im.Path.Value != "\x60context\x60" {
					continue
				}
				if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
					return
				}
				pkg := testImportObject(p, im)
				if pkg == nil || pkg.Imported().Path() != "context" {
					return
				}
				scope := pkg.Imported().Scope()
				ct, ok := scope.Lookup("Context").(*types.TypeName)
				cc, cancel := scope.Lookup("CancelFunc").(*types.TypeName)
				if !ok || !cancel || q.context != nil && (!types.Identical(q.context, ct.Type()) ||
					!types.Identical(q.cancel, cc.Type())) {
					return
				}
				q.context, q.cancel = ct.Type(), cc.Type()
				q.imports[im], aliases[pkg] = true, true
			}
		}
	}
	if q.context == nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			if !q.discover(c, p, file, aliases) {
				return
			}
		}
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			if !q.check(c, p, file) {
				return
			}
		}
	}
	if len(q.calls) != 0 {
		c.localContext = q
	}
}

func (q *localContextPlan) discover(c *Compiler, p *Package, file *ast.File, aliases map[*types.PkgName]bool) bool {
	parents := parentNodes(file)
	info := p.Info
	ok := true
	ast.Inspect(file, func(x ast.Node) bool {
		if !ok {
			return false
		}
		switch n := x.(type) {
		case *ast.Ident:
			if pkg, _ := info.Uses[n].(*types.PkgName); !aliases[pkg] {
				return true
			}
			s, isSelector := localContextPosition(n, parents).(*ast.SelectorExpr)
			if !isSelector || ast.Unparen(s.X) != n {
				ok = false
				return false
			}
			obj := info.Uses[s.Sel]
			pkg := info.Uses[n].(*types.PkgName).Imported()
			if obj == nil || pkg.Scope().Lookup(s.Sel.Name) != obj {
				ok = false
				return false
			}
			switch s.Sel.Name {
			case "Background", "WithCancel":
				call, direct := localContextPosition(s, parents).(*ast.CallExpr)
				if !direct || ast.Unparen(call.Fun) != s || call.Ellipsis.IsValid() {
					ok = false
					return false
				}
				if s.Sel.Name == "Background" && len(call.Args) == 0 && q.kind(info.TypeOf(call)) == "Context" {
					q.calls[call] = localContextBackground
				} else if s.Sel.Name == "WithCancel" && len(call.Args) == 1 {
					t, tuple := info.TypeOf(call).(*types.Tuple)
					if !tuple || t.Len() != 2 || q.kind(t.At(0).Type()) != "Context" || q.kind(t.At(1).Type()) != "Cancel" {
						ok = false
						return false
					}
					q.calls[call] = localContextWithCancel
				} else {
					ok = false
				}
			case "Context":
				field, isField := localContextPosition(s, parents).(*ast.Field)
				if !isField || len(field.Names) != 1 || field.Tag != nil || ast.Unparen(field.Type) != s {
					ok = false
					return false
				}
				list, fieldList := parents[field].(*ast.FieldList)
				v, defined := info.Defs[field.Names[0]].(*types.Var)
				if !fieldList || !defined || q.kind(v.Type()) != "Context" {
					ok = false
					return false
				}
				switch owner := parents[list].(type) {
				case *ast.FuncType:
					d, direct := parents[owner].(*ast.FuncDecl)
					if !direct || d.Recv != nil || owner.Params != list || owner.TypeParams != nil {
						ok = false
					} else {
						q.bindings[v] = true
					}
				case *ast.StructType:
					ts, named := parents[owner].(*ast.TypeSpec)
					if !named || ts.Assign.IsValid() || ts.TypeParams != nil || !v.IsField() {
						ok = false
						break
					}
					name, local := info.Defs[ts.Name].(*types.TypeName)
					holder := q.ioHolder(c, p, name, v)
					if !local || holder == nil {
						ok = false
					} else {
						q.fields[v] = true
						q.holders[name] = holder
						q.receivers[holder.read.Type().(*types.Signature).Recv()] = holder
					}
				default:
					ok = false
				}
			default:
				ok = false
			}
		}
		return ok
	})
	if !ok {
		return false
	}
	for call, op := range q.calls {
		if op != localContextWithCancel || call.Pos() < file.Pos() || call.End() > file.End() {
			continue
		}
		b, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
		assign, direct := localContextPosition(call, parents).(*ast.AssignStmt)
		if q.calls[b] != localContextBackground || !direct || assign.Tok != token.DEFINE ||
			len(assign.Lhs) != 2 || len(assign.Rhs) != 1 || ast.Unparen(assign.Rhs[0]) != call {
			return false
		}
		ctx, cancel := workerDef(p, assign.Lhs[0]), workerDef(p, assign.Lhs[1])
		if ctx == nil || cancel == nil || q.kind(ctx.Type()) != "Context" || q.kind(cancel.Type()) != "Cancel" {
			return false
		}
		q.bindings[ctx], q.cancelVars[cancel] = true, true
	}
	return true
}

func (q *localContextPlan) expression(p *Package, x ast.Expr) bool {
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, _ := p.Info.ObjectOf(n).(*types.Var)
		return q.bindings[v]
	case *ast.CallExpr:
		return q.calls[n] == localContextBackground
	case *ast.SelectorExpr:
		m := p.Info.Selections[n]
		if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 {
			return false
		}
		v, _ := m.Obj().(*types.Var)
		return q.fields[v]
	}
	return false
}

// Existing recordHasIO suppresses Debug and equality only for owned
// stream fields. This private holder uses that path rather than claiming
// equality or other ordinary record operations for Context interfaces.
func (q *localContextPlan) ioHolder(c *Compiler, p *Package, name *types.TypeName, ctx *types.Var) *localContextHolder {
	if name == nil || name.Exported() || name.Pkg() != p.Type || name.Parent() != p.Type.Scope() ||
		ctx == nil || ctx.Exported() || !ctx.IsField() || q.kind(ctx.Type()) != "Context" {
		return nil
	}
	t, ok := name.Type().(*types.Named)
	if !ok || t.TypeParams().Len() != 0 {
		return nil
	}
	record, ok := t.Underlying().(*types.Struct)
	if !ok || record.NumFields() != 2 {
		return nil
	}
	e := Emitter{c: c, p: p}
	var reader *types.Var
	var hasContext bool
	for i := 0; i < record.NumFields(); i++ {
		f := record.Field(i)
		if f.Name() == "_" || f.Exported() || f.Embedded() || record.Tag(i) != "" {
			return nil
		}
		if f == ctx {
			hasContext = true
		} else if e.readerKind(f.Type()) == streamReader {
			reader = f
		}
	}
	if !hasContext || reader == nil {
		return nil
	}
	ptr := types.NewPointer(t)
	iface, ok := reader.Type().Underlying().(*types.Interface)
	if !ok || !types.Implements(ptr, iface) {
		return nil
	}
	m := types.NewMethodSet(ptr).Lookup(nil, "Read")
	if m == nil || len(m.Index()) != 1 {
		return nil
	}
	fn, ok := m.Obj().(*types.Func)
	if !ok || fn.Pkg() != p.Type {
		return nil
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), ptr) || s.Variadic() || s.Params().Len() != 1 ||
		!goBytes(s.Params().At(0).Type()) || s.Results().Len() != 2 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) || !goError(s.Results().At(1).Type()) {
		return nil
	}
	return &localContextHolder{context: ctx, delegate: reader, read: fn}
}

func (q *localContextPlan) holderTypeUse(p *Package, id *ast.Ident, parents map[ast.Node]ast.Node, h *localContextHolder) bool {
	switch n := localContextPosition(id, parents).(type) {
	case *ast.StarExpr:
		f, ok := localContextPosition(n, parents).(*ast.Field)
		if !ok || f.Type != n || len(f.Names) != 1 {
			return false
		}
		list, _ := parents[f].(*ast.FieldList)
		d, _ := parents[list].(*ast.FuncDecl)
		return d != nil && d.Recv == list && p.Info.Defs[d.Name] == h.read
	case *ast.CompositeLit:
		ref, ok := localContextPosition(n, parents).(*ast.UnaryExpr)
		if !ok || ref.Op != token.AND || ast.Unparen(ref.X) != n {
			return false
		}
		ret, ok := localContextPosition(ref, parents).(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 || ast.Unparen(ret.Results[0]) != ref {
			return false
		}
		body, _ := parents[ret].(*ast.BlockStmt)
		d, _ := parents[body].(*ast.FuncDecl)
		if d == nil || d.Body != body || d.Recv != nil {
			return false
		}
		fn, _ := p.Info.Defs[d.Name].(*types.Func)
		if fn == nil {
			return false
		}
		sig := fn.Type().(*types.Signature)
		return sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), h.delegate.Type())
	}
	return false
}

func (q *localContextPlan) holderReceiverUse(p *Package, id *ast.Ident, parents map[ast.Node]ast.Node, h *localContextHolder) bool {
	s, ok := localContextPosition(id, parents).(*ast.SelectorExpr)
	if !ok || ast.Unparen(s.X) != id {
		return false
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 {
		return false
	}
	switch m.Obj() {
	case h.context:
		err, ok := localContextPosition(s, parents).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		call, _ := localContextPosition(err, parents).(*ast.CallExpr)
		return q.calls[call] == localContextErr
	case h.delegate:
		read, ok := localContextPosition(s, parents).(*ast.SelectorExpr)
		if !ok || ast.Unparen(read.X) != s {
			return false
		}
		method := p.Info.Selections[read]
		call, _ := localContextPosition(read, parents).(*ast.CallExpr)
		return method != nil && method.Kind() == types.MethodVal && len(method.Index()) == 1 &&
			method.Obj().Name() == "Read" && call != nil && ast.Unparen(call.Fun) == read &&
			!call.Ellipsis.IsValid() && len(call.Args) == 1
	}
	return false
}

func (q *localContextPlan) holderLiteral(p *Package, n *ast.CompositeLit, h *localContextHolder) bool {
	if len(n.Elts) != 2 {
		return false
	}
	ctx, reader := false, false
	for _, x := range n.Elts {
		kv, ok := x.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, _ := kv.Key.(*ast.Ident)
		switch p.Info.Uses[key] {
		case h.context:
			ctx = q.expression(p, kv.Value)
		case h.delegate:
			reader = types.Identical(p.Info.TypeOf(kv.Value), h.delegate.Type())
		default:
			return false
		}
	}
	return ctx && reader
}

func (q *localContextPlan) check(c *Compiler, p *Package, file *ast.File) bool {
	parents := parentNodes(file)
	info := p.Info
	ok := true
	ast.Inspect(file, func(x ast.Node) bool {
		if !ok {
			return false
		}
		switch n := x.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			// Initial admission is synchronous, including explicit cancel.
			// Never silently assume a borrowed or deferred Context is live.
			ok = false
		case *ast.Ident:
			switch o := info.Uses[n].(type) {
			case *types.TypeName:
				if h := q.holders[o]; h != nil {
					ok = q.holderTypeUse(p, n, parents, h)
				}
			case *types.Var:
				if h := q.receivers[o]; h != nil {
					ok = q.holderReceiverUse(p, n, parents, h)
				}
			}
		case *ast.CompositeLit:
			if t, named := info.TypeOf(n).(*types.Named); named {
				if h := q.holders[t.Obj()]; h != nil {
					ok = q.holderLiteral(p, n, h)
				}
			}
		case *ast.CallExpr:
			if id, direct := ast.Unparen(n.Fun).(*ast.Ident); direct {
				if v, _ := info.Uses[id].(*types.Var); q.cancelVars[v] {
					if len(n.Args) != 0 || n.Ellipsis.IsValid() {
						ok = false
					} else {
						q.calls[n] = localContextCancel
					}
				}
			}
			if s, direct := ast.Unparen(n.Fun).(*ast.SelectorExpr); direct &&
				q.kind(info.TypeOf(s.X)) == "Context" {
				m := info.Selections[s]
				if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 ||
					m.Obj().Name() != "Err" || len(n.Args) != 0 || n.Ellipsis.IsValid() ||
					!q.expression(p, s.X) || !goError(info.TypeOf(n)) {
					ok = false
				} else {
					q.calls[n] = localContextErr
				}
			}
			if sig, call := info.TypeOf(n.Fun).(*types.Signature); call {
				for i := 0; i < sig.Params().Len(); i++ {
					if q.kind(sig.Params().At(i).Type()) == "" {
						continue
					}
					if sig.Variadic() || len(n.Args) != sig.Params().Len() || !q.expression(p, n.Args[i]) {
						ok = false
					}
				}
			}
		}
		e, expr := x.(ast.Expr)
		if !expr {
			return ok
		}
		if id, direct := e.(*ast.Ident); direct {
			if info.Defs[id] != nil {
				return ok // all admitted Context definitions were already checked
			}
			if sel, fieldName := parents[e].(*ast.SelectorExpr); fieldName && sel.Sel == id {
				return ok // the complete selector is inspected as the value
			}
			if pair, fieldName := parents[e].(*ast.KeyValueExpr); fieldName && pair.Key == id {
				return ok // the owning composite validates this field
			}
		}
		tv := info.Types[e]
		k := q.kind(tv.Type)
		if !tv.IsValue() || k == "" || localContextParent(e, parents) != e {
			return ok
		}
		if k == "Cancel" {
			id, direct := ast.Unparen(e).(*ast.Ident)
			if !direct {
				ok = false
				return false
			}
			v, _ := info.ObjectOf(id).(*types.Var)
			call, invoked := parents[e].(*ast.CallExpr)
			ok = ok && q.cancelVars[v] && invoked && ast.Unparen(call.Fun) == id &&
				len(call.Args) == 0 && !call.Ellipsis.IsValid()
			return ok
		}
		if !q.expression(p, e) {
			ok = false
			return false
		}
		switch n := parents[e].(type) {
		case *ast.CallExpr:
			if q.calls[n] == localContextWithCancel && localContextParent(n.Args[0], parents) == e {
				return ok
			}
			// Ordinary calls may receive a proved Context only in the
			// selected graph's exact Context parameter position.
			f, _ := ast.Unparen(n.Fun).(*ast.Ident)
			obj, _ := info.Uses[f].(*types.Func)
			if obj == nil || obj.Pkg() == nil || c.pkgs[obj.Pkg().Path()] == nil {
				ok = false
				break
			}
			s := obj.Type().(*types.Signature)
			known := false
			for i, a := range n.Args {
				if localContextParent(a, parents) == e && i < s.Params().Len() &&
					q.kind(s.Params().At(i).Type()) == "Context" {
					known = true
				}
			}
			ok = ok && known
		case *ast.KeyValueExpr:
			id, _ := ast.Unparen(n.Key).(*ast.Ident)
			f, _ := info.Uses[id].(*types.Var)
			ok = ok && q.fields[f] && localContextParent(n.Value, parents) == e
		case *ast.SelectorExpr:
			// Parent call is visited first and registered only after
			// direct method/value type and argument checks.
			call, _ := localContextPosition(n, parents).(*ast.CallExpr)
			ok = ok && q.calls[call] == localContextErr
		default:
			ok = false
		}
		return ok
	})
	return ok
}

func (e Emitter) localContextCall(n *ast.CallExpr) string {
	if e.c == nil {
		return ""
	}
	q := e.c.localContext
	if q == nil {
		return ""
	}
	switch q.calls[n] {
	case localContextBackground:
		return "crate::go_context::Context::background()"
	case localContextWithCancel:
		return "crate::go_context::with_cancel(" + e.eval(n.Args[0], nil) + ")"
	case localContextErr:
		if e.errorType() != rustError {
			e.reject(n, "closed local Context.Err requires the existing simple Go error representation")
		}
		s := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		return "(" + e.eval(s.X, nil) + ").err()"
	case localContextCancel:
		return "(" + e.eval(n.Fun, nil) + ").cancel()"
	}
	return ""
}

func (c *Compiler) emitLocalContext() string {
	if c.localContext == nil {
		return ""
	}
	c.files["src/go_context.rs"] = []byte(localContextRuntime)
	return "pub mod go_context;\n"
}

// These two ordinary Context variants are opaque, cloneable shared
// handles. Background cannot be canceled, and each WithCancel branch
// has its own flag; a Reader cloned before cancellation still observes it.
const localContextRuntime = `
use crate::go_string::Str;
use std::rc::Rc;
use std::sync::{Arc, atomic::{AtomicBool, Ordering}};

#[derive(Clone, Default)]
pub struct Context(State);

#[derive(Clone, Default)]
enum State {
    #[default]
    Nil,
    Background,
    Leaf(Arc<AtomicBool>),
}
#[derive(Clone)]
pub struct Cancel(Arc<AtomicBool>);

thread_local! {
    static CANCELED: Rc<Str> = Rc::new(Str::new(b"context canceled"));
}

impl Context {
    pub fn background() -> Self { Self(State::Background) }
    pub fn err(&self) -> Option<Rc<Str>> {
        match &self.0 {
            State::Background => None,
            State::Leaf(flag) if flag.load(Ordering::Acquire) => CANCELED.with(|value| Some(value.clone())),
            State::Leaf(_) => None,
            State::Nil => panic!("nil Go context interface"),
        }
    }
}

impl Cancel {
    pub fn cancel(&self) { self.0.store(true, Ordering::Release); }
}

pub fn with_cancel(parent: Context) -> (Context, Cancel) {
    let State::Background = parent.0 else { unreachable!("checked direct Background parent") };
    let shared = Arc::new(AtomicBool::new(false));
    (Context(State::Leaf(shared.clone())), Cancel(shared))
}
`
