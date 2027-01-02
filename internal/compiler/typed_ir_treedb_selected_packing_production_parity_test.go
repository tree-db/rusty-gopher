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

type typedIRSelectedPackingFilePin struct {
	bytes int
	hash  string
}

// Exact selected original TreeDB packing declaration fixtures and authored
// valid drivers. Historical measurement provenance is separately pinned;
// fresh source-first default/readable ordinary parity uses the generic
// strict linked-fixture authority and preserves every physical source file.
// These fixtures do not claim whole-package, SIMD, dispatch or error coverage.
func TestTypedIRTreeDBSelectedPackingOrdinarySourceFirst(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_selected_packing")
	read := func(t *testing.T, path string, pin typedIRSelectedPackingFilePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() != int64(pin.bytes) {
			t.Fatal("different exact selected packing input", path, err)
		}
		raw, err := os.ReadFile(f)
		sum := sha256.Sum256(raw)
		if err != nil || len(raw) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact selected packing input bytes", path, err)
		}
		return raw
	}
	_ = read(t, "actual-evidence.json", typedIRSelectedPackingFilePin{20085, "fe567f23273f97bd13ffee00e879c00b1307084404f01b6b8c270ef1965a62c0"})
	cases := []struct {
		name, module string
		rows         int
		expected     typedIRSelectedPackingFilePin
		pins         map[string]typedIRSelectedPackingFilePin
	}{
		{"bytesplit", "example.org/treedb-bytesplit2-selected", 56, typedIRSelectedPackingFilePin{316, "afc53fe409d4fc48e078950c8c12c56e34d2d6a0ebea73f285b27b7d5c61491a"}, map[string]typedIRSelectedPackingFilePin{
			"LICENSE":               {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"bytesplit_selected.go": {1387, "19f461a4e4515b75afdc21bd1555cc4c2e606c366bf354f6e7e6c8cbf3c9dcfc"},
			"dense_selected.go":     {126, "bac4beb466141beb60c0a9ef9042b7e6b535c67e81f6da93cf550ad0ce42811c"},
			"go.mod":                {57, "e38439806f27b2fe3fe449a2c50b93b00d03a1dff45077ab54c90e11f09c784f"},
			"main.go":               {1019, "5a1b295578940952a1d9aac629666e0e6ab693aa4c84c5abe4fa8e32b811a424"},
		}},
		{"packbits32", "example.org/treedb-packbits32-selected", 116, typedIRSelectedPackingFilePin{533, "e69c9e91fa61cceb766aeb3684b346f224f14ba749a9f644cb4bee15f616fd0b"}, map[string]typedIRSelectedPackingFilePin{
			"LICENSE":             {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"bitpack_selected.go": {525, "80ddd31fd3233ff2158069984c1fd52aed6d2653f8f898aa35b0abe52b7ee545"},
			"go.mod":              {57, "fccdcd3d1b49d2fe6bb9e2b24af1b18c6981e9b622a91925740e1fb149166bc5"},
			"main.go":             {590, "76b9512147c3090e73f56cd963dfb1824b2c5b8143a154179c7289c99e342d6e"},
		}},
		{"packeduint", "example.org/treedb-packeduint-selected", 120, typedIRSelectedPackingFilePin{1231, "d5e9dacbf095cece4f8f6f2951fa9a631b99907ba2397c59cc9bdd37bf3b755f"}, map[string]typedIRSelectedPackingFilePin{
			"LICENSE":                {1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
			"arithmetic_selected.go": {569, "97f2a17fc51c5c6c958cb044e7b65e27752d7305ea815f31ae0d043d57c02d98"},
			"go.mod":                 {57, "d339c05f1e14117db7c91e6f3187588e354897b4e6d116e9b8b0f8639266795e"},
			"main.go":                {1049, "53a73a0ee714ca681ee5fa75805b82a13b3aaf2b1faa69c439491ab6d1ad6f7f"},
			"packed_selected.go":     {3630, "d6843df518153c0f4aec42548ccd159b54aa1d7a68d1c079480cd74b7f1cc25a"},
		}},
	}
	_ = read(t, "bytesplit/native.status", typedIRSelectedPackingFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "bytesplit/native.stdout", typedIRSelectedPackingFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "bytesplit/receipt.json", typedIRSelectedPackingFilePin{14577, "40e9af06b528117e38b579066b035d67e76e08bc9d5dfda2f7f97f8f99468a2e"})
	_ = read(t, "packbits32/native.status", typedIRSelectedPackingFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "packbits32/native.stdout", typedIRSelectedPackingFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "packbits32/receipt.json", typedIRSelectedPackingFilePin{13771, "ac3bffcb7c2eebd9d5a8a9127865aecd1616df4e2ffd03b656d5672431b59155"})
	_ = read(t, "packeduint/native.status", typedIRSelectedPackingFilePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	_ = read(t, "packeduint/native.stdout", typedIRSelectedPackingFilePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	_ = read(t, "packeduint/receipt.json", typedIRSelectedPackingFilePin{15632, "2448de2baf48b4b69edc55dcd87831524e572cf5e50c839c9ce030dc6fb9604b"})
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
						t.Fatal("noncanonical exact selected packing input root", temp, err)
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
							t.Fatal("different actual selected packing manifest", err)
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
