package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// This uses the existing one authenticated load of the actual command.
// Its mutable parseFlags peer is not removed or granted any new ABI.
// There is no distinct test program or extra replay.
func auditOriginalGoJQReadOnlyFlagMetadata(t *testing.T, c *Compiler, root string) {
	t.Helper()
	for relative, pin := range map[string]string{
		"cli/cli.go":   "b77b9de212c27586b2643be7f2b9b8fd34bb57fbe3df8d758224026b698e4383",
		"cli/flags.go": "36382f686ddb335042b3aa5f9adeda32d7239963d71c731d21d55bd7aa4ee579",
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin {
			t.Fatalf("the original source for read-only flag metadata changed: %s", relative)
		}
	}
	var cli *Package
	for _, candidate := range c.pkgs {
		if candidate.Dir == filepath.Join(root, "cli") && candidate.ForTest == "" {
			if cli != nil {
				t.Fatal("ambiguous original CLI package")
			}
			cli = candidate
		}
	}
	q := planReadOnlyReflectPackage(cli)
	if q == nil || len(q.bodies) != 1 || len(q.calls) != 1 || len(q.imports) != 0 {
		t.Fatal("one closed read-only original function and separate held mutable reflection expected")
	}
	var found *ast.FuncDecl
	for decl := range q.bodies {
		found = decl
	}
	if found == nil || found.Name.Name != "formatFlags" ||
		c.fs.File(found.Pos()).Name() != filepath.Join(root, "cli", "flags.go") {
		t.Fatal("the actual original help formatter was not recognized")
	}
	for call, arg := range q.calls {
		if len(arg.fields) != 25 || arg.record.Obj().Name() != "flagopts" ||
			c.fs.File(call.Pos()).Name() != filepath.Join(root, "cli", "cli.go") {
			t.Fatal("the real typed call must nominate the actual 25-field options record")
		}
		text := (Emitter{c: c, p: cli}).renderReadOnlyReflectCall(call, arg)
		if !strings.Contains(text, `(b"long",b"raw-output")`) ||
			!strings.Contains(text, `(b"long",b"help")`) ||
			!strings.Contains(text, `(b"args",b"number")`) {
			t.Fatal("original struct tags lost their true known byte values")
		}
	}
	t.Log("ORIGINAL_GOJQ_READ_ONLY_FLAG_METADATA=untouched formatFlags; one &local call, 25 fields; mutable parseFlags and full startup still held")
}
