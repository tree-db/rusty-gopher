package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

const errorStdoutFeature = "native builtin error stdout"

// Only the already lowered error ABI and builtin scalar neighbors. No
// boxing, arbitrary interface conversion, pointer print or new fmt methods.
func errorPrintlnArgs(p *Package, n *ast.CallExpr) bool {
	hasError := false
	for _, a := range n.Args {
		t := p.Info.TypeOf(a)
		if goError(t) {
			hasError = true
			continue
		}
		if t == nil {
			return false
		}
		b, ok := types.Unalias(t).(*types.Basic)
		if !ok || b.Kind() == types.Uintptr || b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) == 0 {
			return false
		}
	}
	return hasError
}

func (c *Compiler) collectErrorPrints() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.errorPrints = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: f}
				ast.Inspect(f.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					if stmt, ok := node.(*ast.ExprStmt); ok {
						if n, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && !n.Ellipsis.IsValid() &&
							plainPrintlnIdentity(e.c.standardImportedFunc(p, n)) && errorPrintlnArgs(p, n) {
							c.errorPrints[n] = scope
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) checkErrorStdout(x ast.Expr) {
	// All transpiled named dynamic error values come from tagged plans.
	// Go fmt prefers a Format method to Error. Do not silently fall back
	// to the stored text if a formatted graph might admit that override.
	for _, p := range e.c.taggedErrorPlans {
		if types.NewMethodSet(p.n).Lookup(nil, "Format") != nil {
			e.reject(x, errorStdoutFeature+" does not lower custom error Format methods")
		}
	}
}

// Captured stdout uses the existing plain error ABI. Limit the selected
// Example subset to constants and direct local loads; production retains
// its independently planned argument-order and callback checks below.
func (e Emitter) examplePlainErrorPrintln(n *ast.CallExpr) bool {
	if !e.c.stdoutExampleSelection || !e.c.standardFmtErrors || e.c.pkgs["fmt"] != nil ||
		e.p.rebuiltFmt != nil || e.c.usesErrorValues() || n.Ellipsis.IsValid() ||
		!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, n)) || !errorPrintlnArgs(e.p, n) {
		return false
	}
	for _, arg := range n.Args {
		if e.p.Info.Types[arg].Value != nil {
			continue
		}
		id, _ := ast.Unparen(arg).(*ast.Ident)
		local, _ := e.p.Info.Uses[id].(*types.Var)
		if local == nil || local.Pkg() != e.p.Type || local.Parent() == e.p.Type.Scope() {
			return false
		}
	}
	return true
}

func (e Emitter) emitErrorPrintln(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || e.genericName != "" {
		return ""
	}
	scope := e.c.errorPrints[n]
	if e.example {
		if !e.examplePlainErrorPrintln(n) {
			return ""
		}
	} else if !e.production() || scope == nil {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, errorStdoutFeature+" mixes calls with potentially trapping operands")
	if !e.example && len(n.Args) > 1 {
		for _, a := range n.Args {
			if arrayPrintEvaluatesCall(e.p, a) {
				scope.prepare(e)
				for _, sibling := range n.Args {
					if !scope.stable(e, sibling) && !scope.directCall(e, sibling) {
						e.reject(sibling, errorStdoutFeature+" with sibling calls requires stable locals or direct calls over them")
					}
				}
				break
			}
		}
	}

	// Save each operand before rendering or writing to stdout, so a
	// subsequent argument that panics cannot leak a partial line.
	var b strings.Builder
	b.WriteString("{ ")
	args := make([]string, 0, len(n.Args))
	for i, a := range n.Args {
		t := types.Default(types.Unalias(e.p.Info.TypeOf(a)))
		value := fmt.Sprintf("_g_error_stdout_%d", i)
		if goError(t) {
			e.checkErrorStdout(a)
		}
		fmt.Fprintf(&b, "let %s = %s; ", value, e.eval(a, t))
		switch {
		case goError(t) && e.c.usesErrorValues():
			args = append(args, "crate::go_error::error_text(&"+value+")")
		case goError(t):
			args = append(args, "match "+value+" { Some(e) => e.as_ref().clone(), None => crate::go_string::Str::new(b\"<nil>\") }")
		case goStr(t):
			args = append(args, value)
		default:
			args = append(args, "crate::go_string::display("+value+")")
		}
	}
	return b.String() + "crate::go_string::line(&[" + strings.Join(args, ", ") + "]); }\n"
}
