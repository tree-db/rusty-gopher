package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const nativePrintfFeature = "native literal fmt.Printf stdout"

// Recognize the opaque standard binding, not a function value, a shadowed
// package, or a rebuilt fmt package. The response tuple is not observable
// because preflight only records direct expression-statement calls.
func (e Emitter) nativePrintfBinding(n *ast.CallExpr) bool {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Printf" ||
		f.Pkg().Scope().Lookup("Printf") != f || e.c.pkgs["fmt"] != nil {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && s.Variadic() && s.Params().Len() == 2 && s.Results().Len() == 2 &&
		types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) &&
		types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) &&
		types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) && goError(s.Results().At(1).Type())
}

func (c *Compiler) collectNativePrintfs() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.nativePrintfs = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, closure := node.(*ast.FuncLit); closure {
						return false
					}
					if stmt, ok := node.(*ast.ExprStmt); ok {
						if n, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && e.nativePrintfBinding(n) {
							c.nativePrintfs[n] = scope
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitNativePrintf(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" || e.c.nativePrintfs[n] == nil {
		return ""
	}
	scope := e.c.nativePrintfs[n]
	// Do not move a mutable read relative to a sibling's call. Individual
	// trap/effect ordering is also checked by the shared formatter.
	if len(n.Args) > 2 {
		scope.prepare(e)
		for _, a := range n.Args[1:] {
			if !scope.stable(e, a) && !scope.directCall(e, a) &&
				!(e.c.closedValueIfaceOrder && stableClosedValueField(e, scope, a)) {
				e.reject(a, nativePrintfFeature+" with multiple operands requires stable local values or direct calls over them")
			}
		}
	}
	return "{ let _g_printf_bytes = " + e.formatBytes(n, false) +
		"; use std::io::Write as _; let mut _g_printf_stdout = std::io::stdout().lock(); " +
		"let _ = _g_printf_stdout.write_all(&_g_printf_bytes); let _ = _g_printf_stdout.flush(); }\n"
}
