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

type typedIRSelectedSQLTrimSpaceFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB SQL setting unquote declaration and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// This fixture preserves the original selected helper, ordinary valid values and Unicode whitespace.
func TestTypedIRTreeDBSelectedSQLTrimSpaceOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_sql_trimspace")
	read := func(t *testing.T, path string, pin typedIRSelectedSQLTrimSpaceFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected SQL setting unquote input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected SQL setting unquote input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedSQLTrimSpaceFilePin{10666, "089071fab9f06c98e7d432e1654c01d87f349108efab7c619c31def548aa8f44"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedSQLTrimSpaceFilePin
		pins         map[string]typedIRSelectedSQLTrimSpaceFilePin
	}{
		{"selected", "example.org/ordinary-sql-setting-selected", 7, typedIRSelectedSQLTrimSpaceFilePin{48, "6a531ee525f8912709a93cc3190b0c9fdcc33edee7774ec8897cf31267d68841"}, map[string]typedIRSelectedSQLTrimSpaceFilePin{
			"LICENSE":                 {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"go.mod":                  {60, "ad14a209adfa5a5575e784aaf98ee7cd24930e5528f0eff63ae5b852b9562df9"},
			"main.go":                 {267, "31a6b5e1ccefd582257b87e0e3152e5c9fbf903b3cdac2d0044d5f6aec70b4fd"},
			"sql_setting_selected.go": {245, "81c9a761b4a07c1f20ca39c569b78ce332ab2a584ae94d036107c7285f0b7e96"},
		}},
	}
	_ = read(t, "native.status", typedIRSelectedSQLTrimSpaceFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "native.stdout", typedIRSelectedSQLTrimSpaceFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "receipt.json", typedIRSelectedSQLTrimSpaceFilePin{14864, "b1a64b4a8da7238894440cb987be92b75ec184ad21331d489cfd84827d0e57e1"})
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
						t.Fatal("noncanonical exact selected SQL setting unquote input root", temp, err)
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
							t.Fatal("different actual selected SQL setting unquote manifest", err)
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
						rust, err := os.ReadFile(filepath.Join(generated, "src/go/sql_setting_selected.rs"))
						if err != nil {
							t.Fatal("missing exact SQL helper counterpart", err)
						}
						for _, marker := range []string{"crate::go_string_range::StringRange::new(__rg_input.to_vec())", "let mut __rg_start: Option<usize>", "matches!(__rg_rune, 9..=13", "__rg_input[__rg_begin..__rg_end].to_vec()"} {
							if strings.Count(string(rust), marker) != 1 {
								t.Fatal("missing exact TrimSpace source marker", marker)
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
