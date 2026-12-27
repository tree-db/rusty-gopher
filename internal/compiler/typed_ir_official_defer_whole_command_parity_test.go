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

// Independently selected untouched official whole command. The pinned
// source checks deferred loop arguments/LIFO order and variadic
// interface forwarding through fmt.Sprint. No source rewriting.
func TestTypedIROfficialDeferWholeCommandParity(t *testing.T) {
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
    typedIRNumericProductionParity(t, "example.test/official-defer-whole-command", string(source), 0)
}
