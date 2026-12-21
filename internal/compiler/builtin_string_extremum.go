package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const stringExtremumFeature = "string min/max"
const stringExtremumOrderDiagnostic = stringExtremumFeature + " graph mixes calls with potentially trapping operands"

func stringExtremumBuiltin(p *Package, n *ast.CallExpr) string {
	if n.Ellipsis.IsValid() || len(n.Args) == 0 || p.Info.Types[n].Value != nil ||
		!types.Identical(p.Info.TypeOf(n), types.Typ[types.String]) {
		return ""
	}
	return extremumBuiltin(p, n)
}

func stringExtremumOperand(p *Package, x ast.Expr) bool {
	t := p.Info.TypeOf(x)
	if !types.Identical(t, types.Typ[types.String]) && !types.Identical(t, types.Typ[types.UntypedString]) {
		return false
	}
	leaf := func(arg ast.Expr) bool {
		arg = ast.Unparen(arg)
		if p.Info.Types[arg].Value != nil {
			return true
		}
		if id, ok := arg.(*ast.Ident); ok {
			v, _ := p.Info.Uses[id].(*types.Var)
			return v != nil && !v.IsField() && v.Pkg() != nil && v.Parent() != v.Pkg().Scope()
		}
		return false
	}
	if leaf(x) {
		return true
	}
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if input := runeScalarTextInput(p, call); input != nil {
			return leaf(input)
		}
	}
	return false
}

// Decide support from the selected typed bodies before any evaluation-order
// check can visit callers. An unadmitted call never activates this graph.
func (c *Compiler) collectBuiltinStringExtrema() {
	c.stringExtrema = map[*ast.CallExpr]string{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" || fn.Name.Name == "_" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, literal := node.(*ast.FuncLit); literal {
						return false
					}
					call, ok := node.(*ast.CallExpr)
					if !ok {
						return true
					}
					builtin := stringExtremumBuiltin(p, call)
					if builtin == "" {
						return true
					}
					for _, arg := range call.Args {
						if !stringExtremumOperand(p, arg) {
							return true
						}
					}
					c.stringExtrema[call] = builtin
					return true
				})
			}
		}
	}
}

func (e Emitter) builtinStringExtremum(n *ast.CallExpr, builtin string) string {
	if e.c.stringExtrema[n] != builtin {
		e.reject(n, "string min/max requires a checked production call with inert operands")
	}
	e.checkSiblingTrapOrder(n.Args, stringExtremumFeature+" operands mix calls with potentially trapping operands")
	if len(n.Args) == 1 {
		return e.eval(n.Args[0], types.Typ[types.String])
	}
	cmp := "<"
	if builtin == "max" {
		cmp = ">"
	}
	var out strings.Builder
	out.WriteString("{ let mut _g_extreme = " + e.eval(n.Args[0], types.Typ[types.String]) + ";")
	for _, arg := range n.Args[1:] {
		out.WriteString(" let _g_candidate = " + e.eval(arg, types.Typ[types.String]) + "; if _g_candidate.bytes() " + cmp + " _g_extreme.bytes() { _g_extreme = _g_candidate; }")
	}
	return out.String() + " _g_extreme }"
}
