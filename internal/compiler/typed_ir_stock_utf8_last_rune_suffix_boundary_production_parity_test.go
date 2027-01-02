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

type typedIRUTF8LastRuneSuffixBoundaryFixturePin struct {
	bytes int
	hash  string
}

// The exact measured ordinary benign last-rune suffix/short visible view witness.
// Source ownership and emitted helper census precede any linked runtime.
func TestTypedIRUTF8LastRuneSuffixBoundaryOrdinaryProductionParity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "ordinary_utf8_last_rune_suffix_boundary")
	read := func(t *testing.T, n string, p typedIRUTF8LastRuneSuffixBoundaryFixturePin) []byte {
		t.Helper()
		f := filepath.Join(root, n)
		i, err := os.Lstat(f)
		if err != nil || !i.Mode().IsRegular() || i.Size() != int64(p.bytes) {
			t.Fatal("different exact UTF8 last-rune fixture", n, err)
		}
		b, err := os.ReadFile(f)
		if err != nil || len(b) != p.bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.hash {
			t.Fatal("different exact UTF8 last-rune fixture bytes", n, err)
		}
		return b
	}
	_ = read(t, "actual-evidence.json", typedIRUTF8LastRuneSuffixBoundaryFixturePin{5827, "654e3a7dde44018f9ac5aab8902c6be46fdf59ef6b107301efcf2afec6b78910"})
	_ = read(t, "source-pair-receipt.json", typedIRUTF8LastRuneSuffixBoundaryFixturePin{16058, "28fd630a53bd2d6306ff3333089a97fc7b42ad40d9dfeaad67ebc564835e85e8"})
	native := read(t, "expected.stderr", typedIRUTF8LastRuneSuffixBoundaryFixturePin{73, "6741f9169d847a774c02c891002258d56638b405959d0942c8518d18aed31b4f"})
	status := read(t, "native.status", typedIRUTF8LastRuneSuffixBoundaryFixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	stdout := read(t, "native.stdout", typedIRUTF8LastRuneSuffixBoundaryFixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	expected := string(native)
	if string(status) != "0\n" || len(stdout) != 0 || strings.Count(expected, "\n") != 3 || !strings.HasSuffix(expected, "\n") {
		t.Fatal("different exact native last-rune oracle")
	}
	factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
		t.Helper()
		temp, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(temp) {
			t.Fatal("noncanonical last-rune fixture", err)
		}
		inputs := map[string][]byte{}
		for n, p := range map[string]typedIRUTF8LastRuneSuffixBoundaryFixturePin{
			"main.go": {361, "505683cb02b9cfb7a81b4526f7edb2bc3f9531bc53f7e18009b5bbcb70167a96"},
			"go.mod":  {57, "a50aacae099e3739c47e247837a4982eb71e6deacf36b59ea4fa0539fd789356"},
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
				t.Fatal("different actual UTF8 last-rune manifest", err)
			}
			row := m.Files[0]
			if row.Go != "main.go" || row.Rust != counterpart || row.Package != "example.test/last_rune_suffix_boundary" || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(inputs[filepath.Join(temp, "main.go")])) {
				t.Fatal("different actual ordinary last-rune counterpart", row)
			}
			raw, err = os.ReadFile(filepath.Join(generated, filepath.FromSlash(counterpart)))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if strings.Count(text, "crate::go_native_utf8_string::decode_last_string(") != 1 || strings.Count(text, "crate::go_native_utf8_string::decode_last_bytes(") != 1 || strings.Count(text, `.get(lo..hi).expect("string bounds out of range").to_vec()`) != 2 {
				t.Fatal("different last-rune/literal string source geometry")
			}
			raw, err = os.ReadFile(filepath.Join(generated, "src", "go_native_utf8_string.rs"))
			if err != nil {
				t.Fatal(err)
			}
			text = string(raw)
			if strings.Count(text, "pub(crate) fn decode_last_string(") != 1 || strings.Count(text, "pub(crate) fn decode_last_bytes(") != 1 || strings.Count(text, "pub(crate) fn valid_bytes(") != 0 || strings.Count(text, "pub(crate) fn encode_rune(") != 0 {
				t.Fatal("different conditional UTF8 last-rune owner asset")
			}
		}}
	}
	t.Run("default", func(t *testing.T) {
		typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 3, "", &expected, true, factory)
	})
	t.Run("readable", func(t *testing.T) {
		typedIRNumericProductionParityCheckedReadableFixtureMode(t, 3, "", &expected, factory)
	})
}
