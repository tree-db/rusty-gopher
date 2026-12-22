package compiler

import (
	"go/ast"
	"go/types"
)

type byteSliceSortOrderBody struct {
	pkg  *Package
	body *ast.BlockStmt
}

// Trace evaluated direct calls. Only the exact byte-sort site, unknown
// dispatch, or an unanalyzed callee can enter the new ordering domain.
// Ignore exact callback-free stock comparators, but still visit their args.
func (e Emitter) scanByteSliceSortOrder(root ast.Node, visit func(*types.Func) bool) bool {
	if root == nil {
		return false
	}
	affected := false
	ast.Inspect(root, func(node ast.Node) bool {
		if affected {
			return false
		}
		if x, ok := node.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		call, ok := node.(*ast.CallExpr)
		if !ok || e.p.Info.Types[call.Fun].IsType() {
			return true
		}
		if e.exactByteSliceSortSite(call) {
			affected = true
			return false
		}
		if id := standardCompare(e.p, call); id != nil && e.c.pkgs["cmp"] == nil {
			t := compareOrderedType(e.p, call, id)
			if types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.String]) ||
				types.Identical(t, types.Typ[types.Uint8]) {
				return true
			}
		}
		if e.exactBytesLexCompare(call) {
			return true
		}
		fun := ast.Unparen(call.Fun)
		switch x := fun.(type) {
		case *ast.IndexExpr:
			fun = ast.Unparen(x.X)
		case *ast.IndexListExpr:
			fun = ast.Unparen(x.X)
		}
		var object types.Object
		switch x := fun.(type) {
		case *ast.Ident:
			object = e.p.Info.ObjectOf(x)
		case *ast.SelectorExpr:
			if sel := e.p.Info.Selections[x]; sel != nil && types.IsInterface(sel.Recv()) {
				affected = true
				return false
			}
			object = e.p.Info.ObjectOf(x.Sel)
		case *ast.FuncLit:
			return true // scan this known body and evaluated arguments
		}
		if _, ok := object.(*types.Builtin); ok {
			return true
		}
		fn, _ := object.(*types.Func)
		if fn != nil {
			fn = fn.Origin()
		}
		affected = visit(fn)
		return !affected
	})
	return affected
}

func (c *Compiler) collectByteSliceSortCallees() {
	if !c.byteSliceSortOrder {
		return
	}
	bodies := map[*types.Func]byteSliceSortOrderBody{}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				if fn, ok := p.Info.Defs[d.Name].(*types.Func); ok {
					bodies[fn] = byteSliceSortOrderBody{p, d.Body}
				}
			}
		}
	}
	c.byteSliceSortCallees = map[*types.Func]bool{}
	callers := map[*types.Func][]*types.Func{}
	var queue []*types.Func
	for fn, body := range bodies {
		e := Emitter{c: c, p: body.pkg}
		maybe := e.scanByteSliceSortOrder(body.body, func(target *types.Func) bool {
			if _, known := bodies[target]; !known {
				return true
			}
			callers[target] = append(callers[target], fn)
			return false
		})
		c.byteSliceSortCallees[fn] = maybe
		if maybe {
			queue = append(queue, fn)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, caller := range callers[queue[i]] {
			if !c.byteSliceSortCallees[caller] {
				c.byteSliceSortCallees[caller] = true
				queue = append(queue, caller)
			}
		}
	}
}

func (e Emitter) byteSliceSortOrderOperands(group []ast.Expr) bool {
	if !e.c.byteSliceSortOrder {
		return false
	}
	for _, operand := range group {
		if e.scanByteSliceSortOrder(operand, func(fn *types.Func) bool {
			maybe, known := e.c.byteSliceSortCallees[fn]
			return !known || maybe
		}) {
			return true
		}
	}
	return false
}
