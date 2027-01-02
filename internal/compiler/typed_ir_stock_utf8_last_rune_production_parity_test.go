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

type typedIRUTF8LastRuneFixturePin struct {
	bytes int
	hash  string
}

// The exact measured ordinary last-rune and literal string view witness.
// Source ownership and emitted helper census precede any linked runtime.
func TestTypedIRUTF8LastRuneOrdinaryProductionParity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "ordinary_utf8_last_rune")
	read := func(t *testing.T, n string, p typedIRUTF8LastRuneFixturePin) []byte {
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
	_ = read(t, "actual-evidence.json", typedIRUTF8LastRuneFixturePin{6118, "f5ac29b392f77101f1e198ca06e4ac7db70498c593b972fad65868e976c9e6fb"})
	_ = read(t, "source-pair-receipt.json", typedIRUTF8LastRuneFixturePin{13378, "1e8866578adbf9d601cadb24b718d61ae90e0e6a4cf1f2afdbbc2186a906c643"})
	native := read(t, "expected.stderr", typedIRUTF8LastRuneFixturePin{279, "e093dcdd4ba5d6b5cf03da12e397d200908a8004b51ee9046be2f2dc00e9ada1"})
	status := read(t, "native.status", typedIRUTF8LastRuneFixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	stdout := read(t, "native.stdout", typedIRUTF8LastRuneFixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	expected := string(native)
	if string(status) != "0\n" || len(stdout) != 0 || strings.Count(expected, "\n") != 12 || !strings.HasSuffix(expected, "\n") {
		t.Fatal("different exact native last-rune oracle")
	}
	factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
		t.Helper()
		temp, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(temp) {
			t.Fatal("noncanonical last-rune fixture", err)
		}
		inputs := map[string][]byte{}
		for n, p := range map[string]typedIRUTF8LastRuneFixturePin{
			"main.go": {965, "5a42e9a79949d7463f67d9e4d8a7571492848ec508862bfa2f22dec554b8dc68"},
			"go.mod":  {57, "e9a57f5b8ad8e0ede8b3b7cdbe188a40a2d3a64e14d03f727a73015fe01dcae8"},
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
			if row.Go != "main.go" || row.Rust != counterpart || row.Package != "example.invalid/utf8-last-rune-neutral" || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(inputs[filepath.Join(temp, "main.go")])) {
				t.Fatal("different actual ordinary last-rune counterpart", row)
			}
			raw, err = os.ReadFile(filepath.Join(generated, filepath.FromSlash(counterpart)))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if strings.Count(text, "crate::go_native_utf8_string::decode_last_string(") != 1 || strings.Count(text, "crate::go_native_utf8_string::decode_last_bytes(") != 1 || strings.Count(text, `.get(lo..hi).expect("string bounds out of range").to_vec()`) != 4 {
				t.Fatal("different last-rune/literal string source geometry")
			}
			raw, err = os.ReadFile(filepath.Join(generated, "src", "go_native_utf8_string.rs"))
			if err != nil {
				t.Fatal(err)
			}
			text = string(raw)
			if strings.Count(text, "pub(crate) fn decode_last_string(") != 1 || strings.Count(text, "pub(crate) fn decode_last_bytes(") != 1 || strings.Count(text, "pub(crate) fn valid_bytes(") != 0 {
				t.Fatal("different conditional UTF8 last-rune owner asset")
			}
		}}
	}
	t.Run("default", func(t *testing.T) {
		typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 12, "", &expected, true, factory)
	})
	t.Run("readable", func(t *testing.T) {
		typedIRNumericProductionParityCheckedReadableFixtureMode(t, 12, "", &expected, factory)
	})
}
