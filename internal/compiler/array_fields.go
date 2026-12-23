package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func hasArrayFields(t types.Type) bool {
	if t == nil {
		return false
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < s.NumFields(); i++ {
		if _, ok := s.Field(i).Type().(*types.Array); ok {
			return true
		}
	}
	return false
}

// Explicit Go returns assign to existing named results after evaluating the
// return operands. Constructing a fresh Rust result instead loses any slices
// already pointing at those fixed-array fields. Direct self-return is a
// no-op on that slot and still copies the record as an outgoing Go value.
func (e Emitter) checkNamedArrayReturns(body *ast.BlockStmt, results *types.Tuple) {
	var arraySlots []int
	for i := 0; i < results.Len(); i++ {
		v := results.At(i)
		if v.Name() != "" && v.Name() != "_" && hasArrayFields(e.actualType(v.Type())) {
			arraySlots = append(arraySlots, i)
		}
	}
	if len(arraySlots) == 0 {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// A nested closure returns to its own result slots.
			return false
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				return false
			}
			for _, i := range arraySlots {
				if len(n.Results) == results.Len() {
					id, _ := ast.Unparen(n.Results[i]).(*ast.Ident)
					if id != nil && e.p.Info.ObjectOf(id) == results.At(i) {
						continue
					}
				}
				e.reject(n, "whole-record overwrite with addressable array fields is not lowered in an explicit named-result return")
			}
		}
		return true
	})
}

// Go 1.22+ gives a record declared by a three-clause loop a new
// address at the next iteration (before Post). Until those allocations
// are modeled, refuse only slice views of the actual loop binding.
func (e Emitter) checkArrayForInitViews(n *ast.ForStmt) {
	init, ok := n.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE {
		return
	}
	owners := map[*types.Var]bool{}
	for _, lhs := range init.Lhs {
		if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
			if v, ok := e.p.Info.Defs[id].(*types.Var); ok && hasArrayFields(e.actualType(v.Type())) {
				owners[v] = true
			}
		}
	}
	if len(owners) == 0 {
		return
	}
	ast.Inspect(n, func(at ast.Node) bool {
		if x, ok := at.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		var array ast.Expr
		switch x := at.(type) {
		case *ast.SliceExpr:
			array = x.X
		case *ast.UnaryExpr:
			if x.Op == token.AND && fixedArrayPointer(e.p.Info.TypeOf(x)) != nil {
				array = x.X
			}
		}
		if array != nil {
			if s := e.arrayFieldSelector(array); s != nil {
				if id, ok := ast.Unparen(s.X).(*ast.Ident); ok {
					if v, ok := e.p.Info.ObjectOf(id).(*types.Var); ok && owners[v] {
						e.reject(at, "array field view of a for-init binding needs per-iteration storage")
					}
				}
			}
		}
		return true
	})
}

// Fixed arrays from named structs have array value semantics, but addressing
// an element or slicing the field must use the same storage as existing views.
func (e Emitter) arrayFieldSelector(x ast.Expr) *ast.SelectorExpr {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	sel := e.p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return nil
	}
	if _, ok := sel.Type().(*types.Array); !ok {
		return nil
	}
	t := sel.Recv()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := t.(*types.Named)
	if !ok || n.TypeArgs().Len() != 0 || n.Obj().Pkg() == nil || e.c.pkgs[n.Obj().Pkg().Path()] == nil {
		return nil
	}
	return s
}

type arrayFieldLocation struct {
	prepare, place string
	ptr            bool
}

func (e Emitter) arrayFieldPlace(s *ast.SelectorExpr) arrayFieldLocation {
	if p, path, ok := e.pointerPlace(s); ok {
		return arrayFieldLocation{"let _g_af_ptr = " + p + "; ", "_g_af_owner" + path, true}
	}
	if id, ok := ast.Unparen(s.X).(*ast.Ident); ok {
		if _, ok := e.p.Info.ObjectOf(id).(*types.Var); ok && e.globalVar(id) == nil {
			return arrayFieldLocation{"", e.lhs(id) + "." + name(s.Sel.Name), false}
		}
	}
	e.reject(s, "array field needs a direct local struct or named struct pointer")
	return arrayFieldLocation{}
}

func (a arrayFieldLocation) using(suffix string) string {
	body := a.place + suffix
	if a.ptr {
		return "_g_af_ptr.with(|_g_af_owner| " + body + ")"
	}
	return body
}

// The field's final nil and range checks happen after the explicitly
// staged owner, bounds and values, not as siblings of those operands.
func (e Emitter) checkArrayFieldOrder(s *ast.SelectorExpr, action string, operands ...ast.Expr) {
	e.checkSiblingTrapOrder(append([]ast.Expr{e.pointerFieldBase(s)}, operands...), "array field "+action+" mixes calls with potentially trapping operands; evaluation order is not lowered")
}

func (e Emitter) arrayFieldView(s *ast.SelectorExpr, n *ast.SliceExpr) string {
	e.checkArrayFieldOrder(s, "slice", n.Low, n.High, n.Max)
	a := e.arrayFieldPlace(s)
	out := "{ " + a.prepare
	var args []string
	for i, x := range []ast.Expr{n.Low, n.High, n.Max} {
		if x == nil {
			args = append(args, "None")
			continue
		}
		tmp := fmt.Sprintf("_g_af_bound%d", i)
		out += "let " + tmp + " = " + e.eval(x, nil) + "; "
		args = append(args, "Some(usize::try_from("+tmp+").expect(\"array slice bound out of range\"))")
	}
	// Even on a nil base, Go evaluates all supplied bounds before inspecting
	// the pointer. Release the Ptr borrow immediately after copying the header.
	return out + "let _g_af_view = " + a.using(".shared_view()") + "; _g_af_view.view(" + strings.Join(args, ", ") + ") }"
}

func (e Emitter) arrayFieldReplace(s *ast.SelectorExpr, rhs ast.Expr) string {
	e.checkArrayFieldOrder(s, "store", rhs)
	a := e.arrayFieldPlace(s)
	return "{ " + a.prepare + "let _g_af_rhs = " + e.eval(rhs, e.p.Info.TypeOf(s)) + "; " + a.using(".replace(_g_af_rhs)") + "; }\n"
}

func (e Emitter) arrayFieldIndex(s *ast.SelectorExpr, ix ast.Expr, rhs ast.Expr) string {
	action := "read"
	if rhs != nil {
		action = "store"
	}
	if rhs != nil && e.fixedFloatMatrixOwner(s) != nil {
		e.checkSiblingTrapOrder([]ast.Expr{ix, rhs}, "local array field store mixes calls with potentially trapping operands")
		if e.goOperandOrder(rhs).call {
			e.fixedFloatMatrixIndices = e.stableMatrixIndicesIn(e.fixedFloatMatrixBody, e.fixedFloatMatrixSignature)
			if !e.stableMatrixIndex(ix) {
				e.reject(ix, "fixed array field store with an effectful RHS needs a stable unaddressed local index")
			}
		}
	} else {
		e.checkArrayFieldOrder(s, action, ix, rhs)
	}
	a := e.arrayFieldPlace(s)
	out := "{ " + a.prepare + "let _g_af_index = " + e.eval(ix, nil) + "; "
	if rhs != nil {
		out += "let _g_af_item = " + e.eval(rhs, e.p.Info.TypeOf(s).(*types.Array).Elem()) + "; "
	}
	out += "let _g_af_view = " + a.using(".shared_view()") + "; "
	out += "let _g_af_index = usize::try_from(_g_af_index).expect(\"array index out of range\"); "
	if rhs != nil {
		return out + "_g_af_view.set(_g_af_index, _g_af_item); }\n"
	}
	return out + "_g_af_view.get(_g_af_index) }"
}

func (e Emitter) arrayLiteralField(x ast.Expr, t types.Type) string {
	val := e.eval(x, t)
	if _, ok := t.(*types.Array); ok {
		return "crate::go_slice::ArrayField::from_array(" + val + ")"
	}
	return val
}

const arrayFieldRuntime = `
// A struct's addressable fixed array field has one backing allocation.
// Slicing only clones its header. Go value copies use Clone or value().
#[derive(Debug)]
pub struct ArrayField<T,const N:usize>(Slice<T>);
impl<T:Clone+Default,const N:usize> Default for ArrayField<T,N> {
 fn default()->Self {Self(Slice::make(N,None))}
}
impl<T:Clone+Default,const N:usize> Clone for ArrayField<T,N> {
 fn clone(&self)->Self {Self(Slice::literal(self.0.to_vec()))}
}
impl<T:Clone+Default+PartialEq,const N:usize> PartialEq for ArrayField<T,N> {
 fn eq(&self, other:&Self)->bool {
  *self.0.store.as_ref().unwrap().borrow()==*other.0.store.as_ref().unwrap().borrow()
 }
}
impl<T:Clone+Default+Eq,const N:usize> Eq for ArrayField<T,N> {}
impl<T:Clone+Default,const N:usize> ArrayField<T,N> {
 pub fn from_array(array:[T;N])->Self {Self(Slice::literal(Vec::from(array)))}
 pub fn shared_view(&self)->Slice<T> {self.0.clone()}
 pub fn value(&self)->[T;N] {
  let store=self.0.store.as_ref().unwrap().borrow();
  std::array::from_fn(|i|store[i].clone())
 }
 pub fn replace(&self,array:[T;N]) {
  let mut store=self.0.store.as_ref().unwrap().borrow_mut();
  for (slot,val) in store.iter_mut().zip(array) {*slot=val;}
 }
}
`
