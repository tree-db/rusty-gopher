package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

//go:embed runtime/go_legacy_test_control.rs
var legacyTestControlRuntime []byte

type legacyTestControlRoot struct {
	pkg, source, name string
	shorts            map[*ast.CallExpr]bool
	skips             map[*ast.CallExpr]bool
}

func (c *Compiler) planLegacyTestControl(packages []*Package, selected []testRootSelection, harness GoPackage) {
	if !harness.Standard || !harness.Goroot || c.pkgs["testing"] != nil {
		return
	}
	roots := make(map[*ast.FuncDecl]*legacyTestControlRoot)
	owners := make(map[*types.Func]*ast.FuncDecl)
	for _, r := range selected {
		if !r.Selected || r.Kind != "unit" || r.decl.Body == nil {
			continue
		}
		for _, p := range packages {
			if p == nil {
				continue
			}
			fn, ok := p.Info.Defs[r.decl.Name].(*types.Func)
			if !ok {
				continue
			}
			handle := fn.Type().(*types.Signature).Params().At(0)
			ptr := types.Unalias(handle.Type()).(*types.Pointer)
			testing := types.Unalias(ptr.Elem()).(*types.Named).Obj().Pkg()
			q := planLegacyTestControlRoot(p, r.decl.Body, testing, handle)
			if len(q.shorts) != 0 || len(q.skips) != 0 {
				q.pkg, q.source, q.name = r.Package, r.Go, r.Name
				roots[r.decl], owners[fn] = &q, r.decl
			}
			break
		}
	}
	if len(roots) == 0 {
		return
	}
	// A test also callable from Go source could observe pre-flag startup
	// state or use a different T. Its translated harness is not authority.
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, obj := range p.Info.Uses {
			if fn, ok := obj.(*types.Func); ok {
				delete(roots, owners[fn])
			}
		}
	}
	if len(roots) != 0 {
		c.legacyTestControls = roots
	}
}

func planLegacyTestControlRoot(p *Package, body *ast.BlockStmt, testing *types.Package, handle *types.Var) legacyTestControlRoot {
	var q legacyTestControlRoot
	info := p.Info
	short, _ := testing.Scope().Lookup("Short").(*types.Func)
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if short != nil && len(n.Args) == 0 && allocationFunction(p, n.Fun) == short {
				if q.shorts == nil {
					q.shorts = make(map[*ast.CallExpr]bool)
				}
				q.shorts[n] = true
			}
		case *ast.ExprStmt:
			call, ok := ast.Unparen(n.X).(*ast.CallExpr)
			if !ok {
				break
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Skip" || !legacyTestHandle(info, sel.X, handle) {
				break
			}
			skip, _, _ := types.LookupFieldOrMethod(handle.Type(), false, testing, "Skip")
			if m := info.Selections[sel]; skip != nil && m != nil && m.Kind() == types.MethodVal && m.Obj() == skip {
				if q.skips == nil {
					q.skips = make(map[*ast.CallExpr]bool)
				}
				q.skips[call] = true
			}
		}
		return true
	})
	if len(q.skips) != 0 && !legacyTestCanReturnAtSkip(info, body, handle) {
		q.skips = nil
	}
	return q
}

func legacyTestHandle(info *types.Info, expr ast.Expr, handle *types.Var) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && info.Uses[id] == handle
}

// The legacy wrapper can leave this one root by ordinary return. It cannot
// treat return as Goexit in the presence of a defer or a forwarded T.
func legacyTestCanReturnAtSkip(info *types.Info, body *ast.BlockStmt, handle *types.Var) bool {
	safe := true
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.DeferStmt, *ast.GoStmt:
			safe = false
		case *ast.SelectorExpr:
			if legacyTestHandle(info, n.X, handle) && info.Selections[n] != nil {
				return false
			}
		case *ast.Ident:
			safe = safe && info.Uses[n] != handle
		}
		return safe
	})
	return safe
}

func (e Emitter) emitLegacyTestSkip(call *ast.CallExpr) string {
	if q := e.legacyTestControl; q == nil || !q.skips[call] {
		e.reject(call, "testing.T.Skip requires a direct selected test-root receiver, without defer, forwarding or concurrent execution")
	}
	e.checkTestPrintOrder(call)
	reason := "Vec::new()"
	if len(call.Args) != 0 {
		reason = e.plainTestLine(call)
	}
	return "{ _rg_skip_reason = Some(" + reason + "); return; }"
}

func (q *legacyTestControlRoot) wrap(state, run, failed string) string {
	var code strings.Builder
	reason := "None"
	if len(q.skips) != 0 {
		code.WriteString("let mut _rg_skip_reason = None;\n")
		reason = "_rg_skip_reason.as_deref()"
	}
	code.WriteString(state + "\n" + run + "\n")
	code.WriteString("crate::go_legacy_test_control::finish(" + quote(q.pkg) + ", " +
		quote(q.source) + ", " + quote(q.name) + ", " + failed + ", " + reason + ");\n")
	return code.String()
}
