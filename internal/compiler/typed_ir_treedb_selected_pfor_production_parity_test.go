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

type typedIRSelectedPFORFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB PFOR planner and bounded packing declarations and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// This fixture excludes full-package encode/decode, malformed input and overflow/error execution.
func TestTypedIRTreeDBSelectedPPFORPlannerPackingOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_pfor")
	read := func(t *testing.T, path string, pin typedIRSelectedPFORFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected PFOR planner and packing input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected PFOR planner and packing input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedPFORFilePin{9843, "8b9e6abb3b2edc62ba6b1170efad1fe04a0577c98d7140541543233b33528112"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedPFORFilePin
		pins         map[string]typedIRSelectedPFORFilePin
	}{
		{"bounded", "example.org/treedb-pfor-selected", 181, typedIRSelectedPFORFilePin{1693, "9fd65f9380bcbe88009f338483016e187408a1c7ebd5448fc5fd5f923658d866"}, map[string]typedIRSelectedPFORFilePin{
			"LICENSE":         {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"go.mod":          {51, "3a7e91592daffecd64dfdde1414cf41b5542e3e9545e958a054a4732aa2e4c06"},
			"main.go":         {1176, "d1f981920d7ae73960d3c279e5cc93fa263673f6d216daf93b752602be3d6f07"},
			"pfor_selected.go": {3864, "696c9f6a8f2222187d9ad894af0a4d2f7a4d3b93e7983a1432aa5ddbfe1bc988"},
		}},
	}
	_ = read(t, "native.status", typedIRSelectedPFORFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "native.stdout", typedIRSelectedPFORFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "receipt.json", typedIRSelectedPFORFilePin{14771, "87d0aefad53d7074699900eed0331739a320b21126e41932309efd4fcfb1dc35"})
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
						t.Fatal("noncanonical exact selected PFOR planner and packing input root", temp, err)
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
							t.Fatal("different actual selected PFOR planner and packing manifest", err)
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
