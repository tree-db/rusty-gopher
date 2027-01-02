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

type typedIRSelectedANSFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB ANS declaration fixtures and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// These fixtures do not claim whole PCO codec, malformed or stress coverage.
func TestTypedIRTreeDBSelectedANSOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_ans")
	read := func(t *testing.T, path string, pin typedIRSelectedANSFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected ANS input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected ANS input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedANSFilePin{10472, "7a469c07bda654cd2983ff4bbb1295879e1017a46c56c4341b52935ee4bb755d"})
	cases := []struct {
		name, module      string
		rows              int
		expected, receipt typedIRSelectedANSFilePin
		pins              map[string]typedIRSelectedANSFilePin
	}{
		{"ans", "example.org/ans-selected", 116, typedIRSelectedANSFilePin{2477, "1be62994a33030f84396a3d7dad043ed41856e90543ac8d93da024dd66d1377b"}, typedIRSelectedANSFilePin{13731, "3754ef831dacb8a70678aff121bd1f03bce147ff22b4d734e98050a2336dc795"}, map[string]typedIRSelectedANSFilePin{
			"LICENSE":         {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"ans_selected.go": {4624, "3dfdb31b49af2df14627840ed9173d4dd7700bea9a9234c05c8b7a939b8b1f6d"},
			"go.mod":          {43, "b041d4800e91f251ab5c6e0be7aab96e997d621bbfb7465fbb4dea96667f3216"},
			"main.go":         {1271, "614686e83dce435535cff82e4c1df457c588216299a051c7cc454fae83b9182e"},
		}},
	}
	for _, c := range cases {
		for _, layout := range []string{"default", "readable"} {
			t.Run(c.name+"-"+layout, func(t *testing.T) {
				expected := string(read(t, c.name+"/expected.stderr", c.expected))
				if strings.Count(expected, "\n") != c.rows || !strings.HasSuffix(expected, "\n") {
					t.Fatal("different measured native result rows")
				}
				if string(read(t, c.name+"/native.status", typedIRSelectedANSFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})) != "0\n" || len(read(t, c.name+"/native.stdout", typedIRSelectedANSFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})) != 0 {
					t.Fatal("different exact frozen native status/stream")
				}
				_ = read(t, c.name+"/source-pair-receipt.json", c.receipt)
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					t.Helper()
					temp, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(temp) {
						t.Fatal("noncanonical exact selected ANS input root", temp, err)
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
							t.Fatal("different actual selected ANS manifest", err)
						}
						seen := map[string]bool{}
						for _, row := range m.Files {
							body, ok := source[row.Go]
							want := "src/go/" + strings.TrimSuffix(row.Go, ".go") + ".rs"
							if !ok || seen[row.Go] || row.Rust != want || row.Package != c.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(body)) {
								t.Fatal("different exact actual source counterpart", row)
							}
							seen[row.Go] = true
							if row.Go == "ans_selected.go" {
								generatedBody, err := os.ReadFile(filepath.Join(generated, filepath.FromSlash(want)))
								if err != nil || strings.Count(string(generatedBody), "__rg_frac <= f64::from_bits(0x3fe6a09e667f3bcdu64)") != 2 || strings.Count(string(generatedBody), "(__rg_log * f64::from_bits(0x3ff71547652b82feu64)) + (__rg_exp as f64)") != 2 {
									t.Fatal("different actual selected generic Log2 operations", err)
								}
							}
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
