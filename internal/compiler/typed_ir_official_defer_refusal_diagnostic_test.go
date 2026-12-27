package compiler

import (
    "bytes"
    "crypto/sha1"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

// Diagnostic-only companion to the immutable whole-command witness.
// The original native run is not repeated. Any typed compiler refusal
// is deliberately reported as a failing diagnostic (the normal driver
// suppresses successful per-test logs). Never merge this probe.
func TestTypedIROfficialDeferWholeCommandRefusalDiagnostic(t *testing.T) {
    typedIRMathPureTestProfile(t)
    root, err := filepath.EvalSymlinks(runtime.GOROOT())
    if err != nil || !filepath.IsAbs(root) {
        t.Fatal("actual physical official SDK root", err)
    }
    filename := filepath.Join(root, "test", "defer.go")
    info, err := os.Lstat(filename)
    if err != nil || !info.Mode().IsRegular() {
        t.Fatal("actual regular official source", err)
    }
    physical, err := filepath.EvalSymlinks(filename)
    if err != nil || physical != filename {
        t.Fatal("actual canonical official source", err)
    }
    source, err := os.ReadFile(filename)
    if err != nil {
        t.Fatal(err)
    }
    digest := sha1.New()
    fmt.Fprintf(digest, "blob %d%c", len(source), byte(0))
    digest.Write(source)
    if len(source) != 875 || fmt.Sprintf("%x", digest.Sum(nil)) != "6731ab7ee8b0123a2a2fc64027cfebb115d49d45" ||
        !bytes.HasPrefix(source, []byte("// run\n\n")) {
        t.Fatal("actual Go1.26.3 test/defer.go source differs from exact selected original")
    }
    fixture := t.TempDir()
    if err := os.WriteFile(filepath.Join(fixture,"go.mod"), []byte("module example.test/official-defer-whole-command\n\ngo 1.23\n"), 0600); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(filepath.Join(fixture,"main.go"), source, 0600); err != nil {
        t.Fatal(err)
    }
    out := filepath.Join(t.TempDir(), "generated")
    defer func() {
        v := recover()
        if v == nil { return }
        refusal, ok := v.(Reject)
        if !ok { panic(v) }
        if refusal.Code == "" || refusal.Detail == "" {
            t.Fatalf("incomplete actual source-only compiler refusal: %+v", refusal)
        }
        t.Fatalf("actual source-only original defer compiler refusal (diagnostic-only, no app): %+v", refusal)
    }()
    status := runTypedIR(fixture, ".", out, "none", "", "omit")
    t.Fatalf("source-only original defer emitter returned status %d; no app executed", status)
}
