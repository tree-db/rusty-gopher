package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const closedPrintlnAliasFeature = "closed immutable Println alias"

// An imported fmt.Println function value has no user initializer work.
// Erase the package binding only after validating every typed use in all
// parsed files, not by source name or by observing that it starts as Println.
func (c *Compiler) collectClosedPrintlnAliases() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	// A linker alias can let another package refer to private storage without
	// a Go object use. Do not claim closed storage for such a graph.
	for _, key := range c.keys() {
		for _, f := range c.pkgs[key].Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:linkname") {
						return
					}
				}
			}
		}
	}
	c.closedPrintlnDecls = map[*ast.ValueSpec]bool{}
	c.closedPrintlnCalls = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		type alias struct {
			v    *types.Var
			spec *ast.ValueSpec
			bad  *ast.Ident
		}
		var aliases []*alias
		byVar := map[*types.Var]*alias{}
		for _, f := range p.Files {
			if !c.closedPrintlnProductionFile(f) {
				continue
			}
			for _, d := range f.Decls {
				if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
					for _, s := range g.Specs {
						vs := s.(*ast.ValueSpec)
						if vs.Type != nil || len(vs.Names) != 1 || len(vs.Values) != 1 {
							continue
						}
						v, ok := p.Info.Defs[vs.Names[0]].(*types.Var)
						if !ok || v.Name() == "_" || v.Exported() || v.Parent() != p.Type.Scope() {
							continue
						}
						fn := c.standardImportedFunc(p, &ast.CallExpr{Fun: vs.Values[0]})
						if !plainPrintlnIdentity(fn) || !types.Identical(v.Type(), fn.Type()) {
							continue
						}
						a := &alias{v: v, spec: vs}
						aliases = append(aliases, a)
						byVar[v] = a
					}
				}
			}
		}
		if len(aliases) == 0 {
			continue
		}
		e := Emitter{c: c, p: p}
		type direct struct {
			alias *alias
			call  *ast.CallExpr
			scope *plainSlicePrintScope
		}
		var calls []direct
		accepted := map[*ast.Ident]bool{}
		for _, f := range p.Files {
			if !c.closedPrintlnProductionFile(f) {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Name.Name == "init" {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					stmt, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
					if !ok || call.Ellipsis.IsValid() {
						return true
					}
					id, ok := ast.Unparen(call.Fun).(*ast.Ident)
					if !ok {
						return true
					}
					v, _ := p.Info.Uses[id].(*types.Var)
					a := byVar[v]
					if a != nil {
						if valid, _ := e.plainPrintlnArgs(call); valid {
							calls = append(calls, direct{alias: a, call: call, scope: scope})
							accepted[id] = true
						}
					}
					return true
				})
			}
		}
		for id, obj := range p.Info.Uses {
			v, _ := obj.(*types.Var)
			a := byVar[v]
			if a != nil && !accepted[id] && (a.bad == nil || id.Pos() < a.bad.Pos()) {
				a.bad = id
			}
		}
		for _, a := range aliases {
			if a.bad != nil {
				c.bad(a.bad.Pos(), "unsupported", closedPrintlnAliasFeature+" requires only ordinary discarded-result direct calls without rebinding, address taking, escape, spread, or unsupported operands")
			}
		}
		for _, call := range calls {
			c.closedPrintlnDecls[call.alias.spec] = true
			c.closedPrintlnCalls[call.call] = call.scope
		}
	}
}

func (c *Compiler) closedPrintlnProductionFile(f *ast.File) bool {
	physical := c.fs.File(f.Pos())
	return physical != nil && !strings.HasSuffix(physical.Name(), "_test.go")
}
