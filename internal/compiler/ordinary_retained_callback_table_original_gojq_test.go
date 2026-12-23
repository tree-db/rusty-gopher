//go:build gojq_original_argv_qualification

package compiler

import (
	"crypto/sha1"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

// Called by the existing authenticated app load, not a GoJQ replacement.
// option_test.go stays in its real external gojq_test package; this check
// records its identity for later full command/test qualification only.
func auditOriginalGoJQRetainedDuplicateFunctions(t *testing.T, c *Compiler, root string) {
	t.Helper()
	for name, want := range map[string]string{
		"option.go":      "f1a110fae3d549fd1973a62595fde1c04afc6dd6",
		"option_test.go": "75bbf4fcb91716b7f0bd7bab1e9a8b6df51743a9",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("unchanged retained callback source authentication failed for %s: %v", name, err)
		}
	}
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil {
		t.Fatal("original GoJQ package was not loaded")
	}
	ctor, _ := p.Type.Scope().Lookup("withFunction").(*types.Func)
	rec, _ := p.Type.Scope().Lookup("function").(*types.TypeName)
	compiler, _ := p.Type.Scope().Lookup("compiler").(*types.TypeName)
	if ctor == nil || rec == nil || compiler == nil {
		t.Fatal("original GoJQ custom table owner missing")
	}
	var field, cb *types.Var
	for _, role := range []struct {
		d *types.TypeName
		f string
		v **types.Var
	}{{compiler, "customFuncs", &field}, {rec, "callback", &cb}} {
		s := role.d.Type().Underlying().(*types.Struct)
		for i := 0; i < s.NumFields(); i++ {
			if f := s.Field(i); f.Name() == role.f {
				*role.v = f
			}
		}
	}
	var decl *ast.FuncDecl
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[d.Name] == ctor {
				decl = d
			}
		}
	}
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 3 {
		t.Fatal("original returned option source changed")
	}
	r, _ := decl.Body.List[2].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		t.Fatal("original returned option missing")
	}
	installer, _ := ast.Unparen(r.Results[0]).(*ast.FuncLit)
	if installer == nil || len(installer.Body.List) != 2 {
		t.Fatal("original installer and two distinct map branches missing")
	}
	branch, _ := installer.Body.List[1].(*ast.IfStmt)
	plan := planOrdinaryRetainedCallbackTable(p, decl, installer, branch, field, cb)
	if plan == nil {
		t.Fatal("cannot establish the original previous-state/arity callback binding")
	}
	for _, want := range []struct {
		node ast.Node
		line int
	}{{plan.oldRead, 68}, {plan.install, 82}, {plan.replace, 72}, {plan.merge.dispatch.lit, 74},
		{plan.merge.newCall, 76}, {plan.merge.oldCall, 78}} {
		pos := c.fs.PositionFor(want.node.Pos(), false)
		if filepath.Base(pos.Filename) != "option.go" || pos.Line != want.line {
			t.Fatalf("unexpected original standard callback path: %s, want option.go:%d", pos, want.line)
		}
	}
	t.Log("checked unchanged GoJQ option old-value and new nullable handle; original TestWithFunctionDuplicateName authenticated but not executed")
}
