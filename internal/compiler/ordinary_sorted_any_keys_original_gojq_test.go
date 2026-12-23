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

// Invoked by the existing authenticated GoJQ typed-source proof when the
// E/C sources are composed. This is not an executable Compare replay.
func auditOriginalGoJQCompareKeyAssertions(t *testing.T, c *Compiler, root string) {
	t.Helper()
	for name, want := range map[string]string{
		"compare.go":  "9791e9dc1cf58270a72561a0d7ebe1308de1dfa1",
		"operator.go": "64b74b7805436ea03172852145c0b9671bdbb6c3",
		"func.go":     "dcfaa5d505cf8fd518340184ee643075c9f4174a",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("unchanged GoJQ source authentication failed for %s: %v", name, err)
		}
	}
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil {
		t.Fatal("whole checked original GoJQ package is absent")
	}
	var compare, dispatch *ast.FuncDecl
	for _, file := range p.Files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil {
				switch f.Name.Name {
				case "Compare":
					compare = f
				case "binopTypeSwitch":
					dispatch = f
				}
			}
		}
	}
	var ptr types.Type
	for _, dep := range p.Type.Imports() {
		if dep.Path() == "math/big" {
			owner := dep.Scope().Lookup("Int")
			if owner != nil {
				ptr = types.NewPointer(owner.Type())
			}
		}
	}
	payload := c.prepareOrdinaryAnyPayloads(p, ptr, true)
	if payload == nil || payload.roles.bigInt == nil {
		t.Fatal("canonical original nominal BigInt payload was not prepared")
	}
	callback := c.prepareOrdinaryBinaryAny(p, dispatch, payload.roles)
	if callback == nil || len(callback.slots) != 7 || len(callback.tails) != 19 || len(callback.calls) != 7 ||
		len(callback.result) != 1 {
		t.Fatalf("original whole heterogeneous callback inventory failed static proof: %#v", callback)
	}
	exact := c.prepareOrdinaryAnySortedKeyAssertions(callback, compare)
	if exact == nil || len(exact.result) != 4 || len(callback.result) != 1 || exact.keySort == nil {
		t.Fatalf("expected independent producer proof for three new original assertions: %#v", exact)
	}
	sortAt := c.fs.PositionFor(exact.keySort.Pos(), false)
	if filepath.Base(sortAt.Filename) != "func.go" || sortAt.Line != 362 {
		t.Fatalf("wrong original sort.Strings producer: %s", sortAt)
	}
	seen := map[string]int{}
	for assertion, tag := range exact.result {
		at := c.fs.PositionFor(assertion.Pos(), false)
		if filepath.Base(at.Filename) != "compare.go" {
			t.Fatalf("an unproved source assertion was added: %s", at)
		}
		if tag == "Int" && at.Line != 12 && at.Line != 60 || tag == "Array" && at.Line != 50 ||
			tag == "Str" && at.Line != 51 {
			t.Fatalf("mismatched original assertion and payload at %s: %s", at, tag)
		}
		seen[tag]++
	}
	if seen["Int"] != 1 || seen["Array"] != 1 || seen["Str"] != 2 {
		t.Fatalf("unexpected original payload count: %v", seen)
	}
	t.Log("checked original GoJQ heterogeneous callback inventory: seven call sites and 19 tail invocations; three additional producer-backed Compare key assertions, no Rust result")
}
