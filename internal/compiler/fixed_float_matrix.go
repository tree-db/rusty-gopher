package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Exact builtin binary64 rank-two value arrays, with a small, bounded row
// (the Rust Default array impl used by existing ArrayField storage) and
// bounded aggregate. Scalars, existing integer arrays, and public pointers
// are not reinterpreted by this representation.
func fixedFloatMatrix(t types.Type) (outer, row *types.Array) {
	a, _ := t.(*types.Array)
	if a == nil || a.Len() <= 0 {
		return nil, nil
	}
	r, _ := a.Elem().(*types.Array)
	if r == nil || r.Len() <= 0 || r.Len() > 32 || a.Len() > 4096/r.Len() ||
		!types.Identical(r.Elem(), types.Typ[types.Float64]) {
		return nil, nil
	}
	return a, r
}

type fixedFloatMatrixStore struct {
	field    *ast.SelectorExpr
	row, col ast.Expr
}

// An indexed write to a direct local value record does not snapshot the
// whole owner or the intermediate row before the RHS. Exclude pointer,
// embedded and package-global owners in this new store route.
func (e Emitter) fixedFloatMatrixStoreSite(stmt *ast.AssignStmt) *fixedFloatMatrixStore {
	if stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
		return nil
	}
	col, _ := ast.Unparen(stmt.Lhs[0]).(*ast.IndexExpr)
	if col == nil {
		return nil
	}
	row, _ := ast.Unparen(col.X).(*ast.IndexExpr)
	if row == nil {
		return nil
	}
	field := e.arrayFieldSelector(row.X)
	if field == nil {
		return nil
	}
	if _, spec := fixedFloatMatrix(e.p.Info.TypeOf(field)); spec == nil {
		return nil
	}
	if e.fixedFloatMatrixOwner(field) == nil {
		return nil
	}
	return &fixedFloatMatrixStore{field, row.Index, col.Index}
}

// Track the owner function's integer operands, refusing anything that may
// be changed by a sibling call through address or closure capture. This
// is deliberately not a generic proof that callees do not mutate storage.
func (e Emitter) stableMatrixIndicesIn(body *ast.BlockStmt, sig *types.Signature) map[*types.Var]bool {
	if body == nil || sig == nil {
		return nil
	}
	local := map[*types.Var]bool{}
	for node := range ast.Preorder(body) {
		if id, ok := node.(*ast.Ident); ok {
			if v, ok := e.p.Info.Defs[id].(*types.Var); ok {
				local[v] = true
			}
		}
	}
	t := sig.Params()
	for i := 0; i < t.Len(); i++ {
		local[t.At(i)] = true
	}
	for node := range ast.Preorder(body) {
		switch n := node.(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				if id, ok := ast.Unparen(n.X).(*ast.Ident); ok {
					if v, ok := e.p.Info.Uses[id].(*types.Var); ok {
						delete(local, v)
					}
				}
			}
		case *ast.FuncLit:
			for raw := range ast.Preorder(n.Body) {
				if id, ok := raw.(*ast.Ident); ok {
					if v, ok := e.p.Info.Uses[id].(*types.Var); ok {
						delete(local, v)
					}
				}
			}
		}
	}
	return local
}

func (e Emitter) stableMatrixIndex(x ast.Expr) bool {
	if t := e.p.Info.Types[x]; t.Value != nil {
		return t.Value.Kind() == constant.Int
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, _ := e.p.Info.ObjectOf(n).(*types.Var)
		b, _ := e.p.Info.TypeOf(n).(*types.Basic)
		return b != nil && b.Info()&types.IsInteger != 0 && e.fixedFloatMatrixIndices[v]
	case *ast.BinaryExpr:
		return (n.Op == token.ADD || n.Op == token.SUB) && e.stableMatrixIndex(n.X) && e.stableMatrixIndex(n.Y)
	}
	return false
}

func (e Emitter) emitFixedFloatMatrixStore(n *ast.AssignStmt, s *fixedFloatMatrixStore) string {
	rhs := n.Rhs[0]
	e.checkSiblingTrapOrder([]ast.Expr{s.row, s.col, rhs}, "fixed float matrix target indices mix calls with potentially trapping operands")
	if e.goOperandOrder(rhs).call {
		e.fixedFloatMatrixIndices = e.stableMatrixIndicesIn(e.fixedFloatMatrixBody, e.fixedFloatMatrixSignature)
		if !e.stableMatrixIndex(s.row) || !e.stableMatrixIndex(s.col) {
			e.reject(n, "fixed float matrix store with an effectful RHS needs stable unaddressed local indices")
		}
	}
	a := e.arrayFieldPlace(s.field)
	return "{ " + a.prepare + "let _g_matrix_raw_row = " + e.eval(s.row, nil) +
		"; let _g_matrix_raw_col = " + e.eval(s.col, nil) +
		"; let _g_matrix_rhs = " + e.eval(rhs, types.Typ[types.Float64]) +
		"; let _g_matrix_window = " + a.using(".shared_view()") +
		"; let _g_matrix_row = usize::try_from(_g_matrix_raw_row).expect(\"array index out of range\"); " +
		"let mut _g_matrix_values = _g_matrix_window.get(_g_matrix_row); " +
		"_g_matrix_values[usize::try_from(_g_matrix_raw_col).expect(\"array index out of range\")] = _g_matrix_rhs; " +
		"_g_matrix_window.set(_g_matrix_row, _g_matrix_values); }\n"
}

// One constant coordinate of an ordinary lexical value array has no
// pre-RHS trap or backing alias. No slice, pointer or dynamic index is
// accidentally admitted via this binary64 compound spelling.
func (e Emitter) constantFloatArrayCompound(n *ast.AssignStmt, x *ast.IndexExpr) string {
	switch n.Tok {
	case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
	default:
		return ""
	}
	id, _ := ast.Unparen(x.X).(*ast.Ident)
	if id == nil || e.arraySlotVar(id) != nil {
		return ""
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	a, _ := e.p.Info.TypeOf(id).(*types.Array)
	if v == nil || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == v.Pkg().Scope() ||
		a == nil || !types.Identical(a.Elem(), types.Typ[types.Float64]) {
		return ""
	}
	i := e.p.Info.Types[x.Index].Value
	if i == nil || i.Kind() != constant.Int {
		return ""
	}
	idx, ok := constant.Int64Val(i)
	if !ok || idx < 0 || idx >= a.Len() || e.goOperandOrder(n.Rhs[0]).call {
		return ""
	}
	loc := e.lhs(id) + "[" + e.index(x.Index) + "]"
	return "{ let _g_float_cell_rhs = " + e.eval(n.Rhs[0], types.Typ[types.Float64]) +
		"; " + loc + " " + n.Tok.String() + " _g_float_cell_rhs; }\n"
}

// Only a concrete source-owned local value record gives a stable whole
// field address here. That certainty also lets the sibling checker see
// the real index operands, rather than model a fictitious owner read.
func (e Emitter) fixedFloatMatrixOwner(field *ast.SelectorExpr) *types.Var {
	if field == nil {
		return nil
	}
	id, _ := ast.Unparen(field.X).(*ast.Ident)
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	if id == nil || v == nil || v.Parent() == nil || v.Pkg() != e.p.Type ||
		v.Parent() == v.Pkg().Scope() {
		return nil
	}
	n, _ := v.Type().(*types.Named)
	if n == nil {
		return nil
	}
	r, _ := n.Underlying().(*types.Struct)
	if r == nil {
		return nil
	}
	for i := 0; i < r.NumFields(); i++ {
		if _, row := fixedFloatMatrix(r.Field(i).Type()); row != nil {
			return v
		}
	}
	return nil
}

func (e Emitter) localFixedMatrixFieldElement(x ast.Expr) (*ast.SelectorExpr, *ast.IndexExpr, *types.Var) {
	index, _ := ast.Unparen(x).(*ast.IndexExpr)
	if index == nil {
		return nil, nil, nil
	}
	field := e.arrayFieldSelector(index.X)
	owner := e.fixedFloatMatrixOwner(field)
	if owner == nil {
		return nil, nil, nil
	}
	a := e.p.Info.TypeOf(field).(*types.Array)
	b, _ := a.Elem().(*types.Basic)
	if b == nil || b.Info()&types.IsInteger == 0 && b.Kind() != types.Float64 {
		return nil, nil, nil
	}
	return field, index, owner
}

// Parallel assignments evaluate all raw coordinates and RHS values,
// then write left-to-right into real ArrayField views. Keep the same
// owner and checked offsets; do not convert the operation to an unsafe
// simultaneous borrow or a whole-record/array replacement.
func (e Emitter) parallelFixedMatrixOwnerFields(a *ast.AssignStmt) string {
	if a.Tok != token.ASSIGN || len(a.Lhs) < 2 || len(a.Lhs) != len(a.Rhs) {
		return ""
	}
	var owner *types.Var
	fields := make([]*ast.SelectorExpr, len(a.Lhs))
	indexes := make([]*ast.IndexExpr, len(a.Lhs))
	operands := make([]ast.Expr, 0, len(a.Lhs)+len(a.Rhs))
	for i, x := range a.Lhs {
		f, ix, v := e.localFixedMatrixFieldElement(x)
		if v == nil || owner != nil && v != owner {
			return ""
		}
		owner = v
		fields[i], indexes[i] = f, ix
		operands = append(operands, ix.Index)
	}
	operands = append(operands, a.Rhs...)
	e.checkSiblingTrapOrder(operands, "fixed array parallel stores mix calls with potentially trapping operands")
	// Unlike the scalar nested store, no effectful operands are needed
	// in this parallel subset. Preserve checked caller aliases.
	for _, x := range operands {
		if e.goOperandOrder(x).call {
			e.reject(x, "fixed array parallel stores require call-free target indices and RHS values")
		}
	}
	positions, values := make([]string, len(indexes)), make([]string, len(indexes))
	targets := make([]types.Type, len(indexes))
	var out strings.Builder
	out.WriteString("{\n")
	for i, x := range indexes {
		positions[i], values[i] = fmt.Sprintf("_g_matrix_multi_index%d", i), fmt.Sprintf("_g_matrix_multi_rhs%d", i)
		targets[i] = e.p.Info.TypeOf(x)
		fmt.Fprintf(&out, "let %s = %s;\n", positions[i], e.eval(x.Index, nil))
	}
	fmt.Fprintf(&out, "let (%s) = %s;\n", strings.Join(values, ", "), e.tupleValues(a.Rhs, targets, a))
	for i, f := range fields {
		loc := e.arrayFieldPlace(f)
		fmt.Fprintf(&out, "{ %s let _g_matrix_multi_view = %s; _g_matrix_multi_view.set(usize::try_from(%s).expect(\"array index out of range\"), %s); }\n",
			loc.prepare, loc.using(".shared_view()"), positions[i], values[i])
	}
	out.WriteString("}\n")
	return out.String()
}
