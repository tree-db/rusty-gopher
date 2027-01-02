package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRRecursiveCallableAcyclicRebindOrdinaryParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	evidencePath := filepath.Join("..", "..", "testdata", "typed_ir", "ordinary_recursive_rebind", "actual-evidence.json")
	info, e := os.Lstat(evidencePath)
	raw, readErr := os.ReadFile(evidencePath)
	if e != nil || readErr != nil || !info.Mode().IsRegular() || len(raw) != 6253 || fmt.Sprintf("%x", sha256.Sum256(raw)) != "58618104ef3cfefca94de977b41ef66c90100724f708d4e29356223c4349e431" {
		t.Fatal("different historical watcher evidence", e, readErr)
	}
	module := "module example.org/ordinary-recursive-rebind\n\ngo 1.26.3\n"
	source := "package main\n\ntype Link func() Link\n\nfunc seed() Link { return Link(seed) }\n\nfunc main() {\n    current := Link(seed)\n    watcher := func() Link { return current }\n    println(watcher() != nil)\n    current = nil\n    println(watcher() == nil)\n}\n"
	expected := "true\ntrue\n"
	factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
		t.Helper()
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(root) {
			t.Fatal("noncanonical ordinary watcher fixture", root, err)
		}
		mod, src := []byte(module), []byte(source)
		if fmt.Sprintf("%x", sha256.Sum256(mod)) != "866766ad49b2b3653a2e31c928a9157b9817c0dc4ad4e9b3fdb4deafbcc2c655" || fmt.Sprintf("%x", sha256.Sum256(src)) != "d3fb596b8eed7d6df216f8f5dd3f260425c3aa21538fb0465fd42ccc1765b207" {
			t.Fatal("different actual measured watcher inputs")
		}
		inputs := map[string][]byte{filepath.Join(root, "go.mod"): mod, filepath.Join(root, "main.go"): src}
		for path, data := range inputs {
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		counterpart := "src/go/main.rs"
		status := 0
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: counterpart, linkedRust: []string{counterpart}, ordinaryProcessStatus: &status, verifyEmission: func(t *testing.T, generated string) {
			t.Helper()
			raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
			var m struct {
				Schema, Backend string
				Files           []Entry
				NotSelected     []json.RawMessage `json:"not_selected"`
			}
			if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.NotSelected) != 0 || len(m.Files) != 1 {
				t.Fatal("different ordinary watcher source manifest", err)
			}
			row := m.Files[0]
			if row.Go != "main.go" || row.Rust != counterpart || row.Role != "production" || row.Package != "example.org/ordinary-recursive-rebind" || row.SHA256 != "d3fb596b8eed7d6df216f8f5dd3f260425c3aa21538fb0465fd42ccc1765b207" {
				t.Fatal("different exact watcher counterpart", row)
			}
			path := filepath.Join(generated, counterpart)
			if info, e := os.Lstat(path); e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
				t.Fatal("missing ordinary watcher counterpart", e)
			}
			body, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			for _, marker := range []string{"::from_target(", "Func::new(move", "_g_capture_0.clone()", ".is_nil()"} {
				if !bytes.Contains(body, []byte(marker)) {
					t.Fatal("missing actual ordinary watcher operation", marker)
				}
			}
			if bytes.Count(body, []byte(".call_or((), crate::go_callable::nil_call)")) != 2 || bytes.Count(body, []byte(".is_nil()")) != 2 {
				t.Fatal("different ordinary watcher call/observation count")
			}
		}}
	}
	rows := strings.Count(expected, "\n")
	t.Run("default", func(t *testing.T) {
		typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, rows, "", &expected, true, factory)
	})
	t.Run("readable", func(t *testing.T) {
		typedIRNumericProductionParityCheckedReadableFixtureMode(t, rows, "", &expected, factory)
	})
}
