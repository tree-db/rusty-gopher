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

type typedIRSelectedBRQFWHTFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB scalar declaration fixtures and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// These fixtures do not claim whole-package, SIMD, dispatch or error coverage.
func TestTypedIRTreeDBSelectedBRQFWHTOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_brq_fwht")
	read := func(t *testing.T, path string, pin typedIRSelectedBRQFWHTFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected scalar input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected scalar input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedBRQFWHTFilePin{19693, "05f283d499b9d21dbb0fa4b37ffdd48a50ae9f5852d1ce6cf0cd0165c51421b7"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedBRQFWHTFilePin
		pins         map[string]typedIRSelectedBRQFWHTFilePin
	}{
		{"brq", "example.org/brq-selected", 30, typedIRSelectedBRQFWHTFilePin{517, "235c9f2cf9f231bcc443de4e6f955b31361207d6bf8f87a25c66c49f878bc265"}, map[string]typedIRSelectedBRQFWHTFilePin{
			"LICENSE":         {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"brq_selected.go": {2072, "93368192b03b9da6bfcf4269890ceedc522cf8b616e41ca93b53c742512eeb54"},
			"go.mod":          {43, "cc3f11e58448d1016106db464cc6c5a9e41a7e439f33f2c981ca08f176e81b8c"},
			"main.go":         {1301, "958ea949e840e891390cd4c7bdcd867c6dc941a2bf499c4e629ab6995de83370"},
		}},
		{"fwht", "example.org/fwht-selected", 141, typedIRSelectedBRQFWHTFilePin{3721, "81bc6f10f6e4c14532fa07446f2ccb3a1e8ff4b0b33447890fe6e7017a0c86f5"}, map[string]typedIRSelectedBRQFWHTFilePin{
			"LICENSE":          {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"fwht_selected.go": {2066, "601027c4b68e9bb2ea4a63e709bc84ff94bc59836a734c059dde97d9840d6f8b"},
			"go.mod":           {44, "64d7fa67126fdb5d24ad729d13177e90273e54a53ffa7de68948f99997f5cdb2"},
			"main.go":          {1071, "c869d1eef3457805c73bce186db7a506cf62a68c837eec7278185e8165a58f14"},
		}},
	}
	for _, c := range cases {
		for _, layout := range []string{"default", "readable"} {
			t.Run(c.name+"-"+layout, func(t *testing.T) {
				expected := string(read(t, c.name+"/expected.stderr", c.expected))
				if strings.Count(expected, "\n") != c.rows || !strings.HasSuffix(expected, "\n") {
					t.Fatal("different measured native result rows")
				}
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					t.Helper()
					temp, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(temp) {
						t.Fatal("noncanonical exact selected scalar input root", temp, err)
					}
					inputs := map[string][]byte{}
					source := map[string][]byte{}
					var linked []string
					for name, pin := range c.pins {
						saved := name + ".txt"
						if name == "LICENSE" {
							saved = "LICENSE-TreeDB"
						}
						raw := read(t, c.name+"/"+saved, pin)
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
						}
						if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != len(source) {
							t.Fatal("different actual selected scalar manifest", err)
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
