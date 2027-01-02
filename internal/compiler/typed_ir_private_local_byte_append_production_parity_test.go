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

type typedIRPrivateLocalByteAppendFixturePin struct {
	bytes int
	hash  string
}

// The exact measured private local byte descriptor append witness; capacity and backing identity are not observed.
// Source ownership and emitted helper census precede any linked runtime.
func TestTypedIRPrivateLocalByteAppendOrdinaryProductionParity(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "typed_ir", "ordinary_private_local_byte_append")
	read := func(t *testing.T, n string, p typedIRPrivateLocalByteAppendFixturePin) []byte {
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
	_ = read(t, "actual-evidence.json", typedIRPrivateLocalByteAppendFixturePin{5867, "b309d8c00ecc162e6492972cd3d468c3f4ecc0a99cf757fc31b6fdece3b42290"})
	_ = read(t, "source-pair-receipt.json", typedIRPrivateLocalByteAppendFixturePin{16111, "d52fc6480e492c9e45b7ef162cadd31c0acac5764fc0afa220780467476730d5"})
	native := read(t, "expected.stderr", typedIRPrivateLocalByteAppendFixturePin{226, "d47bd08259cd8873c50dc303d8c716546fdf123c90ac77e5b561cf221ff519ba"})
	status := read(t, "native.status", typedIRPrivateLocalByteAppendFixturePin{2, "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
	stdout := read(t, "native.stdout", typedIRPrivateLocalByteAppendFixturePin{0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
	expected := string(native)
	if string(status) != "0\n" || len(stdout) != 0 || strings.Count(expected, "\n") != 62 || !strings.HasSuffix(expected, "\n") {
		t.Fatal("different exact native last-rune oracle")
	}
	factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
		t.Helper()
		temp, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(temp) {
			t.Fatal("noncanonical last-rune fixture", err)
		}
		inputs := map[string][]byte{}
		for n, p := range map[string]typedIRPrivateLocalByteAppendFixturePin{
			"main.go": {840, "6ed166aa764bfe7c479439f5d85d7f478906dea3fbddee35e10b9e8b32a10574"},
			"go.mod":  {60, "e2306dca1480171b8cea23af35d4b1754c1a208dc20e02ba645a21f13eb538bc"},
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
			if row.Go != "main.go" || row.Rust != counterpart || row.Package != "example.invalid/private-local-byte-append" || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256(inputs[filepath.Join(temp, "main.go")])) {
				t.Fatal("different actual ordinary last-rune counterpart", row)
			}
			raw, err = os.ReadFile(filepath.Join(generated, filepath.FromSlash(counterpart)))
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if strings.Count(text, "checked private unobservable byte capacity") != 6 || strings.Count(text, "crate::go_native_utf8_string::decode_last_bytes(") != 1 || strings.Count(text, "crate::go_native_utf8_string::encode_rune(") != 1 {
				t.Fatal("different last-rune/literal string source geometry")
			}
			raw, err = os.ReadFile(filepath.Join(generated, "src", "go_native_utf8_string.rs"))
			if err != nil {
				t.Fatal(err)
			}
			text = string(raw)
			if strings.Count(text, "pub(crate) fn encode_rune(") != 1 || strings.Count(text, "pub(crate) fn decode_last_bytes(") != 1 || strings.Count(text, "pub(crate) fn valid_bytes(") != 0 {
				t.Fatal("different conditional UTF8 last-rune owner asset")
			}
		}}
	}
	t.Run("default", func(t *testing.T) {
		typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 62, "", &expected, true, factory)
	})
	t.Run("readable", func(t *testing.T) {
		typedIRNumericProductionParityCheckedReadableFixtureMode(t, 62, "", &expected, factory)
	})
}
