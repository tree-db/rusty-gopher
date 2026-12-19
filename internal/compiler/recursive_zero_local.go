package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A lexical zero-valued recursive record is stored once in the existing arena.
// Its Go value cannot be observed or copied directly: every evaluated use of
// the binding must be address-taking or a direct implicit pointer-method
// receiver. The arena handle may follow already supported pointer flows.
func (c *Compiler) collectRecursiveZeroLocals() {
	if len(c.recursiveRecords) == 0 {
		return
	}
	c.recursiveZeroLocals = map[*types.Var]*recursiveRecordShape{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Type.TypeParams != nil {
					continue
				}
				candidates := map[*types.Var]*recursiveRecordShape{}
				allowed := map[*ast.Ident]bool{}
				seen := map[*types.Var]bool{}
				invalid := map[*types.Var]bool{}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					switch n := node.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.DeclStmt:
						g, ok := n.Decl.(*ast.GenDecl)
						if !ok || g.Tok != token.VAR {
							return true
						}
						for _, item := range g.Specs {
							spec := item.(*ast.ValueSpec)
							if len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil || spec.Names[0].Name == "_" {
								continue
							}
							if v, ok := p.Info.Defs[spec.Names[0]].(*types.Var); ok {
								if shape := e.recursiveRecord(v.Type()); shape != nil {
									candidates[v] = shape
								}
							}
						}
					case *ast.UnaryExpr:
						if n.Op == token.AND {
							if id, ok := ast.Unparen(n.X).(*ast.Ident); ok {
								allowed[id] = true
							}
						}
					case *ast.CallExpr:
						if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
							pick := p.Info.Selections[sel]
							id, identifier := ast.Unparen(sel.X).(*ast.Ident)
							if identifier && pick != nil && pick.Kind() == types.MethodVal && len(pick.Index()) == 1 {
								sig := pick.Obj().(*types.Func).Type().(*types.Signature)
								if shape := e.recursivePointer(sig.Recv().Type()); shape != nil &&
									e.recursiveRecord(p.Info.TypeOf(id)) == shape {
									allowed[id] = true
								}
							}
						}
					}
					return true
				})
				if len(candidates) == 0 {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					id, ok := node.(*ast.Ident)
					if !ok {
						return true
					}
					v, _ := p.Info.Uses[id].(*types.Var)
					if candidates[v] != nil {
						seen[v] = true
						if !allowed[id] {
							invalid[v] = true
						}
					}
					return true
				})
				for v, shape := range candidates {
					if seen[v] && !invalid[v] {
						c.recursiveZeroLocals[v] = shape
					}
				}
			}
		}
	}
}

func (e Emitter) recursiveZeroLocal(n ast.Expr) *types.Var {
	if id, ok := ast.Unparen(n).(*ast.Ident); ok {
		if v, ok := e.p.Info.Uses[id].(*types.Var); ok && e.c.recursiveZeroLocals[v] != nil {
			return v
		}
	}
	return nil
}

func (e Emitter) recursiveZeroLocalDecl(v *ast.ValueSpec) string {
	if len(v.Names) != 1 {
		return ""
	}
	id := v.Names[0]
	if obj, ok := e.p.Info.Defs[id].(*types.Var); ok && e.c.recursiveZeroLocals[obj] != nil {
		return "let " + e.object(obj, id.Name) + " = <" + e.valueType(types.NewPointer(obj.Type()), id) +
			">::new_with(Default::default);\n"
	}
	return ""
}
