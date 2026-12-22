package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// A zero-valued local fixed array can use the existing shared slice backing
// if none of its uses needs the array value or an element address. Restrict
// views to nonescaping header reads and copies in ordinary typed callees.
func (e Emitter) planLocalZeroArrayCopyViews(body *ast.BlockStmt) map[*ast.ValueSpec]*types.Array {
	info := e.p.Info
	type owner struct {
		spec         *ast.ValueSpec
		a            *types.Array
		touched, bad bool
	}
	owners := map[*types.Var]*owner{}
	walk := func(f func(ast.Node)) {
		ast.Inspect(body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			f(n)
			return true
		})
	}
	walk(func(n ast.Node) {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Type == nil || len(spec.Values) != 0 {
			return
		}
		v, _ := info.Defs[spec.Names[0]].(*types.Var)
		if v == nil || v.IsField() || v.Parent() == e.p.Type.Scope() || e.slots[v] {
			return
		}
		if a := emptyRecordArray(v.Type()); a != nil {
			owners[v] = &owner{spec: spec, a: a}
		}
	})
	if len(owners) == 0 {
		return nil
	}
	allowed := map[*ast.Ident]bool{}
	callees := map[*types.Func]bool{}
	walk(func(n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			return
		}
		callee, _ := info.Uses[id].(*types.Func)
		if callee == nil || callee.Pkg() != e.p.Type || callee.Parent() != e.p.Type.Scope() {
			return
		}
		for _, arg := range call.Args {
			v, ok := ast.Unparen(arg).(*ast.SliceExpr)
			if !ok || v.Slice3 {
				continue
			}
			array, ok := ast.Unparen(v.X).(*ast.Ident)
			if !ok {
				continue
			}
			obj, _ := info.Uses[array].(*types.Var)
			o := owners[obj]
			if o == nil {
				continue
			}
			if v.Low != nil && info.Types[v.Low].Value == nil || v.High != nil && info.Types[v.High].Value == nil {
				continue
			}
			good, known := callees[callee]
			if !known {
				good = e.zeroArrayCopyConsumer(callee)
				callees[callee] = good
			}
			if good {
				allowed[array] = true
				o.touched = true
			}
		}
	})
	ast.Inspect(body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, _ := info.Uses[id].(*types.Var)
		if o := owners[v]; o != nil && !allowed[id] {
			o.bad = true
		}
		return true
	})
	result := map[*ast.ValueSpec]*types.Array{}
	for _, o := range owners {
		if o.touched && !o.bad {
			result[o.spec] = o.a
		}
	}
	return result
}

func (e Emitter) zeroArrayCopyConsumer(callee *types.Func) bool {
	sig := callee.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return false
	}
	vars := map[types.Object]bool{}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		s, ok := v.Type().(*types.Slice)
		if !ok {
			return false
		}
		st, ok := s.Elem().(*types.Struct)
		if !ok || st.NumFields() != 0 {
			return false
		}
		vars[v] = true
	}
	for _, file := range e.p.Files {
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || e.p.Info.Defs[fn.Name] != callee || fn.Body == nil {
				continue
			}
			uses := map[*ast.Ident]bool{}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if _, ok := n.(*ast.FuncLit); ok {
					return false
				}
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := c.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				b, ok := e.p.Info.Uses[id].(*types.Builtin)
				if !ok || (b.Name() != "copy" && b.Name() != "len" && b.Name() != "cap") {
					return true
				}
				for _, x := range c.Args {
					if v, ok := ast.Unparen(x).(*ast.Ident); ok && vars[e.p.Info.Uses[v]] {
						uses[v] = true
					}
				}
				return true
			})
			good := true
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if ok && vars[e.p.Info.Uses[id]] && !uses[id] {
					good = false
				}
				return good
			})
			return good
		}
	}
	return false
}
func (e Emitter) localZeroArrayViewDecl(v *ast.ValueSpec) string {
	if e.localEmptyRecords == nil {
		return ""
	}
	a := e.localEmptyRecords.views[v]
	if a == nil {
		return ""
	}
	id := v.Names[0]
	slot := e.arraySlotVar(id)
	if slot == nil {
		return ""
	}
	e.c.usesSlice = true
	return fmt.Sprintf("let %s = crate::go_slice::Slice::<%s>::make(%d, None);\n", e.object(slot, slot.Name()), e.valueType(a.Elem(), id), a.Len())
}
