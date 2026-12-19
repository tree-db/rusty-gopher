package compiler

import (
	"go/ast"
	"go/types"
)

// Only the exact opaque bytes.Count call with an unkeyed one-element
// builtin byte-slice literal as the separator is admitted.
func (e Emitter) byteCountOne(n *ast.CallExpr) ast.Expr {
	f := e.c.standardBytesFunc(e.p, n)
	if f == nil || f.Pkg().Scope().Lookup("Count") != f || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	b := types.NewSlice(types.Typ[types.Byte])
	if !types.Identical(sig.Params().At(0).Type(), b) || !types.Identical(sig.Params().At(1).Type(), b) {
		return nil
	}
	if t := e.p.Info.TypeOf(n.Args[0]); !types.Identical(t, b) && !types.Identical(t, types.Typ[types.UntypedNil]) {
		return nil
	}
	lit, ok := ast.Unparen(n.Args[1]).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(lit), b) || len(lit.Elts) != 1 {
		return nil
	}
	if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); keyed {
		return nil
	}
	return lit.Elts[0]
}

func (c *Compiler) collectByteCountOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.byteCountOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && e.byteCountOne(call) != nil {
					c.byteCountOrder = true
					return false
				}
				return true
			})
			if c.byteCountOrder {
				// The existing typed reachable-call index treats unknown
				// and opaque calls conservatively, including bytes.Count.
				if c.orderedSliceCallees == nil {
					c.collectOrderedSliceCallees()
				}
				return
			}
		}
	}
}

func (e Emitter) emitByteCountOne(n *ast.CallExpr) string {
	value := e.byteCountOne(n)
	if value == nil {
		e.reject(n, "bytes.Count requires a builtin byte slice and an unkeyed single-byte slice literal")
	}
	e.checkSiblingTrapOrder(n.Args, "singleton bytes.Count arguments mix calls with potentially trapping operands")
	e.c.usesStd, e.c.usesSlice, e.c.usesByteCountOne = true, true, true
	e.c.noteByteContentsArgument(n.Args[0])
	data := e.evalReadOnlySlice(n.Args[0], types.NewSlice(types.Typ[types.Byte]))
	needle := e.eval(value, types.Typ[types.Byte])
	// Stage source header and needle in lexical order before opening
	// the read borrow: a needle expression may mutate shared backing.
	return "{ let _g_count_input = " + data + "; let _g_count_byte: u8 = " + needle +
		"; crate::go_std::count_one_byte(_g_count_input, _g_count_byte) }"
}

const byteCountOneRuntime = `
pub fn count_one_byte(src: Slice<u8>, needle: u8) -> i64 {
    src.with_values(|data| data.iter().filter(|&&b| b == needle).count() as i64)
}
`
