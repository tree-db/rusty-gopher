package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Find only an immediate element of an exact [][]byte literal in typed,
// retained test source. Do not change the normal append runtime or any
// production rules. The motivating third element of a literal may still
// panic on subslice bounds: only a prior wholly fresh append is certified.
func (c *Compiler) collectFreshLiteralTestAppends() {
	if !c.bytesLexCompareOrder || c.heapClasses == "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{p: p, c: c}
		for _, f := range p.Files {
			at := c.fs.File(f.Pos())
			if at == nil || !strings.HasSuffix(at.Name(), "_test.go") {
				continue
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				t, ok := p.Info.TypeOf(lit).(*types.Slice)
				if !ok || !exactFixtureBytes(t.Elem()) {
					return true
				}
				for _, element := range lit.Elts {
					call, ok := ast.Unparen(element).(*ast.CallExpr)
					if !ok || !freshConstantStringByteAppend(p, call) {
						continue
					}
					if c.freshLiteralTestAppends == nil {
						c.freshLiteralTestAppends = map[*ast.CallExpr]bool{}
					}
					c.freshLiteralTestAppends[call] = true
				}
				return true
			})
		}
	}
}

// In this early compiler proof an append normally counts as an unordered
// effect because it can modify the destination's live backing. A conversion
// of a constant Go string creates fresh, private byte storage. Appending
// bounded constant byte values changes only that newly created storage;
// neither evaluating these operands nor updating the result can observe or
// change sibling storage. No evaluated bound, alias, variadic spread, named
// slice, or user-defined call is part of the proof.
func freshConstantStringByteAppend(p *Package, call *ast.CallExpr) bool {
	fn, ok := call.Fun.(*ast.Ident)
	if !ok || p.Info.Uses[fn] != types.Universe.Lookup("append") ||
		call.Ellipsis.IsValid() || len(call.Args) < 2 || len(call.Args) > 17 ||
		!exactFixtureBytes(p.Info.TypeOf(call)) {
		return false
	}
	dst, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || len(dst.Args) != 1 || dst.Ellipsis.IsValid() ||
		!p.Info.Types[dst.Fun].IsType() || !exactFixtureBytes(p.Info.TypeOf(dst)) {
		return false
	}
	str := p.Info.Types[dst.Args[0]].Value
	if str == nil || str.Kind() != constant.String || len(constant.StringVal(str)) > 256 {
		return false
	}
	for _, arg := range call.Args[1:] {
		v := p.Info.Types[arg].Value
		if v == nil || v.Kind() != constant.Int {
			return false
		}
		b, exact := constant.Uint64Val(v)
		if !exact || b > 255 {
			return false
		}
	}
	return true
}
