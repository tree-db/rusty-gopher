package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestNativeEncoderFallbackFmtBindingDoesNotWiden(t *testing.T) {
	const exact = `package ordinary
import text "fmt"
func diagnostic(v any) string { return text.Sprintf("invalid value: %[1]T (%[1]v)", v) }
`
	for _, tc := range []struct {
		add string
		want bool
	}{
		{"", true},
		{`var retained = text.Sprintf`, false},
		{`func other() string { return text.Sprint(1) }`, false},
	} {
		p := startupStrconvTestPackage(t, exact+tc.add, `package ordinary
import text "fmt"
var otherBinding = text.Sprint
`)
		f := p.Files[0]
		d := f.Decls[1].(*ast.FuncDecl)
		call := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
		fn, _ := p.Info.Uses[call.Fun.(*ast.SelectorExpr).Sel].(*types.Func)
		if (checkedEncoderFallbackFmtBinding(p, f, f.Imports[0], call, fn) != nil) != tc.want ||
			checkedEncoderFallbackFmtBinding(p, p.Files[1], p.Files[1].Imports[0], call, fn) != nil {
			t.Fatalf("wrong physical formatter binding: %q", tc.add)
		}
	}
}
