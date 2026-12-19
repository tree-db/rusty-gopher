package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Check only direct method calls on the actual testing.T type with an
// exact ordinary []string operand standing for bare %#q. This avoids
// implicit Formatter dispatch, interface boxes and dynamic formats.
func directSharpStringSliceDiagnostic(p *Package, n *ast.CallExpr) bool {
	if len(n.Args) < 2 || n.Ellipsis.IsValid() {
		return false
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || !standardTestT(p.Info.TypeOf(sel.X)) {
		return false
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" {
		return false
	}
	switch m.Obj().Name() {
	case "Errorf", "Fatalf", "Logf":
	default:
		return false
	}
	tv := p.Info.Types[n.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}
	f := constant.StringVal(tv.Value)
	found := false
	arg := 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		d, why := readFormatDirective(f, i+1, true)
		if why != "" {
			return false
		}
		i = d.end
		if d.verb == '%' {
			continue
		}
		if arg >= len(n.Args) {
			return false
		}
		found = found || d.sharp && d.verb == 'q' && testStringSlice(p.Info.TypeOf(n.Args[arg]))
		arg++
	}
	return found && arg == len(n.Args)
}

func (c *Compiler) collectSharpStringSliceOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if x, ok := n.(ast.Expr); ok {
					if tv := p.Info.Types[x]; tv.IsType() || tv.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok && directSharpStringSliceDiagnostic(p, call) {
					c.sharpStringSliceOrder = true
				}
				return !c.sharpStringSliceOrder
			})
			if c.sharpStringSliceOrder {
				return
			}
		}
	}
}
