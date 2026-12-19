package compiler

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

// Resolve the actual opaque Go builtin bits API, not a package/method
// with matching spelling or a selected source implementation.
func (e Emitter) exactBitsRotateWidth(n *ast.CallExpr) int {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "math/bits" || f != f.Pkg().Scope().Lookup(f.Name()) ||
		len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return 0
	}
	var width int
	var kind types.BasicKind
	switch f.Name() {
	case "RotateLeft32":
		if !e.c.hasStandardAuditBits {
			return 0
		}
		width, kind = 32, types.Uint32
	case "RotateLeft64":
		width, kind = 64, types.Uint64
	default:
		return 0
	}
	s, ok := f.Type().(*types.Signature)
	if !ok || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[kind]) ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[kind]) {
		return 0
	}
	return width
}

// Resolve actual evaluated typed calls before emitting any selected package.
// Ordinary callers can reach a newly admitted adapter through a later-file
// helper or another selected package, with no local adapter syntax at all.
func (c *Compiler) collectBitsRotateOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.bitsRotateOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok && e.exactBitsRotateWidth(call) != 0 {
					c.bitsRotateOrder = true
					return false
				}
				return true
			})
			if c.bitsRotateOrder {
				return
			}
		}
	}
}

// A native fixed-width rotation with total scalar operand expressions
// has no own trap or storage mutation. Keep every unproven argument
// on the existing lexical call/trap path.
func (e Emitter) totalBitsRotate(n *ast.CallExpr) bool {
	if !e.c.hasNativeRotate32Graph || !e.c.hasStandardAuditBits || e.exactBitsRotateWidth(n) == 0 {
		return false
	}
	var total func(ast.Expr) bool
	total = func(arg ast.Expr) bool {
		arg = ast.Unparen(arg)
		t := e.p.Info.TypeOf(arg)
		if t == nil {
			return false
		}
		b, _ := types.Unalias(t).Underlying().(*types.Basic)
		if b == nil || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
			return false
		}
		if e.p.Info.Types[arg].Value != nil {
			return true
		}
		switch x := arg.(type) {
		case *ast.Ident:
			v, _ := e.p.Info.ObjectOf(x).(*types.Var)
			return v != nil && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope()
		case *ast.UnaryExpr:
			return (x.Op == token.ADD || x.Op == token.SUB || x.Op == token.XOR) && total(x.X)
		case *ast.BinaryExpr:
			switch x.Op {
			case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT:
				return total(x.X) && total(x.Y)
			}
		}
		return false
	}
	return total(n.Args[0]) && total(n.Args[1])
}

func (e Emitter) emitBitsRotate(n *ast.CallExpr, width int) string {
	e.checkSiblingTrapOrder(n.Args, "bit rotation arguments mix calls with potentially trapping operands")
	kind := types.Uint64
	if width == 32 {
		kind = types.Uint32
		e.c.usesRotate32 = true
	} else {
		e.c.usesRotate64 = true
	}
	return "{" + e.lowerBitsRotateOperand(n, width) + " let _g_bits_value: u" + strconv.Itoa(width) + " = " +
		e.eval(n.Args[0], types.Typ[kind]) + "; let _g_bits_count: i64 = " + e.eval(n.Args[1], types.Typ[types.Int]) +
		"; _g_bits_value.rotate_left((_g_bits_count as u32) & " + strconv.Itoa(width-1) + ") }"
}

func (c *Compiler) recordNativeBits() {
	if !c.usesRotate64 && !c.usesRotate32 && !c.usesBitsTrailingZeros8 && c.usesNativeBitCounts == 0 {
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
	if c.usesRotate32 {
		stamp.Provided = append(stamp.Provided, "math/bits.RotateLeft32 (native Rust modulo-32 rotation)")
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
	if c.usesNativeBitCounts&nativeOnesCount64 != 0 {
		stamp.Provided = append(stamp.Provided, "math/bits.OnesCount64 (native Rust unsigned word population count)")
	}
	if c.usesNativeBitCounts&nativeTrailingZeros64 != 0 {
		stamp.Provided = append(stamp.Provided, "math/bits.TrailingZeros64 (native Rust unsigned word trailing zeros)")
	}
	raw, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[key] = append(raw, '\n')
}

// The new width can admit a Go file even at an unevaluated site.
// Activate the inherited operand proof before lowering any such graph.
func (c *Compiler) collectNativeRotate32Source() {
	if !c.hasStandardAuditBits {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if q, ok := n.(*ast.CallExpr); ok && e.exactBitsRotateWidth(q) == 32 {
					c.hasNativeRotate32Graph = true
					c.bitsRotateOrder = true
				}
				return !c.hasNativeRotate32Graph
			})
			if c.hasNativeRotate32Graph {
				return
			}
		}
	}
}
