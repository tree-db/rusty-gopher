package compiler

import (
	"go/ast"
	"go/types"
)

type concreteIntDeepEqual struct {
	calls   map[*ast.CallExpr]bool
	imports map[*ast.ImportSpec]bool
}

// admit only exact stock reflect.DeepEqual on two local []int value reads.
// The argument shape avoids reordering calls, traps, or slice header reads
// relative to mutations. The whole import must be consumed by proven calls.
func (c *Compiler) collectConcreteIntDeepEqual() {
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, im := range f.Imports {
				var obj types.Object
				if im.Name == nil {
					obj = p.Info.Implicits[im]
				} else {
					obj = p.Info.Defs[im.Name]
				}
				pkg, ok := obj.(*types.PkgName)
				if !ok || pkg.Imported().Path() != "reflect" || c.pkgs["reflect"] != nil {
					continue
				}
				calls := map[*ast.CallExpr]bool{}
				used := map[*ast.Ident]bool{}
				ast.Inspect(f, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok || len(call.Args) != 2 || !workerStockCall(c, p, call, "reflect", "DeepEqual") {
						return true
					}
					sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					if sel == nil {
						return true
					}
					qual, _ := ast.Unparen(sel.X).(*ast.Ident)
					if qual == nil || p.Info.Uses[qual] != pkg {
						return true
					}
					for _, arg := range call.Args {
						id, ok := ast.Unparen(arg).(*ast.Ident)
						if !ok {
							return true
						}
						v, ok := p.Info.Uses[id].(*types.Var)
						if !ok || v.IsField() || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
							!exactIntSlice(v.Type()) || !exactIntSlice(p.Info.TypeOf(arg)) {
							return true
						}
					}
					used[qual], calls[call] = true, true
					return true
				})
				if len(calls) == 0 {
					continue
				}
				ok = true
				ast.Inspect(f, func(n ast.Node) bool {
					if !ok {
						return false
					}
					if id, isID := n.(*ast.Ident); isID && p.Info.Uses[id] == pkg && !used[id] {
						ok = false
					}
					return ok
				})
				if !ok {
					continue
				}
				if c.concreteIntDeepEqual == nil {
					c.concreteIntDeepEqual = &concreteIntDeepEqual{calls: map[*ast.CallExpr]bool{}, imports: map[*ast.ImportSpec]bool{}}
				}
				c.concreteIntDeepEqual.imports[im] = true
				for call := range calls {
					c.concreteIntDeepEqual.calls[call] = true
				}
			}
		}
	}
}

func (e Emitter) emitConcreteIntDeepEqual(n *ast.CallExpr) string {
	plan := e.c.concreteIntDeepEqual
	if plan == nil || !plan.calls[n] || e.genericName != "" {
		return ""
	}
	t := e.p.Info.TypeOf(n.Args[0])
	a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
	e.c.usesSlice = true
	e.c.usesConcreteIntDeepEqual = true
	// With integer elements, the same-backing shortcut is observationally
	// equivalent to structural comparison and needs no identity operation.
	return "{ let _g_deq_a = " + a + "; let _g_deq_b = " + b +
		"; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
}
