package compiler

import (
	"go/ast"
	"go/types"
)

// Plan only a selected stdout Example's direct boolean print. The two map
// headers are local reads and the result is the sole Println operand. Leave
// general test calls, nested argument evaluation and Go map layouts unchanged.
func (c *Compiler) collectExampleMapsEqual() {
	if !c.stdoutExampleSelection || !c.standardFmtErrors || c.pkgs["fmt"] != nil || c.pkgs["maps"] != nil {
		return
	}
	want := types.NewMap(types.Typ[types.Int], types.Typ[types.String])
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if _, selected := c.testExamples[f]; !selected {
					continue
				}
				scope := &plainSlicePrintScope{fn: d}
				for _, statement := range d.Body.List {
					s, ok := statement.(*ast.ExprStmt)
					if !ok {
						continue
					}
					out, ok := ast.Unparen(s.X).(*ast.CallExpr)
					if !ok || out.Ellipsis.IsValid() || len(out.Args) != 1 ||
						!plainPrintlnIdentity(c.standardImportedFunc(p, out)) {
						continue
					}
					call, ok := ast.Unparen(out.Args[0]).(*ast.CallExpr)
					if !ok || !types.Identical(p.Info.TypeOf(call), types.Typ[types.Bool]) {
						continue
					}
					id := c.exactImportedGenericArity(p, call, "maps", "Equal", 2)
					inst, have := p.Info.Instances[id]
					if id == nil || !have || inst.TypeArgs.Len() != 4 ||
						!types.Identical(inst.TypeArgs.At(0), want) ||
						!types.Identical(inst.TypeArgs.At(1), want) ||
						!types.Identical(inst.TypeArgs.At(2), types.Typ[types.Int]) ||
						!types.Identical(inst.TypeArgs.At(3), types.Typ[types.String]) ||
						!exampleMapEqualLocal(p, d, call.Args[0], want) ||
						!exampleMapEqualLocal(p, d, call.Args[1], want) {
						continue
					}
					if c.exampleMapsEqualCalls == nil {
						c.exampleMapsEqualCalls = map[*ast.CallExpr]*plainSlicePrintScope{}
					}
					c.exampleMapsEqualCalls[call] = scope
				}
			}
		}
	}
}

func exampleMapEqualLocal(p *Package, fn *ast.FuncDecl, x ast.Expr, want *types.Map) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	return ok && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
		fn.Body.Pos() < v.Pos() && v.Pos() < id.Pos() && types.Identical(v.Type(), want)
}
