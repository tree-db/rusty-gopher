package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const parallelIntSliceRowFeature = "parallel stores to one plain integer slice row"

// Both places address the very same row of a plain local [][]int.
// Allow only integer constants and direct, unaddressed local int reads
// for the indices and values. This proves that staging the two separate
// row headers, indices and values introduces no intervening call or effect.
func plainIntSliceRowPair(p *Package, n *ast.AssignStmt, addressed map[*types.Var]bool) bool {
	if n.Tok != token.ASSIGN || len(n.Lhs) != 2 || len(n.Rhs) != 2 {
		return false
	}
	local := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, ok := p.Info.Uses[id].(*types.Var)
		if !ok || v.IsField() || v.Pkg() != p.Type || v.Parent() == nil ||
			v.Parent() == p.Type.Scope() || addressed[v] {
			return nil
		}
		return v
	}
	integer := func(x ast.Expr) (*types.Var, constant.Value) {
		q := ast.Unparen(x)
		if t := p.Info.Types[q]; t.Value != nil && t.Value.Kind() == constant.Int &&
			(t.Type == types.Typ[types.Int] || t.Type == types.Typ[types.UntypedInt]) {
			if _, exact := constant.Int64Val(t.Value); exact {
				return nil, t.Value
			}
		}
		if v := local(q); v != nil && v.Type() == types.Typ[types.Int] {
			return v, nil
		}
		return nil, nil
	}
	var outer, rowVar *types.Var
	var rowConst constant.Value
	for i, lhs := range n.Lhs {
		cell, ok := ast.Unparen(lhs).(*ast.IndexExpr)
		if !ok {
			return false
		}
		row, ok := ast.Unparen(cell.X).(*ast.IndexExpr)
		if !ok {
			return false
		}
		matrix := local(row.X)
		if matrix == nil {
			return false
		}
		rows, ok := matrix.Type().(*types.Slice)
		if !ok {
			return false
		}
		inner, ok := rows.Elem().(*types.Slice)
		if !ok || inner.Elem() != types.Typ[types.Int] {
			return false
		}
		v, c := integer(row.Index)
		if v == nil && c == nil {
			return false
		}
		if i == 0 {
			outer, rowVar, rowConst = matrix, v, c
		} else if matrix != outer || v != rowVar || (v == nil && !constant.Compare(c, token.EQL, rowConst)) {
			return false
		}
		if v, c := integer(cell.Index); v == nil && c == nil {
			return false
		}
		if v, c := integer(n.Rhs[i]); v == nil && c == nil {
			return false
		}
	}
	return true
}

func plainIntSliceRowStores(p *Package, f *ast.FuncDecl) []*ast.AssignStmt {
	if f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
		return nil
	}
	var candidates []*ast.AssignStmt
	addressed := map[*types.Var]bool{}
	closure := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			closure = true
			return false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
					if v, ok := p.Info.Uses[id].(*types.Var); ok {
						addressed[v] = true
					}
				}
			}
		case *ast.AssignStmt:
			if x.Tok == token.ASSIGN && len(x.Lhs) == 2 && len(x.Rhs) == 2 {
				candidates = append(candidates, x)
			}
		}
		return true
	})
	if closure {
		return nil
	}
	var site []*ast.AssignStmt
	for _, n := range candidates {
		if plainIntSliceRowPair(p, n, addressed) {
			site = append(site, n)
		}
	}
	return site
}

func (c *Compiler) collectParallelIntSliceRows() {
	c.parallelIntSliceRows = map[*ast.AssignStmt]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				if f, ok := decl.(*ast.FuncDecl); ok {
					for _, site := range plainIntSliceRowStores(p, f) {
						c.parallelIntSliceRows[site] = true
					}
				}
			}
		}
	}
}
