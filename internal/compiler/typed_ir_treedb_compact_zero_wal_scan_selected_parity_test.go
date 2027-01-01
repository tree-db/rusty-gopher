package compiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The original compact-zero scan declaration closure is selected from
// TreeDB's commitlog source without changing any of its function bodies.
func TestTypedIRTreeDBCompactZeroWALScanSelectedProductionParity(t *testing.T) {
	const fixtureDir = "../../testdata/typed_ir/treedb_compact_zero_wal_scan_selected"
	const module = "example.com/compactzeroscan"
	typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
		layout: "readable",
		canonicalStockFmt: true,
		sourceLoader: func(t *testing.T) map[string]string {
			t.Helper()
			source := make(map[string]string)
			for _, row := range []struct{ name, digest string }{
				{"original.go", "286a376b783f33160b873b1fc023ab9e3ed2060ea68ad1e987643cfbc2c8601b"},
				{"main.go", "b37cdd410d01576d469e896ec1ac4795c48432f0ad71e51451af370d9ff5f7a1"},
				{"go.mod", "79b431faf979acf4d52f56d22547174d6b5f1348072cda9a6ada484b37b8b544"},
			} {
				raw, err := os.ReadFile(filepath.Join(fixtureDir, row.name+".txt"))
				if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != row.digest {
					t.Fatalf("different selected original/caller source %s: %v", row.name, err)
				}
				source[row.name] = string(raw)
			}
			return source
		},
		aliases: map[string]string{module: "compactzeroscan"},
		packages: map[string]string{"original.go": module, "main.go": module},
		expectedStderr: "v2 1 2 3 0 97\nv2 1 0 3 7 -1\nv2 true 2 8 90\nv3 1 1 3 0 120\nv3 1 1 3 7 121\nv3 true 2 8 90\nstop 1 true false\nnilvisit true true\nempty true\nshort 0 true\nzerolen 0 true\ncount 0 true\nkeylen 1 true\ntrailing 1 true\n",
		verifySources: func(t *testing.T, readFile func(string, string) []byte, plain, readable string) {
			t.Helper()
			for _, layout := range []string{plain, readable} {
				original := readFile(layout, "src/go/original.rs")
				caller := readFile(layout, "src/go/main.rs")
				for _, name := range []string{"scanRawKVZeroBatchPayload", "readCompactZeroKeyLen", "rawKVZeroOpHeaderSizeForVersion"} {
					if !bytes.Contains(original, []byte(name)) {
						t.Fatal("selected original compact-zero scan root missing", name)
					}
				}
				if !bytes.Contains(caller, []byte("scanRawKVZeroBatchPayload")) || !bytes.Contains(original, []byte(".call_or(")) || !bytes.Contains(caller, []byte("crate::go_callable::Func::new(move |")) {
					t.Fatal("selected scanner/callback source edge missing")
				}
			}
		},
	})
}
