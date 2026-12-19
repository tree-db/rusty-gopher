package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const staticStringInt64MapFeature = "private constant string-key int64 map lookup"

// Reuse the legacy constant global's Vec-of-pairs storage; unlike a Go
// map it has neither mutable identity nor arbitrary iteration. Certify
// every typed use before admitting the new scalar lookup form.
func (c *Compiler) collectStaticStringInt64Maps() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		tables := make(map[*types.Var]bool)
		for _, f := range p.Files {
			for _, d := range f.Decls {
				d, ok := d.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) != 1 {
						continue
					}
					v, _ := p.Info.Defs[s.Names[0]].(*types.Var)
					if v == nil || v.Name() == "_" || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() {
						continue
					}
					m, ok := v.Type().(*types.Map)
					if !ok || !types.Identical(m.Key(), types.Typ[types.String]) || !types.Identical(m.Elem(), types.Typ[types.Int64]) {
						continue
					}
					lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
					if !ok || !types.Identical(p.Info.TypeOf(lit), m) || len(lit.Elts) > 512 {
						continue
					}
					pure := true
					for _, elt := range lit.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							pure = false
							break
						}
						key, value := p.Info.Types[kv.Key].Value, p.Info.Types[kv.Value].Value
						if key == nil || key.Kind() != constant.String || value == nil || value.Kind() != constant.Int {
							pure = false
							break
						}
					}
					if pure {
						tables[v] = true
					}
				}
			}
		}
		if len(tables) == 0 {
			continue
		}
		read := make(map[*types.Var]bool)
		for _, f := range p.Files {
			up := parentNodes(f)
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					v, _ := p.Info.Uses[id].(*types.Var)
					if tables[v] {
						x := fixtureOuter(id, up)
						ix, ok := up[x].(*ast.IndexExpr)
						if !ok || ix.X != x || !staticStringInt64IndexRead(ix, up) {
							delete(tables, v)
						} else {
							read[v] = true
						}
					}
				}
				return true
			})
		}
		for v := range tables {
			if !read[v] {
				continue // no new lookup admission or graph activation
			}
			if c.staticStringInt64Maps == nil {
				c.staticStringInt64Maps = map[*types.Var]bool{}
			}
			c.staticStringInt64Maps[v] = true
			c.staticStringMapLookupOrder = true
		}
	}
	if len(c.staticStringInt64Maps) != 0 {
		// An untyped compiler linker alias could bypass inventory of
		// reads/writes under the typed Go declaration.
		for _, path := range c.keys() {
			for _, file := range c.pkgs[path].Files {
				for _, group := range file.Comments {
					for _, comment := range group.List {
						if strings.HasPrefix(comment.Text, "//go:linkname") {
							c.bad(comment.Pos(), "unsupported", staticStringInt64MapFeature+" does not admit linker aliases")
						}
					}
				}
			}
		}
	}
}

func staticStringInt64IndexRead(ix *ast.IndexExpr, up map[ast.Node]ast.Node) bool {
	x := fixtureOuter(ix, up)
	switch n := up[x].(type) {
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == x {
				return false
			}
		}
	case *ast.RangeStmt:
		return n.Key != x && n.Value != x
	case *ast.IncDecStmt:
		return n.X != x
	case *ast.UnaryExpr:
		return n.X != x || n.Op != token.AND
	}
	return true
}
