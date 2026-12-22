package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const stringSliceSprintfFeature = "plain string-slice fmt.Sprintf"
const intSliceSprintfFeature = "plain int-slice decimal fmt.Sprintf"

// Bare %s in stock fmt formats an unnamed []string by applying %s to each
// element and placing the raw spellings between brackets and spaces. Admit
// only direct Sprintf calls whose substitutions are all stable local reads.
// Mixed arguments, width, precision, indexes and named types remain outside.
func ordinaryStringSliceSprintf(c *Compiler, p *Package, call *ast.CallExpr) bool {
	return ordinaryLocalSliceSprintf(c, p, call, 's', types.String)
}

// Bare %d on exact []int uses decimal elements in a space-separated list.
// As above, do not admit mixed operands or reads that can rebind a header.
func ordinaryIntSliceSprintf(c *Compiler, p *Package, call *ast.CallExpr) bool {
	return ordinaryLocalSliceSprintf(c, p, call, 'd', types.Int)
}

func ordinaryLocalSliceSprintf(c *Compiler, p *Package, call *ast.CallExpr, verb byte, elem types.BasicKind) bool {
	if len(call.Args) < 2 || call.Ellipsis.IsValid() || !workerStockCall(c, p, call, "fmt", "Sprintf") {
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
		case verb:
			if arg >= len(call.Args) || localBuiltinSliceReadKind(p, call.Args[arg]) != elem {
				return false
			}
			arg++
		default:
			return false
		}
	}
	return arg > 1 && arg == len(call.Args)
}

func (c *Compiler) collectOrdinarySliceSprintf() {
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
					if call, ok := node.(*ast.CallExpr); ok {
						switch {
						case ordinaryStringSliceSprintf(c, p, call):
							if c.stringSliceSprintfCalls == nil {
								c.stringSliceSprintfCalls = make(map[*ast.CallExpr]bool)
							}
							c.stringSliceSprintfCalls[call] = true
						case ordinaryIntSliceSprintf(c, p, call):
							if c.intSliceSprintfCalls == nil {
								c.intSliceSprintfCalls = make(map[*ast.CallExpr]bool)
							}
							c.intSliceSprintfCalls[call] = true
						}
					}
					return true
				})
			}
		}
	}
}
