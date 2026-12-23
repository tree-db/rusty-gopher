package compiler

import (
	"path/filepath"
	"testing"
)

func TestStockExternalIOEmissionKeepsVerifiedSourceRoot(t *testing.T) {
	// The guarded query must work even when executing another Go process
	// would fail. This does not select or run another toolchain.
	t.Setenv("GOTOOLCHAIN", "go1.999.0")
	t.Setenv("PATH", t.TempDir())
	root := t.TempDir()
	c := &Compiler{root: root, stockExternalUnit: &stockExternalReadWriterPlan{}}
	want := filepath.Join(root, "io", "io.go")
	if got := c.pinnedIOPath("io.ReadAtLeast"); got != want {
		t.Fatalf("stock external runtime source = %q; want %q", got, want)
	}
}
