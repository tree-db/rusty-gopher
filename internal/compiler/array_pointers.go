package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Addressable array fields already have their own stable backing. A pointer
// to one keeps its backing alive without retaining its containing record or
// copying bytes. This is deliberately not a pointer to any indexed element,
// a general pointer conversion, or an address of temporary value storage.
func fixedArrayPointer(t types.Type) *types.Array {
	if t == nil {
		return nil
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil
	}
	a, ok := types.Unalias(p.Elem()).(*types.Array)
	if !ok || a.Len() <= 0 {
		return nil
	}
	b, ok := types.Unalias(a.Elem()).(*types.Basic)
	if !ok || (b.Info()&types.IsInteger == 0 && b.Kind() != types.Bool) {
		return nil
	}
	return a
}

func (e Emitter) arrayPointerType(a *types.Array, n ast.Node) string {
	e.c.usesSlice = true
	e.c.usesArrayPtr = true
	e.c.usesArrayFields = true
	return fmt.Sprintf("crate::go_slice::ArrayPtr<%s, %d>", e.basic(a.Elem(), n), a.Len())
}

func (e Emitter) addressArrayField(at *ast.UnaryExpr, a *types.Array) string {
	field := e.arrayFieldSelector(at.X)
	if field == nil {
		e.reject(at, "array pointer address needs a direct fixed array field")
	}
	e.arrayPointerType(a, at)
	loc := e.arrayFieldPlace(field)
	return "{ " + loc.prepare + loc.using(".address()") + " }"
}

func (e Emitter) arrayPointerIndex(n *ast.IndexExpr, rhs ast.Expr) string {
	return e.arrayPointerIndexFrom(n, n.X, rhs)
}

func (e Emitter) arrayPointerIndexFrom(n *ast.IndexExpr, host, rhs ast.Expr) string {
	// Use the source operand for the evaluation-order proof even when an
	// explicit dereference has already been proved non-nil.
	e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Index, rhs}, "array pointer index mixes calls with potentially trapping operands")
	body := "{ let _g_aptr = " + e.eval(host, nil) + "; let _g_apix = " + e.eval(n.Index, nil) + "; "
	if rhs != nil {
		body += "let _g_apval = " + e.eval(rhs, e.p.Info.TypeOf(n)) + "; "
	}
	body += "let _g_apix = usize::try_from(_g_apix).expect(\"array index out of range\"); "
	if rhs != nil {
		return body + "_g_aptr.set(_g_apix, _g_apval); }\n"
	}
	return body + "_g_aptr.get(_g_apix) }"
}

// Precollect real typed methods, independent of file or package emission
// order. Merely having an array field does not activate the new call route.
func (c *Compiler) collectAddressedArrayReceivers() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				decl, ok := raw.(*ast.FuncDecl)
				if !ok || decl.Body == nil || decl.Recv == nil {
					continue
				}
				fn := p.Info.Defs[decl.Name].(*types.Func)
				recv := fn.Type().(*types.Signature).Recv()
				if !hasArrayFields(recv.Type()) {
					continue
				}
				found := false
				ast.Inspect(decl.Body, func(n ast.Node) bool {
					if found {
						return false
					}
					if x := e.slotAddressOperand(n); x != nil {
						if id, ok := ast.Unparen(x).(*ast.Ident); ok && p.Info.ObjectOf(id) == recv {
							found = true
						}
					}
					return !found
				})
				if found {
					if c.addressedArrayMethods == nil {
						c.addressedArrayMethods = map[*types.Func]bool{}
					}
					c.addressedArrayMethods[fn] = true
				}
			}
		}
	}
}

func (e Emitter) addressedArrayReceiverCall(n *ast.CallExpr) bool {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s := e.p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
		return false
	}
	fn, _ := s.Obj().(*types.Func)
	return e.c.addressedArrayMethods[fn]
}

const arrayPointerRuntime = `
// The private view is always the full N-element array, or nil. The
// containing record can move or die while this backing stays live.
#[derive(Clone,Debug,Default)]
pub struct ArrayPtr<T,const N:usize>(Slice<T>);
impl<T:Clone+Default,const N:usize> ArrayPtr<T,N> {
 pub fn is_nil(&self)->bool {self.0.is_nil()}
 fn checked(&self)->&Slice<T> {
  assert!(!self.is_nil(),"nil Go array pointer");
  &self.0
 }
 pub fn get(&self,i:usize)->T {self.checked().get(i)}
 pub(crate) fn snapshot_value(&self)->[T;N] {std::array::from_fn(|i|self.get(i))}
 pub fn set(&self,i:usize,v:T) {self.checked().set(i,v)}
 pub fn view(&self,lo:Option<usize>,hi:Option<usize>,max:Option<usize>)->Slice<T> {
  self.checked().view(lo,hi,max)
 }
}
impl<T:Clone+Default,const N:usize> ArrayField<T,N> {
 pub(crate) fn address(&self)->ArrayPtr<T,N> {ArrayPtr(self.shared_view())}
}
`
