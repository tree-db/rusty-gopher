package compiler

import (
	"go/ast"
	"go/types"
)

const localIntMatrixTestEqualFeature = "local integer matrix test DeepEqual"

// Admit exact typed local reads in selected unit bodies, not test-table
// fields, reflected calls in closures, or general interface comparison.
func (c *Compiler) collectLocalIntMatrixTestEqual() {
	matrix := types.NewSlice(types.NewSlice(types.Typ[types.Int]))
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if !c.testRoots[fn] || !testingParam(p, f, "T") {
					continue
				}
				ast.Inspect(f.Body, func(node ast.Node) bool {
					switch n := node.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.CallExpr:
						if len(n.Args) != 2 || !workerStockCall(c, p, n, "reflect", "DeepEqual") {
							break
						}
						for _, arg := range n.Args {
							id, ok := ast.Unparen(arg).(*ast.Ident)
							if !ok {
								return true
							}
							v, ok := p.Info.Uses[id].(*types.Var)
							if !ok || v.Pkg() != p.Type || v.IsField() ||
								v.Parent() == p.Type.Scope() || v.Pos() <= f.Body.Pos() ||
								v.Pos() >= f.Body.End() || !types.Identical(p.Info.TypeOf(arg), matrix) {
								return true
							}
						}
						if c.localIntMatrixTestEqual == nil {
							c.localIntMatrixTestEqual = map[*ast.CallExpr]bool{}
						}
						c.localIntMatrixTestEqual[n] = true
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitLocalIntMatrixTestEqual(n *ast.CallExpr) string {
	if !e.test || len(e.testHandles) != 1 ||
		!e.c.localIntMatrixTestEqual[n] && !e.localIntMatrixRowSink(n, false) {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "integer matrix DeepEqual arguments mix calls with potentially trapping operands")
	t := e.p.Info.TypeOf(n.Args[0])
	a, b := e.eval(n.Args[0], t), e.eval(n.Args[1], t)
	e.c.usesSlice, e.c.usesLocalIntMatrixTestEqual = true, true
	return "{ let _g_deq_a = " + a + "; let _g_deq_b = " + b +
		"; crate::go_slice::deep_equal_int_matrices(&_g_deq_a, &_g_deq_b) }"
}

const localIntMatrixTestEqualRuntime = `
// Nil and allocated-empty headers differ even though both have an empty view.
// All comparisons are synchronous reads; same backing is allowed and requires
// no special case for these nonrecursive integer elements.
pub(crate) fn deep_equal_int_matrices(a: &Slice<Slice<i64>>, b: &Slice<Slice<i64>>) -> bool {
    a.is_nil() == b.is_nil()
        && a.with_values(|a| b.with_values(|b| {
            a.len() == b.len()
                && a.iter().zip(b).all(|(a, b)| {
                    a.is_nil() == b.is_nil()
                        && a.with_values(|a| b.with_values(|b| a == b))
                })
        }))
}
`
