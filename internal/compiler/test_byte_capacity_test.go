package compiler

import (
	"context"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCompilerCapacityFactsFailClosed(t *testing.T) {
	p := &ast.CallExpr{}
	root := t.TempDir()
	sites := []testByteCapSite{{p, filepath.Join(root, "native_test.go"), 12, 10, 19}}
	local := "native_test.go:12:14: ([]byte)(row.s) does not escape\n"
	zero := "./native_test.go:12:14: zero-copy string->[]byte conversion\n"
	heap := "native_test.go:12:15: ([]byte)(row.s) escapes to heap\n"
	inline := "native_test.go:12:11: inlining call to fn\n"
	wrong := "native_test.go:12:19: ([]byte)(row.s) does not escape\n"
	other := "/other/native_test.go:12:14: ([]byte)(row.s) does not escape\n"
	for _, x := range []struct {
		name, text string
		want       testByteCapMode
	}{
		{"only native temporary", local, testByteStackTemp},
		{"native zero-copy", local + zero, testByteCopiesLength},
		{"missing", "", ""},
		{"zero copy with no allocation classification", zero, ""},
		{"wrong column", wrong, ""},
		{"wrong source", other, ""},
		{"conflicting escape", local + heap, ""},
		{"possible inline instance", local + inline, ""},
		{"duplicate nonescaping", local + local, ""},
		{"duplicate zero-copy", local + zero + zero, ""},
	} {
		t.Run(x.name, func(t *testing.T) {
			got := parseTestByteCapacityFacts(root, []byte(x.text), sites)[p].capMode()
			if got != x.want {
				t.Fatalf("got %q, want %q", got, x.want)
			}
		})
	}
}

func TestCompilerCapacitySnapshot(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	c := Compiler{root: root, fs: token.NewFileSet(), parsedByteCapInputs: map[string][]byte{}}
	selected := map[string]string{
		"go.mod":          "module example.org/snapshot\n\ngo 1.26.3\n",
		"dependency/d.go": "package dependency\nconst N = 7\n",
		"probe/p.go":      "package probe\nimport \"example.org/snapshot/dependency\"\nconst N = dependency.N\n",
		"probe/p_test.go": "package probe\nimport \"testing\"\nfunc TestProbe(t *testing.T) {}\n",
	}
	write := func(rel, text string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for rel, text := range selected {
		write(rel, text)
	}
	write("probe/ignored_windows.go", "package probe\nconst Windows = 1\n")
	write("unselected/other.go", "package unselected\n")
	for _, rel := range []string{"go.mod", "go.sum"} {
		path := filepath.Join(root, rel)
		raw, err := readTestByteCapInput(path)
		if err != nil {
			t.Fatal(err)
		}
		c.parsedByteCapInputs[path] = raw
	}
	for _, rel := range []string{"dependency/d.go", "probe/p.go", "probe/p_test.go"} {
		if _, err := c.parseGoFile(filepath.Join(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	flag := "-gcflags=example.org/snapshot/probe=-d=variablemakethreshold=0 -m=1"
	cmd, err := c.prepareTestByteCapCommand(context.Background(), stage, "./probe", flag)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Dir != filepath.Join(stage, "module") || !slices.Equal(cmd.Args[1:], []string{
		"test", "-c", "-p=1", "-vet=off", "-buildvcs=false", "-mod=readonly", "-o", filepath.Join(stage, "unused.test"), heapBuildFlag, flag, "./probe",
	}) {
		t.Fatalf("unexpected native command directory %q or args %q", cmd.Dir, cmd.Args)
	}
	got := 0
	if err := filepath.WalkDir(cmd.Dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(cmd.Dir, path)
		if err != nil {
			return err
		}
		want, included := selected[rel]
		raw, err := os.ReadFile(path)
		if err != nil || !included || string(raw) != want {
			t.Fatalf("unexpected native file %q, bytes %q, err %v", rel, raw, err)
		}
		got++
		return nil
	}); err != nil || got != len(selected) {
		t.Fatalf("snapshot has %d files, want %d; walk error %v", got, len(selected), err)
	}
	p := &ast.CallExpr{}
	sites := []testByteCapSite{{p, filepath.Join(root, "probe/p_test.go"), 12, 10, 19}}
	native := c.testByteCapNativeSites(cmd.Dir, sites)
	diag := "probe/p_test.go:12:14: ([]byte)(s) does not escape\n" +
		filepath.Join(cmd.Dir, "probe/p_test.go") + ":12:14: zero-copy string->[]byte conversion\n"
	if got := parseTestByteCapacityFacts(cmd.Dir, []byte(diag), native)[p].capMode(); got != testByteCopiesLength {
		t.Fatalf("snapshot diagnostics resolved to %q", got)
	}
	if sites[0].file != filepath.Join(root, "probe/p_test.go") {
		t.Fatal("original provenance was replaced by snapshot location")
	}
}
