package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const guardedProcessExitFeature = "ordinary guarded os.Exit"

// Admit direct constant-status Exit statements in ordinary single-package
// commands. The older unconditional-command plan gets first refusal and
// keeps its distinct direct renderer and defer behavior.
func (c *Compiler) collectGuardedProcessExit() {
	if c.terminalExit != nil || !c.stockProcessOS || c.pkgs["os"] != nil ||
		len(c.pkgs) != 1 || c.heapProfileName != "" {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] ||
			p.Type.Scope().Lookup("main") == nil {
			return
		}
		plan := &terminalExitPlan{imports: make(map[*ast.ImportSpec]bool), directCalls: make(map[*ast.CallExpr]int)}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				return
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") ||
						strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
						return
					}
				}
			}
			owners := make(map[*types.PkgName]bool)
			for _, im := range file.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." ||
					binding.Imported().Path() != "os" {
					return
				}
				owners[binding] = true
				plan.imports[im] = true
			}
			for _, d := range file.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && (fn.Body == nil || fn.Recv == nil && fn.Name.Name == "init") {
					return
				}
			}
			seen := make(map[*ast.Ident]bool)
			valid := true
			ast.Inspect(file, func(n ast.Node) bool {
				if !valid {
					return false
				}
				switch v := n.(type) {
				case *ast.GoStmt, *ast.DeferStmt, *ast.ChanType, *ast.SelectStmt, *ast.SendStmt, *ast.FuncLit:
					valid = false
				case *ast.ExprStmt:
					call, _ := ast.Unparen(v.X).(*ast.CallExpr)
					if call == nil || !terminalStockFunction(p, call, "os", "Exit") || len(call.Args) != 1 {
						break
					}
					sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					if sel == nil {
						break
					}
					id, _ := ast.Unparen(sel.X).(*ast.Ident)
					binding, _ := p.Info.Uses[id].(*types.PkgName)
					if !owners[binding] {
						break
					}
					fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
					if fn == nil || binding.Imported().Scope().Lookup("Exit") != fn {
						break
					}
					sig := fn.Type().(*types.Signature)
					if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 ||
						sig.Results().Len() != 0 || !types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) {
						break
					}
					val := p.Info.Types[ast.Unparen(call.Args[0])].Value
					if val == nil || val.Kind() != constant.Int {
						break
					}
					code, exact := constant.Int64Val(val)
					if exact && code >= 0 && code <= 125 {
						seen[id], plan.directCalls[call] = true, int(code)
					}
				case *ast.Ident:
					// No other use of the exact package import object
					// may sneak through the ordinary import gate.
					if binding, ok := p.Info.Uses[v].(*types.PkgName); ok && owners[binding] && !seen[v] {
						valid = false
					}
				}
				return valid
			})
			if !valid {
				return
			}
		}
		if len(plan.directCalls) > 0 && c.literalNumericProfile() {
			c.terminalExit = plan
		}
	}
}

func (e Emitter) emitGuardedProcessExit(n *ast.CallExpr) string {
	plan := e.c.terminalExit
	if plan == nil {
		return ""
	}
	status, ok := plan.directCalls[n]
	if !ok {
		return ""
	}
	return fmt.Sprintf("{ #[cfg(not(all(target_os=\"linux\",target_arch=\"x86_64\")))] compile_error!(\"%s requires Linux x86_64\"); let _ = std::io::Write::flush(&mut std::io::stdout()); std::process::exit(%d) }", guardedProcessExitFeature, status)
}
