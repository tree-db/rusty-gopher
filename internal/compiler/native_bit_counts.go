package compiler

import (
	"go/ast"
	"go/types"
)

type nativeBitCount uint8

const (
	nativeOnesCount8 nativeBitCount = 1 << iota
	nativeWordLen
	nativeOnesCount64
	nativeTrailingZeros64
)

func (e Emitter) nativeBitCountCall(n *ast.CallExpr) nativeBitCount {
	if !e.c.hasStandardAuditBits || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return 0
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "math/bits" || f != f.Pkg().Scope().Lookup(f.Name()) {
		return 0
	}
	var op nativeBitCount
	var input types.BasicKind
	switch f.Name() {
	case "OnesCount8":
		op, input = nativeOnesCount8, types.Uint8
	case "Len":
		op, input = nativeWordLen, types.Uint
	case "OnesCount64":
		op, input = nativeOnesCount64, types.Uint64
	case "TrailingZeros64":
		op, input = nativeTrailingZeros64, types.Uint64
	default:
		return 0
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != 1 ||
		s.Results().Len() != 1 || !types.Identical(s.Params().At(0).Type(), types.Typ[input]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
		return 0
	}
	return op
}

func (c *Compiler) collectNativeBitCountOrder() {
	if !c.hasStandardAuditBits || c.pkgs["math/bits"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.nativeBitCountOrder {
					return false
				}
				// Folded constants and type expressions are not emitted.
				// Unlike those, a dead logical operand can still admit new
				// syntax and needs the order proof over the emitted graph.
				if x, ok := n.(ast.Expr); ok {
					t := p.Info.Types[x]
					if t.IsType() || t.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok && e.nativeBitCountCall(call) != 0 {
					c.nativeBitCountOrder = true
					return false
				}
				return true
			})
			if c.nativeBitCountOrder {
				return
			}
		}
	}
}

func (e Emitter) emitNativeBitCount(n *ast.CallExpr, op nativeBitCount) string {
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, "native bit count argument mixes calls with potentially trapping operands")
	}
	// The bit operation itself cannot trap, but do not change the Go
	// call classification: its argument can read, call, or trap.
	e.c.usesNativeBitCounts |= op
	audit := func(kind auditedStdlibCall) string {
		if e.c.stdlibCallAudit != nil {
			return e.markStdlibCallSite(n, kind)
		}
		return ""
	}
	if op == nativeOnesCount8 {
		return "{" + audit(stdlibBitsOnesCount8) + " i64::from(u8::count_ones(" +
			e.eval(n.Args[0], types.Typ[types.Uint8]) + ")) }"
	}
	if op == nativeOnesCount64 || op == nativeTrailingZeros64 {
		method := "count_ones"
		if op == nativeTrailingZeros64 {
			method = "trailing_zeros"
		}
		return "{ i64::from(u64::" + method + "(" + e.eval(n.Args[0], types.Typ[types.Uint64]) + ")) }"
	}
	// The loader only accepts Go amd64. This intentionally uses its
	// 64-bit uint rather than Rust's platform-sized usize.
	return "{" + audit(stdlibBitsLen) + " i64::from(64 - u64::leading_zeros(" +
		e.eval(n.Args[0], types.Typ[types.Uint]) + ")) }"
}
