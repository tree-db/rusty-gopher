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

type typedIRSelectedFP8FilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB scalar FP8 declarations and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// This finite fixture excludes nonfinite values, LUT, SIMD and dispatch.
func TestTypedIRTreeDBSelectedFP8OrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_fp8")
	read := func(t *testing.T, path string, pin typedIRSelectedFP8FilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected FP8 input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected FP8 input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedFP8FilePin{9809, "6bd6b4b08b102a88a5275ef3b2b91c163433fd483e99ba513c6ae52e32b12353"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedFP8FilePin
		pins         map[string]typedIRSelectedFP8FilePin
	}{
		{"finite", "example.org/treedb-fp8-selected", 286, typedIRSelectedFP8FilePin{5333, "9bcca7eb987d878d9f174d9b0e5021bbdf0718040fc53a409cde44d5f86e47e1"}, map[string]typedIRSelectedFP8FilePin{
			"LICENSE":         {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"go.mod":          {50, "f35a265bdc9f303b77665168c29531ab4cc1f57ab97ea12263b31fb9d177feec"},
			"main.go":         {1104, "7233061efdc9048e5f4879962715db65e055fb047509e7408a9dff7c5ef74b2e"},
			"fp8_selected.go": {2278, "7cbfd38efdf0b2ec86cc90d04ad7ef604d494aae7034d18336882f541ea0b036"},
		}},
	}
	_ = read(t, "native.status", typedIRSelectedFP8FilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "native.stdout", typedIRSelectedFP8FilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "receipt.json", typedIRSelectedFP8FilePin{13727, "ef916644eb208d892a67c0c019eff5a7fe6df4ce30a4569101d0fbdc596d6512"})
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
						t.Fatal("noncanonical exact selected FP8 input root", temp, err)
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
							t.Fatal("different actual selected FP8 manifest", err)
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
