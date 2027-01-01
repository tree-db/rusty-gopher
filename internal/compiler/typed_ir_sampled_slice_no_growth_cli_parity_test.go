package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// The same ordinary fixture exercises a private sampled header, an
// overlapping spread, a checked make/view, and observable argument order.
// Reuse the shared current-CLI native/linked qualification in both layouts;
// this test does not select an allocator profile or a provider.
func TestTypedIRSampledSliceNoGrowthCurrentCLIParity(t *testing.T) {
	const module = "example.invalid/ordinary-local-descriptor"
	const expected = "2 3 4 20 7 72\nvalue 2 4 21 7 72\n3 3 5 10 7 3\nspread 2 4 11 30 7 3\n4 3 4 8 6 964\nmake 2 5 9 9 6 964\n"
	typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
		layout:         "readable",
		aliases:        map[string]string{module: "ordinary_local_descriptor"},
		packages:       map[string]string{"main.go": module},
		expectedStderr: expected,
		sourceLoader: func(t *testing.T) map[string]string {
			t.Helper()
			root := filepath.Join("..", "..", "testdata", "typed_ir", "sampled_slice_no_growth_append")
			read := func(name string, size int, hash string) string {
				t.Helper()
				p := filepath.Join(root, name)
				info, err := os.Lstat(p)
				if err != nil || !info.Mode().IsRegular() || info.Size() != int64(size) {
					t.Fatal("different exact sampled slice input", name, err)
				}
				raw, err := os.ReadFile(p)
				sum := sha256.Sum256(raw)
				if err != nil || len(raw) != size || hex.EncodeToString(sum[:]) != hash {
					t.Fatal("different exact sampled slice input bytes", name, err)
				}
				return string(raw)
			}
			if read("expected.stderr", 99, "2cdf494ef7c22cd2178a2c030d2fbaa3b7eeaeb39acf3363ee9aa70f31820f0e") != expected {
				t.Fatal("different sampled slice native oracle")
			}
			return map[string]string{
				"go.mod":  read("go.mod.txt", 60, "fc407108dd526a0d258f5a38f2c598ed5f9a7c87d1d92dfaf51e90eb02d0e293"),
				"main.go": read("main.go.txt", 904, "2f5298fc96222611172ccd53b74e5c7126e3c0b47aa9e9b9dcfa03d84766957d"),
			}
		},
		verifySources: func(t *testing.T, readFile func(string, string) []byte, plain, readable string) {
			t.Helper()
			for _, layout := range []string{plain, readable} {
				raw := readFile(layout, "src/go/main.rs")
				if bytes.Count(raw, []byte(".append_values(")) != 2 ||
					bytes.Count(raw, []byte(".append_slice(")) != 1 {
					t.Fatal("different actual sampled no-growth append source calls", layout)
				}
			}
		},
	})
}
