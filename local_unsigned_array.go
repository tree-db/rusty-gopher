package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type localUnsignedArrayUpdate struct {
	target *types.Var
	index  int64
}

func plainUnsignedArray(t types.Type) *types.Array {
	v, ok := t.(*types.Array)
	if !ok {
		return nil
	}
	switch v.Elem() {
	case types.Typ[types.Uint8], types.Typ[types.Uint16], types.Typ[types.Uint32],
		types.Typ[types.Uint64], types.Typ[types.Uint]:
		return v
	}
	return nil
}

func checkedArrayIndex(p *Package, expr ast.Expr, size int64) (int64, bool) {
	x := p.Info.Types[expr].Value
	if x == nil || x.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(x)
	return n, ok && n >= 0 && n < size
}

// Direct, stable value storage only. If any code can view the backing
// array or retain its slot, the borrowed-array emitter remains the only
// authority and still rejects compound stores.
func unsignedArrayLocalOnly(p *Package, body *ast.BlockStmt, v *types.Var) bool {
	if !byteHeaderDoesNotEscape(p, body, v) {
		return false // address-taking or closure capture
	}
	direct := true
	ast.Inspect(body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SliceExpr); ok {
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok && p.Info.Uses[id] == v {
				direct = false
			}
		}
		return direct
	})
	return direct
}

func (c *Compiler) collectLocalUnsignedArrays() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				done, safe := map[*types.Var]bool{}, map[*types.Var]bool{}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, closure := n.(*ast.FuncLit); closure {
						return false
					}
					a, ok := n.(*ast.AssignStmt)
					if !ok || a.Tok != token.ADD_ASSIGN && a.Tok != token.XOR_ASSIGN ||
						len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						return true
					}
					x, ok := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
					if !ok {
						return true
					}
					id, ok := ast.Unparen(x.X).(*ast.Ident)
					if !ok {
						return true
					}
					v, ok := p.Info.Uses[id].(*types.Var)
					if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
						v.Pos() <= fn.Body.Pos() || v.Pos() >= fn.Body.End() {
						return true
					}
					t := plainUnsignedArray(v.Type())
					if t == nil {
						return true
					}
					index, ok := checkedArrayIndex(p, x.Index, t.Len())
					if !ok {
						return true
					}
					if !done[v] {
						done[v] = true
						safe[v] = unsignedArrayLocalOnly(p, fn.Body, v)
					}
					if safe[v] {
						if c.localUnsignedUpdates == nil {
							c.localUnsignedUpdates = map[*ast.AssignStmt]localUnsignedArrayUpdate{}
							c.localUnsignedOwners = map[*types.Var]bool{}
						}
						c.localUnsignedUpdates[a] = localUnsignedArrayUpdate{v, index}
						c.localUnsignedOwners[v] = true
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) safeLocalUnsignedIndex(x *ast.IndexExpr) bool {
	id, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok {
		return false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if !e.c.localUnsignedOwners[v] || e.arraySlotVar(id) != nil {
		return false
	}
	_, ok = checkedArrayIndex(e.p, x.Index, v.Type().(*types.Array).Len())
	return ok
}

func (e Emitter) localUnsignedArrayUpdate(n *ast.AssignStmt, q localUnsignedArrayUpdate) string {
	t := q.target.Type().(*types.Array).Elem()
	rhs := n.Rhs[0]
	e.checkSiblingTrapOrder([]ast.Expr{rhs}, "local unsigned array update mixes calls with potentially trapping operands")
	place := fmt.Sprintf("%s[%d]", e.object(q.target, q.target.Name()), q.index)
	value := place + " ^ _g_array_update"
	if n.Tok == token.ADD_ASSIGN {
		value = place + ".wrapping_add(_g_array_update)"
	}
	// Bounds are checked by Go's type checker and no accepted RHS may
	// change this slot via an alias. Keep the RHS ordered and evaluate
	// it once before reading or committing the selected word.
	return "{ let _g_array_update: " + e.basic(t, n) + " = " + e.eval(rhs, t) +
		"; " + place + " = " + value + "; }\n"
}
