package main

import (
	"go/ast"
	"path/filepath"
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
