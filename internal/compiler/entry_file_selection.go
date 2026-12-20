package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// entryFileSelection is a production-only named-file build, as in
// "go run path.go". The Go tool, not a copy or a build-tag override,
// chooses that one source and its standard-library import graph.
type entryFileSelection struct {
	arg, path string
	raw       []byte
}

func newEntryFileSelection(root, requested string) *entryFileSelection {
	name := strings.TrimPrefix(requested, "./")
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
		fail("entry-file", "expected one clean module-relative production .go path")
	}
	path := filepath.Join(root, name)
	actual, err := filepath.EvalSymlinks(path)
	if err != nil || !in(root, actual) || actual != path {
		fail("entry-file", "selected file must exist inside the module without symlinks")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		fail("entry-file", "selected path is not a regular Go file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fail("entry-file", err.Error())
	}
	return &entryFileSelection{arg: "./" + filepath.ToSlash(name), path: path, raw: raw}
}

func (e *entryFileSelection) matches(p GoPackage) bool {
	return !p.DepOnly && !p.Standard && p.ForTest == "" && p.ImportPath == "command-line-arguments" &&
		p.Name == "main" && p.Dir == filepath.Dir(e.path) &&
		len(p.GoFiles) == 1 && p.GoFiles[0] == filepath.Base(e.path) &&
		len(p.Match) == 1 && p.Match[0] == e.arg &&
		len(p.CgoFiles)+len(p.SFiles)+len(p.EmbedFiles)+len(p.TestGoFiles)+len(p.XTestGoFiles) == 0
}

func (e *entryFileSelection) checkUnchanged() {
	actual, err := filepath.EvalSymlinks(e.path)
	if err != nil || actual != e.path {
		fail("entry-file", "selected source path changed during translation")
	}
	info, err := os.Lstat(e.path)
	if err != nil || !info.Mode().IsRegular() {
		fail("entry-file", "selected source path changed during translation")
	}
	raw, err := os.ReadFile(e.path)
	if err != nil || !bytes.Equal(raw, e.raw) {
		fail("entry-file", "selected source bytes changed during translation")
	}
}
