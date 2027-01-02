package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type typedIRUTF8EncodeRuneFixturePin struct {
	bytes int
	hash  string
}

// The exact measured ordinary EncodeRune fresh alias/sentinel witness.
// Source ownership and emitted helper census precede any linked runtime.
func TestTypedIRUTF8EncodeRuneOrdinaryProductionParity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "ordinary_utf8_encode_rune")
	read := func(t *testing.T, n string, p typedIRUTF8EncodeRuneFixturePin) []byte {
		t.Helper()
		f := filepath.Join(root, n)
		i, err := os.Lstat(f)
		if err != nil || !i.Mode().IsRegular() || i.Size() != int64(p.bytes) {
			t.Fatal("different exact UTF8 EncodeRune fixture", n, err)
		}
		b, err := os.ReadFile(f)
		if err != nil || len(b) != p.bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.hash {
			t.Fatal("different exact UTF8 EncodeRune fixture bytes", n, err)
		}
		return b
	}
	_ = read(t, "actual-evidence.json", typedIRUTF8EncodeRuneFixturePin{5343, "cf0ad57d8493f1e10dd98e87b359904dd67181892c1d4fd3c19cf18505b16667"})
	_ = read(t, "source-pair-receipt.json", typedIRUTF8EncodeRuneFixturePin{12718, "469706da5e1c149403b7381bbebe53f86725ce1a45db2c7d3380fd96bb920657"})
	native := read(t, "expected.stderr", typedIRUTF8EncodeRuneFixturePin{419, "4ee6ae38353133e2157a4c9c192b3ce05ec73df3197bc4440ca91c72b68e2daa"})
	status := read(t, "native.status", typedIRUTF8EncodeRuneFixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	stdout := read(t, "native.stdout", typedIRUTF8EncodeRuneFixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	expected := string(native)
	if string(status) != "0\n" || len(stdout) != 0 || strings.Count(expected, "\n") != 11 || !strings.HasSuffix(expected, "\n") {
		t.Fatal("different exact native EncodeRune oracle")
	}
	factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
		t.Helper()
		temp, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(temp) {
			t.Fatal("noncanonical EncodeRune fixture", err)
		}
		inputs := map[string][]byte{}
		for n, p := range map[string]typedIRUTF8EncodeRuneFixturePin{
			"main.go": {449, "7bf1a805ee5fb59597efdb1f678802319c05c077789ddf196e7faacdee6638b3"},
			"go.mod":  {59, "c3fd60e1082cfc0628c52794ab703788a9936a4ae78476f02a2b47af545268f5"},
		} {
			b := read(t, n+".txt", p)
			f := filepath.Join(temp, n)
			if err := os.WriteFile(f, b, 0600); err != nil {
				t.Fatal(err)
			}
			inputs[f] = b
		}
		counterpart := "src/go/main.rs"
		zero := 0
		return typedIRNumericParityArchiveFixture{root: temp, inputs: inputs, mainRust: counterpart, linkedRust: []string{counterpart}, ordinaryProcessStatus: &zero, verifyEmission: func(t *testing.T, generated string) {
			t.Helper()
			raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
			var m struct {
				Schema, Backend string
				Files           []Entry
				NotSelected     []json.RawMessage `json:"not_selected"`
			}
			if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 || len(m.NotSelected) != 0 {
				t.Fatal("different actual UTF8 EncodeRune manifest", err)
			}
			row := m.Files[0]
			if row.Go != "main.go" || row.Rust != counterpart || row.Package != "example.invalid/utf8-encode-rune-neutral" || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(inputs[filepath.Join(temp, "main.go")])) {
				t.Fatal("different actual ordinary EncodeRune counterpart", row)
			}
			raw, err = os.ReadFile(filepath.Join(generated, filepath.FromSlash(counterpart)))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if strings.Count(text, "crate::go_native_utf8_string::encode_rune(") != 1 {
				t.Fatal("different EncodeRune alias/sentinel source geometry")
			}
			raw, err = os.ReadFile(filepath.Join(generated, "src", "go_native_utf8_string.rs"))
			if err != nil {
				t.Fatal(err)
			}
			text = string(raw)
			if strings.Count(text, "pub(crate) fn encode_rune(") != 1 || strings.Count(text, "pub(crate) fn decode_last_bytes(") != 0 || strings.Count(text, "pub(crate) fn valid_bytes(") != 0 {
				t.Fatal("different conditional UTF8 EncodeRune owner asset")
			}
		}}
	}
	t.Run("default", func(t *testing.T) {
		typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 11, "", &expected, true, factory)
	})
	t.Run("readable", func(t *testing.T) {
		typedIRNumericProductionParityCheckedReadableFixtureMode(t, 11, "", &expected, factory)
	})
}
