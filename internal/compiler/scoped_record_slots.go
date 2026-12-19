package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// scopedRecordSlots selects only direct method calls on one nonescaping local
// value slot. The usual heap method and pointer API remain available. It
// reuses the existing lowering for every read/write and replaces only the
// receiver slot lifetime and cloning mechanism.
type scopedRecordSlots struct {
	decls   map[*ast.AssignStmt]*types.Var
	calls   map[*ast.CallExpr]*types.Var
	methods map[*types.Func]bool
}

func ordinaryScopedRecord(t types.Type, p *Package) *types.Named {
	rec, ok := t.(*types.Named)
	if !ok || rec.Obj().Pkg() != p.Type || rec.Obj().Parent() != p.Type.Scope() ||
		rec.Obj().Exported() || rec.TypeParams().Len() != 0 || rec.TypeArgs().Len() != 0 {
		return nil
	}
	st, ok := rec.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Embedded() || f.Name() == "_" || st.Tag(i) != "" || !directKeyedRecordField(f.Type()) {
			return nil
		}
	}
	return rec
}

func scopedRecordBodyParents(body *ast.BlockStmt) map[ast.Node]ast.Node {
	if body == nil {
		return nil
	}
	straight := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			straight = false
		case *ast.BranchStmt:
			if node.Tok == token.GOTO {
				straight = false
			}
		}
		return straight
	})
	if !straight {
		return nil
	}
	return parentNodes(body)
}

// Every use of the Go record/receiver identity must be a direct ordinary
// field or (only at the caller) a certified direct method call. Field
// values may be read, assigned, passed or returned; the approved field
// representations own their scalar or share their independent backing.
// Reject any derived address, whole-value copy, method value, conversion,
// pointer test, closure, goroutine or deferred user of the slot.
func scopedRecordUses(p *Package, body *ast.BlockStmt, up map[ast.Node]ast.Node, v *types.Var, methods map[*types.Func]bool) (map[*ast.CallExpr]*types.Func, bool) {
	calls := map[*ast.CallExpr]*types.Func{}
	count := 0
	safe := true
	ast.Inspect(body, func(node ast.Node) bool {
		if !safe {
			return false
		}
		id, ok := node.(*ast.Ident)
		if !ok || p.Info.Uses[id] != v {
			return true
		}
		count++
		base := fixtureOuter(id, up)
		sel, ok := up[base].(*ast.SelectorExpr)
		if !ok || sel.X != base {
			safe = false
			return false
		}
		s := p.Info.Selections[sel]
		if s == nil || len(s.Index()) != 1 {
			safe = false
			return false
		}
		switch s.Kind() {
		case types.FieldVal:
			for a := up[sel]; a != nil; a = up[a] {
				if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.AND {
					safe = false
					return false
				}
			}
		case types.MethodVal:
			m, _ := s.Obj().(*types.Func)
			fun := fixtureOuter(sel, up)
			call, ok := up[fun].(*ast.CallExpr)
			if !ok || call.Fun != fun || !methods[m] || !types.Identical(s.Recv(), v.Type()) {
				safe = false
				return false
			}
			calls[call] = m
		default:
			safe = false
			return false
		}
		return true
	})
	return calls, safe && count != 0
}

func directScopedRecordMethod(p *Package, f *ast.FuncDecl) *types.Func {
	if f.Recv == nil {
		return nil
	}
	m, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || m.Exported() {
		return nil
	}
	s := m.Type().(*types.Signature)
	if s.Variadic() || s.RecvTypeParams().Len() != 0 || s.TypeParams().Len() != 0 ||
		s.Results().Len() > 1 || s.Recv() == nil {
		return nil
	}
	ptr, ok := s.Recv().Type().(*types.Pointer)
	if !ok || ordinaryScopedRecord(ptr.Elem(), p) == nil {
		return nil
	}
	for _, args := range []*types.Tuple{s.Params(), s.Results()} {
		for i := 0; i < args.Len(); i++ {
			t := args.At(i).Type()
			if _, ok := t.(*types.Basic); !ok || !directKeyedRecordField(t) {
				return nil
			}
		}
	}
	up := scopedRecordBodyParents(f.Body)
	if up == nil {
		return nil
	}
	if _, ok := scopedRecordUses(p, f.Body, up, s.Recv(), nil); !ok {
		return nil
	}
	return m
}

func (out *scopedRecordSlots) plan(p *Package, f *ast.FuncDecl, methods map[*types.Func]bool) {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
		return
	}
	var up map[ast.Node]ast.Node
	for _, stmt := range f.Body.List {
		a, ok := stmt.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			continue
		}
		v, ok := p.Info.Defs[id].(*types.Var)
		if !ok {
			continue
		}
		rec := ordinaryScopedRecord(v.Type(), p)
		lit, literal := ast.Unparen(a.Rhs[0]).(*ast.CompositeLit)
		// This first path is the plain keyed record construction already
		// checked by the default-elision proof, not arbitrary addressables.
		if rec == nil || !literal || len(directKeyedRecordOmissions(p, lit, rec)) == 0 {
			continue
		}
		if up == nil {
			up = scopedRecordBodyParents(f.Body)
			if up == nil {
				return
			}
		}
		calls, ok := scopedRecordUses(p, f.Body, up, v, methods)
		if !ok || len(calls) == 0 {
			continue
		}
		out.decls[a] = v
		for call, method := range calls {
			out.calls[call] = v
			out.methods[method] = true
		}
	}
}

func (c *Compiler) collectScopedRecordSlots() {
	out := &scopedRecordSlots{
		decls: map[*ast.AssignStmt]*types.Var{}, calls: map[*ast.CallExpr]*types.Var{},
		methods: map[*types.Func]bool{},
	}
	c.scopedRecordSlots = out
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		var funcs []*ast.FuncDecl
		methods := map[*types.Func]bool{}
		for _, f := range p.Files {
			file := c.fs.File(f.Pos())
			if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
				continue
			}
			for _, decl := range f.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
					funcs = append(funcs, fn)
					if m := directScopedRecordMethod(p, fn); m != nil {
						methods[m] = true
					}
				}
			}
		}
		if len(methods) != 0 {
			for _, f := range funcs {
				out.plan(p, f, methods)
			}
		}
	}
}

func scopedRecordMethodName(m *types.Func) string {
	// Rust identifiers emitted for Go declarations cannot use this prefix.
	return "_go2rust_scoped_record_" + name(m.Name())
}

const scopedRecordSlotRuntime = `
pub(crate) struct ScopedRecordSlot<'a,T>(&'a RefCell<T>);
impl<T> Clone for ScopedRecordSlot<'_,T>{fn clone(&self)->Self{Self(self.0)}}
impl<'a,T> ScopedRecordSlot<'a,T>{
 pub(crate) fn new(place:&'a RefCell<T>)->Self{Self(place)}
 pub(crate) fn with<R>(&self,f:impl FnOnce(&T)->R)->R{f(&self.0.borrow())}
 pub(crate) fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{f(&mut self.0.borrow_mut())}
}
`
