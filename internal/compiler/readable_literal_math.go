package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type readableLiteralMath struct {
	imports map[*ast.ImportSpec]bool
	calls   map[*ast.CallExpr]bool
}

func readableLiteralMathBody(p *Package, n ast.Node, parents map[ast.Node]ast.Node) bool {
	for at := parents[n]; at != nil; at = parents[at] {
		switch f := at.(type) {
		case *ast.FuncDecl:
			// This is the ordinary production body accepted by the
			// existing literal-number collector, not a new evaluator.
			return f.Recv == nil && f.Body != nil && f.Type.TypeParams == nil &&
				f.Name.Name != "init" && !p.externalInitDecls[f]
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
	}
	return false
}

// Admit a stock import only as the qualifier of already foldable literal
// math calls. In particular, the import must not make another function,
// method value, package member or runtime transcendental visible.
func (c *Compiler) planReadableLiteralMath(p *Package, f *ast.File) readableLiteralMath {
	var none readableLiteralMath
	if !c.standardLiteralMath || c.allowHostTrig || p.ForTest != "" || c.pkgs["math"] != nil {
		return none
	}
	file := c.fs.File(f.Pos())
	if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
		return none
	}
	pr := readableLiteralMath{imports: map[*ast.ImportSpec]bool{}, calls: map[*ast.CallExpr]bool{}}
	used := map[*types.PkgName]bool{}
	for _, im := range f.Imports {
		if c.readableImportPath(im) != "math" {
			continue
		}
		obj := p.Info.Implicits[im]
		if im.Name != nil {
			obj = p.Info.Defs[im.Name]
		}
		pkg, ok := obj.(*types.PkgName)
		if !ok || pkg.Name() == "_" || pkg.Name() == "." || pkg.Imported().Path() != "math" {
			return none
		}
		pr.imports[im] = true
		used[pkg] = false
	}
	if len(used) == 0 {
		return none
	}
	e := Emitter{c: c, p: p}
	parents := parentNodes(f)
	safe := true
	ast.Inspect(f, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !safe || !ok {
			return safe
		}
		name, _ := p.Info.Uses[id].(*types.PkgName)
		if _, tracked := used[name]; !tracked {
			return true
		}
		sel, ok := parents[id].(*ast.SelectorExpr)
		if !ok || sel.X != id {
			safe = false
			return false
		}
		call, ok := parents[sel].(*ast.CallExpr)
		if !ok || call.Fun != sel || !readableLiteralMathBody(p, call, parents) {
			safe = false
			return false
		}
		if _, ok := e.inspectLiteralNumeric(call, true); !ok {
			safe = false
			return false
		}
		used[name] = true
		pr.calls[call] = true
		return true
	})
	if !safe {
		return none
	}
	for _, qualified := range used {
		if !qualified {
			return none
		}
	}
	return pr
}
