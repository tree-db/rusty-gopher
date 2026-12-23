package compiler

import (
	"bytes"
	"encoding/json"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func TestPinnedOriginalParsesOneStableSourceSnapshot(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "source.go")
	data := []byte("package source\n\n// A test comment is ordinary source.\nfunc value() int { return 7 }\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	c := &Compiler{root: root, fs: token.NewFileSet(), parsedOriginalInputs: map[string][]byte{}}
	f, err := c.parseGoFile(path)
	if err != nil || f == nil || f.Name.Name != "source" {
		t.Fatal("expected the ordinary parsed snapshot", err)
	}
	if len(c.parsedOriginalInputs) != 1 || !bytes.Equal(c.parsedOriginalInputs[path], data) {
		t.Fatal("the original source record must contain the actual parser input bytes")
	}
	if err := c.checkParsedOriginalSources(); err != nil {
		t.Fatal(err)
	}
}

func TestPinnedProductionNoticeIndependentOfOriginalTestMetadata(t *testing.T) {
	owner := pinnedZyedidiaModule + "/mapset"
	// Make the production and test entries differ while preserving their
	// explicit roles. The notice predicate must not require the test hash.
	rows := []pinnedZyedidiaFile{{"mapset/set.go", owner, "production", "production-digest"}}
	manifest := []Entry{
		{Go: "mapset/set.go", Package: owner, Role: "production", SHA256: "production-digest"},
		{Go: "mapset/set_test.go", Package: owner + "_test [" + owner + ".test]", Role: "test", SHA256: "test-comment-digest"},
	}
	if !pinnedZyedidiaProductionMatches(rows, manifest) {
		t.Fatal("the unchanged production entry still requires its notice")
	}
	if pinnedZyedidiaProductionMatches(rows, manifest[1:]) {
		t.Fatal("a separate test entry cannot establish production provenance")
	}
}

func TestPinnedOriginalCaptureUsesSelectedModuleIdentity(t *testing.T) {
	root := t.TempDir()
	c := &Compiler{root: root}
	dir := filepath.Join(root, "queue")
	// This is ordinary Go listing metadata: Go's module files can have
	// different comments or unrelated checksums without changing the
	// selected typed package identity.
	row := func(path, moduleRoot string, main, dep bool) []byte {
		// Exercise the input's ordinary go list JSON shape, without
		// coupling this source-identity test to a duplicate anonymous module struct.
		data, err := json.Marshal(map[string]any{
			"ImportPath": path, "Dir": dir, "DepOnly": dep,
			"Module": map[string]any{"Main": main, "Dir": moduleRoot, "GoVersion": "1.26.0"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return append(data, '\n')
	}
	own := row(pinnedZyedidiaModule+"/queue", root, true, false)
	prior := row(pinnedZyedidiaModule+"/list", root, true, true)
	if !c.pinnedZyedidiaSelection(dir, append(prior, own...)) {
		t.Fatal("the selected main-module Queue must capture its local dependency sources")
	}
	if c.pinnedZyedidiaSelection(dir, row("example.invalid/queue", root, true, false)) ||
		c.pinnedZyedidiaSelection(dir, row(pinnedZyedidiaModule+"/queue", root, false, false)) ||
		c.pinnedZyedidiaSelection(dir, row(pinnedZyedidiaModule+"/queue", filepath.Join(root, "elsewhere"), true, false)) ||
		c.pinnedZyedidiaSelection(dir, row(pinnedZyedidiaModule+"/queue", root, true, true)) {
		t.Fatal("an unrelated directory or package row cannot establish the selected original scope")
	}
}
