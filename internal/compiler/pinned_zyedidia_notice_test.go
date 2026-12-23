package compiler

import (
	"bytes"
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
