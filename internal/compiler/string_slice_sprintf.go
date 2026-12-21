package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const stringSliceSprintfFeature = "plain string-slice fmt.Sprintf"

// Bare %s in stock fmt formats an unnamed []string by applying %s to each
// element and placing the raw spellings between brackets and spaces. Admit
// only direct Sprintf calls whose substitutions are all stable local reads.
// Mixed arguments, width, precision, indexes and named types remain outside.
func ordinaryStringSliceSprintf(c *Compiler, p *Package, call *ast.CallExpr) bool {
	if len(call.Args) < 2 || !workerStockCall(c, p, call, "fmt", "Sprintf") {
		return false
	}
	format, ok := workerConstString(p, call.Args[0])
	if !ok {
		return false
	}
	arg := 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i >= len(format) {
			return false
		}
		switch format[i] {
		case '%':
		case 's':
			if arg >= len(call.Args) || localBuiltinSliceReadKind(p, call.Args[arg]) != types.String {
				return false
			}
			arg++
		default:
			return false
		}
	}
	return arg > 1 && arg == len(call.Args)
}

func (c *Compiler) collectOrdinaryStringSliceSprintf() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					if call, ok := node.(*ast.CallExpr); ok && ordinaryStringSliceSprintf(c, p, call) {
						if c.stringSliceSprintfCalls == nil {
							c.stringSliceSprintfCalls = make(map[*ast.CallExpr]bool)
						}
						c.stringSliceSprintfCalls[call] = true
					}
					return true
				})
			}
		}
	}
}
