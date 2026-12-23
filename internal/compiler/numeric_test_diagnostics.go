package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
)

// A nominal integer's String and Error hooks are not used by Go fmt's
// bare decimal %d. An actual Format method may override even this verb.
func (e Emitter) plainNominalDecimal(t types.Type) bool {
	t = types.Unalias(t)
	if n := e.nominalScalar(t); n != nil {
		b := n.Underlying().(*types.Basic)
		return b.Info()&types.IsInteger != 0 && b.Kind() != types.Uintptr &&
			types.NewMethodSet(t).Lookup(nil, "Format") == nil
	}
	return false
}

// Go's bare %#v presents unsigned integers as prefixed hexadecimal,
// even when a named value implements String (but not GoString or
// Formatter). Decimal deliberately does not use String methods.
func (e Emitter) numericTestDirective(d formatDirective, t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	nominal := e.nominalScalar(t) != nil
	if _, builtin := t.(*types.Basic); !builtin && !nominal {
		return ""
	}
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return ""
	}
	methods := types.NewMethodSet(t)
	if methods.Lookup(nil, "Format") != nil {
		return ""
	}
	if d.diagnosticDecimalWidth != 0 || d.diagnosticHexPrecision != 0 {
		if _, builtin := t.(*types.Basic); !builtin {
			return ""
		}
		if d.diagnosticDecimalWidth != 0 {
			return fmt.Sprintf("{:>%d}", d.diagnosticDecimalWidth)
		}
		if b.Info()&types.IsUnsigned != 0 {
			return fmt.Sprintf("{:0%dx}", d.diagnosticHexPrecision)
		}
		return ""
	}
	if d.decimalPadding != 0 {
		if _, builtin := t.(*types.Basic); builtin && d.verb == 'x' && b.Info()&types.IsUnsigned != 0 {
			return fmt.Sprintf("{:0%dx}", d.decimalPadding)
		}
		return ""
	}
	if d.sharpZeroPadding != 0 {
		if _, builtin := t.(*types.Basic); builtin && b.Info()&types.IsUnsigned != 0 {
			// Go applies zero width to digits before adding the prefix.
			return fmt.Sprintf("0x{:0%dx}", d.sharpZeroPadding)
		}
		return ""
	}
	if d.sharp {
		if b.Info()&types.IsUnsigned == 0 {
			return ""
		}
		if d.verb == 'v' && methods.Lookup(nil, "GoString") == nil {
			return "{:#x}"
		}
	} else if d.verb == 'd' && nominal {
		return "{}"
	}
	return ""
}

func (e Emitter) typedTestNumericDiagnostic(n *ast.CallExpr) bool {
	sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return false
	}
	method := e.p.Info.Selections[sel]
	if method == nil || method.Kind() != types.MethodVal || method.Obj().Pkg() == nil || method.Obj().Pkg().Path() != "testing" {
		return false
	}
	switch method.Obj().Name() {
	case "Errorf", "Fatalf", "Logf":
		return true
	}
	return false
}

// Go fmt's bare %g uses default precision -1, the same shortest binary64
// layout already used for the pinned builtin float display. This does not
// authorize float32, named Float64 or arbitrary fmt method dispatch.
func (e Emitter) stockTestGeneralFloat64(n *ast.CallExpr, d formatDirective, t types.Type) bool {
	return e.test && e.c.heapProfileName == heapMode && e.c.pkgs["testing"] == nil &&
		d.verb == 'g' && d.precision == -1 && types.Identical(t, types.Typ[types.Float64]) &&
		e.typedTestNumericDiagnostic(n)
}

// A test-format site can enable helpers in another file; activate the
// graph check up front, including syntax lowered in a dead branch.
func (c *Compiler) collectNumericTestDiagnosticOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.numericTestDiagOrder {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) < 2 || call.Ellipsis.IsValid() {
					return true
				}
				if !e.typedTestNumericDiagnostic(call) {
					return true
				}
				v := p.Info.Types[call.Args[0]].Value
				if v == nil || v.Kind() != constant.String {
					return true
				}
				text := constant.StringVal(v)
				arg := 1
				for i := 0; i < len(text) && arg < len(call.Args); i++ {
					if text[i] != '%' {
						continue
					}
					d, issue := readFormatDirective(text, i+1, true)
					if issue != "" {
						return true
					}
					i = d.end
					if d.verb == '%' {
						continue
					}
					typ := p.Info.TypeOf(call.Args[arg])
					diagnostic := e
					diagnostic.test = true
					if e.numericTestDirective(d, typ) != "" || diagnostic.stockTestGeneralFloat64(call, d, typ) {
						c.numericTestDiagOrder = true
						return false
					}
					arg++
				}
				return true
			})
			if c.numericTestDiagOrder {
				return
			}
		}
	}
}
