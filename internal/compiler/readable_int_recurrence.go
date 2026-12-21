package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type readableIntRecurrences struct {
	bindings   map[*types.Var]bool
	literals   map[*ast.FuncLit]bool
	signatures map[*ast.FuncType]bool
	calls      map[*ast.CallExpr]bool
}

// This is only a readable-layout admission and display plan. The ordinary
// recurrence and sequencing collectors in emit still independently decide
// whether and how the native continuation machine is emitted.
func (c *Compiler) readableRecurrencesFor(k string, p *Package, file *ast.File) readableIntRecurrences {
	physical := c.fs.File(file.Pos())
	if p.ForTest != "" || c.testOnly[k] || physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
		return readableIntRecurrences{}
	}
	out := readableIntRecurrences{
		bindings:   map[*types.Var]bool{},
		literals:   map[*ast.FuncLit]bool{},
		signatures: map[*ast.FuncType]bool{},
		calls:      map[*ast.CallExpr]bool{},
	}
	for _, decl := range file.Decls {
		fn, ordinary := decl.(*ast.FuncDecl)
		if !ordinary || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" || fn.Name.Name == "_" {
			continue
		}
		var binding *types.Var
		var initialization *ast.Ident
		var literal *ast.FuncLit
		var signature *ast.FuncType
		for i, stmt := range fn.Body.List {
			if i+1 == len(fn.Body.List) {
				break
			}
			v, init, lit := recursiveLocalBinding(p.Info, stmt, fn.Body.List[i+1])
			if lit == nil || matchRecursiveInt(p.Info, v, lit) == nil {
				continue
			}
			// Match the one-recursive-binding ownership of planRecursiveLocal.
			if binding != nil {
				binding = nil
				break
			}
			spec := stmt.(*ast.DeclStmt).Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
			typ, explicit := spec.Type.(*ast.FuncType)
			if !explicit {
				continue
			}
			binding, initialization, literal, signature = v, init, lit, typ
		}
		if binding == nil {
			continue
		}

		calls := map[*ast.Ident]*ast.CallExpr{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && !call.Ellipsis.IsValid() && len(call.Args) == 1 {
				if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && p.Info.Uses[id] == binding {
					calls[id] = call
				}
			}
			return true
		})
		closed := true
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == binding && id != initialization {
				if calls[id] == nil || id.Pos() < initialization.Pos() {
					closed = false
				}
			}
			return closed
		})
		if !closed {
			continue
		}
		out.bindings[binding], out.literals[literal], out.signatures[signature] = true, true, true
		for _, call := range calls {
			out.calls[call] = true
		}
	}
	return out
}
