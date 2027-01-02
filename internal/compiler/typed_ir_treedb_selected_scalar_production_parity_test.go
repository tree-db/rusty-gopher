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

type typedIRSelectedScalarFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB scalar declaration fixtures and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// These fixtures do not claim whole-package, SIMD, dispatch or error coverage.
func TestTypedIRTreeDBSelectedScalarOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_scalar")
	read := func(t *testing.T, path string, pin typedIRSelectedScalarFilePin) []byte {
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
	_ = read(t, "actual-evidence.json", typedIRSelectedScalarFilePin{29952, "10e446ee2f72f650bd7c1388647beed7f1023fe89e154bdf1a602a37c92d4c58"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedScalarFilePin
		pins         map[string]typedIRSelectedScalarFilePin
	}{
		{"fp16", "example.org/fp16-selected", 16, typedIRSelectedScalarFilePin{507, "2f249073051cdf825fca40ab50af703aac0f8f017487a6ce2bcf08d16efb0124"}, map[string]typedIRSelectedScalarFilePin{
			"LICENSE":          {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"fp16_selected.go": {3296, "2ac43616b957be88c1ff56f29e9fbf7e391472f2e2c16972bf9be73af43f431c"},
			"go.mod":           {44, "514994e3d333a4438a16d0633cd54f1fa059594da9c5dbd77da259af4f5ca33a"},
			"main.go":          {1241, "17c4693bae2fbb8fd159d0a279b1006c40505a72fc5573f9d52b870850ff27bb"},
		}},
		{"bf16", "example.org/bf16-selected", 16, typedIRSelectedScalarFilePin{500, "d7b307979bbe2c0ccc83250ebc050506d24f07b4903bc7d201bce6a0579a2d15"}, map[string]typedIRSelectedScalarFilePin{
			"LICENSE":          {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"bf16_selected.go": {1940, "8309fb907f33176e67f1f4c4de35f731d3e9a6a9f0a157378f7e987c125bf724"},
			"go.mod":           {44, "91a49372a9f4ef3b805a58be4c1f03a77f05bd9dcde30626bbf74891d5d4b48b"},
			"main.go":          {1301, "c680ce73f5cf7340f1b44c22037cbbb3db24f50439bd8ca344264df22b42873e"},
		}},
		{"pco_delta", "example.org/pco-delta-selected", 117, typedIRSelectedScalarFilePin{5121, "8a1fa1612848d49944d5cfd35e1d6bb30525814232bd3b3acf39ffe279e4bdde"}, map[string]typedIRSelectedScalarFilePin{
			"LICENSE":            {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"delta_selected.go":  {7750, "de57f8b091be1ec0d83bc56ebdb31910379894efba77cd39d9eb3cfad814bd3e"},
			"go.mod":             {49, "718d94eeb2e8c840e8be2667d014f774fb90223feb586aec91877b4d879dc2ad"},
			"latent_selected.go": {82, "e4ca141454c7d7675ccbdae607140256e25dc75726ff031267d275459238a25f"},
			"main.go":            {1342, "73af11ae8ac6c811b5223cc5273a5bc3ff7c8f37df13f0be4c21552b0fa93757"},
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
