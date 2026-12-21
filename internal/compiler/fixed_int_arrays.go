package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const fixedIntArrayFeature = "fixed int array values"

// These are owned value arrays, not slices, records, pointers, or Go
// named types that can implement fmt.Formatter. Bound the maximum size
// of each typed array and its stack snapshot. Zero-length rows are valid.
func fixedIntArrayRank(t types.Type) int {
	rank, cells := 0, int64(1)
	for {
		a, ok := t.(*types.Array)
		if !ok {
			break
		}
		rank++
		n := a.Len()
		if n < 0 || n > 256 || rank > 4 || n != 0 && cells > 4096/n {
			return 0
		}
		if n != 0 {
			cells *= n
		}
		t = a.Elem()
	}
	if t != types.Typ[types.Int] {
		return 0
	}
	return rank
}

func (c *Compiler) fixedIntArrayPrintStmt(p *Package, s *ast.ExprStmt) *ast.CallExpr {
	if !c.standardFmtErrors {
		return nil
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() {
		return nil
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" || f.Pkg().Scope().Lookup("Println") != f {
		return nil
	}
	for _, a := range n.Args {
		if fixedIntArrayRank(p.Info.TypeOf(a)) != 0 {
			return n
		}
	}
	return nil
}

func (c *Compiler) collectFixedIntArrayOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			test := strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go")
			ast.Inspect(f, func(n ast.Node) bool {
				if c.fixedIntArrayOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok {
					rank := fixedIntArrayRank(p.Info.TypeOf(x))
					// Readable admission also adds standalone rank-one
					// locals. Pair that mode with the existing order checks
					// even when no array is printed; keep legacy unchanged.
					if rank > 1 || rank == 1 && c.rustLayout != nil {
						c.fixedIntArrayOrder = true
					}
				}
				if s, ok := n.(*ast.ExprStmt); ok && !test && c.fixedIntArrayPrintStmt(p, s) != nil {
					c.fixedIntArrayOrder = true
				}
				return !c.fixedIntArrayOrder
			})
		}
	}
}

func arrayPrintEvaluatesCall(p *Package, a ast.Expr) bool {
	found := false
	ast.Inspect(a, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			t := p.Info.Types[n.Fun]
			if !t.IsType() && p.Info.Types[n].Value == nil {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func (e Emitter) emitFixedIntArrayPrint(s *ast.ExprStmt) string {
	if e.test || e.example {
		return ""
	}
	n := e.c.fixedIntArrayPrintStmt(e.p, s)
	if n == nil {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "fixed int array Println mixes calls with potentially trapping operands")
	// Copy an array place once. When an argument reads a place, require
	// a separate statement for effectful siblings rather than guessing
	// when Go snapshots an aliased array relative to a sibling call.
	for i, a := range n.Args {
		if fixedIntArrayRank(e.p.Info.TypeOf(a)) == 0 {
			continue
		}
		if x, ok := ast.Unparen(a).(*ast.CallExpr); ok && !e.p.Info.Types[x.Fun].IsType() {
			continue // the returned value has already been detached by its call
		}
		for j, other := range n.Args {
			if i != j && arrayPrintEvaluatesCall(e.p, other) {
				e.reject(a, "fixed int array Println array reads require separate statements from sibling calls")
			}
		}
	}
	var prep strings.Builder
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		t := e.p.Info.TypeOf(a)
		rank := fixedIntArrayRank(t)
		if rank == 0 {
			b, ok := types.Unalias(t).(*types.Basic)
			if !ok || b.Kind() == types.Uintptr || b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) == 0 {
				e.reject(a, "fixed int array Println accepts only builtin integer, boolean and string siblings")
			}
			e.basic(t, a)
		}
		v := fmt.Sprintf("_g_arr_print_%d", i)
		fmt.Fprintf(&prep, "let %s = %s; ", v, e.eval(a, nil))
		switch {
		case rank != 0:
			args[i] = "crate::go_string::display_fixed_int_array(&" + v + ")"
		case goStr(t):
			args[i] = v
		default:
			args[i] = "crate::go_string::display(" + v + ")"
		}
	}
	e.c.usesFixedIntArrayPrint = true
	return "{ " + prep.String() + "crate::go_string::line(&[" + strings.Join(args, ", ") + "]); }\n"
}

// A nested read must use a direct owned array and inert indexes too.
// This avoids assuming that Rust's nested bounds checks occur in the
// same order as arbitrary Go calls inside a chained index.
func (e Emitter) nestedIntArrayRead(n *ast.IndexExpr) string {
	var indices []ast.Expr
	at := ast.Expr(n)
	for {
		ix, ok := at.(*ast.IndexExpr)
		if !ok {
			break
		}
		indices = append(indices, ix.Index)
		at = ast.Unparen(ix.X)
	}
	if fixedIntArrayRank(e.p.Info.TypeOf(at)) < 2 {
		return ""
	}
	v := e.ownedIntArrayLocal(at)
	if v == nil {
		e.reject(n, "nested fixed int array reads require a direct owned local")
	}
	value := e.object(v, v.Name())
	for i := len(indices) - 1; i >= 0; i-- {
		if !e.inertIntArrayScalar(indices[i]) {
			e.reject(indices[i], "nested fixed int array index requires an inert integer expression")
		}
		value += "[" + e.index(indices[i]) + "]"
	}
	return e.readValue(e.p.Info.TypeOf(n), n, value)
}

func (e Emitter) ownedIntArrayLocal(at ast.Expr) *types.Var {
	id, ok := ast.Unparen(at).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() || e.arraySlotVar(id) != nil || e.slots[v] {
		return nil
	}
	return v
}

// Nested writes are direct owned places. Constrain all unevaluated pieces
// to inert integer expressions so no call, trap, alias, or bounds staging
// is silently rearranged by an ordinary Rust indexing assignment.
func (e Emitter) nestedIntArrayStore(s *ast.AssignStmt) string {
	if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return ""
	}
	var indexes []ast.Expr
	at := ast.Unparen(s.Lhs[0])
	for {
		i, ok := at.(*ast.IndexExpr)
		if !ok {
			break
		}
		indexes = append(indexes, i.Index)
		at = ast.Unparen(i.X)
	}
	if len(indexes) < 2 || fixedIntArrayRank(e.p.Info.TypeOf(at)) < 2 {
		return ""
	}
	v := e.ownedIntArrayLocal(at)
	if v == nil || s.Tok != token.ASSIGN {
		e.reject(s, "nested fixed int array writes require a direct owned local and simple assignment")
	}
	for _, x := range indexes {
		if !e.inertIntArrayScalar(x) {
			e.reject(x, "nested fixed int array index requires an inert integer expression")
		}
	}
	if !e.inertIntArrayScalar(s.Rhs[0]) {
		e.reject(s.Rhs[0], "nested fixed int array write requires an inert scalar right hand side")
	}
	lhs := e.object(v, v.Name())
	for i := len(indexes) - 1; i >= 0; i-- {
		lhs += "[" + e.index(indexes[i]) + "]"
	}
	return lhs + " = " + e.eval(s.Rhs[0], e.p.Info.TypeOf(s.Lhs[0])) + ";\n"
}

func (e Emitter) inertIntArrayScalar(x ast.Expr) bool {
	x = ast.Unparen(x)
	tv := e.p.Info.Types[x]
	b, ok := types.Unalias(tv.Type).(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return false
	}
	if tv.Value != nil {
		return true // Go evaluates nothing at run time for a constant
	}
	switch x := x.(type) {
	case *ast.Ident:
		v, ok := e.p.Info.ObjectOf(x).(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() && !e.slots[v]
	case *ast.UnaryExpr:
		return (x.Op == token.ADD || x.Op == token.SUB || x.Op == token.XOR) && e.inertIntArrayScalar(x.X)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT:
			return e.inertIntArrayScalar(x.X) && e.inertIntArrayScalar(x.Y)
		}
	}
	return false
}

const fixedIntArrayPrintRuntime = `
pub(crate) trait FixedIntArrayElement {
    fn write_go_int_array_value(&self, out: &mut Vec<u8>);
}
impl FixedIntArrayElement for i64 {
    fn write_go_int_array_value(&self, out: &mut Vec<u8>) {
        use std::io::Write as _;
        write!(out, "{}", self).unwrap();
    }
}
impl<T: FixedIntArrayElement, const N: usize> FixedIntArrayElement for [T; N] {
    fn write_go_int_array_value(&self, out: &mut Vec<u8>) {
        out.push(b'[');
        for (i, element) in self.iter().enumerate() {
            if i != 0 { out.push(b' '); }
            element.write_go_int_array_value(out);
        }
        out.push(b']');
    }
}
pub(crate) fn display_fixed_int_array<T, const N: usize>(value: &[T; N]) -> Str
where T: FixedIntArrayElement {
    let mut text = Vec::new();
    value.write_go_int_array_value(&mut text);
    Str::new(&text)
}
`
