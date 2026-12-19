package compiler

import (
	"go/ast"
	"go/types"
)

// Recognize the opaque standard library function, not a similarly named
// method, module package, recompiled dependency or callable variable.
func (e Emitter) exactBitsTrailingZeros8(n *ast.CallExpr) bool {
	if !e.c.hasStandardAuditBits {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "math/bits" || f != f.Pkg().Scope().Lookup("TrailingZeros8") ||
		len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 1 && types.Identical(s.Params().At(0).Type(), types.Typ[types.Uint8]) &&
		s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int])
}

// The callee is total and pure; exempt it from the sibling-storage guard
// only for a constant or a scalar binding, possibly explicitly narrowed.
// Pointer/array/slice reads, arithmetic, and user calls in arguments keep
// the ordinary effect/trap classification. Still visit the binding itself.
func (e Emitter) totalBitsTrailingZeros8(n *ast.CallExpr) bool {
	if !e.c.bitsTrailingZeros8Order || !e.exactBitsTrailingZeros8(n) {
		return false
	}
	arg := ast.Unparen(n.Args[0])
	if e.p.Info.Types[arg].Value != nil {
		return true
	}
	if cast, ok := arg.(*ast.CallExpr); ok && len(cast.Args) == 1 && !cast.Ellipsis.IsValid() &&
		e.p.Info.Types[cast.Fun].IsType() && types.Identical(e.p.Info.TypeOf(cast), types.Typ[types.Uint8]) {
		arg = ast.Unparen(cast.Args[0])
	}
	if id, ok := arg.(*ast.Ident); ok {
		if v, ok := e.p.Info.ObjectOf(id).(*types.Var); ok {
			b, ok := types.Unalias(v.Type()).Underlying().(*types.Basic)
			return ok && b.Info()&types.IsInteger != 0 && b.Kind() != types.Uintptr
		}
	}
	return false
}

func (c *Compiler) collectBitsTrailingZeros8Order() {
	if !c.hasStandardAuditBits || c.pkgs["math/bits"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		hasDirectImport := false
		for _, dep := range p.Type.Imports() {
			if dep.Path() == "math/bits" {
				hasDirectImport = true
				break
			}
		}
		if !hasDirectImport {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.bitsTrailingZeros8Order {
					return false
				}
				// Lowering emits both operands of constant short-circuits
				// even when Rust will never evaluate one. An exact native
				// site there can make an otherwise rejected source graph
				// admissible. Keep the order proof for that entire graph.
				if call, ok := n.(*ast.CallExpr); ok && e.exactBitsTrailingZeros8(call) {
					c.bitsTrailingZeros8Order = true
					return false
				}
				return true
			})
			if c.bitsTrailingZeros8Order {
				return
			}
		}
	}
}

func (e Emitter) emitBitsTrailingZeros8(n *ast.CallExpr) string {
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, "bit trailing-zero argument mixes calls with potentially trapping operands")
	}
	e.c.usesBitsTrailingZeros8 = true
	// Rust's fixed-width intrinsic returns 8 for u8 zero, like Go.
	mark := ""
	if e.c.stdlibCallAudit != nil {
		mark = e.markStdlibCallSite(n, stdlibBitsTrailingZeros8)
	}
	return "{" + mark + " u8::trailing_zeros(" + e.eval(n.Args[0], types.Typ[types.Uint8]) + ") as i64 }"
}
