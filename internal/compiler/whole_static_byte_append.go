package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Whole slices of a non-pointer fixed array have no dynamic bounds. Limit
// this sibling-order proof to the whole-array append path that already
// stages an immutable, bounded package-byte array into a fresh nil
// destination (also selecting the existing typed-nil graph fences), not ordinary slices,
// bound expressions, addressable local backing, fields or dereferences.
func (c *Compiler) collectWholeStaticByteAppends() {
	if !c.bytesLexCompareOrder || c.heapClasses == "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{p: p, c: c}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok || !typedNilByteAppend(p, call) || !exactFixtureBytes(p.Info.TypeOf(call)) {
					return true
				}
				view, ok := ast.Unparen(call.Args[1]).(*ast.SliceExpr)
				if !ok || view.Slice3 || view.Low != nil || view.High != nil || view.Max != nil {
					return true
				}
				id, ok := ast.Unparen(view.X).(*ast.Ident)
				if !ok {
					return true
				}
				v := e.globalVar(id)
				if v == nil || v.Pkg() != p.Type || v.Exported() {
					return true
				}
				arr, ok := v.Type().(*types.Array)
				if !ok || arr.Len() > 64 || !types.Identical(arr.Elem(), types.Typ[types.Byte]) {
					return true
				}
				if c.wholeStaticByteAppends == nil {
					c.wholeStaticByteAppends = map[*ast.SliceExpr]bool{}
				}
				c.wholeStaticByteAppends[view] = true
				return true
			})
		}
	}
	if len(c.wholeStaticByteAppends) != 0 {
		c.rejectWholeByteGraphArrayShadows()
	}
}

// A Go file emits a Rust leaf module. A local Go binding in that file
// cannot shadow one of its Rust statics, but siblings reference the array
// by a qualified package path. Refuse just the underlying same-leaf name
// collision instead of rejecting an independent binding in another file.
func (c *Compiler) rejectWholeByteGraphArrayShadows() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			names := make(map[string]bool)
			for _, d := range f.Decls {
				decl, ok := d.(*ast.GenDecl)
				if !ok || decl.Tok != token.VAR {
					continue
				}
				for _, spec := range decl.Specs {
					for _, id := range spec.(*ast.ValueSpec).Names {
						v, ok := p.Info.Defs[id].(*types.Var)
						if !ok || id.Name == "_" || v.Parent() != p.Type.Scope() {
							continue
						}
						if _, ok := v.Type().(*types.Array); ok {
							names[id.Name] = true
						}
					}
				}
			}
			if len(names) == 0 {
				continue
			}
			walkLeafLocalBindings(p, f, func(local *types.Var) {
				if names[local.Name()] {
					c.bad(local.Pos(), "unsupported", "lexical shadow of a package array is not lowered in the same leaf with whole static byte appends")
				}
			})
		}
	}
}
