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

type typedIRWholeTidwallMatchFilePin struct {
	bytes int
	hash  string
}

// Exact entire original tidwall/match v1.1.1 production source and authored
// ordinary valid driver. Historical native and linked evidence is pinned separately.
// The fresh source-first default/readable witness preserves both physical Go
// counterparts and uses the generic strict parity path. No stress or malformed claim.
func TestTypedIRWholeTidwallMatchOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "whole_tidwall_match")
	read := func(t *testing.T, path string, pin typedIRWholeTidwallMatchFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact whole tidwall Match input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact whole tidwall Match input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRWholeTidwallMatchFilePin{8053, "cbb7595895b971a26ce5bc95ee6f5f80362de21543890c0e0347255ddd515fb6"})
	cases := []struct {
		name, module      string
		rows              int
		expected, receipt typedIRWholeTidwallMatchFilePin
		pins              map[string]typedIRWholeTidwallMatchFilePin
	}{
		{"match", "github.com/tidwall/match", 31, typedIRWholeTidwallMatchFilePin{882, "d73070e396224ed51c43d888aaa1de9e13e91e3e28e5b3a4a5080a3f3de5e1f6"}, typedIRWholeTidwallMatchFilePin{15078, "d03db413ec85f5690856a28c5a77375a267699bb57878495f196c9d0333af315"}, map[string]typedIRWholeTidwallMatchFilePin{
			"LICENSE":           {1077, "be83ad53208d03a9fe08c7fac231cabf79422989ef5706bff217bd35104ebf07"},
			"cmd/probe/main.go": {1366, "5def9e7e5443374655cd1222953cb35cfdc52fd9e7773128085d1c08e5b6da00"},
			"go.mod":            {41, "02364e515327d9988d1f6bd37af9c584f8b98d3b4f43f9e1f18e26d76aec0f44"},
			"match.go":          {5500, "3e3006ae4a50368befa0be55d6c738815c65de7bd96a480f10409e8575dec9e1"},
		}},
	}
	for _, c := range cases {
		for _, layout := range []string{"default", "readable"} {
			t.Run(c.name+"-"+layout, func(t *testing.T) {
				expected := string(read(t, c.name+"/expected.stderr", c.expected))
				if strings.Count(expected, "\n") != c.rows || !strings.HasSuffix(expected, "\n") {
					t.Fatal("different measured native result rows")
				}
				if string(read(t, c.name+"/native.status", typedIRWholeTidwallMatchFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})) != "0\n" || len(read(t, c.name+"/native.stdout", typedIRWholeTidwallMatchFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})) != 0 {
					t.Fatal("different exact frozen native status/stream")
				}
				_ = read(t, c.name+"/source-pair-receipt.json", c.receipt)
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					t.Helper()
					temp, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(temp) {
						t.Fatal("noncanonical exact whole tidwall Match input root", temp, err)
					}
					inputs := map[string][]byte{}
					source := map[string][]byte{}
					var linked []string
					for name, pin := range c.pins {
						saved := name + ".txt"
						if name == "LICENSE" {
							saved = "LICENSE"
						}
						raw := read(t, c.name+"/"+saved, pin)
						path := filepath.Join(temp, filepath.FromSlash(name))
						if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
							t.Fatal(err)
						}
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
					if len(source) != len(c.pins)-2 || len(source) < 2 || source["cmd/probe/main.go"] == nil {
						t.Fatal("different exact physical selected source roster")
					}
					zero := 0
					return typedIRNumericParityArchiveFixture{root: temp, packageSelector: "./cmd/probe", inputs: inputs, mainRust: "src/go/cmd/probe/main.rs", linkedRust: linked, ordinaryProcessStatus: &zero, verifyEmission: func(t *testing.T, generated string) {
						t.Helper()
						raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
						var m struct {
							Schema, Backend string
							Files           []Entry
							NotSelected     []json.RawMessage `json:"not_selected"`
						}
						if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != len(source) || len(m.NotSelected) != 0 {
							t.Fatal("different actual whole tidwall Match manifest", err)
						}
						seen := map[string]bool{}
						for _, row := range m.Files {
							body, ok := source[row.Go]
							want := "src/go/" + strings.TrimSuffix(row.Go, ".go") + ".rs"
							wantPackage := c.module
							if row.Go == "cmd/probe/main.go" {
								wantPackage += "/cmd/probe"
							}
							if !ok || seen[row.Go] || row.Rust != want || row.Package != wantPackage || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(body)) {
								t.Fatal("different exact actual source counterpart", row)
							}
							seen[row.Go] = true
							if row.Go == "match.go" {
								generatedBody, err := os.ReadFile(filepath.Join(generated, filepath.FromSlash(want)))
								text := string(generatedBody)
								if err != nil || strings.Count(text, "checked private unobservable byte capacity") != 6 || strings.Count(text, "crate::go_native_utf8_string::decode_last_bytes(") != 1 || strings.Count(text, "crate::go_native_utf8_string::encode_rune(") != 1 {
									t.Fatal("different actual whole Match generic owned operations", err)
								}
								helper, err := os.ReadFile(filepath.Join(generated, "src", "go_native_utf8_string.rs"))
								text = string(helper)
								if err != nil || strings.Count(text, "pub(crate) fn encode_rune(") != 1 || strings.Count(text, "pub(crate) fn decode_last_bytes(") != 1 || strings.Count(text, "pub(crate) fn valid_bytes(") != 0 {
									t.Fatal("different conditional UTF8 helper ownership", err)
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
