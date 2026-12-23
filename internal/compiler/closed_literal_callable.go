package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A private package variable whose only initializer is one closed, total
// literal and whose only uses are direct calls never needs a mutable Rust
// function slot. Keep the callable physically in the original Go file.
type closedLiteralCallable struct {
	binding *types.Var
	result  *types.Basic
	value   ast.Expr
}

type closedLiteralCallables struct {
	decls map[*ast.ValueSpec]*closedLiteralCallable
	calls map[*ast.CallExpr]*closedLiteralCallable
}

func plainCallableResult(t types.Type) *types.Basic {
	v, ok := t.(*types.Basic)
	if !ok || v != types.Typ[types.Int] && v != types.Typ[types.Bool] {
		return nil
	}
	return v
}

func proveClosedLiteralCallable(p *Package, row *ast.ValueSpec) *closedLiteralCallable {
	if len(row.Names) != 1 || len(row.Values) != 1 {
		return nil
	}
	v, _ := p.Info.Defs[row.Names[0]].(*types.Var)
	lit, _ := ast.Unparen(row.Values[0]).(*ast.FuncLit)
	if v == nil || v.Name() == "_" || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() ||
		lit == nil || lit.Body == nil || len(lit.Body.List) == 0 || len(lit.Body.List) > 8 {
		return nil
	}
	sig, _ := v.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(p.Info.TypeOf(lit), sig) {
		return nil
	}
	result := plainCallableResult(sig.Results().At(0).Type())
	tail := len(lit.Body.List) - 1
	ret, _ := lit.Body.List[tail].(*ast.ReturnStmt)
	if result == nil || ret == nil || len(ret.Results) != 1 || p.Info.Types[ret.Results[0]].Value == nil {
		return nil
	}
	for _, stmt := range lit.Body.List[:tail] {
		d, _ := stmt.(*ast.DeclStmt)
		if d == nil {
			return nil
		}
		g, _ := d.Decl.(*ast.GenDecl)
		if g == nil || g.Tok != token.TYPE || len(g.Specs) != 1 {
			return nil
		}
		td := g.Specs[0].(*ast.TypeSpec)
		o, _ := p.Info.Defs[td.Name].(*types.TypeName)
		if td.Assign.IsValid() || td.TypeParams != nil || o == nil ||
			o.Pkg() != p.Type || o.Parent() == p.Type.Scope() || plainCallableResult(p.Info.TypeOf(td.Type)) == nil {
			return nil
		}
	}
	return &closedLiteralCallable{v, result, ret.Results[0]}
}

func (c *Compiler) collectClosedLiteralCallables() {
	if c.rustLayout != nil || c.closedPackageInit != nil || c.stdlibCallAudit != nil || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 ||
			len(p.Files[0].Imports) != 0 || p.Type.Scope().Lookup("main") == nil {
			return
		}
		f := p.Files[0]
		for _, g := range f.Comments {
			for _, comment := range g.List {
				if len(comment.Text) >= 5 && comment.Text[:5] == "//go:" {
					return
				}
			}
		}
		possible := map[*types.Var]*ast.ValueSpec{}
		plans := map[*types.Var]*closedLiteralCallable{}
		for _, d := range f.Decls {
			if fn, _ := d.(*ast.FuncDecl); fn != nil && fn.Recv == nil && fn.Name.Name == "init" {
				return
			}
			g, _ := d.(*ast.GenDecl)
			if g == nil || g.Tok != token.VAR {
				continue
			}
			for _, raw := range g.Specs {
				row := raw.(*ast.ValueSpec)
				if q := proveClosedLiteralCallable(p, row); q != nil {
					possible[q.binding] = row
					plans[q.binding] = q
				}
			}
		}
		if len(plans) == 0 {
			return
		}
		uses := map[*ast.Ident]*ast.CallExpr{}
		block := map[*ast.CallExpr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt:
				block[x.Call] = true
			case *ast.DeferStmt:
				block[x.Call] = true
			case *ast.CallExpr:
				if id, _ := ast.Unparen(x.Fun).(*ast.Ident); id != nil &&
					len(x.Args) == 0 && !x.Ellipsis.IsValid() && !block[x] {
					v, _ := p.Info.Uses[id].(*types.Var)
					if q := plans[v]; q != nil && types.Identical(p.Info.TypeOf(x), q.result) {
						uses[id] = x
					}
				}
			}
			return true
		})
		direct := map[*types.Var][]*ast.CallExpr{}
		reject := map[*types.Var]bool{}
		for id, raw := range p.Info.Uses {
			v, _ := raw.(*types.Var)
			if plans[v] == nil {
				continue
			}
			if site := uses[id]; site != nil {
				direct[v] = append(direct[v], site)
			} else {
				reject[v] = true
			}
		}
		// Package initializers do not use this command route. Admissions in
		// their demand graph require the separate checked startup profile.
		for _, row := range p.Info.InitOrder {
			ast.Inspect(row.Rhs, func(n ast.Node) bool {
				id, _ := n.(*ast.Ident)
				if id != nil {
					if v, _ := p.Info.Uses[id].(*types.Var); plans[v] != nil {
						reject[v] = true
					}
				}
				return true
			})
		}
		out := &closedLiteralCallables{
			decls: map[*ast.ValueSpec]*closedLiteralCallable{},
			calls: map[*ast.CallExpr]*closedLiteralCallable{},
		}
		for v, q := range plans {
			if reject[v] || len(direct[v]) == 0 {
				continue
			}
			out.decls[possible[v]] = q
			for _, site := range direct[v] {
				out.calls[site] = q
			}
		}
		if len(out.decls) != 0 {
			c.closedLiteralCallables = out
		}
	}
}

func (e Emitter) closedLiteralCallableDecl(q *closedLiteralCallable) (string, string) {
	n := name(q.binding.Name())
	return "pub(crate) fn " + n + "() -> " + e.basic(q.result, q.value) + " { " +
		e.eval(q.value, q.result) + " }\n", n
}
