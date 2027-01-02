package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type typedIRMathLog2FixturePin struct {
	bytes int
	hash  string
}

// Exact ordinary finite and IEEE special-value source fixtures measured
// separately on the selected Go1.26.3 linux/amd64 v1 profile. The
// ordinary source-first fixture authority checks native execution before
// linked Rust, for each independent default/readable layout. Historical
// receipts record actual generated paths and linked outcomes rather than
// claiming that future generated files must have identical Rust bytes.
func TestTypedIRMathLog2OrdinaryProductionParity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "math_log2_selected")
	read := func(t *testing.T, n string, pin typedIRMathLog2FixturePin) []byte {
		t.Helper()
		f := filepath.Join(root, filepath.FromSlash(n))
		i, err := os.Lstat(f)
		if err != nil || !i.Mode().IsRegular() || i.Size() != int64(pin.bytes) {
			t.Fatal("different exact Log2 fixture", n, err)
		}
		b, err := os.ReadFile(f)
		sum := sha256.Sum256(b)
		if err != nil || len(b) != pin.bytes || hex.EncodeToString(sum[:]) != pin.hash {
			t.Fatal("different exact Log2 source/native receipt", n, err)
		}
		return b
	}
	_ = read(t, "actual-evidence.json", typedIRMathLog2FixturePin{22402, "75440174134993a11abc758d28b1103c0c095cbabbb8f84f31b1dbd8847081f1"})
	_ = read(t, "source-pair-receipt.json", typedIRMathLog2FixturePin{25175, "fd78a5684f34caa7ca41eec4fc32aaf2d7e75eab6e25641ad963ae780a7e300b"})
	cases := []struct {
		tag, name, module        string
		rows                     int
		expected, status, stdout typedIRMathLog2FixturePin
		inputs                   map[string]typedIRMathLog2FixturePin
	}{
		{"finite", "log2probe.go", "example.test/ordinary-math-log2", 33, typedIRMathLog2FixturePin{1245, "cc02e5bd98a87e283e1d2ee236dc85fcbe7ebfbffdfdde3c872a240db714545b"}, typedIRMathLog2FixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"}, typedIRMathLog2FixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}, map[string]typedIRMathLog2FixturePin{
			"go.mod":       {50, "7ae9e11012bb79da5ee3e3db681f04277f0122a6b0cb20439dd07584dfa21759"},
			"log2probe.go": {932, "5fe11ddb37598a5e0ab5df7372b60c1c29be8191af1e12528ba8642b6ed52140"},
		}},
		{"ieee", "main.go", "example.invalid/log2special", 15, typedIRMathLog2FixturePin{591, "cbf5011db06e93f2fa3599e915d5cfff2f4130c8f8819ef953acb274c9726a44"}, typedIRMathLog2FixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"}, typedIRMathLog2FixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}, map[string]typedIRMathLog2FixturePin{
			"go.mod":  {44, "71e4ce8558df763d396843cc52d23b483b5adc22ca5ad8e9ff2621139f402ee6"},
			"main.go": {614, "11a922f3a35d7bc0368c838d3c9e32227a102145978179bc663a38088a6d0f36"},
		}},
	}
	for _, c := range cases {
		for _, layout := range []string{"default", "readable"} {
			t.Run(c.tag+"-"+layout, func(t *testing.T) {
				expected := string(read(t, c.tag+"/expected.stderr", c.expected))
				if strings.Count(expected, "\n") != c.rows || !strings.HasSuffix(expected, "\n") || string(read(t, c.tag+"/native.status", c.status)) != "0\n" || len(read(t, c.tag+"/native.stdout", c.stdout)) != 0 {
					t.Fatal("different exact Log2 native process oracle")
				}
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					t.Helper()
					temp, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(temp) {
						t.Fatal("noncanonical Log2 fixture root", err)
					}
					inputs := map[string][]byte{}
					var original []byte
					for name, pin := range c.inputs {
						b := read(t, c.tag+"/"+name+".txt", pin)
						path := filepath.Join(temp, name)
						if err := os.WriteFile(path, b, 0600); err != nil {
							t.Fatal(err)
						}
						inputs[path] = b
						if name == c.name {
							original = b
						}
					}
					if original == nil || len(inputs) != 2 {
						t.Fatal("different exact Log2 input roster")
					}
					mainRust := "src/go/" + strings.TrimSuffix(c.name, ".go") + ".rs"
					zero := 0
					return typedIRNumericParityArchiveFixture{root: temp, inputs: inputs, mainRust: mainRust, linkedRust: []string{mainRust}, ordinaryProcessStatus: &zero, verifyEmission: func(t *testing.T, generated string) {
						t.Helper()
						raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
						var m struct {
							Schema, Backend string
							Files           []Entry
						}
						if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 {
							t.Fatal("different actual selected Log2 manifest", err)
						}
						row := m.Files[0]
						if row.Go != c.name || row.Rust != mainRust || row.Package != c.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(original)) {
							t.Fatal("different actual exact ordinary Log2 counterpart", row)
						}
						b, err := os.ReadFile(filepath.Join(generated, filepath.FromSlash(mainRust)))
						if err != nil {
							t.Fatal(err)
						}
						typedIRMathLog2AssertSelectedSource(t, b)
						if bytes.Contains(b, []byte(".log2()")) || bytes.Contains(b, []byte(".mul_add(")) {
							t.Fatal("unproved host logarithm or fused mapping")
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
