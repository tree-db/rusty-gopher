package main

import (
	"encoding/json"
	"go/ast"
	"go/types"
)

// Resolve the actual opaque Go builtin bits API, not a package/method
// with matching spelling or a selected source implementation.
func (e Emitter) exactBitsRotate64(n *ast.CallExpr) bool {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "math/bits" || f != f.Pkg().Scope().Lookup("RotateLeft64") ||
		len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return false
	}
	s, ok := f.Type().(*types.Signature)
	return ok && s.Recv() == nil && !s.Variadic() && s.Params().Len() == 2 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), types.Typ[types.Uint64]) &&
		types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) &&
		types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint64])
}

// Resolve actual evaluated typed calls before emitting any selected package.
// Ordinary callers can reach a newly admitted adapter through a later-file
// helper or another selected package, with no local adapter syntax at all.
func (c *Compiler) collectBitsRotate64Order() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.bitsRotate64Order {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && e.exactBitsRotate64(call) {
					c.bitsRotate64Order = true
					return false
				}
				return true
			})
			if c.bitsRotate64Order {
				return
			}
		}
	}
}

func (e Emitter) emitBitsRotate64(n *ast.CallExpr) string {
	e.checkSiblingTrapOrder(n.Args, "bit rotation arguments mix calls with potentially trapping operands")
	e.c.usesRotate64 = true
	return "{" + e.lowerBitsRotateOperand(n) + " let _g_bits_value: u64 = " + e.eval(n.Args[0], types.Typ[types.Uint64]) +
		"; let _g_bits_count: i64 = " + e.eval(n.Args[1], types.Typ[types.Int]) +
		"; _g_bits_value.rotate_left((_g_bits_count as u32) & 63) }"
}

func (c *Compiler) recordNativeBits() {
	if !c.usesRotate64 && !c.usesBitsTrailingZeros8 && c.usesNativeBitCounts == 0 {
		return
	}
	key := "go2rust-stdlib-adapters.json"
	var stamp struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[key]; len(old) != 0 {
		if err := json.Unmarshal(old, &stamp); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	if c.usesRotate64 {
		stamp.Provided = append(stamp.Provided, "math/bits.RotateLeft64 (native Rust modulo-64 rotation)")
	}
	if c.usesBitsTrailingZeros8 {
		stamp.Provided = append(stamp.Provided, "math/bits.TrailingZeros8 (native Rust unsigned byte trailing zeros)")
	}
	if c.usesNativeBitCounts&nativeOnesCount8 != 0 {
		stamp.Provided = append(stamp.Provided, "math/bits.OnesCount8 (native Rust unsigned byte population count)")
	}
	if c.usesNativeBitCounts&nativeWordLen != 0 {
		stamp.Provided = append(stamp.Provided, "math/bits.Len (native Rust 64-bit unsigned word length)")
	}
	raw, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[key] = append(raw, '\n')
}
