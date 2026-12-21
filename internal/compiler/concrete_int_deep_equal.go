package compiler

import (
	"go/ast"
	"go/types"
)

type concreteIntDeepEqual struct {
	calls         map[*ast.CallExpr]types.BasicKind
	imports       map[*ast.ImportSpec]bool
	stringEmitted bool
}

func localBuiltinSliceReadKind(p *Package, x ast.Expr) types.BasicKind {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return types.Invalid
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	arg := p.Info.TypeOf(x)
	if !ok || v.IsField() || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
		arg == nil || !types.Identical(v.Type(), arg) {
		return types.Invalid
	}
	if exactIntSlice(arg) {
		return types.Int
	}
	// Use only the slice/element representation already handled by the
	// ordinary value emitter. Do not open a named or aliased storage path.
	if s, ok := arg.(*types.Slice); ok {
		if elem, ok := s.Elem().(*types.Basic); ok && elem.Kind() == types.String {
			return types.String
		}
	}
	return types.Invalid
}

// Admit only exact stock reflect.DeepEqual on two matching local []int or
// []string value reads.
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
				calls := map[*ast.CallExpr]types.BasicKind{}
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
					kind := localBuiltinSliceReadKind(p, call.Args[0])
					if kind == types.Invalid || kind != localBuiltinSliceReadKind(p, call.Args[1]) {
						return true
					}
					used[qual], calls[call] = true, kind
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
					c.concreteIntDeepEqual = &concreteIntDeepEqual{calls: map[*ast.CallExpr]types.BasicKind{}, imports: map[*ast.ImportSpec]bool{}}
				}
				c.concreteIntDeepEqual.imports[im] = true
				for call, kind := range calls {
					c.concreteIntDeepEqual.calls[call] = kind
				}
			}
		}
	}
}

func (e Emitter) emitConcreteIntDeepEqual(n *ast.CallExpr) string {
	plan := e.c.concreteIntDeepEqual
	if plan == nil || plan.calls[n] == types.Invalid || e.genericName != "" {
		return ""
	}
	t := e.p.Info.TypeOf(n.Args[0])
	a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
	e.c.usesSlice = true
	if plan.calls[n] == types.String {
		plan.stringEmitted = true
	} else {
		e.c.usesConcreteIntDeepEqual = true
	}
	// Integer and raw Go string elements are reflexive. The same-backing
	// shortcut is equivalent to structural equality. Borrow existing
	// backing slices; the explicit nil test distinguishes nil from empty.
	return "{ let _g_deq_a = " + a + "; let _g_deq_b = " + b +
		"; _g_deq_a.is_nil() == _g_deq_b.is_nil() && _g_deq_a.with_values(|a| _g_deq_b.with_values(|b| a == b)) }"
}
