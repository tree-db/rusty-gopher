package compiler

import "go/ast"

// The ordinary readable test root owns its plain failure flag. Specialized
// harness boundaries (subtests, forwarded Cells, typed panic and cleanup)
// keep their old lowering, including the state shared by a call or callback.
type readableTestRoot struct {
	needsState  bool
	needsReturn bool
}

func (e Emitter) planReadableTestRoot(f *ast.FuncDecl) *readableTestRoot {
	if e.c.rustLayout == nil || e.example || e.benchmark != nil ||
		e.testContext != "" || e.useTestCell || len(e.closures) != 0 ||
		e.c.usesSubtests || e.c.hasNamedStringPanicType() ||
		e.typedRecover != nil || e.staticDefers {
		return nil
	}
	r := &readableTestRoot{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.ReturnStmt); ok {
			r.needsReturn = true
		}
		return !r.needsReturn
	})
	return r
}

func (r *readableTestRoot) render(code string) string {
	// A fatal diagnostic already unwinds out of the root. Only actual
	// nonfatal marks need state and a final assertion on normal exit.
	if !r.needsState {
		return code
	}
	if r.needsReturn {
		// A Go return after Error must still reach the final assertion.
		code = "(|| {\n" + code + "})();\n"
	}
	return "let mut _g_failed = false;\n" + code + "assert!(!_g_failed, \"Go test reported one or more errors\");\n"
}
