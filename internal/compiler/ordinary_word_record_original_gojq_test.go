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

// This is called inside the one existing checked original source load.
// It does not enable the word/carrier ABI or execute the interpreter.
func auditOriginalGoJQWordRecord(t *testing.T, c *Compiler, root string) *ordinaryWordRecordPlan {
	t.Helper()
	for name, want := range map[string]string{
		"code.go":     "33505bde05445d5345b7a70c34df4ef48ae7b34f",
		"compiler.go": "cea452e3f16d192fa74315a413b055912be0729d",
		"execute.go":  "344d8a3c574b6cad83261d62287a2b9a764df20c",
		"release.go":  "7bbf77e61aaa52e1029e4a8cf81b270ba400fa05",
		"stack.go":    "0983ed26a2c0b17827703f348a28ea3ae2d811b2",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("unchanged GoJQ control source authentication failed for %s: %v", name, err)
		}
	}
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil {
		t.Fatal("whole checked original GoJQ is absent")
	}
	rec := p.Type.Scope().Lookup("code")
	if rec == nil {
		t.Fatal("private original code record is absent")
	}
	owner, _ := rec.Type().(*types.Named)
	if owner == nil {
		t.Fatal("code identity is not a named private record")
	}
	st := owner.Underlying().(*types.Struct)
	i, op := -1, -1
	for n := 0; n < st.NumFields(); n++ {
		switch st.Field(n).Name() {
		case "v":
			i = n
		case "op":
			op = n
		}
	}
	if i < 0 || op < 0 {
		t.Fatal("original independent opcode and value fields are absent")
	}
	proof := c.prepareOrdinaryWordRecord(p, owner, st.Field(op), st.Field(i))
	if proof == nil || proof.payload != st.Field(i) || len(proof.asserts) != 6 || len(proof.boxes) < 108 {
		t.Fatalf("private word-packet owner boundary failed for unchanged compiler and evaluator: %#v", proof)
	}
	expected := map[string]int{
		"compiler.go:1663": 3,
		"execute.go:53":    2,
		"execute.go:55":    2,
		"execute.go:75":    2,
		"execute.go:136":   2,
		"execute.go:232":   3,
	}
	for assertion, size := range proof.asserts {
		point := c.fs.PositionFor(assertion.Pos(), false)
		key := fmt.Sprintf("%s:%d", filepath.Base(point.Filename), point.Line)
		if expected[key] != size {
			t.Fatalf("unexpected typed fixed-word guarded read %s: [%d]int", point, size)
		}
		delete(expected, key)
	}
	if len(expected) != 0 {
		t.Fatalf("uncovered unchanged private control reads: %v", expected)
	}
	for _, file := range p.Files {
		if filepath.Base(c.fs.PositionFor(file.Pos(), false).Filename) != "execute.go" {
			continue
		}
		var stackRead, callCase, iterCase bool
		ast.Inspect(file, func(n ast.Node) bool {
			point := c.fs.PositionFor(file.Pos(), false)
			if n != nil {
				point = c.fs.PositionFor(n.Pos(), false)
			}
			switch x := n.(type) {
			case *ast.TypeAssertExpr:
				if point.Line == 228 && x.Type != nil && ordinaryWordArraySize(p.Info.TypeOf(x.Type)) == 2 {
					stackRead = proof.asserts[x] == 0 // a distinct dynamic stack domain, not this record
				}
			case *ast.CaseClause:
				for _, expr := range x.List {
					switch point.Line {
					case 180:
						v, _ := p.Info.TypeOf(expr).(*types.Array)
						callCase = v != nil && v.Len() == 3 && exactRecursiveEmptyInterface(v.Elem())
					case 302:
						iterCase = p.Type.Scope().Lookup("Iter") != nil &&
							types.Identical(p.Info.TypeOf(expr), p.Type.Scope().Lookup("Iter").Type())
					}
				}
			}
			return true
		})
		if !stackRead || !callCase || !iterCase {
			t.Fatal("distinct actual stack, callback packet, or Iter read was erased or misclassified")
		}
	}
	t.Logf("checked original private record: %d fixed-word boxes and six guarded reads, separate retained stack/callback/Iter sites; no Rust result", len(proof.boxes))
	return proof
}
