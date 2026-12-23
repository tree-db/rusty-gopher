package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (e Emitter) ptrElem(t types.Type) *types.Named {
	if e.mutableRecordEmission {
		t = e.actualType(t)
	}
	p, ok := t.(*types.Pointer)
	if !ok {
		return nil
	}
	v, _ := p.Elem().(*types.Named)
	if v == nil {
		v = e.plainRecordAlias(p.Elem())
	}
	if e.c != nil && v != nil && e.c.mutableRecordNames[v.Origin()] != nil &&
		v.TypeArgs().Len() == 1 && mutableABIType(v.TypeArgs().At(0)) != nil {
		return v
	}
	if v == nil || v.TypeParams().Len() != 0 {
		return nil
	}
	// A pointer to a named slice owns an addressable *header*. A load
	// clones the header and shares only its backing store. Rebinding the
	// pointer's target must not rewrite an earlier copy of that header.
	if e.nominalSlice(v) != nil {
		return v
	}
	if q := e.ownedLexicalRecords; q != nil && q.ptrType == v {
		return v
	}
	o := v.Obj()
	if _, ok := v.Underlying().(*types.Struct); !ok || o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || e.c.pkgs[o.Pkg().Path()] == nil {
		return nil
	}
	return v
}

func (e Emitter) plainRecordPointerIdentity(left, right types.Type) bool {
	return left != nil && right != nil && types.Identical(left, right) &&
		e.recursivePointer(left) == nil && e.nonzeroPlainRecordPointer(left)
}

// Only compiler-owned plain records with known positive Go size may use
// shared Ptr<T> slot identity here. In particular zero-size allocations
// may legally compare equal in Go and remain outside this path.
func (e Emitter) nonzeroPlainRecordPointer(t types.Type) bool {
	n := e.ptrElem(t)
	if n == nil || n.TypeParams().Len() != 0 {
		return false
	}
	st, ok := n.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 {
		return false
	}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Name() == "_" || st.Tag(i) != "" || !genericScalar(types.Unalias(f.Type())) {
			return false
		}
	}
	return true
}

// Builtin scalar objects have a nonzero Go size, including empty string
// values. Their identity can be represented by a shared owned slot. Do not
// widen the existing named receiver, pointer-field or I/O method paths.
func scalarPointerElem(t types.Type) *types.Basic {
	if t == nil {
		return nil
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil
	}
	b, _ := types.Unalias(p.Elem()).(*types.Basic)
	if b != nil && genericScalar(b) {
		return b
	}
	return nil
}

// A pointer to an unnamed []int refers to the slice header, not its
// backing array. Use the same independent slot as named slice pointers.
func intSlicePointerElem(t types.Type) *types.Slice {
	if t == nil {
		return nil
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil
	}
	b, ok := types.Unalias(p.Elem()).(*types.Slice)
	if ok && types.Identical(b.Elem(), types.Typ[types.Int]) {
		return b
	}
	return nil
}

func (e Emitter) slotPointerElem(t types.Type) types.Type {
	if a := intSlicePointerElem(t); a != nil && e.genericName == "" {
		return a
	}
	if b := scalarPointerElem(t); b != nil {
		return b
	}
	if n := e.ptrElem(t); n != nil {
		return n
	}
	return nil
}

func (e Emitter) slotVar(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || !e.slots[v] {
		return nil
	}
	return v
}

// The same typed address witness drives actual variable slots and the
// pre-emission registry of new value-receiver method call paths.
func (e Emitter) slotAddressOperand(n ast.Node) ast.Expr {
	info := e.p.Info
	switch a := n.(type) {
	case *ast.UnaryExpr:
		if a.Op == token.AND {
			if e.c != nil && e.c.nativeOriginalAppCore.consumesAddress(e, a) {
				return nil
			}
			return a.X
		}
	case *ast.CallExpr:
		if e.closedEmbeddedBuilderBorrow(a) {
			// Its owner is already materialized as the exact Builder.
			// This certified lexical borrow neither creates a generic
			// record pointer slot nor changes the call's order/effects.
			return nil
		}
		if x, ok := ast.Unparen(a.Fun).(*ast.SelectorExpr); ok {
			if sel := info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
				rs := sel.Obj().(*types.Func).Type().(*types.Signature).Recv().Type()
				if el := e.ptrElem(rs); el != nil && types.Identical(sel.Recv(), el) {
					return x.X
				}
			}
		}
	}
	return nil
}

func (e Emitter) findSlots(f *ast.FuncDecl, sig *types.Signature) map[*types.Var]bool {
	info := e.p.Info
	out := map[*types.Var]bool{}
	forbid := map[*types.Var]bool{}
	params := map[*types.Var]bool{}
	if sig.Recv() != nil {
		params[sig.Recv()] = true
	}
	for i := 0; i < sig.Params().Len(); i++ {
		params[sig.Params().At(i)] = true
	}
	for i := 0; i < sig.Results().Len(); i++ {
		forbid[sig.Results().At(i)] = true
	}
	add := func(x ast.Expr) {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return
		}
		v, ok := info.ObjectOf(id).(*types.Var)
		if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
			return
		}
		if e.slotPointerElem(types.NewPointer(v.Type())) != nil {
			out[v] = true
		}
	}
	ban := func(x ast.Expr) {
		if id, ok := x.(*ast.Ident); ok {
			if v, ok := info.Defs[id].(*types.Var); ok {
				forbid[v] = true
			}
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if v, ok := n.(*ast.ValueSpec); ok && e.discardedIntegerAddress(v) {
			return false
		}
		if operand := e.slotAddressOperand(n); operand != nil {
			add(operand)
		}
		switch a := n.(type) {
		case *ast.RangeStmt:
			if a.Tok == token.DEFINE {
				ban(a.Key)
				ban(a.Value)
			}
		case *ast.ForStmt:
			if v, ok := a.Init.(*ast.AssignStmt); ok && v.Tok == token.DEFINE {
				for _, x := range v.Lhs {
					ban(x)
				}
			}
		}
		return true
	})
	for v := range out {
		// An admitted value receiver or scalar parameter is already
		// an independent copy for this invocation. Its slot therefore
		// has the correct lifetime even when a local pointer escapes.
		valueArrayReceiver := v == sig.Recv() && hasArrayFields(v.Type())
		scalarParameter := v != sig.Recv() && scalarPointerElem(types.NewPointer(v.Type())) != nil
		if forbid[v] || (params[v] && !valueArrayReceiver && !scalarParameter) {
			e.reject(f, "address-taken loop bindings, parameters and named results are not lowered")
		}
	}
	return out
}
func (e Emitter) pointerPlace(x ast.Expr) (string, string, bool) {
	info := e.p.Info
	x = ast.Unparen(x)
	switch a := x.(type) {
	case *ast.Ident:
		if v := e.slotVar(a); v != nil {
			return e.object(v, a.Name) + ".clone()", "", true
		}
	case *ast.StarExpr:
		if e.slotPointerElem(info.TypeOf(a.X)) != nil {
			return e.eval(a.X, nil), "", true
		}
	case *ast.SelectorExpr:
		sel := info.Selections[a]
		if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
			return "", "", false
		}
		if e.ptrElem(info.TypeOf(a.X)) != nil {
			return e.eval(a.X, nil), "." + name(a.Sel.Name), true
		}
		if p, path, ok := e.pointerPlace(a.X); ok && !sel.Indirect() {
			return p, path + "." + name(a.Sel.Name), true
		}
	}
	return "", "", false
}
func (e Emitter) pointerAssign(n *ast.AssignStmt, p, path string) string {
	// The base pointer and RHS are evaluated operands. The store's final
	// nil check/indirection is not: it stays at commit, after RHS effects.
	e.checkSiblingTrapOrder([]ast.Expr{e.pointerFieldBase(n.Lhs[0]), n.Rhs[0]},
		"pointer-backed store mixes calls with potentially trapping operands")
	t := e.p.Info.TypeOf(n.Lhs[0])
	dst := "_g_ptr_place" + path
	r := "_g_ptr_rhs"
	if goFloat64(t) && n.Tok != token.ASSIGN {
		e.c.usesFloatFieldUpdate = true
		e.markFloat()
		switch n.Tok {
		case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
			r = dst + " " + strings.TrimSuffix(n.Tok.String(), "=") + " _g_ptr_rhs"
		default:
			e.reject(n, "unsupported binary64 pointer compound")
		}
		if path == "" {
			e.reject(n, "binary64 pointer compound requires a record field")
		}
		return "{ let _g_ptr_target = " + p + "; let _g_ptr_rhs = " + e.eval(n.Rhs[0], t) + "; _g_ptr_target.with_mut(|_g_ptr_place| { " + dst + " = " + r + "; }); }\n"
	}
	if code := e.emitUnsignedPointerCompound(n, p, path); code != "" {
		return code
	}
	switch n.Tok {
	case token.ASSIGN:
	case token.ADD_ASSIGN:
		if goStr(t) {
			r = "crate::go_string::Str::new(&[" + dst + ".bytes(), _g_ptr_rhs.bytes()].concat())"
		} else {
			ty := e.basic(t, n)
			if ty[0] != 'i' && ty[0] != 'u' {
				e.reject(n, "noninteger pointer compound")
			}
			r = dst + ".wrapping_add(_g_ptr_rhs)"
		}
	case token.SUB_ASSIGN, token.MUL_ASSIGN:
		ty := e.basic(t, n)
		if ty[0] != 'i' && ty[0] != 'u' {
			e.reject(n, "noninteger pointer compound")
		}
		op := "wrapping_sub"
		if n.Tok == token.MUL_ASSIGN {
			op = "wrapping_mul"
		}
		r = dst + "." + op + "(_g_ptr_rhs)"
	default:
		e.reject(n, "pointer-backed assignment operator not lowered")
	}
	if path == "" {
		dst = "*" + dst
	}
	return "{ let _g_ptr_target = " + p + "; let _g_ptr_rhs = " + e.eval(n.Rhs[0], t) + "; _g_ptr_target.with_mut(|_g_ptr_place| { " + dst + " = " + r + "; }); }\n"
}

// A helper can reach a builtin scalar slot or an unnamed []int header
// slot without a pointer in the caller's operands or signature. Preflight
// the selected typed files before emitting any function. The independent
// runtime-use flags cannot safely guard earlier functions.
func (c *Compiler) collectScalarPointerOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				if c.scalarPointerOrder {
					return false
				}
				if x, ok := node.(ast.Expr); ok &&
					(scalarPointerElem(p.Info.TypeOf(x)) != nil || intSlicePointerElem(p.Info.TypeOf(x)) != nil) {
					c.scalarPointerOrder = true
				}
				return !c.scalarPointerOrder
			})
			if c.scalarPointerOrder {
				return
			}
		}
	}
}

// A newly admitted field update can be reached through an ordinary
// scalar helper. Mark its selected graph before emitting functions, so
// operand checks do not depend on helper or package emission order.
func (c *Compiler) collectFloatFieldOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				if c.floatFieldOrder {
					return false
				}
				a, ok := node.(*ast.AssignStmt)
				if !ok || len(a.Lhs) != 1 {
					return true
				}
				switch a.Tok {
				case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
					s, ok := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
					if !ok || !goFloat64(p.Info.TypeOf(s)) {
						break
					}
					if f := p.Info.Selections[s]; f != nil && f.Kind() == types.FieldVal {
						c.floatFieldOrder = true
					}
				}
				return !c.floatFieldOrder
			})
			if c.floatFieldOrder {
				return
			}
		}
	}
}

const goPtrRuntime = `
use std::cell::RefCell;
use std::rc::Rc;
#[derive(Debug)] pub struct Ptr<T>(Option<Rc<RefCell<T>>>);
impl<T> Clone for Ptr<T>{fn clone(&self)->Self{Self(self.0.clone())}}
impl<T> Default for Ptr<T>{fn default()->Self{Self(None)}}
impl<T> Ptr<T>{
 pub fn new(value:T)->Self{Self(Some(Rc::new(RefCell::new(value))))}
 pub fn is_nil(&self)->bool{self.0.is_none()}
 pub fn with<R>(&self,f:impl FnOnce(&T)->R)->R{f(&self.0.as_ref().expect("nil Go pointer").borrow())}
 pub fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{f(&mut self.0.as_ref().expect("nil Go pointer").borrow_mut())}
}
`

const scalarPointerIdentity = `
impl<T> Ptr<T> {
 pub(crate) fn same_scalar_slot(&self, other: &Self) -> bool {
     match (&self.0, &other.0) {
         (Some(a), Some(b)) => Rc::ptr_eq(a,b),
         (None, None) => true,
         _ => false,
     }
 }
}
`
