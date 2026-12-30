package compiler

import (
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Exact unchanged staged original ryanuber/go-glob commit
// 51a8f68e6c24dc43f1e371749c89a267de4ebc53, tree
// d4ddcb68faef5f526a7c49fc9b678454240f74c7. This fixture never rewrites
// the package, tests, module path, license, or other original leaves.
// The existing ordinary real-source original-unit harness independently
// joins source SHA256, declared roots, linked Rust source, native timeline,
// and both Go-free Rust profiles. BenchmarkGlob is not a unit root.
func TestTypedIRStockStringsOriginalGoGlobParity(t *testing.T) {
    typedIRMathPureOriginalUnitParity(t, func(t *testing.T) typedIRMathUnitFixture {
        t.Helper()
        pins := map[string]string{
            ".travis.yml": "1967d15fdb9b1c0fe51b5da443782f66fc7512ad1d06bfadcb6ac20d274a0bee",
            "LICENSE": "38049e50b486f5394e40b786388f4a006401996e46c7c1cd18925afe7c3b4e34",
            "glob.go": "a610ebf0cd133c9eef7786e761eaa1671bd6dc0ad93c225df3d2d99beddbd073",
            "glob_test.go": "824c4abd320944f36afae4172a50bfd26703681aabeee509a6aba460b4d09fe3",
            "go.mod": "8cb3cb5ed08de825290e18af213d9c40935f25f8a9fb48b47c726755d7c9a7e4",
        }
        manifest := filepath.Join("..", "..", "oracle", "go-glob", "sources.sha256")
        manifestInfo, err := os.Lstat(manifest)
        if err != nil || !manifestInfo.Mode().IsRegular() {
            t.Fatal("missing physical original go-glob source manifest", err)
        }
        declared,err := os.ReadFile(manifest)
        if err != nil { t.Fatal(err) }
        seen := map[string]bool{}
        for _, row := range strings.Split(strings.TrimSuffix(string(declared), "\n"), "\n") {
            fields := strings.Fields(row)
            if len(fields) != 2 || pins[fields[1]] == "" || pins[fields[1]] != fields[0] || seen[fields[1]] {
                t.Fatal("different original go-glob manifest row", row)
            }
            seen[fields[1]] = true
        }
        if len(seen) != len(pins) { t.Fatal("incomplete original go-glob source manifest") }
        dir := filepath.Join("..", "..", "upstream", "go-glob-51a8f68")
        entries, err := os.ReadDir(dir)
        if err != nil || len(entries) != len(pins) { t.Fatal("different staged original go-glob roster", err) }
        source := map[string]string{}
        for _, entry := range entries {
            name := entry.Name()
            info,err := os.Lstat(filepath.Join(dir,name))
            if err != nil || !info.Mode().IsRegular() || pins[name] == "" {
                t.Fatal("different physical original go-glob leaf", name, err)
            }
            raw,err := os.ReadFile(filepath.Join(dir,name))
            if err != nil || fmt.Sprintf("%x",sha256.Sum256(raw)) != pins[name] {
                t.Fatal("different original go-glob source bytes",name,err)
            }
            source[name] = string(raw)
        }
        const pkg = "github.com/ryanuber/go-glob"
        roots := map[string]typedIRMathUnitTestRoot{}
        for _, name := range []string{"TestEmptyPattern","TestEmptySubject","TestPatternWithoutGlobs","TestGlob"} {
            roots[name] = typedIRMathUnitTestRoot{Name:name,Package:pkg,Go:"glob_test.go"}
        }
        t.Logf("actual pinned go-glob source manifest SHA256 %x, five original leaves",sha256.Sum256(declared))
        return typedIRMathUnitFixture{source:source,roots:roots,nativePackage:pkg,stockIter:true}
    })
    t.Log("actual original go-glob four Test roots: native Go and Go-free typed-IR Rust debug/release")
}
