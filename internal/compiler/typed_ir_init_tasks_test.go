package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Both real archives define the expected task. A symbol-only check would
// accept the replacement, even though list selected another build.
func TestTypedIRStartupArchiveIdentity(t *testing.T) {
	typedIRMathPureTestProfile(t)
	cache := t.TempDir()
	profile := typedIRGoEnvironment{GOCACHE: cache, GOROOT: runtime.GOROOT()}
	compile := func(pkg, id, value string) typedIRSelectedListPackage {
		t.Helper()
		src := filepath.Join(cache, pkg+".go")
		out := filepath.Join(cache, pkg+".a")
		if err := os.WriteFile(src, []byte("package "+pkg+"\nfunc init() { println("+value+") }\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := typedIRGoOutput(cache, "tool", "compile", "-pack", "-p", pkg, "-buildid", id, "-o", out, src); err != nil {
			t.Fatal(err)
		}
		var row typedIRSelectedListPackage
		row.ImportPath, row.Export, row.BuildID = pkg, out, id
		return row
	}
	rows := map[string]typedIRSelectedListPackage{
		"runtime": compile("runtime", "runtime-id", "1"),
		"main":    compile("main", "original-id", "2"),
	}
	inspect := func() error {
		_, err := typedIRExecutableInitTasks(rows, nil, "main", func(id string) string { return id }, profile, typedIRGoCommand(cache, "env"), captureTypedIRStartupSDK(profile.GOROOT))
		return err
	}
	if err := inspect(); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(t.TempDir(), "main.a")
	if _, err := snapshotTypedIRInitArchive(rows["main"], "main", copyPath, 1); err == nil {
		t.Fatal("ignored aggregate archive bound")
	}
	if _, err := snapshotTypedIRInitArchive(rows["main"], "main", copyPath, 1<<30); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(rows["main"].Export)
	if err != nil {
		t.Fatal(err)
	}
	next := compile("main", "substitute-id", "3")
	if saved, err := os.ReadFile(copyPath); err != nil || !bytes.Equal(saved, original) {
		t.Fatal("cache replacement changed checked bytes")
	}
	for _, bad := range [][]byte{nil, []byte("build id \"original-id\"\n"), bytes.Replace(original, []byte("__.PKGDEF"), []byte("other"), 1), bytes.Replace(original, []byte("go object "), []byte("foreign "), 1)} {
		if typedIRInitArchiveID(bad, "original-id") {
			t.Fatal("accepted unrelated build ID")
		}
	}
	if err := inspect(); err == nil || !strings.Contains(err.Error(), "different executable export build ID: main") {
		t.Fatalf("replaced main archive: %v", err)
	}
	rows["main"] = next
	if err := inspect(); err != nil {
		t.Fatal(err)
	}
}
