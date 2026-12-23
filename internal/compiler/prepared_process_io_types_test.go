package compiler

import (
	"go/ast"
	"testing"
)

func TestPreparedStartupIOBindingRequiresOnlyStockTypeFields(t *testing.T) {
	allowed := "package proof\nimport stream \"io\"\ntype owner struct { r stream.Reader; w stream.Writer }\nfunc handoff(r stream.Reader) stream.Reader { return r }\n"
	check := func(source string) bool {
		t.Helper()
		_, p, f, _ := checkedLocalContextTest(t, source)
		var spec *ast.ImportSpec
		for _, s := range f.Imports {
			if s.Name != nil && s.Name.Name == "stream" {
				spec = s
			}
		}
		return stockIOTypeOnlyFieldBinding(p, f, spec)
	}
	if !check(allowed) {
		t.Fatal("ordinary Reader/Writer declarations must have an exact type-only readiness proof")
	}
	// Valid ordinary metadata cases only; don't execute them or any
	// I/O. Stock value use and other exact interfaces are separate.
	for _, extra := range []string{
		"var retained = stream.EOF\n",
		"type closeView struct { r stream.ReadCloser }\n",
		"type alias = stream.Reader\n",
	} {
		if check(allowed + extra) {
			t.Fatalf("type-only readiness accepted different use %s", extra)
		}
	}
}
