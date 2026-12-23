package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Classify physical files, not the name of the containing Go package. A
// package with internal tests can contain both ordinary and _test.go files.
// A //line directive must not turn either role into the other.
func nativeDimTestOnlyFile(c *Compiler, p *Package, f *ast.File) bool {
	if c == nil || p == nil || f == nil {
		return false
	}
	if c.testOnly[p.ImportPath] {
		return true
	}
	if c.fs == nil || !f.Pos().IsValid() {
		return false
	}
	owner := c.fs.File(f.Pos())
	return owner != nil && strings.HasSuffix(owner.Name(), "_test.go")
}

// Production functions may also be invoked by tests. A bare production
// label is not grounds to waive an opaque callback that could reach a
// test-only Dim. Only track the actual calls of fresh immutable closures
// whose bodies cannot invoke Go code. Other effect/order checks still run.
func (c *Compiler) nativeDimClosedProductionLocalCalls() map[*ast.CallExpr]*Package {
	leaves := make(map[*ast.CallExpr]*Package)
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Info == nil || p.Type == nil || p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		for _, file := range p.Files {
			if c.fs == nil || file == nil || !file.Pos().IsValid() || c.fs.File(file.Pos()) == nil ||
				nativeDimTestOnlyFile(c, p, file) {
				continue
			}
			for _, raw := range file.Decls {
				decl, _ := raw.(*ast.FuncDecl)
				if decl != nil && decl.Body != nil {
					findNativeDimClosedLocalCalls(leaves, p, decl.Body)
				}
			}
		}
	}
	return leaves
}

func findNativeDimClosedLocalCalls(out map[*ast.CallExpr]*Package, p *Package, body *ast.BlockStmt) {
	type local struct {
		stable bool
		calls  []*ast.CallExpr
	}
	locals := make(map[*types.Var]*local)
	// Definitions can be in nested lexical blocks of the same function.
	// Discover no candidates inside a new callable; the separate use pass
	// below still visits nested callables to detect captured outer values.
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		assign, _ := n.(*ast.AssignStmt)
		if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		id, _ := assign.Lhs[0].(*ast.Ident)
		lit, _ := ast.Unparen(assign.Rhs[0]).(*ast.FuncLit)
		if id == nil || id.Name == "_" || lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
			return true
		}
		v, _ := p.Info.Defs[id].(*types.Var)
		ret, _ := lit.Body.List[0].(*ast.ReturnStmt)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
			ret == nil || len(ret.Results) != 1 {
			return true
		}
		sig, _ := v.Type().(*types.Signature)
		if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
			sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
			!types.Identical(p.Info.TypeOf(lit), v.Type()) {
			return true
		}
		stable := true
		ast.Inspect(ret.Results[0], func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr, *ast.FuncLit:
				stable = false
			case *ast.UnaryExpr:
				if x.Op == token.ARROW {
					stable = false
				}
			}
			return stable
		})
		if stable {
			locals[v] = &local{stable: true}
		}
		return true
	})
	if len(locals) == 0 {
		return
	}
	var parents []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			parents = parents[:len(parents)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok && len(parents) != 0 {
			if v, _ := p.Info.Uses[id].(*types.Var); locals[v] != nil {
				m := locals[v]
				i := len(parents) - 1
				var callee ast.Expr = id
				for i >= 0 {
					paren, ok := parents[i].(*ast.ParenExpr)
					if !ok || paren.X != callee {
						break
					}
					callee = paren
					i--
				}
				var call *ast.CallExpr
				if i >= 0 {
					call, _ = parents[i].(*ast.CallExpr)
				}
				if call == nil || call.Fun != callee || ast.Unparen(call.Fun) != id ||
					len(call.Args) != 0 || call.Ellipsis.IsValid() {
					m.stable = false // alias, reassign, address, pass, or any other use
				} else {
					for _, parent := range parents[:i] {
						switch parent.(type) {
						case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
							m.stable = false
						}
					}
					m.calls = append(m.calls, call)
				}
			}
		}
		parents = append(parents, n)
		return true
	})
	for _, m := range locals {
		if m.stable {
			for _, call := range m.calls {
				out[call] = p
			}
		}
	}
}
