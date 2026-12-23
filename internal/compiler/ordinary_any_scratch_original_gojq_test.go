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

func auditOriginalGoJQScratchWindow(t *testing.T, c *Compiler, root string) *ordinaryAnyScratchPlan {
	t.Helper()
	for name, want := range map[string]string{
		"env.go": "bf058eda835208b3e9c3a9f086b41d30f946d13a",
		"execute.go": "344d8a3c574b6cad83261d62287a2b9a764df20c",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("unchanged GoJQ scratch source authentication failed for %s: %v", name, err)
		}
	}
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil {
		t.Fatal("whole checked original GoJQ is absent")
	}
	obj := p.Type.Scope().Lookup("env")
	if obj == nil {
		t.Fatal("original scratch record is absent")
	}
	owner := obj.Type().(*types.Named)
	st := owner.Underlying().(*types.Struct)
	var field *types.Var
	for i := 0; i < st.NumFields(); i++ {
		if f := st.Field(i); f.Name() == "args" {
			field = f
		}
	}
	var window *ast.SliceExpr
	for _, file := range p.Files {
		if filepath.Base(c.fs.PositionFor(file.Pos(), false).Filename) != "execute.go" {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			s, ok := n.(*ast.SliceExpr)
			if !ok {
				return true
			}
			sel, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
			if sel != nil {
				if m := p.Info.Selections[sel]; m != nil && m.Obj() == field {
					if window != nil {
						t.Fatal("more than one original scratch window")
					}
					window = s
				}
			}
			return true
		})
	}
	plan := c.prepareOrdinaryAnyScratch(p, owner, field, window)
	if plan == nil || plan.size != 32 || c.fs.PositionFor(plan.window.Pos(), false).Line != 182 {
		t.Fatal("original callback args must keep exact private existing 32-cell backing")
	}
	t.Log("checked original GoJQ private [32]any callback window; no Rust result or callback claim")
	return plan
}
