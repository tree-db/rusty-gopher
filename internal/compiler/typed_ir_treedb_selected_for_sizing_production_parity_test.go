package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type typedIRSelectedFORFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB FOR sizing and offset-width declarations and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// This fixture excludes encode/decode, malformed input and overflow/error execution.
func TestTypedIRTreeDBSelectedFORSizingOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_for_sizing")
	read := func(t *testing.T, path string, pin typedIRSelectedFORFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected FOR sizing input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected FOR sizing input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedFORFilePin{9658, "4fb2b1ab6ba004685d3454a6f1f3294dbf4e3d3c062703be8f9c11885e7d23c5"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedFORFilePin
		pins         map[string]typedIRSelectedFORFilePin
	}{
		{"bounded", "example.org/treedb-for-selected", 198, typedIRSelectedFORFilePin{6920, "704483c072cd937f9bb5026b4acdcc8ccebba7ed77337c0b2222bea19381c54c"}, map[string]typedIRSelectedFORFilePin{
			"LICENSE":         {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"go.mod":          {50, "ce15070fb0891e09903a3d2c402fc1ec3984018e42684038ec979f03bc9f5a85"},
			"main.go":         {1138, "7ef77f14ee2057317a3696f90676808900ebf50882e16aeda697a61d4b86abf1"},
			"for_selected.go": {1888, "d8d4a2cf559b826bd5b66f8a723d2d3723a0460fce9ff002a17d9627086b17b0"},
		}},
	}
	_ = read(t, "native.status", typedIRSelectedFORFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "native.stdout", typedIRSelectedFORFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "receipt.json", typedIRSelectedFORFilePin{13727, "cfd1dff00bf65f1d222ecc666e926544496c1c4cd744cac3ac4bbbad6ae5a34d"})
	for _, c := range cases {
		for _, layout := range []string{"default", "readable"} {
			t.Run(c.name+"-"+layout, func(t *testing.T) {
				expected := string(read(t, "expected.stderr", c.expected))
				if strings.Count(expected, "\n") != c.rows || !strings.HasSuffix(expected, "\n") {
					t.Fatal("different measured native result rows")
				}
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					t.Helper()
					temp, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(temp) {
						t.Fatal("noncanonical exact selected FOR sizing input root", temp, err)
					}
					inputs := map[string][]byte{}
					source := map[string][]byte{}
					var linked []string
					for name, pin := range c.pins {
						saved := name + ".txt"
						if name == "LICENSE" {
							saved = "LICENSE-TreeDB"
						}
						raw := read(t, saved, pin)
						path := filepath.Join(temp, name)
						if err := os.WriteFile(path, raw, 0600); err != nil {
							t.Fatal(err)
						}
						inputs[path] = raw
						if strings.HasSuffix(name, ".go") {
							source[name] = raw
							linked = append(linked, "src/go/"+strings.TrimSuffix(name, ".go")+".rs")
						}
					}
					sort.Strings(linked)
					if len(source) != len(c.pins)-2 || len(source) < 2 || source["main.go"] == nil {
						t.Fatal("different exact physical selected source roster")
					}
					zero := 0
					return typedIRNumericParityArchiveFixture{root: temp, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: linked, ordinaryProcessStatus: &zero, verifyEmission: func(t *testing.T, generated string) {
						t.Helper()
						raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
						var m struct {
							Schema, Backend string
							Files           []Entry
							NotSelected     []json.RawMessage `json:"not_selected"`
						}
						if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.NotSelected) != 0 || len(m.Files) != len(source) {
							t.Fatal("different actual selected FOR sizing manifest", err)
						}
						seen := map[string]bool{}
						for _, row := range m.Files {
							body, ok := source[row.Go]
							want := "src/go/" + strings.TrimSuffix(row.Go, ".go") + ".rs"
							if !ok || seen[row.Go] || row.Rust != want || row.Package != c.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(body)) {
								t.Fatal("different exact actual source counterpart", row)
							}
							seen[row.Go] = true
							info, err := os.Lstat(filepath.Join(generated, filepath.FromSlash(want)))
							if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
								t.Fatal("missing original source counterpart", want, err)
							}
						}
					}}
				}
				if layout == "readable" {
					typedIRNumericProductionParityCheckedReadableFixtureMode(t, c.rows, "", &expected, factory)
				} else {
					typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, c.rows, "", &expected, true, factory)
				}
			})
		}
	}
}
