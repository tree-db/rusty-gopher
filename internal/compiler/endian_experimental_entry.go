package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// EXPERIMENTAL: transfer a guaranteed byte prefix into a closed,
// unexported direct-call leaf. Every typed source reference to that leaf
// must be a direct call and every such call must have a verified positive
// bound. Unknown control flow, closures, missing typed call proofs or
// linkname/assembly declarations cannot furnish a precondition.
func (c *Compiler) collectClosedEndianEntryBounds() {
	if !c.hasStandardAuditBinary || !c.proveClosedByteWindows {
		return
	}
	type leaf struct {
		decl  *ast.FuncDecl
		param *types.Var
		index int
		min   int64
		seen  bool
		bad   bool
	}
	leaves := map[*types.Func]*leaf{}
	calls := map[*ast.Ident][]int64{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, comment := range file.Comments {
				for _, line := range comment.List {
					if strings.HasPrefix(line.Text, "//go:linkname") {
						return
					}
				}
			}
			for _, raw := range file.Decls {
				decl, ok := raw.(*ast.FuncDecl)
				if !ok || decl.Body == nil || decl.Recv != nil || ast.IsExported(decl.Name.Name) || decl.Name.Name == "init" || len(decl.Body.List) != 1 {
					continue
				}
				f, ok := p.Info.Defs[decl.Name].(*types.Func)
				if !ok {
					continue
				}
				s := f.Type().(*types.Signature)
				if s.TypeParams().Len() != 0 || s.Variadic() {
					continue
				}
				ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
				if !ok {
					continue
				}
				for i := 0; i < s.Params().Len(); i++ {
					v := s.Params().At(i)
					if !goBytes(v.Type()) || !byteHeaderDoesNotEscape(p, decl.Body, v) {
						continue
					}
					direct := false
					ast.Inspect(ret, func(n ast.Node) bool {
						c, ok := n.(*ast.CallExpr)
						if ok && e.exactEndianReadWidth(c) > 0 {
							x := ast.Unparen(c.Args[0])
							if q, ok := x.(*ast.SliceExpr); ok {
								x = ast.Unparen(q.X)
							}
							if y, ok := x.(*ast.Ident); ok && p.Info.Uses[y] == v {
								direct = true
							}
						}
						return !direct
					})
					if direct {
						leaves[f] = &leaf{decl: decl, param: v, index: i}
						break
					}
				}
			}
		}
	}
	if len(leaves) == 0 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Body == nil {
					continue
				}
				need, bad := false, false
				ast.Inspect(d.Body, func(n ast.Node) bool {
					switch q := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.Ident:
						if fn, ok := p.Info.Uses[q].(*types.Func); ok && leaves[fn] != nil {
							need = true
						}
					case *ast.BranchStmt:
						if q.Label != nil || q.Tok.String() == "goto" {
							bad = true
						}
					}
					return !bad
				})
				if !need || bad {
					continue
				}
				plan := freshEndianProof(e, d.Body)
				plan.witnessCalls = calls
				plan.block(d.Body.List, newEndianBounds(), true)
			}
			for id, obj := range p.Info.Uses {
				if id.Pos() < file.Pos() || id.Pos() > file.End() {
					continue
				}
				f, ok := obj.(*types.Func)
				if !ok || leaves[f] == nil {
					continue
				}
				l := leaves[f]
				values, proved := calls[id]
				if !proved || len(values) <= l.index || values[l.index] <= 0 {
					l.bad = true
					continue
				}
				offered := values[l.index]
				if !l.seen || offered < l.min {
					l.min = offered
				}
				l.seen = true
			}
		}
	}
	for _, l := range leaves {
		if l.seen && !l.bad {
			if c.closedEndianEntryBounds == nil {
				c.closedEndianEntryBounds = map[*ast.BlockStmt]endianPrefixesExperimental{}
			}
			c.closedEndianEntryBounds[l.decl.Body] = endianPrefixesExperimental{l.param: l.min}
		}
	}
}

type endianPrefixesExperimental map[*types.Var]int64
