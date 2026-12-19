package compiler

import (
	"go/ast"
	"go/types"
	"strconv"
)

// Admit the bounded, unobserved static allocation left by omitted
// benchmark roots. The test file is still present and type-checked.
func (e Emitter) unusedZeroTestBytes(v *types.Var, s *ast.ValueSpec) (string, string, bool) {
	if !e.test || v.Exported() || !goBytes(v.Type()) || len(s.Values) != 1 {
		return "", "", false
	}
	x, ok := ast.Unparen(s.Values[0]).(*ast.CallExpr)
	if !ok || len(x.Args) != 2 || x.Ellipsis.IsValid() {
		return "", "", false
	}
	id, ok := ast.Unparen(x.Fun).(*ast.Ident)
	if !ok || e.p.Info.Uses[id] != types.Universe.Lookup("make") {
		return "", "", false
	}
	if !e.p.Info.Types[x.Args[0]].IsType() || !types.Identical(e.p.Info.TypeOf(x.Args[0]), v.Type()) {
		return "", "", false
	}
	n, ok := checkedArrayIndex(e.p, x.Args[1], 1<<20)
	if !ok {
		return "", "", false
	}
	for _, f := range e.p.Files {
		referenced := false
		ast.Inspect(f, func(node ast.Node) bool {
			if id, ok := node.(*ast.Ident); ok && e.p.Info.Uses[id] == v {
				referenced = true
			}
			return !referenced
		})
		if referenced {
			return "", "", false
		}
	}
	// A user-directed linker hook may refer to a symbol without an AST
	// use. The normal omitted-root linker proof does not enumerate these
	// preserved declarations, so keep the scope unsupported.
	for _, f := range e.p.Files {
		for _, g := range f.Comments {
			for _, c := range g.List {
				if len(c.Text) >= 5 && c.Text[:5] == "//go:" {
					if len(c.Text) < 11 || c.Text[:11] != "//go:build " {
						return "", "", false
					}
				}
			}
		}
	}
	e.c.usesSlice = true
	e.c.usesUnusedZeroTestBytes = true
	leaf := "_g_unused_test_bytes_" + name(v.Name())
	return "std::thread_local! { pub(crate) static " + leaf + ": crate::go_slice::Slice<u8> = crate::go_slice::Slice::make(" + strconv.FormatInt(int64(n), 10) + ", None); }\n", leaf + " as " + name(v.Name()), true
}
