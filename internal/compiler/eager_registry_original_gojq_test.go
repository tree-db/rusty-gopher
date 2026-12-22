//go:build gojq_original_registry_qualification

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The dedicated hosted scope compiles this exact test separately. Ambient
// test suites neither skip an optional entry nor claim original app coverage.
func TestEagerLiteralOriginalGoJQRegistry(t *testing.T) {
	root := os.Getenv("RUSTY_GOPHER_EAGER_GOJQ_SOURCE")
	if root == "" {
		t.Fatal("requires the qualification lane's pinned unmodified GoJQ checkout")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "builtin.go")
	verify := func() {
		t.Helper()
		for rev, want := range map[string]string{
			"HEAD": "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b",
			"HEAD^{tree}": "3b476c5550aa956cbf63fcdca58a849c01fa45bb",
		} {
			raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "rev-parse", rev).Output()
			if err != nil || strings.TrimSpace(string(raw)) != want {
				t.Fatalf("native GoJQ original %s identity differs: %v", rev, err)
			}
		}
		status, err := exec.Command("git", "--no-replace-objects", "-C", root, "status", "--porcelain=v1", "--untracked-files=normal").Output()
		if err != nil || len(status) != 0 {
			t.Fatalf("native GoJQ source tree is not unchanged: %v\n%s", err, status)
		}
		body, err := os.ReadFile(path)
		if err != nil || len(body) != 32187 ||
			fmt.Sprintf("%x", sha256.Sum256(body)) != "fd9ee518fddd56187c0975356943b0b81f20b938cd6b2f9f7c42bc89994586e2" {
			t.Fatalf("original builtin.go identity differs: %v", err)
		}
	}
	verify()
	goVersion, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(goVersion)) != "go version go1.26.3 linux/amd64" {
		t.Fatal("original GoJQ startup qualification requires pinned native Go1.26.3 Linux/amd64")
	}
	binary := filepath.Join(t.TempDir(), "gojq-native")
	command := exec.Command("go", "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", binary, "./cmd/gojq")
	command.Dir = root
	if raw, err := command.CombinedOutput(); err != nil {
		t.Fatalf("native build of the actual unchanged GoJQ command: %v\n%s", err, raw)
	}
	if st, err := os.Lstat(binary); err != nil || !st.Mode().IsRegular() {
		t.Fatalf("native unchanged GoJQ build did not produce a command: %v", err)
	}
	verify()
	c := load(root, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil {
		t.Fatal("actual GoJQ core dependency not typed")
	}
	var matched *eagerLiteralAssignment
	var originalInit *ast.FuncDecl
	for _, file := range p.Files {
		name := c.fs.File(file.Pos()).Name()
		if filepath.Clean(name) != filepath.Clean(path) {
			continue
		}
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok {
				matched = planEagerLiteralAssignment(p, d)
				originalInit = d
			}
		}
	}
	if matched == nil || matched.destination.Name() != "builtinFuncDefs" ||
		len(matched.root.entries) != 62 || len(matched.records) != 25 {
		t.Fatalf("actual untouched builtin registry literal is not fully classified: %#v", matched)
	}
	reads := checkedEagerRegistryReaders(p, originalInit, matched)
	if reads == nil || len(reads.lookup) != 1 || len(reads.ranges) != 1 {
		t.Fatalf("original registry header has a use outside the typed startup, lookup and range: %#v", reads)
	}
	var pointers, emptySlices int
	var visit func(*eagerLiteralValue)
	visit = func(v *eagerLiteralValue) {
		if v == nil {
			return
		}
		if v.kind == eagerLiteralPointer {
			pointers++
		}
		if v.kind == eagerLiteralSlice && len(v.elems) == 0 {
			emptySlices++
		}
		visit(v.pointee)
		for _, x := range v.fields {
			visit(x.value)
		}
		for _, x := range v.elems {
			visit(x)
		}
		for _, x := range v.entries {
			visit(x.key)
			visit(x.value)
		}
	}
	visit(matched.root)
	e := Emitter{c: c, p: p}
	rust := e.emitEagerLiteralValue(matched.root)
	if pointers == 0 || emptySlices == 0 || strings.Count(rust, ">::new(") != pointers ||
		strings.Count(rust, ">::literal(vec![])") != emptySlices {
		t.Fatalf("actual generated value omits an original fresh pointer/allocated empty slice: %d/%d", pointers, emptySlices)
	}
	verify()
	t.Logf("native original GoJQ command built; original builtin.go: %d keys, %d recursively defined record types, %d fresh typed pointer allocations, %d allocated empty slices; no complete generated Rust app proof",
		len(matched.root.entries), len(matched.records), pointers, emptySlices)
}
