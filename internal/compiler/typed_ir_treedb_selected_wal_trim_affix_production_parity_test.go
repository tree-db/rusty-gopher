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

type typedIRSelectedWALTrimAffixFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB WAL filename lexical parsing declaration and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// This fixture preserves the original selected helper, ordinary valid filename prefixes, lane numbers and uint64 boundaries.
func TestTypedIRTreeDBSelectedWALTrimAffixOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_wal_trim_affix")
	read := func(t *testing.T, path string, pin typedIRSelectedWALTrimAffixFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected WAL filename lexical parsing input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected WAL filename lexical parsing input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedWALTrimAffixFilePin{12629, "220ecece04e045ee62717853e14fec8363e528ed4bff7e13e9ed6fbda7321375"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedWALTrimAffixFilePin
		pins         map[string]typedIRSelectedWALTrimAffixFilePin
	}{
		{"selected", "example.org/ordinary-wal-logseq-selected", 13, typedIRSelectedWALTrimAffixFilePin{507, "8d599f30ca96ff5514b8712ff12278be3faeaec18bbb3ecf6044d7da1de9d31f"}, map[string]typedIRSelectedWALTrimAffixFilePin{
			"LICENSE":                 {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"go.mod":                  {59, "762d52667cbd797c788169caa1a3c53bb3509e8b0524c813f48646cef67aa4ac"},
			"main.go":                 {492, "e37ac113f30234f7ead44840f1452c7556028e21db4a734927a381a95fe6d8f0"},
			"wal_logseq_selected.go": {1899, "43871640a4665db3dab0c68b04ad736cd7ecfec863c0f2763fe1e0305e0ed16b"},
		}},
	}
	_ = read(t, "native.status", typedIRSelectedWALTrimAffixFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "native.stdout", typedIRSelectedWALTrimAffixFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "receipt.json", typedIRSelectedWALTrimAffixFilePin{15385, "a72431f473fe0b133cbe50c68fdd81317b9da054be95c514a36a31b580c8a5e7"})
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
						t.Fatal("noncanonical exact selected WAL filename lexical parsing input root", temp, err)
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
							t.Fatal("different actual selected WAL filename lexical parsing manifest", err)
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
						rust, err := os.ReadFile(filepath.Join(generated, "src/go/wal_logseq_selected.rs"))
						if err != nil {
							t.Fatal("missing exact WAL lexical parser counterpart", err)
						}
						for marker, count := range map[string]int{"__rg_input.starts_with(__rg_affix)": 6, "__rg_input.ends_with(__rg_affix)": 1} {
							if strings.Count(string(rust), marker) != count {
								t.Fatal("missing exact canonical raw-byte TrimPrefix/TrimSuffix source marker", marker)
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
