package compiler

import (
	"go/ast"
	"go/types"
)

// A shared read-only global slice can cross an ordinary direct call only if
// every use of the original formal is as the receiver of a range expression.
// Iteration copies these flat records, so row mutations can't reach the table.
func rangeOnlyFormals(p *Package, f *ast.FuncDecl, sig *types.Signature) map[int]bool {
	params := map[*types.Var]int{}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if _, ok := v.Type().(*types.Slice); ok {
			params[v] = i
		}
	}
	if len(params) == 0 {
		return nil
	}
	allowed := map[*ast.Ident]bool{}
	out := map[int]bool{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if r, ok := n.(*ast.RangeStmt); ok {
			if id, ok := ast.Unparen(r.X).(*ast.Ident); ok {
				if v, ok := p.Info.Uses[id].(*types.Var); ok {
					if i, ok := params[v]; ok {
						allowed[id] = true
						out[i] = true
					}
				}
			}
		}
		return true
	})
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && !allowed[id] {
			if v, ok := p.Info.Uses[id].(*types.Var); ok {
				if i, ok := params[v]; ok {
					delete(out, i)
				}
			}
		}
		return true
	})
	return out
}

func (c *Compiler) recordRangeOnlyFormals() {
	c.rangeOnly = map[*types.Func]map[int]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, dec := range f.Decls {
				fd, ok := dec.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Body == nil || fd.Type.TypeParams != nil {
					continue
				}
				fn, ok := p.Info.Defs[fd.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := fn.Type().(*types.Signature)
				if sig.Variadic() {
					continue
				}
				if r := rangeOnlyFormals(p, fd, sig); len(r) > 0 {
					c.rangeOnly[fn] = r
				}
			}
		}
	}
}

func (e Emitter) evalDirectTableArg(call *ast.CallExpr, i int, want types.Type) string {
	a := call.Args[i]
	v := e.globalVar(a)
	if v != nil && e.recordTable(v.Type(), a) {
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && !call.Ellipsis.IsValid() {
			if fn, ok := e.p.Info.Uses[id].(*types.Func); ok && e.c.rangeOnly[fn][i] && types.Identical(v.Type(), want) {
				return e.evalTableRead(a)
			}
		}
		e.reject(a, "passing a global record table requires a proven range-only slice formal")
	}
	return e.eval(a, want)
}
