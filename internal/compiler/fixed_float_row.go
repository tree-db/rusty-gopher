package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type fixedFloatRowFormal struct {
	param *types.Var
	width int64
}

type fixedFloatRowSite struct {
	field *ast.SelectorExpr
	index ast.Expr
}

const fixedFloatRowRustRuntime = `
// A closed row handle keeps the same live array field and row offset.
// It is not a copy of the row and does not model a general Go pointer.
pub(crate) struct FloatArrayRow<const N: usize> {
    backing: Slice<[f64; N]>,
    row: usize,
}
impl<const N: usize> FloatArrayRow<N> where [f64; N]: Default {
    pub(crate) fn get(&self, col: usize) -> f64 {
        self.backing.get(self.row)[col]
    }
    pub(crate) fn set(&self, col: usize, value: f64) {
        let mut row = self.backing.get(self.row);
        row[col] = value;
        self.backing.set(self.row, row);
    }
}
impl<const C: usize, const N: usize> ArrayField<[f64; C], N> where [f64; C]: Default {
    pub(crate) fn float_row_address(&self, row: usize) -> FloatArrayRow<C> {
        assert!(row < N, "array index out of range");
        FloatArrayRow { backing: self.shared_view(), row }
    }
}
`

func floatRowConstIndex(info *types.Info, x ast.Expr, width int64) (int64, bool) {
	v := info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	i, ok := constant.Int64Val(v)
	return i, ok && i >= 0 && i < width
}

// A local, ordinary unary helper receives exactly one *[N]float64. Its
// entire body can only read/store cells of that parameter at known
// in-range offsets. Pointer/whole-row uses, captures and aliases fail.
func floatRowFormal(p *Package, d *ast.FuncDecl) (*types.Func, *fixedFloatRowFormal) {
	if d.Body == nil || d.Recv != nil || d.Name.IsExported() || d.Type.TypeParams != nil {
		return nil, nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil {
		return nil, nil
	}
	s := f.Type().(*types.Signature)
	if s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 0 {
		return nil, nil
	}
	arg := s.Params().At(0)
	ptr, _ := arg.Type().(*types.Pointer)
	if ptr == nil || arg.Name() == "_" || arg.Name() == "" {
		return nil, nil
	}
	a, _ := ptr.Elem().(*types.Array)
	if a == nil || a.Len() <= 0 || a.Len() > 32 ||
		!types.Identical(a.Elem(), types.Typ[types.Float64]) {
		return nil, nil
	}
	uses := map[*ast.Ident]bool{}
	indexes := map[*ast.IndexExpr]bool{}
	for n := range ast.Preorder(d.Body) {
		ix, ok := n.(*ast.IndexExpr)
		if !ok {
			continue
		}
		if id, ok := ast.Unparen(ix.X).(*ast.Ident); ok && p.Info.Uses[id] == arg {
			if _, proved := floatRowConstIndex(p.Info, ix.Index, a.Len()); !proved {
				return nil, nil
			}
			uses[id], indexes[ix] = true, true
		}
	}
	if len(uses) == 0 {
		return nil, nil
	}
	for n := range ast.Preorder(d.Body) {
		switch x := n.(type) {
		case *ast.Ident:
			if p.Info.Uses[x] == arg && !uses[x] {
				return nil, nil
			}
		case *ast.UnaryExpr:
			if ix, ok := ast.Unparen(x.X).(*ast.IndexExpr); ok && x.Op == token.AND && indexes[ix] {
				return nil, nil
			}
		case *ast.FuncLit:
			for child := range ast.Preorder(x.Body) {
				if id, ok := child.(*ast.Ident); ok && p.Info.Uses[id] == arg {
					return nil, nil
				}
			}
		}
	}
	return f, &fixedFloatRowFormal{arg, a.Len()}
}

func (e Emitter) floatRowCallPlace(call *ast.CallExpr, width int64) (fixedFloatRowSite, bool) {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return fixedFloatRowSite{}, false
	}
	addr, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return fixedFloatRowSite{}, false
	}
	ix, _ := ast.Unparen(addr.X).(*ast.IndexExpr)
	if ix == nil {
		return fixedFloatRowSite{}, false
	}
	f := e.arrayFieldSelector(ix.X)
	if e.fixedFloatMatrixOwner(f) == nil {
		return fixedFloatRowSite{}, false
	}
	_, row := fixedFloatMatrix(e.p.Info.TypeOf(f))
	if row == nil || row.Len() != width {
		return fixedFloatRowSite{}, false
	}
	return fixedFloatRowSite{f, ix.Index}, true
}

func (c *Compiler) collectFixedFloatRows() {
	candidates := map[*types.Func]*fixedFloatRowFormal{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, n := range f.Decls {
				if d, ok := n.(*ast.FuncDecl); ok {
					if fn, row := floatRowFormal(p, d); row != nil {
						candidates[fn] = row
					}
				}
			}
		}
	}
	if len(candidates) == 0 {
		return
	}
	type proof struct {
		fn   *types.Func
		site fixedFloatRowSite
	}
	calls := map[*ast.CallExpr]proof{}
	approved, visited, bad := map[*ast.Ident]bool{}, map[*types.Func]bool{}, map[*types.Func]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for n := range ast.Preorder(file) {
				stmt, ok := n.(*ast.ExprStmt)
				if !ok {
					continue
				}
				call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
				if call == nil {
					continue
				}
				fn, id := directTypedOwnedFunction(p, call.Fun)
				q := candidates[fn]
				if q != nil {
					if s, ok := e.floatRowCallPlace(call, q.width); ok {
						calls[call] = proof{fn, s}
						approved[id], visited[fn] = true, true
					}
				}
			}
			for n := range ast.Preorder(file) {
				if id, ok := n.(*ast.Ident); ok {
					if f, ok := p.Info.Uses[id].(*types.Func); ok && candidates[f] != nil && !approved[id] {
						bad[f] = true
					}
				}
			}
		}
	}
	for f, q := range candidates {
		if bad[f] || !visited[f] {
			continue
		}
		if c.fixedFloatRowFuncs == nil {
			c.fixedFloatRowFuncs = map[*types.Func]*fixedFloatRowFormal{}
			c.fixedFloatRowParams = map[*types.Var]*fixedFloatRowFormal{}
		}
		c.fixedFloatRowFuncs[f], c.fixedFloatRowParams[q.param] = q, q
	}
	for call, s := range calls {
		if c.fixedFloatRowFuncs[s.fn] != nil {
			if c.fixedFloatRowSites == nil {
				c.fixedFloatRowSites = map[*ast.CallExpr]fixedFloatRowSite{}
			}
			c.fixedFloatRowSites[call] = s.site
		}
	}
}

func (e Emitter) emitFixedFloatRowArgument(call *ast.CallExpr) string {
	s, ok := e.c.fixedFloatRowSites[call]
	if !ok {
		return ""
	}
	a := e.arrayFieldPlace(s.field)
	e.c.usesSlice, e.c.usesArrayFields, e.c.usesFixedFloatRows = true, true, true
	ix := e.index(s.index)
	return "{ " + a.prepare + "let _g_float_row_index = " + ix +
		"; " + a.using(".float_row_address(_g_float_row_index)") + " }"
}

func (e Emitter) floatRowIndex(ix *ast.IndexExpr) (string, int64, bool) {
	id, _ := ast.Unparen(ix.X).(*ast.Ident)
	if id == nil {
		return "", 0, false
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	q := e.c.fixedFloatRowParams[v]
	if q == nil {
		return "", 0, false
	}
	n, ok := floatRowConstIndex(e.p.Info, ix.Index, q.width)
	return e.object(v, v.Name()), n, ok
}

func (e Emitter) parallelFixedFloatRowCells(n *ast.AssignStmt) string {
	if n.Tok != token.ASSIGN || len(n.Lhs) < 2 || len(n.Lhs) != len(n.Rhs) {
		return ""
	}
	var name string
	var indexes []int64
	for _, x := range n.Lhs {
		ix, _ := ast.Unparen(x).(*ast.IndexExpr)
		if ix == nil {
			return ""
		}
		p, j, ok := e.floatRowIndex(ix)
		if !ok || name != "" && name != p {
			return ""
		}
		name = p
		indexes = append(indexes, j)
	}
	var out strings.Builder
	out.WriteString("{\n")
	for i, x := range n.Rhs {
		if e.goOperandOrder(x).call {
			e.reject(x, "parallel float row stores require call-free RHS values")
		}
		fmt.Fprintf(&out, "let _g_float_row_multi%d = %s;\n", i, e.eval(x, types.Typ[types.Float64]))
	}
	for i, j := range indexes {
		fmt.Fprintf(&out, "%s.set(%d, _g_float_row_multi%d);\n", name, j, i)
	}
	out.WriteString("}\n")
	return out.String()
}
